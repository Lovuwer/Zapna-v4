package apiversioning

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const v2029NamespaceMigration = "202607100030_v2_029_api_namespaces.sql"

func TestV2029NamespaceMigrationContract(t *testing.T) {
	if !slices.Contains(CanonicalNamespacePrefixes(), "/v1/uploads") {
		t.Fatalf("V2-029 upload namespace is absent from the runtime canonical registry")
	}

	content, err := os.ReadFile(filepath.Join("..", "..", "migrations", v2029NamespaceMigration))
	if err != nil {
		t.Fatalf("read V2-029 namespace migration: %v", err)
	}
	sql := string(content)
	for _, required := range []string{
		"'support', 'uploads', 'internal'",
		"'/v1/uploads'",
		"'V2-029'",
		"'uploads'",
		"'platform_operator_with_case'",
		"'/v1/internal'",
		"'V2-004/V2-050'",
		"'internal'",
		"ON CONFLICT (path_prefix) DO UPDATE",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("V2-029 namespace migration missing %q", required)
		}
	}
	if strings.Contains(sql, "generated_service_client") {
		t.Fatal("V2-029 must not invent a generated internal-service client identity")
	}
}

func TestV2029NamespaceRuntimeSurfaceParity(t *testing.T) {
	routes := []RuntimeRoute{
		{
			Method:              http.MethodPost,
			Path:                "/v1/uploads/stock-sheets",
			NamespacePathPrefix: "/v1/uploads",
			APIMajor:            1,
			SchemaVersion:       "1.0.0",
			Status:              RouteStatusActive,
			AuthClass:           "bearer",
		},
		{
			Method:              http.MethodGet,
			Path:                "/v1/internal/uploads/{upload_id}/ready-for-parse",
			NamespacePathPrefix: "/v1/internal",
			APIMajor:            1,
			SchemaVersion:       "1.0.0",
			Status:              RouteStatusActive,
			AuthClass:           "internal_network",
			Internal:            true,
			Hidden:              true,
		},
	}

	inventory, err := BuildRouteInventory(routes, RuntimeInventoryOptions{IncludeInternal: true})
	if err != nil {
		t.Fatalf("BuildRouteInventory returned error: %v", err)
	}
	wantSurfaces := map[string]string{
		"/v1/uploads":  "uploads",
		"/v1/internal": "internal",
	}
	if len(inventory.Namespaces) != len(wantSurfaces) {
		t.Fatalf("namespaces = %#v, want %d canonical V2-029 namespaces", inventory.Namespaces, len(wantSurfaces))
	}
	for _, namespace := range inventory.Namespaces {
		if want := wantSurfaces[namespace.PathPrefix]; namespace.Surface != want {
			t.Fatalf("namespace %q surface = %q, want %q", namespace.PathPrefix, namespace.Surface, want)
		}
	}
	for _, route := range inventory.Routes {
		if _, ok := wantSurfaces[route.NamespacePathPrefix]; !ok {
			t.Fatalf("route metadata has unexpected namespace: %#v", route)
		}
	}
}

func TestV2029NamespaceReconciliation(t *testing.T) {
	ctx, _, pool := registryStoreForTest(t)
	migrationPath := filepath.Join("..", "..", "migrations", v2029NamespaceMigration)
	migrationSQL, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read V2-029 namespace migration: %v", err)
	}

	expected := []struct {
		path    string
		owner   string
		team    string
		surface string
		callers []string
	}{
		{
			path:    "/v1/uploads",
			owner:   "V2-029",
			team:    "Upload Operations",
			surface: "uploads",
			callers: []string{"tenant_owner", "tenant_operator", "generated_ui_client", "platform_operator_with_case"},
		},
		{
			path:    "/v1/internal",
			owner:   "V2-004/V2-050",
			team:    "API Platform",
			surface: "internal",
			callers: []string{"internal_service"},
		},
	}

	for _, row := range expected {
		if _, err := pool.Exec(ctx, `
			UPDATE api_namespace_registry
			SET owner_spec_id = 'drift', owner_team = 'drift', surface = 'support',
			    allowed_callers = ARRAY['drift']::text[], status = 'blocked'
			WHERE path_prefix = $1
		`, row.path); err != nil {
			t.Fatalf("drift namespace %s: %v", row.path, err)
		}
	}
	if _, err := pool.Exec(ctx, string(migrationSQL)); err != nil {
		t.Fatalf("reapply V2-029 namespace migration: %v", err)
	}

	for _, want := range expected {
		var owner, team, surface, status string
		var callers []string
		err := pool.QueryRow(ctx, `
			SELECT owner_spec_id, owner_team, surface, allowed_callers, status
			FROM api_namespace_registry
			WHERE path_prefix = $1
		`, want.path).Scan(&owner, &team, &surface, &callers, &status)
		if err != nil {
			t.Fatalf("load namespace %s: %v", want.path, err)
		}
		if owner != want.owner || team != want.team || surface != want.surface || status != "active" {
			t.Fatalf(
				"namespace %s metadata = owner:%q team:%q surface:%q status:%q",
				want.path,
				owner,
				team,
				surface,
				status,
			)
		}
		if strings.Join(callers, ",") != strings.Join(want.callers, ",") {
			t.Fatalf("namespace %s callers = %#v, want %#v", want.path, callers, want.callers)
		}
	}
}
