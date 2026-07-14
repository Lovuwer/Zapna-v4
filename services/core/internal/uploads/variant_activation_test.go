package uploads

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestVariantActivationInterruptionResumeAndHashedReport(t *testing.T) {
	store := newMemoryVariantActivationStore(3)
	storage := &memoryVariantActivationStorage{failAtCall: 2}
	service, err := NewVariantActivationService(VariantActivationServiceConfig{
		Store: store, Storage: storage, Scope: activationTestScope(), ActorID: VariantActivationActorID,
		ImageWorkersStopped: true, BatchSize: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err := service.Activate(context.Background(), "request-activation-1")
	if !errors.Is(err, ErrVariantActivationProvider) {
		t.Fatalf("first activation error = %v", err)
	}
	if report.Activated != 1 || store.activatedCount() != 1 {
		t.Fatalf("interrupted report=%+v activated=%d", report, store.activatedCount())
	}

	storage = &memoryVariantActivationStorage{}
	service, err = NewVariantActivationService(VariantActivationServiceConfig{
		Store: store, Storage: storage, Scope: activationTestScope(), ActorID: VariantActivationActorID,
		ImageWorkersStopped: true, BatchSize: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err = service.Activate(context.Background(), "request-activation-2")
	if err != nil {
		t.Fatalf("resume activation: %v", err)
	}
	if !report.Complete || report.Remaining != 0 || report.Activated != 2 || store.activatedCount() != 3 {
		t.Fatalf("resume report=%+v activated=%d", report, store.activatedCount())
	}
	for _, hashed := range report.ActivatedRowHashes {
		if !strings.HasPrefix(hashed, "sha256:") || strings.Contains(hashed, "variant-") {
			t.Fatalf("unsafe row identity in report: %q", hashed)
		}
	}
}

func TestVariantActivationProviderFailureRollsBackWholeBatchAndClosesGate(t *testing.T) {
	store := newMemoryVariantActivationStore(2)
	service, err := NewVariantActivationService(VariantActivationServiceConfig{
		Store: store, Storage: &memoryVariantActivationStorage{failAtCall: 2}, Scope: activationTestScope(),
		ActorID: VariantActivationActorID, ImageWorkersStopped: true, BatchSize: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err := service.Activate(context.Background(), "request-partial-rollback")
	if !errors.Is(err, ErrVariantActivationProvider) || report.Complete || store.activatedCount() != 0 {
		t.Fatalf("provider failure report=%+v error=%v activated=%d", report, err, store.activatedCount())
	}
}

func TestVariantActivationRequiresOfflineGuardAndStoppedWorkers(t *testing.T) {
	for _, test := range []struct {
		name           string
		offline        bool
		workersStopped bool
	}{
		{name: "public variant guard enabled", offline: false, workersStopped: true},
		{name: "workers running", offline: true, workersStopped: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := newMemoryVariantActivationStore(1)
			store.offline = test.offline
			storage := &memoryVariantActivationStorage{}
			service, err := NewVariantActivationService(VariantActivationServiceConfig{
				Store: store, Storage: storage, Scope: activationTestScope(), ActorID: VariantActivationActorID,
				ImageWorkersStopped: test.workersStopped, BatchSize: 1,
			})
			if !test.workersStopped {
				if !errors.Is(err, ErrVariantActivationConfiguration) {
					t.Fatalf("NewVariantActivationService error = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := service.Activate(context.Background(), "request-guard"); !errors.Is(err, ErrVariantActivationUnsafe) {
				t.Fatalf("Activate error = %v", err)
			}
			if storage.calls != 0 || store.activatedCount() != 0 {
				t.Fatal("unsafe activation reached provider or mutation")
			}
		})
	}
}

func TestVariantActivationRaceCannotOverwriteCommittedAuthority(t *testing.T) {
	store := newMemoryVariantActivationStore(1)
	store.raceOnFirstWrite = true
	service, err := NewVariantActivationService(VariantActivationServiceConfig{
		Store: store, Storage: &memoryVariantActivationStorage{}, Scope: activationTestScope(), ActorID: VariantActivationActorID,
		ImageWorkersStopped: true, BatchSize: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err := service.Activate(context.Background(), "request-race")
	if err != nil || !report.Complete || report.Remaining != 0 {
		t.Fatalf("race report=%+v error=%v", report, err)
	}
	if got := store.rows[0].opaqueReference; got != strings.Repeat("f", 64) {
		t.Fatalf("activation overwrote racing authority: %q", got)
	}
}

type memoryVariantActivationRow struct {
	candidate       variantActivationCandidate
	opaqueReference string
	sealedReference []byte
}

type memoryVariantActivationStore struct {
	rows             []memoryVariantActivationRow
	offline          bool
	raceOnFirstWrite bool
	writeAttempted   bool
}

func newMemoryVariantActivationStore(count int) *memoryVariantActivationStore {
	store := &memoryVariantActivationStore{offline: true}
	for index := 0; index < count; index++ {
		token := string(rune('a' + index))
		token = strings.Repeat(token, 64)
		store.rows = append(store.rows, memoryVariantActivationRow{candidate: variantActivationCandidate{
			Scope: activationTestScope(), VariantID: "variant-" + string(rune('1'+index)),
			UploadID: "44444444-4444-4444-8444-444444444444", VariantName: VariantThumbnail,
			SHA256: strings.Repeat("ab", 32), PublicReference: "/variants/staging/" + token, OpaqueReference: token,
		}})
	}
	return store
}

func (store *memoryVariantActivationStore) WithVariantActivationTenant(_ context.Context, request UploadRequestContext, fn func(context.Context, variantActivationTransaction) error) error {
	if request.Scope != activationTestScope() || request.ActorID != VariantActivationActorID {
		return ErrVariantActivationDenied
	}
	snapshot := make([]memoryVariantActivationRow, len(store.rows))
	copy(snapshot, store.rows)
	for index := range snapshot {
		snapshot[index].sealedReference = append([]byte(nil), snapshot[index].sealedReference...)
	}
	tx := &memoryVariantActivationTransaction{store: store, rows: snapshot}
	if err := fn(context.Background(), tx); err != nil {
		return err
	}
	store.rows = snapshot
	store.writeAttempted = tx.writeAttempted
	return nil
}

func (store *memoryVariantActivationStore) activatedCount() int {
	count := 0
	for _, row := range store.rows {
		if row.opaqueReference != "" && len(row.sealedReference) > 0 {
			count++
		}
	}
	return count
}

type memoryVariantActivationTransaction struct {
	store          *memoryVariantActivationStore
	rows           []memoryVariantActivationRow
	writeAttempted bool
}

func (tx *memoryVariantActivationTransaction) AcquireLock(context.Context, Scope) error { return nil }

func (tx *memoryVariantActivationTransaction) RequireOfflineState(context.Context, Scope) error {
	if !tx.store.offline {
		return ErrVariantActivationUnsafe
	}
	return nil
}

func (tx *memoryVariantActivationTransaction) ListCandidates(_ context.Context, _ Scope, limit int32) ([]variantActivationCandidate, error) {
	result := make([]variantActivationCandidate, 0, limit)
	for _, row := range tx.rows {
		if row.opaqueReference == "" && len(row.sealedReference) == 0 {
			result = append(result, row.candidate)
			if len(result) == int(limit) {
				break
			}
		}
	}
	return result, nil
}

func (tx *memoryVariantActivationTransaction) Activate(_ context.Context, candidate variantActivationCandidate, result processedVariantWriteResult) (bool, error) {
	tx.writeAttempted = true
	for index := range tx.rows {
		if tx.rows[index].candidate.VariantID != candidate.VariantID {
			continue
		}
		if tx.store.raceOnFirstWrite && !tx.store.writeAttempted {
			tx.rows[index].opaqueReference = strings.Repeat("f", 64)
			tx.rows[index].sealedReference = []byte("racing-authority")
			tx.store.writeAttempted = true
			return false, nil
		}
		if tx.rows[index].opaqueReference != "" || len(tx.rows[index].sealedReference) != 0 {
			return false, nil
		}
		tx.rows[index].opaqueReference = result.OpaqueReference
		tx.rows[index].sealedReference = append([]byte(nil), result.StorageReferenceEnvelope...)
		return true, nil
	}
	return false, nil
}

func (tx *memoryVariantActivationTransaction) CountPending(context.Context, Scope) (int64, error) {
	var count int64
	for _, row := range tx.rows {
		if row.opaqueReference == "" || len(row.sealedReference) == 0 {
			count++
		}
	}
	return count, nil
}

type memoryVariantActivationStorage struct {
	calls      int
	failAtCall int
}

func (storage *memoryVariantActivationStorage) ActivateProcessedVariant(_ context.Context, candidate variantStorageReferenceContext) (processedVariantWriteResult, error) {
	storage.calls++
	if storage.calls == storage.failAtCall {
		return processedVariantWriteResult{}, ErrVariantActivationProvider
	}
	return processedVariantWriteResult{
		PublicReference: candidate.PublicRef, OpaqueReference: candidate.OpaqueRef,
		StorageReferenceEnvelope: []byte(strings.Repeat("sealed-authority-", 5) + candidate.OpaqueRef),
	}, nil
}

func (*memoryVariantActivationStorage) CreatePendingReference(context.Context, storageReferenceContext) ([]byte, error) {
	return nil, errors.New("unexpected")
}
func (*memoryVariantActivationStorage) SignTransferTarget(context.Context, storageReferenceContext, []byte, uploadTransferConstraints) (signedTransferTarget, error) {
	return signedTransferTarget{}, errors.New("unexpected")
}
func (*memoryVariantActivationStorage) InspectPending(context.Context, storageReferenceContext, []byte) (uploadObjectInspection, error) {
	return uploadObjectInspection{}, errors.New("unexpected")
}
func (*memoryVariantActivationStorage) SealFinalizedReference(storageReferenceContext, storageReferenceContext, []byte, string) ([]byte, error) {
	return nil, errors.New("unexpected")
}
func (*memoryVariantActivationStorage) OpenFinalized(context.Context, storageReferenceContext, []byte, int64) (io.ReadCloser, error) {
	return nil, errors.New("unexpected")
}
func (*memoryVariantActivationStorage) PutProcessedVariant(context.Context, storageReferenceContext, processedVariantWrite) (processedVariantWriteResult, error) {
	return processedVariantWriteResult{}, errors.New("unexpected")
}

func (*memoryVariantActivationStorage) OpenProcessedVariant(context.Context, variantStorageReferenceContext, []byte, int64) (processedVariantObject, error) {
	return processedVariantObject{}, errStorageReferenceInvalid
}
func (*memoryVariantActivationStorage) AbandonPending(context.Context, storageReferenceContext, []byte, string) error {
	return errors.New("unexpected")
}
func (*memoryVariantActivationStorage) DeleteFinalized(context.Context, storageReferenceContext, []byte) error {
	return errors.New("unexpected")
}

func activationTestScope() Scope {
	return Scope{TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333"}
}
