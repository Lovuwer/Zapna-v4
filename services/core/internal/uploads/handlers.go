package uploads

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/uploadcontract"
)

const uploadJSONBodyLimit = int64(8 * 1024)

type UploadRequestResolver func(*http.Request) (UploadRequestContext, error)

type HTTPHandlerConfig struct {
	Creator        *UploadService
	Finalizer      *UploadFinalizer
	Access         *UploadAccessService
	ResolveRequest UploadRequestResolver
}

type HTTPHandlers struct {
	config HTTPHandlerConfig
}

func NewHTTPHandlers(config HTTPHandlerConfig) *HTTPHandlers {
	return &HTTPHandlers{config: config}
}

type createUploadRequest = uploadcontract.CreateUploadRequest

type uploadEnvelope[T any] struct {
	Data T                `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

func (handlers *HTTPHandlers) CreateStockSheet(w http.ResponseWriter, r *http.Request) {
	handlers.create(w, r, KindStockSheet, "createStockSheetUpload")
}

func (handlers *HTTPHandlers) CreateProductImage(w http.ResponseWriter, r *http.Request) {
	handlers.create(w, r, KindProductImage, "createProductImageUpload")
}

func (handlers *HTTPHandlers) create(w http.ResponseWriter, r *http.Request, kind UploadKind, operationID string) {
	requestContext, ok := handlers.resolveRequest(w, r)
	if !ok {
		return
	}
	if handlers.config.Creator == nil {
		writeUploadProblem(w, requestContext.RequestID, "system.dependency_unready", nil)
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get(idempotency.Header))
	if idempotencyKey == "" {
		writeUploadProblem(w, requestContext.RequestID, "idempotency.key_missing", nil)
		return
	}
	body, decoded, ok := decodeCreateUploadRequest(w, requestContext.RequestID, r)
	if !ok {
		return
	}
	createScope, err := createIdempotencyScope(kind)
	if err != nil {
		writeUploadProblem(w, requestContext.RequestID, "system.internal", nil)
		return
	}
	requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:      r.Method,
		Path:        r.URL.Path,
		RawQuery:    r.URL.RawQuery,
		Body:        body,
		ActorID:     requestContext.ActorID,
		ActorType:   requestContext.ActorType,
		TenantID:    requestContext.Scope.TenantID,
		OperationID: operationID,
		Scope:       createScope,
	})
	if err != nil {
		writeUploadProblem(w, requestContext.RequestID, "request.validation_failed", nil)
		return
	}
	result, err := handlers.config.Creator.Create(r.Context(), CreateUploadCommand{
		Creation: CreationInput{
			Scope:            requestContext.Scope,
			Kind:             kind,
			OriginalFilename: decoded.OriginalFilename,
			ContentType:      decoded.ContentType,
			SizeBytes:        decoded.SizeBytes,
			SHA256:           decoded.SHA256,
		},
		ActorType:      requestContext.ActorType,
		ActorID:        requestContext.ActorID,
		RequestID:      requestContext.RequestID,
		TraceID:        requestContext.TraceID,
		IdempotencyKey: idempotencyKey,
		RequestHash:    requestHash,
	})
	if err != nil {
		writeUploadError(w, r, requestContext.RequestID, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if result.Replayed {
		w.Header().Set("Idempotency-Replayed", "true")
		w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
	}
	writeUploadJSON(w, http.StatusCreated, uploadEnvelope[uploadcontract.CreateUploadResponse]{
		Data: uploadcontract.CreateUploadResponse{UploadID: result.UploadID, Transfer: uploadcontract.TransferTarget{
			URL: result.Transfer.URL, Fields: cloneStringMap(result.Transfer.Fields), ExpiresAt: result.Transfer.ExpiresAt,
		}},
		Meta: uploadResponseMeta(requestContext.RequestID),
	})
}

func (handlers *HTTPHandlers) Finalize(w http.ResponseWriter, r *http.Request) {
	requestContext, ok := handlers.resolveRequest(w, r)
	if !ok {
		return
	}
	if handlers.config.Finalizer == nil {
		writeUploadProblem(w, requestContext.RequestID, "system.dependency_unready", nil)
		return
	}
	if !decodeEmptyMutationBody(w, requestContext.RequestID, r) {
		return
	}
	result, err := handlers.config.Finalizer.Finalize(r.Context(), FinalizeUploadCommand{
		Request: requestContext, UploadID: strings.TrimSpace(chi.URLParam(r, "upload_id")),
	})
	if err != nil {
		writeUploadError(w, r, requestContext.RequestID, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeUploadMutationJSON(w, r, http.StatusOK, uploadEnvelope[uploadcontract.SafeMetadata]{Data: safeMetadataWire(result.Metadata), Meta: uploadResponseMeta(requestContext.RequestID)})
}

func (handlers *HTTPHandlers) Metadata(w http.ResponseWriter, r *http.Request) {
	requestContext, ok := handlers.resolveRequest(w, r)
	if !ok {
		return
	}
	if handlers.config.Access == nil {
		writeUploadProblem(w, requestContext.RequestID, "system.dependency_unready", nil)
		return
	}
	metadata, err := handlers.config.Access.Metadata(r.Context(), requestContext, strings.TrimSpace(chi.URLParam(r, "upload_id")))
	if err != nil {
		writeUploadError(w, r, requestContext.RequestID, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeUploadJSON(w, http.StatusOK, uploadEnvelope[uploadcontract.SafeMetadata]{Data: safeMetadataWire(metadata), Meta: uploadResponseMeta(requestContext.RequestID)})
}

func (handlers *HTTPHandlers) Cancel(w http.ResponseWriter, r *http.Request) {
	requestContext, ok := handlers.resolveRequest(w, r)
	if !ok {
		return
	}
	if handlers.config.Access == nil {
		writeUploadProblem(w, requestContext.RequestID, "system.dependency_unready", nil)
		return
	}
	if strings.TrimSpace(r.Header.Get("X-Zapna-Support-Case-ID")) != "" {
		writeUploadProblem(w, requestContext.RequestID, "object.not_found", nil)
		return
	}
	if !decodeEmptyMutationBody(w, requestContext.RequestID, r) {
		return
	}
	metadata, err := handlers.config.Access.Cancel(r.Context(), requestContext, strings.TrimSpace(chi.URLParam(r, "upload_id")))
	if err != nil {
		writeUploadError(w, r, requestContext.RequestID, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeUploadMutationJSON(w, r, http.StatusOK, uploadEnvelope[uploadcontract.SafeMetadata]{Data: safeMetadataWire(metadata), Meta: uploadResponseMeta(requestContext.RequestID)})
}

func (handlers *HTTPHandlers) resolveRequest(w http.ResponseWriter, r *http.Request) (UploadRequestContext, bool) {
	if handlers == nil || handlers.config.ResolveRequest == nil {
		writeUploadProblem(w, requestIDFromRequest(r), "system.dependency_unready", nil)
		return UploadRequestContext{}, false
	}
	request, err := handlers.config.ResolveRequest(r)
	if err != nil {
		writeUploadProblem(w, requestIDFromRequest(r), "object.not_found", nil)
		return UploadRequestContext{}, false
	}
	return request, true
}

func decodeCreateUploadRequest(w http.ResponseWriter, requestID string, r *http.Request) ([]byte, createUploadRequest, bool) {
	body, ok := readBoundedUploadBody(w, requestID, r)
	if !ok {
		return nil, createUploadRequest{}, false
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	var decoded createUploadRequest
	if err := decoder.Decode(&decoded); err != nil || decoder.Decode(&struct{}{}) != io.EOF {
		writeUploadProblem(w, requestID, "request.validation_failed", nil)
		return nil, createUploadRequest{}, false
	}
	return body, decoded, true
}

func decodeEmptyMutationBody(w http.ResponseWriter, requestID string, r *http.Request) bool {
	body, ok := readBoundedUploadBody(w, requestID, r)
	if !ok {
		return false
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return true
	}
	var value map[string]json.RawMessage
	if err := json.Unmarshal(body, &value); err != nil || len(value) != 0 {
		writeUploadProblem(w, requestID, "request.validation_failed", nil)
		return false
	}
	return true
}

func readBoundedUploadBody(w http.ResponseWriter, requestID string, r *http.Request) ([]byte, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, uploadJSONBodyLimit+1))
	if err != nil || int64(len(body)) > uploadJSONBodyLimit {
		writeUploadProblem(w, requestID, "request.validation_failed", nil)
		return nil, false
	}
	return body, true
}

func writeUploadError(w http.ResponseWriter, r *http.Request, requestID string, err error) {
	if writeCommittedUploadResponse(w, r, api.ProblemContentType) {
		return
	}
	code := "system.internal"
	switch {
	case errors.Is(err, ProblemKindNotAllowed):
		code = string(ProblemKindNotAllowed)
	case errors.Is(err, ProblemContentTypeNotAllowed), errors.Is(err, ErrUploadValidationFailed):
		code = string(ProblemContentTypeNotAllowed)
	case errors.Is(err, ProblemSizeLimitExceeded):
		code = string(ProblemSizeLimitExceeded)
	case errors.Is(err, ProblemChecksumMismatch):
		code = string(ProblemChecksumMismatch)
	case errors.Is(err, ErrUploadGuardDisabled):
		code = string(ProblemFeatureDisabled)
	case errors.Is(err, ProblemFeatureDisabled):
		code = string(ProblemFeatureDisabled)
	case errors.Is(err, ProblemScanPending):
		code = string(ProblemScanPending)
	case errors.Is(err, ProblemNotFinalized):
		code = string(ProblemNotFinalized)
	case errors.Is(err, ProblemQuarantined):
		code = string(ProblemQuarantined)
	case errors.Is(err, ProblemDeleted), errors.Is(err, ProblemWrongStoreOrOutlet):
		code = "object.not_found"
	case errors.Is(err, ErrUploadNotFound), errors.Is(err, ErrUploadCancellationDenied):
		code = "object.not_found"
	case errors.Is(err, ErrUploadTransferIneligible), errors.Is(err, ErrUploadStateConflict):
		code = string(ProblemNotFinalized)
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
	writeUploadProblem(w, requestID, code, nil)
}

func writeUploadMutationJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	if writeCommittedUploadResponse(w, r, "application/json") {
		return
	}
	writeUploadJSON(w, status, body)
}

func writeCommittedUploadResponse(w http.ResponseWriter, r *http.Request, contentType string) bool {
	if r == nil {
		return false
	}
	completion, ok := idempotency.CommittedStoredResponseFromContext(r.Context())
	if !ok {
		return false
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(completion.ResponseStatus)
	_, _ = w.Write(completion.ResponseBody)
	return true
}

func writeUploadProblem(w http.ResponseWriter, requestID string, code string, meta map[string]any) {
	problem := api.NewProblem(code, requestID, nil, meta)
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func writeUploadJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func requestIDFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get(api.RequestIDHeader))
}

func safeMetadataWire(metadata SafeMetadata) uploadcontract.SafeMetadata {
	return uploadcontract.SafeMetadata{
		Scope: uploadcontract.Scope{
			TenantID: metadata.Scope.TenantID,
			StoreID:  metadata.Scope.StoreID,
			OutletID: metadata.Scope.OutletID,
		},
		UploadID:            metadata.UploadID,
		Kind:                string(metadata.Kind),
		State:               string(metadata.State),
		OriginalFilename:    metadata.OriginalFilename,
		DeclaredContentType: metadata.DeclaredContentType,
		DetectedContentType: metadata.DetectedContentType,
		FinalSizeBytes:      metadata.FinalSizeBytes,
		SHA256:              metadata.ContentSHA256,
		ScanState:           string(metadata.ScanState),
		ProcessingState:     string(metadata.ProcessingState),
		UploadedByActorID:   metadata.UploadedByActorID,
		CreatedAt:           metadata.CreatedAt,
		UpdatedAt:           metadata.UpdatedAt,
		ReadyAt:             metadata.ReadyAt,
	}
}

func uploadResponseMeta(requestID string) api.ResponseMeta {
	return api.ResponseMeta{
		RequestID:     requestID,
		ServedAt:      time.Now().UTC().Format(time.RFC3339Nano),
		APIVersion:    "v1",
		SchemaVersion: "1.0.0",
	}
}
