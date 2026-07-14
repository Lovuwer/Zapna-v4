package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

func TestUploadFinalizePersistsEveryStageBeforeDurableScanEnqueue(t *testing.T) {
	body := []byte("sku,qty\nopaque,1\n")
	store := newMemoryFinalizationStore(finalizeRequestedRecord(), healthyCreateGuards())
	storage := newFinalizerStorage(body)
	finalizer := newUploadFinalizerForTest(store, storage)

	result, err := finalizer.Finalize(context.Background(), validFinalizeCommand())
	if err != nil {
		t.Fatalf("Finalize: %v", err)
	}
	if result.Metadata.State != StateScanQueued || result.Metadata.ScanState != ScanQueued {
		t.Fatalf("result = %#v", result)
	}
	wantStages := []LifecycleState{StateUploaded, StateFinalizePending, StateScanQueued}
	if len(store.stages) != len(wantStages) {
		t.Fatalf("stages = %#v", store.stages)
	}
	for index := range wantStages {
		if store.stages[index] != wantStages[index] {
			t.Fatalf("stages = %#v, want %#v", store.stages, wantStages)
		}
	}
	if storage.inspectCalls != 1 || storage.openCalls != 1 || storage.closeCalls != 1 {
		t.Fatalf("provider calls inspect=%d open=%d close=%d", storage.inspectCalls, storage.openCalls, storage.closeCalls)
	}
	if len(store.audits) != 2 || store.audits[0].Action != "upload.finalize.requested" || store.audits[1].Action != "upload.finalize.executed" {
		t.Fatalf("audits = %#v", store.audits)
	}
}

func TestUploadFinalizeInvalidBytesFailValidationAndNeverEnqueue(t *testing.T) {
	body := []byte("PK\x03\x04not-an-xlsx")
	store := newMemoryFinalizationStore(finalizeRequestedRecord(), healthyCreateGuards())
	storage := newFinalizerStorage(body)
	finalizer := newUploadFinalizerForTest(store, storage)

	result, err := finalizer.Finalize(context.Background(), validFinalizeCommand())
	if !errors.Is(err, ErrUploadValidationFailed) {
		t.Fatalf("Finalize error = %v", err)
	}
	if result.Metadata.State != StateFailedValidation || store.record.State != StateFailedValidation {
		t.Fatalf("result=%#v record=%#v", result, store.record)
	}
	wantStages := []LifecycleState{StateUploaded, StateFinalizePending, StateFailedValidation}
	if len(store.stages) != len(wantStages) {
		t.Fatalf("validation stages = %#v", store.stages)
	}
	for index := range wantStages {
		if store.stages[index] != wantStages[index] {
			t.Fatalf("validation stages = %#v, want %#v", store.stages, wantStages)
		}
	}
	for _, stage := range store.stages {
		if stage == StateScanQueued {
			t.Fatalf("invalid upload was enqueued: %#v", store.stages)
		}
	}
}

func TestUploadFinalizeRetryResumesDurableUploadedAndFinalizePendingStages(t *testing.T) {
	for _, initial := range []LifecycleState{StateUploaded, StateFinalizePending} {
		t.Run(string(initial), func(t *testing.T) {
			body := []byte("sku,qty\nopaque,1\n")
			record := finalizeRequestedRecord()
			record.State = initial
			if initial == StateUploaded {
				record.WorkVersion = 1
			}
			if initial == StateFinalizePending {
				digest := sha256.Sum256(body)
				record.WorkVersion = 2
				record.DetectedContentType = MIMETextCSV
				record.FinalSizeBytes = int64(len(body))
				record.ContentSHA256 = hex.EncodeToString(digest[:])
				record.StorageReferenceEnvelope = []byte("sealed-finalized")
			}
			store := newMemoryFinalizationStore(record, healthyCreateGuards())
			storage := newFinalizerStorage(body)
			result, err := newUploadFinalizerForTest(store, storage).Finalize(context.Background(), validFinalizeCommand())
			if err != nil {
				t.Fatalf("Finalize: %v", err)
			}
			if result.Metadata.State != StateScanQueued {
				t.Fatalf("result = %#v", result)
			}
			if initial == StateUploaded && (storage.inspectCalls != 1 || storage.openCalls != 1) {
				t.Fatalf("uploaded resume provider calls inspect=%d open=%d", storage.inspectCalls, storage.openCalls)
			}
			if initial == StateFinalizePending && (storage.inspectCalls != 0 || storage.openCalls != 0) {
				t.Fatalf("finalize-pending resume repeated provider work inspect=%d open=%d", storage.inspectCalls, storage.openCalls)
			}
		})
	}
}

func TestUploadFinalizeRollsBackTerminalQueueWhenAtomicIdempotencyCompletionFails(t *testing.T) {
	body := []byte("sku,qty\nopaque,1\n")
	store := newMemoryFinalizationStore(finalizeRequestedRecord(), healthyCreateGuards())
	store.completionFail = true
	command := validFinalizeCommand()
	ctx := idempotency.ContextWithStoredResponseExecution(context.Background(), command.Request.Scope.TenantID, "upload.finalize.v1", "finalize-key")

	if _, err := newUploadFinalizerForTest(store, newFinalizerStorage(body)).Finalize(ctx, command); !errors.Is(err, ErrUploadDependency) {
		t.Fatalf("Finalize error = %v", err)
	}
	if store.record.State != StateFinalizePending || len(store.completions) != 0 {
		t.Fatalf("failed completion state=%s completions=%d", store.record.State, len(store.completions))
	}
}

func TestUploadFinalizeRetryNeverQueuesPersistedRejectedValidation(t *testing.T) {
	body := []byte("PK\x03\x04not-an-xlsx")
	store := newMemoryFinalizationStore(finalizeRequestedRecord(), healthyCreateGuards())
	store.completionFail = true
	command := validFinalizeCommand()
	ctx := idempotency.ContextWithStoredResponseExecution(context.Background(), command.Request.Scope.TenantID, "upload.finalize.v1", "invalid-finalize-key")
	finalizer := newUploadFinalizerForTest(store, newFinalizerStorage(body))

	if _, err := finalizer.Finalize(ctx, command); !errors.Is(err, ErrUploadDependency) {
		t.Fatalf("first Finalize error = %v", err)
	}
	if store.record.State != StateFinalizePending {
		t.Fatalf("interrupted rejection state = %s, want %s", store.record.State, StateFinalizePending)
	}

	store.completionFail = false
	result, err := finalizer.Finalize(ctx, command)
	if !errors.Is(err, ErrUploadValidationFailed) {
		t.Fatalf("retry Finalize error = %v", err)
	}
	if result.Metadata.State != StateFailedValidation || store.record.State != StateFailedValidation {
		t.Fatalf("retry result=%#v record=%#v", result, store.record)
	}
	for _, stage := range store.stages {
		if stage == StateScanQueued {
			t.Fatalf("persisted rejection was enqueued: %#v", store.stages)
		}
	}
}

func TestUploadFinalizeFailsClosedOnGuardOrProviderTruthMismatch(t *testing.T) {
	for _, test := range []struct {
		name    string
		guards  GuardSnapshot
		mutate  func(*finalizerUploadStorage)
		wantErr error
	}{
		{name: "guard", guards: GuardSnapshot{}, wantErr: ErrUploadGuardDisabled},
		{name: "content type", guards: healthyCreateGuards(), mutate: func(storage *finalizerUploadStorage) { storage.inspection.DeclaredContentType = MIMEImagePNG }, wantErr: ErrUploadValidationFailed},
		{name: "checksum", guards: healthyCreateGuards(), mutate: func(storage *finalizerUploadStorage) {
			storage.inspection.DeclaredChecksum = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x99}, 32))
		}, wantErr: ErrUploadValidationFailed},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := []byte("sku,qty\nopaque,1\n")
			store := newMemoryFinalizationStore(finalizeRequestedRecord(), test.guards)
			storage := newFinalizerStorage(body)
			if test.mutate != nil {
				test.mutate(storage)
			}
			_, err := newUploadFinalizerForTest(store, storage).Finalize(context.Background(), validFinalizeCommand())
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Finalize error = %v", err)
			}
			if store.record.State == StateScanQueued {
				t.Fatal("unsafe upload was enqueued")
			}
		})
	}
}

func newUploadFinalizerForTest(store UploadFinalizationStore, storage UploadStorage) *UploadFinalizer {
	return NewUploadFinalizer(UploadFinalizerConfig{
		Store:           store,
		Storage:         storage,
		ExecutorActorID: "00000000-0000-4000-8000-000000000079",
		Now:             func() time.Time { return time.Date(2026, 7, 12, 10, 0, 0, 0, time.UTC) },
	})
}

func validFinalizeCommand() FinalizeUploadCommand {
	return FinalizeUploadCommand{
		Request: UploadRequestContext{
			Scope:     finalizeRequestedRecord().Scope,
			ActorType: "tenant_member",
			ActorID:   "00000000-0000-4000-8000-000000000059",
			RequestID: "00000000-0000-4000-8000-000000000069",
			TraceID:   "trace-safe",
		},
		UploadID: finalizeRequestedRecord().UploadID,
	}
}

func finalizeRequestedRecord() uploadRecord {
	return uploadRecord{
		Scope:                    validCreateUploadCommand().Creation.Scope,
		UploadID:                 "018f0f52-8c17-7a2e-8c2f-67a18d63d001",
		Kind:                     KindStockSheet,
		State:                    StateRequested,
		OriginalFilename:         "stock.csv",
		DeclaredContentType:      MIMETextCSV,
		StorageReferenceEnvelope: []byte("sealed-pending"),
		ScanState:                ScanNotRequired,
		ProcessingState:          ProcessingNotStarted,
		UploadedByActorID:        "00000000-0000-4000-8000-000000000059",
		CreatedAt:                time.Date(2026, 7, 12, 9, 0, 0, 0, time.UTC),
		UpdatedAt:                time.Date(2026, 7, 12, 9, 0, 0, 0, time.UTC),
	}
}

type memoryFinalizationStore struct {
	record           uploadRecord
	guards           GuardSnapshot
	stages           []LifecycleState
	audits           []audit.Entry
	completions      []idempotency.StoredResponseCompletion
	completionFail   bool
	idempotencyStore idempotency.Store
}

func newMemoryFinalizationStore(record uploadRecord, guards GuardSnapshot) *memoryFinalizationStore {
	return &memoryFinalizationStore{record: record, guards: guards}
}

func (store *memoryFinalizationStore) WithFinalizeTenant(ctx context.Context, _ UploadRequestContext, fn func(context.Context, uploadFinalizationTransaction) error) error {
	before := store.record
	beforeStages := append([]LifecycleState(nil), store.stages...)
	beforeAudits := append([]audit.Entry(nil), store.audits...)
	beforeCompletions := append([]idempotency.StoredResponseCompletion(nil), store.completions...)
	err := fn(ctx, store)
	if err != nil {
		store.record = before
		store.stages = beforeStages
		store.audits = beforeAudits
		store.completions = beforeCompletions
		return err
	}
	return idempotency.CommitStoredResponseCompletion(ctx)
}

func (store *memoryFinalizationStore) CompleteStoredResponse(_ context.Context, completion idempotency.StoredResponseCompletion) error {
	if store.completionFail {
		return errors.New("idempotency completion unavailable")
	}
	if store.idempotencyStore != nil {
		if err := store.idempotencyStore.Complete(context.Background(), completion.TenantID, completion.Scope, completion.Key, completion.ResponseStatus, completion.ResponseBody); err != nil {
			return err
		}
	}
	store.completions = append(store.completions, completion)
	return nil
}

func (store *memoryFinalizationStore) GuardSnapshot(context.Context, Scope) GuardSnapshot {
	return store.guards
}

func (store *memoryFinalizationStore) GetForFinalize(_ context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	if uploadID != store.record.UploadID || !scope.Matches(store.record.Scope) {
		return uploadRecord{}, ErrUploadNotFound
	}
	return store.record, nil
}

func (store *memoryFinalizationStore) MarkUploaded(_ context.Context, expected uploadRecord, at time.Time) (uploadRecord, error) {
	if store.record.State != StateRequested || store.record.WorkVersion != expected.WorkVersion {
		return uploadRecord{}, ErrUploadStateConflict
	}
	store.record.State = StateUploaded
	store.record.WorkVersion++
	store.record.UpdatedAt = at
	store.stages = append(store.stages, StateUploaded)
	return store.record, nil
}

func (store *memoryFinalizationStore) MarkFinalizePending(_ context.Context, expected uploadRecord, detected DetectedUploadContent, sealed []byte, validationFailureCode string, at time.Time) (uploadRecord, error) {
	if store.record.State != StateUploaded || store.record.WorkVersion != expected.WorkVersion {
		return uploadRecord{}, ErrUploadStateConflict
	}
	store.record.State = StateFinalizePending
	store.record.WorkVersion++
	store.record.DetectedContentType = detected.ContentType
	store.record.FinalSizeBytes = detected.SizeBytes
	store.record.ContentSHA256 = detected.SHA256
	store.record.StorageReferenceEnvelope = append([]byte(nil), sealed...)
	store.record.FailureCode = optionalCanonicalFailureCode(validationFailureCode)
	store.record.UpdatedAt = at
	store.stages = append(store.stages, StateFinalizePending)
	return store.record, nil
}

func (store *memoryFinalizationStore) QueueForScan(_ context.Context, expected uploadRecord, at time.Time) (uploadRecord, error) {
	if store.record.State != StateFinalizePending || store.record.WorkVersion != expected.WorkVersion {
		return uploadRecord{}, ErrUploadStateConflict
	}
	store.record.State = StateScanQueued
	store.record.ScanState = ScanQueued
	store.record.WorkVersion++
	store.record.UpdatedAt = at
	store.stages = append(store.stages, StateScanQueued)
	return store.record, nil
}

func (store *memoryFinalizationStore) FailValidation(_ context.Context, expected uploadRecord, detected DetectedUploadContent, sealed []byte, _ string, at time.Time) (uploadRecord, error) {
	store.record = expected
	store.record.State = StateFailedValidation
	store.record.FailureCode = optionalCanonicalFailureCode(store.record.FailureCode)
	store.record.ScanState = ScanFailed
	store.record.ProcessingState = ProcessingFailed
	store.record.WorkVersion++
	store.record.DetectedContentType = detected.ContentType
	store.record.FinalSizeBytes = detected.SizeBytes
	store.record.ContentSHA256 = detected.SHA256
	store.record.StorageReferenceEnvelope = append([]byte(nil), sealed...)
	store.record.UpdatedAt = at
	store.stages = append(store.stages, StateFailedValidation)
	return store.record, nil
}

func (store *memoryFinalizationStore) WriteAudit(_ context.Context, entry audit.Entry) error {
	store.audits = append(store.audits, entry)
	return nil
}

type finalizerUploadStorage struct {
	body         []byte
	inspection   uploadObjectInspection
	inspectCalls int
	openCalls    int
	closeCalls   int
}

func newFinalizerStorage(body []byte) *finalizerUploadStorage {
	digest := sha256.Sum256(body)
	return &finalizerUploadStorage{
		body: append([]byte(nil), body...),
		inspection: uploadObjectInspection{
			VersionID:            "version-1",
			ContentLength:        int64(len(body)),
			DeclaredContentType:  MIMETextCSV,
			DeclaredChecksum:     base64.StdEncoding.EncodeToString(digest[:]),
			ServerSideEncryption: "aws:kms",
			KMSKeyID:             "kms-key",
		},
	}
}

func (*finalizerUploadStorage) CreatePendingReference(context.Context, storageReferenceContext) ([]byte, error) {
	return nil, errors.New("unexpected CreatePendingReference")
}

func (*finalizerUploadStorage) SignTransferTarget(context.Context, storageReferenceContext, []byte, uploadTransferConstraints) (signedTransferTarget, error) {
	return signedTransferTarget{}, errors.New("unexpected SignTransferTarget")
}

func (storage *finalizerUploadStorage) InspectPending(context.Context, storageReferenceContext, []byte) (uploadObjectInspection, error) {
	storage.inspectCalls++
	return storage.inspection, nil
}

func (*finalizerUploadStorage) SealFinalizedReference(storageReferenceContext, storageReferenceContext, []byte, string) ([]byte, error) {
	return []byte("sealed-finalized"), nil
}

func (storage *finalizerUploadStorage) OpenFinalized(context.Context, storageReferenceContext, []byte, int64) (io.ReadCloser, error) {
	storage.openCalls++
	return &recordingReadCloser{Reader: bytes.NewReader(storage.body), closed: &storage.closeCalls}, nil
}

func (*finalizerUploadStorage) PutProcessedVariant(context.Context, storageReferenceContext, processedVariantWrite) (processedVariantWriteResult, error) {
	return processedVariantWriteResult{}, errors.New("unexpected PutProcessedVariant")
}

func (*finalizerUploadStorage) OpenProcessedVariant(context.Context, variantStorageReferenceContext, []byte, int64) (processedVariantObject, error) {
	return processedVariantObject{}, errStorageReferenceInvalid
}

func (*finalizerUploadStorage) AbandonPending(context.Context, storageReferenceContext, []byte, string) error {
	return errors.New("unexpected AbandonPending")
}

func (*finalizerUploadStorage) DeleteFinalized(context.Context, storageReferenceContext, []byte) error {
	return nil
}

type recordingReadCloser struct {
	io.Reader
	closed *int
}

func (reader *recordingReadCloser) Close() error {
	*reader.closed++
	return nil
}
