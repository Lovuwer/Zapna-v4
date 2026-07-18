package apiversioning

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV2033RouteRegistrySeedMatchesRuntimeContract(t *testing.T) {
	seedPath := filepath.Join("..", "..", "migrations", "202607180031_v2_033_route_registry_seed.sql")
	seed, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatalf("read V2-033 route registry seed: %v", err)
	}
	sql := string(seed)
	want := []string{
		"'/v1/imports/parse-runs', 'POST'",
		"'/v1/imports/parse-runs/{parse_run_id}', 'GET'",
		"'/v1/imports/parse-runs/{parse_run_id}/rows', 'GET'",
		"'/v1/internal/imports/parse-runs/{parse_run_id}/sample', 'GET'",
		"'/v1/internal/imports/parse-runs/{parse_run_id}/handoff', 'GET'",
	}
	for _, route := range want {
		if strings.Count(sql, route) != 1 {
			t.Fatalf("V2-033 route seed must contain %q exactly once", route)
		}
	}
	for _, forbidden := range []string{"erp_import", "/erp", "tally", "posnext", "frappe"} {
		if strings.Contains(strings.ToLower(sql), forbidden) {
			t.Fatalf("V2-033 route seed contains forbidden legacy scope %q", forbidden)
		}
	}
}

func TestRouteInventoryRejectsUnregisteredExternalRoutesAndBoundaryDrift(t *testing.T) {
	routes := []RuntimeRoute{
		{Method: http.MethodGet, Path: "/v1/customer/orders", NamespacePathPrefix: "/v1/customer", APIMajor: 1, SchemaVersion: "1.0.0", Status: RouteStatusActive, AuthClass: "bearer"},
		{Method: http.MethodGet, Path: "/v1/mobile/customerx/bootstrap", NamespacePathPrefix: "/v1/mobile/customer", APIMajor: 1, SchemaVersion: "1.0.0", Status: RouteStatusActive, AuthClass: "public"},
	}
	_, err := BuildRouteInventory(routes, RuntimeInventoryOptions{IncludeInternal: false})
	if err == nil {
		t.Fatalf("expected route inventory to reject segment-boundary drift")
	}

	routes[1].Path = "/v1/inventory/items"
	routes[1].NamespacePathPrefix = "/v1/inventory"
	_, err = BuildRouteInventory(routes, RuntimeInventoryOptions{IncludeInternal: false})
	if err == nil {
		t.Fatalf("expected route inventory to reject unregistered external namespace")
	}
}

func TestRouteInventoryAllowsLegacyVersionCompatibilityAlias(t *testing.T) {
	routes := []RuntimeRoute{{
		Method:              http.MethodGet,
		Path:                "/v1/version",
		NamespacePathPrefix: "/v1/version",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		Status:              RouteStatusActive,
		AuthClass:           "public",
	}}

	if _, err := BuildRouteInventory(routes, RuntimeInventoryOptions{IncludeInternal: true}); err != nil {
		t.Fatalf("legacy V2-004 compatibility alias must not become a V2-050 namespace failure: %v", err)
	}

	report, err := ReconcileStartupRouteRegistry(
		context.Background(),
		nil,
		routes,
		ReconcileOptions{Environment: "local", OpenAPIRouteKeys: []string{"GET /v1/version"}},
	)
	if err != nil {
		t.Fatalf("local reconciliation rejected the legacy V2-004 compatibility alias: %v", err)
	}
	if len(report.Mismatches) != 1 || report.Mismatches[0].MismatchType != "registry_db_unavailable" {
		t.Fatalf("legacy V2-004 compatibility alias produced unexpected mismatches: %#v", report.Mismatches)
	}
}

func TestRouteInventorySanitizesPublicRoutesAndNamespaces(t *testing.T) {
	routes := []RuntimeRoute{
		{Method: http.MethodGet, Path: "/v1/customer/orders", NamespacePathPrefix: "/v1/customer", APIMajor: 1, SchemaVersion: "1.0.0", Status: RouteStatusActive, AuthClass: "bearer"},
		{Method: http.MethodGet, Path: "/v1/customer/legacy-orders", NamespacePathPrefix: "/v1/customer", APIMajor: 1, SchemaVersion: "1.0.0", Status: RouteStatusDeprecated, AuthClass: "bearer", ReplacementRoute: "/v2/customer/orders", MigrationDocURL: "https://docs.zapna.test/orders-v2"},
		{Method: http.MethodGet, Path: "/v1/admin/private-diagnostics", NamespacePathPrefix: "/v1/admin", APIMajor: 1, SchemaVersion: "1.0.0", Status: RouteStatusActive, AuthClass: "internal_network", Internal: true, Hidden: true},
		{Method: http.MethodPost, Path: "/v1/internal/source-truth/guardrails/check", NamespacePathPrefix: "/v1/internal", APIMajor: 1, SchemaVersion: "1.0.0", Status: RouteStatusActive, AuthClass: "service_token", Internal: true, Hidden: true},
		{Method: http.MethodGet, Path: "/metrics", APIMajor: 0, SchemaVersion: "1.0.0", Status: RouteStatusActive, Internal: true},
	}

	inventory, err := BuildRouteInventory(routes, RuntimeInventoryOptions{IncludeInternal: false})
	if err != nil {
		t.Fatalf("BuildRouteInventory returned error: %v", err)
	}
	if len(inventory.Routes) != 2 {
		t.Fatalf("public routes = %#v, want active/deprecated external only", inventory.Routes)
	}
	for _, route := range inventory.Routes {
		if route.Internal || route.Hidden || route.AuthClass == "internal_network" {
			t.Fatalf("public inventory leaked internal route: %#v", route)
		}
		if route.Status != string(RouteStatusActive) && route.Status != string(RouteStatusDeprecated) {
			t.Fatalf("public inventory leaked route status %q", route.Status)
		}
	}
	if len(inventory.Namespaces) != 1 || inventory.Namespaces[0].PathPrefix != "/v1/customer" {
		t.Fatalf("public namespaces = %#v", inventory.Namespaces)
	}

	internalInventory, err := BuildRouteInventory(routes, RuntimeInventoryOptions{IncludeInternal: true})
	if err != nil {
		t.Fatalf("BuildRouteInventory internal returned error: %v", err)
	}
	found := false
	for _, route := range internalInventory.Routes {
		if route.RoutePattern == "/v1/internal/source-truth/guardrails/check" {
			found = true
			if !route.Internal || !route.Hidden || route.AuthClass != "internal" {
				t.Fatalf("internal source truth route = %#v, want hidden internal auth class", route)
			}
		}
	}
	if !found {
		t.Fatalf("internal inventory missing source truth route: %#v", internalInventory.Routes)
	}
}

func TestStartupRouteRegistryReconcileFailsClosedOutsideLocal(t *testing.T) {
	routes := []RuntimeRoute{
		{Method: http.MethodGet, Path: "/v1/customer/orders", NamespacePathPrefix: "/v1/customer", APIMajor: 1, SchemaVersion: "1.0.0", Status: RouteStatusActive, AuthClass: "bearer"},
	}
	report, err := ReconcileStartupRouteRegistry(context.Background(), nil, routes, ReconcileOptions{Environment: "production"})
	if err == nil {
		t.Fatalf("expected production reconcile without registry DB to fail")
	}
	if !report.FailClosed || len(report.Mismatches) == 0 {
		t.Fatalf("report = %#v, want fail-closed mismatch evidence", report)
	}

	report, err = ReconcileStartupRouteRegistry(context.Background(), nil, routes, ReconcileOptions{Environment: "local"})
	if err != nil {
		t.Fatalf("local reconcile without registry DB returned error: %v", err)
	}
	if !report.WarningMode {
		t.Fatalf("local report = %#v, want warning mode", report)
	}
}

func TestStartupRouteRegistryReconcileMatchesSeededRegistry(t *testing.T) {
	ctx, store, _ := registryStoreForTest(t)
	cleanupTransientRegistryRowsForReconcileTest(t, ctx, store)
	routes := runtimeRoutesFromRegistryForTest(t, ctx, store)

	report, err := ReconcileStartupRouteRegistry(ctx, store, routes, ReconcileOptions{Environment: "ci", OpenAPIRouteKeys: openAPIRouteKeysFromRuntimeForTest(routes)})
	if err != nil {
		t.Fatalf("ReconcileStartupRouteRegistry returned error: %v; report=%#v", err, report)
	}
	if report.FailClosed || report.WarningMode || len(report.Mismatches) != 0 {
		t.Fatalf("unexpected reconcile report: %#v", report)
	}
}

func TestStartupRouteRegistryReconcileAllowsEmittedHiddenInternalRoutes(t *testing.T) {
	report := ReconcileReport{Environment: "ci"}
	routes := []RuntimeRoute{{
		Method:              http.MethodPost,
		Path:                "/v1/internal/source-truth/guardrails/check",
		NamespacePathPrefix: "/v1/internal",
		APIMajor:            1,
		SchemaVersion:       "1.0.0",
		Status:              RouteStatusActive,
		AuthClass:           "service_token",
		Internal:            true,
		Hidden:              true,
	}}

	reconcileOpenAPIRouteKeys(&report, routes, []string{"POST /v1/internal/source-truth/guardrails/check"})

	if len(report.Mismatches) != 0 {
		t.Fatalf("hidden internal emitted route should reconcile without mismatch: %#v", report.Mismatches)
	}
}

func TestStartupRouteRegistryReconcileDetectsRegistryRowsMissingRuntime(t *testing.T) {
	ctx, store, _ := registryStoreForTest(t)
	cleanupTransientRegistryRowsForReconcileTest(t, ctx, store)
	routes := runtimeRoutesFromRegistryForTest(t, ctx, store)
	unique := uniqueNamespaceForTest()
	stalePath := fmt.Sprintf("/v1/customer/stale-route-%d", unique.suffix)
	namespace, err := store.FindNamespaceForRoute(ctx, stalePath)
	if err != nil {
		t.Fatalf("FindNamespaceForRoute: %v", err)
	}
	if err := store.RegisterRoute(ctx, RegisterRouteParams{
		RouteVersionID: uuidForTest("00000000-0000-4000-8000-000000", unique.suffix, 888),
		NamespaceID:    namespace.NamespaceID,
		RoutePattern:   stalePath,
		Method:         http.MethodGet,
		APIMajor:       1,
		SchemaVersion:  "1.0.0",
		Status:         string(RouteStatusActive),
		AuthClass:      "bearer",
	}); err != nil {
		t.Fatalf("RegisterRoute stale row: %v", err)
	}

	report, err := ReconcileStartupRouteRegistry(ctx, store, routes, ReconcileOptions{Environment: "ci", OpenAPIRouteKeys: openAPIRouteKeysFromRuntimeForTest(routes)})
	if err == nil {
		t.Fatalf("expected stale registry row to fail CI reconcile; report=%#v", report)
	}
	seen := map[string]bool{}
	for _, mismatch := range report.Mismatches {
		seen[mismatch.MismatchType] = true
	}
	if !report.FailClosed || !seen["registry_route_missing_runtime"] {
		t.Fatalf("report = %#v, want fail-closed registry_route_missing_runtime", report)
	}
}

func TestStartupRouteRegistryReconcileAllowsSeededInternalRuntimeRoutes(t *testing.T) {
	ctx, store, _ := registryStoreForTest(t)
	cleanupTransientRegistryRowsForReconcileTest(t, ctx, store)
	routes := runtimeRoutesFromRegistryForTest(t, ctx, store)
	for index := range routes {
		if routes[index].Path == "/v1/openapi.json" {
			routes[index].AuthClass = "internal_network"
			routes[index].Internal = true
		}
	}

	report, err := ReconcileStartupRouteRegistry(ctx, store, routes, ReconcileOptions{Environment: "ci", OpenAPIRouteKeys: openAPIRouteKeysFromRuntimeForTest(routes)})
	if err != nil {
		t.Fatalf("seeded internal route returned error: %v; report=%#v", err, report)
	}
	if len(report.Mismatches) != 0 {
		t.Fatalf("seeded internal route produced mismatches: %#v", report.Mismatches)
	}
}

func TestStartupRouteRegistryReconcileDetectsSeededInternalRouteDrift(t *testing.T) {
	ctx, store, _ := registryStoreForTest(t)
	cleanupTransientRegistryRowsForReconcileTest(t, ctx, store)
	routes := runtimeRoutesFromRegistryForTest(t, ctx, store)
	for index := range routes {
		if routes[index].Path == "/v1/openapi.json" {
			routes[index].AuthClass = "internal_network"
			routes[index].Internal = true
			routes[index].SchemaVersion = "9.9.9"
		}
	}

	report, err := ReconcileStartupRouteRegistry(ctx, store, routes, ReconcileOptions{Environment: "ci", OpenAPIRouteKeys: openAPIRouteKeysFromRuntimeForTest(routes)})
	if err == nil {
		t.Fatalf("expected seeded internal route drift to fail CI reconcile; report=%#v", report)
	}
	seen := map[string]bool{}
	for _, mismatch := range report.Mismatches {
		seen[mismatch.MismatchType] = true
	}
	if !report.FailClosed || !seen["route_version_drift"] {
		t.Fatalf("report = %#v, want fail-closed route_version_drift", report)
	}
}

func cleanupTransientRegistryRowsForReconcileTest(t *testing.T, ctx context.Context, store *RegistryStore) {
	t.Helper()
	cleanup := func() {
		_, err := store.db.Exec(ctx, `
			DELETE FROM api_route_version
			WHERE route_pattern LIKE '/v1/test%/status'
			   OR route_pattern LIKE '/v1/customer/stale-route-%'
		`)
		if err != nil {
			t.Fatalf("cleanup transient route versions: %v", err)
		}
		_, err = store.db.Exec(ctx, `
			DELETE FROM api_namespace_registry
			WHERE path_prefix LIKE '/v1/test%'
		`)
		if err != nil {
			t.Fatalf("cleanup transient namespaces: %v", err)
		}
	}
	cleanup()
	t.Cleanup(cleanup)
}

func runtimeRoutesFromRegistryForTest(t *testing.T, ctx context.Context, store *RegistryStore) []RuntimeRoute {
	t.Helper()
	versions, err := store.ListRouteVersions(ctx)
	if err != nil {
		t.Fatalf("ListRouteVersions: %v", err)
	}
	routes := make([]RuntimeRoute, 0, len(versions))
	for _, row := range versions {
		if row.Status != string(RouteStatusActive) && row.Status != string(RouteStatusDeprecated) {
			continue
		}
		namespace, err := store.FindNamespaceForRoute(ctx, row.RoutePattern)
		if err != nil {
			t.Fatalf("FindNamespaceForRoute(%s): %v", row.RoutePattern, err)
		}
		if !isCanonicalNamespacePrefix(namespace.PathPrefix) {
			continue
		}
		routes = append(routes, RuntimeRoute{
			Method:              row.Method,
			Path:                row.RoutePattern,
			NamespacePathPrefix: namespace.PathPrefix,
			APIMajor:            int(row.APIMajor),
			SchemaVersion:       row.SchemaVersion,
			Status:              RouteLifecycleStatus(row.Status),
			AuthClass:           "bearer",
		})
	}
	return routes
}

func openAPIRouteKeysFromRuntimeForTest(routes []RuntimeRoute) []string {
	keys := make([]string, 0, len(routes))
	for _, route := range routes {
		keys = append(keys, strings.ToUpper(route.Method)+" "+route.Path)
	}
	return keys
}

func TestStartupRouteRegistryReconcileDetectsOpenAPIDriftAndCountsMismatch(t *testing.T) {
	before := RegistryMismatchTotal()
	routes := []RuntimeRoute{
		{Method: http.MethodGet, Path: "/v1/_meta/routes", NamespacePathPrefix: "/v1/_meta", APIMajor: 1, SchemaVersion: "1.0.0", Status: RouteStatusActive, AuthClass: "none"},
	}

	report, err := ReconcileStartupRouteRegistry(context.Background(), nil, routes, ReconcileOptions{
		Environment:      "local",
		OpenAPIRouteKeys: []string{"GET /v1/_meta/api-namespaces"},
	})
	if err != nil {
		t.Fatalf("local reconcile with OpenAPI drift returned error: %v", err)
	}
	if !report.WarningMode {
		t.Fatalf("report = %#v, want warning mode", report)
	}
	seen := map[string]bool{}
	for _, mismatch := range report.Mismatches {
		seen[mismatch.MismatchType] = true
	}
	for _, mismatchType := range []string{"openapi_route_missing_runtime_record", "runtime_route_missing_openapi", "registry_db_unavailable"} {
		if !seen[mismatchType] {
			t.Fatalf("report mismatches = %#v, missing %s", report.Mismatches, mismatchType)
		}
	}
	if RegistryMismatchTotal() < before+3 {
		t.Fatalf("RegistryMismatchTotal = %d, want at least %d", RegistryMismatchTotal(), before+3)
	}
	metrics := PrometheusMetricText()
	if !strings.Contains(metrics, `api_version_registry_mismatch_total{environment="local",mismatch_type="registry_db_unavailable"`) {
		t.Fatalf("PrometheusMetricText missing labelled registry mismatch metric: %s", metrics)
	}
}
