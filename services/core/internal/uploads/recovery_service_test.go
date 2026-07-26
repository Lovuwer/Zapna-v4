package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRecoveryServiceDryRunBindsExactPrivateInputsWithoutMutation(t *testing.T) {
	fixture := newRecoveryServiceFixture(t)

	report, err := fixture.service.DryRun(context.Background(), fixture.request)
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if report.Schema != recoveryReportSchema || report.Mode != recoveryModeDryRun ||
		!report.DatabaseRestored || !report.KeyringAuthenticated ||
		!report.ManifestVerified || !report.InventoryVerified ||
		!report.TargetLeaseVerified || !report.TargetPrepared ||
		!report.ProviderInputsVerified || report.ObjectsResealed ||
		report.ApprovalConsumed || !report.Complete ||
		!validLowercaseSHA256(report.InputBindingSHA256) {
		t.Fatalf("unexpected privacy-safe report: %#v", report)
	}
	if fixture.store.beginCalls != 0 || fixture.store.resealCalls != 0 ||
		fixture.storage.restoreCalls != 0 || fixture.storage.discardCalls != 0 {
		t.Fatal("dry run mutated approval, idempotency, storage, or rows")
	}

	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		fixture.scope.TenantID,
		fixture.scope.StoreID,
		fixture.scope.OutletID,
		fixture.request.MaintenanceEpoch,
		fixture.request.TargetLeaseID,
		fixture.request.RequestID,
		fixture.rows[0].Identity.UploadID,
		string(fixture.rows[0].OldStorageReferenceEnvelope),
		"objects/",
	} {
		if bytes.Contains(encoded, []byte(forbidden)) {
			t.Fatalf("report exposed private authority %q: %s", forbidden, encoded)
		}
	}
}

func TestRecoveryServiceDryRunRejectsChangedHashLeaseEpochAndBytes(t *testing.T) {
	tests := map[string]func(*recoveryServiceFixture){
		"manifest hash": func(fixture *recoveryServiceFixture) {
			fixture.request.ManifestSHA256 = strings.Repeat("0", 64)
		},
		"maintenance epoch": func(fixture *recoveryServiceFixture) {
			fixture.request.MaintenanceEpoch = uuid.NewString()
		},
		"target lease": func(fixture *recoveryServiceFixture) {
			fixture.store.leaseErr = ErrUploadMaintenanceLeaseStale
		},
		"object bytes": func(fixture *recoveryServiceFixture) {
			fixture.source.objects[fixture.manifest.Objects[0].BackupPath] = []byte("tampered")
		},
		"database artifact bytes": func(fixture *recoveryServiceFixture) {
			fixture.source.artifacts[recoveryDatabaseFilename] = []byte("tampered")
		},
		"openbao artifact bytes": func(fixture *recoveryServiceFixture) {
			fixture.source.artifacts[recoveryOpenBaoFilename] = []byte("tampered")
		},
		"deployment inventory bytes": func(fixture *recoveryServiceFixture) {
			fixture.source.artifacts[recoveryDeploymentInventoryFilename] = []byte("tampered")
		},
		"storage keyring escrow bytes": func(fixture *recoveryServiceFixture) {
			fixture.source.artifacts[recoveryStorageKeyringEscrowFilename] = []byte("tampered")
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			fixture := newRecoveryServiceFixture(t)
			mutate(fixture)
			if _, err := fixture.service.DryRun(context.Background(), fixture.request); !errors.Is(err, ErrRecoveryValidation) {
				t.Fatalf("got %v, want %v", err, ErrRecoveryValidation)
			}
			if fixture.storage.restoreCalls != 0 || fixture.store.beginCalls != 0 {
				t.Fatal("invalid dry run reached mutation")
			}
		})
	}
}

func TestRecoveryServiceApplyConsumesExactApprovalAndResealsEachAuthority(t *testing.T) {
	fixture := newRecoveryServiceFixture(t)
	dryRun, err := fixture.service.DryRun(context.Background(), fixture.request)
	if err != nil {
		t.Fatal(err)
	}
	dryRunHash, err := RecoveryReportSHA256(dryRun)
	if err != nil {
		t.Fatal(err)
	}

	report, err := fixture.service.Apply(context.Background(), RecoveryApplyRequest{
		RecoveryDryRunRequest: fixture.request,
		ApprovalID:            uuid.NewString(),
		IdempotencyKey:        uuid.NewString(),
		ApprovedDryRunSHA256:  dryRunHash,
	})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if report.Mode != recoveryModeApply || !report.ObjectsResealed ||
		!report.ApprovalConsumed || !report.Complete ||
		report.InputBindingSHA256 != dryRun.InputBindingSHA256 {
		t.Fatalf("unexpected apply report: %#v", report)
	}
	if fixture.store.beginCalls != 1 || fixture.store.resealCalls != len(fixture.rows) ||
		fixture.store.completeCalls != 1 {
		t.Fatalf("unexpected transaction calls: begin=%d reseal=%d complete=%d",
			fixture.store.beginCalls, fixture.store.resealCalls, fixture.store.completeCalls)
	}
	if fixture.storage.pendingCalls != 1 || fixture.storage.finalizedCalls != 3 ||
		fixture.storage.variantCalls != 1 || fixture.storage.restoreCalls != len(fixture.rows) {
		t.Fatalf("unexpected storage calls: %#v", fixture.storage)
	}
	if len(fixture.store.lastAuthorization.CompletedLogicalIDs) != len(fixture.rows) {
		t.Fatalf("checkpoint did not cover every row: %#v", fixture.store.lastAuthorization)
	}
}

func TestRecoveryServiceApplyReplacesNoObjectPendingAuthorityWithoutProviderBytes(t *testing.T) {
	fixture := newRecoveryServiceFixture(t)
	logicalID := makeFirstPendingAbsent(t, fixture)

	dryRun, err := fixture.service.DryRun(context.Background(), fixture.request)
	if err != nil {
		t.Fatal(err)
	}
	dryRunHash, _ := RecoveryReportSHA256(dryRun)
	_, err = fixture.service.Apply(context.Background(), RecoveryApplyRequest{
		RecoveryDryRunRequest: fixture.request,
		ApprovalID:            uuid.NewString(),
		IdempotencyKey:        uuid.NewString(),
		ApprovedDryRunSHA256:  dryRunHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if fixture.storage.pendingCalls != 0 || fixture.storage.restoreCalls != len(fixture.rows)-1 {
		t.Fatal("no-object pending row wrote provider bytes")
	}
	envelope, ok := fixture.store.resealed[logicalID]
	if !ok || string(envelope) != strings.Repeat("n", 64) || fixture.storage.absentPendingCalls != 1 {
		t.Fatalf("no-object pending authority was not replaced: envelope=%q calls=%d",
			envelope, fixture.storage.absentPendingCalls)
	}
}

func TestRecoveryServiceApplyRejectsReusedSourceEnvelopeForNoObjectPending(t *testing.T) {
	fixture := newRecoveryServiceFixture(t)
	logicalID := makeFirstPendingAbsent(t, fixture)
	fixture.storage.absentPendingEnvelope = append(
		[]byte(nil),
		fixture.rows[0].OldStorageReferenceEnvelope...,
	)
	dryRun, err := fixture.service.DryRun(t.Context(), fixture.request)
	if err != nil {
		t.Fatal(err)
	}
	dryRunHash, err := RecoveryReportSHA256(dryRun)
	if err != nil {
		t.Fatal(err)
	}
	_, err = fixture.service.Apply(t.Context(), RecoveryApplyRequest{
		RecoveryDryRunRequest: fixture.request,
		ApprovalID:            uuid.NewString(),
		IdempotencyKey:        uuid.NewString(),
		ApprovedDryRunSHA256:  dryRunHash,
	})
	_, resealed := fixture.store.resealed[logicalID]
	if !errors.Is(err, ErrRecoveryProvider) || resealed {
		t.Fatalf("reused source envelope reached re-seal: err=%v resealed=%t", err, resealed)
	}
}

func makeFirstPendingAbsent(t *testing.T, fixture *recoveryServiceFixture) string {
	t.Helper()
	logicalID, err := recoveryLogicalID(fixture.rows[0].Identity)
	if err != nil {
		t.Fatal(err)
	}
	for index := range fixture.manifest.Objects {
		if fixture.manifest.Objects[index].LogicalID != logicalID {
			continue
		}
		object := &fixture.manifest.Objects[index]
		fixture.manifest.TotalBytes -= object.SizeBytes
		delete(fixture.source.objects, object.BackupPath)
		object.Present = false
		object.ContentType = ""
		object.SHA256 = ""
		object.SizeBytes = 0
	}
	fixture.rows[0].Identity.Present = false
	fixture.rows[0].SHA256 = ""
	fixture.rows[0].SizeBytes = 0
	fixture.store.rows = fixture.rows
	fixture.request.Manifest, err = json.Marshal(fixture.manifest)
	if err != nil {
		t.Fatal(err)
	}
	manifestHash := sha256.Sum256(fixture.request.Manifest)
	fixture.request.ManifestSHA256 = hex.EncodeToString(manifestHash[:])
	return logicalID
}

func TestRecoveryServiceApplyRejectsWrongApprovalAndReplaysCommittedResult(t *testing.T) {
	t.Run("wrong approved dry run hash", func(t *testing.T) {
		fixture := newRecoveryServiceFixture(t)
		_, err := fixture.service.Apply(context.Background(), RecoveryApplyRequest{
			RecoveryDryRunRequest: fixture.request,
			ApprovalID:            uuid.NewString(),
			IdempotencyKey:        uuid.NewString(),
			ApprovedDryRunSHA256:  strings.Repeat("0", 64),
		})
		if !errors.Is(err, ErrRecoveryApproval) || fixture.store.beginCalls != 0 {
			t.Fatalf("got err=%v begin=%d", err, fixture.store.beginCalls)
		}
	})

	for name, beginErr := range map[string]error{
		"reused approval":       ErrRecoveryApproval,
		"concurrent invocation": ErrRecoveryInProgress,
	} {
		t.Run(name, func(t *testing.T) {
			fixture := newRecoveryServiceFixture(t)
			dryRun, err := fixture.service.DryRun(context.Background(), fixture.request)
			if err != nil {
				t.Fatal(err)
			}
			dryRunHash, _ := RecoveryReportSHA256(dryRun)
			fixture.store.beginErr = beginErr
			_, err = fixture.service.Apply(context.Background(), RecoveryApplyRequest{
				RecoveryDryRunRequest: fixture.request,
				ApprovalID:            uuid.NewString(),
				IdempotencyKey:        uuid.NewString(),
				ApprovedDryRunSHA256:  dryRunHash,
			})
			if !errors.Is(err, beginErr) || fixture.storage.restoreCalls != 0 {
				t.Fatalf("got err=%v restores=%d", err, fixture.storage.restoreCalls)
			}
		})
	}

	t.Run("committed replay", func(t *testing.T) {
		fixture := newRecoveryServiceFixture(t)
		dryRun, err := fixture.service.DryRun(context.Background(), fixture.request)
		if err != nil {
			t.Fatal(err)
		}
		dryRunHash, _ := RecoveryReportSHA256(dryRun)
		stored := recoveryApplyReport(dryRun.InputBindingSHA256)
		fixture.store.committed = &stored
		fixture.source.objects = nil
		report, err := fixture.service.Apply(context.Background(), RecoveryApplyRequest{
			RecoveryDryRunRequest: fixture.request,
			ApprovalID:            uuid.NewString(),
			IdempotencyKey:        uuid.NewString(),
			ApprovedDryRunSHA256:  dryRunHash,
		})
		if err != nil {
			t.Fatal(err)
		}
		if report != stored || fixture.store.lookupCalls != 1 || fixture.store.beginCalls != 0 ||
			fixture.storage.restoreCalls != 0 ||
			fixture.store.resealCalls != 0 || fixture.store.completeCalls != 0 {
			t.Fatalf("committed replay mutated: report=%#v lookup=%d begin=%d storage=%d reseal=%d complete=%d",
				report, fixture.store.lookupCalls, fixture.store.beginCalls, fixture.storage.restoreCalls,
				fixture.store.resealCalls, fixture.store.completeCalls)
		}
	})
}

func TestRecoveryServiceApplyResumesAndCleansProviderWriteOnResealFailure(t *testing.T) {
	fixture := newRecoveryServiceFixture(t)
	dryRun, err := fixture.service.DryRun(context.Background(), fixture.request)
	if err != nil {
		t.Fatal(err)
	}
	dryRunHash, _ := RecoveryReportSHA256(dryRun)
	completedID, err := recoveryLogicalID(fixture.rows[0].Identity)
	if err != nil {
		t.Fatal(err)
	}
	fixture.store.claim = recoveryApplyClaim{
		Disposition:         recoveryApplyResume,
		CompletedLogicalIDs: map[string]struct{}{completedID: {}},
	}
	fixture.store.resealErrAt = 1

	_, err = fixture.service.Apply(context.Background(), RecoveryApplyRequest{
		RecoveryDryRunRequest: fixture.request,
		ApprovalID:            uuid.NewString(),
		IdempotencyKey:        uuid.NewString(),
		ApprovedDryRunSHA256:  dryRunHash,
	})
	if !errors.Is(err, ErrRecoveryReseal) {
		t.Fatalf("got %v, want %v", err, ErrRecoveryReseal)
	}
	if fixture.storage.restoreCalls != 1 {
		t.Fatalf("resume did not skip completed object: restores=%d", fixture.storage.restoreCalls)
	}
	if fixture.storage.discardCalls != 1 {
		t.Fatalf("failed optimistic re-seal did not clean provider write: discards=%d", fixture.storage.discardCalls)
	}
	if len(fixture.storage.requireEmpty) < 2 || fixture.storage.requireEmpty[len(fixture.storage.requireEmpty)-1] {
		t.Fatalf("resume required an empty target: %#v", fixture.storage.requireEmpty)
	}
	if fixture.store.completeCalls != 0 {
		t.Fatal("failed apply completed idempotency record")
	}
}

func TestRecoveryServiceApplyResumesAfterFencedTargetLeaseTakeover(t *testing.T) {
	fixture := newRecoveryServiceFixture(t)
	dryRun, err := fixture.service.DryRun(t.Context(), fixture.request)
	if err != nil {
		t.Fatal(err)
	}
	dryRunHash, err := RecoveryReportSHA256(dryRun)
	if err != nil {
		t.Fatal(err)
	}
	completedID, err := recoveryLogicalID(fixture.rows[0].Identity)
	if err != nil {
		t.Fatal(err)
	}
	fixture.store.claim = recoveryApplyClaim{
		Disposition:         recoveryApplyResume,
		CompletedLogicalIDs: map[string]struct{}{completedID: {}},
	}
	fixture.store.withTransactionCalls = 0
	fixture.store.leaseChecks = 0
	fixture.request.TargetLeaseID = uuid.NewString()
	fixture.request.TargetFencingToken++

	report, err := fixture.service.Apply(t.Context(), RecoveryApplyRequest{
		RecoveryDryRunRequest: fixture.request,
		ApprovalID:            uuid.NewString(),
		IdempotencyKey:        uuid.NewString(),
		ApprovedDryRunSHA256:  dryRunHash,
	})
	if err != nil {
		t.Fatalf("resume after lease takeover: %v", err)
	}
	if report.InputBindingSHA256 != dryRun.InputBindingSHA256 {
		t.Fatalf("takeover changed stable input binding: got %s want %s",
			report.InputBindingSHA256, dryRun.InputBindingSHA256)
	}
	if fixture.storage.restoreCalls != len(fixture.rows)-1 {
		t.Fatalf("resume restored completed object: restores=%d want=%d",
			fixture.storage.restoreCalls, len(fixture.rows)-1)
	}
	if fixture.store.withTransactionCalls == 0 ||
		fixture.store.leaseChecks != fixture.store.withTransactionCalls {
		t.Fatalf("transactions were not fenced by the current target lease: transactions=%d checks=%d",
			fixture.store.withTransactionCalls, fixture.store.leaseChecks)
	}
}

func TestRecoveryInputBindingIsStableAcrossFencedLeaseTakeover(t *testing.T) {
	fixture := newRecoveryServiceFixture(t)
	manifestHash := strings.Repeat("a", 64)
	fileAggregate := strings.Repeat("b", 64)
	original := recoveryInputBindingSHA256(fixture.request, manifestHash, fileAggregate)

	takeover := fixture.request
	takeover.TargetLeaseID = uuid.NewString()
	takeover.TargetFencingToken++
	if got := recoveryInputBindingSHA256(takeover, manifestHash, fileAggregate); got != original {
		t.Fatalf("fenced takeover changed stable recovery input binding: got %s want %s", got, original)
	}

	for name, mutate := range map[string]func(*RecoveryDryRunRequest){
		"actor": func(request *RecoveryDryRunRequest) {
			request.ActorID = uuid.NewString()
		},
		"request": func(request *RecoveryDryRunRequest) {
			request.RequestID = uuid.NewString()
		},
		"scope": func(request *RecoveryDryRunRequest) {
			request.Scope.OutletID = uuid.NewString()
		},
	} {
		t.Run(name, func(t *testing.T) {
			changed := fixture.request
			mutate(&changed)
			if got := recoveryInputBindingSHA256(changed, manifestHash, fileAggregate); got == original {
				t.Fatalf("%s was not bound into recovery input", name)
			}
		})
	}
}

type recoveryServiceFixture struct {
	service  *RecoveryService
	store    *fakeRecoveryStore
	storage  *fakeRecoveryStorage
	source   *fakeRecoverySource
	scope    Scope
	rows     []recoveryRestoreRow
	manifest RecoveryManifest
	request  RecoveryDryRunRequest
}

func newRecoveryServiceFixture(t *testing.T) *recoveryServiceFixture {
	t.Helper()
	scope := Scope{TenantID: uuid.NewString(), StoreID: uuid.NewString(), OutletID: uuid.NewString()}
	rows := []recoveryRestoreRow{
		recoveryFixtureRow(scope, KindFreshProduceSheet, "", storageReferencePending, true),
		recoveryFixtureRow(scope, KindFreshProduceSheet, "", storageReferenceFinalized, true),
		recoveryFixtureRow(scope, KindFreshProduceSheet, "", storageReferenceFinalized, true),
		recoveryFixtureRow(scope, KindProductImage, "", storageReferenceFinalized, true),
		recoveryFixtureRow(scope, KindProductImage, VariantThumbnail, "", true),
	}
	rows[2].DeclaredContentType = MIMEXLSX
	bodies := [][]byte{[]byte("fresh pending"), []byte("fresh csv"), []byte("fresh xlsx"), []byte("image"), []byte("thumb")}
	objects := make([]RecoveryObject, 0, len(rows))
	artifacts := map[string][]byte{
		recoveryDatabaseFilename:             []byte("postgres dump"),
		recoveryOpenBaoFilename:              []byte("openbao snapshot"),
		recoveryDeploymentInventoryFilename:  []byte(`{"deployment":"sanitized"}`),
		recoveryStorageKeyringEscrowFilename: []byte(`{"keyring":"authenticated"}`),
	}
	source := &fakeRecoverySource{objects: map[string][]byte{}, artifacts: artifacts}
	var totalBytes int64
	for index, row := range rows {
		logicalID, err := recoveryLogicalID(row.Identity)
		if err != nil {
			t.Fatal(err)
		}
		path, err := recoveryBackupPath(logicalID)
		if err != nil {
			t.Fatal(err)
		}
		body := append([]byte(nil), bodies[index]...)
		source.objects[path] = body
		hash := sha256.Sum256(body)
		rows[index].SHA256 = hex.EncodeToString(hash[:])
		rows[index].SizeBytes = int64(len(body))
		objects = append(objects, RecoveryObject{
			LogicalID:   logicalID,
			Kind:        string(row.Identity.Kind),
			Variant:     string(row.Identity.Variant),
			Present:     true,
			ContentType: row.DeclaredContentType,
			SHA256:      rows[index].SHA256,
			SizeBytes:   int64(len(body)),
			BackupPath:  path,
		})
		totalBytes += int64(len(body))
	}
	sortRecoveryObjects(objects)
	manifest := RecoveryManifest{
		Version:                    recoveryManifestVersion,
		CreatedAt:                  recoveryFixtureTime,
		SourceSpec:                 recoveryManifestSourceSpec,
		MaintenanceEpoch:           uuid.NewString(),
		DatabaseSnapshotID:         "snapshot",
		ObjectCount:                len(objects),
		TotalBytes:                 totalBytes,
		Objects:                    objects,
		DatabaseSHA256:             recoveryExportDigest(artifacts[recoveryDatabaseFilename]),
		OpenBaoSHA256:              recoveryExportDigest(artifacts[recoveryOpenBaoFilename]),
		DeploymentInventorySHA256:  recoveryExportDigest(artifacts[recoveryDeploymentInventoryFilename]),
		StorageKeyringEscrowSHA256: recoveryExportDigest(artifacts[recoveryStorageKeyringEscrowFilename]),
	}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	manifestHash := sha256.Sum256(manifestBytes)
	store := &fakeRecoveryStore{rows: rows, claim: recoveryApplyClaim{Disposition: recoveryApplyStarted}}
	storage := &fakeRecoveryStorage{}
	service, err := NewRecoveryService(store, storage, source)
	if err != nil {
		t.Fatal(err)
	}
	request := RecoveryDryRunRequest{
		Scope:              scope,
		Manifest:           manifestBytes,
		ManifestSHA256:     hex.EncodeToString(manifestHash[:]),
		MaintenanceEpoch:   manifest.MaintenanceEpoch,
		TargetLeaseID:      uuid.NewString(),
		TargetFencingToken: 1,
		ActorID:            uuid.NewString(),
		RequestID:          uuid.NewString(),
	}
	return &recoveryServiceFixture{
		service: service, store: store, storage: storage, source: source,
		scope: scope, rows: rows, manifest: manifest, request: request,
	}
}

var recoveryFixtureTime = mustParseRecoveryFixtureTime()

func mustParseRecoveryFixtureTime() time.Time {
	return time.Date(2026, time.July, 18, 0, 0, 0, 0, time.UTC)
}

func recoveryFixtureRow(
	scope Scope,
	kind UploadKind,
	variant VariantName,
	phase storageReferencePhase,
	present bool,
) recoveryRestoreRow {
	contentType := MIMETextCSV
	if kind == KindProductImage {
		contentType = MIMEImagePNG
	}
	return recoveryRestoreRow{
		Identity: recoveryObjectIdentity{
			Scope:    scope,
			UploadID: uuid.NewString(),
			Kind:     kind,
			Variant:  variant,
			Present:  present,
		},
		Phase:                       phase,
		DeclaredContentType:         contentType,
		OldStorageReferenceEnvelope: []byte(strings.Repeat("e", 64)),
		PublicReference:             "https://uploads.invalid/v/" + strings.Repeat("a", 64),
		OpaqueReference:             strings.Repeat("a", 64),
	}
}

type fakeRecoverySource struct {
	objects   map[string][]byte
	artifacts map[string][]byte
}

func (source *fakeRecoverySource) OpenRecoveryObject(_ context.Context, path string) (io.ReadCloser, error) {
	body, ok := source.objects[path]
	if !ok {
		return nil, errors.New("missing")
	}
	return io.NopCloser(bytes.NewReader(body)), nil
}

func (source *fakeRecoverySource) OpenRecoveryArtifact(_ context.Context, name string) (io.ReadCloser, error) {
	body, ok := source.artifacts[name]
	if !ok {
		return nil, errors.New("missing")
	}
	return io.NopCloser(bytes.NewReader(body)), nil
}

type fakeRecoveryStorage struct {
	restoreCalls          int
	pendingCalls          int
	absentPendingCalls    int
	absentPendingEnvelope []byte
	finalizedCalls        int
	variantCalls          int
	discardCalls          int
	targetErr             error
	requireEmpty          []bool
}

func (storage *fakeRecoveryStorage) RestoreAbsentPending(
	_ context.Context,
	_ storageReferenceContext,
) ([]byte, error) {
	storage.absentPendingCalls++
	if len(storage.absentPendingEnvelope) != 0 {
		return append([]byte(nil), storage.absentPendingEnvelope...), nil
	}
	return []byte(strings.Repeat("n", 64)), nil
}

func (storage *fakeRecoveryStorage) ValidateRecoveryTarget(_ context.Context, _ Scope, requireEmpty bool) error {
	storage.requireEmpty = append(storage.requireEmpty, requireEmpty)
	return storage.targetErr
}

func (storage *fakeRecoveryStorage) RestorePending(_ context.Context, _ storageReferenceContext, input PendingRestoreInput) ([]byte, error) {
	storage.restoreCalls++
	storage.pendingCalls++
	_, _ = io.Copy(io.Discard, input.Object.Body)
	return []byte(strings.Repeat("p", 64)), nil
}

func (storage *fakeRecoveryStorage) RestoreFinalized(_ context.Context, _ storageReferenceContext, input RecoveryObjectInput) ([]byte, error) {
	storage.restoreCalls++
	storage.finalizedCalls++
	_, _ = io.Copy(io.Discard, input.Body)
	return []byte(strings.Repeat("f", 64)), nil
}

func (storage *fakeRecoveryStorage) RestoreProcessedVariant(_ context.Context, _ variantStorageReferenceContext, input RecoveryObjectInput) ([]byte, error) {
	storage.restoreCalls++
	storage.variantCalls++
	_, _ = io.Copy(io.Discard, input.Body)
	return []byte(strings.Repeat("v", 64)), nil
}

func (storage *fakeRecoveryStorage) DiscardRestored(context.Context, []byte) error {
	storage.discardCalls++
	return nil
}

type fakeRecoveryStore struct {
	rows                 []recoveryRestoreRow
	claim                recoveryApplyClaim
	committed            *RecoveryReport
	leaseErr             error
	beginErr             error
	resealErrAt          int
	lookupCalls          int
	beginCalls           int
	resealCalls          int
	completeCalls        int
	withTransactionCalls int
	leaseChecks          int
	lastAuthorization    recoveryApplyAuthorization
	resealed             map[string][]byte
}

func (store *fakeRecoveryStore) WithRecoveryTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, recoveryTransaction) error,
) error {
	if !request.Scope.CanonicalUUIDs() {
		return errors.New("scope")
	}
	store.withTransactionCalls++
	return fn(ctx, store)
}

func (store *fakeRecoveryStore) RequireTargetRestore(context.Context, UploadRestoreLeaseRequest, int64) error {
	store.leaseChecks++
	return store.leaseErr
}

func (store *fakeRecoveryStore) ValidateRestoredDatabase(context.Context, Scope) error {
	return nil
}

func (store *fakeRecoveryStore) ValidateStorageKeyringInventory(context.Context, Scope) error {
	return nil
}

func (store *fakeRecoveryStore) ListRecoveryRestoreRows(context.Context, Scope) ([]recoveryRestoreRow, error) {
	return append([]recoveryRestoreRow(nil), store.rows...), nil
}

func (store *fakeRecoveryStore) LookupCommittedRecoveryApply(
	_ context.Context,
	_ recoveryApplyAuthorization,
) (*RecoveryReport, error) {
	store.lookupCalls++
	return store.committed, nil
}

func (store *fakeRecoveryStore) BeginRecoveryApply(_ context.Context, authorization recoveryApplyAuthorization) (recoveryApplyClaim, error) {
	store.beginCalls++
	store.lastAuthorization = authorization
	return store.claim, store.beginErr
}

func (store *fakeRecoveryStore) ResealRecoveryObject(
	_ context.Context,
	authorization recoveryApplyAuthorization,
	_ recoveryRestoreRow,
	logicalID string,
	newEnvelope []byte,
) error {
	store.resealCalls++
	if store.resealed == nil {
		store.resealed = map[string][]byte{}
	}
	store.resealed[logicalID] = append([]byte(nil), newEnvelope...)
	if authorization.CompletedLogicalIDs == nil {
		authorization.CompletedLogicalIDs = map[string]struct{}{}
	}
	authorization.CompletedLogicalIDs[logicalID] = struct{}{}
	store.lastAuthorization = authorization
	if store.resealErrAt > 0 && store.resealCalls == store.resealErrAt {
		return errors.New("optimistic predicate")
	}
	return nil
}

func (store *fakeRecoveryStore) CompleteRecoveryApply(
	_ context.Context,
	authorization recoveryApplyAuthorization,
	_ RecoveryReport,
) error {
	store.completeCalls++
	store.lastAuthorization = authorization
	return nil
}
