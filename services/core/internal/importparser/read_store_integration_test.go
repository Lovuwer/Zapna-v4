//go:build integration

package importparser

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/uploads"
)

func TestParseRunImportKindReadStoreRLSUsesDistinctRawAuthority(t *testing.T) {
	ctx, pools := openParseRunPrivilegeFixture(t)
	assertParseRunFixtureLogin(t, ctx, pools.Runtime, "zapna_core_runtime")
	assertParseRunFixtureLogin(t, ctx, pools.Raw, "zapna_import_parser_raw_executor")

	fixture := seedParseRunIntegrationFixture(t, ctx, pools.Fixture)
	authority := seedImportParseWorkerRun(t, ctx, pools.Fixture, fixture, time.Now().UTC())
	runSuccessfulImportParseWorker(t, ctx, NewPostgresParseRunWorkerStore(pools.Runtime), authority)
	setParseRunReadRawAccess(t, ctx, pools.Fixture, fixture, true, true)

	request := ParseRunReadRequest{
		Scope: fixture.scope, ActorType: "tenant_member", ActorID: fixture.actorID,
		RequestID: uuid.NewString(), Capabilities: []string{
			authz.CapabilityImportParserParseRead,
			authz.CapabilityImportParserRawValuesRead,
		},
	}
	store := NewPostgresParseRunReadStore(pools.Runtime, pools.Raw)
	summary, err := store.Summary(ctx, request, authority.ParseRunID)
	if err != nil || summary.State != RunStateStaged || summary.ImportKind != authority.ImportKind {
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
		Store: store, AuditWriter: audit.NewPostgresWriter(pools.Runtime), CursorSecret: []byte(strings.Repeat("c", 32)), Now: time.Now,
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

	downstream := request
	downstream.ActorType = "service"
	downstream.RequestID = uuid.NewString()
	downstream.Capabilities = []string{authz.CapabilityImportParserMappingSampleRead}
	sample, err := service.Sample(ctx, downstream, authority.ParseRunID)
	if err != nil || sample.ImportKind != authority.ImportKind {
		t.Fatalf("live sample import kind = %q, want %q: %v", sample.ImportKind, authority.ImportKind, err)
	}
	downstream.RequestID = uuid.NewString()
	downstream.Capabilities = []string{authz.CapabilityImportParserPublishHandoffRead}
	handoff, err := service.Handoff(ctx, downstream, authority.ParseRunID)
	if err != nil || handoff.ImportKind != authority.ImportKind {
		t.Fatalf("live handoff import kind = %q, want %q: %v", handoff.ImportKind, authority.ImportKind, err)
	}

	runtimeAsRaw := NewPostgresParseRunReadStore(pools.Runtime, pools.Runtime)
	if _, err := runtimeAsRaw.Rows(ctx, request, authority.ParseRunID, ParseRunRowsCursor{}, 100, true); sqlState(err) != "42501" {
		t.Fatalf("core runtime raw error SQLSTATE = %q: %v", sqlState(err), err)
	}
	err = coredb.WithTenant(ctx, pools.Raw, coredb.TenantContext{
		TenantID: request.Scope.TenantID, ActorID: request.ActorID, RequestID: request.RequestID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `SELECT raw_values_json FROM public.stock_import_staged_row WHERE parse_run_id=$1::uuid`, authority.ParseRunID)
		return err
	})
	if sqlState(err) != "42501" {
		t.Fatalf("raw executor direct table error SQLSTATE = %q: %v", sqlState(err), err)
	}

	setParseRunReadRawAccess(t, ctx, pools.Fixture, fixture, false, true)
	if rows, err := store.Rows(ctx, request, authority.ParseRunID, ParseRunRowsCursor{}, 100, true); err != nil || len(rows) != 0 {
		t.Fatalf("guard-disabled raw rows len=%d: %v", len(rows), err)
	}
	setParseRunReadRawAccess(t, ctx, pools.Fixture, fixture, true, false)
	if rows, err := store.Rows(ctx, request, authority.ParseRunID, ParseRunRowsCursor{}, 100, true); err != nil || len(rows) != 0 {
		t.Fatalf("capability-disabled raw rows len=%d: %v", len(rows), err)
	}
}

func setParseRunReadRawAccess(t *testing.T, ctx context.Context, pool coredb.Beginner, fixture parseRunIntegrationFixture, guard, capability bool) {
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
