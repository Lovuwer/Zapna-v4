package uploads

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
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
	if len(store.audits) != 1 || store.audits[0].Action != "upload.metadata.read" || store.audits[0].Capability != "upload.metadata_read" {
		t.Fatalf("metadata audits = %#v", store.audits)
	}
}

func TestUploadMetadataFailsClosedWhenRequiredAuditFails(t *testing.T) {
	store := &memoryAccessStore{record: finalizeRequestedRecord(), auditFail: true}
	service := NewUploadAccessService(store, time.Now)

	if _, err := service.Metadata(context.Background(), validFinalizeCommand().Request, store.record.UploadID); !errors.Is(err, ErrUploadDependency) {
		t.Fatalf("Metadata error = %v", err)
	}
	if len(store.audits) != 0 {
		t.Fatalf("failed metadata read persisted audits = %#v", store.audits)
	}
}

func TestUploadAuthorizationProjectionIsNarrowAndAuditFree(t *testing.T) {
	store := &memoryAccessStore{record: finalizeRequestedRecord()}
	service := NewUploadAccessService(store, time.Now)

	projection, err := service.AuthorizationProjection(context.Background(), validFinalizeCommand().Request, store.record.UploadID)
	if err != nil {
		t.Fatalf("AuthorizationProjection: %v", err)
	}
	if projection.UploadedByActorID != store.record.UploadedByActorID || projection.State != store.record.State {
		t.Fatalf("projection = %#v", projection)
	}
	if len(store.audits) != 0 {
		t.Fatalf("authorization projection emitted audits = %#v", store.audits)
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

func TestUploadCancelRollsBackTerminalStateWhenAtomicIdempotencyCompletionFails(t *testing.T) {
	record := finalizeRequestedRecord()
	store := &memoryAccessStore{record: record, completionFail: true}
	service := NewUploadAccessService(store, time.Now)
	ctx := idempotency.ContextWithStoredResponseExecution(context.Background(), record.Scope.TenantID, "upload.cancel.v1", "cancel-key")

	if _, err := service.Cancel(ctx, validFinalizeCommand().Request, record.UploadID); !errors.Is(err, ErrUploadDependency) {
		t.Fatalf("Cancel error = %v", err)
	}
	if store.record.State != StateRequested || len(store.audits) != 0 || len(store.completions) != 0 {
		t.Fatalf("failed completion state=%s audits=%d completions=%d", store.record.State, len(store.audits), len(store.completions))
	}
}

type memoryAccessStore struct {
	record           uploadRecord
	audits           []audit.Entry
	auditFail        bool
	completions      []idempotency.StoredResponseCompletion
	completionFail   bool
	idempotencyStore idempotency.Store
}

func (store *memoryAccessStore) GetAuthorizationProjection(_ context.Context, scope Scope, uploadID string) (UploadAuthorizationProjection, error) {
	if uploadID != store.record.UploadID || !scope.Matches(store.record.Scope) || store.record.State == StateDeleted {
		return UploadAuthorizationProjection{}, ErrUploadNotFound
	}
	return UploadAuthorizationProjection{UploadedByActorID: store.record.UploadedByActorID, State: store.record.State}, nil
}

func (store *memoryAccessStore) WithAccessTenant(ctx context.Context, _ UploadRequestContext, fn func(context.Context, uploadAccessTransaction) error) error {
	beforeRecord := store.record
	beforeAudits := append([]audit.Entry(nil), store.audits...)
	beforeCompletions := append([]idempotency.StoredResponseCompletion(nil), store.completions...)
	err := fn(ctx, store)
	if err != nil {
		store.record = beforeRecord
		store.audits = beforeAudits
		store.completions = beforeCompletions
		return err
	}
	return idempotency.CommitStoredResponseCompletion(ctx)
}

func (store *memoryAccessStore) CompleteStoredResponse(_ context.Context, completion idempotency.StoredResponseCompletion) error {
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
