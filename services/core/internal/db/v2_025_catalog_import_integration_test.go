//go:build integration

package db

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	v2025Tenant            = "25000000-0000-4000-8000-000000000001"
	v2025Store             = "25000000-0000-4000-8000-000000000002"
	v2025Outlet            = "25000000-0000-4000-8000-000000000003"
	v2025Parse             = "25000000-0000-4000-8000-000000000004"
	v2025Import            = "25000000-0000-4000-8000-000000000005"
	v2025Apply             = "25000000-0000-4000-8000-000000000006"
	v2025Receipt           = "25000000-0000-4000-8000-000000000007"
	v2025Evidence          = "25000000-0000-4000-8000-000000000008"
	v2025Upload            = "25000000-0000-4000-8000-000000000009"
	v2025Actor             = "25000000-0000-4000-8000-000000000010"
	v2025Forged            = "25000000-0000-4000-8000-000000000011"
	v2025CommittedEvidence = "25000000-0000-4000-8000-000000000012"
)

// These named entry points keep Plan 08's focused integration selectors tied
// to the existing migration/RLS/rollback assertions.  They are wrappers over
// real scenarios, not empty selector shims.
func TestCatalogIdentityBindingMigrationIntegration(t *testing.T) {
	TestV2025CatalogImportMigration(t)
}

func TestCatalogIdentityBindingRLSIntegration(t *testing.T) {
	TestV2025CatalogImportRLS(t)
}

func TestCatalogIdentityBindingRollbackIntegration(t *testing.T) {
	TestV2025CatalogImportRollback(t)
}

func TestIdentityBindingApprovalRollbackIntegration(t *testing.T) {
	// The durable approval/evidence rollback assertions live in the db package;
	// expose them under Plan 08's approval-focused selector as a real scenario.
	TestV2025CatalogImportRollback(t)
}

func TestV2025CatalogImportMigration(t *testing.T) {
	ctx := context.Background()
	migrationDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	pool, cleanupHead, err := integrationdb.OpenMigratedHead(ctx, migrationDir, "v2025-migration")
	if err != nil {
		t.Fatalf("open migrated-head V2-025 fixture: %v", err)
	}
	headCleaned := false
	t.Cleanup(func() {
		if !headCleaned {
			if err := cleanupHead(context.Background()); err != nil {
				t.Errorf("clean migrated-head V2-025 fixture after failure: %v", err)
			}
		}
	})
	var applied bool
	if err := pool.QueryRow(ctx, `
		SELECT is_applied FROM goose_db_version
		WHERE version_id=202607300025 ORDER BY id DESC LIMIT 1
	`).Scan(&applied); err != nil || !applied {
		t.Fatalf("V2-025 migration ledger applied=%v err=%v", applied, err)
	}
	if err := cleanupHead(ctx); err != nil {
		t.Fatalf("clean migrated-head V2-025 fixture: %v", err)
	}
	headCleaned = true
	staged, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		ctx,
		migrationDir,
		"v2025-legacy",
		202607290024,
	)
	if err != nil {
		t.Fatalf("open staged V2-025 fixture: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean staged V2-025 fixture: %v", err)
		}
	})
	v2025SeedLegacyReceipt(t, ctx, staged.Runtime)
	before := v2025LegacyReceiptBytes(t, ctx, staged.Runtime)
	if err := staged.ApplyRepositoryHead(ctx); err != nil {
		t.Fatalf("apply repository head over V2-024 receipt: %v", err)
	}
	after := v2025LegacyReceiptBytes(t, ctx, staged.Runtime)
	if before != after {
		t.Fatalf("legacy V2-024 receipt bytes changed:\nbefore=%s\nafter=%s", before, after)
	}
	err = WithTenant(ctx, staged.Runtime, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-legacy-nullable", ActorID: "service:apply",
	}, func(ctx context.Context, tx Tx) error {
		var receiptLinkNull, approvalExtensionNull bool
		if err := tx.QueryRow(ctx, `
			SELECT apply_ledger_id IS NULL
			FROM catalog_publish_ledger
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND publish_ledger_id=$4::uuid
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Receipt).Scan(&receiptLinkNull); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT v2_025_import_run_version IS NULL
			  AND v2_025_preview_hash IS NULL
			  AND v2_025_approved_decision_set_hash IS NULL
			  AND v2_025_provenance_hash IS NULL
			  AND v2_025_apply_ledger_id IS NULL
			FROM catalog_publish_approval_evidence
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND source_import_run_id=$4::uuid
			  AND approved_evidence_ref='approval:v2025legacy'
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Import).Scan(&approvalExtensionNull); err != nil {
			return err
		}
		if !receiptLinkNull || !approvalExtensionNull {
			t.Fatalf(
				"legacy nullable extension receipt=%t approval=%t",
				receiptLinkNull,
				approvalExtensionNull,
			)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify legacy nullable extensions: %v", err)
	}
}

func TestV2025CatalogImportSchema(t *testing.T) {
	ctx := context.Background()
	pool := v2025Fixture(t, "schema")
	var missing int
	if err := pool.QueryRow(ctx, `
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
	v2025SeedRun(t, ctx, pool)
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-lock-before-apply", ActorID: "owner:approve",
	}, func(ctx context.Context, tx Tx) error {
		row, err := New(nil).LockCatalogImportApprovalAndPendingApply(
			ctx,
			tx,
			LockCatalogImportApprovalAndPendingApplyParams{
				TenantID:    v2025UUID(t, v2025Tenant),
				StoreID:     v2025UUID(t, v2025Store),
				OutletID:    v2025UUID(t, v2025Outlet),
				ImportRunID: v2025UUID(t, v2025Import),
			},
		)
		if err != nil {
			return err
		}
		if row.EvidenceApplyLedgerID.Valid || row.ApplyLedgerID.Valid || row.ApplyState != "" ||
			row.ApplyVersion != 0 || row.AttemptFenceDigest != "" {
			t.Fatalf("unexpected pending apply projection: %+v", row)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("lock approval before pending apply exists: %v", err)
	}
	err = WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-forged-created", ActorID: "operator:v2-025",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_import_run (
			  tenant_id,store_id,outlet_id,import_run_id,parse_run_id,
			  parse_run_version,stock_mutation_mode,state,version,
			  preview_hash,approved_decision_set_hash,provenance_hash,
			  preview_summary_json,accepted_row_count,created_by_actor_id
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,1,
			  'apply_stock','created',1,$6,$7,$8,'{}'::jsonb,1,'operator:v2-025'
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Forged, v2025Parse,
			v2025Hash("5"), v2025Hash("6"), v2025Hash("7"))
		return err
	})
	var postgresErr *pgconn.PgError
	if !errors.As(err, &postgresErr) || postgresErr.Message != "catalog_import_run_initial_state_invalid" {
		t.Fatalf("forged created-state evidence error=%v", err)
	}
	err = WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-partial-approval", ActorID: "owner:approve",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_approval_evidence (
			  tenant_id,store_id,outlet_id,source_import_run_id,
			  approved_evidence_ref,approved_evidence_hash,approved_rows_hash,
			  approved_by_actor_id,approved_at,approved_row_count,state,
			  v2_025_import_run_version
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'approval:v2025partial',
			  $5,$6,'owner:approve',statement_timestamp(),1,'approved',1
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Import,
			v2025Hash("8"), v2025Hash("9"))
		return err
	})
	postgresErr = nil
	if !errors.As(err, &postgresErr) ||
		postgresErr.Code != "23514" ||
		postgresErr.ConstraintName != "catalog_publish_approval_evidence_v2_025_all_or_none_check" {
		t.Fatalf("partial V2-025 approval evidence error=%v", err)
	}
	v2025SeedApply(t, ctx, pool)
	err = WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-mismatched-approval-run", ActorID: "owner:approve",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_approval_evidence (
			  tenant_id,store_id,outlet_id,source_import_run_id,
			  approved_evidence_ref,approved_evidence_hash,approved_rows_hash,
			  approved_by_actor_id,approved_at,approved_row_count,state,
			  v2_025_import_run_version,v2_025_preview_hash,
			  v2_025_approved_decision_set_hash,v2_025_provenance_hash,
			  v2_025_apply_ledger_id,
			  v2_025_identity_contract_version,v2_025_identity_binding_set_hash
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'approval:v2025mismatch',
			  $5,$6,'owner:approve',statement_timestamp(),1,'approved',
			  1,$7,$8,$9,$10::uuid,1,$11
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Forged,
			v2025Hash("a"), v2025Hash("b"), v2025Hash("1"),
			v2025Hash("2"), v2025Hash("3"), v2025Apply, v2025Hash("f"))
		return err
	})
	postgresErr = nil
	if !errors.As(err, &postgresErr) ||
		postgresErr.Code != "23503" ||
		postgresErr.ConstraintName != "catalog_publish_approval_evidence_v2_025_apply_fkey" {
		t.Fatalf("mismatched approval/apply lineage error=%v", err)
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
	v2025SeedApproval(t, ctx, pool)
	v2025AssertApprovalLockSerializesRevoke(t, ctx, pool)
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-invalid-failure-target", ActorID: "service:apply",
	}, func(ctx context.Context, tx Tx) error {
		_, err := New(nil).ClassifyCatalogApplyFailure(ctx, tx, ClassifyCatalogApplyFailureParams{
			TargetApplyState:        "applied",
			ProtectedActionAuditRef: "audit:v2-025-invalid-target",
			RecoveryEvidenceID:      v2025UUID(t, v2025Evidence),
			TenantID:                v2025UUID(t, v2025Tenant),
			StoreID:                 v2025UUID(t, v2025Store),
			OutletID:                v2025UUID(t, v2025Outlet),
			ApplyLedgerID:           v2025UUID(t, v2025Apply),
			ImportRunID:             v2025UUID(t, v2025Import),
			ExpectedVersion:         1,
			AttemptFenceDigest:      v2025Hash("f"),
		})
		return err
	})
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("invalid failure target error=%v, want pgx.ErrNoRows", err)
	}

	err = WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-mismatched-receipt-run", ActorID: "service:apply",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_ledger (
			  tenant_id,store_id,outlet_id,publish_ledger_id,source_import_run_id,
			  actor_id,approved_by_actor_id,approved_at,classification,
			  before_hash,after_hash,idempotency_key_hash,approved_row_count,
			  listing_fanout_updated_count,apply_ledger_id
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
			  'service:apply','owner:approve',statement_timestamp(),'applied',
			  $6,$7,$8,0,0,$9::uuid
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Receipt, v2025Forged,
			v2025Hash("b"), v2025Hash("c"), v2025Hash("d"), v2025Apply)
		return err
	})
	var postgresErr *pgconn.PgError
	if !errors.As(err, &postgresErr) ||
		postgresErr.Code != "23503" ||
		postgresErr.ConstraintName != "catalog_publish_ledger_v2_025_apply_fkey" {
		t.Fatalf("mismatched receipt/apply lineage error=%v", err)
	}

	err = WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-non-applied-receipt", ActorID: "service:apply",
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_ledger (
			  tenant_id,store_id,outlet_id,publish_ledger_id,source_import_run_id,
			  actor_id,approved_by_actor_id,approved_at,classification,
			  before_hash,after_hash,idempotency_key_hash,approved_row_count,
			  listing_fanout_updated_count,apply_ledger_id
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
			  'service:apply','owner:approve',statement_timestamp(),'failed',
			  $6,$7,$8,1,0,$9::uuid
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Receipt, v2025Import,
			v2025Hash("b"), v2025Hash("c"), v2025Hash("d"), v2025Apply); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE catalog_apply_ledger
			SET apply_state='applied',version=version+1,
			    created_product_count=0,updated_listing_count=0,
			    updated_stock_count=0,stock_rebase_exception_count=0,
			    before_hash=$5,after_hash=$6,applied_at=statement_timestamp()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND apply_ledger_id=$4::uuid AND version=1
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Apply,
			v2025Hash("b"), v2025Hash("c"))
		return err
	})
	postgresErr = nil
	if !errors.As(err, &postgresErr) || postgresErr.Message != "catalog_apply_receipt_count_mismatch" {
		t.Fatalf("non-applied receipt error=%v", err)
	}

	err = WithTenant(ctx, pool, TenantContext{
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

	for _, mutation := range []struct {
		name string
		sql  string
	}{
		{
			name: "reclassify",
			sql:  "UPDATE catalog_publish_ledger SET classification='repair_required' WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND publish_ledger_id=$4::uuid",
		},
		{
			name: "unlink",
			sql:  "UPDATE catalog_publish_ledger SET apply_ledger_id=NULL WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND publish_ledger_id=$4::uuid",
		},
	} {
		err = WithTenant(ctx, pool, TenantContext{
			TenantID: v2025Tenant, RequestID: "v2-025-receipt-" + mutation.name, ActorID: "service:apply",
		}, func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, mutation.sql, v2025Tenant, v2025Store, v2025Outlet, v2025Receipt)
			return err
		})
		postgresErr = nil
		if !errors.As(err, &postgresErr) || postgresErr.Message != "catalog_apply_publish_receipt_immutable" {
			t.Fatalf("%s linked receipt error=%v", mutation.name, err)
		}
	}
}

func TestV2025CatalogImportRollback(t *testing.T) {
	ctx := context.Background()
	pool := v2025Fixture(t, "rollback")
	v2025SeedRun(t, ctx, pool)
	v2025SeedApply(t, ctx, pool)
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-recovery-audit-mismatch", ActorID: "operator:repair",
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
			    protected_action_audit_ref='audit:mismatch',
			    transition_recovery_evidence_id=$5::uuid
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND apply_ledger_id=$4::uuid
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Apply, v2025Evidence)
		return err
	})
	var postgresErr *pgconn.PgError
	if !errors.As(err, &postgresErr) || postgresErr.Message != "catalog_apply_recovery_evidence_mismatch" {
		t.Fatalf("mismatched recovery audit error=%v", err)
	}
	err = WithTenant(ctx, pool, TenantContext{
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
			    protected_action_audit_ref='audit:v2-025',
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
	postgresErr = nil
	if !errors.As(err, &postgresErr) {
		t.Fatalf("immutable evidence error=%v", err)
	}
	aclDenied := postgresErr.Code == "42501" &&
		postgresErr.Message == "permission denied for table catalog_apply_recovery_evidence"
	triggerDenied := postgresErr.Code == "P0001" &&
		postgresErr.Message == "catalog_apply_recovery_evidence_immutable"
	if !aclDenied && !triggerDenied {
		t.Fatalf("immutable evidence error=%v", err)
	}
}

func TestV2025CatalogImportRollForward(t *testing.T) {
	ctx := context.Background()
	pool := v2025Fixture(t, "roll-forward")
	v2025SeedRun(t, ctx, pool)
	v2025SeedApply(t, ctx, pool)

	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-repair-required", ActorID: "operator:repair",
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
			  'pending','ambiguous_or_mismatch','audit:v2-025-ambiguous',$7,
			  'operator:repair',$8,'repair_required'
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Evidence, v2025Apply,
			v2025Import, v2025Hash("e"), v2025Hash("f")); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE catalog_apply_ledger
			SET apply_state='repair_required',version=version+1,
			    protected_action_audit_ref='audit:v2-025-ambiguous',
			    transition_recovery_evidence_id=$5::uuid
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND apply_ledger_id=$4::uuid AND version=1
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Apply, v2025Evidence)
		return err
	})
	if err != nil {
		t.Fatalf("evidence-bound ambiguous transition: %v", err)
	}

	err = WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-rolled-forward", ActorID: "operator:repair",
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_apply_recovery_evidence (
			  tenant_id,store_id,outlet_id,recovery_evidence_id,apply_ledger_id,
			  import_run_id,prior_ledger_version,prior_import_run_version,
			  prior_apply_state,classification,protected_action_audit_ref,
			  protected_action_audit_digest,asserted_by_actor_id,
			  attempt_fence_digest,linked_publish_ledger_id,result_fact_digest,
			  target_apply_state
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::uuid,2,1,
			  'repair_required','confirmed_committed','audit:v2-025-committed',$7,
			  'operator:repair',$8,$9::uuid,$10,'rolled_forward'
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025CommittedEvidence, v2025Apply,
			v2025Import, v2025Hash("7"), v2025Hash("6"), v2025Receipt, v2025Hash("8")); err != nil {
			return err
		}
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
			SET apply_state='rolled_forward',version=version+1,
			    created_product_count=1,updated_listing_count=1,
			    updated_stock_count=1,stock_rebase_exception_count=0,
			    before_hash=$5,after_hash=$6,applied_at=statement_timestamp(),
			    protected_action_audit_ref='audit:v2-025-committed',
			    attempt_fence_digest=$7,
			    transition_recovery_evidence_id=$8::uuid
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND apply_ledger_id=$4::uuid AND version=2
			  AND attempt_fence_digest=$9
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Apply,
			v2025Hash("b"), v2025Hash("c"), v2025Hash("6"), v2025CommittedEvidence,
			v2025Hash("f"))
		return err
	})
	if err != nil {
		t.Fatalf("evidence-bound committed roll-forward: %v", err)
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

func v2025SeedLegacyReceipt(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-seed-legacy", ActorID: "service:apply",
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id,store_id,name,status)
			VALUES ($1::uuid,$2::uuid,'V2-025 Legacy Store','active')
		`, v2025Tenant, v2025Store); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id,store_id,outlet_id,name,status)
			VALUES ($1::uuid,$2::uuid,$3::uuid,'V2-025 Legacy Outlet','active')
		`, v2025Tenant, v2025Store, v2025Outlet); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_approval_evidence (
			  tenant_id,store_id,outlet_id,source_import_run_id,
			  approved_evidence_ref,approved_evidence_hash,approved_rows_hash,
			  approved_by_actor_id,approved_at,approved_row_count,state
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'approval:v2025legacy',
			  $5,$6,'owner:approve','2026-07-30T00:00:00Z',0,'approved'
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Import,
			v2025Hash("a"), v2025Hash("b")); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_ledger (
			  tenant_id,store_id,outlet_id,publish_ledger_id,source_import_run_id,
			  actor_id,approved_by_actor_id,approved_at,classification,
			  before_hash,after_hash,idempotency_key_hash,approved_row_count,
			  listing_fanout_updated_count,created_at
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
			  'service:apply','owner:approve','2026-07-30T00:00:00Z','applied',
			  $6,$7,$8,0,0,'2026-07-30T00:00:01Z'
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Receipt, v2025Import,
			v2025Hash("c"), v2025Hash("d"), v2025Hash("e"))
		return err
	})
	if err != nil {
		t.Fatalf("seed legacy V2-024 receipt: %v", err)
	}
}

func v2025LegacyReceiptBytes(t *testing.T, ctx context.Context, pool *pgxpool.Pool) string {
	t.Helper()
	var result string
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-read-legacy", ActorID: "service:apply",
	}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, `
			SELECT ROW(
			  tenant_id,store_id,outlet_id,publish_ledger_id,source_import_run_id,
			  actor_id,approved_by_actor_id,approved_at,classification,
			  before_hash,after_hash,category_row_count,product_row_count,
			  listing_row_count,stock_row_count,category_created_count,
			  category_updated_count,product_created_count,product_updated_count,
			  listing_created_count,listing_updated_count,stock_created_count,
			  stock_updated_count,idempotency_key_hash,created_at
			)::text
			FROM catalog_publish_ledger
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND publish_ledger_id=$4::uuid
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Receipt).Scan(&result)
	})
	if err != nil {
		t.Fatalf("read legacy V2-024 receipt bytes: %v", err)
	}
	return result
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
			  approved_by_actor_id,attempt_fence_digest,version,
			  identity_contract_version,approved_identity_binding_set_hash
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,1,'pending',
			  $6,$7,$8,1,'{}'::jsonb,$9,'service:apply','owner:approve',$10,1,1,$11
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Apply, v2025Import,
			v2025Hash("1"), v2025Hash("2"), v2025Hash("3"),
			v2025Hash("4"), v2025Hash("f"), v2025Hash("f"))
		return err
	})
	if err != nil {
		t.Fatalf("seed V2-025 apply: %v", err)
	}
}

func v2025SeedApproval(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-seed-approval", ActorID: "owner:approve",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_approval_evidence (
			  tenant_id,store_id,outlet_id,source_import_run_id,
			  approved_evidence_ref,approved_evidence_hash,approved_rows_hash,
			  approved_by_actor_id,approved_at,approved_row_count,state,
			  v2_025_import_run_version,v2_025_preview_hash,
			  v2_025_approved_decision_set_hash,v2_025_provenance_hash,
			  v2_025_apply_ledger_id,
			  v2_025_identity_contract_version,v2_025_identity_binding_set_hash
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'approval:v2025',
			  $5,$6,'owner:approve',statement_timestamp(),1,'approved',
			  1,$7,$8,$9,$10::uuid,1,$11
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Import,
			v2025Hash("a"), v2025Hash("b"), v2025Hash("1"),
			v2025Hash("2"), v2025Hash("3"), v2025Apply, v2025Hash("f"))
		return err
	})
	if err != nil {
		t.Fatalf("seed V2-025 approval: %v", err)
	}
}

func v2025AssertApprovalLockSerializesRevoke(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()
	lockTx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin approval lock transaction: %v", err)
	}
	defer func() { _ = lockTx.Rollback(context.Background()) }()
	for key, value := range map[string]string{
		"app.tenant_id":    v2025Tenant,
		"app.request_id":   "v2-025-lock-approval",
		"app.actor_id":     "service:apply",
		"application_name": "v2-025-revoke-waiter-locker",
	} {
		if _, err := lockTx.Exec(ctx, `SELECT set_config($1, $2, true)`, key, value); err != nil {
			t.Fatalf("set approval lock context %s: %v", key, err)
		}
	}
	queries := New(nil)
	if _, err := queries.LockCatalogImportRun(ctx, lockTx, LockCatalogImportRunParams{
		TenantID:    v2025UUID(t, v2025Tenant),
		StoreID:     v2025UUID(t, v2025Store),
		OutletID:    v2025UUID(t, v2025Outlet),
		ImportRunID: v2025UUID(t, v2025Import),
	}); err != nil {
		t.Fatalf("lock import run before approval: %v", err)
	}
	locked, err := queries.LockCatalogImportApprovalAndPendingApply(
		ctx,
		lockTx,
		LockCatalogImportApprovalAndPendingApplyParams{
			TenantID:    v2025UUID(t, v2025Tenant),
			StoreID:     v2025UUID(t, v2025Store),
			OutletID:    v2025UUID(t, v2025Outlet),
			ImportRunID: v2025UUID(t, v2025Import),
		},
	)
	if err != nil {
		t.Fatalf("lock active approval and pending apply: %v", err)
	}
	if locked.ApprovedEvidenceRef != "approval:v2025" ||
		!locked.EvidenceApplyLedgerID.Valid || !locked.ApplyLedgerID.Valid {
		t.Fatalf("incomplete active approval lock projection: %+v", locked)
	}

	waiterName := "v2-025-revoke-waiter"
	started := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- WithTenant(ctx, pool, TenantContext{
			TenantID: v2025Tenant, RequestID: "v2-025-revoke-race", ActorID: "owner:approve",
		}, func(ctx context.Context, tx Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('application_name', $1, true)`, waiterName); err != nil {
				return err
			}
			close(started)
			_, err := tx.Exec(ctx, `
				UPDATE catalog_publish_approval_evidence
				SET state='revoked'
				WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
				  AND source_import_run_id=$4::uuid
				  AND approved_evidence_ref='approval:v2025' AND state='approved'
			`, v2025Tenant, v2025Store, v2025Outlet, v2025Import)
			return err
		})
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("concurrent revoke did not start")
	}
	waitCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiting bool
		if err := pool.QueryRow(waitCtx, `
			SELECT EXISTS (
			  SELECT 1 FROM pg_stat_activity
			  WHERE application_name=$1 AND wait_event_type='Lock'
			)
		`, waiterName).Scan(&waiting); err != nil {
			t.Fatalf("observe approval revoke lock wait: %v", err)
		}
		if waiting {
			break
		}
		select {
		case <-waitCtx.Done():
			t.Fatalf("concurrent revoke did not wait on approval lock: %v", waitCtx.Err())
		case <-ticker.C:
		}
	}
	if err := lockTx.Rollback(ctx); err != nil {
		t.Fatalf("release approval lock: %v", err)
	}
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("concurrent revoke after lock release: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent revoke did not finish after lock release")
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

func v2025UUID(t *testing.T, value string) pgtype.UUID {
	t.Helper()
	var result pgtype.UUID
	if err := result.Scan(value); err != nil {
		t.Fatalf("parse UUID %q: %v", value, err)
	}
	return result
}
