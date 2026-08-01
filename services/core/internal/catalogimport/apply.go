package catalogimport

import (
	"context"
	"strings"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/tenantscope"
)

const (
	CapabilityApply  Capability = "catalog.import.apply"
	CapabilityRepair Capability = "catalog.import.repair"
)

const (
	applyIdempotencyScope  = "catalog_import.apply"
	repairIdempotencyScope = "catalog_import.repair"
)

// ApprovedImportCommand is the trusted, transport-independent input for the
// one-transaction apply operation. Mutation counts and before/after hashes are
// deliberately absent; they are produced by V2-024 after the stock authority
// has verified its projection.
type ApprovedImportCommand struct {
	ImportRunID          string
	ApplyLedgerID        string
	ExpectedRunVersion   uint64
	ExpectedApplyVersion uint64
	// ExpectedAttemptFenceDigest is required when resuming a pending ledger
	// whose run is already applying after protected rollback recovery.
	ExpectedAttemptFenceDigest string
	PreviewHash                string
	ApprovedRowsHash           string
	ApprovedDecisionSetHash    string
	CatalogPublishRowsHash     string
	ApprovalEvidenceHash       string
	ProvenanceHash             string
	IdentityBindingSetHash     string
	IdempotencyKey             string
	Authorization              authstepup.ProtectedResourceRouteAuthorization
	authorizationHash          string
	CanonicalRequestHash       string
}

// ApplyImportResponse is the exact durable response sealed by V2-004. The
// catalog response remains nested so callers cannot fabricate mutation facts.
type ApplyImportResponse struct {
	ImportRunID             string                       `json:"import_run_id"`
	ApplyLedgerID           string                       `json:"apply_ledger_id"`
	PublishLedgerID         string                       `json:"publish_ledger_id"`
	CatalogPublishInputHash string                       `json:"catalog_publish_input_hash"`
	IdentityBindingSetHash  string                       `json:"identity_binding_set_hash"`
	Classification          string                       `json:"classification"`
	State                   ImportRunState               `json:"state"`
	RunVersion              uint64                       `json:"run_version"`
	ApplyVersion            uint64                       `json:"apply_version"`
	Catalog                 catalog.PublishApplyResponse `json:"catalog"`
}

// ApprovedImportApplier is the product-owned apply seam consumed by the
// eventual V2-050 route. It exposes no transaction or database capability.
type ApprovedImportApplier interface {
	ApplyApprovedImport(context.Context, Scope, ApprovedImportCommand) (SealedApplyResult, error)
}

type approvedImportStore interface {
	ApplyApprovedImport(context.Context, Scope, ApprovedImportCommand) (SealedApplyResult, error)
}

type applyTransactionSteps interface {
	Begin(context.Context) (SealedApplyResult, bool, error)
	LockApprovedInput(context.Context) error
	PrepareCatalog(context.Context) error
	RecheckCatalogIdentities(context.Context) error
	ApplyCatalog(context.Context) error
	LockStock(context.Context) error
	RebaseStock(context.Context) error
	FinalizeCatalog(context.Context) error
	LinkApplyOutcome(context.Context) error
	SealResponse(context.Context) (SealedApplyResult, error)
}

func applyTransactionStageOrder() []string {
	return []string{
		"idempotency_begin",
		"lock_run_approval_ledger",
		"lock_approved_rows",
		"catalog_prepare",
		"catalog_recheck_identities",
		"catalog_apply",
		"stock_lock_snapshot_account",
		"stock_rebase",
		"catalog_finalize",
		"link_apply_ledger",
		"seal_response",
	}
}

func runApplyTransaction(ctx context.Context, steps applyTransactionSteps) (SealedApplyResult, error) {
	replay, replayed, err := steps.Begin(ctx)
	if err != nil {
		return SealedApplyResult{}, err
	}
	if replayed {
		return replay, nil
	}
	ordered := []func(context.Context) error{
		steps.LockApprovedInput,
		steps.PrepareCatalog,
		steps.RecheckCatalogIdentities,
		steps.ApplyCatalog,
		steps.LockStock,
		steps.RebaseStock,
		steps.FinalizeCatalog,
		steps.LinkApplyOutcome,
	}
	for _, step := range ordered {
		if err := step(ctx); err != nil {
			return SealedApplyResult{}, err
		}
	}
	return steps.SealResponse(ctx)
}

// ApplyApprovedImport performs protected authorization and canonical request
// normalization before delegating to the transaction-owning store adapter.
func (service *workflowService) ApplyApprovedImport(
	ctx context.Context,
	scope Scope,
	command ApprovedImportCommand,
) (SealedApplyResult, error) {
	normalizedScope, err := scope.normalize()
	if err != nil {
		return SealedApplyResult{}, err
	}
	snapshot, authorized := command.Authorization.Snapshot()
	if !authorized {
		return SealedApplyResult{}, applyAuthorizationProblem()
	}
	if command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID); err != nil {
		return SealedApplyResult{}, err
	}
	if command.ApplyLedgerID, err = normalizeUUID("apply_ledger_id", command.ApplyLedgerID); err != nil {
		return SealedApplyResult{}, err
	}
	expectedScope := tenantscope.Scope{TenantID: normalizedScope.TenantID, StoreID: normalizedScope.StoreID, OutletID: normalizedScope.OutletID}
	if snapshot.ActionKey != authstepup.StepUpActionCatalogImportApply ||
		snapshot.Capability != string(CapabilityApply) ||
		snapshot.ActorID != normalizedScope.ActorID ||
		snapshot.ActorType != authstepup.ActorTypeTenantMember ||
		snapshot.Scope != expectedScope || snapshot.TargetType != "catalog_import_run" ||
		snapshot.TargetID != command.ImportRunID || snapshot.ExpectedVersion != command.ExpectedRunVersion {
		return SealedApplyResult{}, applyAuthorizationProblem()
	}
	if _, err := authstepup.ParseTargetHash(snapshot.TargetHash); err != nil {
		return SealedApplyResult{}, applyAuthorizationProblem()
	}
	command.authorizationHash = snapshot.TargetHash
	if command.ExpectedRunVersion == 0 || command.ExpectedApplyVersion == 0 {
		return SealedApplyResult{}, invalidDomainValue("apply", "versions_required")
	}
	command.PreviewHash = strings.TrimSpace(command.PreviewHash)
	command.ApprovedRowsHash = strings.TrimSpace(command.ApprovedRowsHash)
	command.ApprovedDecisionSetHash = strings.TrimSpace(command.ApprovedDecisionSetHash)
	if command.ApprovedDecisionSetHash == "" {
		command.ApprovedDecisionSetHash = command.ApprovedRowsHash
	}
	command.CatalogPublishRowsHash = strings.TrimSpace(command.CatalogPublishRowsHash)
	command.ApprovalEvidenceHash = strings.TrimSpace(command.ApprovalEvidenceHash)
	command.ProvenanceHash = strings.TrimSpace(command.ProvenanceHash)
	command.IdentityBindingSetHash = strings.TrimSpace(command.IdentityBindingSetHash)
	command.ExpectedAttemptFenceDigest = strings.TrimSpace(command.ExpectedAttemptFenceDigest)
	for name, value := range map[string]string{
		"preview_hash":               command.PreviewHash,
		"approved_rows_hash":         command.ApprovedRowsHash,
		"approved_decision_set_hash": command.ApprovedDecisionSetHash,
		"catalog_publish_rows_hash":  command.CatalogPublishRowsHash,
		"approval_evidence_hash":     command.ApprovalEvidenceHash,
		"provenance_hash":            command.ProvenanceHash,
		"identity_binding_set_hash":  command.IdentityBindingSetHash,
	} {
		if !validSHA256Digest(strings.TrimSpace(value)) {
			return SealedApplyResult{}, invalidDomainValue(name, "invalid_sha256")
		}
	}
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	if command.IdempotencyKey == "" {
		return SealedApplyResult{}, invalidDomainValue("idempotency_key", "required")
	}
	command.CanonicalRequestHash, err = approvedImportRequestHash(normalizedScope, command)
	if err != nil {
		return SealedApplyResult{}, err
	}
	if service == nil || service.store == nil {
		return SealedApplyResult{}, idempotencyStoreUnavailable()
	}
	guardedScope, err := service.guardNormalizedScope(ctx, normalizedScope, GuardedActionApply)
	if err != nil {
		return SealedApplyResult{}, err
	}
	store, ok := service.store.(approvedImportStore)
	if !ok {
		return SealedApplyResult{}, idempotencyStoreUnavailable()
	}
	return store.ApplyApprovedImport(ctx, guardedScope, command)
}

func approvedImportRequestHash(scope Scope, command ApprovedImportCommand) (string, error) {
	return workflowRequestHash(
		"zapna.catalog-import.apply-request.v2",
		scope,
		[]byte(command.ImportRunID), []byte(command.ApplyLedgerID),
		uint64Bytes(command.ExpectedRunVersion), uint64Bytes(command.ExpectedApplyVersion),
		[]byte(command.PreviewHash), []byte(command.ApprovedRowsHash), []byte(command.ApprovedDecisionSetHash), []byte(command.CatalogPublishRowsHash),
		[]byte(command.ApprovalEvidenceHash), []byte(command.ProvenanceHash),
		[]byte(command.IdentityBindingSetHash), []byte(command.ExpectedAttemptFenceDigest), []byte(command.authorizationHash),
	)
}

func applyAuthorizationProblem() error {
	problem, _ := NewProblem(ProblemApprovalRequired, ProblemFieldApply, ProblemReasonApprovalRequired)
	return problem
}

func applyFailedProblem() error {
	problem, _ := NewProblem(ProblemApplyFailed, ProblemFieldApply, ProblemReasonApplyFailed)
	return problem
}

func idempotencyStoreUnavailable() error {
	return idempotency.ErrStoreUnavailable
}
