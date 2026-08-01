package catalog

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/google/uuid"
	coredb "github.com/zapna/core/internal/db"
)

const maxPublishedConfirmationCount = int64(1<<31 - 1)

const (
	PublishedConfirmationMethod      = "GET"
	PublishedConfirmationPath        = "/v1/operator/imports/{import_run_id}/published-confirmation"
	PublishedConfirmationOperationID = "getOperatorImportPublishedConfirmation"
	PublishedConfirmationCapability  = "catalog.import.run.read"
	PublishedConfirmationGuard       = GuardPublishedReadsEnabled
)

var (
	// These errors are deliberately safe for transport mapping. They contain no
	// run, tenant, actor, source, or recovery details.
	ErrPublishedConfirmationNotFound        = errors.New("object.not_found")
	ErrPublishedConfirmationDependency      = errors.New("system.dependency_unready")
	ErrPublishedConfirmationFeatureDisabled = errors.New("catalog.feature_disabled")
)

type PublishedConfirmationImportRunState string

const (
	ConfirmationImportRunCreated          PublishedConfirmationImportRunState = "created"
	ConfirmationImportRunValidating       PublishedConfirmationImportRunState = "validating"
	ConfirmationImportRunPreviewReady     PublishedConfirmationImportRunState = "preview_ready"
	ConfirmationImportRunReviewInProgress PublishedConfirmationImportRunState = "review_in_progress"
	ConfirmationImportRunApproved         PublishedConfirmationImportRunState = "approved"
	ConfirmationImportRunApplying         PublishedConfirmationImportRunState = "applying"
	ConfirmationImportRunApplied          PublishedConfirmationImportRunState = "applied"
	ConfirmationImportRunValidationFailed PublishedConfirmationImportRunState = "validation_failed"
	ConfirmationImportRunApprovalRevoked  PublishedConfirmationImportRunState = "approval_revoked"
	ConfirmationImportRunApplyFailed      PublishedConfirmationImportRunState = "apply_failed"
	ConfirmationImportRunRepairRequired   PublishedConfirmationImportRunState = "repair_required"
	ConfirmationImportRunCancelled        PublishedConfirmationImportRunState = "cancelled"
	ConfirmationImportRunSuperseded       PublishedConfirmationImportRunState = "superseded"
)

type PublishedConfirmationApplyState string

const (
	ConfirmationApplyPending         PublishedConfirmationApplyState = "pending"
	ConfirmationApplyApprovalRevoked PublishedConfirmationApplyState = "approval_revoked"
	ConfirmationApplyApplied         PublishedConfirmationApplyState = "applied"
	ConfirmationApplyFailed          PublishedConfirmationApplyState = "failed"
	ConfirmationApplyRepairRequired  PublishedConfirmationApplyState = "repair_required"
	ConfirmationApplyRolledForward   PublishedConfirmationApplyState = "rolled_forward"
)

type ConfirmationState string

const (
	ConfirmationStateNotApplied     ConfirmationState = "not_applied"
	ConfirmationStatePending        ConfirmationState = "pending"
	ConfirmationStateConfirmed      ConfirmationState = "confirmed"
	ConfirmationStateFailed         ConfirmationState = "failed"
	ConfirmationStateRepairRequired ConfirmationState = "repair_required"
)

type ProjectionState string

const (
	ProjectionStateNotObserved         ProjectionState = "not_observed"
	ProjectionStateCurrent             ProjectionState = "current"
	ProjectionStatePartiallySuperseded ProjectionState = "partially_superseded"
	ProjectionStateSuperseded          ProjectionState = "superseded"
)

// CatalogPublishedImportConfirmationEnvelope is the product-owned summary
// consumed by the later V2-050 transport composition. It intentionally has no
// raw hashes, source rows, actor data, provenance, or transport metadata.
type CatalogPublishedImportConfirmationEnvelope struct {
	ImportRunID            string                                      `json:"import_run_id"`
	ImportRunState         PublishedConfirmationImportRunState         `json:"import_run_state"`
	ApplyState             *PublishedConfirmationApplyState            `json:"apply_state,omitempty"`
	ConfirmationState      ConfirmationState                           `json:"confirmation_state"`
	ProjectionState        ProjectionState                             `json:"projection_state"`
	Version                uint64                                      `json:"version"`
	ApplyLedgerID          *string                                     `json:"apply_ledger_id,omitempty"`
	CatalogPublishLedgerID *string                                     `json:"catalog_publish_ledger_id,omitempty"`
	Counts                 *CatalogPublishedImportConfirmationCounts   `json:"counts,omitempty"`
	Problems               []CatalogPublishedImportConfirmationProblem `json:"problems,omitempty"`
}

type CatalogPublishedImportConfirmationCounts struct {
	ApprovedRows              *int32 `json:"approved_rows,omitempty"`
	CreatedProducts           *int32 `json:"created_products,omitempty"`
	UpdatedListings           *int32 `json:"updated_listings,omitempty"`
	UpdatedStock              *int32 `json:"updated_stock,omitempty"`
	ExpectedPublishedListings *int32 `json:"expected_published_listings,omitempty"`
	ExpectedPublishedStock    *int32 `json:"expected_published_stock,omitempty"`
	ObservedCurrentListings   *int32 `json:"observed_current_listings,omitempty"`
	ObservedCurrentStock      *int32 `json:"observed_current_stock,omitempty"`
	StockRebaseExceptions     *int32 `json:"stock_rebase_exceptions,omitempty"`
}

type CatalogPublishedImportConfirmationProblem struct {
	Code string `json:"code"`
}

// ApplyOutcomeReadQuery is the V2-024-owned consumer query. The V2-025
// producer maps its reviewed ApplyOutcomeReadSession to this port in the
// later outer composition; catalog never imports catalogimport.
type ApplyOutcomeReadQuery struct {
	ImportRunID string
}

type ApplyOutcomeCounts struct {
	ApprovedRows          *int32
	CreatedProducts       *int32
	UpdatedListings       *int32
	UpdatedStock          *int32
	StockRebaseExceptions *int32
}

type ReceiptAgreementCounts struct {
	ApprovedRows         int32
	ProductCreated       int32
	ListingUpdated       int32
	ListingFanoutUpdated int32
	StockCreated         int32
	StockUpdated         int32
	PublishedListings    int32
	PublishedStock       int32
}

// ApplyOutcomeRead contains only the reviewed V2-025 durable facts needed by
// this reader. Hashes are accepted for agreement validation but never copied
// to the response.
type ApplyOutcomeRead struct {
	ImportRunID                    string
	ImportRunState                 string
	ImportRunVersion               uint64
	ApplyLedgerID                  *string
	ApplyState                     *string
	ApplyLedgerVersion             *uint64
	Counts                         *ApplyOutcomeCounts
	IdentityBindingSetHash         *string
	CatalogPublishRowsHash         *string
	CatalogPublishInputHash        *string
	ApplyBeforeHash                *string
	ApplyAfterHash                 *string
	CatalogPublishLedgerID         *string
	ReceiptClassification          *string
	ReceiptIdentityBindingSetHash  *string
	ReceiptCatalogPublishInputHash *string
	ReceiptBeforeHash              *string
	ReceiptAfterHash               *string
	ReceiptCounts                  *ReceiptAgreementCounts
}

type PublishedConfirmationApplyOutcomeReadSession interface {
	Read(context.Context, ApplyOutcomeReadQuery) (ApplyOutcomeRead, error)
}

type PublishedConfirmationApplyOutcomeReadBinder func(
	context.Context,
	coredb.Tx,
	PublishedReadScope,
) (PublishedConfirmationApplyOutcomeReadSession, error)

type PublishedConfirmationLineageQueries interface {
	CountPublishedSourceLineage(context.Context, coredb.CountPublishedSourceLineageParams) (coredb.PublishedSourceLineageCounts, error)
}

type PublishedConfirmationReadSession struct {
	outcome PublishedConfirmationApplyOutcomeReadSession
	queries PublishedConfirmationLineageQueries
	scope   PublishedReadScope
}

// BindPublishedConfirmationRead binds both readers to the caller-owned
// transaction. It starts no transaction and exposes no write capability.
// The guard snapshot is mandatory so composition cannot accidentally omit the
// existing published-read guard before any dependency lookup.
func BindPublishedConfirmationRead(
	ctx context.Context,
	tx coredb.Tx,
	scope PublishedReadScope,
	binder PublishedConfirmationApplyOutcomeReadBinder,
	guard CatalogGuardSnapshot,
) (*PublishedConfirmationReadSession, error) {
	if ctx == nil {
		return nil, ErrPublishedConfirmationDependency
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	normalized, err := normalizePublishedConfirmationScope(scope)
	if err != nil {
		return nil, err
	}
	decision := EvaluateGuard(GuardedActionPublishedRead, guard)
	if !decision.Allowed {
		return nil, ErrPublishedConfirmationFeatureDisabled
	}
	if tx == nil || binder == nil {
		return nil, ErrPublishedConfirmationDependency
	}
	outcome, err := binder(ctx, tx, normalized)
	if err != nil {
		return nil, normalizePublishedConfirmationError(ctx, err)
	}
	if outcome == nil {
		return nil, ErrPublishedConfirmationDependency
	}
	return &PublishedConfirmationReadSession{
		outcome: outcome,
		queries: coredb.NewV2024Queries(tx),
		scope:   normalized,
	}, nil
}

// BindPublishedConfirmationReadWithQueries is a narrow test/composition seam
// for a caller that already owns the exact V2-024 query adapter on tx.
func BindPublishedConfirmationReadWithQueries(
	ctx context.Context,
	tx coredb.Tx,
	scope PublishedReadScope,
	binder PublishedConfirmationApplyOutcomeReadBinder,
	queries PublishedConfirmationLineageQueries,
	guard CatalogGuardSnapshot,
) (*PublishedConfirmationReadSession, error) {
	if queries == nil {
		return nil, ErrPublishedConfirmationDependency
	}
	session, err := BindPublishedConfirmationRead(ctx, tx, scope, binder, guard)
	if err != nil {
		return nil, err
	}
	session.queries = queries
	return session, nil
}

// ReadPublishedImportConfirmation is the convenience operation for the later
// outer db.WithTenant composition. It never opens a nested tenant transaction.
func ReadPublishedImportConfirmation(
	ctx context.Context,
	tx coredb.Tx,
	scope PublishedReadScope,
	query ApplyOutcomeReadQuery,
	binder PublishedConfirmationApplyOutcomeReadBinder,
	guard CatalogGuardSnapshot,
) (CatalogPublishedImportConfirmationEnvelope, error) {
	session, err := BindPublishedConfirmationRead(ctx, tx, scope, binder, guard)
	if err != nil {
		return CatalogPublishedImportConfirmationEnvelope{}, err
	}
	return session.Read(ctx, query)
}

func (session *PublishedConfirmationReadSession) Read(
	ctx context.Context,
	query ApplyOutcomeReadQuery,
) (CatalogPublishedImportConfirmationEnvelope, error) {
	if ctx == nil {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	if err := ctx.Err(); err != nil {
		return CatalogPublishedImportConfirmationEnvelope{}, err
	}
	if session == nil || session.outcome == nil || session.queries == nil {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	runID, err := normalizeConfirmationUUID(query.ImportRunID)
	if err != nil {
		return CatalogPublishedImportConfirmationEnvelope{}, err
	}
	outcome, err := session.outcome.Read(ctx, ApplyOutcomeReadQuery{ImportRunID: runID})
	if err != nil {
		return CatalogPublishedImportConfirmationEnvelope{}, normalizePublishedConfirmationError(ctx, err)
	}
	if outcome.ImportRunID != runID {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	if outcome.ImportRunVersion == 0 {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	if !validApplyOutcomeFacts(outcome) {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	base := CatalogPublishedImportConfirmationEnvelope{
		ImportRunID:       runID,
		ImportRunState:    PublishedConfirmationImportRunState(outcome.ImportRunState),
		Version:           outcome.ImportRunVersion,
		ProjectionState:   ProjectionStateNotObserved,
		ConfirmationState: ConfirmationStateNotApplied,
	}

	state := PublishedConfirmationImportRunState(outcome.ImportRunState)
	switch state {
	case ConfirmationImportRunCreated, ConfirmationImportRunValidating,
		ConfirmationImportRunPreviewReady, ConfirmationImportRunReviewInProgress,
		ConfirmationImportRunValidationFailed, ConfirmationImportRunCancelled,
		ConfirmationImportRunSuperseded:
		if hasAnyOutcomeFacts(outcome) {
			return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
		}
		return base, nil
	case ConfirmationImportRunApprovalRevoked:
		if err := validateSelectedOutcome(outcome, ConfirmationApplyApprovalRevoked); err != nil {
			return CatalogPublishedImportConfirmationEnvelope{}, err
		}
		base.ApplyLedgerID = cloneString(outcome.ApplyLedgerID)
		applyState := PublishedConfirmationApplyState(*outcome.ApplyState)
		base.ApplyState = &applyState
		base.Counts = pendingCounts(outcome.Counts)
		return base, nil
	case ConfirmationImportRunApproved, ConfirmationImportRunApplying:
		if err := validateSelectedOutcome(outcome, ConfirmationApplyPending); err != nil {
			return CatalogPublishedImportConfirmationEnvelope{}, err
		}
		base.ApplyLedgerID = cloneString(outcome.ApplyLedgerID)
		applyState := PublishedConfirmationApplyState(*outcome.ApplyState)
		base.ApplyState = &applyState
		base.ConfirmationState = ConfirmationStatePending
		base.Counts = pendingCounts(outcome.Counts)
		return base, nil
	case ConfirmationImportRunApplied:
		return session.readApplied(ctx, base, outcome)
	case ConfirmationImportRunApplyFailed:
		return readFailureOutcome(base, outcome, ConfirmationApplyFailed, ConfirmationStateFailed)
	case ConfirmationImportRunRepairRequired:
		return readFailureOutcome(base, outcome, ConfirmationApplyRepairRequired, ConfirmationStateRepairRequired)
	default:
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
}

func (session *PublishedConfirmationReadSession) readApplied(
	ctx context.Context,
	base CatalogPublishedImportConfirmationEnvelope,
	outcome ApplyOutcomeRead,
) (CatalogPublishedImportConfirmationEnvelope, error) {
	if outcome.ApplyState == nil {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	applyState := PublishedConfirmationApplyState(*outcome.ApplyState)
	if applyState != ConfirmationApplyApplied && applyState != ConfirmationApplyRolledForward {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	if outcome.ApplyLedgerID == nil || outcome.CatalogPublishLedgerID == nil ||
		outcome.ReceiptClassification == nil || outcome.Counts == nil || outcome.ReceiptCounts == nil ||
		outcome.Counts.ApprovedRows == nil || outcome.Counts.CreatedProducts == nil ||
		outcome.Counts.UpdatedListings == nil || outcome.Counts.UpdatedStock == nil ||
		outcome.Counts.StockRebaseExceptions == nil ||
		outcome.IdentityBindingSetHash == nil || outcome.CatalogPublishRowsHash == nil ||
		outcome.CatalogPublishInputHash == nil || outcome.ApplyBeforeHash == nil || outcome.ApplyAfterHash == nil ||
		outcome.ReceiptBeforeHash == nil || outcome.ReceiptAfterHash == nil {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	classification := strings.ToLower(strings.TrimSpace(*outcome.ReceiptClassification))
	if *outcome.ReceiptClassification != classification {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	wantClassification := "applied"
	if applyState == ConfirmationApplyRolledForward {
		wantClassification = "rolled_forward"
	}
	if classification != wantClassification {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	if *outcome.ApplyBeforeHash != *outcome.ReceiptBeforeHash || *outcome.ApplyAfterHash != *outcome.ReceiptAfterHash {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	if outcome.ReceiptIdentityBindingSetHash != nil &&
		(outcome.IdentityBindingSetHash == nil || *outcome.ReceiptIdentityBindingSetHash != *outcome.IdentityBindingSetHash) {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	if outcome.ReceiptCatalogPublishInputHash != nil &&
		(outcome.CatalogPublishInputHash == nil || *outcome.ReceiptCatalogPublishInputHash != *outcome.CatalogPublishInputHash) {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	receipt := outcome.ReceiptCounts
	if *outcome.Counts.ApprovedRows != receipt.ApprovedRows ||
		*outcome.Counts.CreatedProducts != receipt.ProductCreated ||
		*outcome.Counts.UpdatedListings != receipt.ListingUpdated+receipt.ListingFanoutUpdated ||
		*outcome.Counts.UpdatedStock != receipt.StockCreated+receipt.StockUpdated ||
		anyNegativeCounts(outcome.Counts, receipt) {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	base.ApplyLedgerID = cloneString(outcome.ApplyLedgerID)
	base.CatalogPublishLedgerID = cloneString(outcome.CatalogPublishLedgerID)
	base.ApplyState = &applyState
	base.ConfirmationState = ConfirmationStateConfirmed
	base.Counts = &CatalogPublishedImportConfirmationCounts{
		ApprovedRows:              cloneInt32(outcome.Counts.ApprovedRows),
		CreatedProducts:           cloneInt32(outcome.Counts.CreatedProducts),
		UpdatedListings:           cloneInt32(outcome.Counts.UpdatedListings),
		UpdatedStock:              cloneInt32(outcome.Counts.UpdatedStock),
		ExpectedPublishedListings: int32Pointer(receipt.PublishedListings),
		ExpectedPublishedStock:    int32Pointer(receipt.PublishedStock),
		StockRebaseExceptions:     cloneInt32(outcome.Counts.StockRebaseExceptions),
	}
	lineage, err := session.queries.CountPublishedSourceLineage(ctx, coredb.CountPublishedSourceLineageParams{
		TenantID: session.scope.TenantID, StoreID: session.scope.StoreID, OutletID: session.scope.OutletID,
		SourceImportRunID: base.ImportRunID,
	})
	if err != nil {
		return CatalogPublishedImportConfirmationEnvelope{}, normalizePublishedConfirmationError(ctx, err)
	}
	if lineage.ListingCount < 0 || lineage.StockCount < 0 || lineage.ListingCount > maxPublishedConfirmationCount || lineage.StockCount > maxPublishedConfirmationCount ||
		lineage.ListingCount > int64(receipt.PublishedListings) || lineage.StockCount > int64(receipt.PublishedStock) {
		return CatalogPublishedImportConfirmationEnvelope{}, ErrPublishedConfirmationDependency
	}
	base.Counts.ObservedCurrentListings = int32Pointer(int32(lineage.ListingCount))
	base.Counts.ObservedCurrentStock = int32Pointer(int32(lineage.StockCount))
	base.ProjectionState = classifyProjection(receipt.PublishedListings, receipt.PublishedStock, int32(lineage.ListingCount), int32(lineage.StockCount))
	return base, nil
}

func validateSelectedOutcome(outcome ApplyOutcomeRead, expected PublishedConfirmationApplyState) error {
	if outcome.ApplyLedgerID == nil || outcome.ApplyState == nil || outcome.ApplyLedgerVersion == nil ||
		*outcome.ApplyLedgerID == "" || *outcome.ApplyLedgerVersion == 0 ||
		PublishedConfirmationApplyState(*outcome.ApplyState) != expected || outcome.Counts == nil ||
		outcome.Counts.ApprovedRows == nil || hasTerminalOutcomeFacts(outcome) {
		return ErrPublishedConfirmationDependency
	}
	if outcome.CatalogPublishLedgerID != nil || outcome.ReceiptClassification != nil || outcome.ReceiptCounts != nil ||
		outcome.ReceiptIdentityBindingSetHash != nil || outcome.ReceiptCatalogPublishInputHash != nil ||
		outcome.ReceiptBeforeHash != nil || outcome.ReceiptAfterHash != nil {
		return ErrPublishedConfirmationDependency
	}
	return nil
}

func validateFailureOutcome(outcome ApplyOutcomeRead, expected PublishedConfirmationApplyState) error {
	if outcome.ApplyLedgerID == nil || outcome.ApplyState == nil || outcome.ApplyLedgerVersion == nil ||
		*outcome.ApplyLedgerID == "" || *outcome.ApplyLedgerVersion == 0 ||
		PublishedConfirmationApplyState(*outcome.ApplyState) != expected {
		return ErrPublishedConfirmationDependency
	}
	if outcome.ReceiptClassification == nil {
		if outcome.ReceiptCounts != nil || outcome.ReceiptIdentityBindingSetHash != nil || outcome.ReceiptCatalogPublishInputHash != nil ||
			outcome.ReceiptBeforeHash != nil || outcome.ReceiptAfterHash != nil {
			return ErrPublishedConfirmationDependency
		}
		return nil
	}
	classification := strings.ToLower(strings.TrimSpace(*outcome.ReceiptClassification))
	if *outcome.ReceiptClassification != classification {
		return ErrPublishedConfirmationDependency
	}
	if expected == ConfirmationApplyFailed {
		if classification != "failed" && classification != "rolled_back" {
			return ErrPublishedConfirmationDependency
		}
	} else if classification != "repair_required" {
		return ErrPublishedConfirmationDependency
	}
	if (outcome.ReceiptBeforeHash == nil) != (outcome.ReceiptAfterHash == nil) {
		return ErrPublishedConfirmationDependency
	}
	return nil
}

func readFailureOutcome(
	base CatalogPublishedImportConfirmationEnvelope,
	outcome ApplyOutcomeRead,
	expected PublishedConfirmationApplyState,
	confirmation ConfirmationState,
) (CatalogPublishedImportConfirmationEnvelope, error) {
	if err := validateFailureOutcome(outcome, expected); err != nil {
		return CatalogPublishedImportConfirmationEnvelope{}, err
	}
	base.ApplyLedgerID = cloneString(outcome.ApplyLedgerID)
	base.ApplyState = cloneApplyState(outcome.ApplyState)
	base.ConfirmationState = confirmation
	base.Counts = failureCounts(outcome)
	if outcome.CatalogPublishLedgerID != nil {
		base.CatalogPublishLedgerID = cloneString(outcome.CatalogPublishLedgerID)
	}
	return base, nil
}

func failureCounts(outcome ApplyOutcomeRead) *CatalogPublishedImportConfirmationCounts {
	if outcome.Counts == nil && outcome.ReceiptCounts == nil {
		return nil
	}
	counts := &CatalogPublishedImportConfirmationCounts{}
	if outcome.Counts != nil {
		counts.ApprovedRows = cloneInt32(outcome.Counts.ApprovedRows)
		counts.CreatedProducts = cloneInt32(outcome.Counts.CreatedProducts)
		counts.UpdatedListings = cloneInt32(outcome.Counts.UpdatedListings)
		counts.UpdatedStock = cloneInt32(outcome.Counts.UpdatedStock)
		counts.StockRebaseExceptions = cloneInt32(outcome.Counts.StockRebaseExceptions)
	}
	if outcome.ReceiptCounts != nil {
		counts.ExpectedPublishedListings = int32Pointer(outcome.ReceiptCounts.PublishedListings)
		counts.ExpectedPublishedStock = int32Pointer(outcome.ReceiptCounts.PublishedStock)
	}
	if counts.ApprovedRows == nil && counts.CreatedProducts == nil && counts.UpdatedListings == nil &&
		counts.UpdatedStock == nil && counts.ExpectedPublishedListings == nil && counts.ExpectedPublishedStock == nil &&
		counts.StockRebaseExceptions == nil {
		return nil
	}
	return counts
}

func pendingCounts(source *ApplyOutcomeCounts) *CatalogPublishedImportConfirmationCounts {
	if source == nil || source.ApprovedRows == nil {
		return nil
	}
	return &CatalogPublishedImportConfirmationCounts{ApprovedRows: cloneInt32(source.ApprovedRows)}
}

func classifyProjection(expectedListings, expectedStock, observedListings, observedStock int32) ProjectionState {
	if expectedListings == observedListings && expectedStock == observedStock {
		return ProjectionStateCurrent
	}
	if observedListings == 0 && observedStock == 0 && (expectedListings > 0 || expectedStock > 0) {
		return ProjectionStateSuperseded
	}
	return ProjectionStatePartiallySuperseded
}

func hasAnyOutcomeFacts(outcome ApplyOutcomeRead) bool {
	return outcome.ApplyLedgerID != nil || outcome.ApplyState != nil || outcome.ApplyLedgerVersion != nil ||
		outcome.Counts != nil || outcome.IdentityBindingSetHash != nil || outcome.CatalogPublishRowsHash != nil ||
		outcome.CatalogPublishInputHash != nil || outcome.ApplyBeforeHash != nil || outcome.ApplyAfterHash != nil ||
		outcome.CatalogPublishLedgerID != nil || outcome.ReceiptClassification != nil || outcome.ReceiptIdentityBindingSetHash != nil ||
		outcome.ReceiptCatalogPublishInputHash != nil || outcome.ReceiptBeforeHash != nil ||
		outcome.ReceiptAfterHash != nil || outcome.ReceiptCounts != nil
}

func hasTerminalOutcomeFacts(outcome ApplyOutcomeRead) bool {
	return outcome.Counts.CreatedProducts != nil || outcome.Counts.UpdatedListings != nil ||
		outcome.Counts.UpdatedStock != nil || outcome.Counts.StockRebaseExceptions != nil ||
		outcome.ApplyBeforeHash != nil || outcome.ApplyAfterHash != nil || outcome.CatalogPublishLedgerID != nil
}

func anyNegativeCounts(apply *ApplyOutcomeCounts, receipt *ReceiptAgreementCounts) bool {
	for _, count := range []*int32{apply.ApprovedRows, apply.CreatedProducts, apply.UpdatedListings, apply.UpdatedStock, apply.StockRebaseExceptions} {
		if count != nil && *count < 0 {
			return true
		}
	}
	for _, count := range []int32{receipt.ApprovedRows, receipt.ProductCreated, receipt.ListingUpdated, receipt.ListingFanoutUpdated, receipt.StockCreated, receipt.StockUpdated, receipt.PublishedListings, receipt.PublishedStock} {
		if count < 0 {
			return true
		}
	}
	return false
}

func normalizePublishedConfirmationScope(scope PublishedReadScope) (PublishedReadScope, error) {
	normalized, code := validatePublishedReadScope(scope)
	if code != "" {
		return PublishedReadScope{}, errors.New(code)
	}
	normalized.CandidateTenantIDs = append([]string(nil), normalized.CandidateTenantIDs...)
	return normalized, nil
}

func normalizeConfirmationUUID(value string) (string, error) {
	parsed, err := uuid.Parse(strings.TrimSpace(value))
	if err != nil {
		return "", errors.New("request.validation_failed")
	}
	return parsed.String(), nil
}

func normalizePublishedConfirmationError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if ctx != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
	}
	if errors.Is(err, ErrPublishedConfirmationNotFound) {
		return ErrPublishedConfirmationNotFound
	}
	if errors.Is(err, ErrPublishedConfirmationFeatureDisabled) {
		return ErrPublishedConfirmationFeatureDisabled
	}
	if errors.Is(err, ErrPublishedConfirmationDependency) {
		return ErrPublishedConfirmationDependency
	}
	return ErrPublishedConfirmationDependency
}

func validApplyOutcomeFacts(outcome ApplyOutcomeRead) bool {
	if !canonicalConfirmationUUID(outcome.ImportRunID) || !canonicalConfirmationState(outcome.ImportRunState) {
		return false
	}
	for _, identifier := range []*string{outcome.ApplyLedgerID, outcome.CatalogPublishLedgerID} {
		if identifier != nil && !canonicalConfirmationUUID(*identifier) {
			return false
		}
	}
	if outcome.ApplyLedgerVersion != nil && *outcome.ApplyLedgerVersion == 0 {
		return false
	}
	for _, state := range []*string{outcome.ApplyState, outcome.ReceiptClassification} {
		if state != nil && *state != strings.ToLower(strings.TrimSpace(*state)) {
			return false
		}
	}
	for _, digest := range []*string{
		outcome.IdentityBindingSetHash, outcome.CatalogPublishRowsHash, outcome.CatalogPublishInputHash,
		outcome.ApplyBeforeHash, outcome.ApplyAfterHash, outcome.ReceiptIdentityBindingSetHash,
		outcome.ReceiptCatalogPublishInputHash, outcome.ReceiptBeforeHash, outcome.ReceiptAfterHash,
	} {
		if digest != nil && !validConfirmationDigest(*digest) {
			return false
		}
	}
	if outcome.Counts != nil {
		for _, count := range []*int32{outcome.Counts.ApprovedRows, outcome.Counts.CreatedProducts, outcome.Counts.UpdatedListings, outcome.Counts.UpdatedStock, outcome.Counts.StockRebaseExceptions} {
			if count != nil && *count < 0 {
				return false
			}
		}
	}
	if outcome.ReceiptCounts != nil {
		for _, count := range []int32{outcome.ReceiptCounts.ApprovedRows, outcome.ReceiptCounts.ProductCreated, outcome.ReceiptCounts.ListingUpdated, outcome.ReceiptCounts.ListingFanoutUpdated, outcome.ReceiptCounts.StockCreated, outcome.ReceiptCounts.StockUpdated, outcome.ReceiptCounts.PublishedListings, outcome.ReceiptCounts.PublishedStock} {
			if count < 0 {
				return false
			}
		}
	}
	return true
}

func canonicalConfirmationUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed.String() == value
}

func canonicalConfirmationState(value string) bool {
	return value != "" && value == strings.ToLower(strings.TrimSpace(value))
}

func validConfirmationDigest(value string) bool {
	if len(value) != len("sha256:")+64 || value[:len("sha256:")] != "sha256:" || value != strings.ToLower(value) {
		return false
	}
	_, err := hex.DecodeString(value[len("sha256:"):])
	return err == nil
}

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func cloneInt32(value *int32) *int32 {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}

func cloneApplyState(value *string) *PublishedConfirmationApplyState {
	if value == nil {
		return nil
	}
	state := PublishedConfirmationApplyState(*value)
	return &state
}

func int32Pointer(value int32) *int32 {
	return &value
}
