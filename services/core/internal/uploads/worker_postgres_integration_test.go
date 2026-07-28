//go:build integration

package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
)

func TestV2029UploadWorkerLeaseAndUploadProcessConcurrent(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	uploadID := uuid.NewString()
	now := time.Now().UTC().Truncate(time.Microsecond)
	insertQueuedWorkerUpload(t, ctx, pool, fixture, uploadID, now)

	store := NewPostgresUploadStore(pool)
	platform := WorkerPlatformContext{RequestID: uuid.NewString(), ActorID: UploadWorkerActorID}
	candidates, err := store.DiscoverUploadWork(ctx, platform, now.Add(time.Second), 16)
	if err != nil {
		t.Fatal(err)
	}
	candidate := findWorkerCandidate(t, candidates, uploadID)
	resolved, err := store.ResolveUploadWorkerScope(ctx, WorkerPlatformContext{RequestID: uuid.NewString(), ActorID: UploadWorkerActorID}, uploadID)
	if err != nil || resolved.Scope != fixture.scope {
		t.Fatalf("resolved=%#v error=%v", resolved, err)
	}

	processor, err := NewUploadWorkerProcessor(UploadWorkerProcessorConfig{
		Storage: workerIntegrationStorage{body: "sku,qty\nopaque,1\n"},
		Scanner: workerIntegrationScanner{}, Now: time.Now, AuditWriter: audit.NewPostgresWriter(pool),
	})
	if err != nil {
		t.Fatal(err)
	}
	processWorkerCandidate(t, ctx, pool, processor, candidate, "scanner-owner")
	assertWorkerUploadState(t, ctx, pool, fixture, uploadID, StateProcessing, ProcessingQueued)

	if err := processClaimedWorkerCandidateError(ctx, pool, processor, candidate, "stale-scanner"); !errors.Is(err, ErrUploadStateConflict) {
		t.Fatalf("stale scanner error = %v", err)
	}

	candidates, err = store.DiscoverUploadWork(ctx, WorkerPlatformContext{RequestID: uuid.NewString(), ActorID: UploadWorkerActorID}, time.Now().UTC(), 16)
	if err != nil {
		t.Fatal(err)
	}
	processing := findWorkerCandidate(t, candidates, uploadID)
	processor.now = time.Now
	start := make(chan struct{})
	errorsFound := make(chan error, 2)
	var group sync.WaitGroup
	for _, owner := range []string{"processor-a", "processor-b"} {
		owner := owner
		group.Add(1)
		go func() {
			defer group.Done()
			<-start
			errorsFound <- processWorkerCandidateError(ctx, pool, processor, processing, owner)
		}()
	}
	close(start)
	group.Wait()
	close(errorsFound)
	winners, stale := 0, 0
	for err := range errorsFound {
		switch {
		case err == nil:
			winners++
		case errors.Is(err, ErrUploadStateConflict):
			stale++
		default:
			t.Fatalf("concurrent processor error = %v", err)
		}
	}
	if winners != 1 || stale != 1 {
		t.Fatalf("concurrent outcomes winners=%d stale=%d", winners, stale)
	}
	assertWorkerUploadState(t, ctx, pool, fixture, uploadID, StateReady, ProcessingComplete)
}

func TestV2029SheetReadyGuardLockSerializesEmergencyPauseUpdate(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	now := time.Now().UTC()
	setGuard := func(enabled bool) error {
		return coredb.WithTenant(ctx, pool, coredb.TenantContext{
			TenantID: fixture.scope.TenantID,
			RequestID: uuid.NewString(),
			ActorID:  fixture.actorID,
		}, func(ctx context.Context, tx coredb.Tx) error {
			_, err := coredb.NewV2029Queries(tx).UpsertV2029UploadGuardPolicy(ctx, coredb.UpsertV2029UploadGuardPolicyParams{
				TenantID: fixture.scope.TenantID, StoreID: fixture.scope.StoreID, OutletID: fixture.scope.OutletID,
				GuardKey: string(GuardEmergencyPause), Enabled: enabled, UpdatedByActorID: fixture.actorID, UpdatedAt: now,
			})
			return err
		})
	}
	if err := setGuard(false); err != nil {
		t.Fatal(err)
	}

	pauseDone := make(chan error, 1)
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID,
		RequestID: uuid.NewString(),
		ActorID:  UploadWorkerActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.NewV2029Queries(tx)
		if err := queries.LockV2029UploadGuardScope(ctx, coredb.LockV2029UploadGuardScopeParams{
			TenantID: fixture.scope.TenantID,
			StoreID:  fixture.scope.StoreID,
			OutletID: fixture.scope.OutletID,
		}); err != nil {
			return err
		}
		if snapshot := (postgresUploadTransaction{queries: queries}).GuardSnapshot(ctx, fixture.scope); snapshot.EmergencyPaused() {
			return errors.New("emergency pause was enabled before the completion lock")
		}
		go func() {
			pauseDone <- setGuard(true)
		}()
		select {
		case updateErr := <-pauseDone:
			if updateErr != nil {
				return updateErr
			}
			return errors.New("emergency pause update bypassed the sheet completion lock")
		case <-time.After(150 * time.Millisecond):
			return nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-pauseDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("emergency pause update did not resume after the completion lock released")
	}
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID,
		RequestID: uuid.NewString(),
		ActorID:  fixture.actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if snapshot := (postgresUploadTransaction{queries: coredb.NewV2029Queries(tx)}).GuardSnapshot(ctx, fixture.scope); !snapshot.EmergencyPaused() {
			return errors.New("serialized emergency pause update was not persisted")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestV2029UploadWorkerReusesAndAuditsPartialVariantsAcrossRetry(t *testing.T) {
	ctx, pool := openUploadIntegrationPool(t)
	fixture := seedUploadIntegrationScope(t, ctx, pool)
	uploadID := uuid.NewString()
	now := time.Now().UTC().Truncate(time.Microsecond)
	imageBody := workerIntegrationPNG(t)
	insertQueuedImageWorkerUpload(t, ctx, pool, fixture, uploadID, imageBody, now)
	storage := &retryVariantIntegrationStorage{body: imageBody, failOnCall: 3, objects: map[string]struct{}{}}
	processor, err := NewUploadWorkerProcessor(UploadWorkerProcessorConfig{
		Storage: storage, Scanner: workerIntegrationScanner{}, Now: time.Now,
		AuditWriter: audit.NewPostgresWriter(pool),
	})
	if err != nil {
		t.Fatal(err)
	}
	store := NewPostgresUploadStore(pool)
	platform := WorkerPlatformContext{RequestID: uuid.NewString(), ActorID: UploadWorkerActorID}
	candidates, err := store.DiscoverUploadWork(ctx, platform, time.Now().UTC(), 16)
	if err != nil {
		t.Fatal(err)
	}
	processWorkerCandidate(t, ctx, pool, processor, findWorkerCandidate(t, candidates, uploadID), "image-first")
	assertWorkerUploadState(t, ctx, pool, fixture, uploadID, StateProcessing, ProcessingQueued)
	if storage.objectCount() != 2 {
		t.Fatalf("partial deterministic objects=%d want=2", storage.objectCount())
	}

	var nextAttempt time.Time
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT next_attempt_at FROM upload_object WHERE upload_id = $1::uuid`, uploadID).Scan(&nextAttempt)
	})
	if err != nil {
		t.Fatal(err)
	}
	if wait := time.Until(nextAttempt.Add(100 * time.Millisecond)); wait > 0 {
		time.Sleep(wait)
	}
	candidates, err = store.DiscoverUploadWork(ctx, WorkerPlatformContext{RequestID: uuid.NewString(), ActorID: UploadWorkerActorID}, time.Now().UTC(), 16)
	if err != nil {
		t.Fatal(err)
	}
	processWorkerCandidate(t, ctx, pool, processor, findWorkerCandidate(t, candidates, uploadID), "image-takeover")
	assertWorkerUploadState(t, ctx, pool, fixture, uploadID, StateReady, ProcessingComplete)
	if storage.objectCount() != 3 || storage.reusedCount() != 2 {
		t.Fatalf("objects=%d reused=%d want=3/2", storage.objectCount(), storage.reusedCount())
	}

	var retainedAudits, retainedCount, reconciledAudits int
	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT count(*), COALESCE(max((safe_diff->>'retained_count')::integer), 0)
			FROM api_audit_log
			WHERE target_id = $1 AND action = 'upload.variant_retry_retained'
		`, uploadID).Scan(&retainedAudits, &retainedCount); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM api_audit_log WHERE target_id = $1 AND action = 'upload.variant_retry_reconciled'`, uploadID).Scan(&reconciledAudits)
	})
	if err != nil {
		t.Fatal(err)
	}
	if retainedAudits != 1 || retainedCount != 3 || reconciledAudits != 1 {
		t.Fatalf("retained audits/count and reconciled audits=%d/%d/%d, want 1/3/1", retainedAudits, retainedCount, reconciledAudits)
	}
}

func insertQueuedWorkerUpload(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadIntegrationFixture, uploadID string, now time.Time) {
	t.Helper()
	digest := make([]byte, 32)
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id, store_id, outlet_id, upload_id, kind, state,
			  original_filename, declared_content_type, detected_content_type,
			  final_size_bytes, content_sha256, storage_reference_envelope,
			  scan_state, processing_state, uploaded_by_actor_id, work_version,
			  finalized_at, created_at, updated_at
			) VALUES (
			  $1::uuid, $2::uuid, $3::uuid, $4::uuid, 'stock_sheet', 'scan_queued',
			  'inventory.csv', 'text/csv', 'text/csv', $5, $6::bytea, $7::bytea,
			  'queued', 'not_started', $8::uuid, 1, $9, $9, $9
			)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, uploadID,
			len("sku,qty\nopaque,1\n"), digest, []byte("sealed-worker-reference"), fixture.actorID, now)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func insertQueuedImageWorkerUpload(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadIntegrationFixture, uploadID string, body []byte, now time.Time) {
	t.Helper()
	digest := make([]byte, 32)
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := coredb.NewV2029Queries(tx).UpsertV2029UploadGuardPolicy(ctx, coredb.UpsertV2029UploadGuardPolicyParams{
			TenantID: fixture.scope.TenantID, StoreID: fixture.scope.StoreID, OutletID: fixture.scope.OutletID,
			GuardKey: string(GuardPublicVariantsEnabled), Enabled: true, UpdatedByActorID: fixture.actorID, UpdatedAt: now,
		}); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
			  tenant_id, store_id, outlet_id, upload_id, kind, state,
			  original_filename, declared_content_type, detected_content_type,
			  final_size_bytes, content_sha256, storage_reference_envelope,
			  scan_state, processing_state, uploaded_by_actor_id, work_version,
			  finalized_at, created_at, updated_at
			) VALUES (
			  $1::uuid, $2::uuid, $3::uuid, $4::uuid, 'product_image', 'processing',
			  'product.png', 'image/png', 'image/png', $5, $6::bytea, $7::bytea,
			  'clean', 'queued', $8::uuid, 1, $9, $9, $9
			)
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID, uploadID,
			len(body), digest, []byte("sealed-image-reference"), fixture.actorID, now)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func findWorkerCandidate(t *testing.T, candidates []WorkCandidate, uploadID string) WorkCandidate {
	t.Helper()
	for _, candidate := range candidates {
		if candidate.UploadID == uploadID {
			return candidate
		}
	}
	t.Fatalf("worker candidate %s missing from %#v", uploadID, candidates)
	return WorkCandidate{}
}

func processWorkerCandidate(t *testing.T, ctx context.Context, pool *pgxpool.Pool, processor *UploadWorkerProcessor, candidate WorkCandidate, owner string) {
	t.Helper()
	if err := processWorkerCandidateError(ctx, pool, processor, candidate, owner); err != nil {
		t.Fatal(err)
	}
}

func processWorkerCandidateError(ctx context.Context, pool *pgxpool.Pool, processor *UploadWorkerProcessor, candidate WorkCandidate, owner string) error {
	requestID := uuid.NewString()
	var claimed WorkCandidate
	if err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: candidate.Scope.TenantID, RequestID: requestID, ActorID: UploadWorkerActorID}, func(ctx context.Context, tx coredb.Tx) error {
		var err error
		claimed, err = processor.ClaimUploadWork(ctx, tx, candidate, owner, requestID)
		return err
	}); err != nil {
		return err
	}
	return processClaimedWorkerCandidateError(ctx, pool, processor, claimed, owner)
}

func processClaimedWorkerCandidateError(ctx context.Context, pool *pgxpool.Pool, processor *UploadWorkerProcessor, candidate WorkCandidate, owner string) error {
	requestID := uuid.NewString()
	return coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: candidate.Scope.TenantID, RequestID: requestID, ActorID: UploadWorkerActorID}, func(ctx context.Context, tx coredb.Tx) error {
		return processor.ProcessClaimedUploadWork(ctx, tx, candidate, owner, requestID)
	})
}

func assertWorkerUploadState(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture uploadIntegrationFixture, uploadID string, state LifecycleState, processing ProcessingState) {
	t.Helper()
	var gotState, gotProcessing string
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{TenantID: fixture.scope.TenantID, RequestID: uuid.NewString(), ActorID: fixture.actorID}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `SELECT state, processing_state FROM upload_object WHERE upload_id = $1::uuid`, uploadID).Scan(&gotState, &gotProcessing)
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotState != string(state) || gotProcessing != string(processing) {
		t.Fatalf("worker upload state=%s/%s want=%s/%s", gotState, gotProcessing, state, processing)
	}
}

type workerIntegrationScanner struct{}

func (workerIntegrationScanner) Scan(context.Context, io.Reader) (ScanResult, error) {
	return ScanResult{Outcome: ScannerClean, EngineVersion: "integration", DatabaseVersion: "integration", SignatureAt: time.Now().UTC()}, nil
}

type workerIntegrationStorage struct{ body string }

func (workerIntegrationStorage) CreatePendingReference(context.Context, storageReferenceContext) ([]byte, error) {
	return nil, errors.New("unexpected")
}
func (workerIntegrationStorage) SignTransferTarget(context.Context, storageReferenceContext, []byte, uploadTransferConstraints) (signedTransferTarget, error) {
	return signedTransferTarget{}, errors.New("unexpected")
}
func (workerIntegrationStorage) InspectPending(context.Context, storageReferenceContext, []byte) (uploadObjectInspection, error) {
	return uploadObjectInspection{}, errors.New("unexpected")
}
func (workerIntegrationStorage) SealFinalizedReference(storageReferenceContext, storageReferenceContext, []byte, string) ([]byte, error) {
	return nil, errors.New("unexpected")
}
func (storage workerIntegrationStorage) OpenFinalized(context.Context, storageReferenceContext, []byte, int64) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(storage.body)), nil
}
func (workerIntegrationStorage) PutProcessedVariant(context.Context, storageReferenceContext, processedVariantWrite) (processedVariantWriteResult, error) {
	return processedVariantWriteResult{}, errors.New("unexpected")
}

func (workerIntegrationStorage) OpenProcessedVariant(context.Context, variantStorageReferenceContext, []byte, int64) (processedVariantObject, error) {
	return processedVariantObject{}, errStorageReferenceInvalid
}
func (workerIntegrationStorage) AbandonPending(context.Context, storageReferenceContext, []byte, string) error {
	return errors.New("unexpected")
}
func (workerIntegrationStorage) DeleteFinalized(context.Context, storageReferenceContext, []byte) error {
	return errors.New("unexpected")
}

type retryVariantIntegrationStorage struct {
	body       []byte
	mu         sync.Mutex
	calls      int
	failOnCall int
	objects    map[string]struct{}
	reused     int
}

func (*retryVariantIntegrationStorage) CreatePendingReference(context.Context, storageReferenceContext) ([]byte, error) {
	return nil, errors.New("unexpected")
}
func (*retryVariantIntegrationStorage) SignTransferTarget(context.Context, storageReferenceContext, []byte, uploadTransferConstraints) (signedTransferTarget, error) {
	return signedTransferTarget{}, errors.New("unexpected")
}
func (*retryVariantIntegrationStorage) InspectPending(context.Context, storageReferenceContext, []byte) (uploadObjectInspection, error) {
	return uploadObjectInspection{}, errors.New("unexpected")
}
func (*retryVariantIntegrationStorage) SealFinalizedReference(storageReferenceContext, storageReferenceContext, []byte, string) ([]byte, error) {
	return nil, errors.New("unexpected")
}
func (storage *retryVariantIntegrationStorage) OpenFinalized(context.Context, storageReferenceContext, []byte, int64) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(storage.body)), nil
}
func (storage *retryVariantIntegrationStorage) PutProcessedVariant(_ context.Context, _ storageReferenceContext, variant processedVariantWrite) (processedVariantWriteResult, error) {
	storage.mu.Lock()
	defer storage.mu.Unlock()
	storage.calls++
	if storage.calls == storage.failOnCall {
		return processedVariantWriteResult{Created: true, retentionDisposition: processedVariantPossiblyRetained}, errors.New("injected variant provider failure")
	}
	key := string(variant.Name) + ":" + variant.SHA256
	_, exists := storage.objects[key]
	if exists {
		storage.reused++
	} else {
		storage.objects[key] = struct{}{}
	}
	tokenDigest := sha256.Sum256([]byte(key))
	token := hex.EncodeToString(tokenDigest[:])
	return processedVariantWriteResult{
		PublicReference: "/variants/staging/" + token, OpaqueReference: token,
		StorageReferenceEnvelope: bytes.Repeat([]byte{0xa5}, 96), Created: !exists,
	}, nil
}

func (*retryVariantIntegrationStorage) OpenProcessedVariant(context.Context, variantStorageReferenceContext, []byte, int64) (processedVariantObject, error) {
	return processedVariantObject{}, errStorageReferenceInvalid
}
func (*retryVariantIntegrationStorage) AbandonPending(context.Context, storageReferenceContext, []byte, string) error {
	return errors.New("unexpected")
}
func (*retryVariantIntegrationStorage) DeleteFinalized(context.Context, storageReferenceContext, []byte) error {
	return errors.New("unexpected")
}
func (storage *retryVariantIntegrationStorage) objectCount() int {
	storage.mu.Lock()
	defer storage.mu.Unlock()
	return len(storage.objects)
}
func (storage *retryVariantIntegrationStorage) reusedCount() int {
	storage.mu.Lock()
	defer storage.mu.Unlock()
	return storage.reused
}

func workerIntegrationPNG(t *testing.T) []byte {
	t.Helper()
	fixture := image.NewNRGBA(image.Rect(0, 0, 8, 4))
	fixture.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, fixture); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
