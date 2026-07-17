package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/zapna/core/internal/idempotency"
)

const (
	recoveryReportSchema        = "v2-029.upload-recovery.v1"
	recoveryModeDryRun          = "dry-run"
	recoveryModeApply           = "apply"
	recoveryApplyAction         = "v2_029_upload_disaster_restore"
	recoveryInputBindingDomain  = "zapna.upload.recovery-input-binding.v1"
	recoveryFileAggregateDomain = "zapna.upload.recovery-file-aggregate.v1"
)

var (
	ErrRecoveryConfiguration = errors.New("upload recovery configuration is invalid")
	ErrRecoveryValidation    = errors.New("upload recovery validation failed")
	ErrRecoveryApproval      = errors.New("upload recovery approval denied")
	ErrRecoveryIdempotency   = errors.New("upload recovery idempotency conflict")
	ErrRecoveryInProgress    = errors.New("upload recovery apply is in progress")
	ErrRecoveryProvider      = errors.New("upload recovery provider verification failed")
	ErrRecoveryReseal        = errors.New("upload recovery re-seal failed")
	ErrRecoveryCleanup       = errors.New("upload recovery provider cleanup failed")
)

type RecoveryObjectInput struct {
	Body        io.Reader
	Present     bool
	SizeBytes   int64
	SHA256      string
	ContentType string
}

type PendingRestoreInput struct {
	Object              RecoveryObjectInput
	DeclaredContentType string
}

type RecoveryDryRunRequest struct {
	Scope              Scope
	Manifest           []byte
	ManifestSHA256     string
	MaintenanceEpoch   string
	TargetLeaseID      string
	TargetFencingToken int64
	ActorID            string
	RequestID          string
}

type RecoveryApplyRequest struct {
	RecoveryDryRunRequest
	ApprovalID           string
	IdempotencyKey       string
	ApprovedDryRunSHA256 string
}

// RecoveryReport is deliberately fixed and contains one named integrity
// binding. Raw scope, provider, object, lease, approval, and credential
// authority never enters operator output.
type RecoveryReport struct {
	Schema                 string `json:"schema"`
	Mode                   string `json:"mode"`
	InputBindingSHA256     string `json:"input_binding_sha256"`
	DatabaseRestored       bool   `json:"database_restored"`
	KeyringAuthenticated   bool   `json:"keyring_authenticated"`
	ManifestVerified       bool   `json:"manifest_verified"`
	InventoryVerified      bool   `json:"inventory_verified"`
	TargetLeaseVerified    bool   `json:"target_lease_verified"`
	TargetPrepared         bool   `json:"target_prepared"`
	ProviderInputsVerified bool   `json:"provider_inputs_verified"`
	ObjectsResealed        bool   `json:"objects_resealed"`
	ApprovalConsumed       bool   `json:"approval_consumed"`
	Complete               bool   `json:"complete"`
}

type recoveryRestoreRow struct {
	Identity                    recoveryObjectIdentity
	Phase                       storageReferencePhase
	DeclaredContentType         string
	SHA256                      string
	SizeBytes                   int64
	OldStorageReferenceEnvelope []byte
	PublicReference             string
	OpaqueReference             string
}

type recoveryInputSource interface {
	OpenRecoveryObject(context.Context, string) (io.ReadCloser, error)
	OpenRecoveryArtifact(context.Context, string) (io.ReadCloser, error)
}

// recoveryStorageAdapter is intentionally separate from UploadStorage. Runtime
// callers cannot obtain restore authority or broaden ordinary object access.
// Each Restore* implementation returns a newly sealed reference only after
// exact version, SSE-KMS, content type, size, and checksum verification.
type recoveryStorageAdapter interface {
	// ValidateRecoveryTarget requires an empty target when requireEmpty is
	// true. A false value accepts only an exact compatible partial target so
	// idempotent Restore* calls can close a crash-before-checkpoint gap.
	ValidateRecoveryTarget(context.Context, Scope, bool) error
	// RestoreAbsentPending creates fresh target-local sealed authority for the
	// canonical no-object state without writing provider object bytes.
	RestoreAbsentPending(context.Context, storageReferenceContext) ([]byte, error)
	RestorePending(context.Context, storageReferenceContext, PendingRestoreInput) ([]byte, error)
	RestoreFinalized(context.Context, storageReferenceContext, RecoveryObjectInput) ([]byte, error)
	RestoreProcessedVariant(context.Context, variantStorageReferenceContext, RecoveryObjectInput) ([]byte, error)
	DiscardRestored(context.Context, []byte) error
}

type recoveryStore interface {
	WithRecoveryTenant(context.Context, UploadRequestContext, func(context.Context, recoveryTransaction) error) error
}

type recoveryTransaction interface {
	RequireTargetRestore(context.Context, UploadRestoreLeaseRequest, int64) error
	ValidateRestoredDatabase(context.Context, Scope) error
	ValidateStorageKeyringInventory(context.Context, Scope) error
	ListRecoveryRestoreRows(context.Context, Scope) ([]recoveryRestoreRow, error)
	LookupCommittedRecoveryApply(context.Context, recoveryApplyAuthorization) (*RecoveryReport, error)
	BeginRecoveryApply(context.Context, recoveryApplyAuthorization) (recoveryApplyClaim, error)
	// ResealRecoveryObject must enforce the optimistic old-envelope predicate
	// and atomically commit the new envelope, bounded audit, and idempotency
	// checkpoint inside the caller's forced-RLS transaction.
	ResealRecoveryObject(context.Context, recoveryApplyAuthorization, recoveryRestoreRow, string, []byte) error
	CompleteRecoveryApply(context.Context, recoveryApplyAuthorization, RecoveryReport) error
}

type recoveryApplyDisposition string

const (
	recoveryApplyStarted recoveryApplyDisposition = "started"
	recoveryApplyResume  recoveryApplyDisposition = "resume"
	recoveryApplyReplay  recoveryApplyDisposition = "replay"
)

type recoveryApplyClaim struct {
	Disposition         recoveryApplyDisposition
	CompletedLogicalIDs map[string]struct{}
	StoredReport        *RecoveryReport
}

// recoveryApplyAuthorization is the narrow bridge to the existing V2-026
// protected action and the single (tenant_id, scope, key) idempotency record.
// Implementations must consume ApprovalID once and checkpoint the completed
// logical IDs in that same idempotency record.
type recoveryApplyAuthorization struct {
	Scope               Scope
	Action              string
	ActorID             string
	RequestID           string
	ApprovalID          string
	IdempotencyKey      string
	DryRunReportSHA256  string
	InputBindingSHA256  string
	CompletedLogicalIDs map[string]struct{}
}

type RecoveryService struct {
	store   recoveryStore
	storage recoveryStorageAdapter
	input   recoveryInputSource
}

func NewRecoveryService(
	store recoveryStore,
	storage recoveryStorageAdapter,
	input recoveryInputSource,
) (*RecoveryService, error) {
	if store == nil || storage == nil || input == nil {
		return nil, ErrRecoveryConfiguration
	}
	return &RecoveryService{store: store, storage: storage, input: input}, nil
}

func (service *RecoveryService) DryRun(
	ctx context.Context,
	request RecoveryDryRunRequest,
) (RecoveryReport, error) {
	prepared, err := service.prepare(ctx, request)
	if err != nil {
		return RecoveryReport{}, err
	}
	if service.storage.ValidateRecoveryTarget(ctx, request.Scope, true) != nil {
		return RecoveryReport{}, ErrRecoveryProvider
	}
	return recoveryDryRunReport(prepared.inputBindingSHA256), nil
}

func (service *RecoveryService) Apply(
	ctx context.Context,
	request RecoveryApplyRequest,
) (RecoveryReport, error) {
	if err := validateRecoveryReplayRequest(service, request); err != nil {
		return RecoveryReport{}, err
	}
	replayAuthorization := recoveryApplyAuthorization{
		Scope:              request.Scope,
		Action:             recoveryApplyAction,
		ActorID:            request.ActorID,
		RequestID:          request.RequestID,
		ApprovalID:         request.ApprovalID,
		IdempotencyKey:     request.IdempotencyKey,
		DryRunReportSHA256: request.ApprovedDryRunSHA256,
	}
	var committed *RecoveryReport
	err := service.withRecoveryReplayTransaction(ctx, request.RecoveryDryRunRequest, func(ctx context.Context, tx recoveryTransaction) error {
		var lookupErr error
		committed, lookupErr = tx.LookupCommittedRecoveryApply(ctx, replayAuthorization)
		return lookupErr
	})
	if err != nil {
		return RecoveryReport{}, ErrRecoveryIdempotency
	}
	if committed != nil {
		expected := recoveryApplyReport(committed.InputBindingSHA256)
		dryRunHash, hashErr := RecoveryReportSHA256(recoveryDryRunReport(committed.InputBindingSHA256))
		if hashErr != nil || *committed != expected ||
			subtle.ConstantTimeCompare([]byte(dryRunHash), []byte(request.ApprovedDryRunSHA256)) != 1 {
			return RecoveryReport{}, ErrRecoveryIdempotency
		}
		return *committed, nil
	}

	prepared, err := service.prepare(ctx, request.RecoveryDryRunRequest)
	if err != nil {
		return RecoveryReport{}, err
	}
	dryRun := recoveryDryRunReport(prepared.inputBindingSHA256)
	dryRunHash, err := RecoveryReportSHA256(dryRun)
	if err != nil ||
		!validLowercaseSHA256(request.ApprovedDryRunSHA256) ||
		subtle.ConstantTimeCompare([]byte(dryRunHash), []byte(request.ApprovedDryRunSHA256)) != 1 {
		return RecoveryReport{}, ErrRecoveryApproval
	}
	if !canonicalRecoveryUUID(request.ApprovalID) ||
		idempotency.ValidateKey(request.IdempotencyKey) != nil {
		return RecoveryReport{}, ErrRecoveryApproval
	}

	authorization := recoveryApplyAuthorization{
		Scope:               request.Scope,
		Action:              recoveryApplyAction,
		ActorID:             request.ActorID,
		RequestID:           request.RequestID,
		ApprovalID:          request.ApprovalID,
		IdempotencyKey:      request.IdempotencyKey,
		DryRunReportSHA256:  dryRunHash,
		InputBindingSHA256:  prepared.inputBindingSHA256,
		CompletedLogicalIDs: map[string]struct{}{},
	}
	var claim recoveryApplyClaim
	err = service.withRecoveryTransaction(ctx, request.RecoveryDryRunRequest, func(ctx context.Context, tx recoveryTransaction) error {
		var beginErr error
		claim, beginErr = tx.BeginRecoveryApply(ctx, authorization)
		return beginErr
	})
	if err != nil {
		return RecoveryReport{}, recoveryApplyBeginError(err)
	}
	if claim.Disposition == recoveryApplyReplay {
		if claim.StoredReport == nil || *claim.StoredReport != recoveryApplyReport(prepared.inputBindingSHA256) {
			return RecoveryReport{}, ErrRecoveryIdempotency
		}
		return *claim.StoredReport, nil
	}
	if claim.Disposition != recoveryApplyStarted && claim.Disposition != recoveryApplyResume {
		return RecoveryReport{}, ErrRecoveryInProgress
	}
	if err := validateRecoveryCompletedSet(claim.CompletedLogicalIDs, prepared.rowsByLogicalID); err != nil {
		return RecoveryReport{}, err
	}
	if service.storage.ValidateRecoveryTarget(
		ctx,
		request.Scope,
		claim.Disposition == recoveryApplyStarted,
	) != nil {
		return RecoveryReport{}, ErrRecoveryProvider
	}
	for logicalID := range claim.CompletedLogicalIDs {
		authorization.CompletedLogicalIDs[logicalID] = struct{}{}
	}

	for _, object := range prepared.manifest.Objects {
		if _, completed := authorization.CompletedLogicalIDs[object.LogicalID]; completed {
			continue
		}
		row := prepared.rowsByLogicalID[object.LogicalID]
		var newEnvelope []byte
		restoredProviderObject := false
		if object.Present {
			body, readErr := service.readRecoveryObject(ctx, object)
			if readErr != nil {
				return RecoveryReport{}, readErr
			}
			newEnvelope, err = service.restoreObject(ctx, row, object, body)
			if err != nil {
				return RecoveryReport{}, err
			}
			restoredProviderObject = true
		} else if row.Phase != storageReferencePending || row.Identity.Variant != "" {
			return RecoveryReport{}, ErrRecoveryValidation
		} else {
			newEnvelope, err = service.storage.RestoreAbsentPending(ctx, storageReferenceContext{
				Scope:    row.Identity.Scope,
				UploadID: row.Identity.UploadID,
				Kind:     row.Identity.Kind,
				Phase:    storageReferencePending,
			})
			if err != nil || len(newEnvelope) < 64 || len(newEnvelope) > 4096 ||
				subtle.ConstantTimeCompare(newEnvelope, row.OldStorageReferenceEnvelope) == 1 {
				return RecoveryReport{}, ErrRecoveryProvider
			}
		}

		err = service.withRecoveryTransaction(ctx, request.RecoveryDryRunRequest, func(ctx context.Context, tx recoveryTransaction) error {
			return tx.ResealRecoveryObject(ctx, authorization, row, object.LogicalID, append([]byte(nil), newEnvelope...))
		})
		if err != nil {
			if restoredProviderObject && service.storage.DiscardRestored(ctx, newEnvelope) != nil {
				return RecoveryReport{}, ErrRecoveryCleanup
			}
			return RecoveryReport{}, ErrRecoveryReseal
		}
		authorization.CompletedLogicalIDs[object.LogicalID] = struct{}{}
	}

	report := recoveryApplyReport(prepared.inputBindingSHA256)
	err = service.withRecoveryTransaction(ctx, request.RecoveryDryRunRequest, func(ctx context.Context, tx recoveryTransaction) error {
		return tx.CompleteRecoveryApply(ctx, authorization, report)
	})
	if err != nil {
		return RecoveryReport{}, ErrRecoveryIdempotency
	}
	return report, nil
}

func validateRecoveryReplayRequest(service *RecoveryService, request RecoveryApplyRequest) error {
	if service == nil || service.store == nil || service.storage == nil || service.input == nil ||
		!request.Scope.CanonicalUUIDs() ||
		!boundedRecoveryIdentifier(request.ActorID, 255) ||
		!canonicalRecoveryUUID(request.RequestID) ||
		!canonicalRecoveryUUID(request.ApprovalID) ||
		idempotency.ValidateKey(request.IdempotencyKey) != nil ||
		!validLowercaseSHA256(request.ApprovedDryRunSHA256) {
		return ErrRecoveryApproval
	}
	return nil
}

type preparedRecovery struct {
	manifest           RecoveryManifest
	rowsByLogicalID    map[string]recoveryRestoreRow
	inputBindingSHA256 string
}

func (service *RecoveryService) prepare(
	ctx context.Context,
	request RecoveryDryRunRequest,
) (preparedRecovery, error) {
	manifest, manifestHash, err := validateRecoveryDryRunRequest(request)
	if err != nil || service == nil || service.store == nil || service.storage == nil || service.input == nil {
		return preparedRecovery{}, ErrRecoveryValidation
	}
	var rows []recoveryRestoreRow
	err = service.withRecoveryTransaction(ctx, request, func(ctx context.Context, tx recoveryTransaction) error {
		if err := tx.ValidateRestoredDatabase(ctx, request.Scope); err != nil {
			return err
		}
		if err := tx.ValidateStorageKeyringInventory(ctx, request.Scope); err != nil {
			return err
		}
		var listErr error
		rows, listErr = tx.ListRecoveryRestoreRows(ctx, request.Scope)
		return listErr
	})
	if err != nil {
		return preparedRecovery{}, ErrRecoveryValidation
	}
	rowsByLogicalID, identities, err := indexRecoveryRows(request.Scope, rows)
	if err != nil || validateRecoveryManifestInventory(manifest, identities) != nil {
		return preparedRecovery{}, ErrRecoveryValidation
	}
	if err := validateRecoveryRowsAgainstManifest(rowsByLogicalID, manifest); err != nil {
		return preparedRecovery{}, err
	}
	fileAggregate, err := service.validateRecoveryFiles(ctx, manifest)
	if err != nil {
		return preparedRecovery{}, err
	}
	return preparedRecovery{
		manifest:           manifest,
		rowsByLogicalID:    rowsByLogicalID,
		inputBindingSHA256: recoveryInputBindingSHA256(request, manifestHash, fileAggregate),
	}, nil
}

func (service *RecoveryService) withRecoveryTransaction(
	ctx context.Context,
	request RecoveryDryRunRequest,
	fn func(context.Context, recoveryTransaction) error,
) error {
	if fn == nil {
		return ErrRecoveryConfiguration
	}
	return service.store.WithRecoveryTenant(ctx, UploadRequestContext{
		Scope:     request.Scope,
		ActorID:   request.ActorID,
		RequestID: request.RequestID,
	}, func(ctx context.Context, tx recoveryTransaction) error {
		if tx == nil {
			return ErrRecoveryValidation
		}
		lease := UploadRestoreLeaseRequest{
			UploadMaintenanceRequest: UploadMaintenanceRequest{
				Scope:     request.Scope,
				EpochID:   request.MaintenanceEpoch,
				LeaseID:   request.TargetLeaseID,
				ActorID:   request.ActorID,
				RequestID: request.RequestID,
			},
			ManifestSHA256: request.ManifestSHA256,
		}
		if err := tx.RequireTargetRestore(ctx, lease, request.TargetFencingToken); err != nil {
			return err
		}
		return fn(ctx, tx)
	})
}

func (service *RecoveryService) withRecoveryReplayTransaction(
	ctx context.Context,
	request RecoveryDryRunRequest,
	fn func(context.Context, recoveryTransaction) error,
) error {
	if fn == nil {
		return ErrRecoveryConfiguration
	}
	return service.store.WithRecoveryTenant(ctx, UploadRequestContext{
		Scope:     request.Scope,
		ActorID:   request.ActorID,
		RequestID: request.RequestID,
	}, func(ctx context.Context, tx recoveryTransaction) error {
		if tx == nil {
			return ErrRecoveryValidation
		}
		return fn(ctx, tx)
	})
}

func validateRecoveryDryRunRequest(
	request RecoveryDryRunRequest,
) (RecoveryManifest, string, error) {
	if !request.Scope.CanonicalUUIDs() ||
		len(request.Manifest) == 0 || len(request.Manifest) > recoveryManifestMaximumBytes ||
		!validLowercaseSHA256(request.ManifestSHA256) ||
		!canonicalRecoveryUUID(request.MaintenanceEpoch) ||
		!canonicalRecoveryUUID(request.TargetLeaseID) ||
		request.TargetFencingToken < 1 ||
		!boundedRecoveryIdentifier(request.ActorID, 255) ||
		!canonicalRecoveryUUID(request.RequestID) {
		return RecoveryManifest{}, "", ErrRecoveryValidation
	}
	digest := sha256.Sum256(request.Manifest)
	manifestHash := hex.EncodeToString(digest[:])
	if subtle.ConstantTimeCompare([]byte(manifestHash), []byte(request.ManifestSHA256)) != 1 {
		return RecoveryManifest{}, "", ErrRecoveryValidation
	}
	manifest, err := ParseRecoveryManifest(bytes.NewReader(request.Manifest))
	if err != nil || manifest.MaintenanceEpoch != request.MaintenanceEpoch {
		return RecoveryManifest{}, "", ErrRecoveryValidation
	}
	return manifest, manifestHash, nil
}

func indexRecoveryRows(
	scope Scope,
	rows []recoveryRestoreRow,
) (map[string]recoveryRestoreRow, []recoveryObjectIdentity, error) {
	indexed := make(map[string]recoveryRestoreRow, len(rows))
	identities := make([]recoveryObjectIdentity, 0, len(rows))
	for _, row := range rows {
		if !row.Identity.Scope.Matches(scope) {
			return nil, nil, ErrRecoveryValidation
		}
		logicalID, err := recoveryLogicalID(row.Identity)
		if err != nil {
			return nil, nil, ErrRecoveryValidation
		}
		if _, duplicate := indexed[logicalID]; duplicate {
			return nil, nil, ErrRecoveryValidation
		}
		indexed[logicalID] = row
		identities = append(identities, row.Identity)
	}
	return indexed, identities, nil
}

func validateRecoveryRowsAgainstManifest(
	rows map[string]recoveryRestoreRow,
	manifest RecoveryManifest,
) error {
	for _, object := range manifest.Objects {
		row, ok := rows[object.LogicalID]
		if !ok ||
			len(row.OldStorageReferenceEnvelope) < 64 ||
			len(row.OldStorageReferenceEnvelope) > 4096 {
			return ErrRecoveryValidation
		}
		if object.Present && row.SHA256 != object.SHA256 {
			return ErrRecoveryValidation
		}
		if object.Present && row.Identity.Variant == "" && row.SizeBytes != object.SizeBytes {
			return ErrRecoveryValidation
		}
		switch {
		case row.Identity.Variant != "":
			if row.Phase != "" ||
				!validLowercaseSHA256(row.OpaqueReference) ||
				!boundedExact(row.PublicReference, 4096) ||
				!strings.HasSuffix(row.PublicReference, "/"+row.OpaqueReference) ||
				!containsExact(AllowedContentTypes(KindProductImage), object.ContentType) {
				return ErrRecoveryValidation
			}
		case row.Phase == storageReferencePending:
			if !containsExact(AllowedContentTypes(row.Identity.Kind), row.DeclaredContentType) ||
				(object.Present && object.ContentType != row.DeclaredContentType) {
				return ErrRecoveryValidation
			}
		case row.Phase == storageReferenceFinalized:
			if object.Present && object.ContentType != row.DeclaredContentType {
				return ErrRecoveryValidation
			}
		default:
			return ErrRecoveryValidation
		}
	}
	return nil
}

func (service *RecoveryService) validateRecoveryFiles(
	ctx context.Context,
	manifest RecoveryManifest,
) (string, error) {
	digest := sha256.New()
	_, _ = digest.Write([]byte(recoveryFileAggregateDomain))
	for _, artifact := range recoveryManifestArtifacts(manifest) {
		size, err := service.validateRecoveryArtifact(ctx, artifact)
		if err != nil {
			return "", err
		}
		for _, field := range []string{
			artifact.name,
			artifact.expectedHash,
			strconv.FormatInt(size, 10),
		} {
			if err := writeRecoveryBindingField(digest, field); err != nil {
				return "", ErrRecoveryValidation
			}
		}
	}
	for _, object := range manifest.Objects {
		if err := writeRecoveryBindingField(digest, object.LogicalID); err != nil {
			return "", ErrRecoveryValidation
		}
		if object.Present {
			if _, err := service.readRecoveryObject(ctx, object); err != nil {
				return "", err
			}
			_, _ = digest.Write([]byte{1})
		} else {
			_, _ = digest.Write([]byte{0})
		}
		for _, field := range []string{
			object.Kind,
			object.Variant,
			object.ContentType,
			object.SHA256,
			strconv.FormatInt(object.SizeBytes, 10),
		} {
			if err := writeRecoveryBindingField(digest, field); err != nil {
				return "", ErrRecoveryValidation
			}
		}
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func (service *RecoveryService) validateRecoveryArtifact(
	ctx context.Context,
	artifact recoveryArtifactSpec,
) (int64, error) {
	reader, err := service.input.OpenRecoveryArtifact(ctx, artifact.name)
	if err != nil || reader == nil {
		return 0, ErrRecoveryValidation
	}
	digest := sha256.New()
	size, copyErr := io.Copy(digest, io.LimitReader(reader, artifact.maximumBytes+1))
	closeErr := reader.Close()
	if copyErr != nil || closeErr != nil || size < 2 || size > artifact.maximumBytes ||
		!recoveryDigestMatches(digest, artifact.expectedHash) {
		return 0, ErrRecoveryValidation
	}
	return size, nil
}

func (service *RecoveryService) readRecoveryObject(
	ctx context.Context,
	object RecoveryObject,
) ([]byte, error) {
	if !object.Present ||
		object.SizeBytes < 1 ||
		object.SizeBytes > MaxBytesForKind(UploadKind(object.Kind)) {
		return nil, ErrRecoveryValidation
	}
	reader, err := service.input.OpenRecoveryObject(ctx, object.BackupPath)
	if err != nil || reader == nil {
		return nil, ErrRecoveryValidation
	}
	defer reader.Close()
	body, err := io.ReadAll(io.LimitReader(reader, object.SizeBytes+1))
	if err != nil || int64(len(body)) != object.SizeBytes {
		return nil, ErrRecoveryValidation
	}
	digest := sha256.Sum256(body)
	if subtle.ConstantTimeCompare([]byte(hex.EncodeToString(digest[:])), []byte(object.SHA256)) != 1 {
		return nil, ErrRecoveryValidation
	}
	return body, nil
}

func (service *RecoveryService) restoreObject(
	ctx context.Context,
	row recoveryRestoreRow,
	object RecoveryObject,
	body []byte,
) ([]byte, error) {
	input := RecoveryObjectInput{
		Body:        bytes.NewReader(body),
		Present:     true,
		SizeBytes:   object.SizeBytes,
		SHA256:      object.SHA256,
		ContentType: object.ContentType,
	}
	var envelope []byte
	var err error
	switch {
	case row.Identity.Variant != "":
		envelope, err = service.storage.RestoreProcessedVariant(ctx, variantStorageReferenceContext{
			Scope:       row.Identity.Scope,
			UploadID:    row.Identity.UploadID,
			VariantName: row.Identity.Variant,
			SHA256:      row.SHA256,
			PublicRef:   row.PublicReference,
			OpaqueRef:   row.OpaqueReference,
		}, input)
	case row.Phase == storageReferencePending:
		envelope, err = service.storage.RestorePending(ctx, storageReferenceContext{
			Scope:    row.Identity.Scope,
			UploadID: row.Identity.UploadID,
			Kind:     row.Identity.Kind,
			Phase:    storageReferencePending,
		}, PendingRestoreInput{
			Object:              input,
			DeclaredContentType: row.DeclaredContentType,
		})
	case row.Phase == storageReferenceFinalized:
		envelope, err = service.storage.RestoreFinalized(ctx, storageReferenceContext{
			Scope:    row.Identity.Scope,
			UploadID: row.Identity.UploadID,
			Kind:     row.Identity.Kind,
			Phase:    storageReferenceFinalized,
		}, input)
	default:
		return nil, ErrRecoveryValidation
	}
	if err != nil || len(envelope) < 64 || len(envelope) > 4096 {
		return nil, ErrRecoveryProvider
	}
	return append([]byte(nil), envelope...), nil
}

func recoveryInputBindingSHA256(
	request RecoveryDryRunRequest,
	manifestHash string,
	fileAggregate string,
) string {
	digest := sha256.New()
	_, _ = digest.Write([]byte(recoveryInputBindingDomain))
	for _, field := range []string{
		request.Scope.TenantID,
		request.Scope.StoreID,
		request.Scope.OutletID,
		manifestHash,
		fileAggregate,
		request.MaintenanceEpoch,
		request.TargetLeaseID,
		strconv.FormatInt(request.TargetFencingToken, 10),
	} {
		_ = writeRecoveryBindingField(digest, field)
	}
	return hex.EncodeToString(digest.Sum(nil))
}

func writeRecoveryBindingField(writer io.Writer, value string) error {
	if uint64(len(value)) > uint64(^uint32(0)) {
		return ErrRecoveryValidation
	}
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(value)))
	if _, err := writer.Write(length[:]); err != nil {
		return err
	}
	_, err := io.WriteString(writer, value)
	return err
}

func recoveryDryRunReport(inputBinding string) RecoveryReport {
	return RecoveryReport{
		Schema:                 recoveryReportSchema,
		Mode:                   recoveryModeDryRun,
		InputBindingSHA256:     inputBinding,
		DatabaseRestored:       true,
		KeyringAuthenticated:   true,
		ManifestVerified:       true,
		InventoryVerified:      true,
		TargetLeaseVerified:    true,
		TargetPrepared:         true,
		ProviderInputsVerified: true,
		Complete:               true,
	}
}

func recoveryApplyReport(inputBinding string) RecoveryReport {
	report := recoveryDryRunReport(inputBinding)
	report.Mode = recoveryModeApply
	report.ObjectsResealed = true
	report.ApprovalConsumed = true
	return report
}

func RecoveryReportSHA256(report RecoveryReport) (string, error) {
	if report.Schema != recoveryReportSchema ||
		(report.Mode != recoveryModeDryRun && report.Mode != recoveryModeApply) ||
		!validLowercaseSHA256(report.InputBindingSHA256) ||
		!report.DatabaseRestored ||
		!report.KeyringAuthenticated ||
		!report.ManifestVerified ||
		!report.InventoryVerified ||
		!report.TargetLeaseVerified ||
		!report.TargetPrepared ||
		!report.ProviderInputsVerified ||
		!report.Complete ||
		(report.Mode == recoveryModeDryRun && (report.ObjectsResealed || report.ApprovalConsumed)) ||
		(report.Mode == recoveryModeApply && (!report.ObjectsResealed || !report.ApprovalConsumed)) {
		return "", ErrRecoveryValidation
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		return "", ErrRecoveryValidation
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func validateRecoveryCompletedSet(
	completed map[string]struct{},
	rows map[string]recoveryRestoreRow,
) error {
	for logicalID := range completed {
		if !validLowercaseSHA256(logicalID) {
			return ErrRecoveryIdempotency
		}
		if _, ok := rows[logicalID]; !ok {
			return ErrRecoveryIdempotency
		}
	}
	return nil
}

func recoveryApplyBeginError(err error) error {
	switch {
	case errors.Is(err, ErrRecoveryApproval):
		return ErrRecoveryApproval
	case errors.Is(err, ErrRecoveryInProgress):
		return ErrRecoveryInProgress
	default:
		return ErrRecoveryIdempotency
	}
}

func boundedRecoveryIdentifier(value string, maximum int) bool {
	return boundedExact(value, maximum) &&
		value == strings.TrimSpace(value) &&
		!strings.ContainsAny(value, "\x00\r\n")
}
