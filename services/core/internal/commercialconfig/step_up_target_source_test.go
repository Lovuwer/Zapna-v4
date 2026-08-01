package commercialconfig

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
)

func TestPostgresStepUpTargetFactsSourceUsesTenantTransactionAndExactQuery(t *testing.T) {
	lookup := validCommercialTargetLookup()
	tx := &readerRecordingTx{
		row: targetFactsRow(lookup.Scope, int64(7)),
	}
	beginner := &readerRecordingBeginner{tx: tx}

	got, err := NewPostgresStepUpTargetFactsSource(beginner).
		LoadCommercialConfigurationTargetFacts(context.Background(), lookup)
	if err != nil {
		t.Fatal(err)
	}
	want := authstepup.CommercialConfigurationTargetFacts{
		Scope:          lookup.Scope,
		OutletExists:   true,
		CurrentVersion: 7,
	}
	if got != want {
		t.Fatalf("LoadCommercialConfigurationTargetFacts() = %#v, want %#v", got, want)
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
		lookup.Scope.TenantID,
		lookup.RequestID,
		lookup.ActorID,
	} {
		if !strings.Contains(strings.Join(tx.execSQL, "\n"), required) {
			t.Errorf("tenant transaction settings do not contain %q", required)
		}
	}
	assertStepUpTargetFactsQuery(t, tx, lookup.Scope)
}

func TestPostgresStepUpTargetFactsSourceDistinguishesOutletStates(t *testing.T) {
	lookup := validCommercialTargetLookup()
	tests := []struct {
		name string
		row  pgx.Row
		want authstepup.CommercialConfigurationTargetFacts
	}{
		{
			name: "outlet_absent",
			row:  targetSourceRow{err: pgx.ErrNoRows},
		},
		{
			name: "outlet_exists_without_revision",
			row:  targetFactsRow(lookup.Scope, int64(0)),
			want: authstepup.CommercialConfigurationTargetFacts{
				Scope:        lookup.Scope,
				OutletExists: true,
			},
		},
		{
			name: "outlet_exists_with_greatest_revision",
			row:  targetFactsRow(lookup.Scope, int64(19)),
			want: authstepup.CommercialConfigurationTargetFacts{
				Scope:          lookup.Scope,
				OutletExists:   true,
				CurrentVersion: 19,
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			tx := &readerRecordingTx{row: testCase.row}
			got, err := NewPostgresStepUpTargetFactsSource(&readerRecordingBeginner{tx: tx}).
				LoadCommercialConfigurationTargetFacts(context.Background(), lookup)
			if err != nil {
				t.Fatal(err)
			}
			if got != testCase.want {
				t.Fatalf("facts = %#v, want %#v", got, testCase.want)
			}
			assertStepUpTargetFactsQuery(t, tx, lookup.Scope)
		})
	}
}

func TestPostgresStepUpTargetFactsSourceRejectsInvalidLookupBeforeDatabase(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*authstepup.CommercialConfigurationTargetFactsLookup)
		want   error
	}{
		{
			name: "tenant",
			mutate: func(lookup *authstepup.CommercialConfigurationTargetFactsLookup) {
				lookup.Scope.TenantID = "not-a-uuid"
			},
			want: ErrInvalidScope,
		},
		{
			name: "store",
			mutate: func(lookup *authstepup.CommercialConfigurationTargetFactsLookup) {
				lookup.Scope.StoreID = "not-a-uuid"
			},
			want: ErrInvalidScope,
		},
		{
			name: "outlet",
			mutate: func(lookup *authstepup.CommercialConfigurationTargetFactsLookup) {
				lookup.Scope.OutletID = "not-a-uuid"
			},
			want: ErrInvalidScope,
		},
		{
			name: "request",
			mutate: func(lookup *authstepup.CommercialConfigurationTargetFactsLookup) {
				lookup.RequestID = ""
			},
			want: ErrInvalidReadQuery,
		},
		{
			name: "actor",
			mutate: func(lookup *authstepup.CommercialConfigurationTargetFactsLookup) {
				lookup.ActorID = " actor "
			},
			want: ErrInvalidReadQuery,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			lookup := validCommercialTargetLookup()
			testCase.mutate(&lookup)
			beginner := &readerRecordingBeginner{tx: &readerRecordingTx{}}

			_, err := NewPostgresStepUpTargetFactsSource(beginner).
				LoadCommercialConfigurationTargetFacts(context.Background(), lookup)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("error = %v, want %v", err, testCase.want)
			}
			if beginner.beginCount != 0 {
				t.Fatalf("database begins = %d, want 0", beginner.beginCount)
			}
		})
	}
}

func TestPostgresStepUpTargetFactsSourceRejectsCorruptRows(t *testing.T) {
	lookup := validCommercialTargetLookup()
	other := lookup.Scope
	tests := []struct {
		name string
		row  pgx.Row
		want error
	}{
		{
			name: "tenant_mismatch",
			row: func() pgx.Row {
				other.TenantID = "44444444-4444-4444-8444-444444444444"
				return targetFactsRow(other, int64(1))
			}(),
			want: ErrCurrentCorrupt,
		},
		{
			name: "store_mismatch",
			row: func() pgx.Row {
				other = lookup.Scope
				other.StoreID = "44444444-4444-4444-8444-444444444444"
				return targetFactsRow(other, int64(1))
			}(),
			want: ErrCurrentCorrupt,
		},
		{
			name: "outlet_mismatch",
			row: func() pgx.Row {
				other = lookup.Scope
				other.OutletID = "44444444-4444-4444-8444-444444444444"
				return targetFactsRow(other, int64(1))
			}(),
			want: ErrCurrentCorrupt,
		},
		{
			name: "negative_signed_version",
			row:  targetFactsRow(lookup.Scope, int64(-1)),
			want: ErrCurrentCorrupt,
		},
		{
			name: "null_version",
			row:  targetFactsRow(lookup.Scope, nil),
			want: ErrCurrentCorrupt,
		},
		{
			name: "wrong_version_type",
			row:  targetFactsRow(lookup.Scope, "7"),
			want: ErrCurrentRead,
		},
		{
			name: "version_overflow",
			row:  targetSourceRow{err: errors.New("value 18446744073709551615 is out of range for int8")},
			want: ErrCurrentRead,
		},
		{
			name: "generic_scan_failure",
			row:  targetSourceRow{err: errors.New("unsafe row detail")},
			want: ErrCurrentRead,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			tx := &readerRecordingTx{row: testCase.row}
			_, err := NewPostgresStepUpTargetFactsSource(&readerRecordingBeginner{tx: tx}).
				LoadCommercialConfigurationTargetFacts(context.Background(), lookup)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("error = %v, want %v", err, testCase.want)
			}
			assertSafeTargetSourceError(t, err, lookup)
			if tx.commitCount != 0 || tx.rollbackCount != 1 {
				t.Fatalf("transaction commit=%d rollback=%d, want 0/1", tx.commitCount, tx.rollbackCount)
			}
		})
	}
}

func TestPostgresStepUpTargetFactsSourceFailsSafely(t *testing.T) {
	lookup := validCommercialTargetLookup()
	tests := []struct {
		name      string
		database  db.Beginner
		wantCause error
	}{
		{
			name:     "nil_database",
			database: nil,
		},
		{
			name:     "begin_failure",
			database: targetSourceBeginner{err: errors.New("unsafe DSN detail")},
		},
		{
			name: "query_failure",
			database: &readerRecordingBeginner{tx: &readerRecordingTx{
				row: targetSourceRow{err: errors.New("unsafe query detail")},
			}},
		},
		{
			name: "cancellation",
			database: &readerRecordingBeginner{tx: &readerRecordingTx{
				row: targetSourceRow{err: context.Canceled},
			}},
			wantCause: context.Canceled,
		},
		{
			name: "timeout",
			database: &readerRecordingBeginner{tx: &readerRecordingTx{
				row: targetSourceRow{err: context.DeadlineExceeded},
			}},
			wantCause: context.DeadlineExceeded,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := NewPostgresStepUpTargetFactsSource(testCase.database).
				LoadCommercialConfigurationTargetFacts(context.Background(), lookup)
			if !errors.Is(err, ErrCurrentRead) {
				t.Fatalf("error = %v, want %v", err, ErrCurrentRead)
			}
			if testCase.wantCause != nil && !errors.Is(err, testCase.wantCause) {
				t.Fatalf("error = %v, want cause %v", err, testCase.wantCause)
			}
			assertSafeTargetSourceError(t, err, lookup)
		})
	}
}

func validCommercialTargetLookup() authstepup.CommercialConfigurationTargetFactsLookup {
	query := validReadCurrentQuery()
	return authstepup.CommercialConfigurationTargetFactsLookup{
		Scope:     query.Scope,
		RequestID: query.RequestID,
		ActorID:   query.ActorID,
	}
}

func assertStepUpTargetFactsQuery(t *testing.T, tx *readerRecordingTx, scope tenantscope.Scope) {
	t.Helper()
	if got := strings.Join(strings.Fields(tx.querySQL), " "); got != strings.Join(strings.Fields(currentSnapshotSQL), " ") {
		t.Fatalf("query = %q, want %q", got, strings.Join(strings.Fields(currentSnapshotSQL), " "))
	}
	wantArgs := []any{scope.TenantID, scope.StoreID, scope.OutletID}
	if fmt.Sprint(tx.queryArgs) != fmt.Sprint(wantArgs) {
		t.Fatalf("query args = %v, want %v", tx.queryArgs, wantArgs)
	}
	if tx.queryCount != 1 {
		t.Fatalf("query count = %d, want 1", tx.queryCount)
	}
}

func assertSafeTargetSourceError(
	t *testing.T,
	err error,
	lookup authstepup.CommercialConfigurationTargetFactsLookup,
) {
	t.Helper()
	for _, unsafe := range []string{
		lookup.Scope.TenantID,
		lookup.Scope.StoreID,
		lookup.Scope.OutletID,
		"unsafe",
		"SELECT ",
		"18446744073709551615",
	} {
		if strings.Contains(err.Error(), unsafe) {
			t.Fatalf("error %q exposes %q", err, unsafe)
		}
	}
	if !strings.Contains(err.Error(), lookup.RequestID) {
		t.Fatalf("error %q has no request correlation", err)
	}
}

type targetSourceBeginner struct {
	err error
}

func (beginner targetSourceBeginner) Begin(context.Context) (db.Tx, error) {
	return nil, beginner.err
}

type targetSourceRow struct {
	values []any
	err    error
}

func targetFactsRow(scope tenantscope.Scope, version any) pgx.Row {
	if version == int64(0) {
		return targetSourceRow{values: []any{
			scope.TenantID, scope.StoreID, scope.OutletID,
			pgtype.Bool{}, pgtype.Int8{}, pgtype.Int8{}, pgtype.Int8{}, pgtype.Int8{},
		}}
	}
	return targetSourceRow{values: []any{
		scope.TenantID,
		scope.StoreID,
		scope.OutletID,
		pgtype.Bool{Bool: true, Valid: true},
		version,
		pgtype.Int8{Int64: 100, Valid: true},
		pgtype.Int8{Int64: 10, Valid: true},
		pgtype.Int8{Int64: 200, Valid: true},
	}}
}

func (row targetSourceRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	if len(dest) != len(row.values) {
		return fmt.Errorf("target source destinations = %d, want %d", len(dest), len(row.values))
	}
	for index, value := range row.values {
		switch target := dest[index].(type) {
		case *string:
			typed, ok := value.(string)
			if !ok {
				return fmt.Errorf("target source value %d has type %T", index, value)
			}
			*target = typed
		case *int64:
			typed, ok := value.(int64)
			if !ok {
				return fmt.Errorf("target source value %d has type %T", index, value)
			}
			*target = typed
		case *pgtype.Bool:
			switch typed := value.(type) {
			case pgtype.Bool:
				*target = typed
			case bool:
				*target = pgtype.Bool{Bool: typed, Valid: true}
			case nil:
				*target = pgtype.Bool{}
			default:
				return fmt.Errorf("target source value %d has type %T", index, value)
			}
		case *pgtype.Int8:
			switch typed := value.(type) {
			case pgtype.Int8:
				*target = typed
			case int64:
				*target = pgtype.Int8{Int64: typed, Valid: true}
			case nil:
				*target = pgtype.Int8{}
			case string:
				return fmt.Errorf("target source value %d has type %T", index, value)
			default:
				return fmt.Errorf("target source value %d has type %T", index, value)
			}
		default:
			return fmt.Errorf("target source destination %d has type %T", index, dest[index])
		}
	}
	return nil
}
