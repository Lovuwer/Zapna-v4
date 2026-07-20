package jobs

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/zapna/core/internal/importparser"
)

func TestImportParseWorkerMapsOpaqueRiverPayloadAndAttempts(t *testing.T) {
	runner := &recordingImportParseRunner{}
	worker := NewImportParseWorker(runner)
	job := &river.Job[importparser.ParseRunRiverJobArgs]{
		JobRow: &rivertype.JobRow{Attempt: 2, MaxAttempts: 3},
		Args:   importparser.ParseRunRiverJobArgs{ParseRunID: "parse-run", RequestRef: "request-ref", IdempotencyRef: "idempotency-ref"},
	}
	if err := worker.Work(context.Background(), job); err != nil {
		t.Fatalf("Work: %v", err)
	}
	want := (importparser.ParseRunWorkerJob{ParseRunID: "parse-run", RequestRef: "request-ref", IdempotencyRef: "idempotency-ref", Attempt: 2, MaxAttempts: 3})
	if runner.job != want {
		t.Fatalf("worker job = %#v, want %#v", runner.job, want)
	}
}

func TestImportParseWorkerFailsClosedWithoutV2004RiverSchema(t *testing.T) {
	if err := RequireImportParseRiverSchema(context.Background(), riverSchemaRow{available: false}); !errors.Is(err, ErrImportParseRiverSchemaUnavailable) {
		t.Fatalf("missing schema error = %v", err)
	}
	if err := RequireImportParseRiverSchema(context.Background(), riverSchemaRow{available: true}); err != nil {
		t.Fatalf("available schema: %v", err)
	}
}

type recordingImportParseRunner struct {
	job importparser.ParseRunWorkerJob
}

func (runner *recordingImportParseRunner) Run(_ context.Context, job importparser.ParseRunWorkerJob) error {
	runner.job = job
	return nil
}

type riverSchemaRow struct{ available bool }

func (row riverSchemaRow) QueryRow(context.Context, string, ...any) pgx.Row { return row }

func (row riverSchemaRow) Scan(dest ...any) error {
	*(dest[0].(*bool)) = row.available
	return nil
}
