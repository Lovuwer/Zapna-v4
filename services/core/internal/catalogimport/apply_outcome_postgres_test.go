package catalogimport

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestReadApplyOutcomeCancellationBeforeDatabaseAccess(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	tx := &applyOutcomeTxFake{}

	if _, err := BindApplyOutcomeRead(ctx, tx, validScope()); !errors.Is(err, context.Canceled) {
		t.Fatalf("bind error=%v want context canceled", err)
	}
	if tx.queryRows != 0 {
		t.Fatalf("query rows=%d want zero", tx.queryRows)
	}
}

func TestReadApplyOutcomeDatabaseFailurePropagates(t *testing.T) {
	injected := errors.New("injected apply-outcome database failure")
	tx := &applyOutcomeTxFake{rows: []pgx.Row{applyOutcomeScanRow{err: injected}}}

	if _, err := BindApplyOutcomeRead(context.Background(), tx, validScope()); !errors.Is(err, injected) {
		t.Fatalf("bind error=%v want injected failure", err)
	}
	if tx.commits != 0 || tx.rollbacks != 0 {
		t.Fatalf("caller-owned transaction was finalized: commits=%d rollbacks=%d", tx.commits, tx.rollbacks)
	}
}

type applyOutcomeTxFake struct {
	rows      []pgx.Row
	queryRows int
	commits   int
	rollbacks int
}

func (*applyOutcomeTxFake) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected Exec")
}

func (*applyOutcomeTxFake) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query")
}

func (tx *applyOutcomeTxFake) QueryRow(context.Context, string, ...any) pgx.Row {
	index := tx.queryRows
	tx.queryRows++
	if index >= len(tx.rows) {
		return applyOutcomeScanRow{err: errors.New("unexpected QueryRow")}
	}
	return tx.rows[index]
}

func (tx *applyOutcomeTxFake) Commit(context.Context) error {
	tx.commits++
	return nil
}

func (tx *applyOutcomeTxFake) Rollback(context.Context) error {
	tx.rollbacks++
	return nil
}

type applyOutcomeScanRow struct {
	err error
}

func (row applyOutcomeScanRow) Scan(...any) error {
	return row.err
}
