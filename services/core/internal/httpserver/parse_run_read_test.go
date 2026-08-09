package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/importparser"
)

type parseRunReadHTTPStore struct{}

func (parseRunReadHTTPStore) Summary(context.Context, importparser.ParseRunReadRequest, string) (importparser.ParseRunSummary, error) {
	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	return importparser.ParseRunSummary{
		ParseRunID: "55555555-5555-4555-8555-555555555555", UploadID: "44444444-4444-4444-8444-444444444444",
		UploadSHA256: "sha256:" + strings.Repeat("a", 64), ParserVersion: "v2-033-test.1", Version: 1,
		State: importparser.RunStateStaged, SourceFormat: importparser.SourceFormatCSV,
		ImportKind: importparser.ImportKindStockSheet, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func (parseRunReadHTTPStore) GuardSnapshot(context.Context, importparser.ParseRunReadRequest) (importparser.GuardSnapshot, error) {
	return importparser.GuardSnapshot{}, nil
}

func (parseRunReadHTTPStore) Rows(context.Context, importparser.ParseRunReadRequest, string, importparser.ParseRunRowsCursor, int, bool) ([]importparser.ParseRunReadRow, error) {
	return []importparser.ParseRunReadRow{}, nil
}

func (parseRunReadHTTPStore) SampleInput(context.Context, importparser.ParseRunReadRequest, string, int, audit.TxWriter, audit.Entry) (importparser.ParseRunSample, error) {
	return importparser.ParseRunSample{}, nil
}

func (parseRunReadHTTPStore) HandoffInput(context.Context, importparser.ParseRunReadRequest, string, int, audit.TxWriter, audit.Entry) (importparser.ParseRunHandoff, error) {
	return importparser.ParseRunHandoff{}, nil
}

func newParseRunReadHTTPHandler() http.Handler {
	service := importparser.NewParseRunReadService(importparser.ParseRunReadServiceConfig{
		Store: parseRunReadHTTPStore{}, AuditWriter: &audit.MemoryWriter{}, CursorSecret: []byte(strings.Repeat("s", 32)),
		Now: func() time.Time { return time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC) },
	})
	resolver := func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
		return RouteSecurityContext{
			Actor: authz.Actor{
				ID: "66666666-6666-4666-8666-666666666666", Type: "tenant_member", TenantID: "11111111-1111-4111-8111-111111111111",
				Capabilities: []string{authz.CapabilityImportParserParseRead}, MembershipTenantIDs: []string{"11111111-1111-4111-8111-111111111111"},
			},
			TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: "11111111-1111-4111-8111-111111111111", ObjectTenantID: "11111111-1111-4111-8111-111111111111"},
			Object: authz.Object{
				ID: "55555555-5555-4555-8555-555555555555", Type: "import_parse_run", TenantID: "11111111-1111-4111-8111-111111111111",
				StoreID: "22222222-2222-4222-8222-222222222222", OutletID: "33333333-3333-4333-8333-333333333333", Exists: true,
			},
		}, nil
	}
	return NewWithOptions(buildinfo.Info{Service: "core", Version: "test"}, Options{
		Environment: api.EnvironmentLocal, Listener: api.ListenerPublic, ParseRunReader: service, ParseRunRouteSecurityResolver: resolver,
	})
}

func TestParseRunSummaryRowsRoutesUseSharedSecurityAndHandlers(t *testing.T) {
	handler := newParseRunReadHTTPHandler()
	for _, path := range []string{
		"/v1/imports/parse-runs/55555555-5555-4555-8555-555555555555",
		"/v1/imports/parse-runs/55555555-5555-4555-8555-555555555555/rows",
	} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set(api.RequestIDHeader, "77777777-7777-4777-8777-777777777777")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s response = %d %s", path, response.Code, response.Body.String())
		}
	}
}

func TestParseRunRowsRouteAllowsFullSheetPaginationBudget(t *testing.T) {
	handler := newParseRunReadHTTPHandler()
	const path = "/v1/imports/parse-runs/55555555-5555-4555-8555-555555555555/rows?limit=99"
	for page := 1; page <= 64; page++ {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set(api.RequestIDHeader, "77777777-7777-4777-8777-777777777777")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("page %d response = %d %s", page, response.Code, response.Body.String())
		}
	}
}
