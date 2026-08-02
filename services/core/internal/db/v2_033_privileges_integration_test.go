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

const v2033ProfileSourceRequestID = "55555555-5555-4555-8555-555555555555"

func newV2033Plan01CFixture(t *testing.T, ctx context.Context, pools v2033Plan01CPools, label string, staged, grantCapability, enableGuard bool) v2033Plan01CFixture {
	t.Helper()
	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	fixture := v2033Plan01CFixture{
		scope:   v2033Plan01AScope{tenantID: testTenantA, storeID: testTenantA, outletID: fmt.Sprintf("%08x-01c0-401c-801c-%s", len(label)+1, suffix)},
		runID:   fmt.Sprintf("%08x-11c0-411c-811c-%s", len(label)+2, suffix),
		rowID:   fmt.Sprintf("%08x-21c0-421c-821c-%s", len(label)+3, suffix),
		actorID: fmt.Sprintf("%08x-31c0-431c-831c-%s", len(label)+4, suffix),
	}
	insertV2033ScopeFixture(t, ctx, pools.fixture, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID)
	if _, err := pools.fixture.Exec(ctx, `
		INSERT INTO public.auth_actor_identity (
			actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at
		) VALUES ($1::uuid, decode(md5($1::text) || md5('v2-033-01c:' || $1::text), 'hex'),
			'tenant_member', 'active', now(), now())
		ON CONFLICT (actor_id) DO NOTHING
	`, fixture.actorID); err != nil {
		t.Fatalf("insert Plan01C actor fixture: %v", err)
	}
	if grantCapability {
		insertV2033Plan01CCapability(t, ctx, pools.fixture, fixture, "active")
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

func insertV2033Plan01CCapability(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2033Plan01CFixture, mode string) {
	t.Helper()
	tenantContext := fixture.scope.tenantID
	args := []any{fixture.actorID, fixture.scope.tenantID}
	statement := `
		INSERT INTO public.auth_actor_capability (
			actor_id, tenant_id, capability, source, status, granted_at, expires_at, case_id
		) VALUES ($1::uuid, $2::uuid, 'import.parser.raw_values.read', 'tenant_membership', 'active', now(), NULL, NULL)
	`
	switch mode {
	case "active":
	case "expired":
		statement = `
			INSERT INTO public.auth_actor_capability (
				actor_id, tenant_id, capability, source, status, granted_at, expires_at, case_id
			) VALUES ($1::uuid, $2::uuid, 'import.parser.raw_values.read', 'tenant_membership', 'active', now()-interval '2 hours', now()-interval '1 hour', NULL)
		`
	case "case_bound":
		tenantContext = "00000000-0000-0000-0000-000000000000"
		args = []any{fixture.actorID}
		statement = `
			INSERT INTO public.auth_actor_capability (
				actor_id, tenant_id, capability, source, status, granted_at, expires_at, case_id
			) VALUES ($1::uuid, NULL, 'import.parser.raw_values.read', 'support_case', 'active', now(), NULL, gen_random_uuid())
		`
	default:
		t.Fatalf("unsupported Plan01C capability fixture mode %q", mode)
	}
	err := withV2033Plan01CContext(ctx, pool, tenantContext, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, statement, args...)
		return err
	})
	if err != nil {
		t.Fatalf("insert Plan01C %s capability fixture: %v", mode, err)
	}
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

func TestV2033ProfileSourceValueFunctionACLInventory(t *testing.T) {
	ctx := context.Background()
	pools := openV2033ProfileSourcePools(t, ctx)
	expected := map[string][3]bool{
		"import_parser_jsonb_string_array(jsonb)":                                                   {true, false, false},
		"import_parser_jsonb_string_object(jsonb)":                                                  {true, false, false},
		"import_parser_errors_are_safe(jsonb)":                                                      {true, false, false},
		"seed_import_parser_guards_for_outlet()":                                                    {},
		"enforce_stock_import_parse_run_initial_state()":                                            {},
		"protect_stock_import_parse_run_immutable_fields()":                                         {},
		"lock_stock_import_staged_row_parent()":                                                     {},
		"transition_import_parse_run_v1(uuid,uuid,uuid,uuid,text,text,bigint)":                      {true, false, false},
		"claim_import_parse_run_for_parsing_v1(uuid,uuid,uuid)":                                     {true, false, false},
		"finalize_import_parse_run_v1(uuid,uuid,uuid,uuid,bigint,integer)":                          {true, false, false},
		"list_import_parser_raw_values_v1(uuid,uuid,uuid,uuid,uuid,text,text,integer,uuid,integer)": {false, true, false},
		"list_import_profile_source_values_v1(uuid,uuid,uuid,uuid,text[])":                          {true, false, false},
		"reject_stock_import_staged_row_mutation()":                                                 {},
		"cleanup_import_parser_staged_rows_v1(uuid,uuid,uuid,uuid,text)":                            {false, false, true},
	}
	rows, err := pools.fixture.Query(ctx, `
		SELECT p.oid::regprocedure::text,
			has_function_privilege('public', p.oid, 'EXECUTE'),
			has_function_privilege('zapna_core_runtime', p.oid, 'EXECUTE'),
			has_function_privilege('zapna_import_parser_raw_executor', p.oid, 'EXECUTE'),
			has_function_privilege('zapna_import_parser_maintenance', p.oid, 'EXECUTE'),
			p.prosecdef
		FROM pg_catalog.pg_proc AS p
		JOIN pg_catalog.pg_namespace AS n ON n.oid=p.pronamespace
		WHERE n.nspname='public' AND p.proname = ANY($1::text[])
	`, []string{
		"import_parser_jsonb_string_array", "import_parser_jsonb_string_object", "import_parser_errors_are_safe",
		"seed_import_parser_guards_for_outlet", "enforce_stock_import_parse_run_initial_state",
		"protect_stock_import_parse_run_immutable_fields", "lock_stock_import_staged_row_parent",
		"transition_import_parse_run_v1", "claim_import_parse_run_for_parsing_v1", "finalize_import_parse_run_v1",
		"list_import_parser_raw_values_v1", "list_import_profile_source_values_v1", "reject_stock_import_staged_row_mutation", "cleanup_import_parser_staged_rows_v1",
	})
	if err != nil {
		t.Fatalf("query function ACL inventory: %v", err)
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var signature string
		var publicExecute, runtimeExecute, rawExecute, maintenanceExecute, securityDefiner bool
		if err := rows.Scan(&signature, &publicExecute, &runtimeExecute, &rawExecute, &maintenanceExecute, &securityDefiner); err != nil {
			t.Fatalf("scan function ACL inventory: %v", err)
		}
		want, ok := expected[signature]
		if !ok {
			t.Fatalf("unexpected V2-033 function signature %s", signature)
		}
		if publicExecute || runtimeExecute != want[0] || rawExecute != want[1] || maintenanceExecute != want[2] {
			t.Errorf("function %s ACL public/runtime/raw/maintenance=%t/%t/%t/%t want false/%t/%t/%t", signature, publicExecute, runtimeExecute, rawExecute, maintenanceExecute, want[0], want[1], want[2])
		}
		if (signature == "lock_stock_import_staged_row_parent()" || signature == "list_import_profile_source_values_v1(uuid,uuid,uuid,uuid,text[])") && !securityDefiner {
			t.Errorf("%s must remain SECURITY DEFINER", signature)
		}
		seen[signature] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate function ACL inventory: %v", err)
	}
	if len(seen) != len(expected) {
		t.Fatalf("function ACL inventory count=%d, want %d", len(seen), len(expected))
	}
}

func TestV2033ProfileSourceValueFunctionACLOwnerAndSearchPath(t *testing.T) {
	ctx := context.Background()
	pools := openV2033ProfileSourcePools(t, ctx)
	var owner string
	var securityDefiner bool
	var config []string
	err := pools.fixture.QueryRow(ctx, `
		SELECT p.proowner::regrole::text, p.prosecdef, p.proconfig
		FROM pg_catalog.pg_proc AS p
		WHERE p.oid = 'public.list_import_profile_source_values_v1(uuid,uuid,uuid,uuid,text[])'::regprocedure
	`).Scan(&owner, &securityDefiner, &config)
	if err != nil {
		t.Fatalf("inspect profile source-values authority: %v", err)
	}
	if owner != "zapna_core_owner" || !securityDefiner {
		t.Fatalf("profile source-values owner/security-definer = %s/%t, want zapna_core_owner/true", owner, securityDefiner)
	}
	foundSearchPath := false
	for _, value := range config {
		if value == "search_path=pg_catalog, pg_temp" {
			foundSearchPath = true
			break
		}
	}
	if !foundSearchPath {
		t.Fatalf("profile source-values proconfig = %#v, want fixed pg_catalog, pg_temp search_path", config)
	}
}

func TestV2033ProfileSourceValueFunctionACLProjectionAndIsolation(t *testing.T) {
	ctx := context.Background()
	pools := openV2033ProfileSourcePools(t, ctx)
	authorized := newV2033ProfileSourceFixture(t, ctx, pools, "profile-source-authorized")
	insertV2033ProfileSourceCapability(t, ctx, pools.fixture, authorized)

	err := withV2033Plan01CContext(ctx, pools.runtime, authorized.scope.tenantID, authorized.actorID, v2033ProfileSourceRequestID, func(tx pgx.Tx) error {
		rows, err := New(tx).ListImportProfileSourceValues(ctx, tx, ListImportProfileSourceValuesParams{
			TenantID: mustV2033UUID(t, authorized.scope.tenantID), StoreID: mustV2033UUID(t, authorized.scope.storeID),
			OutletID: mustV2033UUID(t, authorized.scope.outletID), ParseRunID: mustV2033UUID(t, authorized.runID),
			SourceRefs: []string{"column:1"},
		})
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return fmt.Errorf("profile source projection rows=%d", len(rows))
		}
		if rows[0].StagedRowID != mustV2033UUID(t, authorized.rowID) {
			return fmt.Errorf("profile source projection staged_row=%v", rows[0].StagedRowID)
		}
		if string(rows[0].SourceValuesJson) != `{"column:1": "Rice"}` ||
			len(rows[0].SourceLayoutDigest) != 64 || rows[0].RowState != "staged" {
			return fmt.Errorf("profile source projection payload=%s digest=%q state=%q",
				rows[0].SourceValuesJson, rows[0].SourceLayoutDigest, rows[0].RowState)
		}
		crossStore := mustV2033UUID(t, testTenantB)
		rows, err = New(tx).ListImportProfileSourceValues(ctx, tx, ListImportProfileSourceValuesParams{
			TenantID: mustV2033UUID(t, authorized.scope.tenantID), StoreID: crossStore,
			OutletID: mustV2033UUID(t, authorized.scope.outletID), ParseRunID: mustV2033UUID(t, authorized.runID),
			SourceRefs: []string{"column:1"},
		})
		if err != nil {
			return err
		}
		if len(rows) != 0 {
			return fmt.Errorf("cross-store profile source projection returned %d rows", len(rows))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("authorized profile source projection: %v", err)
	}

	noCapability := newV2033ProfileSourceFixture(t, ctx, pools, "profile-source-no-capability")
	assertV2033ProfileSourceDenied(t, ctx, pools.runtime, noCapability)
	assertV2033ProfileSourceDenied(t, ctx, pools.raw, authorized)
}

func assertV2033ProfileSourceDenied(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2033Plan01CFixture,
) {
	t.Helper()
	err := withV2033Plan01CContext(ctx, pool, fixture.scope.tenantID, fixture.actorID, v2033ProfileSourceRequestID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`SELECT * FROM public.list_import_profile_source_values_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,ARRAY['column:1']::text[])`,
			fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.runID)
		return err
	})
	assertV2033SQLState(t, err, "42501", "profile source value authority")
}

func newV2033ProfileSourceFixture(
	t *testing.T,
	ctx context.Context,
	pools v2033Plan01CPools,
	label string,
) v2033Plan01CFixture {
	t.Helper()
	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	fixture := v2033Plan01CFixture{
		scope:   v2033Plan01AScope{tenantID: testTenantA, storeID: testTenantA, outletID: fmt.Sprintf("%08x-02d0-402d-802d-%s", len(label)+1, suffix)},
		runID:   fmt.Sprintf("%08x-12d0-412d-812d-%s", len(label)+2, suffix),
		rowID:   fmt.Sprintf("%08x-22d0-422d-822d-%s", len(label)+3, suffix),
		actorID: fmt.Sprintf("%08x-32d0-432d-832d-%s", len(label)+4, suffix),
	}
	uploadID := fmt.Sprintf("%08x-42d0-442d-842d-%s", len(label)+5, suffix)
	insertV2033ScopeFixture(t, ctx, pools.fixture, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID)
	if _, err := pools.fixture.Exec(ctx, `
		INSERT INTO public.auth_actor_identity (
			actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at
		) VALUES ($1::uuid, decode(md5($1::text) || md5('v2-033-profile-source:' || $1::text), 'hex'),
			'tenant_member', 'active', now(), now())
		ON CONFLICT (actor_id) DO NOTHING
	`, fixture.actorID); err != nil {
		t.Fatalf("insert profile source actor fixture: %v", err)
	}
	uploadScope := v2029UploadTestScope{
		tenantID: fixture.scope.tenantID, storeID: fixture.scope.storeID, outletID: fixture.scope.outletID,
		actorID: fixture.actorID, requestID: testRequest,
	}
	v2033QueueUploadAtOutlet(t, ctx, pools.runtime, uploadScope, fixture.scope.outletID, uploadID, "stock_sheet", time.Now().UTC())
	err := WithTenant(ctx, pools.runtime, TenantContext{
		TenantID: fixture.scope.tenantID, ActorID: fixture.actorID, RequestID: testRequest,
	}, func(ctx context.Context, tx Tx) error {
		queries := New(tx)
		if _, err := queries.CreateImportParseRunV2(ctx, tx, v2033ImportKindV2Params(
			t, uploadScope, fixture.runID, uploadID, v2033ImportKindChecksum(uploadID), "stock_sheet",
		)); err != nil {
			return err
		}
		for _, transition := range []TransitionImportParseRunV2Params{
			{
				TenantID: mustV2033UUID(t, fixture.scope.tenantID), StoreID: mustV2033UUID(t, fixture.scope.storeID),
				OutletID: mustV2033UUID(t, fixture.scope.outletID), ParseRunID: mustV2033UUID(t, fixture.runID),
				FromState: "created", ToState: "upload_verified", ExpectedVersion: 1,
			},
			{
				TenantID: mustV2033UUID(t, fixture.scope.tenantID), StoreID: mustV2033UUID(t, fixture.scope.storeID),
				OutletID: mustV2033UUID(t, fixture.scope.outletID), ParseRunID: mustV2033UUID(t, fixture.runID),
				FromState: "upload_verified", ToState: "parsing", ExpectedVersion: 2,
			},
		} {
			if _, err := queries.TransitionImportParseRunV2(ctx, tx, transition); err != nil {
				return err
			}
		}
		if err := insertV2033ProfileSourceWhitespaceRow(ctx, tx, fixture); err != nil {
			return err
		}
		_, err := queries.FinalizeImportParseRunCountsV2(ctx, tx, FinalizeImportParseRunCountsV2Params{
			TenantID: mustV2033UUID(t, fixture.scope.tenantID), StoreID: mustV2033UUID(t, fixture.scope.storeID),
			OutletID: mustV2033UUID(t, fixture.scope.outletID), ParseRunID: mustV2033UUID(t, fixture.runID),
			ExpectedVersion: 3, RowCountTotal: 1,
		})
		return err
	})
	if err != nil {
		t.Fatalf("create profile source fixture: %v", err)
	}
	return fixture
}

func insertV2033ProfileSourceWhitespaceRow(ctx context.Context, tx Tx, fixture v2033Plan01CFixture) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO public.stock_import_staged_row (
			tenant_id,store_id,outlet_id,parse_run_id,staged_row_id,source_sheet_name,
			source_row_number,source_columns_json,raw_values_json,normalized_values_json,
			parser_errors_json,row_hash,row_state
		) VALUES (
			$1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,'csv',2,
			pg_catalog.jsonb_build_array(pg_catalog.chr(9) || 'Rice' || pg_catalog.chr(160)),
			pg_catalog.jsonb_build_object('Rice','Rice'),'{}'::jsonb,'[]'::jsonb,
			$6,'staged'
		)
	`, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID,
		fixture.runID, fixture.rowID, "sha256:"+fmt.Sprintf("%064x", 2))
	return err
}

func insertV2033ProfileSourceCapability(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2033Plan01CFixture) {
	t.Helper()
	err := withV2033Plan01CContext(ctx, pool, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO public.auth_actor_capability (
				actor_id, tenant_id, capability, source, status, granted_at, expires_at, case_id
			) VALUES ($1::uuid, $2::uuid, 'catalog.import.validate', 'tenant_membership', 'active', now(), NULL, NULL)
		`, fixture.actorID, fixture.scope.tenantID)
		return err
	})
	if err != nil {
		t.Fatalf("insert profile source capability: %v", err)
	}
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
	expired := newV2033Plan01CFixture(t, ctx, pools, "raw-expired", true, false, true)
	insertV2033Plan01CCapability(t, ctx, pools.fixture, expired, "expired")
	assertV2033Plan01CRawEmpty(t, ctx, pools.raw, expired)
	caseBound := newV2033Plan01CFixture(t, ctx, pools, "raw-case-bound", true, false, true)
	insertV2033Plan01CCapability(t, ctx, pools.fixture, caseBound, "case_bound")
	assertV2033Plan01CRawEmpty(t, ctx, pools.raw, caseBound)
	assertV2033Plan01CTwoPageOrder(t, ctx, pools)

	err = withV2033Plan01CContext(ctx, pools.raw, authorized.scope.tenantID, "00000000-0000-4000-8000-000000000001", testRequest, func(tx pgx.Tx) error {
		_, err := New(tx).ListImportStagedRowsElevatedRaw(ctx, tx, authorized.rawParams(t))
		return err
	})
	assertV2033SQLState(t, err, "42501", "raw actor context mismatch")
	err = withV2033Plan01CContext(ctx, pools.raw, authorized.scope.tenantID, authorized.actorID, "request:mismatch", func(tx pgx.Tx) error {
		_, err := New(tx).ListImportStagedRowsElevatedRaw(ctx, tx, authorized.rawParams(t))
		return err
	})
	assertV2033SQLState(t, err, "42501", "raw request context mismatch")
	err = withV2033Plan01CRawContextWithoutRequest(ctx, pools.raw, authorized, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT * FROM public.list_import_parser_raw_values_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,NULL,'',0,'00000000-0000-0000-0000-000000000000'::uuid,100)`,
			authorized.scope.tenantID, authorized.scope.storeID, authorized.scope.outletID, authorized.runID, authorized.actorID)
		return err
	})
	assertV2033SQLState(t, err, "42501", "raw missing context and NULL request parameter")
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

func assertV2033Plan01CTwoPageOrder(t *testing.T, ctx context.Context, pools v2033Plan01CPools) {
	t.Helper()
	fixture := newV2033Plan01CFixture(t, ctx, pools, "raw-pagination", false, true, true)
	suffix := fixture.rowID[len(fixture.rowID)-12:]
	extraIDs := []string{"77777777-7777-4777-8777-" + suffix, "aaaaaaaa-7777-4777-8777-" + suffix}
	err := WithTenant(ctx, pools.runtime, TenantContext{TenantID: fixture.scope.tenantID, ActorID: fixture.actorID, RequestID: testRequest}, func(ctx context.Context, tx Tx) error {
		for _, rowID := range extraIDs {
			if err := fixture.scope.insertRow(ctx, tx, fixture.runID, rowID, 2, "staged"); err != nil {
				return err
			}
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.finalize_import_parse_run_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,3,3)`, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.runID).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf("pagination fixture finalization returned %d rows", count)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("build pagination fixture: %v", err)
	}

	var safeIDs []pgtype.UUID
	err = WithTenant(ctx, pools.runtime, TenantContext{TenantID: fixture.scope.tenantID, ActorID: fixture.actorID, RequestID: testRequest}, func(ctx context.Context, tx Tx) error {
		queries := New(tx)
		first, err := queries.ListImportStagedRowsSafe(ctx, tx, ListImportStagedRowsSafeParams{
			TenantID: mustV2033UUID(t, fixture.scope.tenantID), StoreID: mustV2033UUID(t, fixture.scope.storeID), OutletID: mustV2033UUID(t, fixture.scope.outletID), ParseRunID: mustV2033UUID(t, fixture.runID), LimitCount: 2,
		})
		if err != nil || len(first) != 2 {
			return fmt.Errorf("safe first page len=%d err=%v", len(first), err)
		}
		second, err := queries.ListImportStagedRowsSafe(ctx, tx, ListImportStagedRowsSafeParams{
			TenantID: mustV2033UUID(t, fixture.scope.tenantID), StoreID: mustV2033UUID(t, fixture.scope.storeID), OutletID: mustV2033UUID(t, fixture.scope.outletID), ParseRunID: mustV2033UUID(t, fixture.runID),
			AfterSourceSheetName: first[1].SourceSheetName, AfterSourceRowNumber: first[1].SourceRowNumber, AfterStagedRowID: first[1].StagedRowID, LimitCount: 2,
		})
		if err != nil || len(second) != 1 {
			return fmt.Errorf("safe second page len=%d err=%v", len(second), err)
		}
		safeIDs = []pgtype.UUID{first[0].StagedRowID, first[1].StagedRowID, second[0].StagedRowID}
		return nil
	})
	if err != nil {
		t.Fatalf("safe two-page order: %v", err)
	}

	err = withV2033Plan01CContext(ctx, pools.raw, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		queries := New(tx)
		firstParams := fixture.rawParams(t)
		firstParams.LimitCount = 2
		first, err := queries.ListImportStagedRowsElevatedRaw(ctx, tx, firstParams)
		if err != nil || len(first) != 2 {
			return fmt.Errorf("raw first page len=%d err=%v", len(first), err)
		}
		secondParams := fixture.rawParams(t)
		secondParams.AfterSourceSheetName = first[1].SourceSheetName
		secondParams.AfterSourceRowNumber = first[1].SourceRowNumber
		secondParams.AfterStagedRowID = first[1].ResultStagedRowID
		secondParams.LimitCount = 2
		second, err := queries.ListImportStagedRowsElevatedRaw(ctx, tx, secondParams)
		if err != nil || len(second) != 1 {
			return fmt.Errorf("raw second page len=%d err=%v", len(second), err)
		}
		rawIDs := []pgtype.UUID{first[0].ResultStagedRowID, first[1].ResultStagedRowID, second[0].ResultStagedRowID}
		for index := range safeIDs {
			if rawIDs[index] != safeIDs[index] {
				return fmt.Errorf("safe/raw page order differs at %d", index)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("raw two-page order: %v", err)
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

func withV2033Plan01CRawContextWithoutRequest(ctx context.Context, pool *pgxpool.Pool, fixture v2033Plan01CFixture, fn func(pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	for key, value := range map[string]string{
		"app.tenant_id": fixture.scope.tenantID,
		"app.actor_id":  fixture.actorID,
	} {
		if _, err := tx.Exec(ctx, `SELECT set_config($1, $2, true)`, key, value); err != nil {
			return err
		}
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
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
		_, err := tx.Exec(ctx, `SELECT public.cleanup_import_parser_staged_rows_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,NULL)`, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.runID)
		return err
	})
	assertV2033SQLState(t, err, "22023", "NULL cleanup action")
	assertV2033Plan01CRowCount(t, ctx, pools.fixture, fixture, 1)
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

func assertV2033Plan01CRowCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture v2033Plan01CFixture, want int) {
	t.Helper()
	err := withV2033Plan01CContext(ctx, pool, fixture.scope.tenantID, fixture.actorID, testRequest, func(tx pgx.Tx) error {
		var got int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.stock_import_staged_row WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND parse_run_id=$4::uuid`, fixture.scope.tenantID, fixture.scope.storeID, fixture.scope.outletID, fixture.runID).Scan(&got); err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("staged row count=%d, want %d", got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert staged row survival: %v", err)
	}
}
