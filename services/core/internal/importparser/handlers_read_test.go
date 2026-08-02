package importparser

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/uploads"
)

type parseRunReadStoreStub struct {
	summary    ParseRunSummary
	rows       []ParseRunReadRow
	guards     GuardSnapshot
	err        error
	summaryErr error
	guardErr   error
	rowsErr    error
	requests   []ParseRunReadRequest
	lastAfter  ParseRunRowsCursor
	lastLimit  int
	lastRaw    bool
	rawCalls   int
	safeCalls  int
	guardCalls int
}

func (store *parseRunReadStoreStub) Summary(_ context.Context, request ParseRunReadRequest, _ string) (ParseRunSummary, error) {
	store.requests = append(store.requests, request)
	return store.summary, errors.Join(store.err, store.summaryErr)
}

func (store *parseRunReadStoreStub) GuardSnapshot(_ context.Context, request ParseRunReadRequest) (GuardSnapshot, error) {
	store.requests = append(store.requests, request)
	store.guardCalls++
	return store.guards, errors.Join(store.err, store.guardErr)
}

func (store *parseRunReadStoreStub) Rows(_ context.Context, request ParseRunReadRequest, _ string, after ParseRunRowsCursor, limit int, raw bool) ([]ParseRunReadRow, error) {
	store.requests = append(store.requests, request)
	store.lastAfter, store.lastLimit, store.lastRaw = after, limit, raw
	if raw {
		store.rawCalls++
	} else {
		store.safeCalls++
	}
	return append([]ParseRunReadRow(nil), store.rows...), errors.Join(store.err, store.rowsErr)
}

func (store *parseRunReadStoreStub) SampleInput(context.Context, ParseRunReadRequest, string, int, audit.TxWriter, audit.Entry) (ParseRunSample, error) {
	return ParseRunSample{}, store.err
}

func (store *parseRunReadStoreStub) HandoffInput(context.Context, ParseRunReadRequest, string, int, audit.TxWriter, audit.Entry) (ParseRunHandoff, error) {
	return ParseRunHandoff{}, store.err
}

func TestParseRunSummaryEveryStateIsSafe(t *testing.T) {
	for _, state := range RunStates() {
		t.Run(string(state), func(t *testing.T) {
			store := &parseRunReadStoreStub{summary: readSummary(state)}
			handler, audits := parseRunReadHarness(store, []string{authz.CapabilityImportParserParseRead})
			response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID, "")
			if response.Code != http.StatusOK {
				t.Fatalf("status/body = %d/%s", response.Code, response.Body.String())
			}
			body := response.Body.String()
			for _, forbidden := range []string{"raw_values", "started_by_actor", "storage", "signed_url", "filename"} {
				if strings.Contains(body, forbidden) {
					t.Fatalf("summary leaked %q: %s", forbidden, body)
				}
			}
			if !strings.Contains(body, `"state":"`+string(state)+`"`) || !strings.Contains(body, `"upload_sha256":"sha256:`) ||
				!strings.Contains(body, `"import_kind":"stock_sheet"`) || !strings.Contains(body, `"version":1`) {
				t.Fatalf("summary missing safe evidence: %s", body)
			}
			if len(audits.Entries) != 1 || audits.Entries[0].SafeDiff["import_kind"] != string(ImportKindStockSheet) {
				t.Fatalf("summary audits = %#v", audits.Entries)
			}
		})
	}
}

func TestParseRunSummaryAndRowsRejectMissingDurableVersion(t *testing.T) {
	store := &parseRunReadStoreStub{summary: readSummary(RunStateStaged)}
	store.summary.Version = 0
	handler, audits := parseRunReadHarness(store, []string{authz.CapabilityImportParserParseRead})
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID, ""); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("invalid summary version status/body = %d/%s", response.Code, response.Body.String())
	}
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows", ""); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("invalid rows version status/body = %d/%s", response.Code, response.Body.String())
	}
	if store.safeCalls != 0 || store.rawCalls != 0 || len(audits.Entries) != 0 {
		t.Fatalf("invalid durable version caused side effects: safe=%d raw=%d audits=%#v", store.safeCalls, store.rawCalls, audits.Entries)
	}
}

func TestParseRunReadsRejectInvalidImportKindBeforeRowsOrAudit(t *testing.T) {
	summary := readSummary(RunStateStaged)
	summary.ImportKind = "unknown"
	store := &parseRunReadStoreStub{summary: summary}
	handler, audits := parseRunReadHarness(store, []string{authz.CapabilityImportParserParseRead})
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID, ""); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("invalid summary kind status/body = %d/%s", response.Code, response.Body.String())
	}
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows", ""); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("invalid rows kind status/body = %d/%s", response.Code, response.Body.String())
	}
	if store.safeCalls != 0 || store.rawCalls != 0 || len(audits.Entries) != 0 {
		t.Fatalf("invalid kind caused side effects: safe=%d raw=%d audits=%#v", store.safeCalls, store.rawCalls, audits.Entries)
	}
}

func TestParseRunRowsDefaultOmitRawAndUseSignedBoundCursor(t *testing.T) {
	store := &parseRunReadStoreStub{
		summary: readSummary(RunStateStaged),
		rows: []ParseRunReadRow{
			readRow("66666666-6666-4666-8666-666666666661", 1, map[string]string{"Item": "secret-a"}),
			readRow("66666666-6666-4666-8666-666666666662", 2, map[string]string{"Item": "secret-b"}),
		},
	}
	handler, audits := parseRunReadHarness(store, []string{authz.CapabilityImportParserParseRead})
	first := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows?limit=1", "")
	if first.Code != http.StatusOK || store.safeCalls != 1 || store.rawCalls != 0 || store.lastLimit != 100 {
		t.Fatalf("first status/calls/limit = %d/%d/%d/%d: %s", first.Code, store.safeCalls, store.rawCalls, store.lastLimit, first.Body.String())
	}
	if bytes.Contains(first.Body.Bytes(), []byte("secret-a")) || bytes.Contains(first.Body.Bytes(), []byte(`"raw_values":`)) {
		t.Fatalf("default rows leaked raw evidence: %s", first.Body.String())
	}
	var body ParseRunRowsEnvelope
	if err := json.Unmarshal(first.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Data.Page.HasMore || body.Data.Page.NextCursor == "" || len(body.Data.Rows) != 1 {
		t.Fatalf("page = %#v", body.Data.Page)
	}
	if body.Data.ImportKind != ImportKindStockSheet {
		t.Fatalf("rows import kind = %q", body.Data.ImportKind)
	}

	store.rows = []ParseRunReadRow{readRow("66666666-6666-4666-8666-666666666662", 2, nil)}
	second := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows?limit=1&cursor="+body.Data.Page.NextCursor, "")
	if second.Code != http.StatusOK || store.lastAfter.StagedRowID != "66666666-6666-4666-8666-666666666661" {
		t.Fatalf("second status/cursor = %d/%#v: %s", second.Code, store.lastAfter, second.Body.String())
	}
	if len(audits.Entries) != 2 || audits.Entries[0].SafeDiff["include_raw"] != false ||
		audits.Entries[0].SafeDiff["import_kind"] != string(ImportKindStockSheet) {
		t.Fatalf("audits = %#v", audits.Entries)
	}

	tampered := body.Data.Page.NextCursor[:len(body.Data.Page.NextCursor)-1] + "x"
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows?cursor="+tampered, ""); response.Code != http.StatusBadRequest {
		t.Fatalf("tampered cursor status = %d: %s", response.Code, response.Body.String())
	}
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/88888888-8888-4888-8888-888888888888/rows?cursor="+body.Data.Page.NextCursor, ""); response.Code != http.StatusBadRequest {
		t.Fatalf("cross-run cursor status = %d: %s", response.Code, response.Body.String())
	}
}

func TestParseRunRowsRawRequiresCapabilityThenGuardAndFailsSupportClosed(t *testing.T) {
	store := &parseRunReadStoreStub{summary: readSummary(RunStateStaged), guards: GuardSnapshot{GuardParserEnabled: true, GuardSafeRawValuesEnabled: true}, rows: []ParseRunReadRow{readRow("66666666-6666-4666-8666-666666666661", 1, map[string]string{"Item": "Tea"})}}
	handler, _ := parseRunReadHarness(store, []string{authz.CapabilityImportParserParseRead})
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows?include_raw=true", ""); response.Code != http.StatusForbidden || store.guardCalls != 0 || store.rawCalls != 0 {
		t.Fatalf("missing capability status/guard/raw = %d/%d/%d: %s", response.Code, store.guardCalls, store.rawCalls, response.Body.String())
	}

	handler, _ = parseRunReadHarness(store, []string{authz.CapabilityImportParserParseRead, authz.CapabilityImportParserRawValuesRead})
	store.guards = GuardSnapshot{GuardParserEnabled: true}
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows?include_raw=true", ""); response.Code != http.StatusServiceUnavailable || store.rawCalls != 0 {
		t.Fatalf("disabled raw status/raw = %d/%d: %s", response.Code, store.rawCalls, response.Body.String())
	}

	store.guards[GuardSafeRawValuesEnabled] = true
	response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows?include_raw=true", "")
	if response.Code != http.StatusOK || store.rawCalls != 1 || !bytes.Contains(response.Body.Bytes(), []byte(`"raw_values":{"Item":"Tea"}`)) {
		t.Fatalf("authorized raw status/calls/body = %d/%d/%s", response.Code, store.rawCalls, response.Body.String())
	}

	supportHandler, _ := parseRunReadHarnessForActor(store, []string{authz.CapabilityImportParserParseRead, authz.CapabilityImportParserRawValuesRead}, "support")
	if response := serveParseRunRead(supportHandler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows?include_raw=true", ""); response.Code != http.StatusForbidden {
		t.Fatalf("support raw status = %d: %s", response.Code, response.Body.String())
	}
}

func TestParseRunRowsHideMissingWrongScopeAndNonStaged(t *testing.T) {
	store := &parseRunReadStoreStub{err: ErrParseRunReadNotFound}
	handler, _ := parseRunReadHarness(store, []string{authz.CapabilityImportParserParseRead})
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID, ""); response.Code != http.StatusNotFound || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"object.not_found"`)) {
		t.Fatalf("not found response = %d %s", response.Code, response.Body.String())
	}
	store.err, store.summary = nil, readSummary(RunStateParsing)
	if response := serveParseRunRead(handler, "/v1/imports/parse-runs/"+parseTestRunID+"/rows", ""); response.Code != http.StatusNotFound || store.safeCalls != 0 {
		t.Fatalf("non-staged response = %d %s", response.Code, response.Body.String())
	}
}

func parseRunReadHarness(store ParseRunReadStore, capabilities []string) (http.Handler, *audit.MemoryWriter) {
	return parseRunReadHarnessForActor(store, capabilities, "tenant_member")
}

func parseRunReadHarnessForActor(store ParseRunReadStore, capabilities []string, actorType string) (http.Handler, *audit.MemoryWriter) {
	audits := &audit.MemoryWriter{}
	service := NewParseRunReadService(ParseRunReadServiceConfig{
		Store: store, AuditWriter: audits, CursorSecret: []byte("0123456789abcdef0123456789abcdef"),
		Now: func() time.Time { return time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC) },
	})
	handlers := NewParseRunReadHTTPHandlers(ParseRunReadHTTPHandlerConfig{
		Service: service,
		ResolveRequest: func(*http.Request) (ParseRunReadRequest, error) {
			return ParseRunReadRequest{
				Scope:     uploads.Scope{TenantID: parseTestTenantID, StoreID: parseTestStoreID, OutletID: parseTestOutletID},
				ActorType: actorType, ActorID: parseTestActorID, RequestID: parseTestRequest, Capabilities: capabilities,
			}, nil
		},
	})
	router := chi.NewRouter()
	router.Get("/v1/imports/parse-runs/{parse_run_id}", handlers.Summary)
	router.Get("/v1/imports/parse-runs/{parse_run_id}/rows", handlers.Rows)
	return router, audits
}

func serveParseRunRead(handler http.Handler, target, _ string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, target, nil)
	request.Header.Set("X-Request-ID", parseTestRequest)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func readSummary(state RunState) ParseRunSummary {
	created := time.Date(2026, 7, 16, 11, 0, 0, 0, time.UTC)
	return ParseRunSummary{
		ParseRunID: parseTestRunID, UploadID: parseTestUploadID, UploadSHA256: "sha256:" + parseTestSHA256,
		ParserVersion: "v2-033-test.1", Version: 1, State: state, SourceFormat: SourceFormatCSV, ImportKind: ImportKindStockSheet,
		RowCountTotal: 2, RowCountStaged: 1, RowCountError: 1, CreatedAt: created, UpdatedAt: created,
	}
}

func readRow(id string, row int32, raw map[string]string) ParseRunReadRow {
	return ParseRunReadRow{
		StagedRowID: id, SourceSheetName: "csv", SourceRowNumber: row, SourceColumns: []string{"Item"},
		RawValues: raw, NormalizedValues: map[string]*string{"display_name": readStringPtr("Tea")},
		ParserErrors: []SafeParserError{{Code: "import_parser.invalid_metadata", FieldPath: "raw_values[0]"}},
		RowHash:      "sha256:" + strings.Repeat("a", 64), RowState: RowStateParserError,
	}
}

func readStringPtr(value string) *string { return &value }
