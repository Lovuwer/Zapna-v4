package picking

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	coredb "github.com/zapna/core/internal/db"
)

const (
	pickingMigrationVersion  = int64(202607200016)
	previousMigrationVersion = int64(202607190050)

	tenantA  = "11111111-1111-4111-8111-111111111111"
	tenantB  = "22222222-2222-4222-8222-222222222222"
	storeA   = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	storeB   = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	outletA  = "aaaaaaaa-1111-4111-8111-aaaaaaaaaaaa"
	outletA2 = "aaaaaaaa-2222-4222-8222-aaaaaaaaaaaa"
	outletB  = "bbbbbbbb-1111-4111-8111-bbbbbbbbbbbb"
	requestA = "33333333-3333-4333-8333-333333333333"
	pickerA  = "picker:11111111-1111-4111-8111-111111111111"
)

type postgresHarness struct {
	ctx   context.Context
	pool  *pgxpool.Pool
	sqlDB *sql.DB
}

type taskFixture struct {
	tenantID       string
	storeID        string
	outletID       string
	orderID        string
	taskID         string
	mode           string
	releaseAt      time.Time
	state          string
	assignedPicker *string
	version        int64
}

func TestPostgresMigration(t *testing.T) {
	h := newPostgresHarness(t)

	for _, table := range []string{"picking_task", "picking_task_event"} {
		var enabled, forced bool
		if err := h.pool.QueryRow(h.ctx, `
			SELECT relrowsecurity, relforcerowsecurity
			FROM pg_class
			WHERE oid = $1::regclass
		`, table).Scan(&enabled, &forced); err != nil {
			t.Fatalf("read %s RLS metadata: %v", table, err)
		}
		if !enabled || !forced {
			t.Fatalf("%s RLS enabled=%t forced=%t, want both true", table, enabled, forced)
		}
	}

	for name, want := range map[string]string{
		"picking_task_order_unique":                 "UNIQUE (tenant_id, order_id)",
		"picking_task_outlet_fkey":                  "FOREIGN KEY (tenant_id, store_id, outlet_id)",
		"picking_task_event_task_fkey":              "FOREIGN KEY (tenant_id, task_id)",
		"picking_task_event_result_sequence_unique": "UNIQUE (tenant_id, task_id, result_version, command_sequence)",
	} {
		var definition string
		if err := h.pool.QueryRow(h.ctx, `
			SELECT pg_get_constraintdef(oid)
			FROM pg_constraint
			WHERE conname = $1
		`, name).Scan(&definition); err != nil {
			t.Fatalf("read constraint %s: %v", name, err)
		}
		if !strings.Contains(definition, want) {
			t.Fatalf("constraint %s = %q, want fragment %q", name, definition, want)
		}
	}

	var indexDefinition string
	if err := h.pool.QueryRow(h.ctx, `
		SELECT indexdef
		FROM pg_indexes
		WHERE schemaname = 'public' AND indexname = 'picking_task_release_idx'
	`).Scan(&indexDefinition); err != nil {
		t.Fatalf("read release index: %v", err)
	}
	for _, column := range []string{
		"tenant_id", "store_id", "outlet_id", "state",
		"picking_release_at", "order_id",
	} {
		if !strings.Contains(indexDefinition, column) {
			t.Fatalf("release index %q is missing %s", indexDefinition, column)
		}
	}

	assertTableAbsent(t, h, "picking_line")
	assertTableAbsent(t, h, "picking_task_line")

	var orderForeignKeys int
	if err := h.pool.QueryRow(h.ctx, `
		SELECT count(*)
		FROM pg_constraint
		WHERE conrelid = 'picking_task'::regclass
		  AND contype = 'f'
		  AND pg_get_constraintdef(oid) LIKE '%order_id%'
	`).Scan(&orderForeignKeys); err != nil {
		t.Fatalf("inspect deferred order foreign key: %v", err)
	}
	if orderForeignKeys != 0 {
		t.Fatalf("picking_task order foreign keys = %d, want 0 until 202607210016", orderForeignKeys)
	}

	insertOutlet(t, h, tenantA, storeA, outletA)
	task := taskFixture{
		tenantID: tenantA, storeID: storeA, outletID: outletA,
		orderID: "10000000-0000-4000-8000-000000000091",
		taskID:  "20000000-0000-4000-8000-000000000091",
		mode:    "delivery", releaseAt: time.Now(), state: "available", version: 1,
	}
	insertTask(t, h, task)
	duplicateOrder := task
	duplicateOrder.taskID = "20000000-0000-4000-8000-000000000092"
	assertPostgresConstraint(
		t,
		tryInsertTask(h, duplicateOrder),
		"23505",
		"picking_task_order_unique",
	)
	wrongOutlet := task
	wrongOutlet.orderID = "10000000-0000-4000-8000-000000000093"
	wrongOutlet.taskID = "20000000-0000-4000-8000-000000000093"
	wrongOutlet.outletID = outletA2
	assertPostgresConstraint(
		t,
		tryInsertTask(h, wrongOutlet),
		"23503",
		"picking_task_outlet_fkey",
	)

	if err := goose.DownTo(h.sqlDB, migrationDir(), previousMigrationVersion); err != nil {
		t.Fatalf("migrate down V2-016 schema: %v", err)
	}
	assertTableAbsent(t, h, "picking_task_event")
	assertTableAbsent(t, h, "picking_task")

	if err := goose.UpTo(h.sqlDB, migrationDir(), pickingMigrationVersion); err != nil {
		t.Fatalf("migrate up V2-016 schema again: %v", err)
	}
	var tableCount int
	if err := h.pool.QueryRow(h.ctx, `
		SELECT count(*)
		FROM pg_class
		WHERE oid IN ('picking_task'::regclass, 'picking_task_event'::regclass)
	`).Scan(&tableCount); err != nil {
		t.Fatalf("read recreated task tables: %v", err)
	}
	if tableCount != 2 {
		t.Fatalf("recreated task table count = %d, want 2", tableCount)
	}
}

func TestPostgresRLS(t *testing.T) {
	h := newPostgresHarness(t)
	insertOutlet(t, h, tenantA, storeA, outletA)
	insertOutlet(t, h, tenantB, storeB, outletB)

	taskA := taskFixture{
		tenantID: tenantA, storeID: storeA, outletID: outletA,
		orderID: "10000000-0000-4000-8000-000000000001",
		taskID:  "20000000-0000-4000-8000-000000000001",
		mode:    "delivery", releaseAt: time.Now().Add(-time.Minute), state: "available", version: 1,
	}
	taskB := taskFixture{
		tenantID: tenantB, storeID: storeB, outletID: outletB,
		orderID: "10000000-0000-4000-8000-000000000002",
		taskID:  "20000000-0000-4000-8000-000000000002",
		mode:    "pickup", releaseAt: time.Now().Add(-time.Minute), state: "available", version: 1,
	}
	insertTask(t, h, taskA)
	insertTask(t, h, taskB)

	var count int
	if err := h.pool.QueryRow(h.ctx, "SELECT count(*) FROM picking_task").Scan(&count); err != nil {
		t.Fatalf("select tasks without tenant context: %v", err)
	}
	if count != 0 {
		t.Fatalf("tasks visible without tenant context = %d, want 0", count)
	}

	if err := withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM picking_task").Scan(&count)
	}); err != nil {
		t.Fatalf("select tenant A tasks: %v", err)
	}
	if count != 1 {
		t.Fatalf("tenant A task count = %d, want 1", count)
	}

	_, err := h.pool.Exec(h.ctx, `
		INSERT INTO picking_task (
			tenant_id, store_id, outlet_id, order_id, task_id, fulfilment_mode,
			picking_release_at, state, version
		)
		VALUES ($1, $2, $3, $4, $5, 'delivery', now(), 'available', 1)
	`, tenantA, storeA, outletA,
		"10000000-0000-4000-8000-000000000003",
		"20000000-0000-4000-8000-000000000003")
	assertPostgresErrorCode(t, err, "42501")

	_, err = h.pool.Exec(h.ctx, `
		INSERT INTO picking_task_event (
			tenant_id, task_id, event_id, event_type, command_sequence,
			actor_id, occurred_at, result_version, payload
		)
		VALUES ($1, $2, $3, 'picking.task.claimed', 1, $4, now(), 2, '{}'::jsonb)
	`, tenantA, taskA.taskID,
		"30000000-0000-4000-8000-000000000031", pickerA)
	assertPostgresErrorCode(t, err, "42501")

	err = withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO picking_task (
				tenant_id, store_id, outlet_id, order_id, task_id, fulfilment_mode,
				picking_release_at, state, version
			)
			VALUES ($1, $2, $3, $4, $5, 'delivery', now(), 'available', 1)
		`, tenantB, storeB, outletB,
			"10000000-0000-4000-8000-000000000004",
			"20000000-0000-4000-8000-000000000004")
		return err
	})
	assertPostgresErrorCode(t, err, "42501")

	err = withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO picking_task_event (
				tenant_id, task_id, event_id, event_type, command_sequence,
				actor_id, occurred_at, result_version, payload
			)
			VALUES ($1, $2, $3, 'picking.task.claimed', 1, $4, now(), 2, '{}'::jsonb)
		`, tenantB, taskB.taskID,
			"30000000-0000-4000-8000-000000000032", pickerA)
		return err
	})
	assertPostgresErrorCode(t, err, "42501")

	if err := withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO picking_task_event (
				tenant_id, task_id, event_id, event_type, command_sequence,
				actor_id, occurred_at, result_version, payload
			)
			VALUES ($1, $2, $3, 'picking.task.claimed', 1, $4, now(), 2,
				'{"fulfilment_mode":"delivery"}'::jsonb)
		`, tenantA, taskA.taskID,
			"30000000-0000-4000-8000-000000000001", pickerA)
		return err
	}); err != nil {
		t.Fatalf("insert task event: %v", err)
	}

	if err := h.pool.QueryRow(h.ctx, "SELECT count(*) FROM picking_task_event").Scan(&count); err != nil {
		t.Fatalf("select events without tenant context: %v", err)
	}
	if count != 0 {
		t.Fatalf("events visible without tenant context = %d, want 0", count)
	}
	if err := withTenant(h, tenantB, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM picking_task_event").Scan(&count)
	}); err != nil {
		t.Fatalf("select tenant A event as tenant B: %v", err)
	}
	if count != 0 {
		t.Fatalf("tenant A events visible to tenant B = %d, want 0", count)
	}
	if err := withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM picking_task_event").Scan(&count)
	}); err != nil {
		t.Fatalf("select tenant A events: %v", err)
	}
	if count != 1 {
		t.Fatalf("tenant A event count = %d, want 1", count)
	}

	for _, mutation := range []struct {
		name      string
		statement string
	}{
		{
			name:      "update",
			statement: "UPDATE picking_task_event SET actor_id = 'picker:other' WHERE tenant_id = $1 AND event_id = $2",
		},
		{
			name:      "delete",
			statement: "DELETE FROM picking_task_event WHERE tenant_id = $1 AND event_id = $2",
		},
	} {
		err := withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
			_, err := tx.Exec(ctx, mutation.statement, tenantA,
				"30000000-0000-4000-8000-000000000001")
			return err
		})
		t.Run("append-only "+mutation.name, func(t *testing.T) {
			assertPostgresConstraint(
				t,
				err,
				"23514",
				"picking_task_event_append_only",
			)
		})
	}

	var publicMutationGrants int
	if err := h.pool.QueryRow(h.ctx, `
		SELECT count(*)
		FROM information_schema.role_table_grants
		WHERE table_schema = 'public'
		  AND table_name = 'picking_task_event'
		  AND grantee = 'PUBLIC'
		  AND privilege_type IN ('UPDATE', 'DELETE')
	`).Scan(&publicMutationGrants); err != nil {
		t.Fatalf("read event grants: %v", err)
	}
	if publicMutationGrants != 0 {
		t.Fatalf("PUBLIC event mutation grants = %d, want 0", publicMutationGrants)
	}
}

func TestPostgresReleaseQuery(t *testing.T) {
	h := newPostgresHarness(t)
	insertOutlet(t, h, tenantA, storeA, outletA)
	insertOutlet(t, h, tenantA, storeA, outletA2)
	insertOutlet(t, h, tenantB, storeB, outletB)

	now := time.Now().UTC().Truncate(time.Microsecond)
	fixtures := []taskFixture{
		{tenantA, storeA, outletA, "10000000-0000-4000-8000-000000000003", "20000000-0000-4000-8000-000000000003", "pickup", now.Add(-time.Minute), "available", nil, 1},
		{tenantA, storeA, outletA, "10000000-0000-4000-8000-000000000002", "20000000-0000-4000-8000-000000000002", "delivery", now.Add(-2 * time.Minute), "available", nil, 1},
		{tenantA, storeA, outletA, "10000000-0000-4000-8000-000000000001", "20000000-0000-4000-8000-000000000001", "delivery", now.Add(-2 * time.Minute), "available", nil, 1},
		{tenantA, storeA, outletA, "10000000-0000-4000-8000-000000000004", "20000000-0000-4000-8000-000000000004", "delivery", now.Add(time.Minute), "available", nil, 1},
		{tenantA, storeA, outletA2, "10000000-0000-4000-8000-000000000005", "20000000-0000-4000-8000-000000000005", "delivery", now.Add(-time.Minute), "available", nil, 1},
		{tenantB, storeB, outletB, "10000000-0000-4000-8000-000000000006", "20000000-0000-4000-8000-000000000006", "delivery", now.Add(-time.Minute), "available", nil, 1},
	}
	for _, fixture := range fixtures {
		insertTask(t, h, fixture)
	}

	var taskIDs []string
	if err := withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT task_id::text
			FROM picking_task
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
			  AND state = 'available' AND picking_release_at <= $4
			ORDER BY picking_release_at ASC, order_id ASC
		`, tenantA, storeA, outletA, now)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var taskID string
			if err := rows.Scan(&taskID); err != nil {
				return err
			}
			taskIDs = append(taskIDs, taskID)
		}
		return rows.Err()
	}); err != nil {
		t.Fatalf("query released picking tasks: %v", err)
	}

	want := []string{
		"20000000-0000-4000-8000-000000000001",
		"20000000-0000-4000-8000-000000000002",
		"20000000-0000-4000-8000-000000000003",
	}
	if strings.Join(taskIDs, ",") != strings.Join(want, ",") {
		t.Fatalf("released task order = %v, want %v", taskIDs, want)
	}
}

func TestPostgresClaim(t *testing.T) {
	h := newPostgresHarness(t)
	insertOutlet(t, h, tenantA, storeA, outletA)
	insertOutlet(t, h, tenantA, storeA, outletA2)

	now := time.Now().UTC().Truncate(time.Microsecond)
	task := taskFixture{
		tenantID: tenantA, storeID: storeA, outletID: outletA,
		orderID: "10000000-0000-4000-8000-000000000010",
		taskID:  "20000000-0000-4000-8000-000000000010",
		mode:    "delivery", releaseAt: now.Add(-time.Minute), state: "available", version: 7,
	}
	insertTask(t, h, task)

	conn1, err := h.pool.Acquire(h.ctx)
	if err != nil {
		t.Fatalf("acquire first claim connection: %v", err)
	}
	defer conn1.Release()
	conn2, err := h.pool.Acquire(h.ctx)
	if err != nil {
		t.Fatalf("acquire second claim connection: %v", err)
	}
	defer conn2.Release()

	tx1, err := conn1.Begin(h.ctx)
	if err != nil {
		t.Fatalf("begin first claim: %v", err)
	}
	defer rollbackClaimTransaction(t, tx1)
	tx2, err := conn2.Begin(h.ctx)
	if err != nil {
		t.Fatalf("begin second claim: %v", err)
	}
	defer rollbackClaimTransaction(t, tx2)
	setTenantContext(t, h.ctx, tx1, tenantA)
	setTenantContext(t, h.ctx, tx2, tenantA)

	version, err := claimTask(h.ctx, tx1, task, pickerA, now, 7)
	if err != nil {
		t.Fatalf("first claim: %v", err)
	}
	if version != 8 {
		t.Fatalf("first claim result version = %d, want 8", version)
	}
	insertClaimEvents(t, h.ctx, tx1, task, pickerA, now, version)

	var secondPID int
	if err := tx2.QueryRow(h.ctx, "SELECT pg_backend_pid()").Scan(&secondPID); err != nil {
		t.Fatalf("read second claim backend PID: %v", err)
	}
	secondClaimCtx, cancelSecondClaim := context.WithTimeout(h.ctx, 5*time.Second)
	defer cancelSecondClaim()
	secondResult := make(chan error, 1)
	go func() {
		_, claimErr := claimTask(secondClaimCtx, tx2, task, "picker:second", now, 7)
		secondResult <- claimErr
	}()
	if err := waitForRowLock(secondClaimCtx, h, secondPID); err != nil {
		cancelSecondClaim()
		drainClaimResult(secondResult)
		t.Fatalf("observe losing claim row lock: %v", err)
	}

	commitCtx, cancelCommit := context.WithTimeout(h.ctx, 2*time.Second)
	err = tx1.Commit(commitCtx)
	cancelCommit()
	if err != nil {
		t.Fatalf("commit first claim: %v", err)
	}
	var loserErr error
	select {
	case loserErr = <-secondResult:
	case <-secondClaimCtx.Done():
		cancelSecondClaim()
		drainClaimResult(secondResult)
		t.Fatalf("losing claim result: %v", secondClaimCtx.Err())
	}
	cancelSecondClaim()
	assertPostgresProblem(t, loserErr, ProblemClaimConflict)
	rollbackClaimTransaction(t, tx2)

	if err := withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		var state, assigned string
		var storedVersion int64
		if err := tx.QueryRow(ctx, `
			SELECT state, assigned_picker_id, version
			FROM picking_task
			WHERE tenant_id = $1 AND task_id = $2
		`, tenantA, task.taskID).Scan(&state, &assigned, &storedVersion); err != nil {
			return err
		}
		if state != "picking" || assigned != pickerA || storedVersion != 8 {
			return fmt.Errorf("stored claim = state %q picker %q version %d", state, assigned, storedVersion)
		}
		rows, err := tx.Query(ctx, `
			SELECT event_type, command_sequence, result_version
			FROM picking_task_event
			WHERE tenant_id = $1 AND task_id = $2
			ORDER BY command_sequence
		`, tenantA, task.taskID)
		if err != nil {
			return err
		}
		defer rows.Close()
		var got []string
		for rows.Next() {
			var eventType string
			var sequence int
			var resultVersion int64
			if err := rows.Scan(&eventType, &sequence, &resultVersion); err != nil {
				return err
			}
			got = append(got, fmt.Sprintf("%s:%d:%d", eventType, sequence, resultVersion))
		}
		if err := rows.Err(); err != nil {
			return err
		}
		want := []string{"picking.task.claimed:1:8", "picking.task.started:2:8"}
		if strings.Join(got, ",") != strings.Join(want, ",") {
			return fmt.Errorf("claim events = %v, want %v", got, want)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify claimed task: %v", err)
	}

	future := taskFixture{
		tenantID: tenantA, storeID: storeA, outletID: outletA,
		orderID: "10000000-0000-4000-8000-000000000011",
		taskID:  "20000000-0000-4000-8000-000000000011",
		mode:    "pickup", releaseAt: now.Add(time.Minute), state: "available", version: 1,
	}
	insertTask(t, h, future)
	assertClaimProblem(t, h, tenantA, future, pickerA, now, 1, ProblemReleaseNotReached)
	assertClaimProblem(t, h, tenantA, future, pickerA, now.Add(2*time.Minute), 2, ProblemObjectVersionConflict)

	wrongOutlet := future
	wrongOutlet.outletID = outletA2
	assertClaimProblem(t, h, tenantA, wrongOutlet, pickerA, now.Add(2*time.Minute), 1, ProblemObjectNotFound)
	assertClaimProblem(t, h, tenantB, future, pickerA, now.Add(2*time.Minute), 1, ProblemObjectNotFound)
}

func TestPostgresEventIntegrity(t *testing.T) {
	h := newPostgresHarness(t)
	insertOutlet(t, h, tenantA, storeA, outletA)

	task1 := taskFixture{
		tenantID: tenantA, storeID: storeA, outletID: outletA,
		orderID: "10000000-0000-4000-8000-000000000021",
		taskID:  "20000000-0000-4000-8000-000000000021",
		mode:    "delivery", releaseAt: time.Now().Add(-time.Minute), state: "picking",
		assignedPicker: stringPointer(pickerA), version: 2,
	}
	task2 := task1
	task2.orderID = "10000000-0000-4000-8000-000000000022"
	task2.taskID = "20000000-0000-4000-8000-000000000022"
	insertTask(t, h, task1)
	insertTask(t, h, task2)

	validEventID := "30000000-0000-4000-8000-000000000021"
	if err := insertEvent(h, tenantA, task1.taskID, validEventID,
		"picking.task.claimed", 1, 2, `{"fulfilment_mode":"delivery"}`); err != nil {
		t.Fatalf("append valid event: %v", err)
	}

	truncateErr := withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, "TRUNCATE picking_task_event")
		return err
	})
	assertPostgresConstraint(
		t,
		truncateErr,
		"23514",
		"picking_task_event_append_only",
	)
	var eventCount int
	if err := withTenant(h, tenantA, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM picking_task_event
			WHERE tenant_id = $1 AND event_id = $2
		`, tenantA, validEventID).Scan(&eventCount)
	}); err != nil {
		t.Fatalf("read event after rejected TRUNCATE: %v", err)
	}
	if eventCount != 1 {
		t.Fatalf("event count after rejected TRUNCATE = %d, want 1", eventCount)
	}

	tests := []struct {
		name               string
		taskID             string
		eventID            string
		eventType          string
		sequence           int
		version            int64
		payload            string
		expectedSQLState   string
		expectedConstraint string
	}{
		{
			name: "orphan task", taskID: "20000000-0000-4000-8000-000000000099",
			eventID:   "30000000-0000-4000-8000-000000000022",
			eventType: "picking.task.claimed", sequence: 1, version: 2, payload: `{}`,
			expectedSQLState: "23503", expectedConstraint: "picking_task_event_task_fkey",
		},
		{
			name: "event id moved to another task", taskID: task2.taskID,
			eventID: validEventID, eventType: "picking.task.claimed", sequence: 1, version: 2, payload: `{}`,
			expectedSQLState: "23505", expectedConstraint: "picking_task_event_primary_key",
		},
		{
			name: "duplicate result sequence", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000023",
			eventType: "picking.task.claimed", sequence: 1, version: 2, payload: `{}`,
			expectedSQLState: "23505", expectedConstraint: "picking_task_event_result_sequence_unique",
		},
		{
			name: "unknown event type", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000024",
			eventType: "picking.task.reassigned", sequence: 1, version: 3, payload: `{}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_type_sequence_check",
		},
		{
			name: "unbounded payload", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000025",
			eventType: "picking.task.cancelled", sequence: 1, version: 3,
			payload:          `{"fulfilment_mode":"` + strings.Repeat("d", 300) + `"}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_payload_size_check",
		},
		{
			name: "phone smuggled as reason code", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000030",
			eventType: "picking.task.cancelled", sequence: 1, version: 3,
			payload:          `{"reason_code":"919876543210"}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_payload_keys_check",
		},
		{
			name: "otp smuggled as reason code", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000031",
			eventType: "picking.task.cancelled", sequence: 1, version: 3,
			payload:          `{"reason_code":"123456"}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_payload_keys_check",
		},
		{
			name: "payment id smuggled as reason code", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000032",
			eventType: "picking.task.cancelled", sequence: 1, version: 3,
			payload:          `{"reason_code":"pay_abc123"}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_payload_keys_check",
		},
		{
			name: "device token smuggled as reason code", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000033",
			eventType: "picking.task.cancelled", sequence: 1, version: 3,
			payload:          `{"reason_code":"fake-fcm-token"}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_payload_keys_check",
		},
		{
			name: "raw phone rejected", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000026",
			eventType: "picking.task.cancelled", sequence: 1, version: 3,
			payload:          `{"phone":"+919876543210"}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_payload_keys_check",
		},
		{
			name: "raw address rejected", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000027",
			eventType: "picking.task.cancelled", sequence: 1, version: 3,
			payload:          `{"address":"12 MG Road Bengaluru"}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_payload_keys_check",
		},
		{
			name: "raw otp rejected", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000028",
			eventType: "picking.task.cancelled", sequence: 1, version: 3,
			payload:          `{"otp":"123456"}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_payload_keys_check",
		},
		{
			name: "raw device token rejected", taskID: task1.taskID,
			eventID:   "30000000-0000-4000-8000-000000000029",
			eventType: "picking.task.cancelled", sequence: 1, version: 3,
			payload:          `{"device_token":"fake-fcm-token"}`,
			expectedSQLState: "23514", expectedConstraint: "picking_task_event_payload_keys_check",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := insertEvent(h, tenantA, test.taskID, test.eventID,
				test.eventType, test.sequence, test.version, test.payload)
			assertPostgresConstraint(
				t,
				err,
				test.expectedSQLState,
				test.expectedConstraint,
			)
		})
	}
}

func newPostgresHarness(t *testing.T) *postgresHarness {
	t.Helper()
	adminDSN := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if strings.TrimSpace(adminDSN) == "" {
		if runFlag := flag.Lookup("test.run"); runFlag != nil &&
			strings.Contains(runFlag.Value.String(), "TestPostgres") {
			t.Fatalf("ZAPNA_TEST_DATABASE_URL is required for %s", t.Name())
		}
		t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	adminConfig, err := pgxpool.ParseConfig(adminDSN)
	if err != nil {
		t.Fatalf("parse integration database configuration: %v", err)
	}
	suffix := randomHex(t, 6)
	roleName := "v2016_role_" + suffix
	databaseName := "v2016_db_" + suffix
	rolePassword := randomHex(t, 32)
	adminPool, err := pgxpool.NewWithConfig(ctx, adminConfig)
	if err != nil {
		t.Fatalf("connect integration database administrator: %v", err)
	}

	var pool *pgxpool.Pool
	var sqlDB *sql.DB
	roleCreated := false
	databaseCreated := false
	t.Cleanup(func() {
		if sqlDB != nil {
			if err := sqlDB.Close(); err != nil {
				t.Errorf("close migration database: %v", err)
			}
		}
		if pool != nil {
			pool.Close()
		}
		if databaseCreated {
			cleanupAdminExec(t, adminPool, "terminate integration database backends", `
				SELECT pg_terminate_backend(pid)
				FROM pg_stat_activity
				WHERE datname = $1 AND pid <> pg_backend_pid()
			`, databaseName)
			cleanupAdminExec(t, adminPool, "drop integration database",
				"DROP DATABASE "+quoteIdentifier(databaseName))
		}
		if roleCreated {
			cleanupAdminExec(t, adminPool, "drop integration role",
				"DROP ROLE "+quoteIdentifier(roleName))
		}
		adminPool.Close()
	})

	if _, err := adminPool.Exec(ctx,
		"CREATE ROLE "+quoteIdentifier(roleName)+
			" LOGIN NOSUPERUSER NOBYPASSRLS PASSWORD "+quoteLiteral(rolePassword)); err != nil {
		t.Fatalf("create integration role: %v", err)
	}
	roleCreated = true
	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+quoteIdentifier(databaseName)+" OWNER "+quoteIdentifier(roleName)); err != nil {
		t.Fatalf("create integration database: %v", err)
	}
	databaseCreated = true

	appConfig, err := pgxpool.ParseConfig(adminDSN)
	if err != nil {
		t.Fatalf("parse application database configuration: %v", err)
	}
	appConfig.ConnConfig.Database = databaseName
	appConfig.ConnConfig.User = roleName
	appConfig.ConnConfig.Password = rolePassword
	pool, err = pgxpool.NewWithConfig(ctx, appConfig)
	if err != nil {
		t.Fatalf("connect integration application role: %v", err)
	}
	sqlDB = stdlib.OpenDB(*appConfig.ConnConfig)
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set Goose dialect: %v", err)
	}
	if err := goose.Up(sqlDB, migrationDir()); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	var superuser, bypassRLS bool
	if err := pool.QueryRow(ctx, `
		SELECT rolsuper, rolbypassrls
		FROM pg_roles
		WHERE rolname = current_user
	`).Scan(&superuser, &bypassRLS); err != nil {
		t.Fatalf("inspect integration application role: %v", err)
	}
	if superuser || bypassRLS {
		t.Fatalf("integration role superuser=%t bypassrls=%t, want both false", superuser, bypassRLS)
	}
	var hasPassword bool
	if err := adminPool.QueryRow(ctx, `
		SELECT rolpassword IS NOT NULL
		FROM pg_authid
		WHERE rolname = $1
	`, roleName).Scan(&hasPassword); err != nil {
		t.Fatalf("inspect integration role password state: %v", err)
	}
	if !hasPassword {
		t.Fatal("integration application role has no password")
	}
	return &postgresHarness{ctx: ctx, pool: pool, sqlDB: sqlDB}
}

func migrationDir() string {
	return filepath.Join("..", "..", "migrations")
}

func randomHex(t *testing.T, byteCount int) string {
	t.Helper()
	value := make([]byte, byteCount)
	if _, err := rand.Read(value); err != nil {
		t.Fatalf("generate integration identifier: %v", err)
	}
	return hex.EncodeToString(value)
}

func quoteIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

func quoteLiteral(value string) string {
	return `'` + strings.ReplaceAll(value, `'`, `''`) + `'`
}

func cleanupAdminExec(
	t *testing.T,
	adminPool *pgxpool.Pool,
	action string,
	statement string,
	args ...any,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := adminPool.Exec(ctx, statement, args...); err != nil {
		t.Errorf("%s: %v", action, err)
	}
}

func withTenant(h *postgresHarness, tenantID string, fn func(context.Context, coredb.Tx) error) error {
	return coredb.WithTenant(h.ctx, h.pool, coredb.TenantContext{
		TenantID:  tenantID,
		RequestID: requestA,
		ActorID:   pickerA,
	}, fn)
}

func insertOutlet(t *testing.T, h *postgresHarness, tenantID, storeID, outletID string) {
	t.Helper()
	if err := withTenant(h, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status)
			VALUES ($1, $2, 'Integration store', 'active')
			ON CONFLICT (tenant_id, store_id) DO NOTHING
		`, tenantID, storeID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status)
			VALUES ($1, $2, $3, 'Integration outlet', 'active')
		`, tenantID, storeID, outletID)
		return err
	}); err != nil {
		t.Fatalf("insert outlet fixture: %v", err)
	}
}

func insertTask(t *testing.T, h *postgresHarness, task taskFixture) {
	t.Helper()
	if err := tryInsertTask(h, task); err != nil {
		t.Fatalf("insert task fixture: %v", err)
	}
}

func tryInsertTask(h *postgresHarness, task taskFixture) error {
	return withTenant(h, task.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO picking_task (
				tenant_id, store_id, outlet_id, order_id, task_id, fulfilment_mode,
				picking_release_at, state, assigned_picker_id, version
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`, task.tenantID, task.storeID, task.outletID, task.orderID, task.taskID,
			task.mode, task.releaseAt, task.state, task.assignedPicker, task.version)
		return err
	})
}

func insertEvent(
	h *postgresHarness,
	tenantID, taskID, eventID, eventType string,
	sequence int,
	version int64,
	payload string,
) error {
	return withTenant(h, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO picking_task_event (
				tenant_id, task_id, event_id, event_type, command_sequence,
				actor_id, occurred_at, result_version, payload
			)
			VALUES ($1, $2, $3, $4, $5, $6, now(), $7, $8::jsonb)
		`, tenantID, taskID, eventID, eventType, sequence, pickerA, version, payload)
		return err
	})
}

func assertTableAbsent(t *testing.T, h *postgresHarness, table string) {
	t.Helper()
	var exists bool
	if err := h.pool.QueryRow(h.ctx, "SELECT to_regclass($1) IS NOT NULL", table).Scan(&exists); err != nil {
		t.Fatalf("inspect table %s: %v", table, err)
	}
	if exists {
		t.Fatalf("table %s exists, want absent", table)
	}
}

func setTenantContext(t *testing.T, ctx context.Context, tx pgx.Tx, tenantID string) {
	t.Helper()
	for name, value := range map[string]string{
		"app.tenant_id":  tenantID,
		"app.request_id": requestA,
		"app.actor_id":   pickerA,
	} {
		if _, err := tx.Exec(ctx, "SELECT set_config($1, $2, true)", name, value); err != nil {
			t.Fatalf("set %s for claim transaction: %v", name, err)
		}
	}
}

func claimTask(
	ctx context.Context,
	tx pgx.Tx,
	task taskFixture,
	pickerID string,
	now time.Time,
	expectedVersion int64,
) (int64, error) {
	var resultVersion int64
	err := tx.QueryRow(ctx, `
		UPDATE picking_task
		SET state = 'picking', assigned_picker_id = $1, version = version + 1
		WHERE tenant_id = $2 AND store_id = $3 AND outlet_id = $4 AND task_id = $5
		  AND state = 'available' AND assigned_picker_id IS NULL
		  AND picking_release_at <= $6 AND version = $7
		RETURNING version
	`, pickerID, task.tenantID, task.storeID, task.outletID, task.taskID,
		now, expectedVersion).Scan(&resultVersion)
	if err == nil {
		return resultVersion, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	var state string
	var assigned sql.NullString
	var releaseAt time.Time
	var version int64
	err = tx.QueryRow(ctx, `
		SELECT state, assigned_picker_id, picking_release_at, version
		FROM picking_task
		WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3 AND task_id = $4
	`, task.tenantID, task.storeID, task.outletID, task.taskID).
		Scan(&state, &assigned, &releaseAt, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, newProblem(ProblemObjectNotFound)
	}
	if err != nil {
		return 0, err
	}
	if state != "available" || assigned.Valid {
		return 0, newProblem(ProblemClaimConflict)
	}
	if releaseAt.After(now) {
		return 0, newProblem(ProblemReleaseNotReached)
	}
	if version != expectedVersion {
		return 0, newProblem(ProblemObjectVersionConflict)
	}
	return 0, newProblem(ProblemClaimConflict)
}

func insertClaimEvents(
	t *testing.T,
	ctx context.Context,
	tx pgx.Tx,
	task taskFixture,
	pickerID string,
	occurredAt time.Time,
	resultVersion int64,
) {
	t.Helper()
	events := []struct {
		id        string
		eventType string
		sequence  int
	}{
		{"30000000-0000-4000-8000-000000000010", "picking.task.claimed", 1},
		{"30000000-0000-4000-8000-000000000011", "picking.task.started", 2},
	}
	for _, event := range events {
		if _, err := tx.Exec(ctx, `
			INSERT INTO picking_task_event (
				tenant_id, task_id, event_id, event_type, command_sequence,
				actor_id, occurred_at, result_version, payload
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
				'{"fulfilment_mode":"delivery"}'::jsonb)
		`, task.tenantID, task.taskID, event.id, event.eventType,
			event.sequence, pickerID, occurredAt, resultVersion); err != nil {
			t.Fatalf("insert %s event: %v", event.eventType, err)
		}
	}
}

func waitForRowLock(ctx context.Context, h *postgresHarness, backendPID int) error {
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waitEventType sql.NullString
		if err := h.pool.QueryRow(ctx, `
			SELECT wait_event_type
			FROM pg_stat_activity
			WHERE pid = $1
		`, backendPID).Scan(&waitEventType); err != nil {
			return err
		}
		if waitEventType.Valid && waitEventType.String == "Lock" {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func drainClaimResult(result <-chan error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	select {
	case <-result:
	case <-ctx.Done():
	}
}

func rollbackClaimTransaction(t *testing.T, tx pgx.Tx) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		t.Errorf("rollback claim transaction: %v", err)
	}
}

func assertClaimProblem(
	t *testing.T,
	h *postgresHarness,
	tenantID string,
	task taskFixture,
	pickerID string,
	now time.Time,
	expectedVersion int64,
	code ProblemCode,
) {
	t.Helper()
	err := withTenant(h, tenantID, func(ctx context.Context, tx coredb.Tx) error {
		pgxTx, ok := tx.(pgx.Tx)
		if !ok {
			return fmt.Errorf("tenant transaction type %T is not pgx.Tx", tx)
		}
		_, err := claimTask(ctx, pgxTx, task, pickerID, now, expectedVersion)
		return err
	})
	assertPostgresProblem(t, err, code)
}

func assertPostgresProblem(t *testing.T, err error, code ProblemCode) {
	t.Helper()
	var problem Problem
	if !errors.As(err, &problem) {
		t.Fatalf("error = %v, want picking problem %s", err, code)
	}
	if problem.Code != code {
		t.Fatalf("problem code = %s, want %s", problem.Code, code)
	}
}

func assertPostgresErrorCode(t *testing.T, err error, code string) {
	t.Helper()
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		t.Fatalf("error = %v, want PostgreSQL code %s", err, code)
	}
	if postgresError.Code != code {
		t.Fatalf("PostgreSQL code = %s, want %s", postgresError.Code, code)
	}
}

func assertPostgresConstraint(t *testing.T, err error, code, constraint string) {
	t.Helper()
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		t.Fatalf(
			"error = %v, want PostgreSQL code %s constraint %s",
			err,
			code,
			constraint,
		)
	}
	if postgresError.Code != code || postgresError.ConstraintName != constraint {
		t.Fatalf(
			"PostgreSQL invariant = code %s constraint %s, want code %s constraint %s",
			postgresError.Code,
			postgresError.ConstraintName,
			code,
			constraint,
		)
	}
}

func stringPointer(value string) *string {
	return &value
}
