package uploads

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const recoveryManifestFilename = "recovery-manifest.json"

var (
	ErrRecoveryExportConfiguration = errors.New("upload recovery export configuration is invalid")
	ErrRecoveryExportOutput        = errors.New("upload recovery export output is invalid")
	ErrRecoveryExportFailed        = errors.New("upload recovery export failed")
)

type RecoveryExportRequest struct {
	Maintenance                UploadMaintenanceRequest
	FencingToken               int64
	OutputRoot                 string
	DatabaseSnapshotID         string
	DatabasePath               string
	OpenBaoPath                string
	DeploymentInventoryPath    string
	StorageKeyringEscrowPath   string
	DatabaseSHA256             string
	OpenBaoSHA256              string
	DeploymentInventorySHA256  string
	StorageKeyringEscrowSHA256 string
}

// RecoveryExportResult is safe for operator reporting: it contains no scope,
// object, provider, credential, path, version, or integrity authority.
type RecoveryExportResult struct {
	ObjectCount        int   `json:"object_count"`
	PresentObjectCount int   `json:"present_object_count"`
	TotalBytes         int64 `json:"total_bytes"`
	Complete           bool  `json:"complete"`
}

type RecoveryExporterConfig struct {
	Source      recoveryExportStore
	Storage     recoveryExportStorage
	Maintenance recoverySourceMaintenanceValidator
	Now         func() time.Time
}

type RecoveryExporter struct {
	source      recoveryExportStore
	storage     recoveryExportStorage
	maintenance recoverySourceMaintenanceValidator
	now         func() time.Time
}

type recoverySourceMaintenanceValidator interface {
	ValidateSourceMaintenance(context.Context, UploadMaintenanceRequest, int64) error
}

type recoveryExportStore interface {
	WithRecoveryExportTenant(context.Context, UploadRequestContext, func(context.Context, recoveryExportTransaction) error) error
}

type recoveryExportTransaction interface {
	ListRecoveryExportInventory(context.Context, Scope) ([]recoveryExportInventoryItem, error)
}

type recoveryExportStorage interface {
	ObservePending(context.Context, storageReferenceContext, []byte, int64) (recoveryPendingObservation, error)
	OpenPendingExact(context.Context, storageReferenceContext, []byte, string, int64) (io.ReadCloser, error)
	OpenFinalized(context.Context, storageReferenceContext, []byte, int64) (io.ReadCloser, error)
	OpenProcessedVariant(context.Context, variantStorageReferenceContext, []byte, int64) (processedVariantObject, error)
}

type recoveryExportInventoryItem struct {
	Identity        recoveryObjectIdentity
	State           LifecycleState
	Phase           storageReferencePhase
	SealedEnvelope  []byte
	ContentType     string
	SizeBytes       int64
	SHA256          string
	PublicReference string
	OpaqueReference string
}

type recoveryPendingObservation struct {
	Present     bool
	VersionID   string
	ContentType string
	SizeBytes   int64
	SHA256      string
}

type plannedRecoveryExport struct {
	item        recoveryExportInventoryItem
	logicalID   string
	backupPath  string
	present     bool
	versionID   string
	contentType string
	sizeBytes   int64
	sha256      string
}

type openedRecoveryExportObject struct {
	body        io.ReadCloser
	contentType string
	sizeBytes   int64
	sha256      string
}

func NewRecoveryExporter(config RecoveryExporterConfig) *RecoveryExporter {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &RecoveryExporter{
		source: config.Source, storage: config.Storage, maintenance: config.Maintenance, now: config.Now,
	}
}

func (exporter *RecoveryExporter) Export(
	ctx context.Context,
	request RecoveryExportRequest,
) (RecoveryExportResult, error) {
	if !validRecoveryExportRequest(exporter, request) {
		return RecoveryExportResult{}, ErrRecoveryExportConfiguration
	}
	if err := os.Mkdir(request.OutputRoot, 0o700); err != nil {
		return RecoveryExportResult{}, ErrRecoveryExportOutput
	}
	complete := false
	defer func() {
		if !complete {
			_ = os.RemoveAll(request.OutputRoot)
		}
	}()

	if exporter.maintenance.ValidateSourceMaintenance(ctx, request.Maintenance, request.FencingToken) != nil {
		return RecoveryExportResult{}, ErrRecoveryExportFailed
	}
	var inventory []recoveryExportInventoryItem
	err := exporter.source.WithRecoveryExportTenant(ctx, UploadRequestContext{
		Scope:     request.Maintenance.Scope,
		ActorType: "service",
		ActorID:   request.Maintenance.ActorID,
		RequestID: request.Maintenance.RequestID,
	}, func(ctx context.Context, tx recoveryExportTransaction) error {
		if tx == nil {
			return ErrRecoveryExportFailed
		}
		var loadErr error
		inventory, loadErr = tx.ListRecoveryExportInventory(ctx, request.Maintenance.Scope)
		return loadErr
	})
	if err != nil {
		return RecoveryExportResult{}, ErrRecoveryExportFailed
	}
	planned, err := exporter.plan(ctx, request.Maintenance.Scope, inventory)
	if err != nil {
		return RecoveryExportResult{}, ErrRecoveryExportFailed
	}

	manifest := RecoveryManifest{
		Version:                    recoveryManifestVersion,
		CreatedAt:                  exporter.now().UTC(),
		SourceSpec:                 recoveryManifestSourceSpec,
		MaintenanceEpoch:           request.Maintenance.EpochID,
		DatabaseSnapshotID:         request.DatabaseSnapshotID,
		DatabaseSHA256:             request.DatabaseSHA256,
		OpenBaoSHA256:              request.OpenBaoSHA256,
		DeploymentInventorySHA256:  request.DeploymentInventorySHA256,
		StorageKeyringEscrowSHA256: request.StorageKeyringEscrowSHA256,
		Objects:                    make([]RecoveryObject, 0, len(planned)),
	}
	identities := make([]recoveryObjectIdentity, 0, len(planned))
	presentCount := 0
	for _, object := range planned {
		identity := object.item.Identity
		identity.Present = object.present
		identities = append(identities, identity)
		entry := RecoveryObject{
			LogicalID:  object.logicalID,
			Kind:       string(identity.Kind),
			Variant:    string(identity.Variant),
			Present:    object.present,
			BackupPath: object.backupPath,
		}
		if object.present {
			detected, err := exporter.writeObject(ctx, request.OutputRoot, object)
			if err != nil {
				return RecoveryExportResult{}, ErrRecoveryExportFailed
			}
			if object.item.Phase == storageReferencePending {
				referenceContext := storageReferenceContext{
					Scope: object.item.Identity.Scope, UploadID: object.item.Identity.UploadID,
					Kind: object.item.Identity.Kind, Phase: storageReferencePending,
				}
				observed, err := exporter.storage.ObservePending(
					ctx, referenceContext, object.item.SealedEnvelope,
					MaxBytesForKind(object.item.Identity.Kind),
				)
				expected := recoveryPendingObservation{
					Present: true, VersionID: object.versionID, ContentType: object.contentType,
					SizeBytes: object.sizeBytes, SHA256: object.sha256,
				}
				if err != nil || observed != expected {
					return RecoveryExportResult{}, ErrRecoveryExportFailed
				}
			}
			entry.ContentType = detected.ContentType
			entry.SizeBytes = detected.SizeBytes
			entry.SHA256 = detected.SHA256
			manifest.TotalBytes += detected.SizeBytes
			presentCount++
		}
		manifest.Objects = append(manifest.Objects, entry)
	}
	manifest.ObjectCount = len(manifest.Objects)
	if validateRecoveryManifestInventory(manifest, identities) != nil {
		return RecoveryExportResult{}, ErrRecoveryExportFailed
	}
	if err := exporter.writeArtifacts(request.OutputRoot, request); err != nil {
		return RecoveryExportResult{}, ErrRecoveryExportFailed
	}
	if exporter.maintenance.ValidateSourceMaintenance(ctx, request.Maintenance, request.FencingToken) != nil {
		return RecoveryExportResult{}, ErrRecoveryExportFailed
	}
	if err := publishRecoveryManifest(request.OutputRoot, manifest); err != nil {
		return RecoveryExportResult{}, ErrRecoveryExportFailed
	}
	complete = true
	return RecoveryExportResult{
		ObjectCount:        manifest.ObjectCount,
		PresentObjectCount: presentCount,
		TotalBytes:         manifest.TotalBytes,
		Complete:           true,
	}, nil
}

func (exporter *RecoveryExporter) writeArtifacts(root string, request RecoveryExportRequest) error {
	artifacts := recoveryManifestArtifacts(RecoveryManifest{
		DatabaseSHA256:             request.DatabaseSHA256,
		OpenBaoSHA256:              request.OpenBaoSHA256,
		DeploymentInventorySHA256:  request.DeploymentInventorySHA256,
		StorageKeyringEscrowSHA256: request.StorageKeyringEscrowSHA256,
	})
	paths := []string{
		request.DatabasePath,
		request.OpenBaoPath,
		request.DeploymentInventoryPath,
		request.StorageKeyringEscrowPath,
	}
	for index := range artifacts {
		artifacts[index].sourcePath = paths[index]
		if err := writeRecoveryArtifact(root, artifacts[index]); err != nil {
			return err
		}
	}
	return nil
}

func writeRecoveryArtifact(root string, artifact recoveryArtifactSpec) error {
	sourceInfo, err := os.Lstat(artifact.sourcePath)
	if err != nil || !sourceInfo.Mode().IsRegular() || sourceInfo.Mode()&os.ModeSymlink != 0 ||
		sourceInfo.Size() < 2 || sourceInfo.Size() > artifact.maximumBytes {
		return ErrRecoveryExportFailed
	}
	source, err := os.Open(artifact.sourcePath)
	if err != nil {
		return ErrRecoveryExportFailed
	}
	openedInfo, err := source.Stat()
	if err != nil || !os.SameFile(sourceInfo, openedInfo) {
		_ = source.Close()
		return ErrRecoveryExportFailed
	}
	temporary, err := os.CreateTemp(root, ".recovery-artifact-*")
	if err != nil {
		_ = source.Close()
		return err
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		_ = source.Close()
		return err
	}
	digest := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(temporary, digest), io.LimitReader(source, artifact.maximumBytes+1))
	closeSourceErr := source.Close()
	syncErr := temporary.Sync()
	closeTargetErr := temporary.Close()
	if copyErr != nil || closeSourceErr != nil || syncErr != nil || closeTargetErr != nil ||
		written < 2 || written > artifact.maximumBytes ||
		!recoveryDigestMatches(digest, artifact.expectedHash) {
		return ErrRecoveryExportFailed
	}
	return os.Rename(temporaryPath, filepath.Join(root, artifact.name))
}

func (exporter *RecoveryExporter) plan(
	ctx context.Context,
	scope Scope,
	inventory []recoveryExportInventoryItem,
) ([]plannedRecoveryExport, error) {
	planned := make([]plannedRecoveryExport, 0, len(inventory))
	seen := make(map[string]struct{}, len(inventory))
	for _, item := range inventory {
		if err := validateRecoveryExportInventoryItem(scope, item); err != nil {
			return nil, err
		}
		logicalID, err := recoveryLogicalID(item.Identity)
		if err != nil {
			return nil, err
		}
		if _, duplicate := seen[logicalID]; duplicate {
			return nil, ErrRecoveryExportFailed
		}
		seen[logicalID] = struct{}{}
		backupPath, err := recoveryBackupPath(logicalID)
		if err != nil {
			return nil, err
		}
		object := plannedRecoveryExport{
			item: item, logicalID: logicalID, backupPath: backupPath,
			present: true, contentType: item.ContentType, sizeBytes: item.SizeBytes, sha256: item.SHA256,
		}
		if item.Phase == storageReferencePending {
			context := storageReferenceContext{
				Scope: item.Identity.Scope, UploadID: item.Identity.UploadID,
				Kind: item.Identity.Kind, Phase: storageReferencePending,
			}
			observation, observeErr := exporter.storage.ObservePending(
				ctx, context, item.SealedEnvelope, MaxBytesForKind(item.Identity.Kind),
			)
			if observeErr != nil {
				return nil, observeErr
			}
			object.present = observation.Present
			if observation.Present {
				if !validImmutableProviderVersion(observation.VersionID) ||
					!validRecoveryContentType(item.Identity.Kind, "", observation.ContentType) ||
					observation.ContentType != item.ContentType ||
					observation.SizeBytes < 1 ||
					observation.SizeBytes > MaxBytesForKind(item.Identity.Kind) ||
					!validLowercaseSHA256(observation.SHA256) {
					return nil, ErrRecoveryExportFailed
				}
				object.versionID = observation.VersionID
				object.contentType = observation.ContentType
				object.sizeBytes = observation.SizeBytes
				object.sha256 = observation.SHA256
			} else if observation.VersionID != "" || observation.ContentType != "" ||
				observation.SizeBytes != 0 || observation.SHA256 != "" {
				return nil, ErrRecoveryExportFailed
			}
		}
		planned = append(planned, object)
	}
	sort.Slice(planned, func(left, right int) bool {
		return planned[left].logicalID < planned[right].logicalID
	})
	return planned, nil
}

func (exporter *RecoveryExporter) writeObject(
	ctx context.Context,
	root string,
	object plannedRecoveryExport,
) (DetectedUploadContent, error) {
	opened, err := exporter.openObject(ctx, object)
	if err != nil || opened.body == nil {
		return DetectedUploadContent{}, ErrRecoveryExportFailed
	}
	expectedContentType := object.contentType
	expectedSizeBytes := object.sizeBytes
	expectedSHA256 := object.sha256
	if object.item.Identity.Variant != "" {
		if !validRecoveryContentType(object.item.Identity.Kind, object.item.Identity.Variant, opened.contentType) ||
			opened.sizeBytes < 1 || opened.sizeBytes > MaxBytesForKind(object.item.Identity.Kind) ||
			opened.sha256 != object.item.SHA256 {
			_ = opened.body.Close()
			return DetectedUploadContent{}, ErrRecoveryExportFailed
		}
		expectedContentType = opened.contentType
		expectedSizeBytes = opened.sizeBytes
		expectedSHA256 = opened.sha256
	}
	relative := filepath.FromSlash(object.backupPath)
	target := filepath.Join(root, relative)
	directory := filepath.Dir(target)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		_ = opened.body.Close()
		return DetectedUploadContent{}, err
	}
	temporary, err := os.CreateTemp(directory, ".recovery-object-*")
	if err != nil {
		_ = opened.body.Close()
		return DetectedUploadContent{}, err
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		_ = opened.body.Close()
		return DetectedUploadContent{}, err
	}
	maximum := MaxBytesForKind(object.item.Identity.Kind)
	written, copyErr := io.Copy(temporary, io.LimitReader(opened.body, maximum+1))
	closeBodyErr := opened.body.Close()
	syncErr := temporary.Sync()
	closeFileErr := temporary.Close()
	if copyErr != nil || closeBodyErr != nil || syncErr != nil || closeFileErr != nil ||
		written != expectedSizeBytes || written > maximum {
		return DetectedUploadContent{}, ErrRecoveryExportFailed
	}
	detectedFile, err := os.Open(temporaryPath) // #nosec G304 -- temporaryPath is returned by os.CreateTemp in the validated export directory above.
	if err != nil {
		return DetectedUploadContent{}, err
	}
	detected, detection := DetectUploadContent(detectedFile, object.item.Identity.Kind)
	closeDetectionErr := detectedFile.Close()
	if !detection.OK() || closeDetectionErr != nil ||
		detected.ContentType != expectedContentType ||
		detected.SizeBytes != expectedSizeBytes ||
		detected.SHA256 != expectedSHA256 ||
		(opened.contentType != "" && opened.contentType != detected.ContentType) ||
		(opened.sizeBytes != 0 && opened.sizeBytes != detected.SizeBytes) ||
		(opened.sha256 != "" && opened.sha256 != detected.SHA256) {
		return DetectedUploadContent{}, ErrRecoveryExportFailed
	}
	if err := os.Rename(temporaryPath, target); err != nil {
		return DetectedUploadContent{}, err
	}
	return detected, nil
}

func (exporter *RecoveryExporter) openObject(
	ctx context.Context,
	object plannedRecoveryExport,
) (openedRecoveryExportObject, error) {
	item := object.item
	maximum := MaxBytesForKind(item.Identity.Kind)
	switch {
	case item.Identity.Variant != "":
		value, err := exporter.storage.OpenProcessedVariant(ctx, variantStorageReferenceContext{
			Scope:       item.Identity.Scope,
			UploadID:    item.Identity.UploadID,
			VariantName: item.Identity.Variant,
			SHA256:      item.SHA256,
			PublicRef:   item.PublicReference,
			OpaqueRef:   item.OpaqueReference,
		}, item.SealedEnvelope, maximum)
		if err != nil {
			return openedRecoveryExportObject{}, err
		}
		return openedRecoveryExportObject{
			body: value.Body, contentType: value.ContentType,
			sizeBytes: value.ContentLength, sha256: value.SHA256,
		}, nil
	case item.Phase == storageReferencePending:
		body, err := exporter.storage.OpenPendingExact(ctx, storageReferenceContext{
			Scope: item.Identity.Scope, UploadID: item.Identity.UploadID,
			Kind: item.Identity.Kind, Phase: storageReferencePending,
		}, item.SealedEnvelope, object.versionID, maximum)
		return openedRecoveryExportObject{body: body}, err
	case item.Phase == storageReferenceFinalized:
		body, err := exporter.storage.OpenFinalized(ctx, storageReferenceContext{
			Scope: item.Identity.Scope, UploadID: item.Identity.UploadID,
			Kind: item.Identity.Kind, Phase: storageReferenceFinalized,
		}, item.SealedEnvelope, maximum)
		return openedRecoveryExportObject{body: body}, err
	default:
		return openedRecoveryExportObject{}, ErrRecoveryExportFailed
	}
}

func validateRecoveryExportInventoryItem(scope Scope, item recoveryExportInventoryItem) error {
	if !item.Identity.Scope.Matches(scope) ||
		len(item.SealedEnvelope) < 64 || len(item.SealedEnvelope) > 4096 ||
		!knownLifecycleState(item.State) || item.State == StateDeleted {
		return ErrRecoveryExportFailed
	}
	if item.Identity.Variant != "" {
		if item.Identity.Kind != KindProductImage || item.Phase != "" ||
			!validLowercaseSHA256(item.SHA256) ||
			!validLowercaseSHA256(item.OpaqueReference) ||
			!boundedExact(item.PublicReference, 4096) ||
			!strings.HasSuffix(item.PublicReference, "/"+item.OpaqueReference) ||
			item.ContentType != "" || item.SizeBytes != 0 {
			return ErrRecoveryExportFailed
		}
		_, ok := imageVariantSpec(item.Identity.Variant)
		if !ok {
			return ErrRecoveryExportFailed
		}
		return nil
	}
	if !storageReferencePhaseMatchesState(item.State, item.Phase) {
		return ErrRecoveryExportFailed
	}
	if item.Phase == storageReferencePending {
		if !containsExact(AllowedContentTypes(item.Identity.Kind), item.ContentType) ||
			item.SizeBytes != 0 || item.SHA256 != "" {
			return ErrRecoveryExportFailed
		}
		return nil
	}
	if !validRecoveryContentType(item.Identity.Kind, "", item.ContentType) ||
		item.SizeBytes < 1 || item.SizeBytes > MaxBytesForKind(item.Identity.Kind) ||
		!validLowercaseSHA256(item.SHA256) {
		return ErrRecoveryExportFailed
	}
	return nil
}

func validRecoveryExportRequest(exporter *RecoveryExporter, request RecoveryExportRequest) bool {
	if exporter == nil || exporter.source == nil || exporter.storage == nil ||
		exporter.maintenance == nil || exporter.now == nil ||
		!request.Maintenance.Scope.CanonicalUUIDs() ||
		!canonicalRecoveryUUID(request.Maintenance.EpochID) ||
		!canonicalRecoveryUUID(request.Maintenance.LeaseID) ||
		!canonicalRecoveryUUID(request.Maintenance.ActorID) ||
		!canonicalRecoveryUUID(request.Maintenance.RequestID) ||
		request.FencingToken < 1 ||
		!filepath.IsAbs(request.OutputRoot) ||
		filepath.Clean(request.OutputRoot) != request.OutputRoot ||
		strings.ContainsRune(request.OutputRoot, '\x00') ||
		!boundedExact(request.DatabaseSnapshotID, 255) ||
		!validRecoveryArtifactSource(request.DatabasePath) ||
		!validRecoveryArtifactSource(request.OpenBaoPath) ||
		!validRecoveryArtifactSource(request.DeploymentInventoryPath) ||
		!validRecoveryArtifactSource(request.StorageKeyringEscrowPath) ||
		!validLowercaseSHA256(request.DatabaseSHA256) ||
		!validLowercaseSHA256(request.OpenBaoSHA256) ||
		!validLowercaseSHA256(request.DeploymentInventorySHA256) ||
		!validLowercaseSHA256(request.StorageKeyringEscrowSHA256) {
		return false
	}
	return true
}

func validRecoveryArtifactSource(path string) bool {
	return filepath.IsAbs(path) &&
		filepath.Clean(path) == path &&
		!strings.ContainsRune(path, '\x00')
}

func publishRecoveryManifest(root string, manifest RecoveryManifest) error {
	if err := validateRecoveryManifest(manifest); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(root, ".recovery-manifest-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return err
	}
	encoder := json.NewEncoder(temporary)
	if err := encoder.Encode(manifest); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, filepath.Join(root, recoveryManifestFilename)); err != nil {
		return fmt.Errorf("publish recovery manifest: %w", err)
	}
	directory, err := os.Open(root) // #nosec G304 -- root is the validated private recovery export directory and is opened only for fsync.
	if err != nil {
		return err
	}
	syncErr := directory.Sync()
	closeErr := directory.Close()
	if syncErr != nil {
		return syncErr
	}
	return closeErr
}
