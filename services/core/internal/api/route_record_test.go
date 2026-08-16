package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/buildinfo"
)

func validRouteRecord() RouteRecord {
	return RouteRecord{
		Method:              http.MethodGet,
		Path:                "/v1/customer/orders",
		OperationID:         "listCustomerOrders",
		RequestSchema:       "ListCustomerOrdersRequest",
		ResponseSchema:      "ListCustomerOrdersResponse",
		Example:             map[string]any{"data": []any{}},
		AuthAudience:        "customer",
		AuthClass:           AuthClassBearer,
		TokenFreshness:      "standard",
		TenantSource:        TenantSourceJWTMembership,
		ObjectPredicate:     "order.customer_id == auth.sub",
		Capability:          "orders.read",
		RateLimitPolicyKey:  "customer.read.default.v1",
		AuditEvent:          "orders.list",
		ErrorCodes:          []string{"permission.denied", "object.not_found"},
		Pagination:          &PaginationMetadata{CursorFields: []string{"created_at", "id"}, DefaultSort: "-created_at,id", DefaultLimit: 25, MaxLimit: 100, AllowedFilters: []string{"status"}},
		GeneratedClientTag:  "customer",
		PackageExportName:   "listCustomerOrders",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		NamespacePathPrefix: "/v1/customer",
		LifecycleStatus:     "active",
	}
}

func TestRouteRecordValidationRequiresContractMetadata(t *testing.T) {
	if err := ValidateRouteRecord(RouteRecord{}); err == nil {
		t.Fatalf("empty route record must be rejected")
	}

	record := validRouteRecord()
	record.Capability = ""
	if err := ValidateRouteRecord(record); err == nil {
		t.Fatalf("route record missing capability must be rejected")
	}

	record = validRouteRecord()
	if err := ValidateRouteRecord(record); err != nil {
		t.Fatalf("valid route record returned error: %v", err)
	}
}

func TestRouteRecordRejectsForbiddenRootsTenantSlugRoutesAndUnstableOperationIDs(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*RouteRecord)
	}{
		{name: "unversioned business route", mutate: func(r *RouteRecord) { r.Path = "/orders" }},
		{name: "op shorthand", mutate: func(r *RouteRecord) { r.Path = "/v1/op/orders" }},
		{name: "platform admin config", mutate: func(r *RouteRecord) { r.Path = "/v1/platform/config" }},
		{name: "tenant slug authorization", mutate: func(r *RouteRecord) { r.Path = "/v1/customer/{tenant_slug}/orders" }},
		{name: "unstable operation id", mutate: func(r *RouteRecord) { r.OperationID = "tmpListCustomerOrders" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := validRouteRecord()
			tt.mutate(&record)
			if err := ValidateRouteRecord(record); err == nil {
				t.Fatalf("route record should be rejected")
			}
		})
	}
}

func TestProviderWebhookRecordRequiresSignatureAuth(t *testing.T) {
	record := validRouteRecord()
	record.Method = http.MethodPost
	record.Path = "/v1/webhooks/razorpay/payments"
	record.NamespacePathPrefix = "/v1/webhooks/{provider}"
	record.OperationID = "receiveRazorpayPaymentWebhook"
	record.AuthAudience = "provider"
	record.AuthClass = AuthClassBearer
	record.TenantSource = TenantSourceProviderMapping
	record.ObjectPredicate = "provider event maps to server-owned tenant"
	record.Capability = "webhooks.receive"
	record.IdempotencyScope = "webhook.razorpay.payment.v1"
	record.Pagination = nil

	if err := ValidateRouteRecord(record); err == nil {
		t.Fatalf("provider webhook without provider_signature auth must be rejected")
	}

	record.AuthClass = AuthClassProviderSignature
	op, err := OperationFromRouteRecord(record)
	if err != nil {
		t.Fatalf("provider webhook operation returned error: %v", err)
	}
	if got := op.Extensions["x-zapna-auth-class"]; got != AuthClassProviderSignature {
		t.Fatalf("x-zapna-auth-class = %v", got)
	}
	for key, want := range map[string]any{
		"x-zapna-api-major":              1,
		"x-zapna-schema-version":         "1.0.0",
		"x-zapna-namespace-path-prefix":  "/v1/webhooks/{provider}",
		"x-zapna-route-lifecycle-status": "active",
	} {
		if got := op.Extensions[key]; got != want {
			t.Fatalf("%s = %v, want %v", key, got, want)
		}
	}
	if len(op.Security) != 1 {
		t.Fatalf("security = %#v, want ProviderSignatureAuth only", op.Security)
	}
	if _, ok := op.Security[0]["ProviderSignatureAuth"]; !ok {
		t.Fatalf("security = %#v, want ProviderSignatureAuth", op.Security)
	}
}

func TestRouteRecordSecurityRequirementsMatchAuthClass(t *testing.T) {
	record := validRouteRecord()
	op, err := OperationFromRouteRecord(record)
	if err != nil {
		t.Fatalf("bearer route operation returned error: %v", err)
	}
	if len(op.Security) != 1 {
		t.Fatalf("bearer security = %#v, want one requirement", op.Security)
	}
	if _, ok := op.Security[0]["BearerAuth"]; !ok {
		t.Fatalf("bearer security = %#v, want BearerAuth", op.Security)
	}

	record = validRouteRecord()
	record.Path = "/v1/openapi.json"
	record.NamespacePathPrefix = "/v1/openapi.json"
	record.OperationID = "getOpenAPI"
	record.AuthAudience = "internal"
	record.AuthClass = AuthClassInternalNetwork
	record.TenantSource = TenantSourceNone
	record.ObjectPredicate = "none"
	record.Capability = "api.contract.read"
	record.Pagination = nil
	op, err = OperationFromRouteRecord(record)
	if err != nil {
		t.Fatalf("internal route operation returned error: %v", err)
	}
	if len(op.Security) != 1 {
		t.Fatalf("internal security = %#v, want one requirement", op.Security)
	}
	if _, ok := op.Security[0]["InternalNetworkAuth"]; !ok {
		t.Fatalf("internal security = %#v, want InternalNetworkAuth", op.Security)
	}
	if _, ok := op.Security[0]["InternalContractTokenAuth"]; !ok {
		t.Fatalf("internal security = %#v, want InternalContractTokenAuth", op.Security)
	}
}

func TestRouteRecordV2050MetadataAndCanonicalRoots(t *testing.T) {
	for _, tc := range []struct {
		name      string
		path      string
		namespace string
	}{
		{name: "customer", path: "/v1/customer/orders", namespace: "/v1/customer"},
		{name: "operator", path: "/v1/operator/orders", namespace: "/v1/operator"},
		{name: "owner", path: "/v1/owner/stores", namespace: "/v1/owner"},
		{name: "admin", path: "/v1/admin/api-versioning/routes", namespace: "/v1/admin"},
		{name: "auth", path: "/v1/auth/logout", namespace: "/v1/auth"},
		{name: "catalog", path: "/v1/catalog/listings", namespace: "/v1/catalog"},
		{name: "picker", path: "/v1/picker/tasks", namespace: "/v1/picker"},
		{name: "rider", path: "/v1/rider/tasks", namespace: "/v1/rider"},
		{name: "mobile customer", path: "/v1/mobile/customer/bootstrap", namespace: "/v1/mobile/customer"},
		{name: "mobile picker", path: "/v1/mobile/picker/bootstrap", namespace: "/v1/mobile/picker"},
		{name: "mobile rider", path: "/v1/mobile/rider/bootstrap", namespace: "/v1/mobile/rider"},
		{name: "web surface", path: "/v1/web/admin/bootstrap", namespace: "/v1/web/{surface}"},
		{name: "webhook provider", path: "/v1/webhooks/razorpay", namespace: "/v1/webhooks/{provider}"},
		{name: "meta", path: "/v1/_meta/routes", namespace: "/v1/_meta"},
		{name: "internal", path: "/v1/internal/source-truth/guardrails/check", namespace: "/v1/internal"},
		{name: "support", path: "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}", namespace: "/v1/support"},
		{name: "openapi", path: "/v1/openapi.json", namespace: "/v1/openapi.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := validRouteRecord()
			record.Path = tc.path
			record.NamespacePathPrefix = tc.namespace
			if tc.namespace == "/v1/webhooks/{provider}" {
				record.Method = http.MethodPost
				record.AuthAudience = "provider"
				record.AuthClass = AuthClassProviderSignature
				record.TenantSource = TenantSourceProviderMapping
				record.IdempotencyScope = "webhook.provider.v1"
			}
			if err := ValidateRouteRecord(record); err != nil {
				t.Fatalf("ValidateRouteRecord(%s) returned error: %v", tc.path, err)
			}
		})
	}
}

func TestCatalogRouteRecordsAreReadOnlyTenantScoped(t *testing.T) {
	for _, record := range []RouteRecord{
		catalogCategoriesRouteRecord(),
		catalogListingsRouteRecord(),
		catalogListingDetailRouteRecord(),
	} {
		if err := ValidateRouteRecord(record); err != nil {
			t.Fatalf("%s route metadata must validate: %v", record.OperationID, err)
		}
		if record.Method != http.MethodGet || record.IdempotencyScope != "" {
			t.Fatalf("%s must be read-only without idempotency, got method:%s idempotency:%q", record.OperationID, record.Method, record.IdempotencyScope)
		}
		if record.AuthAudience != "customer_or_staff_or_service" || record.AuthClass != AuthClassBearer || record.AuthAdapter != "ZapnaAuthAdapter" {
			t.Fatalf("%s auth metadata = audience:%s class:%s adapter:%s", record.OperationID, record.AuthAudience, record.AuthClass, record.AuthAdapter)
		}
		if record.TenantSource != TenantSourceJWTMembership || record.ObjectPredicate != "none" || record.Capability != "catalog.read" {
			t.Fatalf("%s tenant/object/capability = %s/%s/%s", record.OperationID, record.TenantSource, record.ObjectPredicate, record.Capability)
		}
		if record.RateLimitPolicyKey != "catalog.read.default.v1" {
			t.Fatalf("%s rate-limit policy = %s, want catalog.read.default.v1", record.OperationID, record.RateLimitPolicyKey)
		}
		for _, code := range []string{"auth.capability_denied", "tenant.required", "tenant.context_ambiguous", "catalog.feature_disabled", "system.dependency_unready"} {
			if !stringSliceContains(record.ErrorCodes, code) {
				t.Fatalf("%s missing problem code %s in %#v", record.OperationID, code, record.ErrorCodes)
			}
		}
		if record.OperationID == "getCatalogListing" && !stringSliceContains(record.ErrorCodes, "request.validation_failed") {
			t.Fatalf("getCatalogListing must publish request.validation_failed for malformed listing_id: %#v", record.ErrorCodes)
		}
	}
}

func TestV2033CreateRoutePublishesSecurityAndIdempotencyContract(t *testing.T) {
	record := parseRunCreateRouteRecord()
	if err := ValidateRouteRecord(record); err != nil {
		t.Fatalf("parse-run create route metadata must validate: %v", err)
	}
	if record.Method != http.MethodPost || record.Path != "/v1/imports/parse-runs" || record.OperationID != "createImportParseRun" {
		t.Fatalf("route identity = %s %s %s", record.Method, record.Path, record.OperationID)
	}
	if record.AuthClass != AuthClassBearer || record.Capability != "import.parser.parse.start" || record.ObjectPredicate != PredicateOperatorTenantMembershipRoute {
		t.Fatalf("security metadata = auth:%s capability:%s predicate:%s", record.AuthClass, record.Capability, record.ObjectPredicate)
	}
	if record.TenantSource != TenantSourceJWTMembership || record.NamespacePathPrefix != "/v1/imports" {
		t.Fatalf("tenant/namespace = %s/%s", record.TenantSource, record.NamespacePathPrefix)
	}
	if record.IdempotencyScope != "import_parser.parse_run.create" || record.IdempotencyStrategy != IdempotencyStrategyStoredResponse {
		t.Fatalf("idempotency metadata = %s/%s", record.IdempotencyScope, record.IdempotencyStrategy)
	}
	if record.AuditEvent != "import.parse_run.created" || record.GeneratedClientTag != "imports" || record.Internal || record.Hidden {
		t.Fatalf("audit/client/exposure = %s/%s/%t/%t", record.AuditEvent, record.GeneratedClientTag, record.Internal, record.Hidden)
	}
	for _, code := range []string{
		"idempotency.key_missing", "idempotency.key_reuse", "auth.capability_denied", "audit.write_unavailable",
		"import_parser.upload_not_ready", "import_parser.unsupported_file_type", "import_parser.file_too_large",
		"import_parser.too_many_rows", "import_parser.unsafe_xlsx_features", "import_parser.duplicate_headers",
		"import_parser.no_data_rows", "import_parser.wrong_store_or_outlet", "import_parser.feature_disabled",
	} {
		if !stringSliceContains(record.ErrorCodes, code) {
			t.Fatalf("parse-run route missing problem code %s in %#v", code, record.ErrorCodes)
		}
	}
}

type v2033RouteRegistrySeed struct {
	namespaceID         string
	path                string
	method              string
	apiMajor            string
	schemaVersion       string
	status              string
	authClass           string
	idempotencyRequired bool
}

func TestV2033RouteRegistrySeedMatchesRuntimeContract(t *testing.T) {
	migrationDir := filepath.Join("..", "..", "migrations")
	seed := readTestFile(t, filepath.Join(migrationDir, "202607180031_v2_033_route_registry_seed.sql"))
	foundation := readTestFile(t, filepath.Join(migrationDir, "202606280050_v2_050_api_versioning.sql"))

	tuplePattern := regexp.MustCompile(`(?s)\(\s*'[^']+'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(\d+)\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(true|false)\s*,\s*(true|false)\s*,\s*(true|false)\s*,\s*'\{\}'::jsonb\s*,\s*'\{\}'::jsonb\s*\)`)
	matches := tuplePattern.FindAllStringSubmatch(seed, -1)
	if len(matches) != 5 {
		t.Fatalf("V2-033 route seed rows = %d, want exactly 5 well-formed rows", len(matches))
	}

	allowedAuthClasses := sqlCheckValues(t, foundation, "api_route_version_auth_class_check", "auth_class")
	seeds := make(map[string]v2033RouteRegistrySeed, len(matches))
	for _, match := range matches {
		row := v2033RouteRegistrySeed{
			namespaceID:         match[1],
			path:                match[2],
			method:              match[3],
			apiMajor:            match[4],
			schemaVersion:       match[5],
			status:              match[6],
			authClass:           match[7],
			idempotencyRequired: match[8] == "true",
		}
		if !allowedAuthClasses[row.authClass] {
			t.Fatalf("%s %s auth class %q violates V2-050", row.method, row.path, row.authClass)
		}
		key := row.method + " " + row.path
		if _, exists := seeds[key]; exists {
			t.Fatalf("duplicate V2-033 route seed %s", key)
		}
		seeds[key] = row
	}

	wantCapabilities := map[string]string{
		"POST /v1/imports/parse-runs":                                "import.parser.parse.start",
		"GET /v1/imports/parse-runs/{parse_run_id}":                  "import.parser.parse.read",
		"GET /v1/imports/parse-runs/{parse_run_id}/rows":             "import.parser.parse.read",
		"GET /v1/internal/imports/parse-runs/{parse_run_id}/sample":  "import.parser.mapping.sample.read",
		"GET /v1/internal/imports/parse-runs/{parse_run_id}/handoff": "import.parser.publish.handoff.read",
	}
	namespaceIDs := map[string]string{
		"/v1/imports":  "00000000-0000-0000-0000-000000033101",
		"/v1/internal": "00000000-0000-0000-0000-000000029102",
	}
	seen := make(map[string]bool, len(wantCapabilities))
	for _, record := range RuntimeRouteRecords(buildinfo.Info{Service: "core", Version: "test"}) {
		key := record.Method + " " + record.Path
		wantCapability, ok := wantCapabilities[key]
		if !ok {
			continue
		}
		row, ok := seeds[key]
		if !ok {
			t.Fatalf("runtime route %s is absent from V2-033 route seed", key)
		}
		if record.Capability != wantCapability {
			t.Fatalf("%s capability = %q, want %q", key, record.Capability, wantCapability)
		}
		wantAuthClass := record.AuthClass
		if wantAuthClass == AuthClassServiceToken {
			wantAuthClass = "service"
		}
		if row.namespaceID != namespaceIDs[record.NamespacePathPrefix] ||
			row.authClass != wantAuthClass ||
			row.idempotencyRequired != (record.IdempotencyScope != "") ||
			row.apiMajor != strconv.Itoa(record.APIMajor) ||
			row.schemaVersion != record.SchemaVersion ||
			row.status != record.LifecycleStatus {
			t.Fatalf("seed/runtime metadata drift for %s: seed=%#v runtime=%#v", key, row, record)
		}
		seen[key] = true
	}
	if len(seen) != len(wantCapabilities) || len(seeds) != len(wantCapabilities) {
		t.Fatalf("V2-033 seed/runtime coverage = %d/%d, want %d exact routes", len(seeds), len(seen), len(wantCapabilities))
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

func sqlCheckValues(t *testing.T, migration, constraint, column string) map[string]bool {
	t.Helper()
	constraintPattern := regexp.MustCompile(
		`CONSTRAINT\s+` + regexp.QuoteMeta(constraint) + `\s+CHECK\s+\(` +
			regexp.QuoteMeta(column) + `\s+IN\s+\(([^)]*)\)\)`,
	)
	match := constraintPattern.FindStringSubmatch(migration)
	if len(match) != 2 {
		t.Fatalf("V2-050 constraint %s is missing or malformed", constraint)
	}
	values := map[string]bool{}
	for _, value := range regexp.MustCompile(`'([^']+)'`).FindAllStringSubmatch(match[1], -1) {
		values[value[1]] = true
	}
	if len(values) == 0 {
		t.Fatalf("V2-050 constraint %s has no accepted values", constraint)
	}
	return values
}

func TestV2033SummaryRowsRoutesPublishSafeContracts(t *testing.T) {
	records := []RouteRecord{parseRunSummaryRouteRecord(), parseRunRowsRouteRecord()}
	for _, record := range records {
		if err := ValidateRouteRecord(record); err != nil {
			t.Fatalf("%s metadata must validate: %v", record.OperationID, err)
		}
		if record.Method != http.MethodGet || record.AuthClass != AuthClassBearer || record.Capability != "import.parser.parse.read" || record.ObjectPredicate != PredicateOperatorTenantMembershipRoute {
			t.Fatalf("%s security metadata = %#v", record.OperationID, record)
		}
		if record.IdempotencyScope != "" || record.AuditEvent != "import.parse_run.read" || record.GeneratedClientTag != "imports" || record.Internal || record.Hidden {
			t.Fatalf("%s read metadata = %#v", record.OperationID, record)
		}
		for _, code := range []string{"request.validation_failed", "auth.capability_denied", "object.not_found", "audit.write_unavailable", "system.dependency_unready"} {
			if !stringSliceContains(record.ErrorCodes, code) {
				t.Fatalf("%s missing %q", record.OperationID, code)
			}
		}
	}
	rows := records[1]
	if rows.Pagination == nil || rows.Pagination.DefaultLimit != 25 || rows.Pagination.MaxLimit != 99 || !reflect.DeepEqual(rows.Pagination.CursorFields, []string{"source_sheet_name", "source_row_number", "staged_row_id"}) {
		t.Fatalf("rows pagination = %#v", rows.Pagination)
	}
	if !stringSliceContains(rows.ErrorCodes, "import_parser.feature_disabled") {
		t.Fatalf("rows errors = %#v", rows.ErrorCodes)
	}
	encoded, err := json.Marshal(rows.Example)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encoded, []byte("raw_values")) {
		t.Fatalf("route example leaks raw values: %s", encoded)
	}
}

func TestV2033SampleHandoffRoutesAreHiddenPurposeBoundServiceContracts(t *testing.T) {
	want := map[string]string{
		"/v1/internal/imports/parse-runs/{parse_run_id}/sample":  "import.parser.mapping.sample.read",
		"/v1/internal/imports/parse-runs/{parse_run_id}/handoff": "import.parser.publish.handoff.read",
	}
	records := RuntimeRouteRecords(buildinfo.Info{Service: "core", Version: "test"})
	for path, capability := range want {
		var found *RouteRecord
		for index := range records {
			if records[index].Method == http.MethodGet && records[index].Path == path {
				found = &records[index]
				break
			}
		}
		if found == nil {
			t.Fatalf("missing route record %s", path)
		}
		if !found.Hidden || found.AuthClass != AuthClassServiceToken || found.AuthAudience != "internal" || found.Capability != capability || found.TenantSource != TenantSourceWorkerSource || found.ObjectPredicate != PredicateServiceTenantScopeRoute {
			t.Fatalf("unsafe route metadata for %s: %#v", path, *found)
		}
		for _, code := range []string{"api.internal_version_unsupported", "auth.capability_denied", "object.not_found", "audit.write_unavailable"} {
			if !slices.Contains(found.ErrorCodes, code) {
				t.Fatalf("%s missing %s: %#v", path, code, found.ErrorCodes)
			}
		}
	}
}

func TestV2050RuntimeRouteCompatibilityFlagsStayInsideCanonicalAllowlists(t *testing.T) {
	for _, record := range RuntimeRouteRecords(buildinfo.Info{Service: "core", Version: "test"}) {
		if record.ForceUpgradeAllowed && !apiversioning.IsForceUpgradeAllowedRoute(record.Path) {
			t.Errorf("%s is not a canonical force-upgrade exception", record.Path)
		}
		if record.KillSwitchAllowed && !apiversioning.IsKillSwitchAllowedRoute(record.Path) {
			t.Errorf("%s is not a canonical kill-switch exception", record.Path)
		}
	}
}

func TestV2050SessionContextRegistryRepairMatchesRuntimeIdempotency(t *testing.T) {
	var found *RouteRecord
	for _, record := range RuntimeRouteRecords(buildinfo.Info{Service: "core", Version: "test"}) {
		if record.Method == http.MethodPost && record.Path == "/v1/auth/session/context" {
			found = &record
			break
		}
	}
	if found == nil || found.IdempotencyScope != "auth.session.context.v1" {
		t.Fatalf("session context runtime idempotency metadata = %#v", found)
	}

	migration := readTestFile(t, filepath.Join("..", "..", "migrations", "202608010039_v2_050_canonical_route_exceptions.sql"))
	for _, required := range []string{
		"route_pattern = '/v1/auth/session/context'",
		"method = 'POST'",
		"api_major = 1",
		"idempotency_required = true",
	} {
		if !strings.Contains(migration, required) {
			t.Fatalf("V2-050 registry repair is missing %q", required)
		}
	}
}

func TestV2033RuntimeRouteInventoryHasExactlyThreePublicAndTwoInternalRoutes(t *testing.T) {
	want := map[string]string{
		"POST /v1/imports/parse-runs":                                "createImportParseRun",
		"GET /v1/imports/parse-runs/{parse_run_id}":                  "getImportParseRun",
		"GET /v1/imports/parse-runs/{parse_run_id}/rows":             "listImportParseRunRows",
		"GET /v1/internal/imports/parse-runs/{parse_run_id}/sample":  "getImportParseRunSample",
		"GET /v1/internal/imports/parse-runs/{parse_run_id}/handoff": "getImportParseRunHandoff",
	}
	got := map[string]string{}
	for _, record := range RuntimeRouteRecords(buildinfo.Info{Service: "core", Version: "test"}) {
		if strings.Contains(record.Path, "/imports/parse-runs") {
			got[record.Method+" "+record.Path] = record.OperationID
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("V2-033 runtime routes = %#v, want %#v", got, want)
	}
}

func TestV2033RouteExamplesPublishOnlyServerOwnedImportKind(t *testing.T) {
	seen := 0
	for _, record := range RuntimeRouteRecords(buildinfo.Info{Service: "core", Version: "test"}) {
		if !strings.Contains(record.Path, "/imports/parse-runs") {
			continue
		}
		seen++
		if record.Example["import_kind"] != "stock_sheet" {
			t.Errorf("%s %s import_kind example = %#v, want stock_sheet", record.Method, record.Path, record.Example["import_kind"])
		}
		encoded, err := json.Marshal(record.Example)
		if err != nil {
			t.Fatalf("marshal %s example: %v", record.OperationID, err)
		}
		for _, forbidden := range []string{"raw_values", "object_key", "signed_url", "filename", "publish_instruction"} {
			if bytes.Contains(encoded, []byte(forbidden)) {
				t.Errorf("%s example leaks forbidden field %s", record.OperationID, forbidden)
			}
		}
	}
	if seen != 5 {
		t.Fatalf("saw %d V2-033 route examples, want 5", seen)
	}
}

func TestSourceTruthDiagnosticsRouteIsSupportCaseBoundReadOnly(t *testing.T) {
	record := sourceTruthDiagnosticsRouteRecord()
	if err := ValidateRouteRecord(record); err != nil {
		t.Fatalf("source truth diagnostics route metadata must validate: %v", err)
	}
	if record.Method != http.MethodGet || record.IdempotencyScope != "" {
		t.Fatalf("diagnostics route must be read-only without idempotency, got method:%s idempotency:%q", record.Method, record.IdempotencyScope)
	}
	if record.AuthAudience != "support" || record.AuthClass != AuthClassBearer || record.AuthAdapter != "ZapnaAuthAdapter" {
		t.Fatalf("diagnostics auth metadata = audience:%s class:%s adapter:%s", record.AuthAudience, record.AuthClass, record.AuthAdapter)
	}
	if record.TenantSource != TenantSourcePlatformCase || record.ObjectPredicate != "support_case_access" {
		t.Fatalf("diagnostics tenant/object metadata = tenant:%s object:%s", record.TenantSource, record.ObjectPredicate)
	}
	if record.Capability != "source_truth.diagnostics.read" || record.AuditEvent != "source_truth.diagnostics.read" {
		t.Fatalf("diagnostics capability/audit = %s/%s", record.Capability, record.AuditEvent)
	}
	if record.Internal || record.Hidden {
		t.Fatalf("diagnostics support route should be documented but protected, internal:%t hidden:%t", record.Internal, record.Hidden)
	}
	for _, code := range []string{"auth.capability_denied", "auth.case_required", "request.validation_failed", "source_truth.diagnostics.disabled", "audit.write_unavailable"} {
		if !stringSliceContains(record.ErrorCodes, code) {
			t.Fatalf("source truth diagnostics route missing problem code %s in %#v", code, record.ErrorCodes)
		}
	}
}

func TestSourceTruthGuardrailCheckRouteRequiresInternalServiceAuthAndIdempotency(t *testing.T) {
	record := sourceTruthGuardrailCheckRouteRecord()
	if err := ValidateRouteRecord(record); err != nil {
		t.Fatalf("source truth route metadata must validate: %v", err)
	}
	if record.AuthAudience != "internal" || record.AuthClass != AuthClassServiceToken || !record.Internal || !record.Hidden {
		t.Fatalf("source truth auth/exposure metadata = audience:%s class:%s internal:%t hidden:%t", record.AuthAudience, record.AuthClass, record.Internal, record.Hidden)
	}
	if record.TenantSource != TenantSourceWorkerSource || record.ObjectPredicate != "none" {
		t.Fatalf("source truth tenant/object metadata = tenant:%s object:%s", record.TenantSource, record.ObjectPredicate)
	}
	if record.IdempotencyScope != "source_truth.guardrail.check.v1" {
		t.Fatalf("idempotency scope = %q", record.IdempotencyScope)
	}
	for _, code := range []string{"idempotency.key_missing", "idempotency.key_reuse", "request.invalid_json", "request.validation_failed", "auth.capability_denied", "tenant.required", "tenant.context_ambiguous", "audit.write_unavailable"} {
		if !stringSliceContains(record.ErrorCodes, code) {
			t.Fatalf("source truth route missing problem code %s in %#v", code, record.ErrorCodes)
		}
	}
	op, err := OperationFromRouteRecord(record)
	if err != nil {
		t.Fatalf("source truth operation returned error: %v", err)
	}
	if len(op.Security) != 1 {
		t.Fatalf("security = %#v, want ServiceTokenAuth only", op.Security)
	}
	if _, ok := op.Security[0]["ServiceTokenAuth"]; !ok {
		t.Fatalf("security = %#v, want ServiceTokenAuth", op.Security)
	}
}

func TestRouteRecordV2050RejectsForbiddenAliasesAndWebhookCatchAll(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*RouteRecord)
	}{
		{name: "platform admin", mutate: func(r *RouteRecord) { r.Path = "/v1/platform/config"; r.NamespacePathPrefix = "/v1/platform" }},
		{name: "op shorthand", mutate: func(r *RouteRecord) { r.Path = "/v1/op/orders"; r.NamespacePathPrefix = "/v1/op" }},
		{name: "legacy version endpoint", mutate: func(r *RouteRecord) { r.Path = "/v1/version"; r.NamespacePathPrefix = "/v1/_meta" }},
		{name: "unversioned operator", mutate: func(r *RouteRecord) { r.Path = "/operator/orders"; r.NamespacePathPrefix = "/operator" }},
		{name: "unregistered first segment", mutate: func(r *RouteRecord) { r.Path = "/v1/inventory/items"; r.NamespacePathPrefix = "/v1/inventory" }},
		{name: "mobile adjacent segment", mutate: func(r *RouteRecord) {
			r.Path = "/v1/mobile/customerx/bootstrap"
			r.NamespacePathPrefix = "/v1/mobile/customer"
		}},
		{name: "api major mismatch", mutate: func(r *RouteRecord) { r.APIMajor = 2 }},
		{name: "schema version not semver", mutate: func(r *RouteRecord) { r.SchemaVersion = "core.v1" }},
		{name: "active webhook catch all", mutate: func(r *RouteRecord) {
			r.Method = http.MethodPost
			r.Path = "/v1/webhooks/{provider}/{event_family}"
			r.NamespacePathPrefix = "/v1/webhooks/{provider}"
			r.AuthClass = AuthClassProviderSignature
			r.IdempotencyScope = "webhook.catchall.v1"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := validRouteRecord()
			tc.mutate(&record)
			if err := ValidateRouteRecord(record); err == nil {
				t.Fatalf("ValidateRouteRecord should reject %#v", record)
			}
		})
	}
}

func TestRegisterRouteRefusesMissingMetadata(t *testing.T) {
	app := BuildAPI(testBuildInfo())
	err := RegisterRoute[struct{}, struct{}](app, RouteRecord{}, func(context.Context, *struct{}) (*struct{}, error) {
		return &struct{}{}, nil
	})
	if err == nil {
		t.Fatalf("RegisterRoute must reject missing route metadata")
	}

	record := validRouteRecord()
	record.LifecycleStatus = "sunset"
	err = RegisterRoute[struct{}, struct{}](app, record, func(context.Context, *struct{}) (*struct{}, error) {
		return &struct{}{}, nil
	})
	if err == nil {
		t.Fatalf("RegisterRoute must reject sunset routes with active handlers")
	}
}

func TestRegisterRouteAppliesDeprecatedLifecycleMiddleware(t *testing.T) {
	router := chi.NewRouter()
	app := humachi.New(router, Config(testBuildInfo()))
	record := validRouteRecord()
	record.Path = "/v1/customer/deprecated-orders"
	record.OperationID = "listDeprecatedCustomerOrders"
	record.PackageExportName = "listDeprecatedCustomerOrders"
	record.LifecycleStatus = "deprecated"
	record.DeprecatedAt = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	record.SunsetAt = time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	record.ReplacementRoute = "/v2/customer/orders"
	record.MigrationDocURL = "https://docs.zapna.invalid/api/v2/customer-orders"

	err := RegisterRoute[struct{}, struct {
		Status string `json:"status"`
	}](app, record, func(context.Context, *struct{}) (*struct {
		Status string `json:"status"`
	}, error) {
		return &struct {
			Status string `json:"status"`
		}{Status: "ok"}, nil
	})
	if err != nil {
		t.Fatalf("RegisterRoute returned error: %v", err)
	}

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/customer/deprecated-orders", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("deprecated Huma route status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if response.Header().Get(apiversioning.RouteStatusHeader) != string(apiversioning.RouteStatusDeprecated) {
		t.Fatalf("deprecated Huma route missing status header: %#v", response.Header())
	}
	if response.Header().Get("Deprecation") == "" || response.Header().Get("Sunset") == "" || len(response.Header().Values("Link")) < 2 {
		t.Fatalf("deprecated Huma route missing lifecycle headers: %#v", response.Header())
	}
}

func TestIngressMiddlewareOrderPlacesCorrelationAndWebhookCaptureBeforeValidation(t *testing.T) {
	order := IngressMiddlewareOrderFor(validRouteRecord())
	assertBefore(t, order, MiddlewareRequestID, MiddlewareSchemaValidation)

	webhook := validRouteRecord()
	webhook.Method = http.MethodPost
	webhook.Path = "/v1/webhooks/razorpay/payments"
	webhook.NamespacePathPrefix = "/v1/webhooks/{provider}"
	webhook.OperationID = "receiveRazorpayPaymentWebhook"
	webhook.AuthClass = AuthClassProviderSignature
	webhook.AuthAudience = "provider"
	webhook.TenantSource = TenantSourceProviderMapping
	webhook.IdempotencyScope = "webhook.razorpay.payment.v1"
	webhook.Pagination = nil

	order = IngressMiddlewareOrderFor(webhook)
	assertBefore(t, order, MiddlewareRawBodyCapture, MiddlewareProviderSignatureVerification)
	assertBefore(t, order, MiddlewareRawBodyCapture, MiddlewareSchemaValidation)
}

func TestIngressMiddlewareOrderPlacesStepUpGuardBeforeHandler(t *testing.T) {
	record := validRouteRecord()
	record.StepUpAction = "session_logout_all"
	record.StepUpActions = []string{"session_logout_all"}

	order := IngressMiddlewareOrderFor(record)
	assertBefore(t, order, MiddlewareObjectAuthorization, MiddlewareStepUpGuard)
	assertBefore(t, order, MiddlewareIdempotency, MiddlewareStepUpGuard)
	assertBefore(t, order, MiddlewareStepUpGuard, MiddlewareHandler)
}

func TestProtectedSessionRoutesExposeStepUpGuardProblemCodes(t *testing.T) {
	required := protectedSessionStepUpErrorCodes()
	for _, record := range RuntimeRouteRecords(testBuildInfo()) {
		if record.StepUpAction == "" && len(record.StepUpActions) == 0 {
			continue
		}
		for _, code := range required {
			if !stringSliceContains(record.ErrorCodes, code) {
				t.Fatalf("%s %s missing protected route guard error code %s in %#v", record.Method, record.Path, code, record.ErrorCodes)
			}
		}
	}
}

func TestSupportRecoveryRiskUnlockUsesCaseRateLimitPolicy(t *testing.T) {
	record := authSupportRecoveryRiskUnlockRouteRecord()
	if record.RateLimitPolicyKey != "auth.support_recovery_risk_unlock.case.24h.v1" {
		t.Fatalf("support recovery rate limit = %s, want case 24h policy", record.RateLimitPolicyKey)
	}
	if !stringSliceContains(record.ErrorCodes, "auth.rate_limited") {
		t.Fatalf("support recovery route missing auth.rate_limited in %#v", record.ErrorCodes)
	}
	for _, code := range []string{"auth.two_person_required", "auth.two_person_same_actor_denied"} {
		if !stringSliceContains(record.ErrorCodes, code) {
			t.Fatalf("support recovery route missing %s in %#v", code, record.ErrorCodes)
		}
	}
}

func TestSessionContextRouteRequiresV2004IdempotencyScope(t *testing.T) {
	record := authSessionContextRouteRecord()
	if record.IdempotencyScope != "auth.session.context.v1" {
		t.Fatalf("session context idempotency scope = %q, want auth.session.context.v1", record.IdempotencyScope)
	}
	if err := ValidateRouteRecord(record); err != nil {
		t.Fatalf("session context route metadata must validate with idempotency scope: %v", err)
	}
	for _, code := range []string{"idempotency.key_missing", "idempotency.key_invalid", "idempotency.in_progress", "idempotency.key_reuse"} {
		if !stringSliceContains(record.ErrorCodes, code) {
			t.Fatalf("session context route missing idempotency problem code %s in %#v", code, record.ErrorCodes)
		}
	}
}

func TestDeviceBindingEnrollmentDerivesCustomerOrOwnerAuthorityInsideHandler(t *testing.T) {
	record := authDeviceBindingEnrollRouteRecord()
	if record.TenantSource != TenantSourceNone ||
		record.ObjectPredicate != "none" ||
		record.AuthAudience != "customer_or_staff" ||
		record.Capability != "auth.session.device_binding.enroll" {
		t.Fatalf("device enrollment route authority = %#v", record)
	}
	if !record.MobileImpactRequired {
		t.Fatal("customer device enrollment must remain a mobile-impact contract")
	}
	if err := ValidateRouteRecord(record); err != nil {
		t.Fatalf("device enrollment route metadata must validate: %v", err)
	}
}

func TestOperatorWebTOTPAndSharedStepUpCompatibilityContracts(t *testing.T) {
	for _, record := range []RouteRecord{
		authTOTPEnrollmentStartRouteRecord(),
		authTOTPEnrollmentConfirmRouteRecord(),
		authTOTPEvidenceRouteRecord(),
	} {
		if record.MobileImpactRequired {
			t.Fatalf("%s must accept the operator-web header contract", record.OperationID)
		}
	}
	for _, record := range []RouteRecord{
		authStepUpChallengeCreateRouteRecord(),
		authStepUpChallengeVerifyRouteRecord(),
	} {
		if !record.MobileImpactRequired {
			t.Fatalf("%s must retain mobile compatibility enforcement for shared callers", record.OperationID)
		}
	}
}

func TestV2050CatalogRouteRegistrySeedMatchesRuntimeContract(t *testing.T) {
	const migrationName = "202608030050_v2_050_catalog_route_registry.sql"
	migrationPath := filepath.Join("..", "..", "migrations", migrationName)
	body, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read V2-050 catalog route-registry migration: %v", err)
	}
	sql := string(body)
	downIndex := strings.Index(sql, "-- +goose Down")
	if downIndex == -1 {
		t.Fatal("V2-050 catalog route-registry migration is missing goose Down")
	}
	for _, forbidden := range []string{"DELETE ", "TRUNCATE ", "DROP ", "ALTER "} {
		if strings.Contains(strings.ToUpper(sql[:downIndex]), forbidden) {
			t.Fatalf("V2-050 catalog route-registry migration must be additive; found %q", forbidden)
		}
	}
	for _, line := range strings.Split(sql[downIndex+len("-- +goose Down"):], "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "--") {
			t.Fatalf("V2-050 catalog route-registry Down must retain evidence; found executable SQL %q", line)
		}
	}
	for _, required := range []string{
		"ON CONFLICT (route_pattern, method, api_major) DO NOTHING",
		"RAISE EXCEPTION",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("V2-050 catalog route-registry migration missing guarded conflict contract %q", required)
		}
	}

	type migrationRoute struct {
		id, namespace, path, method, schema, status, auth string
		apiMajor                                          int
		idempotency, forceUpgrade, killSwitch             bool
	}
	tuplePattern := regexp.MustCompile(`(?is)\(\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(\d+)\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(true|false)\s*,\s*(true|false)\s*,\s*(true|false)\s*,\s*'\{\}'::jsonb\s*,\s*'\{\}'::jsonb\s*\)`)
	matches := tuplePattern.FindAllStringSubmatch(sql[:downIndex], -1)
	if len(matches) != 4 {
		t.Fatalf("V2-050 catalog route-registry tuple count = %d, want 4", len(matches))
	}
	byKey := make(map[string]migrationRoute, len(matches))
	for _, match := range matches {
		apiMajor, parseErr := strconv.Atoi(match[5])
		if parseErr != nil {
			t.Fatalf("parse API major %q: %v", match[5], parseErr)
		}
		idempotency, _ := strconv.ParseBool(match[9])
		forceUpgrade, _ := strconv.ParseBool(match[10])
		killSwitch, _ := strconv.ParseBool(match[11])
		row := migrationRoute{
			id: match[1], namespace: match[2], path: match[3], method: match[4],
			apiMajor: apiMajor, schema: match[6], status: match[7], auth: match[8],
			idempotency: idempotency, forceUpgrade: forceUpgrade, killSwitch: killSwitch,
		}
		key := row.method + " " + row.path
		if _, exists := byKey[key]; exists {
			t.Fatalf("duplicate V2-050 catalog route key %s", key)
		}
		byKey[key] = row
	}

	expectedIDs := map[string]string{
		"GET /v1/catalog/categories":                                 "00000000-0000-0000-0000-000000050322",
		"GET /v1/catalog/listings":                                   "00000000-0000-0000-0000-000000050323",
		"GET /v1/catalog/listings/{listing_id}":                      "00000000-0000-0000-0000-000000050324",
		"POST /v1/operator/catalog/listings/{listing_id}/visibility": "00000000-0000-0000-0000-000000050325",
	}
	runtimeCount := 0
	for _, record := range RuntimeRouteRecords(testBuildInfo()) {
		key := record.Method + " " + record.Path
		expectedID, selected := expectedIDs[key]
		if !selected {
			continue
		}
		runtimeCount++
		row, ok := byKey[key]
		if !ok {
			t.Fatalf("migration missing compiled route %s", key)
		}
		expectedNamespace := "00000000-0000-0000-0000-000000050113"
		if strings.HasPrefix(record.Path, "/v1/operator/") {
			expectedNamespace = "00000000-0000-0000-0000-000000050102"
		}
		if row.id != expectedID ||
			row.namespace != expectedNamespace ||
			row.apiMajor != record.APIMajor ||
			row.schema != record.SchemaVersion ||
			row.status != record.LifecycleStatus ||
			row.auth != record.AuthClass ||
			row.idempotency != (record.IdempotencyScope != "") ||
			row.forceUpgrade != record.ForceUpgradeAllowed ||
			row.killSwitch != record.KillSwitchAllowed {
			t.Fatalf("migration/runtime drift for %s: migration=%#v runtime=%#v", key, row, record)
		}
	}
	if runtimeCount != len(expectedIDs) {
		t.Fatalf("compiled catalog route count = %d, want %d", runtimeCount, len(expectedIDs))
	}

	allMigrations, err := filepath.Glob(filepath.Join("..", "..", "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	for _, routeID := range expectedIDs {
		count := 0
		for _, candidate := range allMigrations {
			candidateBody, readErr := os.ReadFile(candidate)
			if readErr != nil {
				t.Fatalf("read migration %s: %v", candidate, readErr)
			}
			count += strings.Count(string(candidateBody), routeID)
		}
		if count != 1 {
			t.Fatalf("route ID %s appears %d times across migrations, want exactly once", routeID, count)
		}
	}
}

func TestV2050OwnerOperatorRouteRegistrySeedMatchesRuntimeContract(t *testing.T) {
	migrationPath := filepath.Join("..", "..", "migrations", "202608100019_v2_050_owner_operator_route_registry.sql")
	body, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read V2-050 owner/operator route-registry migration: %v", err)
	}
	sql := string(body)
	downIndex := strings.Index(sql, "-- +goose Down")
	if downIndex == -1 {
		t.Fatal("V2-050 owner/operator route-registry migration is missing Down marker")
	}
	for _, line := range strings.Split(sql[downIndex+len("-- +goose Down"):], "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "--") {
			t.Fatalf("V2-050 owner/operator route-registry Down must retain evidence; found executable SQL %q", line)
		}
	}
	for _, required := range []string{
		"ON CONFLICT (route_pattern, method, api_major) DO NOTHING",
		"RAISE EXCEPTION",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("V2-050 owner/operator route-registry migration missing guarded conflict contract %q", required)
		}
	}

	type migrationRoute struct {
		id, namespace, path, method, schema, status, auth string
		apiMajor                                          int
		idempotency, forceUpgrade, killSwitch             bool
	}
	tuplePattern := regexp.MustCompile(`(?is)\(\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(\d+)\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(true|false)\s*,\s*(true|false)\s*,\s*(true|false)\s*,\s*'\{\}'::jsonb\s*,\s*'\{\}'::jsonb\s*\)`)
	matches := tuplePattern.FindAllStringSubmatch(sql[:downIndex], -1)
	if len(matches) != 5 {
		t.Fatalf("V2-050 owner/operator route-registry tuple count = %d, want 5", len(matches))
	}
	byKey := make(map[string]migrationRoute, len(matches))
	for _, match := range matches {
		apiMajor, parseErr := strconv.Atoi(match[5])
		if parseErr != nil {
			t.Fatalf("parse API major %q: %v", match[5], parseErr)
		}
		idempotency, _ := strconv.ParseBool(match[9])
		forceUpgrade, _ := strconv.ParseBool(match[10])
		killSwitch, _ := strconv.ParseBool(match[11])
		row := migrationRoute{
			id: match[1], namespace: match[2], path: match[3], method: match[4],
			apiMajor: apiMajor, schema: match[6], status: match[7], auth: match[8],
			idempotency: idempotency, forceUpgrade: forceUpgrade, killSwitch: killSwitch,
		}
		key := row.method + " " + row.path
		if _, exists := byKey[key]; exists {
			t.Fatalf("duplicate V2-050 owner/operator route key %s", key)
		}
		byKey[key] = row
	}

	type expectedRoute struct {
		id, namespace string
	}
	expected := map[string]expectedRoute{
		"POST /v1/owner/signup/start": {
			id: "00000000-0000-0000-0000-000000050326", namespace: "00000000-0000-0000-0000-000000050103",
		},
		"POST /v1/owner/signup/complete": {
			id: "00000000-0000-0000-0000-000000050327", namespace: "00000000-0000-0000-0000-000000050103",
		},
		"GET /v1/owner/store-shell": {
			id: "00000000-0000-0000-0000-000000050328", namespace: "00000000-0000-0000-0000-000000050103",
		},
		"GET /v1/operator/workspace": {
			id: "00000000-0000-0000-0000-000000050329", namespace: "00000000-0000-0000-0000-000000050102",
		},
		"POST /v1/auth/session/device-bind": {
			id: "00000000-0000-0000-0000-000000050330", namespace: "00000000-0000-0000-0000-000000050105",
		},
	}
	runtimeCount := 0
	for _, record := range RuntimeRouteRecords(testBuildInfo()) {
		key := record.Method + " " + record.Path
		expectedRecord, selected := expected[key]
		if !selected {
			continue
		}
		runtimeCount++
		row, ok := byKey[key]
		if !ok {
			t.Fatalf("migration missing compiled route %s", key)
		}
		runtimeAuth := record.AuthClass
		if runtimeAuth == AuthClassNone {
			runtimeAuth = AuthClassPublic
		}
		if row.id != expectedRecord.id ||
			row.namespace != expectedRecord.namespace ||
			row.apiMajor != record.APIMajor ||
			row.schema != record.SchemaVersion ||
			row.status != record.LifecycleStatus ||
			row.auth != runtimeAuth ||
			row.idempotency != (record.IdempotencyScope != "") ||
			row.forceUpgrade != record.ForceUpgradeAllowed ||
			row.killSwitch != record.KillSwitchAllowed {
			t.Fatalf("migration/runtime drift for %s: migration=%#v runtime=%#v", key, row, record)
		}
	}
	if runtimeCount != len(expected) {
		t.Fatalf("compiled owner/operator route count = %d, want %d", runtimeCount, len(expected))
	}

	allMigrations, err := filepath.Glob(filepath.Join("..", "..", "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	for _, expectedRecord := range expected {
		count := 0
		for _, candidate := range allMigrations {
			candidateBody, readErr := os.ReadFile(candidate)
			if readErr != nil {
				t.Fatalf("read migration %s: %v", candidate, readErr)
			}
			count += strings.Count(string(candidateBody), expectedRecord.id)
		}
		if count != 1 {
			t.Fatalf("route ID %s appears %d times across migrations, want exactly once", expectedRecord.id, count)
		}
	}
}

func assertBefore(t *testing.T, order []string, first string, second string) {
	t.Helper()
	firstIndex := -1
	secondIndex := -1
	for i, item := range order {
		if item == first {
			firstIndex = i
		}
		if item == second {
			secondIndex = i
		}
	}
	if firstIndex == -1 || secondIndex == -1 {
		t.Fatalf("order %v missing %s or %s", order, first, second)
	}
	if firstIndex >= secondIndex {
		t.Fatalf("order %v has %s after %s", order, first, second)
	}
}

func stringSliceContains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
