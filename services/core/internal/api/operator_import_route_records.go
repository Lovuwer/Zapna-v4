package api

// This file is the V2-050 serialized route projection for the operator import
// control room. Product packages own the handlers and command types; these
// records intentionally contain only the transport policy and stable names.

import "net/http"

const (
	operatorImportSchemaVersion = "1.0.0"
	operatorImportNamespace     = "/v1/catalog-import"
	mappingNamespace            = "/v1/mapping"

	predicateCatalogImportScope = "catalog_import_run_tenant_store_outlet_membership"
	predicateCommercialScope    = "commercial_configuration_tenant_store_outlet_membership"
)

var operatorImportCommonProblems = []string{
	"auth.capability_denied", "object.not_found", "request.validation_failed",
	"rate.limit_exceeded", "audit.write_unavailable", "system.dependency_unready",
}

var catalogImportProblems = append([]string(nil), operatorImportCommonProblems...)

func init() {
	catalogImportProblems = append(catalogImportProblems,
		"idempotency.key_missing", "idempotency.key_invalid", "idempotency.in_progress", "idempotency.key_reuse",
		"api.expected_version_conflict", "catalog_import.parse_run_not_staged",
		"catalog_import.mapping_profile_required", "catalog_import.validation_failed", "catalog_import.price_above_mrp",
		"catalog_import.missing_required_field", "catalog_import.duplicate_identity", "catalog_import.unsafe_image",
		"catalog_import.preview_stale", "catalog_import.approval_required", "catalog_import.apply_failed",
		"catalog_import.stock_observation_time_required", "catalog_import.stock_rebase_conflict",
		"catalog_import.feature_disabled", "system.internal",
	)
}

func operatorImportBearerRecord(method, path, operationID, capability, requestSchema, responseSchema, auditEvent string) RouteRecord {
	record := baseRouteRecord(method, path, operationID, capability, AuthClassBearer, "tenant_member", false)
	record.RequestSchema = requestSchema
	record.ResponseSchema = responseSchema
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = predicateCatalogImportScope
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = auditEvent
	record.GeneratedClientTag = "catalog-import"
	record.PackageExportName = operationID
	record.SchemaVersion = operatorImportSchemaVersion
	record.NamespacePathPrefix = operatorImportNamespace
	record.Example = map[string]any{"status": "ok"}
	record.ErrorCodes = append([]string(nil), operatorImportCommonProblems...)
	return normalizeRouteRecord(record)
}

func catalogImportRouteRecord(method, path, operationID, capability, requestSchema, responseSchema, auditEvent, idempotencyScope string) RouteRecord {
	record := operatorImportBearerRecord(method, path, operationID, capability, requestSchema, responseSchema, auditEvent)
	record.ErrorCodes = append([]string(nil), catalogImportProblems...)
	record.IdempotencyScope = idempotencyScope
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	if method == http.MethodPost {
		record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	}
	switch operationID {
	case "createCatalogImportRun":
		record.CatalogGuard = "catalog_import.create.enabled"
		record.CatalogEmergencyGuard = "catalog_import.emergency_pause"
	case "validateCatalogImportRun":
		record.CatalogGuard = "catalog_import.validate.enabled"
		record.CatalogEmergencyGuard = "catalog_import.emergency_pause"
		record.ExpectedVersionFields = []string{"body.expected_run_version"}
	case "recordCatalogImportDecision", "bindCatalogImportRowIdentity":
		record.CatalogGuard = "catalog_import.validate.enabled"
		record.CatalogEmergencyGuard = "catalog_import.emergency_pause"
		record.ExpectedVersionFields = []string{"body.expected_run_version", "body.expected_row_version"}
	case "approveCatalogImportRun":
		record.CatalogGuard = "catalog_import.approve.enabled"
		record.CatalogEmergencyGuard = "catalog_import.emergency_pause"
		record.ExpectedVersionFields = []string{"body.expected_run_version"}
		record.StepUpAction = "catalog_import_approve"
	case "applyCatalogImportRun":
		record.CatalogGuard = "catalog_import.apply.enabled"
		record.CatalogEmergencyGuard = "catalog_import.emergency_pause"
		record.ExpectedVersionFields = []string{"body.expected_run_version", "body.expected_apply_version"}
		record.StepUpAction = "catalog_import_apply"
	case "repairCatalogImportRun":
		record.ExpectedVersionFields = []string{"body.expected_run_version", "body.expected_apply_version"}
		record.StepUpAction = "catalog_import_repair"
	}
	return normalizeRouteRecord(record)
}

func catalogImportRouteRecords() []RouteRecord {
	records := []RouteRecord{
		catalogImportRouteRecord(http.MethodPost, "/v1/catalog-import/runs", "createCatalogImportRun", "catalog.import.run.create", "CreateCatalogImportRunRequest", "CatalogImportRunEnvelope", "catalog_import.run_created", "catalog_import.create"),
		operatorImportBearerRecord(http.MethodGet, "/v1/catalog-import/runs/{import_run_id}", "getCatalogImportRun", "catalog.import.run.read", "GetCatalogImportRunRequest", "CatalogImportRunEnvelope", "catalog_import.run_read"),
		catalogImportRouteRecord(http.MethodPost, "/v1/catalog-import/runs/{import_run_id}/validate", "validateCatalogImportRun", "catalog.import.validate", "ValidateCatalogImportRunRequest", "CatalogImportRunEnvelope", "catalog_import.run_validated", "catalog_import.validate"),
		operatorImportBearerRecord(http.MethodGet, "/v1/catalog-import/runs/{import_run_id}/preview", "getCatalogImportPreview", "catalog.import.run.read", "GetCatalogImportPreviewRequest", "CatalogImportPreviewEnvelope", "catalog_import.preview_read"),
		catalogImportRouteRecord(http.MethodPost, "/v1/catalog-import/rows/{decision_id}", "recordCatalogImportDecision", "catalog.import.decision.write", "RecordCatalogImportDecisionRequest", "CatalogImportDecisionEnvelope", "catalog_import.decision_recorded", "catalog_import.decision"),
		catalogImportRouteRecord(http.MethodPost, "/v1/catalog-import/rows/{decision_id}/identity-binding", "bindCatalogImportRowIdentity", "catalog.import.decision.write", "BindCatalogImportRowIdentityRequest", "CatalogIdentityBindingEnvelope", "catalog_import.identity_bound", "catalog_import.identity_binding"),
		catalogImportRouteRecord(http.MethodPost, "/v1/catalog-import/runs/{import_run_id}/approve", "approveCatalogImportRun", "catalog.import.approve", "ApproveCatalogImportRunRequest", "CatalogImportApprovalEnvelope", "catalog_import.approved", "catalog_import.approve"),
		catalogImportRouteRecord(http.MethodPost, "/v1/catalog-import/runs/{import_run_id}/apply", "applyCatalogImportRun", "catalog.import.apply", "ApplyCatalogImportRunRequest", "CatalogImportApplyEnvelope", "catalog_import.applied", "catalog_import.apply"),
		catalogImportRouteRecord(http.MethodPost, "/v1/catalog-import/runs/{import_run_id}/repair", "repairCatalogImportRun", "catalog.import.repair", "RepairCatalogImportRunRequest", "CatalogImportRepairEnvelope", "catalog_import.repaired", "catalog_import.repair"),
	}
	rowActionCoordinate := operatorImportBearerRecord(http.MethodGet, "/v1/catalog-import/runs/{import_run_id}/rows/{staged_row_id}/action-coordinate", "getCatalogImportRowActionCoordinate", "catalog.import.decision.write", "GetCatalogImportRowActionCoordinateRequest", "CatalogImportRowActionCoordinateEnvelope", "catalog_import.row_action_coordinate_read")
	rowActionCoordinate.CatalogGuard = "catalog_import.validate.enabled"
	rowActionCoordinate.ErrorCodes = append(rowActionCoordinate.ErrorCodes, "catalog_import.feature_disabled")
	records = append(records, normalizeRouteRecord(rowActionCoordinate))
	records = append(records, catalogImportRouteRecord(
		http.MethodPost,
		"/v1/catalog-import/runs/{import_run_id}/review-batches",
		"recordCatalogImportReviewBatch",
		"catalog.import.decision.write",
		"RecordCatalogImportReviewBatchRequest",
		"CatalogImportReviewBatchEnvelope",
		"catalog_import.review_batch_recorded",
		"catalog_import.review_batch",
	))
	records[3].Pagination = &PaginationMetadata{
		CursorFields: []string{
			"source_sheet_name",
			"source_row_number",
			"staged_row_id",
			"row_sha256",
		},
		DefaultSort:    "source_sheet_name ASC, source_row_number ASC, staged_row_id ASC, row_sha256 ASC",
		DefaultLimit:   100,
		MaxLimit:       200,
		AllowedFilters: []string{},
	}
	return records
}

func mappingBearerRecord(operationID, method, path, capability, requestSchema, responseSchema, auditEvent string) RouteRecord {
	record := baseRouteRecord(method, path, operationID, capability, AuthClassBearer, "tenant_member", false)
	record.RequestSchema = requestSchema
	record.ResponseSchema = responseSchema
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = "operator_tenant_membership"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	if method != http.MethodGet {
		record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	}
	record.AuditEvent = auditEvent
	record.GeneratedClientTag = "mapping"
	record.PackageExportName = operationID
	record.NamespacePathPrefix = mappingNamespace
	record.SchemaVersion = operatorImportSchemaVersion
	record.ErrorCodes = []string{
		"mapping.parse_run_not_staged", "mapping.provider_disabled", "mapping.provider_unavailable",
		"mapping.structured_output_invalid", "mapping.prompt_injection_detected", "mapping.target_field_not_allowed",
		"mapping.required_field_missing", "mapping.approval_required", "mapping.feature_disabled",
		"request.validation_failed", "auth.capability_denied", "auth.step_up_proof_invalid", "object.not_found",
		"idempotency.key_missing", "idempotency.in_progress", "idempotency.key_reuse", "mapping.stale_version",
		"rate.limit_exceeded", "audit.write_unavailable", "system.dependency_unready", "system.internal",
	}
	return normalizeRouteRecord(record)
}

func mappingRouteRecords() []RouteRecord {
	create := mappingBearerRecord("createMappingRun", http.MethodPost, "/v1/mapping/runs", "mapping.run.create", "CreateMappingRunRequest", "MappingRunEnvelope", "mapping.run_created")
	create.IdempotencyScope = "v2-035.mapping.run.create.v1"
	create.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	create.FeatureGuard = "mapping.suggestions.enabled"
	create.EmergencyGuard = "mapping.emergency_stop"

	read := mappingBearerRecord("getMappingRun", http.MethodGet, "/v1/mapping/runs/{mapping_run_id}", "mapping.run.read", "GetMappingRunRequest", "MappingRunEnvelope", "mapping.run_read")

	suggestions := mappingBearerRecord("listMappingSuggestions", http.MethodGet, "/v1/mapping/runs/{mapping_run_id}/suggestions", "mapping.run.read", "ListMappingSuggestionsRequest", "MappingSuggestionPageEnvelope", "mapping.suggestions_read")
	suggestions.Pagination = &PaginationMetadata{
		CursorFields: []string{"source_kind", "source_column_index", "staged_row_id", "suggestion_id"},
		DefaultSort:  "source_kind,source_column_index,staged_row_id,suggestion_id", DefaultLimit: 25, MaxLimit: 100,
		AllowedFilters: []string{"store_id", "outlet_id", "mapping_run_id", "run_version"},
	}

	decide := mappingBearerRecord("reviewMappingSuggestion", http.MethodPost, "/v1/mapping/suggestions/{suggestion_id}/decision", "mapping.suggestion.review", "ReviewMappingSuggestionRequest", "MappingSuggestionEnvelope", "mapping.suggestion_reviewed")
	decide.IdempotencyScope = "v2-035.mapping.suggestion.decision.v1"
	decide.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	decide.ExpectedVersionFields = []string{"body.expected_version"}
	decide.FeatureGuard = "mapping.suggestions.enabled"
	decide.EmergencyGuard = "mapping.emergency_stop"

	profileCreate := mappingBearerRecord("createMappingProfile", http.MethodPost, "/v1/mapping/runs/{mapping_run_id}/profiles", "mapping.profile.create", "CreateMappingProfileRequest", "MappingProfileEnvelope", "mapping.profile_created")
	profileCreate.IdempotencyScope = "v2-035.mapping.profile.create.v1"
	profileCreate.IdempotencyStrategy = IdempotencyStrategyStoredResponse

	activate := mappingBearerRecord("activateMappingProfile", http.MethodPost, "/v1/mapping/profiles/{mapping_profile_id}/activate", "mapping.profile.activate", "ActivateMappingProfileRequest", "MappingProfileEnvelope", "mapping.profile_activated")
	activate.IdempotencyScope = "v2-035.mapping.profile.activate.v1"
	activate.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	activate.ExpectedVersionFields = []string{"body.expected_version"}
	activate.StepUpAction = "mapping_profile_activate"
	activate.FeatureGuard = "mapping.profile.activation.enabled"
	activate.EmergencyGuard = "mapping.emergency_stop"

	revoke := mappingBearerRecord("revokeMappingProfile", http.MethodPost, "/v1/mapping/profiles/{mapping_profile_id}/revoke", "mapping.profile.revoke", "RevokeMappingProfileRequest", "MappingProfileEnvelope", "mapping.profile_revoked")
	revoke.IdempotencyScope = "v2-035.mapping.profile.revoke.v1"
	revoke.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	revoke.ExpectedVersionFields = []string{"body.expected_version"}
	revoke.StepUpAction = "mapping_profile_revoke"

	profileRead := mappingBearerRecord("getMappingProfile", http.MethodGet, "/v1/mapping/profiles/{mapping_profile_id}", "mapping.profile.read", "GetMappingProfileRequest", "MappingProfileEnvelope", "mapping.profile_read")

	return []RouteRecord{normalizeRouteRecord(create), normalizeRouteRecord(read), normalizeRouteRecord(suggestions), normalizeRouteRecord(decide), normalizeRouteRecord(profileCreate), normalizeRouteRecord(activate), normalizeRouteRecord(revoke), normalizeRouteRecord(profileRead)}
}

func mappingInternalRouteRecords() []RouteRecord {
	worker := baseRouteRecord(http.MethodGet, "/v1/internal/mapping/runs/{mapping_run_id}", "internalGetMappingRun", "mapping.run.read", AuthClassServiceToken, "internal", true)
	worker.RequestSchema = "InternalGetMappingRunRequest"
	worker.ResponseSchema = "InternalMappingRunEnvelope"
	worker.AuthAdapter = "ZapnaAuthAdapter"
	worker.TenantSource = TenantSourceWorkerSource
	worker.ObjectPredicate = "service_tenant_scope"
	worker.RateLimitPolicyKey = "internal.service.read.v1"
	worker.AuditEvent = "mapping.internal_run_read"
	worker.GeneratedClientTag = "mapping-internal"
	worker.PackageExportName = "internalGetMappingRun"
	worker.Internal, worker.Hidden = true, true
	worker.NamespacePathPrefix = "/v1/internal"
	worker.ErrorCodes = append([]string(nil), operatorImportCommonProblems...)

	profile := worker
	profile.Path = "/v1/internal/mapping/profiles/{mapping_profile_id}"
	profile.OperationID = "internalGetMappingProfile"
	profile.RequestSchema = "InternalGetMappingProfileRequest"
	profile.ResponseSchema = "InternalMappingProfileEnvelope"
	profile.Capability = "mapping.profile.read"
	profile.AuditEvent = "mapping.internal_profile_read"
	profile.PackageExportName = profile.OperationID
	return []RouteRecord{normalizeRouteRecord(worker), normalizeRouteRecord(profile)}
}

func commercialConfigurationReadRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/operator/commercial-configuration", "getCurrentCommercialConfiguration", "commercial.configuration.read", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "GetCurrentCommercialConfigurationRequest"
	record.ResponseSchema = "CommercialConfigurationCurrentEnvelope"
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = predicateCommercialScope
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "commercial_configuration.current_read"
	record.ErrorCodes = []string{"auth.capability_denied", "object.not_found", "request.validation_failed", "rate.limit_exceeded", "audit.write_unavailable", "system.dependency_unready"}
	record.GeneratedClientTag = "operator"
	record.PackageExportName = record.OperationID
	record.NamespacePathPrefix = "/v1/operator"
	record.MobileImpactRequired = false
	return normalizeRouteRecord(record)
}

func commercialConfigurationActivationRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodPost, "/v1/operator/commercial-configuration/activations", "activateCommercialConfiguration", "commercial.configuration.activate", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "ActivateCommercialConfigurationRequest"
	record.ResponseSchema = "CommercialConfigurationActivationEnvelope"
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = predicateCommercialScope
	record.IdempotencyScope = "commercial.configuration.activate.v1"
	record.IdempotencyStrategy = IdempotencyStrategyStoredResponse
	record.StepUpAction = "commercial_configuration_activate"
	record.ExpectedVersionFields = []string{"body.expected_version"}
	record.RateLimitPolicyKey = "admin.high_risk.default.v1"
	record.AuditEvent = "commercial_configuration.activation"
	record.ErrorCodes = []string{"auth.capability_denied", "auth.step_up_required", "auth.step_up_target_mismatch", "object.not_found", "request.validation_failed", "idempotency.key_missing", "idempotency.in_progress", "idempotency.key_reuse", "object.version_conflict", "rate.limit_exceeded", "audit.write_unavailable", "system.dependency_unready"}
	record.GeneratedClientTag = "operator"
	record.PackageExportName = record.OperationID
	record.NamespacePathPrefix = "/v1/operator"
	return normalizeRouteRecord(record)
}

func publishedConfirmationRouteRecord() RouteRecord {
	record := baseRouteRecord(http.MethodGet, "/v1/operator/imports/{import_run_id}/published-confirmation", "getOperatorImportPublishedConfirmation", "catalog.import.run.read", AuthClassBearer, "tenant_member", false)
	record.RequestSchema = "GetOperatorImportPublishedConfirmationRequest"
	record.ResponseSchema = "CatalogPublishedImportConfirmationEnvelope"
	record.AuthAdapter = "ZapnaAuthAdapter"
	record.TokenFreshness = "current_kratos_session"
	record.TenantSource = TenantSourceJWTMembership
	record.ObjectPredicate = predicateCatalogImportScope
	record.CatalogGuard = "catalog.published_reads.enabled"
	record.RateLimitPolicyKey = "catalog.read.default.v1"
	record.AuditEvent = "catalog_import.published_confirmation_read"
	record.ErrorCodes = []string{"auth.capability_denied", "object.not_found", "request.validation_failed", "rate.limit_exceeded", "audit.write_unavailable", "catalog.feature_disabled", "system.dependency_unready"}
	record.GeneratedClientTag = "operator"
	record.PackageExportName = record.OperationID
	record.NamespacePathPrefix = "/v1/operator"
	return normalizeRouteRecord(record)
}
