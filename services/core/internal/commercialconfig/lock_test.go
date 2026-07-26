package commercialconfig

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestLockScope(t *testing.T) {
	t.Run("parameterized_canonical_scope", func(t *testing.T) {
		scope := validReadCurrentQuery().Scope
		tx := &lockRecordingTx{}

		if err := LockScope(context.Background(), tx, scope); err != nil {
			t.Fatal(err)
		}
		const wantSQL = `SELECT pg_catalog.pg_advisory_xact_lock(
pg_catalog.hashtextextended(
$1::text || ':' || $2::text || ':' || $3::text,
$4::bigint
)
)`
		if got := strings.Join(strings.Fields(tx.sql), " "); got != strings.Join(strings.Fields(wantSQL), " ") {
			t.Fatalf("lock SQL = %q, want %q", got, strings.Join(strings.Fields(wantSQL), " "))
		}
		wantArgs := []any{scope.TenantID, scope.StoreID, scope.OutletID, int64(2039)}
		if fmt.Sprint(tx.args) != fmt.Sprint(wantArgs) {
			t.Fatalf("lock args = %v, want %v", tx.args, wantArgs)
		}
		if tx.calls != 1 {
			t.Fatalf("lock calls = %d, want 1", tx.calls)
		}
		for _, scopeValue := range []string{scope.TenantID, scope.StoreID, scope.OutletID} {
			if strings.Contains(tx.sql, scopeValue) {
				t.Fatalf("lock SQL contains scope value %q", scopeValue)
			}
		}
	})

	t.Run("invalid_scope_does_not_query", func(t *testing.T) {
		scope := validReadCurrentQuery().Scope
		scope.StoreID = "not-a-uuid"
		tx := &lockRecordingTx{}

		err := LockScope(context.Background(), tx, scope)
		if !errors.Is(err, ErrInvalidScope) {
			t.Fatalf("LockScope() error = %v, want %v", err, ErrInvalidScope)
		}
		if tx.calls != 0 {
			t.Fatalf("lock calls = %d, want 0", tx.calls)
		}
	})

	t.Run("database_failure_is_stable_and_safe", func(t *testing.T) {
		tx := &lockRecordingTx{err: errors.New("unsafe lock detail")}

		err := LockScope(context.Background(), tx, validReadCurrentQuery().Scope)
		if !errors.Is(err, ErrScopeLock) {
			t.Fatalf("LockScope() error = %v, want %v", err, ErrScopeLock)
		}
		if strings.Contains(err.Error(), "unsafe lock detail") {
			t.Fatalf("LockScope() error exposes database detail: %v", err)
		}
	})

	t.Run("nil_transaction_fails_closed", func(t *testing.T) {
		err := LockScope(context.Background(), nil, validReadCurrentQuery().Scope)
		if !errors.Is(err, ErrScopeLock) {
			t.Fatalf("LockScope() error = %v, want %v", err, ErrScopeLock)
		}
	})
}

type lockRecordingTx struct {
	sql   string
	args  []any
	calls int
	err   error
}

func (tx *lockRecordingTx) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	tx.sql = sql
	tx.args = append([]any(nil), args...)
	tx.calls++
	return pgconn.CommandTag{}, tx.err
}

func (*lockRecordingTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("Query is not used by lock unit tests")
}

func (*lockRecordingTx) QueryRow(context.Context, string, ...any) pgx.Row {
	panic("QueryRow is not used by lock unit tests")
}

func (*lockRecordingTx) Commit(context.Context) error {
	panic("Commit is not owned by LockScope")
}

func (*lockRecordingTx) Rollback(context.Context) error {
	panic("Rollback is not owned by LockScope")
}
