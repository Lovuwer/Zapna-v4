package uploads

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type VariantOriginAuthority interface {
	Open(context.Context, VariantOriginRequest) (VariantOriginResult, error)
	Authorize(context.Context, VariantOriginRequest) error
}

type VariantOriginHTTPHandlers struct {
	authority VariantOriginAuthority
}

func NewVariantOriginHTTPHandlers(authority VariantOriginAuthority) *VariantOriginHTTPHandlers {
	return &VariantOriginHTTPHandlers{authority: authority}
}

func (handlers *VariantOriginHTTPHandlers) Origin(w http.ResponseWriter, r *http.Request) {
	request := variantOriginRequestFromHTTP(r)
	if handlers == nil || handlers.authority == nil {
		writeUploadProblem(w, request.RequestID, "system.dependency_unready", nil)
		return
	}
	result, err := handlers.authority.Open(r.Context(), request)
	if err != nil || result.Body == nil {
		if result.Body != nil {
			_ = result.Body.Close()
		}
		writeVariantOriginProblem(w, request.RequestID, err)
		return
	}
	defer func() { _ = result.Body.Close() }()
	w.Header().Set("Cache-Control", result.CacheControl)
	w.Header().Set("Content-Type", result.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(result.ContentLength, 10))
	if strings.TrimSpace(result.ETag) != "" {
		w.Header().Set("ETag", result.ETag)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, result.Body)
}

func (handlers *VariantOriginHTTPHandlers) Authorize(w http.ResponseWriter, r *http.Request) {
	request := variantOriginRequestFromHTTP(r)
	w.Header().Set("Cache-Control", "no-store")
	if handlers == nil || handlers.authority == nil {
		writeUploadProblem(w, request.RequestID, "system.dependency_unready", nil)
		return
	}
	if err := handlers.authority.Authorize(r.Context(), request); err != nil {
		writeVariantOriginProblem(w, request.RequestID, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func variantOriginRequestFromHTTP(r *http.Request) VariantOriginRequest {
	return VariantOriginRequest{
		OpaqueRef: strings.TrimSpace(chi.URLParam(r, "variant_ref")),
		RequestID: requestIDFromRequest(r),
	}
}

func writeVariantOriginProblem(w http.ResponseWriter, requestID string, err error) {
	code := "system.internal"
	if errors.Is(err, ErrVariantOriginDenied) {
		code = "object.not_found"
	}
	writeUploadProblem(w, requestID, code, nil)
}
