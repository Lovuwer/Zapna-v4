package catalog

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/zapna/core/internal/api"
	coredb "github.com/zapna/core/internal/db"
)

var (
	ErrCatalogPublishInvalidStage       = errors.New("catalog publish transaction stage invalid")
	ErrCatalogPublishProjectionMismatch = errors.New("catalog publish stock projection mismatch")
)

type catalogPublishStage uint8

const (
	catalogPublishStagePrepared catalogPublishStage = iota + 1
	catalogPublishStageApplying
	catalogPublishStageCatalogApplied
	catalogPublishStageLegacyProjecting
	catalogPublishStageFinalizing
	catalogPublishStageFinalized
	catalogPublishStageFailed
)

var catalogStockBootstrapFreshness = time.Unix(0, 0).UTC()

const catalogStockBootstrapSourceImportRunID = "00000000-0000-0000-0000-000000000000"

// CatalogPublishCommand is the transport-independent, approved input accepted
// by the catalog owner. Authorization and transaction ownership remain with the
// caller; V2-024 rechecks the persisted approval before writing catalog state.
type CatalogPublishCommand struct {
	SourceImportRunID      string
	ApprovedEvidenceRef    string
	ApprovedEvidenceHash   string
	ApprovedByActorID      string
	ApprovedAt             time.Time
	ReceiptKeyHash         string
	ApplyLedgerID          string
	IdentityBindingSetHash string
	FrozenIdentities       FrozenCatalogIdentitySet
	Rows                   []PublishApplyRow
}

// CatalogPublishTransaction is a narrow catalog capability bound to one
// caller-owned transaction. It cannot start, commit, or roll back a transaction.
type CatalogPublishTransaction struct {
	queries     PublishApplyQueries
	now         func() time.Time
	auditNow    func() time.Time
	newLedgerID func() string
	identity    *catalogPublishTransactionIdentity
	trusted     TrustedCatalogScope
	boundScope  PublishApplyScope
	scopeBound  bool
}

type catalogPublishIdentityRecheckQueries interface {
	LockCatalogCategories(context.Context, coredb.LockCatalogCategoriesParams) ([]coredb.CatalogCategory, error)
	LockCatalogProducts(context.Context, coredb.LockCatalogProductsParams) ([]coredb.CatalogProduct, error)
	LockCatalogListings(context.Context, coredb.LockCatalogListingsParams) ([]coredb.CatalogListing, error)
	LockCatalogStockSnapshots(context.Context, coredb.LockCatalogStockSnapshotsParams) ([]coredb.StockSnapshot, error)
}

type catalogPublishTransactionIdentity struct {
	_ byte
}

// PreparedCatalogPublish is an opaque, single-use catalog operation bound to
// the transaction that prepared it.
type PreparedCatalogPublish struct {
	owner                  *catalogPublishTransactionIdentity
	lifecycle              *catalogPublishLifecycle
	inputHash              string
	applyLedgerID          string
	identityBindingSetHash string
	frozenIdentities       FrozenCatalogIdentitySet
	request                PublishApplyRequest
	scope                  PublishApplyScope
	params                 publishApplyParams
	beforeHash             string
	ledgerID               string
	appliedAt              time.Time
	rowCounts              PublishApplyRowCounts
	warnings               []PublishApplyWarning
	productsBefore         map[string]coredb.CatalogProduct
	listingsBefore         map[string]coredb.CatalogListing
	siblings               []coredb.CatalogProductSiblingListingID
	stockExisted           map[string]bool
	stockBefore            map[string]coredb.StockSnapshot
}

// InputHash returns the opaque, transaction-bound hash of the immutable
// catalog publish input. Callers cannot inspect or mutate PreparedCatalogPublish
// internals, and a prepared operation from another publisher or stage is
// rejected.
func (transaction *CatalogPublishTransaction) InputHash(prepared *PreparedCatalogPublish) (string, error) {
	if transaction == nil || transaction.identity == nil || prepared == nil || prepared.owner != transaction.identity ||
		prepared.lifecycle == nil {
		return "", ErrCatalogPublishInvalidStage
	}
	stage := catalogPublishStage(prepared.lifecycle.stage.Load())
	if stage < catalogPublishStagePrepared || stage == catalogPublishStageFailed || strings.TrimSpace(prepared.inputHash) == "" {
		return "", ErrCatalogPublishInvalidStage
	}
	return prepared.inputHash, nil
}

type catalogPublishLifecycle struct {
	stage                atomic.Uint32
	mutationCounts       PublishMutationCounts
	legacyProjectionUsed bool
}

// CatalogStockProjectionResult contains only the persisted facts V2-024 needs
// to verify a stock projection. It carries no writer or producer identity.
type CatalogStockProjectionResult struct {
	ListingID          string
	ExpectedVersion    int64
	ExpectedQuantity   string
	ExpectedStockState string
	SourceFactDigest   string
}

// CatalogStockRebaseInput is the immutable catalog-owned stock fact handed to
// a transaction-bound stock authority after ApplyCatalog. It exposes no query,
// transaction, or producer capability.
type CatalogStockRebaseInput struct {
	ListingID               string
	StockSnapshotID         string
	ImportedQuantity        string
	SourceImportRunID       string
	SourceObservedAt        time.Time
	ExpectedSnapshotVersion int64
	ExpectedSnapshotState   string
}

// CatalogStockProjectionVerification is validated and scope-bound by V2-024.
type CatalogStockProjectionVerification struct {
	scope   CatalogScope
	results []CatalogStockProjectionResult
	valid   bool
}

func newCatalogPublishTransaction(
	queries PublishApplyQueries,
	now func() time.Time,
	newLedgerID func() string,
	boundScopes ...PublishApplyScope,
) *CatalogPublishTransaction {
	if now == nil {
		now = time.Now
	}
	if newLedgerID == nil {
		newLedgerID = newPublishLedgerID
	}
	transaction := &CatalogPublishTransaction{
		queries:     queries,
		now:         now,
		auditNow:    now,
		newLedgerID: newLedgerID,
		identity:    &catalogPublishTransactionIdentity{},
	}
	if len(boundScopes) == 1 {
		transaction.trusted = TrustedCatalogScope{scope: CatalogScope{TenantID: boundScopes[0].TenantID, StoreID: boundScopes[0].StoreID, OutletID: boundScopes[0].OutletID}}
		transaction.boundScope = boundScopes[0]
		transaction.scopeBound = true
	}
	return transaction
}

func catalogPublishCommandFromLegacy(request PublishApplyRequest) CatalogPublishCommand {
	return CatalogPublishCommand{
		SourceImportRunID:    request.SourceImportRunID,
		ApprovedEvidenceRef:  request.ApprovedEvidenceRef,
		ApprovedEvidenceHash: request.ApprovedEvidenceHash,
		ApprovedByActorID:    request.ApprovedByActorID,
		ApprovedAt:           request.ApprovedAt,
		ReceiptKeyHash:       request.IdempotencyKeyHash,
		Rows:                 clonePublishApplyRows(request.Rows),
	}
}

func (command CatalogPublishCommand) legacyRequest(scope PublishApplyScope) PublishApplyRequest {
	return PublishApplyRequest{
		StoreID:              scope.StoreID,
		OutletID:             scope.OutletID,
		SourceImportRunID:    strings.TrimSpace(command.SourceImportRunID),
		Approved:             true,
		ApprovedEvidenceRef:  strings.TrimSpace(command.ApprovedEvidenceRef),
		ApprovedEvidenceHash: strings.TrimSpace(command.ApprovedEvidenceHash),
		ApprovedByActorID:    strings.TrimSpace(command.ApprovedByActorID),
		ApprovedAt:           command.ApprovedAt.UTC(),
		IdempotencyKeyHash:   strings.TrimSpace(command.ReceiptKeyHash),
		Rows:                 clonePublishApplyRows(command.Rows),
	}
}

func clonePublishApplyRows(rows []PublishApplyRow) []PublishApplyRow {
	if rows == nil {
		return nil
	}
	cloned := append([]PublishApplyRow(nil), rows...)
	for index := range cloned {
		if rows[index].Listing.MRPPaise != nil {
			value := *rows[index].Listing.MRPPaise
			cloned[index].Listing.MRPPaise = &value
		}
		if rows[index].Listing.SellingPricePaise != nil {
			value := *rows[index].Listing.SellingPricePaise
			cloned[index].Listing.SellingPricePaise = &value
		}
	}
	return cloned
}

func cloneFrozenCatalogIdentitySet(set FrozenCatalogIdentitySet) FrozenCatalogIdentitySet {
	return FrozenCatalogIdentitySet{
		IdentityBindingSetHash: set.IdentityBindingSetHash,
		Rows:                   append([]FrozenCatalogIdentityRow(nil), set.Rows...),
	}
}

func canonicalFrozenCatalogIdentitySetHash(set FrozenCatalogIdentitySet) string {
	rows := append([]FrozenCatalogIdentityRow(nil), set.Rows...)
	sort.Slice(rows, func(left, right int) bool { return rows[left].BindingID < rows[right].BindingID })
	parts := make([]string, 0, len(rows)*20)
	for _, row := range rows {
		parts = append(parts, row.BindingID, row.BindingHash, fmt.Sprintf("%d", row.BindingVersion), row.ApprovedRowHash)
		parts = append(parts, canonicalEntityFields(row.Category)...)
		parts = append(parts, canonicalEntityFields(row.Product)...)
		parts = append(parts, canonicalEntityFields(row.Listing)...)
		parts = append(parts, canonicalEntityFields(row.Stock)...)
	}
	return stateHash("zapna.catalog.identity.binding-set.v1", parts...)
}

func validateFrozenCatalogIdentities(command CatalogPublishCommand) error {
	hashPresent := strings.TrimSpace(command.IdentityBindingSetHash) != ""
	rowsPresent := len(command.FrozenIdentities.Rows) > 0
	if command.ApplyLedgerID == "" {
		if hashPresent || rowsPresent {
			return fmt.Errorf("%w: legacy publish cannot carry frozen identities", ErrCatalogPublishInvalidStage)
		}
		return nil
	}
	if !hashPresent || !rowsPresent {
		return fmt.Errorf("%w: frozen identity binding set", ErrCatalogPublishInvalidStage)
	}
	// The V2-025 authority owns IdentityBindingSetHash canonicalization. The
	// publish layer receives it as an opaque commitment and must not recompute
	// a different digest from the reduced frozen-row projection. The projection
	// is still validated below and is bound to this hash through the command and
	// prepared-input commitments plus the frozen-row recheck digest.
	if !hashPresent || !rowsPresent || !canonicalIdentityHash(command.IdentityBindingSetHash) ||
		command.IdentityBindingSetHash != command.FrozenIdentities.IdentityBindingSetHash {
		return fmt.Errorf("%w: frozen identity binding set", ErrCatalogPublishInvalidStage)
	}
	if len(command.FrozenIdentities.Rows) != len(command.Rows) {
		return fmt.Errorf("%w: frozen identity row count", ErrCatalogPublishInvalidStage)
	}
	rowIDs := make(map[string]struct{}, len(command.Rows))
	for _, row := range command.Rows {
		if strings.TrimSpace(row.BindingID) == "" {
			return fmt.Errorf("%w: publish binding row id", ErrCatalogPublishInvalidStage)
		}
		if _, exists := rowIDs[row.BindingID]; exists {
			return fmt.Errorf("%w: duplicate publish binding row id", ErrCatalogPublishInvalidStage)
		}
		rowIDs[row.BindingID] = struct{}{}
	}
	for _, row := range command.FrozenIdentities.Rows {
		if strings.TrimSpace(row.BindingID) == "" || !canonicalIdentityHash(row.BindingHash) || row.BindingVersion == 0 || !canonicalIdentityHash(row.ApprovedRowHash) {
			return fmt.Errorf("%w: frozen identity row", ErrCatalogPublishInvalidStage)
		}
		if _, exists := rowIDs[row.BindingID]; !exists {
			return fmt.Errorf("%w: frozen identity row mapping", ErrCatalogPublishInvalidStage)
		}
		delete(rowIDs, row.BindingID)
	}
	if len(rowIDs) != 0 {
		return fmt.Errorf("%w: missing frozen identity row", ErrCatalogPublishInvalidStage)
	}
	return nil
}

// validateFrozenIdentityRowsAgainstPublishRows binds the immutable V2-025
// identity commitment to the exact V2-024 mutation rows. The per-row hash is
// computed by the approval authority; V2-024 intentionally verifies, rather
// than redefines, that canonical commitment while comparing every mutation
// coordinate that it owns. This check must run before any query, ledger ID
// allocation, or mutation so an attacker cannot substitute a different row
// carrying the same binding ID.
func validateFrozenIdentityRowsAgainstPublishRows(set FrozenCatalogIdentitySet, rows []PublishApplyRow) error {
	if len(set.Rows) == 0 {
		return nil
	}
	if len(set.Rows) != len(rows) {
		return fmt.Errorf("%w: frozen identity row count", ErrCatalogPublishInvalidStage)
	}
	byBindingID := make(map[string]PublishApplyRow, len(rows))
	for _, source := range rows {
		row := source
		normalizePublishApplyRow(&row)
		if row.BindingID == "" {
			return fmt.Errorf("%w: publish binding row mapping", ErrCatalogPublishInvalidStage)
		}
		if _, exists := byBindingID[row.BindingID]; exists {
			return fmt.Errorf("%w: publish binding row mapping", ErrCatalogPublishInvalidStage)
		}
		byBindingID[row.BindingID] = row
	}
	seenFrozen := make(map[string]struct{}, len(set.Rows))
	assignedEntityKinds := make(map[string]catalogEntityAssignment, len(set.Rows)*4)
	for _, frozen := range set.Rows {
		frozen.BindingID = strings.TrimSpace(frozen.BindingID)
		if frozen.BindingID == "" || !canonicalIdentityHash(frozen.BindingHash) || frozen.BindingVersion == 0 || !canonicalIdentityHash(frozen.ApprovedRowHash) {
			return fmt.Errorf("%w: frozen identity row", ErrCatalogPublishInvalidStage)
		}
		if _, exists := seenFrozen[frozen.BindingID]; exists {
			return fmt.Errorf("%w: duplicate frozen identity row", ErrCatalogPublishInvalidStage)
		}
		seenFrozen[frozen.BindingID] = struct{}{}
		row, exists := byBindingID[frozen.BindingID]
		if !exists || row.ApprovedRowHash != frozen.ApprovedRowHash {
			return fmt.Errorf("%w: frozen identity row commitment", ErrCatalogPublishInvalidStage)
		}
		if err := validateFrozenEntityShape(frozen.Category, CatalogEntityCategory); err != nil {
			return err
		}
		if err := validateFrozenEntityShape(frozen.Product, CatalogEntityProduct); err != nil {
			return err
		}
		if err := validateFrozenEntityShape(frozen.Listing, CatalogEntityListing); err != nil {
			return err
		}
		if err := validateFrozenEntityShape(frozen.Stock, CatalogEntityStock); err != nil {
			return err
		}
		for _, entity := range []struct {
			value CatalogResolvedEntity
			kind  CatalogEntityKind
		}{
			{value: frozen.Category, kind: CatalogEntityCategory},
			{value: frozen.Product, kind: CatalogEntityProduct},
			{value: frozen.Listing, kind: CatalogEntityListing},
			{value: frozen.Stock, kind: CatalogEntityStock},
		} {
			requireUUIDv4 := entity.value.Disposition == CatalogIdentityCreateNew
			if err := assignCatalogEntityKind(assignedEntityKinds, entity.value.EntityID, entity.kind, requireUUIDv4, frozen.BindingID); err != nil {
				return fmt.Errorf("%w: frozen identity entity kind: %v", ErrCatalogPublishInvalidStage, err)
			}
		}
		if row.Category.CategoryID != frozen.Category.EntityID || row.Product.ProductID != frozen.Product.EntityID ||
			row.Listing.ListingID != frozen.Listing.EntityID || row.Stock.StockSnapshotID != frozen.Stock.EntityID {
			return fmt.Errorf("%w: frozen identity coordinate", ErrCatalogPublishInvalidStage)
		}
		if frozen.Listing.ProductID != frozen.Product.EntityID || frozen.Listing.CategoryID != frozen.Category.EntityID || frozen.Stock.ListingID != frozen.Listing.EntityID ||
			row.Listing.ProductID != frozen.Product.EntityID || row.Listing.CategoryID != frozen.Category.EntityID || row.Stock.ListingID != frozen.Listing.EntityID {
			return fmt.Errorf("%w: frozen identity relationship", ErrCatalogPublishInvalidStage)
		}
		if frozen.Listing.Disposition == CatalogIdentityExisting && row.Listing.Version != int64(frozen.Listing.ExpectedVersion) {
			return fmt.Errorf("%w: frozen listing version", ErrCatalogPublishInvalidStage)
		}
		if frozen.Stock.Disposition == CatalogIdentityExisting && row.Stock.Version != int64(frozen.Stock.ExpectedVersion) {
			return fmt.Errorf("%w: frozen stock version", ErrCatalogPublishInvalidStage)
		}
		if frozen.Category.Disposition == CatalogIdentityExisting && row.Category.DisplayName != frozen.Category.ApprovedName {
			return fmt.Errorf("%w: frozen category approved name", ErrCatalogPublishInvalidStage)
		}
		if frozen.Product.Disposition == CatalogIdentityExisting && row.Product.DisplayName != frozen.Product.ApprovedName {
			return fmt.Errorf("%w: frozen product approved name", ErrCatalogPublishInvalidStage)
		}
	}
	return nil
}

func validateFrozenEntityShape(entity CatalogResolvedEntity, kind CatalogEntityKind) error {
	if !knownCatalogEntityKind(kind) || !isCanonicalCatalogUUID(entity.EntityID) || !canonicalIdentityHash(entity.ExpectedStateHash) {
		return fmt.Errorf("%w: frozen %s state", ErrCatalogPublishInvalidStage, kind)
	}
	switch entity.Disposition {
	case CatalogIdentityExisting:
		switch kind {
		case CatalogEntityCategory, CatalogEntityProduct:
			if entity.ExpectedVersion != 0 || entity.ApprovedName == "" {
				return fmt.Errorf("%w: frozen %s name/version", ErrCatalogPublishInvalidStage, kind)
			}
			if entity.RenameIntent != CatalogRenamePreserve && entity.RenameIntent != CatalogRenameToApprovedDisplay {
				return fmt.Errorf("%w: frozen %s rename intent", ErrCatalogPublishInvalidStage, kind)
			}
		case CatalogEntityListing, CatalogEntityStock:
			if entity.ExpectedVersion == 0 || entity.RenameIntent != CatalogRenameNotApplicable || entity.ApprovedName != "" {
				return fmt.Errorf("%w: frozen %s version/rename", ErrCatalogPublishInvalidStage, kind)
			}
		}
	case CatalogIdentityCreateNew:
		if !validUUIDv4(entity.EntityID) {
			return fmt.Errorf("%w: frozen %s create-new id", ErrCatalogPublishInvalidStage, kind)
		}
		if entity.ExpectedVersion != 0 || entity.RenameIntent != CatalogRenameNotApplicable || entity.ApprovedName != "" {
			return fmt.Errorf("%w: frozen %s create-new fields", ErrCatalogPublishInvalidStage, kind)
		}
	default:
		return fmt.Errorf("%w: frozen %s disposition", ErrCatalogPublishInvalidStage, kind)
	}
	return nil
}

func (transaction *CatalogPublishTransaction) Prepare(
	ctx context.Context,
	command CatalogPublishCommand,
) (*PreparedCatalogPublish, error) {
	if transaction == nil || transaction.queries == nil || transaction.identity == nil || !transaction.scopeBound {
		return nil, fmt.Errorf("%w: transaction unavailable", ErrCatalogPublishInvalidStage)
	}
	scope, code := validatePublishApplyScope(transaction.boundScope)
	if code != "" {
		return nil, fmt.Errorf("%w: scope %s", ErrCatalogPublishInvalidStage, code)
	}
	command.ApplyLedgerID = strings.TrimSpace(command.ApplyLedgerID)
	if command.ApplyLedgerID != "" && !api.IsUUID(command.ApplyLedgerID) {
		return nil, fmt.Errorf("%w: invalid apply ledger id", ErrCatalogPublishInvalidStage)
	}
	request := command.legacyRequest(scope)
	for index := range request.Rows {
		normalizePublishApplyRow(&request.Rows[index])
	}
	command.Rows = request.Rows
	if err := validateFrozenCatalogIdentities(command); err != nil {
		return nil, err
	}
	if err := validateFrozenIdentityRowsAgainstPublishRows(command.FrozenIdentities, request.Rows); err != nil {
		return nil, err
	}
	if result := validatePublishApplyRequest(request, scope, transaction.now().UTC()); !result.OK() {
		return nil, publishApplyErrorFromValidation(firstValidationIssue(result))
	}
	fixtures, params, result := (publishApplyHTTPHandler{}).prepareApplyRows(request, scope)
	if !result.OK() {
		return nil, publishApplyErrorFromValidation(firstValidationIssue(result))
	}
	ledgerID := strings.TrimSpace(transaction.newLedgerID())
	if !api.IsUUID(ledgerID) {
		return nil, fmt.Errorf("%w: invalid ledger id", ErrCatalogPublishInvalidStage)
	}

	catalogScope := CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID}
	if err := transaction.queries.LockCatalogPublishScope(ctx, catalogScope); err != nil {
		return nil, err
	}
	if err := (publishApplyHTTPHandler{}).verifyApprovedPublishForApply(ctx, transaction.queries, scope, request); err != nil {
		return nil, err
	}
	productIDs := publishProductIDs(params.products)
	lockedProducts, err := transaction.queries.LockCatalogProducts(ctx, coredb.LockCatalogProductsParams{
		TenantID:   catalogScope.TenantID,
		StoreID:    catalogScope.StoreID,
		OutletID:   catalogScope.OutletID,
		ProductIDs: productIDs,
	})
	if err != nil {
		return nil, err
	}
	productsBefore := make(map[string]coredb.CatalogProduct, len(lockedProducts))
	for _, product := range lockedProducts {
		productsBefore[product.ProductID] = product
	}
	siblings, err := transaction.queries.ListCatalogProductSiblingListingIDs(ctx, coredb.ListCatalogProductSiblingListingIDsParams{
		TenantID:   catalogScope.TenantID,
		StoreID:    catalogScope.StoreID,
		OutletID:   catalogScope.OutletID,
		ProductIDs: productIDs,
	})
	if err != nil {
		return nil, err
	}
	allListingIDs := make([]string, 0, len(params.listings)+len(siblings))
	for _, listing := range params.listings {
		allListingIDs = append(allListingIDs, listing.ListingID)
	}
	for _, sibling := range siblings {
		allListingIDs = append(allListingIDs, sibling.ListingID)
	}
	allListingIDs = sortedUniqueStrings(allListingIDs)
	lockedListings, err := transaction.queries.LockCatalogListings(ctx, coredb.LockCatalogListingsParams{
		TenantID:   catalogScope.TenantID,
		StoreID:    catalogScope.StoreID,
		OutletID:   catalogScope.OutletID,
		ListingIDs: allListingIDs,
	})
	if err != nil {
		return nil, err
	}
	listingsBefore := make(map[string]coredb.CatalogListing, len(lockedListings))
	for _, listing := range lockedListings {
		listingsBefore[listing.ListingID] = listing
	}
	beforeHash, err := transaction.queries.ReadCatalogPublishStateHash(ctx, catalogScope)
	if err != nil {
		return nil, err
	}
	for index, fixture := range fixtures {
		if fixture.Listing.PrimaryImageState != PrimaryImageStateReady {
			continue
		}
		readiness, err := transaction.queries.ResolveProductImageReadiness(
			ctx,
			catalogScope,
			fixture.Product.ImageUploadID,
			ImageReadinessPurposeCatalogPublish,
		)
		if err != nil {
			return nil, err
		}
		if result := ValidatePublishCompatibility(CatalogPublicationEligibilityInput{
			Fixture:        fixture,
			ImageReadiness: readiness,
		}); !result.OK() {
			return nil, fmt.Errorf("%w: row %d", errPublishImageNotReady, index)
		}
	}

	rowCounts := PublishApplyRowCounts{
		Category: publishRowCount(len(params.categories)),
		Product:  publishRowCount(len(params.products)),
		Listing:  publishRowCount(len(params.listings)),
		Stock:    publishRowCount(len(params.stocks)),
	}
	prepared := &PreparedCatalogPublish{
		owner:                  transaction.identity,
		lifecycle:              &catalogPublishLifecycle{},
		inputHash:              catalogPublishInputHashWithIdentity(scope, request, command.ApplyLedgerID, command.IdentityBindingSetHash, command.FrozenIdentities),
		identityBindingSetHash: command.IdentityBindingSetHash,
		frozenIdentities:       cloneFrozenCatalogIdentitySet(command.FrozenIdentities),
		applyLedgerID:          command.ApplyLedgerID,
		request:                request,
		scope:                  scope,
		params:                 params,
		beforeHash:             beforeHash,
		ledgerID:               ledgerID,
		appliedAt:              transaction.now().UTC(),
		rowCounts:              rowCounts,
		warnings:               publishApplyWarnings(params.products),
		productsBefore:         productsBefore,
		listingsBefore:         listingsBefore,
		siblings:               append([]coredb.CatalogProductSiblingListingID(nil), siblings...),
		stockExisted:           make(map[string]bool, len(params.stocks)),
		stockBefore:            make(map[string]coredb.StockSnapshot, len(params.stocks)),
	}
	prepared.lifecycle.stage.Store(uint32(catalogPublishStagePrepared))
	return prepared, nil
}

func publishApplyErrorFromValidation(issue ValidationIssue) error {
	if issue.ProblemCode == ProblemStaleVersion {
		return errPublishStaleVersion
	}
	return fmt.Errorf("%w: %s/%s", ErrCatalogPublishInvalidStage, issue.ProblemCode, issue.ReasonCode)
}

func catalogPublishInputHash(scope PublishApplyScope, request PublishApplyRequest, applyLedgerID string) string {
	return catalogPublishInputHashWithIdentity(scope, request, applyLedgerID, "", FrozenCatalogIdentitySet{})
}

func catalogPublishInputHashWithIdentity(scope PublishApplyScope, request PublishApplyRequest, applyLedgerID string, identityBindingSetHash string, frozen FrozenCatalogIdentitySet) string {
	applyLedgerID = strings.TrimSpace(applyLedgerID)
	var data []byte
	// Keep the exact legacy bytes when no identity facts are supplied. This is
	// important for replay of receipts produced before the identity seam was
	// introduced; identity-bound commands use the extended canonical shape.
	if strings.TrimSpace(identityBindingSetHash) == "" && len(frozen.Rows) == 0 {
		if applyLedgerID == "" {
			data, _ = json.Marshal(struct {
				Scope   PublishApplyScope
				Request PublishApplyRequest
			}{Scope: scope, Request: request})
		} else {
			data, _ = json.Marshal(struct {
				Scope         PublishApplyScope
				Request       PublishApplyRequest
				ApplyLedgerID string
			}{Scope: scope, Request: request, ApplyLedgerID: applyLedgerID})
		}
	} else if applyLedgerID == "" {
		data, _ = json.Marshal(struct {
			Scope                  PublishApplyScope
			Request                PublishApplyRequest
			IdentityBindingSetHash string
			FrozenIdentities       FrozenCatalogIdentitySet
		}{
			Scope:                  scope,
			Request:                request,
			IdentityBindingSetHash: identityBindingSetHash,
			FrozenIdentities:       frozen,
		})
	} else {
		data, _ = json.Marshal(struct {
			Scope                  PublishApplyScope
			Request                PublishApplyRequest
			ApplyLedgerID          string
			IdentityBindingSetHash string
			FrozenIdentities       FrozenCatalogIdentitySet
		}{
			Scope:                  scope,
			Request:                request,
			ApplyLedgerID:          applyLedgerID,
			IdentityBindingSetHash: identityBindingSetHash,
			FrozenIdentities:       frozen,
		})
	}
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func catalogPublishCommandInputHash(command CatalogPublishCommand) string {
	return catalogPublishInputHashWithIdentity(PublishApplyScope{}, command.legacyRequest(PublishApplyScope{}), command.ApplyLedgerID, command.IdentityBindingSetHash, command.FrozenIdentities)
}

func (prepared *PreparedCatalogPublish) catalogScope() CatalogScope {
	if prepared == nil {
		return CatalogScope{}
	}
	return CatalogScope{
		TenantID: prepared.scope.TenantID,
		StoreID:  prepared.scope.StoreID,
		OutletID: prepared.scope.OutletID,
	}
}

func (transaction *CatalogPublishTransaction) beginStage(
	prepared *PreparedCatalogPublish,
	from catalogPublishStage,
	to catalogPublishStage,
) error {
	if transaction == nil || transaction.identity == nil || prepared == nil ||
		prepared.lifecycle == nil ||
		prepared.owner != transaction.identity ||
		prepared.inputHash != catalogPublishInputHashWithIdentity(prepared.scope, prepared.request, prepared.applyLedgerID, prepared.identityBindingSetHash, prepared.frozenIdentities) ||
		!prepared.lifecycle.stage.CompareAndSwap(uint32(from), uint32(to)) {
		return ErrCatalogPublishInvalidStage
	}
	return nil
}

func completeCatalogPublishStage(
	prepared *PreparedCatalogPublish,
	from catalogPublishStage,
	to catalogPublishStage,
) {
	if prepared != nil && prepared.lifecycle != nil {
		prepared.lifecycle.stage.CompareAndSwap(uint32(from), uint32(to))
	}
}

func frozenIdentityRowsDigest(set FrozenCatalogIdentitySet) string {
	rows := append([]FrozenCatalogIdentityRow(nil), set.Rows...)
	sort.Slice(rows, func(left, right int) bool { return rows[left].BindingID < rows[right].BindingID })
	parts := make([]string, 0, len(rows)*20)
	for _, row := range rows {
		parts = append(parts, row.BindingID, row.BindingHash, fmt.Sprintf("%d", row.BindingVersion), row.ApprovedRowHash)
		parts = append(parts, canonicalEntityFields(row.Category)...)
		parts = append(parts, canonicalEntityFields(row.Product)...)
		parts = append(parts, canonicalEntityFields(row.Listing)...)
		parts = append(parts, canonicalEntityFields(row.Stock)...)
	}
	return stateHash("zapna.catalog.identity.frozen-rows.v1", parts...)
}

func (transaction *CatalogPublishTransaction) RecheckFrozenIdentities(ctx context.Context, prepared *PreparedCatalogPublish) (*ApplyIdentityVerification, error) {
	if transaction == nil || transaction.identity == nil || prepared == nil || prepared.owner != transaction.identity || prepared.lifecycle == nil || prepared.lifecycle.stage.Load() != uint32(catalogPublishStagePrepared) {
		return nil, ErrCatalogPublishInvalidStage
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	set := prepared.frozenIdentities
	if prepared.applyLedgerID == "" {
		return nil, ErrCatalogPublishInvalidStage
	}
	if prepared.identityBindingSetHash == "" || prepared.identityBindingSetHash != set.IdentityBindingSetHash {
		return nil, ErrCatalogPublishInvalidStage
	}
	if err := validateFrozenIdentityRowsAgainstPublishRows(set, prepared.request.Rows); err != nil {
		return nil, err
	}
	queries, ok := transaction.queries.(catalogPublishIdentityRecheckQueries)
	if !ok {
		return nil, ErrCatalogPublishInvalidStage
	}
	scope := prepared.catalogScope()
	if err := transaction.queries.LockCatalogPublishScope(ctx, scope); err != nil {
		return nil, err
	}
	categoryIDs, productIDs, listingIDs, stockIDs := frozenIdentityIDs(set)
	categories, err := queries.LockCatalogCategories(ctx, coredb.LockCatalogCategoriesParams{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, CategoryIDs: categoryIDs})
	if err != nil {
		return nil, err
	}
	products, err := queries.LockCatalogProducts(ctx, coredb.LockCatalogProductsParams{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, ProductIDs: productIDs})
	if err != nil {
		return nil, err
	}
	listings, err := queries.LockCatalogListings(ctx, coredb.LockCatalogListingsParams{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, ListingIDs: listingIDs})
	if err != nil {
		return nil, err
	}
	stocks, err := queries.LockCatalogStockSnapshots(ctx, coredb.LockCatalogStockSnapshotsParams{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, StockSnapshotIDs: stockIDs})
	if err != nil {
		return nil, err
	}
	categoryByID := make(map[string]coredb.CatalogCategory, len(categories))
	for _, row := range categories {
		categoryByID[row.CategoryID] = row
	}
	productByID := make(map[string]coredb.CatalogProduct, len(products))
	for _, row := range products {
		productByID[row.ProductID] = row
	}
	listingByID := make(map[string]coredb.CatalogListing, len(listings))
	for _, row := range listings {
		listingByID[row.ListingID] = row
	}
	stockByID := make(map[string]coredb.StockSnapshot, len(stocks))
	for _, row := range stocks {
		stockByID[row.StockSnapshotID] = row
	}
	for _, frozen := range set.Rows {
		if err := verifyFrozenEntity(frozen.Category, categoryByID, func(row coredb.CatalogCategory) string { return categoryIdentityStateHash(row) }); err != nil {
			return nil, err
		}
		if err := verifyFrozenEntity(frozen.Product, productByID, func(row coredb.CatalogProduct) string { return productIdentityStateHash(row) }); err != nil {
			return nil, err
		}
		if err := verifyFrozenEntity(frozen.Listing, listingByID, func(row coredb.CatalogListing) string { return listingIdentityStateHash(row) }); err != nil {
			return nil, err
		}
		if err := verifyFrozenEntity(frozen.Stock, stockByID, func(row coredb.StockSnapshot) string { return stockIdentityStateHash(row) }); err != nil {
			return nil, err
		}
		if row, exists := categoryByID[frozen.Category.EntityID]; exists && frozen.Category.Disposition == CatalogIdentityExisting {
			if err := verifyFrozenCatalogName(frozen.Category, row.DisplayName); err != nil {
				return nil, err
			}
		}
		if row, exists := productByID[frozen.Product.EntityID]; exists && frozen.Product.Disposition == CatalogIdentityExisting {
			if err := verifyFrozenCatalogName(frozen.Product, row.DisplayName); err != nil {
				return nil, err
			}
		}
		if row, exists := listingByID[frozen.Listing.EntityID]; exists && (row.ProductID != frozen.Product.EntityID || row.CategoryID != frozen.Category.EntityID) {
			return nil, ErrCatalogPublishInvalidStage
		}
		if row, exists := stockByID[frozen.Stock.EntityID]; exists && row.ListingID != frozen.Listing.EntityID {
			return nil, ErrCatalogPublishInvalidStage
		}
	}
	return &ApplyIdentityVerification{owner: transaction.identity, inputHash: prepared.inputHash, scopeDigest: identityScopeDigest(scope), setHash: prepared.identityBindingSetHash, rowsDigest: frozenIdentityRowsDigest(set)}, nil
}

func frozenIdentityIDs(set FrozenCatalogIdentitySet) (categories, products, listings, stocks []string) {
	for _, row := range set.Rows {
		if strings.TrimSpace(row.Category.EntityID) != "" {
			categories = append(categories, row.Category.EntityID)
		}
		if strings.TrimSpace(row.Product.EntityID) != "" {
			products = append(products, row.Product.EntityID)
		}
		if strings.TrimSpace(row.Listing.EntityID) != "" {
			listings = append(listings, row.Listing.EntityID)
		}
		if strings.TrimSpace(row.Stock.EntityID) != "" {
			stocks = append(stocks, row.Stock.EntityID)
		}
	}
	return sortedUniqueStrings(categories), sortedUniqueStrings(products), sortedUniqueStrings(listings), sortedUniqueStrings(stocks)
}

func verifyFrozenEntity[T any](frozen CatalogResolvedEntity, current map[string]T, state func(T) string) error {
	_, exists := current[frozen.EntityID]
	if frozen.Disposition == CatalogIdentityCreateNew {
		if exists {
			return ErrCatalogPublishInvalidStage
		}
		return nil
	}
	if !exists {
		return ErrCatalogPublishInvalidStage
	}
	if state(current[frozen.EntityID]) != frozen.ExpectedStateHash {
		return ErrCatalogPublishInvalidStage
	}
	return nil
}

func verifyFrozenCatalogName(frozen CatalogResolvedEntity, currentName string) error {
	if strings.TrimSpace(frozen.ApprovedName) == "" {
		return ErrCatalogPublishInvalidStage
	}
	switch frozen.RenameIntent {
	case CatalogRenamePreserve:
		if currentName != frozen.ApprovedName {
			return ErrCatalogPublishInvalidStage
		}
	case CatalogRenameToApprovedDisplay:
		if currentName == frozen.ApprovedName {
			return ErrCatalogPublishInvalidStage
		}
	default:
		return ErrCatalogPublishInvalidStage
	}
	return nil
}

// RecheckLegacyPublishIdentities returns the explicit proof token required by
// ApplyCatalog for the compatibility path. Legacy commands are intentionally
// unlinked (no apply-ledger coordinate and no frozen identity facts).
func (transaction *CatalogPublishTransaction) RecheckLegacyPublishIdentities(
	ctx context.Context,
	prepared *PreparedCatalogPublish,
) (*ApplyIdentityVerification, error) {
	if transaction == nil || transaction.identity == nil || prepared == nil ||
		prepared.owner != transaction.identity || prepared.lifecycle == nil ||
		prepared.lifecycle.stage.Load() != uint32(catalogPublishStagePrepared) ||
		prepared.applyLedgerID != "" || prepared.identityBindingSetHash != "" || len(prepared.frozenIdentities.Rows) != 0 {
		return nil, ErrCatalogPublishInvalidStage
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &ApplyIdentityVerification{
		owner:       transaction.identity,
		inputHash:   prepared.inputHash,
		scopeDigest: identityScopeDigest(prepared.catalogScope()),
		rowsDigest:  frozenIdentityRowsDigest(prepared.frozenIdentities),
	}, nil
}

func (transaction *CatalogPublishTransaction) ApplyCatalog(
	ctx context.Context,
	prepared *PreparedCatalogPublish,
	verification *ApplyIdentityVerification,
) (err error) {
	if transaction == nil || transaction.identity == nil || prepared == nil || verification == nil ||
		verification.owner != transaction.identity || verification.consumed ||
		verification.inputHash != prepared.inputHash ||
		verification.scopeDigest != identityScopeDigest(prepared.catalogScope()) ||
		verification.rowsDigest != frozenIdentityRowsDigest(prepared.frozenIdentities) {
		return ErrCatalogPublishInvalidStage
	}
	if prepared.applyLedgerID == "" {
		if prepared.identityBindingSetHash != "" || len(prepared.frozenIdentities.Rows) != 0 || verification.setHash != "" {
			return ErrCatalogPublishInvalidStage
		}
	} else if prepared.identityBindingSetHash == "" || verification.setHash != prepared.identityBindingSetHash {
		return ErrCatalogPublishInvalidStage
	}
	if err := transaction.beginStage(prepared, catalogPublishStagePrepared, catalogPublishStageApplying); err != nil {
		return err
	}
	verification.consumed = true
	defer func() {
		if err != nil {
			completeCatalogPublishStage(prepared, catalogPublishStageApplying, catalogPublishStageFailed)
		}
	}()
	scope := prepared.catalogScope()
	queries := transaction.queries

	for _, category := range prepared.params.categories {
		exists, err := queries.CatalogPublishEntityExists(ctx, scope, PublishEntityCategory, category.CategoryID)
		if err != nil {
			return err
		}
		prepared.lifecycle.mutationCounts.add(PublishEntityCategory, exists)
		if _, err := queries.UpsertCatalogCategory(ctx, category); err != nil {
			return err
		}
	}
	productCompatibilityChanged := make(map[string]bool, len(prepared.params.products))
	for _, product := range prepared.params.products {
		prior, exists := prepared.productsBefore[product.ProductID]
		prepared.lifecycle.mutationCounts.add(PublishEntityProduct, exists)
		productCompatibilityChanged[product.ProductID] = exists && publishProductCompatibilityChanged(prior, product)
		if _, err := queries.UpsertCatalogProduct(ctx, product); err != nil {
			return err
		}
	}
	for _, listing := range prepared.params.listings {
		_, exists := prepared.listingsBefore[listing.ListingID]
		prepared.lifecycle.mutationCounts.add(PublishEntityListing, exists)
		listing.ForceVisibleVersionBump = productCompatibilityChanged[listing.ProductID]
		if _, err := queries.UpsertCatalogListing(ctx, listing); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return errPublishStaleVersion
			}
			return err
		}
	}
	inputListingIDs := make(map[string]struct{}, len(prepared.params.listings))
	for _, listing := range prepared.params.listings {
		inputListingIDs[listing.ListingID] = struct{}{}
	}
	siblingsByProduct := publishNonInputSiblingsByProduct(prepared.siblings, inputListingIDs)
	for _, productID := range publishProductIDs(prepared.params.products) {
		if !productCompatibilityChanged[productID] {
			continue
		}
		siblingIDs := siblingsByProduct[productID]
		if len(siblingIDs) == 0 {
			continue
		}
		expectedVersions := make([]int64, len(siblingIDs))
		for index, listingID := range siblingIDs {
			prior, ok := prepared.listingsBefore[listingID]
			if !ok {
				return errPublishStaleVersion
			}
			expectedVersions[index] = prior.Version
		}
		updated, err := queries.UpdateCatalogSiblingListingsForProductCompatibility(ctx, coredb.UpdateCatalogSiblingListingsForProductCompatibilityParams{
			ListingIDs:       siblingIDs,
			ExpectedVersions: expectedVersions,
			TenantID:         scope.TenantID,
			StoreID:          scope.StoreID,
			OutletID:         scope.OutletID,
			ProductID:        productID,
		})
		if err != nil {
			return err
		}
		if len(updated) != len(siblingIDs) {
			return errPublishStaleVersion
		}
		listingFanoutUpdated, err := checkedListingFanoutCount(
			prepared.lifecycle.mutationCounts.listingFanoutUpdated,
			len(updated),
		)
		if err != nil {
			return err
		}
		prepared.lifecycle.mutationCounts.listingFanoutUpdated = listingFanoutUpdated
	}
	for _, stock := range prepared.params.stocks {
		exists, err := queries.CatalogPublishEntityExists(ctx, scope, PublishEntityStock, stock.ListingID)
		if err != nil {
			return err
		}
		prepared.stockExisted[stock.ListingID] = exists
		prepared.lifecycle.mutationCounts.add(PublishEntityStock, exists)
		var current coredb.StockSnapshot
		if exists {
			current, err = queries.ReadCatalogStockProjection(ctx, scope, stock.ListingID)
		} else {
			bootstrap := stock
			bootstrap.QuantityAvailable = "0.000"
			bootstrap.StockState = string(StockStateUnknown)
			bootstrap.SourceImportRunID = catalogStockBootstrapSourceImportRunID
			bootstrap.FreshnessAt = catalogStockBootstrapFreshness
			bootstrap.Version = 1
			current, err = queries.UpsertStockSnapshot(ctx, bootstrap)
		}
		if err != nil {
			return err
		}
		if current.TenantID != scope.TenantID ||
			current.StoreID != scope.StoreID ||
			current.OutletID != scope.OutletID ||
			current.StockSnapshotID != stock.StockSnapshotID ||
			current.ListingID != stock.ListingID ||
			current.Version != stock.Version ||
			!knownStockState(StockState(current.StockState)) {
			return errPublishStaleVersion
		}
		prepared.stockBefore[stock.ListingID] = current
	}
	completeCatalogPublishStage(prepared, catalogPublishStageApplying, catalogPublishStageCatalogApplied)
	return nil
}

func checkedListingFanoutCount(current int32, added int) (int32, error) {
	if current < 0 || added < 0 || int64(added) > int64(math.MaxInt32)-int64(current) {
		return 0, ErrCatalogPublishProjectionMismatch
	}
	total := int64(current) + int64(added)
	return int32(total), nil // #nosec G115 -- total is explicitly bounded to the signed int32 persistence range.
}

// StockRebaseInputs returns a defensive copy of the protected stock facts only
// while the prepared operation is transaction-bound and awaiting finalization.
func (transaction *CatalogPublishTransaction) StockRebaseInputs(
	prepared *PreparedCatalogPublish,
) ([]CatalogStockRebaseInput, error) {
	if transaction == nil || transaction.identity == nil || prepared == nil ||
		prepared.lifecycle == nil ||
		prepared.owner != transaction.identity ||
		prepared.inputHash != catalogPublishInputHashWithIdentity(prepared.scope, prepared.request, prepared.applyLedgerID, prepared.identityBindingSetHash, prepared.frozenIdentities) ||
		prepared.lifecycle.stage.Load() != uint32(catalogPublishStageCatalogApplied) ||
		len(prepared.stockBefore) != len(prepared.params.stocks) {
		return nil, ErrCatalogPublishInvalidStage
	}
	inputs := make([]CatalogStockRebaseInput, 0, len(prepared.params.stocks))
	for _, stock := range prepared.params.stocks {
		current, ok := prepared.stockBefore[stock.ListingID]
		if !ok {
			return nil, ErrCatalogPublishInvalidStage
		}
		inputs = append(inputs, CatalogStockRebaseInput{
			ListingID:               stock.ListingID,
			StockSnapshotID:         stock.StockSnapshotID,
			ImportedQuantity:        stock.QuantityAvailable,
			SourceImportRunID:       stock.SourceImportRunID,
			SourceObservedAt:        stock.FreshnessAt,
			ExpectedSnapshotVersion: current.Version,
			ExpectedSnapshotState:   current.StockState,
		})
	}
	sort.Slice(inputs, func(left, right int) bool {
		return inputs[left].ListingID < inputs[right].ListingID
	})
	for index := 1; index < len(inputs); index++ {
		if inputs[index-1].ListingID == inputs[index].ListingID {
			return nil, ErrCatalogPublishInvalidStage
		}
	}
	return inputs, nil
}

func (transaction *CatalogPublishTransaction) applyLegacyStockProjection(
	ctx context.Context,
	prepared *PreparedCatalogPublish,
) (CatalogStockProjectionVerification, error) {
	if err := transaction.beginStage(
		prepared,
		catalogPublishStageCatalogApplied,
		catalogPublishStageLegacyProjecting,
	); err != nil {
		return CatalogStockProjectionVerification{}, ErrCatalogPublishInvalidStage
	}
	if prepared.lifecycle.legacyProjectionUsed {
		completeCatalogPublishStage(prepared, catalogPublishStageLegacyProjecting, catalogPublishStageCatalogApplied)
		return CatalogStockProjectionVerification{}, ErrCatalogPublishInvalidStage
	}
	defer func() {
		if prepared.lifecycle.stage.Load() == uint32(catalogPublishStageLegacyProjecting) {
			completeCatalogPublishStage(prepared, catalogPublishStageLegacyProjecting, catalogPublishStageFailed)
		}
	}()
	results := make([]CatalogStockProjectionResult, 0, len(prepared.params.stocks))
	for _, stock := range prepared.params.stocks {
		var (
			projected coredb.StockSnapshot
			err       error
		)
		if prepared.stockExisted[stock.ListingID] {
			projected, err = transaction.queries.UpsertStockSnapshot(ctx, stock)
		} else {
			projected, err = transaction.queries.ReplaceCatalogBootstrapStockSnapshot(ctx, stock)
		}
		if err != nil {
			return CatalogStockProjectionVerification{}, err
		}
		results = append(results, catalogStockProjectionResult(projected))
	}
	verification, err := NewCatalogStockProjectionVerification(prepared.catalogScope(), results)
	if err != nil {
		return CatalogStockProjectionVerification{}, err
	}
	prepared.lifecycle.legacyProjectionUsed = true
	completeCatalogPublishStage(prepared, catalogPublishStageLegacyProjecting, catalogPublishStageCatalogApplied)
	return verification, nil
}

func CatalogStockSourceFactDigest(sourceImportRunID string, freshnessAt time.Time) string {
	return publishSafeHash(strings.TrimSpace(sourceImportRunID) + "\x00" + freshnessAt.UTC().Format(time.RFC3339Nano))
}

func catalogStockProjectionResult(snapshot coredb.StockSnapshot) CatalogStockProjectionResult {
	return CatalogStockProjectionResult{
		ListingID:          snapshot.ListingID,
		ExpectedVersion:    snapshot.Version,
		ExpectedQuantity:   snapshot.QuantityAvailable,
		ExpectedStockState: snapshot.StockState,
		SourceFactDigest:   CatalogStockSourceFactDigest(snapshot.SourceImportRunID, snapshot.FreshnessAt),
	}
}

func NewCatalogStockProjectionVerification(
	scope CatalogScope,
	results []CatalogStockProjectionResult,
) (CatalogStockProjectionVerification, error) {
	scope = CatalogScope{
		TenantID: strings.TrimSpace(scope.TenantID),
		StoreID:  strings.TrimSpace(scope.StoreID),
		OutletID: strings.TrimSpace(scope.OutletID),
	}
	if !api.IsUUID(scope.TenantID) || !api.IsUUID(scope.StoreID) || !api.IsUUID(scope.OutletID) ||
		scope.TenantID == coredb.PlatformTenantID || results == nil {
		return CatalogStockProjectionVerification{}, ErrCatalogPublishProjectionMismatch
	}
	normalized := append([]CatalogStockProjectionResult(nil), results...)
	for index := range normalized {
		normalized[index].ListingID = strings.TrimSpace(normalized[index].ListingID)
		normalized[index].ExpectedQuantity = strings.TrimSpace(normalized[index].ExpectedQuantity)
		normalized[index].ExpectedStockState = strings.TrimSpace(normalized[index].ExpectedStockState)
		normalized[index].SourceFactDigest = strings.TrimSpace(normalized[index].SourceFactDigest)
		if !api.IsUUID(normalized[index].ListingID) || normalized[index].ExpectedVersion <= 0 ||
			!knownStockState(StockState(normalized[index].ExpectedStockState)) ||
			!publishSafeHashPattern.MatchString(normalized[index].SourceFactDigest) {
			return CatalogStockProjectionVerification{}, ErrCatalogPublishProjectionMismatch
		}
		if _, err := ParseQuantity(normalized[index].ExpectedQuantity); err != nil {
			return CatalogStockProjectionVerification{}, ErrCatalogPublishProjectionMismatch
		}
	}
	sort.Slice(normalized, func(left, right int) bool {
		return normalized[left].ListingID < normalized[right].ListingID
	})
	for index := 1; index < len(normalized); index++ {
		if normalized[index-1].ListingID == normalized[index].ListingID {
			return CatalogStockProjectionVerification{}, ErrCatalogPublishProjectionMismatch
		}
	}
	return CatalogStockProjectionVerification{scope: scope, results: normalized, valid: true}, nil
}

func (transaction *CatalogPublishTransaction) Finalize(
	ctx context.Context,
	prepared *PreparedCatalogPublish,
	verification CatalogStockProjectionVerification,
) (response PublishApplyResponse, err error) {
	if err := transaction.beginStage(prepared, catalogPublishStageCatalogApplied, catalogPublishStageFinalizing); err != nil {
		return PublishApplyResponse{}, err
	}
	defer func() {
		if err != nil {
			completeCatalogPublishStage(prepared, catalogPublishStageFinalizing, catalogPublishStageFailed)
		}
	}()
	scope := prepared.catalogScope()
	if !verification.valid || !sameScope(scope, verification.scope) ||
		len(verification.results) != len(prepared.params.stocks) {
		return PublishApplyResponse{}, ErrCatalogPublishProjectionMismatch
	}
	resultsByListing := make(map[string]CatalogStockProjectionResult, len(verification.results))
	for _, result := range verification.results {
		resultsByListing[result.ListingID] = result
	}
	for _, expected := range prepared.params.stocks {
		result, ok := resultsByListing[expected.ListingID]
		if !ok {
			return PublishApplyResponse{}, ErrCatalogPublishProjectionMismatch
		}
		persisted, err := transaction.queries.ReadCatalogStockProjection(ctx, scope, expected.ListingID)
		if err != nil {
			return PublishApplyResponse{}, fmt.Errorf("%w: %v", ErrCatalogPublishProjectionMismatch, err)
		}
		expectedQuantity, expectedErr := ParseQuantity(result.ExpectedQuantity)
		persistedQuantity, persistedErr := ParseQuantity(persisted.QuantityAvailable)
		if expectedErr != nil || persistedErr != nil ||
			expectedQuantity.milliUnits != persistedQuantity.milliUnits ||
			persisted.Version != result.ExpectedVersion ||
			persisted.StockState != result.ExpectedStockState ||
			isCatalogStockBootstrap(persisted) ||
			result.SourceFactDigest != CatalogStockSourceFactDigest(expected.SourceImportRunID, expected.FreshnessAt) ||
			CatalogStockSourceFactDigest(persisted.SourceImportRunID, persisted.FreshnessAt) != result.SourceFactDigest {
			return PublishApplyResponse{}, ErrCatalogPublishProjectionMismatch
		}
	}
	afterHash, err := transaction.queries.ReadCatalogPublishStateHash(ctx, scope)
	if err != nil {
		return PublishApplyResponse{}, err
	}
	classification := PublishClassificationApplied
	catalogPublishInputHash := ""
	if prepared.applyLedgerID != "" {
		catalogPublishInputHash = prepared.inputHash
	}
	if _, err := transaction.queries.InsertCatalogPublishLedger(ctx, publishLedgerParams(
		prepared.scope,
		prepared.request,
		prepared.ledgerID,
		classification,
		prepared.rowCounts,
		prepared.lifecycle.mutationCounts,
		prepared.beforeHash,
		afterHash,
		prepared.applyLedgerID,
		prepared.identityBindingSetHash,
		catalogPublishInputHash,
	)); err != nil {
		return PublishApplyResponse{}, err
	}
	auditEntry := publishAcceptedAuditEntry(
		prepared.scope,
		prepared.request,
		prepared.ledgerID,
		classification,
		prepared.rowCounts,
		prepared.lifecycle.mutationCounts,
		prepared.beforeHash,
		afterHash,
		transaction.auditNow().UTC(),
	)
	if err := transaction.queries.AppendAudit(ctx, auditEntry); err != nil {
		return PublishApplyResponse{}, err
	}
	completeCatalogPublishStage(prepared, catalogPublishStageFinalizing, catalogPublishStageFinalized)
	return PublishApplyResponse{
		PublishLedgerID:        prepared.ledgerID,
		SourceImportRunID:      prepared.request.SourceImportRunID,
		Classification:         classification,
		IdentityBindingSetHash: prepared.identityBindingSetHash,
		BeforeHash:             prepared.beforeHash,
		AfterHash:              afterHash,
		RowCounts:              prepared.rowCounts,
		MutationCounts:         prepared.lifecycle.mutationCounts,
		Warnings:               append([]PublishApplyWarning(nil), prepared.warnings...),
		AppliedAt:              prepared.appliedAt.Format(time.RFC3339),
	}, nil
}

func isCatalogStockBootstrap(snapshot coredb.StockSnapshot) bool {
	return snapshot.QuantityAvailable == "0.000" &&
		snapshot.StockState == string(StockStateUnknown) &&
		snapshot.SourceImportRunID == catalogStockBootstrapSourceImportRunID &&
		snapshot.FreshnessAt.Equal(catalogStockBootstrapFreshness) &&
		snapshot.Version == 1
}
