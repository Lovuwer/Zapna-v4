package commercialconfig

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/tenantscope"
)

func TestCurrentSnapshotReaderStates(t *testing.T) {
	query := validReadCurrentQuery()
	configured := validFacts()
	configured.Version = 9
	tests := []struct {
		name    string
		row     pgx.Row
		want    CurrentSnapshot
		wantErr error
	}{
		{
			name: "configured",
			row:  factsReaderRow(configured),
			want: CurrentSnapshot{OutletExists: true, Configured: true, Facts: configured},
		},
		{
			name: "existing_without_revision",
			row:  unconfiguredSnapshotRow(query.Scope),
			want: CurrentSnapshot{OutletExists: true},
		},
		{
			name: "absent_outlet",
			row:  readerRow{err: pgx.ErrNoRows},
		},
		{
			name: "wrong_returned_scope",
			row: factsReaderRow(mutateReaderFacts(func(facts *Facts) {
				facts.Scope.OutletID = "44444444-4444-4444-8444-444444444444"
			})),
			wantErr: ErrCurrentCorrupt,
		},
		{
			name: "negative_version",
			row: factsReaderRow(mutateReaderFacts(func(facts *Facts) {
				facts.Version = -1
			})),
			wantErr: ErrCurrentCorrupt,
		},
		{
			name:    "partial_nullable_facts",
			row:     partialSnapshotRow(query.Scope),
			wantErr: ErrCurrentCorrupt,
		},
		{
			name:    "query_failure",
			row:     readerRow{err: errors.New("unsafe database coordinates")},
			wantErr: ErrCurrentRead,
		},
		{
			name:    "cancellation",
			row:     readerRow{err: context.Canceled},
			wantErr: ErrCurrentRead,
		},
		{
			name:    "timeout",
			row:     readerRow{err: context.DeadlineExceeded},
			wantErr: ErrCurrentRead,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			tx := &readerRecordingTx{row: testCase.row}
			got, err := NewTransactionCurrentSnapshotReader(tx).
				ReadCurrentSnapshot(context.Background(), query)
			if testCase.wantErr != nil {
				if !errors.Is(err, testCase.wantErr) {
					t.Fatalf("ReadCurrentSnapshot() error = %v, want %v", err, testCase.wantErr)
				}
				if got != (CurrentSnapshot{}) {
					t.Fatalf("failed snapshot = %#v, want zero", got)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if got != testCase.want {
					t.Fatalf("ReadCurrentSnapshot() = %#v, want %#v", got, testCase.want)
				}
			}
			if err != nil {
				if !strings.Contains(err.Error(), query.RequestID) {
					t.Fatalf("error %q has no request correlation", err)
				}
				for _, unsafe := range []string{"unsafe database coordinates", query.Scope.TenantID, "SELECT "} {
					if strings.Contains(err.Error(), unsafe) {
						t.Fatalf("error %q exposes %q", err, unsafe)
					}
				}
			}
		})
	}
}

func TestCurrentSnapshotReaderRejectsInvalidQueryBeforeDatabase(t *testing.T) {
	query := validReadCurrentQuery()
	query.Scope.TenantID = "not-a-uuid"
	tx := &readerRecordingTx{row: factsReaderRow(validFacts())}
	_, err := NewTransactionCurrentSnapshotReader(tx).ReadCurrentSnapshot(context.Background(), query)
	if !errors.Is(err, ErrInvalidScope) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidScope)
	}
	if tx.queryCount != 0 {
		t.Fatalf("query count = %d, want 0", tx.queryCount)
	}
}

func unconfiguredSnapshotRow(scope tenantscope.Scope) pgx.Row {
	return readerRow{values: []any{
		scope.TenantID, scope.StoreID, scope.OutletID,
		pgtype.Bool{}, pgtype.Int8{}, pgtype.Int8{}, pgtype.Int8{}, pgtype.Int8{},
	}}
}

func partialSnapshotRow(scope tenantscope.Scope) pgx.Row {
	return readerRow{values: []any{
		scope.TenantID, scope.StoreID, scope.OutletID,
		pgtype.Bool{Bool: true, Valid: true},
		pgtype.Int8{Int64: 1, Valid: true}, nil,
		pgtype.Int8{Int64: 10, Valid: true}, pgtype.Int8{Int64: 100, Valid: true},
	}}
}
