package catalogimport

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/tenantscope"
)

func TestCatalogImportHTTPAuthorizationMalformedAndCrossTenantBeforeService(t *testing.T) {
	fixture := newCatalogImportHTTPFixture()
	validBody := `{"import_run_id":"44444444-4444-4444-8444-444444444444","parse_run_id":"55555555-5555-4555-8555-555555555555","parse_run_version":1,"stock_mutation_mode":"catalog_only"}`

	fixture.request.Actor.Capabilities = nil
	response := httptest.NewRecorder()
	fixture.handlers.CreateRun(response, httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(validBody)))
	assertCatalogImportHTTPProblem(t, response, http.StatusForbidden, "auth.capability_denied")
	if fixture.service.createCalls != 0 {
		t.Fatalf("capability denial reached service: calls=%d", fixture.service.createCalls)
	}

	fixture.request.Actor.Capabilities = []string{string(CapabilityRunCreate)}
	response = httptest.NewRecorder()
	malformed := strings.TrimSuffix(validBody, "}") + `,"unknown":"secret"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(malformed))
	request.Header.Set(idempotency.Header, "catalog-http-malformed-1")
	fixture.handlers.CreateRun(response, request)
	assertCatalogImportHTTPProblem(t, response, http.StatusBadRequest, "request.validation_failed")
	if fixture.service.createCalls != 0 || bytes.Contains(response.Body.Bytes(), []byte("secret")) {
		t.Fatalf("malformed request reached service or leaked body: calls=%d body=%s", fixture.service.createCalls, response.Body.String())
	}

	fixture.request.Actor.TenantID = "99999999-9999-4999-8999-999999999999"
	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(validBody))
	request.Header.Set(idempotency.Header, "catalog-http-cross-tenant-1")
	fixture.handlers.CreateRun(response, request)
	assertCatalogImportHTTPProblem(t, response, http.StatusNotFound, "object.not_found")
	if fixture.service.createCalls != 0 {
		t.Fatalf("cross-tenant request reached service: calls=%d", fixture.service.createCalls)
	}
}

func TestCatalogImportHTTPIdempotencyReplayConflictAndSafeUnknownMapping(t *testing.T) {
	fixture := newCatalogImportHTTPFixture()
	fixture.request.Actor.Capabilities = []string{string(CapabilityRunCreate)}
	body := `{"import_run_id":"44444444-4444-4444-8444-444444444444","parse_run_id":"55555555-5555-4555-8555-555555555555","parse_run_version":1,"stock_mutation_mode":"catalog_only"}`

	response := httptest.NewRecorder()
	fixture.handlers.CreateRun(response, httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(body)))
	assertCatalogImportHTTPProblem(t, response, http.StatusBadRequest, "idempotency.key_missing")
	if fixture.service.createCalls != 0 {
		t.Fatalf("missing idempotency key reached service: calls=%d", fixture.service.createCalls)
	}

	request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(body))
	request.Header.Set(idempotency.Header, "catalog-http-reuse-1")
	response = httptest.NewRecorder()
	fixture.handlers.CreateRun(response, request)
	if response.Code != http.StatusCreated || fixture.service.createCalls != 1 || fixture.service.createKey != "catalog-http-reuse-1" {
		t.Fatalf("first create response=%d calls=%d key=%q body=%s", response.Code, fixture.service.createCalls, fixture.service.createKey, response.Body.String())
	}

	fixture.service.createErr = idempotency.ErrWrongRequestHash
	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(body))
	request.Header.Set(idempotency.Header, "catalog-http-reuse-1")
	fixture.handlers.CreateRun(response, request)
	assertCatalogImportHTTPProblem(t, response, http.StatusConflict, "idempotency.key_reuse")

	fixture.service.createErr = errors.New("raw-secret actor=actor-1 source=operator")
	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(body))
	request.Header.Set(idempotency.Header, "catalog-http-unknown-1")
	fixture.handlers.CreateRun(response, request)
	assertCatalogImportHTTPProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	if bytes.Contains(response.Body.Bytes(), []byte("raw-secret")) || bytes.Contains(response.Body.Bytes(), []byte("actor-1")) {
		t.Fatalf("unknown service error leaked source/actor material: %s", response.Body.String())
	}
}

func TestCatalogImportHTTPCreateReplayProjectsHeadersAndStableEnvelope(t *testing.T) {
	fixture := newCatalogImportHTTPFixture()
	fixture.request.Actor.Capabilities = []string{string(CapabilityRunCreate)}
	body := `{"import_run_id":"44444444-4444-4444-8444-444444444444","parse_run_id":"55555555-5555-4555-8555-555555555555","parse_run_version":1,"stock_mutation_mode":"catalog_only"}`

	firstRequest := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(body))
	firstRequest.Header.Set(idempotency.Header, "catalog-http-replay-1")
	first := httptest.NewRecorder()
	fixture.handlers.CreateRun(first, firstRequest)
	if first.Code != http.StatusCreated || first.Header().Get("Idempotency-Replayed") != "" || first.Header().Get("X-Zapna-Idempotency-Replayed") != "" {
		t.Fatalf("first response status=%d replay headers=%q/%q body=%s", first.Code, first.Header().Get("Idempotency-Replayed"), first.Header().Get("X-Zapna-Idempotency-Replayed"), first.Body.String())
	}
	if !bytes.Contains(first.Body.Bytes(), []byte(`"data"`)) || !bytes.Contains(first.Body.Bytes(), []byte(`"meta"`)) || bytes.Contains(first.Body.Bytes(), []byte(`"ImportRunID"`)) {
		t.Fatalf("first response is not the public lowercase envelope: %s", first.Body.String())
	}

	fixture.service.createReplay = true
	secondRequest := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(body))
	secondRequest.Header.Set(idempotency.Header, "catalog-http-replay-1")
	second := httptest.NewRecorder()
	fixture.handlers.CreateRun(second, secondRequest)
	if second.Code != http.StatusCreated || second.Header().Get("Idempotency-Replayed") != "true" || second.Header().Get("X-Zapna-Idempotency-Replayed") != "true" {
		t.Fatalf("replay response status=%d replay headers=%q/%q body=%s", second.Code, second.Header().Get("Idempotency-Replayed"), second.Header().Get("X-Zapna-Idempotency-Replayed"), second.Body.String())
	}
	if !bytes.Equal(first.Body.Bytes(), second.Body.Bytes()) {
		t.Fatalf("replay body changed: first=%s second=%s", first.Body.String(), second.Body.String())
	}
}

func TestCatalogImportHTTPValidatePathVersionStaleAndScopedDecision(t *testing.T) {
	fixture := newCatalogImportHTTPFixture()
	fixture.request.Actor.Capabilities = []string{string(CapabilityValidate)}
	body := `{"expected_run_version":1,"parse_run_id":"55555555-5555-4555-8555-555555555555","parse_run_version":1,"stock_mutation_mode":"catalog_only","rows":[]}`

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs/not-a-uuid/validate", bytes.NewBufferString(body))
	request.Header.Set(idempotency.Header, "catalog-http-validate-1")
	request = withCatalogImportHTTPURLParam(request, "import_run_id", "not-a-uuid")
	fixture.handlers.ValidateRun(response, request)
	assertCatalogImportHTTPProblem(t, response, http.StatusBadRequest, "request.validation_failed")
	if fixture.service.validateCalls != 0 {
		t.Fatalf("invalid path reached validate service: calls=%d", fixture.service.validateCalls)
	}

	validRunID := "44444444-4444-4444-8444-444444444444"
	fixture.request.Actor.Capabilities = []string{string(CapabilityDecisionWrite)}
	decisionBody := `{"import_run_id":"44444444-4444-4444-8444-444444444444","staged_row_id":"66666666-6666-4666-8666-666666666666","expected_run_version":2,"expected_row_version":1,"decision":"accept"}`
	fixture.service.coordinate = ScopedDecisionCoordinate{DecisionID: "77777777-7777-4777-8777-777777777777", ImportRunID: validRunID, StagedRowID: "66666666-6666-4666-8666-666666666666"}
	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/v1/catalog-import/rows/88888888-8888-4888-8888-888888888888", bytes.NewBufferString(decisionBody))
	request.Header.Set(idempotency.Header, "catalog-http-decision-1")
	request = withCatalogImportHTTPURLParam(request, "decision_id", "88888888-8888-4888-8888-888888888888")
	fixture.handlers.Decide(response, request)
	assertCatalogImportHTTPProblem(t, response, http.StatusNotFound, "object.not_found")
	if fixture.service.decisionCalls != 0 {
		t.Fatalf("mismatched scoped decision reached product service: calls=%d", fixture.service.decisionCalls)
	}

	problem, err := NewProblem(ProblemPreviewStale, ProblemFieldPreview, ProblemReasonPreviewStale)
	if err != nil {
		t.Fatal(err)
	}
	if got := catalogImportProblemCode(problem); got != "catalog_import.preview_stale" {
		t.Fatalf("stale product problem mapped to %q", got)
	}
}

func TestCatalogImportHTTPProtectedRouteDenialPrecedesIdempotency(t *testing.T) {
	fixture := newCatalogImportHTTPFixture()
	fixture.request.Actor.Capabilities = []string{string(CapabilityApprove)}
	runID := "44444444-4444-4444-8444-444444444444"
	request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs/"+runID+"/approve", bytes.NewBufferString(`{"expected_run_version":2}`))
	request.Header.Set(idempotency.Header, "catalog-http-approve-1")
	request = withCatalogImportHTTPURLParam(request, "import_run_id", runID)
	response := httptest.NewRecorder()
	fixture.handlers.Approve(response, request)
	assertCatalogImportHTTPProblem(t, response, http.StatusServiceUnavailable, authstepup.CodeStepUpUnavailable)
	if fixture.service.approveCalls != 0 {
		t.Fatalf("step-up denial reached approval service: calls=%d", fixture.service.approveCalls)
	}
}

func TestCatalogImportHTTPBodyLimitCarriesGoldenWorkbookValidationPayload(t *testing.T) {
	body := `{"blob":"` + strings.Repeat("a", 4<<20) + `"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs/run/validate", strings.NewReader(body))
	response := httptest.NewRecorder()
	var decoded struct {
		Blob string `json:"blob"`
	}
	if !decodeCatalogImportBody(response, "catalog-import-large-validation", request, &decoded) {
		t.Fatalf("golden workbook validation body rejected: status=%d body=%s", response.Code, response.Body.String())
	}
	if len(decoded.Blob) != 4<<20 {
		t.Fatalf("decoded validation bytes = %d, want %d", len(decoded.Blob), 4<<20)
	}
}

func TestCatalogImportHTTPMalformedSealedResultFailsClosed(t *testing.T) {
	response := httptest.NewRecorder()
	writeSealedCatalogImportResult(response, "catalog-http-sealed-1", SealedApplyResult{}, catalogImportReplayApply, api.ResponseMeta{APIVersion: "v1", SchemaVersion: "1.0.0"})
	assertCatalogImportHTTPProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
}

func TestCatalogImportHTTPReadRunPublishesServerIssuedActionCoordinates(t *testing.T) {
	fixture := newCatalogImportHTTPFixture()
	fixture.request.Actor.Capabilities = []string{string(CapabilityRunRead)}
	runID := "44444444-4444-4444-8444-444444444444"
	fixture.service.runDetail = ImportRunDetail{
		ImportRunID: runID,
		State:       ImportRunApproved,
		Version:     7,
		ActionCoordinates: &CatalogImportActionCoordinates{
			Apply: &CatalogImportApplyRequest{
				ApplyLedgerID:        "77777777-7777-4777-8777-777777777777",
				ExpectedRunVersion:   7,
				ExpectedApplyVersion: 3,
				PreviewHash:          "preview-hash",
			},
		},
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/catalog-import/runs/"+runID, nil)
	request = withCatalogImportHTTPURLParam(request, "import_run_id", runID)
	response := httptest.NewRecorder()
	fixture.handlers.ReadRun(response, request)
	if response.Code != http.StatusOK || fixture.service.readRunCalls != 1 {
		t.Fatalf("read response=%d calls=%d body=%s", response.Code, fixture.service.readRunCalls, response.Body.String())
	}
	for _, expected := range []string{"\"action_coordinates\"", "\"apply_ledger_id\":\"77777777-7777-4777-8777-777777777777\"", "\"expected_run_version\":7"} {
		if !bytes.Contains(response.Body.Bytes(), []byte(expected)) {
			t.Fatalf("read response missing %s: %s", expected, response.Body.String())
		}
	}
}

func TestCatalogImportHTTPReadRowActionCoordinateUsesScopedDecisionCapability(t *testing.T) {
	fixture := newCatalogImportHTTPFixture()
	fixture.request.Actor.Capabilities = []string{string(CapabilityDecisionWrite)}
	runID := "44444444-4444-4444-8444-444444444444"
	rowID := "66666666-6666-4666-8666-666666666666"
	fixture.service.rowCoordinate = RowActionCoordinate{
		DecisionID: "77777777-7777-4777-8777-777777777777", ImportRunID: runID, StagedRowID: rowID,
		RunVersion: 4, DecisionVersion: 2,
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/catalog-import/runs/"+runID+"/rows/"+rowID+"/action-coordinate", nil)
	request = withCatalogImportHTTPURLParam(request, "import_run_id", runID)
	request = withCatalogImportHTTPURLParam(request, "staged_row_id", rowID)
	response := httptest.NewRecorder()
	fixture.handlers.ReadRowActionCoordinate(response, request)
	if response.Code != http.StatusOK || fixture.service.rowCoordinateCalls != 1 {
		t.Fatalf("coordinate response=%d calls=%d body=%s", response.Code, fixture.service.rowCoordinateCalls, response.Body.String())
	}
	for _, expected := range []string{"\"decision_id\":\"77777777-7777-4777-8777-777777777777\"", "\"run_version\":4", "\"decision_version\":2"} {
		if !bytes.Contains(response.Body.Bytes(), []byte(expected)) {
			t.Fatalf("coordinate response missing %s: %s", expected, response.Body.String())
		}
	}

	fixture.request.Actor.Capabilities = nil
	response = httptest.NewRecorder()
	fixture.handlers.ReadRowActionCoordinate(response, request)
	assertCatalogImportHTTPProblem(t, response, http.StatusForbidden, "auth.capability_denied")
	if fixture.service.rowCoordinateCalls != 1 {
		t.Fatalf("unauthorized coordinate reached service: calls=%d", fixture.service.rowCoordinateCalls)
	}
}

func TestCatalogImportHTTPReviewBatchUsesOneScopedMutation(t *testing.T) {
	const (
		runID       = "44444444-4444-4444-8444-444444444444"
		stagedRowID = "88888888-8888-4888-8888-888888888888"
	)
	fixture := newCatalogImportHTTPFixture()
	fixture.request.Actor.Capabilities = []string{string(CapabilityDecisionWrite)}
	fixture.service.reviewResult = ReviewBatchResult{
		AcceptedCount: 1, RejectedCount: 2, RunVersion: 4,
		DecisionSetHash: validHash(), IdentityBindingSetHash: validHash(),
	}
	selections := identitySelectionsBody{
		BindingRowID: stagedRowID,
		Category: catalogEntityRequestBody{
			Disposition: catalog.CatalogIdentityExisting, SelectedID: "99999999-9999-4999-8999-999999999999",
			RenameIntent: catalog.CatalogRenamePreserve,
		},
		Product: catalogEntityRequestBody{
			Disposition: catalog.CatalogIdentityExisting, SelectedID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			RenameIntent: catalog.CatalogRenamePreserve,
		},
		Listing: catalogEntityRequestBody{
			Disposition: catalog.CatalogIdentityExisting, SelectedID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			ExpectedVersion: 2, RenameIntent: catalog.CatalogRenameNotApplicable,
		},
		Stock: catalogEntityRequestBody{
			Disposition: catalog.CatalogIdentityExisting, SelectedID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
			ExpectedVersion: 3, RenameIntent: catalog.CatalogRenameNotApplicable,
		},
	}
	body, err := json.Marshal(reviewBatchBody{
		ExpectedRunVersion: 2, ExpectedPreviewHash: validHash(), RejectUnlisted: true,
		AcceptedRows: []reviewBatchAcceptedRowBody{{
			StagedRowID: stagedRowID, ExpectedRowVersion: 1,
			ApprovedCandidate: NormalizedCandidate{Fields: map[CandidateField]string{
				CandidateFieldProductName: "Chai",
			}},
			IdentitySelection: selections,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs/"+runID+"/review-batches", bytes.NewReader(body))
	request.Header.Set(idempotency.Header, "catalog-review-batch-1")
	request = withCatalogImportHTTPURLParam(request, "import_run_id", runID)
	response := httptest.NewRecorder()

	fixture.handlers.ReviewBatch(response, request)

	if response.Code != http.StatusOK || fixture.service.reviewCalls != 1 {
		t.Fatalf("ReviewBatch() response=%d body=%s calls=%d", response.Code, response.Body.String(), fixture.service.reviewCalls)
	}
	if fixture.service.reviewCommand.ImportRunID != runID ||
		fixture.service.reviewCommand.IdempotencyKey != "catalog-review-batch-1" ||
		len(fixture.service.reviewCommand.AcceptedRows) != 1 {
		t.Fatalf("ReviewBatch() command = %#v", fixture.service.reviewCommand)
	}
	if !bytes.Contains(response.Body.Bytes(), []byte(`"accepted_count":1`)) ||
		!bytes.Contains(response.Body.Bytes(), []byte(`"rejected_count":2`)) {
		t.Fatalf("ReviewBatch() body = %s", response.Body.String())
	}
}

func TestCatalogImportHTTPValidationDiagnosticIsAllowlistedAndValueFree(t *testing.T) {
	response := httptest.NewRecorder()
	writeCatalogImportError(response, "request-validation-1", invalidDomainValue("accepted_rows", "duplicate_staged_row"))
	body := response.Body.String()
	if response.Code != http.StatusBadRequest ||
		!strings.Contains(body, `"code":"request.validation_failed"`) ||
		!strings.Contains(body, `"field":"accepted_rows"`) ||
		!strings.Contains(body, `"reason_code":"duplicate_staged_row"`) {
		t.Fatalf("safe validation problem = %d %s", response.Code, body)
	}
	if strings.Contains(body, "rejected-workbook-value") {
		t.Fatalf("safe validation problem leaked a rejected value: %s", body)
	}

	response = httptest.NewRecorder()
	writeCatalogImportError(response, "request-validation-2", ValidationError{
		Field: "rejected-workbook-value", ReasonCode: "duplicate_staged_row",
	})
	if strings.Contains(response.Body.String(), "rejected-workbook-value") ||
		strings.Contains(response.Body.String(), `"field"`) ||
		strings.Contains(response.Body.String(), `"reason_code"`) {
		t.Fatalf("unknown validation diagnostic leaked into problem: %s", response.Body.String())
	}
}

func TestCatalogImportHTTPSealedApplyAndRepairUseStableEnvelopeBytes(t *testing.T) {
	meta := api.ResponseMeta{RequestID: "catalog-http-envelope-1", ServedAt: "2026-08-03T00:00:00.000Z", APIVersion: "v1", SchemaVersion: "1.0.0"}
	raw, err := NewSealedApplyResult(http.StatusOK, []byte(`{"import_run_id":"44444444-4444-4444-8444-444444444444","state":"applied"}`))
	if err != nil {
		t.Fatal(err)
	}
	first := httptest.NewRecorder()
	writeSealedCatalogImportResult(first, meta.RequestID, raw, catalogImportReplayApply, meta)
	if first.Code != http.StatusOK || !bytes.Contains(first.Body.Bytes(), []byte(`"data"`)) || !bytes.Contains(first.Body.Bytes(), []byte(`"meta"`)) || bytes.Contains(first.Body.Bytes(), []byte(`"ImportRunID"`)) {
		t.Fatalf("apply envelope status/body=%d/%s", first.Code, first.Body.String())
	}
	sealed, err := NewSealedApplyResult(http.StatusOK, first.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	second := httptest.NewRecorder()
	writeSealedCatalogImportResult(second, "catalog-http-envelope-replay", sealed, catalogImportReplayRepair, api.ResponseMeta{RequestID: "catalog-http-envelope-replay", APIVersion: "v1", SchemaVersion: "1.0.0"})
	if !bytes.Equal(first.Body.Bytes(), second.Body.Bytes()) {
		t.Fatalf("sealed replay envelope changed: first=%s second=%s", first.Body.String(), second.Body.String())
	}
}

func TestCatalogImportHTTPReplayHeadersCoverEveryMutation(t *testing.T) {
	const (
		runID       = "44444444-4444-4444-8444-444444444444"
		parseRunID  = "55555555-5555-4555-8555-555555555555"
		stagedRowID = "66666666-6666-4666-8666-666666666666"
		decisionID  = "77777777-7777-4777-8777-777777777777"
		applyLedger = "88888888-8888-4888-8888-888888888888"
		recoveryID  = "99999999-9999-4999-8999-999999999999"
	)
	tests := []struct {
		name       string
		capability Capability
		actionKey  string
		invoke     func(*catalogImportHTTPFixture, string, string)
	}{
		{
			name: "create", capability: CapabilityRunCreate, invoke: func(fixture *catalogImportHTTPFixture, key, _ string) {
				body := `{"import_run_id":"` + runID + `","parse_run_id":"` + parseRunID + `","parse_run_version":1,"stock_mutation_mode":"catalog_only"}`
				request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs", bytes.NewBufferString(body))
				request.Header.Set(idempotency.Header, key)
				response := httptest.NewRecorder()
				fixture.handlers.CreateRun(response, request)
				fixture.lastResponse = response
			},
		},
		{
			name: "validate", capability: CapabilityValidate, invoke: func(fixture *catalogImportHTTPFixture, key, _ string) {
				body := `{"expected_run_version":1,"parse_run_id":"` + parseRunID + `","parse_run_version":1,"stock_mutation_mode":"catalog_only","rows":[]}`
				request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs/"+runID+"/validate", bytes.NewBufferString(body))
				request.Header.Set(idempotency.Header, key)
				request = withCatalogImportHTTPURLParam(request, "import_run_id", runID)
				response := httptest.NewRecorder()
				fixture.handlers.ValidateRun(response, request)
				fixture.lastResponse = response
			},
		},
		{
			name: "decision", capability: CapabilityDecisionWrite, invoke: func(fixture *catalogImportHTTPFixture, key, _ string) {
				fixture.service.coordinate = ScopedDecisionCoordinate{DecisionID: decisionID, ImportRunID: runID, StagedRowID: stagedRowID}
				body := `{"import_run_id":"` + runID + `","staged_row_id":"` + stagedRowID + `","expected_run_version":2,"expected_row_version":1,"decision":"accept"}`
				request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/rows/"+decisionID, bytes.NewBufferString(body))
				request.Header.Set(idempotency.Header, key)
				request = withCatalogImportHTTPURLParam(request, "decision_id", decisionID)
				response := httptest.NewRecorder()
				fixture.handlers.Decide(response, request)
				fixture.lastResponse = response
			},
		},
		{
			name: "identity binding", capability: CapabilityDecisionWrite, invoke: func(fixture *catalogImportHTTPFixture, key, _ string) {
				fixture.service.coordinate = ScopedDecisionCoordinate{DecisionID: decisionID, ImportRunID: runID, StagedRowID: stagedRowID}
				body := `{"import_run_id":"` + runID + `","expected_run_version":2,"expected_row_version":1,"selections":{"binding_row_id":"` + stagedRowID + `","category":{},"product":{},"listing":{},"stock":{}}}`
				request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/rows/"+decisionID+"/identity-binding", bytes.NewBufferString(body))
				request.Header.Set(idempotency.Header, key)
				request = withCatalogImportHTTPURLParam(request, "decision_id", decisionID)
				response := httptest.NewRecorder()
				fixture.handlers.BindIdentity(response, request)
				fixture.lastResponse = response
			},
		},
		{
			name: "approve", capability: CapabilityApprove, actionKey: authstepup.StepUpActionCatalogImportApprove, invoke: func(fixture *catalogImportHTTPFixture, key, token string) {
				body := `{"expected_run_version":2,"expected_preview_hash":"` + validHash() + `","approval_evidence_ref":"approval:test"}`
				request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs/"+runID+"/approve", bytes.NewBufferString(body))
				request.Header.Set(idempotency.Header, key)
				request.Header.Set(authstepup.StepUpTokenHeader, token)
				request = withCatalogImportHTTPURLParam(request, "import_run_id", runID)
				response := httptest.NewRecorder()
				fixture.handlers.Approve(response, request)
				fixture.lastResponse = response
			},
		},
		{
			name: "apply", capability: CapabilityApply, actionKey: authstepup.StepUpActionCatalogImportApply, invoke: func(fixture *catalogImportHTTPFixture, key, token string) {
				body, err := json.Marshal(applyBody{ApplyLedgerID: applyLedger, ExpectedRunVersion: 2, ExpectedApplyVersion: 1, PreviewHash: validHash(), ApprovedRowsHash: validHash(), ApprovedDecisionSetHash: validHash(), CatalogPublishRowsHash: validHash(), ApprovalEvidenceHash: validHash(), ProvenanceHash: validHash(), IdentityBindingSetHash: validHash()})
				if err != nil {
					panic(err)
				}
				request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs/"+runID+"/apply", bytes.NewReader(body))
				request.Header.Set(idempotency.Header, key)
				request.Header.Set(authstepup.StepUpTokenHeader, token)
				request = withCatalogImportHTTPURLParam(request, "import_run_id", runID)
				response := httptest.NewRecorder()
				fixture.handlers.Apply(response, request)
				fixture.lastResponse = response
			},
		},
		{
			name: "repair", capability: CapabilityRepair, actionKey: authstepup.StepUpActionCatalogImportRepair, invoke: func(fixture *catalogImportHTTPFixture, key, token string) {
				body, err := json.Marshal(repairBody{ApplyLedgerID: applyLedger, ExpectedRunVersion: 2, ExpectedApplyVersion: 1, RecoveryEvidenceID: recoveryID, RecoveryFactDigest: validHash(), Classification: "confirmed_rollback", Agreement: ApplyLedgerIdentityAgreement{ApplyLedgerID: applyLedger, IdentityBindingSetHash: validHash()}, CatalogPublishRowsHash: validHash(), BeforeHash: validHash(), AfterHash: validHash()})
				if err != nil {
					panic(err)
				}
				request := httptest.NewRequest(http.MethodPost, "/v1/catalog-import/runs/"+runID+"/repair", bytes.NewReader(body))
				request.Header.Set(idempotency.Header, key)
				request.Header.Set(authstepup.StepUpTokenHeader, token)
				request = withCatalogImportHTTPURLParam(request, "import_run_id", runID)
				response := httptest.NewRecorder()
				fixture.handlers.Repair(response, request)
				fixture.lastResponse = response
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newCatalogImportHTTPFixture()
			fixture.request.Actor.Capabilities = []string{string(test.capability)}
			var token string
			if test.actionKey != "" {
				fixture.request.ActorTenantIDs = []string{fixture.request.Scope.TenantID}
				authNow := time.Date(2026, 8, 3, 10, 0, 0, 0, time.UTC)
				fixture.request.AuthContext = authstepup.AuthContext{ActorID: fixture.request.Scope.ActorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: fixture.request.Scope.TenantID, SessionID: "catalog-import-http-session", DeviceBindingID: "catalog-import-http-device", AssuranceLevel: authstepup.AssuranceLevel2, Capabilities: authstepup.CapabilitySnapshot{ActorID: fixture.request.Scope.ActorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: fixture.request.Scope.TenantID, Capabilities: []string{string(test.capability)}, LoadedAt: authNow.Add(-time.Minute), ExpiresAt: authNow.Add(time.Minute)}}
				fixture.handlers.config.Guard, token = newCatalogImportHTTPProtectedGuard(t, fixture.request.Scope, test.actionKey, string(test.capability), runID, 2)
			}
			firstKey := "catalog-http-" + strings.ReplaceAll(test.name, " ", "-") + "-1"
			test.invoke(fixture, firstKey, token)
			first := fixture.lastResponse
			if first == nil || first.Code < 200 || first.Code >= 300 {
				t.Fatalf("first response status=%v body=%s", first, responseBody(first))
			}
			if got := first.Header().Get("Idempotency-Replayed"); got != "" {
				t.Fatalf("first response Idempotency-Replayed=%q", got)
			}
			if got := first.Header().Get("X-Zapna-Idempotency-Replayed"); got != "" {
				t.Fatalf("first response X-Zapna-Idempotency-Replayed=%q", got)
			}
			if !bytes.Contains(first.Body.Bytes(), []byte(`"data"`)) || !bytes.Contains(first.Body.Bytes(), []byte(`"meta"`)) {
				t.Fatalf("first response missing public envelope: %s", first.Body.String())
			}
			setCatalogImportHTTPReplayMode(fixture.service, test.name, true)
			test.invoke(fixture, firstKey, token)
			second := fixture.lastResponse
			if second == nil || second.Code < 200 || second.Code >= 300 {
				t.Fatalf("replay response status=%v body=%s", second, responseBody(second))
			}
			if second.Header().Get("Idempotency-Replayed") != "true" || second.Header().Get("X-Zapna-Idempotency-Replayed") != "true" {
				t.Fatalf("replay headers=%q/%q body=%s", second.Header().Get("Idempotency-Replayed"), second.Header().Get("X-Zapna-Idempotency-Replayed"), second.Body.String())
			}
			if !bytes.Equal(first.Body.Bytes(), second.Body.Bytes()) {
				t.Fatalf("replay body changed: first=%s second=%s", first.Body.String(), second.Body.String())
			}
		})
	}
}

func setCatalogImportHTTPReplayMode(service *catalogImportHTTPServiceStub, name string, replay bool) {
	switch name {
	case "create":
		service.createReplay = replay
	case "validate":
		service.validateReplay = replay
	case "decision":
		service.decisionReplay = replay
	case "identity binding":
		service.identityReplay = replay
	case "approve":
		service.approveReplay = replay
	case "apply":
		service.applyReplay = replay
	case "repair":
		service.repairReplay = replay
	}
}

func responseBody(response *httptest.ResponseRecorder) string {
	if response == nil {
		return "<nil>"
	}
	return response.Body.String()
}

func newCatalogImportHTTPProtectedGuard(
	t *testing.T,
	scope Scope,
	actionKey string,
	capability string,
	targetID string,
	expectedVersion uint64,
) (*authstepup.ProtectedRouteGuard, string) {
	t.Helper()
	metadata, ok := authstepup.GeneratedStepUpActionMetadataByKey(actionKey)
	if !ok {
		t.Fatalf("missing action metadata for %s", actionKey)
	}
	action := authstepup.StepUpAction{
		ActionKey: metadata.ActionKey, OwnerSpecID: metadata.OwnerSpecID,
		Capability: metadata.Capability, AllowedActorTypes: metadata.AllowedActorTypes,
		ProofPolicy: metadata.ProofPolicy, TTLSeconds: metadata.TTLSeconds,
		TargetBinding: metadata.TargetBinding, TwoPersonPolicy: metadata.TwoPersonPolicy,
		RoutePatterns: metadata.RoutePatterns, AuditEvent: metadata.AuditEvent,
		Enabled: true, EnforcementMode: authstepup.EnforcementModeEnforce, RegistryVersion: metadata.RegistryVersion,
	}
	provider, err := authstepup.NewDerivedPepperProvider("catalog-import-http-replay-test-pepper")
	if err != nil {
		t.Fatal(err)
	}
	expected := expectedVersion
	targetHash, err := authstepup.ComputeTargetHash(context.Background(), provider, authstepup.Target{
		ActionKey: action.ActionKey, ActorID: scope.ActorID, Binding: authstepup.TargetBindingResource,
		TargetType: "catalog_import_run", TargetID: targetID, TenantID: scope.TenantID,
		ExpectedVersion: &expected,
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 3, 10, 0, 0, 0, time.UTC)
	privateSeed := sha256.Sum256([]byte("catalog-import-http-replay-signing-key"))
	privateKey := ed25519.NewKeyFromSeed(privateSeed[:])
	signer, err := authstepup.NewStepUpTokenSigner(authstepup.StepUpTokenSignerConfig{
		Issuer: "https://catalog-import-http.test.invalid",
		Key:    authstepup.StepUpSigningKey{KeyID: "catalog-import-http-replay", Algorithm: authstepup.StepUpTokenAlgorithm, Audience: authstepup.StepUpTokenAudience, Use: authstepup.StepUpKeyUseSignature, PrivateKey: privateKey, PublicKey: privateKey.Public().(ed25519.PublicKey), PublishAt: now.Add(-time.Minute)},
		Now:    func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	const nonceHash = "v1:test:HsIsSRrL8OyInSNdHWIpFIkxUCs7E70_Sjdrh-K9IMc"
	token, err := signer.Sign(context.Background(), authstepup.StepUpTokenIssueInput{
		JTI: "catalog-import-http-replay-token-" + strings.ReplaceAll(actionKey, ".", "-"), ChallengeID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		SessionID: "catalog-import-http-session", DeviceBindingID: "catalog-import-http-device", TenantID: scope.TenantID,
		ActionKey: action.ActionKey, Capability: capability, TargetHash: targetHash.Value, NonceHash: nonceHash,
		RegistryVersion: action.RegistryVersion, TTLSeconds: 120, ChallengeDurablyStored: true, ProofVerifiedAt: now.Add(-time.Second),
		TokenRowDurablyStored: true, IssuedAt: now, ExpiresAt: now.Add(2 * time.Minute), ChallengeNonceHash: nonceHash,
		ChallengeTargetHash: targetHash.Value, ChallengeRegistryVersion: action.RegistryVersion,
	})
	if err != nil {
		t.Fatal(err)
	}
	resource := &catalogImportApprovalResourceSource{resource: authstepup.ResourceTarget{
		TargetType: "catalog_import_run", TargetID: targetID, TenantID: scope.TenantID,
		Scope:                tenantscope.Scope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID},
		AuthoritativeVersion: &expected, Exists: true,
	}}
	capabilities := &catalogImportApprovalCapabilitySource{snapshot: authstepup.CapabilitySnapshot{
		ActorID: scope.ActorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: scope.TenantID,
		Capabilities: []string{capability}, LoadedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}}
	loader := authstepup.NewTargetLoader(authstepup.TargetSources{Resources: resource, Capabilities: capabilities})
	guard := &authstepup.ProtectedRouteGuard{
		Registry: &catalogImportApprovalRegistry{action: action}, TargetLoader: &loader, PepperProvider: provider,
		TokenConsumer: catalogImportApprovalTokenConsumer{}, SecurityEventWriter: &audit.MemorySecurityEventWriter{},
		Now: func() time.Time { return now }, NewEventID: func() string { return "bbbbbbbb-bbbb-4ccc-8ddd-eeeeeeeeeeee" },
	}
	return guard, token.Compact
}

type catalogImportHTTPFixture struct {
	handlers     *HTTPHandlers
	request      HTTPRequest
	service      *catalogImportHTTPServiceStub
	lastResponse *httptest.ResponseRecorder
}

func newCatalogImportHTTPFixture() *catalogImportHTTPFixture {
	scope := validScope()
	request := HTTPRequest{
		Scope:       scope,
		Actor:       authz.Actor{ID: scope.ActorID, TenantID: scope.TenantID},
		AuthContext: authstepup.AuthContext{ActorID: scope.ActorID, TenantID: scope.TenantID},
		RequestID:   scope.RequestID,
	}
	service := &catalogImportHTTPServiceStub{}
	fixture := &catalogImportHTTPFixture{request: request, service: service}
	fixture.handlers = NewHTTPHandlers(HTTPHandlerConfig{
		Service: service,
		ResolveRequest: func(*http.Request) (HTTPRequest, error) {
			return fixture.request, nil
		},
	})
	return fixture
}

func withCatalogImportHTTPURLParam(request *http.Request, key, value string) *http.Request {
	route, _ := request.Context().Value(chi.RouteCtxKey).(*chi.Context)
	if route == nil {
		route = chi.NewRouteContext()
	}
	route.URLParams.Add(key, value)
	return request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, route))
}

func assertCatalogImportHTTPProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"`+code+`"`)) {
		t.Fatalf("response=%d body=%s, want status=%d code=%s", response.Code, response.Body.String(), status, code)
	}
}

type catalogImportHTTPServiceStub struct {
	recordingWorkflowStore
	createCalls        int
	createKey          string
	createErr          error
	createReplay       bool
	createStored       []byte
	validateCalls      int
	validateErr        error
	validateReplay     bool
	validateStored     []byte
	decisionCalls      int
	decisionReplay     bool
	decisionStored     []byte
	reviewCalls        int
	reviewCommand      ReviewBatchCommand
	reviewResult       ReviewBatchResult
	reviewReplay       bool
	reviewStored       []byte
	identityReplay     bool
	identityStored     []byte
	approveCalls       int
	approveReplay      bool
	approveStored      []byte
	coordinate         ScopedDecisionCoordinate
	coordinateErr      error
	rowCoordinate      RowActionCoordinate
	rowCoordinateErr   error
	rowCoordinateCalls int
	runDetail          ImportRunDetail
	readRunErr         error
	readRunCalls       int
	applyResult        SealedApplyResult
	applyErr           error
	applyReplay        bool
	applyStored        []byte
	repairResult       SealedApplyResult
	repairErr          error
	repairReplay       bool
	repairStored       []byte
}

func (service *catalogImportHTTPServiceStub) ReadRun(ctx context.Context, scope Scope, query ReadRunQuery) (ImportRunDetail, error) {
	service.readRunCalls++
	if service.readRunErr != nil {
		return ImportRunDetail{}, service.readRunErr
	}
	if service.runDetail.ImportRunID != "" {
		return service.runDetail, nil
	}
	return service.recordingWorkflowStore.ReadRun(ctx, scope, query)
}

func (service *catalogImportHTTPServiceStub) Create(ctx context.Context, _ Scope, command CreateCommand) (ImportRun, error) {
	service.createCalls++
	service.createKey = command.IdempotencyKey
	if service.createErr != nil {
		return ImportRun{}, service.createErr
	}
	result := ImportRun{ImportRunID: command.ImportRunID, State: ImportRunCreated, Version: 1}
	if service.createReplay {
		state := catalogImportReplayStateFrom(ctx)
		if state == nil || len(service.createStored) == 0 {
			return ImportRun{}, errors.New("missing stored create replay")
		}
		state.storedBody = append([]byte(nil), service.createStored...)
		markCatalogImportReplayed(ctx)
		return result, nil
	}
	stored, err := encodeCatalogImportStoredResponse(ctx, result)
	if err != nil {
		return ImportRun{}, err
	}
	service.createStored = stored
	return result, nil
}

func (service *catalogImportHTTPServiceStub) Validate(ctx context.Context, _ Scope, _ ValidateCommand) (ImportRun, error) {
	service.validateCalls++
	if service.validateErr != nil {
		return ImportRun{}, service.validateErr
	}
	result := ImportRun{ImportRunID: "44444444-4444-4444-8444-444444444444", State: ImportRunPreviewReady, Version: 2}
	if service.validateReplay {
		return result, service.markTypedReplay(ctx, service.validateStored)
	}
	stored, err := encodeCatalogImportStoredResponse(ctx, result)
	service.validateStored = stored
	return result, err
}

func (service *catalogImportHTTPServiceStub) ResolveScopedDecisionCoordinate(context.Context, Scope, string) (ScopedDecisionCoordinate, error) {
	if service.coordinateErr != nil {
		return ScopedDecisionCoordinate{}, service.coordinateErr
	}
	return service.coordinate, nil
}

func (service *catalogImportHTTPServiceStub) ReadRowActionCoordinate(context.Context, Scope, RowActionCoordinateQuery) (RowActionCoordinate, error) {
	service.rowCoordinateCalls++
	if service.rowCoordinateErr != nil {
		return RowActionCoordinate{}, service.rowCoordinateErr
	}
	return service.rowCoordinate, nil
}

func (service *catalogImportHTTPServiceStub) Decide(ctx context.Context, _ Scope, command DecisionCommand) (DecisionResult, error) {
	service.decisionCalls++
	result := DecisionResult{Decision: command.Decision, RowVersion: command.ExpectedRowVersion + 1, RunVersion: command.ExpectedRunVersion}
	if service.decisionReplay {
		return result, service.markTypedReplay(ctx, service.decisionStored)
	}
	stored, err := encodeCatalogImportStoredResponse(ctx, result)
	service.decisionStored = stored
	return result, err
}

func (service *catalogImportHTTPServiceStub) ReviewBatch(ctx context.Context, _ Scope, command ReviewBatchCommand) (ReviewBatchResult, error) {
	service.reviewCalls++
	service.reviewCommand = command
	result := service.reviewResult
	if service.reviewReplay {
		return result, service.markTypedReplay(ctx, service.reviewStored)
	}
	stored, err := encodeCatalogImportStoredResponse(ctx, result)
	service.reviewStored = stored
	return result, err
}

func (service *catalogImportHTTPServiceStub) BindCatalogIdentity(ctx context.Context, _ Scope, command BindCatalogIdentityCommand) (CatalogIdentityBindingResult, error) {
	result := CatalogIdentityBindingResult{RunVersion: command.ExpectedRunVersion + 1}
	if service.identityReplay {
		return result, service.markTypedReplay(ctx, service.identityStored)
	}
	stored, err := encodeCatalogImportStoredResponse(ctx, result)
	service.identityStored = stored
	return result, err
}

func (service *catalogImportHTTPServiceStub) Approve(ctx context.Context, _ Scope, command ApprovalCommand) (ApprovalResult, error) {
	service.approveCalls++
	result := ApprovalResult{ImportRunID: command.ImportRunID, State: ImportRunApproved, RunVersion: command.ExpectedRunVersion + 1}
	if service.approveReplay {
		return result, service.markTypedReplay(ctx, service.approveStored)
	}
	stored, err := encodeCatalogImportStoredResponse(ctx, result)
	service.approveStored = stored
	return result, err
}

func (service *catalogImportHTTPServiceStub) ReadApplyOutcome(context.Context, Scope, ApplyOutcomeReadQuery) (ApplyOutcomeRead, error) {
	return ApplyOutcomeRead{}, nil
}

func (service *catalogImportHTTPServiceStub) ApplyApprovedImport(ctx context.Context, _ Scope, _ ApprovedImportCommand) (SealedApplyResult, error) {
	if service.applyErr != nil {
		return SealedApplyResult{}, service.applyErr
	}
	result := service.applyResult
	if err := result.validate(); err != nil {
		result, _ = NewSealedApplyResult(http.StatusOK, []byte(`{"import_run_id":"44444444-4444-4444-8444-444444444444","state":"applied"}`))
	}
	if service.applyReplay {
		state := catalogImportReplayStateFrom(ctx)
		if state == nil || len(service.applyStored) == 0 {
			return SealedApplyResult{}, errors.New("missing stored apply replay")
		}
		state.storedBody = append([]byte(nil), service.applyStored...)
		markCatalogImportReplayed(ctx)
		return NewSealedApplyResult(result.StatusCode(), service.applyStored)
	}
	stored, err := encodeCatalogImportStoredResponse(ctx, json.RawMessage(result.BodyBytes()))
	if err != nil {
		return SealedApplyResult{}, err
	}
	service.applyStored = stored
	return NewSealedApplyResult(result.StatusCode(), stored)
}

func (service *catalogImportHTTPServiceStub) RepairApply(ctx context.Context, _ Scope, _ RepairApplyCommand) (SealedApplyResult, error) {
	if service.repairErr != nil {
		return SealedApplyResult{}, service.repairErr
	}
	result := service.repairResult
	if err := result.validate(); err != nil {
		result, _ = NewSealedApplyResult(http.StatusOK, []byte(`{"import_run_id":"44444444-4444-4444-8444-444444444444","state":"repair_required"}`))
	}
	if service.repairReplay {
		state := catalogImportReplayStateFrom(ctx)
		if state == nil || len(service.repairStored) == 0 {
			return SealedApplyResult{}, errors.New("missing stored repair replay")
		}
		state.storedBody = append([]byte(nil), service.repairStored...)
		markCatalogImportReplayed(ctx)
		return NewSealedApplyResult(result.StatusCode(), service.repairStored)
	}
	stored, err := encodeCatalogImportStoredResponse(ctx, json.RawMessage(result.BodyBytes()))
	if err != nil {
		return SealedApplyResult{}, err
	}
	service.repairStored = stored
	return NewSealedApplyResult(result.StatusCode(), stored)
}

func (service *catalogImportHTTPServiceStub) markTypedReplay(ctx context.Context, stored []byte) error {
	state := catalogImportReplayStateFrom(ctx)
	if state == nil || len(stored) == 0 {
		return errors.New("missing stored typed replay")
	}
	state.storedBody = append([]byte(nil), stored...)
	markCatalogImportReplayed(ctx)
	return nil
}
