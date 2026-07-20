//go:build integration

package importparser

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/uploads"
)

func TestParseRunReadStoreRLSUsesDistinctRawAuthority(t *testing.T) {
	ctx, runtimePool := openParseRunIntegrationPool(t)
	migratorPool := openParseRunIntegrationMigratorPool(t, ctx)
	rawPool := openParseRunReadRawPool(t, ctx)
	assertParseRunReadRawIdentity(t, ctx, rawPool)

	fixture := seedParseRunIntegrationFixture(t, ctx, migratorPool)
	authority := seedImportParseWorkerRun(t, ctx, runtimePool, fixture, time.Now().UTC())
	runSuccessfulImportParseWorker(t, ctx, NewPostgresParseRunWorkerStore(runtimePool), authority)
	setParseRunReadRawAccess(t, ctx, migratorPool, fixture, true, true)

	request := ParseRunReadRequest{
		Scope: fixture.scope, ActorType: "tenant_member", ActorID: fixture.actorID,
		RequestID: uuid.NewString(), Capabilities: []string{
			authz.CapabilityImportParserParseRead,
			authz.CapabilityImportParserRawValuesRead,
		},
	}
	store := NewPostgresParseRunReadStore(runtimePool, rawPool)
	summary, err := store.Summary(ctx, request, authority.ParseRunID)
	if err != nil || summary.State != RunStateStaged {
		t.Fatalf("read staged summary = %#v, %v", summary, err)
	}
	safeRows, err := store.Rows(ctx, request, authority.ParseRunID, ParseRunRowsCursor{}, 100, false)
	if err != nil || len(safeRows) == 0 {
		t.Fatalf("read safe rows len=%d: %v", len(safeRows), err)
	}
	for _, row := range safeRows {
		if row.RawValues != nil {
			t.Fatal("safe runtime projection exposed raw values")
		}
	}

	for name, scope := range map[string]uploads.Scope{
		"tenant": {TenantID: uuid.NewString(), StoreID: fixture.scope.StoreID, OutletID: fixture.scope.OutletID},
		"store":  {TenantID: fixture.scope.TenantID, StoreID: uuid.NewString(), OutletID: fixture.scope.OutletID},
		"outlet": {TenantID: fixture.scope.TenantID, StoreID: fixture.scope.StoreID, OutletID: uuid.NewString()},
	} {
		t.Run("wrong_"+name, func(t *testing.T) {
			wrong := request
			wrong.Scope = scope
			if _, err := store.Summary(ctx, wrong, authority.ParseRunID); !errors.Is(err, ErrParseRunReadNotFound) {
				t.Fatalf("wrong %s summary error = %v", name, err)
			}
		})
	}

	withoutRawCapability := request
	withoutRawCapability.Capabilities = []string{authz.CapabilityImportParserParseRead}
	service := NewParseRunReadService(ParseRunReadServiceConfig{
		Store: store, AuditWriter: &audit.MemoryWriter{}, CursorSecret: []byte(strings.Repeat("c", 32)), Now: time.Now,
	})
	if _, err := service.Rows(ctx, withoutRawCapability, authority.ParseRunID, ParseRunRowsOptions{IncludeRaw: true}); !errors.Is(err, ErrParseRunReadCapability) {
		t.Fatalf("application raw authorization error = %v", err)
	}

	rawRows, err := store.Rows(ctx, request, authority.ParseRunID, ParseRunRowsCursor{}, 100, true)
	if err != nil || len(rawRows) == 0 || len(rawRows[0].RawValues) == 0 {
		t.Fatalf("read authorized raw rows len=%d raw=%t: %v", len(rawRows), len(rawRows) > 0 && len(rawRows[0].RawValues) > 0, err)
	}
	wrongObject := request
	wrongObject.Scope.StoreID = uuid.NewString()
	if rows, err := store.Rows(ctx, wrongObject, authority.ParseRunID, ParseRunRowsCursor{}, 100, true); err != nil || len(rows) != 0 {
		t.Fatalf("cross-object raw rows len=%d: %v", len(rows), err)
	}

	runtimeAsRaw := NewPostgresParseRunReadStore(runtimePool, runtimePool)
	if _, err := runtimeAsRaw.Rows(ctx, request, authority.ParseRunID, ParseRunRowsCursor{}, 100, true); sqlState(err) != "42501" {
		t.Fatalf("core runtime raw error SQLSTATE = %q: %v", sqlState(err), err)
	}
	err = coredb.WithTenant(ctx, rawPool, coredb.TenantContext{
		TenantID: request.Scope.TenantID, ActorID: request.ActorID, RequestID: request.RequestID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `SELECT raw_values_json FROM public.stock_import_staged_row WHERE parse_run_id=$1::uuid`, authority.ParseRunID)
		return err
	})
	if sqlState(err) != "42501" {
		t.Fatalf("raw executor direct table error SQLSTATE = %q: %v", sqlState(err), err)
	}

	setParseRunReadRawAccess(t, ctx, migratorPool, fixture, false, true)
	if rows, err := store.Rows(ctx, request, authority.ParseRunID, ParseRunRowsCursor{}, 100, true); err != nil || len(rows) != 0 {
		t.Fatalf("guard-disabled raw rows len=%d: %v", len(rows), err)
	}
	setParseRunReadRawAccess(t, ctx, migratorPool, fixture, true, false)
	if rows, err := store.Rows(ctx, request, authority.ParseRunID, ParseRunRowsCursor{}, 100, true); err != nil || len(rows) != 0 {
		t.Fatalf("capability-disabled raw rows len=%d: %v", len(rows), err)
	}
}

func openParseRunReadRawPool(t *testing.T, ctx context.Context) *pgxpool.Pool {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL"))
	if dsn == "" {
		t.Fatal("ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL is required for Plan 13 raw-read RLS evidence")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("open parse-run raw executor database: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func assertParseRunReadRawIdentity(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var canLogin, superuser, bypassRLS, createRole, replication bool
	var rawMember, runtimeMember, maintenanceMember bool
	err := pool.QueryRow(ctx, `SELECT
		role.rolcanlogin, role.rolsuper, role.rolbypassrls, role.rolcreaterole, role.rolreplication,
		pg_has_role(session_user, 'zapna_import_parser_raw_executor', 'MEMBER'),
		pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER'),
		pg_has_role(session_user, 'zapna_import_parser_maintenance', 'MEMBER')
		FROM pg_catalog.pg_roles AS role WHERE role.rolname=current_user`).Scan(
		&canLogin, &superuser, &bypassRLS, &createRole, &replication,
		&rawMember, &runtimeMember, &maintenanceMember,
	)
	if err != nil || !canLogin || superuser || bypassRLS || createRole || replication || !rawMember || runtimeMember || maintenanceMember {
		t.Fatalf("raw executor identity is not a least-privilege one-group login: %v", err)
	}
}

func setParseRunReadRawAccess(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture parseRunIntegrationFixture, guard, capability bool) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE public.import_parser_guard_policy
			SET enabled=$4, updated_by_actor_id=$5::uuid, version=version+1, updated_at=now()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			AND guard_key='import.parser.safe_raw_values.enabled'`,
			fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, guard, fixture.actorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM public.auth_actor_capability
			WHERE actor_id=$1::uuid AND tenant_id=$2::uuid AND capability='import.parser.raw_values.read'`,
			fixture.actorID, fixture.scope.TenantID); err != nil || !capability {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO public.auth_actor_capability
			(actor_id, tenant_id, capability, source, status, granted_at)
			VALUES ($1::uuid, $2::uuid, 'import.parser.raw_values.read', 'tenant_membership', 'active', now())`,
			fixture.actorID, fixture.scope.TenantID)
		return err
	})
	if err != nil {
		t.Fatalf("set parse-run raw access guard=%t capability=%t: %v", guard, capability, err)
	}
}

func sqlState(err error) string {
	var pgError *pgconn.PgError
	if errors.As(err, &pgError) {
		return pgError.Code
	}
	return ""
}
