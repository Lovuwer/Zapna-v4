package apiversioning

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestVersionHeadersApplySuccessAndProblemHeaders(t *testing.T) {
	response := httptest.NewRecorder()
	ApplyJSONHeaders(response.Header(), VersionHeaderContext{
		RequestID:     "11111111-1111-4111-8111-111111111111",
		APIVersion:    "v1",
		SchemaVersion: "1.2.3",
	})

	if response.Header().Get("X-Request-Id") == "" {
		t.Fatalf("success response missing request id header")
	}
	if response.Header().Get("X-Zapna-Api-Version") != "v1" {
		t.Fatalf("api version header = %q", response.Header().Get("X-Zapna-Api-Version"))
	}
	if response.Header().Get("X-Zapna-Schema-Version") != "1.2.3" {
		t.Fatalf("schema version header = %q", response.Header().Get("X-Zapna-Schema-Version"))
	}
	if !strings.HasPrefix(response.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("Content-Type = %q", response.Header().Get("Content-Type"))
	}

	problem := httptest.NewRecorder()
	ApplyProblemHeaders(problem.Header(), "22222222-2222-4222-8222-222222222222")
	if !strings.HasPrefix(problem.Header().Get("Content-Type"), "application/problem+json") {
		t.Fatalf("problem Content-Type = %q", problem.Header().Get("Content-Type"))
	}
	if problem.Header().Get("X-Request-Id") == "" {
		t.Fatalf("problem response missing request id")
	}
}

func TestVersionHeadersAttachDeprecationAndSunsetHeaders(t *testing.T) {
	sunsetAt := time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC)
	deprecatedAt := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	header := http.Header{}

	ApplyDeprecationHeaders(header, DeprecationHeaderContext{
		DeprecatedAt:     deprecatedAt,
		SunsetAt:         sunsetAt,
		ReplacementRoute: "/v2/customer/orders",
		MigrationDocURL:  "https://docs.zapna.test/api/orders-v2",
	})

	if header.Get("X-Zapna-Route-Status") != "deprecated" {
		t.Fatalf("route status header = %q", header.Get("X-Zapna-Route-Status"))
	}
	if header.Get("Sunset") == "" || header.Get("Deprecation") == "" {
		t.Fatalf("missing Sunset or Deprecation header: %#v", header)
	}
	links := header.Values("Link")
	if len(links) != 2 {
		t.Fatalf("Link headers = %#v, want two", links)
	}
	if !strings.Contains(links[0], `rel="successor-version"`) || !strings.Contains(links[1], `rel="deprecation"`) {
		t.Fatalf("Link headers missing rels: %#v", links)
	}
}
