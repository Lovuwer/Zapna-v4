package uploads

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

var ErrUploadCancellationDenied = errors.New("upload cancellation denied")

type UploadAccessStore interface {
	WithAccessTenant(context.Context, UploadRequestContext, func(context.Context, uploadAccessTransaction) error) error
}

type uploadAccessTransaction interface {
	GetAuthorizationProjection(context.Context, Scope, string) (UploadAuthorizationProjection, error)
	GetSafeMetadata(context.Context, Scope, string) (uploadRecord, error)
	GetForCancel(context.Context, Scope, string) (uploadRecord, error)
	Cancel(context.Context, uploadRecord, string, time.Time) (uploadRecord, error)
	WriteAudit(context.Context, audit.Entry) error
	CompleteStoredResponse(context.Context, idempotency.StoredResponseCompletion) error
}

type UploadAccessService struct {
	store UploadAccessStore
	now   func() time.Time
}

type UploadAuthorizationProjection struct {
	UploadedByActorID string
	State             LifecycleState
}

func NewUploadAccessService(store UploadAccessStore, now func() time.Time) *UploadAccessService {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &UploadAccessService{store: store, now: now}
}

func (service *UploadAccessService) Metadata(ctx context.Context, request UploadRequestContext, uploadID string) (SafeMetadata, error) {
	record, err := service.readMetadata(ctx, request, uploadID)
	if err != nil {
		return SafeMetadata{}, err
	}
	metadata, result := safeMetadataFromRecord(record)
	if !result.OK() {
		return SafeMetadata{}, ErrUploadDependency
	}
	return metadata, nil
}

func (service *UploadAccessService) AuthorizationProjection(ctx context.Context, request UploadRequestContext, uploadID string) (UploadAuthorizationProjection, error) {
	if err := service.validate(request, uploadID); err != nil {
		return UploadAuthorizationProjection{}, err
	}
	var projection UploadAuthorizationProjection
	err := service.store.WithAccessTenant(ctx, request, func(ctx context.Context, tx uploadAccessTransaction) error {
		var err error
		projection, err = tx.GetAuthorizationProjection(ctx, request.Scope, uploadID)
		return err
	})
	if err != nil {
		if errors.Is(err, ErrUploadNotFound) {
			return UploadAuthorizationProjection{}, ErrUploadNotFound
		}
		return UploadAuthorizationProjection{}, fmt.Errorf("%w: read authorization projection", ErrUploadDependency)
	}
	return projection, nil
}

func (service *UploadAccessService) readMetadata(ctx context.Context, request UploadRequestContext, uploadID string) (uploadRecord, error) {
	if err := service.validate(request, uploadID); err != nil {
		return uploadRecord{}, err
	}
	var record uploadRecord
	err := service.store.WithAccessTenant(ctx, request, func(ctx context.Context, tx uploadAccessTransaction) error {
		var err error
		record, err = tx.GetSafeMetadata(ctx, request.Scope, uploadID)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, metadataReadAudit(request, record, service.now().UTC()))
	})
	if err != nil {
		if errors.Is(err, ErrUploadNotFound) {
			return uploadRecord{}, ErrUploadNotFound
		}
		return uploadRecord{}, fmt.Errorf("%w: read metadata", ErrUploadDependency)
	}
	return record, nil
}

func metadataReadAudit(request UploadRequestContext, record uploadRecord, now time.Time) audit.Entry {
	return audit.Entry{
		TenantID:          record.Scope.TenantID,
		RequestID:         request.RequestID,
		TraceID:           request.TraceID,
		ActorType:         request.ActorType,
		ActorID:           request.ActorID,
		Capability:        "upload.metadata_read",
		Action:            "upload.metadata.read",
		TargetType:        uploadResourceType,
		TargetID:          record.UploadID,
		Decision:          "allow",
		Reason:            string(record.State),
		SafeNew:           map[string]any{"kind": string(record.Kind), "state": string(record.State)},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         now,
		OperationID:       "getUploadMetadata",
		HighRiskAbortable: true,
	}
}

func (service *UploadAccessService) Cancel(ctx context.Context, request UploadRequestContext, uploadID string) (SafeMetadata, error) {
	if err := service.validate(request, uploadID); err != nil {
		return SafeMetadata{}, err
	}
	var cancelled uploadRecord
	err := service.store.WithAccessTenant(ctx, request, func(ctx context.Context, tx uploadAccessTransaction) error {
		record, err := tx.GetForCancel(ctx, request.Scope, uploadID)
		if err != nil {
			return err
		}
		if record.UploadedByActorID != request.ActorID || !cancellableState(record.State) {
			return ErrUploadCancellationDenied
		}
		cancelled, err = tx.Cancel(ctx, record, request.ActorID, service.now().UTC())
		if err != nil {
			return err
		}
		if err := tx.WriteAudit(ctx, cancelAudit(request, cancelled, service.now().UTC())); err != nil {
			return err
		}
		metadata, result := safeMetadataFromRecord(cancelled)
		if !result.OK() {
			return ErrUploadConfiguration
		}
		return completeSafeMetadataResponse(ctx, tx, request.RequestID, metadata)
	})
	if err != nil {
		if errors.Is(err, ErrUploadNotFound) || errors.Is(err, ErrUploadCancellationDenied) || errors.Is(err, ErrUploadStateConflict) {
			return SafeMetadata{}, err
		}
		return SafeMetadata{}, fmt.Errorf("%w: cancel upload", ErrUploadDependency)
	}
	metadata, result := safeMetadataFromRecord(cancelled)
	if !result.OK() {
		return SafeMetadata{}, ErrUploadDependency
	}
	return metadata, nil
}

func (service *UploadAccessService) validate(request UploadRequestContext, uploadID string) error {
	if service == nil || service.store == nil || service.now == nil || !request.Scope.Complete() {
		return ErrUploadConfiguration
	}
	for _, value := range []string{request.ActorType, request.ActorID, request.RequestID, uploadID} {
		if value == "" || value != strings.TrimSpace(value) {
			return ErrUploadConfiguration
		}
	}
	for _, value := range []string{request.ActorID, request.RequestID, uploadID} {
		if _, err := uuid.Parse(value); err != nil {
			return ErrUploadConfiguration
		}
	}
	return nil
}

func cancelAudit(request UploadRequestContext, record uploadRecord, now time.Time) audit.Entry {
	return audit.Entry{
		TenantID:          record.Scope.TenantID,
		RequestID:         request.RequestID,
		TraceID:           request.TraceID,
		ActorType:         request.ActorType,
		ActorID:           request.ActorID,
		Capability:        "upload.cancel",
		Action:            "upload.cancel.accepted",
		TargetType:        uploadResourceType,
		TargetID:          record.UploadID,
		Decision:          "allow",
		Reason:            string(record.State),
		SafeNew:           map[string]any{"kind": string(record.Kind), "state": string(record.State)},
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         now,
		OperationID:       "cancelUpload",
		HighRiskAbortable: true,
	}
}
