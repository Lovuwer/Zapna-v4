package uploads

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
)

func TestUploadWorkerProcessorConfigurationMatchesDatabaseTimingPolicy(t *testing.T) {
	valid := UploadWorkerProcessorConfig{
		Storage: &finalizerUploadStorage{}, Scanner: workerProcessorScannerStub{}, AuditWriter: &audit.MemoryWriter{},
		LeaseDuration: 2 * time.Minute, RetryDelay: 5 * time.Second, PolicyRecheck: 30 * time.Second,
	}
	if _, err := NewUploadWorkerProcessor(valid); err != nil {
		t.Fatalf("valid timing policy rejected: %v", err)
	}
	for _, test := range []struct {
		name   string
		mutate func(*UploadWorkerProcessorConfig)
	}{
		{name: "lease below exact policy", mutate: func(config *UploadWorkerProcessorConfig) { config.LeaseDuration-- }},
		{name: "lease above exact policy", mutate: func(config *UploadWorkerProcessorConfig) { config.LeaseDuration++ }},
		{name: "retry below base", mutate: func(config *UploadWorkerProcessorConfig) { config.RetryDelay-- }},
		{name: "retry above base", mutate: func(config *UploadWorkerProcessorConfig) { config.RetryDelay++ }},
		{name: "policy below database minimum", mutate: func(config *UploadWorkerProcessorConfig) { config.PolicyRecheck = 5*time.Second - 1 }},
		{name: "policy above database maximum", mutate: func(config *UploadWorkerProcessorConfig) { config.PolicyRecheck = 5*time.Minute + 1 }},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			test.mutate(&candidate)
			if _, err := NewUploadWorkerProcessor(candidate); err == nil {
				t.Fatal("database-incompatible timing policy accepted")
			}
		})
	}
}

func TestUploadWorkerProcessorEmergencyPauseDefersSheetReadyAndPermitsRetry(t *testing.T) {
	now := time.Date(2026, 7, 27, 10, 30, 0, 0, time.UTC)
	for _, kind := range []UploadKind{KindStockSheet, KindFreshProduceSheet} {
		t.Run(string(kind), func(t *testing.T) {
			var signals []UploadWorkerSignal
			processor := &UploadWorkerProcessor{
				storage:       &sheetPolicyWorkerStorage{body: []byte("sku,quantity\napple,4\n")},
				now:           func() time.Time { return now },
				policyRecheck: 30 * time.Second,
				telemetry: UploadWorkerTelemetryFunc(func(_ context.Context, signal UploadWorkerSignal) {
					signals = append(signals, signal)
				}),
			}
			record := sheetPolicyWorkerRecord(kind)
			paused := &sheetPolicyWorkerQueries{guards: []coredb.V2029UploadGuardPolicy{{
				GuardKey: string(GuardEmergencyPause),
				Enabled:  true,
			}}}

			if err := processor.processContent(t.Context(), nil, paused, record, "worker-a", "request-a"); err != nil {
				t.Fatalf("paused processContent: %v", err)
			}
			if paused.completeCalls != 0 || len(paused.requeues) != 1 {
				t.Fatalf("paused persistence complete=%d requeues=%d", paused.completeCalls, len(paused.requeues))
			}
			requeue := paused.requeues[0]
			if requeue.FailureCode != "emergency_pause" ||
				!requeue.NextAttemptAt.Equal(now.Add(30*time.Second)) ||
				!requeue.UpdatedAt.Equal(now) ||
				requeue.TenantID != record.Scope.TenantID ||
				requeue.StoreID != record.Scope.StoreID ||
				requeue.OutletID != record.Scope.OutletID ||
				requeue.UploadID != record.UploadID ||
				requeue.ExpectedWorkVersion != record.WorkVersion ||
				requeue.LeaseOwner != "worker-a" {
				t.Fatalf("paused requeue = %#v", requeue)
			}
			if len(signals) != 1 || signals[0] != (UploadWorkerSignal{
				Kind: kind, Stage: UploadWorkerStageSheet, Outcome: UploadWorkerOutcomeBlocked,
			}) {
				t.Fatalf("paused signals = %#v", signals)
			}

			record.WorkVersion++
			resumed := &sheetPolicyWorkerQueries{}
			if err := processor.processContent(t.Context(), nil, resumed, record, "worker-b", "request-b"); err != nil {
				t.Fatalf("resumed processContent: %v", err)
			}
			if resumed.completeCalls != 1 || len(resumed.requeues) != 0 {
				t.Fatalf("resumed persistence complete=%d requeues=%d", resumed.completeCalls, len(resumed.requeues))
			}
		})
	}
}

func TestUploadWorkerProcessorUnhealthyGuardSnapshotFailsClosedToSheetRetry(t *testing.T) {
	now := time.Date(2026, 7, 27, 10, 30, 0, 0, time.UTC)
	processor := &UploadWorkerProcessor{
		storage:       &sheetPolicyWorkerStorage{body: []byte("sku,quantity\napple,4\n")},
		now:           func() time.Time { return now },
		policyRecheck: 30 * time.Second,
	}
	queries := &sheetPolicyWorkerQueries{guardErr: context.DeadlineExceeded}

	if err := processor.processContent(
		t.Context(), nil, queries, sheetPolicyWorkerRecord(KindStockSheet), "worker-a", "request-a",
	); err != nil {
		t.Fatalf("processContent: %v", err)
	}
	if queries.completeCalls != 0 || len(queries.requeues) != 1 ||
		queries.requeues[0].FailureCode != "guard_snapshot_dependency_unavailable" {
		t.Fatalf("fail-closed persistence complete=%d requeues=%#v", queries.completeCalls, queries.requeues)
	}
}

func TestUploadWorkerProcessorRechecksSheetPauseUnderCompletionLock(t *testing.T) {
	now := time.Date(2026, 7, 27, 10, 30, 0, 0, time.UTC)
	processor := &UploadWorkerProcessor{
		storage:       &sheetPolicyWorkerStorage{body: []byte("sku,quantity\napple,4\n")},
		now:           func() time.Time { return now },
		policyRecheck: 30 * time.Second,
	}
	queries := &sheetPolicyWorkerQueries{guardSnapshots: [][]coredb.V2029UploadGuardPolicy{
		nil,
		{{GuardKey: string(GuardEmergencyPause), Enabled: true}},
	}}

	if err := processor.processContent(
		t.Context(), nil, queries, sheetPolicyWorkerRecord(KindFreshProduceSheet), "worker-a", "request-a",
	); err != nil {
		t.Fatalf("processContent: %v", err)
	}
	if queries.lockCalls != 1 || queries.guardReads != 2 || queries.completeCalls != 0 ||
		len(queries.requeues) != 1 || queries.requeues[0].FailureCode != "emergency_pause" {
		t.Fatalf(
			"completion fencing lock=%d reads=%d complete=%d requeues=%#v",
			queries.lockCalls, queries.guardReads, queries.completeCalls, queries.requeues,
		)
	}
}

func TestUploadWorkerProcessorPersistsVariantAuthorityAtomically(t *testing.T) {
	writes := []processedVariantWriteResult{
		{PublicReference: "/variants/staging/" + strings.Repeat("a", 64), OpaqueReference: strings.Repeat("a", 64), StorageReferenceEnvelope: bytes.Repeat([]byte{0x91}, 96)},
		{PublicReference: "https://images.example.test/assets/variants/staging/" + strings.Repeat("b", 64), OpaqueReference: strings.Repeat("b", 64), StorageReferenceEnvelope: bytes.Repeat([]byte{0x92}, 97)},
	}
	references, opaque, sealed, err := processedVariantAuthorityColumns(writes)
	if err != nil {
		t.Fatalf("processedVariantAuthorityColumns: %v", err)
	}
	if len(references) != 2 || len(opaque) != 2 || len(sealed) != 2 ||
		references[0] != writes[0].PublicReference || opaque[1] != writes[1].OpaqueReference || !bytes.Equal(sealed[0], writes[0].StorageReferenceEnvelope) {
		t.Fatalf("authority columns refs=%v opaque=%v sealed lengths=%d/%d", references, opaque, len(sealed[0]), len(sealed[1]))
	}
	sealed[0][0] ^= 0xff
	if bytes.Equal(sealed[0], writes[0].StorageReferenceEnvelope) {
		t.Fatal("authority columns alias storage result envelope")
	}
}

func TestUploadWorkerProcessorRejectsVariantAuthorityMissingAnyAtomicField(t *testing.T) {
	valid := processedVariantWriteResult{
		PublicReference: "/variants/staging/" + strings.Repeat("a", 64),
		OpaqueReference: strings.Repeat("a", 64), StorageReferenceEnvelope: bytes.Repeat([]byte{0x93}, 96),
	}
	for _, test := range []struct {
		name   string
		mutate func(*processedVariantWriteResult)
	}{
		{name: "public reference", mutate: func(value *processedVariantWriteResult) { value.PublicReference = "" }},
		{name: "relative prefixed pathname", mutate: func(value *processedVariantWriteResult) {
			value.PublicReference = "/assets/variants/staging/" + value.OpaqueReference
		}},
		{name: "dot segment pathname", mutate: func(value *processedVariantWriteResult) {
			value.PublicReference = "https://images.example.test/assets/../variants/staging/" + value.OpaqueReference
		}},
		{name: "wrong pathname", mutate: func(value *processedVariantWriteResult) {
			value.PublicReference = "https://images.example.test/assets/staging/" + value.OpaqueReference
		}},
		{name: "oversized safe reference", mutate: func(value *processedVariantWriteResult) {
			value.PublicReference = "https://images.example.test/" + strings.Repeat("a", 2000) + "/variants/staging/" + value.OpaqueReference
		}},
		{name: "opaque reference", mutate: func(value *processedVariantWriteResult) { value.OpaqueReference = "" }},
		{name: "sealed envelope", mutate: func(value *processedVariantWriteResult) { value.StorageReferenceEnvelope = nil }},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			test.mutate(&candidate)
			if _, _, _, err := processedVariantAuthorityColumns([]processedVariantWriteResult{candidate}); err == nil {
				t.Fatal("missing authority field accepted")
			}
		})
	}
}

func TestUploadWorkerRetryDelayUsesBoundedExponentialBackoff(t *testing.T) {
	processor := &UploadWorkerProcessor{retryDelay: 5 * time.Second}
	for _, test := range []struct {
		attempt int32
		want    time.Duration
	}{
		{attempt: 1, want: 5 * time.Second},
		{attempt: 2, want: 10 * time.Second},
		{attempt: 6, want: 160 * time.Second},
		{attempt: 7, want: 5 * time.Minute},
		{attempt: 100, want: 5 * time.Minute},
	} {
		if got := processor.retryDelayForAttempt(test.attempt); got != test.want {
			t.Fatalf("attempt %d delay=%s want=%s", test.attempt, got, test.want)
		}
	}
}

type workerProcessorScannerStub struct{}

func (workerProcessorScannerStub) Scan(context.Context, io.Reader) (ScanResult, error) {
	return ScanResult{Outcome: ScannerClean}, nil
}

type sheetPolicyWorkerStorage struct {
	UploadStorage
	body []byte
}

func (storage *sheetPolicyWorkerStorage) OpenFinalized(
	context.Context,
	storageReferenceContext,
	[]byte,
	int64,
) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(storage.body)), nil
}

type sheetPolicyWorkerQueries struct {
	coredb.V2029QueryModule
	guards        []coredb.V2029UploadGuardPolicy
	guardSnapshots [][]coredb.V2029UploadGuardPolicy
	guardErr      error
	guardReads    int
	lockCalls     int
	requeues      []coredb.RequeueV2029ProcessingFailureParams
	completeCalls int
}

func (queries *sheetPolicyWorkerQueries) ListV2029UploadGuardSnapshot(
	context.Context,
	coredb.ListV2029UploadGuardSnapshotParams,
) ([]coredb.V2029UploadGuardPolicy, error) {
	if queries.guardReads < len(queries.guardSnapshots) {
		rows := queries.guardSnapshots[queries.guardReads]
		queries.guardReads++
		return append([]coredb.V2029UploadGuardPolicy(nil), rows...), queries.guardErr
	}
	queries.guardReads++
	return append([]coredb.V2029UploadGuardPolicy(nil), queries.guards...), queries.guardErr
}

func (queries *sheetPolicyWorkerQueries) LockV2029UploadGuardScope(
	context.Context,
	coredb.LockV2029UploadGuardScopeParams,
) error {
	queries.lockCalls++
	return nil
}

func (queries *sheetPolicyWorkerQueries) RequeueV2029ProcessingFailure(
	_ context.Context,
	params coredb.RequeueV2029ProcessingFailureParams,
) (coredb.V2029UploadObject, error) {
	queries.requeues = append(queries.requeues, params)
	return coredb.V2029UploadObject{}, nil
}

func (queries *sheetPolicyWorkerQueries) CompleteV2029UploadProcessing(
	context.Context,
	coredb.CompleteV2029UploadProcessingParams,
) (coredb.V2029UploadObject, error) {
	queries.completeCalls++
	return coredb.V2029UploadObject{}, nil
}

func sheetPolicyWorkerRecord(kind UploadKind) uploadRecord {
	return uploadRecord{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     kind, State: StateProcessing, ScanState: ScanClean,
		ProcessingState: ProcessingInProgress, DetectedContentType: MIMETextCSV,
		FinalSizeBytes: 22, ContentSHA256: strings.Repeat("a", 64),
		StorageReferenceEnvelope: []byte("sealed"), WorkVersion: 7,
	}
}
