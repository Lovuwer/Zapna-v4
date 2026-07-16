package uploads

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/zapna/core/internal/api"
)

func TestVariantOriginHandlersReturnVerifiedBodyAndMetadataFreeAuthorization(t *testing.T) {
	body := []byte("verified-handler-body")
	candidate := variantOriginCandidateForTest(body)
	store := &variantOriginMemoryStore{candidates: []variantOriginCandidate{candidate}, guards: fullyEnabledGuards()}
	storage := &variantOriginStorageStub{object: processedVariantObject{
		ContentType: MIMEImagePNG, ContentLength: int64(len(body)), SHA256: candidate.SHA256,
		ETag: `"handler-etag"`, Body: &variantOriginProviderBody{Reader: bytes.NewReader(body)},
	}}
	handlers := NewVariantOriginHTTPHandlers(mustVariantOriginService(t, store, storage, t.TempDir()))
	router := chi.NewRouter()
	router.Get("/v1/internal/uploads/variant-origin/{variant_ref}", handlers.Origin)
	router.Get("/v1/internal/uploads/variant-authorize/{variant_ref}", handlers.Authorize)

	perform := func(path string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set(api.RequestIDHeader, uuid.NewString())
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	origin := perform("/v1/internal/uploads/variant-origin/" + candidate.OpaqueReference)
	if origin.Code != http.StatusOK || origin.Header().Get("Cache-Control") != VariantOriginCacheControl ||
		origin.Header().Get("Content-Type") != MIMEImagePNG || origin.Header().Get("ETag") != `"handler-etag"` ||
		!bytes.Equal(origin.Body.Bytes(), body) {
		t.Fatalf("origin response = status:%d headers:%v body:%q", origin.Code, origin.Header(), origin.Body.Bytes())
	}

	authorize := perform("/v1/internal/uploads/variant-authorize/" + candidate.OpaqueReference)
	if authorize.Code != http.StatusNoContent || authorize.Header().Get("Cache-Control") != "no-store" || authorize.Body.Len() != 0 {
		t.Fatalf("authorize response = status:%d headers:%v body:%q", authorize.Code, authorize.Header(), authorize.Body.Bytes())
	}
	for _, forbidden := range []string{"etag", "content-length", "content-type", "sha256", "storage", "variant"} {
		if strings.Contains(strings.ToLower(authorize.Body.String()), forbidden) {
			t.Fatalf("authorize response leaked %q: %s", forbidden, authorize.Body.String())
		}
	}
	if storage.openCount != 1 {
		t.Fatalf("origin plus authorize storage opens = %d, want 1", storage.openCount)
	}
}

func TestVariantOriginHandlersReturnNoStoreRedactedErrors(t *testing.T) {
	store := &variantOriginMemoryStore{guards: fullyEnabledGuards()}
	handlers := NewVariantOriginHTTPHandlers(mustVariantOriginService(t, store, &variantOriginStorageStub{}, t.TempDir()))
	router := chi.NewRouter()
	router.Get("/v1/internal/uploads/variant-origin/{variant_ref}", handlers.Origin)
	request := httptest.NewRequest(http.MethodGet, "/v1/internal/uploads/variant-origin/not-a-ref", nil)
	request.Header.Set(api.RequestIDHeader, uuid.NewString())
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound || response.Header().Get("Cache-Control") != "no-store" || response.Body.Len() > 2048 {
		t.Fatalf("error response = status:%d cache:%q bytes:%d body:%s", response.Code, response.Header().Get("Cache-Control"), response.Body.Len(), response.Body)
	}
	for _, forbidden := range []string{"provider", "bucket", "storage_ref", "object_key"} {
		if strings.Contains(strings.ToLower(response.Body.String()), forbidden) {
			t.Fatalf("error leaked %q: %s", forbidden, response.Body.String())
		}
	}
}
