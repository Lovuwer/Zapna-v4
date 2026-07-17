package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
)

func TestVariantOriginRouteIsPrivateAndFailsClosedWithoutAuthority(t *testing.T) {
	variantRef := strings.Repeat("a", 64)
	path := "/v1/internal/uploads/variant-origin/" + variantRef
	t.Run(path, func(t *testing.T) {
		request := func(handler http.Handler) *httptest.ResponseRecorder {
			r := httptest.NewRequest(http.MethodGet, path, nil)
			r.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, r)
			return response
		}

		public := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentProduction, Listener: api.ListenerPublic})
		if response := request(public); response.Code != http.StatusNotFound || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("public status/cache = %d/%q body=%s", response.Code, response.Header().Get("Cache-Control"), response.Body)
		}

		internal := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentProduction, Listener: api.ListenerInternal})
		if response := request(internal); response.Code < http.StatusInternalServerError || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("internal status/cache = %d/%q body=%s", response.Code, response.Header().Get("Cache-Control"), response.Body)
		}
	})
}
