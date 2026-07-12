package uploads

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

func TestUploadMetadataShapesOnlySafeProjection(t *testing.T) {
	store := &memoryAccessStore{record: finalizeRequestedRecord()}
	service := NewUploadAccessService(store, time.Now)
	request := validFinalizeCommand().Request

	metadata, err := service.Metadata(context.Background(), request, store.record.UploadID)
	if err != nil {
		t.Fatalf("Metadata: %v", err)
	}
	if metadata.UploadID != store.record.UploadID || metadata.Scope != store.record.Scope || metadata.OriginalFilename != "stock.csv" {
		t.Fatalf("metadata = %#v", metadata)
	}
}

func TestUploadCancelRequiresSameUploaderPendingStateAndAtomicAudit(t *testing.T) {
	for _, test := range []struct {
		name      string
		actorID   string
		state     LifecycleState
		auditFail bool
		wantErr   error
	}{
		{name: "same uploader", actorID: finalizeRequestedRecord().UploadedByActorID, state: StateRequested},
		{name: "other owner", actorID: "00000000-0000-4000-8000-000000000099", state: StateRequested, wantErr: ErrUploadCancellationDenied},
		{name: "ready", actorID: finalizeRequestedRecord().UploadedByActorID, state: StateReady, wantErr: ErrUploadNotFound},
		{name: "audit failure", actorID: finalizeRequestedRecord().UploadedByActorID, state: StateRequested, auditFail: true, wantErr: ErrUploadDependency},
	} {
		t.Run(test.name, func(t *testing.T) {
			record := finalizeRequestedRecord()
			record.State = test.state
			store := &memoryAccessStore{record: record, auditFail: test.auditFail}
			service := NewUploadAccessService(store, func() time.Time { return time.Date(2026, 7, 12, 11, 0, 0, 0, time.UTC) })
			request := validFinalizeCommand().Request
			request.ActorID = test.actorID

			metadata, err := service.Cancel(context.Background(), request, record.UploadID)
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("Cancel error = %v", err)
				}
				if store.record.State != test.state {
					t.Fatalf("failed cancellation persisted state %s", store.record.State)
				}
				return
			}
			if err != nil {
				t.Fatalf("Cancel: %v", err)
			}
			if metadata.State != StateCancelled || store.record.State != StateCancelled || len(store.audits) != 1 {
				t.Fatalf("metadata=%#v record=%#v audits=%d", metadata, store.record, len(store.audits))
			}
		})
	}
}

type memoryAccessStore struct {
	record    uploadRecord
	audits    []audit.Entry
	auditFail bool
}

func (store *memoryAccessStore) WithAccessTenant(_ context.Context, _ UploadRequestContext, fn func(context.Context, uploadAccessTransaction) error) error {
	beforeRecord := store.record
	beforeAudits := append([]audit.Entry(nil), store.audits...)
	err := fn(context.Background(), store)
	if err != nil {
		store.record = beforeRecord
		store.audits = beforeAudits
	}
	return err
}

func (store *memoryAccessStore) GetSafeMetadata(_ context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	if uploadID != store.record.UploadID || !scope.Matches(store.record.Scope) || store.record.State == StateDeleted {
		return uploadRecord{}, ErrUploadNotFound
	}
	return store.record, nil
}

func (store *memoryAccessStore) GetForCancel(_ context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	if uploadID != store.record.UploadID || !scope.Matches(store.record.Scope) || !cancellableState(store.record.State) {
		return uploadRecord{}, ErrUploadNotFound
	}
	return store.record, nil
}

func (store *memoryAccessStore) Cancel(_ context.Context, expected uploadRecord, actorID string, at time.Time) (uploadRecord, error) {
	if expected.WorkVersion != store.record.WorkVersion || actorID != store.record.UploadedByActorID {
		return uploadRecord{}, ErrUploadStateConflict
	}
	store.record.State = StateCancelled
	store.record.ScanState = ScanNotRequired
	store.record.ProcessingState = ProcessingNotStarted
	store.record.WorkVersion++
	store.record.UpdatedAt = at
	return store.record, nil
}

func (store *memoryAccessStore) WriteAudit(_ context.Context, entry audit.Entry) error {
	if store.auditFail {
		return errors.New("audit unavailable")
	}
	store.audits = append(store.audits, entry)
	return nil
}
