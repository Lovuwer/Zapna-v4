package jobs

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
	"github.com/zapna/core/internal/uploads"
)

func TestUploadProcessRecordsQueueAgeAndLeaseReclaimMetrics(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(observability.ResetStorefrontRuntimeTelemetryForTest)
	telemetry, err := uploads.NewUploadObservability("test")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC)
	candidate := uploadWorkCandidate("11111111-1111-4111-8111-111111111107", 7)
	candidate.State = uploads.StateScanning
	candidate.LeaseExpiresAt = now.Add(-time.Minute)
	store := &recordingUploadWorkStore{
		candidates: []uploads.WorkCandidate{candidate},
		queueAges: map[uploads.UploadKind]time.Duration{
			uploads.KindStockSheet:        5 * time.Minute,
			uploads.KindFreshProduceSheet: 2 * time.Minute,
			uploads.KindProductImage:      0,
		},
	}
	scheduler, err := NewUploadProcessScheduler(UploadProcessSchedulerConfig{
		Store: store, Processor: &recordingUploadProcessUnit{}, Runner: directUploadTenantRunner{}, Telemetry: telemetry,
		WorkerOptions: WorkerRunOptions{IdempotencyStore: idempotency.NewMemoryStore(), AuditWriter: &audit.MemoryWriter{}},
		Now:           func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := scheduler.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	metricNames := map[string]int{}
	for _, sample := range observability.StorefrontMetricSamples() {
		metricNames[sample.Name]++
	}
	if metricNames["upload_scan_queue_oldest_age_seconds"] != len(uploads.UploadKinds()) || metricNames["upload_worker_lease_reclaims_total"] != 1 {
		t.Fatalf("upload scheduler metrics = %#v", metricNames)
	}
}

func TestUploadProcessUsesAuthoritativeTenantFencedVersionAndBoundedConcurrency(t *testing.T) {
	candidates := []uploads.WorkCandidate{
		uploadWorkCandidate("11111111-1111-4111-8111-111111111101", 10),
		uploadWorkCandidate("11111111-1111-4111-8111-111111111102", 20),
		uploadWorkCandidate("11111111-1111-4111-8111-111111111103", 30),
		uploadWorkCandidate("11111111-1111-4111-8111-111111111104", 40),
	}
	store := &recordingUploadWorkStore{candidates: candidates}
	processor := &recordingUploadProcessUnit{delay: 20 * time.Millisecond}
	scheduler, err := NewUploadProcessScheduler(UploadProcessSchedulerConfig{
		Store: store, Processor: processor, Runner: directUploadTenantRunner{},
		WorkerOptions: WorkerRunOptions{
			IdempotencyStore: idempotency.NewMemoryStore(), AuditWriter: &audit.MemoryWriter{},
		},
		Now:         func() time.Time { return time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC) },
		Concurrency: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := scheduler.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if processor.calls != len(candidates) || processor.maximumActive != 2 {
		t.Fatalf("processor calls=%d maximum_active=%d", processor.calls, processor.maximumActive)
	}
	for _, candidate := range candidates {
		if got := uploadWorkIdempotencyKey(candidate.UploadID, candidate.WorkVersion+1); got != candidate.UploadID+":v"+workVersionString(candidate.WorkVersion+1) {
			t.Fatalf("idempotency key = %q", got)
		}
	}
	if store.resolveCalls != len(candidates)*2 {
		t.Fatalf("resolve calls = %d", store.resolveCalls)
	}
}

func TestUploadProcessRejectsDiscoveredTenantMismatchBeforeProcessing(t *testing.T) {
	candidate := uploadWorkCandidate("11111111-1111-4111-8111-111111111105", 4)
	store := &recordingUploadWorkStore{candidates: []uploads.WorkCandidate{candidate}, resolvedTenant: "22222222-2222-4222-8222-222222222222"}
	processor := &recordingUploadProcessUnit{}
	scheduler, err := NewUploadProcessScheduler(UploadProcessSchedulerConfig{
		Store: store, Processor: processor, Runner: directUploadTenantRunner{},
		WorkerOptions: WorkerRunOptions{
			IdempotencyStore: idempotency.NewMemoryStore(), AuditWriter: &audit.MemoryWriter{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	err = scheduler.RunOnce(context.Background())
	if !errors.Is(err, ErrSpoofedTenant) || processor.calls != 0 {
		t.Fatalf("error=%v processor_calls=%d", err, processor.calls)
	}
}

func TestUploadProcessRunPerformsImmediatePass(t *testing.T) {
	candidate := uploadWorkCandidate("11111111-1111-4111-8111-111111111106", 7)
	store := &recordingUploadWorkStore{candidates: []uploads.WorkCandidate{candidate}}
	ctx, cancel := context.WithCancel(context.Background())
	processor := &recordingUploadProcessUnit{afterCall: cancel}
	scheduler, err := NewUploadProcessScheduler(UploadProcessSchedulerConfig{
		Store: store, Processor: processor, Runner: directUploadTenantRunner{}, PollInterval: time.Minute,
		WorkerOptions: WorkerRunOptions{
			IdempotencyStore: idempotency.NewMemoryStore(), AuditWriter: &audit.MemoryWriter{},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := scheduler.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v", err)
	}
	if processor.calls != 1 {
		t.Fatalf("immediate processor calls = %d", processor.calls)
	}
}

func uploadWorkCandidate(uploadID string, version int64) uploads.WorkCandidate {
	return uploads.WorkCandidate{
		Scope: uploads.Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: uploadID, Kind: uploads.KindStockSheet, State: uploads.StateScanQueued,
		ScanState: uploads.ScanQueued, ProcessingState: uploads.ProcessingNotStarted, WorkVersion: version,
	}
}

type recordingUploadWorkStore struct {
	mu             sync.Mutex
	candidates     []uploads.WorkCandidate
	resolvedTenant string
	resolveCalls   int
	queueAges      map[uploads.UploadKind]time.Duration
}

func (store *recordingUploadWorkStore) DiscoverUploadWork(context.Context, uploads.WorkerPlatformContext, time.Time, int32) ([]uploads.WorkCandidate, error) {
	return append([]uploads.WorkCandidate(nil), store.candidates...), nil
}

func (store *recordingUploadWorkStore) OldestScanQueueAges(context.Context, uploads.WorkerPlatformContext, time.Time) (map[uploads.UploadKind]time.Duration, error) {
	return store.queueAges, nil
}

func (store *recordingUploadWorkStore) ResolveUploadWorkerScope(_ context.Context, _ uploads.WorkerPlatformContext, uploadID string) (uploads.WorkerScope, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.resolveCalls++
	for _, candidate := range store.candidates {
		if candidate.UploadID == uploadID {
			tenantID := candidate.Scope.TenantID
			if store.resolvedTenant != "" {
				tenantID = store.resolvedTenant
			}
			return uploads.WorkerScope{Scope: uploads.Scope{TenantID: tenantID, StoreID: candidate.Scope.StoreID, OutletID: candidate.Scope.OutletID}, UploadID: uploadID}, nil
		}
	}
	return uploads.WorkerScope{}, uploads.ErrUploadNotFound
}

type recordingUploadProcessUnit struct {
	mu            sync.Mutex
	delay         time.Duration
	afterCall     func()
	calls         int
	active        int
	maximumActive int
}

func (processor *recordingUploadProcessUnit) ClaimUploadWork(_ context.Context, candidate uploads.WorkCandidate, leaseOwner string, requestID string) (uploads.WorkCandidate, error) {
	if leaseOwner == "" || requestID == "" {
		return uploads.WorkCandidate{}, errors.New("missing claim identity")
	}
	candidate.WorkVersion++
	if candidate.State == uploads.StateScanQueued {
		candidate.State = uploads.StateScanning
	}
	return candidate, nil
}

func (processor *recordingUploadProcessUnit) ProcessClaimedUploadWork(_ context.Context, _ uploads.WorkCandidate, leaseOwner string, _ string) error {
	if leaseOwner == "" {
		return errors.New("missing lease owner")
	}
	processor.mu.Lock()
	processor.calls++
	processor.active++
	if processor.active > processor.maximumActive {
		processor.maximumActive = processor.active
	}
	processor.mu.Unlock()
	time.Sleep(processor.delay)
	processor.mu.Lock()
	processor.active--
	afterCall := processor.afterCall
	processor.mu.Unlock()
	if afterCall != nil {
		afterCall()
	}
	return nil
}

type directUploadTenantRunner struct{}

func (directUploadTenantRunner) WithTenant(ctx context.Context, _ TenantWork, fn func(context.Context) error) error {
	return fn(ctx)
}

func workVersionString(value int64) string {
	if value == 0 {
		return "0"
	}
	var digits [20]byte
	position := len(digits)
	for value > 0 {
		position--
		digits[position] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[position:])
}
