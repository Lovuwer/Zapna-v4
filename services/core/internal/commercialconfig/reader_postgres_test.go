package commercialconfig

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/db"
)

func TestPostgresReaderUsesTenantTransaction(t *testing.T) {
	query := validReadCurrentQuery()
	want := validFacts()
	want.Version = 7
	tx := &readerRecordingTx{row: factsReaderRow(want)}
	beginner := &readerRecordingBeginner{tx: tx}

	got, err := NewPostgresReader(beginner).ReadCurrent(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("ReadCurrent() = %#v, want %#v", got, want)
	}
	if beginner.beginCount != 1 || tx.commitCount != 1 || tx.rollbackCount != 0 {
		t.Fatalf(
			"transaction begin=%d commit=%d rollback=%d, want 1/1/0",
			beginner.beginCount,
			tx.commitCount,
			tx.rollbackCount,
		)
	}
	for _, required := range []string{
		query.Scope.TenantID,
		query.RequestID,
		query.ActorID,
	} {
		if !strings.Contains(strings.Join(tx.execSQL, "\n"), required) {
			t.Errorf("tenant transaction settings do not contain %q", required)
		}
	}
	assertCurrentReaderQuery(t, tx, query)
}

func TestTransactionReaderUsesSuppliedTransactionWithoutOwningIt(t *testing.T) {
	query := validReadCurrentQuery()
	want := validFacts()
	tx := &readerRecordingTx{row: factsReaderRow(want)}

	got, err := NewTransactionReader(tx).ReadCurrent(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("ReadCurrent() = %#v, want %#v", got, want)
	}
	if len(tx.execSQL) != 0 || tx.commitCount != 0 || tx.rollbackCount != 0 {
		t.Fatalf(
			"supplied transaction exec=%d commit=%d rollback=%d, want 0/0/0",
			len(tx.execSQL),
			tx.commitCount,
			tx.rollbackCount,
		)
	}
	assertCurrentReaderQuery(t, tx, query)
}

func TestTransactionReaderFailsClosedWithStableSafeErrors(t *testing.T) {
	query := validReadCurrentQuery()
	tests := []struct {
		name  string
		row   pgx.Row
		query ReadCurrentQuery
		want  error
	}{
		{
			name:  "missing",
			row:   readerRow{err: pgx.ErrNoRows},
			query: query,
			want:  ErrCurrentNotFound,
		},
		{
			name:  "query_failure",
			row:   readerRow{err: errors.New("unsafe database detail")},
			query: query,
			want:  ErrCurrentRead,
		},
		{
			name: "invalid_query_scope",
			row:  factsReaderRow(validFacts()),
			query: func() ReadCurrentQuery {
				invalid := query
				invalid.Scope.TenantID = "not-a-uuid"
				return invalid
			}(),
			want: ErrInvalidScope,
		},
		{
			name:  "invalid_stored_scope",
			row:   factsReaderRow(mutateReaderFacts(func(facts *Facts) { facts.Scope.TenantID = "not-a-uuid" })),
			query: query,
			want:  ErrCurrentCorrupt,
		},
		{
			name:  "cross_scope_row",
			row:   factsReaderRow(mutateReaderFacts(func(facts *Facts) { facts.Scope.OutletID = "44444444-4444-4444-8444-444444444444" })),
			query: query,
			want:  ErrCurrentCorrupt,
		},
		{
			name:  "nonpositive_version",
			row:   factsReaderRow(mutateReaderFacts(func(facts *Facts) { facts.Version = 0 })),
			query: query,
			want:  ErrCurrentCorrupt,
		},
		{
			name:  "negative_minimum",
			row:   factsReaderRow(mutateReaderFacts(func(facts *Facts) { facts.MinimumOrderSubtotalPaise = -1 })),
			query: query,
			want:  ErrCurrentCorrupt,
		},
		{
			name:  "negative_delivery_fee",
			row:   factsReaderRow(mutateReaderFacts(func(facts *Facts) { facts.DeliveryFeePaise = -1 })),
			query: query,
			want:  ErrCurrentCorrupt,
		},
		{
			name: "threshold_below_minimum",
			row: factsReaderRow(mutateReaderFacts(func(facts *Facts) {
				facts.FreeDeliverySubtotalThresholdPaise = facts.MinimumOrderSubtotalPaise - 1
			})),
			query: query,
			want:  ErrCurrentCorrupt,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			tx := &readerRecordingTx{row: testCase.row}
			_, err := NewTransactionReader(tx).ReadCurrent(context.Background(), testCase.query)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("ReadCurrent() error = %v, want %v", err, testCase.want)
			}
			if !strings.Contains(err.Error(), testCase.query.RequestID) {
				t.Fatalf("ReadCurrent() error %q has no request correlation", err)
			}
			for _, unsafe := range []string{
				"unsafe database detail",
				query.Scope.TenantID,
				fmt.Sprint(validFacts().MinimumOrderSubtotalPaise),
				"SELECT ",
			} {
				if strings.Contains(err.Error(), unsafe) {
					t.Fatalf("ReadCurrent() error %q exposes %q", err, unsafe)
				}
			}
			if testCase.name == "invalid_query_scope" && tx.queryCount != 0 {
				t.Fatal("invalid query reached the database")
			}
		})
	}
}

func assertCurrentReaderQuery(t *testing.T, tx *readerRecordingTx, query ReadCurrentQuery) {
	t.Helper()
	if got := strings.Join(strings.Fields(tx.querySQL), " "); got != strings.Join(strings.Fields(currentSnapshotSQL), " ") {
		t.Fatalf("query = %q, want %q", got, strings.Join(strings.Fields(currentSnapshotSQL), " "))
	}
	wantArgs := []any{query.Scope.TenantID, query.Scope.StoreID, query.Scope.OutletID}
	if fmt.Sprint(tx.queryArgs) != fmt.Sprint(wantArgs) {
		t.Fatalf("query args = %v, want %v", tx.queryArgs, wantArgs)
	}
	if tx.queryCount != 1 {
		t.Fatalf("query count = %d, want 1", tx.queryCount)
	}
}

func mutateReaderFacts(mutate func(*Facts)) Facts {
	facts := validFacts()
	mutate(&facts)
	return facts
}

func factsReaderRow(facts Facts) pgx.Row {
	return readerRow{values: []any{
		facts.Scope.TenantID,
		facts.Scope.StoreID,
		facts.Scope.OutletID,
		pgtype.Bool{Bool: true, Valid: true},
		pgtype.Int8{Int64: facts.Version, Valid: true},
		pgtype.Int8{Int64: int64(facts.MinimumOrderSubtotalPaise), Valid: true},
		pgtype.Int8{Int64: int64(facts.DeliveryFeePaise), Valid: true},
		pgtype.Int8{Int64: int64(facts.FreeDeliverySubtotalThresholdPaise), Valid: true},
	}}
}

type readerRecordingBeginner struct {
	tx         db.Tx
	beginCount int
}

func (beginner *readerRecordingBeginner) Begin(context.Context) (db.Tx, error) {
	beginner.beginCount++
	return beginner.tx, nil
}

type readerRecordingTx struct {
	row           pgx.Row
	execSQL       []string
	querySQL      string
	queryArgs     []any
	queryCount    int
	commitCount   int
	rollbackCount int
}

func (tx *readerRecordingTx) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	tx.execSQL = append(tx.execSQL, sql)
	return pgconn.CommandTag{}, nil
}

func (tx *readerRecordingTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("RLS telemetry unavailable in reader unit test")
}

func (tx *readerRecordingTx) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	tx.querySQL = sql
	tx.queryArgs = append([]any(nil), args...)
	tx.queryCount++
	return tx.row
}

func (tx *readerRecordingTx) Commit(context.Context) error {
	tx.commitCount++
	return nil
}

func (tx *readerRecordingTx) Rollback(context.Context) error {
	tx.rollbackCount++
	return nil
}

type readerRow struct {
	values []any
	err    error
}

func (row readerRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	if len(dest) != len(row.values) {
		return fmt.Errorf("reader row destinations = %d, want %d", len(dest), len(row.values))
	}
	for index, value := range row.values {
		switch target := dest[index].(type) {
		case *string:
			*target = value.(string)
		case *int64:
			*target = value.(int64)
		case *Paise:
			*target = value.(Paise)
		case *pgtype.Bool:
			switch typed := value.(type) {
			case pgtype.Bool:
				*target = typed
			case bool:
				*target = pgtype.Bool{Bool: typed, Valid: true}
			case nil:
				*target = pgtype.Bool{}
			default:
				return fmt.Errorf("reader row value %d has type %T", index, value)
			}
		case *pgtype.Int8:
			switch typed := value.(type) {
			case pgtype.Int8:
				*target = typed
			case int64:
				*target = pgtype.Int8{Int64: typed, Valid: true}
			case nil:
				*target = pgtype.Int8{}
			default:
				return fmt.Errorf("reader row value %d has type %T", index, value)
			}
		default:
			return fmt.Errorf("reader row destination %d has type %T", index, dest[index])
		}
	}
	return nil
}
