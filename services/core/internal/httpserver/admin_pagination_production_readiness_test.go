//go:build productionreadiness

package httpserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
)

func TestProductionReadinessAdminListEndpointsRequireSignedCursorPagination(t *testing.T) {
	store := apiversioning.NewMemoryAdminStore()
	for i := 0; i < 30; i++ {
		namespaceID := fmt.Sprintf("00000000-0000-4000-8000-%012d", 6000+i)
		store.Namespaces[namespaceID] = apiversioning.AdminNamespace{
			NamespaceID:     namespaceID,
			PathPrefix:      fmt.Sprintf("/v1/admin-pagination-%02d", i),
			APIMajor:        1,
			OwnerSpecID:     "V2-004",
			OwnerTeam:       "API Platform",
			Surface:         "admin",
			AllowedCallers:  []string{"platform_operator_with_capability"},
			Status:          "active",
			ExpectedVersion: 1,
		}
		store.CompatibilityBuckets = append(store.CompatibilityBuckets, apiversioning.CompatibilityAggregateBucket{
			ObservationID:               fmt.Sprintf("obs-%02d", i),
			BucketStart:                 fixedHTTPTestNow(),
			App:                         "customer",
			Platform:                    "android",
			RoutePattern:                "/v1/customer/admin-pagination",
			Method:                      http.MethodGet,
			Decision:                    string(apiversioning.DecisionAllow),
			CohortType:                  "route_request",
			VersionBucket:               "native:1.x runtime:1.0.0 client:1.0.0",
			RequestCount:                int64(100 + i),
			UnsupportedRequestCount:     0,
			DistinctInstallCountRounded: int64(100 + i),
			PrivacyThresholdMet:         true,
			SourceWindowStart:           fixedHTTPTestNow().Add(-time.Hour),
			SourceWindowEnd:             fixedHTTPTestNow(),
		})
	}
	service := apiversioning.NewAdminService(store, fixedHTTPTestNow)
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:            api.EnvironmentProduction,
		AdminService:           &service,
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		PaginationCursorSecret: "test-admin-pagination-secret",
		AdminContextResolver: func(_ *http.Request, requestID string) (apiversioning.AdminRequestContext, error) {
			return apiversioning.AdminRequestContext{
				ActorID:      "00000000-0000-4000-8000-000000050001",
				ActorType:    apiversioning.ActorTypeHuman,
				RequestID:    requestID,
				Capabilities: []string{apiversioning.CapabilityAPIVersioningRead},
			}, nil
		},
	})

	for _, path := range []string{
		"/v1/admin/api-versioning/namespaces",
		"/v1/admin/api-versioning/compatibility?app=customer&platform=android",
	} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))

			envelope := assertSignedAdminListPage(t, response)
			if path == "/v1/admin/api-versioning/compatibility?app=customer&platform=android" {
				nextResponse := httptest.NewRecorder()
				nextPath := path + "&cursor=" + url.QueryEscape(envelope.Page.NextCursor)
				server.ServeHTTP(nextResponse, httptest.NewRequest(http.MethodGet, nextPath, nil))
				assertCompatibilitySecondPageResumesAfterObservationID(t, envelope, nextResponse)
			}
		})
	}
}

func assertSignedAdminListPage(t *testing.T, response *httptest.ResponseRecorder) api.ListEnvelope {
	t.Helper()

	if response.Code != http.StatusOK {
		t.Fatalf("admin list status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var envelope api.ListEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("admin list response is not a list envelope: %v; body=%s", err, response.Body.String())
	}
	if envelope.Page.Limit != 25 || len(envelope.Data) != 25 || !envelope.Page.HasMore || envelope.Page.NextCursor == "" {
		t.Fatalf("V2-004 production readiness blocked: admin list endpoints must return default limit 25, exactly one page, has_more, and a signed next_cursor; got page=%#v rows=%d", envelope.Page, len(envelope.Data))
	}
	return envelope
}

func assertCompatibilitySecondPageResumesAfterObservationID(t *testing.T, firstPage api.ListEnvelope, response *httptest.ResponseRecorder) {
	t.Helper()

	if response.Code != http.StatusOK {
		t.Fatalf("compatibility second page status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var secondPage api.ListEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &secondPage); err != nil {
		t.Fatalf("compatibility second page response is not a list envelope: %v; body=%s", err, response.Body.String())
	}
	if len(secondPage.Data) != 5 || secondPage.Page.HasMore || secondPage.Page.NextCursor != "" {
		t.Fatalf("compatibility cursor did not resume to final page: page=%#v rows=%d", secondPage.Page, len(secondPage.Data))
	}
	seen := map[string]struct{}{}
	for _, row := range firstPage.Data {
		seen[fmt.Sprint(row["observation_id"])] = struct{}{}
	}
	for _, row := range secondPage.Data {
		observationID := fmt.Sprint(row["observation_id"])
		if _, exists := seen[observationID]; exists {
			t.Fatalf("compatibility cursor repeated observation_id %q across pages", observationID)
		}
		seen[observationID] = struct{}{}
	}
	if len(seen) != 30 {
		t.Fatalf("compatibility cursor did not cover all duplicate-dimension rows, got %d unique observation ids", len(seen))
	}
}
