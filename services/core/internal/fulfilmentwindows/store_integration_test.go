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
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestV2071MigrationUpDownUpAndTenantIsolation(t *testing.T) {
	ctx := context.Background()
	migratorDB, runtimePool, schema, cleanup := openV2071IntegrationDatabase(t, ctx)
	defer cleanup()
	migrationDir := stageV2071MigrationFixture(t)

	assertV2071RuntimeRole(t, ctx, runtimePool)

	scopeA := tenantscope.Scope{
		TenantID: uuid.NewString(),
		StoreID:  uuid.NewString(),
		OutletID: uuid.NewString(),
	}
	seedOutlet(t, ctx, migratorDB, scopeA)
	tenantA := scopeA.TenantID
	tenantB := uuid.NewString()
	storeA := scopeA.StoreID
	outletA := scopeA.OutletID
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
	withTenantError(t, ctx, runtimePool, tenantA, "23514", func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO fulfilment_window_template (
				template_id, tenant_id, store_id, outlet_id, version, mode,
				local_start_minute, capacity, effective_from, state, audit_reference
			) VALUES ($1,$2,$3,$4,1,'courier',600,1,CURRENT_DATE,'enabled',$5)
		`, uuid.NewString(), tenantA, storeA, outletA, requestID)
		return err
	})
	assertMigratorTenantError(
		t,
		ctx,
		migratorDB,
		tenantA,
		"23514",
		"fulfilment_window_template_immutable",
		func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `
				UPDATE fulfilment_window_template SET capacity=capacity+1
				 WHERE template_id=$1
			`, templateID)
			return err
		},
	)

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
	withTenantError(t, ctx, runtimePool, tenantA, "42501", func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			DELETE FROM fulfilment_window_event
			 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND event_id=$4
		`, tenantA, storeA, outletA, eventID)
		return err
	})
	var unsetWriteErr error
	_, unsetWriteErr = runtimePool.Exec(ctx, `
		INSERT INTO fulfilment_window_event (
			event_id, tenant_id, store_id, outlet_id, subject_type, subject_id,
			event_type, actor_type, actor_id, correlation_id
		) VALUES ($1,$2,$3,$4,'slot',$5,'closure','operator','actor',$6)
	`, uuid.NewString(), tenantA, storeA, outletA, slotID, requestID)
	if postgresErrorCode(unsetWriteErr) != "42501" {
		t.Fatalf("unset-tenant event write error = %v, want 42501", unsetWriteErr)
	}
	assertAppendOnlyTrigger(t, ctx, migratorDB, schema, tenantA, storeA, outletA, eventID)
	assertMigratorTenantError(
		t,
		ctx,
		migratorDB,
		tenantA,
		"23514",
		"fulfilment_window_booking_release_consistent",
		func(tx *sql.Tx) error {
			snapshot, err := json.Marshal(WindowSnapshot{
				SlotID:           slotID,
				SlotVersion:      1,
				LocalServiceDate: startsAt.In(mustKolkata(t)).Format(time.DateOnly),
				StartsAt:         startsAt,
				EndsAt:           startsAt.Add(2 * time.Hour),
				Mode:             ModeDelivery,
				Capacity:         2,
				CutoffAt:         startsAt.Add(-time.Hour),
				PickingReleaseAt: startsAt.Add(-time.Hour),
				State:            SlotOpen,
			})
			if err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, `
				INSERT INTO fulfilment_window_booking (
					booking_id,tenant_id,store_id,outlet_id,order_id,slot_id,
					snapshot,state,version,booked_at,released_at,release_reason
				) VALUES ($1,$2,$3,$4,$5,$6,$7,'released',1,
				          statement_timestamp(),statement_timestamp(),NULL)
			`, uuid.NewString(), tenantA, storeA, outletA, uuid.NewString(), slotID, snapshot)
			return err
		},
	)

	if err := integrationdb.DownOneAtExactHeadForFixture(ctx, migratorDB, migrationDir, 38); !errors.Is(err, integrationdb.ErrFixtureRollbackBoundary) {
		t.Fatalf("wrong rollback boundary error=%v", err)
	}
	assertV2071TablesPresent(t, migratorDB, schema)
	if version, err := goose.GetDBVersionContext(ctx, migratorDB); err != nil || version != 39 {
		t.Fatalf("wrong-boundary rollback changed version=%d err=%v", version, err)
	}
	if err := integrationdb.DownOneAtExactHeadForFixture(ctx, migratorDB, migrationDir, 39); err != nil {
		t.Fatalf("goose down V2-071: %v", err)
	}
	assertV2071TablesAbsent(t, migratorDB, schema)
	if err := goose.UpTo(migratorDB, migrationDir, 39); err != nil {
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

	lockReady := make(chan struct{})
	releaseLock := make(chan struct{})
	lockHolderResult := make(chan error, 1)
	go func() {
		lockHolderResult <- coredb.WithTenant(
			ctx,
			runtimePool,
			request.tenantContext(),
			func(ctx context.Context, tx coredb.Tx) error {
				if err := lockOutletTx(ctx, tx, scope); err != nil {
					return err
				}
				close(lockReady)
				<-releaseLock
				return nil
			},
		)
	}()
	<-lockReady
	type materializeResult struct {
		slots []Slot
		err   error
	}
	materialized := make(chan materializeResult, 1)
	go func() {
		slots, err := store.MaterializeHorizon(ctx, request)
		materialized <- materializeResult{slots: slots, err: err}
	}()
	select {
	case result := <-materialized:
		close(releaseLock)
		<-lockHolderResult
		t.Fatalf(
			"materialization returned before configuration lock released: slots=%d err=%v",
			len(result.slots),
			result.err,
		)
	case <-time.After(150 * time.Millisecond):
	}
	close(releaseLock)
	if err := <-lockHolderResult; err != nil {
		t.Fatalf("hold configuration outlet lock: %v", err)
	}
	result := <-materialized
	if result.err != nil {
		t.Fatalf("materialize horizon after configuration lock: %v", result.err)
	}
	slots := result.slots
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

	bookingID := uuid.NewString()
	orderID := uuid.NewString()
	seedBooking(t, ctx, migratorDB, scope, bookingID, orderID, original)
	closed, err := store.CloseSlot(ctx, request, original.Snapshot.SlotID, 1)
	if err != nil {
		t.Fatalf("close slot: %v", err)
	}
	if closed.Snapshot.State != SlotClosed || closed.Snapshot.SlotVersion != 2 {
		t.Fatalf("closed slot = %#v, want closed version 2", closed)
	}
	if closed.BookedCount != 1 {
		t.Fatalf("closed booked count = %d, want preserved count 1", closed.BookedCount)
	}
	if !closed.Snapshot.StartsAt.Equal(original.Snapshot.StartsAt) ||
		!closed.Snapshot.EndsAt.Equal(original.Snapshot.EndsAt) {
		t.Fatal("closing a slot changed its frozen times")
	}
	if closed.Snapshot.CutoffAt.After(time.Now().Add(time.Second)) {
		t.Fatalf("closed cutoff %s is after database close time", closed.Snapshot.CutoffAt)
	}
	replayedClose, err := store.CloseSlot(ctx, request, original.Snapshot.SlotID, 1)
	if err != nil {
		t.Fatalf("stale close replay: %v", err)
	}
	if replayedClose.Snapshot.State != SlotClosed || replayedClose.Snapshot.SlotVersion != 2 {
		t.Fatalf("stale close replay = %#v, want closed version 2", replayedClose)
	}
	if replayedClose.BookedCount != 1 {
		t.Fatalf("replayed close booked count = %d, want preserved count 1", replayedClose.BookedCount)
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
	if closeSuccesses != 2 || closeConflicts != 0 {
		t.Fatalf(
			"concurrent closes successes=%d conflicts=%d, want 2/0",
			closeSuccesses,
			closeConflicts,
		)
	}

	booking, err := store.GetBookingSnapshot(ctx, request, orderID)
	if err != nil {
		t.Fatalf("get booking snapshot: %v", err)
	}
	if booking.BookingID != bookingID ||
		booking.Snapshot.SlotID != original.Snapshot.SlotID ||
		!booking.Snapshot.StartsAt.Equal(original.Snapshot.StartsAt) {
		t.Fatalf("booking snapshot = %#v, want immutable booked slot", booking)
	}
	assertMigratorTenantError(
		t,
		ctx,
		migratorDB,
		scope.TenantID,
		"23514",
		"fulfilment_window_booking_snapshot_immutable",
		func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `
				UPDATE fulfilment_window_booking
				   SET snapshot=jsonb_set(snapshot,'{capacity}','999'::jsonb)
				 WHERE booking_id=$1
			`, bookingID)
			return err
		},
	)
	otherScope := tenantscope.Scope{
		TenantID: scope.TenantID,
		StoreID:  uuid.NewString(),
		OutletID: uuid.NewString(),
	}
	seedOutlet(t, ctx, migratorDB, otherScope)
	sameTenantOtherOutletRequest := request
	sameTenantOtherOutletRequest.Scope = otherScope
	sameTenantOtherOutletRequest.RequestID = uuid.NewString()
	if _, err := store.GetSlot(
		ctx,
		sameTenantOtherOutletRequest,
		original.Snapshot.SlotID,
	); !errors.Is(err, ErrNotFound) {
		t.Fatalf("same-tenant cross-outlet slot read error = %v, want ErrNotFound", err)
	}
	otherScopeSlot, _ := seedScopedBookingFixture(
		t,
		ctx,
		migratorDB,
		otherScope,
		uuid.NewString(),
		original.Snapshot.StartsAt,
	)
	if _, err := store.GetSlot(
		ctx,
		request,
		otherScopeSlot.Snapshot.SlotID,
	); !errors.Is(err, ErrNotFound) {
		t.Fatalf("reverse same-tenant cross-outlet slot read error = %v, want ErrNotFound", err)
	}
	if got, err := store.GetSlot(
		ctx,
		sameTenantOtherOutletRequest,
		otherScopeSlot.Snapshot.SlotID,
	); err != nil || got.Snapshot.SlotID != otherScopeSlot.Snapshot.SlotID {
		t.Fatalf("own second-scope slot = %#v, error = %v", got, err)
	}
	if _, err := store.CloseSlot(
		ctx,
		sameTenantOtherOutletRequest,
		original.Snapshot.SlotID,
		original.Snapshot.SlotVersion,
	); !errors.Is(err, ErrNotFound) {
		t.Fatalf("same-tenant cross-outlet close error = %v, want ErrNotFound", err)
	}
	withTenantError(t, ctx, runtimePool, scope.TenantID, "23503", func(ctx context.Context, tx coredb.Tx) error {
		crossStartsAt := original.Snapshot.StartsAt.Add(4 * time.Hour)
		_, err := tx.Exec(ctx, `
			INSERT INTO fulfilment_window_slot (
				slot_id,tenant_id,store_id,outlet_id,template_id,template_version,
				local_service_date,starts_at,ends_at,mode,capacity,booked_count,
				cutoff_at,picking_release_at,state,version
			) VALUES ($1,$2,$3,$4,$5,1,$6,$7,$8,'delivery',2,0,$9,$10,'open',1)
		`, uuid.NewString(), scope.TenantID, otherScope.StoreID, otherScope.OutletID,
			original.TemplateID, crossStartsAt.In(mustKolkata(t)).Format(time.DateOnly),
			crossStartsAt, crossStartsAt.Add(2*time.Hour),
			crossStartsAt.Add(-time.Hour), crossStartsAt.Add(-time.Hour))
		return err
	})

	tenantBScope := tenantscope.Scope{
		TenantID: uuid.NewString(),
		StoreID:  scope.StoreID,
		OutletID: scope.OutletID,
	}
	seedOutlet(t, ctx, migratorDB, tenantBScope)
	tenantBSlot, tenantBBookingID := seedScopedBookingFixture(
		t,
		ctx,
		migratorDB,
		tenantBScope,
		orderID,
		original.Snapshot.StartsAt,
	)
	tenantBRequest := storeContext{
		Scope:     tenantBScope,
		RequestID: uuid.NewString(),
		ActorID:   "operator",
	}
	tenantBBooking, err := store.GetBookingSnapshot(ctx, tenantBRequest, orderID)
	if err != nil {
		t.Fatalf("get tenant B booking with shared identifiers: %v", err)
	}
	if tenantBBooking.BookingID != tenantBBookingID ||
		tenantBBooking.Snapshot.SlotID != tenantBSlot.Snapshot.SlotID {
		t.Fatalf("tenant B booking = %#v, want its own shared-order record", tenantBBooking)
	}
	tenantABooking, err := store.GetBookingSnapshot(ctx, request, orderID)
	if err != nil {
		t.Fatalf("re-read tenant A booking with shared order ID: %v", err)
	}
	if tenantABooking.BookingID != bookingID ||
		tenantABooking.Snapshot.SlotID != original.Snapshot.SlotID {
		t.Fatalf("tenant A booking = %#v, want its own shared-order record", tenantABooking)
	}
	if _, err := store.CloseSlot(
		ctx,
		tenantBRequest,
		original.Snapshot.SlotID,
		original.Snapshot.SlotVersion,
	); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant close error = %v, want ErrNotFound", err)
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
	migrationDir := stageV2071MigrationFixture(t)
	if err := goose.UpTo(migratorDB, migrationDir, 39); err != nil {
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

const v2071FixtureVersion = int64(39)

var v2071MigrationManifest = [...]string{
	"202606280001_v2_004_base_tables.sql",
	"202606280050_v2_050_api_versioning.sql",
	"202606290050_v2_050_observation_hll_window_fix.sql",
	"202606290051_v2_050_raw_compatibility_telemetry.sql",
	"202606290052_v2_050_raw_compatibility_telemetry_hash.sql",
	"202606290053_v2_026_auth_step_up_hardening.sql",
	"202606290054_v2_026_phone_risk_data.sql",
	"202606290055_v2_026_phone_digest_constraints.sql",
	"202606290056_v2_026_auth_step_up_production_guards.sql",
	"202606290057_v2_026_auth_security_event_audit.sql",
	"202606290058_v2_026_auth_security_event_safe_payload_repair.sql",
	"202606290059_v2_026_rate_limit_counters.sql",
	"202606300001_webhook_receipt_empty_event_raw_hash_unique.sql",
	"202606300002_v2_026_support_recovery_case_projection.sql",
	"202607020001_v2_026_route_registry_seed.sql",
	"202607021001_v2_004_audit_rls_invariant_repair.sql",
	"202607021002_v2_004_webhook_receipt_invariant_repair.sql",
	"202607021003_v2_004_idempotency_key_shape_repair.sql",
	"202607021004_v2_004_idempotency_cleanup_rls_repair.sql",
	"202607021005_v2_004_webhook_replay_rls_repair.sql",
	"202607021006_v2_004_platform_audit_denial_repair.sql",
	"202607021007_v2_004_compatibility_cursor_identity.sql",
	"202607050032_v2_032_source_truth_guardrail_event.sql",
	"202607090024_v2_024_catalog_core.sql",
	"202607100029_v2_029_uploads.sql",
	"202607100030_v2_029_api_namespaces.sql",
	"202607100031_v2_029_public_route_registry.sql",
	"202607100032_v2_029_internal_route_registry.sql",
	"202607110033_v2_033_import_parser.sql",
	"202607110034_v2_033_parse_route_seed.sql",
	"202607120029_v2_029_idempotency_response_bytes.sql",
	"202607130001_v2_029_variant_storage_reference.sql",
	"202607140029_v2_029_internal_route_registry.sql",
	"202607160033_v2_033_parse_worker.sql",
	"202607180029_v2_029_internal_route_registry.sql",
	"202607180030_v2_029_upload_maintenance.sql",
	"202607180031_v2_033_route_registry_seed.sql",
	"202607190050_v2_050_phase1_product_namespaces.sql",
	"202607200071_v2_071_fulfilment_windows.sql",
}

func stageV2071MigrationFixture(t *testing.T) string {
	t.Helper()
	sourceDir := filepath.Join("..", "..", "migrations")
	destinationDir := t.TempDir()
	for index, sourceName := range v2071MigrationManifest {
		parts := strings.SplitN(sourceName, "_", 2)
		if len(parts) != 2 {
			t.Fatalf("invalid migration manifest entry %s", sourceName)
		}
		contents, readErr := os.ReadFile(filepath.Join(sourceDir, sourceName))
		if readErr != nil {
			t.Fatalf("read migration %s: %v", sourceName, readErr)
		}
		name := fmt.Sprintf("%05d_%s", index+1, parts[1])
		if writeErr := os.WriteFile(filepath.Join(destinationDir, name), contents, 0o600); writeErr != nil {
			t.Fatalf("stage migration %s: %v", sourceName, writeErr)
		}
	}
	if len(v2071MigrationManifest) != int(v2071FixtureVersion) {
		t.Fatalf("manifest contains %d migrations, want %d", len(v2071MigrationManifest), v2071FixtureVersion)
	}
	return destinationDir
}

func TestV2071MigrationFixtureIsBounded(t *testing.T) {
	entries, err := os.ReadDir(stageV2071MigrationFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != int(v2071FixtureVersion) {
		t.Fatalf("fixture contains %d migrations, want %d", len(entries), v2071FixtureVersion)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), "v2_012") || strings.Contains(entry.Name(), "v2_068") {
			t.Fatalf("fixture contains forbidden migration %s", entry.Name())
		}
	}
	if got := entries[len(entries)-1].Name(); got != "00039_v2_071_fulfilment_windows.sql" {
		t.Fatalf("final fixture migration = %s", got)
	}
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
		UPDATE fulfilment_window_slot
		   SET booked_count=booked_count+1
		 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND slot_id=$4
		   AND booked_count < capacity
	`, scope.TenantID, scope.StoreID, scope.OutletID, slot.Snapshot.SlotID); err != nil {
		t.Fatalf("seed booked slot counter: %v", err)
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

func seedScopedBookingFixture(
	t *testing.T,
	ctx context.Context,
	migratorDB *sql.DB,
	scope tenantscope.Scope,
	orderID string,
	startsAt time.Time,
) (Slot, string) {
	t.Helper()
	templateID := uuid.NewString()
	slotID := uuid.NewString()
	bookingID := uuid.NewString()
	localStartsAt := startsAt.In(mustKolkata(t))
	serviceDate := localStartsAt.Format(time.DateOnly)
	localStartMinute := localStartsAt.Hour()*60 + localStartsAt.Minute()
	snapshot := WindowSnapshot{
		SlotID:           slotID,
		SlotVersion:      1,
		LocalServiceDate: serviceDate,
		StartsAt:         startsAt,
		EndsAt:           startsAt.Add(2 * time.Hour),
		Mode:             ModeDelivery,
		Capacity:         2,
		CutoffAt:         startsAt.Add(-time.Hour),
		PickingReleaseAt: startsAt.Add(-time.Hour),
		State:            SlotOpen,
		DisplayLabel:     displayLabel(startsAt, startsAt.Add(2*time.Hour)),
	}
	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal scoped booking snapshot: %v", err)
	}
	tx, err := migratorDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin scoped booking fixture: %v", err)
	}
	defer tx.Rollback() //nolint:errcheck -- fixture result is authoritative
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.tenant_id',$1,true)`, scope.TenantID); err != nil {
		t.Fatalf("set scoped booking tenant: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO fulfilment_window_template (
			template_id,tenant_id,store_id,outlet_id,version,mode,local_start_minute,
			capacity,preparation_lead_minutes,effective_from,state,audit_reference
		) VALUES ($1,$2,$3,$4,1,'delivery',$5,2,60,$6,'enabled',$7)
	`, templateID, scope.TenantID, scope.StoreID, scope.OutletID,
		localStartMinute, serviceDate, uuid.NewString()); err != nil {
		t.Fatalf("seed scoped template: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO fulfilment_window_slot (
			slot_id,tenant_id,store_id,outlet_id,template_id,template_version,
			local_service_date,starts_at,ends_at,mode,capacity,booked_count,
			cutoff_at,picking_release_at,state,version
		) VALUES ($1,$2,$3,$4,$5,1,$6,$7,$8,'delivery',2,1,$9,$10,'open',1)
	`, slotID, scope.TenantID, scope.StoreID, scope.OutletID, templateID,
		serviceDate, startsAt, startsAt.Add(2*time.Hour),
		startsAt.Add(-time.Hour), startsAt.Add(-time.Hour)); err != nil {
		t.Fatalf("seed scoped slot: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO fulfilment_window_booking (
			booking_id,tenant_id,store_id,outlet_id,order_id,slot_id,
			snapshot,state,version,booked_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,'active',1,statement_timestamp())
	`, bookingID, scope.TenantID, scope.StoreID, scope.OutletID,
		orderID, slotID, snapshotJSON); err != nil {
		t.Fatalf("seed scoped booking: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit scoped booking fixture: %v", err)
	}
	return Slot{
		TemplateID:      templateID,
		TemplateVersion: 1,
		BookedCount:     1,
		Snapshot:        snapshot,
	}, bookingID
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
	_ string,
	tenantID string,
	storeID string,
	outletID string,
	eventID string,
) {
	t.Helper()
	statements := []string{
		`UPDATE fulfilment_window_event SET reason_code='changed'
		  WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND event_id=$4`,
		`DELETE FROM fulfilment_window_event
		  WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND event_id=$4`,
	}
	for _, statement := range statements {
		assertMigratorTenantError(
			t,
			ctx,
			migratorDB,
			tenantID,
			"23514",
			"fulfilment_window_event_append_only",
			func(tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, statement, tenantID, storeID, outletID, eventID)
				return err
			},
		)
	}
}

func assertMigratorTenantError(
	t *testing.T,
	ctx context.Context,
	migratorDB *sql.DB,
	tenantID string,
	wantCode string,
	wantConstraint string,
	operation func(*sql.Tx) error,
) {
	t.Helper()
	tx, err := migratorDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin migrator tenant assertion: %v", err)
	}
	defer tx.Rollback() //nolint:errcheck -- assertion result is authoritative
	if _, err := tx.ExecContext(ctx, `SELECT set_config('app.tenant_id',$1,true)`, tenantID); err != nil {
		t.Fatalf("set migrator tenant context: %v", err)
	}
	err = operation(tx)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) ||
		pgErr.Code != wantCode ||
		pgErr.ConstraintName != wantConstraint {
		t.Fatalf(
			"migrator tenant error = %v, want %s/%s",
			err,
			wantCode,
			wantConstraint,
		)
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
