package catalog

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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
	Scope                PublishApplyScope
	SourceImportRunID    string
	ApprovedEvidenceRef  string
	ApprovedEvidenceHash string
	ApprovedByActorID    string
	ApprovedAt           time.Time
	ReceiptKeyHash       string
	ApplyLedgerID        string
	Rows                 []PublishApplyRow
}

// CatalogPublishTransaction is a narrow catalog capability bound to one
// caller-owned transaction. It cannot start, commit, or roll back a transaction.
type CatalogPublishTransaction struct {
	queries     PublishApplyQueries
	now         func() time.Time
	auditNow    func() time.Time
	newLedgerID func() string
	identity    *catalogPublishTransactionIdentity
}

type catalogPublishTransactionIdentity struct {
	_ byte
}

// PreparedCatalogPublish is an opaque, single-use catalog operation bound to
// the transaction that prepared it.
type PreparedCatalogPublish struct {
	owner          *catalogPublishTransactionIdentity
	lifecycle      *catalogPublishLifecycle
	inputHash      string
	applyLedgerID  string
	request        PublishApplyRequest
	scope          PublishApplyScope
	params         publishApplyParams
	beforeHash     string
	ledgerID       string
	appliedAt      time.Time
	rowCounts      PublishApplyRowCounts
	warnings       []PublishApplyWarning
	productsBefore map[string]coredb.CatalogProduct
	listingsBefore map[string]coredb.CatalogListing
	siblings       []coredb.CatalogProductSiblingListingID
	stockExisted   map[string]bool
	stockBefore    map[string]coredb.StockSnapshot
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
) *CatalogPublishTransaction {
	if now == nil {
		now = time.Now
	}
	if newLedgerID == nil {
		newLedgerID = newPublishLedgerID
	}
	return &CatalogPublishTransaction{
		queries:     queries,
		now:         now,
		auditNow:    now,
		newLedgerID: newLedgerID,
		identity:    &catalogPublishTransactionIdentity{},
	}
}

func catalogPublishCommandFromLegacy(scope PublishApplyScope, request PublishApplyRequest) CatalogPublishCommand {
	return CatalogPublishCommand{
		Scope:                scope,
		SourceImportRunID:    request.SourceImportRunID,
		ApprovedEvidenceRef:  request.ApprovedEvidenceRef,
		ApprovedEvidenceHash: request.ApprovedEvidenceHash,
		ApprovedByActorID:    request.ApprovedByActorID,
		ApprovedAt:           request.ApprovedAt,
		ReceiptKeyHash:       request.IdempotencyKeyHash,
		Rows:                 clonePublishApplyRows(request.Rows),
	}
}

func (command CatalogPublishCommand) legacyRequest() PublishApplyRequest {
	return PublishApplyRequest{
		StoreID:              command.Scope.StoreID,
		OutletID:             command.Scope.OutletID,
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

func (transaction *CatalogPublishTransaction) Prepare(
	ctx context.Context,
	command CatalogPublishCommand,
) (*PreparedCatalogPublish, error) {
	if transaction == nil || transaction.queries == nil || transaction.identity == nil {
		return nil, fmt.Errorf("%w: transaction unavailable", ErrCatalogPublishInvalidStage)
	}
	scope, code := validatePublishApplyScope(command.Scope)
	if code != "" {
		return nil, fmt.Errorf("%w: scope %s", ErrCatalogPublishInvalidStage, code)
	}
	command.Scope = scope
	command.ApplyLedgerID = strings.TrimSpace(command.ApplyLedgerID)
	if command.ApplyLedgerID != "" && !api.IsUUID(command.ApplyLedgerID) {
		return nil, fmt.Errorf("%w: invalid apply ledger id", ErrCatalogPublishInvalidStage)
	}
	request := command.legacyRequest()
	for index := range request.Rows {
		normalizePublishApplyRow(&request.Rows[index])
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
		owner:          transaction.identity,
		lifecycle:      &catalogPublishLifecycle{},
		inputHash:      catalogPublishInputHash(scope, request, command.ApplyLedgerID),
		applyLedgerID:  command.ApplyLedgerID,
		request:        request,
		scope:          scope,
		params:         params,
		beforeHash:     beforeHash,
		ledgerID:       ledgerID,
		appliedAt:      transaction.now().UTC(),
		rowCounts:      rowCounts,
		warnings:       publishApplyWarnings(params.products),
		productsBefore: productsBefore,
		listingsBefore: listingsBefore,
		siblings:       append([]coredb.CatalogProductSiblingListingID(nil), siblings...),
		stockExisted:   make(map[string]bool, len(params.stocks)),
		stockBefore:    make(map[string]coredb.StockSnapshot, len(params.stocks)),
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
	applyLedgerID = strings.TrimSpace(applyLedgerID)
	var data []byte
	if applyLedgerID == "" {
		data, _ = json.Marshal(struct {
			Scope   PublishApplyScope
			Request PublishApplyRequest
		}{
			Scope:   scope,
			Request: request,
		})
	} else {
		data, _ = json.Marshal(struct {
			Scope         PublishApplyScope
			Request       PublishApplyRequest
			ApplyLedgerID string
		}{
			Scope:         scope,
			Request:       request,
			ApplyLedgerID: applyLedgerID,
		})
	}
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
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
		prepared.inputHash != catalogPublishInputHash(prepared.scope, prepared.request, prepared.applyLedgerID) ||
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

func (transaction *CatalogPublishTransaction) ApplyCatalog(
	ctx context.Context,
	prepared *PreparedCatalogPublish,
) (err error) {
	if err := transaction.beginStage(prepared, catalogPublishStagePrepared, catalogPublishStageApplying); err != nil {
		return err
	}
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
		prepared.lifecycle.mutationCounts.listingFanoutUpdated += int32(len(updated))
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

// StockRebaseInputs returns a defensive copy of the protected stock facts only
// while the prepared operation is transaction-bound and awaiting finalization.
func (transaction *CatalogPublishTransaction) StockRebaseInputs(
	prepared *PreparedCatalogPublish,
) ([]CatalogStockRebaseInput, error) {
	if transaction == nil || transaction.identity == nil || prepared == nil ||
		prepared.lifecycle == nil ||
		prepared.owner != transaction.identity ||
		prepared.inputHash != catalogPublishInputHash(prepared.scope, prepared.request, prepared.applyLedgerID) ||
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
		PublishLedgerID:   prepared.ledgerID,
		SourceImportRunID: prepared.request.SourceImportRunID,
		Classification:    classification,
		BeforeHash:        prepared.beforeHash,
		AfterHash:         afterHash,
		RowCounts:         prepared.rowCounts,
		MutationCounts:    prepared.lifecycle.mutationCounts,
		Warnings:          append([]PublishApplyWarning(nil), prepared.warnings...),
		AppliedAt:         prepared.appliedAt.Format(time.RFC3339),
	}, nil
}

func isCatalogStockBootstrap(snapshot coredb.StockSnapshot) bool {
	return snapshot.QuantityAvailable == "0.000" &&
		snapshot.StockState == string(StockStateUnknown) &&
		snapshot.SourceImportRunID == catalogStockBootstrapSourceImportRunID &&
		snapshot.FreshnessAt.Equal(catalogStockBootstrapFreshness) &&
		snapshot.Version == 1
}
