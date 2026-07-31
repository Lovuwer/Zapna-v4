package catalogimport

import (
	"context"
	"strings"
)

type ValidateCommand struct {
	ImportRunID        string
	ExpectedRunVersion uint64
	IdempotencyKey     string
	Input              PreviewInput
}

type PreviewQuery struct {
	ImportRunID string
	After       *RowCoordinate
	Limit       uint32
}

type PreviewPage struct {
	ImportRunID             string
	RunVersion              uint64
	Rows                    []PreviewRow
	Summary                 PreviewSummary
	PreviewHash             string
	ApprovedDecisionSetHash string
	Next                    *RowCoordinate
}

func (service *workflowService) Validate(ctx context.Context, scope Scope, command ValidateCommand) (ImportRun, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionValidate)
	if err != nil {
		return ImportRun{}, err
	}
	if err := normalizedScope.requireCapability(CapabilityValidate); err != nil {
		return ImportRun{}, err
	}
	if command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID); err != nil {
		return ImportRun{}, err
	}
	if command.ExpectedRunVersion == 0 {
		return ImportRun{}, invalidDomainValue("expected_run_version", "zero_version")
	}
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	if command.IdempotencyKey == "" {
		return ImportRun{}, invalidDomainValue("idempotency_key", "required")
	}
	if command.Input.TenantID != normalizedScope.TenantID ||
		command.Input.StoreID != normalizedScope.StoreID ||
		command.Input.OutletID != normalizedScope.OutletID {
		return ImportRun{}, invalidDomainValue("preview_scope", "scope_mismatch")
	}
	preview, err := BuildPreview(command.Input)
	if err != nil {
		return ImportRun{}, err
	}
	return service.store.Validate(ctx, normalizedScope, command, preview)
}

func (service *workflowService) Preview(ctx context.Context, scope Scope, query PreviewQuery) (PreviewPage, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionPreviewRead)
	if err != nil {
		return PreviewPage{}, err
	}
	if err := normalizedScope.requireCapability(CapabilityRunRead); err != nil {
		return PreviewPage{}, err
	}
	if query.ImportRunID, err = normalizeUUID("import_run_id", query.ImportRunID); err != nil {
		return PreviewPage{}, err
	}
	if query.Limit == 0 || query.Limit > 200 {
		return PreviewPage{}, invalidDomainValue("limit", "outside_stable_page_range")
	}
	return service.store.Preview(ctx, normalizedScope, query)
}
