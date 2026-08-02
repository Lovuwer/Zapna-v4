package catalogimport

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/idempotency"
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

func TestCatalogImportHTTPMalformedSealedResultFailsClosed(t *testing.T) {
	response := httptest.NewRecorder()
	writeSealedCatalogImportResult(response, "catalog-http-sealed-1", SealedApplyResult{})
	assertCatalogImportHTTPProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
}

type catalogImportHTTPFixture struct {
	handlers *HTTPHandlers
	request  HTTPRequest
	service  *catalogImportHTTPServiceStub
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
	route := chi.NewRouteContext()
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
	createCalls   int
	createKey     string
	createErr     error
	validateCalls int
	validateErr   error
	decisionCalls int
	approveCalls  int
	coordinate    ScopedDecisionCoordinate
	coordinateErr error
	applyResult   SealedApplyResult
	applyErr      error
	repairResult  SealedApplyResult
	repairErr     error
}

func (service *catalogImportHTTPServiceStub) Create(_ context.Context, _ Scope, command CreateCommand) (ImportRun, error) {
	service.createCalls++
	service.createKey = command.IdempotencyKey
	if service.createErr != nil {
		return ImportRun{}, service.createErr
	}
	return ImportRun{ImportRunID: command.ImportRunID, State: ImportRunCreated, Version: 1}, nil
}

func (service *catalogImportHTTPServiceStub) Validate(_ context.Context, _ Scope, _ ValidateCommand) (ImportRun, error) {
	service.validateCalls++
	if service.validateErr != nil {
		return ImportRun{}, service.validateErr
	}
	return ImportRun{ImportRunID: "44444444-4444-4444-8444-444444444444", State: ImportRunPreviewReady, Version: 2}, nil
}

func (service *catalogImportHTTPServiceStub) ResolveScopedDecisionCoordinate(context.Context, Scope, string) (ScopedDecisionCoordinate, error) {
	if service.coordinateErr != nil {
		return ScopedDecisionCoordinate{}, service.coordinateErr
	}
	return service.coordinate, nil
}

func (service *catalogImportHTTPServiceStub) ReadRowActionCoordinate(context.Context, Scope, RowActionCoordinateQuery) (RowActionCoordinate, error) {
	return RowActionCoordinate{}, service.coordinateErr
}

func (service *catalogImportHTTPServiceStub) Decide(_ context.Context, _ Scope, command DecisionCommand) (DecisionResult, error) {
	service.decisionCalls++
	return DecisionResult{Decision: command.Decision, RowVersion: command.ExpectedRowVersion + 1, RunVersion: command.ExpectedRunVersion}, nil
}

func (service *catalogImportHTTPServiceStub) Approve(_ context.Context, _ Scope, command ApprovalCommand) (ApprovalResult, error) {
	service.approveCalls++
	return ApprovalResult{ImportRunID: command.ImportRunID, State: ImportRunApproved, RunVersion: command.ExpectedRunVersion + 1}, nil
}

func (service *catalogImportHTTPServiceStub) ReadApplyOutcome(context.Context, Scope, ApplyOutcomeReadQuery) (ApplyOutcomeRead, error) {
	return ApplyOutcomeRead{}, nil
}

func (service *catalogImportHTTPServiceStub) ApplyApprovedImport(context.Context, Scope, ApprovedImportCommand) (SealedApplyResult, error) {
	return service.applyResult, service.applyErr
}

func (service *catalogImportHTTPServiceStub) RepairApply(context.Context, Scope, RepairApplyCommand) (SealedApplyResult, error) {
	return service.repairResult, service.repairErr
}
