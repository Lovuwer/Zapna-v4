package catalog

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
)

type catalogIdentityQueryStore interface {
	TransactionTenantID(context.Context) (string, error)
	LockCatalogPublishScopeCoordinate(context.Context, CatalogScope) (string, error)
	LockCatalogCategories(context.Context, coredb.LockCatalogCategoriesParams) ([]coredb.CatalogCategory, error)
	LockCatalogProducts(context.Context, coredb.LockCatalogProductsParams) ([]coredb.CatalogProduct, error)
	LockCatalogListings(context.Context, coredb.LockCatalogListingsParams) ([]coredb.CatalogListing, error)
	LockCatalogStockSnapshots(context.Context, coredb.LockCatalogStockSnapshotsParams) ([]coredb.StockSnapshot, error)
}

type CatalogIdentityTransaction struct {
	queries  catalogIdentityQueryStore
	trusted  TrustedCatalogScope
	identity *catalogPublishTransactionIdentity
	newUUID  func() (string, error)
}

func newCatalogIdentityTransaction(queries catalogIdentityQueryStore, scope CatalogScope, newUUID func() (string, error)) *CatalogIdentityTransaction {
	if newUUID == nil {
		newUUID = func() (string, error) {
			value, err := uuid.NewRandom()
			if err != nil {
				return "", err
			}
			return value.String(), nil
		}
	}
	return &CatalogIdentityTransaction{
		queries:  queries,
		trusted:  TrustedCatalogScope{scope: scope},
		identity: &catalogPublishTransactionIdentity{},
		newUUID:  newUUID,
	}
}

// BindCatalogIdentity binds V2-024 to a caller-owned transaction. It checks
// context cancellation before touching transaction state and does not begin,
// commit, roll back, or nest a transaction.
func BindCatalogIdentity(ctx context.Context, tx coredb.Tx, scope CatalogScope) (*CatalogIdentityTransaction, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validCatalogIdentityScope(scope) {
		return nil, ErrCatalogIdentityInvalidScope
	}
	if tx == nil {
		return nil, ErrCatalogIdentityScopeNotFound
	}
	queries := newCatalogIdentityPostgresQueries(tx)
	tenantID, err := queries.TransactionTenantID(ctx)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(tenantID) != strings.TrimSpace(scope.TenantID) {
		return nil, ErrCatalogIdentityScopeNotFound
	}
	coordinate, err := queries.LockCatalogPublishScopeCoordinate(ctx, scope)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(coordinate) != strings.TrimSpace(scope.OutletID) {
		return nil, ErrCatalogIdentityScopeNotFound
	}
	return newCatalogIdentityTransaction(queries, scope, nil), nil
}

func validCatalogIdentityScope(scope CatalogScope) bool {
	return isCanonicalCatalogUUID(scope.TenantID) && isCanonicalCatalogUUID(scope.StoreID) && isCanonicalCatalogUUID(scope.OutletID)
}

func isCanonicalCatalogUUID(value string) bool {
	trimmed := strings.TrimSpace(value)
	parsed, err := uuid.Parse(trimmed)
	return err == nil && parsed != uuid.Nil && parsed.String() == strings.ToLower(trimmed)
}

func (tx *CatalogIdentityTransaction) SealLockedAllocations(facts []LockedAllocationFact) (LockedAllocationProof, error) {
	if tx == nil || tx.identity == nil || !validCatalogIdentityScope(tx.trusted.scope) {
		return LockedAllocationProof{}, ErrCatalogIdentityProofInvalid
	}
	if facts == nil {
		return LockedAllocationProof{}, ErrCatalogIdentityProofInvalid
	}
	normalized := append([]LockedAllocationFact(nil), facts...)
	seen := make(map[string]struct{}, len(normalized))
	for index := range normalized {
		fact := &normalized[index]
		fact.BindingID = strings.TrimSpace(fact.BindingID)
		fact.BindingHash = strings.TrimSpace(fact.BindingHash)
		fact.EntityID = strings.TrimSpace(fact.EntityID)
		if fact.BindingID == "" || !canonicalIdentityHash(fact.BindingHash) || !validUUIDv4(fact.EntityID) || fact.BindingVersion == 0 ||
			!knownCatalogEntityKind(fact.EntityKind) {
			return LockedAllocationProof{}, ErrCatalogIdentityProofInvalid
		}
		key := fact.BindingID + "\x00" + string(fact.EntityKind)
		if _, ok := seen[key]; ok {
			return LockedAllocationProof{}, ErrCatalogIdentityProofInvalid
		}
		seen[key] = struct{}{}
	}
	sort.Slice(normalized, func(i, j int) bool {
		left := normalized[i].BindingID + "\x00" + string(normalized[i].EntityKind) + "\x00" + normalized[i].EntityID
		right := normalized[j].BindingID + "\x00" + string(normalized[j].EntityKind) + "\x00" + normalized[j].EntityID
		return left < right
	})
	parts := make([]string, 0, len(normalized)*5)
	for _, fact := range normalized {
		parts = append(parts, fact.BindingID, fact.BindingHash, fmt.Sprintf("%d", fact.BindingVersion), string(fact.EntityKind), fact.EntityID)
	}
	return LockedAllocationProof{
		owner:       tx.identity,
		scopeDigest: identityScopeDigest(tx.trusted.scope),
		factsDigest: stateHash("zapna.catalog.identity.locked-allocation-proof.v1", parts...),
		facts:       append([]LockedAllocationFact(nil), normalized...),
	}, nil
}

func canonicalIdentityHash(value string) bool {
	if len(value) != len("sha256:")+64 || !strings.HasPrefix(value, "sha256:") {
		return false
	}
	for _, char := range value[len("sha256:"):] {
		if !(char >= '0' && char <= '9') && !(char >= 'a' && char <= 'f') {
			return false
		}
	}
	return true
}

func knownCatalogEntityKind(kind CatalogEntityKind) bool {
	switch kind {
	case CatalogEntityCategory, CatalogEntityProduct, CatalogEntityListing, CatalogEntityStock:
		return true
	default:
		return false
	}
}

// assignCatalogEntityKind tracks every resolved entity coordinate in the
// current command, including existing rows and identities restored from a
// prior allocation proof. Reusing an ID within the same entity kind is valid;
// crossing kinds is never valid, even when one side came from an existing row.
// Existing catalog IDs need only be canonical UUIDs; newly allocated and
// proof-restored IDs must additionally be UUIDv4.
type catalogEntityAssignment struct {
	kind      CatalogEntityKind
	allocated bool
	owner     string
	consumed  bool
}

func assignCatalogEntityKind(assignments map[string]catalogEntityAssignment, entityID string, kind CatalogEntityKind, requireUUIDv4 bool, owner string) error {
	if assignments == nil || !knownCatalogEntityKind(kind) {
		return ErrCatalogIdentityAllocationInvalid
	}
	key := strings.ToLower(strings.TrimSpace(entityID))
	if !isCanonicalCatalogUUID(key) || (requireUUIDv4 && !validUUIDv4(key)) {
		return ErrCatalogIdentityAllocationInvalid
	}
	if prior, exists := assignments[key]; exists {
		if prior.kind != kind || prior.allocated || requireUUIDv4 {
			return fmt.Errorf("%w: duplicate entity id %s/%s", ErrCatalogIdentityAllocationInvalid, prior.kind, kind)
		}
		return nil
	}
	assignments[key] = catalogEntityAssignment{kind: kind, allocated: requireUUIDv4, owner: strings.TrimSpace(owner)}
	return nil
}

func consumePriorCatalogEntityAssignment(assignments map[string]catalogEntityAssignment, entityID string, kind CatalogEntityKind, owner string) error {
	if assignments == nil || !knownCatalogEntityKind(kind) {
		return ErrCatalogIdentityAllocationInvalid
	}
	key := strings.ToLower(strings.TrimSpace(entityID))
	if !isCanonicalCatalogUUID(key) || !validUUIDv4(key) {
		return ErrCatalogIdentityAllocationInvalid
	}
	prior, exists := assignments[key]
	if !exists || !prior.allocated || prior.kind != kind || prior.owner != strings.TrimSpace(owner) || prior.consumed {
		return fmt.Errorf("%w: prior allocation owner", ErrCatalogIdentityAllocationInvalid)
	}
	prior.consumed = true
	assignments[key] = prior
	return nil
}

func (tx *CatalogIdentityTransaction) Resolve(ctx context.Context, rows []CatalogRowIdentityRequest, prior LockedAllocationProof) ([]CatalogIdentityResolution, error) {
	if tx == nil || tx.identity == nil || tx.queries == nil {
		return nil, ErrCatalogIdentityInvalidRequest
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	normalized, err := normalizeIdentityRows(rows)
	if err != nil {
		return nil, err
	}
	if err := tx.validatePriorProof(prior, normalized); err != nil {
		return nil, err
	}
	categoryIDs, productIDs, listingIDs, stockIDs := identityIDs(normalized)
	categoryRows, err := tx.queries.LockCatalogCategories(ctx, coredb.LockCatalogCategoriesParams{TenantID: tx.trusted.scope.TenantID, StoreID: tx.trusted.scope.StoreID, OutletID: tx.trusted.scope.OutletID, CategoryIDs: categoryIDs})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	productRows, err := tx.queries.LockCatalogProducts(ctx, coredb.LockCatalogProductsParams{TenantID: tx.trusted.scope.TenantID, StoreID: tx.trusted.scope.StoreID, OutletID: tx.trusted.scope.OutletID, ProductIDs: productIDs})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	listingRows, err := tx.queries.LockCatalogListings(ctx, coredb.LockCatalogListingsParams{TenantID: tx.trusted.scope.TenantID, StoreID: tx.trusted.scope.StoreID, OutletID: tx.trusted.scope.OutletID, ListingIDs: listingIDs})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	stockRows, err := tx.queries.LockCatalogStockSnapshots(ctx, coredb.LockCatalogStockSnapshotsParams{TenantID: tx.trusted.scope.TenantID, StoreID: tx.trusted.scope.StoreID, OutletID: tx.trusted.scope.OutletID, StockSnapshotIDs: stockIDs})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	categoryByID := make(map[string]coredb.CatalogCategory, len(categoryRows))
	for _, row := range categoryRows {
		categoryByID[row.CategoryID] = row
	}
	productByID := make(map[string]coredb.CatalogProduct, len(productRows))
	for _, row := range productRows {
		productByID[row.ProductID] = row
	}
	listingByID := make(map[string]coredb.CatalogListing, len(listingRows))
	for _, row := range listingRows {
		listingByID[row.ListingID] = row
	}
	stockByID := make(map[string]coredb.StockSnapshot, len(stockRows))
	for _, row := range stockRows {
		stockByID[row.StockSnapshotID] = row
	}
	resolutions := make([]CatalogIdentityResolution, 0, len(normalized))
	assignedEntityKinds := make(map[string]catalogEntityAssignment, len(normalized)*4+len(prior.facts))
	for _, fact := range prior.facts {
		if err := assignCatalogEntityKind(assignedEntityKinds, fact.EntityID, fact.EntityKind, true, fact.BindingID); err != nil {
			return nil, err
		}
	}
	for _, row := range normalized {
		resolution := CatalogIdentityResolution{BindingRowID: row.BindingRowID, ResolverVersion: CatalogIdentityResolverVersion}
		resolution.Category, err = tx.resolveCategory(row.Category, categoryByID, prior, row.BindingRowID, assignedEntityKinds)
		if err != nil {
			return nil, err
		}
		resolution.Product, err = tx.resolveProduct(row.Product, productByID, prior, row.BindingRowID, assignedEntityKinds)
		if err != nil {
			return nil, err
		}
		resolution.CategoryID, resolution.ProductID = resolution.Category.EntityID, resolution.Product.EntityID
		resolution.Listing, err = tx.resolveListing(row.Listing, listingByID, resolution, prior, row.BindingRowID, assignedEntityKinds)
		if err != nil {
			return nil, err
		}
		resolution.ListingID = resolution.Listing.EntityID
		resolution.Stock, err = tx.resolveStock(row.Stock, stockByID, resolution, prior, row.BindingRowID, assignedEntityKinds)
		if err != nil {
			return nil, err
		}
		resolution.CategoryID, resolution.ProductID, resolution.ListingID, resolution.StockID = resolution.Category.EntityID, resolution.Product.EntityID, resolution.Listing.EntityID, resolution.Stock.EntityID
		if err := validateResolvedRelationships(resolution); err != nil {
			return nil, err
		}
		resolutions = append(resolutions, resolution)
	}
	sortResolutionRows(resolutions)
	return append([]CatalogIdentityResolution(nil), resolutions...), nil
}

func identityIDs(rows []CatalogRowIdentityRequest) (categories, products, listings, stocks []string) {
	for _, row := range rows {
		if row.Category.Disposition == CatalogIdentityExisting {
			categories = append(categories, row.Category.SelectedID)
		}
		if row.Product.Disposition == CatalogIdentityExisting {
			products = append(products, row.Product.SelectedID)
		}
		if row.Listing.Disposition == CatalogIdentityExisting {
			listings = append(listings, row.Listing.SelectedID)
		}
		if row.Stock.Disposition == CatalogIdentityExisting {
			stocks = append(stocks, row.Stock.SelectedID)
		}
	}
	return sortedUniqueStrings(categories), sortedUniqueStrings(products), sortedUniqueStrings(listings), sortedUniqueStrings(stocks)
}

func (tx *CatalogIdentityTransaction) validatePriorProof(prior LockedAllocationProof, rows []CatalogRowIdentityRequest) error {
	if len(prior.facts) == 0 {
		return nil
	}
	if prior.owner != tx.identity || prior.scopeDigest != identityScopeDigest(tx.trusted.scope) || !canonicalIdentityHash(prior.factsDigest) {
		return ErrCatalogIdentityProofInvalid
	}
	parts := make([]string, 0, len(prior.facts)*5)
	for _, fact := range prior.facts {
		if fact.BindingID == "" || !canonicalIdentityHash(fact.BindingHash) || fact.BindingVersion == 0 || !knownCatalogEntityKind(fact.EntityKind) || !validUUIDv4(fact.EntityID) {
			return ErrCatalogIdentityProofInvalid
		}
		parts = append(parts, fact.BindingID, fact.BindingHash, fmt.Sprintf("%d", fact.BindingVersion), string(fact.EntityKind), fact.EntityID)
	}
	if stateHash("zapna.catalog.identity.locked-allocation-proof.v1", parts...) != prior.factsDigest {
		return ErrCatalogIdentityProofInvalid
	}
	byKey := make(map[string]LockedAllocationFact, len(prior.facts))
	for _, fact := range prior.facts {
		byKey[fact.BindingID+"\x00"+string(fact.EntityKind)] = fact
	}
	for _, row := range rows {
		for kind, request := range map[CatalogEntityKind]CatalogEntityIdentityRequest{CatalogEntityCategory: row.Category, CatalogEntityProduct: row.Product, CatalogEntityListing: row.Listing, CatalogEntityStock: row.Stock} {
			if request.Disposition != CatalogIdentityCreateNew {
				continue
			}
			fact, ok := byKey[row.BindingRowID+"\x00"+string(kind)]
			if !ok {
				return ErrCatalogIdentityProofInvalid
			}
			if !validUUIDv4(fact.EntityID) || fact.BindingVersion == 0 {
				return ErrCatalogIdentityProofInvalid
			}
		}
	}
	return nil
}

func (tx *CatalogIdentityTransaction) resolveCategory(request CatalogEntityIdentityRequest, current map[string]coredb.CatalogCategory, prior LockedAllocationProof, bindingID string, assigned map[string]catalogEntityAssignment) (CatalogResolvedEntity, error) {
	entity, err := tx.resolveEntity(request, CatalogEntityCategory, func(id string) bool { _, ok := current[id]; return ok }, func(id string) string {
		row, ok := current[id]
		if !ok {
			return ""
		}
		return categoryIdentityStateHash(row)
	}, bindingID, prior, assigned)
	if err != nil {
		return CatalogResolvedEntity{}, err
	}
	if row, ok := current[entity.EntityID]; ok {
		if request.RenameIntent == CatalogRenameToApprovedDisplay && row.DisplayName == request.ApprovedName {
			return CatalogResolvedEntity{}, ErrCatalogIdentityInvalidRequest
		}
		if request.RenameIntent == CatalogRenamePreserve {
			if request.ApprovedName != "" && request.ApprovedName != row.DisplayName {
				return CatalogResolvedEntity{}, ErrCatalogIdentityInvalidRequest
			}
			entity.ApprovedName = row.DisplayName
		}
	}
	return entity, nil
}

func (tx *CatalogIdentityTransaction) resolveProduct(request CatalogEntityIdentityRequest, current map[string]coredb.CatalogProduct, prior LockedAllocationProof, bindingID string, assigned map[string]catalogEntityAssignment) (CatalogResolvedEntity, error) {
	entity, err := tx.resolveEntity(request, CatalogEntityProduct, func(id string) bool { _, ok := current[id]; return ok }, func(id string) string {
		row, ok := current[id]
		if !ok {
			return ""
		}
		return productIdentityStateHash(row)
	}, bindingID, prior, assigned)
	if err != nil {
		return CatalogResolvedEntity{}, err
	}
	if row, ok := current[entity.EntityID]; ok {
		if request.RenameIntent == CatalogRenameToApprovedDisplay && row.DisplayName == request.ApprovedName {
			return CatalogResolvedEntity{}, ErrCatalogIdentityInvalidRequest
		}
		if request.RenameIntent == CatalogRenamePreserve {
			if request.ApprovedName != "" && request.ApprovedName != row.DisplayName {
				return CatalogResolvedEntity{}, ErrCatalogIdentityInvalidRequest
			}
			entity.ApprovedName = row.DisplayName
		}
	}
	return entity, nil
}

func (tx *CatalogIdentityTransaction) resolveListing(request CatalogEntityIdentityRequest, current map[string]coredb.CatalogListing, resolution CatalogIdentityResolution, prior LockedAllocationProof, bindingID string, assigned map[string]catalogEntityAssignment) (CatalogResolvedEntity, error) {
	entity, err := tx.resolveEntity(request, CatalogEntityListing, func(id string) bool { _, ok := current[id]; return ok }, func(id string) string {
		row, ok := current[id]
		if !ok {
			return ""
		}
		return listingIdentityStateHash(row)
	}, bindingID, prior, assigned)
	if err != nil {
		return CatalogResolvedEntity{}, err
	}
	if row, ok := current[entity.EntityID]; ok {
		if row.Version != int64(request.ExpectedVersion) || row.ProductID != resolution.ProductID || row.CategoryID != resolution.CategoryID {
			return CatalogResolvedEntity{}, ErrCatalogIdentityConcurrentChange
		}
		entity.ProductID, entity.CategoryID = row.ProductID, row.CategoryID
	} else {
		entity.ProductID, entity.CategoryID = resolution.ProductID, resolution.CategoryID
	}
	return entity, nil
}

func (tx *CatalogIdentityTransaction) resolveStock(request CatalogEntityIdentityRequest, current map[string]coredb.StockSnapshot, resolution CatalogIdentityResolution, prior LockedAllocationProof, bindingID string, assigned map[string]catalogEntityAssignment) (CatalogResolvedEntity, error) {
	entity, err := tx.resolveEntity(request, CatalogEntityStock, func(id string) bool { _, ok := current[id]; return ok }, func(id string) string {
		row, ok := current[id]
		if !ok {
			return ""
		}
		return stockIdentityStateHash(row)
	}, bindingID, prior, assigned)
	if err != nil {
		return CatalogResolvedEntity{}, err
	}
	if row, ok := current[entity.EntityID]; ok {
		if row.Version != int64(request.ExpectedVersion) || row.ListingID != resolution.ListingID {
			return CatalogResolvedEntity{}, ErrCatalogIdentityConcurrentChange
		}
		entity.ListingID = row.ListingID
	} else {
		entity.ListingID = resolution.ListingID
	}
	return entity, nil
}

func (tx *CatalogIdentityTransaction) resolveEntity(request CatalogEntityIdentityRequest, kind CatalogEntityKind, exists func(string) bool, state func(string) string, bindingID string, prior LockedAllocationProof, assigned map[string]catalogEntityAssignment) (CatalogResolvedEntity, error) {
	entity := CatalogResolvedEntity{Disposition: request.Disposition, ExpectedVersion: request.ExpectedVersion, RenameIntent: request.RenameIntent, ApprovedName: request.ApprovedName}
	if request.Disposition == CatalogIdentityExisting {
		entity.EntityID = request.SelectedID
		if !exists(entity.EntityID) {
			return CatalogResolvedEntity{}, ErrCatalogIdentityScopeNotFound
		}
		entity.ExpectedStateHash = state(entity.EntityID)
		if entity.ExpectedStateHash == "" {
			return CatalogResolvedEntity{}, ErrCatalogIdentityConcurrentChange
		}
		if err := assignCatalogEntityKind(assigned, entity.EntityID, kind, false, ""); err != nil {
			return CatalogResolvedEntity{}, err
		}
		return entity, nil
	}
	restoredFromPrior := false
	for _, fact := range prior.facts {
		if fact.BindingID == bindingID && fact.EntityKind == kind {
			entity.EntityID = fact.EntityID
			restoredFromPrior = true
			break
		}
	}
	if entity.EntityID == "" {
		id, err := tx.newUUID()
		if err != nil {
			return CatalogResolvedEntity{}, err
		}
		if !validUUIDv4(id) {
			return CatalogResolvedEntity{}, ErrCatalogIdentityAllocationInvalid
		}
		entity.EntityID = strings.ToLower(id)
	}
	if exists(entity.EntityID) {
		return CatalogResolvedEntity{}, ErrCatalogIdentityConcurrentChange
	}
	if restoredFromPrior {
		if err := consumePriorCatalogEntityAssignment(assigned, entity.EntityID, kind, bindingID); err != nil {
			return CatalogResolvedEntity{}, err
		}
	} else if err := assignCatalogEntityKind(assigned, entity.EntityID, kind, true, bindingID); err != nil {
		return CatalogResolvedEntity{}, err
	}
	entity.ExpectedStateHash = absentIdentityStateHash(kind, tx.trusted.scope, entity.EntityID)
	return entity, nil
}

func validateResolvedRelationships(row CatalogIdentityResolution) error {
	if row.Listing.ProductID != "" && row.Listing.ProductID != row.ProductID {
		return fmt.Errorf("%w: listing product", ErrCatalogIdentityInvalidRequest)
	}
	if row.Listing.CategoryID != "" && row.Listing.CategoryID != row.CategoryID {
		return fmt.Errorf("%w: listing category", ErrCatalogIdentityInvalidRequest)
	}
	if row.Stock.ListingID != "" && row.Stock.ListingID != row.ListingID {
		return fmt.Errorf("%w: stock listing", ErrCatalogIdentityInvalidRequest)
	}
	if row.Stock.Disposition == CatalogIdentityCreateNew && row.Listing.Disposition != CatalogIdentityCreateNew {
		return fmt.Errorf("%w: new stock requires new listing", ErrCatalogIdentityInvalidRequest)
	}
	return nil
}

func categoryIdentityStateHash(row coredb.CatalogCategory) string {
	return stateHash("zapna.catalog.identity.category-state.v1", row.TenantID, row.StoreID, row.OutletID, row.CategoryID, row.ParentCategoryID.String, fmt.Sprintf("%t", row.ParentCategoryID.Valid), row.DisplayName, fmt.Sprintf("%d", row.SortOrder), row.Status)
}
func productIdentityStateHash(row coredb.CatalogProduct) string {
	return stateHash("zapna.catalog.identity.product-state.v1", row.TenantID, row.StoreID, row.OutletID, row.ProductID, row.DisplayName, row.Brand.String, fmt.Sprintf("%t", row.Brand.Valid), row.PackSize, row.UnitOfMeasure, row.Barcode.String, fmt.Sprintf("%t", row.Barcode.Valid), row.LocalSKU.String, fmt.Sprintf("%t", row.LocalSKU.Valid), row.ImageUploadID.String, fmt.Sprintf("%t", row.ImageUploadID.Valid), row.CatalogKind, row.Status)
}
func listingIdentityStateHash(row coredb.CatalogListing) string {
	return stateHash("zapna.catalog.identity.listing-state.v1", row.TenantID, row.StoreID, row.OutletID, row.ListingID, row.ProductID, row.CategoryID, fmt.Sprintf("%d:%t", row.MRPpaise.Int32, row.MRPpaise.Valid), fmt.Sprintf("%d:%t", row.SellingPricePaise.Int32, row.SellingPricePaise.Valid), fmt.Sprintf("%t", row.IsOrderable), row.PrimaryImageState, row.Status, row.SourceImportRunID, fmt.Sprintf("%d", row.Version))
}
func stockIdentityStateHash(row coredb.StockSnapshot) string {
	return stateHash("zapna.catalog.identity.stock-state.v1", row.TenantID, row.StoreID, row.OutletID, row.StockSnapshotID, row.ListingID, row.QuantityAvailable, row.StockState, row.SourceImportRunID, row.FreshnessAt.UTC().Format("RFC3339Nano"), fmt.Sprintf("%d", row.Version))
}

// postgresIdentityQueries keeps generated SQLC private to the V2-024 adapter.
type postgresIdentityQueries struct {
	tx      coredb.Tx
	catalog *coredb.V2024Queries
}

func newCatalogIdentityPostgresQueries(tx coredb.Tx) *postgresIdentityQueries {
	return &postgresIdentityQueries{tx: tx, catalog: coredb.NewV2024Queries(tx)}
}
func (q *postgresIdentityQueries) TransactionTenantID(ctx context.Context) (string, error) {
	value, err := q.catalog.ReadCurrentTransactionTenantID(ctx)
	return strings.TrimSpace(value), err
}
func (q *postgresIdentityQueries) LockCatalogPublishScopeCoordinate(ctx context.Context, scope CatalogScope) (string, error) {
	return q.catalog.LockCatalogPublishScope(ctx, coredb.LockCatalogPublishScopeParams{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID})
}
func (q *postgresIdentityQueries) LockCatalogCategories(ctx context.Context, arg coredb.LockCatalogCategoriesParams) ([]coredb.CatalogCategory, error) {
	return q.catalog.LockCatalogCategories(ctx, arg)
}
func (q *postgresIdentityQueries) LockCatalogProducts(ctx context.Context, arg coredb.LockCatalogProductsParams) ([]coredb.CatalogProduct, error) {
	return q.catalog.LockCatalogProducts(ctx, arg)
}
func (q *postgresIdentityQueries) LockCatalogListings(ctx context.Context, arg coredb.LockCatalogListingsParams) ([]coredb.CatalogListing, error) {
	return q.catalog.LockCatalogListings(ctx, arg)
}
func (q *postgresIdentityQueries) LockCatalogStockSnapshots(ctx context.Context, arg coredb.LockCatalogStockSnapshotsParams) ([]coredb.StockSnapshot, error) {
	return q.catalog.LockCatalogStockSnapshots(ctx, arg)
}
