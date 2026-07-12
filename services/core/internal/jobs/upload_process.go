package jobs

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/uploads"
)

const (
	defaultUploadProcessPollInterval = 2 * time.Second
	defaultUploadProcessBatchSize    = int32(16)
	defaultUploadProcessConcurrency  = 2
)

type UploadWorkStore interface {
	DiscoverUploadWork(context.Context, uploads.WorkerPlatformContext, time.Time, int32) ([]uploads.WorkCandidate, error)
	ResolveUploadWorkerScope(context.Context, uploads.WorkerPlatformContext, string) (uploads.WorkerScope, error)
}

type uploadQueueAgeStore interface {
	OldestScanQueueAges(context.Context, uploads.WorkerPlatformContext, time.Time) (map[uploads.UploadKind]time.Duration, error)
}

type UploadProcessUnit interface {
	ClaimUploadWork(context.Context, uploads.WorkCandidate, string, string) (uploads.WorkCandidate, error)
	ProcessClaimedUploadWork(context.Context, uploads.WorkCandidate, string, string) error
}

// TenantUploadProcessUnit bridges the generic jobs transaction context to the
// upload-domain processor without making uploads depend on jobs.
type TenantUploadProcessUnit struct {
	Processor *uploads.UploadWorkerProcessor
}

func (unit TenantUploadProcessUnit) ClaimUploadWork(ctx context.Context, candidate uploads.WorkCandidate, leaseOwner string, requestID string) (uploads.WorkCandidate, error) {
	if unit.Processor == nil {
		return uploads.WorkCandidate{}, uploads.ErrUploadConfiguration
	}
	tx, ok := TxFromContext(ctx)
	if !ok {
		return uploads.WorkCandidate{}, errors.New("upload worker tenant transaction is unavailable")
	}
	return unit.Processor.ClaimUploadWork(ctx, tx, candidate, leaseOwner, requestID)
}

func (unit TenantUploadProcessUnit) ProcessClaimedUploadWork(ctx context.Context, candidate uploads.WorkCandidate, leaseOwner string, requestID string) error {
	if unit.Processor == nil {
		return uploads.ErrUploadConfiguration
	}
	tx, ok := TxFromContext(ctx)
	if !ok {
		return errors.New("upload worker tenant transaction is unavailable")
	}
	return unit.Processor.ProcessClaimedUploadWork(ctx, tx, candidate, leaseOwner, requestID)
}

type UploadProcessSchedulerConfig struct {
	Store            UploadWorkStore
	Processor        UploadProcessUnit
	Runner           TenantRunner
	WorkerOptions    WorkerRunOptions
	Now              func() time.Time
	NewID            func() string
	PollInterval     time.Duration
	BatchSize        int32
	Concurrency      int
	OnIterationError func(error)
	Telemetry        *uploads.UploadObservability
}

type UploadProcessScheduler struct {
	store            UploadWorkStore
	processor        UploadProcessUnit
	runner           TenantRunner
	workerOptions    WorkerRunOptions
	now              func() time.Time
	newID            func() string
	pollInterval     time.Duration
	batchSize        int32
	concurrency      int
	onIterationError func(error)
	telemetry        *uploads.UploadObservability
}

func NewUploadProcessScheduler(config UploadProcessSchedulerConfig) (*UploadProcessScheduler, error) {
	if config.Store == nil || config.Processor == nil || config.Runner == nil ||
		config.WorkerOptions.IdempotencyStore == nil || config.WorkerOptions.AuditWriter == nil {
		return nil, uploads.ErrUploadConfiguration
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	if config.NewID == nil {
		config.NewID = func() string { return uuid.NewString() }
	}
	if config.PollInterval == 0 {
		config.PollInterval = defaultUploadProcessPollInterval
	}
	if config.BatchSize == 0 {
		config.BatchSize = defaultUploadProcessBatchSize
	}
	if config.Concurrency == 0 {
		config.Concurrency = defaultUploadProcessConcurrency
	}
	if config.PollInterval <= 0 || config.PollInterval > time.Minute ||
		config.BatchSize < 1 || config.BatchSize > 100 || config.Concurrency < 1 || config.Concurrency > 16 {
		return nil, uploads.ErrUploadConfiguration
	}
	return &UploadProcessScheduler{
		store: config.Store, processor: config.Processor, runner: config.Runner,
		workerOptions: config.WorkerOptions, now: config.Now, newID: config.NewID,
		pollInterval: config.PollInterval, batchSize: config.BatchSize, concurrency: config.Concurrency,
		onIterationError: config.OnIterationError,
		telemetry:        config.Telemetry,
	}, nil
}

// Run performs an immediate pass, then polls until cancellation. Iteration
// failures are upload-scoped and reported to the callback; they never mark the
// unrelated shared-core runtime globally unready.
func (scheduler *UploadProcessScheduler) Run(ctx context.Context) error {
	if scheduler == nil {
		return uploads.ErrUploadConfiguration
	}
	scheduler.reportIterationError(scheduler.RunOnce(ctx))
	ticker := time.NewTicker(scheduler.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			scheduler.reportIterationError(scheduler.RunOnce(ctx))
		}
	}
}

func (scheduler *UploadProcessScheduler) RunOnce(ctx context.Context) error {
	if scheduler == nil || scheduler.store == nil || scheduler.processor == nil || scheduler.runner == nil {
		return uploads.ErrUploadConfiguration
	}
	now := scheduler.now().UTC()
	requestID, _ := api.ResolveRequestID(scheduler.newID())
	platform := uploads.WorkerPlatformContext{RequestID: requestID, ActorID: uploads.UploadWorkerActorID}
	if queueStore, ok := scheduler.store.(uploadQueueAgeStore); ok {
		ages, err := queueStore.OldestScanQueueAges(ctx, platform, now)
		if err != nil {
			return err
		}
		for _, kind := range uploads.UploadKinds() {
			scheduler.telemetry.RecordScanQueueOldestAge(kind, ages[kind])
		}
	}
	candidates, err := scheduler.store.DiscoverUploadWork(ctx, platform, now, scheduler.batchSize)
	if err != nil {
		return err
	}
	semaphore := make(chan struct{}, scheduler.concurrency)
	errorsByIndex := make([]error, len(candidates))
	var group sync.WaitGroup
	for index := range candidates {
		index := index
		candidate := candidates[index]
		group.Add(1)
		go func() {
			defer group.Done()
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-ctx.Done():
				errorsByIndex[index] = ctx.Err()
				return
			}
			errorsByIndex[index] = scheduler.runCandidate(ctx, candidate)
		}()
	}
	group.Wait()
	return errors.Join(errorsByIndex...)
}

func (scheduler *UploadProcessScheduler) runCandidate(ctx context.Context, candidate uploads.WorkCandidate) (err error) {
	reclaim := !candidate.LeaseExpiresAt.IsZero() && !candidate.LeaseExpiresAt.After(scheduler.now().UTC())
	if reclaim {
		defer func() { scheduler.telemetry.RecordLeaseReclaim(candidate.Kind, err == nil) }()
	}
	requestID, _ := api.ResolveRequestID(scheduler.newID())
	platform := uploads.WorkerPlatformContext{RequestID: requestID, ActorID: uploads.UploadWorkerActorID}
	leaseOwner := uploads.UploadWorkerActorID + ":" + scheduler.newID()
	resolved, err := scheduler.store.ResolveUploadWorkerScope(ctx, platform, candidate.UploadID)
	if err != nil {
		return err
	}
	if resolved.UploadID != candidate.UploadID || resolved.Scope.TenantID != candidate.Scope.TenantID {
		return ErrSpoofedTenant
	}
	var claimed uploads.WorkCandidate
	err = scheduler.runner.WithTenant(ctx, TenantWork{
		TenantID: resolved.Scope.TenantID, RequestID: requestID, ActorID: uploads.UploadWorkerActorID,
		Reason: "v2_029_upload_claim", SourceType: uploads.UploadWorkerSourceType,
		SourceID: candidate.UploadID, ResolvedObjectID: resolved.UploadID,
	}, func(claimCtx context.Context) error {
		var err error
		claimed, err = scheduler.processor.ClaimUploadWork(claimCtx, candidate, leaseOwner, requestID)
		return err
	})
	if err != nil {
		return err
	}
	unit := uploadProcessWorkerUnit{
		store: scheduler.store, processor: scheduler.processor, candidate: claimed,
		platform: platform, leaseOwner: leaseOwner,
	}
	options := scheduler.workerOptions
	options.RequestID = requestID
	options.ActorID = uploads.UploadWorkerActorID
	options.Reason = "v2_029_upload_processing"
	if options.Now == nil {
		options.Now = scheduler.now
	}
	payload := WorkerPayload{
		Source:           SourceRef{Type: uploads.UploadWorkerSourceType, ID: claimed.UploadID},
		IdempotencyScope: uploads.UploadWorkerIdempotencyScope,
		IdempotencyKey:   uploadWorkIdempotencyKey(claimed.UploadID, claimed.WorkVersion),
		ClaimedTenantID:  claimed.Scope.TenantID,
	}
	return RunWorkerUnit(ctx, payload, unit, scheduler.runner, unit, options)
}

func (scheduler *UploadProcessScheduler) reportIterationError(err error) {
	if err != nil && scheduler.onIterationError != nil {
		scheduler.onIterationError(err)
	}
}

type uploadProcessWorkerUnit struct {
	store      UploadWorkStore
	processor  UploadProcessUnit
	candidate  uploads.WorkCandidate
	platform   uploads.WorkerPlatformContext
	leaseOwner string
}

func (unit uploadProcessWorkerUnit) ResolveSource(ctx context.Context, source SourceRef) (ResolvedSource, error) {
	if source.Type != uploads.UploadWorkerSourceType || source.ID != unit.candidate.UploadID {
		return ResolvedSource{}, ErrInvalidWorkerSource
	}
	resolved, err := unit.store.ResolveUploadWorkerScope(ctx, unit.platform, source.ID)
	if err != nil {
		return ResolvedSource{}, err
	}
	return ResolvedSource{TenantID: resolved.Scope.TenantID, ObjectID: resolved.UploadID}, nil
}

func (unit uploadProcessWorkerUnit) ProcessWorker(ctx context.Context, _ WorkerContext, resolved ResolvedSource) error {
	if resolved.ObjectID != unit.candidate.UploadID || resolved.TenantID != unit.candidate.Scope.TenantID {
		return ErrSpoofedTenant
	}
	return unit.processor.ProcessClaimedUploadWork(ctx, unit.candidate, unit.leaseOwner, unit.platform.RequestID)
}

func uploadWorkIdempotencyKey(uploadID string, workVersion int64) string {
	return fmt.Sprintf("%s:v%s", uploadID, strconv.FormatInt(workVersion, 10))
}
