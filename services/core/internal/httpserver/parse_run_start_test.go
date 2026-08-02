package httpserver

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/uploads"
)

const (
	parseRouteTenant  = "11111111-1111-4111-8111-111111111111"
	parseRouteStoreID = "22222222-2222-4222-8222-222222222222"
	parseRouteOutlet  = "33333333-3333-4333-8333-333333333333"
	parseRouteUpload  = "44444444-4444-4444-8444-444444444444"
	parseRouteRun     = "55555555-5555-4555-8555-555555555555"
	parseRouteActor   = "66666666-6666-4666-8666-666666666666"
)

type parseRouteReadiness struct{ calls int }

func (reader *parseRouteReadiness) ReadyForParse(_ context.Context, _ uploads.UploadRequestContext, uploadID string) (uploads.StockSheetReadiness, error) {
	reader.calls++
	return uploads.StockSheetReadiness{
		Scope:    uploads.Scope{TenantID: parseRouteTenant, StoreID: parseRouteStoreID, OutletID: parseRouteOutlet},
		UploadID: uploadID, Kind: uploads.KindStockSheet, State: uploads.StateReady,
		ContentSHA256:       "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		DetectedContentType: "text/csv", FinalSizeBytes: 128, ReadyAt: time.Date(2026, 7, 16, 11, 0, 0, 0, time.UTC),
	}, nil
}

type parseRouteStore struct {
	mu      sync.Mutex
	created int
	queued  int
	audited int
	idem    idempotency.Store
}

func (store *parseRouteStore) WithParseRunTenant(ctx context.Context, _ uploads.UploadRequestContext, fn func(context.Context, importparser.ParseRunStartTransaction) error) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	tx := &parseRouteTx{store: store}
	if err := fn(ctx, tx); err != nil {
		return err
	}
	store.created += tx.created
	store.queued += tx.queued
	store.audited += tx.audited
	return idempotency.CommitStoredResponseCompletion(ctx)
}

type parseRouteTx struct {
	store   *parseRouteStore
	created int
	queued  int
	audited int
}

func (*parseRouteTx) GuardSnapshot(context.Context, uploads.Scope) (importparser.GuardSnapshot, error) {
	return importparser.GuardSnapshot{importparser.GuardParserEnabled: true}, nil
}
func (tx *parseRouteTx) CreateParseRun(_ context.Context, record importparser.ParseRunRecord) (importparser.ParseRunCreated, error) {
	tx.created++
	return importparser.ParseRunCreated{ImportKind: record.ImportKind, Version: 1}, nil
}
func (tx *parseRouteTx) EnqueueParseRun(context.Context, importparser.ParseRunJob) error {
	tx.queued++
	return nil
}
func (tx *parseRouteTx) WriteAudit(context.Context, audit.Entry) error { tx.audited++; return nil }
func (tx *parseRouteTx) CompleteStoredResponse(ctx context.Context, completion idempotency.StoredResponseCompletion) error {
	return tx.store.idem.Complete(ctx, completion.TenantID, completion.Scope, completion.Key, completion.ResponseStatus, completion.ResponseBody)
}

func TestParseRunCreateRouteRequiresCapabilityBeforeIdempotency(t *testing.T) {
	readiness := &parseRouteReadiness{}
	store := &parseRouteStore{}
	handler := newParseRunRouteTestHandler(t, readiness, store, false)
	response := serveParseRunCreate(handler, "route-capability-key", parseRunRouteBody(parseRouteUpload))
	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403: %s", response.Code, response.Body.String())
	}
	if readiness.calls != 0 || store.created != 0 || store.queued != 0 {
		t.Fatalf("denied request reached parse start: readiness/create/queue=%d/%d/%d", readiness.calls, store.created, store.queued)
	}
}

func TestParseRunCreateRouteRequiresIdempotencyKey(t *testing.T) {
	readiness := &parseRouteReadiness{}
	store := &parseRouteStore{}
	handler := newParseRunRouteTestHandler(t, readiness, store, true)
	response := serveParseRunCreate(handler, "", parseRunRouteBody(parseRouteUpload))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", response.Code, response.Body.String())
	}
	if readiness.calls != 0 || store.created != 0 || store.queued != 0 {
		t.Fatalf("missing-key request reached parse start: readiness/create/queue=%d/%d/%d", readiness.calls, store.created, store.queued)
	}
}

func TestParseRunCreateRouteCreatesAuditsAndEnqueuesOnce(t *testing.T) {
	readiness := &parseRouteReadiness{}
	store := &parseRouteStore{}
	handler := newParseRunRouteTestHandler(t, readiness, store, true)
	response := serveParseRunCreate(handler, "route-success-key", parseRunRouteBody(parseRouteUpload))
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", response.Code, response.Body.String())
	}
	if readiness.calls != 1 || store.created != 1 || store.queued != 1 || store.audited != 1 {
		t.Fatalf("readiness/create/queue/audit=%d/%d/%d/%d", readiness.calls, store.created, store.queued, store.audited)
	}
}

func newParseRunRouteTestHandler(t *testing.T, readiness *parseRouteReadiness, store *parseRouteStore, allowCapability bool) http.Handler {
	t.Helper()
	idem := idempotency.NewMemoryStore()
	store.idem = idem
	starter := importparser.NewParseRunStarter(importparser.ParseRunStarterConfig{
		Readiness: readiness, Store: store, ParserVersion: "v2-033-test.1",
		NewParseRunID: func() string { return parseRouteRun },
		Now:           func() time.Time { return time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC) },
	})
	resolver := func(_ *http.Request, _ api.RouteRecord) (RouteSecurityContext, error) {
		capabilities := []string{}
		if allowCapability {
			capabilities = []string{authz.CapabilityImportParserParseStart}
		}
		return RouteSecurityContext{
			Actor:       authz.Actor{ID: parseRouteActor, Type: "tenant_operator", TenantID: parseRouteTenant, Capabilities: capabilities, MembershipTenantIDs: []string{parseRouteTenant}},
			TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: parseRouteTenant, ObjectTenantID: parseRouteTenant},
			Object:      authz.Object{ID: "createImportParseRun", Type: "import_parse_run_scope", TenantID: parseRouteTenant, StoreID: parseRouteStoreID, OutletID: parseRouteOutlet, Exists: true},
		}, nil
	}
	return NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentLocal, Listener: api.ListenerPublic,
		IdempotencyStore: idem, IdempotencyAuditWriter: &audit.MemoryWriter{},
		ParseRunStarter: starter, ParseRunRouteSecurityResolver: resolver,
	})
}

func serveParseRunCreate(handler http.Handler, key string, body []byte) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/v1/imports/parse-runs", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(api.RequestIDHeader, "77777777-7777-4777-8777-777777777777")
	if key != "" {
		request.Header.Set(idempotency.Header, key)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func parseRunRouteBody(uploadID string) []byte {
	return []byte(`{"upload_id":"` + uploadID + `","store_id":"` + parseRouteStoreID + `","outlet_id":"` + parseRouteOutlet + `"}`)
}
