package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/importparser"
)

type parseRunDownstreamHTTPStore struct{ parseRunReadHTTPStore }

func (parseRunDownstreamHTTPStore) SampleInput(context.Context, importparser.ParseRunReadRequest, string, int, audit.TxWriter, audit.Entry) (importparser.ParseRunSample, error) {
	return importparser.ParseRunSample{
		ParseRunID: "55555555-5555-4555-8555-555555555555", UploadSHA256: "sha256:" + strings.Repeat("a", 64),
		ParserVersion: "v2-033-test.1", SourceFormat: importparser.SourceFormatCSV, RowCountStaged: 1,
		Rows: []importparser.ScrubbedSampleRow{}, SampleHash: "sha256:" + strings.Repeat("b", 64), InputSnapshotHash: "sha256:" + strings.Repeat("c", 64),
	}, nil
}

func (parseRunDownstreamHTTPStore) HandoffInput(context.Context, importparser.ParseRunReadRequest, string, int, audit.TxWriter, audit.Entry) (importparser.ParseRunHandoff, error) {
	return importparser.ParseRunHandoff{
		ParseRunID: "55555555-5555-4555-8555-555555555555", UploadSHA256: "sha256:" + strings.Repeat("a", 64),
		ParserVersion: "v2-033-test.1", SourceFormat: importparser.SourceFormatCSV, RowCountStaged: 1,
		Rows: []importparser.ParseRunHandoffRow{}, HandoffHash: "sha256:" + strings.Repeat("d", 64),
	}, nil
}

func TestParseRunSampleHandoffRoutesRequireInternalVersionAndDistinctSecurity(t *testing.T) {
	service := importparser.NewParseRunReadService(importparser.ParseRunReadServiceConfig{
		Store: parseRunDownstreamHTTPStore{}, AuditWriter: &audit.MemoryWriter{}, CursorSecret: []byte(strings.Repeat("s", 32)),
		Now: func() time.Time { return time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC) },
	})
	resolver := func(capability string) RouteSecurityResolver {
		return func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			if record.Capability != capability {
				t.Fatalf("resolver capability = %s, want %s", record.Capability, capability)
			}
			return RouteSecurityContext{
				Actor:       authz.Actor{ID: "66666666-6666-4666-8666-666666666666", Type: "service", TenantID: "11111111-1111-4111-8111-111111111111", Capabilities: []string{capability}, MembershipTenantIDs: []string{"11111111-1111-4111-8111-111111111111"}},
				TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: "11111111-1111-4111-8111-111111111111", ObjectTenantID: "11111111-1111-4111-8111-111111111111", WorkerSourceTenantID: "11111111-1111-4111-8111-111111111111"},
				Object:      authz.Object{ID: "55555555-5555-4555-8555-555555555555", Type: "import_parse_run", TenantID: "11111111-1111-4111-8111-111111111111", StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333", Exists: true},
			}, nil
		}
	}
	handler := NewWithOptions(buildinfo.Info{Service: "core", Version: "test"}, Options{
		Environment: api.EnvironmentLocal, Listener: api.ListenerInternal, ParseRunReader: service,
		ParseRunSampleRouteSecurityResolver:  resolver(authz.CapabilityImportParserMappingSampleRead),
		ParseRunHandoffRouteSecurityResolver: resolver(authz.CapabilityImportParserPublishHandoffRead),
	})
	paths := []string{
		"/v1/internal/imports/parse-runs/55555555-5555-4555-8555-555555555555/sample",
		"/v1/internal/imports/parse-runs/55555555-5555-4555-8555-555555555555/handoff",
	}
	for _, path := range paths {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set(api.RequestIDHeader, "77777777-7777-4777-8777-777777777777")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		assertProblem(t, response, http.StatusUpgradeRequired, "api.internal_version_unsupported")

		request = httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set(api.RequestIDHeader, "77777777-7777-4777-8777-777777777777")
		request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
		response = httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s response = %d %s", path, response.Code, response.Body.String())
		}
	}
}

func TestParseRunSampleHandoffRoutesAreHiddenFromPublicListener(t *testing.T) {
	handler := NewWithOptions(buildinfo.Info{Service: "core", Version: "test"}, Options{Environment: api.EnvironmentLocal, Listener: api.ListenerPublic})
	request := httptest.NewRequest(http.MethodGet, "/v1/internal/imports/parse-runs/55555555-5555-4555-8555-555555555555/sample", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusNotFound, "object.not_found")
}
