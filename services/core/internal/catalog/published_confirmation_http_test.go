package catalog

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
)

const publishedConfirmationHTTPRunID = "11111111-1111-4111-8111-111111111111"

func TestPublishedConfirmationHTTPGuardScopeAndEnvelope(t *testing.T) {
	applyLedgerID := "22222222-2222-4222-8222-222222222222"
	publishLedgerID := "33333333-3333-4333-8333-333333333333"
	reader := &publishedConfirmationHTTPReaderStub{result: CatalogPublishedImportConfirmationEnvelope{
		ImportRunID:            publishedConfirmationHTTPRunID,
		ImportRunState:         ConfirmationImportRunApplied,
		ApplyState:             publishedApplyStatePointer(ConfirmationApplyApplied),
		ConfirmationState:      ConfirmationStateConfirmed,
		ProjectionState:        ProjectionStateCurrent,
		Version:                3,
		ApplyLedgerID:          &applyLedgerID,
		CatalogPublishLedgerID: &publishLedgerID,
		Counts: &CatalogPublishedImportConfirmationCounts{
			ApprovedRows:              publishedCountPointer(1),
			CreatedProducts:           publishedCountPointer(1),
			UpdatedListings:           publishedCountPointer(0),
			UpdatedStock:              publishedCountPointer(1),
			ExpectedPublishedListings: publishedCountPointer(1),
			ExpectedPublishedStock:    publishedCountPointer(1),
			ObservedCurrentListings:   publishedCountPointer(1),
			ObservedCurrentStock:      publishedCountPointer(1),
			StockRebaseExceptions:     publishedCountPointer(0),
		},
	}}
	config := PublishedConfirmationHTTPConfig{
		Reader:        reader,
		ScopeResolver: publishedConfirmationHTTPScope,
		GuardSnapshot: enabledPublishedConfirmationGuards(),
		Now:           func() time.Time { return time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC) },
	}
	handler := NewPublishedConfirmationHTTPHandler(config)
	request := httptest.NewRequest(http.MethodGet, "/v1/operator/imports/"+publishedConfirmationHTTPRunID+"/published-confirmation", nil)
	request.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || reader.calls != 1 {
		t.Fatalf("success response=%d calls=%d body=%s", response.Code, reader.calls, response.Body.String())
	}
	if reader.scope.TenantID != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" ||
		reader.scope.StoreID != "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb" ||
		reader.scope.OutletID != "cccccccc-cccc-4ccc-8ccc-cccccccccccc" {
		t.Fatalf("reader received wrong trusted scope: %#v", reader.scope)
	}
	for header, want := range map[string]string{
		apiversioning.RequestIDHeader:     "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		apiversioning.APIHeaderVersion:    "v1",
		apiversioning.SchemaHeaderVersion: "1.0.0",
		"Content-Type":                    apiversioning.JSONContentType,
	} {
		if got := response.Header().Get(header); got != want {
			t.Errorf("header %s=%q, want %q", header, got, want)
		}
	}
	if strings.Contains(response.Body.String(), "sha256:") || strings.Contains(response.Body.String(), "operator") {
		t.Fatalf("confirmation response leaked internal facts: %s", response.Body.String())
	}

	disabled := NewPublishedConfirmationHTTPHandler(PublishedConfirmationHTTPConfig{
		Reader:        reader,
		ScopeResolver: publishedConfirmationHTTPScope,
		GuardSnapshot: DefaultCatalogGuardSnapshot(),
	})
	response = httptest.NewRecorder()
	disabled.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/operator/imports/"+publishedConfirmationHTTPRunID+"/published-confirmation", nil))
	assertPublishedConfirmationHTTPProblem(t, response, http.StatusNotFound, ErrPublishedConfirmationFeatureDisabled.Error())
	if reader.calls != 1 {
		t.Fatalf("guard denial reached reader: calls=%d", reader.calls)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/operator/imports/"+publishedConfirmationHTTPRunID+"/published-confirmation", nil))
	assertPublishedConfirmationHTTPProblem(t, response, http.StatusNotFound, "object.not_found")

	concealed := NewPublishedConfirmationHTTPHandler(PublishedConfirmationHTTPConfig{
		Reader: reader,
		ScopeResolver: func(*http.Request) (PublishedReadScope, error) {
			return PublishedReadScope{}, errors.New("tenant.context_ambiguous")
		},
		GuardSnapshot: enabledPublishedConfirmationGuards(),
	})
	response = httptest.NewRecorder()
	concealed.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/operator/imports/"+publishedConfirmationHTTPRunID+"/published-confirmation", nil))
	assertPublishedConfirmationHTTPProblem(t, response, http.StatusNotFound, "object.not_found")
	if reader.calls != 1 {
		t.Fatalf("scope concealment reached reader: calls=%d", reader.calls)
	}
}

func TestPublishedConfirmationHTTPErrorsConcealScopeAndDurableMismatch(t *testing.T) {
	cases := []struct {
		name       string
		readerErr  error
		result     *CatalogPublishedImportConfirmationEnvelope
		scope      PublishedReadScope
		wantStatus int
		wantCode   string
	}{
		{name: "missing", readerErr: ErrPublishedConfirmationNotFound, wantStatus: http.StatusNotFound, wantCode: "object.not_found"},
		{name: "dependency", readerErr: ErrPublishedConfirmationDependency, wantStatus: http.StatusServiceUnavailable, wantCode: "system.dependency_unready"},
		{name: "unknown redacted", readerErr: errors.New("raw-secret actor=operator-1"), wantStatus: http.StatusServiceUnavailable, wantCode: "system.dependency_unready"},
		{name: "validation error", readerErr: errors.New("request.validation_failed"), wantStatus: http.StatusBadRequest, wantCode: "request.validation_failed"},
		{name: "run mismatch", result: &CatalogPublishedImportConfirmationEnvelope{ImportRunID: "22222222-2222-4222-8222-222222222222", Version: 1}, wantStatus: http.StatusServiceUnavailable, wantCode: "system.dependency_unready"},
		{name: "zero version", result: &CatalogPublishedImportConfirmationEnvelope{ImportRunID: publishedConfirmationHTTPRunID}, wantStatus: http.StatusServiceUnavailable, wantCode: "system.dependency_unready"},
		{name: "malformed confirmed presence", result: &CatalogPublishedImportConfirmationEnvelope{ImportRunID: publishedConfirmationHTTPRunID, ImportRunState: ConfirmationImportRunApplied, ConfirmationState: ConfirmationStateConfirmed, ProjectionState: ProjectionStateCurrent, Version: 1}, wantStatus: http.StatusServiceUnavailable, wantCode: "system.dependency_unready"},
		{name: "scope concealment", scope: PublishedReadScope{TenantID: "not-a-uuid", StoreID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", OutletID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc", RequestID: "request-1", ActorID: "operator-1"}, wantStatus: http.StatusBadRequest, wantCode: "request.validation_failed"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			reader := &publishedConfirmationHTTPReaderStub{err: testCase.readerErr}
			if testCase.result != nil {
				reader.result = *testCase.result
			}
			scope, _ := publishedConfirmationHTTPScope(nil)
			if testCase.scope.TenantID != "" {
				scope = testCase.scope
			}
			handler := NewPublishedConfirmationHTTPHandler(PublishedConfirmationHTTPConfig{
				Reader:        reader,
				ScopeResolver: func(*http.Request) (PublishedReadScope, error) { return scope, nil },
				GuardSnapshot: enabledPublishedConfirmationGuards(),
			})
			request := httptest.NewRequest(http.MethodGet, "/v1/operator/imports/"+publishedConfirmationHTTPRunID+"/published-confirmation", nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			assertPublishedConfirmationHTTPProblem(t, response, testCase.wantStatus, testCase.wantCode)
			if testCase.name == "scope concealment" && reader.calls != 0 {
				t.Fatalf("invalid scope reached reader: calls=%d", reader.calls)
			}
			if testCase.readerErr != nil && strings.Contains(response.Body.String(), "raw-secret") {
				t.Fatalf("reader error leaked: %s", response.Body.String())
			}
		})
	}
}

type publishedConfirmationHTTPReaderStub struct {
	result CatalogPublishedImportConfirmationEnvelope
	err    error
	calls  int
	scope  PublishedReadScope
}

func (reader *publishedConfirmationHTTPReaderStub) Read(_ context.Context, scope PublishedReadScope, _ ApplyOutcomeReadQuery) (CatalogPublishedImportConfirmationEnvelope, error) {
	reader.calls++
	reader.scope = scope
	if reader.err != nil {
		return CatalogPublishedImportConfirmationEnvelope{}, reader.err
	}
	return reader.result, nil
}

func publishedConfirmationHTTPScope(*http.Request) (PublishedReadScope, error) {
	return PublishedReadScope{
		TenantID:  "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		StoreID:   "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		OutletID:  "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		RequestID: "request-1",
		ActorID:   "operator-1",
	}, nil
}

func publishedApplyStatePointer(value PublishedConfirmationApplyState) *PublishedConfirmationApplyState {
	return &value
}

func publishedCountPointer(value int32) *int32 {
	return &value
}

func assertPublishedConfirmationHTTPProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"`+code+`"`)) {
		t.Fatalf("response=%d body=%s, want status=%d code=%s", response.Code, response.Body.String(), status, code)
	}
}
