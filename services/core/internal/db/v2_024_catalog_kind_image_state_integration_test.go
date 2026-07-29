//go:build integration

package db

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	v2024CompatibilityTenantID  = "a0000000-0000-4000-8000-000000000024"
	v2024CompatibilityStoreID   = "b0000000-0000-4000-8000-000000000024"
	v2024CompatibilityOutletID  = "c0000000-0000-4000-8000-000000000024"
	v2024CompatibilityCategory  = "d0000000-0000-4000-8000-000000000024"
	v2024CompatibilityProduct   = "e0000000-0000-4000-8000-000000000024"
	v2024CompatibilityListing   = "f0000000-0000-4000-8000-000000000024"
	v2024CompatibilityImage     = "10000000-0000-4000-8000-000000000024"
	v2024CompatibilityImportRun = "20000000-0000-4000-8000-000000000024"
	v2024CompatibilityLedger    = "40000000-0000-4000-8000-000000000024"
)

func TestV2024CatalogKindImageStateCompatibility(t *testing.T) {
	ctx := context.Background()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("legacy rows backfill conservatively", func(t *testing.T) {
		preCompatibilityDir := v2024PreCompatibilityMigrationDir(t, migrationDir)
		pool, cleanup, err := integrationdb.OpenMigratedHead(
			ctx,
			preCompatibilityDir,
			"v2024-catalog-compatibility-upgrade",
		)
		if err != nil {
			t.Fatalf("open pre-compatibility database: %v", err)
		}
		t.Cleanup(func() {
			if err := cleanup(context.Background()); err != nil {
				t.Errorf("clean pre-compatibility database: %v", err)
			}
		})
		v2024SeedLegacyCatalog(t, ctx, pool)
		v2024SeedPredecessorRepairLedger(t, ctx, pool)

		admin := v2024FixtureAdmin(t, ctx, pool)
		t.Cleanup(func() { _ = admin.Close() })
		repairLedgerBefore := v2024ReadPredecessorRepairLedger(t, ctx, admin)
		upSQL, _ := v2024CompatibilityMigrationSections(t, migrationDir)
		if _, err := admin.ExecContext(ctx, upSQL); err != nil {
			t.Fatalf("apply compatibility Up: %v", err)
		}

		var catalogKind, imageState string
		var imageUploadID sql.NullString
		var orderable bool
		var version int64
		if err := admin.QueryRowContext(ctx, `
			SELECT p.catalog_kind, p.image_upload_id::text,
			       l.primary_image_state, l.is_orderable, l.version
			FROM public.product p
			JOIN public.listing l
			  ON l.tenant_id=p.tenant_id
			 AND l.store_id=p.store_id
			 AND l.outlet_id=p.outlet_id
			 AND l.product_id=p.product_id
			WHERE p.tenant_id=$1::uuid
			  AND p.store_id=$2::uuid
			  AND p.outlet_id=$3::uuid
			  AND p.product_id=$4::uuid
			  AND l.listing_id=$5::uuid
		`, v2024CompatibilityTenantID, v2024CompatibilityStoreID,
			v2024CompatibilityOutletID, v2024CompatibilityProduct,
			v2024CompatibilityListing,
		).Scan(&catalogKind, &imageUploadID, &imageState, &orderable, &version); err != nil {
			t.Fatal(err)
		}
		if catalogKind != "packaged" || imageState != "pending" || orderable || version != 8 {
			t.Fatalf(
				"backfill kind/state/orderable/version = %s/%s/%v/%d",
				catalogKind, imageState, orderable, version,
			)
		}
		if !imageUploadID.Valid || imageUploadID.String != v2024CompatibilityImage {
			t.Fatalf("backfill changed image reference: %#v", imageUploadID)
		}

		v2024AssertCompatibilityCatalog(t, ctx, admin)
		repairLedgerAfter := v2024ReadPredecessorRepairLedger(t, ctx, admin)
		if repairLedgerAfter != repairLedgerBefore {
			t.Fatalf(
				"historical repair ledger changed during compatibility upgrade:\nbefore=%s\nafter=%s",
				repairLedgerBefore,
				repairLedgerAfter,
			)
		}
		var classification string
		var approvedRowCount, fanoutCount int
		if err := admin.QueryRowContext(ctx, `
			SELECT classification, approved_row_count, listing_fanout_updated_count
			FROM public.catalog_publish_ledger
			WHERE tenant_id=$1::uuid
			  AND store_id=$2::uuid
			  AND outlet_id=$3::uuid
			  AND publish_ledger_id=$4::uuid
		`, v2024CompatibilityTenantID, v2024CompatibilityStoreID,
			v2024CompatibilityOutletID, v2024CompatibilityLedger,
		).Scan(&classification, &approvedRowCount, &fanoutCount); err != nil {
			t.Fatalf("read upgraded repair ledger compatibility facts: %v", err)
		}
		if classification != "repair_required" || approvedRowCount != 3 || fanoutCount != 0 {
			t.Fatalf(
				"upgraded repair ledger classification/approved/fanout = %s/%d/%d",
				classification,
				approvedRowCount,
				fanoutCount,
			)
		}
		v2024AssertCompatibilityConstraints(t, ctx, pool)
		v2024AssertCompatibilityRLS(t, ctx, pool)

		_, downSQL := v2024CompatibilityMigrationSections(t, migrationDir)
		_, err = admin.ExecContext(ctx, downSQL)
		var postgresErr *pgconn.PgError
		if !errors.As(err, &postgresErr) ||
			postgresErr.Message != "v2_024_catalog_compatibility_expand_only" {
			t.Fatalf("expand-only Down error = %v", err)
		}
		v2024AssertCompatibilityCatalog(t, ctx, admin)
	})

	t.Run("repository head applies the additive migration", func(t *testing.T) {
		pool, cleanup, err := integrationdb.OpenMigratedHead(
			ctx,
			migrationDir,
			"v2024-catalog-compatibility-head",
		)
		if err != nil {
			t.Fatalf("open repository-head database: %v", err)
		}
		t.Cleanup(func() {
			if err := cleanup(context.Background()); err != nil {
				t.Errorf("clean repository-head database: %v", err)
			}
		})
		admin := v2024FixtureAdmin(t, ctx, pool)
		t.Cleanup(func() { _ = admin.Close() })
		v2024AssertCompatibilityCatalog(t, ctx, admin)

		var applied bool
		if err := admin.QueryRowContext(ctx, `
			SELECT is_applied
			FROM public.goose_db_version
			WHERE version_id=202607290024
			ORDER BY id DESC
			LIMIT 1
		`).Scan(&applied); err != nil {
			t.Fatalf("read compatibility Goose ledger: %v", err)
		}
		if !applied {
			t.Fatal("compatibility migration is not applied at repository head")
		}
	})
}

func v2024SeedPredecessorRepairLedger(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	err := WithTenant(ctx, pool, TenantContext{
		TenantID:  v2024CompatibilityTenantID,
		RequestID: "v2-024-predecessor-repair-ledger",
		ActorID:   "operator:v2-024-compatibility",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_ledger (
			  tenant_id,store_id,outlet_id,publish_ledger_id,source_import_run_id,
			  actor_id,approved_by_actor_id,approved_at,classification,
			  before_hash,after_hash,
			  category_row_count,product_row_count,listing_row_count,stock_row_count,
			  category_created_count,category_updated_count,
			  product_created_count,product_updated_count,
			  listing_created_count,listing_updated_count,
			  stock_created_count,stock_updated_count,
			  idempotency_key_hash,created_at
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
			  'operator:predecessor','manager:predecessor',
			  '2026-07-01T00:00:00Z'::timestamptz,'repair_required',
			  'sha256:' || repeat('a',64),'sha256:' || repeat('b',64),
			  2,2,3,1,
			  1,0,
			  0,1,
			  1,0,
			  0,1,
			  'sha256:' || repeat('c',64),
			  '2026-07-01T00:01:00Z'::timestamptz
			)
		`, v2024CompatibilityTenantID, v2024CompatibilityStoreID,
			v2024CompatibilityOutletID, v2024CompatibilityLedger,
			v2024CompatibilityImportRun,
		)
		return err
	})
	if err != nil {
		t.Fatalf("seed predecessor repair ledger: %v", err)
	}
}

func v2024ReadPredecessorRepairLedger(
	t *testing.T,
	ctx context.Context,
	admin *sql.DB,
) string {
	t.Helper()
	var canonical string
	if err := admin.QueryRowContext(ctx, `
		SELECT (
		  to_jsonb(ledger)
		  - 'approved_row_count'
		  - 'listing_fanout_updated_count'
		)::text
		FROM public.catalog_publish_ledger AS ledger
		WHERE tenant_id=$1::uuid
		  AND store_id=$2::uuid
		  AND outlet_id=$3::uuid
		  AND publish_ledger_id=$4::uuid
	`, v2024CompatibilityTenantID, v2024CompatibilityStoreID,
		v2024CompatibilityOutletID, v2024CompatibilityLedger,
	).Scan(&canonical); err != nil {
		t.Fatalf("read predecessor repair ledger: %v", err)
	}
	return canonical
}

func v2024SeedLegacyCatalog(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	err := WithTenant(ctx, pool, TenantContext{
		TenantID:  v2024CompatibilityTenantID,
		RequestID: "v2-024-compatibility-upgrade",
		ActorID:   "operator:v2-024-compatibility",
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id,store_id,name,status)
			VALUES ($1::uuid,$2::uuid,'Compatibility Store','active')
		`, v2024CompatibilityTenantID, v2024CompatibilityStoreID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id,store_id,outlet_id,name,status)
			VALUES ($1::uuid,$2::uuid,$3::uuid,'Compatibility Outlet','active')
		`, v2024CompatibilityTenantID, v2024CompatibilityStoreID,
			v2024CompatibilityOutletID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO category (
			  tenant_id,store_id,outlet_id,category_id,display_name,sort_order,status
			) VALUES ($1::uuid,$2::uuid,$3::uuid,$4::uuid,'Compatibility',1,'active')
		`, v2024CompatibilityTenantID, v2024CompatibilityStoreID,
			v2024CompatibilityOutletID, v2024CompatibilityCategory); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO product (
			  tenant_id,store_id,outlet_id,product_id,display_name,pack_size,
			  unit_of_measure,image_upload_id,status
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'Legacy Product','1 pack',
			  'pack',$5::uuid,'published'
			)
		`, v2024CompatibilityTenantID, v2024CompatibilityStoreID,
			v2024CompatibilityOutletID, v2024CompatibilityProduct,
			v2024CompatibilityImage); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO listing (
			  tenant_id,store_id,outlet_id,listing_id,product_id,category_id,
			  mrp_paise,selling_price_paise,is_orderable,status,
			  source_import_run_id,version
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::uuid,
			  12000,10000,true,'published',$7::uuid,7
			)
		`, v2024CompatibilityTenantID, v2024CompatibilityStoreID,
			v2024CompatibilityOutletID, v2024CompatibilityListing,
			v2024CompatibilityProduct, v2024CompatibilityCategory,
			v2024CompatibilityImportRun,
		)
		return err
	})
	if err != nil {
		t.Fatalf("seed legacy catalog: %v", err)
	}
}

func v2024AssertCompatibilityCatalog(t *testing.T, ctx context.Context, admin *sql.DB) {
	t.Helper()
	for _, column := range []struct {
		table, name string
	}{
		{"product", "catalog_kind"},
		{"listing", "primary_image_state"},
		{"catalog_publish_ledger", "approved_row_count"},
		{"catalog_publish_ledger", "listing_fanout_updated_count"},
	} {
		var nullable, defaultValue string
		if err := admin.QueryRowContext(ctx, `
			SELECT is_nullable, coalesce(column_default,'')
			FROM information_schema.columns
			WHERE table_schema='public' AND table_name=$1 AND column_name=$2
		`, column.table, column.name).Scan(&nullable, &defaultValue); err != nil {
			t.Fatalf("read %s.%s catalog: %v", column.table, column.name, err)
		}
		if nullable != "NO" || defaultValue != "" {
			t.Fatalf("%s.%s nullable/default = %s/%q", column.table, column.name, nullable, defaultValue)
		}
	}

	var missingConstraints int
	if err := admin.QueryRowContext(ctx, `
		SELECT count(*)
		FROM unnest(ARRAY[
		  'product_catalog_kind_check',
		  'listing_primary_image_state_check',
		  'listing_orderable_requires_ready_image_check',
		  'catalog_publish_ledger_compatibility_counts_non_negative_check'
		]) expected(name)
		WHERE NOT EXISTS (
		  SELECT 1
		  FROM pg_catalog.pg_constraint constraint_record
		  WHERE constraint_record.conname=expected.name
		    AND constraint_record.convalidated
		)
	`).Scan(&missingConstraints); err != nil {
		t.Fatal(err)
	}
	if missingConstraints != 0 {
		t.Fatalf("missing or unvalidated compatibility constraints = %d", missingConstraints)
	}
	var retroactiveRepairConstraints int
	if err := admin.QueryRowContext(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_constraint
		WHERE conname='catalog_publish_ledger_repair_mutation_counts_match_check'
	`).Scan(&retroactiveRepairConstraints); err != nil {
		t.Fatal(err)
	}
	if retroactiveRepairConstraints != 0 {
		t.Fatalf(
			"retroactive repair ledger mutation-count constraints = %d",
			retroactiveRepairConstraints,
		)
	}

	var unforcedTables int
	if err := admin.QueryRowContext(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_class relation
		JOIN pg_catalog.pg_namespace namespace ON namespace.oid=relation.relnamespace
		WHERE namespace.nspname='public'
		  AND relation.relname IN ('product','listing','catalog_publish_ledger')
		  AND (NOT relation.relrowsecurity OR NOT relation.relforcerowsecurity)
	`).Scan(&unforcedTables); err != nil {
		t.Fatal(err)
	}
	if unforcedTables != 0 {
		t.Fatalf("compatibility migration weakened forced RLS on %d tables", unforcedTables)
	}
}

func v2024AssertCompatibilityConstraints(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	for _, test := range []struct {
		name string
		sql  string
	}{
		{
			"unknown catalog kind",
			`UPDATE product SET catalog_kind='unknown'
			 WHERE tenant_id=$1::uuid AND store_id=$2::uuid
			   AND outlet_id=$3::uuid AND product_id=$4::uuid`,
		},
		{
			"pending orderable listing",
			`UPDATE listing SET primary_image_state='pending', is_orderable=true
			 WHERE tenant_id=$1::uuid AND store_id=$2::uuid
			   AND outlet_id=$3::uuid AND product_id=$4::uuid`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := WithTenant(ctx, pool, TenantContext{
				TenantID:  v2024CompatibilityTenantID,
				RequestID: "v2-024-compatibility-constraint",
				ActorID:   "operator:v2-024-compatibility",
			}, func(ctx context.Context, tx Tx) error {
				_, err := tx.Exec(ctx, test.sql,
					v2024CompatibilityTenantID,
					v2024CompatibilityStoreID,
					v2024CompatibilityOutletID,
					v2024CompatibilityProduct,
				)
				return err
			})
			var postgresErr *pgconn.PgError
			if !errors.As(err, &postgresErr) || postgresErr.Code != "23514" {
				t.Fatalf("%s error = %v, want check violation", test.name, err)
			}
		})
	}
}

func v2024AssertCompatibilityRLS(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var count int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM product WHERE product_id=$1::uuid
	`, v2024CompatibilityProduct).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("no-context product count = %d, want 0", count)
	}

	err := WithTenant(ctx, pool, TenantContext{
		TenantID:  "30000000-0000-4000-8000-000000000024",
		RequestID: "v2-024-compatibility-cross-tenant",
		ActorID:   "operator:v2-024-compatibility",
	}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*) FROM product WHERE product_id=$1::uuid
		`, v2024CompatibilityProduct).Scan(&count)
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("cross-tenant product count = %d, want 0", count)
	}
}

func v2024FixtureAdmin(t *testing.T, ctx context.Context, pool *pgxpool.Pool) *sql.DB {
	t.Helper()
	var databaseName string
	if err := pool.QueryRow(ctx, `SELECT current_database()`).Scan(&databaseName); err != nil {
		t.Fatal(err)
	}
	config, err := pgx.ParseConfig(strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")))
	if err != nil {
		t.Fatal(err)
	}
	config.Database = databaseName
	return stdlib.OpenDB(*config)
}

func v2024PreCompatibilityMigrationDir(t *testing.T, migrationDir string) string {
	t.Helper()
	entries, err := os.ReadDir(migrationDir)
	if err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	found := false
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		if entry.Name() == v2024CatalogCompatibilityMigration {
			found = true
			continue
		}
		source, err := os.ReadFile(filepath.Join(migrationDir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, entry.Name()), source, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if !found {
		t.Fatalf("reserved compatibility migration %s is missing", v2024CatalogCompatibilityMigration)
	}
	return target
}

func v2024CompatibilityMigrationSections(t *testing.T, migrationDir string) (string, string) {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(migrationDir, v2024CatalogCompatibilityMigration))
	if err != nil {
		t.Fatal(err)
	}
	sql := string(source)
	const upMarker = "-- +goose Up"
	const downMarker = "-- +goose Down"
	upIndex := strings.Index(sql, upMarker)
	downIndex := strings.Index(sql, downMarker)
	if upIndex != 0 || downIndex <= len(upMarker) || strings.Count(sql, downMarker) != 1 {
		t.Fatal("compatibility migration does not have one ordered Up/Down boundary")
	}
	return sql[len(upMarker):downIndex], sql[downIndex+len(downMarker):]
}
