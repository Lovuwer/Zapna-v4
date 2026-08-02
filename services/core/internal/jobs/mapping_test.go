package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/mapping"
)

func TestMappingProviderRiverPayloadIsOpaqueAndPrivate(t *testing.T) {
	args := MappingProviderRiverJobArgs{
		MappingRunID:   "mapping-run",
		RequestRef:     "mapping_run:mapping-run",
		IdempotencyRef: "provider-idempotency-ref",
	}
	payload, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(payload), `{"mapping_run_id":"mapping-run","request_ref":"mapping_run:mapping-run","idempotency_ref":"provider-idempotency-ref"}`; got != want {
		t.Fatalf("River job JSON = %s, want %s", got, want)
	}
	for _, forbidden := range []string{
		"tenant", "store", "outlet", "actor", "provider", "model", "prompt", "response", "raw", "sample", "row",
	} {
		if string(payload) == forbidden || containsJSONField(string(payload), forbidden) {
			t.Fatalf("River payload contains forbidden field %q: %s", forbidden, payload)
		}
	}
	if got := args.Kind(); got != mapping.MappingProviderJobKind {
		t.Fatalf("River job kind = %q, want %q", got, mapping.MappingProviderJobKind)
	}
}

func TestMappingProviderWorkerMapsOpaqueJobAndPreservesHandlerError(t *testing.T) {
	handler := &recordingMappingProviderJobHandler{err: context.Canceled}
	worker := NewMappingProviderWorker(handler)
	job := &river.Job[MappingProviderRiverJobArgs]{
		JobRow: &rivertype.JobRow{Attempt: 2, MaxAttempts: 3},
		Args: MappingProviderRiverJobArgs{
			MappingRunID:   "mapping-run",
			RequestRef:     "mapping_run:mapping-run",
			IdempotencyRef: "provider-idempotency-ref",
		},
	}
	if err := worker.Work(context.Background(), job); !errors.Is(err, context.Canceled) {
		t.Fatalf("Work error = %v, want handler cancellation", err)
	}
	if got, want := handler.job, (mapping.MappingProviderJob{
		MappingRunID: "mapping-run", RequestRef: "mapping_run:mapping-run", IdempotencyRef: "provider-idempotency-ref",
	}); got != want {
		t.Fatalf("handler job = %#v, want %#v", got, want)
	}
}

func TestMappingProviderWorkerFailsClosedForNilConfigurationOrJob(t *testing.T) {
	job := &river.Job[MappingProviderRiverJobArgs]{
		JobRow: &rivertype.JobRow{},
		Args:   MappingProviderRiverJobArgs{MappingRunID: "mapping-run"},
	}
	cases := []struct {
		name   string
		worker *MappingProviderWorker
		job    *river.Job[MappingProviderRiverJobArgs]
	}{
		{name: "nil worker", worker: nil, job: job},
		{name: "nil handler", worker: NewMappingProviderWorker(nil), job: job},
		{name: "nil job", worker: NewMappingProviderWorker(&recordingMappingProviderJobHandler{}), job: nil},
		{name: "missing river row", worker: NewMappingProviderWorker(&recordingMappingProviderJobHandler{}), job: &river.Job[MappingProviderRiverJobArgs]{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.worker.Work(context.Background(), tc.job); !errors.Is(err, mapping.ErrMappingConfiguration) {
				t.Fatalf("Work error = %v, want mapping configuration error", err)
			}
		})
	}
}

func TestMappingProviderEnqueuerRejectsInvalidTransactionAndConfiguration(t *testing.T) {
	if _, err := NewRiverMappingProviderEnqueuerWithClient(nil); !errors.Is(err, mapping.ErrMappingConfiguration) {
		t.Fatalf("nil River client error = %v", err)
	}
	enqueuer, err := NewRiverMappingProviderEnqueuer()
	if err != nil {
		t.Fatalf("NewRiverMappingProviderEnqueuer: %v", err)
	}
	if err := enqueuer.EnqueueMappingProviderTx(context.Background(), mappingNonPGXTx{}, validMappingRiverJob()); err == nil {
		t.Fatal("non-pgx transaction unexpectedly accepted")
	}
	if err := enqueuer.EnqueueMappingProviderTx(context.Background(), mappingNonPGXTx{}, mapping.MappingProviderJob{}); !errors.Is(err, mapping.ErrMappingConfiguration) {
		t.Fatalf("invalid job error = %v", err)
	}
	if err := (*RiverMappingProviderEnqueuer)(nil).EnqueueMappingProviderTx(context.Background(), mappingNonPGXTx{}, validMappingRiverJob()); !errors.Is(err, mapping.ErrMappingConfiguration) {
		t.Fatalf("nil enqueuer error = %v", err)
	}
}

func TestMappingProviderProductionEnqueuerRequiresPool(t *testing.T) {
	if _, err := NewRiverMappingProviderEnqueuerWithPool(nil); !errors.Is(err, mapping.ErrMappingConfiguration) {
		t.Fatalf("NewRiverMappingProviderEnqueuerWithPool(nil) = %v, want mapping configuration error", err)
	}
}

func TestMappingProviderRiverSchemaCheckFailsClosed(t *testing.T) {
	if err := RequireMappingProviderRiverSchema(context.Background(), nil); !errors.Is(err, ErrMappingProviderRiverSchemaUnavailable) {
		t.Fatalf("nil schema queryer error = %v", err)
	}
	if err := RequireMappingProviderRiverSchema(context.Background(), mappingRiverSchemaRow{available: false}); !errors.Is(err, ErrMappingProviderRiverSchemaUnavailable) {
		t.Fatalf("missing schema error = %v", err)
	}
	if err := RequireMappingProviderRiverSchema(context.Background(), mappingRiverSchemaRow{available: true}); err != nil {
		t.Fatalf("available schema error = %v", err)
	}
	if err := RequireMappingProviderRiverSchema(context.Background(), mappingRiverSchemaRow{err: errors.New("query failed")}); !errors.Is(err, ErrMappingProviderRiverSchemaUnavailable) {
		t.Fatalf("schema query error = %v", err)
	}
}

func TestMappingProviderRuntimeNilLifecycleFailsClosed(t *testing.T) {
	if _, err := NewMappingProviderRuntime(context.Background(), nil, nil); !errors.Is(err, mapping.ErrMappingConfiguration) {
		t.Fatalf("invalid runtime configuration error = %v", err)
	}
	var runtime *MappingProviderRuntime
	if got := runtime.Enqueuer(); got != nil {
		t.Fatalf("nil runtime enqueuer = %#v, want nil", got)
	}
	if err := runtime.Start(context.Background()); !errors.Is(err, mapping.ErrMappingConfiguration) {
		t.Fatalf("nil runtime Start error = %v", err)
	}
	if err := runtime.Stop(context.Background()); err != nil {
		t.Fatalf("nil runtime Stop error = %v", err)
	}
}

type recordingMappingProviderJobHandler struct {
	job mapping.MappingProviderJob
	err error
}

func (handler *recordingMappingProviderJobHandler) Handle(_ context.Context, job mapping.MappingProviderJob) error {
	handler.job = job
	return handler.err
}

type mappingRiverSchemaRow struct {
	available bool
	err       error
}

func (row mappingRiverSchemaRow) QueryRow(context.Context, string, ...any) pgx.Row { return row }

func (row mappingRiverSchemaRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	*(dest[0].(*bool)) = row.available
	return nil
}

type mappingNonPGXTx struct{}

func (mappingNonPGXTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (mappingNonPGXTx) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, nil }

func (mappingNonPGXTx) QueryRow(context.Context, string, ...any) pgx.Row { return nil }

func (mappingNonPGXTx) Commit(context.Context) error   { return nil }
func (mappingNonPGXTx) Rollback(context.Context) error { return nil }

func validMappingRiverJob() mapping.MappingProviderJob {
	return mapping.MappingProviderJob{
		MappingRunID:   "mapping-run",
		RequestRef:     "mapping_run:mapping-run",
		IdempotencyRef: "provider-idempotency-ref",
	}
}

func containsJSONField(payload, field string) bool {
	return len(payload) > 0 && (contains(payload, `"`+field+`"`) || contains(payload, `"`+field+`:`))
}

func contains(value, needle string) bool {
	for index := 0; index+len(needle) <= len(value); index++ {
		if value[index:index+len(needle)] == needle {
			return true
		}
	}
	return false
}

var _ db.Tx = mappingNonPGXTx{}
