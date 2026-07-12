//go:build integration

package db

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type v2033Plan01CFixture struct {
	scope   v2033Plan01AScope
	runID   string
	rowID   string
	actorID string
}

func newV2033Plan01CFixture(t *testing.T, ctx context.Context, pools v2033Plan01CPools, label string, staged, grantCapability, enableGuard bool) v2033Plan01CFixture {
	t.Helper()
	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	fixture := v2033Plan01CFixture{
		scope:   v2033Plan01AScope{tenantID: testTenantA, storeID: testTenantA, outletID: fmt.Sprintf("%08x-01c0-401c-801c-%s", len(label)+1, suffix)},
		runID:   fmt.Sprintf("%08x-11c0-411c-811c-%s", len(label)+2, suffix),
		rowID:   fmt.Sprintf("%08x-21c0-421c-821c-%s", len(label)+3, suffix),
		actorID: fmt.Sprintf("%08x-31c0-431c-831c-%s", len(label)+4, suffix),
	}
	insertV2033ScopeFixture(t, ctx, pools.migrator, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID)
	if _, err := pools.migrator.Exec(ctx, `
		INSERT INTO public.auth_actor_identity (
			actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at
		) VALUES ($1::uuid, decode(md5($1::text) || md5('v2-033-01c:' || $1::text), 'hex'),
			'tenant_member', 'active', now(), now())
		ON CONFLICT (actor_id) DO NOTHING
	`, fixture.actorID); err != nil {
		t.Fatalf("insert Plan01C actor fixture: %v", err)
	}
	if grantCapability {
		err := withV2033Plan01CContext(ctx, pools.migrator, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO public.auth_actor_capability (
					actor_id, tenant_id, capability, source, status, granted_at
				) VALUES ($1::uuid, $2::uuid, 'import.parser.raw_values.read', 'tenant_membership', 'active', now())
			`, fixture.actorID, fixture.scope.tenantID)
			return err
		})
		if err != nil {
			t.Fatalf("insert Plan01C capability fixture: %v", err)
		}
	}
	err := WithTenant(ctx, pools.runtime, TenantContext{TenantID: fixture.scope.tenantID, ActorID: fixture.actorID, RequestID: testRequest}, func(ctx context.Context, tx Tx) error {
		if err := fixture.scope.createRun(ctx, tx, fixture.runID, "parsing"); err != nil {
			return err
		}
		if err := fixture.scope.insertRow(ctx, tx, fixture.runID, fixture.rowID, 2, "staged"); err != nil {
			return err
		}
		if enableGuard {
			if _, err := tx.Exec(ctx, `
				UPDATE public.import_parser_guard_policy
				SET enabled=true, updated_by_actor_id=$4, version=version+1, updated_at=now()
				WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
				  AND guard_key='import.parser.safe_raw_values.enabled'
			`, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.actorID); err != nil {
				return err
			}
		}
		if staged {
			var count int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.finalize_import_parse_run_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,3,1)`, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.runID).Scan(&count); err != nil {
				return err
			}
			if count != 1 {
				return fmt.Errorf("finalize fixture returned %d rows", count)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("create Plan01C fixture: %v", err)
	}
	return fixture
}

func (fixture v2033Plan01CFixture) rawParams(t *testing.T) ListImportStagedRowsElevatedRawParams {
	t.Helper()
	return ListImportStagedRowsElevatedRawParams{
		TenantID: mustV2033UUID(t, fixture.scope.tenantID), StoreID: mustV2033UUID(t, fixture.scope.storeID),
		OutletID: mustV2033UUID(t, fixture.scope.outletID), ParseRunID: mustV2033UUID(t, fixture.runID),
		ActorID: mustV2033UUID(t, fixture.actorID), RequestID: testRequest, LimitCount: 100,
	}
}

func assertV2033Plan01CDenied(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2033Plan01CFixture, sql string, args ...any) {
	t.Helper()
	err := withV2033Plan01CContext(ctx, pool, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, sql, args...)
		return err
	})
	assertV2033SQLState(t, err, "42501", sql)
}

func TestV2033ImportParserPrivileges(t *testing.T) {
	ctx := context.Background()
	pools := openV2033Plan01CPools(t, ctx)
	fixture := newV2033Plan01CFixture(t, ctx, pools, "privileges", false, false, false)

	for _, statement := range []string{
		`SELECT raw_values_json FROM public.stock_import_staged_row WHERE staged_row_id=$1::uuid`,
		`SELECT * FROM public.stock_import_staged_row WHERE staged_row_id=$1::uuid`,
		`DELETE FROM public.stock_import_staged_row WHERE staged_row_id=$1::uuid`,
		`INSERT INTO public.stock_import_staged_row (tenant_id,store_id,outlet_id,parse_run_id,staged_row_id,source_sheet_name,source_row_number,source_columns_json,raw_values_json,normalized_values_json,parser_errors_json,row_hash,row_state) VALUES ($1::uuid,$2::uuid,$3::uuid,$4::uuid,gen_random_uuid(),'csv',3,'["Item"]','{"Item":"Rice"}','{}','[]','sha256:` + strings.Repeat("c", 64) + `','staged') RETURNING raw_values_json`,
	} {
		args := []any{fixture.rowID}
		if strings.HasPrefix(statement, "INSERT") {
			args = []any{fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.runID}
		}
		assertV2033Plan01CDenied(t, ctx, pools.runtime, fixture, statement, args...)
	}
	err := withV2033Plan01CContext(ctx, pools.runtime, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		_, err := tx.Conn().PgConn().CopyTo(ctx, io.Discard, `COPY (SELECT raw_values_json FROM public.stock_import_staged_row) TO STDOUT`)
		return err
	})
	assertV2033SQLState(t, err, "42501", "runtime COPY raw evidence")
	if _, err := pools.runtime.Exec(ctx, `SET ROLE zapna_import_parser_raw_executor`); err == nil {
		t.Fatal("runtime SET ROLE raw executor unexpectedly succeeded")
	}
	assertV2033Plan01CDenied(t, ctx, pools.raw, fixture, `SELECT raw_values_json FROM public.stock_import_staged_row WHERE staged_row_id=$1::uuid`, fixture.rowID)
	assertV2033Plan01CDenied(t, ctx, pools.maintenance, fixture, `SELECT raw_values_json FROM public.stock_import_staged_row WHERE staged_row_id=$1::uuid`, fixture.rowID)
	assertV2033Plan01CDenied(t, ctx, pools.maintenance, fixture, `DELETE FROM public.stock_import_staged_row WHERE staged_row_id=$1::uuid`, fixture.rowID)
}

func TestV2033ImportParserRawExecutor(t *testing.T) {
	ctx := context.Background()
	pools := openV2033Plan01CPools(t, ctx)
	authorized := newV2033Plan01CFixture(t, ctx, pools, "raw-authorized", true, true, true)
	err := withV2033Plan01CContext(ctx, pools.raw, authorized.scope.tenantID, authorized.actorID, testRequest, func(tx pgx.Tx) error {
		rows, err := New(tx).ListImportStagedRowsElevatedRaw(ctx, tx, authorized.rawParams(t))
		if err != nil {
			return err
		}
		if len(rows) != 1 || len(rows[0].RawValuesJson) == 0 || rows[0].ResultStagedRowID != mustV2033UUID(t, authorized.rowID) {
			return fmt.Errorf("authorized raw page len=%d raw=%t", len(rows), len(rows) == 1 && len(rows[0].RawValuesJson) > 0)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("authorized raw page: %v", err)
	}
	err = withV2033Plan01CContext(ctx, pools.raw, authorized.scope.tenantID, authorized.actorID, testRequest, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT * FROM public.list_import_parser_raw_values_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,'',0,'00000000-0000-0000-0000-000000000000'::uuid,NULL)`,
			authorized.scope.tenantID, authorized.scope.storeID, authorized.scope.outletID, authorized.runID, authorized.actorID, testRequest)
		return err
	})
	assertV2033SQLState(t, err, "22023", "raw NULL limit")

	noCapability := newV2033Plan01CFixture(t, ctx, pools, "raw-no-capability", true, false, true)
	assertV2033Plan01CRawEmpty(t, ctx, pools.raw, noCapability)
	disabledGuard := newV2033Plan01CFixture(t, ctx, pools, "raw-disabled-guard", true, true, false)
	assertV2033Plan01CRawEmpty(t, ctx, pools.raw, disabledGuard)
	nonStaged := newV2033Plan01CFixture(t, ctx, pools, "raw-non-staged", false, true, true)
	assertV2033Plan01CRawEmpty(t, ctx, pools.raw, nonStaged)

	err = withV2033Plan01CContext(ctx, pools.raw, authorized.scope.tenantID, "00000000-0000-4000-8000-000000000001", testRequest, func(tx pgx.Tx) error {
		_, err := New(tx).ListImportStagedRowsElevatedRaw(ctx, tx, authorized.rawParams(t))
		return err
	})
	assertV2033SQLState(t, err, "42501", "raw actor context mismatch")
	cross := authorized.rawParams(t)
	cross.StoreID = mustV2033UUID(t, testTenantB)
	err = withV2033Plan01CContext(ctx, pools.raw, authorized.scope.tenantID, authorized.actorID, testRequest, func(tx pgx.Tx) error {
		rows, err := New(tx).ListImportStagedRowsElevatedRaw(ctx, tx, cross)
		if err == nil && len(rows) != 0 {
			return fmt.Errorf("cross-scope raw page returned %d rows", len(rows))
		}
		return err
	})
	if err != nil {
		t.Fatalf("cross-scope raw page: %v", err)
	}
}

func assertV2033Plan01CRawEmpty(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2033Plan01CFixture) {
	t.Helper()
	err := withV2033Plan01CContext(ctx, pool, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		rows, err := New(tx).ListImportStagedRowsElevatedRaw(ctx, tx, fixture.rawParams(t))
		if err == nil && len(rows) != 0 {
			return fmt.Errorf("unauthorized raw page returned %d rows", len(rows))
		}
		return err
	})
	if err != nil {
		t.Fatalf("empty raw page: %v", err)
	}
}

func TestV2033ImportParserMaintenance(t *testing.T) {
	ctx := context.Background()
	pools := openV2033Plan01CPools(t, ctx)
	fixture := newV2033Plan01CFixture(t, ctx, pools, "maintenance", true, false, false)

	err := withV2033Plan01CContext(ctx, pools.maintenance, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		var runID pgtype.UUID
		var deleted int32
		return tx.QueryRow(ctx, `SELECT result_parse_run_id, deleted_row_count FROM public.cleanup_import_parser_staged_rows_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,'retention_cleanup')`, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.runID).Scan(&runID, &deleted)
	})
	assertV2033SQLState(t, err, "55000", "cleanup staged run")

	err = WithTenant(ctx, pools.runtime, fixture.scope.tenantContext(), func(ctx context.Context, tx Tx) error {
		_, err := New(tx).TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
			TenantID: mustV2033UUID(t, fixture.scope.tenantID), StoreID: mustV2033UUID(t, fixture.scope.storeID), OutletID: mustV2033UUID(t, fixture.scope.outletID),
			ParseRunID: mustV2033UUID(t, fixture.runID), FromState: "staged", ToState: "superseded", ExpectedVersion: 4,
		})
		return err
	})
	if err != nil {
		t.Fatalf("supersede cleanup fixture: %v", err)
	}
	err = withV2033Plan01CContext(ctx, pools.maintenance, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		var runID pgtype.UUID
		var deleted int32
		if err := tx.QueryRow(ctx, `SELECT result_parse_run_id, deleted_row_count FROM public.cleanup_import_parser_staged_rows_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,'retention_cleanup')`, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.runID).Scan(&runID, &deleted); err != nil {
			return err
		}
		if runID != mustV2033UUID(t, fixture.runID) || deleted != 1 {
			return fmt.Errorf("cleanup result run=%v deleted=%d", runID, deleted)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("terminal maintenance cleanup: %v", err)
	}

	err = withV2033Plan01CContext(ctx, pools.maintenance, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT public.cleanup_import_parser_staged_rows_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,'arbitrary')`, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.runID)
		return err
	})
	assertV2033SQLState(t, err, "22023", "arbitrary cleanup action")
	err = withV2033Plan01CContext(ctx, pools.maintenance, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.import_parser_maintenance_marker','v2_033_cleanup_v1',true)`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM public.stock_import_staged_row WHERE staged_row_id=$1::uuid`, fixture.rowID)
		return err
	})
	assertV2033SQLState(t, err, "42501", "maintenance marker spoof direct delete")
}
