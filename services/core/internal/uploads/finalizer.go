package uploads

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

var (
	ErrUploadValidationFailed = errors.New("upload content validation failed")
	ErrUploadStateConflict    = errors.New("upload state changed concurrently")
)

type FinalizeUploadCommand struct {
	Request  UploadRequestContext
	UploadID string
}

type FinalizeUploadResult struct {
	Metadata SafeMetadata `json:"upload"`
}

type UploadFinalizationStore interface {
	WithFinalizeTenant(context.Context, UploadRequestContext, func(context.Context, uploadFinalizationTransaction) error) error
}

type uploadFinalizationTransaction interface {
	GuardSnapshot(context.Context, Scope) GuardSnapshot
	GetForFinalize(context.Context, Scope, string) (uploadRecord, error)
	MarkUploaded(context.Context, uploadRecord, time.Time) (uploadRecord, error)
	MarkFinalizePending(context.Context, uploadRecord, DetectedUploadContent, []byte, string, time.Time) (uploadRecord, error)
	QueueForScan(context.Context, uploadRecord, time.Time) (uploadRecord, error)
	FailValidation(context.Context, uploadRecord, DetectedUploadContent, []byte, string, time.Time) (uploadRecord, error)
	WriteAudit(context.Context, audit.Entry) error
	CompleteStoredResponse(context.Context, idempotency.StoredResponseCompletion) error
}

type UploadFinalizerConfig struct {
	Store           UploadFinalizationStore
	Storage         UploadStorage
	ExecutorActorID string
	Now             func() time.Time
	GuardTelemetry  UploadGuardTelemetry
}

type UploadFinalizer struct {
	store           UploadFinalizationStore
	storage         UploadStorage
	executorActorID string
	now             func() time.Time
	guardTelemetry  UploadGuardTelemetry
}

func NewUploadFinalizer(config UploadFinalizerConfig) *UploadFinalizer {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &UploadFinalizer{
		store:           config.Store,
		storage:         config.Storage,
		executorActorID: strings.TrimSpace(config.ExecutorActorID),
		now:             config.Now,
		guardTelemetry:  config.GuardTelemetry,
	}
}

func (finalizer *UploadFinalizer) Finalize(ctx context.Context, command FinalizeUploadCommand) (FinalizeUploadResult, error) {
	if err := finalizer.validate(command); err != nil {
		return FinalizeUploadResult{}, err
	}

	record, err := finalizer.load(ctx, command)
	if err != nil {
		return FinalizeUploadResult{}, err
	}
	if record.State == StateFinalizePending {
		if record.FailureCode != "" {
			detected, err := detectedContentFromRecord(record)
			if err != nil {
				return FinalizeUploadResult{}, err
			}
			return finalizer.failValidation(ctx, command, record, detected, record.StorageReferenceEnvelope, record.FailureCode)
		}
		return finalizer.queue(ctx, command, record)
	}
	if record.State != StateRequested && record.State != StateUploaded {
		return FinalizeUploadResult{}, ErrUploadStateConflict
	}

	pendingContext := pendingStorageReferenceContext(record.Scope, record.UploadID, record.Kind)
	inspection, err := finalizer.storage.InspectPending(ctx, pendingContext, record.StorageReferenceEnvelope)
	if err != nil {
		return FinalizeUploadResult{}, fmt.Errorf("%w: inspect upload", ErrUploadTransferUnavailable)
	}
	finalizedContext := pendingContext
	finalizedContext.Phase = storageReferenceFinalized
	sealedFinalized, err := finalizer.storage.SealFinalizedReference(
		pendingContext,
		finalizedContext,
		record.StorageReferenceEnvelope,
		inspection.VersionID,
	)
	if err != nil {
		return FinalizeUploadResult{}, fmt.Errorf("%w: seal finalized upload", ErrUploadTransferUnavailable)
	}

	reader, err := finalizer.storage.OpenFinalized(ctx, finalizedContext, sealedFinalized, MaxBytesForKind(record.Kind))
	if err != nil {
		return FinalizeUploadResult{}, fmt.Errorf("%w: open finalized upload", ErrUploadTransferUnavailable)
	}
	detected, detection := DetectUploadContent(reader, record.Kind)
	closeErr := reader.Close()
	if closeErr != nil {
		return FinalizeUploadResult{}, fmt.Errorf("%w: close finalized upload", ErrUploadTransferUnavailable)
	}
	validationReasonCode := ""
	if !detection.OK() {
		var factsErr error
		detected, factsErr = failedValidationFacts(inspection)
		if factsErr != nil {
			return FinalizeUploadResult{}, fmt.Errorf("%w: invalid provider checksum", ErrUploadTransferUnavailable)
		}
		validationReasonCode = validationReason(detection)
	} else if !providerFactsMatch(record, inspection, detected) {
		validationReasonCode = "provider_truth_mismatch"
	}

	record, err = finalizer.markUploaded(ctx, command, record)
	if err != nil {
		return FinalizeUploadResult{}, err
	}
	record, err = finalizer.markFinalizePending(ctx, command, record, detected, sealedFinalized, validationReasonCode)
	if err != nil {
		return FinalizeUploadResult{}, err
	}
	if validationReasonCode != "" {
		return finalizer.failValidation(ctx, command, record, detected, sealedFinalized, validationReasonCode)
	}
	return finalizer.queue(ctx, command, record)
}

func (finalizer *UploadFinalizer) validate(command FinalizeUploadCommand) error {
	if finalizer == nil || finalizer.store == nil || finalizer.storage == nil || finalizer.now == nil {
		return ErrUploadConfiguration
	}
	for _, value := range []string{
		command.Request.ActorType,
		command.Request.ActorID,
		command.Request.RequestID,
		command.UploadID,
		finalizer.executorActorID,
	} {
		if value == "" || value != strings.TrimSpace(value) {
			return ErrUploadConfiguration
		}
	}
	if !command.Request.Scope.Complete() {
		return ErrUploadConfiguration
	}
	for _, value := range []string{command.Request.ActorID, command.Request.RequestID, command.UploadID, finalizer.executorActorID} {
		if _, err := uuid.Parse(value); err != nil {
			return ErrUploadConfiguration
		}
	}
	return nil
}

func (finalizer *UploadFinalizer) load(ctx context.Context, command FinalizeUploadCommand) (uploadRecord, error) {
	var record uploadRecord
	err := finalizer.store.WithFinalizeTenant(ctx, command.Request, func(ctx context.Context, tx uploadFinalizationTransaction) error {
		snapshot := tx.GuardSnapshot(ctx, command.Request.Scope)
		if finalizer.guardTelemetry != nil {
			finalizer.guardTelemetry.RecordUploadGuardSnapshot(snapshot)
		}
		guard := EvaluateGuard(PolicyFinalize, "", snapshot)
		if !guard.Allowed {
			return fmt.Errorf("%w: %s", ErrUploadGuardDisabled, guard.ReasonCode)
		}
		var err error
		record, err = tx.GetForFinalize(ctx, command.Request.Scope, command.UploadID)
		return err
	})
	if err != nil {
		if errors.Is(err, ErrUploadGuardDisabled) || errors.Is(err, ErrUploadNotFound) {
			return uploadRecord{}, err
		}
		return uploadRecord{}, fmt.Errorf("%w: load finalize state", ErrUploadDependency)
	}
	return record, nil
}

func (finalizer *UploadFinalizer) markUploaded(ctx context.Context, command FinalizeUploadCommand, expected uploadRecord) (uploadRecord, error) {
	if expected.State == StateUploaded {
		return expected, nil
	}
	var updated uploadRecord
	err := finalizer.store.WithFinalizeTenant(ctx, command.Request, func(ctx context.Context, tx uploadFinalizationTransaction) error {
		current, err := tx.GetForFinalize(ctx, expected.Scope, expected.UploadID)
		if err != nil {
			return err
		}
		if current.State == StateUploaded {
			updated = current
			return nil
		}
		if current.State != StateRequested || current.WorkVersion != expected.WorkVersion {
			return ErrUploadStateConflict
		}
		updated, err = tx.MarkUploaded(ctx, current, finalizer.now().UTC())
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, finalizeAudit(command, updated, command.Request.ActorType, command.Request.ActorID, "upload.finalize.requested", "upload.finalize.request", finalizer.now().UTC()))
	})
	if err != nil {
		return uploadRecord{}, mapFinalizeStoreError(err)
	}
	return updated, nil
}

func (finalizer *UploadFinalizer) markFinalizePending(ctx context.Context, command FinalizeUploadCommand, expected uploadRecord, detected DetectedUploadContent, sealed []byte, validationFailureCode string) (uploadRecord, error) {
	if expected.State == StateFinalizePending {
		return expected, nil
	}
	var updated uploadRecord
	err := finalizer.store.WithFinalizeTenant(ctx, command.Request, func(ctx context.Context, tx uploadFinalizationTransaction) error {
		current, err := tx.GetForFinalize(ctx, expected.Scope, expected.UploadID)
		if err != nil {
			return err
		}
		if current.State == StateFinalizePending {
			updated = current
			return nil
		}
		if current.State != StateUploaded || current.WorkVersion != expected.WorkVersion {
			return ErrUploadStateConflict
		}
		updated, err = tx.MarkFinalizePending(ctx, current, detected, sealed, validationFailureCode, finalizer.now().UTC())
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, finalizeAudit(command, updated, "service", finalizer.executorActorID, "upload.finalize.executed", "upload.finalize", finalizer.now().UTC()))
	})
	if err != nil {
		return uploadRecord{}, mapFinalizeStoreError(err)
	}
	return updated, nil
}

func detectedContentFromRecord(record uploadRecord) (DetectedUploadContent, error) {
	if record.DetectedContentType == "" || record.FinalSizeBytes < 0 || !validLowercaseSHA256(record.ContentSHA256) {
		return DetectedUploadContent{}, ErrUploadDependency
	}
	return DetectedUploadContent{
		ContentType: record.DetectedContentType,
		SizeBytes:   record.FinalSizeBytes,
		SHA256:      record.ContentSHA256,
	}, nil
}

func (finalizer *UploadFinalizer) queue(ctx context.Context, command FinalizeUploadCommand, expected uploadRecord) (FinalizeUploadResult, error) {
	var queued uploadRecord
	err := finalizer.store.WithFinalizeTenant(ctx, command.Request, func(ctx context.Context, tx uploadFinalizationTransaction) error {
		current, err := tx.GetForFinalize(ctx, expected.Scope, expected.UploadID)
		if err != nil {
			return err
		}
		if current.State != StateFinalizePending || current.WorkVersion != expected.WorkVersion {
			return ErrUploadStateConflict
		}
		queued, err = tx.QueueForScan(ctx, current, finalizer.now().UTC())
		if err != nil {
			return err
		}
		metadata, result := safeMetadataFromRecord(queued)
		if !result.OK() {
			return ErrUploadConfiguration
		}
		return completeSafeMetadataResponse(ctx, tx, command.Request.RequestID, metadata)
	})
	if err != nil {
		return FinalizeUploadResult{}, mapFinalizeStoreError(err)
	}
	metadata, result := safeMetadataFromRecord(queued)
	if !result.OK() {
		return FinalizeUploadResult{}, ErrUploadDependency
	}
	return FinalizeUploadResult{Metadata: metadata}, nil
}

func (finalizer *UploadFinalizer) failValidation(ctx context.Context, command FinalizeUploadCommand, expected uploadRecord, detected DetectedUploadContent, sealed []byte, reason string) (FinalizeUploadResult, error) {
	var failed uploadRecord
	err := finalizer.store.WithFinalizeTenant(ctx, command.Request, func(ctx context.Context, tx uploadFinalizationTransaction) error {
		current, err := tx.GetForFinalize(ctx, expected.Scope, expected.UploadID)
		if err != nil {
			return err
		}
		failed, err = tx.FailValidation(ctx, current, detected, sealed, reason, finalizer.now().UTC())
		if err != nil {
			return err
		}
		if err := tx.WriteAudit(ctx, finalizeRejectedAudit(command, failed, finalizer.executorActorID, reason, finalizer.now().UTC())); err != nil {
			return err
		}
		return completeUploadProblemResponse(ctx, tx, command.Request.RequestID, string(ProblemContentTypeNotAllowed))
	})
	if err != nil {
		return FinalizeUploadResult{}, mapFinalizeStoreError(err)
	}
	metadata, result := safeMetadataFromRecord(failed)
	if !result.OK() {
		return FinalizeUploadResult{}, ErrUploadDependency
	}
	return FinalizeUploadResult{Metadata: metadata}, fmt.Errorf("%w: %s", ErrUploadValidationFailed, reason)
}

func providerFactsMatch(record uploadRecord, inspection uploadObjectInspection, detected DetectedUploadContent) bool {
	providerDigest, err := base64.StdEncoding.DecodeString(inspection.DeclaredChecksum)
	detectedDigest, detectedErr := hex.DecodeString(detected.SHA256)
	return err == nil && detectedErr == nil && len(providerDigest) == 32 && len(detectedDigest) == 32 &&
		inspection.ContentLength == detected.SizeBytes &&
		inspection.DeclaredContentType == record.DeclaredContentType &&
		detected.ContentType == record.DeclaredContentType &&
		subtle.ConstantTimeCompare(providerDigest, detectedDigest) == 1
}

func failedValidationFacts(inspection uploadObjectInspection) (DetectedUploadContent, error) {
	digest, err := base64.StdEncoding.DecodeString(inspection.DeclaredChecksum)
	if err != nil || len(digest) != 32 || inspection.ContentLength < 0 {
		return DetectedUploadContent{}, ErrUploadValidationFailed
	}
	return DetectedUploadContent{
		ContentType: "application/octet-stream",
		SizeBytes:   inspection.ContentLength,
		SHA256:      hex.EncodeToString(digest),
	}, nil
}

func validationReason(result ValidationResult) string {
	if len(result.Issues) == 0 || strings.TrimSpace(result.Issues[0].ReasonCode) == "" {
		return "content_validation_failed"
	}
	return result.Issues[0].ReasonCode
}

func safeMetadataFromRecord(record uploadRecord) (SafeMetadata, ValidationResult) {
	return ShapeSafeMetadata(MetadataSource{
		Scope:               record.Scope,
		UploadID:            record.UploadID,
		Kind:                record.Kind,
		State:               record.State,
		OriginalFilename:    record.OriginalFilename,
		DeclaredContentType: record.DeclaredContentType,
		DetectedContentType: record.DetectedContentType,
		FinalSizeBytes:      record.FinalSizeBytes,
		ContentSHA256:       record.ContentSHA256,
		ScanState:           record.ScanState,
		ProcessingState:     record.ProcessingState,
		UploadedByActorID:   record.UploadedByActorID,
		CreatedAt:           record.CreatedAt,
		UpdatedAt:           record.UpdatedAt,
		ReadyAt:             record.ReadyAt,
	})
}

func finalizeAudit(command FinalizeUploadCommand, record uploadRecord, actorType string, actorID string, action string, capability string, now time.Time) audit.Entry {
	return audit.Entry{
		TenantID:          record.Scope.TenantID,
		RequestID:         command.Request.RequestID,
		TraceID:           command.Request.TraceID,
		ActorType:         actorType,
		ActorID:           actorID,
		Capability:        capability,
		Action:            action,
		TargetType:        uploadResourceType,
		TargetID:          record.UploadID,
		Decision:          "allow",
		Reason:            string(record.State),
		SafeNew:           map[string]any{"kind": string(record.Kind), "state": string(record.State)},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         now,
		OperationID:       "finalizeUpload",
		HighRiskAbortable: true,
	}
}

func finalizeRejectedAudit(command FinalizeUploadCommand, record uploadRecord, actorID string, reason string, now time.Time) audit.Entry {
	entry := finalizeAudit(command, record, "service", actorID, "upload.finalize.rejected", "upload.finalize", now)
	entry.Decision = "deny"
	entry.Reason = reason
	return entry
}

func mapFinalizeStoreError(err error) error {
	if errors.Is(err, ErrUploadNotFound) || errors.Is(err, ErrUploadStateConflict) {
		return err
	}
	return fmt.Errorf("%w: finalize state", ErrUploadDependency)
}
