package apiversioning

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInternalAPIVersionRequiresVersionOne(t *testing.T) {
	for _, value := range []string{"", "0", "2", "abc"} {
		t.Run(value, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
			request.Header.Set(InternalAPIVersionHeader, value)
			if err := ValidateInternalAPIVersion(request); err == nil {
				t.Fatalf("ValidateInternalAPIVersion(%q) succeeded, expected error", value)
			}
		})
	}

	request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	request.Header.Set(InternalAPIVersionHeader, "1")
	if err := ValidateInternalAPIVersion(request); err != nil {
		t.Fatalf("ValidateInternalAPIVersion accepted header returned error: %v", err)
	}
}

func TestInternalAPIVersionMiddlewareReturns426Problem(t *testing.T) {
	called := false
	handler := InternalAPIVersionMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}), func() string { return "req-internal-version" })

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	if called {
		t.Fatalf("internal handler was called for missing version")
	}
	if response.Code != http.StatusUpgradeRequired {
		t.Fatalf("status = %d, want 426; body=%s", response.Code, response.Body.String())
	}
	if response.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("Content-Type = %q", response.Header().Get("Content-Type"))
	}
	if response.Header().Get("X-Request-Id") == "" {
		t.Fatalf("missing request id header")
	}
}
