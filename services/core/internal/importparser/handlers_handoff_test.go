package importparser

import (
	"context"
	"encoding/json"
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

type parseRunDownstreamStoreStub struct {
	lineage      ParseRunDownstreamLineage
	sampleRows   []ParseRunSampleInput
	handoffRows  []ParseRunHandoffInput
	sampleLimit  int
	handoffLimit int
	auditEntries []audit.Entry
	err          error
}

func (store *parseRunDownstreamStoreStub) Summary(context.Context, ParseRunReadRequest, string) (ParseRunSummary, error) {
	return ParseRunSummary{}, store.err
}
func (store *parseRunDownstreamStoreStub) GuardSnapshot(context.Context, ParseRunReadRequest) (GuardSnapshot, error) {
	return nil, store.err
}
func (store *parseRunDownstreamStoreStub) Rows(context.Context, ParseRunReadRequest, string, ParseRunRowsCursor, int, bool) ([]ParseRunReadRow, error) {
	return nil, store.err
}
func (store *parseRunDownstreamStoreStub) SampleInput(_ context.Context, _ ParseRunReadRequest, _ string, limit int, _ audit.TxWriter, entry audit.Entry) (ParseRunSample, error) {
	store.sampleLimit = limit
	store.auditEntries = append(store.auditEntries, entry)
	if store.err != nil {
		return ParseRunSample{}, store.err
	}
	return buildScrubbedSample(store.lineage, append([]ParseRunSampleInput(nil), store.sampleRows...))
}
func (store *parseRunDownstreamStoreStub) HandoffInput(_ context.Context, _ ParseRunReadRequest, _ string, limit int, _ audit.TxWriter, entry audit.Entry) (ParseRunHandoff, error) {
	store.handoffLimit = limit
	store.auditEntries = append(store.auditEntries, entry)
	if store.err != nil {
		return ParseRunHandoff{}, store.err
	}
	return buildStagedHandoff(store.lineage, append([]ParseRunHandoffInput(nil), store.handoffRows...))
}

func TestParseRunSampleAndHandoffUseDistinctServicePurposeAndSafeResponses(t *testing.T) {
	store := downstreamStoreFixture()
	service := NewParseRunReadService(ParseRunReadServiceConfig{
		Store: store, AuditWriter: &audit.MemoryWriter{}, CursorSecret: []byte(strings.Repeat("s", 32)),
		Now: func() time.Time { return time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC) },
	})
	mapping := downstreamRequest(authz.CapabilityImportParserMappingSampleRead)
	sample, err := service.Sample(context.Background(), mapping, parseTestRunID)
	if err != nil || store.sampleLimit != DefaultParserLimits().MaxRows+1 {
		t.Fatalf("Sample error/limit = %v/%d", err, store.sampleLimit)
	}
	publish := downstreamRequest(authz.CapabilityImportParserPublishHandoffRead)
	handoff, err := service.Handoff(context.Background(), publish, parseTestRunID)
	if err != nil || store.handoffLimit != DefaultParserLimits().MaxRows+1 {
		t.Fatalf("Handoff error/limit = %v/%d", err, store.handoffLimit)
	}
	if len(store.auditEntries) != 2 || store.auditEntries[0].SafeDiff["purpose"] != "mapping_suggestions" || store.auditEntries[1].SafeDiff["purpose"] != "catalog_import_validation" {
		t.Fatalf("purpose audits = %#v", store.auditEntries)
	}
	encoded, _ := json.Marshal(struct {
		Sample  ParseRunSample  `json:"sample"`
		Handoff ParseRunHandoff `json:"handoff"`
	}{sample, handoff})
	for _, forbidden := range []string{"raw_values", "source_columns", "object_key", "signed_url", "filename", "approval", "apply", "publish", "tool", "formula", "image_reference", "unknown_authority"} {
		if strings.Contains(strings.ToLower(string(encoded)), forbidden) {
			t.Fatalf("downstream response leaked %q: %s", forbidden, encoded)
		}
	}
	if sample.SampleHash == "" || sample.InputSnapshotHash == "" || handoff.HandoffHash == "" || len(handoff.Rows) != 1 {
		t.Fatalf("downstream hashes/rows missing: %s", encoded)
	}
}

func TestParseRunSampleHandoffRejectWrongIdentityCapabilityAndCountMismatch(t *testing.T) {
	store := downstreamStoreFixture()
	service := NewParseRunReadService(ParseRunReadServiceConfig{Store: store, AuditWriter: &audit.MemoryWriter{}, CursorSecret: []byte(strings.Repeat("s", 32))})
	wrongCapability := downstreamRequest(authz.CapabilityImportParserMappingSampleRead)
	if _, err := service.Handoff(context.Background(), wrongCapability, parseTestRunID); err != ErrParseRunReadCapability {
		t.Fatalf("wrong handoff capability error = %v", err)
	}
	wrongActor := downstreamRequest(authz.CapabilityImportParserMappingSampleRead)
	wrongActor.ActorType = "tenant_member"
	if _, err := service.Sample(context.Background(), wrongActor, parseTestRunID); err != ErrParseRunReadCapability {
		t.Fatalf("wrong sample actor error = %v", err)
	}
	store.lineage.RowCountStaged = 2
	if _, err := service.Handoff(context.Background(), downstreamRequest(authz.CapabilityImportParserPublishHandoffRead), parseTestRunID); err != ErrParseRunHandoffIntegrity {
		t.Fatalf("count mismatch error = %v", err)
	}
	if len(store.auditEntries) != 1 {
		t.Fatalf("invalid authority should not reach store; entries = %#v", store.auditEntries)
	}
}

func TestParseRunSampleHandoffHTTPUsesStrictEnvelopes(t *testing.T) {
	store := downstreamStoreFixture()
	service := NewParseRunReadService(ParseRunReadServiceConfig{Store: store, AuditWriter: &audit.MemoryWriter{}, CursorSecret: []byte(strings.Repeat("s", 32))})
	capability := authz.CapabilityImportParserMappingSampleRead
	handlers := NewParseRunReadHTTPHandlers(ParseRunReadHTTPHandlerConfig{
		Service:        service,
		ResolveRequest: func(*http.Request) (ParseRunReadRequest, error) { return downstreamRequest(capability), nil },
	})
	router := chi.NewRouter()
	router.Get("/v1/internal/imports/parse-runs/{parse_run_id}/sample", handlers.Sample)
	router.Get("/v1/internal/imports/parse-runs/{parse_run_id}/handoff", handlers.Handoff)

	request := httptest.NewRequest(http.MethodGet, "/v1/internal/imports/parse-runs/"+parseTestRunID+"/sample", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" || !strings.Contains(response.Body.String(), `"sample_hash":"sha256:`) {
		t.Fatalf("sample response = %d %s", response.Code, response.Body.String())
	}
	capability = authz.CapabilityImportParserPublishHandoffRead
	request = httptest.NewRequest(http.MethodGet, "/v1/internal/imports/parse-runs/"+parseTestRunID+"/handoff", nil)
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"handoff_hash":"sha256:`) {
		t.Fatalf("handoff response = %d %s", response.Code, response.Body.String())
	}
}

func downstreamStoreFixture() *parseRunDownstreamStoreStub {
	rowHash := "sha256:" + strings.Repeat("a", 64)
	lineage := ParseRunDownstreamLineage{
		ParseRunID: parseTestRunID, UploadSHA256: "sha256:" + parseTestSHA256, ParserVersion: "v2-033-test.1",
		SourceFormat: SourceFormatCSV, ImportKind: ImportKindStockSheet, RowCountTotal: 1, RowCountStaged: 1, RowRefCount: 1,
	}
	return &parseRunDownstreamStoreStub{
		lineage: lineage,
		sampleRows: []ParseRunSampleInput{{
			StagedRowID: "66666666-6666-4666-8666-666666666661", SourceSheetName: "csv", SourceRowNumber: 2,
			SourceColumns: []string{"Item"}, NormalizedValues: map[string]*string{"display_name": readStringPtr("Tea"), "unknown_authority": readStringPtr("publish")},
			RowHash: rowHash, RowState: RowStateStaged,
		}},
		handoffRows: []ParseRunHandoffInput{{
			StagedRowID: "66666666-6666-4666-8666-666666666661", NormalizedValues: map[string]*string{"display_name": readStringPtr("Tea"), "unknown_authority": readStringPtr("publish")},
			RowHash: rowHash, RowState: RowStateStaged,
		}},
	}
}

func downstreamRequest(capability string) ParseRunReadRequest {
	return ParseRunReadRequest{
		Scope:     uploads.Scope{TenantID: parseTestTenantID, StoreID: parseTestStoreID, OutletID: parseTestOutletID},
		ActorType: "service", ActorID: parseTestActorID, RequestID: parseTestRequest, Capabilities: []string{capability},
	}
}
