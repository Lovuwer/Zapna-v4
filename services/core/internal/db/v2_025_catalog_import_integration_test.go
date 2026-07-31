//go:build integration

package db

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	v2025Tenant   = "25000000-0000-4000-8000-000000000001"
	v2025Store    = "25000000-0000-4000-8000-000000000002"
	v2025Outlet   = "25000000-0000-4000-8000-000000000003"
	v2025Parse    = "25000000-0000-4000-8000-000000000004"
	v2025Import   = "25000000-0000-4000-8000-000000000005"
	v2025Apply    = "25000000-0000-4000-8000-000000000006"
	v2025Receipt  = "25000000-0000-4000-8000-000000000007"
	v2025Evidence = "25000000-0000-4000-8000-000000000008"
	v2025Upload   = "25000000-0000-4000-8000-000000000009"
	v2025Actor    = "25000000-0000-4000-8000-000000000010"
)

func TestV2025CatalogImportMigration(t *testing.T) {
	pool := v2025Fixture(t, "migration")
	var applied bool
	if err := pool.QueryRow(context.Background(), `
		SELECT is_applied FROM goose_db_version
		WHERE version_id=202607300025 ORDER BY id DESC LIMIT 1
	`).Scan(&applied); err != nil || !applied {
		t.Fatalf("V2-025 migration ledger applied=%v err=%v", applied, err)
	}
}

func TestV2025CatalogImportSchema(t *testing.T) {
	pool := v2025Fixture(t, "schema")
	var missing int
	if err := pool.QueryRow(context.Background(), `
		SELECT count(*)
		FROM unnest(ARRAY[
		  'catalog_import_run','catalog_import_row_decision',
		  'catalog_apply_ledger','catalog_apply_recovery_evidence'
		]) expected(name)
		WHERE NOT EXISTS (
		  SELECT 1 FROM pg_class relation
		  JOIN pg_namespace namespace ON namespace.oid=relation.relnamespace
		  WHERE namespace.nspname='public' AND relation.relname=expected.name
		    AND relation.relrowsecurity AND relation.relforcerowsecurity
		)
	`).Scan(&missing); err != nil {
		t.Fatal(err)
	}
	if missing != 0 {
		t.Fatalf("missing or unforced V2-025 tables=%d", missing)
	}
}

func TestV2025CatalogImportRLS(t *testing.T) {
	ctx := context.Background()
	pool := v2025Fixture(t, "rls")
	v2025SeedRun(t, ctx, pool)

	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM catalog_import_run`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("missing-context run count=%d, want 0", count)
	}
	err := WithTenant(ctx, pool, TenantContext{
		TenantID:  "25000000-0000-4000-8000-000000000099",
		RequestID: "v2-025-cross-tenant",
		ActorID:   "operator:v2-025",
	}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM catalog_import_run`).Scan(&count)
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("cross-tenant run count=%d, want 0", count)
	}
}

func TestV2025CatalogApplyLedger(t *testing.T) {
	ctx := context.Background()
	pool := v2025Fixture(t, "ledger")
	v2025SeedRun(t, ctx, pool)
	v2025SeedApply(t, ctx, pool)

	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-apply", ActorID: "service:apply",
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_ledger (
			  tenant_id,store_id,outlet_id,publish_ledger_id,source_import_run_id,
			  actor_id,approved_by_actor_id,approved_at,classification,
			  before_hash,after_hash,category_row_count,product_row_count,
			  listing_row_count,stock_row_count,category_created_count,
			  category_updated_count,product_created_count,product_updated_count,
			  listing_created_count,listing_updated_count,stock_created_count,
			  stock_updated_count,idempotency_key_hash,approved_row_count,
			  listing_fanout_updated_count,apply_ledger_id
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
			  'service:apply','owner:approve',statement_timestamp(),'applied',
			  $6,$7,0,1,1,1,0,0,1,0,0,1,0,1,$8,1,0,$9::uuid
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Receipt, v2025Import,
			v2025Hash("b"), v2025Hash("c"), v2025Hash("d"), v2025Apply); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE catalog_apply_ledger
			SET apply_state='applied',version=version+1,
			    created_product_count=1,updated_listing_count=1,
			    updated_stock_count=1,stock_rebase_exception_count=0,
			    before_hash=$5,after_hash=$6,applied_at=statement_timestamp()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND apply_ledger_id=$4::uuid AND version=1
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Apply,
			v2025Hash("b"), v2025Hash("c"))
		return err
	})
	if err != nil {
		t.Fatalf("same-transaction receipt and applied transition: %v", err)
	}
}

func TestV2025CatalogImportRollback(t *testing.T) {
	ctx := context.Background()
	pool := v2025Fixture(t, "rollback")
	v2025SeedRun(t, ctx, pool)
	v2025SeedApply(t, ctx, pool)
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-recovery", ActorID: "operator:repair",
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_apply_recovery_evidence (
			  tenant_id,store_id,outlet_id,recovery_evidence_id,apply_ledger_id,
			  import_run_id,prior_ledger_version,prior_import_run_version,
			  prior_apply_state,classification,protected_action_audit_ref,
			  protected_action_audit_digest,asserted_by_actor_id,
			  attempt_fence_digest,target_apply_state
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::uuid,1,1,
			  'pending','confirmed_rollback','audit:v2-025',$7,
			  'operator:repair',$8,'failed'
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Evidence, v2025Apply,
			v2025Import, v2025Hash("e"), v2025Hash("f")); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE catalog_apply_ledger
			SET apply_state='failed',version=version+1,
			    transition_recovery_evidence_id=$5::uuid
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND apply_ledger_id=$4::uuid
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Apply, v2025Evidence)
		return err
	})
	if err != nil {
		t.Fatalf("evidence-bound rollback classification: %v", err)
	}
	err = WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-evidence-immutable", ActorID: "operator:repair",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			DELETE FROM catalog_apply_recovery_evidence
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND recovery_evidence_id=$4::uuid
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Evidence)
		return err
	})
	var postgresErr *pgconn.PgError
	if !errors.As(err, &postgresErr) ||
		(postgresErr.Code != "42501" && postgresErr.Message != "catalog_apply_recovery_evidence_immutable") {
		t.Fatalf("immutable evidence error=%v", err)
	}
}

func v2025Fixture(t *testing.T, suffix string) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDir, "v2025-"+suffix)
	if err != nil {
		t.Fatalf("open V2-025 fixture: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean V2-025 fixture: %v", err)
		}
	})
	return pool
}

func v2025SeedRun(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (
		  actor_id,kratos_identity_id_hash,actor_type,status
		) VALUES ($1::uuid,decode(repeat('9',64),'hex'),'tenant_member','active')
	`, v2025Actor); err != nil {
		t.Fatalf("seed V2-025 actor: %v", err)
	}
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-seed", ActorID: "operator:v2-025",
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id,store_id,name,status)
			VALUES ($1::uuid,$2::uuid,'V2-025 Store','active')
		`, v2025Tenant, v2025Store); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id,store_id,outlet_id,name,status)
			VALUES ($1::uuid,$2::uuid,$3::uuid,'V2-025 Outlet','active')
		`, v2025Tenant, v2025Store, v2025Outlet); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id,store_id,outlet_id,upload_id,kind,state,
			  original_filename,declared_content_type,detected_content_type,
			  final_size_bytes,content_sha256,storage_reference_envelope,
			  uploaded_by_actor_id,finalized_at
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'stock_sheet','finalize_pending',
			  'stock.csv','text/csv','text/csv',128,decode(repeat('a',64),'hex'),
			  decode('01','hex'),$5::uuid,statement_timestamp()
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Upload, v2025Actor); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_import_parse_run (
			  tenant_id,store_id,outlet_id,parse_run_id,upload_id,upload_sha256,
			  parser_version,state,source_format,started_by_actor_id,version,
			  import_kind
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,
			  'v2-025-test','created','csv','operator:v2-025',1,'stock_sheet'
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Parse, v2025Upload,
			v2025Hash("a")); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_import_run (
			  tenant_id,store_id,outlet_id,import_run_id,parse_run_id,
			  parse_run_version,stock_mutation_mode,state,version,created_by_actor_id
			) VALUES ($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,1,'apply_stock','created',1,'operator:v2-025')
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Import, v2025Parse)
		return err
	})
	if err != nil {
		t.Fatalf("seed V2-025 run: %v", err)
	}
}

func v2025SeedApply(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-seed-apply", ActorID: "service:apply",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_apply_ledger (
			  tenant_id,store_id,outlet_id,apply_ledger_id,import_run_id,
			  import_run_version,apply_state,approved_preview_hash,
			  approved_decision_set_hash,approved_provenance_hash,
			  approved_row_count,source_observed_at_provenance,
			  source_observation_digest,applied_by_actor_id,
			  approved_by_actor_id,attempt_fence_digest,version
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,1,'pending',
			  $6,$7,$8,1,'{}'::jsonb,$9,'service:apply','owner:approve',$10,1
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Apply, v2025Import,
			v2025Hash("1"), v2025Hash("2"), v2025Hash("3"),
			v2025Hash("4"), v2025Hash("f"))
		return err
	})
	if err != nil {
		t.Fatalf("seed V2-025 apply: %v", err)
	}
}

func v2025Hash(character string) string {
	return "sha256:" + repeatV2025(character, 64)
}

func repeatV2025(value string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += value
	}
	return result
}
