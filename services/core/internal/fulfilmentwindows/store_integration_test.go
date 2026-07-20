//go:build integration

package fulfilmentwindows

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
)

func TestV2071MigrationUpDownUpAndTenantIsolation(t *testing.T) {
	ctx := context.Background()
	migratorDB, runtimePool, schema, cleanup := openV2071IntegrationDatabase(t, ctx)
	defer cleanup()

	assertV2071RuntimeRole(t, ctx, runtimePool)

	tenantA := uuid.NewString()
	tenantB := uuid.NewString()
	storeA := uuid.NewString()
	outletA := uuid.NewString()
	templateID := uuid.NewString()
	slotID := uuid.NewString()
	eventID := uuid.NewString()
	requestID := uuid.NewString()

	withTenant(t, ctx, runtimePool, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO fulfilment_window_template (
				template_id, tenant_id, store_id, outlet_id, version, mode,
				local_start_minute, capacity, preparation_lead_minutes,
				effective_from, state, audit_reference
			) VALUES ($1,$2,$3,$4,1,'delivery',600,2,60,CURRENT_DATE,'enabled',$5)
		`, templateID, tenantA, storeA, outletA, requestID)
		return err
	})

	assertTenantCount(t, ctx, runtimePool, tenantA, 1)
	assertTenantCount(t, ctx, runtimePool, tenantB, 0)

	var unsetCount int
	if err := runtimePool.QueryRow(ctx, `SELECT count(*) FROM fulfilment_window_template`).Scan(&unsetCount); err != nil {
		t.Fatalf("query without tenant context: %v", err)
	}
	if unsetCount != 0 {
		t.Fatalf("unset tenant context returned %d rows, want 0", unsetCount)
	}

	startsAt := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
	withTenant(t, ctx, runtimePool, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO fulfilment_window_slot (
				slot_id, tenant_id, store_id, outlet_id, template_id, template_version,
				local_service_date, starts_at, ends_at, mode, capacity, cutoff_at,
				picking_release_at, state, version
			) VALUES ($1,$2,$3,$4,$5,1,$6,$7,$8,'delivery',2,$9,$10,'open',1)
		`, slotID, tenantA, storeA, outletA, templateID,
			startsAt.In(mustKolkata(t)).Format(time.DateOnly), startsAt, startsAt.Add(2*time.Hour),
			startsAt.Add(-time.Hour), startsAt.Add(-time.Hour))
		return err
	})

	withTenantError(t, ctx, runtimePool, tenantA, "23503", func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO fulfilment_window_slot (
				slot_id, tenant_id, store_id, outlet_id, template_id, template_version,
				local_service_date, starts_at, ends_at, mode, capacity, cutoff_at,
				picking_release_at, state, version
			) VALUES ($1,$2,$3,$4,$5,1,$6,$7,$8,'delivery',2,$9,$10,'open',1)
		`, uuid.NewString(), tenantA, uuid.NewString(), uuid.NewString(), templateID,
			startsAt.In(mustKolkata(t)).Format(time.DateOnly), startsAt, startsAt.Add(2*time.Hour),
			startsAt.Add(-time.Hour), startsAt.Add(-time.Hour))
		return err
	})

	withTenantError(t, ctx, runtimePool, tenantA, "23514", func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE fulfilment_window_slot
			   SET booked_count = capacity + 1
			 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND slot_id=$4
		`, tenantA, storeA, outletA, slotID)
		return err
	})

	withTenant(t, ctx, runtimePool, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO fulfilment_window_event (
				event_id, tenant_id, store_id, outlet_id, subject_type, subject_id,
				event_type, actor_type, actor_id, correlation_id
			) VALUES ($1,$2,$3,$4,'slot',$5,'closure','operator','actor',$6)
		`, eventID, tenantA, storeA, outletA, slotID, requestID)
		return err
	})
	withTenantError(t, ctx, runtimePool, tenantA, "42501", func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE fulfilment_window_event SET reason_code='changed'
			 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND event_id=$4
		`, tenantA, storeA, outletA, eventID)
		return err
	})
	assertAppendOnlyTrigger(t, ctx, migratorDB, schema, tenantA, storeA, outletA, eventID)

	if err := goose.Down(migratorDB, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatalf("goose down V2-071: %v", err)
	}
	assertV2071TablesAbsent(t, migratorDB, schema)
	if err := goose.Up(migratorDB, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatalf("goose up V2-071 after down: %v", err)
	}
	assertV2071TablesPresent(t, migratorDB, schema)
}

func TestPostgresStoreLifecycleAndConcurrency(t *testing.T) {
	ctx := context.Background()
	migratorDB, runtimePool, _, cleanup := openV2071IntegrationDatabase(t, ctx)
	defer cleanup()

	scope := tenantscope.Scope{
		TenantID: uuid.NewString(),
		StoreID:  uuid.NewString(),
		OutletID: uuid.NewString(),
	}
	seedOutlet(t, ctx, migratorDB, scope)
	store := newPostgresStore(runtimePool)
	request := storeContext{
		Scope:     scope,
		RequestID: uuid.NewString(),
		ActorID:   "operator",
	}
	kolkataNow := time.Now().In(mustKolkata(t))
	effectiveFrom := time.Date(
		kolkataNow.Year(),
		kolkataNow.Month(),
		kolkataNow.Day(),
		0,
		0,
		0,
		0,
		mustKolkata(t),
	).AddDate(0, 0, 1)
	command := createTemplateVersionCommand{
		TemplateID:            uuid.NewString(),
		Mode:                  ModeDelivery,
		LocalStartMinute:      600,
		Capacity:              2,
		PreparationLeadMinute: 60,
		EffectiveFrom:         effectiveFrom,
		State:                 TemplateEnabled,
		ExpectedVersion:       0,
	}

	template, err := store.CreateTemplateVersion(ctx, request, command)
	if err != nil {
		t.Fatalf("create template version: %v", err)
	}
	if template.Version != 1 || template.Mode != ModeDelivery {
		t.Fatalf("created template = %#v, want delivery version 1", template)
	}
	pickupTemplate, err := store.CreateTemplateVersion(ctx, storeContext{
		Scope:     scope,
		RequestID: uuid.NewString(),
		ActorID:   "operator",
	}, createTemplateVersionCommand{
		TemplateID:            uuid.NewString(),
		Mode:                  ModePickup,
		LocalStartMinute:      720,
		Capacity:              1,
		PreparationLeadMinute: 0,
		EffectiveFrom:         effectiveFrom,
		State:                 TemplateEnabled,
		ExpectedVersion:       0,
	})
	if err != nil {
		t.Fatalf("create pickup template version: %v", err)
	}
	templates, err := store.ListTemplates(ctx, request)
	if err != nil {
		t.Fatalf("list templates: %v", err)
	}
	if len(templates) != 2 {
		t.Fatalf("templates = %#v, want delivery and pickup templates", templates)
	}

	slots, err := store.MaterializeHorizon(ctx, request)
	if err != nil {
		t.Fatalf("materialize horizon: %v", err)
	}
	if len(slots) != 2 {
		t.Fatalf("materialized slots = %d, want 2", len(slots))
	}
	var original, rollbackSlot Slot
	for _, slot := range slots {
		switch slot.TemplateID {
		case template.TemplateID:
			original = slot
		case pickupTemplate.TemplateID:
			rollbackSlot = slot
		}
	}
	if original.Snapshot.SlotID == "" || rollbackSlot.Snapshot.SlotID == "" {
		t.Fatalf("materialized slots = %#v, want both template streams", slots)
	}
	if original.Snapshot.LocalServiceDate != effectiveFrom.Format(time.DateOnly) {
		t.Fatalf(
			"service date = %s, want %s",
			original.Snapshot.LocalServiceDate,
			effectiveFrom.Format(time.DateOnly),
		)
	}

	const materializers = 4
	var materializeWG sync.WaitGroup
	materializeErrors := make(chan error, materializers)
	for range materializers {
		materializeWG.Add(1)
		go func() {
			defer materializeWG.Done()
			_, err := store.MaterializeHorizon(ctx, storeContext{
				Scope:     scope,
				RequestID: uuid.NewString(),
				ActorID:   "operator",
			})
			materializeErrors <- err
		}()
	}
	materializeWG.Wait()
	close(materializeErrors)
	for err := range materializeErrors {
		if err != nil {
			t.Fatalf("concurrent materialization: %v", err)
		}
	}
	slots, err = store.ListSlots(ctx, request)
	if err != nil {
		t.Fatalf("list slots: %v", err)
	}
	if len(slots) != 2 {
		t.Fatalf("slots after concurrent materialization = %d, want 2", len(slots))
	}

	gotSlot, err := store.GetSlot(ctx, request, original.Snapshot.SlotID)
	if err != nil {
		t.Fatalf("get slot: %v", err)
	}
	if gotSlot.Snapshot.SlotID != original.Snapshot.SlotID {
		t.Fatalf("got slot %s, want %s", gotSlot.Snapshot.SlotID, original.Snapshot.SlotID)
	}

	closed, err := store.CloseSlot(ctx, request, original.Snapshot.SlotID, 1)
	if err != nil {
		t.Fatalf("close slot: %v", err)
	}
	if closed.Snapshot.State != SlotClosed || closed.Snapshot.SlotVersion != 2 {
		t.Fatalf("closed slot = %#v, want closed version 2", closed)
	}
	if !closed.Snapshot.StartsAt.Equal(original.Snapshot.StartsAt) ||
		!closed.Snapshot.EndsAt.Equal(original.Snapshot.EndsAt) {
		t.Fatal("closing a slot changed its frozen times")
	}
	if closed.Snapshot.CutoffAt.After(time.Now().Add(time.Second)) {
		t.Fatalf("closed cutoff %s is after database close time", closed.Snapshot.CutoffAt)
	}
	if _, err := store.CloseSlot(ctx, request, original.Snapshot.SlotID, 1); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale close error = %v, want ErrVersionConflict", err)
	}

	setEventInsertPrivilege(t, ctx, migratorDB, runtimePool, false)
	if _, err := store.CloseSlot(
		ctx,
		storeContext{
			Scope:     scope,
			RequestID: uuid.NewString(),
			ActorID:   "operator",
		},
		rollbackSlot.Snapshot.SlotID,
		1,
	); postgresErrorCode(err) != "42501" {
		t.Fatalf("close without event privilege error = %v, want 42501", err)
	}
	setEventInsertPrivilege(t, ctx, migratorDB, runtimePool, true)
	afterRollback, err := store.GetSlot(ctx, request, rollbackSlot.Snapshot.SlotID)
	if err != nil {
		t.Fatalf("get slot after event rollback: %v", err)
	}
	if afterRollback.Snapshot.State != SlotOpen || afterRollback.Snapshot.SlotVersion != 1 {
		t.Fatalf("slot after event rollback = %#v, want open version 1", afterRollback)
	}

	closeResults := make(chan error, 2)
	var closeWG sync.WaitGroup
	for range 2 {
		closeWG.Add(1)
		go func() {
			defer closeWG.Done()
			_, err := store.CloseSlot(ctx, storeContext{
				Scope:     scope,
				RequestID: uuid.NewString(),
				ActorID:   "operator",
			}, rollbackSlot.Snapshot.SlotID, 1)
			closeResults <- err
		}()
	}
	closeWG.Wait()
	close(closeResults)
	var closeSuccesses, closeConflicts int
	for err := range closeResults {
		switch {
		case err == nil:
			closeSuccesses++
		case errors.Is(err, ErrVersionConflict):
			closeConflicts++
		default:
			t.Fatalf("concurrent close error: %v", err)
		}
	}
	if closeSuccesses != 1 || closeConflicts != 1 {
		t.Fatalf(
			"concurrent closes successes=%d conflicts=%d, want 1/1",
			closeSuccesses,
			closeConflicts,
		)
	}

	bookingID := uuid.NewString()
	orderID := uuid.NewString()
	seedBooking(t, ctx, migratorDB, scope, bookingID, orderID, original)
	booking, err := store.GetBookingSnapshot(ctx, request, orderID)
	if err != nil {
		t.Fatalf("get booking snapshot: %v", err)
	}
	if booking.BookingID != bookingID ||
		booking.Snapshot.SlotID != original.Snapshot.SlotID ||
		!booking.Snapshot.StartsAt.Equal(original.Snapshot.StartsAt) {
		t.Fatalf("booking snapshot = %#v, want immutable booked slot", booking)
	}
	otherTenantRequest := request
	otherTenantRequest.Scope.TenantID = uuid.NewString()
	otherTenantRequest.RequestID = uuid.NewString()
	if _, err := store.GetBookingSnapshot(ctx, otherTenantRequest, orderID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant booking read error = %v, want ErrNotFound", err)
	}

	concurrentEffectiveFrom := effectiveFrom.AddDate(0, 0, 1)
	concurrentResults := make(chan error, 2)
	var versionWG sync.WaitGroup
	for range 2 {
		versionWG.Add(1)
		go func() {
			defer versionWG.Done()
			_, err := store.CreateTemplateVersion(ctx, storeContext{
				Scope:     scope,
				RequestID: uuid.NewString(),
				ActorID:   "operator",
			}, createTemplateVersionCommand{
				TemplateID:            uuid.NewString(),
				Mode:                  ModePickup,
				LocalStartMinute:      720,
				Capacity:              1,
				PreparationLeadMinute: 0,
				EffectiveFrom:         concurrentEffectiveFrom,
				State:                 TemplateEnabled,
				ExpectedVersion:       0,
			})
			concurrentResults <- err
		}()
	}
	versionWG.Wait()
	close(concurrentResults)
	var successes, conflicts int
	for err := range concurrentResults {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrVersionConflict):
			conflicts++
		default:
			t.Fatalf("concurrent template create error: %v", err)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("concurrent versions successes=%d conflicts=%d, want 1/1", successes, conflicts)
	}
}

func openV2071IntegrationDatabase(
	t *testing.T,
	ctx context.Context,
) (*sql.DB, *pgxpool.Pool, string, func()) {
	t.Helper()

	migratorDSN := strings.TrimSpace(os.Getenv("ZAPNA_TEST_DATABASE_MIGRATION_URL"))
	runtimeDSN := strings.TrimSpace(os.Getenv("ZAPNA_TEST_DATABASE_URL"))
	if migratorDSN == "" || runtimeDSN == "" {
		if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") == "1" {
			t.Fatal("ZAPNA_TEST_DATABASE_MIGRATION_URL and ZAPNA_TEST_DATABASE_URL are required")
		}
		t.Skip("V2-071 integration database URLs are not set")
	}

	migratorConfig, err := pgx.ParseConfig(migratorDSN)
	if err != nil {
		t.Fatalf("parse migrator database URL: %v", err)
	}
	migratorConnection, err := pgx.ConnectConfig(ctx, migratorConfig)
	if err != nil {
		t.Fatalf("connect migrator: %v", err)
	}
	schema := "v2_071_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := migratorConnection.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		migratorConnection.Close(ctx)
		t.Fatalf("create integration schema: %v", err)
	}
	migratorConnection.Close(ctx)

	schemaConfig := migratorConfig.Copy()
	schemaConfig.RuntimeParams["search_path"] = schema + ",public"
	migratorDB := stdlib.OpenDB(*schemaConfig)
	migratorDB.SetMaxOpenConns(1)
	migratorDB.SetMaxIdleConns(1)

	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set goose dialect: %v", err)
	}
	gooseTable := "goose_db_version_" + strings.TrimPrefix(schema, "v2_071_")
	goose.SetTableName(gooseTable)
	if err := goose.Up(migratorDB, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatalf("goose up V2-071: %v", err)
	}

	runtimeConfig, err := pgxpool.ParseConfig(runtimeDSN)
	if err != nil {
		t.Fatalf("parse runtime database URL: %v", err)
	}
	runtimeRole := runtimeConfig.ConnConfig.User
	if runtimeRole == "" {
		t.Fatal("runtime database URL must name a role")
	}
	roleIdentifier := pgx.Identifier{runtimeRole}.Sanitize()
	schemaIdentifier := pgx.Identifier{schema}.Sanitize()
	grants := []string{
		"GRANT USAGE ON SCHEMA " + schemaIdentifier + " TO " + roleIdentifier,
		"GRANT SELECT, UPDATE ON outlet TO " + roleIdentifier,
		"GRANT SELECT, INSERT ON fulfilment_window_template TO " + roleIdentifier,
		"GRANT SELECT, INSERT, UPDATE ON fulfilment_window_slot TO " + roleIdentifier,
		"GRANT SELECT ON fulfilment_window_booking TO " + roleIdentifier,
		"GRANT SELECT, INSERT ON fulfilment_window_event TO " + roleIdentifier,
	}
	for _, statement := range grants {
		if _, err := migratorDB.ExecContext(ctx, statement); err != nil {
			t.Fatalf("grant V2-071 runtime privileges: %v", err)
		}
	}

	runtimeConfig.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	runtimePool, err := pgxpool.NewWithConfig(ctx, runtimeConfig)
	if err != nil {
		t.Fatalf("open runtime pool: %v", err)
	}

	cleanup := func() {
		runtimePool.Close()
		_ = migratorDB.Close()
		connection, connectErr := pgx.ConnectConfig(context.Background(), migratorConfig)
		if connectErr == nil {
			_, _ = connection.Exec(
				context.Background(),
				"DROP SCHEMA IF EXISTS "+schemaIdentifier+" CASCADE",
			)
			connection.Close(context.Background())
		}
		goose.SetTableName("goose_db_version")
	}
	return migratorDB, runtimePool, schema, cleanup
}

func assertV2071RuntimeRole(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var superuser, bypassRLS, databaseOwner, tableOwner bool
	err := pool.QueryRow(ctx, `
		SELECT r.rolsuper,
		       r.rolbypassrls,
		       d.datdba = r.oid,
		       c.relowner = r.oid
		  FROM pg_roles r
		  JOIN pg_database d ON d.datname = current_database()
		  JOIN pg_class c ON c.oid = 'fulfilment_window_event'::regclass
		 WHERE r.rolname = current_user
	`).Scan(&superuser, &bypassRLS, &databaseOwner, &tableOwner)
	if err != nil {
		t.Fatalf("inspect runtime role: %v", err)
	}
	if superuser || bypassRLS || databaseOwner || tableOwner {
		t.Fatalf(
			"runtime role is privileged: superuser=%t bypass_rls=%t database_owner=%t table_owner=%t",
			superuser,
			bypassRLS,
			databaseOwner,
			tableOwner,
		)
	}
}

func seedOutlet(
	t *testing.T,
	ctx context.Context,
	migratorDB *sql.DB,
	scope tenantscope.Scope,
) {
	t.Helper()
	tx, err := migratorDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin outlet seed: %v", err)
	}
	defer tx.Rollback() //nolint:errcheck -- seed result is authoritative
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.tenant_id',$1,true)`, scope.TenantID); err != nil {
		t.Fatalf("set outlet seed tenant: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO store (tenant_id,store_id,name,status)
		VALUES ($1,$2,'V2-071 integration','active')
	`, scope.TenantID, scope.StoreID); err != nil {
		t.Fatalf("seed store: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO outlet (tenant_id,store_id,outlet_id,name,status)
		VALUES ($1,$2,$3,'V2-071 outlet','active')
	`, scope.TenantID, scope.StoreID, scope.OutletID); err != nil {
		t.Fatalf("seed outlet: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit outlet seed: %v", err)
	}
}

func seedBooking(
	t *testing.T,
	ctx context.Context,
	migratorDB *sql.DB,
	scope tenantscope.Scope,
	bookingID string,
	orderID string,
	slot Slot,
) {
	t.Helper()
	snapshot, err := json.Marshal(slot.Snapshot)
	if err != nil {
		t.Fatalf("marshal booking snapshot: %v", err)
	}
	tx, err := migratorDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin booking seed: %v", err)
	}
	defer tx.Rollback() //nolint:errcheck -- seed result is authoritative
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.tenant_id',$1,true)`, scope.TenantID); err != nil {
		t.Fatalf("set booking seed tenant: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO fulfilment_window_booking (
			booking_id, tenant_id, store_id, outlet_id, order_id, slot_id,
			snapshot, state, version, booked_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,'active',1,statement_timestamp())
	`, bookingID, scope.TenantID, scope.StoreID, scope.OutletID,
		orderID, slot.Snapshot.SlotID, snapshot); err != nil {
		t.Fatalf("seed booking: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit booking seed: %v", err)
	}
}

func setEventInsertPrivilege(
	t *testing.T,
	ctx context.Context,
	migratorDB *sql.DB,
	runtimePool *pgxpool.Pool,
	grant bool,
) {
	t.Helper()
	operation := "REVOKE"
	preposition := "FROM"
	if grant {
		operation = "GRANT"
		preposition = "TO"
	}
	role := pgx.Identifier{runtimePool.Config().ConnConfig.User}.Sanitize()
	statement := operation + " INSERT ON fulfilment_window_event " + preposition + " " + role
	if _, err := migratorDB.ExecContext(ctx, statement); err != nil {
		t.Fatalf("%s event insert privilege: %v", strings.ToLower(operation), err)
	}
}

func postgresErrorCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func assertTenantCount(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	tenantID string,
	want int,
) {
	t.Helper()
	withTenant(t, ctx, pool, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		var got int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM fulfilment_window_template`).Scan(&got); err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("tenant %s saw %d templates, want %d", tenantID, got, want)
		}
		return nil
	})
}

func withTenant(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	tenantID string,
	fn func(context.Context, coredb.Tx) error,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  tenantID,
		RequestID: uuid.NewString(),
		ActorID:   "v2-071-integration",
	}, fn)
	if err != nil {
		t.Fatalf("tenant transaction: %v", err)
	}
}

func withTenantError(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	tenantID string,
	wantCode string,
	fn func(context.Context, coredb.Tx) error,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  tenantID,
		RequestID: uuid.NewString(),
		ActorID:   "v2-071-integration",
	}, fn)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != wantCode {
		t.Fatalf("tenant transaction error = %v, want PostgreSQL code %s", err, wantCode)
	}
}

func assertAppendOnlyTrigger(
	t *testing.T,
	ctx context.Context,
	migratorDB *sql.DB,
	schema string,
	tenantID string,
	storeID string,
	outletID string,
	eventID string,
) {
	t.Helper()
	tx, err := migratorDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin append-only assertion: %v", err)
	}
	defer tx.Rollback() //nolint:errcheck -- assertion result is authoritative
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.tenant_id',$1,true)`, tenantID); err != nil {
		t.Fatalf("set migrator tenant context: %v", err)
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE fulfilment_window_event SET reason_code='changed'
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND event_id=$4
	`, tenantID, storeID, outletID, eventID)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) ||
		pgErr.Code != "23514" ||
		pgErr.ConstraintName != "fulfilment_window_event_append_only" {
		t.Fatalf("append-only trigger error = %v, want 23514/fulfilment_window_event_append_only", err)
	}
}

func assertV2071TablesAbsent(t *testing.T, database *sql.DB, schema string) {
	t.Helper()
	for _, table := range v2071Tables() {
		var exists bool
		qualified := pgx.Identifier{schema, table}.Sanitize()
		if err := database.QueryRow(`SELECT to_regclass($1) IS NOT NULL`, qualified).Scan(&exists); err != nil {
			t.Fatalf("inspect dropped table %s: %v", table, err)
		}
		if exists {
			t.Errorf("table %s still exists after down", table)
		}
	}
}

func assertV2071TablesPresent(t *testing.T, database *sql.DB, schema string) {
	t.Helper()
	for _, table := range v2071Tables() {
		var exists bool
		qualified := pgx.Identifier{schema, table}.Sanitize()
		if err := database.QueryRow(`SELECT to_regclass($1) IS NOT NULL`, qualified).Scan(&exists); err != nil {
			t.Fatalf("inspect migrated table %s: %v", table, err)
		}
		if !exists {
			t.Errorf("table %s is absent after up", table)
		}
	}
}

func v2071Tables() []string {
	return []string{
		"fulfilment_window_template",
		"fulfilment_window_slot",
		"fulfilment_window_booking",
		"fulfilment_window_event",
	}
}

func mustKolkata(t *testing.T) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(outletTimezone)
	if err != nil {
		t.Fatalf("load Kolkata timezone: %v", err)
	}
	return location
}
