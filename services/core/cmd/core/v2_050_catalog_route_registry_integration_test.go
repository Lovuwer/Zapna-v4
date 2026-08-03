//go:build integration

package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestV2050RuntimeRouteRegistryReconcileUsesCompiledCatalogRoutes(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	migrationDir, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatalf("resolve migration directory: %v", err)
	}
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDir, "v2050-catalog-routes")
	if err != nil {
		t.Fatalf("allocate migrated-head route registry: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean V2-050 catalog route-registry database: %v", err)
		}
	})

	const migrationVersion int64 = 202608030050
	var migrationApplied bool
	if err := pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM goose_db_version
			WHERE version_id = $1
			  AND is_applied
		)
	`, migrationVersion).Scan(&migrationApplied); err != nil {
		t.Fatalf("read V2-050 catalog route-registry migration ledger: %v", err)
	}
	if !migrationApplied {
		t.Fatalf("migration %d is not recorded as applied", migrationVersion)
	}

	info := buildinfo.Default()
	openAPIRouteKeys, err := api.OpenAPIRouteKeys(info)
	if err != nil {
		t.Fatalf("collect compiled OpenAPI route keys: %v", err)
	}
	report, err := apiversioning.ReconcileStartupRouteRegistry(
		ctx,
		apiversioning.NewRegistryStore(pool),
		runtimeRoutesForReconcile(info),
		apiversioning.ReconcileOptions{Environment: "ci", OpenAPIRouteKeys: openAPIRouteKeys},
	)
	if err != nil {
		t.Fatalf("reconcile migrated registry with compiled runtime: %v; report=%#v", err, report)
	}
	if report.WarningMode || report.FailClosed || len(report.Mismatches) != 0 {
		t.Fatalf("successful route reconciliation report = %#v", report)
	}

	type expectedRoute struct {
		id, namespace, method, path, schema, status, auth string
		idempotency, forceUpgrade, killSwitch             bool
	}
	expected := map[string]expectedRoute{
		"GET /v1/catalog/categories": {
			id: "00000000-0000-0000-0000-000000050322", namespace: "00000000-0000-0000-0000-000000050113",
			method: "GET", path: "/v1/catalog/categories", schema: "1.0.0", status: "active", auth: "bearer",
		},
		"GET /v1/catalog/listings": {
			id: "00000000-0000-0000-0000-000000050323", namespace: "00000000-0000-0000-0000-000000050113",
			method: "GET", path: "/v1/catalog/listings", schema: "1.0.0", status: "active", auth: "bearer",
		},
		"GET /v1/catalog/listings/{listing_id}": {
			id: "00000000-0000-0000-0000-000000050324", namespace: "00000000-0000-0000-0000-000000050113",
			method: "GET", path: "/v1/catalog/listings/{listing_id}", schema: "1.0.0", status: "active", auth: "bearer",
		},
		"POST /v1/operator/catalog/listings/{listing_id}/visibility": {
			id: "00000000-0000-0000-0000-000000050325", namespace: "00000000-0000-0000-0000-000000050102",
			method: "POST", path: "/v1/operator/catalog/listings/{listing_id}/visibility", schema: "1.0.0", status: "active", auth: "bearer",
			idempotency: true,
		},
	}
	rows, err := pool.Query(ctx, `
		SELECT route_version_id::text, namespace_id::text, method, route_pattern,
		       schema_version, status, auth_class, idempotency_required,
		       force_upgrade_allowed, kill_switch_allowed
		FROM api_route_version
		WHERE route_version_id::text IN (
			'00000000-0000-0000-0000-000000050322',
			'00000000-0000-0000-0000-000000050323',
			'00000000-0000-0000-0000-000000050324',
			'00000000-0000-0000-0000-000000050325'
		)
		ORDER BY route_version_id
	`)
	if err != nil {
		t.Fatalf("query V2-050 catalog route rows: %v", err)
	}
	defer rows.Close()

	seen := make(map[string]int, len(expected))
	for rows.Next() {
		var got expectedRoute
		if err := rows.Scan(
			&got.id, &got.namespace, &got.method, &got.path, &got.schema, &got.status, &got.auth,
			&got.idempotency, &got.forceUpgrade, &got.killSwitch,
		); err != nil {
			t.Fatalf("scan V2-050 catalog route row: %v", err)
		}
		key := got.method + " " + got.path
		want, ok := expected[key]
		if !ok {
			t.Fatalf("unexpected V2-050 catalog route row %#v", got)
		}
		seen[key]++
		if seen[key] != 1 {
			t.Fatalf("duplicate V2-050 catalog route row for %s", key)
		}
		if got != want {
			t.Fatalf("V2-050 catalog route row drift for %s: got %#v want %#v", key, got, want)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate V2-050 catalog route rows: %v", err)
	}
	for key := range expected {
		if seen[key] != 1 {
			t.Fatalf("V2-050 catalog route row count for %s = %d, want 1", key, seen[key])
		}
	}
}
