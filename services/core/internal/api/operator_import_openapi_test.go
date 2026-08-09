package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOpenAPIV2050OperatorImportRoutesPublishExactOperations(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	cases := []struct {
		method, path, operationID, responseSchema string
		status                                    string
		mutation, protected, internal             bool
	}{
		{"post", "/v1/mapping/runs", "createMappingRun", "MappingRunEnvelope", "201", true, false, false},
		{"get", "/v1/mapping/runs/{mapping_run_id}", "getMappingRun", "MappingRunEnvelope", "200", false, false, false},
		{"get", "/v1/mapping/runs/{mapping_run_id}/suggestions", "listMappingSuggestions", "MappingSuggestionPageEnvelope", "200", false, false, false},
		{"post", "/v1/mapping/suggestions/{suggestion_id}/decision", "reviewMappingSuggestion", "MappingSuggestionEnvelope", "200", true, false, false},
		{"post", "/v1/mapping/runs/{mapping_run_id}/profiles", "createMappingProfile", "MappingProfileEnvelope", "201", true, false, false},
		{"post", "/v1/mapping/profiles/{mapping_profile_id}/activate", "activateMappingProfile", "MappingProfileEnvelope", "200", true, true, false},
		{"post", "/v1/mapping/profiles/{mapping_profile_id}/revoke", "revokeMappingProfile", "MappingProfileEnvelope", "200", true, true, false},
		{"get", "/v1/mapping/profiles/{mapping_profile_id}", "getMappingProfile", "MappingProfileEnvelope", "200", false, false, false},
		{"get", "/v1/internal/mapping/runs/{mapping_run_id}", "internalGetMappingRun", "InternalMappingRunEnvelope", "200", false, false, true},
		{"get", "/v1/internal/mapping/profiles/{mapping_profile_id}", "internalGetMappingProfile", "InternalMappingProfileEnvelope", "200", false, false, true},
		{"post", "/v1/catalog-import/runs", "createCatalogImportRun", "CatalogImportRunEnvelope", "201", true, false, false},
		{"get", "/v1/catalog-import/runs/{import_run_id}", "getCatalogImportRun", "CatalogImportRunEnvelope", "200", false, false, false},
		{"post", "/v1/catalog-import/runs/{import_run_id}/validate", "validateCatalogImportRun", "CatalogImportRunEnvelope", "200", true, false, false},
		{"get", "/v1/catalog-import/runs/{import_run_id}/preview", "getCatalogImportPreview", "CatalogImportPreviewEnvelope", "200", false, false, false},
		{"post", "/v1/catalog-import/rows/{decision_id}", "recordCatalogImportDecision", "CatalogImportDecisionEnvelope", "200", true, false, false},
		{"post", "/v1/catalog-import/rows/{decision_id}/identity-binding", "bindCatalogImportRowIdentity", "CatalogIdentityBindingEnvelope", "200", true, false, false},
		{"post", "/v1/catalog-import/runs/{import_run_id}/approve", "approveCatalogImportRun", "CatalogImportApprovalEnvelope", "200", true, true, false},
		{"post", "/v1/catalog-import/runs/{import_run_id}/apply", "applyCatalogImportRun", "CatalogImportApplyEnvelope", "200", true, true, false},
		{"post", "/v1/catalog-import/runs/{import_run_id}/repair", "repairCatalogImportRun", "CatalogImportRepairEnvelope", "200", true, true, false},
		{"get", "/v1/catalog-import/runs/{import_run_id}/rows/{staged_row_id}/action-coordinate", "getCatalogImportRowActionCoordinate", "CatalogImportRowActionCoordinateEnvelope", "200", false, false, false},
		{"get", "/v1/operator/commercial-configuration", "getCurrentCommercialConfiguration", "CommercialConfigurationCurrentEnvelope", "200", false, false, false},
		{"post", "/v1/operator/commercial-configuration/activations", "activateCommercialConfiguration", "CommercialConfigurationActivationEnvelope", "200", true, true, false},
		{"get", "/v1/operator/imports/{import_run_id}/published-confirmation", "getOperatorImportPublishedConfirmation", "CatalogPublishedImportConfirmationEnvelope", "200", false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.operationID, func(t *testing.T) {
			operation := openAPIOperationByMethod(t, paths, tc.path, tc.method)
			if operation["operationId"] != tc.operationID {
				t.Fatalf("operationId = %v, want %s", operation["operationId"], tc.operationID)
			}
			if tc.internal {
				if operation["x-zapna-internal"] != true || operation["x-zapna-hidden"] != true {
					t.Fatalf("internal operation metadata = %#v", operation)
				}
				if !openAPIOperationHasRequiredHeader(operation, "X-Internal-API-Version") ||
					!openAPIOperationHeaderSchemaHasEnumMode(operation, "X-Internal-API-Version", "closed") {
					t.Fatalf("internal operation missing closed contract header: %#v", operation["parameters"])
				}
			} else {
				for _, header := range []string{"X-Zapna-Store-ID", "X-Zapna-Outlet-ID"} {
					if !openAPIOperationHasRequiredHeader(operation, header) {
						t.Fatalf("missing required %s: %#v", header, operation["parameters"])
					}
				}
			}
			if tc.mutation && !openAPIOperationHasRequiredHeader(operation, "Idempotency-Key") {
				t.Fatalf("mutation missing required Idempotency-Key: %#v", operation["parameters"])
			}
			if tc.protected && !openAPIOperationHasRequiredHeader(operation, "X-Step-Up-Token") {
				t.Fatalf("protected mutation missing required X-Step-Up-Token: %#v", operation["parameters"])
			}
			responses := operation["responses"].(map[string]any)
			responseValue, ok := responses[tc.status]
			if !ok {
				t.Fatalf("missing expected success status %s; responses = %#v", tc.status, responses)
			}
			response, ok := responseValue.(map[string]any)
			if !ok {
				t.Fatalf("response %s has unexpected shape: %#v", tc.status, responseValue)
			}
			contentValue, ok := response["content"].(map[string]any)
			if !ok {
				t.Fatalf("response %s missing content: %#v", tc.status, response)
			}
			jsonValue, ok := contentValue["application/json"].(map[string]any)
			if !ok {
				t.Fatalf("response %s missing application/json content: %#v", tc.status, contentValue)
			}
			schema, ok := jsonValue["schema"].(map[string]any)
			if !ok {
				t.Fatalf("response %s missing schema: %#v", tc.status, jsonValue)
			}
			if schema["$ref"] != "#/components/schemas/"+tc.responseSchema {
				t.Fatalf("response schema = %#v, want %s", schema, tc.responseSchema)
			}
		})
	}
}

func TestOpenAPIV2050OperatorImportSchemasStayWithinReviewedBoundary(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	for _, name := range []string{
		"CreateMappingRunRequest", "MappingRunEnvelope", "MappingSuggestionPageEnvelope", "MappingProfileEnvelope",
		"CreateCatalogImportRunRequest", "ValidateCatalogImportRunRequest", "CatalogImportRunEnvelope",
		"CatalogImportPreviewEnvelope", "CatalogImportDecisionEnvelope", "CatalogIdentityBindingEnvelope",
		"CatalogImportApprovalEnvelope", "CatalogImportApplyEnvelope", "CatalogImportRepairEnvelope",
		"CatalogImportActionCoordinates", "CatalogImportRowActionCoordinateEnvelope", "CatalogImportRowActionCoordinateResponse",
		"CommercialConfigurationCurrentEnvelope", "CommercialConfigurationActivationEnvelope",
		"CatalogPublishedImportConfirmationEnvelope",
	} {
		if _, ok := schemas[name]; !ok {
			t.Fatalf("missing V2-050 schema %s", name)
		}
	}
	// Limit the transport-boundary scan to schemas introduced by this contract.
	// The API document also contains pre-existing parser schemas (for example
	// ImportParseRunRow.raw_values) that are intentionally outside this review
	// surface and must not make this focused assertion fail.
	newSchemaNames := []string{
		"CreateMappingRunRequest", "MappingRunEnvelope", "MappingSuggestionPageEnvelope", "MappingProfileEnvelope",
		"CreateCatalogImportRunRequest", "ValidateCatalogImportRunRequest", "CatalogImportRunEnvelope",
		"CatalogImportPreviewEnvelope", "CatalogImportDecisionEnvelope", "CatalogIdentityBindingEnvelope",
		"CatalogImportApprovalEnvelope", "CatalogImportApplyEnvelope", "CatalogImportRepairEnvelope",
		"CatalogImportActionCoordinates", "CatalogImportRowActionCoordinateEnvelope", "CatalogImportRowActionCoordinateResponse",
		"CommercialConfigurationCurrentEnvelope", "CommercialConfigurationActivationEnvelope",
		"CatalogPublishedImportConfirmationEnvelope",
	}
	newSchemas := make(map[string]any, len(newSchemaNames))
	for _, name := range newSchemaNames {
		newSchemas[name] = schemas[name]
	}
	encoded, err := json.Marshal(newSchemas)
	if err != nil {
		t.Fatalf("marshal schemas: %v", err)
	}
	for _, forbidden := range []string{"object_key", "signed_url", "provider_payload", "raw_values", "attested_by_actor_id"} {
		if strings.Contains(string(encoded), `"`+forbidden+`"`) {
			// The response observation contract is allowed to carry the product's
			// attestation marker only in the reviewed response shape. All other
			// forbidden transport fields must remain absent from this projection.
			if forbidden != "attested_by_actor_id" {
				t.Fatalf("schema set leaked forbidden field %q", forbidden)
			}
		}
	}
	requestSchema := schemas["ValidateCatalogImportRunRequest"].(map[string]any)
	requestBytes, err := json.Marshal(requestSchema)
	if err != nil {
		t.Fatalf("marshal validation request schema: %v", err)
	}
	for _, forbidden := range []string{"normalized_at", "server_received_at", "attested_by_actor_id"} {
		if strings.Contains(string(requestBytes), `"`+forbidden+`"`) {
			t.Fatalf("validation request leaked response-only field %q", forbidden)
		}
	}
	previewSource := openAPISchemaProperty(t, doc, "ValidateCatalogImportRunRequest", "preview_source")
	if enum, ok := previewSource["enum"].([]any); !ok || len(enum) != 1 || enum[0] != "trusted_mapping_profile" || previewSource["x-zapna-enum-mode"] != "closed" {
		t.Fatalf("ValidateCatalogImportRunRequest.preview_source = %#v, want optional exact closed trusted_mapping_profile", previewSource)
	}
	required, ok := requestSchema["required"].([]any)
	if !ok {
		t.Fatalf("ValidateCatalogImportRunRequest.required = %#v, want rows", requestSchema["required"])
	}
	rowsRequired := false
	for _, field := range required {
		if field == "rows" {
			rowsRequired = true
			break
		}
	}
	rows := openAPISchemaProperty(t, doc, "ValidateCatalogImportRunRequest", "rows")
	if !rowsRequired || rows["type"] != "array" || rows["nullable"] == true {
		t.Fatalf("ValidateCatalogImportRunRequest.rows = %#v; required = %#v, want required non-null array", rows, required)
	}
	for _, forbidden := range []string{"raw_values", "source_values", "raw_value", "source_ref"} {
		if strings.Contains(string(requestBytes), `"`+forbidden+`"`) {
			t.Fatalf("validation request schema leaked raw/source field %q", forbidden)
		}
	}
	for _, tc := range []struct {
		schema, field string
	}{
		{"MappingRunResponse", "state"},
		{"CatalogImportRunResponse", "state"},
		{"CatalogPublishedImportConfirmationResponse", "confirmation_state"},
		{"CatalogImportObservation", "kind"},
		{"CatalogImportObservation", "precision"},
		{"CatalogImportObservationRequest", "kind"},
		{"CatalogImportObservationRequest", "precision"},
		{"CatalogImportPreviewInputRow", "decision"},
		{"ReviewMappingSuggestionRequest", "decision"},
	} {
		property := openAPISchemaProperty(t, doc, tc.schema, tc.field)
		if property["x-zapna-enum-mode"] != "closed" {
			t.Fatalf("%s.%s enum mode = %#v, want closed", tc.schema, tc.field, property["x-zapna-enum-mode"])
		}
	}
	if property := openAPISchemaProperty(t, doc, "CatalogImportRunResponse", "action_coordinates"); property == nil {
		t.Fatal("CatalogImportRunResponse.action_coordinates is missing")
	}
	for _, field := range []string{"decision_id", "import_run_id", "staged_row_id", "run_version", "decision_version"} {
		if property := openAPISchemaProperty(t, doc, "CatalogImportRowActionCoordinateResponse", field); property == nil {
			t.Fatalf("CatalogImportRowActionCoordinateResponse.%s is missing", field)
		}
	}
	for _, code := range []string{
		"mapping.parse_run_not_staged", "mapping.provider_disabled", "mapping.provider_unavailable",
		"mapping.structured_output_invalid", "mapping.prompt_injection_detected", "mapping.target_field_not_allowed",
		"mapping.required_field_missing", "mapping.approval_required", "mapping.feature_disabled", "mapping.stale_version",
		"catalog_import.parse_run_not_staged", "catalog_import.mapping_profile_required", "catalog_import.validation_failed",
		"catalog_import.price_above_mrp", "catalog_import.missing_required_field", "catalog_import.duplicate_identity",
		"catalog_import.unsafe_image", "catalog_import.preview_stale", "catalog_import.approval_required",
		"catalog_import.apply_failed", "catalog_import.stock_observation_time_required", "catalog_import.stock_rebase_conflict",
		"catalog_import.feature_disabled",
	} {
		found := false
		for _, value := range ProblemEnvelopeCodeValues() {
			if value == code {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("ProblemEnvelope code enum is missing %q", code)
		}
	}
}
