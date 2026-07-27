package uploads

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	coredb "github.com/zapna/core/internal/db"
)

func TestFreshProducePolicyAndKindContract(t *testing.T) {
	wantKinds := []UploadKind{KindStockSheet, KindFreshProduceSheet, KindProductImage}
	gotKinds := UploadKinds()
	if !reflect.DeepEqual(gotKinds, wantKinds) {
		t.Fatalf("upload kinds = %v, want %v", gotKinds, wantKinds)
	}
	gotKinds[0] = "mutated"
	if !reflect.DeepEqual(UploadKinds(), wantKinds) {
		t.Fatal("UploadKinds returned mutable authority")
	}
	if got := AllowedContentTypes(KindFreshProduceSheet); !reflect.DeepEqual(got, []string{MIMETextCSV, MIMEXLSX}) {
		t.Fatalf("fresh content types = %v", got)
	}
	if MaxBytesForKind(KindFreshProduceSheet) != MaxStockSheetBytes {
		t.Fatalf("fresh maximum bytes = %d", MaxBytesForKind(KindFreshProduceSheet))
	}
	blocked := UploadStatus{State: StateProcessing, ScanState: ScanClean, ProcessingState: ProcessingBlockedByPolicy}
	if ValidateStateTransition(
		KindFreshProduceSheet,
		UploadStatus{State: StateProcessing, ScanState: ScanClean, ProcessingState: ProcessingInProgress},
		blocked,
	).OK() {
		t.Fatal("fresh sheet entered product-image-only blocked policy")
	}
}

func TestFreshProduceGuardIsIndependentAndDefaultOff(t *testing.T) {
	wantKeys := []GuardKey{
		GuardStockSheetEnabled,
		GuardFreshProduceSheetEnabled,
		GuardProductImageEnabled,
		GuardScanEnforce,
		GuardPublicVariantsEnabled,
		GuardEmergencyPause,
	}
	if got := GuardKeys(); !reflect.DeepEqual(got, wantKeys) {
		t.Fatalf("guard keys = %v, want %v", got, wantKeys)
	}
	if CompiledGuardDefaults().FreshProduceSheetCreateEnabled() {
		t.Fatal("fresh guard defaulted on")
	}
	snapshot := ResolveGuardSnapshot([]GuardPolicyRow{{Key: GuardFreshProduceSheetEnabled, Enabled: true}}, nil)
	if !snapshot.FreshProduceSheetCreateEnabled() || snapshot.StockSheetCreateEnabled() {
		t.Fatalf("fresh guard leaked into stock: %#v", snapshot)
	}
	decision := EvaluateGuard(PolicyCreate, KindFreshProduceSheet, snapshot)
	if !decision.Allowed {
		t.Fatalf("fresh create denied: %#v", decision)
	}
}

func TestFreshProduceContentSafetyReadinessAndRecoveryReuseStockAuthority(t *testing.T) {
	const csv = "sku,quantity\napple,4\n"
	detected, validation := DetectUploadContent(strings.NewReader(csv), KindFreshProduceSheet)
	if !validation.OK() || detected.ContentType != MIMETextCSV {
		t.Fatalf("fresh detection = %#v validation=%#v", detected, validation)
	}
	safety, err := InspectStockSheetSafety(strings.NewReader(csv), MIMETextCSV, KindFreshProduceSheet)
	if err != nil || !safety.Safe {
		t.Fatalf("fresh safety = %#v err=%v", safety, err)
	}
	if mismatch, err := InspectStockSheetSafety(strings.NewReader(csv), MIMETextCSV, KindProductImage); err == nil || mismatch.Safe {
		t.Fatalf("non-sheet detector assertion = %#v err=%v", mismatch, err)
	}

	scope := Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
	readyAt := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	readiness, err := evaluateCleanStockSheetReadiness(cleanStockSheetEligibility{
		Scope: scope, UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindFreshProduceSheet,
		State: StateReady, ScanState: ScanClean, ProcessingState: ProcessingComplete,
		DetectedContentType: MIMETextCSV, FinalSizeBytes: int64(len(csv)),
		ContentSHA256: strings.Repeat("a", 64), ReadyAt: readyAt,
	}, scope, "44444444-4444-4444-8444-444444444444")
	if err != nil || readiness.Kind != KindFreshProduceSheet {
		t.Fatalf("fresh readiness = %#v err=%v", readiness, err)
	}
	freshID, err := recoveryLogicalID(recoveryObjectIdentity{
		Scope: scope, UploadID: readiness.UploadID, Kind: KindFreshProduceSheet, Present: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	stockID, err := recoveryLogicalID(recoveryObjectIdentity{
		Scope: scope, UploadID: readiness.UploadID, Kind: KindStockSheet, Present: true,
	})
	if err != nil || stockID == freshID {
		t.Fatalf("cross-kind recovery IDs stock=%q fresh=%q err=%v", stockID, freshID, err)
	}
}

func TestFreshProduceScopeStorageAndTelemetryAreKindBound(t *testing.T) {
	scope, err := createIdempotencyScope(KindFreshProduceSheet)
	if err != nil || scope != "upload.create.fresh_produce_sheet.v1" {
		t.Fatalf("fresh create scope = %q err=%v", scope, err)
	}
	referenceContext := storageReferenceContext{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindFreshProduceSheet,
	}
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{
		ID: "fresh-primary", Material: bytes.Repeat([]byte{0x42}, 32),
	})
	for _, phase := range []storageReferencePhase{storageReferencePending, storageReferenceFinalized} {
		referenceContext.Phase = phase
		if err := validateStorageReferenceContext(referenceContext); err != nil {
			t.Fatalf("fresh %s storage context: %v", phase, err)
		}
		reference := storageReference{
			Provider: "s3", Bucket: "private-uploads", ObjectKey: "opaque/fresh",
		}
		if phase == storageReferenceFinalized {
			reference.VersionID = "version-1"
		}
		sealed, err := keyring.seal(referenceContext, reference)
		if err != nil {
			t.Fatal(err)
		}
		for _, otherKind := range []UploadKind{KindStockSheet, KindProductImage} {
			other := referenceContext
			other.Kind = otherKind
			if _, err := keyring.open(other, sealed); !errors.Is(err, errStorageReferenceAuthentication) {
				t.Fatalf("fresh %s reference opened as %s: %v", phase, otherKind, err)
			}
		}
	}
	if !validUploadWorkerSignal(UploadWorkerSignal{
		Kind: KindFreshProduceSheet, Stage: UploadWorkerStageSheet, Outcome: UploadWorkerOutcomeReady,
	}) {
		t.Fatal("fresh worker telemetry rejected")
	}
	if !validUploadHTTPEvent(UploadHTTPEvent{
		Operation: UploadOperationCreate, Kind: KindFreshProduceSheet, Result: UploadResultAccepted,
		ProblemCode: "none", RequestID: "55555555-5555-4555-8555-555555555555",
	}) {
		t.Fatal("fresh HTTP telemetry rejected")
	}
}

func TestFreshProduceQueueAgesAreBoundedByExactKind(t *testing.T) {
	now := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	ages, err := uploadQueueAges([]coredb.V2029OldestScanQueueTime{
		{Kind: string(KindStockSheet), OldestFinalizedAt: now.Add(-time.Minute)},
		{Kind: string(KindFreshProduceSheet), OldestFinalizedAt: now.Add(-2 * time.Minute)},
		{Kind: string(KindProductImage), OldestFinalizedAt: now.Add(-3 * time.Minute)},
	}, now)
	if err != nil || len(ages) != 3 || ages[KindStockSheet] != time.Minute ||
		ages[KindFreshProduceSheet] != 2*time.Minute || ages[KindProductImage] != 3*time.Minute {
		t.Fatalf("queue ages = %#v err=%v", ages, err)
	}
	if _, err := uploadQueueAges([]coredb.V2029OldestScanQueueTime{
		{Kind: "unknown", OldestFinalizedAt: now},
	}, now); !errors.Is(err, ErrUploadConfiguration) {
		t.Fatalf("unknown queue kind error = %v", err)
	}
}

func TestFreshProduceWorkerFenceChangesAcrossLeaseTakeover(t *testing.T) {
	record := uploadRecord{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindFreshProduceSheet, WorkVersion: 7,
	}
	original := workerFence(record, "worker-original")
	record.WorkVersion++
	takeover := workerFence(record, "worker-takeover")
	if original.version != 7 || original.owner != "worker-original" ||
		takeover.version != 8 || takeover.owner != "worker-takeover" ||
		original.uploadID != takeover.uploadID {
		t.Fatalf("worker fences original=%#v takeover=%#v", original, takeover)
	}
}

func TestFreshProduceWorkerReusesSheetProcessingWithoutVariants(t *testing.T) {
	for _, test := range []struct {
		name      string
		body      []byte
		mime      string
		wantReady bool
	}{
		{name: "csv", body: []byte("sku,quantity\napple,4\n"), mime: MIMETextCSV, wantReady: true},
		{name: "xlsx", body: buildSafeSheetFixture(t), mime: MIMEXLSX, wantReady: true},
		{name: "unsafe formula", body: buildFormulaSheetFixture(t), mime: MIMEXLSX},
	} {
		t.Run(test.name, func(t *testing.T) {
			queries := &freshWorkerQueries{}
			processor := &UploadWorkerProcessor{
				storage: &freshWorkerStorage{body: test.body},
				now:     func() time.Time { return time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC) },
			}
			record := freshWorkerRecord(test.mime)
			if err := processor.processContent(t.Context(), nil, queries, record, "worker-a", "request-a"); err != nil {
				t.Fatalf("processContent: %v", err)
			}
			if test.wantReady && (queries.completeCalls != 1 || queries.failCalls != 0) {
				t.Fatalf("ready calls complete=%d fail=%d", queries.completeCalls, queries.failCalls)
			}
			if !test.wantReady && (queries.completeCalls != 0 || queries.failCalls != 1) {
				t.Fatalf("unsafe calls complete=%d fail=%d", queries.completeCalls, queries.failCalls)
			}
		})
	}
}

func TestFreshProduceWorkerScannerFailureInfectionAndStaleFence(t *testing.T) {
	for _, test := range []struct {
		name       string
		scanResult ScanResult
		scanErr    error
		stale      bool
	}{
		{name: "scanner unavailable", scanErr: ErrScannerUnavailable},
		{name: "infection", scanResult: ScanResult{Outcome: ScannerInfected}},
		{name: "stale infected worker", scanResult: ScanResult{Outcome: ScannerInfected}, stale: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			queries := &freshWorkerQueries{stale: test.stale}
			processor := &UploadWorkerProcessor{
				storage: &freshWorkerStorage{body: []byte("sku,quantity\napple,4\n")},
				scanner: freshWorkerScanner{result: test.scanResult, err: test.scanErr},
				now:     func() time.Time { return time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC) },
			}
			err := processor.processScan(t.Context(), queries, freshWorkerRecord(MIMETextCSV), "worker-a")
			if test.stale {
				if !errors.Is(err, ErrUploadStateConflict) {
					t.Fatalf("stale fence error = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("processScan: %v", err)
			}
			if test.scanErr != nil && queries.requeueCalls != 1 {
				t.Fatalf("scanner outage requeues = %d", queries.requeueCalls)
			}
			if test.scanResult.Outcome == ScannerInfected && queries.quarantineCalls != 1 {
				t.Fatalf("infection quarantines = %d", queries.quarantineCalls)
			}
		})
	}
}

func freshWorkerRecord(mime string) uploadRecord {
	return uploadRecord{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindFreshProduceSheet, State: StateProcessing, ScanState: ScanClean,
		ProcessingState: ProcessingInProgress, DetectedContentType: mime,
		FinalSizeBytes: 64, ContentSHA256: strings.Repeat("a", 64),
		StorageReferenceEnvelope: []byte("sealed"), WorkVersion: 7,
	}
}

type freshWorkerStorage struct {
	UploadStorage
	body []byte
}

func (storage *freshWorkerStorage) OpenFinalized(context.Context, storageReferenceContext, []byte, int64) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(storage.body)), nil
}

type freshWorkerScanner struct {
	result ScanResult
	err    error
}

func (scanner freshWorkerScanner) Scan(context.Context, io.Reader) (ScanResult, error) {
	return scanner.result, scanner.err
}

type freshWorkerQueries struct {
	coredb.V2029QueryModule
	completeCalls   int
	failCalls       int
	requeueCalls    int
	quarantineCalls int
	stale           bool
}

func (queries *freshWorkerQueries) CompleteV2029UploadProcessing(context.Context, coredb.CompleteV2029UploadProcessingParams) (coredb.V2029UploadObject, error) {
	queries.completeCalls++
	return coredb.V2029UploadObject{}, nil
}

func (queries *freshWorkerQueries) ListV2029UploadGuardSnapshot(context.Context, coredb.ListV2029UploadGuardSnapshotParams) ([]coredb.V2029UploadGuardPolicy, error) {
	return nil, nil
}

func (queries *freshWorkerQueries) LockV2029UploadGuardScope(context.Context, coredb.LockV2029UploadGuardScopeParams) error {
	return nil
}

func (queries *freshWorkerQueries) FailV2029UploadProcessing(context.Context, coredb.FailV2029UploadProcessingParams) (coredb.V2029UploadObject, error) {
	queries.failCalls++
	return coredb.V2029UploadObject{}, nil
}

func (queries *freshWorkerQueries) RequeueV2029ScannerTimeout(context.Context, coredb.RequeueV2029ScannerTimeoutParams) (coredb.V2029UploadObject, error) {
	queries.requeueCalls++
	return coredb.V2029UploadObject{}, nil
}

func (queries *freshWorkerQueries) MarkV2029UploadQuarantined(context.Context, coredb.MarkV2029UploadQuarantinedParams) (coredb.V2029UploadObject, error) {
	queries.quarantineCalls++
	if queries.stale {
		return coredb.V2029UploadObject{}, pgx.ErrNoRows
	}
	return coredb.V2029UploadObject{}, nil
}
