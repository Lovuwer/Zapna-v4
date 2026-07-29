package db

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestV2029FreshProduceRouteRegistryMigrationIsExpandOnlyAndRejectsConflicts(t *testing.T) {
	ctx := context.Background()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	pool, cleanup, err := integrationdb.OpenMigrated(ctx, "", migrationDir, "v2029-fresh-route")
	if err != nil {
		t.Fatalf("open fresh-route migration fixture: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean fresh-route migration fixture: %v", err)
		}
	})

	var databaseName string
	if err := pool.QueryRow(ctx, `SELECT current_database()`).Scan(&databaseName); err != nil {
		t.Fatal(err)
	}
	adminConfig, err := pgx.ParseConfig(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL"))
	if err != nil {
		t.Fatal(err)
	}
	adminConfig.Database = databaseName
	adminDB := stdlib.OpenDB(*adminConfig)
	t.Cleanup(func() { _ = adminDB.Close() })
	ownerMigrationDir := v2029OwnerMigrationInventory(
		t,
		migrationDir,
		"202607260029_v2_029_fresh_produce_sheet.sql",
		"202607260030_v2_029_fresh_produce_route_registry.sql",
	)
	if err := goose.UpContext(ctx, adminDB, ownerMigrationDir); err != nil {
		t.Fatalf("apply V2-029 fresh-route owner inventory: %v", err)
	}

	var routeCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM api_route_version`).Scan(&routeCount); err != nil {
		t.Fatal(err)
	}
	assertV2029FreshRouteRegistryRow(t, ctx, pool)

	if err := integrationdb.ReapplyOneAtExactHeadForFixture(ctx, adminDB, ownerMigrationDir, func() error {
		assertV2029FreshRouteRegistryRow(t, ctx, pool)
		return nil
	}, 202607260030); err != nil {
		t.Fatalf("down/up fresh route migration: %v", err)
	}
	assertV2029FreshRouteRegistryRow(t, ctx, pool)
	var reappliedRouteCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM api_route_version`).Scan(&reappliedRouteCount); err != nil {
		t.Fatal(err)
	}
	if reappliedRouteCount != routeCount {
		t.Fatalf("route count after down/up = %d, want preserved %d", reappliedRouteCount, routeCount)
	}

	err = integrationdb.ReapplyOneAtExactHeadForFixture(ctx, adminDB, ownerMigrationDir, func() error {
		_, err := adminDB.ExecContext(ctx, `
			UPDATE api_route_version
			SET auth_class = 'service'
			WHERE route_pattern = '/v1/uploads/fresh-produce-sheets'
			  AND method = 'POST'
			  AND api_major = 1
		`)
		return err
	}, 202607260030)
	var postgresErr *pgconn.PgError
	if !errors.As(err, &postgresErr) || postgresErr.Code != "23514" {
		t.Fatalf("conflicting fresh route reapply error = %v, want SQLSTATE 23514", err)
	}
}

func assertV2029FreshRouteRegistryRow(t *testing.T, ctx context.Context, queryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) {
	t.Helper()
	var (
		routeVersionID, namespaceID, schemaVersion, status, authClass string
		idempotencyRequired, forceUpgradeAllowed, killSwitchAllowed   bool
		rowCount                                                      int
	)
	err := queryer.QueryRow(ctx, `
		SELECT min(route_version_id::text), min(namespace_id::text),
		       min(schema_version), min(status), min(auth_class),
		       bool_and(idempotency_required), bool_or(force_upgrade_allowed),
		       bool_or(kill_switch_allowed), count(*)
		FROM api_route_version
		WHERE route_pattern = '/v1/uploads/fresh-produce-sheets'
		  AND method = 'POST'
		  AND api_major = 1
	`).Scan(
		&routeVersionID, &namespaceID, &schemaVersion, &status, &authClass,
		&idempotencyRequired, &forceUpgradeAllowed, &killSwitchAllowed, &rowCount,
	)
	if err != nil {
		t.Fatalf("read fresh route registry row: %v", err)
	}
	if rowCount != 1 ||
		routeVersionID != "00000000-0000-0000-0000-000000029210" ||
		namespaceID != "00000000-0000-0000-0000-000000029101" ||
		schemaVersion != "1.0.0" ||
		status != "active" ||
		authClass != "bearer" ||
		!idempotencyRequired ||
		forceUpgradeAllowed ||
		killSwitchAllowed {
		t.Fatalf(
			"fresh route registry row = count:%d id:%s namespace:%s schema:%s status:%s auth:%s idem:%t force:%t kill:%t",
			rowCount, routeVersionID, namespaceID, schemaVersion, status, authClass,
			idempotencyRequired, forceUpgradeAllowed, killSwitchAllowed,
		)
	}
}
