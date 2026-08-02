package commercialconfig

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/idempotency"
)

func TestCommercialHTTPAuthorizationCrossTenantAndSafeUnknownMapping(t *testing.T) {
	fixture := newCommercialHTTPFixture()
	fixture.request.Actor.Capabilities = nil
	response := httptest.NewRecorder()
	fixture.handlers.ReadCurrent(response, httptest.NewRequest(http.MethodGet, "/v1/operator/commercial-configuration", nil))
	assertCommercialHTTPProblem(t, response, http.StatusForbidden, "auth.capability_denied")
	if fixture.reader.calls != 0 {
		t.Fatalf("capability denial reached reader: calls=%d", fixture.reader.calls)
	}

	fixture.request.Actor.Capabilities = []string{authz.CapabilityCommercialConfigurationRead}
	fixture.request.Actor.TenantID = "99999999-9999-4999-8999-999999999999"
	response = httptest.NewRecorder()
	fixture.handlers.ReadCurrent(response, httptest.NewRequest(http.MethodGet, "/v1/operator/commercial-configuration", nil))
	assertCommercialHTTPProblem(t, response, http.StatusNotFound, "object.not_found")
	if fixture.reader.calls != 0 {
		t.Fatalf("cross-tenant read reached reader: calls=%d", fixture.reader.calls)
	}

	fixture.request.Actor.TenantID = fixture.request.Scope.TenantID
	fixture.reader.err = errors.New("raw-secret actor=operator-1 tenant=hidden")
	response = httptest.NewRecorder()
	fixture.handlers.ReadCurrent(response, httptest.NewRequest(http.MethodGet, "/v1/operator/commercial-configuration", nil))
	assertCommercialHTTPProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	if bytes.Contains(response.Body.Bytes(), []byte("raw-secret")) || bytes.Contains(response.Body.Bytes(), []byte("operator-1")) {
		t.Fatalf("reader error leaked source/actor material: %s", response.Body.String())
	}
}

func TestCommercialHTTPMalformedIdempotencyAndStepUpDenialBeforeActivation(t *testing.T) {
	fixture := newCommercialHTTPFixture()
	fixture.request.Actor.Capabilities = []string{authz.CapabilityCommercialConfigurationActivate}
	fixture.handlers.config.Activation = &ActivationService{}
	body := `{"expected_version":0,"minimum_order_subtotal_paise":100,"delivery_fee_paise":10,"free_delivery_subtotal_threshold_paise":500}`

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/operator/commercial-configuration/activations", bytes.NewBufferString(`{"expected_version":1,"unknown":"secret"}`))
	fixture.handlers.Activate(response, request)
	assertCommercialHTTPProblem(t, response, http.StatusBadRequest, "request.validation_failed")

	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/v1/operator/commercial-configuration/activations", bytes.NewBufferString(body))
	fixture.handlers.Activate(response, request)
	assertCommercialHTTPProblem(t, response, http.StatusServiceUnavailable, authstepup.CodeStepUpUnavailable)

	response = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/v1/operator/commercial-configuration/activations", bytes.NewBufferString(body))
	request.Header.Set(idempotency.Header, "commercial-http-stepup-1")
	fixture.handlers.Activate(response, request)
	assertCommercialHTTPProblem(t, response, http.StatusServiceUnavailable, authstepup.CodeStepUpUnavailable)
}

func TestCommercialHTTPErrorMapperPreservesConflictAndReplayCodes(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		err    error
		code   string
		status int
	}{
		{name: "key_reuse", err: ErrActivationKeyReuse, code: "idempotency.key_reuse", status: http.StatusConflict},
		{name: "in_progress", err: ErrActivationInProgress, code: "idempotency.in_progress", status: http.StatusConflict},
		{name: "version_conflict", err: ErrActivationVersionConflict, code: "object.version_conflict", status: http.StatusConflict},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			writeCommercialError(response, "commercial-http-map-1", testCase.err)
			assertCommercialHTTPProblem(t, response, testCase.status, testCase.code)
		})
	}
}

type commercialHTTPFixture struct {
	handlers *HTTPHandlers
	request  HTTPRequest
	reader   *commercialHTTPReaderStub
}

func newCommercialHTTPFixture() *commercialHTTPFixture {
	query := validReadCurrentQuery()
	reader := &commercialHTTPReaderStub{facts: Facts{
		Scope: query.Scope, Version: 3,
		MinimumOrderSubtotalPaise: 100, DeliveryFeePaise: 10, FreeDeliverySubtotalThresholdPaise: 500,
	}}
	fixture := &commercialHTTPFixture{
		request: HTTPRequest{
			Scope:       query.Scope,
			Actor:       authz.Actor{ID: query.ActorID, TenantID: query.Scope.TenantID},
			AuthContext: authstepup.AuthContext{ActorID: query.ActorID, TenantID: query.Scope.TenantID},
			RequestID:   query.RequestID,
		},
		reader: reader,
	}
	fixture.handlers = NewHTTPHandlers(HTTPHandlerConfig{
		Reader: reader,
		ResolveRequest: func(*http.Request) (HTTPRequest, error) {
			return fixture.request, nil
		},
	})
	return fixture
}

type commercialHTTPReaderStub struct {
	calls int
	facts Facts
	err   error
}

func (reader *commercialHTTPReaderStub) ReadCurrent(_ context.Context, _ ReadCurrentQuery) (Facts, error) {
	reader.calls++
	if reader.err != nil {
		return Facts{}, reader.err
	}
	return reader.facts, nil
}

func assertCommercialHTTPProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status || !bytes.Contains(response.Body.Bytes(), []byte(`"code":"`+code+`"`)) {
		t.Fatalf("response=%d body=%s, want status=%d code=%s", response.Code, response.Body.String(), status, code)
	}
}

var _ Reader = (*commercialHTTPReaderStub)(nil)
