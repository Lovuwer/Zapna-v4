package uploads

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/uploadcontract"
)

type ReadinessHTTPHandlerConfig struct {
	Readiness      *UploadReadinessService
	ResolveRequest UploadRequestResolver
	Observability  UploadHTTPEventRecorder
}

type ReadinessHTTPHandlers struct {
	config ReadinessHTTPHandlerConfig
}

func NewReadinessHTTPHandlers(config ReadinessHTTPHandlerConfig) *ReadinessHTTPHandlers {
	return &ReadinessHTTPHandlers{config: config}
}

func (handlers *ReadinessHTTPHandlers) ReadyForParse(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.resolveRequest(w, r)
	if !ok {
		return
	}
	if handlers.config.Readiness == nil {
		handlers.recordReadinessEvent(r, request, KindStockSheet, UploadResultNotReady, "system.dependency_unready")
		writeUploadProblem(w, request.RequestID, "system.dependency_unready", nil)
		return
	}
	result, err := handlers.config.Readiness.ReadyForParse(r.Context(), request, strings.TrimSpace(chi.URLParam(r, "upload_id")))
	if err != nil {
		handlers.recordReadinessEvent(r, request, KindStockSheet, UploadResultNotReady, uploadProblemCode(err))
		writeUploadError(w, r, request.RequestID, err)
		return
	}
	handlers.recordReadinessEvent(r, request, KindStockSheet, UploadResultReady, "none")
	w.Header().Set("Cache-Control", "no-store")
	writeUploadJSON(w, http.StatusOK, uploadEnvelope[uploadcontract.StockSheetReadiness]{
		Data: stockSheetReadinessWire(result), Meta: uploadResponseMeta(request.RequestID),
	})
}

func (handlers *ReadinessHTTPHandlers) ReadyImage(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.resolveRequest(w, r)
	if !ok {
		return
	}
	if handlers.config.Readiness == nil {
		handlers.recordReadinessEvent(r, request, KindProductImage, UploadResultNotReady, "system.dependency_unready")
		writeUploadProblem(w, request.RequestID, "system.dependency_unready", nil)
		return
	}
	result, err := handlers.config.Readiness.ReadyImage(r.Context(), request, strings.TrimSpace(chi.URLParam(r, "upload_id")))
	if err != nil {
		handlers.recordReadinessEvent(r, request, KindProductImage, UploadResultNotReady, uploadProblemCode(err))
		writeUploadError(w, r, request.RequestID, err)
		return
	}
	handlers.recordReadinessEvent(r, request, KindProductImage, UploadResultReady, "none")
	w.Header().Set("Cache-Control", "no-store")
	writeUploadJSON(w, http.StatusOK, uploadEnvelope[uploadcontract.ProductImageReadiness]{
		Data: productImageReadinessWire(result), Meta: uploadResponseMeta(request.RequestID),
	})
}

func (handlers *ReadinessHTTPHandlers) recordReadinessEvent(r *http.Request, request UploadRequestContext, kind UploadKind, result UploadResult, problemCode string) {
	if handlers == nil || handlers.config.Observability == nil {
		return
	}
	handlers.config.Observability.RecordUploadHTTPEvent(r.Context(), UploadHTTPEvent{
		Operation: UploadOperationReadiness, Kind: kind, Result: result, ProblemCode: problemCode, RequestID: request.RequestID,
	})
}

func (handlers *ReadinessHTTPHandlers) resolveRequest(w http.ResponseWriter, r *http.Request) (UploadRequestContext, bool) {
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

func stockSheetReadinessWire(value StockSheetReadiness) uploadcontract.StockSheetReadiness {
	return uploadcontract.StockSheetReadiness{
		UploadID: value.UploadID, TenantID: value.Scope.TenantID, StoreID: value.Scope.StoreID, OutletID: value.Scope.OutletID,
		Kind: string(value.Kind), SHA256: value.ContentSHA256, DetectedContentType: value.DetectedContentType,
		FinalSizeBytes: value.FinalSizeBytes, ReadyAt: value.ReadyAt, State: string(value.State),
	}
}

func productImageReadinessWire(value ProductImageReadiness) uploadcontract.ProductImageReadiness {
	variants := make([]uploadcontract.ImageVariantReadiness, len(value.Variants))
	for index, variant := range value.Variants {
		variants[index] = uploadcontract.ImageVariantReadiness{
			Name: string(variant.Name), WidthPixels: variant.Width, HeightPixels: variant.Height, SafePublicRef: variant.SafePublicRef,
		}
	}
	return uploadcontract.ProductImageReadiness{
		UploadID: value.UploadID, TenantID: value.Scope.TenantID, StoreID: value.Scope.StoreID, OutletID: value.Scope.OutletID,
		SHA256: value.ContentSHA256, ReadyAt: value.ReadyAt, Variants: variants,
	}
}
