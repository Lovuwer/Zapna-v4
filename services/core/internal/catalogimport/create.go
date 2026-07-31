package catalogimport

import (
	"context"
	"strings"
)

type CreateCommand struct {
	ImportRunID       string
	ParseRunID        string
	ParseRunVersion   uint64
	MappingProfile    *MappingProfileBinding
	StockMutationMode StockMutationMode
	IdempotencyKey    string
}

type ImportRun struct {
	ImportRunID             string
	State                   ImportRunState
	Version                 uint64
	PreviewHash             string
	ApprovedDecisionSetHash string
}

func (service *workflowService) Create(ctx context.Context, scope Scope, command CreateCommand) (ImportRun, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionCreate)
	if err != nil {
		return ImportRun{}, err
	}
	if err := normalizedScope.requireCapability(CapabilityRunCreate); err != nil {
		return ImportRun{}, err
	}
	if command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID); err != nil {
		return ImportRun{}, err
	}
	if command.ParseRunID, err = normalizeUUID("parse_run_id", command.ParseRunID); err != nil {
		return ImportRun{}, err
	}
	if command.ParseRunVersion == 0 || !command.StockMutationMode.Valid() {
		return ImportRun{}, invalidDomainValue("create", "invalid_parse_version_or_stock_mode")
	}
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	if command.IdempotencyKey == "" {
		return ImportRun{}, invalidDomainValue("idempotency_key", "required")
	}
	if command.MappingProfile != nil {
		profileID, normalizeErr := normalizeUUID("mapping_profile_id", command.MappingProfile.ProfileID)
		if normalizeErr != nil || command.MappingProfile.Version == 0 {
			return ImportRun{}, invalidDomainValue("mapping_profile", "invalid_binding")
		}
		command.MappingProfile = &MappingProfileBinding{ProfileID: profileID, Version: command.MappingProfile.Version}
	}
	return service.store.Create(ctx, normalizedScope, command)
}
