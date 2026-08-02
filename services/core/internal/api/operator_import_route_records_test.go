package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestV2050OperatorImportRouteRecordsMatrix(t *testing.T) {
	all := RuntimeRouteRecords(testBuildInfo())
	want := map[string]struct {
		method, path, request, response, capability, predicate, namespace string
		idempotency                                                       string
		internal, hidden                                                  bool
	}{
		"createMappingRun":                       {http.MethodPost, "/v1/mapping/runs", "CreateMappingRunRequest", "MappingRunEnvelope", "mapping.run.create", "operator_tenant_membership", "/v1/mapping", "v2-035.mapping.run.create.v1", false, false},
		"getMappingRun":                          {http.MethodGet, "/v1/mapping/runs/{mapping_run_id}", "GetMappingRunRequest", "MappingRunEnvelope", "mapping.run.read", "operator_tenant_membership", "/v1/mapping", "", false, false},
		"listMappingSuggestions":                 {http.MethodGet, "/v1/mapping/runs/{mapping_run_id}/suggestions", "ListMappingSuggestionsRequest", "MappingSuggestionPageEnvelope", "mapping.run.read", "operator_tenant_membership", "/v1/mapping", "", false, false},
		"reviewMappingSuggestion":                {http.MethodPost, "/v1/mapping/suggestions/{suggestion_id}/decision", "ReviewMappingSuggestionRequest", "MappingSuggestionEnvelope", "mapping.suggestion.review", "operator_tenant_membership", "/v1/mapping", "v2-035.mapping.suggestion.decision.v1", false, false},
		"createMappingProfile":                   {http.MethodPost, "/v1/mapping/runs/{mapping_run_id}/profiles", "CreateMappingProfileRequest", "MappingProfileEnvelope", "mapping.profile.create", "operator_tenant_membership", "/v1/mapping", "v2-035.mapping.profile.create.v1", false, false},
		"activateMappingProfile":                 {http.MethodPost, "/v1/mapping/profiles/{mapping_profile_id}/activate", "ActivateMappingProfileRequest", "MappingProfileEnvelope", "mapping.profile.activate", "operator_tenant_membership", "/v1/mapping", "v2-035.mapping.profile.activate.v1", false, false},
		"revokeMappingProfile":                   {http.MethodPost, "/v1/mapping/profiles/{mapping_profile_id}/revoke", "RevokeMappingProfileRequest", "MappingProfileEnvelope", "mapping.profile.revoke", "operator_tenant_membership", "/v1/mapping", "v2-035.mapping.profile.revoke.v1", false, false},
		"getMappingProfile":                       {http.MethodGet, "/v1/mapping/profiles/{mapping_profile_id}", "GetMappingProfileRequest", "MappingProfileEnvelope", "mapping.profile.read", "operator_tenant_membership", "/v1/mapping", "", false, false},
		"createCatalogImportRun":                 {http.MethodPost, "/v1/catalog-import/runs", "CreateCatalogImportRunRequest", "CatalogImportRunEnvelope", "catalog.import.run.create", predicateCatalogImportScope, operatorImportNamespace, "catalog_import.create", false, false},
		"getCatalogImportRun":                    {http.MethodGet, "/v1/catalog-import/runs/{import_run_id}", "GetCatalogImportRunRequest", "CatalogImportRunEnvelope", "catalog.import.run.read", predicateCatalogImportScope, operatorImportNamespace, "", false, false},
		"validateCatalogImportRun":               {http.MethodPost, "/v1/catalog-import/runs/{import_run_id}/validate", "ValidateCatalogImportRunRequest", "CatalogImportRunEnvelope", "catalog.import.validate", predicateCatalogImportScope, operatorImportNamespace, "catalog_import.validate", false, false},
		"getCatalogImportPreview":                {http.MethodGet, "/v1/catalog-import/runs/{import_run_id}/preview", "GetCatalogImportPreviewRequest", "CatalogImportPreviewEnvelope", "catalog.import.run.read", predicateCatalogImportScope, operatorImportNamespace, "", false, false},
		"recordCatalogImportDecision":            {http.MethodPost, "/v1/catalog-import/rows/{decision_id}", "RecordCatalogImportDecisionRequest", "CatalogImportDecisionEnvelope", "catalog.import.decision.write", predicateCatalogImportScope, operatorImportNamespace, "catalog_import.decision", false, false},
		"bindCatalogImportRowIdentity":           {http.MethodPost, "/v1/catalog-import/rows/{decision_id}/identity-binding", "BindCatalogImportRowIdentityRequest", "CatalogIdentityBindingEnvelope", "catalog.import.decision.write", predicateCatalogImportScope, operatorImportNamespace, "catalog_import.identity_binding", false, false},
		"approveCatalogImportRun":                {http.MethodPost, "/v1/catalog-import/runs/{import_run_id}/approve", "ApproveCatalogImportRunRequest", "CatalogImportApprovalEnvelope", "catalog.import.approve", predicateCatalogImportScope, operatorImportNamespace, "catalog_import.approve", false, false},
		"applyCatalogImportRun":                  {http.MethodPost, "/v1/catalog-import/runs/{import_run_id}/apply", "ApplyCatalogImportRunRequest", "CatalogImportApplyEnvelope", "catalog.import.apply", predicateCatalogImportScope, operatorImportNamespace, "catalog_import.apply", false, false},
		"repairCatalogImportRun":                 {http.MethodPost, "/v1/catalog-import/runs/{import_run_id}/repair", "RepairCatalogImportRunRequest", "CatalogImportRepairEnvelope", "catalog.import.repair", predicateCatalogImportScope, operatorImportNamespace, "catalog_import.repair", false, false},
		"getCatalogImportRowActionCoordinate":    {http.MethodGet, "/v1/catalog-import/runs/{import_run_id}/rows/{staged_row_id}/action-coordinate", "GetCatalogImportRowActionCoordinateRequest", "CatalogImportRowActionCoordinateEnvelope", "catalog.import.decision.write", predicateCatalogImportScope, operatorImportNamespace, "", false, false},
		"getCurrentCommercialConfiguration":      {http.MethodGet, "/v1/operator/commercial-configuration", "GetCurrentCommercialConfigurationRequest", "CommercialConfigurationCurrentEnvelope", "commercial.configuration.read", predicateCommercialScope, "/v1/operator", "", false, false},
		"activateCommercialConfiguration":        {http.MethodPost, "/v1/operator/commercial-configuration/activations", "ActivateCommercialConfigurationRequest", "CommercialConfigurationActivationEnvelope", "commercial.configuration.activate", predicateCommercialScope, "/v1/operator", "commercial.configuration.activate.v1", false, false},
		"getOperatorImportPublishedConfirmation": {http.MethodGet, "/v1/operator/imports/{import_run_id}/published-confirmation", "GetOperatorImportPublishedConfirmationRequest", "CatalogPublishedImportConfirmationEnvelope", "catalog.import.run.read", predicateCatalogImportScope, "/v1/operator", "", false, false},
	}
	wantExpected := map[string][]string{
		"createMappingRun":                       nil,
		"getMappingRun":                          nil,
		"listMappingSuggestions":                 nil,
		"reviewMappingSuggestion":                {"body.expected_version"},
		"createMappingProfile":                   nil,
		"activateMappingProfile":                 {"body.expected_version"},
		"revokeMappingProfile":                   {"body.expected_version"},
		"getMappingProfile":                       nil,
		"createCatalogImportRun":                 nil,
		"getCatalogImportRun":                    nil,
		"validateCatalogImportRun":               {"body.expected_run_version"},
		"getCatalogImportPreview":                nil,
		"recordCatalogImportDecision":            {"body.expected_run_version", "body.expected_row_version"},
		"bindCatalogImportRowIdentity":           {"body.expected_run_version", "body.expected_row_version"},
		"approveCatalogImportRun":                {"body.expected_run_version"},
		"applyCatalogImportRun":                  {"body.expected_run_version", "body.expected_apply_version"},
		"repairCatalogImportRun":                 {"body.expected_run_version", "body.expected_apply_version"},
		"getCatalogImportRowActionCoordinate":    nil,
		"getCurrentCommercialConfiguration":      nil,
		"activateCommercialConfiguration":        {"body.expected_version"},
		"getOperatorImportPublishedConfirmation": nil,
	}
	wantReadErrors := []string{
		"audit.write_unavailable",
		"auth.capability_denied",
		"object.not_found",
		"rate.limit_exceeded",
		"request.validation_failed",
		"system.dependency_unready",
	}
	wantRowCoordinateErrors := append(append([]string(nil), wantReadErrors...), "catalog_import.feature_disabled")
	seen := map[string]bool{}
	public := 0
	for _, record := range all {
		candidate, ok := want[record.OperationID]
		if !ok {
			continue
		}
		seen[record.OperationID] = true
		public++
		if record.Method != candidate.method || record.Path != candidate.path || record.RequestSchema != candidate.request || record.ResponseSchema != candidate.response || record.Capability != candidate.capability || record.ObjectPredicate != candidate.predicate || record.NamespacePathPrefix != candidate.namespace || record.IdempotencyScope != candidate.idempotency || record.AuthClass != AuthClassBearer || record.AuthAudience != "tenant_member" || record.AuthAdapter != "ZapnaAuthAdapter" || record.TenantSource != TenantSourceJWTMembership || record.APIMajor != 1 || record.SchemaVersion != operatorImportSchemaVersion || record.LifecycleStatus != "active" || record.Internal != candidate.internal || record.Hidden != candidate.hidden {
			t.Fatalf("route %s metadata = %#v", record.OperationID, record)
		}
		if got := wantExpected[record.OperationID]; !slices.Equal(record.ExpectedVersionFields, got) {
			t.Fatalf("route %s expected-version fields = %#v, want %#v", record.OperationID, record.ExpectedVersionFields, got)
		}
		if record.RateLimitPolicyKey == "" || record.AuditEvent == "" {
			t.Fatalf("route %s missing rate/audit metadata: %#v", record.OperationID, record)
		}
		if (record.IdempotencyScope == "") != (record.IdempotencyStrategy == "") ||
			(record.IdempotencyScope != "" && record.IdempotencyStrategy != IdempotencyStrategyStoredResponse) {
			t.Fatalf("route %s inconsistent idempotency metadata: scope=%q strategy=%q", record.OperationID, record.IdempotencyScope, record.IdempotencyStrategy)
		}
		if record.StepUpAction != "" && (record.Method != http.MethodPost || len(record.ExpectedVersionFields) == 0) {
			t.Fatalf("route %s inconsistent protected-action metadata: %#v", record.OperationID, record)
		}
		if record.OperationID == "getCatalogImportRun" || record.OperationID == "getCatalogImportPreview" || record.OperationID == "getCatalogImportRowActionCoordinate" {
			gotErrors := append([]string(nil), record.ErrorCodes...)
			slices.Sort(gotErrors)
			wantErrors := wantReadErrors
			if record.OperationID == "getCatalogImportRowActionCoordinate" {
				wantErrors = wantRowCoordinateErrors
			}
			slices.Sort(wantErrors)
			if !slices.Equal(gotErrors, wantErrors) {
				t.Fatalf("route %s error codes = %#v, want %#v", record.OperationID, gotErrors, wantErrors)
			}
		}
		if record.OperationID == "getMappingProfile" {
			for _, expectedError := range wantReadErrors {
				if !slices.Contains(record.ErrorCodes, expectedError) {
					t.Fatalf("route %s missing read error %q: %#v", record.OperationID, expectedError, record.ErrorCodes)
				}
			}
		}
		if record.OperationID == "listMappingSuggestions" {
			if record.Pagination == nil || record.Pagination.DefaultLimit != 25 || record.Pagination.MaxLimit != 100 {
				t.Fatalf("route %s pagination = %#v, want default 25 and max 100", record.OperationID, record.Pagination)
			}
			op, err := OperationFromRouteRecord(record)
			if err != nil {
				t.Fatalf("route %s operation conversion: %v", record.OperationID, err)
			}
			pagination, ok := op.Extensions["x-zapna-pagination"].(*PaginationMetadata)
			if !ok || pagination == nil || pagination.DefaultLimit != 25 || pagination.MaxLimit != 100 {
				t.Fatalf("route %s OpenAPI pagination = %#v, want default 25 and max 100", record.OperationID, op.Extensions["x-zapna-pagination"])
			}
		}
		if record.OperationID == "getCatalogImportPreview" {
			wantCursorFields := []string{"source_sheet_name", "source_row_number", "staged_row_id", "row_sha256"}
			if record.Pagination == nil || !slices.Equal(record.Pagination.CursorFields, wantCursorFields) ||
				record.Pagination.DefaultLimit != 100 || record.Pagination.MaxLimit != 200 {
				t.Fatalf("route %s pagination = %#v", record.OperationID, record.Pagination)
			}
			op, err := OperationFromRouteRecord(record)
			if err != nil {
				t.Fatalf("route %s operation conversion: %v", record.OperationID, err)
			}
			pagination, ok := op.Extensions["x-zapna-pagination"].(*PaginationMetadata)
			if !ok || pagination == nil || !slices.Equal(pagination.CursorFields, wantCursorFields) ||
				pagination.DefaultLimit != 100 || pagination.MaxLimit != 200 || pagination.AllowedFilters == nil {
				t.Fatalf("route %s OpenAPI pagination = %#v", record.OperationID, op.Extensions["x-zapna-pagination"])
			}
		}
		if err := ValidateRouteRecord(record); err != nil {
			t.Fatalf("route %s invalid: %v", record.OperationID, err)
		}
	}
	if public != len(want) {
		t.Fatalf("operator import public route count = %d, want %d", public, len(want))
	}
	for operationID := range want {
		if !seen[operationID] {
			t.Fatalf("missing operator import route %s", operationID)
		}
	}

	internalCount := 0
	for _, record := range all {
		if record.OperationID == "internalGetMappingRun" || record.OperationID == "internalGetMappingProfile" {
			internalCount++
			if !record.Internal || !record.Hidden || record.AuthClass != AuthClassServiceToken || record.AuthAudience != "internal" {
				t.Fatalf("internal mapping route listener metadata = %#v", record)
			}
		}
	}
	if internalCount != 2 {
		t.Fatalf("internal mapping route count = %d, want 2", internalCount)
	}
	keys := map[string]bool{}
	for _, record := range all {
		key := record.Method + " " + record.Path + " v" + fmt.Sprint(record.APIMajor)
		if keys[key] {
			t.Fatalf("duplicate runtime route key %s", key)
		}
		keys[key] = true
	}
}

func TestV2050OperatorImportDuplicateFixtureIsSameRouteKey(t *testing.T) {
	path := filepath.Join("..", "apiversioning", "testdata", "v2-050-operator-import-duplicate-route-rows.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read duplicate fixture: %v", err)
	}
	var fixture struct {
		Rows []struct {
			RouteVersionID string `json:"route_version_id"`
			RoutePattern   string `json:"route_pattern"`
			Method         string `json:"method"`
			APIMajor       int    `json:"api_major"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatalf("decode duplicate fixture: %v", err)
	}
	if len(fixture.Rows) != 2 || fixture.Rows[0].RouteVersionID == fixture.Rows[1].RouteVersionID {
		t.Fatalf("fixture rows = %#v", fixture.Rows)
	}
	if fixture.Rows[0].Method != fixture.Rows[1].Method || fixture.Rows[0].RoutePattern != fixture.Rows[1].RoutePattern || fixture.Rows[0].APIMajor != fixture.Rows[1].APIMajor {
		t.Fatalf("fixture does not contain duplicate normalized route key: %#v", fixture.Rows)
	}
}
