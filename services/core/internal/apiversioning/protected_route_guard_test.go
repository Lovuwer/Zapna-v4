package apiversioning

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProtectedRouteGuardBlocksBeforeControllerExecution(t *testing.T) {
	for _, tc := range []struct {
		name     string
		decision CompatibilityDecisionKind
		status   int
		code     string
	}{
		{name: "force upgrade", decision: DecisionForceUpgrade, status: http.StatusUpgradeRequired, code: "mobile.force_upgrade_required"},
		{name: "runtime blocked", decision: DecisionRuntimeBlocked, status: http.StatusUpgradeRequired, code: "mobile.runtime_blocked"},
		{name: "unsupported api client", decision: DecisionUnsupportedAPIClient, status: http.StatusUpgradeRequired, code: "mobile.unsupported_api_client"},
		{name: "kill switch", decision: DecisionKillSwitchBlocked, status: http.StatusServiceUnavailable, code: "mobile.kill_switch_blocked"},
		{name: "route sunset", decision: DecisionRouteSunset, status: http.StatusGone, code: "api.route_sunset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			guarded := ProtectedRouteGuard(
				RouteContext{Pattern: "/v1/customer/orders", Method: http.MethodGet, Status: RouteStatusActive},
				staticDecisionProvider(CompatibilityDecision{
					Decision:    tc.decision,
					ReasonCode:  "test_block",
					Policy:      testCompatibilityPolicy(time.Now().UTC()),
					Mobile:      testMobileHeaders("1.0.0", "1.0.0", "1.0.0", "production"),
					SupportCode: string(tc.decision),
				}),
				func() string { return "req-guard" },
			)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			}))

			response := httptest.NewRecorder()
			request := mobileHeaderRequest(http.MethodGet, "/v1/customer/orders")
			guarded.ServeHTTP(response, request)

			if called {
				t.Fatalf("handler executed for %s", tc.decision)
			}
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.status, response.Body.String())
			}
			if response.Header().Get(CompatibilityDecisionHeader) != string(tc.decision) {
				t.Fatalf("decision header = %q, want %s", response.Header().Get(CompatibilityDecisionHeader), tc.decision)
			}
			var problem struct {
				Code      string         `json:"code"`
				RequestID string         `json:"request_id"`
				Meta      map[string]any `json:"meta"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
				t.Fatalf("problem response is not JSON: %v", err)
			}
			var raw map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &raw); err != nil {
				t.Fatalf("problem response is not JSON object: %v", err)
			}
			if _, ok := raw["_meta"]; ok {
				t.Fatalf("mobile block problem must not use legacy _meta envelope: %s", response.Body.String())
			}
			for _, legacyTopLevel := range []string{"app", "platform", "reason_code", "compatibility_decision", "support"} {
				if _, ok := raw[legacyTopLevel]; ok {
					t.Fatalf("mobile detail %s must be nested under meta: %s", legacyTopLevel, response.Body.String())
				}
			}
			if problem.Code != tc.code {
				t.Fatalf("problem code = %q, want %q; body=%s", problem.Code, tc.code, response.Body.String())
			}
			if problem.RequestID != "req-guard" {
				t.Fatalf("problem request_id = %q, want req-guard", problem.RequestID)
			}
			if problem.Meta["schema_version"] != DefaultSchemaVersion {
				t.Fatalf("problem missing meta schema version: %#v", problem.Meta)
			}
			if problem.Meta["app"] != "customer" || problem.Meta["platform"] != "android" {
				t.Fatalf("problem missing meta app/platform: %#v", problem.Meta)
			}
			if problem.Meta["reason_code"] != "test_block" {
				t.Fatalf("problem missing meta reason code: %#v", problem.Meta)
			}
			if problem.Meta["compatibility_decision"] != string(tc.decision) {
				t.Fatalf("problem missing meta compatibility decision: %#v", problem.Meta)
			}
			support, ok := problem.Meta["support"].(map[string]any)
			if !ok || support["support_route"] != "/v1/_meta/support/blocked-client" {
				t.Fatalf("problem missing meta support route: %#v", problem.Meta["support"])
			}
		})
	}
}

func TestProtectedRouteGuardBlocksMobileNamespaceWhenHeadersAreMissing(t *testing.T) {
	providerCalled := false
	handlerCalled := false
	guarded := ProtectedRouteGuard(
		RouteContext{Pattern: "/v1/customer/orders", Method: http.MethodGet, Status: RouteStatusActive, MobileImpactRequired: true, RequireMobileHeaders: true},
		func(*http.Request, RouteContext) (CompatibilityDecision, error) {
			providerCalled = true
			return CompatibilityDecision{Decision: DecisionAllow}, nil
		},
		func() string { return "req-missing-mobile-headers" },
	)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusNoContent)
	}))

	response := httptest.NewRecorder()
	guarded.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/customer/orders", nil))

	if providerCalled {
		t.Fatalf("compatibility provider should not run without mobile headers")
	}
	if handlerCalled {
		t.Fatalf("handler executed without mobile headers on a mobile route")
	}
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", response.Code, response.Body.String())
	}
	var problem struct {
		Code string         `json:"code"`
		Meta map[string]any `json:"meta"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem response is not JSON: %v", err)
	}
	if problem.Code != "api.invalid_version_policy_request" || problem.Meta["reason_code"] != "missing_mobile_headers" {
		t.Fatalf("problem = %#v, want missing_mobile_headers policy error", problem)
	}
}

func TestProtectedRouteGuardAllowsApprovedRoutesDuringBlocks(t *testing.T) {
	for _, tc := range []struct {
		name     string
		route    RouteContext
		decision CompatibilityDecisionKind
	}{
		{
			name:     "version policy allowed during force upgrade",
			route:    RouteContext{Pattern: "/v1/_meta/version-policy", Method: http.MethodGet, ForceUpgradeAllowed: true, KillSwitchAllowed: true},
			decision: DecisionForceUpgrade,
		},
		{
			name:     "logout allowed during force upgrade",
			route:    RouteContext{Pattern: "/v1/auth/logout", Method: http.MethodPost, ForceUpgradeAllowed: true},
			decision: DecisionForceUpgrade,
		},
		{
			name:     "support route allowed during kill switch",
			route:    RouteContext{Pattern: "/v1/_meta/support/blocked-client", Method: http.MethodGet, ForceUpgradeAllowed: true, KillSwitchAllowed: true},
			decision: DecisionKillSwitchBlocked,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			guarded := ProtectedRouteGuard(
				tc.route,
				staticDecisionProvider(CompatibilityDecision{Decision: tc.decision, Policy: testCompatibilityPolicy(time.Now().UTC())}),
				func() string { return "req-allowed" },
			)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			}))

			response := httptest.NewRecorder()
			guarded.ServeHTTP(response, mobileHeaderRequest(tc.route.Method, tc.route.Pattern))

			if !called {
				t.Fatalf("allowed route handler was not called")
			}
			if response.Code != http.StatusNoContent {
				t.Fatalf("status = %d, want 204: %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestProtectedRouteGuardHonorsRouteContextAllowFlags(t *testing.T) {
	for _, tc := range []struct {
		name            string
		route           RouteContext
		decision        CompatibilityDecisionKind
		wantStatus      int
		wantHandlerCall bool
	}{
		{
			name:            "force upgrade flag is required even for a fixed route",
			route:           RouteContext{Pattern: "/v1/auth/logout", Method: http.MethodPost},
			decision:        DecisionForceUpgrade,
			wantStatus:      http.StatusUpgradeRequired,
			wantHandlerCall: false,
		},
		{
			name:            "otp send fixed allowlist does not bypass missing route flag",
			route:           RouteContext{Pattern: "/v1/auth/otp/send", Method: http.MethodPost},
			decision:        DecisionForceUpgrade,
			wantStatus:      http.StatusUpgradeRequired,
			wantHandlerCall: false,
		},
		{
			name:            "session context fixed allowlist does not bypass missing route flag",
			route:           RouteContext{Pattern: "/v1/auth/session/context", Method: http.MethodPost},
			decision:        DecisionForceUpgrade,
			wantStatus:      http.StatusUpgradeRequired,
			wantHandlerCall: false,
		},
		{
			name:            "step up fixed allowlist does not bypass missing route flag",
			route:           RouteContext{Pattern: "/v1/auth/step-up/challenges", Method: http.MethodPost},
			decision:        DecisionKillSwitchBlocked,
			wantStatus:      http.StatusServiceUnavailable,
			wantHandlerCall: false,
		},
		{
			name:            "kill switch requires both route flags",
			route:           RouteContext{Pattern: "/v1/_meta/version-policy", Method: http.MethodGet, ForceUpgradeAllowed: true},
			decision:        DecisionKillSwitchBlocked,
			wantStatus:      http.StatusServiceUnavailable,
			wantHandlerCall: false,
		},
		{
			name:            "kill switch allows explicitly approved route",
			route:           RouteContext{Pattern: "/v1/_meta/version-policy", Method: http.MethodGet, ForceUpgradeAllowed: true, KillSwitchAllowed: true},
			decision:        DecisionKillSwitchBlocked,
			wantStatus:      http.StatusNoContent,
			wantHandlerCall: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			guarded := ProtectedRouteGuard(
				tc.route,
				staticDecisionProvider(CompatibilityDecision{Decision: tc.decision, Policy: testCompatibilityPolicy(time.Now().UTC())}),
				func() string { return "req-route-flags" },
			)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			}))

			response := httptest.NewRecorder()
			guarded.ServeHTTP(response, mobileHeaderRequest(tc.route.Method, tc.route.Pattern))
			if called != tc.wantHandlerCall {
				t.Fatalf("handler called = %t, want %t", called, tc.wantHandlerCall)
			}
			if response.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, tc.wantStatus, response.Body.String())
			}
		})
	}
}

func TestProtectedRouteGuardWarningHeaders(t *testing.T) {
	deadline := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	guarded := ProtectedRouteGuard(
		RouteContext{Pattern: "/v1/customer/orders", Method: http.MethodGet},
		staticDecisionProvider(CompatibilityDecision{Decision: DecisionDeadlineUpgrade, GraceDeadlineAt: &deadline}),
		func() string { return "req-warning" },
	)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	response := httptest.NewRecorder()
	guarded.ServeHTTP(response, mobileHeaderRequest(http.MethodGet, "/v1/customer/orders"))

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", response.Code)
	}
	if response.Header().Get(CompatibilityDecisionHeader) != string(DecisionDeadlineUpgrade) {
		t.Fatalf("decision header = %q", response.Header().Get(CompatibilityDecisionHeader))
	}
	if response.Header().Get(GraceDeadlineHeader) == "" {
		t.Fatalf("deadline warning missing %s", GraceDeadlineHeader)
	}
}

func TestProtectedRouteGuardFailsOpenOnlyForCachedAllowWithinTwelveHours(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	calls := 0
	called := 0
	guarded := protectedRouteGuard(
		RouteContext{Pattern: "/v1/customer/orders", Method: http.MethodGet},
		func(*http.Request, RouteContext) (CompatibilityDecision, error) {
			calls++
			if calls == 1 {
				return CompatibilityDecision{Decision: DecisionAllow}, nil
			}
			return CompatibilityDecision{}, errCompatibilityProviderUnavailableForTest{}
		},
		func() string { return "req-cache" },
		func() time.Time { return now },
	)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called++
		w.WriteHeader(http.StatusNoContent)
	}))

	first := httptest.NewRecorder()
	guarded.ServeHTTP(first, mobileHeaderRequest(http.MethodGet, "/v1/customer/orders"))
	if first.Code != http.StatusNoContent || called != 1 {
		t.Fatalf("initial allow status=%d called=%d", first.Code, called)
	}

	second := httptest.NewRecorder()
	guarded.ServeHTTP(second, mobileHeaderRequest(http.MethodGet, "/v1/customer/orders"))
	if second.Code != http.StatusNoContent || called != 2 {
		t.Fatalf("cached allow did not fail open: status=%d called=%d body=%s", second.Code, called, second.Body.String())
	}

	now = now.Add(12*time.Hour + time.Second)
	third := httptest.NewRecorder()
	guarded.ServeHTTP(third, mobileHeaderRequest(http.MethodGet, "/v1/customer/orders"))
	if third.Code != http.StatusServiceUnavailable || called != 2 {
		t.Fatalf("expired cached allow should fail closed: status=%d called=%d body=%s", third.Code, called, third.Body.String())
	}
}

func TestProtectedRouteGuardMarksDecisionServiceDownOnProviderError(t *testing.T) {
	RecordCompatibilityDecisionServiceUp(true)
	guarded := protectedRouteGuard(
		RouteContext{Pattern: "/v1/customer/orders", Method: http.MethodGet},
		func(*http.Request, RouteContext) (CompatibilityDecision, error) {
			return CompatibilityDecision{}, errCompatibilityProviderUnavailableForTest{}
		},
		func() string { return "req-provider-down" },
		func() time.Time { return time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC) },
	)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("handler should not execute without a cached allow")
	}))

	response := httptest.NewRecorder()
	guarded.ServeHTTP(response, mobileHeaderRequest(http.MethodGet, "/v1/customer/orders"))

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503: %s", response.Code, response.Body.String())
	}
	if CompatibilityDecisionServiceUp() != 0 {
		t.Fatalf("compatibility decision service metric = %d, want 0", CompatibilityDecisionServiceUp())
	}
	RecordCompatibilityDecisionServiceUp(true)
}

type errCompatibilityProviderUnavailableForTest struct{}

func (errCompatibilityProviderUnavailableForTest) Error() string {
	return "compatibility provider unavailable"
}

func staticDecisionProvider(decision CompatibilityDecision) CompatibilityDecisionProvider {
	return func(*http.Request, RouteContext) (CompatibilityDecision, error) {
		return decision, nil
	}
}

func mobileHeaderRequest(method, path string) *http.Request {
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set(MobileAppHeader, "customer")
	request.Header.Set(MobilePlatformHeader, "android")
	request.Header.Set(MobileAppVersionHeader, "1.0.0")
	request.Header.Set(MobileBuildNumberHeader, "100")
	request.Header.Set(MobileRuntimeVersionHeader, "1.0.0")
	request.Header.Set(MobileUpdateChannelHeader, "production")
	request.Header.Set(MobileAPIClientVersionHeader, "1.0.0")
	request.Header.Set(MobileInstallIDHeader, "inst_01HYZPNATEST00000000000000")
	return request
}
