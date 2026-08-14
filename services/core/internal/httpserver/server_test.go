package httpserver

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/buildinfo"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
	"github.com/zapna/core/internal/orderroot"
	"github.com/zapna/core/internal/owneronboarding"
	"github.com/zapna/core/internal/ratelimit"
	"github.com/zapna/core/internal/serviceability"
	"github.com/zapna/core/internal/sourcetruth"
	"github.com/zapna/core/internal/tenantscope"
)

func TestServerOrderAdmissionUsesAuthorizedCustomerContextAndProductIdempotency(t *testing.T) {
	service := &serverAdmissionStub{
		result: orderroot.AdmissionResult{
			OrderID:          "44444444-4444-4444-8444-444444444444",
			OrderNumber:      "ZP-444444444444",
			Status:           "confirmed",
			SubtotalPaise:    15000,
			DeliveryFeePaise: 500,
			TotalPaise:       15500,
			CODDuePaise:      15500,
		},
	}
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:           api.EnvironmentProduction,
		OrderAdmissionService: service,
		RouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID:           "22222222-2222-4222-8222-222222222222",
					Type:         "customer",
					TenantID:     "11111111-1111-4111-8111-111111111111",
					Capabilities: []string{record.Capability},
				},
				TenantInput: authz.TenantResolutionInput{
					AuthenticatedTenantID: "11111111-1111-4111-8111-111111111111",
				},
				Object: authz.Object{
					TenantID: "11111111-1111-4111-8111-111111111111",
					Exists:   true,
				},
			}, nil
		},
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/customer/orders", strings.NewReader(
		`{"quote_id":"33333333-3333-4333-8333-333333333333"}`,
	))
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Idempotency-Key", "customer-order-admission-0001")
	request.Header.Set(api.RequestIDHeader, "55555555-5555-4555-8555-555555555555")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if service.calls != 1 ||
		service.authorization.TenantID != "11111111-1111-4111-8111-111111111111" ||
		service.authorization.ActorID != "22222222-2222-4222-8222-222222222222" ||
		service.authorization.ActorType != "customer" ||
		service.authorization.Capability != "customer.order.admit" {
		t.Fatalf("authorization = %#v", service.authorization)
	}
}

func TestServerCustomerCartRoutesUseTrustedScopeHeadersAndService(t *testing.T) {
	service := &serverCartStub{snapshot: orderroot.CartSnapshot{
		CartID: "55555555-5555-4555-8555-555555555555", Version: 1,
		State: "active", Lines: []orderroot.CartLineSnapshot{}, SubtotalPaise: 0,
	}}
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:         api.EnvironmentProduction,
		CustomerCartService: service,
		RouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID: "22222222-2222-4222-8222-222222222222", Type: "customer",
					TenantID:     "11111111-1111-4111-8111-111111111111",
					Capabilities: []string{record.Capability},
				},
				TenantInput: authz.TenantResolutionInput{
					AuthenticatedTenantID: "11111111-1111-4111-8111-111111111111",
				},
				Object: authz.Object{TenantID: "11111111-1111-4111-8111-111111111111", Exists: true},
			}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/customer/cart", nil)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set(api.RequestIDHeader, "55555555-5555-4555-8555-555555555555")
	request.Header.Set("X-Zapna-Store-ID", "66666666-6666-4666-8666-666666666666")
	request.Header.Set("X-Zapna-Outlet-ID", "77777777-7777-4777-8777-777777777777")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || service.readCalls != 1 ||
		service.authorization.StoreID != "66666666-6666-4666-8666-666666666666" ||
		service.authorization.OutletID != "77777777-7777-4777-8777-777777777777" ||
		service.authorization.Capability != "customer.cart.read" {
		t.Fatalf("status/body/calls/auth = %d %s %d %#v", recorder.Code, recorder.Body.String(), service.readCalls, service.authorization)
	}
}

func TestServerCustomerFulfilmentWindowsUseConfirmedAddressAndTrustedOutlet(t *testing.T) {
	service := &serverCheckoutStub{result: orderroot.CheckoutWindowsResult{
		AddressID:      "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		AddressVersion: 3,
		Windows:        []orderroot.CheckoutWindow{},
	}}
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:             api.EnvironmentProduction,
		CustomerCheckoutService: service,
		RouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID: "22222222-2222-4222-8222-222222222222", Type: "customer",
					TenantID:     "11111111-1111-4111-8111-111111111111",
					Capabilities: []string{record.Capability},
				},
				TenantInput: authz.TenantResolutionInput{
					AuthenticatedTenantID: "11111111-1111-4111-8111-111111111111",
				},
				Object: authz.Object{TenantID: "11111111-1111-4111-8111-111111111111", Exists: true},
			}, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodGet,
		"/v1/customer/fulfilment-windows?address_id=aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa&address_version=3",
		nil,
	)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set(api.RequestIDHeader, "55555555-5555-4555-8555-555555555555")
	request.Header.Set("X-Zapna-Store-ID", "66666666-6666-4666-8666-666666666666")
	request.Header.Set("X-Zapna-Outlet-ID", "77777777-7777-4777-8777-777777777777")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || service.calls != 1 ||
		service.authorization.StoreID != "66666666-6666-4666-8666-666666666666" ||
		service.authorization.OutletID != "77777777-7777-4777-8777-777777777777" ||
		service.authorization.Capability != "customer.checkout.preview" ||
		service.query.AddressID != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" ||
		service.query.AddressVersion != 3 {
		t.Fatalf(
			"status/body/calls/auth/query = %d %s %d %#v %#v",
			recorder.Code, recorder.Body.String(), service.calls, service.authorization, service.query,
		)
	}
}

func TestServerCustomerCheckoutPreviewUsesConfirmedAddressSlotAndTrustedOutlet(t *testing.T) {
	service := &serverCheckoutStub{quote: orderroot.CheckoutQuoteResult{
		QuoteID:               "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		CartID:                "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
		CartVersion:           4,
		AddressID:             "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		AddressVersion:        3,
		ServiceabilityVersion: 5,
		Window: orderroot.CheckoutWindow{
			SlotID:           "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			Version:          2,
			LocalServiceDate: "2026-08-14",
			StartsAt:         time.Date(2026, 8, 14, 4, 30, 0, 0, time.UTC),
			EndsAt:           time.Date(2026, 8, 14, 6, 30, 0, 0, time.UTC),
			CutoffAt:         time.Date(2026, 8, 14, 3, 30, 0, 0, time.UTC),
		},
		CommercialConfigurationVersion: 6,
		SubtotalPaise:                  15000,
		DeliveryFeePaise:               500,
		TotalPaise:                     15500,
		PaymentMethod:                  "cod",
		ExpiresAt:                      time.Date(2026, 8, 14, 3, 40, 0, 0, time.UTC),
	}}
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:             api.EnvironmentProduction,
		CustomerCheckoutService: service,
		RouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID: "22222222-2222-4222-8222-222222222222", Type: "customer",
					TenantID:     "11111111-1111-4111-8111-111111111111",
					Capabilities: []string{record.Capability},
				},
				TenantInput: authz.TenantResolutionInput{
					AuthenticatedTenantID: "11111111-1111-4111-8111-111111111111",
				},
				Object: authz.Object{
					TenantID: "11111111-1111-4111-8111-111111111111",
					Exists:   true,
				},
			}, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/customer/checkout/preview",
		strings.NewReader(`{
			"address_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			"address_version":3,
			"window_slot_id":"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			"window_slot_version":2,
			"payment_method":"cod"
		}`),
	)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set(api.RequestIDHeader, "55555555-5555-4555-8555-555555555555")
	request.Header.Set("Idempotency-Key", "customer-checkout-preview-0001")
	request.Header.Set("X-Zapna-Store-ID", "66666666-6666-4666-8666-666666666666")
	request.Header.Set("X-Zapna-Outlet-ID", "77777777-7777-4777-8777-777777777777")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated ||
		service.previewCalls != 1 ||
		service.previewAuthorization.StoreID != "66666666-6666-4666-8666-666666666666" ||
		service.previewAuthorization.OutletID != "77777777-7777-4777-8777-777777777777" ||
		service.previewAuthorization.Capability != "customer.checkout.preview" ||
		service.previewCommand.AddressID != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" ||
		service.previewCommand.WindowSlotID != "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb" ||
		service.previewCommand.PaymentMethod != "cod" {
		t.Fatalf(
			"status/body/calls/auth/command = %d %s %d %#v %#v",
			recorder.Code,
			recorder.Body.String(),
			service.previewCalls,
			service.previewAuthorization,
			service.previewCommand,
		)
	}
}

func TestServerCustomerLocationAutocompleteUsesProtectedProviderRoute(t *testing.T) {
	provider := &serverLocationProviderStub{
		suggestions: []serviceability.PlaceSuggestion{{
			PlaceID: "ChIJpilot", PrimaryText: "Kanjikuzhy",
			SecondaryText: "Kottayam, Kerala, India",
			FullText:      "Kanjikuzhy, Kottayam, Kerala, India",
		}},
	}
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:              api.EnvironmentProduction,
		CustomerLocationProvider: provider,
		RouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID: "22222222-2222-4222-8222-222222222222", Type: "customer",
					TenantID:     "11111111-1111-4111-8111-111111111111",
					Capabilities: []string{record.Capability},
				},
				TenantInput: authz.TenantResolutionInput{
					AuthenticatedTenantID: "11111111-1111-4111-8111-111111111111",
				},
				Object: authz.Object{
					TenantID: "11111111-1111-4111-8111-111111111111",
					Exists:   true,
				},
			}, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/customer/locations/autocomplete",
		strings.NewReader(`{
		  "query":"Kanjikuzhy",
		  "session_token":"33333333-3333-4333-8333-333333333333"
		}`),
	)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Idempotency-Key", "customer-location-query-0001")
	request.Header.Set(api.RequestIDHeader, "55555555-5555-4555-8555-555555555555")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || provider.autocompleteCalls != 1 ||
		provider.autocomplete.Query != "Kanjikuzhy" {
		t.Fatalf(
			"status/body/calls/input = %d %s %d %#v",
			recorder.Code, recorder.Body.String(),
			provider.autocompleteCalls, provider.autocomplete,
		)
	}
}

type serverAdmissionStub struct {
	calls         int
	authorization orderroot.AdmissionAuthorization
	result        orderroot.AdmissionResult
}

type serverCartStub struct {
	readCalls     int
	authorization orderroot.CartAuthorization
	snapshot      orderroot.CartSnapshot
}

type serverCheckoutStub struct {
	calls                int
	authorization        orderroot.CheckoutAuthorization
	query                orderroot.CheckoutWindowsQuery
	result               orderroot.CheckoutWindowsResult
	previewCalls         int
	previewAuthorization orderroot.CheckoutAuthorization
	previewCommand       orderroot.CheckoutPreviewCommand
	quote                orderroot.CheckoutQuoteResult
}

func (stub *serverCheckoutStub) ListWindows(
	_ context.Context,
	authorization orderroot.CheckoutAuthorization,
	query orderroot.CheckoutWindowsQuery,
) (orderroot.CheckoutWindowsResult, error) {
	stub.calls++
	stub.authorization = authorization
	stub.query = query
	return stub.result, nil
}

func (stub *serverCheckoutStub) Preview(
	_ context.Context,
	authorization orderroot.CheckoutAuthorization,
	command orderroot.CheckoutPreviewCommand,
) (orderroot.CheckoutQuoteResult, error) {
	stub.previewCalls++
	stub.previewAuthorization = authorization
	stub.previewCommand = command
	return stub.quote, nil
}

type serverLocationProviderStub struct {
	autocompleteCalls int
	autocomplete      serviceability.AutocompleteRequest
	suggestions       []serviceability.PlaceSuggestion
	resolved          serviceability.ResolvedPlace
}

func (stub *serverLocationProviderStub) Autocomplete(
	_ context.Context,
	request serviceability.AutocompleteRequest,
) ([]serviceability.PlaceSuggestion, error) {
	stub.autocompleteCalls++
	stub.autocomplete = request
	return stub.suggestions, nil
}

func (stub *serverLocationProviderStub) PlaceDetails(
	context.Context,
	serviceability.PlaceDetailsRequest,
) (serviceability.ResolvedPlace, error) {
	return stub.resolved, nil
}

func (stub *serverLocationProviderStub) ReverseGeocode(
	context.Context,
	serviceability.ReverseGeocodeRequest,
) (serviceability.ResolvedPlace, error) {
	return stub.resolved, nil
}

func (stub *serverCartStub) Read(
	_ context.Context,
	authorization orderroot.CartAuthorization,
	_ string,
) (orderroot.CartSnapshot, error) {
	stub.readCalls++
	stub.authorization = authorization
	return stub.snapshot, nil
}

func (stub *serverCartStub) Replace(
	context.Context,
	orderroot.CartAuthorization,
	orderroot.CartReplaceCommand,
) (orderroot.CartSnapshot, error) {
	return stub.snapshot, nil
}

func (stub *serverAdmissionStub) Admit(
	_ context.Context,
	authorization orderroot.AdmissionAuthorization,
	_ orderroot.AdmissionCommand,
) (orderroot.AdmissionResult, error) {
	stub.calls++
	stub.authorization = authorization
	return stub.result, nil
}

func testBuildInfo() buildinfo.Info {
	return buildinfo.Info{
		Service:       "core",
		Version:       "v1",
		Owner:         "Backend/SRE",
		BuildSHA:      "abc1234",
		SchemaVersion: "core.v1",
	}
}

func testSHA256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func emittedInternalCapabilityHeaderName(t *testing.T) string {
	t.Helper()
	doc, err := api.BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument returned error: %v", err)
	}
	components, ok := doc["components"].(map[string]any)
	if !ok {
		t.Fatalf("OpenAPI document missing components")
	}
	securitySchemes, ok := components["securitySchemes"].(map[string]any)
	if !ok {
		t.Fatalf("OpenAPI document missing securitySchemes")
	}
	internalNetworkAuth, ok := securitySchemes["InternalNetworkAuth"].(map[string]any)
	if !ok {
		t.Fatalf("OpenAPI document missing InternalNetworkAuth security scheme")
	}
	name, ok := internalNetworkAuth["name"].(string)
	if !ok || strings.TrimSpace(name) == "" {
		t.Fatalf("InternalNetworkAuth header name missing: %#v", internalNetworkAuth)
	}
	return name
}

func authorizeInternalControlRequest(t *testing.T, request *http.Request, capability string) {
	t.Helper()
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	request.Header.Set(emittedInternalCapabilityHeaderName(t), capability)
	request.Header.Set("Authorization", "Bearer contract-token")
}

func TestHealthReadinessAndLegacyRouteNames(t *testing.T) {
	server := New(testBuildInfo())

	for _, path := range []string{"/health", "/readiness"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want %d", path, response.Code, http.StatusOK)
		}
		var body map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s response is not JSON: %v", path, err)
		}
		if body["status"] == "" {
			t.Fatalf("%s body = %#v, want status", path, body)
		}
		for _, field := range []string{"service", "version", "checked_at"} {
			if body[field] == "" {
				t.Fatalf("%s body = %#v, want %s for compatibility", path, body, field)
			}
		}
	}

	for _, path := range []string{"/healthz", "/readyz"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		assertProblem(t, response, http.StatusNotFound, "object.not_found")
	}
}

func TestReadinessUnreadyReturnsDependencyProblem(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Readiness: api.NewStaticReadinessChecker(api.DependencyStatus{Name: api.DependencyPostgres, Ready: false, Detail: "unavailable"}),
	})
	request := httptest.NewRequest(http.MethodGet, "/readiness", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	if response.Header().Get("Retry-After") == "" {
		t.Fatalf("unready readiness response must include Retry-After")
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("readiness problem is not JSON: %v", err)
	}
	dependencies, ok := problem.Meta["dependencies"].(map[string]any)
	if !ok {
		t.Fatalf("readiness problem meta missing dependencies: %#v", problem.Meta)
	}
	if _, ok := dependencies[api.DependencyPostgres]; !ok {
		t.Fatalf("readiness dependencies = %#v, want postgres entry", dependencies)
	}
}

func TestMetricsIsInternalOnly(t *testing.T) {
	internal := NewWithOptions(testBuildInfo(), Options{Listener: api.ListenerInternal})
	request := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	response := httptest.NewRecorder()

	internal.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusUpgradeRequired, "api.internal_version_unsupported")

	request = httptest.NewRequest(http.MethodGet, "/metrics", nil)
	request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	response = httptest.NewRecorder()
	internal.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("internal /metrics status = %d, want 200", response.Code)
	}
	if !strings.Contains(response.Body.String(), "storefront_api_http_requests_total") {
		t.Fatalf("metrics body missing storefront metric: %q", response.Body.String())
	}

	public := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentProduction, Listener: api.ListenerPublic})
	request = httptest.NewRequest(http.MethodGet, "/metrics", nil)
	response = httptest.NewRecorder()

	public.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusNotFound, "object.not_found")
}

func TestProductionInternalReadinessAndMetricsRequireContractAccess(t *testing.T) {
	internal := NewWithOptions(testBuildInfo(), Options{
		Environment:                       api.EnvironmentProduction,
		Listener:                          api.ListenerInternal,
		InternalContractBearerTokenSHA256: testSHA256Hex("contract-token"),
		Readiness:                         api.NewStaticReadinessChecker(),
	})

	for _, test := range []struct {
		name       string
		path       string
		capability string
		assertOK   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:       "readiness",
			path:       "/readiness",
			capability: "system.readiness.read",
			assertOK: func(t *testing.T, response *httptest.ResponseRecorder) {
				t.Helper()
				if response.Code != http.StatusOK {
					t.Fatalf("authorized readiness status = %d, want 200: %s", response.Code, response.Body.String())
				}
				if !strings.Contains(response.Body.String(), `"status":"ready"`) {
					t.Fatalf("authorized readiness response missing ready status: %s", response.Body.String())
				}
			},
		},
		{
			name:       "metrics",
			path:       "/metrics",
			capability: "metrics.read",
			assertOK: func(t *testing.T, response *httptest.ResponseRecorder) {
				t.Helper()
				if response.Code != http.StatusOK {
					t.Fatalf("authorized metrics status = %d, want 200: %s", response.Code, response.Body.String())
				}
				if !strings.Contains(response.Body.String(), "storefront_api_http_requests_total") {
					t.Fatalf("authorized metrics response missing storefront metric: %s", response.Body.String())
				}
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			missingVersion := httptest.NewRequest(http.MethodGet, test.path, nil)
			missingVersion.RemoteAddr = "10.0.0.10:12345"
			response := httptest.NewRecorder()
			internal.ServeHTTP(response, missingVersion)
			assertProblem(t, response, http.StatusUpgradeRequired, "api.internal_version_unsupported")

			versionOnly := httptest.NewRequest(http.MethodGet, test.path, nil)
			versionOnly.RemoteAddr = "10.0.0.10:12345"
			versionOnly.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
			response = httptest.NewRecorder()
			internal.ServeHTTP(response, versionOnly)
			assertProblem(t, response, http.StatusUnauthorized, "auth.identity_session_invalid")

			missingToken := httptest.NewRequest(http.MethodGet, test.path, nil)
			missingToken.RemoteAddr = "10.0.0.10:12345"
			missingToken.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
			missingToken.Header.Set(emittedInternalCapabilityHeaderName(t), test.capability)
			response = httptest.NewRecorder()
			internal.ServeHTTP(response, missingToken)
			assertProblem(t, response, http.StatusUnauthorized, "auth.identity_session_invalid")

			authorized := httptest.NewRequest(http.MethodGet, test.path, nil)
			authorizeInternalControlRequest(t, authorized, test.capability)
			response = httptest.NewRecorder()
			internal.ServeHTTP(response, authorized)
			test.assertOK(t, response)
		})
	}
}

func TestStorefrontRuntimeTelemetryIsEmittedFromRouteLifecycle(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	observability.ResetRuntimeTraceSpansForTest()

	server := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentCI, Listener: api.ListenerInternal})
	requestID := "11111111-1111-4111-8111-111111111111"
	traceparent := "00-11111111111111111111111111111111-1111111111111111-01"
	request := httptest.NewRequest(http.MethodGet, "/v1/version", nil)
	request.Header.Set(api.RequestIDHeader, requestID)
	request.Header.Set(api.TraceparentHeader, traceparent)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("/v1/version status = %d, want 200: %s", response.Code, response.Body.String())
	}

	metricsRequest := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	metricsRequest.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	metricsResponse := httptest.NewRecorder()
	server.ServeHTTP(metricsResponse, metricsRequest)
	if metricsResponse.Code != http.StatusOK {
		t.Fatalf("/metrics status = %d, want 200: %s", metricsResponse.Code, metricsResponse.Body.String())
	}
	metrics := metricsResponse.Body.String()
	for _, required := range []string{
		`storefront_api_http_requests_total{route="/v1/version",method="GET",status_class="2xx",error_code="none",audience="public"} 1`,
		`storefront_api_http_request_duration_seconds_bucket{route="/v1/version",method="GET",audience="public",le="+Inf"} 1`,
	} {
		if !strings.Contains(metrics, required) {
			t.Fatalf("metrics missing %s in:\n%s", required, metrics)
		}
	}

	logs := observability.RuntimeStorefrontLogFields()
	if len(logs) == 0 {
		t.Fatalf("runtime storefront logs missing")
	}
	if logs[0]["request_id"] != requestID || logs[0]["route_pattern"] != "/v1/version" || logs[0]["operation_id"] != "getVersion" {
		t.Fatalf("runtime storefront log = %#v, want /v1/version request fields", logs[0])
	}

	spans := observability.RuntimeTraceSpans()
	requiredSpans := map[string]bool{
		"api.ingress":         false,
		"api.schema_validate": false,
		"api.authn":           false,
		"api.tenant_context":  false,
		"api.authz":           false,
		"api.response":        false,
	}
	for _, span := range spans {
		if _, ok := requiredSpans[span.Name]; !ok {
			continue
		}
		if span.Traceparent == traceparent && span.Attributes["request_id"] == requestID {
			requiredSpans[span.Name] = true
		}
	}
	for span, found := range requiredSpans {
		if !found {
			t.Fatalf("%s trace span missing from %#v", span, spans)
		}
	}
}

func TestVersionEndpointCompatibilityAliasReturnsBuildMetadata(t *testing.T) {
	server := New(testBuildInfo())
	requestID := "11111111-1111-4111-8111-111111111111"
	request := httptest.NewRequest(http.MethodGet, "/v1/version", nil)
	request.Header.Set(api.RequestIDHeader, requestID)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("/v1/version status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if response.Header().Get(api.RequestIDHeader) != requestID {
		t.Fatalf("X-Request-ID = %q, want supplied request id", response.Header().Get(api.RequestIDHeader))
	}
	var envelope api.SuccessEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("/v1/version response is not success envelope JSON: %v; body=%s", err, response.Body.String())
	}
	if envelope.Data["service"] != "core" ||
		envelope.Data["version"] != "v1" ||
		envelope.Data["build_sha"] != "abc1234" ||
		envelope.Meta.APIVersion != "v1" ||
		envelope.Meta.SchemaVersion == "" ||
		envelope.Meta.ServedAt == "" {
		t.Fatalf("/v1/version envelope missing build metadata: %#v", envelope)
	}
}

func TestVersionHeadersOnJSONSuccessAndProblemResponses(t *testing.T) {
	server := New(testBuildInfo())

	success := httptest.NewRecorder()
	server.ServeHTTP(success, httptest.NewRequest(http.MethodGet, "/health", nil))
	if success.Header().Get("X-Zapna-Api-Version") != "v1" || success.Header().Get("X-Zapna-Schema-Version") == "" {
		t.Fatalf("success response missing version headers: %#v", success.Header())
	}

	problem := httptest.NewRecorder()
	server.ServeHTTP(problem, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if problem.Header().Get(api.RequestIDHeader) == "" {
		t.Fatalf("problem response missing request id")
	}
	if !strings.HasPrefix(problem.Header().Get("Content-Type"), api.ProblemContentType) {
		t.Fatalf("problem Content-Type = %q", problem.Header().Get("Content-Type"))
	}
}

func TestStepUpChallengeVerifyRouteMountsRuntimeHandler(t *testing.T) {
	challengeID := "aaaaaaaa-aaaa-4aaa-8aaa-000000000001"
	service := &fakeStepUpChallengeAPI{verifyResponse: authstepup.StepUpChallengeVerifyResponse{
		StepUpToken:      "compact.step-up.token",
		ActionKey:        authstepup.StepUpActionPaymentMethodRemove,
		ExpiresInSeconds: 180,
		TokenClaims: authstepup.StepUpTokenPublicClaims{
			Audience:   authstepup.StepUpTokenAudience,
			Capability: "customer.payment_method.delete",
			TargetHash: "v1:target_hash",
			NonceHash:  "v1:nonce_hash",
		},
	}}
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:            api.EnvironmentProduction,
		StepUpChallengeService: service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		StepUpRouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			const tenantID = "11111111-1111-4111-8111-111111111111"
			const actorID = "22222222-2222-4222-8222-222222222222"
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID: actorID, Type: "tenant_member", TenantID: tenantID,
					Capabilities: []string{record.Capability},
				},
				TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: tenantID, ObjectTenantID: tenantID},
				Object: authz.Object{
					ID: challengeID, Type: record.ObjectPredicate, TenantID: tenantID,
					OwnerActorID: actorID, Exists: true,
				},
				AuthContext: authstepup.AuthContext{
					ActorID: actorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: tenantID,
					ClientSurface: authstepup.OperatorWebClientSurface,
				},
			}, nil
		},
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/step-up/challenges/"+challengeID+"/verify", strings.NewReader(`{"proof_method":"otp","proof_evidence_ref":"kratos-proof-ref","challenge_nonce":"AAAAAAAAAAAAAAAAAAAAAA"}`))
	request.Header.Set(api.RequestIDHeader, "11111111-1111-4111-8111-111111111111")
	request.Header.Set("Authorization", "Bearer kratos-session")
	request.Header.Set("Cookie", "zapna_kratos_session=opaque")
	request.Header.Set("X-Device-Binding-Proof", "v1:33333333-3333-4333-8333-333333333333:abcdefghijklmnopqrstuvwxyzABCDEF")
	request.Header.Set("X-Zapna-Challenge-TTL-Seconds", "180")
	request.Header.Set(idempotency.Header, "idem-verify-route-001")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if service.verifyLast.ChallengeID != challengeID {
		t.Fatalf("challenge id = %q, want %q", service.verifyLast.ChallengeID, challengeID)
	}
	if service.verifyLast.RawSessionEvidence != "Bearer kratos-session" {
		t.Fatalf("session evidence = %q", service.verifyLast.RawSessionEvidence)
	}

}

func TestStepUpChallengeCreateDoesNotPreemptServiceOwnedIdempotency(t *testing.T) {
	const (
		tenantID = "11111111-1111-4111-8111-111111111111"
		actorID  = "22222222-2222-4222-8222-222222222222"
		key      = "operator-step-up-create-0001"
	)
	store := &capturingIdempotencyStore{MemoryStore: idempotency.NewMemoryStore()}
	service := &selfIdempotentStepUpChallengeAPI{store: store}
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:            api.EnvironmentProduction,
		StepUpChallengeService: service,
		IdempotencyStore:       store,
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		StepUpRouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID: actorID, Type: "tenant_member", TenantID: tenantID,
					Capabilities: []string{record.Capability, "commercial.configuration.activate"},
				},
				TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: tenantID, ObjectTenantID: tenantID},
				Object: authz.Object{
					ID:   "commercial-configuration-v1:store:outlet",
					Type: record.ObjectPredicate, TenantID: tenantID,
					OwnerActorID: actorID, Exists: true,
				},
				AuthContext: authstepup.AuthContext{
					ActorID: actorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: tenantID,
					ClientSurface: authstepup.OperatorWebClientSurface,
				},
			}, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/auth/step-up/challenges",
		strings.NewReader(`{"action_key":"commercial_configuration_activate","target_type":"commercial_configuration","target_id":"commercial-configuration-v1:store:outlet","expected_version":0,"device_binding_proof":"v1:33333333-3333-4333-8333-333333333333:abcdefghijklmnopqrstuvwxyzABCDEF"}`),
	)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set(api.RequestIDHeader, "55555555-5555-4555-8555-555555555555")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Cookie", "zapna_kratos_session=opaque")
	request.Header.Set("X-Device-Binding-Proof", "v1:33333333-3333-4333-8333-333333333333:abcdefghijklmnopqrstuvwxyzABCDEF")
	request.Header.Set(idempotency.Header, key)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", response.Code, response.Body.String())
	}
	if service.createCalls != 1 || len(store.began) != 1 {
		t.Fatalf("service calls/idempotency begins = %d/%d, want 1/1", service.createCalls, len(store.began))
	}
	if store.began[0].Scope != authstepup.DefaultStepUpChallengeIdempotencyScope ||
		store.began[0].Key != key {
		t.Fatalf("service-owned idempotency record = %#v", store.began[0])
	}
}

func TestStepUpChallengeVerifyDoesNotPreemptServiceOwnedIdempotency(t *testing.T) {
	const (
		tenantID    = "11111111-1111-4111-8111-111111111111"
		actorID     = "22222222-2222-4222-8222-222222222222"
		challengeID = "33333333-3333-4333-8333-333333333333"
		key         = "operator-step-up-verify-0001"
	)
	store := &capturingIdempotencyStore{MemoryStore: idempotency.NewMemoryStore()}
	service := &selfIdempotentStepUpChallengeAPI{store: store}
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:            api.EnvironmentProduction,
		StepUpChallengeService: service,
		IdempotencyStore:       store,
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		StepUpRouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID: actorID, Type: "tenant_member", TenantID: tenantID,
					Capabilities: []string{record.Capability, "commercial.configuration.activate"},
				},
				TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: tenantID, ObjectTenantID: tenantID},
				Object: authz.Object{
					ID: challengeID, Type: record.ObjectPredicate, TenantID: tenantID,
					OwnerActorID: actorID, Exists: true,
				},
				AuthContext: authstepup.AuthContext{
					ActorID: actorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: tenantID,
					ClientSurface: authstepup.OperatorWebClientSurface,
				},
			}, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/auth/step-up/challenges/"+challengeID+"/verify",
		strings.NewReader(`{"proof_method":"totp","proof_evidence_ref":"hmac-sha256:opaque","challenge_nonce":"MDEyMzQ1Njc4OWFiY2RlZg"}`),
	)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set(api.RequestIDHeader, "55555555-5555-4555-8555-555555555555")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Cookie", "zapna_kratos_session=opaque")
	request.Header.Set("X-Device-Binding-Proof", "v1:33333333-3333-4333-8333-333333333333:abcdefghijklmnopqrstuvwxyzABCDEF")
	request.Header.Set(idempotency.Header, key)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if service.verifyCalls != 1 || len(store.began) != 1 {
		t.Fatalf("service calls/idempotency begins = %d/%d, want 1/1", service.verifyCalls, len(store.began))
	}
	if store.began[0].Scope != authstepup.DefaultStepUpProofVerifyIdempotencyScope ||
		store.began[0].Key != key {
		t.Fatalf("service-owned idempotency record = %#v", store.began[0])
	}
}

func TestSharedStepUpMobileSessionCannotSpoofOperatorWebCompatibility(t *testing.T) {
	const (
		tenantID    = "11111111-1111-4111-8111-111111111111"
		actorID     = "22222222-2222-4222-8222-222222222222"
		challengeID = "33333333-3333-4333-8333-333333333333"
	)
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:            api.EnvironmentProduction,
		StepUpChallengeService: &fakeStepUpChallengeAPI{},
		StepUpRouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID: actorID, Type: "customer", TenantID: tenantID,
					Capabilities: []string{record.Capability},
				},
				TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: tenantID, ObjectTenantID: tenantID},
				Object: authz.Object{
					ID: challengeID, Type: record.ObjectPredicate, TenantID: tenantID,
					OwnerActorID: actorID, Exists: true,
				},
				AuthContext: authstepup.AuthContext{
					ActorID: actorID, ActorType: authstepup.ActorTypeCustomer, TenantID: tenantID,
					ClientSurface: authstepup.CustomerAppClientSurface,
				},
			}, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/auth/step-up/challenges/"+challengeID+"/verify",
		strings.NewReader(`{"proof_method":"otp","proof_evidence_ref":"kratos-proof-ref","challenge_nonce":"AAAAAAAAAAAAAAAAAAAAAA"}`),
	)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set(api.RequestIDHeader, "55555555-5555-4555-8555-555555555555")
	request.Header.Set("Cookie", "zapna_kratos_session=opaque")
	request.Header.Set("X-Device-Binding-Proof", "v1:33333333-3333-4333-8333-333333333333:abcdefghijklmnopqrstuvwxyzABCDEF")
	request.Header.Set("X-Zapna-Client-Surface", authstepup.OperatorWebClientSurface)
	request.Header.Set(idempotency.Header, "idem-verify-route-002")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusBadRequest, "api.invalid_version_policy_request")
}

func TestOperatorWebTOTPEnrollmentUsesDedicatedProductionResolverWithoutMobileHeaders(t *testing.T) {
	service := &fakeTOTPAPI{startResponse: authstepup.TOTPEnrollmentStartResponse{
		EnrollmentID:     "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		ProvisioningURI:  "otpauth://totp/Zapna%20Pilot?secret=REDACTED&issuer=Zapna",
		ExpiresInSeconds: 300,
	}}
	resolverCalls := 0
	server := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentProduction,
		TOTPService: service,
		StepUpRouteSecurityResolver: func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			resolverCalls++
			const tenantID = "11111111-1111-4111-8111-111111111111"
			const actorID = "22222222-2222-4222-8222-222222222222"
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID: actorID, Type: "tenant_member", TenantID: tenantID,
					Capabilities: []string{record.Capability},
				},
				TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: tenantID, ObjectTenantID: tenantID},
				Object: authz.Object{
					ID: tenantID, Type: record.ObjectPredicate, TenantID: tenantID,
					OwnerActorID: actorID, Exists: true,
				},
			}, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/auth/step-up/totp/enrollments",
		strings.NewReader(`{}`),
	)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(idempotency.Header, "operator-totp-enrollment-0001")
	request.Header.Set("X-Device-Binding-Proof", "v1:33333333-3333-4333-8333-333333333333:abcdefghijklmnopqrstuvwxyzABCDEF")
	request.Header.Set("Cookie", "zapna_kratos_session=opaque")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusCreated || service.startCalls != 1 || resolverCalls != 1 {
		t.Fatalf("status/body/service/resolver = %d %s %d %d", response.Code, response.Body.String(), service.startCalls, resolverCalls)
	}
}

func TestOpenAPIExposureMatrix(t *testing.T) {
	local := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentLocal, Listener: api.ListenerInternal})
	request := httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "127.0.0.1:12345"
	request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	response := httptest.NewRecorder()

	local.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("local loopback openapi status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", response.Header().Get("Cache-Control"))
	}
	if !bytes.Contains(response.Body.Bytes(), []byte(`"openapi"`)) {
		t.Fatalf("local openapi response did not include schema bytes")
	}

	internal := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentProduction, Listener: api.ListenerInternal})
	request = httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "10.0.0.10:12345"
	response = httptest.NewRecorder()
	internal.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusUpgradeRequired, "api.internal_version_unsupported")

	request = httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set("X-Internal-API-Version", "1")
	response = httptest.NewRecorder()
	internal.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusUnauthorized, "auth.identity_session_invalid")

	request = httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set("X-Internal-API-Version", "1")
	request.Header.Set(api.InternalCapabilityHeader, "api.contract.read")
	response = httptest.NewRecorder()
	internal.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusUnauthorized, "auth.identity_session_invalid")

	internal = NewWithOptions(testBuildInfo(), Options{
		Environment:                       api.EnvironmentProduction,
		Listener:                          api.ListenerInternal,
		InternalContractBearerTokenSHA256: testSHA256Hex("contract-token"),
	})
	request = httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "203.0.113.10:12345"
	request.Header.Set("X-Internal-API-Version", "1")
	request.Header.Set(api.InternalCapabilityHeader, "api.contract.read")
	request.Header.Set("Authorization", "Bearer contract-token")
	response = httptest.NewRecorder()
	internal.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusUnauthorized, "auth.identity_session_invalid")

	request = httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "10.0.0.10:12345"
	request.Header.Set("X-Internal-API-Version", "1")
	request.Header.Set(emittedInternalCapabilityHeaderName(t), "api.contract.read")
	request.Header.Set("Authorization", "Bearer contract-token")
	response = httptest.NewRecorder()
	internal.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("internal authorized openapi status = %d, want 200: %s", response.Code, response.Body.String())
	}

	public := NewWithOptions(testBuildInfo(), Options{Environment: api.EnvironmentProduction, Listener: api.ListenerPublic})
	request = httptest.NewRequest(http.MethodGet, "/v1/openapi.json", nil)
	request.RemoteAddr = "203.0.113.10:12345"
	response = httptest.NewRecorder()
	public.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusNotFound, "object.not_found")
	if bytes.Contains(response.Body.Bytes(), []byte(`"openapi"`)) {
		t.Fatalf("public production openapi response leaked schema bytes: %s", response.Body.String())
	}
}

func TestPublicListenerDoesNotExposeReadinessDetails(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentProduction,
		Listener:    api.ListenerPublic,
		Readiness: api.NewStaticReadinessChecker(
			api.DependencyStatus{Name: api.DependencyPostgres, Ready: false, Detail: "connection refused"},
		),
	})
	request := httptest.NewRequest(http.MethodGet, "/readiness", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusNotFound, "object.not_found")
}

func TestRouteInventoryMetaEndpointsExcludeInternalRoutes(t *testing.T) {
	server := New(testBuildInfo())
	request := httptest.NewRequest(http.MethodGet, "/v1/_meta/routes", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("routes inventory status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "public, max-age=300" {
		t.Fatalf("Cache-Control = %q", response.Header().Get("Cache-Control"))
	}
	if strings.Contains(response.Body.String(), "/metrics") ||
		strings.Contains(response.Body.String(), "private-diagnostics") ||
		strings.Contains(response.Body.String(), "/v1/internal/source-truth/guardrails/check") {
		t.Fatalf("public route inventory leaked internal data: %s", response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/v1/_meta/api-namespaces", nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("namespace inventory status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "internal") {
		t.Fatalf("namespace inventory leaked internal data: %s", response.Body.String())
	}
}

func TestPublicRouteInventoryBuildsFromRuntimeRecords(t *testing.T) {
	if _, err := publicRouteInventory(testBuildInfo()); err != nil {
		t.Fatalf("public route inventory must build from runtime route records: %v", err)
	}
}

func sourceTruthTestRouteSecurityResolver(storeID string, outletID string) RouteSecurityResolver {
	return func(r *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
		if strings.TrimSpace(r.Header.Get("Authorization")) == "" {
			return RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		return RouteSecurityContext{
			Actor: authz.Actor{
				ID:           "source-truth-worker",
				Type:         "service",
				TenantID:     storeID,
				Capabilities: []string{record.Capability},
			},
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: storeID,
				ObjectTenantID:        storeID,
				WorkerSourceTenantID:  storeID,
			},
			Object: authz.Object{
				ID:       outletID,
				Type:     "outlet",
				TenantID: storeID,
				Exists:   true,
			},
		}, nil
	}
}

func sourceTruthTestDiagnosticsRouteSecurityResolver(storeID string, actorID string) RouteSecurityResolver {
	return func(r *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
		if strings.TrimSpace(r.Header.Get("Authorization")) == "" {
			return RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		caseID := strings.TrimSpace(r.URL.Query().Get("case_id"))
		if caseID == "" {
			return RouteSecurityContext{}, errors.New("auth.case_required")
		}
		return RouteSecurityContext{
			Actor: authz.Actor{
				ID:                   actorID,
				Type:                 "support",
				TenantID:             storeID,
				Capabilities:         []string{record.Capability},
				MembershipTenantIDs:  []string{storeID},
				SupportCaseTenantIDs: []string{storeID},
				SupportCaseObjectIDs: []string{caseID},
			},
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: storeID,
				ObjectTenantID:        storeID,
				PlatformCaseTenantID:  storeID,
			},
			Object: authz.Object{
				ID:       caseID,
				Type:     "support_case",
				TenantID: storeID,
				Exists:   true,
			},
		}, nil
	}
}

const (
	sourceTruthHTTPStoreID        = "11111111-1111-4111-8111-111111111111"
	sourceTruthHTTPOutletID       = "22222222-2222-4222-8222-222222222222"
	sourceTruthHTTPStoreIDB       = "77777777-7777-4777-8777-777777777777"
	sourceTruthHTTPOutletIDB      = "88888888-8888-4888-8888-888888888888"
	sourceTruthHTTPEventID        = "44444444-4444-4444-8444-444444444444"
	sourceTruthHTTPSecondEventID  = "99999999-9999-4999-8999-999999999999"
	sourceTruthHTTPSupportCaseID  = "33333333-3333-4333-8333-333333333333"
	sourceTruthHTTPSupportActorID = "55555555-5555-4555-8555-555555555555"
)

type recordingHTTPGuardrailEventStore struct {
	eventID string
	inputs  []sourcetruth.GuardrailCheckEventInput
	events  []sourcetruth.GuardrailEvent
	filter  sourcetruth.GuardrailEventListFilter
	err     error
}

func (s *recordingHTTPGuardrailEventStore) RecordCheck(_ context.Context, input sourcetruth.GuardrailCheckEventInput) (sourcetruth.GuardrailEvent, error) {
	s.inputs = append(s.inputs, input)
	if s.err != nil {
		return sourcetruth.GuardrailEvent{}, s.err
	}
	return sourcetruth.GuardrailEvent{
		EventID:       s.eventID,
		TenantID:      input.Request.StoreID,
		StoreID:       input.Request.StoreID,
		OutletID:      input.Request.OutletID,
		SourceSpec:    input.Request.SourceSpec,
		GuardrailCode: input.Response.GuardrailCode,
		Result:        input.Response.Result,
		SafeRef:       input.Response.SafeRef,
		CreatedAt:     input.CreatedAt,
	}, nil
}

func (s *recordingHTTPGuardrailEventStore) ListSupportEvents(_ context.Context, filter sourcetruth.GuardrailEventListFilter) ([]sourcetruth.GuardrailEvent, error) {
	s.filter = filter
	if s.err != nil {
		return nil, s.err
	}
	return append([]sourcetruth.GuardrailEvent(nil), s.events...), nil
}

func TestSourceTruthDiagnosticsRouteIsFlagDisabledByDefault(t *testing.T) {
	eventStore := &recordingHTTPGuardrailEventStore{}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                            fixedHTTPTestNow,
		IdempotencyAuditWriter:         &audit.MemoryWriter{},
		SourceTruthGuardrailEventStore: eventStore,
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+sourceTruthHTTPStoreID+"/"+sourceTruthHTTPOutletID+"?case_id="+sourceTruthHTTPSupportCaseID, nil)
	request.Header.Set("Authorization", "Bearer support-session")
	request.Header.Set("X-Zapna-Tenant-ID", sourceTruthHTTPStoreID)
	request.Header.Set(sourcetruth.DiagnosticsActorIDHeader, sourceTruthHTTPSupportActorID)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusNotFound, "source_truth.diagnostics.disabled")
	if eventStore.filter.SupportCaseID != "" {
		t.Fatalf("diagnostics reader was called while disabled: %#v", eventStore.filter)
	}
}

func TestSourceTruthDiagnosticsRouteReadsCaseBoundSummaryAndAudits(t *testing.T) {
	flags := sourcetruth.DefaultSourceTruthFlags()
	flags.DiagnosticsEnabled = true
	createdAt := fixedHTTPTestNow()
	eventStore := &recordingHTTPGuardrailEventStore{
		events: []sourcetruth.GuardrailEvent{
			{
				EventID:       sourceTruthHTTPEventID,
				StoreID:       sourceTruthHTTPStoreID,
				OutletID:      sourceTruthHTTPOutletID,
				SourceSpec:    sourcetruth.SourceSpecV2024,
				GuardrailCode: sourcetruth.GuardrailPublishedCatalogRequiredCheckout,
				Result:        sourcetruth.CheckResultPassed,
				SafeRef:       "listing:listing-001",
				CreatedAt:     createdAt,
			},
		},
	}
	auditWriter := &audit.MemoryWriter{}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                            fixedHTTPTestNow,
		IdempotencyAuditWriter:         auditWriter,
		SourceTruthGuardrailEventStore: eventStore,
		SourceTruthDiagnosticsRouteSecurityResolver: sourceTruthTestDiagnosticsRouteSecurityResolver(
			sourceTruthHTTPStoreID,
			sourceTruthHTTPSupportActorID,
		),
		SourceTruthFlags: flags,
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+sourceTruthHTTPStoreID+"/"+sourceTruthHTTPOutletID+"?case_id="+sourceTruthHTTPSupportCaseID, nil)
	request.Header.Set("Authorization", "Bearer support-session")
	request.Header.Set("X-Zapna-Tenant-ID", sourceTruthHTTPStoreID)
	request.Header.Set(sourcetruth.DiagnosticsActorIDHeader, "99999999-9999-4999-8999-999999999999")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("diagnostics status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if eventStore.filter.SupportCaseID != sourceTruthHTTPSupportCaseID ||
		eventStore.filter.SupportCaseStoreID != sourceTruthHTTPStoreID ||
		eventStore.filter.SupportCaseOutletID != sourceTruthHTTPOutletID ||
		eventStore.filter.ActorID != sourceTruthHTTPSupportActorID {
		t.Fatalf("diagnostics support filter = %#v", eventStore.filter)
	}
	var envelope struct {
		Data sourcetruth.DiagnosticsResponse `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("diagnostics response is not JSON: %v; body=%s", err, response.Body.String())
	}
	if envelope.Data.DerivedAuthorityState != sourcetruth.AuthorityStateZapnaPublishedAuthority ||
		len(envelope.Data.LatestSafeRefs) != 1 ||
		envelope.Data.LatestSafeRefs[0] != "listing:listing-001" {
		t.Fatalf("diagnostics data = %#v", envelope.Data)
	}
	if len(auditWriter.Entries) != 1 {
		t.Fatalf("diagnostics audit entries = %d, want 1", len(auditWriter.Entries))
	}
	entry := auditWriter.Entries[0]
	if entry.Action != sourcetruth.CapabilitySourceTruthDiagnosticsRead ||
		entry.TargetID != "case:"+sourceTruthHTTPSupportCaseID ||
		entry.ActorID != sourceTruthHTTPSupportActorID ||
		entry.SafeNew["case_ref"] != "case:"+sourceTruthHTTPSupportCaseID {
		t.Fatalf("diagnostics audit entry = %#v", entry)
	}
}

func TestSourceTruthDiagnosticsRateLimitBucketUsesAuthenticatedActorAndSupportCase(t *testing.T) {
	record := api.RouteRecord{
		Method: http.MethodGet,
		Path:   "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}",
	}
	policy := ratelimit.Policy{BucketKeyTemplate: "actor_id:support_case_id"}
	first := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+sourceTruthHTTPStoreID+"/"+sourceTruthHTTPOutletID+"?case_id="+sourceTruthHTTPSupportCaseID, nil)
	first = ensureStorefrontRouteTelemetryState(first)
	recordStorefrontRouteSecurityContext(first, RouteSecurityContext{
		Actor: authz.Actor{ID: sourceTruthHTTPSupportActorID, Type: "support", TenantID: sourceTruthHTTPStoreID},
	}, sourceTruthHTTPStoreID)

	firstAgain := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+sourceTruthHTTPStoreID+"/"+sourceTruthHTTPOutletID+"?case_id="+sourceTruthHTTPSupportCaseID, nil)
	firstAgain = ensureStorefrontRouteTelemetryState(firstAgain)
	recordStorefrontRouteSecurityContext(firstAgain, RouteSecurityContext{
		Actor: authz.Actor{ID: sourceTruthHTTPSupportActorID, Type: "support", TenantID: sourceTruthHTTPStoreID},
	}, sourceTruthHTTPStoreID)

	secondCase := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+sourceTruthHTTPStoreID+"/"+sourceTruthHTTPOutletID+"?case_id=66666666-6666-4666-8666-666666666666", nil)
	secondCase = ensureStorefrontRouteTelemetryState(secondCase)
	recordStorefrontRouteSecurityContext(secondCase, RouteSecurityContext{
		Actor: authz.Actor{ID: sourceTruthHTTPSupportActorID, Type: "support", TenantID: sourceTruthHTTPStoreID},
	}, sourceTruthHTTPStoreID)

	gotFirst := routeRateLimitBucketKey(policy, record, first)
	if gotFirst == "" {
		t.Fatal("support diagnostics bucket key is empty")
	}
	if gotFirst != routeRateLimitBucketKey(policy, record, firstAgain) {
		t.Fatalf("same actor/case produced different buckets: %q vs %q", gotFirst, routeRateLimitBucketKey(policy, record, firstAgain))
	}
	if gotFirst == routeRateLimitBucketKey(policy, record, secondCase) {
		t.Fatalf("different support cases collided in bucket %q", gotFirst)
	}
	if strings.Contains(gotFirst, sourceTruthHTTPSupportActorID) || strings.Contains(gotFirst, sourceTruthHTTPSupportCaseID) {
		t.Fatalf("bucket key leaked raw actor or case id: %q", gotFirst)
	}
}

func TestActorTenantRouteRateLimitBucketUsesAuthenticatedContext(t *testing.T) {
	record := api.RouteRecord{
		Method: http.MethodGet,
		Path:   "/v1/catalog/categories",
	}
	policy := ratelimit.Policy{BucketKeyTemplate: "actor:tenant:route"}
	first := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	first = ensureStorefrontRouteTelemetryState(first)
	recordStorefrontRouteSecurityContext(first, RouteSecurityContext{
		Actor:       authz.Actor{ID: "44444444-4444-4444-8444-444444444444", Type: "service", TenantID: sourceTruthHTTPStoreID},
		TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: sourceTruthHTTPStoreID},
		Object:      authz.Object{TenantID: sourceTruthHTTPStoreID},
	}, sourceTruthHTTPStoreID)

	firstAgain := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	firstAgain = ensureStorefrontRouteTelemetryState(firstAgain)
	recordStorefrontRouteSecurityContext(firstAgain, RouteSecurityContext{
		Actor:       authz.Actor{ID: "44444444-4444-4444-8444-444444444444", Type: "service", TenantID: sourceTruthHTTPStoreID},
		TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: sourceTruthHTTPStoreID},
		Object:      authz.Object{TenantID: sourceTruthHTTPStoreID},
	}, sourceTruthHTTPStoreID)

	otherTenant := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	otherTenant = ensureStorefrontRouteTelemetryState(otherTenant)
	recordStorefrontRouteSecurityContext(otherTenant, RouteSecurityContext{
		Actor:       authz.Actor{ID: "44444444-4444-4444-8444-444444444444", Type: "service", TenantID: sourceTruthHTTPOutletID},
		TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: sourceTruthHTTPOutletID},
		Object:      authz.Object{TenantID: sourceTruthHTTPOutletID},
	}, sourceTruthHTTPOutletID)

	gotFirst := routeRateLimitBucketKey(policy, record, first)
	if gotFirst == "" {
		t.Fatal("actor/tenant route bucket key is empty")
	}
	if gotFirst != routeRateLimitBucketKey(policy, record, firstAgain) {
		t.Fatalf("same actor/tenant produced different buckets: %q vs %q", gotFirst, routeRateLimitBucketKey(policy, record, firstAgain))
	}
	if gotFirst == routeRateLimitBucketKey(policy, record, otherTenant) {
		t.Fatalf("different tenants collided in bucket %q", gotFirst)
	}
	if strings.Contains(gotFirst, "44444444-4444-4444-8444-444444444444") || strings.Contains(gotFirst, sourceTruthHTTPStoreID) {
		t.Fatalf("bucket key leaked raw actor or tenant id: %q", gotFirst)
	}

	headerTenant := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	headerTenant.Header.Set("X-Zapna-Tenant-ID", sourceTruthHTTPStoreID)
	headerTenant.Header.Set("Authorization", "Bearer catalog-read-token")
	otherHeaderTenant := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	otherHeaderTenant.Header.Set("X-Zapna-Tenant-ID", sourceTruthHTTPOutletID)
	otherHeaderTenant.Header.Set("Authorization", "Bearer catalog-read-token")
	gotHeaderTenant := routeRateLimitBucketKey(policy, record, headerTenant)
	if gotHeaderTenant == "" {
		t.Fatal("actor/tenant route bucket key is empty without pre-recorded auth context")
	}
	if gotHeaderTenant == routeRateLimitBucketKey(policy, record, otherHeaderTenant) {
		t.Fatalf("header tenant fallback collided across tenants in bucket %q", gotHeaderTenant)
	}
}

func TestCatalogReadRateLimitUsesResolvedSecurityBeforeTenantBucket(t *testing.T) {
	const (
		tenantID = "22222222-2222-4222-8222-222222222222"
		actorID  = "11111111-1111-4111-8111-111111111111"
	)
	record := routeRecordsByKey(api.RuntimeRouteRecords(testBuildInfo()))[routeKey(http.MethodGet, "/v1/catalog/categories")]
	resolverCalls := 0
	handlerCalls := 0
	handler := withRouteSecurityControls(record, Options{
		RouteSecurityResolver: func(_ *http.Request, _ api.RouteRecord) (RouteSecurityContext, error) {
			resolverCalls++
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID:                  actorID,
					Type:                "customer",
					TenantID:            tenantID,
					MembershipTenantIDs: []string{tenantID},
					Capabilities:        []string{"catalog.read"},
				},
				TenantInput: authz.TenantResolutionInput{
					AuthenticatedTenantID: tenantID,
				},
				Object: authz.Object{TenantID: tenantID},
			}, nil
		},
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	}, ratelimit.NewLimiter(), func(w http.ResponseWriter, r *http.Request) {
		handlerCalls++
		if _, ok := storefrontRouteSecurityContext(r); !ok {
			t.Fatal("handler reached without recorded route security context")
		}
		w.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/v1/catalog/categories", nil)
	request.Header.Set("Authorization", "Bearer customer-session")
	response := httptest.NewRecorder()
	correlationMiddleware(http.HandlerFunc(handler)).ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("catalog read status = %d, want 204; body=%s", response.Code, response.Body.String())
	}
	if resolverCalls != 1 {
		t.Fatalf("security resolver calls = %d, want auth before rate bucket", resolverCalls)
	}
	if handlerCalls != 1 {
		t.Fatalf("handler calls = %d, want request allowed after resolved actor/tenant bucket", handlerCalls)
	}
}

func TestExactUploadSupportRateLimitDoesNotRecordMetadataReadOn429(t *testing.T) {
	record := routeRecordsByKey(api.RuntimeRouteRecords(testBuildInfo()))[routeKey(http.MethodGet, "/v1/uploads/{upload_id}")]
	policy, ok := committedRuntimeRateLimitPolicy(record.RateLimitPolicyKey)
	if !ok {
		t.Fatalf("missing rate-limit policy %q", record.RateLimitPolicyKey)
	}
	scope := tenantscope.Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
	actorID := "44444444-4444-4444-8444-444444444444"
	caseID := "55555555-5555-4555-8555-555555555555"
	uploadID := "66666666-6666-4666-8666-666666666666"
	grant, err := authz.ResolveExactUploadSupportGrant(context.Background(), staticExactUploadSupportAuthority{scope: scope}, actorID, caseID, uploadID)
	if err != nil {
		t.Fatalf("create exact support grant: %v", err)
	}
	writer := &audit.MemoryWriter{}
	resolutionCalls := 0
	metadataCalls := 0
	resolver := func(_ *http.Request, _ api.RouteRecord) (RouteSecurityContext, error) {
		resolutionCalls++
		if err := writer.WriteAudit(context.Background(), audit.Entry{
			TenantID: scope.TenantID, RequestID: "77777777-7777-4777-8777-777777777777",
			ActorType: "platform_member", ActorID: actorID, Capability: authz.CapabilityUploadMetadataRead,
			Action: "authorization.exact_upload_support_case.resolved", TargetType: "upload", TargetID: uploadID,
			Decision: "allow", Reason: "exact_case_upload_authority", RetentionClass: audit.RetentionClassOperationalAudit,
			CreatedAt: fixedHTTPTestNow(), OperationID: record.OperationID, HighRiskAbortable: true,
		}); err != nil {
			return RouteSecurityContext{}, err
		}
		return RouteSecurityContext{
			Actor:       authz.Actor{ID: actorID, Type: "platform_member"},
			TenantInput: authz.TenantResolutionInput{ObjectTenantID: scope.TenantID, PlatformCaseTenantID: scope.TenantID},
			Object: authz.Object{ID: uploadID, Type: "upload", TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
				SupportCaseID: caseID, Exists: true, ExactUploadSupportGrant: grant},
		}, nil
	}
	options := Options{
		Environment: api.EnvironmentProduction, Now: fixedHTTPTestNow,
		IdempotencyAuditWriter: writer, RouteSecurityResolver: resolver,
	}
	limiter := ratelimit.NewLimiter()
	limiter.Now = fixedHTTPTestNow
	handler := withRouteSecurityControls(record, options, limiter, func(w http.ResponseWriter, _ *http.Request) {
		metadataCalls++
		_ = writer.WriteAudit(context.Background(), audit.Entry{
			TenantID: scope.TenantID, RequestID: "77777777-7777-4777-8777-777777777777",
			ActorType: "platform_member", ActorID: actorID, Capability: authz.CapabilityUploadMetadataRead,
			Action: "upload.metadata.read", TargetType: "upload", TargetID: uploadID, Decision: "allow",
			Reason: "requested", RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: fixedHTTPTestNow(),
			OperationID: record.OperationID, HighRiskAbortable: true,
		})
		w.WriteHeader(http.StatusOK)
	})

	var limited *httptest.ResponseRecorder
	for index := 0; index <= policy.Limit; index++ {
		request := httptest.NewRequest(http.MethodGet, "/v1/uploads/"+uploadID, nil)
		request.Header.Set(api.RequestIDHeader, "77777777-7777-4777-8777-777777777777")
		response := httptest.NewRecorder()
		correlationMiddleware(http.HandlerFunc(handler)).ServeHTTP(response, request)
		if index < policy.Limit && response.Code != http.StatusOK {
			t.Fatalf("support metadata request %d status=%d body=%s", index+1, response.Code, response.Body.String())
		}
		if index == policy.Limit {
			limited = response
		}
	}
	assertProblem(t, limited, http.StatusTooManyRequests, "rate.limit_exceeded")
	if resolutionCalls != policy.Limit+1 || metadataCalls != policy.Limit {
		t.Fatalf("resolution/metadata calls=%d/%d, want %d/%d", resolutionCalls, metadataCalls, policy.Limit+1, policy.Limit)
	}
	counts := map[string]int{}
	for _, entry := range writer.Entries {
		counts[entry.Action]++
	}
	if counts["authorization.exact_upload_support_case.resolved"] != policy.Limit+1 || counts["upload.metadata.read"] != policy.Limit || counts["rate_limit.exceeded"] != 1 {
		t.Fatalf("support 429 audit counts = %#v", counts)
	}
}

type staticExactUploadSupportAuthority struct {
	scope tenantscope.Scope
}

func (resolver staticExactUploadSupportAuthority) ResolveExactUploadSupportAuthority(context.Context, string, string, string) (tenantscope.Scope, error) {
	return resolver.scope, nil
}

func TestSourceTruthRoutesEmitRuntimeMetrics(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	flags := sourcetruth.DefaultSourceTruthFlags()
	flags.DiagnosticsEnabled = true
	eventStore := &recordingHTTPGuardrailEventStore{
		eventID: sourceTruthHTTPEventID,
		events: []sourcetruth.GuardrailEvent{
			{
				EventID:       sourceTruthHTTPEventID,
				StoreID:       sourceTruthHTTPStoreID,
				OutletID:      sourceTruthHTTPOutletID,
				SourceSpec:    sourcetruth.SourceSpecV2029,
				GuardrailCode: sourcetruth.GuardrailSourceFileNotCheckoutAuthority,
				Result:        sourcetruth.CheckResultBlocked,
				SafeRef:       "upload:batch-001",
				CreatedAt:     fixedHTTPTestNow(),
			},
		},
	}
	options := Options{
		Now:                    fixedHTTPTestNow,
		Listener:               api.ListenerInternal,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		SourceTruthGuardrailRouteSecurityResolver: sourceTruthTestRouteSecurityResolver(sourceTruthHTTPStoreID, sourceTruthHTTPOutletID),
		SourceTruthDiagnosticsRouteSecurityResolver: sourceTruthTestDiagnosticsRouteSecurityResolver(
			sourceTruthHTTPStoreID,
			sourceTruthHTTPSupportActorID,
		),
		SourceTruthGuardrailEventStore: eventStore,
		SourceTruthFlags:               flags,
	}
	server := NewWithOptions(testBuildInfo(), options)

	check := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(`{
		"store_id":"11111111-1111-4111-8111-111111111111",
		"outlet_id":"22222222-2222-4222-8222-222222222222",
		"source_spec":"V2-029",
		"current_state":"source_evidence_uploaded",
		"proposed_action":"checkout_authority",
		"safe_ref":"upload:batch-001"
	}`))
	check.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	check.Header.Set(idempotency.Header, "source-truth-metrics-check")
	check.Header.Set("Authorization", "Bearer worker-source-token")
	checkResponse := httptest.NewRecorder()
	server.ServeHTTP(checkResponse, check)
	if checkResponse.Code != http.StatusOK {
		t.Fatalf("guardrail check status = %d, want 200: %s", checkResponse.Code, checkResponse.Body.String())
	}

	diagnostics := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+sourceTruthHTTPStoreID+"/"+sourceTruthHTTPOutletID+"?case_id="+sourceTruthHTTPSupportCaseID, nil)
	diagnostics.Header.Set("Authorization", "Bearer support-session")
	diagnosticsResponse := httptest.NewRecorder()
	options.Listener = api.ListenerPublic
	NewWithOptions(testBuildInfo(), options).ServeHTTP(diagnosticsResponse, diagnostics)
	if diagnosticsResponse.Code != http.StatusOK {
		t.Fatalf("diagnostics status = %d, want 200: %s", diagnosticsResponse.Code, diagnosticsResponse.Body.String())
	}

	metricsRequest := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	metricsRequest.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	metricsResponse := httptest.NewRecorder()
	server.ServeHTTP(metricsResponse, metricsRequest)
	if metricsResponse.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, want 200: %s", metricsResponse.Code, metricsResponse.Body.String())
	}
	metrics := metricsResponse.Body.String()
	for _, required := range []string{
		`source_truth_guardrail_check_total{guardrail_code="guardrail.source_file_not_checkout_authority",result="blocked",source_spec="V2-029",env="local"} 1`,
		`source_truth_guardrail_block_total{guardrail_code="guardrail.source_file_not_checkout_authority",result="blocked",source_spec="V2-029",env="local"} 1`,
		`source_truth_import_pause_active{env="local"} 0`,
		`source_truth_diagnostics_read_total{result="passed",env="local"} 1`,
	} {
		if !strings.Contains(metrics, required) {
			t.Fatalf("metrics missing %s in:\n%s", required, metrics)
		}
	}
}

func TestSourceTruthGuardrailCheckRouteIsInternalOnlyAndIdempotent(t *testing.T) {
	eventStore := &recordingHTTPGuardrailEventStore{eventID: sourceTruthHTTPEventID}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		Listener:               api.ListenerInternal,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		SourceTruthGuardrailRouteSecurityResolver: sourceTruthTestRouteSecurityResolver(sourceTruthHTTPStoreID, sourceTruthHTTPOutletID),
		SourceTruthGuardrailEventStore:            eventStore,
	})
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`
	first := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	first.Header.Set(idempotency.Header, "source-truth-check-replay")
	first.Header.Set("Authorization", "Bearer worker-source-token")
	first.Header.Set("X-Zapna-Tenant-ID", "spoofed_store")
	firstResponse := httptest.NewRecorder()

	server.ServeHTTP(firstResponse, first)

	if firstResponse.Code != http.StatusOK {
		t.Fatalf("first check status = %d, want 200: %s", firstResponse.Code, firstResponse.Body.String())
	}
	var envelope struct {
		Data sourcetruth.CheckResponse `json:"data"`
	}
	if err := json.Unmarshal(firstResponse.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("source truth response is not JSON: %v; body=%s", err, firstResponse.Body.String())
	}
	if envelope.Data.Result != sourcetruth.CheckResultPassed || envelope.Data.SafeRef != "listing:listing-001" {
		t.Fatalf("source truth response = %#v", envelope.Data)
	}
	if envelope.Data.EvidenceRef != sourceTruthHTTPEventID {
		t.Fatalf("evidence_ref = %q, want persisted event id %q", envelope.Data.EvidenceRef, sourceTruthHTTPEventID)
	}
	if len(eventStore.inputs) != 1 {
		t.Fatalf("guardrail event store calls = %d, want 1", len(eventStore.inputs))
	}
	if eventStore.inputs[0].RequestID == "" || eventStore.inputs[0].Request.StoreID != sourceTruthHTTPStoreID || eventStore.inputs[0].Request.OutletID != sourceTruthHTTPOutletID {
		t.Fatalf("guardrail event input = %#v", eventStore.inputs[0])
	}

	replay := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	replay.Header.Set(idempotency.Header, "source-truth-check-replay")
	replay.Header.Set("Authorization", "Bearer worker-source-token")
	replay.Header.Set("X-Zapna-Tenant-ID", "spoofed_store")
	replayResponse := httptest.NewRecorder()
	server.ServeHTTP(replayResponse, replay)
	if replayResponse.Code != http.StatusOK ||
		replayResponse.Header().Get("X-Zapna-Idempotency-Replayed") != "true" ||
		replayResponse.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("replay response = %d headers=%q/%q body=%s", replayResponse.Code, replayResponse.Header().Get("X-Zapna-Idempotency-Replayed"), replayResponse.Header().Get("Idempotency-Replayed"), replayResponse.Body.String())
	}
	if len(eventStore.inputs) != 1 {
		t.Fatalf("idempotency replay recorded another guardrail event: calls=%d", len(eventStore.inputs))
	}

	publicServer := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentProduction,
		Listener:    api.ListenerPublic,
	})
	publicRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	publicResponse := httptest.NewRecorder()
	publicServer.ServeHTTP(publicResponse, publicRequest)
	assertProblem(t, publicResponse, http.StatusNotFound, "object.not_found")
}

func TestSourceTruthGuardrailCheckPassesAuthenticatedActorToEventStore(t *testing.T) {
	eventStore := &recordingHTTPGuardrailEventStore{eventID: sourceTruthHTTPEventID}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		Listener:               api.ListenerInternal,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		SourceTruthGuardrailRouteSecurityResolver: sourceTruthTestRouteSecurityResolver(sourceTruthHTTPStoreID, sourceTruthHTTPOutletID),
		SourceTruthGuardrailEventStore:            eventStore,
	})
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-029","current_state":"source_evidence_uploaded","proposed_action":"checkout_authority","safe_ref":"upload:batch001"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.Header.Set(idempotency.Header, "source-truth-check-actor-propagation")
	request.Header.Set("Authorization", "Bearer worker-source-token")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("source truth check status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if len(eventStore.inputs) != 1 {
		t.Fatalf("guardrail event store calls = %d, want 1", len(eventStore.inputs))
	}
	if eventStore.inputs[0].Response.Result != sourcetruth.CheckResultBlocked {
		t.Fatalf("guardrail event result = %q, want blocked", eventStore.inputs[0].Response.Result)
	}
	if eventStore.inputs[0].ActorID != "source-truth-worker" {
		t.Fatalf("guardrail event actor_id = %q, want authenticated route actor", eventStore.inputs[0].ActorID)
	}
}

func TestSourceTruthGuardrailCheckRejectsDefaultWorkerScopeInCI(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		Environment:            api.EnvironmentCI,
		Listener:               api.ListenerInternal,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.Header.Set(idempotency.Header, "source-truth-check-default-scope")
	request.Header.Set("Authorization", "Bearer worker-source-token")
	request.Header.Set("X-Zapna-Tenant-ID", sourceTruthHTTPStoreID)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusForbidden, "auth.capability_denied")
}

func TestSourceTruthGuardrailIdempotencyUsesTrustedWorkerScope(t *testing.T) {
	store := idempotency.NewMemoryStore()
	first := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		Listener:               api.ListenerInternal,
		IdempotencyStore:       store,
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		SourceTruthGuardrailRouteSecurityResolver: sourceTruthTestRouteSecurityResolver(sourceTruthHTTPStoreID, sourceTruthHTTPOutletID),
		SourceTruthGuardrailEventStore:            &recordingHTTPGuardrailEventStore{eventID: sourceTruthHTTPEventID},
	})
	second := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		Listener:               api.ListenerInternal,
		IdempotencyStore:       store,
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		SourceTruthGuardrailRouteSecurityResolver: sourceTruthTestRouteSecurityResolver(sourceTruthHTTPStoreIDB, sourceTruthHTTPOutletIDB),
		SourceTruthGuardrailEventStore:            &recordingHTTPGuardrailEventStore{eventID: sourceTruthHTTPSecondEventID},
	})
	firstBody := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`
	secondBody := `{"store_id":"77777777-7777-4777-8777-777777777777","outlet_id":"88888888-8888-4888-8888-888888888888","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-002"}`
	firstRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(firstBody))
	firstRequest.Header.Set(idempotency.Header, "source-truth-shared-key")
	firstRequest.Header.Set("Authorization", "Bearer worker-source-token")
	firstResponse := httptest.NewRecorder()
	first.ServeHTTP(firstResponse, firstRequest)
	if firstResponse.Code != http.StatusOK {
		t.Fatalf("first scoped check status = %d, want 200: %s", firstResponse.Code, firstResponse.Body.String())
	}

	secondRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(secondBody))
	secondRequest.Header.Set(idempotency.Header, "source-truth-shared-key")
	secondRequest.Header.Set("Authorization", "Bearer worker-source-token")
	secondResponse := httptest.NewRecorder()
	second.ServeHTTP(secondResponse, secondRequest)
	if secondResponse.Code != http.StatusOK {
		t.Fatalf("second scoped check status = %d, want 200 without cross-scope replay collision: %s", secondResponse.Code, secondResponse.Body.String())
	}
	if secondResponse.Header().Get("X-Zapna-Idempotency-Replayed") == "true" || strings.Contains(secondResponse.Body.String(), "listing:listing-001") {
		t.Fatalf("second scoped check reused first scoped idempotency response: headers=%v body=%s", secondResponse.Header(), secondResponse.Body.String())
	}
}

func TestSourceTruthGuardrailCheckRejectsMissingServiceAuth(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		Listener:               api.ListenerInternal,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		SourceTruthGuardrailRouteSecurityResolver: sourceTruthTestRouteSecurityResolver(sourceTruthHTTPStoreID, sourceTruthHTTPOutletID),
		SourceTruthGuardrailEventStore:            &recordingHTTPGuardrailEventStore{eventID: sourceTruthHTTPEventID},
	})
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.Header.Set(idempotency.Header, "source-truth-check-auth")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusForbidden, "auth.capability_denied")
}

func TestSourceTruthGuardrailCheckRejectsMismatchedWorkerScope(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		Listener:               api.ListenerInternal,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		SourceTruthGuardrailRouteSecurityResolver: sourceTruthTestRouteSecurityResolver(sourceTruthHTTPStoreID, sourceTruthHTTPOutletID),
		SourceTruthGuardrailEventStore:            &recordingHTTPGuardrailEventStore{eventID: sourceTruthHTTPEventID},
	})
	for _, tt := range []struct {
		name string
		body string
		key  string
	}{
		{
			name: "store mismatch",
			body: `{"store_id":"99999999-9999-4999-8999-999999999999","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`,
			key:  "source-truth-check-store-mismatch",
		},
		{
			name: "outlet mismatch",
			body: `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"99999999-9999-4999-8999-999999999999","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`,
			key:  "source-truth-check-outlet-mismatch",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(tt.body))
			request.Header.Set(idempotency.Header, tt.key)
			request.Header.Set("Authorization", "Bearer worker-source-token")
			response := httptest.NewRecorder()

			server.ServeHTTP(response, request)

			assertProblem(t, response, http.StatusBadRequest, "request.validation_failed")
		})
	}
}

func TestSourceTruthGuardrailCheckRequiresIdempotencyKeyBeforePolicy(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Now:      fixedHTTPTestNow,
		Listener: api.ListenerInternal,
		SourceTruthGuardrailRouteSecurityResolver: sourceTruthTestRouteSecurityResolver(sourceTruthHTTPStoreID, sourceTruthHTTPOutletID),
		SourceTruthGuardrailEventStore:            &recordingHTTPGuardrailEventStore{eventID: sourceTruthHTTPEventID},
	})
	body := `{"store_id":"11111111-1111-4111-8111-111111111111","outlet_id":"22222222-2222-4222-8222-222222222222","source_spec":"V2-024","current_state":"zapna_published_authority","proposed_action":"checkout_authority","safe_ref":"listing:listing-001"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/source-truth/guardrails/check", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer worker-source-token")
	request.Header.Set("X-Zapna-Tenant-ID", "22222222-2222-4222-8222-222222222222")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusBadRequest, "idempotency.key_missing")
}

func TestStepUpJWKSPublicRoutePublishesConfiguredKeys(t *testing.T) {
	now := fixedHTTPTestNow()
	seed := sha256.Sum256([]byte("v2-026-runtime-jwks-test-key"))
	privateKey := ed25519.NewKeyFromSeed(seed[:])
	server := NewWithOptions(testBuildInfo(), Options{
		Now: func() time.Time { return now },
		StepUpJWKSProvider: authstepup.StaticStepUpJWKSProvider{Keys: []authstepup.StepUpVerificationKey{
			{
				KeyID:     "kid-runtime",
				Algorithm: authstepup.StepUpTokenAlgorithm,
				Audience:  authstepup.StepUpTokenAudience,
				Use:       authstepup.StepUpKeyUseSignature,
				PublicKey: privateKey.Public().(ed25519.PublicKey),
				PublishAt: now.Add(-time.Minute),
			},
		}},
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/auth/.well-known/jwks.json", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("JWKS status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "public, max-age=300" {
		t.Fatalf("Cache-Control = %q, want public, max-age=300", response.Header().Get("Cache-Control"))
	}
	var jwks authstepup.StepUpJWKS
	if err := json.Unmarshal(response.Body.Bytes(), &jwks); err != nil {
		t.Fatalf("JWKS response is not JSON: %v", err)
	}
	if len(jwks.Keys) != 1 {
		t.Fatalf("JWKS keys = %#v, want one public key", jwks.Keys)
	}
	key := jwks.Keys[0]
	if key.KeyID != "kid-runtime" || key.KeyType != "OKP" || key.Curve != "Ed25519" || key.Use != authstepup.StepUpKeyUseSignature || key.Algorithm != authstepup.StepUpTokenAlgorithm || key.X == "" {
		t.Fatalf("JWKS key profile = %#v", key)
	}
	if strings.Contains(response.Body.String(), "PrivateKey") || strings.Contains(response.Body.String(), "v2-026-runtime-jwks-test-key") {
		t.Fatalf("JWKS leaked private key material: %s", response.Body.String())
	}
}

func TestStepUpJWKSPublicRouteFailsClosedWithoutProvider(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{Now: fixedHTTPTestNow})
	request := httptest.NewRequest(http.MethodGet, "/v1/auth/.well-known/jwks.json", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "auth.step_up_unavailable")
}

func TestServerAuthRoutesOTPPropagateRequestIDAndUseConfiguredService(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	now := fixedHTTPTestNow()
	service := &fakeHTTPOTPService{
		sendResult: authstepup.OTPSendResponse{
			ProofFlowRef:      "opaque-kratos-flow-ref",
			DeliveryHint:      "if_allowed",
			ExpiresInSeconds:  300,
			RetryAfterSeconds: 30,
		},
		verifyResult: authstepup.OTPVerifyResponse{SessionToken: "opaque-native-session-token", IdentityContext: authstepup.OTPIdentityContext{
			ActorID:        "11111111-1111-4111-8111-111111111111",
			ActorType:      authstepup.ActorTypeCustomer,
			AssuranceLevel: authstepup.AssuranceLevel1,
			RiskLevel:      "low",
			ExpiresAt:      now.Add(10 * time.Minute),
		}, TenantID: "33333333-3333-4333-8333-333333333333"},
	}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    func() time.Time { return now },
		OTPService:             service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	requestID := "33333333-3333-4333-8333-333333333333"

	send := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"phone_e164":"+919876543210","purpose":"login","tenant_hint":"tenant-public-hint","register_if_missing":false,"client_surface":"customer_app"}`))
	send.Header.Set(api.RequestIDHeader, requestID)
	send.Header.Set(idempotency.Header, "send-idem-key-a")
	sendResponse := httptest.NewRecorder()
	server.ServeHTTP(sendResponse, send)
	if sendResponse.Code != http.StatusAccepted {
		t.Fatalf("OTP send status = %d, want 202: %s", sendResponse.Code, sendResponse.Body.String())
	}
	if sendResponse.Header().Get(api.RequestIDHeader) != requestID {
		t.Fatalf("OTP send request id = %q, want propagated %q", sendResponse.Header().Get(api.RequestIDHeader), requestID)
	}
	if !strings.Contains(sendResponse.Body.String(), `"delivery_hint":"if_allowed"`) || strings.Contains(sendResponse.Body.String(), "+919876543210") {
		t.Fatalf("OTP send response shape/privacy = %s", sendResponse.Body.String())
	}
	if service.lastSend.RequestID != requestID || service.lastSend.RemoteAddr == "" {
		t.Fatalf("service send request missing propagated facts: %#v", service.lastSend)
	}

	verify := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/verify", strings.NewReader(`{"proof_flow_ref":"opaque-kratos-flow-ref","otp_code":"123456","device_binding_proof":"opaque-client-proof","client_surface":"customer_app","app_version":"1.0.0","runtime_version":"1.0.0"}`))
	verify.Header.Set(api.RequestIDHeader, requestID)
	verify.Header.Set(idempotency.Header, "verify-idem-key-a")
	verify.Header.Set("Authorization", "Bearer current-session-proof")
	verify.Header.Set("X-Zapna-Proof-Flow-TTL-Seconds", "300")
	verifyResponse := httptest.NewRecorder()
	server.ServeHTTP(verifyResponse, verify)
	if verifyResponse.Code != http.StatusOK {
		t.Fatalf("OTP verify status = %d, want 200: %s", verifyResponse.Code, verifyResponse.Body.String())
	}
	if !strings.Contains(verifyResponse.Body.String(), `"identity_context"`) || strings.Contains(verifyResponse.Body.String(), "123456") {
		t.Fatalf("OTP verify response shape/privacy = %s", verifyResponse.Body.String())
	}
	if verifyResponse.Header().Get(authstepup.NativeSessionHeader) != "opaque-native-session-token" ||
		strings.Contains(verifyResponse.Body.String(), "opaque-native-session-token") ||
		verifyResponse.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("OTP native session response was not header-only/no-store")
	}
	if service.lastVerify.RequestID != requestID || service.lastVerify.CurrentSessionEvidence == "" {
		t.Fatalf("service verify request missing request ID: %#v", service.lastVerify)
	}
	logs := observability.RuntimeStorefrontLogFields()
	if len(logs) == 0 {
		t.Fatalf("runtime storefront logs missing")
	}
	lastLog := logs[len(logs)-1]
	if lastLog["route_pattern"] != "/v1/auth/otp/verify" ||
		lastLog["tenant_id_hash"] == "none" ||
		lastLog["actor_id_hash"] == "none" ||
		lastLog["actor_type"] != "customer" {
		t.Fatalf("protected route log missing hashed actor/tenant fields: %#v", lastLog)
	}
}

func TestServerAuthOTPVerifyUsesHttpOnlyCookieForOperatorSession(t *testing.T) {
	now := fixedHTTPTestNow()
	service := &fakeHTTPOTPService{verifyResult: authstepup.OTPVerifyResponse{
		SessionToken: "opaque-operator-session-token",
		TenantID:     "33333333-3333-4333-8333-333333333333",
		IdentityContext: authstepup.OTPIdentityContext{
			ActorID:        "11111111-1111-4111-8111-111111111111",
			ActorType:      authstepup.ActorTypeTenantMember,
			AssuranceLevel: authstepup.AssuranceLevel1,
			RiskLevel:      "low",
			ExpiresAt:      now.Add(10 * time.Minute),
		},
	}}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    func() time.Time { return now },
		OTPService:             service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/auth/otp/verify",
		strings.NewReader(`{"proof_flow_ref":"opaque-kratos-flow-ref","otp_code":"123456","device_binding_proof":"opaque-client-proof","client_surface":"operator_web","app_version":"1.0.0","runtime_version":"1.0.0"}`),
	)
	request.Header.Set(idempotency.Header, "operator-verify-key")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("operator OTP verify status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if response.Header().Get(authstepup.NativeSessionHeader) != "" ||
		strings.Contains(response.Body.String(), "opaque-operator-session-token") {
		t.Fatalf("operator session token escaped cookie-only transport")
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 ||
		cookies[0].Name != "zapna_kratos_session" ||
		cookies[0].Value != "opaque-operator-session-token" ||
		!cookies[0].HttpOnly ||
		!cookies[0].Secure ||
		cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("operator session cookie = %#v", cookies)
	}
}

func TestServerAuthOTPVerifyAllowsNonSecureCookieOnlyForLocalLoopback(t *testing.T) {
	now := fixedHTTPTestNow()
	service := &fakeHTTPOTPService{verifyResult: authstepup.OTPVerifyResponse{
		SessionToken: "opaque-operator-session-token",
		IdentityContext: authstepup.OTPIdentityContext{
			ActorID:        "11111111-1111-4111-8111-111111111111",
			ActorType:      authstepup.ActorTypeTenantMember,
			AssuranceLevel: authstepup.AssuranceLevel1,
			RiskLevel:      "low",
			ExpiresAt:      now.Add(10 * time.Minute),
		},
	}}
	server := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentLocal,
		Now:         func() time.Time { return now },
		OTPService:  service,
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"http://localhost:3000/v1/auth/otp/verify",
		strings.NewReader(`{"proof_flow_ref":"opaque-kratos-flow-ref","otp_code":"123456","device_binding_proof":"opaque-client-proof","client_surface":"operator_web","app_version":"1.0.0","runtime_version":"1.0.0"}`),
	)
	request.Header.Set(idempotency.Header, "operator-local-verify-key")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("local operator OTP verify status = %d: %s", response.Code, response.Body.String())
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Secure {
		t.Fatalf("local loopback cookie = %#v, want non-Secure development cookie", cookies)
	}
}

func TestServerOwnerSignupRouteUsesInviteBoundService(t *testing.T) {
	service := &fakeOwnerSignupService{result: owneronboarding.StartSignupResult{
		SignupAttemptID: "10000000-0000-4000-8000-000000000011",
		OTPChallengeID:  "opaque-owner-signup-proof-flow",
		DeliveryHint:    "if_allowed",
		ExpiresIn:       300,
		RetryAfter:      30,
		State:           owneronboarding.SignupStateOTPSent,
	}, completeResult: owneronboarding.CompleteSignupResult{
		SignupAttemptID: "10000000-0000-4000-8000-000000000011",
		OwnerActorID:    "10000000-0000-4000-8000-000000000012",
		TenantID:        "10000000-0000-4000-8000-000000000013",
		StoreID:         "10000000-0000-4000-8000-000000000014",
		State:           owneronboarding.SignupStateBootstrapped,
	}}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		OwnerSignupService:     service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	body := `{
		"invite_secret":"UlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlI",
		"owner_phone_e164":"+919876543210",
		"client_surface":"owner_portal"
	}`
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/owner/signup/start",
		strings.NewReader(body),
	)
	request.Header.Set(api.RequestIDHeader, "owner-signup-route-request-v1")
	request.Header.Set(idempotency.Header, "owner-signup-route-idempotency-v1")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if service.last.InviteSecret == "" ||
		service.last.OwnerPhoneE164 != "+919876543210" ||
		service.last.IdempotencyKey != "owner-signup-route-idempotency-v1" {
		t.Fatalf("owner signup service request = %#v", service.last)
	}
	if !strings.Contains(response.Body.String(), `"state":"otp_sent"`) ||
		strings.Contains(response.Body.String(), "+919876543210") ||
		strings.Contains(response.Body.String(), service.last.InviteSecret) {
		t.Fatalf("owner signup response privacy/shape = %s", response.Body.String())
	}

	completeBody := `{
		"invite_secret":"UlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlI",
		"owner_phone_e164":"+919876543210",
		"signup_attempt_id":"10000000-0000-4000-8000-000000000011",
		"otp_challenge_id":"opaque-owner-signup-proof-flow",
		"otp_code":"123456",
		"client_surface":"owner_portal"
	}`
	complete := httptest.NewRequest(
		http.MethodPost,
		"/v1/owner/signup/complete",
		strings.NewReader(completeBody),
	)
	complete.Header.Set(api.RequestIDHeader, "owner-signup-route-request-v2")
	complete.Header.Set(idempotency.Header, "owner-signup-route-idempotency-v2")
	completeResponse := httptest.NewRecorder()
	server.ServeHTTP(completeResponse, complete)
	if completeResponse.Code != http.StatusCreated ||
		service.completeLast.OTPCode != "123456" ||
		!strings.Contains(completeResponse.Body.String(), `"state":"bootstrapped"`) {
		t.Fatalf(
			"complete status=%d request=%#v body=%s",
			completeResponse.Code,
			service.completeLast,
			completeResponse.Body.String(),
		)
	}
	for _, secret := range []string{
		"+919876543210",
		"123456",
		"opaque-owner-signup-proof-flow",
		"UlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlJSUlI",
	} {
		if strings.Contains(completeResponse.Body.String(), secret) {
			t.Fatalf("complete response exposed sensitive value")
		}
	}
}

func TestServerOwnerStoreShellUsesAuthenticatedRouteScope(t *testing.T) {
	reader := &fakeOwnerStoreShellReader{result: owneronboarding.StoreShell{
		OwnerActorID: "local-route-actor",
		TenantID:     "00000000-0000-4000-8000-000000000004",
		StoreID:      "10000000-0000-4000-8000-000000000014",
		OutletID:     "10000000-0000-4000-8000-000000000015",
		Name:         "Pilot supermarket",
		Status:       "setup",
	}}
	auditWriter := &audit.MemoryWriter{}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		OwnerStoreShellReader:  reader,
		IdempotencyAuditWriter: auditWriter,
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/owner/store-shell", nil)
	request.Header.Set(api.RequestIDHeader, "10000000-0000-4000-8000-000000000015")
	request.Header.Set("Authorization", "Bearer current-owner-session")
	request.Header.Set("X-Device-Binding-Proof", "v1:binding:secret")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if reader.query.OwnerActorID == "" ||
		reader.query.TenantID != "00000000-0000-4000-8000-000000000004" ||
		reader.query.RequestID != "10000000-0000-4000-8000-000000000015" {
		t.Fatalf("store shell query = %#v", reader.query)
	}
	if !strings.Contains(response.Body.String(), `"store_id":"10000000-0000-4000-8000-000000000014"`) ||
		!strings.Contains(response.Body.String(), `"outlet_id":"10000000-0000-4000-8000-000000000015"`) ||
		!strings.Contains(response.Body.String(), `"status":"setup"`) {
		t.Fatalf("store shell response = %s", response.Body.String())
	}
	if len(auditWriter.Entries) != 1 ||
		auditWriter.Entries[0].Action != "owner.store_shell.read" ||
		auditWriter.Entries[0].TargetID != reader.result.StoreID {
		t.Fatalf("store shell audit entries = %#v", auditWriter.Entries)
	}
}

func TestServerOperatorWorkspaceUsesAuthenticatedRouteScope(t *testing.T) {
	reader := &fakeOwnerStoreShellReader{result: owneronboarding.StoreShell{
		TenantID: "00000000-0000-4000-8000-000000000004",
		StoreID:  "10000000-0000-4000-8000-000000000024",
		OutletID: "10000000-0000-4000-8000-000000000025",
		Name:     "Pilot supermarket",
		Status:   "active",
	}}
	auditWriter := &audit.MemoryWriter{}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		OwnerStoreShellReader:  reader,
		IdempotencyAuditWriter: auditWriter,
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/operator/workspace", nil)
	request.Header.Set(api.RequestIDHeader, "10000000-0000-4000-8000-000000000026")
	request.Header.Set("Authorization", "Bearer current-operator-session")
	request.Header.Set("X-Device-Binding-Proof", "v1:binding:secret")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", response.Code, response.Body.String())
	}
	if reader.query.OwnerActorID == "" ||
		reader.query.TenantID != "00000000-0000-4000-8000-000000000004" {
		t.Fatalf("workspace query = %#v", reader.query)
	}
	if !strings.Contains(response.Body.String(), `"actor_id":`) ||
		!strings.Contains(response.Body.String(), `"store_id":"10000000-0000-4000-8000-000000000024"`) ||
		!strings.Contains(response.Body.String(), `"outlet_id":"10000000-0000-4000-8000-000000000025"`) {
		t.Fatalf("workspace response = %s", response.Body.String())
	}
	if len(auditWriter.Entries) != 1 ||
		auditWriter.Entries[0].Action != "operator.workspace.read" ||
		auditWriter.Entries[0].Capability != "commercial.configuration.read" {
		t.Fatalf("workspace audit entries = %#v", auditWriter.Entries)
	}
}

func TestServerOperatorStoreSettingsRoutesUseTheProductTransactionalHandler(t *testing.T) {
	settings := &fakeStoreSettingsAPI{result: serviceability.StoreSettingsSnapshot{
		StoreID:    "10000000-0000-4000-8000-000000000024",
		OutletID:   "10000000-0000-4000-8000-000000000025",
		Configured: true, Version: 1,
		LegalName:        "Pilot Supermarket Private Limited",
		SupportPhoneE164: "+919876543210",
		AddressLine1:     "12 Market Road", City: "Kottayam",
		State: "Kerala", PostalCode: "686001",
		TimeZone: "Asia/Kolkata", OpensAtLocal: "08:00", ClosesAtLocal: "22:00",
	}}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                          fixedHTTPTestNow,
		OperatorStoreSettingsService: settings,
	})

	readRequest := httptest.NewRequest(http.MethodGet, "/v1/operator/store-settings", nil)
	readRequest.Header.Set(api.RequestIDHeader, "10000000-0000-4000-8000-000000000026")
	readRequest.Header.Set("X-Device-Binding-Proof", "v1:binding:secret")
	readResponse := httptest.NewRecorder()
	server.ServeHTTP(readResponse, readRequest)
	if readResponse.Code != http.StatusOK || settings.readCalls != 1 ||
		settings.lastAuthorization.Capability != "commercial.configuration.read" {
		t.Fatalf("read status=%d calls=%d auth=%#v body=%s", readResponse.Code, settings.readCalls, settings.lastAuthorization, readResponse.Body.String())
	}

	updateRequest := httptest.NewRequest(http.MethodPut, "/v1/operator/store-settings", strings.NewReader(`{
		"expected_version":0,
		"legal_name":"Pilot Supermarket Private Limited",
		"support_phone_e164":"+919876543210",
		"address_line_1":"12 Market Road",
		"city":"Kottayam",
		"state":"Kerala",
		"postal_code":"686001",
		"time_zone":"Asia/Kolkata",
		"opens_at_local":"08:00",
		"closes_at_local":"22:00"
	}`))
	updateRequest.Header.Set(api.RequestIDHeader, "10000000-0000-4000-8000-000000000027")
	updateRequest.Header.Set("X-Device-Binding-Proof", "v1:binding:secret")
	updateRequest.Header.Set("Idempotency-Key", "operator-store-settings-0001")
	updateResponse := httptest.NewRecorder()
	server.ServeHTTP(updateResponse, updateRequest)
	if updateResponse.Code != http.StatusOK || settings.updateCalls != 1 ||
		settings.lastAuthorization.Capability != "operator.owner" ||
		settings.lastCommand.IdempotencyKey != "operator-store-settings-0001" {
		t.Fatalf("update status=%d calls=%d auth=%#v command=%#v body=%s", updateResponse.Code, settings.updateCalls, settings.lastAuthorization, settings.lastCommand, updateResponse.Body.String())
	}
}

func TestServerOperatorServiceabilityPolicyReadAndConfigureUseTheSamePersistedService(t *testing.T) {
	policy := &fakeServiceabilityPolicyAPI{result: serviceability.PolicySnapshot{
		StoreID:  "10000000-0000-4000-8000-000000000024",
		OutletID: "10000000-0000-4000-8000-000000000025",
		Version:  3, CenterLatitudeE7: 95940000,
		CenterLongitudeE7: 765238000, DeliveryRadiusMeters: 7500,
	}}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                                 fixedHTTPTestNow,
		OperatorServiceabilityPolicyService: policy,
	})

	readRequest := httptest.NewRequest(http.MethodGet, "/v1/operator/serviceability/policy", nil)
	readRequest.Header.Set(api.RequestIDHeader, "10000000-0000-4000-8000-000000000026")
	readRequest.Header.Set("X-Device-Binding-Proof", "v1:binding:secret")
	readResponse := httptest.NewRecorder()
	server.ServeHTTP(readResponse, readRequest)
	if readResponse.Code != http.StatusOK || policy.readCalls != 1 ||
		policy.lastAuthorization.Capability != "commercial.configuration.read" {
		t.Fatalf("read status=%d calls=%d auth=%#v body=%s",
			readResponse.Code, policy.readCalls, policy.lastAuthorization, readResponse.Body.String())
	}

	configureRequest := httptest.NewRequest(http.MethodPut, "/v1/operator/serviceability/policy", strings.NewReader(`{
		"expected_version":3,
		"center_latitude_e7":95940000,
		"center_longitude_e7":765238000,
		"delivery_radius_meters":7500
	}`))
	configureRequest.Header.Set(api.RequestIDHeader, "10000000-0000-4000-8000-000000000027")
	configureRequest.Header.Set("X-Device-Binding-Proof", "v1:binding:secret")
	configureRequest.Header.Set("Idempotency-Key", "operator-serviceability-policy-0001")
	configureResponse := httptest.NewRecorder()
	server.ServeHTTP(configureResponse, configureRequest)
	if configureResponse.Code != http.StatusOK || policy.configureCalls != 1 ||
		policy.lastAuthorization.Capability != "operator.owner" ||
		policy.lastCommand.IdempotencyKey != "operator-serviceability-policy-0001" {
		t.Fatalf("configure status=%d calls=%d auth=%#v command=%#v body=%s",
			configureResponse.Code, policy.configureCalls, policy.lastAuthorization,
			policy.lastCommand, configureResponse.Body.String())
	}
}

func TestServerAuthRoutesOTPFailClosedWithoutConfiguredService(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{Now: fixedHTTPTestNow, IdempotencyStore: idempotency.NewMemoryStore()})
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"phone_e164":"+919876543210","purpose":"login","client_surface":"customer_app"}`))
	request.Header.Set(idempotency.Header, "send-idem-key-b")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "auth.provider_unavailable_fail_closed")
}

func TestServerAuthRoutesRejectOversizedBodiesBeforeServices(t *testing.T) {
	otpService := &fakeHTTPOTPService{}
	sessionService := &fakeHTTPSessionService{}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:              fixedHTTPTestNow,
		OTPService:       otpService,
		SessionService:   sessionService,
		IdempotencyStore: idempotency.NewMemoryStore(),
	})

	otpBody := `{"phone_e164":"+919876543210","purpose":"login","client_surface":"customer_app","device_binding_proof":"` + strings.Repeat("a", 70*1024) + `"}`
	otpRequest := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(otpBody))
	otpRequest.Header.Set(idempotency.Header, "send-body-limit-key")
	otpResponse := httptest.NewRecorder()

	server.ServeHTTP(otpResponse, otpRequest)

	assertProblem(t, otpResponse, http.StatusRequestEntityTooLarge, "request.body_too_large")
	if otpService.sendCalls != 0 {
		t.Fatalf("OTP send service calls = %d, want 0 for oversized body", otpService.sendCalls)
	}

	sessionBody := `{"client_surface":"customer_app","device_binding_proof":"` + strings.Repeat("a", 70*1024) + `"}`
	sessionRequest := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(sessionBody))
	sessionRequest.Header.Set(idempotency.Header, "session-context-body-limit-key")
	sessionRequest.Header.Set("Authorization", "Bearer current-session-proof")
	sessionResponse := httptest.NewRecorder()

	server.ServeHTTP(sessionResponse, sessionRequest)

	assertProblem(t, sessionResponse, http.StatusRequestEntityTooLarge, "request.body_too_large")
	if sessionService.lastContext.RequestID != "" {
		t.Fatalf("session context service request = %#v, want no call for oversized body", sessionService.lastContext)
	}
}

func TestServerAuthRoutesOTPRequireIdempotencyKey(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{Now: fixedHTTPTestNow, OTPService: &fakeHTTPOTPService{}})
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"phone_e164":"+919876543210","purpose":"login","client_surface":"customer_app"}`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusBadRequest, "idempotency.key_missing")
}

func TestServerAuthRoutesOTPReplayAndKeyReuseUseIdempotencyStore(t *testing.T) {
	service := &fakeHTTPOTPService{sendResult: authstepup.OTPSendResponse{
		ProofFlowRef:      "opaque-kratos-flow-ref",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  300,
		RetryAfterSeconds: 30,
	}}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		OTPService:             service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	body := `{"phone_e164":"+919876543210","purpose":"login","client_surface":"customer_app"}`
	first := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(body))
	first.Header.Set(idempotency.Header, "send-replay-key")
	firstResponse := httptest.NewRecorder()
	server.ServeHTTP(firstResponse, first)
	if firstResponse.Code != http.StatusAccepted {
		t.Fatalf("first OTP send status = %d, want 202: %s", firstResponse.Code, firstResponse.Body.String())
	}

	replay := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"client_surface":"customer_app","phone_e164":"+919876543210","purpose":"login"}`))
	replay.Header.Set(idempotency.Header, "send-replay-key")
	replayResponse := httptest.NewRecorder()
	server.ServeHTTP(replayResponse, replay)
	if replayResponse.Code != http.StatusAccepted ||
		replayResponse.Header().Get("X-Zapna-Idempotency-Replayed") != "true" ||
		replayResponse.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("replay OTP send status/headers = %d/%q/%q, body=%s", replayResponse.Code, replayResponse.Header().Get("X-Zapna-Idempotency-Replayed"), replayResponse.Header().Get("Idempotency-Replayed"), replayResponse.Body.String())
	}
	if service.sendCalls != 1 {
		t.Fatalf("OTP send service calls = %d, want exactly one side effect", service.sendCalls)
	}

	reuse := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"phone_e164":"+919876543211","purpose":"login","client_surface":"customer_app"}`))
	reuse.Header.Set(idempotency.Header, "send-replay-key")
	reuseResponse := httptest.NewRecorder()
	server.ServeHTTP(reuseResponse, reuse)
	assertProblem(t, reuseResponse, http.StatusConflict, "idempotency.key_reuse")
}

func TestServerAuthRoutesOTPVerifyResourceRefreshReturnsFreshNativeSessionOnExactRetry(t *testing.T) {
	now := fixedHTTPTestNow()
	service := &fakeHTTPOTPService{verifyResult: authstepup.OTPVerifyResponse{SessionToken: "opaque-first-response-session", IdentityContext: authstepup.OTPIdentityContext{
		ActorID:        "11111111-1111-4111-8111-111111111111",
		ActorType:      authstepup.ActorTypeCustomer,
		AssuranceLevel: authstepup.AssuranceLevel1,
		RiskLevel:      "low",
		ExpiresAt:      now.Add(10 * time.Minute),
	}}}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    func() time.Time { return now },
		OTPService:             service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	body := `{"proof_flow_ref":"opaque-kratos-flow-ref","otp_code":"123456","device_binding_proof":"opaque-client-proof","client_surface":"customer_app","app_version":"1.0.0","runtime_version":"1.0.0"}`
	first := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/verify", strings.NewReader(body))
	first.Header.Set(idempotency.Header, "verify-replay-key")
	first.Header.Set("Authorization", "Bearer current-session-proof-a")
	first.Header.Set("X-Zapna-Proof-Flow-TTL-Seconds", "300")
	firstResponse := httptest.NewRecorder()
	server.ServeHTTP(firstResponse, first)
	if firstResponse.Code != http.StatusOK {
		t.Fatalf("first OTP verify status = %d, want 200: %s", firstResponse.Code, firstResponse.Body.String())
	}
	if firstResponse.Header().Get(authstepup.NativeSessionHeader) != "opaque-first-response-session" {
		t.Fatalf("first OTP verify did not return native session header")
	}

	exactRetry := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/verify", strings.NewReader(body))
	exactRetry.Header.Set(idempotency.Header, "verify-replay-key")
	exactRetry.Header.Set("Authorization", "Bearer current-session-proof-a")
	exactRetry.Header.Set("X-Zapna-Proof-Flow-TTL-Seconds", "300")
	exactRetryResponse := httptest.NewRecorder()
	server.ServeHTTP(exactRetryResponse, exactRetry)
	if exactRetryResponse.Code != http.StatusOK ||
		exactRetryResponse.Header().Get(authstepup.NativeSessionHeader) != "opaque-first-response-session" {
		t.Fatalf("exact retry status/session = %d/%q: %s", exactRetryResponse.Code, exactRetryResponse.Header().Get(authstepup.NativeSessionHeader), exactRetryResponse.Body.String())
	}
	if exactRetryResponse.Header().Get("X-Zapna-Idempotency-Replayed") != "" {
		t.Fatalf("resource refresh incorrectly replayed a stored response")
	}
	if service.verifyCalls != 2 {
		t.Fatalf("OTP verify service calls = %d, want a fresh session on retry", service.verifyCalls)
	}
}

func TestAuthOTPVerifyRateLimitUsesCommittedServerWindowWithoutClientTTL(t *testing.T) {
	service := &fakeHTTPOTPService{verifyResult: authstepup.OTPVerifyResponse{IdentityContext: authstepup.OTPIdentityContext{
		ActorID:        "11111111-1111-4111-8111-111111111111",
		ActorType:      authstepup.ActorTypeCustomer,
		AssuranceLevel: authstepup.AssuranceLevel1,
		RiskLevel:      "low",
		ExpiresAt:      fixedHTTPTestNow().Add(10 * time.Minute),
	}}}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		OTPService:             service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/verify", strings.NewReader(`{"proof_flow_ref":"opaque-kratos-flow-ref","otp_code":"123456","device_binding_proof":"opaque-client-proof","client_surface":"customer_app","app_version":"1.0.0","runtime_version":"1.0.0"}`))
	request.Header.Set(idempotency.Header, "verify-missing-ttl-key")
	request.Header.Set("Authorization", "Bearer current-session-proof")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("OTP verify without client TTL status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if service.verifyCalls != 1 {
		t.Fatalf("OTP verify service calls = %d, want 1 with committed server window", service.verifyCalls)
	}
}

func TestAuthOTPVerifyRateLimitUsesProofFlowBucket(t *testing.T) {
	service := &fakeHTTPOTPService{verifyResult: authstepup.OTPVerifyResponse{IdentityContext: authstepup.OTPIdentityContext{
		ActorID:        "11111111-1111-4111-8111-111111111111",
		ActorType:      authstepup.ActorTypeCustomer,
		AssuranceLevel: authstepup.AssuranceLevel1,
		RiskLevel:      "low",
		ExpiresAt:      fixedHTTPTestNow().Add(10 * time.Minute),
	}}}
	writer := &audit.MemoryWriter{}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		OTPService:             service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: writer,
	})
	var limited *httptest.ResponseRecorder
	for i := 0; i <= 5; i++ {
		request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/verify", strings.NewReader(`{"proof_flow_ref":"opaque-kratos-flow-ref","otp_code":"123456","device_binding_proof":"opaque-client-proof","client_surface":"customer_app","app_version":"1.0.0","runtime_version":"1.0.0"}`))
		request.Header.Set(idempotency.Header, "verify-proof-flow-key-"+strconv.Itoa(i))
		request.Header.Set("Authorization", "Bearer current-session-proof")
		request.Header.Set("X-Zapna-Proof-Flow-TTL-Seconds", "120")
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if i < 5 && response.Code != http.StatusOK {
			t.Fatalf("OTP verify request %d status = %d, want 200: %s", i+1, response.Code, response.Body.String())
		}
		if i == 5 {
			limited = response
		}
	}
	assertProblem(t, limited, http.StatusTooManyRequests, "auth.otp_max_attempts")
	if service.verifyCalls != 5 {
		t.Fatalf("OTP verify service calls = %d, want exactly 5 before proof-flow bucket denial", service.verifyCalls)
	}

	differentFlow := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/verify", strings.NewReader(`{"proof_flow_ref":"different-kratos-flow-ref","otp_code":"123456","device_binding_proof":"opaque-client-proof","client_surface":"customer_app","app_version":"1.0.0","runtime_version":"1.0.0"}`))
	differentFlow.Header.Set(idempotency.Header, "verify-proof-flow-key-different")
	differentFlow.Header.Set("Authorization", "Bearer current-session-proof")
	differentFlow.Header.Set("X-Zapna-Proof-Flow-TTL-Seconds", "120")
	differentFlowResponse := httptest.NewRecorder()
	server.ServeHTTP(differentFlowResponse, differentFlow)
	if differentFlowResponse.Code != http.StatusOK {
		t.Fatalf("different proof-flow status = %d, want 200: %s", differentFlowResponse.Code, differentFlowResponse.Body.String())
	}
}

func TestAuthOTPVerifyRateLimitIgnoresClientSpoofedTTL(t *testing.T) {
	now := fixedHTTPTestNow()
	service := &fakeHTTPOTPService{verifyResult: authstepup.OTPVerifyResponse{IdentityContext: authstepup.OTPIdentityContext{
		ActorID:        "11111111-1111-4111-8111-111111111111",
		ActorType:      authstepup.ActorTypeCustomer,
		AssuranceLevel: authstepup.AssuranceLevel1,
		RiskLevel:      "low",
		ExpiresAt:      now.Add(10 * time.Minute),
	}}}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    func() time.Time { return now },
		OTPService:             service,
		IdempotencyStore:       idempotency.NewMemoryStoreWithClock(func() time.Time { return now }),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	body := `{"proof_flow_ref":"opaque-kratos-flow-ref","otp_code":"123456","device_binding_proof":"opaque-client-proof","client_surface":"customer_app","app_version":"1.0.0","runtime_version":"1.0.0"}`
	for i := 0; i < 5; i++ {
		request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/verify", strings.NewReader(body))
		request.Header.Set(idempotency.Header, "verify-spoofed-ttl-key-"+strconv.Itoa(i))
		request.Header.Set("Authorization", "Bearer current-session-proof")
		request.Header.Set("X-Zapna-Proof-Flow-TTL-Seconds", "1")
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("OTP verify request %d status = %d, want 200: %s", i+1, response.Code, response.Body.String())
		}
	}
	now = now.Add(2 * time.Second)
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/verify", strings.NewReader(body))
	request.Header.Set(idempotency.Header, "verify-spoofed-ttl-key-limited")
	request.Header.Set("Authorization", "Bearer current-session-proof")
	request.Header.Set("X-Zapna-Proof-Flow-TTL-Seconds", "1")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusTooManyRequests, "auth.otp_max_attempts")
	if service.verifyCalls != 5 {
		t.Fatalf("OTP verify service calls = %d, want committed-window denial after 5 successes", service.verifyCalls)
	}
}

func TestRouteAuthorizationDeniesHiddenObjectBeforeHandlerAndAudits(t *testing.T) {
	writer := &audit.MemoryWriter{}
	record := api.RouteRecord{
		Method:          http.MethodPost,
		Path:            "/v1/auth/step-up/challenges",
		OperationID:     "createAuthStepUpChallenge",
		Capability:      "auth.step_up.challenge.create",
		TenantSource:    api.TenantSourceObjectLookup,
		ObjectPredicate: "step_up_target",
		AuditEvent:      "auth.step_up.challenge_created",
	}
	called := false
	handler := withRouteAuthorization(record, Options{
		Environment:            api.EnvironmentProduction,
		IdempotencyAuditWriter: writer,
		RouteSecurityResolver: func(_ *http.Request, _ api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID:                  "11111111-1111-4111-8111-111111111111",
					Type:                "customer",
					TenantID:            "00000000-0000-4000-8000-000000000001",
					MembershipTenantIDs: []string{"00000000-0000-4000-8000-000000000001"},
					Capabilities:        []string{"auth.step_up.challenge.create"},
				},
				TenantInput: authz.TenantResolutionInput{
					ObjectTenantID: "00000000-0000-4000-8000-000000000002",
				},
				Object: authz.Object{
					ID:           "target-1",
					Type:         "step_up_target",
					TenantID:     "00000000-0000-4000-8000-000000000002",
					OwnerActorID: "22222222-2222-4222-8222-222222222222",
					Exists:       true,
				},
			}, nil
		},
	}, func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/step-up/challenges", strings.NewReader(`{"action_key":"payment_method_remove","target_type":"wallet","target_id":"target-1","device_binding_proof":"proof"}`))
	request.Header.Set(api.RequestIDHeader, "44444444-4444-4444-8444-444444444444")
	response := httptest.NewRecorder()

	correlationMiddleware(http.HandlerFunc(handler)).ServeHTTP(response, request)

	assertProblem(t, response, http.StatusNotFound, "object.not_found")
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("hidden object problem is not JSON: %v", err)
	}
	for _, key := range []string{"authz_outcome", "target_tenant_hint", "response_shape_code"} {
		if _, ok := problem.Meta[key]; ok {
			t.Fatalf("hidden object response leaked %s in meta: %#v", key, problem.Meta)
		}
	}
	if called {
		t.Fatalf("handler was called after hidden object denial")
	}
	if len(writer.Entries) != 1 || writer.Entries[0].Action != "authorization.object_hidden.denied" {
		t.Fatalf("hidden object audit entries = %#v", writer.Entries)
	}
	if writer.Entries[0].SafeDiff["route_operation_id"] != "createAuthStepUpChallenge" {
		t.Fatalf("hidden object audit safe_diff route_operation_id = %#v", writer.Entries[0].SafeDiff)
	}
}

func TestRouteAuthorizationAuditsNonHiddenDenialsBeforeHandler(t *testing.T) {
	tests := []struct {
		name             string
		record           api.RouteRecord
		security         RouteSecurityContext
		wantStatus       int
		wantProblemCode  string
		wantAuditAction  string
		wantAuditReason  string
		wantAuditTenant  string
		wantAuditTarget  string
		wantAuditOutcome string
	}{
		{
			name: "tenant required",
			record: api.RouteRecord{
				Method:       http.MethodPost,
				Path:         "/v1/test/tenant-required",
				OperationID:  "testTenantRequiredRoute",
				Capability:   "test.route.mutate",
				TenantSource: api.TenantSourceJWTMembership,
				AuditEvent:   "test.route.denied",
			},
			security: RouteSecurityContext{
				Actor: authz.Actor{
					ID:           "11111111-1111-4111-8111-111111111111",
					Type:         "customer",
					Capabilities: []string{"test.route.mutate"},
				},
			},
			wantStatus:       http.StatusBadRequest,
			wantProblemCode:  "tenant.required",
			wantAuditAction:  "authorization.route.denied",
			wantAuditReason:  "tenant.required",
			wantAuditTenant:  coredb.PlatformTenantID,
			wantAuditOutcome: "deny",
		},
		{
			name: "capability denied",
			record: api.RouteRecord{
				Method:       http.MethodPost,
				Path:         "/v1/test/capability-denied",
				OperationID:  "testCapabilityDeniedRoute",
				Capability:   "test.route.mutate",
				TenantSource: api.TenantSourceJWTMembership,
				AuditEvent:   "test.route.denied",
			},
			security: RouteSecurityContext{
				Actor: authz.Actor{
					ID:                  "11111111-1111-4111-8111-111111111112",
					Type:                "customer",
					TenantID:            "22222222-2222-4222-8222-222222222222",
					MembershipTenantIDs: []string{"22222222-2222-4222-8222-222222222222"},
				},
				TenantInput: authz.TenantResolutionInput{
					AuthenticatedTenantID: "22222222-2222-4222-8222-222222222222",
				},
			},
			wantStatus:       http.StatusForbidden,
			wantProblemCode:  "auth.capability_denied",
			wantAuditAction:  "authorization.route.denied",
			wantAuditReason:  "auth.capability_denied",
			wantAuditTenant:  "22222222-2222-4222-8222-222222222222",
			wantAuditOutcome: "deny",
		},
		{
			name: "object predicate denied",
			record: api.RouteRecord{
				Method:          http.MethodPost,
				Path:            "/v1/test/object-denied",
				OperationID:     "testObjectDeniedRoute",
				Capability:      "test.route.mutate",
				TenantSource:    api.TenantSourceObjectLookup,
				ObjectPredicate: "step_up_target",
				AuditEvent:      "test.route.denied",
			},
			security: RouteSecurityContext{
				Actor: authz.Actor{
					ID:                  "11111111-1111-4111-8111-111111111113",
					Type:                "customer",
					TenantID:            "22222222-2222-4222-8222-222222222223",
					Capabilities:        []string{"test.route.mutate"},
					MembershipTenantIDs: []string{"22222222-2222-4222-8222-222222222223"},
				},
				TenantInput: authz.TenantResolutionInput{
					ObjectTenantID: "22222222-2222-4222-8222-222222222223",
				},
				Object: authz.Object{
					ID:           "object-denied-target",
					Type:         "step_up_target",
					TenantID:     "22222222-2222-4222-8222-222222222223",
					OwnerActorID: "33333333-3333-4333-8333-333333333333",
					Exists:       true,
				},
			},
			wantStatus:       http.StatusForbidden,
			wantProblemCode:  "auth.capability_denied",
			wantAuditAction:  "authorization.object.denied",
			wantAuditReason:  "permission.denied",
			wantAuditTenant:  "22222222-2222-4222-8222-222222222223",
			wantAuditTarget:  "object-denied-target",
			wantAuditOutcome: "deny",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writer := &audit.MemoryWriter{}
			called := false
			handler := withRouteAuthorization(test.record, Options{
				Environment:            api.EnvironmentProduction,
				IdempotencyAuditWriter: writer,
				RouteSecurityResolver: func(_ *http.Request, _ api.RouteRecord) (RouteSecurityContext, error) {
					return test.security, nil
				},
			}, func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			})
			request := httptest.NewRequest(test.record.Method, test.record.Path, strings.NewReader(`{"ok":true}`))
			request.Header.Set(api.RequestIDHeader, "44444444-4444-4444-8444-444444444445")
			response := httptest.NewRecorder()

			handler(response, request)

			assertProblem(t, response, test.wantStatus, test.wantProblemCode)
			if called {
				t.Fatalf("handler was called after %s denial", test.name)
			}
			if len(writer.Entries) != 1 {
				t.Fatalf("audit entries = %#v, want one denial audit", writer.Entries)
			}
			entry := writer.Entries[0]
			if entry.Action != test.wantAuditAction || entry.Decision != "deny" || entry.Reason != test.wantAuditReason {
				t.Fatalf("audit entry = %#v, want %s deny/%s", entry, test.wantAuditAction, test.wantAuditReason)
			}
			if entry.TenantID != test.wantAuditTenant {
				t.Fatalf("audit tenant = %q, want %q", entry.TenantID, test.wantAuditTenant)
			}
			if test.wantAuditTarget != "" && entry.TargetID != test.wantAuditTarget {
				t.Fatalf("audit target = %q, want %q", entry.TargetID, test.wantAuditTarget)
			}
			if entry.SafeDiff["route_operation_id"] != test.record.OperationID || entry.SafeDiff["authz_outcome"] != test.wantAuditOutcome {
				t.Fatalf("audit safe_diff = %#v, want route operation and outcome", entry.SafeDiff)
			}
		})
	}
}

func TestAuthRoutesRateLimitBeforeServiceAndAuditOverage(t *testing.T) {
	service := &fakeHTTPOTPService{sendResult: authstepup.OTPSendResponse{
		ProofFlowRef:      "opaque-kratos-flow-ref",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  300,
		RetryAfterSeconds: 30,
	}}
	writer := &audit.MemoryWriter{}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		OTPService:             service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: writer,
	})

	var limited *httptest.ResponseRecorder
	for i := 0; i <= 3; i++ {
		request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"phone_e164":"+919876543210","purpose":"login","client_surface":"customer_app"}`))
		request.Header.Set(idempotency.Header, "send-rate-limit-0"+strconv.Itoa(i))
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if i < 3 && response.Code != http.StatusAccepted {
			t.Fatalf("OTP send request %d status = %d, want 202: %s", i+1, response.Code, response.Body.String())
		}
		if i == 3 {
			limited = response
		}
	}

	assertProblem(t, limited, http.StatusTooManyRequests, "auth.rate_limited")
	if service.sendCalls != 3 {
		t.Fatalf("OTP send service calls = %d, want exactly 3 before rate-limit denial", service.sendCalls)
	}
	if len(writer.Entries) == 0 {
		t.Fatalf("rate-limit denial did not write audit entry")
	}
	entry := writer.Entries[len(writer.Entries)-1]
	if entry.Action != "rate_limit.exceeded" || entry.Decision != "deny" || entry.IdempotencyKey != "" ||
		entry.SafeDiff["rate_limit_policy"] != "auth.otp_send.phone_purpose.10m.v1" {
		t.Fatalf("rate-limit audit entry = %#v", entry)
	}
}

func TestAuthOTPSendRateLimitUsesPhonePurposeBucket(t *testing.T) {
	t.Run("same phone across IPs shares bucket", func(t *testing.T) {
		service := &fakeHTTPOTPService{sendResult: authstepup.OTPSendResponse{
			ProofFlowRef:      "opaque-kratos-flow-ref",
			DeliveryHint:      "if_allowed",
			ExpiresInSeconds:  300,
			RetryAfterSeconds: 30,
		}}
		server := NewWithOptions(testBuildInfo(), Options{
			Now:                    fixedHTTPTestNow,
			OTPService:             service,
			IdempotencyStore:       idempotency.NewMemoryStore(),
			IdempotencyAuditWriter: &audit.MemoryWriter{},
		})
		var limited *httptest.ResponseRecorder
		for i := 0; i <= 3; i++ {
			request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"phone_e164":"+919876543210","purpose":"login","client_surface":"customer_app"}`))
			request.RemoteAddr = "203.0.113." + strconv.Itoa(10+i) + ":12345"
			request.Header.Set(idempotency.Header, "send-phone-shared-"+strconv.Itoa(i))
			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)
			if i < 3 && response.Code != http.StatusAccepted {
				t.Fatalf("OTP send request %d status = %d, want 202: %s", i+1, response.Code, response.Body.String())
			}
			if i == 3 {
				limited = response
			}
		}
		assertProblem(t, limited, http.StatusTooManyRequests, "auth.rate_limited")
		if service.sendCalls != 3 {
			t.Fatalf("OTP send service calls = %d, want exactly 3 before shared phone bucket denial", service.sendCalls)
		}
	})

	t.Run("different phones on one IP use separate buckets", func(t *testing.T) {
		service := &fakeHTTPOTPService{sendResult: authstepup.OTPSendResponse{
			ProofFlowRef:      "opaque-kratos-flow-ref",
			DeliveryHint:      "if_allowed",
			ExpiresInSeconds:  300,
			RetryAfterSeconds: 30,
		}}
		server := NewWithOptions(testBuildInfo(), Options{
			Now:                    fixedHTTPTestNow,
			OTPService:             service,
			IdempotencyStore:       idempotency.NewMemoryStore(),
			IdempotencyAuditWriter: &audit.MemoryWriter{},
		})
		for i := 0; i < 3; i++ {
			request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"phone_e164":"+919876543210","purpose":"login","client_surface":"customer_app"}`))
			request.RemoteAddr = "203.0.113.50:12345"
			request.Header.Set(idempotency.Header, "send-one-ip-phone-a-"+strconv.Itoa(i))
			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)
			if response.Code != http.StatusAccepted {
				t.Fatalf("phone A request %d status = %d, want 202: %s", i+1, response.Code, response.Body.String())
			}
		}
		request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"phone_e164":"+919876543211","purpose":"login","client_surface":"customer_app"}`))
		request.RemoteAddr = "203.0.113.50:12345"
		request.Header.Set(idempotency.Header, "send-one-ip-phone-b")
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != http.StatusAccepted {
			t.Fatalf("different phone on same IP status = %d, want 202: %s", response.Code, response.Body.String())
		}
	})
}

func TestAuthRateLimitFailsClosedWhenRequiredAuditUnavailable(t *testing.T) {
	service := &fakeHTTPOTPService{sendResult: authstepup.OTPSendResponse{
		ProofFlowRef:      "opaque-kratos-flow-ref",
		DeliveryHint:      "if_allowed",
		ExpiresInSeconds:  300,
		RetryAfterSeconds: 30,
	}}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:              fixedHTTPTestNow,
		OTPService:       service,
		IdempotencyStore: idempotency.NewMemoryStore(),
	})

	var limited *httptest.ResponseRecorder
	for i := 0; i <= 3; i++ {
		request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", strings.NewReader(`{"phone_e164":"+919876543210","purpose":"login","client_surface":"customer_app"}`))
		request.Header.Set(idempotency.Header, "send-rate-limit-no-audit-"+strconv.Itoa(i))
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if i == 3 {
			limited = response
		}
	}

	assertProblem(t, limited, http.StatusInternalServerError, "system.internal")
}

func TestSessionContextRouteUsesDurableIdempotencyReplayAndConflict(t *testing.T) {
	now := fixedHTTPTestNow()
	tenantID := "22222222-2222-4222-8222-222222222222"
	service := &fakeHTTPSessionService{
		contextResult: authstepup.SessionContextResponse{
			ActorID:         "11111111-1111-4111-8111-111111111111",
			ActorType:       authstepup.ActorTypeCustomer,
			TenantID:        &tenantID,
			DeviceBindingID: "33333333-3333-4333-8333-333333333333",
			AssuranceLevel:  authstepup.AssuranceLevel2,
			Capabilities:    []string{"customer.account.read"},
			ExpiresAt:       now.Add(30 * time.Minute),
		},
	}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    func() time.Time { return now },
		SessionService:         service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	body := `{"client_surface":"customer_app","device_binding_proof":"opaque-client-proof"}`
	first := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(body))
	first.Header.Set(idempotency.Header, "session-context-route-replay")
	first.Header.Set("Authorization", "Bearer current-session-proof")
	firstResponse := httptest.NewRecorder()
	server.ServeHTTP(firstResponse, first)
	if firstResponse.Code != http.StatusOK {
		t.Fatalf("first session context status = %d, want 200: %s", firstResponse.Code, firstResponse.Body.String())
	}

	replay := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(body))
	replay.Header.Set(idempotency.Header, "session-context-route-replay")
	replay.Header.Set("Authorization", "Bearer current-session-proof")
	replayResponse := httptest.NewRecorder()
	server.ServeHTTP(replayResponse, replay)
	if replayResponse.Code != http.StatusOK ||
		replayResponse.Header().Get("X-Zapna-Idempotency-Replayed") != "true" ||
		replayResponse.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("session context replay response = %d headers=%q/%q body=%s", replayResponse.Code, replayResponse.Header().Get("X-Zapna-Idempotency-Replayed"), replayResponse.Header().Get("Idempotency-Replayed"), replayResponse.Body.String())
	}
	if service.contextCalls != 1 {
		t.Fatalf("session context service calls = %d, want exactly one side effect", service.contextCalls)
	}

	conflict := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(`{"client_surface":"customer_app","device_binding_proof":"different-proof"}`))
	conflict.Header.Set(idempotency.Header, "session-context-route-replay")
	conflict.Header.Set("Authorization", "Bearer current-session-proof")
	conflictResponse := httptest.NewRecorder()
	server.ServeHTTP(conflictResponse, conflict)
	assertProblem(t, conflictResponse, http.StatusConflict, "idempotency.key_reuse")
	if service.contextCalls != 1 {
		t.Fatalf("session context conflict service calls = %d, want still one", service.contextCalls)
	}
}

func TestRouteSecurityControlsAuthorizeBeforeIdempotencyKeyValidation(t *testing.T) {
	record := routeRecordsByKey(api.RuntimeRouteRecords(testBuildInfo()))[routeKey(http.MethodPost, "/v1/auth/session/context")]
	securityResolverCalls := 0
	handlerCalls := 0
	handler := withRouteSecurityControls(record, Options{
		RouteSecurityResolver: func(r *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
			securityResolverCalls++
			return defaultLocalRouteSecurityContext(r, record), nil
		},
	}, ratelimit.NewLimiter(), func(w http.ResponseWriter, r *http.Request) {
		handlerCalls++
		w.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(`{"client_surface":"customer_app"}`))
	response := httptest.NewRecorder()
	correlationMiddleware(http.HandlerFunc(handler)).ServeHTTP(response, request)

	assertProblem(t, response, http.StatusBadRequest, "idempotency.key_missing")
	if securityResolverCalls != 1 {
		t.Fatalf("security resolver calls = %d, want authorization before idempotency key validation", securityResolverCalls)
	}
	if handlerCalls != 0 {
		t.Fatalf("handler calls = %d, want request blocked before handler", handlerCalls)
	}
}

func TestRouteIdempotencyUsesResolvedSecurityTenantAndActor(t *testing.T) {
	const (
		tenantID = "22222222-2222-4222-8222-222222222222"
		actorID  = "11111111-1111-4111-8111-111111111111"
	)
	record := api.RouteRecord{
		Method:           http.MethodPost,
		Path:             "/v1/test/idempotent",
		OperationID:      "testIdempotentRoute",
		Capability:       "test.route.mutate",
		TenantSource:     api.TenantSourceJWTMembership,
		IdempotencyScope: "test.route.mutate.v1",
	}
	store := &capturingIdempotencyStore{MemoryStore: idempotency.NewMemoryStore()}
	handlerCalls := 0
	handler := withRouteSecurityControls(record, Options{
		IdempotencyStore:       store,
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		RouteSecurityResolver: func(_ *http.Request, _ api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID:                  actorID,
					Type:                "customer",
					TenantID:            tenantID,
					MembershipTenantIDs: []string{tenantID},
					Capabilities:        []string{"test.route.mutate"},
				},
				TenantInput: authz.TenantResolutionInput{
					AuthenticatedTenantID: tenantID,
				},
			}, nil
		},
	}, ratelimit.NewLimiter(), func(w http.ResponseWriter, r *http.Request) {
		handlerCalls++
		w.WriteHeader(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodPost, "/v1/test/idempotent", strings.NewReader(`{"ok":true}`))
	request.Header.Set(idempotency.Header, "resolved-tenant-actor-key")
	response := httptest.NewRecorder()
	handler(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("idempotent route status = %d, want 204: %s", response.Code, response.Body.String())
	}
	if handlerCalls != 1 {
		t.Fatalf("handler calls = %d, want 1", handlerCalls)
	}
	if len(store.began) != 1 {
		t.Fatalf("captured idempotency begins = %#v", store.began)
	}
	if store.began[0].TenantID != tenantID || store.began[0].ActorID != actorID || store.began[0].ActorType != "customer" {
		t.Fatalf("idempotency identity = tenant %q actor %q/%q, want resolved security context", store.began[0].TenantID, store.began[0].ActorID, store.began[0].ActorType)
	}
}

func TestSessionContextIdempotencyDoesNotReplayAcrossBearerEvidence(t *testing.T) {
	now := fixedHTTPTestNow()
	tenantID := "22222222-2222-4222-8222-222222222222"
	service := &fakeHTTPSessionService{
		contextResult: authstepup.SessionContextResponse{
			ActorID:         "11111111-1111-4111-8111-111111111111",
			ActorType:       authstepup.ActorTypeCustomer,
			TenantID:        &tenantID,
			DeviceBindingID: "33333333-3333-4333-8333-333333333333",
			AssuranceLevel:  authstepup.AssuranceLevel2,
			Capabilities:    []string{"customer.account.read"},
			ExpiresAt:       now.Add(30 * time.Minute),
		},
	}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    func() time.Time { return now },
		SessionService:         service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	body := `{"client_surface":"customer_app","device_binding_proof":"opaque-client-proof"}`
	first := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(body))
	first.Header.Set(idempotency.Header, "session-context-cross-actor-key")
	first.Header.Set("Authorization", "Bearer current-session-proof-a")
	firstResponse := httptest.NewRecorder()
	server.ServeHTTP(firstResponse, first)
	if firstResponse.Code != http.StatusOK {
		t.Fatalf("first session context status = %d, want 200: %s", firstResponse.Code, firstResponse.Body.String())
	}

	crossBearer := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(body))
	crossBearer.Header.Set(idempotency.Header, "session-context-cross-actor-key")
	crossBearer.Header.Set("Authorization", "Bearer current-session-proof-b")
	crossBearerResponse := httptest.NewRecorder()
	server.ServeHTTP(crossBearerResponse, crossBearer)

	assertProblem(t, crossBearerResponse, http.StatusConflict, "idempotency.key_reuse")
	if crossBearerResponse.Header().Get("X-Zapna-Idempotency-Replayed") != "" ||
		crossBearerResponse.Header().Get("Idempotency-Replayed") != "" {
		t.Fatalf("cross-bearer request must not receive replay headers: %#v", crossBearerResponse.Header())
	}
	if service.contextCalls != 1 {
		t.Fatalf("session context service calls = %d, want still one", service.contextCalls)
	}
}

func TestRequiredVersionPolicyAndBlockedClientMetaRoutes(t *testing.T) {
	server := New(testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/v1/_meta/version-policy?app=customer&platform=android&native_version=1.0.0&build_number=1&runtime_version=1.0.0&update_channel=production&api_client_version=1.0.0", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("version-policy status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("version-policy Cache-Control = %q, want no-store", response.Header().Get("Cache-Control"))
	}
	var policy api.VersionPolicyEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &policy); err != nil {
		t.Fatalf("version-policy body is not JSON: %v", err)
	}
	if policy.App != "customer" || policy.Platform != "android" || policy.Support.SupportRoute != "/v1/_meta/support/blocked-client" {
		t.Fatalf("version-policy body = %#v", policy)
	}

	request = httptest.NewRequest(http.MethodGet, validBlockedClientSupportPath(), nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("blocked-client status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var support api.BlockedClientSupportEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &support); err != nil {
		t.Fatalf("blocked-client body is not JSON: %v", err)
	}
	if support.SupportCode != "mobile.force_upgrade_required" || support.Decision != "force_upgrade" || support.SupportURL == "" || support.StatusPageURL == "" {
		t.Fatalf("blocked-client body = %#v", support)
	}
	if len(support.AllowedActions) != 4 {
		t.Fatalf("blocked-client allowed actions = %#v", support.AllowedActions)
	}

	request = httptest.NewRequest(http.MethodGet, "/v1/_meta/support/blocked-client?app=driver&platform=android&decision=force_upgrade&support_code=mobile.force_upgrade_required", nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusBadRequest, "api.invalid_blocked_client_support_request")
}

func TestBlockedClientSupportEndpointEmitsAggregateReadSignal(t *testing.T) {
	before := apiversioning.BlockedClientSupportReadAggregateCount(
		apiversioning.MobileAppCustomer,
		apiversioning.MobilePlatformAndroid,
		string(apiversioning.DecisionForceUpgrade),
	)
	server := New(testBuildInfo())
	request := httptest.NewRequest(http.MethodGet, validBlockedClientSupportPath(), nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("blocked-client status = %d, want 200: %s", response.Code, response.Body.String())
	}
	after := apiversioning.BlockedClientSupportReadAggregateCount(
		apiversioning.MobileAppCustomer,
		apiversioning.MobilePlatformAndroid,
		string(apiversioning.DecisionForceUpgrade),
	)
	if after != before+1 {
		t.Fatalf("blocked-client support aggregate count = %d, want %d", after, before+1)
	}
	metrics := apiversioning.PrometheusMetricText()
	if !strings.Contains(metrics, `api_version_blocked_client_support_requests_total{app="customer",platform="android",decision="force_upgrade",support_code="mobile.force_upgrade_required"`) {
		t.Fatalf("support read metric missing aggregate labels: %s", metrics)
	}
	if strings.Contains(metrics, "request_id") {
		t.Fatalf("support read metric leaked request id: %s", metrics)
	}
}

func TestAdminRoutesRejectSpoofedHeadersWithoutTrustedResolver(t *testing.T) {
	store := apiversioning.NewMemoryAdminStore()
	service := apiversioning.NewAdminService(store, fixedHTTPTestNow)
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:  api.EnvironmentProduction,
		AdminService: &service,
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/admin/api-versioning/namespaces", nil)
	request.Header.Set("X-Zapna-Actor-ID", "00000000-0000-4000-8000-000000050001")
	request.Header.Set("X-Zapna-Actor-Type", apiversioning.ActorTypeHuman)
	request.Header.Set("X-Zapna-Capabilities", apiversioning.CapabilityAPIVersioningRead)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusUnauthorized, "auth.identity_session_invalid")
}

func TestAdminRoutesApplyRuntimeRateLimitPolicy(t *testing.T) {
	store := apiversioning.NewMemoryAdminStore()
	service := apiversioning.NewAdminService(store, fixedHTTPTestNow)
	writer := &audit.MemoryWriter{}
	now := time.Date(2026, 7, 2, 9, 15, 0, 0, time.UTC)
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:            api.EnvironmentProduction,
		AdminService:           &service,
		Now:                    func() time.Time { return now },
		IdempotencyAuditWriter: writer,
		AdminContextResolver: func(_ *http.Request, requestID string) (apiversioning.AdminRequestContext, error) {
			return apiversioning.AdminRequestContext{
				ActorID:      "00000000-0000-4000-8000-000000050001",
				ActorType:    apiversioning.ActorTypeHuman,
				RequestID:    requestID,
				Capabilities: []string{apiversioning.CapabilityAPIVersioningRead},
			}, nil
		},
	})

	var limited *httptest.ResponseRecorder
	for i := 0; i <= 300; i++ {
		request := httptest.NewRequest(http.MethodGet, "/v1/admin/api-versioning/namespaces", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if i < 300 && response.Code != http.StatusOK {
			t.Fatalf("admin read request %d status = %d, want 200: %s", i+1, response.Code, response.Body.String())
		}
		if i == 300 {
			limited = response
		}
	}

	assertProblem(t, limited, http.StatusTooManyRequests, "rate.limit_exceeded")
	if limited.Header().Get("X-Zapna-RateLimit-Policy") != "admin.read.default.v1" ||
		limited.Header().Get("X-Zapna-RateLimit-Policy-Version") != "1" ||
		limited.Header().Get("RateLimit-Limit") != "300" ||
		limited.Header().Get("RateLimit-Remaining") != "0" ||
		limited.Header().Get("RateLimit-Reset") == "" ||
		limited.Header().Get("Retry-After") == "" {
		t.Fatalf("admin rate limit headers missing policy/version semantics: %#v", limited.Header())
	}
}

func TestAdminReadRoutesPersistAccessAudit(t *testing.T) {
	store := apiversioning.NewMemoryAdminStore()
	store.Namespaces["00000000-0000-4000-8000-000000050201"] = apiversioning.AdminNamespace{
		NamespaceID:     "00000000-0000-4000-8000-000000050201",
		PathPrefix:      "/v1/admin-audit-test",
		APIMajor:        1,
		OwnerSpecID:     "V2-004",
		OwnerTeam:       "API Platform",
		Surface:         "admin",
		AllowedCallers:  []string{"platform_operator_with_capability"},
		Status:          "active",
		ExpectedVersion: 1,
	}
	service := apiversioning.NewAdminService(store, fixedHTTPTestNow)
	writer := &audit.MemoryWriter{}
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:            api.EnvironmentProduction,
		AdminService:           &service,
		IdempotencyAuditWriter: writer,
		AdminContextResolver: func(_ *http.Request, requestID string) (apiversioning.AdminRequestContext, error) {
			return apiversioning.AdminRequestContext{
				ActorID:      "00000000-0000-4000-8000-000000050001",
				ActorType:    apiversioning.ActorTypeHuman,
				RequestID:    requestID,
				Capabilities: []string{apiversioning.CapabilityAPIVersioningRead},
			}, nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/admin/api-versioning/namespaces", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("admin read status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if len(writer.Entries) != 1 {
		t.Fatalf("admin read audit entries = %#v", writer.Entries)
	}
	entry := writer.Entries[0]
	if entry.Action != "api_version.registry_viewed" || entry.Decision != "allow" || entry.Capability != apiversioning.CapabilityAPIVersioningRead {
		t.Fatalf("admin read audit entry = %#v", entry)
	}
	if entry.OperationID != "listAPIVersioningNamespaces" || entry.TargetType != "api_version_registry" || entry.TargetID != "namespaces" {
		t.Fatalf("admin read audit route target = %#v", entry)
	}
	if entry.ActorID != "00000000-0000-4000-8000-000000050001" || entry.RequestID == "" {
		t.Fatalf("admin read audit actor/request = %#v", entry)
	}
}

func TestAdminMutationRequiresDurableRouteIdempotencyStoreBeforeService(t *testing.T) {
	store := apiversioning.NewMemoryAdminStore()
	service := apiversioning.NewAdminService(store, fixedHTTPTestNow)
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:  api.EnvironmentProduction,
		AdminService: &service,
		AdminContextResolver: func(_ *http.Request, requestID string) (apiversioning.AdminRequestContext, error) {
			return apiversioning.AdminRequestContext{
				ActorID:        "00000000-0000-4000-8000-000000050001",
				ActorType:      apiversioning.ActorTypeHuman,
				RequestID:      requestID,
				IdempotencyKey: "namespace-http-key-001",
				Capabilities:   []string{apiversioning.CapabilityAPIVersioningNamespaceWrite},
				FreshStepUp:    true,
			}, nil
		},
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/admin/api-versioning/namespaces", strings.NewReader(`{
		"expected_version":0,
		"reason":"Add admin V2-004 test namespace",
		"namespace_id":"00000000-0000-4000-8000-000000050401",
		"path_prefix":"/v1/admin-idempotency-test",
		"owner_spec_id":"V2-004",
		"owner_team":"API Platform",
		"surface":"admin",
		"allowed_callers":["platform_operator_with_capability"],
		"allowed_template_values":{}
	}`))
	request.Header.Set(idempotency.Header, "namespace-http-key-001")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusInternalServerError, "system.internal")
	if len(store.Namespaces) != 0 || len(store.AuditPayloads) != 0 {
		t.Fatalf("admin mutation reached service without durable route idempotency store: namespaces=%#v audits=%#v", store.Namespaces, store.AuditPayloads)
	}
}

func TestAdminCompatibilityUsesTrustedResolverAndWindowFilters(t *testing.T) {
	windowStart := time.Date(2026, 6, 28, 0, 0, 0, 0, time.UTC)
	windowEnd := windowStart.Add(24 * time.Hour)
	store := apiversioning.NewMemoryAdminStore()
	store.CompatibilityBuckets = []apiversioning.CompatibilityAggregateBucket{
		{
			BucketStart:                 windowStart.Add(time.Hour),
			App:                         apiversioning.MobileAppCustomer,
			Platform:                    apiversioning.MobilePlatformAndroid,
			RoutePattern:                "/v1/_meta/version-policy",
			Method:                      http.MethodGet,
			Decision:                    string(apiversioning.DecisionForceUpgrade),
			VersionBucket:               "native:old runtime:1.0.0 client:1.0.0",
			RequestCount:                100,
			UnsupportedRequestCount:     10,
			DistinctInstallCountRounded: 100,
			PrivacyThresholdMet:         true,
			SourceWindowStart:           windowStart.Add(-24 * time.Hour),
			SourceWindowEnd:             windowStart,
		},
		{
			BucketStart:                 windowStart.Add(time.Hour),
			App:                         apiversioning.MobileAppCustomer,
			Platform:                    apiversioning.MobilePlatformAndroid,
			RoutePattern:                "/v1/_meta/version-policy",
			Method:                      http.MethodGet,
			Decision:                    string(apiversioning.DecisionAllow),
			VersionBucket:               "native:new runtime:1.0.0 client:1.0.0",
			RequestCount:                120,
			UnsupportedRequestCount:     0,
			DistinctInstallCountRounded: 100,
			PrivacyThresholdMet:         true,
			SourceWindowStart:           windowStart,
			SourceWindowEnd:             windowEnd,
		},
	}
	service := apiversioning.NewAdminService(store, fixedHTTPTestNow)
	writer := &audit.MemoryWriter{}
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:            api.EnvironmentProduction,
		AdminService:           &service,
		IdempotencyAuditWriter: writer,
		AdminContextResolver: func(_ *http.Request, requestID string) (apiversioning.AdminRequestContext, error) {
			return apiversioning.AdminRequestContext{
				ActorID:      "00000000-0000-4000-8000-000000050001",
				ActorType:    apiversioning.ActorTypeHuman,
				RequestID:    requestID,
				Capabilities: []string{apiversioning.CapabilityAPIVersioningRead},
			}, nil
		},
	})
	request := httptest.NewRequest(
		http.MethodGet,
		"/v1/admin/api-versioning/compatibility?app=customer&platform=android&window_start="+windowStart.Format(time.RFC3339)+"&window_end="+windowEnd.Format(time.RFC3339),
		nil,
	)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("compatibility status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "native:old") || !strings.Contains(response.Body.String(), "native:new") {
		t.Fatalf("compatibility response did not apply window filters: %s", response.Body.String())
	}
}

func TestVersionPolicyRejectsMalformedQueryAndStaysTenantSafe(t *testing.T) {
	server := New(testBuildInfo())

	request := httptest.NewRequest(http.MethodGet, "/v1/_meta/version-policy", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusBadRequest, "api.invalid_version_policy_request")

	request = httptest.NewRequest(http.MethodGet, "/v1/_meta/version-policy?app=driver&platform=android&native_version=1.0&build_number=1&runtime_version=1.0.0&update_channel=production&api_client_version=1.0.0", nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusBadRequest, "api.invalid_version_policy_request")

	request = httptest.NewRequest(http.MethodGet, "/v1/_meta/version-policy?app=customer&platform=android&native_version=1.0.0&build_number=1&runtime_version=1.0.0&update_channel=production&api_client_version=1.0.0", nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if strings.Contains(response.Body.String(), "tenant") || strings.Contains(response.Body.String(), "account") || strings.Contains(response.Body.String(), "install") {
		t.Fatalf("public version-policy leaked tenant/account/install details: %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"_meta"`) || strings.Contains(response.Body.String(), `"data"`) {
		t.Fatalf("version-policy response does not match V2-050 top-level shape: %s", response.Body.String())
	}
}

func TestVersionPolicyUsesProductionCompatibilityStateResolver(t *testing.T) {
	now := time.Date(2026, 6, 29, 9, 0, 0, 0, time.UTC)
	calls := 0
	server := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentProduction,
		Now:         func() time.Time { return now },
		CompatibilityStateResolver: compatibilityStateResolverFunc(func(_ context.Context, mobile apiversioning.MobileHeaders, route apiversioning.RouteContext, environment string) (apiversioning.CompatibilityState, error) {
			calls++
			if mobile.App != apiversioning.MobileAppCustomer || route.Pattern != "/v1/_meta/version-policy" || environment != apiversioning.EnvironmentProduction {
				t.Fatalf("resolver input mobile=%#v route=%#v environment=%q", mobile, route, environment)
			}
			return apiversioning.CompatibilityState{
				Policy: &apiversioning.CompatibilityPolicy{
					PolicyID:                     "policy-db",
					MinSupportedNativeVersion:    mustParseSemVerForHTTPTest(t, "2.4.0"),
					RecommendedNativeVersion:     mustParseSemVerForHTTPTest(t, "2.7.1"),
					MinSupportedRuntimeVersion:   mustParseSemVerForHTTPTest(t, "1.0.0"),
					MinSupportedAPIClientVersion: mustParseSemVerForHTTPTest(t, "1.0.0"),
					GraceStartedAt:               now.AddDate(0, 0, -31),
					GracePeriodDays:              30,
					DecisionMode:                 apiversioning.DecisionModeEnforce,
					StoreURL:                     "https://play.google.com/store/apps/details?id=in.zapna.customer",
					ReleaseNotesURL:              "https://docs.zapna.invalid/apps/customer/releases/2.7.1",
				},
				Registered: true,
			}, nil
		}),
	})

	request := httptest.NewRequest(http.MethodGet, validVersionPolicyPath(), nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("version-policy status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if calls != 1 {
		t.Fatalf("resolver calls = %d, want 1", calls)
	}
	if !strings.Contains(response.Body.String(), `"decision":"force_upgrade"`) ||
		!strings.Contains(response.Body.String(), `"min_supported_native_version":"2.4.0"`) ||
		strings.Contains(response.Body.String(), "default-customer-android") {
		t.Fatalf("version-policy did not use DB-backed resolver state: %s", response.Body.String())
	}
}

func TestVersionPolicyFailsClosedWhenProductionCompatibilityStateUnavailable(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentProduction,
		CompatibilityStateResolver: compatibilityStateResolverFunc(func(context.Context, apiversioning.MobileHeaders, apiversioning.RouteContext, string) (apiversioning.CompatibilityState, error) {
			return apiversioning.CompatibilityState{}, apiversioning.ErrCompatibilityStateUnavailable
		}),
	})

	request := httptest.NewRequest(http.MethodGet, validVersionPolicyPath(), nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "system.internal")
}

func TestProtectedRouteUsesRouteSpecificMinimumsFromCompatibilityState(t *testing.T) {
	now := time.Date(2026, 6, 29, 9, 0, 0, 0, time.UTC)
	server := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentProduction,
		Now:         func() time.Time { return now },
		CompatibilityStateResolver: compatibilityStateResolverFunc(func(_ context.Context, _ apiversioning.MobileHeaders, route apiversioning.RouteContext, _ string) (apiversioning.CompatibilityState, error) {
			if route.Pattern != "/v1/_meta/routes" {
				t.Fatalf("route pattern = %q, want /v1/_meta/routes", route.Pattern)
			}
			return apiversioning.CompatibilityState{
				Policy: &apiversioning.CompatibilityPolicy{
					PolicyID:                     "policy-db",
					MinSupportedNativeVersion:    mustParseSemVerForHTTPTest(t, "1.0.0"),
					RecommendedNativeVersion:     mustParseSemVerForHTTPTest(t, "1.0.0"),
					MinSupportedRuntimeVersion:   mustParseSemVerForHTTPTest(t, "1.0.0"),
					MinSupportedAPIClientVersion: mustParseSemVerForHTTPTest(t, "1.0.0"),
					GraceStartedAt:               now.AddDate(0, 0, -1),
					GracePeriodDays:              30,
					DecisionMode:                 apiversioning.DecisionModeEnforce,
					StoreURL:                     "https://play.google.com/store/apps/details?id=in.zapna.customer",
					ReleaseNotesURL:              "https://docs.zapna.invalid/apps/customer/releases/1.0.0",
				},
				Registered: true,
				RouteMinimums: apiversioning.RouteCompatibilityMinimums{
					MinSupportedAPIClientVersion: mustParseSemVerForHTTPTest(t, "2.0.0"),
				},
			}, nil
		}),
	})

	request := mobileHTTPRequest(http.MethodGet, "/v1/_meta/routes")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusUpgradeRequired, "mobile.unsupported_api_client")
	if response.Header().Get(apiversioning.CompatibilityDecisionHeader) != string(apiversioning.DecisionUnsupportedAPIClient) {
		t.Fatalf("decision header = %q", response.Header().Get(apiversioning.CompatibilityDecisionHeader))
	}
}

func TestMobileKillSwitchBeatsSunsetLifecycleOnProtectedRoutes(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		RouteLifecycleOverrides: map[string]apiversioning.RouteLifecycleDecision{
			routeKey(http.MethodGet, "/v1/_meta/routes"): {
				RoutePattern:     "/v1/_meta/routes",
				Method:           http.MethodGet,
				APIMajor:         1,
				SchemaVersion:    "1.0.0",
				Status:           apiversioning.RouteStatusSunset,
				SunsetAt:         time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
				ReplacementRoute: "/v2/_meta/routes",
				MigrationDocURL:  "https://docs.zapna.invalid/api/v2/meta-routes",
			},
		},
		MobileKillSwitch: func(*http.Request, apiversioning.MobileHeaders, apiversioning.RouteContext) bool {
			return true
		},
	})

	request := mobileHTTPRequest(http.MethodGet, "/v1/_meta/routes")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "mobile.kill_switch_blocked")
	if response.Header().Get(apiversioning.CompatibilityDecisionHeader) != string(apiversioning.DecisionKillSwitchBlocked) {
		t.Fatalf("decision header = %q", response.Header().Get(apiversioning.CompatibilityDecisionHeader))
	}
}

func TestMobileCompatibilityGuardBlocksProtectedMetaRoutes(t *testing.T) {
	now := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	telemetry := apiversioning.NewTransientCompatibilityTelemetrySink(func() time.Time { return now })
	server := NewWithOptions(testBuildInfo(), Options{
		CompatibilityPolicy: &apiversioning.CompatibilityPolicy{
			PolicyID:                     "policy-force",
			MinSupportedNativeVersion:    mustParseSemVerForHTTPTest(t, "2.4.0"),
			RecommendedNativeVersion:     mustParseSemVerForHTTPTest(t, "2.7.1"),
			MinSupportedRuntimeVersion:   mustParseSemVerForHTTPTest(t, "1.0.0"),
			MinSupportedAPIClientVersion: mustParseSemVerForHTTPTest(t, "1.0.0"),
			GraceStartedAt:               now.AddDate(0, 0, -31),
			GracePeriodDays:              30,
			DecisionMode:                 apiversioning.DecisionModeEnforce,
			StoreURL:                     "https://play.google.com/store/apps/details?id=in.zapna.customer",
			ReleaseNotesURL:              "https://docs.zapna.invalid/apps/customer/releases/2.7.1",
		},
		CompatibilityTelemetry: telemetry,
		Now:                    func() time.Time { return now },
	})

	request := mobileHTTPRequest(http.MethodGet, "/v1/_meta/routes")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusUpgradeRequired, "mobile.force_upgrade_required")
	if response.Header().Get(apiversioning.CompatibilityDecisionHeader) != string(apiversioning.DecisionForceUpgrade) {
		t.Fatalf("decision header = %q", response.Header().Get(apiversioning.CompatibilityDecisionHeader))
	}

	request = mobileHTTPRequest(http.MethodGet, validVersionPolicyPath())
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("version-policy should be allowed during force upgrade, status=%d body=%s", response.Code, response.Body.String())
	}
	raw, err := telemetry.ReadRawCompatibilityObservations(context.Background(), now.Add(-time.Minute), now.Add(time.Minute))
	if err != nil {
		t.Fatalf("ReadRawCompatibilityObservations: %v", err)
	}
	cohorts := map[string]bool{}
	for _, observation := range raw {
		if observation.RoutePattern == "/v1/_meta/routes" && observation.InstallID == "inst_01HYZPNATEST00000000000000" {
			cohorts[observation.CohortType] = true
		}
	}
	if !cohorts[apiversioning.CompatibilityCohortActiveInstall] || !cohorts[apiversioning.CompatibilityCohortRouteRequest] {
		t.Fatalf("runtime compatibility telemetry cohorts = %#v raw=%#v", cohorts, raw)
	}

	metricsRequest := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	metricsRequest.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	metricsResponse := httptest.NewRecorder()
	server.ServeHTTP(metricsResponse, metricsRequest)
	if metricsResponse.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, want 200: %s", metricsResponse.Code, metricsResponse.Body.String())
	}
	metrics := metricsResponse.Body.String()
	for _, required := range []string{
		`api_version_route_requests_total{route_pattern="/v1/_meta/routes",method="GET",api_major="1",route_status="active",client_surface="mobile",outcome="blocked"`,
		`api_version_unsupported_route_requests_total{route_pattern="/v1/_meta/routes",method="GET",app="customer",platform="android",native_version_bucket="1.0.x",api_client_version_bucket="1.0.x"`,
		`api_client_compatibility_decisions_total{app="customer",platform="android",decision="force_upgrade",api_client_major="1",native_version_bucket="1.0.x"`,
		`mobile_force_upgrade_responses_total{app="customer",platform="android",reason_code="native_minimum_grace_expired"`,
		`version_policy_latency_ms_bucket{decision="force_upgrade",app="customer",platform="android",le="500"`,
		`api_version_compatibility_decision_service_up 1`,
	} {
		if !strings.Contains(metrics, required) {
			t.Fatalf("metrics missing %s in:\n%s", required, metrics)
		}
	}
}

func TestRouteInventoryMetaEndpointsEmitLatencyMetrics(t *testing.T) {
	server := New(testBuildInfo())

	for _, path := range []string{"/v1/_meta/routes", "/v1/_meta/api-namespaces"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200: %s", path, response.Code, response.Body.String())
		}
	}

	metricsRequest := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	metricsRequest.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	metricsResponse := httptest.NewRecorder()
	server.ServeHTTP(metricsResponse, metricsRequest)
	if metricsResponse.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, want 200: %s", metricsResponse.Code, metricsResponse.Body.String())
	}
	metrics := metricsResponse.Body.String()
	for _, required := range []string{
		`api_version_route_inventory_latency_ms_bucket{endpoint="/v1/_meta/routes",le="+Inf"`,
		`api_version_route_inventory_latency_ms_bucket{endpoint="/v1/_meta/api-namespaces",le="+Inf"`,
	} {
		if !strings.Contains(metrics, required) {
			t.Fatalf("metrics missing %s in:\n%s", required, metrics)
		}
	}
}

func TestProductionUnregisteredMobileSurfaceBlocksOutsideLocalDevelopment(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentProduction,
		CompatibilityStateResolver: compatibilityStateResolverFunc(func(context.Context, apiversioning.MobileHeaders, apiversioning.RouteContext, string) (apiversioning.CompatibilityState, error) {
			return apiversioning.CompatibilityState{
				Policy:     testHTTPCompatibilityPolicy(t, time.Date(2026, 6, 29, 9, 0, 0, 0, time.UTC)),
				Registered: false,
			}, nil
		}),
	})

	request := mobileHTTPRequest(http.MethodGet, "/v1/_meta/routes")
	request.Header.Set(apiversioning.MobileUpdateChannelHeader, "staging")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "mobile.kill_switch_blocked")
	if response.Header().Get(apiversioning.CompatibilityDecisionHeader) != string(apiversioning.DecisionKillSwitchBlocked) {
		t.Fatalf("decision header = %q", response.Header().Get(apiversioning.CompatibilityDecisionHeader))
	}

	request = httptest.NewRequest(http.MethodGet, "/v1/_meta/version-policy?app=customer&platform=android&native_version=1.0.0&build_number=100&runtime_version=1.0.0&update_channel=staging&api_client_version=1.0.0", nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("version-policy status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"decision":"kill_switch_blocked"`) || !strings.Contains(response.Body.String(), `"reason_code":"unregistered_mobile_surface"`) {
		t.Fatalf("version-policy missing unregistered-surface decision: %s", response.Body.String())
	}
}

func TestWebBuildEndpoint(t *testing.T) {
	deployedAt := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	server := NewWithOptions(testBuildInfo(), Options{
		WebBuilds: map[string]apiversioning.WebBuildPolicy{
			apiversioning.WebSurfaceOperator: {
				Surface:        apiversioning.WebSurfaceOperator,
				CurrentBuildID: "operator-20260628.1",
				DeployedAt:     deployedAt,
				StaleAfter:     time.Hour,
			},
		},
		Now: func() time.Time { return deployedAt.Add(61 * time.Minute) },
	})

	request := httptest.NewRequest(http.MethodGet, "/v1/_meta/web-build?surface=operator&build_id=operator-previous", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("web-build status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"web.build_stale"`) || !strings.Contains(response.Body.String(), `"stale_after_seconds":3600`) || strings.Contains(response.Body.String(), "force_upgrade") {
		t.Fatalf("web-build response missing stale signal or used mobile decision: %s", response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/v1/_meta/web-build?surface=driver", nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusBadRequest, "api.invalid_version_policy_request")
}

func TestRouteInventoryMetaEndpointsAreRateLimited(t *testing.T) {
	policy, ok := committedRuntimeRateLimitPolicy("public.meta.read.v1")
	if !ok {
		t.Fatal("public.meta.read.v1 runtime policy is not resolvable")
	}
	server := New(testBuildInfo())

	var limited *httptest.ResponseRecorder
	for i := 0; i <= policy.Limit; i++ {
		request := httptest.NewRequest(http.MethodGet, "/v1/_meta/routes", nil)
		request.RemoteAddr = "203.0.113.22:" + strconv.Itoa(40000+i)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if i < policy.Limit && response.Code != http.StatusOK {
			t.Fatalf("inventory request %d status = %d, want 200: %s", i+1, response.Code, response.Body.String())
		}
		if i == policy.Limit {
			limited = response
		}
	}

	assertProblem(t, limited, http.StatusTooManyRequests, "rate.limit_exceeded")
	if limited.Header().Get("X-Zapna-RateLimit-Policy") != "public.meta.read.v1" ||
		limited.Header().Get("X-Zapna-RateLimit-Policy-Version") != "1" ||
		limited.Header().Get("RateLimit-Limit") != strconv.Itoa(policy.Limit) ||
		limited.Header().Get("RateLimit-Remaining") != "0" ||
		limited.Header().Get("RateLimit-Reset") == "" ||
		limited.Header().Get("Retry-After") == "" {
		t.Fatalf("rate limit headers missing policy/version semantics: %#v", limited.Header())
	}
}

func TestRuntimeRateLimitPoliciesMatchCommittedConfig(t *testing.T) {
	config, err := ratelimit.LoadConfig("../../config/api_rate_limit_policy.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{
		"openapi.contract.read.v1",
		"public.read.default.v1",
		"public.meta.read.v1",
		"admin.read.default.v1",
		"admin.high_risk.default.v1",
		"support.source_truth.diagnostics.read.case.60s.v1",
	} {
		record := api.RouteRecord{RateLimitPolicyKey: key}
		got, ok := routeRateLimitPolicy(record, Options{})
		if !ok {
			t.Fatalf("runtime policy %s is not resolvable", key)
		}
		want, ok := config.ByKey(key)
		if !ok {
			t.Fatalf("committed config missing policy %s", key)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("runtime policy %s drifted from committed config\n got: %#v\nwant: %#v", key, got, want)
		}
	}
}

func TestVersionRouteRateLimitExecutesBeforeHandler(t *testing.T) {
	server := New(testBuildInfo())
	var limited *httptest.ResponseRecorder
	for i := 0; i <= 60; i++ {
		request := httptest.NewRequest(http.MethodGet, "/v1/version", nil)
		request.RemoteAddr = "203.0.113.44:40000"
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if i < 60 && response.Code != http.StatusOK {
			t.Fatalf("version request %d status = %d, want 200: %s", i+1, response.Code, response.Body.String())
		}
		if i == 60 {
			limited = response
		}
	}

	assertProblem(t, limited, http.StatusTooManyRequests, "rate.limit_exceeded")
	if limited.Header().Get("X-Zapna-RateLimit-Policy") != "public.read.default.v1" ||
		limited.Header().Get("X-Zapna-RateLimit-Policy-Version") != "1" ||
		limited.Header().Get("RateLimit-Limit") != "60" ||
		limited.Header().Get("RateLimit-Remaining") != "0" ||
		limited.Header().Get("Retry-After") == "" {
		t.Fatalf("version route did not expose runtime rate-limit headers: %#v", limited.Header())
	}
	if strings.Contains(limited.Body.String(), `"service":"core"`) {
		t.Fatalf("version handler body leaked after rate-limit denial: %s", limited.Body.String())
	}
}

func TestRuntimeRouteControlPlanRejectsMetadataBypass(t *testing.T) {
	records := api.RuntimeRouteRecords(testBuildInfo())
	unregisteredPlan := newRuntimeRouteControlPlan(records)
	if err := validateRuntimeRouteControlPlan(records, unregisteredPlan); err == nil || !strings.Contains(err.Error(), "control") {
		t.Fatalf("metadata-only route records must not self-attest runtime controls, got %v", err)
	}

	recordMap := routeRecordsByKey(records)
	sessionContextRecord := recordMap[routeKey(http.MethodPost, "/v1/auth/session/context")]
	stepUpRecord := recordMap[routeKey(http.MethodPost, "/v1/auth/step-up/challenges")]
	adminMutationRecord := recordMap[routeKey(http.MethodPost, "/v1/admin/api-versioning/namespaces")]
	fixtureRecords := []api.RouteRecord{sessionContextRecord, stepUpRecord, adminMutationRecord}
	plan := newRuntimeRouteControlPlan(fixtureRecords)
	registerRuntimeRouteControls(plan, sessionContextRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	registerRuntimeRouteControls(plan, stepUpRecord,
		runtimeControlEvidence(runtimeControlTenant, "auth_adapter_context"),
		runtimeControlEvidence(runtimeControlRateLimit, "auth_service_rate_policy"),
		runtimeControlEvidence(runtimeControlIdempotency, "handler_required_key_and_durable_store"),
		runtimeControlEvidence(runtimeControlObject, "auth_target_guard"),
		runtimeControlEvidence(runtimeControlAudit, "auth_required_audit"),
	)
	registerRuntimeRouteControls(plan, adminMutationRecord,
		runtimeControlEvidence(runtimeControlRateLimit, "admin_http_rate_limiter"),
		runtimeControlEvidence(runtimeControlIdempotency, "admin_idempotency_key_guard"),
		runtimeControlEvidence(runtimeControlAudit, "admin_service_audit"),
	)
	if err := validateRuntimeRouteControlPlan(fixtureRecords, plan); err != nil {
		t.Fatalf("registered runtime route control plan should cover records: %v", err)
	}

	missingPolicyRecord := adminMutationRecord
	missingPolicyRecord.RateLimitPolicyKey = "missing.runtime.policy.v1"
	if err := validateRuntimeRouteControlPlan([]api.RouteRecord{missingPolicyRecord}, plan); err == nil || !strings.Contains(err.Error(), "rate-limit policy") {
		t.Fatalf("declared rate-limit control with unresolved policy must fail closed, got %v", err)
	}

	sessionContextKey := routeKey(http.MethodPost, "/v1/auth/session/context")
	withoutIdempotency := cloneRuntimeRouteControlPlan(plan)
	delete(withoutIdempotency[sessionContextKey], runtimeControlIdempotency)
	if err := validateRuntimeRouteControlPlan(fixtureRecords, withoutIdempotency); err == nil || !strings.Contains(err.Error(), "idempotency") {
		t.Fatalf("missing idempotency control must fail closed, got %v", err)
	}

	stepUpKey := routeKey(http.MethodPost, "/v1/auth/step-up/challenges")
	withoutTenant := cloneRuntimeRouteControlPlan(plan)
	delete(withoutTenant[stepUpKey], runtimeControlTenant)
	if err := validateRuntimeRouteControlPlan(fixtureRecords, withoutTenant); err == nil || !strings.Contains(err.Error(), "tenant") {
		t.Fatalf("missing tenant control must fail closed, got %v", err)
	}

	withoutObject := cloneRuntimeRouteControlPlan(plan)
	delete(withoutObject[stepUpKey], runtimeControlObject)
	if err := validateRuntimeRouteControlPlan(fixtureRecords, withoutObject); err == nil || !strings.Contains(err.Error(), "object") {
		t.Fatalf("missing object control must fail closed, got %v", err)
	}

	withoutRate := cloneRuntimeRouteControlPlan(plan)
	delete(withoutRate[routeKey(http.MethodPost, "/v1/admin/api-versioning/namespaces")], runtimeControlRateLimit)
	if err := validateRuntimeRouteControlPlan(fixtureRecords, withoutRate); err == nil || !strings.Contains(err.Error(), "rate") {
		t.Fatalf("missing rate-limit control must fail closed, got %v", err)
	}

	withoutAudit := cloneRuntimeRouteControlPlan(plan)
	delete(withoutAudit[stepUpKey], runtimeControlAudit)
	if err := validateRuntimeRouteControlPlan(fixtureRecords, withoutAudit); err == nil || !strings.Contains(err.Error(), "audit") {
		t.Fatalf("missing audit control must fail closed, got %v", err)
	}
}

func TestRouteLifecycleRunsOnRegisteredHTTPRoutes(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		RouteLifecycleOverrides: map[string]apiversioning.RouteLifecycleDecision{
			routeKey(http.MethodGet, "/v1/_meta/routes"): {
				RoutePattern:     "/v1/_meta/routes",
				Method:           http.MethodGet,
				APIMajor:         1,
				SchemaVersion:    "1.0.0",
				Status:           apiversioning.RouteStatusDeprecated,
				DeprecatedAt:     time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
				SunsetAt:         time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
				ReplacementRoute: "/v2/_meta/routes",
				MigrationDocURL:  "https://docs.zapna.invalid/api/v2/meta-routes",
			},
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/_meta/routes", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("deprecated route status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Deprecation") == "" || response.Header().Get("Sunset") == "" {
		t.Fatalf("deprecated route missing lifecycle headers: %#v", response.Header())
	}
	metricsRequest := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	metricsRequest.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	metricsResponse := httptest.NewRecorder()
	server.ServeHTTP(metricsResponse, metricsRequest)
	if metricsResponse.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, want 200: %s", metricsResponse.Code, metricsResponse.Body.String())
	}
	if !strings.Contains(metricsResponse.Body.String(), `api_version_deprecation_headers_total{route_pattern="/v1/_meta/routes",method="GET",api_major="1"`) {
		t.Fatalf("metrics missing deprecation counter: %s", metricsResponse.Body.String())
	}

	server = NewWithOptions(testBuildInfo(), Options{
		RouteLifecycleOverrides: map[string]apiversioning.RouteLifecycleDecision{
			routeKey(http.MethodGet, "/v1/_meta/routes"): {
				RoutePattern:     "/v1/_meta/routes",
				Method:           http.MethodGet,
				APIMajor:         1,
				SchemaVersion:    "1.0.0",
				Status:           apiversioning.RouteStatusSunset,
				SunsetAt:         time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
				ReplacementRoute: "/v2/_meta/routes",
				MigrationDocURL:  "https://docs.zapna.invalid/api/v2/meta-routes",
			},
		},
	})
	request = httptest.NewRequest(http.MethodGet, "/v1/_meta/routes", nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusGone, "api.route_sunset")

	metricsRequest = httptest.NewRequest(http.MethodGet, "/metrics", nil)
	metricsRequest.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
	metricsResponse = httptest.NewRecorder()
	server.ServeHTTP(metricsResponse, metricsRequest)
	if !strings.Contains(metricsResponse.Body.String(), `api_version_sunset_responses_total{route_pattern="/v1/_meta/routes",method="GET",client_surface="api"`) {
		t.Fatalf("metrics missing sunset response counter: %s", metricsResponse.Body.String())
	}
}

func TestBaseJSONEndpointsDoNotReturnBareArraysStringsOrProviderPayloads(t *testing.T) {
	server := New(testBuildInfo())
	for _, path := range []string{"/health", "/readiness", "/v1/openapi.json", validVersionPolicyPath(), "/v1/_meta/routes", validBlockedClientSupportPath()} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.RemoteAddr = "127.0.0.1:12345"
		if path == "/v1/openapi.json" {
			request.Header.Set(apiversioning.InternalAPIVersionHeader, apiversioning.InternalAPIVersion)
		}
		if path == "/v1/openapi.json" {
			request.Header.Set(api.InternalCapabilityHeader, "api.contract.read")
		}
		response := httptest.NewRecorder()

		server.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200: %s", path, response.Code, response.Body.String())
		}
		body := bytes.TrimSpace(response.Body.Bytes())
		if len(body) == 0 {
			t.Fatalf("%s returned an empty body", path)
		}
		if body[0] == '[' || body[0] == '"' {
			t.Fatalf("%s returned a bare array or string: %s", path, string(body))
		}
	}
}

func TestServerAuthSessionRoutesUseConfiguredService(t *testing.T) {
	now := fixedHTTPTestNow()
	tenantID := "22222222-2222-4222-8222-222222222222"
	service := &fakeHTTPSessionService{
		contextResult: authstepup.SessionContextResponse{
			ActorID:         "11111111-1111-4111-8111-111111111111",
			ActorType:       authstepup.ActorTypeCustomer,
			TenantID:        &tenantID,
			SessionID:       "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
			DeviceBindingID: "33333333-3333-4333-8333-333333333333",
			AssuranceLevel:  authstepup.AssuranceLevel2,
			Capabilities:    []string{"customer.account.read"},
			ExpiresAt:       now.Add(30 * time.Minute),
		},
		logoutAllResult: authstepup.LogoutAllResponse{
			RevokedSessionIDs:        []string{"zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd"},
			AlreadyRevokedSessionIDs: []string{"zs_eeeeeeee-ffffffff-00000000-11111111"},
		},
		listResult: authstepup.SessionListResponse{Sessions: []authstepup.SessionRecord{
			{
				SessionID:       "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
				DeviceBindingID: "33333333-3333-4333-8333-333333333333",
				ClientSurface:   "customer_app",
				Status:          "active",
				RiskLevel:       "low",
				CreatedAt:       now.Add(-time.Hour),
				LastSeenAt:      now,
				ExpiresAt:       now.Add(30 * time.Minute),
				Current:         true,
			},
		}},
		revokeResult: authstepup.SessionRevokeResponse{
			SessionID:      "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
			Status:         "revoked",
			RevokedAt:      now,
			AlreadyRevoked: false,
		},
	}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    func() time.Time { return now },
		SessionService:         service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	requestID := "33333333-3333-4333-8333-333333333351"

	contextRequest := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(`{"client_surface":"customer_app","device_binding_proof":"opaque-client-proof"}`))
	contextRequest.Header.Set(api.RequestIDHeader, requestID)
	contextRequest.Header.Set(idempotency.Header, "session-context-http-key")
	contextRequest.Header.Set("Authorization", "Bearer current-session-proof")
	contextResponse := httptest.NewRecorder()
	server.ServeHTTP(contextResponse, contextRequest)
	if contextResponse.Code != http.StatusOK {
		t.Fatalf("session context status = %d, want 200: %s", contextResponse.Code, contextResponse.Body.String())
	}
	if !strings.Contains(contextResponse.Body.String(), `"actor_id":"11111111-1111-4111-8111-111111111111"`) ||
		strings.Contains(contextResponse.Body.String(), "current-session-proof") {
		t.Fatalf("session context response shape/privacy = %s", contextResponse.Body.String())
	}
	if service.lastContext.RequestID != requestID || service.lastContext.RawSessionEvidence == "" || service.lastContext.IdempotencyKey == "" {
		t.Fatalf("session context request facts = %#v", service.lastContext)
	}

	logoutRequest := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", strings.NewReader(`{"reason":"user_logout"}`))
	logoutRequest.Header.Set(api.RequestIDHeader, requestID)
	logoutRequest.Header.Set(idempotency.Header, "logout-http-key")
	logoutRequest.Header.Set("Authorization", "Bearer current-session-proof")
	logoutResponse := httptest.NewRecorder()
	server.ServeHTTP(logoutResponse, logoutRequest)
	if logoutResponse.Code != http.StatusNoContent || logoutResponse.Body.Len() != 0 {
		t.Fatalf("logout response = %d body=%q, want 204 empty", logoutResponse.Code, logoutResponse.Body.String())
	}
	if service.lastLogout.Reason != "user_logout" || service.lastLogout.RawSessionEvidence == "" {
		t.Fatalf("logout request facts = %#v", service.lastLogout)
	}

	logoutAllRequest := httptest.NewRequest(http.MethodPost, "/v1/auth/logout-all", strings.NewReader(`{"scope":"target_actor","target_actor_id":"55555555-5555-4555-8555-555555555555","case_id":"66666666-6666-4666-8666-666666666666","reason":"support_case_revocation"}`))
	logoutAllRequest.Header.Set(api.RequestIDHeader, requestID)
	logoutAllRequest.Header.Set(idempotency.Header, "logout-all-http-key")
	logoutAllRequest.Header.Set("Authorization", "Bearer current-session-proof")
	logoutAllRequest.Header.Set("X-Step-Up-Token", "staff-proof-token")
	logoutAllResponse := httptest.NewRecorder()
	server.ServeHTTP(logoutAllResponse, logoutAllRequest)
	if logoutAllResponse.Code != http.StatusOK || !strings.Contains(logoutAllResponse.Body.String(), `"revoked_session_ids"`) {
		t.Fatalf("logout-all response = %d body=%s, want 200 revoked ids", logoutAllResponse.Code, logoutAllResponse.Body.String())
	}
	if service.lastLogoutAll.StepUpToken != "staff-proof-token" {
		t.Fatalf("logout-all request facts = %#v", service.lastLogoutAll)
	}

	sessionListRequest := httptest.NewRequest(http.MethodGet, "/v1/auth/sessions?target_actor_id=55555555-5555-4555-8555-555555555555&case_id=66666666-6666-4666-8666-666666666666", nil)
	sessionListRequest.Header.Set(api.RequestIDHeader, requestID)
	sessionListRequest.Header.Set("Authorization", "Bearer current-session-proof")
	sessionListRequest.Header.Set("X-Step-Up-Token", "staff-read-proof-token")
	sessionListResponse := httptest.NewRecorder()
	server.ServeHTTP(sessionListResponse, sessionListRequest)
	if sessionListResponse.Code != http.StatusOK || !strings.Contains(sessionListResponse.Body.String(), `"sessions"`) || strings.Contains(sessionListResponse.Body.String(), "current-session-proof") {
		t.Fatalf("session list response = %d body=%s", sessionListResponse.Code, sessionListResponse.Body.String())
	}
	if service.lastList.StepUpToken != "staff-read-proof-token" ||
		service.lastList.TargetActorID == nil || *service.lastList.TargetActorID != "55555555-5555-4555-8555-555555555555" ||
		service.lastList.CaseID == nil || *service.lastList.CaseID != "66666666-6666-4666-8666-666666666666" {
		t.Fatalf("session list request facts = %#v", service.lastList)
	}

	sessionRevokeRequest := httptest.NewRequest(http.MethodDelete, "/v1/auth/sessions/zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd", strings.NewReader(`{"case_id":"66666666-6666-4666-8666-666666666666","reason":"support_case_revocation"}`))
	sessionRevokeRequest.Header.Set(api.RequestIDHeader, requestID)
	sessionRevokeRequest.Header.Set(idempotency.Header, "session-revoke-http-key")
	sessionRevokeRequest.Header.Set("Authorization", "Bearer current-session-proof")
	sessionRevokeRequest.Header.Set("X-Step-Up-Token", "staff-revoke-proof-token")
	sessionRevokeResponse := httptest.NewRecorder()
	server.ServeHTTP(sessionRevokeResponse, sessionRevokeRequest)
	if sessionRevokeResponse.Code != http.StatusOK || !strings.Contains(sessionRevokeResponse.Body.String(), `"status":"revoked"`) || strings.Contains(sessionRevokeResponse.Body.String(), "current-session-proof") {
		t.Fatalf("session revoke response = %d body=%s", sessionRevokeResponse.Code, sessionRevokeResponse.Body.String())
	}
	if service.lastRevoke.SessionID != "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd" || service.lastRevoke.StepUpToken != "staff-revoke-proof-token" || service.lastRevoke.IdempotencyKey != "session-revoke-http-key" {
		t.Fatalf("session revoke request facts = %#v", service.lastRevoke)
	}
}

func TestServerSupportRecoveryRiskUnlockRouteUsesConfiguredService(t *testing.T) {
	now := fixedHTTPTestNow()
	service := &fakeHTTPSupportRecoveryService{
		result: authstepup.SupportRecoveryRiskUnlockResponse{
			CaseID:          "66666666-6666-4666-8666-666666666666",
			Status:          authstepup.SupportRecoveryStatusExecuted,
			RiskStateBefore: authstepup.PhoneRiskStateSupportReview,
			RiskStateAfter:  authstepup.PhoneRiskStateClear,
			ExecutedAt:      now,
		},
	}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    func() time.Time { return now },
		SupportRecoveryService: service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/admin/auth-support-recovery/66666666-6666-4666-8666-666666666666/risk-unlock", strings.NewReader(`{"risk_state_after":"clear","reason_code":"none","evidence_refs":["case-evidence:review-001"]}`))
	request.Header.Set(api.RequestIDHeader, "33333333-3333-4333-8333-333333333361")
	request.Header.Set(idempotency.Header, "support-recovery-http-key")
	request.Header.Set("Authorization", "Bearer current-session-proof")
	request.Header.Set("X-Step-Up-Token", "staff-proof-token")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"executed"`) || strings.Contains(response.Body.String(), "staff-proof-token") {
		t.Fatalf("support recovery response = %d body=%s", response.Code, response.Body.String())
	}
	if service.last.CaseID != "66666666-6666-4666-8666-666666666666" ||
		service.last.IdempotencyKey != "support-recovery-http-key" ||
		service.last.StepUpToken != "staff-proof-token" ||
		service.last.RawSessionEvidence == "" ||
		service.last.RoutePattern != authstepup.SupportRecoveryRiskUnlockRoutePattern {
		t.Fatalf("support recovery request facts = %#v", service.last)
	}
}

func TestServerAuthSessionRoutesExposeReplayHeaders(t *testing.T) {
	now := fixedHTTPTestNow()
	tenantID := "22222222-2222-4222-8222-222222222222"
	service := &fakeHTTPSessionService{
		contextResult: authstepup.SessionContextResponse{
			ActorID:         "11111111-1111-4111-8111-111111111111",
			ActorType:       authstepup.ActorTypeCustomer,
			TenantID:        &tenantID,
			DeviceBindingID: "33333333-3333-4333-8333-333333333333",
			AssuranceLevel:  authstepup.AssuranceLevel2,
			Capabilities:    []string{"customer.account.read"},
			ExpiresAt:       now.Add(30 * time.Minute),
			Replayed:        true,
		},
		logoutResult: authstepup.LogoutResponse{Replayed: true},
		logoutAllResult: authstepup.LogoutAllResponse{
			RevokedSessionIDs: []string{"zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd"},
			Replayed:          true,
		},
		revokeResult: authstepup.SessionRevokeResponse{
			SessionID: "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
			Status:    "revoked",
			RevokedAt: now,
			Replayed:  true,
		},
	}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    func() time.Time { return now },
		SessionService:         service,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})

	for _, test := range []struct {
		name   string
		method string
		path   string
		key    string
		body   string
		status int
	}{
		{
			name:   "context",
			method: http.MethodPost,
			path:   "/v1/auth/session/context",
			key:    "session-context-replay-http-key",
			body:   `{"client_surface":"customer_app","device_binding_proof":"opaque-client-proof"}`,
			status: http.StatusOK,
		},
		{
			name:   "logout",
			method: http.MethodPost,
			path:   "/v1/auth/logout",
			key:    "logout-replay-http-key",
			body:   `{"reason":"user_logout"}`,
			status: http.StatusNoContent,
		},
		{
			name:   "logout-all",
			method: http.MethodPost,
			path:   "/v1/auth/logout-all",
			key:    "logout-all-replay-http-key",
			body:   `{"scope":"own_actor","reason":"user_requested"}`,
			status: http.StatusOK,
		},
		{
			name:   "session-revoke",
			method: http.MethodDelete,
			path:   "/v1/auth/sessions/zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
			key:    "session-revoke-replay-http-key",
			body:   `{"reason":"user_requested"}`,
			status: http.StatusOK,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			request.Header.Set(idempotency.Header, test.key)
			request.Header.Set("Authorization", "Bearer current-session-proof")
			response := httptest.NewRecorder()

			server.ServeHTTP(response, request)

			if response.Code != test.status ||
				response.Header().Get("X-Zapna-Idempotency-Replayed") != "true" ||
				response.Header().Get("Idempotency-Replayed") != "true" {
				t.Fatalf("replay %s response = %d headers=%q/%q body=%s", test.name, response.Code, response.Header().Get("X-Zapna-Idempotency-Replayed"), response.Header().Get("Idempotency-Replayed"), response.Body.String())
			}
		})
	}
}

func TestServerAuthSessionRoutesFailClosedWithoutConfiguredService(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(`{"client_surface":"customer_app","device_binding_proof":"opaque-client-proof"}`))
	request.Header.Set(idempotency.Header, "session-context-missing-service")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusServiceUnavailable, "auth.identity_adapter_unavailable")
}

func TestServerAuthSessionContextRequiresDurableIdempotencyStoreBeforeService(t *testing.T) {
	service := &fakeHTTPSessionService{}
	server := NewWithOptions(testBuildInfo(), Options{
		Now:                    fixedHTTPTestNow,
		Environment:            api.EnvironmentProduction,
		SessionService:         service,
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		CompatibilityStateResolver: compatibilityStateResolverFunc(func(context.Context, apiversioning.MobileHeaders, apiversioning.RouteContext, string) (apiversioning.CompatibilityState, error) {
			return apiversioning.CompatibilityState{
				Policy:     testHTTPCompatibilityPolicy(t, fixedHTTPTestNow()),
				Registered: true,
			}, nil
		}),
		MobileSurfaceRegistered: func(apiversioning.MobileHeaders, string) bool {
			return true
		},
	})
	body := `{"client_surface":"customer_app","device_binding_proof":"opaque-client-proof"}`
	request := mobileHTTPRequest(http.MethodPost, "/v1/auth/session/context")
	request.Body = io.NopCloser(strings.NewReader(body))
	request.ContentLength = int64(len(body))
	request.Header.Set(idempotency.Header, "session-context-no-durable-store")
	request.Header.Set("Authorization", "Bearer current-session-proof")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusInternalServerError, "system.internal")
	if service.contextCalls != 0 {
		t.Fatalf("session context service calls = %d, want 0 without durable idempotency store", service.contextCalls)
	}
}

func TestServerAuthSessionContextRequiresIdempotencyKeyBeforeService(t *testing.T) {
	service := &fakeHTTPSessionService{}
	server := NewWithOptions(testBuildInfo(), Options{Now: fixedHTTPTestNow, SessionService: service})
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", strings.NewReader(`{"client_surface":"customer_app","device_binding_proof":"opaque-client-proof"}`))
	request.Header.Set("Authorization", "Bearer current-session-proof")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusBadRequest, "idempotency.key_missing")
	if service.lastContext.RequestID != "" {
		t.Fatalf("session context service was called despite missing idempotency key: %#v", service.lastContext)
	}
}

func TestServerAuthLogoutRequiresIdempotencyKey(t *testing.T) {
	server := NewWithOptions(testBuildInfo(), Options{Now: fixedHTTPTestNow, SessionService: &fakeHTTPSessionService{}})
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/logout", strings.NewReader(`{"reason":"user_logout"}`))
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusBadRequest, "idempotency.key_missing")
}

func TestRequestIDAndTraceHeadersPropagateToResponsesAndProblems(t *testing.T) {
	server := New(testBuildInfo())
	request := httptest.NewRequest(http.MethodGet, "/missing", nil)
	request.Header.Set(api.RequestIDHeader, "not-a-uuid")
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusNotFound, "object.not_found")
	responseRequestID := response.Header().Get(api.RequestIDHeader)
	if !api.IsUUID(responseRequestID) || responseRequestID == "not-a-uuid" {
		t.Fatalf("response X-Request-ID = %q, want generated UUID", responseRequestID)
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem is not JSON: %v", err)
	}
	if problem.RequestID != responseRequestID {
		t.Fatalf("problem request_id = %q, header = %q", problem.RequestID, responseRequestID)
	}

	traceparent := "00-11111111111111111111111111111111-1111111111111111-01"
	request = httptest.NewRequest(http.MethodGet, "/health", nil)
	request.Header.Set(api.TraceparentHeader, traceparent)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Header().Get(api.TraceparentHeader) != traceparent {
		t.Fatalf("traceparent = %q, want propagated", response.Header().Get(api.TraceparentHeader))
	}

	request = httptest.NewRequest(http.MethodGet, "/health", nil)
	response = httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if !api.IsTraceparent(response.Header().Get(api.TraceparentHeader)) {
		t.Fatalf("generated traceparent = %q", response.Header().Get(api.TraceparentHeader))
	}
}

func TestV2050RuntimeTraceSpansRecordedForVersionPolicyDecision(t *testing.T) {
	observability.ResetRuntimeTraceSpansForTest()
	traceparent := "00-11111111111111111111111111111111-1111111111111111-01"
	policy := apiversioning.DefaultCompatibilityPolicy("customer", "android")
	server := NewWithOptions(testBuildInfo(), Options{
		Environment:         api.EnvironmentProduction,
		CompatibilityPolicy: &policy,
	})
	request := httptest.NewRequest(http.MethodGet, validVersionPolicyPath(), nil)
	request.Header.Set(api.TraceparentHeader, traceparent)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("version-policy status = %d, want 200: %s", response.Code, response.Body.String())
	}
	responseRequestID := response.Header().Get(api.RequestIDHeader)
	if responseRequestID == "" {
		t.Fatalf("version-policy response is missing request ID")
	}
	spans := observability.RuntimeTraceSpans()
	var routeMatch, compatibilityDecision *observability.RuntimeTraceSpan
	for i := range spans {
		switch spans[i].Name {
		case "api.versioning.route.match":
			routeMatch = &spans[i]
		case "api.versioning.compatibility.decision":
			compatibilityDecision = &spans[i]
		}
	}
	if routeMatch == nil || compatibilityDecision == nil {
		t.Fatalf("runtime spans missing route match or compatibility decision: %#v", spans)
	}
	if routeMatch.Traceparent != traceparent || compatibilityDecision.Traceparent != traceparent {
		t.Fatalf("runtime spans did not propagate traceparent: route=%#v compatibility=%#v", routeMatch, compatibilityDecision)
	}
	if routeMatch.Attributes["route_pattern"] != "/v1/_meta/version-policy" || routeMatch.Attributes["api_major"] != "1" {
		t.Fatalf("route match span attributes = %#v", routeMatch.Attributes)
	}
	if compatibilityDecision.Attributes["request_id"] != responseRequestID {
		t.Fatalf("compatibility decision request_id = %q, want response request ID %q", compatibilityDecision.Attributes["request_id"], responseRequestID)
	}
	if compatibilityDecision.Attributes["native_version_bucket"] != "1.0.x" ||
		compatibilityDecision.Attributes["api_client_version_bucket"] != "1.0.x" ||
		strings.Contains(strings.Join(attributeValues(compatibilityDecision.Attributes), ","), "inst_") {
		t.Fatalf("compatibility decision span attributes are not bounded/scrubbed: %#v", compatibilityDecision.Attributes)
	}
}

func TestRawBodyCaptureRunsBeforeWebhookJSONParsing(t *testing.T) {
	const body = `{"event":"payment.captured"}`
	handler := api.RawBodyCaptureHTTPMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := api.RawBodyFromContext(r.Context())
		if !ok {
			t.Fatalf("raw body was not captured before handler")
		}
		if string(raw) != body {
			t.Fatalf("raw body = %q, want original body", string(raw))
		}
		var parsed map[string]string
		if err := json.NewDecoder(r.Body).Decode(&parsed); err != nil {
			t.Fatalf("JSON parsing after raw capture failed: %v", err)
		}
		if parsed["event"] != "payment.captured" {
			t.Fatalf("parsed event = %q", parsed["event"])
		}
		w.WriteHeader(http.StatusAccepted)
	}))

	request := httptest.NewRequest(http.MethodPost, "/v1/webhooks/razorpay/payments", strings.NewReader(body))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", response.Code)
	}
}

func assertProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d: %s", response.Code, status, response.Body.String())
	}
	if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, api.ProblemContentType) {
		t.Fatalf("Content-Type = %q, want %s", contentType, api.ProblemContentType)
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil && err != io.EOF {
		t.Fatalf("problem body is not JSON: %v; body=%s", err, response.Body.String())
	}
	if problem.Code != code {
		t.Fatalf("problem code = %q, want %q; body=%s", problem.Code, code, response.Body.String())
	}
	if problem.RequestID == "" {
		var raw map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &raw); err != nil {
			t.Fatalf("problem body is not JSON: %v; body=%s", err, response.Body.String())
		}
		meta, _ := raw["_meta"].(map[string]any)
		if meta["request_id"] == "" {
			t.Fatalf("problem missing request_id: %#v", raw)
		}
	}
	if response.Header().Get(api.RequestIDHeader) == "" {
		t.Fatalf("response missing X-Request-ID")
	}
}

func mobileHTTPRequest(method, path string) *http.Request {
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set(apiversioning.MobileAppHeader, "customer")
	request.Header.Set(apiversioning.MobilePlatformHeader, "android")
	request.Header.Set(apiversioning.MobileAppVersionHeader, "1.0.0")
	request.Header.Set(apiversioning.MobileBuildNumberHeader, "100")
	request.Header.Set(apiversioning.MobileRuntimeVersionHeader, "1.0.0")
	request.Header.Set(apiversioning.MobileUpdateChannelHeader, "production")
	request.Header.Set(apiversioning.MobileAPIClientVersionHeader, "1.0.0")
	request.Header.Set(apiversioning.MobileInstallIDHeader, "inst_01HYZPNATEST00000000000000")
	return request
}

func validVersionPolicyPath() string {
	return "/v1/_meta/version-policy?app=customer&platform=android&native_version=1.0.0&build_number=100&runtime_version=1.0.0&update_channel=production&api_client_version=1.0.0"
}

func validBlockedClientSupportPath() string {
	return "/v1/_meta/support/blocked-client?app=customer&platform=android&decision=force_upgrade&support_code=mobile.force_upgrade_required"
}

func attributeValues(values map[string]string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	return result
}

func fixedHTTPTestNow() time.Time {
	return time.Date(2026, 6, 29, 9, 0, 0, 0, time.UTC)
}

func mustParseSemVerForHTTPTest(t *testing.T, input string) apiversioning.SemVer {
	t.Helper()
	version, err := apiversioning.ParseSemVer(input)
	if err != nil {
		t.Fatalf("ParseSemVer(%q): %v", input, err)
	}
	return version
}

func testHTTPCompatibilityPolicy(t *testing.T, now time.Time) *apiversioning.CompatibilityPolicy {
	t.Helper()
	return &apiversioning.CompatibilityPolicy{
		PolicyID:                     "policy-http-test",
		MinSupportedNativeVersion:    mustParseSemVerForHTTPTest(t, "1.0.0"),
		RecommendedNativeVersion:     mustParseSemVerForHTTPTest(t, "1.0.0"),
		MinSupportedRuntimeVersion:   mustParseSemVerForHTTPTest(t, "1.0.0"),
		MinSupportedAPIClientVersion: mustParseSemVerForHTTPTest(t, "1.0.0"),
		GraceStartedAt:               now.AddDate(0, 0, -1),
		GracePeriodDays:              30,
		DecisionMode:                 apiversioning.DecisionModeEnforce,
		StoreURL:                     "https://play.google.com/store/apps/details?id=in.zapna.customer",
		ReleaseNotesURL:              "https://docs.zapna.invalid/apps/customer/releases/1.0.0",
	}
}

type compatibilityStateResolverFunc func(context.Context, apiversioning.MobileHeaders, apiversioning.RouteContext, string) (apiversioning.CompatibilityState, error)

func (fn compatibilityStateResolverFunc) ResolveCompatibilityState(ctx context.Context, mobile apiversioning.MobileHeaders, route apiversioning.RouteContext, environment string) (apiversioning.CompatibilityState, error) {
	return fn(ctx, mobile, route, environment)
}

type fakeOwnerSignupService struct {
	result         owneronboarding.StartSignupResult
	err            error
	last           owneronboarding.StartSignupRequest
	completeResult owneronboarding.CompleteSignupResult
	completeErr    error
	completeLast   owneronboarding.CompleteSignupRequest
}

type fakeOwnerStoreShellReader struct {
	query  owneronboarding.StoreShellQuery
	result owneronboarding.StoreShell
	err    error
}

type fakeStoreSettingsAPI struct {
	result            serviceability.StoreSettingsSnapshot
	readCalls         int
	updateCalls       int
	lastAuthorization serviceability.Authorization
	lastCommand       serviceability.UpdateStoreSettingsCommand
}

type fakeServiceabilityPolicyAPI struct {
	readCalls         int
	configureCalls    int
	lastAuthorization serviceability.Authorization
	lastCommand       serviceability.ConfigurePolicyCommand
	result            serviceability.PolicySnapshot
}

func (s *fakeServiceabilityPolicyAPI) ReadPolicy(
	_ context.Context,
	authorization serviceability.Authorization,
	_ string,
) (serviceability.PolicySnapshot, error) {
	s.readCalls++
	s.lastAuthorization = authorization
	return s.result, nil
}

func (s *fakeServiceabilityPolicyAPI) ConfigurePolicy(
	_ context.Context,
	authorization serviceability.Authorization,
	command serviceability.ConfigurePolicyCommand,
) (serviceability.PolicySnapshot, error) {
	s.configureCalls++
	s.lastAuthorization = authorization
	s.lastCommand = command
	return s.result, nil
}

func (s *fakeStoreSettingsAPI) Read(
	_ context.Context,
	authorization serviceability.Authorization,
	_ string,
) (serviceability.StoreSettingsSnapshot, error) {
	s.readCalls++
	s.lastAuthorization = authorization
	return s.result, nil
}

func (s *fakeStoreSettingsAPI) Update(
	_ context.Context,
	authorization serviceability.Authorization,
	command serviceability.UpdateStoreSettingsCommand,
) (serviceability.StoreSettingsSnapshot, error) {
	s.updateCalls++
	s.lastAuthorization = authorization
	s.lastCommand = command
	return s.result, nil
}

func (s *fakeOwnerStoreShellReader) ReadStoreShell(
	_ context.Context,
	query owneronboarding.StoreShellQuery,
) (owneronboarding.StoreShell, error) {
	s.query = query
	result := s.result
	result.OwnerActorID = query.OwnerActorID
	result.TenantID = query.TenantID
	return result, s.err
}

func (s *fakeOwnerSignupService) CompleteSignup(
	_ context.Context,
	request owneronboarding.CompleteSignupRequest,
) (owneronboarding.CompleteSignupResult, error) {
	s.completeLast = request
	return s.completeResult, s.completeErr
}

func (s *fakeOwnerSignupService) StartSignup(
	_ context.Context,
	request owneronboarding.StartSignupRequest,
) (owneronboarding.StartSignupResult, error) {
	s.last = request
	return s.result, s.err
}

type fakeHTTPOTPService struct {
	sendResult   authstepup.OTPSendResponse
	verifyResult authstepup.OTPVerifyResponse
	sendErr      error
	verifyErr    error
	sendCalls    int
	verifyCalls  int
	lastSend     authstepup.OTPSendRequest
	lastVerify   authstepup.OTPVerifyRequest
}

func (s *fakeHTTPOTPService) SendOTP(_ context.Context, request authstepup.OTPSendRequest) (authstepup.OTPSendResponse, error) {
	s.sendCalls++
	s.lastSend = request
	return s.sendResult, s.sendErr
}

func (s *fakeHTTPOTPService) VerifyOTP(_ context.Context, request authstepup.OTPVerifyRequest) (authstepup.OTPVerifyResponse, error) {
	s.verifyCalls++
	s.lastVerify = request
	return s.verifyResult, s.verifyErr
}

type fakeStepUpChallengeAPI struct {
	createResponse authstepup.StepUpChallengeResponse
	verifyResponse authstepup.StepUpChallengeVerifyResponse
	createErr      error
	verifyErr      error
	createLast     authstepup.StepUpChallengeRequest
	verifyLast     authstepup.StepUpChallengeVerifyRequest
}

type selfIdempotentStepUpChallengeAPI struct {
	store       *capturingIdempotencyStore
	createCalls int
	verifyCalls int
}

func (s *selfIdempotentStepUpChallengeAPI) CreateStepUpChallenge(
	ctx context.Context,
	request authstepup.StepUpChallengeRequest,
) (authstepup.StepUpChallengeResponse, error) {
	s.createCalls++
	begin, err := s.store.Begin(ctx, idempotency.Record{
		TenantID:    "11111111-1111-4111-8111-111111111111",
		Scope:       authstepup.DefaultStepUpChallengeIdempotencyScope,
		Key:         request.IdempotencyKey,
		RequestHash: strings.Repeat("a", 64),
		ActorType:   "tenant_member",
		ActorID:     "22222222-2222-4222-8222-222222222222",
		RequestID:   request.RequestID,
	})
	if err != nil {
		return authstepup.StepUpChallengeResponse{}, err
	}
	if begin.Outcome != idempotency.BeginStarted {
		return authstepup.StepUpChallengeResponse{}, authstepup.StepUpChallengeProblem(
			"idempotency."+begin.Outcome,
			0,
			errors.New(begin.Outcome),
		)
	}
	return authstepup.StepUpChallengeResponse{
		ChallengeID:          "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		Nonce:                "MDEyMzQ1Njc4OWFiY2RlZg",
		RequiredProofMethods: []string{"totp"},
		ExpiresInSeconds:     120,
	}, nil
}

func (s *selfIdempotentStepUpChallengeAPI) VerifyStepUpChallenge(
	ctx context.Context,
	request authstepup.StepUpChallengeVerifyRequest,
) (authstepup.StepUpChallengeVerifyResponse, error) {
	s.verifyCalls++
	begin, err := s.store.Begin(ctx, idempotency.Record{
		TenantID:    "11111111-1111-4111-8111-111111111111",
		Scope:       authstepup.DefaultStepUpProofVerifyIdempotencyScope,
		Key:         request.IdempotencyKey,
		RequestHash: strings.Repeat("b", 64),
		ActorType:   "tenant_member",
		ActorID:     "22222222-2222-4222-8222-222222222222",
		RequestID:   request.RequestID,
	})
	if err != nil {
		return authstepup.StepUpChallengeVerifyResponse{}, err
	}
	if begin.Outcome != idempotency.BeginStarted {
		return authstepup.StepUpChallengeVerifyResponse{}, authstepup.StepUpChallengeProblem(
			"idempotency."+begin.Outcome,
			0,
			errors.New(begin.Outcome),
		)
	}
	return authstepup.StepUpChallengeVerifyResponse{
		StepUpToken:      "compact.step-up.token",
		ActionKey:        authstepup.StepUpActionCommercialConfigurationActivate,
		ExpiresInSeconds: 120,
		TokenClaims: authstepup.StepUpTokenPublicClaims{
			Audience:   authstepup.StepUpTokenAudience,
			Capability: "commercial.configuration.activate",
			TargetHash: "v1:target_hash",
			NonceHash:  "v1:nonce_hash",
		},
	}, nil
}

type fakeTOTPAPI struct {
	startResponse authstepup.TOTPEnrollmentStartResponse
	startCalls    int
}

func (s *fakeTOTPAPI) StartEnrollment(context.Context, authstepup.TOTPRequestContext) (authstepup.TOTPEnrollmentStartResponse, error) {
	s.startCalls++
	return s.startResponse, nil
}

func (*fakeTOTPAPI) ConfirmEnrollment(context.Context, authstepup.TOTPRequestContext, string, string) (authstepup.TOTPEnrollmentConfirmResponse, error) {
	return authstepup.TOTPEnrollmentConfirmResponse{State: "enrolled"}, nil
}

func (*fakeTOTPAPI) CreateEvidence(context.Context, authstepup.TOTPRequestContext, string, string, string) (authstepup.TOTPEvidenceResponse, error) {
	return authstepup.TOTPEvidenceResponse{ProofMethod: string(authstepup.ProofMethodTOTP), ProofEvidenceRef: "hmac-sha256:opaque"}, nil
}

func (s *fakeStepUpChallengeAPI) CreateStepUpChallenge(_ context.Context, request authstepup.StepUpChallengeRequest) (authstepup.StepUpChallengeResponse, error) {
	s.createLast = request
	if s.createErr != nil {
		return authstepup.StepUpChallengeResponse{}, s.createErr
	}
	return s.createResponse, nil
}

func (s *fakeStepUpChallengeAPI) VerifyStepUpChallenge(_ context.Context, request authstepup.StepUpChallengeVerifyRequest) (authstepup.StepUpChallengeVerifyResponse, error) {
	s.verifyLast = request
	if s.verifyErr != nil {
		return authstepup.StepUpChallengeVerifyResponse{}, s.verifyErr
	}
	return s.verifyResponse, nil
}

type capturingIdempotencyStore struct {
	*idempotency.MemoryStore
	began []idempotency.Record
}

func (s *capturingIdempotencyStore) Begin(ctx context.Context, record idempotency.Record) (idempotency.BeginResult, error) {
	s.began = append(s.began, record)
	return s.MemoryStore.Begin(ctx, record)
}

type fakeHTTPSessionService struct {
	contextResult   authstepup.SessionContextResponse
	logoutResult    authstepup.LogoutResponse
	logoutAllResult authstepup.LogoutAllResponse
	listResult      authstepup.SessionListResponse
	revokeResult    authstepup.SessionRevokeResponse
	contextErr      error
	logoutErr       error
	logoutAllErr    error
	listErr         error
	revokeErr       error
	lastContext     authstepup.SessionContextRequest
	lastLogout      authstepup.LogoutRequest
	lastLogoutAll   authstepup.LogoutAllRequest
	lastList        authstepup.SessionListRequest
	lastRevoke      authstepup.SessionRevokeRequest
	contextCalls    int
}

func (s *fakeHTTPSessionService) SessionContext(_ context.Context, request authstepup.SessionContextRequest) (authstepup.SessionContextResponse, error) {
	s.contextCalls++
	s.lastContext = request
	return s.contextResult, s.contextErr
}

func (s *fakeHTTPSessionService) Logout(_ context.Context, request authstepup.LogoutRequest) (authstepup.LogoutResponse, error) {
	s.lastLogout = request
	return s.logoutResult, s.logoutErr
}

func (s *fakeHTTPSessionService) LogoutAll(_ context.Context, request authstepup.LogoutAllRequest) (authstepup.LogoutAllResponse, error) {
	s.lastLogoutAll = request
	return s.logoutAllResult, s.logoutAllErr
}

func (s *fakeHTTPSessionService) ListSessions(_ context.Context, request authstepup.SessionListRequest) (authstepup.SessionListResponse, error) {
	s.lastList = request
	return s.listResult, s.listErr
}

func (s *fakeHTTPSessionService) RevokeSession(_ context.Context, request authstepup.SessionRevokeRequest) (authstepup.SessionRevokeResponse, error) {
	s.lastRevoke = request
	return s.revokeResult, s.revokeErr
}

type fakeHTTPSupportRecoveryService struct {
	result authstepup.SupportRecoveryRiskUnlockResponse
	err    error
	last   authstepup.SupportRecoveryRiskUnlockRequest
}

func (s *fakeHTTPSupportRecoveryService) RiskUnlock(_ context.Context, request authstepup.SupportRecoveryRiskUnlockRequest) (authstepup.SupportRecoveryRiskUnlockResponse, error) {
	s.last = request
	return s.result, s.err
}
