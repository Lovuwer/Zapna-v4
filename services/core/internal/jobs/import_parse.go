package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/zapna/core/internal/importparser"
)

var ErrImportParseRiverSchemaUnavailable = errors.New("V2-004 River schema unavailable")

type ImportParseWorker struct {
	river.WorkerDefaults[importparser.ParseRunRiverJobArgs]
	worker importParseRunner
}

type importParseRunner interface {
	Run(context.Context, importparser.ParseRunWorkerJob) error
}

func NewImportParseWorker(worker importParseRunner) *ImportParseWorker {
	return &ImportParseWorker{worker: worker}
}

func (worker *ImportParseWorker) Work(ctx context.Context, job *river.Job[importparser.ParseRunRiverJobArgs]) error {
	if worker == nil || worker.worker == nil || job == nil || job.JobRow == nil {
		return importparser.ErrParseRunWorkerConfiguration
	}
	return worker.worker.Run(ctx, importparser.ParseRunWorkerJob{
		ParseRunID: job.Args.ParseRunID, RequestRef: job.Args.RequestRef, IdempotencyRef: job.Args.IdempotencyRef, TableSelection: job.Args.TableSelection,
		Attempt: job.Attempt, MaxAttempts: job.MaxAttempts,
	})
}

type ImportParseRuntime struct {
	client   *river.Client[pgx.Tx]
	enqueuer *importparser.RiverParseRunEnqueuer
}

func NewImportParseRuntime(ctx context.Context, pool *pgxpool.Pool, worker *importparser.ParseRunWorker) (*ImportParseRuntime, error) {
	if pool == nil || worker == nil {
		return nil, importparser.ErrParseRunWorkerConfiguration
	}
	if err := RequireImportParseRiverSchema(ctx, pool); err != nil {
		return nil, err
	}
	workers := river.NewWorkers()
	if err := river.AddWorkerSafely(workers, NewImportParseWorker(worker)); err != nil {
		return nil, err
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:  map[string]river.QueueConfig{importparser.ParseRunRiverQueue: {MaxWorkers: 1}},
		Workers: workers, MaxAttempts: 3, JobTimeout: 6 * time.Minute,
	})
	if err != nil {
		return nil, err
	}
	enqueuer, err := importparser.NewRiverParseRunEnqueuerWithClient(client)
	if err != nil {
		return nil, err
	}
	return &ImportParseRuntime{client: client, enqueuer: enqueuer}, nil
}

type importParseRiverSchemaQueryer interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func RequireImportParseRiverSchema(ctx context.Context, queryer importParseRiverSchemaQueryer) error {
	if queryer == nil {
		return ErrImportParseRiverSchemaUnavailable
	}
	var available bool
	if err := queryer.QueryRow(ctx, `SELECT to_regclass('public.river_job') IS NOT NULL`).Scan(&available); err != nil || !available {
		return ErrImportParseRiverSchemaUnavailable
	}
	return nil
}

func (runtime *ImportParseRuntime) Enqueuer() importparser.ParseRunEnqueuer {
	if runtime == nil {
		return nil
	}
	return runtime.enqueuer
}

func (runtime *ImportParseRuntime) Start(ctx context.Context) error {
	if runtime == nil || runtime.client == nil {
		return importparser.ErrParseRunWorkerConfiguration
	}
	return runtime.client.Start(ctx)
}

func (runtime *ImportParseRuntime) Stop(ctx context.Context) error {
	if runtime == nil || runtime.client == nil {
		return nil
	}
	return runtime.client.Stop(ctx)
}
