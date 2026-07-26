//go:build integration

package commercialconfig

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
)

var errCommercialLockTestRollback = errors.New("force commercial lock test rollback")

func TestCommercialScopeLockIntegration(t *testing.T) {
	_, pool := openCommercialIntegrationFixture(t, "v2039-lock")

	t.Run("same_scope_waits_then_commit_releases", func(t *testing.T) {
		assertSameScopeLockRelease(t, pool, nil)
	})
	t.Run("same_scope_waits_then_rollback_releases", func(t *testing.T) {
		assertSameScopeLockRelease(t, pool, errCommercialLockTestRollback)
	})
	t.Run("different_scopes_progress_independently", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		firstRelease := make(chan error, 1)
		first := startCommercialLockAttempt(ctx, pool, newCommercialIntegrationScope(), firstRelease)
		receiveCommercialLock(t, ctx, first.pid, "first backend PID")
		receiveCommercialLock(t, ctx, first.acquired, "first lock")

		secondRelease := make(chan error, 1)
		secondRelease <- nil
		secondScope := newCommercialIntegrationScope()
		second := startCommercialLockAttempt(ctx, pool, secondScope, secondRelease)
		receiveCommercialLock(t, ctx, second.pid, "second backend PID")
		receiveCommercialLock(t, ctx, second.acquired, "different-scope lock")
		if err := receiveCommercialLock(t, ctx, second.done, "different-scope completion"); err != nil {
			t.Fatalf("different-scope lock: %v", err)
		}

		firstRelease <- nil
		if err := receiveCommercialLock(t, ctx, first.done, "first completion"); err != nil {
			t.Fatalf("first lock: %v", err)
		}
	})
}

func assertSameScopeLockRelease(t *testing.T, pool *pgxpool.Pool, releaseErr error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	scope := newCommercialIntegrationScope()
	firstRelease := make(chan error, 1)
	first := startCommercialLockAttempt(ctx, pool, scope, firstRelease)
	firstPID := receiveCommercialLock(t, ctx, first.pid, "first backend PID")
	receiveCommercialLock(t, ctx, first.acquired, "first lock")

	secondRelease := make(chan error, 1)
	secondRelease <- nil
	second := startCommercialLockAttempt(ctx, pool, scope, secondRelease)
	secondPID := receiveCommercialLock(t, ctx, second.pid, "second backend PID")
	waitForCommercialAdvisoryWaiter(t, ctx, pool, secondPID, firstPID)
	select {
	case <-second.acquired:
		t.Fatal("same-scope lock completed before the first transaction ended")
	default:
	}

	firstRelease <- releaseErr
	firstErr := receiveCommercialLock(t, ctx, first.done, "first completion")
	if !errors.Is(firstErr, releaseErr) {
		t.Fatalf("first transaction error = %v, want %v", firstErr, releaseErr)
	}
	receiveCommercialLock(t, ctx, second.acquired, "second lock after release")
	if err := receiveCommercialLock(t, ctx, second.done, "second completion"); err != nil {
		t.Fatalf("second transaction: %v", err)
	}
}

type commercialLockAttempt struct {
	pid      <-chan int32
	acquired <-chan struct{}
	done     <-chan error
}

func startCommercialLockAttempt(
	ctx context.Context,
	pool *pgxpool.Pool,
	scope tenantscope.Scope,
	release <-chan error,
) commercialLockAttempt {
	pid := make(chan int32, 1)
	acquired := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- db.WithTenant(ctx, pool, db.TenantContext{
			TenantID:  scope.TenantID,
			RequestID: uuid.NewString(),
			ActorID:   "v2-039-lock-test",
		}, func(ctx context.Context, tx db.Tx) error {
			var backendPID int32
			if err := tx.QueryRow(ctx, `SELECT pg_catalog.pg_backend_pid()`).Scan(&backendPID); err != nil {
				return err
			}
			pid <- backendPID
			if err := LockScope(ctx, tx, scope); err != nil {
				return err
			}
			close(acquired)
			select {
			case err := <-release:
				return err
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	return commercialLockAttempt{pid: pid, acquired: acquired, done: done}
}

func waitForCommercialAdvisoryWaiter(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	waiterPID int32,
	holderPID int32,
) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiting bool
		err := pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM pg_catalog.pg_locks AS waiter
				JOIN pg_catalog.pg_locks AS holder
				  ON holder.locktype = waiter.locktype
				 AND holder.database IS NOT DISTINCT FROM waiter.database
				 AND holder.classid IS NOT DISTINCT FROM waiter.classid
				 AND holder.objid IS NOT DISTINCT FROM waiter.objid
				 AND holder.objsubid IS NOT DISTINCT FROM waiter.objsubid
				WHERE waiter.pid = $1
				  AND holder.pid = $2
				  AND waiter.locktype = 'advisory'
				  AND NOT waiter.granted
				  AND holder.granted
			)
		`, waiterPID, holderPID).Scan(&waiting)
		if err != nil {
			t.Fatalf("inspect commercial advisory waiter: %v", err)
		}
		if waiting {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("commercial advisory waiter was not observed: %v", ctx.Err())
		case <-ticker.C:
		}
	}
}

func receiveCommercialLock[T any](
	t *testing.T,
	ctx context.Context,
	channel <-chan T,
	label string,
) T {
	t.Helper()
	select {
	case value := <-channel:
		return value
	case <-ctx.Done():
		t.Fatalf("wait for %s: %v", label, ctx.Err())
		var zero T
		return zero
	}
}
