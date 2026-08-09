package catalogimport

import (
	"context"
	"strings"
)

type ValidationPreviewSource string

const (
	ValidationPreviewSourceTrustedMappingProfile ValidationPreviewSource = "trusted_mapping_profile"
)

func (source ValidationPreviewSource) Valid() bool {
	return source == "" || source == ValidationPreviewSourceTrustedMappingProfile
}

type ValidateCommand struct {
	ImportRunID        string
	ExpectedRunVersion uint64
	IdempotencyKey     string
	PreviewSource      ValidationPreviewSource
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
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionValidate, CapabilityValidate)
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
	if command.IdempotencyKey == "" {
		return ImportRun{}, invalidDomainValue("idempotency_key", "required")
	}
	if command.Input.TenantID != normalizedScope.TenantID ||
		command.Input.StoreID != normalizedScope.StoreID ||
		command.Input.OutletID != normalizedScope.OutletID {
		return ImportRun{}, invalidDomainValue("preview_scope", "scope_mismatch")
	}
	if !command.PreviewSource.Valid() {
		return ImportRun{}, invalidDomainValue("preview_source", "unsupported")
	}
	if command.PreviewSource == ValidationPreviewSourceTrustedMappingProfile {
		if err := normalizeTrustedValidationInput(&command.Input); err != nil {
			return ImportRun{}, err
		}
		return service.store.Validate(ctx, normalizedScope, command, Preview{})
	}
	preview, err := BuildPreview(command.Input)
	if err != nil {
		return ImportRun{}, err
	}
	return service.store.Validate(ctx, normalizedScope, command, preview)
}

func normalizeTrustedValidationInput(input *PreviewInput) error {
	var err error
	if input.ParseRunID, err = normalizeUUID("parse_run_id", input.ParseRunID); err != nil {
		return err
	}
	if input.ParseRunVersion == 0 {
		return invalidDomainValue("parse_run_version", "zero_version")
	}
	if !input.StockMutationMode.Valid() {
		return invalidDomainValue("stock_mutation_mode", "unsupported")
	}
	if input.MappingProfile == nil {
		return invalidDomainValue("mapping_profile", "required")
	}
	if input.MappingProfile.ProfileID, err = normalizeUUID("mapping_profile.profile_id", input.MappingProfile.ProfileID); err != nil {
		return err
	}
	if input.MappingProfile.Version == 0 {
		return invalidDomainValue("mapping_profile.version", "zero_version")
	}
	if input.Rows == nil {
		return invalidDomainValue("rows", "required")
	}
	if len(input.Rows) != 0 {
		return invalidDomainValue("rows", "trusted_source_requires_empty")
	}
	return nil
}

func (service *workflowService) Preview(ctx context.Context, scope Scope, query PreviewQuery) (PreviewPage, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionPreviewRead, CapabilityRunRead)
	if err != nil {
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
