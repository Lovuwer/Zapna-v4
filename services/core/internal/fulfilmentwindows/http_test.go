package fulfilmentwindows

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/zapna/core/internal/tenantscope"
)

const (
	customerReadCapability  = "fulfilment_windows.customer.read"
	operatorReadCapability  = "fulfilment_windows.operator.read"
	ownerWriteCapability    = "fulfilment_windows.owner.configure"
	operatorCloseCapability = "fulfilment_windows.operator.close"
)

func TestHTTPHandlersExposeFiveMethodValuesWithoutRegisteringRoutes(t *testing.T) {
	paths := []string{
		"/v1/customer/fulfilment-windows?quote_id=11111111-1111-4111-8111-111111111111&mode=delivery",
		"/v1/operator/fulfilment-window-templates",
		"/v1/operator/fulfilment-windows",
		"/v1/operator/fulfilment-windows/22222222-2222-4222-8222-222222222222/close",
	}
	before := make([]string, len(paths))
	for i, path := range paths {
		_, before[i] = http.DefaultServeMux.Handler(httptest.NewRequest(http.MethodGet, path, nil))
	}

	handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, (&capturedHTTPProblem{}).write)
	methods := []http.HandlerFunc{
		handlers.ListCustomerFulfilmentWindows,
		handlers.ListOperatorFulfilmentWindowTemplates,
		handlers.CreateOperatorFulfilmentWindowTemplate,
		handlers.ListOperatorFulfilmentWindows,
		handlers.CloseOperatorFulfilmentWindow,
	}
	if len(methods) != 5 {
		t.Fatalf("method count = %d, want 5", len(methods))
	}

	for i, path := range paths {
		_, after := http.DefaultServeMux.Handler(httptest.NewRequest(http.MethodGet, path, nil))
		if after != before[i] {
			t.Fatalf("constructor registered %q on the default mux: before=%q after=%q", path, before[i], after)
		}
	}
}

func TestHTTPHandlersAuthorizeEveryOperationWithItsPublishedCapability(t *testing.T) {
	tests := []struct {
		name       string
		capability string
		invoke     func(HTTPHandlers, http.ResponseWriter, *http.Request)
		request    *http.Request
	}{
		{
			name:       "customer read",
			capability: customerReadCapability,
			invoke:     func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) { h.ListCustomerFulfilmentWindows(w, r) },
			request:    httptest.NewRequest(http.MethodGet, "/v1/customer/fulfilment-windows?quote_id=11111111-1111-4111-8111-111111111111&mode=delivery", nil),
		},
		{
			name:       "operator template read",
			capability: operatorReadCapability,
			invoke: func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) {
				h.ListOperatorFulfilmentWindowTemplates(w, r)
			},
			request: httptest.NewRequest(http.MethodGet, "/v1/operator/fulfilment-window-templates", nil),
		},
		{
			name:       "owner template write",
			capability: ownerWriteCapability,
			invoke: func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) {
				h.CreateOperatorFulfilmentWindowTemplate(w, r)
			},
			request: httptest.NewRequest(http.MethodPost, "/v1/operator/fulfilment-window-templates", strings.NewReader(validTemplateJSON())),
		},
		{
			name:       "operator window read",
			capability: operatorReadCapability,
			invoke:     func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) { h.ListOperatorFulfilmentWindows(w, r) },
			request:    httptest.NewRequest(http.MethodGet, "/v1/operator/fulfilment-windows", nil),
		},
		{
			name:       "operator window close",
			capability: operatorCloseCapability,
			invoke:     func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) { h.CloseOperatorFulfilmentWindow(w, r) },
			request: withURLParam(
				httptest.NewRequest(http.MethodPost, "/v1/operator/fulfilment-windows/22222222-2222-4222-8222-222222222222/close", strings.NewReader(`{"expected_version":1}`)),
				"slot_id",
				"22222222-2222-4222-8222-222222222222",
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotCapability string
			problem := &capturedHTTPProblem{}
			authorize := func(_ *http.Request, capability string) (AuthorizedRequest, error) {
				gotCapability = capability
				return AuthorizedRequest{}, ErrCapabilityDenied
			}
			handlers := NewHTTPHandlers(nil, authorize, problem.write)
			recorder := httptest.NewRecorder()

			tt.invoke(handlers, recorder, tt.request)

			if gotCapability != tt.capability {
				t.Fatalf("authorize capability = %q, want %q", gotCapability, tt.capability)
			}
			if problem.code != "auth.capability_denied" {
				t.Fatalf("problem code = %q, want auth.capability_denied", problem.code)
			}
		})
	}
}

func TestHTTPHandlersFailClosedWhenAuthorizerOrCapabilityFactsAreMissing(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/v1/operator/fulfilment-windows", nil)

	t.Run("missing authorizer", func(t *testing.T) {
		problem := &capturedHTTPProblem{}
		handlers := NewHTTPHandlers(nil, nil, problem.write)

		handlers.ListOperatorFulfilmentWindows(httptest.NewRecorder(), request)

		if problem.code != "system.dependency_unready" {
			t.Fatalf("problem code = %q, want system.dependency_unready", problem.code)
		}
	})

	t.Run("authorizer omits capability fact", func(t *testing.T) {
		problem := &capturedHTTPProblem{}
		authorize := func(_ *http.Request, _ string) (AuthorizedRequest, error) {
			facts := authorizedHTTPFacts()
			facts.Capabilities = map[string]bool{}
			return facts, nil
		}
		handlers := NewHTTPHandlers(nil, authorize, problem.write)

		handlers.ListOperatorFulfilmentWindows(httptest.NewRecorder(), request)

		if problem.code != "auth.capability_denied" {
			t.Fatalf("problem code = %q, want auth.capability_denied", problem.code)
		}
	})
}

func TestHTTPHandlersRejectMalformedUUIDAndModeBeforeCallingTheService(t *testing.T) {
	tests := []struct {
		name      string
		invoke    func(HTTPHandlers, http.ResponseWriter, *http.Request)
		request   *http.Request
		fieldName string
	}{
		{
			name:      "customer quote UUID",
			invoke:    func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) { h.ListCustomerFulfilmentWindows(w, r) },
			request:   httptest.NewRequest(http.MethodGet, "/v1/customer/fulfilment-windows?quote_id=not-a-uuid&mode=delivery", nil),
			fieldName: "quote_id",
		},
		{
			name:      "customer mode",
			invoke:    func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) { h.ListCustomerFulfilmentWindows(w, r) },
			request:   httptest.NewRequest(http.MethodGet, "/v1/customer/fulfilment-windows?quote_id=11111111-1111-4111-8111-111111111111&mode=express", nil),
			fieldName: "mode",
		},
		{
			name:   "close window UUID",
			invoke: func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) { h.CloseOperatorFulfilmentWindow(w, r) },
			request: withURLParam(
				httptest.NewRequest(http.MethodPost, "/v1/operator/fulfilment-windows/not-a-uuid/close", strings.NewReader(`{"expected_version":1}`)),
				"slot_id",
				"not-a-uuid",
			),
			fieldName: "slot_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problem := &capturedHTTPProblem{}
			handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, problem.write)

			tt.invoke(handlers, httptest.NewRecorder(), tt.request)

			if problem.code != "request.validation_failed" {
				t.Fatalf("problem code = %q, want request.validation_failed", problem.code)
			}
			if !problem.hasField(tt.fieldName) {
				t.Fatalf("problem fields = %#v, want field %q", problem.fields, tt.fieldName)
			}
		})
	}
}

func TestHTTPHandlersReadCloseSlotIDFromCanonicalChiRouteParam(t *testing.T) {
	problem := &capturedHTTPProblem{}
	handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, problem.write)
	request := withURLParam(
		httptest.NewRequest(
			http.MethodPost,
			"/v1/operator/fulfilment-windows/22222222-2222-4222-8222-222222222222/close",
			strings.NewReader(`{"expected_version":1}`),
		),
		"slot_id",
		"22222222-2222-4222-8222-222222222222",
	)
	request.Header.Set("Idempotency-Key", "valid-idempotency-key-1234")

	handlers.CloseOperatorFulfilmentWindow(httptest.NewRecorder(), request)

	if problem.code != "system.dependency_unready" {
		t.Fatalf("problem code = %q, want system.dependency_unready after accepting slot_id", problem.code)
	}
}

func TestHTTPHandlersStrictlyDecodeBoundedMutationBodies(t *testing.T) {
	secret := "private-customer-987654321"
	tests := []struct {
		name     string
		body     string
		wantCode string
	}{
		{name: "tenant injection", body: `{"tenant_id":"` + secret + `"}`, wantCode: "request.validation_failed"},
		{name: "store injection", body: `{"store_id":"` + secret + `"}`, wantCode: "request.validation_failed"},
		{name: "outlet injection", body: `{"outlet_id":"` + secret + `"}`, wantCode: "request.validation_failed"},
		{name: "actor injection", body: `{"actor_id":"` + secret + `"}`, wantCode: "request.validation_failed"},
		{name: "customer injection", body: `{"customer_id":"` + secret + `"}`, wantCode: "request.validation_failed"},
		{name: "unknown field", body: `{"unexpected":"value"}`, wantCode: "request.validation_failed"},
		{name: "trailing JSON", body: validTemplateJSON() + ` {}`, wantCode: "request.validation_failed"},
		{name: "oversized body", body: `{"name":"` + strings.Repeat("x", 70*1024) + `"}`, wantCode: "request.body_too_large"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problem := &capturedHTTPProblem{}
			handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, problem.write)
			request := httptest.NewRequest(http.MethodPost, "/v1/operator/fulfilment-window-templates", strings.NewReader(tt.body))
			request.Header.Set("Idempotency-Key", "valid-idempotency-key-1234")
			recorder := httptest.NewRecorder()

			handlers.CreateOperatorFulfilmentWindowTemplate(recorder, request)

			if problem.code != tt.wantCode {
				t.Fatalf("problem code = %q, want %q", problem.code, tt.wantCode)
			}
			assertPrivateValueAbsent(t, secret, recorder.Body.String(), fmt.Sprint(problem.fields), fmt.Sprint(problem.meta))
		})
	}
}

func TestHTTPHandlersDistinguishOmittedRequiredTemplateFieldsFromExplicitZero(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantCode string
	}{
		{
			name:     "omitted local start minute",
			body:     `{"mode":"delivery","capacity":5,"effective_from":"2026-07-21","state":"enabled","expected_version":0}`,
			wantCode: "request.validation_failed",
		},
		{
			name:     "omitted capacity",
			body:     `{"mode":"delivery","local_start_minute":600,"effective_from":"2026-07-21","state":"enabled","expected_version":0}`,
			wantCode: "request.validation_failed",
		},
		{
			name:     "omitted expected version",
			body:     `{"mode":"delivery","local_start_minute":600,"capacity":5,"effective_from":"2026-07-21","state":"enabled"}`,
			wantCode: "request.validation_failed",
		},
		{
			name:     "explicit valid zero values",
			body:     `{"mode":"delivery","local_start_minute":0,"capacity":5,"effective_from":"2026-07-21","state":"enabled","expected_version":0}`,
			wantCode: "system.dependency_unready",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problem := &capturedHTTPProblem{}
			handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, problem.write)
			request := httptest.NewRequest(
				http.MethodPost,
				"/v1/operator/fulfilment-window-templates",
				strings.NewReader(tt.body),
			)
			request.Header.Set("Idempotency-Key", "valid-idempotency-key-1234")

			handlers.CreateOperatorFulfilmentWindowTemplate(httptest.NewRecorder(), request)

			if problem.code != tt.wantCode {
				t.Fatalf("problem code = %q, want %q", problem.code, tt.wantCode)
			}
		})
	}
}

func TestHTTPHandlersRejectInvalidPaginationLimits(t *testing.T) {
	service := newServiceWithReadStore(nil, &fakeWindowReadStore{}, nil, nil)
	for _, limit := range []string{"malformed", "-1", "0", "101"} {
		t.Run(limit, func(t *testing.T) {
			problem := &capturedHTTPProblem{}
			handlers := NewHTTPHandlers(service, authorizeAllHTTPRequests, problem.write)
			request := httptest.NewRequest(
				http.MethodGet,
				"/v1/operator/fulfilment-windows?limit="+limit,
				nil,
			)

			handlers.ListOperatorFulfilmentWindows(httptest.NewRecorder(), request)

			if problem.code != "request.validation_failed" {
				t.Fatalf("limit %q problem code = %q, want request.validation_failed", limit, problem.code)
			}
		})
	}
}

func TestHTTPHandlersRouteMutationProblemsThroughInjectedWriter(t *testing.T) {
	tests := []struct {
		code       string
		retryAfter string
	}{
		{code: "idempotency.key_reuse"},
		{code: "idempotency.in_progress", retryAfter: "1"},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			problem := &capturedHTTPProblem{}
			handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, problem.write)
			recorder := httptest.NewRecorder()
			headers := map[string]string{
				"Cache-Control": "no-store",
				"Content-Type":  "application/problem+json",
			}
			if tt.retryAfter != "" {
				headers["Retry-After"] = tt.retryAfter
			}

			handlers.writeMutationResponse(
				recorder,
				httptest.NewRequest(http.MethodPost, "/", nil),
				MutationResponse{
					StatusCode:  http.StatusConflict,
					Headers:     headers,
					Body:        []byte(`{"direct":"body must not be used"}`),
					ProblemCode: tt.code,
				},
			)

			if problem.code != tt.code {
				t.Fatalf("problem writer code = %q, want %q", problem.code, tt.code)
			}
			if got := recorder.Header().Get("Retry-After"); got != tt.retryAfter {
				t.Fatalf("Retry-After = %q, want %q", got, tt.retryAfter)
			}
			if strings.Contains(recorder.Body.String(), `"direct"`) {
				t.Fatalf("direct mutation body bypassed injected problem writer: %s", recorder.Body.String())
			}
		})
	}
}

func TestHTTPHandlersOwnRawIdempotencyHeaderWithoutOrdinaryMiddleware(t *testing.T) {
	t.Run("missing key is rejected by direct handler composition", func(t *testing.T) {
		problem := &capturedHTTPProblem{}
		handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, problem.write)
		request := httptest.NewRequest(http.MethodPost, "/v1/operator/fulfilment-window-templates", strings.NewReader(validTemplateJSON()))
		recorder := httptest.NewRecorder()

		handlers.CreateOperatorFulfilmentWindowTemplate(recorder, request)

		if problem.code != "idempotency.key_missing" {
			t.Fatalf("problem code = %q, want idempotency.key_missing", problem.code)
		}
		assertNoReplayHeaders(t, recorder.Header())
	})

	t.Run("invalid key is rejected and never disclosed", func(t *testing.T) {
		const rawKey = "bad"
		problem := &capturedHTTPProblem{}
		handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, problem.write)
		request := httptest.NewRequest(http.MethodPost, "/v1/operator/fulfilment-window-templates", strings.NewReader(validTemplateJSON()))
		request.Header.Set("Idempotency-Key", rawKey)
		recorder := httptest.NewRecorder()

		handlers.CreateOperatorFulfilmentWindowTemplate(recorder, request)

		if problem.code != "idempotency.key_invalid" {
			t.Fatalf("problem code = %q, want idempotency.key_invalid", problem.code)
		}
		assertPrivateValueAbsent(t, rawKey, recorder.Body.String(), fmt.Sprint(problem.fields), fmt.Sprint(problem.meta))
		assertNoReplayHeaders(t, recorder.Header())
	})

	t.Run("malformed JSON wins after authorization without middleware context", func(t *testing.T) {
		const rawKey = "private-raw-idempotency-key-1234"
		problem := &capturedHTTPProblem{}
		handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, problem.write)
		request := httptest.NewRequest(http.MethodPost, "/v1/operator/fulfilment-window-templates", strings.NewReader(`{"mode":`))
		request.Header.Set("Idempotency-Key", rawKey)
		recorder := httptest.NewRecorder()

		handlers.CreateOperatorFulfilmentWindowTemplate(recorder, request)

		if problem.code != "request.validation_failed" {
			t.Fatalf("problem code = %q, want request.validation_failed", problem.code)
		}
		assertPrivateValueAbsent(t, rawKey, recorder.Body.String(), fmt.Sprint(problem.fields), fmt.Sprint(problem.meta))
		assertNoReplayHeaders(t, recorder.Header())
	})
}

func TestHTTPHandlersUseOnlyAuthorizerDerivedScopeActorAndReadGuards(t *testing.T) {
	t.Run("body cannot replace trusted scope or actor", func(t *testing.T) {
		const injected = "99999999-9999-4999-8999-999999999999"
		problem := &capturedHTTPProblem{}
		handlers := NewHTTPHandlers(nil, authorizeAllHTTPRequests, problem.write)
		request := httptest.NewRequest(
			http.MethodPost,
			"/v1/operator/fulfilment-window-templates",
			strings.NewReader(`{"tenant_id":"`+injected+`","store_id":"`+injected+`","outlet_id":"`+injected+`","actor_id":"`+injected+`"}`),
		)
		request.Header.Set("Idempotency-Key", "valid-idempotency-key-1234")
		recorder := httptest.NewRecorder()

		handlers.CreateOperatorFulfilmentWindowTemplate(recorder, request)

		if problem.code != "request.validation_failed" {
			t.Fatalf("problem code = %q, want request.validation_failed", problem.code)
		}
		assertPrivateValueAbsent(t, injected, recorder.Body.String(), fmt.Sprint(problem.fields), fmt.Sprint(problem.meta))
	})

	tests := []struct {
		name     string
		request  *http.Request
		mutate   func(*AuthorizedRequest)
		invoke   func(HTTPHandlers, http.ResponseWriter, *http.Request)
		wantCode string
	}{
		{
			name:     "delivery disabled",
			request:  httptest.NewRequest(http.MethodGet, "/v1/customer/fulfilment-windows?quote_id=11111111-1111-4111-8111-111111111111&mode=delivery", nil),
			mutate:   func(f *AuthorizedRequest) { f.Guards.DeliveryEnabled = false },
			invoke:   func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) { h.ListCustomerFulfilmentWindows(w, r) },
			wantCode: "fulfilment_window.disabled",
		},
		{
			name:     "pickup disabled",
			request:  httptest.NewRequest(http.MethodGet, "/v1/customer/fulfilment-windows?quote_id=11111111-1111-4111-8111-111111111111&mode=pickup", nil),
			mutate:   func(f *AuthorizedRequest) { f.Guards.PickupEnabled = false },
			invoke:   func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) { h.ListCustomerFulfilmentWindows(w, r) },
			wantCode: "fulfilment_window.pickup_disabled",
		},
		{
			name: "pickup configuration disabled",
			request: httptest.NewRequest(
				http.MethodPost,
				"/v1/operator/fulfilment-window-templates",
				strings.NewReader(strings.Replace(validTemplateJSON(), `"delivery"`, `"pickup"`, 1)),
			),
			mutate: func(f *AuthorizedRequest) { f.Guards.PickupEnabled = false },
			invoke: func(h HTTPHandlers, w http.ResponseWriter, r *http.Request) {
				h.CreateOperatorFulfilmentWindowTemplate(w, r)
			},
			wantCode: "fulfilment_window.pickup_disabled",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problem := &capturedHTTPProblem{}
			authorize := func(_ *http.Request, _ string) (AuthorizedRequest, error) {
				facts := authorizedHTTPFacts()
				tt.mutate(&facts)
				return facts, nil
			}
			handlers := NewHTTPHandlers(nil, authorize, problem.write)
			tt.request.Header.Set("Idempotency-Key", "valid-idempotency-key-1234")

			tt.invoke(handlers, httptest.NewRecorder(), tt.request)

			if problem.code != tt.wantCode {
				t.Fatalf("problem code = %q, want %q", problem.code, tt.wantCode)
			}
			if len(problem.meta) != 0 {
				t.Fatalf("denial metadata = %#v, want no tenant, actor, or resource facts", problem.meta)
			}
		})
	}
}

type capturedHTTPProblem struct {
	code   string
	fields []ProblemField
	meta   map[string]any
}

func (p *capturedHTTPProblem) write(
	w http.ResponseWriter,
	_ *http.Request,
	code string,
	fields []ProblemField,
	meta map[string]any,
) {
	p.code = code
	p.fields = append([]ProblemField(nil), fields...)
	p.meta = cloneHTTPProblemMeta(meta)
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code":   code,
		"fields": fields,
		"meta":   meta,
	})
}

func (p *capturedHTTPProblem) hasField(name string) bool {
	for _, field := range p.fields {
		if field.Name == name {
			return true
		}
	}
	return false
}

func authorizeAllHTTPRequests(_ *http.Request, capability string) (AuthorizedRequest, error) {
	facts := authorizedHTTPFacts()
	if !facts.Capabilities[capability] {
		return AuthorizedRequest{}, ErrCapabilityDenied
	}
	return facts, nil
}

func authorizedHTTPFacts() AuthorizedRequest {
	return AuthorizedRequest{
		Scope: tenantscope.Scope{
			TenantID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			StoreID:  "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			OutletID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		},
		ActorType: "operator",
		ActorID:   "sha256:operator-http-test",
		RequestID: "request-http-test",
		TraceID:   "trace-http-test",
		Capabilities: map[string]bool{
			customerReadCapability:  true,
			operatorReadCapability:  true,
			ownerWriteCapability:    true,
			operatorCloseCapability: true,
		},
		Guards: FulfilmentWindowGuards{
			DeliveryEnabled:       true,
			PickupEnabled:         true,
			OperatorConfigEnabled: true,
		},
	}
}

func validTemplateJSON() string {
	return `{
		"mode":"delivery",
		"local_start_minute":600,
		"capacity":5,
		"preparation_lead_minutes":60,
		"effective_from":"2026-07-21",
		"state":"enabled",
		"expected_version":0
	}`
}

func withURLParam(request *http.Request, key, value string) *http.Request {
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add(key, value)
	return request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
}

func cloneHTTPProblemMeta(meta map[string]any) map[string]any {
	if meta == nil {
		return nil
	}
	cloned := make(map[string]any, len(meta))
	for key, value := range meta {
		cloned[key] = value
	}
	return cloned
}

func assertPrivateValueAbsent(t *testing.T, private string, values ...string) {
	t.Helper()
	for _, value := range values {
		if strings.Contains(value, private) {
			t.Fatalf("private value %q leaked in %q", private, value)
		}
	}
}

func assertNoReplayHeaders(t *testing.T, headers http.Header) {
	t.Helper()
	for _, name := range []string{"Idempotency-Replayed", "X-Idempotency-Replayed", "Replay-Status"} {
		if got := headers.Get(name); got != "" {
			t.Fatalf("unexpected replay header %s=%q", name, got)
		}
	}
}
