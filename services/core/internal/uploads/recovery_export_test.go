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
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecoveryExporterPublishesAuthenticatedManifestLast(t *testing.T) {
	scope := recoveryExportTestScope()
	stockBody := []byte("sku,qty\none,1\n")
	variantBody := recoveryExportPNG(t)
	stockDigest := recoveryExportDigest(stockBody)
	variantDigest := recoveryExportDigest(variantBody)
	uploadID := "44444444-4444-4444-8444-444444444444"
	imageID := "55555555-5555-4555-8555-555555555555"
	pendingID := "66666666-6666-4666-8666-666666666666"
	presentPendingID := "77777777-7777-4777-8777-777777777777"
	items := []recoveryExportInventoryItem{
		{
			Identity: recoveryObjectIdentity{Scope: scope, UploadID: uploadID, Kind: KindFreshProduceSheet},
			State:    StateReady, Phase: storageReferenceFinalized, SealedEnvelope: bytes.Repeat([]byte("s"), 64),
			ContentType: MIMETextCSV, SizeBytes: int64(len(stockBody)), SHA256: stockDigest,
		},
		{
			Identity: recoveryObjectIdentity{Scope: scope, UploadID: imageID, Kind: KindProductImage, Variant: VariantThumbnail},
			State:    StateReady, SealedEnvelope: bytes.Repeat([]byte("v"), 64),
			SHA256: variantDigest, PublicReference: "/v1/internal/upload-variants/" + strings.Repeat("a", 64), OpaqueReference: strings.Repeat("a", 64),
		},
		{
			Identity: recoveryObjectIdentity{Scope: scope, UploadID: pendingID, Kind: KindFreshProduceSheet},
			State:    StateRequested, Phase: storageReferencePending, SealedEnvelope: bytes.Repeat([]byte("p"), 64),
			ContentType: MIMETextCSV,
		},
		{
			Identity: recoveryObjectIdentity{Scope: scope, UploadID: presentPendingID, Kind: KindFreshProduceSheet},
			State:    StateUploaded, Phase: storageReferencePending, SealedEnvelope: bytes.Repeat([]byte("q"), 64),
			ContentType: MIMETextCSV,
		},
	}
	source := &recoveryExportFakeSource{items: items}
	storage := &recoveryExportFakeStorage{
		finalized: map[string][]byte{uploadID: stockBody, presentPendingID: stockBody},
		variants:  map[string][]byte{imageID + "/" + string(VariantThumbnail): variantBody},
		pending: map[string]recoveryPendingObservation{
			pendingID: {Present: false},
			presentPendingID: {
				Present: true, VersionID: "immutable-version-1", ContentType: MIMETextCSV,
				SizeBytes: int64(len(stockBody)), SHA256: stockDigest,
			},
		},
	}
	maintenance := &recoveryExportFakeMaintenance{}
	exporter := NewRecoveryExporter(RecoveryExporterConfig{
		Source: source, Storage: storage, Maintenance: maintenance,
		Now: func() time.Time { return time.Date(2026, 7, 18, 10, 0, 0, 0, time.UTC) },
	})
	output := filepath.Join(t.TempDir(), "new-export")
	request := recoveryExportTestRequest(t, scope, output)
	result, err := exporter.Export(context.Background(), request)
	if err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	if !result.Complete || result.ObjectCount != 4 || result.PresentObjectCount != 3 ||
		result.TotalBytes != int64(len(stockBody)*2+len(variantBody)) {
		t.Fatalf("unexpected privacy-safe result: %#v", result)
	}
	if source.calls != 1 || maintenance.validations != 2 {
		t.Fatalf("source calls = %d, epoch validations = %d", source.calls, maintenance.validations)
	}

	manifestBytes, err := os.ReadFile(filepath.Join(output, recoveryManifestFilename))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	manifest, err := ParseRecoveryManifest(bytes.NewReader(manifestBytes))
	if err != nil {
		t.Fatalf("ParseRecoveryManifest() error = %v", err)
	}
	if manifest.ObjectCount != 4 || manifest.TotalBytes != result.TotalBytes {
		t.Fatalf("unexpected manifest aggregate: %#v", manifest)
	}
	encoded := string(manifestBytes)
	for _, forbidden := range []string{
		scope.TenantID, scope.StoreID, scope.OutletID,
		uploadID, imageID, pendingID, presentPendingID, "immutable-version-1",
	} {
		if strings.Contains(encoded, forbidden) {
			t.Fatalf("manifest leaked raw authority %q", forbidden)
		}
	}
	for _, object := range manifest.Objects {
		if object.Present {
			body, readErr := os.ReadFile(filepath.Join(output, filepath.FromSlash(object.BackupPath)))
			if readErr != nil {
				t.Fatalf("read exported object: %v", readErr)
			}
			if recoveryExportDigest(body) != object.SHA256 {
				t.Fatal("exported object does not match manifest")
			}
		}
	}
	for name, expected := range map[string]string{
		recoveryDatabaseFilename:             manifest.DatabaseSHA256,
		recoveryOpenBaoFilename:              manifest.OpenBaoSHA256,
		recoveryDeploymentInventoryFilename:  manifest.DeploymentInventorySHA256,
		recoveryStorageKeyringEscrowFilename: manifest.StorageKeyringEscrowSHA256,
	} {
		body, readErr := os.ReadFile(filepath.Join(output, name))
		if readErr != nil {
			t.Fatalf("read exported artifact %q: %v", name, readErr)
		}
		if recoveryExportDigest(body) != expected {
			t.Fatalf("exported artifact %q does not match manifest", name)
		}
	}
}

func TestRecoveryExporterRemovesPartialRootOnProviderOrAuthorityFailure(t *testing.T) {
	scope := recoveryExportTestScope()
	body := []byte("sku,qty\none,1\n")
	item := recoveryExportInventoryItem{
		Identity: recoveryObjectIdentity{
			Scope: scope, UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindStockSheet,
		},
		State: StateReady, Phase: storageReferenceFinalized, SealedEnvelope: bytes.Repeat([]byte("s"), 64),
		ContentType: MIMETextCSV, SizeBytes: int64(len(body)), SHA256: recoveryExportDigest(body),
	}
	for name, storage := range map[string]*recoveryExportFakeStorage{
		"provider failure": {openErr: errors.New("provider detail must be scrubbed")},
		"tampered bytes": {
			finalized: map[string][]byte{item.Identity.UploadID: []byte("sku,qty\ntwo,2\n")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "new-export")
			exporter := NewRecoveryExporter(RecoveryExporterConfig{
				Source:  &recoveryExportFakeSource{items: []recoveryExportInventoryItem{item}},
				Storage: storage, Maintenance: &recoveryExportFakeMaintenance{},
				Now: func() time.Time { return time.Date(2026, 7, 18, 10, 0, 0, 0, time.UTC) },
			})
			_, err := exporter.Export(context.Background(), recoveryExportTestRequest(t, scope, output))
			if !errors.Is(err, ErrRecoveryExportFailed) {
				t.Fatalf("Export() error = %v, want scrubbed recovery error", err)
			}
			if strings.Contains(err.Error(), "provider detail") || strings.Contains(err.Error(), item.Identity.UploadID) {
				t.Fatalf("error leaked authority: %v", err)
			}
			if _, statErr := os.Stat(output); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("partial root remains: %v", statErr)
			}
		})
	}
}

func TestRecoveryExporterRejectsUnstablePresentPendingObservation(t *testing.T) {
	scope := recoveryExportTestScope()
	body := recoveryExportPNG(t)
	digest := recoveryExportDigest(body)
	uploadID := "77777777-7777-4777-8777-777777777777"
	first := recoveryPendingObservation{
		Present: true, VersionID: "immutable-version-1", ContentType: MIMEImagePNG,
		SizeBytes: int64(len(body)), SHA256: digest,
	}
	for name, second := range map[string]recoveryPendingObservation{
		"presence":     {Present: false},
		"version":      {Present: true, VersionID: "immutable-version-2", ContentType: MIMEImagePNG, SizeBytes: int64(len(body)), SHA256: digest},
		"content type": {Present: true, VersionID: first.VersionID, ContentType: MIMEImageJPEG, SizeBytes: int64(len(body)), SHA256: digest},
		"size":         {Present: true, VersionID: first.VersionID, ContentType: MIMEImagePNG, SizeBytes: int64(len(body)) + 1, SHA256: digest},
		"checksum":     {Present: true, VersionID: first.VersionID, ContentType: MIMEImagePNG, SizeBytes: int64(len(body)), SHA256: strings.Repeat("f", 64)},
	} {
		t.Run(name, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "new-export")
			item := recoveryExportInventoryItem{
				Identity: recoveryObjectIdentity{Scope: scope, UploadID: uploadID, Kind: KindProductImage},
				State:    StateUploaded, Phase: storageReferencePending,
				SealedEnvelope: bytes.Repeat([]byte("q"), 64), ContentType: MIMEImagePNG,
			}
			storage := &recoveryExportFakeStorage{
				finalized: map[string][]byte{uploadID: body},
				pendingSequence: map[string][]recoveryPendingObservation{
					uploadID: {first, second},
				},
			}
			exporter := NewRecoveryExporter(RecoveryExporterConfig{
				Source:  &recoveryExportFakeSource{items: []recoveryExportInventoryItem{item}},
				Storage: storage, Maintenance: &recoveryExportFakeMaintenance{},
			})

			if _, err := exporter.Export(t.Context(), recoveryExportTestRequest(t, scope, output)); !errors.Is(err, ErrRecoveryExportFailed) {
				t.Fatalf("Export() error = %v, want unstable observation failure", err)
			}
			if storage.pendingCalls[uploadID] != 2 {
				t.Fatalf("pending observations = %d, want 2", storage.pendingCalls[uploadID])
			}
			if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("partial root remains: %v", err)
			}
		})
	}
}

func TestRecoveryExporterRejectsExistingRootAndWrongScopeBeforeStorage(t *testing.T) {
	scope := recoveryExportTestScope()
	output := filepath.Join(t.TempDir(), "existing")
	if err := os.Mkdir(output, 0o700); err != nil {
		t.Fatal(err)
	}
	storage := &recoveryExportFakeStorage{}
	exporter := NewRecoveryExporter(RecoveryExporterConfig{
		Source: &recoveryExportFakeSource{}, Storage: storage, Maintenance: &recoveryExportFakeMaintenance{},
	})
	if _, err := exporter.Export(context.Background(), recoveryExportTestRequest(t, scope, output)); !errors.Is(err, ErrRecoveryExportOutput) {
		t.Fatalf("existing output error = %v", err)
	}
	if storage.opens != 0 {
		t.Fatalf("storage opened %d objects", storage.opens)
	}

	output = filepath.Join(t.TempDir(), "new")
	wrong := recoveryExportInventoryItem{
		Identity: recoveryObjectIdentity{
			Scope: Scope{
				TenantID: "77777777-7777-4777-8777-777777777777",
				StoreID:  scope.StoreID, OutletID: scope.OutletID,
			},
			UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindStockSheet,
		},
		State: StateReady, Phase: storageReferenceFinalized, SealedEnvelope: bytes.Repeat([]byte("s"), 64),
		ContentType: MIMETextCSV, SizeBytes: 1, SHA256: strings.Repeat("a", 64),
	}
	exporter = NewRecoveryExporter(RecoveryExporterConfig{
		Source:  &recoveryExportFakeSource{items: []recoveryExportInventoryItem{wrong}},
		Storage: storage, Maintenance: &recoveryExportFakeMaintenance{},
	})
	if _, err := exporter.Export(context.Background(), recoveryExportTestRequest(t, scope, output)); !errors.Is(err, ErrRecoveryExportFailed) {
		t.Fatalf("wrong scope error = %v", err)
	}
	if storage.opens != 0 {
		t.Fatalf("wrong-scope inventory reached storage")
	}
}

func TestRecoveryExporterRejectsArtifactHashMismatchAndRemovesPartialRoot(t *testing.T) {
	scope := recoveryExportTestScope()
	output := filepath.Join(t.TempDir(), "new-export")
	request := recoveryExportTestRequest(t, scope, output)
	request.OpenBaoSHA256 = strings.Repeat("0", 64)
	exporter := NewRecoveryExporter(RecoveryExporterConfig{
		Source:      &recoveryExportFakeSource{},
		Storage:     &recoveryExportFakeStorage{},
		Maintenance: &recoveryExportFakeMaintenance{},
	})
	if _, err := exporter.Export(t.Context(), request); !errors.Is(err, ErrRecoveryExportFailed) {
		t.Fatalf("Export() error = %v, want scrubbed artifact verification failure", err)
	}
	if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial root remains: %v", err)
	}
}

type recoveryExportFakeSource struct {
	items []recoveryExportInventoryItem
	err   error
	calls int
}

func (source *recoveryExportFakeSource) WithRecoveryExportTenant(
	ctx context.Context,
	request UploadRequestContext,
	fn func(context.Context, recoveryExportTransaction) error,
) error {
	source.calls++
	if source.err != nil {
		return source.err
	}
	return fn(ctx, recoveryExportFakeTransaction{items: source.items})
}

type recoveryExportFakeTransaction struct {
	items []recoveryExportInventoryItem
}

func (tx recoveryExportFakeTransaction) ListRecoveryExportInventory(
	context.Context,
	Scope,
) ([]recoveryExportInventoryItem, error) {
	return append([]recoveryExportInventoryItem(nil), tx.items...), nil
}

type recoveryExportFakeMaintenance struct {
	err         error
	validations int
}

func (maintenance *recoveryExportFakeMaintenance) ValidateSourceMaintenance(
	context.Context,
	UploadMaintenanceRequest,
	int64,
) error {
	maintenance.validations++
	return maintenance.err
}

type recoveryExportFakeStorage struct {
	finalized       map[string][]byte
	variants        map[string][]byte
	pending         map[string]recoveryPendingObservation
	pendingSequence map[string][]recoveryPendingObservation
	pendingCalls    map[string]int
	openErr         error
	opens           int
}

func (storage *recoveryExportFakeStorage) ObservePending(
	_ context.Context,
	referenceContext storageReferenceContext,
	_ []byte,
	_ int64,
) (recoveryPendingObservation, error) {
	if storage.openErr != nil {
		return recoveryPendingObservation{}, storage.openErr
	}
	if storage.pendingCalls == nil {
		storage.pendingCalls = make(map[string]int)
	}
	call := storage.pendingCalls[referenceContext.UploadID]
	storage.pendingCalls[referenceContext.UploadID] = call + 1
	if sequence := storage.pendingSequence[referenceContext.UploadID]; len(sequence) > 0 {
		if call >= len(sequence) {
			return sequence[len(sequence)-1], nil
		}
		return sequence[call], nil
	}
	return storage.pending[referenceContext.UploadID], nil
}

func (storage *recoveryExportFakeStorage) OpenPendingExact(
	_ context.Context,
	referenceContext storageReferenceContext,
	_ []byte,
	_ string,
	_ int64,
) (io.ReadCloser, error) {
	storage.opens++
	if storage.openErr != nil {
		return nil, storage.openErr
	}
	return io.NopCloser(bytes.NewReader(storage.finalized[referenceContext.UploadID])), nil
}

func (storage *recoveryExportFakeStorage) OpenFinalized(
	_ context.Context,
	referenceContext storageReferenceContext,
	_ []byte,
	_ int64,
) (io.ReadCloser, error) {
	storage.opens++
	if storage.openErr != nil {
		return nil, storage.openErr
	}
	return io.NopCloser(bytes.NewReader(storage.finalized[referenceContext.UploadID])), nil
}

func (storage *recoveryExportFakeStorage) OpenProcessedVariant(
	_ context.Context,
	referenceContext variantStorageReferenceContext,
	_ []byte,
	_ int64,
) (processedVariantObject, error) {
	storage.opens++
	if storage.openErr != nil {
		return processedVariantObject{}, storage.openErr
	}
	body := storage.variants[referenceContext.UploadID+"/"+string(referenceContext.VariantName)]
	return processedVariantObject{
		ContentType:   referenceContextForTestContentType(body),
		ContentLength: int64(len(body)),
		SHA256:        recoveryExportDigest(body),
		Body:          io.NopCloser(bytes.NewReader(body)),
	}, nil
}

func recoveryExportTestRequest(t *testing.T, scope Scope, output string) RecoveryExportRequest {
	t.Helper()
	sourceRoot := t.TempDir()
	artifacts := map[string][]byte{
		recoveryDatabaseFilename:             []byte("postgres dump"),
		recoveryOpenBaoFilename:              []byte("openbao snapshot"),
		recoveryDeploymentInventoryFilename:  []byte(`{"deployment":"sanitized"}`),
		recoveryStorageKeyringEscrowFilename: []byte(`{"keyring":"authenticated"}`),
	}
	paths := make(map[string]string, len(artifacts))
	hashes := make(map[string]string, len(artifacts))
	for name, body := range artifacts {
		path := filepath.Join(sourceRoot, name)
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatalf("write recovery artifact %q: %v", name, err)
		}
		paths[name] = path
		hashes[name] = recoveryExportDigest(body)
	}
	return RecoveryExportRequest{
		Maintenance: UploadMaintenanceRequest{
			Scope:     scope,
			EpochID:   "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			LeaseID:   "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			ActorID:   "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
			RequestID: "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
		},
		FencingToken:               1,
		OutputRoot:                 output,
		DatabaseSnapshotID:         "snapshot-1",
		DatabasePath:               paths[recoveryDatabaseFilename],
		OpenBaoPath:                paths[recoveryOpenBaoFilename],
		DeploymentInventoryPath:    paths[recoveryDeploymentInventoryFilename],
		StorageKeyringEscrowPath:   paths[recoveryStorageKeyringEscrowFilename],
		DatabaseSHA256:             hashes[recoveryDatabaseFilename],
		OpenBaoSHA256:              hashes[recoveryOpenBaoFilename],
		DeploymentInventorySHA256:  hashes[recoveryDeploymentInventoryFilename],
		StorageKeyringEscrowSHA256: hashes[recoveryStorageKeyringEscrowFilename],
	}
}

func recoveryExportTestScope() Scope {
	return Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
}

func recoveryExportPNG(t *testing.T) []byte {
	t.Helper()
	var output bytes.Buffer
	picture := image.NewRGBA(image.Rect(0, 0, 1, 1))
	picture.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	if err := png.Encode(&output, picture); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func recoveryExportDigest(body []byte) string {
	digest := sha256.Sum256(body)
	return hex.EncodeToString(digest[:])
}

func referenceContextForTestContentType(body []byte) string {
	if len(body) > 0 {
		return MIMEImagePNG
	}
	return ""
}
