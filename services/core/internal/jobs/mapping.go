package jobs

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/mapping"
)

var ErrMappingProviderRiverSchemaUnavailable = errors.New("V2-004 River schema unavailable")

// ErrMappingRiverSchemaUnavailable is retained as a concise alias for callers
// that name the queue by product rather than by job kind.
var ErrMappingRiverSchemaUnavailable = ErrMappingProviderRiverSchemaUnavailable

// MappingProviderRiverJobArgs is the stable River payload for the V2-035
// provider job. Tenant scope and provider input remain durable product data;
// neither is copied into the queue payload.
type MappingProviderRiverJobArgs struct {
	MappingRunID   string `json:"mapping_run_id"`
	RequestRef     string `json:"request_ref"`
	IdempotencyRef string `json:"idempotency_ref"`
}

func (MappingProviderRiverJobArgs) Kind() string { return mapping.MappingProviderJobKind }

type mappingProviderJobHandler interface {
	Handle(context.Context, mapping.MappingProviderJob) error
}

// MappingProviderWorker is the River adapter for the product-owned mapping
// job handler. It deliberately does not add retry or idempotency behavior.
type MappingProviderWorker struct {
	river.WorkerDefaults[MappingProviderRiverJobArgs]
	handler mappingProviderJobHandler
}

func NewMappingProviderWorker(handler mappingProviderJobHandler) *MappingProviderWorker {
	return &MappingProviderWorker{handler: handler}
}

func (worker *MappingProviderWorker) Work(
	ctx context.Context,
	job *river.Job[MappingProviderRiverJobArgs],
) error {
	if worker == nil || worker.handler == nil || job == nil || job.JobRow == nil {
		return mapping.ErrMappingConfiguration
	}
	return worker.handler.Handle(ctx, mapping.MappingProviderJob{
		MappingRunID:   job.Args.MappingRunID,
		RequestRef:     job.Args.RequestRef,
		IdempotencyRef: job.Args.IdempotencyRef,
	})
}

// RiverMappingProviderEnqueuer inserts provider jobs into the caller-owned
// transaction so mapping-run creation and delivery are atomic.
type RiverMappingProviderEnqueuer struct {
	client *river.Client[pgx.Tx]
}

func NewRiverMappingProviderEnqueuer() (*RiverMappingProviderEnqueuer, error) {
	// InsertTx needs only the caller-owned pgx transaction. Production injects
	// the registered River client through NewRiverMappingProviderEnqueuerWithClient.
	client, err := river.NewClient(riverpgxv5.New(nil), &river.Config{})
	if err != nil {
		return nil, err
	}
	return &RiverMappingProviderEnqueuer{client: client}, nil
}

// NewRiverMappingProviderEnqueuerWithPool constructs a production enqueuer
// with a real driver. InsertTx still uses the caller-owned transaction, while
// the non-nil pool prevents a production runtime from carrying a nil-backed
// River client.
func NewRiverMappingProviderEnqueuerWithPool(
	pool *pgxpool.Pool,
) (*RiverMappingProviderEnqueuer, error) {
	if pool == nil {
		return nil, mapping.ErrMappingConfiguration
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return nil, err
	}
	return NewRiverMappingProviderEnqueuerWithClient(client)
}

func NewRiverMappingProviderEnqueuerWithClient(
	client *river.Client[pgx.Tx],
) (*RiverMappingProviderEnqueuer, error) {
	if client == nil {
		return nil, mapping.ErrMappingConfiguration
	}
	return &RiverMappingProviderEnqueuer{client: client}, nil
}

func (enqueuer *RiverMappingProviderEnqueuer) EnqueueMappingProviderTx(
	ctx context.Context,
	tx coredb.Tx,
	job mapping.MappingProviderJob,
) error {
	if enqueuer == nil || enqueuer.client == nil || tx == nil {
		return mapping.ErrMappingConfiguration
	}
	if strings.TrimSpace(job.MappingRunID) == "" ||
		strings.TrimSpace(job.RequestRef) == "" ||
		strings.TrimSpace(job.IdempotencyRef) == "" {
		return mapping.ErrMappingConfiguration
	}
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return errors.New("mapping-provider enqueue requires a pgx transaction")
	}
	_, err := enqueuer.client.InsertTx(ctx, pgxTx, MappingProviderRiverJobArgs{
		MappingRunID:   job.MappingRunID,
		RequestRef:     job.RequestRef,
		IdempotencyRef: job.IdempotencyRef,
	}, &river.InsertOpts{Queue: mapping.MappingProviderQueue})
	return err
}

type MappingProviderRuntime struct {
	client   *river.Client[pgx.Tx]
	enqueuer *RiverMappingProviderEnqueuer
}

func NewMappingProviderRuntime(
	ctx context.Context,
	pool *pgxpool.Pool,
	handler *mapping.MappingJobHandler,
) (*MappingProviderRuntime, error) {
	if pool == nil || handler == nil {
		return nil, mapping.ErrMappingConfiguration
	}
	if err := RequireMappingProviderRiverSchema(ctx, pool); err != nil {
		return nil, err
	}
	workers := river.NewWorkers()
	if err := river.AddWorkerSafely(workers, NewMappingProviderWorker(handler)); err != nil {
		return nil, err
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:      map[string]river.QueueConfig{mapping.MappingProviderQueue: {MaxWorkers: 1}},
		Workers:     workers,
		MaxAttempts: 3,
		JobTimeout:  6 * time.Minute,
	})
	if err != nil {
		return nil, err
	}
	enqueuer, err := NewRiverMappingProviderEnqueuerWithClient(client)
	if err != nil {
		return nil, err
	}
	return &MappingProviderRuntime{client: client, enqueuer: enqueuer}, nil
}

type mappingProviderRiverSchemaQueryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func RequireMappingProviderRiverSchema(
	ctx context.Context,
	queryer mappingProviderRiverSchemaQueryer,
) error {
	if queryer == nil {
		return ErrMappingProviderRiverSchemaUnavailable
	}
	var available bool
	if err := queryer.QueryRow(ctx, `SELECT to_regclass('public.river_job') IS NOT NULL`).Scan(&available); err != nil || !available {
		return ErrMappingProviderRiverSchemaUnavailable
	}
	return nil
}

func (runtime *MappingProviderRuntime) Enqueuer() mapping.MappingProviderEnqueuer {
	if runtime == nil {
		return nil
	}
	return runtime.enqueuer
}

func (runtime *MappingProviderRuntime) Start(ctx context.Context) error {
	if runtime == nil || runtime.client == nil {
		return mapping.ErrMappingConfiguration
	}
	return runtime.client.Start(ctx)
}

func (runtime *MappingProviderRuntime) Stop(ctx context.Context) error {
	if runtime == nil || runtime.client == nil {
		return nil
	}
	return runtime.client.Stop(ctx)
}

func (runtime *MappingProviderRuntime) StopAndCancel(ctx context.Context) error {
	if runtime == nil || runtime.client == nil {
		return nil
	}
	return runtime.client.StopAndCancel(ctx)
}

var _ mapping.MappingProviderEnqueuer = (*RiverMappingProviderEnqueuer)(nil)
