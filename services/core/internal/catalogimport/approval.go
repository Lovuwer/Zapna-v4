package catalogimport

import (
	"context"
	"strings"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/tenantscope"
)

type ApprovalCommand struct {
	ImportRunID         string
	ExpectedRunVersion  uint64
	ExpectedPreviewHash string
	IdempotencyKey      string
	ApprovalEvidenceRef string
	Authorization       authstepup.ProtectedResourceRouteAuthorization
	authorizationHash   string
}

type ApprovalResult struct {
	ImportRunID   string
	ApplyLedgerID string
	State         ImportRunState
	RunVersion    uint64
}

type RevokeCommand struct {
	ImportRunID        string
	ExpectedRunVersion uint64
	IdempotencyKey     string
	Reason             string
}

type SupersedeCommand RevokeCommand

func (service *workflowService) Approve(ctx context.Context, scope Scope, command ApprovalCommand) (ApprovalResult, error) {
	normalizedScope, err := scope.normalize()
	if err != nil {
		return ApprovalResult{}, err
	}
	snapshot, authorized := command.Authorization.Snapshot()
	if !authorized {
		return ApprovalResult{}, approvalProblem()
	}
	if command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID); err != nil {
		return ApprovalResult{}, err
	}
	expectedScope := tenantscope.Scope{
		TenantID: normalizedScope.TenantID,
		StoreID:  normalizedScope.StoreID,
		OutletID: normalizedScope.OutletID,
	}
	if snapshot.ActionKey != authstepup.StepUpActionCatalogImportApprove ||
		snapshot.Capability != string(CapabilityApprove) ||
		snapshot.ActorID != normalizedScope.ActorID ||
		snapshot.ActorType != authstepup.ActorTypeTenantMember ||
		snapshot.Scope != expectedScope ||
		snapshot.TargetType != "catalog_import_run" ||
		snapshot.TargetID != command.ImportRunID ||
		snapshot.ExpectedVersion != command.ExpectedRunVersion {
		return ApprovalResult{}, approvalProblem()
	}
	if _, err := authstepup.ParseTargetHash(snapshot.TargetHash); err != nil {
		return ApprovalResult{}, approvalProblem()
	}
	command.authorizationHash = snapshot.TargetHash
	normalizedScope, err = service.guardNormalizedScope(ctx, normalizedScope, GuardedActionApprove)
	if err != nil {
		return ApprovalResult{}, err
	}
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	command.ApprovalEvidenceRef = strings.TrimSpace(command.ApprovalEvidenceRef)
	command.ExpectedPreviewHash = strings.TrimSpace(command.ExpectedPreviewHash)
	if command.ExpectedRunVersion == 0 || !validSHA256Digest(command.ExpectedPreviewHash) ||
		command.IdempotencyKey == "" || command.ApprovalEvidenceRef == "" {
		return ApprovalResult{}, invalidDomainValue(
			"approval",
			"version_preview_idempotency_and_evidence_required",
		)
	}
	return service.store.Approve(ctx, normalizedScope, command)
}

func (service *workflowService) Revoke(ctx context.Context, scope Scope, command RevokeCommand) (ImportRun, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionApprove, CapabilityApprove)
	if err != nil {
		return ImportRun{}, err
	}
	if command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID); err != nil {
		return ImportRun{}, err
	}
	if command.ExpectedRunVersion == 0 {
		return ImportRun{}, invalidDomainValue("expected_run_version", "zero_version")
	}
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	command.Reason = strings.TrimSpace(command.Reason)
	if command.IdempotencyKey == "" || command.Reason == "" || len(command.Reason) > 256 ||
		strings.IndexFunc(command.Reason, func(value rune) bool {
			return value < 0x20 || value == 0x7f
		}) >= 0 {
		return ImportRun{}, invalidDomainValue("approval_end", "idempotency_and_safe_reason_required")
	}
	return service.store.Revoke(ctx, normalizedScope, command)
}

func (service *workflowService) Supersede(
	ctx context.Context,
	scope Scope,
	command SupersedeCommand,
) (ImportRun, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionApprove, CapabilityApprove)
	if err != nil {
		return ImportRun{}, err
	}
	normalized := RevokeCommand(command)
	if normalized.ImportRunID, err = normalizeUUID("import_run_id", normalized.ImportRunID); err != nil {
		return ImportRun{}, err
	}
	if normalized.ExpectedRunVersion == 0 {
		return ImportRun{}, invalidDomainValue("expected_run_version", "zero_version")
	}
	normalized.IdempotencyKey = strings.TrimSpace(normalized.IdempotencyKey)
	normalized.Reason = strings.TrimSpace(normalized.Reason)
	if normalized.IdempotencyKey == "" || normalized.Reason == "" || len(normalized.Reason) > 256 ||
		strings.IndexFunc(normalized.Reason, func(value rune) bool {
			return value < 0x20 || value == 0x7f
		}) >= 0 {
		return ImportRun{}, invalidDomainValue("approval_end", "idempotency_and_safe_reason_required")
	}
	return service.store.Supersede(ctx, normalizedScope, SupersedeCommand(normalized))
}
