//go:build integration

package db

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestV2025WorkflowFoundationRepairIntegration(t *testing.T) {
	ctx := context.Background()
	pool := v2025Fixture(t, "workflow-foundation-repair")
	for _, version := range []int64{202607300025, 202607310025} {
		var applied bool
		if err := pool.QueryRow(ctx, `
			SELECT is_applied
			FROM goose_db_version
			WHERE version_id=$1
			ORDER BY id DESC
			LIMIT 1
		`, version).Scan(&applied); err != nil || !applied {
			t.Fatalf("migration ledger version=%d applied=%v err=%v", version, applied, err)
		}
		t.Logf("migration ledger version=%d applied=true", version)
	}
	v2025SeedRun(t, ctx, pool)

	if err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-repair-terminalize", ActorID: "operator:v2-025",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE catalog_import_run
			SET state='cancelled', version=version+1
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Import)
		return err
	}); err != nil {
		t.Fatalf("terminalize seed run: %v", err)
	}

	importIDs := []string{
		"25000000-0000-4000-8000-000000000021",
		"25000000-0000-4000-8000-000000000022",
	}
	start := make(chan struct{})
	results := make(chan error, len(importIDs))
	var ready sync.WaitGroup
	ready.Add(len(importIDs))
	for index, importID := range importIDs {
		go func(index int, importID string) {
			ready.Done()
			<-start
			results <- WithTenant(ctx, pool, TenantContext{
				TenantID:  v2025Tenant,
				RequestID: "v2-025-repair-concurrent-" + string(rune('a'+index)),
				ActorID:   "operator:v2-025",
			}, func(ctx context.Context, tx Tx) error {
				_, err := New(nil).CreateCatalogImportRun(ctx, tx, CreateCatalogImportRunParams{
					TenantID:          v2025UUID(t, v2025Tenant),
					StoreID:           v2025UUID(t, v2025Store),
					OutletID:          v2025UUID(t, v2025Outlet),
					ImportRunID:       v2025UUID(t, importID),
					ParseRunID:        v2025UUID(t, v2025Parse),
					ParseRunVersion:   1,
					StockMutationMode: "apply_stock",
					CreatedByActorID:  "operator:v2-025",
				})
				return err
			})
		}(index, importID)
	}
	ready.Wait()
	close(start)
	var successes, conflicts int
	for range importIDs {
		err := <-results
		if err == nil {
			successes++
			continue
		}
		var postgresErr *pgconn.PgError
		if errors.As(err, &postgresErr) &&
			postgresErr.Code == "23505" &&
			postgresErr.ConstraintName == "catalog_import_run_v2_025_active_parse_generation_unique" {
			conflicts++
			continue
		}
		t.Fatalf("unexpected concurrent create result: %v", err)
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent active parse owners successes=%d conflicts=%d", successes, conflicts)
	}

	var activeImportID string
	if err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-repair-read-active", ActorID: "operator:v2-025",
	}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, `
			SELECT import_run_id::text
			FROM catalog_import_run
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND parse_run_id=$4::uuid
			  AND state NOT IN ('applied','cancelled','superseded')
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Parse).Scan(&activeImportID)
	}); err != nil {
		t.Fatalf("read active import owner: %v", err)
	}
	const stagedRowID = "25000000-0000-4000-8000-000000000023"
	const decisionID = "25000000-0000-4000-8000-000000000024"
	if err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-repair-seed-decision", ActorID: "operator:v2-025",
	}, func(ctx context.Context, tx Tx) error {
		var transitioned int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM transition_import_parse_run_v1(
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'created','upload_verified',1
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Parse).Scan(&transitioned); err != nil {
			return err
		}
		if transitioned != 1 {
			return errors.New("test fixture did not verify the parse run")
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM transition_import_parse_run_v1(
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,'upload_verified','parsing',2
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Parse).Scan(&transitioned); err != nil {
			return err
		}
		if transitioned != 1 {
			return errors.New("test fixture did not start parsing")
		}
		if _, err := tx.Exec(ctx, `
			UPDATE catalog_import_run SET state='validating', version=version+1
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid
		`, v2025Tenant, v2025Store, v2025Outlet, activeImportID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE catalog_import_run
			SET state='preview_ready', version=version+1,
			    preview_hash=$5, approved_decision_set_hash=$6,
			    provenance_hash=$7, preview_summary_json='{}'::jsonb
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND import_run_id=$4::uuid
		`, v2025Tenant, v2025Store, v2025Outlet, activeImportID,
			v2025Hash("1"), v2025Hash("2"), v2025Hash("3")); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_import_staged_row (
			  tenant_id,store_id,outlet_id,parse_run_id,staged_row_id,
			  source_sheet_name,source_row_number,source_columns_json,
			  raw_values_json,normalized_values_json,parser_errors_json,row_hash,row_state
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
			  'Sheet1',2,'[]'::jsonb,'{}'::jsonb,'{}'::jsonb,'[]'::jsonb,$6,'staged'
			)
		`, v2025Tenant, v2025Store, v2025Outlet, v2025Parse, stagedRowID, v2025Hash("4")); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO catalog_import_row_decision (
			  tenant_id,store_id,outlet_id,import_run_id,parse_run_id,decision_id,
			  staged_row_id,decision,normalized_approved_json,validation_errors_json,
			  warnings_json,observation_provenance_json,observation_provenance_hash,row_hash
			) VALUES (
			  $1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::uuid,$7::uuid,
			  'accept','{}'::jsonb,'[]'::jsonb,'[]'::jsonb,'{}'::jsonb,$8,$9
			)
		`, v2025Tenant, v2025Store, v2025Outlet, activeImportID, v2025Parse,
			decisionID, stagedRowID, v2025Hash("5"), v2025Hash("6"))
		return err
	}); err != nil {
		t.Fatalf("seed replaceable decision: %v", err)
	}

	rollbackErr := errors.New("inject replacement rollback")
	err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-repair-delete-rollback", ActorID: "operator:v2-025",
	}, func(ctx context.Context, tx Tx) error {
		deleted, err := New(nil).DeleteUnapprovedCatalogImportDecisions(
			ctx,
			tx,
			DeleteUnapprovedCatalogImportDecisionsParams{
				TenantID: v2025UUID(t, v2025Tenant), StoreID: v2025UUID(t, v2025Store),
				OutletID: v2025UUID(t, v2025Outlet), ImportRunID: v2025UUID(t, activeImportID),
			},
		)
		if err != nil {
			return err
		}
		if deleted != 1 {
			t.Fatalf("rollback probe deleted=%d, want 1", deleted)
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("replacement rollback error=%v", err)
	}

	assertDecisionCount := func(tenantID string, want int) {
		t.Helper()
		if err := WithTenant(ctx, pool, TenantContext{
			TenantID: tenantID, RequestID: "v2-025-repair-count", ActorID: "operator:v2-025",
		}, func(ctx context.Context, tx Tx) error {
			var count int
			if err := tx.QueryRow(ctx, `
				SELECT count(*) FROM catalog_import_row_decision
				WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
				  AND import_run_id=$4::uuid
			`, v2025Tenant, v2025Store, v2025Outlet, activeImportID).Scan(&count); err != nil {
				return err
			}
			if count != want {
				t.Fatalf("visible decision count=%d, want %d", count, want)
			}
			return nil
		}); err != nil {
			t.Fatalf("count decisions: %v", err)
		}
	}
	assertDecisionCount(v2025Tenant, 1)
	assertDecisionCount("25000000-0000-4000-8000-000000000099", 0)

	if err := WithTenant(ctx, pool, TenantContext{
		TenantID: v2025Tenant, RequestID: "v2-025-repair-delete-commit", ActorID: "operator:v2-025",
	}, func(ctx context.Context, tx Tx) error {
		deleted, err := New(nil).DeleteUnapprovedCatalogImportDecisions(
			ctx,
			tx,
			DeleteUnapprovedCatalogImportDecisionsParams{
				TenantID: v2025UUID(t, v2025Tenant), StoreID: v2025UUID(t, v2025Store),
				OutletID: v2025UUID(t, v2025Outlet), ImportRunID: v2025UUID(t, activeImportID),
			},
		)
		if err == nil && deleted != 1 {
			t.Fatalf("committed replacement deleted=%d, want 1", deleted)
		}
		return err
	}); err != nil {
		t.Fatalf("commit decision replacement: %v", err)
	}
	assertDecisionCount(v2025Tenant, 0)
}
