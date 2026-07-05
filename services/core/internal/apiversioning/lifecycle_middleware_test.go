package apiversioning

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLifecycleActiveDeprecatedAndSunsetBehavior(t *testing.T) {
	deprecatedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	sunsetAt := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	route := RouteLifecycleDecision{
		RoutePattern:     "/v1/customer/orders",
		Method:           http.MethodGet,
		APIMajor:         1,
		SchemaVersion:    "1.0.0",
		Status:           RouteStatusDeprecated,
		DeprecatedAt:     deprecatedAt,
		SunsetAt:         sunsetAt,
		ReplacementRoute: "/v2/customer/orders",
		MigrationDocURL:  "https://docs.zapna.test/orders-v2",
	}
	called := false
	handler := LifecycleMiddleware(route, func() string { return "req-lifecycle" })(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/customer/orders", nil))
	if !called {
		t.Fatalf("deprecated handler was not called")
	}
	if response.Header().Get("X-Zapna-Route-Status") != "deprecated" {
		t.Fatalf("deprecated response missing route status header")
	}
	if len(response.Header().Values("Link")) != 2 || response.Header().Get("Sunset") == "" || response.Header().Get("Deprecation") == "" {
		t.Fatalf("deprecated response missing deprecation headers: %#v", response.Header())
	}

	called = false
	route.Status = RouteStatusSunset
	handler = LifecycleMiddleware(route, func() string { return "req-sunset" })(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/customer/orders", nil))
	if called {
		t.Fatalf("sunset handler was called")
	}
	if response.Code != http.StatusGone {
		t.Fatalf("status = %d, want 410: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Sunset") == "" || len(response.Header().Values("Link")) != 2 {
		t.Fatalf("sunset response missing sunset headers: %#v", response.Header())
	}
	var problem struct {
		Code string         `json:"code"`
		Meta map[string]any `json:"meta"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("sunset body is not JSON problem: %v", err)
	}
	if problem.Code != "api.route_sunset" {
		t.Fatalf("problem code = %q", problem.Code)
	}
	if problem.Meta["successor"] != "/v2/customer/orders" || !strings.Contains(problem.Meta["migration_doc"].(string), "orders-v2") {
		t.Fatalf("sunset problem meta = %#v", problem.Meta)
	}
}

func TestLifecycleActiveDoesNotEmitDeprecationHeaders(t *testing.T) {
	route := RouteLifecycleDecision{Status: RouteStatusActive, APIMajor: 1, SchemaVersion: "1.0.0"}
	handler := LifecycleMiddleware(route, func() string { return "req-active" })(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/customer/orders", nil))
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", response.Code)
	}
	if response.Header().Get("Sunset") != "" || response.Header().Get("Deprecation") != "" || response.Header().Get("X-Zapna-Route-Status") != "" {
		t.Fatalf("active response should not include deprecation headers: %#v", response.Header())
	}
}
