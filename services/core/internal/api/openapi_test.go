package api

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/zapna/core/internal/buildinfo"
)

func testBuildInfo() buildinfo.Info {
	return buildinfo.Info{
		Service:       "core",
		Version:       "v1",
		Owner:         "Backend/SRE",
		BuildSHA:      "abc1234",
		SchemaVersion: "core.v1",
	}
}

func TestBuildAPIRegistersV2004BaseRoutesThroughHuma(t *testing.T) {
	app := BuildAPI(testBuildInfo())

	var _ huma.API = app
	for _, path := range []string{"/health", "/readiness", "/metrics", "/v1/openapi.json", "/v1/version", "/v1/_meta/version-policy", "/v1/_meta/routes", "/v1/_meta/api-namespaces", "/v1/_meta/web-build", "/v1/_meta/support/blocked-client", "/v1/auth/.well-known/jwks.json", "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}"} {
		if app.OpenAPI().Paths[path] == nil || app.OpenAPI().Paths[path].Get == nil {
			t.Fatalf("%s is not registered in Huma OpenAPI paths", path)
		}
	}
	for _, path := range []string{"/v1/auth/otp/send", "/v1/auth/otp/verify", "/v1/auth/session/context", "/v1/auth/step-up/challenges", "/v1/auth/step-up/challenges/{challenge_id}/verify", "/v1/auth/logout", "/v1/auth/logout-all", "/v1/internal/source-truth/guardrails/check"} {
		if app.OpenAPI().Paths[path] == nil || app.OpenAPI().Paths[path].Post == nil {
			t.Fatalf("%s is not registered as a POST Huma OpenAPI path", path)
		}
	}
	if app.OpenAPI().Paths["/v1/auth/sessions"] == nil || app.OpenAPI().Paths["/v1/auth/sessions"].Get == nil {
		t.Fatalf("/v1/auth/sessions is not registered as a GET Huma OpenAPI path")
	}
	if app.OpenAPI().Paths["/v1/auth/sessions/{session_id}"] == nil || app.OpenAPI().Paths["/v1/auth/sessions/{session_id}"].Delete == nil {
		t.Fatalf("/v1/auth/sessions/{session_id} is not registered as a DELETE Huma OpenAPI path")
	}
	for _, path := range []string{"/healthz", "/readyz"} {
		if app.OpenAPI().Paths[path] != nil {
			t.Fatalf("%s must not be a canonical V2-004 OpenAPI path", path)
		}
	}
}

func TestOpenAPISnapshotIncludesV2004RouteMetadataAndProblemRefs(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}

	if doc["openapi"] != "3.1.0" {
		t.Fatalf("openapi version = %v, want 3.1.0", doc["openapi"])
	}

	paths := doc["paths"].(map[string]any)
	for _, path := range []string{"/health", "/readiness", "/metrics", "/v1/openapi.json", "/v1/version", "/v1/_meta/version-policy", "/v1/_meta/routes", "/v1/_meta/api-namespaces", "/v1/_meta/web-build", "/v1/_meta/support/blocked-client", "/v1/auth/.well-known/jwks.json", "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}"} {
		get := openAPIOperation(t, paths, path)
		if get["operationId"] == "" {
			t.Fatalf("%s is missing operationId", path)
		}
		for _, extension := range []string{
			"x-zapna-tenant-source",
			"x-zapna-auth-class",
			"x-zapna-capability",
			"x-zapna-object-auth",
			"x-zapna-rate-limit",
			"x-zapna-audit-event",
			"x-zapna-error-codes",
			"x-zapna-generated-client-tag",
			"x-zapna-package-export",
			"x-zapna-api-major",
			"x-zapna-schema-version",
			"x-zapna-namespace-path-prefix",
			"x-zapna-route-lifecycle-status",
		} {
			if _, ok := get[extension]; !ok {
				t.Fatalf("%s is missing required extension %s", path, extension)
			}
		}
		responses := get["responses"].(map[string]any)
		defaultResponse := responses["default"].(map[string]any)
		content := defaultResponse["content"].(map[string]any)
		problemContent := content["application/problem+json"].(map[string]any)
		schema := problemContent["schema"].(map[string]any)
		if schema["$ref"] != "#/components/schemas/ProblemEnvelope" {
			t.Fatalf("%s default problem response ref = %v", path, schema["$ref"])
		}
	}

	components := doc["components"].(map[string]any)
	securitySchemes := components["securitySchemes"].(map[string]any)
	for _, scheme := range []string{"BearerAuth", "InternalNetworkAuth", "InternalContractTokenAuth", "ServiceTokenAuth", "ProviderSignatureAuth"} {
		if _, ok := securitySchemes[scheme]; !ok {
			t.Fatalf("OpenAPI components are missing security scheme %s", scheme)
		}
	}
	schemas := components["schemas"].(map[string]any)
	if _, ok := schemas["ProblemEnvelope"]; !ok {
		t.Fatalf("OpenAPI components are missing ProblemEnvelope")
	}
	problemSchema := schemas["ProblemEnvelope"].(map[string]any)
	problemProperties := problemSchema["properties"].(map[string]any)
	problemCode := problemProperties["code"].(map[string]any)
	if problemCode["x-zapna-enum-mode"] != "open" {
		t.Fatalf("ProblemEnvelope.code x-zapna-enum-mode = %v, want open", problemCode["x-zapna-enum-mode"])
	}
	for _, schemaName := range []string{"ReadinessResponse", "DependencyStatus", "RouteInventoryEnvelope", "RouteInventoryData", "PublicRoute", "NamespaceInventoryEnvelope", "NamespaceInventoryData", "PublicNamespace", "VersionEnvelope", "VersionPolicyEnvelope", "WebBuildEnvelope", "WebBuildDecision", "BlockedClientSupportEnvelope", "StepUpJWKS", "StepUpJWK", "SourceTruthGuardrailCheckRequest", "SourceTruthGuardrailCheckEnvelope", "SourceTruthGuardrailCheckResponse", "SourceTruthDiagnosticsEnvelope", "SourceTruthDiagnosticsResponse", "SourceTruthDiagnosticsEventCount"} {
		if _, ok := schemas[schemaName]; !ok {
			t.Fatalf("OpenAPI components are missing typed inventory schema %s", schemaName)
		}
	}
	if _, ok := schemas["ErrorEnvelope"]; ok {
		t.Fatalf("legacy ErrorEnvelope schema must not be emitted")
	}
}

func TestOpenAPIProblemEnvelopeIncludesV2029UploadTaxonomyAndExamples(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	problemSchema := schemas["ProblemEnvelope"].(map[string]any)
	properties := problemSchema["properties"].(map[string]any)
	codeSchema := properties["code"].(map[string]any)
	codeValues, ok := codeSchema["enum"].([]any)
	if !ok {
		t.Fatalf("ProblemEnvelope.code enum = %#v, want array", codeSchema["enum"])
	}

	for _, want := range v2029UploadProblemExpectations() {
		if !containsAnyString(codeValues, want.code) {
			t.Errorf("ProblemEnvelope.code enum is missing %q", want.code)
		}

		record := RouteRecord{ErrorCodes: []string{want.code}}
		if !containsInt(problemStatusesForRoute(record), want.status) {
			t.Errorf("route status discovery omitted %d for %s", want.status, want.code)
		}
		example := openAPIProblemExample(strconv.Itoa(want.status), record, true)
		if example["code"] != want.code || example["status"] != want.status || example["retryable"] != want.retryable || example["detail"] != want.detail {
			t.Errorf("OpenAPI example for %s = %#v", want.code, example)
		}
	}
}

func TestOpenAPIV2029FreshProduceCreateOperationIsExactAndSafe(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	operation := openAPIOperationByMethod(t, paths, "/v1/uploads/fresh-produce-sheets", "post")
	if operation["operationId"] != "createFreshProduceSheetUpload" ||
		operation["x-zapna-capability"] != "upload.request" ||
		operation["x-zapna-auth-class"] != AuthClassBearer ||
		operation["x-zapna-auth-audience"] != "tenant_member" ||
		operation["x-zapna-internal"] != false ||
		operation["x-zapna-hidden"] != false ||
		operation["x-zapna-idempotency-scope"] != "upload.create.fresh_produce_sheet.v1" ||
		operation["x-zapna-idempotency-strategy"] != IdempotencyStrategyResourceRefresh ||
		operation["x-zapna-upload-guard"] != "uploads.fresh_produce_sheet.enabled" {
		t.Fatalf("fresh-produce operation metadata = %#v", operation)
	}
	for _, header := range []string{"Idempotency-Key", "X-Zapna-Store-ID", "X-Zapna-Outlet-ID"} {
		if !openAPIOperationHasRequiredHeader(operation, header) {
			t.Fatalf("fresh-produce create is missing required %s: %#v", header, operation["parameters"])
		}
	}

	requestContent := operation["requestBody"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)
	requestSchemaRef := requestContent["schema"].(map[string]any)["$ref"]
	if requestSchemaRef != "#/components/schemas/CreateFreshProduceSheetUploadRequest" {
		t.Fatalf("fresh-produce request schema = %v", requestSchemaRef)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	requestSchema := schemas["CreateFreshProduceSheetUploadRequest"].(map[string]any)
	properties := requestSchema["properties"].(map[string]any)
	for _, field := range []string{"original_filename", "content_type", "size_bytes", "sha256"} {
		if _, ok := properties[field]; !ok {
			t.Fatalf("fresh-produce request schema missing %s: %#v", field, properties)
		}
	}
	contentType := properties["content_type"].(map[string]any)
	wantContentTypes := []any{"text/csv", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"}
	if !reflect.DeepEqual(contentType["enum"], wantContentTypes) || contentType["x-zapna-enum-mode"] != "closed" {
		t.Fatalf("fresh-produce content_type schema = %#v, want exact closed CSV/XLSX enum", contentType)
	}
	sizeBytes := properties["size_bytes"].(map[string]any)
	if sizeBytes["minimum"] != float64(1) || sizeBytes["maximum"] != float64(15*1024*1024) {
		t.Fatalf("fresh-produce size_bytes schema = %#v, want 1..15 MiB", sizeBytes)
	}
	requestExample, _ := json.Marshal(requestContent["example"])
	for _, forbidden := range []string{"storage", "object_key", "version_id", "kms", "scanner", "row", "signed_url", "policy", "form_fields"} {
		if strings.Contains(strings.ToLower(string(requestExample)), forbidden) {
			t.Fatalf("fresh-produce request example leaked %q: %s", forbidden, requestExample)
		}
	}

	responses := operation["responses"].(map[string]any)
	created := responses["201"].(map[string]any)
	if _, ok := created["headers"].(map[string]any)["Cache-Control"]; !ok {
		t.Fatalf("fresh-produce create lost Cache-Control: %#v", created["headers"])
	}
	createdContent := created["content"].(map[string]any)["application/json"].(map[string]any)
	if createdContent["schema"].(map[string]any)["$ref"] != "#/components/schemas/CreateUploadEnvelope" {
		t.Fatalf("fresh-produce response schema = %#v", createdContent["schema"])
	}
	createdExample, _ := json.Marshal(createdContent["example"])
	if !strings.Contains(strings.ToLower(string(createdExample)), "transfer") {
		t.Fatalf("fresh-produce immediate create response lost transfer material: %s", createdExample)
	}

	safeKind := schemas["SafeMetadata"].(map[string]any)["properties"].(map[string]any)["kind"].(map[string]any)
	wantSafeKinds := []any{"stock_sheet", "fresh_produce_sheet", "product_image"}
	if !reflect.DeepEqual(safeKind["enum"], wantSafeKinds) || safeKind["x-zapna-enum-mode"] != "closed" {
		t.Fatalf("SafeMetadata.kind = %#v, want exact closed upload kinds", safeKind)
	}
}

func TestOpenAPIV2033RoutesPublishExactOperations(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	tests := []struct {
		method      string
		path        string
		operationID string
	}{
		{method: "post", path: "/v1/imports/parse-runs", operationID: "createImportParseRun"},
		{method: "get", path: "/v1/imports/parse-runs/{parse_run_id}", operationID: "getImportParseRun"},
		{method: "get", path: "/v1/imports/parse-runs/{parse_run_id}/rows", operationID: "listImportParseRunRows"},
		{method: "get", path: "/v1/internal/imports/parse-runs/{parse_run_id}/sample", operationID: "getImportParseRunSample"},
		{method: "get", path: "/v1/internal/imports/parse-runs/{parse_run_id}/handoff", operationID: "getImportParseRunHandoff"},
	}
	for _, test := range tests {
		t.Run(test.operationID, func(t *testing.T) {
			operation := openAPIOperationByMethod(t, paths, test.path, test.method)
			if operation["operationId"] != test.operationID {
				t.Fatalf("%s operationId = %v, want %s", test.path, operation["operationId"], test.operationID)
			}
		})
	}

	create := openAPIOperationByMethod(t, paths, "/v1/imports/parse-runs", "post")
	if !openAPIOperationHasRequiredHeader(create, "Idempotency-Key") {
		t.Fatalf("parse-run create is missing required Idempotency-Key: %#v", create["parameters"])
	}
	if _, ok := create["responses"].(map[string]any)["201"]; !ok {
		t.Fatalf("parse-run create responses = %#v, want 201 Created", create["responses"])
	}
	for _, path := range []string{
		"/v1/imports/parse-runs",
		"/v1/imports/parse-runs/{parse_run_id}",
		"/v1/imports/parse-runs/{parse_run_id}/rows",
	} {
		operation := openAPIOperationByMethod(t, paths, path, map[string]string{
			"/v1/imports/parse-runs":                     "post",
			"/v1/imports/parse-runs/{parse_run_id}":      "get",
			"/v1/imports/parse-runs/{parse_run_id}/rows": "get",
		}[path])
		for _, header := range []string{"X-Zapna-Store-ID", "X-Zapna-Outlet-ID"} {
			if !openAPIOperationHasRequiredHeader(operation, header) {
				t.Fatalf("%s is missing required %s: %#v", path, header, operation["parameters"])
			}
		}
	}
	for _, path := range []string{
		"/v1/internal/imports/parse-runs/{parse_run_id}/sample",
		"/v1/internal/imports/parse-runs/{parse_run_id}/handoff",
	} {
		operation := openAPIOperationByMethod(t, paths, path, "get")
		if !openAPIOperationHasRequiredHeader(operation, "X-Internal-API-Version") ||
			!openAPIOperationHeaderSchemaHasEnumMode(operation, "X-Internal-API-Version", "closed") {
			t.Fatalf("%s internal version header is not required and closed: %#v", path, operation["parameters"])
		}
		for _, header := range []string{"X-Zapna-Tenant-ID", "X-Zapna-Store-ID", "X-Zapna-Outlet-ID"} {
			if !openAPIOperationHasRequiredHeader(operation, header) {
				t.Fatalf("%s is missing required %s: %#v", path, header, operation["parameters"])
			}
		}
	}
}

func TestOpenAPIV2033ExamplesPublishRequiredSafeImportKind(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	for _, test := range []struct {
		method string
		path   string
		status string
	}{
		{method: "post", path: "/v1/imports/parse-runs", status: "201"},
		{method: "get", path: "/v1/imports/parse-runs/{parse_run_id}", status: "200"},
		{method: "get", path: "/v1/imports/parse-runs/{parse_run_id}/rows", status: "200"},
		{method: "get", path: "/v1/internal/imports/parse-runs/{parse_run_id}/sample", status: "200"},
		{method: "get", path: "/v1/internal/imports/parse-runs/{parse_run_id}/handoff", status: "200"},
	} {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			operation := openAPIOperationByMethod(t, paths, test.path, test.method)
			routeExample := operation["x-zapna-example"].(map[string]any)
			responseExample := operation["responses"].(map[string]any)[test.status].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["example"].(map[string]any)["data"].(map[string]any)
			if routeExample["import_kind"] != "stock_sheet" || responseExample["import_kind"] != "stock_sheet" {
				t.Fatalf("examples must publish matching safe import_kind: route=%#v response=%#v", routeExample, responseExample)
			}
			if test.path == "/v1/imports/parse-runs" || test.path == "/v1/imports/parse-runs/{parse_run_id}" {
				if routeExample["version"] != 1 {
					t.Fatalf("parse-run route examples must publish durable version 1: route=%#v", routeExample)
				}
			}
		})
	}
}

func TestOpenAPIV2033RouteSchemasStayWithinSafeParserBoundary(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	for _, name := range []string{
		"CreateImportParseRunRequest",
		"CreateImportParseRunEnvelope",
		"ImportParseRunSummaryEnvelope",
		"ImportParseRunRowsEnvelope",
		"ImportParseRunSampleEnvelope",
		"ImportParseRunHandoffEnvelope",
	} {
		if _, ok := schemas[name]; !ok {
			t.Fatalf("OpenAPI components are missing V2-033 schema %s", name)
		}
	}
	encoded, err := json.Marshal(schemas)
	if err != nil {
		t.Fatalf("marshal schemas: %v", err)
	}
	for _, forbidden := range []string{
		`"object_key"`,
		`"signed_url"`,
		`"filename"`,
		`"prompt"`,
		`"provider_payload"`,
		`"publication_authority"`,
	} {
		if bytes.Contains(encoded, []byte(forbidden)) {
			t.Fatalf("V2-033 OpenAPI schemas leaked forbidden field %s", forbidden)
		}
	}

	const uuidPattern = `^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`
	const digestPattern = `^sha256:[0-9a-f]{64}$`
	for _, test := range []struct {
		schema  string
		field   string
		pattern string
	}{
		{schema: "CreateImportParseRunRequest", field: "upload_id", pattern: uuidPattern},
		{schema: "ImportParseRunCreated", field: "parse_run_id", pattern: uuidPattern},
		{schema: "ImportParseRunSummary", field: "upload_sha256", pattern: digestPattern},
		{schema: "ImportParseRunRow", field: "row_hash", pattern: digestPattern},
		{schema: "ImportParseRunSample", field: "sample_hash", pattern: digestPattern},
		{schema: "ImportParseRunHandoff", field: "handoff_hash", pattern: digestPattern},
	} {
		t.Run(test.schema+"."+test.field, func(t *testing.T) {
			property := openAPISchemaProperty(t, doc, test.schema, test.field)
			if property["pattern"] != test.pattern {
				t.Fatalf("%s.%s pattern = %v, want %s", test.schema, test.field, property["pattern"], test.pattern)
			}
		})
	}

	for _, test := range []struct {
		schema string
		field  string
		want   []string
	}{
		{
			schema: "ImportParseRunSummary",
			field:  "state",
			want: []string{
				"created", "upload_verified", "parsing", "staged", "failed_upload_not_ready",
				"failed_unsafe_file", "failed_parser_error", "cancelled", "superseded",
			},
		},
		{schema: "ImportParseRunSummary", field: "source_format", want: []string{"csv", "xlsx"}},
		{schema: "ImportParseRunRow", field: "row_state", want: []string{"staged", "parser_error", "ignored_blank"}},
	} {
		t.Run(test.schema+"."+test.field, func(t *testing.T) {
			property := openAPISchemaProperty(t, doc, test.schema, test.field)
			values, ok := property["enum"].([]any)
			if !ok || len(values) != len(test.want) {
				t.Fatalf("%s.%s enum = %#v, want %v", test.schema, test.field, property["enum"], test.want)
			}
			if property["x-zapna-enum-mode"] != "closed" {
				t.Fatalf("%s.%s enum mode = %#v, want closed", test.schema, test.field, property["x-zapna-enum-mode"])
			}
			for _, want := range test.want {
				if !containsAnyString(values, want) {
					t.Fatalf("%s.%s enum = %#v, missing %s", test.schema, test.field, values, want)
				}
			}
		})
	}
}

func TestBaseProblemCodeSpecsIncludeV2004AuthTaxonomy(t *testing.T) {
	tests := []struct {
		code   string
		status int
	}{
		{code: "auth.missing", status: 401},
		{code: "auth.invalid_token", status: 401},
		{code: "auth.token_expired", status: 401},
	}

	for _, test := range tests {
		t.Run(test.code, func(t *testing.T) {
			problem := NewProblem(test.code, "11111111-1111-4111-8111-111111111111", nil, nil)
			if problem.Code != test.code {
				t.Fatalf("problem code = %q, want %q", problem.Code, test.code)
			}
			if problem.Status != test.status {
				t.Fatalf("problem status = %d, want %d", problem.Status, test.status)
			}
		})
	}
}

func TestBaseRuntimeRoutesDocumentInternalVersionAndMetricsText(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)

	for _, path := range []string{"/metrics", "/v1/openapi.json"} {
		get := openAPIOperation(t, paths, path)
		errorCodes := stringSliceExtension(t, get, "x-zapna-error-codes")
		if !containsString(errorCodes, "api.internal_version_unsupported") {
			t.Fatalf("%s x-zapna-error-codes = %v, want api.internal_version_unsupported", path, errorCodes)
		}
	}

	metrics := openAPIOperation(t, paths, "/metrics")
	responses := metrics["responses"].(map[string]any)
	success := responses["200"].(map[string]any)
	content := success["content"].(map[string]any)
	if _, ok := content["text/plain"]; !ok {
		t.Fatalf("/metrics 200 content = %#v, want text/plain", content)
	}
	if _, ok := content["application/json"]; ok {
		t.Fatalf("/metrics must not document JSON success content: %#v", content)
	}
}

func TestOpenAPIStableStatusRoutesKeepSameMajorProblemStatusSet(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}

	paths := doc["paths"].(map[string]any)
	for _, path := range []string{"/health", "/readiness"} {
		get := openAPIOperation(t, paths, path)
		responses := get["responses"].(map[string]any)
		if _, ok := responses["503"]; ok {
			t.Fatalf("%s must keep 503 behind the default problem envelope for same-major compatibility", path)
		}
		if _, ok := responses["default"]; !ok {
			t.Fatalf("%s missing default problem envelope", path)
		}
	}
}

func TestOpenAPIIncludesOTPAuthRoutesAndStableProblemMetadata(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	for _, tc := range []struct {
		path     string
		opID     string
		required []string
	}{
		{path: "/v1/auth/otp/send", opID: "sendAuthOTP", required: []string{"auth.rate_limited", "auth.provider_unavailable_fail_closed", "auth.device_risk_locked", "auth.invalid_phone_format", "auth.unsupported_client_version", "auth.audit_unavailable"}},
		{path: "/v1/auth/otp/verify", opID: "verifyAuthOTP", required: []string{"auth.otp_invalid", "auth.otp_expired", "auth.otp_max_attempts", "auth.otp_risk_denied", "auth.device_binding_failed", "auth.identity_adapter_unavailable", "auth.audit_unavailable"}},
	} {
		post := openAPIOperationByMethod(t, paths, tc.path, "post")
		if post["operationId"] != tc.opID {
			t.Fatalf("%s operationId = %v, want %s", tc.path, post["operationId"], tc.opID)
		}
		if post["x-zapna-auth-class"] != AuthClassNone || post["x-zapna-auth-adapter"] != "ZapnaAuthAdapter" {
			t.Fatalf("%s auth metadata = auth_class:%v adapter:%v", tc.path, post["x-zapna-auth-class"], post["x-zapna-auth-adapter"])
		}
		idempotencyScope, _ := post["x-zapna-idempotency-scope"].(string)
		if tc.path == "/v1/auth/session/context" {
			if idempotencyScope != "" {
				t.Fatalf("%s idempotency scope = %v, want empty", tc.path, post["x-zapna-idempotency-scope"])
			}
		} else if idempotencyScope == "" {
			t.Fatalf("%s missing idempotency scope", tc.path)
		}
		errorCodes, ok := post["x-zapna-error-codes"].([]any)
		if !ok {
			t.Fatalf("%s x-zapna-error-codes = %#v", tc.path, post["x-zapna-error-codes"])
		}
		for _, code := range tc.required {
			if !containsAnyString(errorCodes, code) {
				t.Fatalf("%s missing stable problem code %s in %#v", tc.path, code, errorCodes)
			}
		}
		responses := post["responses"].(map[string]any)
		for _, status := range []string{"426", "429", "503"} {
			if _, ok := responses[status]; !ok {
				t.Fatalf("%s missing documented OTP problem response status %s", tc.path, status)
			}
		}
	}
}

func TestOpenAPIIncludesSessionContextLogoutRoutesAndStableProblemMetadata(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	for _, tc := range []struct {
		path       string
		method     string
		opID       string
		authClass  string
		required   []string
		success    string
		capability string
	}{
		{
			path:       "/v1/auth/session/context",
			method:     "post",
			opID:       "getAuthSessionContext",
			authClass:  AuthClassBearer,
			success:    "200",
			capability: authRouteMetadata(".session.context"),
			required:   []string{"auth.identity_session_invalid", "auth.identity_reauthentication_required", "auth.identity_adapter_unavailable", "auth.device_binding_failed", "auth.audit_unavailable"},
		},
		{
			path:       "/v1/auth/step-up/challenges",
			method:     "post",
			opID:       "createAuthStepUpChallenge",
			authClass:  AuthClassBearer,
			success:    "201",
			capability: authRouteMetadata(".step_up.challenge.create"),
			required:   []string{"idempotency.key_missing", "idempotency.key_reuse", "auth.step_up_action_not_registered", "auth.step_up_action_disabled", "auth.capability_denied", "auth.step_up_target_not_owned", "auth.step_up_unavailable", "auth.step_up_fresh_proof_unavailable", "auth.sim_swap_risk", "auth.recycled_number_risk", "auth.device_risk_locked", "auth.provider_unavailable_fail_closed", "auth.identity_session_invalid", "auth.identity_adapter_unavailable", "auth.audit_unavailable", "auth.rate_limited"},
		},
		{
			path:       "/v1/auth/step-up/challenges/{challenge_id}/verify",
			method:     "post",
			opID:       "verifyAuthStepUpChallenge",
			authClass:  AuthClassBearer,
			success:    "200",
			capability: authRouteMetadata(".step_up.challenge.verify"),
			required:   []string{"idempotency.key_missing", "idempotency.key_reuse", "request.body_too_large", "request.validation_failed", "auth.step_up_fresh_proof_required", "auth.step_up_proof_invalid", "auth.step_up_nonce_mismatch", "auth.step_up_action_disabled", "auth.capability_denied", "auth.sim_swap_risk", "auth.recycled_number_risk", "auth.device_risk_locked", "auth.provider_unavailable_fail_closed", "auth.identity_session_invalid", "auth.identity_adapter_unavailable", "auth.audit_unavailable"},
		},
		{
			path:       "/v1/auth/logout",
			method:     "post",
			opID:       "logoutAuthSession",
			authClass:  AuthClassBearer,
			success:    "204",
			capability: authRouteMetadata(".session.logout_current"),
			required:   []string{"idempotency.key_reuse", "auth.audit_unavailable", "auth.identity_session_invalid", "auth.identity_adapter_unavailable"},
		},
		{
			path:       "/v1/auth/logout-all",
			method:     "post",
			opID:       "logoutAllAuthSessions",
			authClass:  AuthClassBearer,
			success:    "200",
			capability: authRouteMetadata(".session.logout_all_own"),
			required:   []string{"auth.step_up_required", "auth.capability_denied", "auth.case_required", "auth.audit_unavailable", "idempotency.key_reuse"},
		},
		{
			path:       "/v1/auth/sessions",
			method:     "get",
			opID:       "listAuthSessions",
			authClass:  AuthClassBearer,
			success:    "200",
			capability: authRouteMetadata(".session.context"),
			required:   []string{"auth.step_up_required", "auth.capability_denied", "auth.case_required", "auth.audit_unavailable", "auth.identity_session_invalid", "auth.identity_adapter_unavailable"},
		},
		{
			path:       "/v1/auth/sessions/{session_id}",
			method:     "delete",
			opID:       "revokeAuthSession",
			authClass:  AuthClassBearer,
			success:    "200",
			capability: authRouteMetadata(".session.logout_current"),
			required:   []string{"idempotency.key_reuse", "request.validation_failed", "auth.step_up_required", "auth.capability_denied", "auth.case_required", "auth.audit_unavailable"},
		},
	} {
		post := openAPIOperationByMethod(t, paths, tc.path, tc.method)
		if post["operationId"] != tc.opID {
			t.Fatalf("%s operationId = %v, want %s", tc.path, post["operationId"], tc.opID)
		}
		if post["x-zapna-auth-class"] != tc.authClass || post["x-zapna-auth-adapter"] != "ZapnaAuthAdapter" {
			t.Fatalf("%s auth metadata = auth_class:%v adapter:%v", tc.path, post["x-zapna-auth-class"], post["x-zapna-auth-adapter"])
		}
		if post["x-zapna-capability"] != tc.capability {
			t.Fatalf("%s capability = %v, want %s", tc.path, post["x-zapna-capability"], tc.capability)
		}
		if tc.path == "/v1/auth/logout-all" && post["x-zapna-step-up-action"] != "session_logout_all" {
			t.Fatalf("%s step-up action = %v, want session_logout_all", tc.path, post["x-zapna-step-up-action"])
		}
		if tc.path == "/v1/auth/sessions" && post["x-zapna-step-up-action"] != "session_read_any" {
			t.Fatalf("%s step-up action = %v, want session_read_any", tc.path, post["x-zapna-step-up-action"])
		}
		if tc.path == "/v1/auth/sessions/{session_id}" && post["x-zapna-step-up-action"] != "session_revoke_any" {
			t.Fatalf("%s step-up action = %v, want session_revoke_any", tc.path, post["x-zapna-step-up-action"])
		}
		if tc.path == "/v1/auth/logout-all" || tc.path == "/v1/auth/sessions/{session_id}" {
			actions, ok := post["x-zapna-step-up-actions"].([]any)
			if !ok {
				t.Fatalf("%s step-up actions = %#v, want array", tc.path, post["x-zapna-step-up-actions"])
			}
			for _, action := range []string{"session_logout_all", "session_revoke_any"} {
				if !containsAnyString(actions, action) {
					t.Fatalf("%s missing step-up action %s in %#v", tc.path, action, actions)
				}
			}
		}
		if tc.path == "/v1/auth/logout-all" {
			capabilities, ok := post["x-zapna-capabilities"].([]any)
			if !ok {
				t.Fatalf("%s capabilities = %#v, want array", tc.path, post["x-zapna-capabilities"])
			}
			for _, capability := range []string{authRouteMetadata(".session.logout_all_own"), authRouteMetadata(".session.revoke_any")} {
				if !containsAnyString(capabilities, capability) {
					t.Fatalf("%s missing capability %s in %#v", tc.path, capability, capabilities)
				}
			}
		}
		if tc.path == "/v1/auth/sessions" {
			capabilities, ok := post["x-zapna-capabilities"].([]any)
			if !ok {
				t.Fatalf("%s capabilities = %#v, want array", tc.path, post["x-zapna-capabilities"])
			}
			for _, capability := range []string{authRouteMetadata(".session.context"), authRouteMetadata(".session.read_any")} {
				if !containsAnyString(capabilities, capability) {
					t.Fatalf("%s missing capability %s in %#v", tc.path, capability, capabilities)
				}
			}
		}
		idempotencyScope, _ := post["x-zapna-idempotency-scope"].(string)
		if tc.path == "/v1/auth/sessions" {
			if idempotencyScope != "" {
				t.Fatalf("%s idempotency scope = %v, want empty", tc.path, post["x-zapna-idempotency-scope"])
			}
		} else if idempotencyScope == "" {
			t.Fatalf("%s missing idempotency scope", tc.path)
		}
		errorCodes, ok := post["x-zapna-error-codes"].([]any)
		if !ok {
			t.Fatalf("%s x-zapna-error-codes = %#v", tc.path, post["x-zapna-error-codes"])
		}
		for _, code := range tc.required {
			if !containsAnyString(errorCodes, code) {
				t.Fatalf("%s missing stable problem code %s in %#v", tc.path, code, errorCodes)
			}
		}
		responses := post["responses"].(map[string]any)
		if _, ok := responses[tc.success]; !ok {
			t.Fatalf("%s missing success response %s", tc.path, tc.success)
		}
	}
}

func TestOpenAPIAuthStepUpChallengeProofMethodsAreNonNullable(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	responseSchema := schemas["AuthStepUpChallengeCreateResponse"].(map[string]any)
	properties := responseSchema["properties"].(map[string]any)
	requiredProofMethods := properties["required_proof_methods"].(map[string]any)

	switch schemaType := requiredProofMethods["type"].(type) {
	case string:
		if schemaType != "array" {
			t.Fatalf("required_proof_methods type = %q, want array", schemaType)
		}
	case []any:
		if containsAnyString(schemaType, "null") {
			t.Fatalf("required_proof_methods is nullable: %#v", schemaType)
		}
		if !containsAnyString(schemaType, "array") {
			t.Fatalf("required_proof_methods type = %#v, want array", schemaType)
		}
	default:
		t.Fatalf("required_proof_methods type = %#v", requiredProofMethods["type"])
	}
	if requiredProofMethods["minItems"] != float64(1) {
		t.Fatalf("required_proof_methods minItems = %#v, want 1", requiredProofMethods["minItems"])
	}
}

func TestOpenAPIAuthStepUpChallengeAcceptsResourceExpectedVersion(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	requestSchema := schemas["AuthStepUpChallengeCreateRequest"].(map[string]any)
	properties := requestSchema["properties"].(map[string]any)
	expectedVersion, ok := properties["expected_version"].(map[string]any)
	if !ok {
		t.Fatalf("expected_version schema = %#v, want optional resource version", properties["expected_version"])
	}
	if expectedVersion["type"] != "integer" || expectedVersion["minimum"] != float64(0) {
		t.Fatalf("expected_version schema = %#v, want integer minimum 0", expectedVersion)
	}
	for _, required := range requestSchema["required"].([]any) {
		if required == "expected_version" {
			t.Fatal("expected_version must remain optional for unversioned step-up actions")
		}
	}
}

func TestOpenAPICatalogIdentityCreateNewAcceptsZeroExpectedVersion(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	requestSchema := schemas["CatalogIdentityEntityRequest"].(map[string]any)
	properties := requestSchema["properties"].(map[string]any)
	expectedVersion, ok := properties["expected_version"].(map[string]any)
	if !ok {
		t.Fatalf("expected_version schema = %#v, want required identity version", properties["expected_version"])
	}
	if expectedVersion["type"] != "integer" || expectedVersion["minimum"] != float64(0) {
		t.Fatalf("expected_version schema = %#v, want integer minimum 0 for create_new", expectedVersion)
	}
	required := false
	for _, field := range requestSchema["required"].([]any) {
		if field == "expected_version" {
			required = true
			break
		}
	}
	if !required {
		t.Fatal("expected_version must remain explicit for both existing and create_new identities")
	}
}

func TestOpenAPIAuthSupportRecoveryRiskUnlockRequestIsConstrained(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	requestSchema := schemas["AuthSupportRecoveryRiskUnlockRequest"].(map[string]any)
	properties := requestSchema["properties"].(map[string]any)

	riskStateAfter := properties["risk_state_after"].(map[string]any)
	enum, ok := riskStateAfter["enum"].([]any)
	if !ok || !containsAnyString(enum, "clear") || !containsAnyString(enum, "manual_monitoring") || containsAnyString(enum, "blocklisted") {
		t.Fatalf("risk_state_after enum = %#v, want only safe support recovery targets", riskStateAfter["enum"])
	}
	reasonCode := properties["reason_code"].(map[string]any)
	if reasonCode["maxLength"] != float64(80) {
		t.Fatalf("reason_code maxLength = %#v, want 80", reasonCode["maxLength"])
	}
	evidenceRefs := properties["evidence_refs"].(map[string]any)
	if evidenceRefs["minItems"] != float64(1) || evidenceRefs["maxItems"] != float64(20) {
		t.Fatalf("evidence_refs item bounds = min %#v max %#v, want 1..20", evidenceRefs["minItems"], evidenceRefs["maxItems"])
	}
	items := evidenceRefs["items"].(map[string]any)
	if items["maxLength"] != float64(160) || items["pattern"] == "" {
		t.Fatalf("evidence_refs item schema = %#v, want opaque-ref length and pattern constraints", items)
	}
}

func TestOpenAPIAuthStepUpChallengeDocumentsIdempotencyReplayHeaders(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	operation := openAPIOperationByMethod(t, paths, "/v1/auth/step-up/challenges", "post")
	responses := operation["responses"].(map[string]any)
	created := responses["201"].(map[string]any)
	headers, ok := created["headers"].(map[string]any)
	if !ok {
		t.Fatalf("201 response headers = %#v, want replay header docs", created["headers"])
	}
	for _, header := range []string{"Idempotency-Replayed", "X-Zapna-Idempotency-Replayed"} {
		if _, ok := headers[header]; !ok {
			t.Fatalf("201 response missing %s header docs: %#v", header, headers)
		}
	}
}

func TestOpenAPIRouteKeysTrackEmittedOperations(t *testing.T) {
	keys, err := OpenAPIRouteKeys(testBuildInfo())
	if err != nil {
		t.Fatalf("OpenAPIRouteKeys returned error: %v", err)
	}
	byKey := map[string]struct{}{}
	for _, key := range keys {
		byKey[key] = struct{}{}
	}
	if _, ok := byKey["GET /v1/_meta/routes"]; !ok {
		t.Fatalf("OpenAPIRouteKeys missing meta route: %v", keys)
	}
	if _, ok := byKey["GET /v1/auth/.well-known/jwks.json"]; !ok {
		t.Fatalf("OpenAPIRouteKeys missing JWKS route: %v", keys)
	}
	if _, ok := byKey["POST /v1/auth/otp/send"]; !ok {
		t.Fatalf("OpenAPIRouteKeys missing OTP send route: %v", keys)
	}
	if _, ok := byKey["POST /v1/auth/otp/verify"]; !ok {
		t.Fatalf("OpenAPIRouteKeys missing OTP verify route: %v", keys)
	}
	if _, ok := byKey["GET /v1/version"]; !ok {
		t.Fatalf("OpenAPIRouteKeys missing V2-004 version route: %v", keys)
	}
	for _, key := range []string{"POST /v1/auth/session/context", "POST /v1/auth/step-up/challenges", "POST /v1/auth/step-up/challenges/{challenge_id}/verify", "POST /v1/auth/logout", "POST /v1/auth/logout-all", "GET /v1/auth/sessions", "DELETE /v1/auth/sessions/{session_id}"} {
		if _, ok := byKey[key]; !ok {
			t.Fatalf("OpenAPIRouteKeys missing session route %s: %v", key, keys)
		}
	}
	if _, ok := byKey["POST /v1/internal/source-truth/guardrails/check"]; !ok {
		t.Fatalf("OpenAPIRouteKeys missing source truth guardrail route: %v", keys)
	}
	if _, ok := byKey["GET /v1/support/source-truth/diagnostics/{store_id}/{outlet_id}"]; !ok {
		t.Fatalf("OpenAPIRouteKeys missing source truth diagnostics route: %v", keys)
	}
	for _, key := range []string{"GET /v1/catalog/categories", "GET /v1/catalog/listings", "GET /v1/catalog/listings/{listing_id}"} {
		if _, ok := byKey[key]; !ok {
			t.Fatalf("OpenAPIRouteKeys missing catalog route %s: %v", key, keys)
		}
	}
	if _, ok := byKey["POST /v1/internal/catalog/publish"]; !ok {
		t.Fatalf("OpenAPIRouteKeys missing catalog publish route: %v", keys)
	}
}

func TestOpenAPICatalogReadContract(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	for _, tc := range []struct {
		path        string
		method      string
		operationID string
	}{
		{path: "/v1/catalog/categories", method: "get", operationID: "listCatalogCategories"},
		{path: "/v1/catalog/listings", method: "get", operationID: "listCatalogListings"},
		{path: "/v1/catalog/listings/{listing_id}", method: "get", operationID: "getCatalogListing"},
	} {
		operation := openAPIOperationByMethod(t, paths, tc.path, tc.method)
		if operation["operationId"] != tc.operationID {
			t.Fatalf("%s operationId = %v", tc.path, operation["operationId"])
		}
		if operation["x-zapna-auth-class"] != AuthClassBearer ||
			operation["x-zapna-tenant-source"] != TenantSourceJWTMembership ||
			operation["x-zapna-object-auth"] != "none" ||
			operation["x-zapna-capability"] != "catalog.read" ||
			operation["x-zapna-auth-audience"] != "customer_or_staff_or_service" ||
			operation["x-zapna-rate-limit"] != "catalog.read.default.v1" ||
			operation["x-zapna-idempotency-scope"] != "" {
			t.Fatalf("%s auth metadata = class:%v tenant:%v object:%v capability:%v audience:%v rate_limit:%v idempotency:%v", tc.path, operation["x-zapna-auth-class"], operation["x-zapna-tenant-source"], operation["x-zapna-object-auth"], operation["x-zapna-capability"], operation["x-zapna-auth-audience"], operation["x-zapna-rate-limit"], operation["x-zapna-idempotency-scope"])
		}
		if !openAPIOperationHasRequiredHeader(operation, "X-Zapna-Store-ID") ||
			!openAPIOperationHasRequiredHeader(operation, "X-Zapna-Outlet-ID") {
			t.Fatalf("%s missing required store/outlet headers: %#v", tc.path, operation["parameters"])
		}
		errorCodes := stringSliceExtension(t, operation, "x-zapna-error-codes")
		for _, code := range []string{"auth.capability_denied", "tenant.required", "tenant.context_ambiguous", "catalog.feature_disabled", "system.dependency_unready"} {
			if !containsString(errorCodes, code) {
				t.Fatalf("%s missing error code %s in %#v", tc.path, code, errorCodes)
			}
		}
		if tc.operationID == "getCatalogListing" && !containsString(errorCodes, "request.validation_failed") {
			t.Fatalf("%s missing request.validation_failed in %#v", tc.path, errorCodes)
		}
	}
	categoryOperation := openAPIOperationByMethod(t, paths, "/v1/catalog/categories", "get")
	categoryPagination := categoryOperation["x-zapna-pagination"].(map[string]any)
	if categoryPagination["MaxLimit"] != float64(200) {
		t.Fatalf("catalog category pagination metadata = %#v", categoryPagination)
	}
	listOperation := openAPIOperationByMethod(t, paths, "/v1/catalog/listings", "get")
	listPagination := listOperation["x-zapna-pagination"].(map[string]any)
	if listPagination["MaxLimit"] != float64(100) {
		t.Fatalf("catalog listing pagination metadata = %#v", listPagination)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	categoryList := schemas["CatalogCategoryListResponse"].(map[string]any)
	categoryListProps := categoryList["properties"].(map[string]any)
	if _, ok := categoryListProps["page"]; !ok {
		t.Fatalf("catalog category list schema missing page metadata: %#v", categoryListProps)
	}
	categoryPage := schemas["CatalogCategoryPageMetadata"].(map[string]any)
	categoryPageProps := categoryPage["properties"].(map[string]any)
	categoryPageLimit := categoryPageProps["limit"].(map[string]any)
	if categoryPageLimit["maximum"] != float64(200) {
		t.Fatalf("catalog category page limit maximum = %v, want 200", categoryPageLimit["maximum"])
	}
	product := schemas["CatalogListingProductResponse"].(map[string]any)
	productProps := product["properties"].(map[string]any)
	if _, ok := productProps["primary_image_ref"]; !ok {
		t.Fatalf("catalog product schema missing safe primary_image_ref: %#v", productProps)
	}
	for _, forbidden := range []string{"barcode", "local_sku", "object_key", "signed_url"} {
		if _, ok := productProps[forbidden]; ok {
			t.Fatalf("catalog product schema leaked forbidden field %s in %#v", forbidden, productProps)
		}
	}
	price := schemas["CatalogListingPriceResponse"].(map[string]any)
	priceProps := price["properties"].(map[string]any)
	if _, ok := priceProps["mrp_paise"]; !ok {
		t.Fatalf("catalog price schema missing mrp_paise: %#v", priceProps)
	}
	if _, ok := priceProps["selling_price_paise"]; !ok {
		t.Fatalf("catalog price schema missing selling_price_paise: %#v", priceProps)
	}
	if _, ok := priceProps["display_mrp"]; !ok {
		t.Fatalf("catalog price schema missing display_mrp: %#v", priceProps)
	}
	if _, ok := priceProps["display_selling_price"]; !ok {
		t.Fatalf("catalog price schema missing display_selling_price: %#v", priceProps)
	}
	stock := schemas["CatalogListingStockResponse"].(map[string]any)
	stockProps := stock["properties"].(map[string]any)
	quantity := stockProps["quantity_available"].(map[string]any)
	if quantity["pattern"] != "^[0-9]+\\.[0-9]{3}$" {
		t.Fatalf("quantity_available pattern = %v", quantity["pattern"])
	}
	detail := schemas["CatalogListingDetail"].(map[string]any)
	detailProps := detail["properties"].(map[string]any)
	if _, ok := detailProps["source_refs"]; !ok {
		t.Fatalf("catalog detail schema missing source_refs: %#v", detailProps)
	}
}

func TestOpenAPICatalogPublishContract(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	operation := openAPIOperationByMethod(t, paths, "/v1/internal/catalog/publish", "post")
	if operation["operationId"] != "publishCatalog" {
		t.Fatalf("operationId = %v", operation["operationId"])
	}
	if operation["x-zapna-auth-class"] != AuthClassServiceToken ||
		operation["x-zapna-tenant-source"] != TenantSourceWorkerSource ||
		operation["x-zapna-object-auth"] != "none" ||
		operation["x-zapna-capability"] != "catalog.publish.apply" ||
		operation["x-zapna-auth-audience"] != "internal" ||
		operation["x-zapna-rate-limit"] != "admin.high_risk.default.v1" ||
		operation["x-zapna-idempotency-scope"] != "catalog.publish.apply.v1" {
		t.Fatalf("catalog publish auth metadata = class:%v tenant:%v object:%v capability:%v audience:%v rate_limit:%v idempotency:%v", operation["x-zapna-auth-class"], operation["x-zapna-tenant-source"], operation["x-zapna-object-auth"], operation["x-zapna-capability"], operation["x-zapna-auth-audience"], operation["x-zapna-rate-limit"], operation["x-zapna-idempotency-scope"])
	}
	if !openAPIOperationHasRequiredHeader(operation, "Idempotency-Key") {
		t.Fatalf("catalog publish operation missing required Idempotency-Key header: %#v", operation["parameters"])
	}
	if !openAPIOperationHasRequiredHeader(operation, "X-Internal-API-Version") {
		t.Fatalf("catalog publish operation missing required X-Internal-API-Version header: %#v", operation["parameters"])
	}
	if !openAPIOperationHeaderSchemaHasEnumMode(operation, "X-Internal-API-Version", "closed") {
		t.Fatalf("catalog publish X-Internal-API-Version header missing closed enum mode: %#v", operation["parameters"])
	}
	errorCodes := stringSliceExtension(t, operation, "x-zapna-error-codes")
	for _, code := range []string{"idempotency.key_missing", "request.validation_failed", "auth.capability_denied", "tenant.required", "audit.write_unavailable", "catalog.publish_not_approved", "catalog.price_above_mrp", "catalog.stock_unavailable"} {
		if !containsString(errorCodes, code) {
			t.Fatalf("catalog publish operation missing error code %s in %#v", code, errorCodes)
		}
	}
	responses := operation["responses"].(map[string]any)
	if _, ok := responses["202"]; !ok {
		t.Fatalf("catalog publish operation missing 202 response: %#v", responses)
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	requestSchema := schemas["CatalogPublishApplyRequest"].(map[string]any)
	requestProperties := requestSchema["properties"].(map[string]any)
	for _, field := range []string{"store_id", "outlet_id", "source_import_run_id", "approved", "approved_evidence_ref", "approved_evidence_hash", "approved_by_actor_id", "approved_at", "rows"} {
		if _, ok := requestProperties[field]; !ok {
			t.Fatalf("catalog publish request missing %s in %#v", field, requestProperties)
		}
	}
	rowsProperty := requestProperties["rows"].(map[string]any)
	if !schemaTypeIncludes(rowsProperty["type"], "array") || schemaTypeIncludes(rowsProperty["type"], "null") {
		t.Fatalf("catalog publish rows schema type = %#v, want non-null array", rowsProperty["type"])
	}
	listing := schemas["CatalogPublishListingInput"].(map[string]any)
	listingProps := listing["properties"].(map[string]any)
	if listingProps["mrp_paise"].(map[string]any)["maximum"] != float64(2147483647) ||
		listingProps["selling_price_paise"].(map[string]any)["maximum"] != float64(2147483647) {
		t.Fatalf("catalog publish paise schema must be bounded int32 storage: %#v", listingProps)
	}
	for _, tc := range []struct {
		schema string
		field  string
	}{
		{schema: "CatalogPublishCategoryInput", field: "status"},
		{schema: "CatalogPublishProductInput", field: "status"},
		{schema: "CatalogPublishListingInput", field: "status"},
		{schema: "CatalogPublishStockInput", field: "stock_state"},
		{schema: "CatalogPublishApplyResponse", field: "classification"},
		{schema: "CatalogPublishApplyWarning", field: "code"},
		{schema: "CatalogSnapshotRequest", field: "source_authority"},
		{schema: "CatalogVisibilityRequest", field: "action"},
		{schema: "CatalogVisibilityListingResponse", field: "previous_status"},
		{schema: "CatalogVisibilityListingResponse", field: "status"},
	} {
		schema := schemas[tc.schema].(map[string]any)
		properties := schema["properties"].(map[string]any)
		property := properties[tc.field].(map[string]any)
		if property["x-zapna-enum-mode"] != "closed" {
			t.Fatalf("%s.%s x-zapna-enum-mode = %v, want closed", tc.schema, tc.field, property["x-zapna-enum-mode"])
		}
	}
	stock := schemas["CatalogPublishStockInput"].(map[string]any)
	stockProps := stock["properties"].(map[string]any)
	if stockProps["quantity_available"].(map[string]any)["pattern"] != "^[0-9]+\\.[0-9]{3}$" {
		t.Fatalf("catalog publish quantity pattern = %#v", stockProps["quantity_available"])
	}
	responseSchema := schemas["CatalogPublishApplyResponse"].(map[string]any)
	responseProps := responseSchema["properties"].(map[string]any)
	if _, ok := responseProps["row_counts"]; !ok {
		t.Fatalf("catalog publish response missing row_counts: %#v", responseProps)
	}
	if _, ok := responseProps["mutation_counts"]; !ok {
		t.Fatalf("catalog publish response missing mutation_counts: %#v", responseProps)
	}
}

func TestOpenAPICatalogSnapshotContract(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	operation := openAPIOperationByMethod(t, paths, "/v1/internal/catalog/listings/{listing_id}/snapshot", "post")
	if operation["operationId"] != "createCatalogListingSnapshot" {
		t.Fatalf("operationId = %v", operation["operationId"])
	}
	if operation["x-zapna-auth-class"] != AuthClassServiceToken ||
		operation["x-zapna-tenant-source"] != TenantSourceWorkerSource ||
		operation["x-zapna-object-auth"] != "none" ||
		operation["x-zapna-capability"] != "catalog.checkout.snapshot" ||
		operation["x-zapna-auth-audience"] != "internal" ||
		operation["x-zapna-rate-limit"] != "admin.high_risk.default.v1" ||
		operation["x-zapna-idempotency-scope"] != "catalog.checkout.snapshot.v1" {
		t.Fatalf("catalog snapshot auth metadata = class:%v tenant:%v object:%v capability:%v audience:%v rate_limit:%v idempotency:%v", operation["x-zapna-auth-class"], operation["x-zapna-tenant-source"], operation["x-zapna-object-auth"], operation["x-zapna-capability"], operation["x-zapna-auth-audience"], operation["x-zapna-rate-limit"], operation["x-zapna-idempotency-scope"])
	}
	if !openAPIOperationHasRequiredHeader(operation, "Idempotency-Key") {
		t.Fatalf("catalog snapshot operation missing required Idempotency-Key header: %#v", operation["parameters"])
	}
	if !openAPIOperationHasRequiredHeader(operation, "X-Internal-API-Version") {
		t.Fatalf("catalog snapshot operation missing required X-Internal-API-Version header: %#v", operation["parameters"])
	}
	if !openAPIOperationHeaderSchemaHasEnumMode(operation, "X-Internal-API-Version", "closed") {
		t.Fatalf("catalog snapshot X-Internal-API-Version header missing closed enum mode: %#v", operation["parameters"])
	}
	errorCodes := stringSliceExtension(t, operation, "x-zapna-error-codes")
	for _, code := range []string{"api.internal_version_unsupported", "idempotency.key_missing", "audit.write_unavailable", "catalog.listing_not_published", "catalog.stock_unavailable", "catalog.stale_version"} {
		if !containsString(errorCodes, code) {
			t.Fatalf("catalog snapshot operation missing error code %s in %#v", code, errorCodes)
		}
	}
}

func TestOpenAPICatalogVisibilityContract(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	operation := openAPIOperationByMethod(t, paths, "/v1/operator/catalog/listings/{listing_id}/visibility", "post")
	if operation["operationId"] != "updateCatalogListingVisibility" ||
		operation["x-zapna-auth-class"] != AuthClassBearer ||
		operation["x-zapna-tenant-source"] != TenantSourceJWTMembership ||
		operation["x-zapna-capability"] != "catalog.visibility.write" ||
		operation["x-zapna-auth-audience"] != "operator" ||
		operation["x-zapna-idempotency-scope"] != "catalog.operator_visibility.v1" {
		t.Fatalf("catalog visibility metadata = %#v", operation)
	}
	if !openAPIOperationHasRequiredHeader(operation, "Idempotency-Key") {
		t.Fatalf("catalog visibility operation missing required Idempotency-Key header: %#v", operation["parameters"])
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	requestSchema := schemas["CatalogVisibilityRequest"].(map[string]any)
	requestProperties := requestSchema["properties"].(map[string]any)
	if _, ok := requestProperties["idempotency_key_hash"]; !ok {
		t.Fatalf("catalog visibility request must retain the compatible idempotency hash echo: %#v", requestProperties)
	}
	reasonCode := requestProperties["reason_code"].(map[string]any)
	if enumValues, ok := reasonCode["enum"].([]any); !ok || len(enumValues) == 0 || reasonCode["x-zapna-enum-mode"] != "closed" {
		t.Fatalf("catalog visibility reason code must be a closed enum: %#v", reasonCode)
	}
	errorCodes := stringSliceExtension(t, operation, "x-zapna-error-codes")
	for _, code := range []string{"auth.capability_denied", "audit.write_unavailable", "catalog.feature_disabled", "catalog.listing_not_found", "catalog.stale_version"} {
		if !containsString(errorCodes, code) {
			t.Fatalf("catalog visibility operation missing error code %s in %#v", code, errorCodes)
		}
	}
}

func TestOpenAPISourceTruthDiagnosticsContract(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	operation := openAPIOperationByMethod(t, paths, "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}", "get")
	if operation["operationId"] != "getSourceTruthDiagnostics" {
		t.Fatalf("operationId = %v", operation["operationId"])
	}
	if operation["x-zapna-auth-class"] != AuthClassBearer ||
		operation["x-zapna-tenant-source"] != TenantSourcePlatformCase ||
		operation["x-zapna-object-auth"] != "support_case_access" ||
		operation["x-zapna-capability"] != "source_truth.diagnostics.read" {
		t.Fatalf("diagnostics auth metadata = class:%v tenant:%v object:%v capability:%v", operation["x-zapna-auth-class"], operation["x-zapna-tenant-source"], operation["x-zapna-object-auth"], operation["x-zapna-capability"])
	}
	if operation["x-zapna-idempotency-scope"] != "" {
		t.Fatalf("diagnostics idempotency scope = %v, want empty read-only scope", operation["x-zapna-idempotency-scope"])
	}
	errorCodes := stringSliceExtension(t, operation, "x-zapna-error-codes")
	for _, code := range []string{"auth.capability_denied", "auth.case_required", "source_truth.diagnostics.disabled", "audit.write_unavailable"} {
		if !containsString(errorCodes, code) {
			t.Fatalf("diagnostics operation missing error code %s in %#v", code, errorCodes)
		}
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	response := schemas["SourceTruthDiagnosticsResponse"].(map[string]any)
	properties := response["properties"].(map[string]any)
	for _, field := range []string{"store_id", "outlet_id", "derived_authority_state", "event_counts", "latest_safe_refs", "pause_status", "next_actions"} {
		if _, ok := properties[field]; !ok {
			t.Fatalf("diagnostics response missing %s in %#v", field, properties)
		}
	}
}

func TestOpenAPISourceTruthGuardrailCheckContract(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	operation := openAPIOperationByMethod(t, paths, "/v1/internal/source-truth/guardrails/check", "post")
	if operation["operationId"] != "checkSourceTruthGuardrail" {
		t.Fatalf("operationId = %v", operation["operationId"])
	}
	if operation["x-zapna-auth-class"] != AuthClassServiceToken || operation["x-zapna-tenant-source"] != TenantSourceWorkerSource {
		t.Fatalf("source truth auth metadata = class:%v tenant:%v", operation["x-zapna-auth-class"], operation["x-zapna-tenant-source"])
	}
	if operation["x-zapna-idempotency-scope"] != "source_truth.guardrail.check.v1" {
		t.Fatalf("idempotency scope = %v", operation["x-zapna-idempotency-scope"])
	}
	if !openAPIOperationHasRequiredHeader(operation, "Idempotency-Key") {
		t.Fatalf("source truth operation missing required Idempotency-Key header: %#v", operation["parameters"])
	}
	errorCodes := stringSliceExtension(t, operation, "x-zapna-error-codes")
	for _, code := range []string{"request.validation_failed", "idempotency.key_missing", "auth.capability_denied", "tenant.required", "audit.write_unavailable"} {
		if !containsString(errorCodes, code) {
			t.Fatalf("source truth operation missing error code %s in %#v", code, errorCodes)
		}
	}
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	requestSchema := schemas["SourceTruthGuardrailCheckRequest"].(map[string]any)
	requestProperties := requestSchema["properties"].(map[string]any)
	safeRef := requestProperties["safe_ref"].(map[string]any)
	expectedSensitiveTokenFragment := `(?:[Pp][Aa][Yy]|[Pp][Aa][Yy][Mm][Ee][Nn][Tt]|[Pp][Oo][Ss]|[Pp][Oo][Ss][-_]?[Pp][Aa][Yy][Ll][Oo][Aa][Dd]|[Cc][Aa][Rr][Dd]|[Uu][Pp][Ii]|[Tt][Xx][Nn]|[Rr][Aa][Zz][Oo][Rr][Pp][Aa][Yy]|[Mm][Ss][Gg]91|[Tt][Ww][Ii][Ll][Ii][Oo]|[Pp][Rr][Oo][Vv][Ii][Dd][Ee][Rr]|[Pp][Rr][Oo][Vv][Ii][Dd][Ee][Rr][-_]?[Pp][Aa][Yy][Ll][Oo][Aa][Dd]|[Cc][Uu][Ss][Tt][Oo][Mm][Ee][Rr]|[Rr][Aa][Ww][-_]?[Rr][Oo][Ww]|[Rr][Aa][Ww][-_]?[Ss][Tt][Oo][Cc][Kk]|[Pp][Rr][Oo][Mm][Pp][Tt]|[Ss][Ii][Gg][Nn][Ee][Dd][-_]?[Uu][Rr][Ll]|[Oo][Bb][Jj][Ee][Cc][Tt][-_]?[Kk][Ee][Yy]|[Pp][Ii])`
	expectedSensitivePhoneToken := `(?:91|0)?[6-9](?:[_.:-]*[0-9]){9}`
	expectedSensitiveTokenExclusion := `(?![A-Za-z0-9_.:-]*` + expectedSensitivePhoneToken + `)(?![A-Za-z0-9_.:-]*` + expectedSensitiveTokenFragment + `)`
	expectedPolicyMarkerPattern := `(?:auth[_.-]bypass|bypass[_.-]auth|disable[_.-]auth|auth[_.-]disabled|rls[_.-]bypass|bypass[_.-]rls|disable[_.-]rls|rls[_.-]disabled|audit[_.-]bypass|bypass[_.-]audit|disable[_.-]audit|audit[_.-]disabled|idempotency[_.-]bypass|bypass[_.-]idempotency|disable[_.-]idempotency|idempotency[_.-]disabled|tenant[_.-]bypass|disable[_.-]tenant|outlet[_.-]bypass|disable[_.-]outlet|tenant[_.-]outlet[_.-]bypass|skip[_.-]scan[_.-]clean|disable[_.-]scan[_.-]clean|skip[_.-]validation|skip[_.-]approval|disable[_.-]validation|disable[_.-]approval|live[_.-]pos[_.-]authority|pos[_.-]authority|checkout[_.-]pos[_.-]authority|ai[_.-]publish[_.-]authority|ai[_.-]direct[_.-]publish|pos[_.-]writeback|direct[_.-]erp[_.-]access|erp[_.-]direct[_.-]access)`
	expectedContextTokenPattern := `(?:` + expectedPolicyMarkerPattern + `|` + expectedSensitiveTokenExclusion + `[A-Za-z0-9][A-Za-z0-9_.:-]{0,127})`
	expectedSafeRefPattern := `^(?:(?:upload|parse_run|mapping_run|import_run|listing|order):` + expectedSensitiveTokenExclusion + `[A-Za-z0-9][A-Za-z0-9_-]{0,127}|flag:source_truth\.(?:` + expectedPolicyMarkerPattern + `|` + expectedSensitiveTokenExclusion + `[A-Za-z0-9][A-Za-z0-9_.-]{0,127}))$`
	if safeRef["pattern"] != expectedSafeRefPattern {
		t.Fatalf("safe_ref pattern = %v", safeRef["pattern"])
	}
	if !strings.Contains(safeRef["pattern"].(string), "[A-Za-z0-9_.:-]*"+expectedSensitivePhoneToken) ||
		!strings.Contains(safeRef["pattern"].(string), "[A-Za-z0-9_.:-]*"+expectedSensitiveTokenFragment) {
		t.Fatalf("safe_ref pattern must reject sensitive fragments anywhere in token: %v", safeRef["pattern"])
	}
	if !strings.Contains(safeRef["pattern"].(string), "[Mm][Ss][Gg]91") ||
		!strings.Contains(safeRef["pattern"].(string), "[Tt][Ww][Ii][Ll][Ii][Oo]") ||
		!strings.Contains(safeRef["pattern"].(string), "[Pp][Rr][Oo][Vv][Ii][Dd][Ee][Rr]") ||
		!strings.Contains(safeRef["pattern"].(string), "[Pp][Oo][Ss]") ||
		!strings.Contains(safeRef["pattern"].(string), "[Rr][Aa][Ww][-_]?[Rr][Oo][Ww]") ||
		!strings.Contains(safeRef["pattern"].(string), "[Pp][Rr][Oo][Mm][Pp][Tt]") ||
		!strings.Contains(safeRef["pattern"].(string), "[Cc][Uu][Ss][Tt][Oo][Mm][Ee][Rr]") {
		t.Fatalf("safe_ref pattern must reject provider/POS/raw/customer-like compact tokens: %v", safeRef["pattern"])
	}
	requestContext := requestProperties["request_context"].(map[string]any)
	if requestContext["additionalProperties"] != false {
		t.Fatalf("request_context additionalProperties = %#v, want false", requestContext["additionalProperties"])
	}
	contextProperties := requestContext["properties"].(map[string]any)
	for _, key := range []string{"approval_ref", "change_intent", "effect", "flag_key", "flag_value", "reason_code", "requested_value"} {
		if _, ok := contextProperties[key]; !ok {
			t.Fatalf("request_context missing allowed key %s in %#v", key, contextProperties)
		}
	}
	approvalRef := contextProperties["approval_ref"].(map[string]any)
	if approvalRef["pattern"] != `^approval:`+expectedSensitiveTokenExclusion+`[A-Za-z0-9][A-Za-z0-9_-]{0,127}$` {
		t.Fatalf("approval_ref pattern = %v", approvalRef["pattern"])
	}
	if !strings.Contains(approvalRef["pattern"].(string), "[Mm][Ss][Gg]91") ||
		!strings.Contains(approvalRef["pattern"].(string), "[Tt][Ww][Ii][Ll][Ii][Oo]") ||
		!strings.Contains(approvalRef["pattern"].(string), "[Pp][Rr][Oo][Vv][Ii][Dd][Ee][Rr]") ||
		!strings.Contains(approvalRef["pattern"].(string), "[Pp][Oo][Ss]") ||
		!strings.Contains(approvalRef["pattern"].(string), "[Rr][Aa][Ww][-_]?[Rr][Oo][Ww]") ||
		!strings.Contains(approvalRef["pattern"].(string), "[Pp][Rr][Oo][Mm][Pp][Tt]") ||
		!strings.Contains(approvalRef["pattern"].(string), "[Cc][Uu][Ss][Tt][Oo][Mm][Ee][Rr]") {
		t.Fatalf("approval_ref pattern must reject provider/POS/raw/customer-like compact tokens: %v", approvalRef["pattern"])
	}
	flagKey := contextProperties["flag_key"].(map[string]any)
	if flagKey["pattern"] != `^source_truth\.[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$` {
		t.Fatalf("flag_key pattern = %v", flagKey["pattern"])
	}
	for _, key := range []string{"change_intent", "effect", "flag_value", "reason_code", "requested_value"} {
		property := contextProperties[key].(map[string]any)
		if property["pattern"] != `^`+expectedContextTokenPattern+`$` {
			t.Fatalf("request_context.%s pattern = %v", key, property["pattern"])
		}
		if !strings.Contains(property["pattern"].(string), "[Mm][Ss][Gg]91") ||
			!strings.Contains(property["pattern"].(string), "[Tt][Ww][Ii][Ll][Ii][Oo]") ||
			!strings.Contains(property["pattern"].(string), "[Pp][Rr][Oo][Vv][Ii][Dd][Ee][Rr]") ||
			!strings.Contains(property["pattern"].(string), "[Pp][Oo][Ss]") ||
			!strings.Contains(property["pattern"].(string), "[Rr][Aa][Ww][-_]?[Rr][Oo][Ww]") ||
			!strings.Contains(property["pattern"].(string), "[Pp][Rr][Oo][Mm][Pp][Tt]") ||
			!strings.Contains(property["pattern"].(string), "[Cc][Uu][Ss][Tt][Oo][Mm][Ee][Rr]") {
			t.Fatalf("request_context.%s pattern must reject provider/POS/raw/customer-like compact tokens: %v", key, property["pattern"])
		}
		if !strings.Contains(property["pattern"].(string), "pos[_.-]writeback") ||
			!strings.Contains(property["pattern"].(string), "live[_.-]pos[_.-]authority") {
			t.Fatalf("request_context.%s pattern must allow exact forbidden policy markers for guardrail blocking: %v", key, property["pattern"])
		}
	}
	requestBody := operation["requestBody"].(map[string]any)
	content := requestBody["content"].(map[string]any)
	jsonMedia := content["application/json"].(map[string]any)
	example := jsonMedia["example"].(map[string]any)
	if example["store_id"] != "11111111-1111-4111-8111-111111111111" ||
		example["outlet_id"] != "22222222-2222-4222-8222-222222222222" {
		t.Fatalf("source truth request example scope = store %v outlet %v", example["store_id"], example["outlet_id"])
	}
	if example["safe_ref"] != "listing:listing-001" {
		t.Fatalf("source truth request example safe_ref = %v", example["safe_ref"])
	}
	responseSchema := schemas["SourceTruthGuardrailCheckResponse"].(map[string]any)
	responseProperties := responseSchema["properties"].(map[string]any)
	evidenceRef := responseProperties["evidence_ref"].(map[string]any)
	if evidenceRef["pattern"] != sourceTruthUUIDPattern ||
		evidenceRef["example"] != "44444444-4444-4444-8444-444444444444" {
		t.Fatalf("evidence_ref contract = %#v, want UUID event_id example", evidenceRef)
	}
	responses := operation["responses"].(map[string]any)
	okResponse := responses["200"].(map[string]any)
	okContent := okResponse["content"].(map[string]any)
	okJSON := okContent["application/json"].(map[string]any)
	responseExample := okJSON["example"].(map[string]any)
	responseData := responseExample["data"].(map[string]any)
	if responseData["guardrail_code"] != "guardrail.source_file_not_checkout_authority" ||
		responseData["result"] != "blocked" ||
		responseData["safe_ref"] != "listing:listing-001" {
		t.Fatalf("source truth response example data = %#v", responseData)
	}
	if responseData["evidence_ref"] != "44444444-4444-4444-8444-444444444444" {
		t.Fatalf("source truth response example evidence_ref = %v, want persisted event UUID", responseData["evidence_ref"])
	}
	for _, tc := range []struct {
		schema string
		field  string
	}{
		{schema: "SourceTruthGuardrailCheckRequest", field: "source_spec"},
		{schema: "SourceTruthGuardrailCheckRequest", field: "current_state"},
		{schema: "SourceTruthGuardrailCheckRequest", field: "proposed_action"},
		{schema: "SourceTruthGuardrailCheckResponse", field: "guardrail_code"},
		{schema: "SourceTruthGuardrailCheckResponse", field: "result"},
	} {
		schema := schemas[tc.schema].(map[string]any)
		properties := schema["properties"].(map[string]any)
		property := properties[tc.field].(map[string]any)
		if property["x-zapna-enum-mode"] != "closed" {
			t.Fatalf("%s.%s x-zapna-enum-mode = %v, want closed", tc.schema, tc.field, property["x-zapna-enum-mode"])
		}
	}
}

func TestOpenAPISessionContextRequiresIdempotencyKey(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	post := openAPIOperationByMethod(t, paths, "/v1/auth/session/context", "post")
	if post["x-zapna-idempotency-scope"] != "auth.session.context.v1" {
		t.Fatalf("session context idempotency scope = %v", post["x-zapna-idempotency-scope"])
	}
	if !openAPIOperationHasRequiredHeader(post, "Idempotency-Key") {
		t.Fatalf("session context parameters missing required Idempotency-Key header: %#v", post["parameters"])
	}
}

func TestOpenAPIAdminMutationsRequireIdempotencyKey(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	cases := []struct {
		method string
		path   string
		scope  string
	}{
		{method: "post", path: "/v1/admin/api-versioning/namespaces", scope: "api.versioning.namespace.write.v1"},
		{method: "post", path: "/v1/admin/api-versioning/routes", scope: "api.versioning.route.write.v1"},
		{method: "patch", path: "/v1/admin/api-versioning/routes/{route_version_id}", scope: "api.versioning.route.write.v1"},
		{method: "post", path: "/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset", scope: "api.versioning.emergency_sunset.v1"},
		{method: "post", path: "/v1/admin/api-versioning/mobile-policies", scope: "api.versioning.mobile_policy.write.v1"},
		{method: "patch", path: "/v1/admin/api-versioning/mobile-policies/{policy_id}", scope: "api.versioning.mobile_policy.write.v1"},
		{method: "post", path: "/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision", scope: "api.versioning.eas_rollout.write.v1"},
	}
	for _, tc := range cases {
		operation := openAPIOperationByMethod(t, paths, tc.path, tc.method)
		if operation["x-zapna-idempotency-scope"] != tc.scope {
			t.Fatalf("%s %s idempotency scope = %v, want %s", tc.method, tc.path, operation["x-zapna-idempotency-scope"], tc.scope)
		}
		if !openAPIOperationHasRequiredHeader(operation, "Idempotency-Key") {
			t.Fatalf("%s %s parameters missing required Idempotency-Key header: %#v", tc.method, tc.path, operation["parameters"])
		}
	}
}

func openAPIOperationHasRequiredHeader(operation map[string]any, name string) bool {
	parameters, ok := operation["parameters"].([]any)
	if !ok {
		return false
	}
	for _, parameter := range parameters {
		item, _ := parameter.(map[string]any)
		if item["name"] == name && item["in"] == "header" && item["required"] == true {
			return true
		}
	}
	return false
}

func openAPIOperationHeaderSchemaHasEnumMode(operation map[string]any, name string, mode string) bool {
	parameters, ok := operation["parameters"].([]any)
	if !ok {
		return false
	}
	for _, parameter := range parameters {
		item, _ := parameter.(map[string]any)
		if item["name"] != name || item["in"] != "header" {
			continue
		}
		schema, _ := item["schema"].(map[string]any)
		return schema["x-zapna-enum-mode"] == mode
	}
	return false
}

func openAPISchemaProperty(t *testing.T, doc map[string]any, schemaName string, propertyName string) map[string]any {
	t.Helper()
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	schema, ok := schemas[schemaName].(map[string]any)
	if !ok {
		t.Fatalf("OpenAPI schema %s is missing", schemaName)
	}
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("OpenAPI schema %s properties = %#v", schemaName, schema["properties"])
	}
	property, ok := properties[propertyName].(map[string]any)
	if !ok {
		t.Fatalf("OpenAPI schema %s.%s is missing", schemaName, propertyName)
	}
	if ref, ok := property["$ref"].(string); ok {
		property = resolveOpenAPISchemaRef(doc, ref)
	}
	return property
}

func openAPIOperation(t *testing.T, paths map[string]any, path string) map[string]any {
	t.Helper()
	return openAPIOperationByMethod(t, paths, path, "get")
}

func openAPIOperationByMethod(t *testing.T, paths map[string]any, path string, method string) map[string]any {
	t.Helper()
	item, ok := paths[path].(map[string]any)
	if !ok {
		t.Fatalf("path %s missing from OpenAPI document", path)
	}
	operation, ok := item[method].(map[string]any)
	if !ok {
		t.Fatalf("path %s is missing %s operation", path, method)
	}
	return operation
}

func containsAnyString(values []any, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func schemaTypeIncludes(value any, want string) bool {
	switch typed := value.(type) {
	case string:
		return typed == want
	case []any:
		return containsAnyString(typed, want)
	default:
		return false
	}
}

func stringSliceExtension(t *testing.T, operation map[string]any, key string) []string {
	t.Helper()
	values, ok := operation[key].([]any)
	if !ok {
		t.Fatalf("operation extension %s = %#v, want string array", key, operation[key])
	}
	result := make([]string, 0, len(values))
	for _, value := range values {
		text, ok := value.(string)
		if !ok {
			t.Fatalf("operation extension %s contains non-string %T", key, value)
		}
		result = append(result, text)
	}
	return result
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func containsInt(values []int, want int) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestOpenAPIJSONIsDeterministic(t *testing.T) {
	info := testBuildInfo()
	first, err := GenerateOpenAPIJSON(info)
	if err != nil {
		t.Fatalf("first GenerateOpenAPIJSON returned error: %v", err)
	}
	second, err := GenerateOpenAPIJSON(info)
	if err != nil {
		t.Fatalf("second GenerateOpenAPIJSON returned error: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("OpenAPI output is not deterministic")
	}
	if !json.Valid(first) {
		t.Fatalf("OpenAPI output is not valid JSON")
	}
}

func TestWriteOpenAPIFileUsesPrivatePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not enforce Unix permission bits for os.WriteFile")
	}
	path := filepath.Join(t.TempDir(), "nested", "core.v1.json")
	if err := WriteOpenAPIFile(path, testBuildInfo()); err != nil {
		t.Fatalf("WriteOpenAPIFile returned error: %v", err)
	}

	dirInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatalf("stat dir: %v", err)
	}
	if got := dirInfo.Mode().Perm(); got != 0o700 {
		t.Fatalf("dir permissions = %o, want 700", got)
	}

	fileInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat file: %v", err)
	}
	if got := fileInfo.Mode().Perm(); got != 0o600 {
		t.Fatalf("file permissions = %o, want 600", got)
	}
}
