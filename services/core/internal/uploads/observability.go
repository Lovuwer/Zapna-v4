package uploads

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
)

type UploadOperation string
type UploadResult string

const (
	UploadOperationCreate     UploadOperation = "create"
	UploadOperationFinalize   UploadOperation = "finalize"
	UploadOperationReadiness  UploadOperation = "readiness"
	UploadOperationCancel     UploadOperation = "cancel"
	UploadOperationQuarantine UploadOperation = "quarantine"

	UploadResultAccepted UploadResult = "accepted"
	UploadResultRejected UploadResult = "rejected"
	UploadResultReady    UploadResult = "ready"
	UploadResultNotReady UploadResult = "not_ready"
	UploadResultSuccess  UploadResult = "success"
	UploadResultFailure  UploadResult = "failure"
)

// UploadHTTPEvent is bounded by construction. It deliberately contains no
// upload, tenant, actor, filename, checksum, storage, provider, or URL field.
type UploadHTTPEvent struct {
	Operation   UploadOperation
	Kind        UploadKind
	Result      UploadResult
	ProblemCode string
	RequestID   string
}

type UploadHTTPEventRecorder interface {
	RecordUploadHTTPEvent(context.Context, UploadHTTPEvent)
}

type UploadGuardTelemetry interface {
	RecordUploadGuardSnapshot(GuardSnapshot)
}

// UploadObservability is the single upload-domain facade over the shared
// metrics and tracing runtime. Handlers and workers use typed domain events;
// cardinality and privacy enforcement stay centralized in observability.
type UploadObservability struct {
	environment string
}

type observedUploadStorage struct {
	storage   UploadStorage
	telemetry *UploadObservability
}

func NewObservedUploadStorage(storage UploadStorage, telemetry *UploadObservability) (UploadStorage, error) {
	if storage == nil || telemetry == nil {
		return nil, ErrUploadConfiguration
	}
	return &observedUploadStorage{storage: storage, telemetry: telemetry}, nil
}

func (storage *observedUploadStorage) CreatePendingReference(ctx context.Context, referenceContext storageReferenceContext) ([]byte, error) {
	value, err := storage.storage.CreatePendingReference(ctx, referenceContext)
	storage.record(referenceContext.Kind, err)
	return value, err
}

func (storage *observedUploadStorage) SignTransferTarget(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte, constraints uploadTransferConstraints) (signedTransferTarget, error) {
	value, err := storage.storage.SignTransferTarget(ctx, referenceContext, sealedReference, constraints)
	storage.record(referenceContext.Kind, err)
	return value, err
}

func (storage *observedUploadStorage) InspectPending(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte) (uploadObjectInspection, error) {
	value, err := storage.storage.InspectPending(ctx, referenceContext, sealedReference)
	storage.record(referenceContext.Kind, err)
	return value, err
}

func (storage *observedUploadStorage) SealFinalizedReference(pendingContext storageReferenceContext, finalizedContext storageReferenceContext, sealedPending []byte, versionID string) ([]byte, error) {
	value, err := storage.storage.SealFinalizedReference(pendingContext, finalizedContext, sealedPending, versionID)
	storage.record(finalizedContext.Kind, err)
	return value, err
}

func (storage *observedUploadStorage) OpenFinalized(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte, maximumBytes int64) (io.ReadCloser, error) {
	value, err := storage.storage.OpenFinalized(ctx, referenceContext, sealedReference, maximumBytes)
	storage.record(referenceContext.Kind, err)
	return value, err
}

func (storage *observedUploadStorage) PutProcessedVariant(ctx context.Context, referenceContext storageReferenceContext, variant processedVariantWrite) (processedVariantWriteResult, error) {
	value, err := storage.storage.PutProcessedVariant(ctx, referenceContext, variant)
	storage.record(referenceContext.Kind, err)
	return value, err
}

func (storage *observedUploadStorage) OpenProcessedVariant(ctx context.Context, referenceContext variantStorageReferenceContext, sealedReference []byte, maximumBytes int64) (processedVariantObject, error) {
	value, err := storage.storage.OpenProcessedVariant(ctx, referenceContext, sealedReference, maximumBytes)
	storage.record(KindProductImage, err)
	return value, err
}

func (storage *observedUploadStorage) AbandonPending(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte, versionID string) error {
	err := storage.storage.AbandonPending(ctx, referenceContext, sealedReference, versionID)
	storage.record(referenceContext.Kind, err)
	return err
}

func (storage *observedUploadStorage) DeleteFinalized(ctx context.Context, referenceContext storageReferenceContext, sealedReference []byte) error {
	err := storage.storage.DeleteFinalized(ctx, referenceContext, sealedReference)
	storage.record(referenceContext.Kind, err)
	return err
}

func (storage *observedUploadStorage) record(kind UploadKind, err error) {
	result := "success"
	problemCode := "none"
	if err != nil {
		result = "failure"
		problemCode = "system.dependency_unready"
	}
	_ = observability.RecordUploadMetric("upload_storage_operations_total", map[string]string{
		"kind": string(kind), "result": result, "problem_code": problemCode, "env": storage.telemetry.environment,
	})
}

func NewUploadObservability(environment string) (*UploadObservability, error) {
	if !validUploadTelemetryEnvironment(environment) {
		return nil, fmt.Errorf("upload observability environment is invalid")
	}
	return &UploadObservability{environment: environment}, nil
}

func (recorder *UploadObservability) RecordUploadHTTPEvent(ctx context.Context, event UploadHTTPEvent) {
	if recorder == nil || !validUploadHTTPEvent(event) {
		return
	}
	labels := map[string]string{
		"kind": string(event.Kind), "result": string(event.Result),
		"problem_code": event.ProblemCode, "env": recorder.environment,
	}
	switch event.Operation {
	case UploadOperationCreate, UploadOperationFinalize, UploadOperationCancel:
		_ = observability.RecordUploadMetric("upload_requests_total", labels)
	case UploadOperationReadiness:
		_ = observability.RecordUploadMetric("upload_ready_checks_total", labels)
	}
	if event.Operation == UploadOperationFinalize && event.Result == UploadResultRejected {
		_ = observability.RecordUploadMetric("upload_finalize_rejections_total", map[string]string{
			"kind": string(event.Kind), "problem_code": event.ProblemCode, "env": recorder.environment,
		})
	}
	observability.RecordRuntimeTraceSpan(observability.TraceparentFromContext(ctx), "upload."+string(event.Operation), map[string]string{
		"request_id": event.RequestID, "kind": string(event.Kind), "result": string(event.Result),
		"problem_code": event.ProblemCode,
	})
}

func (recorder *UploadObservability) RecordUploadWorkerSignal(ctx context.Context, signal UploadWorkerSignal) {
	if recorder == nil || !validUploadWorkerSignal(signal) {
		return
	}
	result, problemCode := uploadWorkerMetricOutcome(signal.Outcome)
	if signal.Stage == UploadWorkerStageScan {
		_ = observability.RecordUploadMetric("upload_scan_transitions_total", map[string]string{
			"kind": string(signal.Kind), "state": string(StateScanning), "result": result, "env": recorder.environment,
		})
	} else if signal.Outcome == UploadWorkerOutcomeRetry || signal.Outcome == UploadWorkerOutcomeFailed || signal.Outcome == UploadWorkerOutcomeBlocked || signal.Outcome == UploadWorkerOutcomeLimit {
		_ = observability.RecordUploadMetric("upload_processing_failures_total", map[string]string{
			"kind": string(signal.Kind), "state": string(StateProcessing), "problem_code": problemCode, "env": recorder.environment,
		})
	}
	operation := "process"
	if signal.Stage == UploadWorkerStageScan {
		operation = "scan"
	}
	attributes := map[string]string{
		"request_id": requestIDFromTelemetryContext(ctx), "kind": string(signal.Kind),
		"state": string(signal.Stage), "result": result, "problem_code": problemCode,
	}
	observability.RecordRuntimeTraceSpan(observability.TraceparentFromContext(ctx), "upload."+operation, attributes)
	if signal.Outcome == UploadWorkerOutcomeInfected {
		observability.RecordRuntimeTraceSpan(observability.TraceparentFromContext(ctx), "upload.quarantine", attributes)
	}
}

func (recorder *UploadObservability) recordScannerAvailability(up bool) {
	if recorder == nil {
		return
	}
	value := 0.0
	if up {
		value = 1
	}
	_ = observability.RecordUploadGauge("upload_scanner_up", map[string]string{"env": recorder.environment}, value)
}

func (recorder *UploadObservability) RecordUploadGuardSnapshot(snapshot GuardSnapshot) {
	if recorder == nil {
		return
	}
	value := 0.0
	if snapshot.EmergencyPaused() {
		value = 1
	}
	_ = observability.RecordUploadGauge("upload_emergency_pause_active", map[string]string{"env": recorder.environment}, value)
}

func (recorder *UploadObservability) RecordScanQueueOldestAge(kind UploadKind, age time.Duration) {
	if recorder == nil || (kind != KindStockSheet && kind != KindProductImage) {
		return
	}
	if age < 0 {
		age = 0
	}
	_ = observability.RecordUploadGauge("upload_scan_queue_oldest_age_seconds", map[string]string{
		"kind": string(kind), "env": recorder.environment,
	}, age.Seconds())
}

func (recorder *UploadObservability) RecordLeaseReclaim(kind UploadKind, succeeded bool) {
	if recorder == nil || (kind != KindStockSheet && kind != KindProductImage) {
		return
	}
	result := "failure"
	if succeeded {
		result = "reclaimed"
	}
	_ = observability.RecordUploadMetric("upload_worker_lease_reclaims_total", map[string]string{
		"kind": string(kind), "result": result, "env": recorder.environment,
	})
}

func (recorder *UploadObservability) recordScannerSignature(observedAt time.Time, signatureAt time.Time, fresh bool) {
	if recorder == nil || observedAt.IsZero() || signatureAt.IsZero() {
		return
	}
	age := observedAt.Sub(signatureAt).Seconds()
	if age < 0 {
		age = 0
	}
	_ = observability.RecordUploadGauge("upload_scanner_signature_age_seconds", map[string]string{"env": recorder.environment}, age)
	freshValue := 0.0
	if fresh {
		freshValue = 1
	}
	_ = observability.RecordUploadGauge("upload_scanner_signatures_fresh", map[string]string{"env": recorder.environment}, freshValue)
}

func validUploadHTTPEvent(event UploadHTTPEvent) bool {
	if event.Kind != KindStockSheet && event.Kind != KindProductImage {
		return false
	}
	if event.RequestID == "" {
		return false
	}
	switch event.Operation {
	case UploadOperationCreate:
		return event.Result == UploadResultAccepted || event.Result == UploadResultRejected
	case UploadOperationFinalize:
		return event.Result == UploadResultSuccess || event.Result == UploadResultRejected
	case UploadOperationReadiness:
		return event.Result == UploadResultReady || event.Result == UploadResultNotReady
	case UploadOperationCancel:
		return event.Result == UploadResultSuccess || event.Result == UploadResultRejected
	default:
		return false
	}
}

func validUploadTelemetryEnvironment(environment string) bool {
	switch environment {
	case "test", "local", "ci", "development", "staging", "production":
		return true
	default:
		return false
	}
}

func uploadWorkerMetricOutcome(outcome UploadWorkerOutcome) (string, string) {
	switch outcome {
	case UploadWorkerOutcomeClean:
		return "clean", "none"
	case UploadWorkerOutcomeInfected:
		return "infected", string(ProblemQuarantined)
	case UploadWorkerOutcomeLimit:
		return "limit_exceeded", string(ProblemSizeLimitExceeded)
	case UploadWorkerOutcomeRetry:
		return "retry", "system.dependency_unready"
	case UploadWorkerOutcomeReady:
		return "ready", "none"
	case UploadWorkerOutcomeBlocked:
		return "blocked", string(ProblemFeatureDisabled)
	default:
		return "failure", "system.internal"
	}
}

type uploadTelemetryRequestIDContextKey struct{}

func contextWithUploadTelemetryRequestID(ctx context.Context, requestID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, uploadTelemetryRequestIDContextKey{}, requestID)
}

func requestIDFromTelemetryContext(ctx context.Context) string {
	if ctx == nil {
		return "unavailable"
	}
	requestID, _ := ctx.Value(uploadTelemetryRequestIDContextKey{}).(string)
	if requestID == "" {
		return "unavailable"
	}
	return requestID
}

func uploadProblemCode(err error) string {
	code := "system.internal"
	switch {
	case err == nil:
		code = "none"
	case errors.Is(err, ProblemKindNotAllowed):
		code = string(ProblemKindNotAllowed)
	case errors.Is(err, ProblemContentTypeNotAllowed), errors.Is(err, ErrUploadValidationFailed):
		code = string(ProblemContentTypeNotAllowed)
	case errors.Is(err, ProblemSizeLimitExceeded):
		code = string(ProblemSizeLimitExceeded)
	case errors.Is(err, ProblemChecksumMismatch):
		code = string(ProblemChecksumMismatch)
	case errors.Is(err, ErrUploadGuardDisabled), errors.Is(err, ProblemFeatureDisabled):
		code = string(ProblemFeatureDisabled)
	case errors.Is(err, ProblemScanPending):
		code = string(ProblemScanPending)
	case errors.Is(err, ProblemNotFinalized), errors.Is(err, ErrUploadTransferIneligible), errors.Is(err, ErrUploadStateConflict):
		code = string(ProblemNotFinalized)
	case errors.Is(err, ProblemQuarantined):
		code = string(ProblemQuarantined)
	case errors.Is(err, ProblemDeleted), errors.Is(err, ProblemWrongStoreOrOutlet), errors.Is(err, ErrUploadNotFound), errors.Is(err, ErrUploadCancellationDenied):
		code = "object.not_found"
	case errors.Is(err, ErrUploadIdempotencyKeyReuse):
		code = "idempotency.key_reuse"
	case errors.Is(err, ErrUploadIdempotencyInProgress):
		code = "idempotency.in_progress"
	case errors.Is(err, idempotency.ErrKeyMissing):
		code = "idempotency.key_missing"
	case errors.Is(err, idempotency.ErrKeyInvalid):
		code = "request.validation_failed"
	case errors.Is(err, ErrUploadTransferUnavailable), errors.Is(err, ErrUploadDependency):
		code = "system.dependency_unready"
	}
	return code
}
