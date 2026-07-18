package ratelimit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
)

func TestLoadPolicyConfig(t *testing.T) {
	config, err := LoadConfig(filepath.Join("..", "..", "config", "api_rate_limit_policy.v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := config.ByKey("public.read.default.v1"); !ok {
		t.Fatalf("expected public.read.default.v1 policy")
	}
}

func TestLimiterReturnsHeadersAnd429(t *testing.T) {
	limiter := NewLimiter()
	now := time.Unix(10, 0)
	limiter.Now = func() time.Time { return now }
	policy := Policy{PolicyKey: "test.v1", PolicyVersion: 1, Limit: 1, WindowSeconds: 60}
	handler := Middleware(limiter, policy, func(*http.Request) string { return "actor-1" }, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/v1/public/test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("RateLimit-Remaining") != "0" {
		t.Fatalf("unexpected first response: code=%d headers=%v", rec.Code, rec.Header())
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("expected 429 with retry header, got code=%d headers=%v", rec.Code, rec.Header())
	}
	var problem api.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatalf("429 body is not a problem envelope: %v; body=%s", err, rec.Body.String())
	}
	if problem.Code != "rate.limit_exceeded" || problem.RequestID == "" || problem.Status != http.StatusTooManyRequests {
		t.Fatalf("429 problem = %#v, want standard rate.limit_exceeded envelope", problem)
	}
}

func TestRateLimitMiddlewareSeparatesPolicyVersionsAndReportsPolicyHeaders(t *testing.T) {
	limiter := NewLimiter()
	now := time.Unix(3_000, 0)
	limiter.Now = func() time.Time { return now }
	policy := Policy{
		PolicyKey:     "auth.identity_adapter_context.session.60s.v1",
		PolicyVersion: 1,
		Limit:         1,
		WindowSeconds: 60,
		ProblemCode:   "auth.rate_limited",
	}
	handler := Middleware(limiter, policy, func(*http.Request) string { return "session-hash" }, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/session/context", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	limited := httptest.NewRecorder()
	handler.ServeHTTP(limited, req)
	if limited.Code != http.StatusTooManyRequests {
		t.Fatalf("limited status = %d, want 429", limited.Code)
	}
	if limited.Header().Get("X-Zapna-RateLimit-Policy") != policy.PolicyKey ||
		limited.Header().Get("X-Zapna-RateLimit-Policy-Version") != "1" ||
		limited.Header().Get("RateLimit-Limit") != "1" ||
		limited.Header().Get("RateLimit-Remaining") != "0" ||
		limited.Header().Get("RateLimit-Reset") == "" ||
		limited.Header().Get("Retry-After") == "" {
		t.Fatalf("429 missing durable policy headers: %#v", limited.Header())
	}
	var problem api.Problem
	if err := json.Unmarshal(limited.Body.Bytes(), &problem); err != nil {
		t.Fatalf("429 body is not a problem envelope: %v; body=%s", err, limited.Body.String())
	}
	if problem.Code != "auth.rate_limited" || problem.Meta["rate_limit_policy"] != policy.PolicyKey || problem.Meta["rate_limit_policy_version"] != float64(1) {
		t.Fatalf("429 problem missing policy metadata: %#v", problem)
	}

	policy.PolicyVersion = 2
	versioned := Middleware(limiter, policy, func(*http.Request) string { return "session-hash" }, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	allowedAfterVersionBump := httptest.NewRecorder()
	versioned.ServeHTTP(allowedAfterVersionBump, req)
	if allowedAfterVersionBump.Code != http.StatusNoContent {
		t.Fatalf("policy version bump should use a fresh bucket, got %d", allowedAfterVersionBump.Code)
	}
}

func TestRateLimitPolicyConfigIncludesV2026AuthBuckets(t *testing.T) {
	config, err := LoadConfig(filepath.Join("..", "..", "config", "api_rate_limit_policy.v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]struct {
		template              string
		limit                 int
		windowSeconds         int
		problemCode           string
		redisUnavailable      string
		retryAfterCapSeconds  int
		stagingDrillPerMinute int
	}{
		"auth.otp_send.phone_purpose.10m.v1":                          {"phone_hmac:purpose", 3, 600, "auth.rate_limited", "postgres_fallback", 3600, 500},
		"auth.otp_send.phone_purpose.24h.v1":                          {"phone_hmac:purpose", 10, 86400, "auth.rate_limited", "postgres_fallback", 86400, 500},
		"auth.otp_send.ip_network_purpose.10m.v1":                     {"ip_network_hash:purpose", 20, 600, "auth.rate_limited", "fail_closed", 3600, 500},
		"auth.otp_send.device_purpose.10m.v1":                         {"device_binding_or_client_fingerprint:purpose", 5, 600, "auth.rate_limited", "fail_closed", 3600, 500},
		"auth.proof_resend.decision.30s.v1":                           {"proof_send_decision_id", 1, 30, "auth.rate_limited", "postgres_fallback", 3600, 0},
		"auth.proof_verify_handoff.flow_ttl.v1":                       {"kratos_flow_ref_hash", 5, 0, "auth.otp_max_attempts", "fail_closed", 3600, 0},
		"auth.proof_verify_handoff.phone_purpose.10m.v1":              {"phone_hmac:purpose", 10, 600, "auth.rate_limited", "postgres_fallback", 3600, 0},
		"auth.identity_adapter_context.session.60s.v1":                {"kratos_session_id_hash", 60, 60, "auth.rate_limited", "postgres_fallback", 3600, 200},
		"auth.step_up_challenge.actor_action.10m.v1":                  {"actor_id:action_key", 3, 600, "auth.rate_limited", "postgres_fallback", 3600, 100},
		"auth.step_up_challenge.target_action.30m.v1":                 {"target_hash:action_key", 5, 1800, "auth.rate_limited", "postgres_fallback", 3600, 100},
		"auth.step_up_proof_verify.challenge_ttl.v1":                  {"challenge_id", 5, 0, "auth.step_up_proof_invalid", "postgres_fallback", 3600, 0},
		"auth.step_up_token_consume_denial.actor_action_target.5m.v1": {"actor_id:action_key:target_hash", 10, 300, "auth.rate_limited", "fail_closed", 3600, 0},
		"auth.support_recovery_risk_unlock.case.24h.v1":               {"case_id", 3, 86400, "auth.rate_limited", "postgres_fallback", 3600, 0},
	}
	for key, want := range expected {
		policy, ok := config.ByKey(key)
		if !ok {
			t.Fatalf("missing policy %s", key)
		}
		if policy.BucketKeyTemplate != want.template ||
			policy.Limit != want.limit ||
			policy.WindowSeconds != want.windowSeconds ||
			policy.ProblemCode != want.problemCode ||
			policy.RedisUnavailable != want.redisUnavailable ||
			policy.RetryAfterCapSeconds != want.retryAfterCapSeconds ||
			policy.StagingDrillPerMinute != want.stagingDrillPerMinute {
			t.Fatalf("policy %s = %#v", key, policy)
		}
	}
}

func TestRateLimitPolicyConfigIncludesV2029VariantOriginImageCapacity(t *testing.T) {
	config, err := LoadConfig(filepath.Join("..", "..", "config", "api_rate_limit_policy.v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	policy, ok := config.ByKey("upload.variant_origin.image.v1")
	if !ok {
		t.Fatal("missing upload.variant_origin.image.v1 policy")
	}
	const pilotPublicImageRequestsPerMinute = 6000
	if policy.RoutePattern != "/v1/internal/uploads/variant-*/{variant_ref}" ||
		policy.Method != http.MethodGet || policy.BucketKeyTemplate != "actor:route" ||
		policy.Limit < 2*pilotPublicImageRequestsPerMinute || policy.WindowSeconds != 60 ||
		policy.Scope != "v2_029_variant_origin_image" || policy.ProblemCode != "rate.limit_exceeded" {
		t.Fatalf("variant-origin image policy = %#v", policy)
	}
}

func TestRateLimitPolicyConfigIncludesV2032SupportDiagnosticsBucket(t *testing.T) {
	config, err := LoadConfig(filepath.Join("..", "..", "config", "api_rate_limit_policy.v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	policy, ok := config.ByKey("support.source_truth.diagnostics.read.case.60s.v1")
	if !ok {
		t.Fatalf("missing support.source_truth.diagnostics.read.case.60s.v1 policy")
	}
	if policy.RoutePattern != "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}" ||
		policy.Method != http.MethodGet ||
		policy.BucketKeyTemplate != "actor_id:support_case_id" ||
		policy.Limit != 60 ||
		policy.WindowSeconds != 60 ||
		policy.Burst != 10 ||
		policy.Scope != "v2_032_support_diagnostics" ||
		policy.Owner != "Security" ||
		policy.RedisUnavailable != "fail_closed" ||
		policy.ProblemCode != "rate.limit_exceeded" {
		t.Fatalf("support diagnostics policy = %#v", policy)
	}
}

func TestRateLimitMiddlewareUsesPolicyProblemCodeAndRetryAfterCap(t *testing.T) {
	limiter := NewLimiter()
	now := time.Unix(1_000, 0)
	limiter.Now = func() time.Time { return now }
	policy := Policy{
		PolicyKey:            "auth.otp_send.phone_purpose.10m.v1",
		PolicyVersion:        1,
		Limit:                1,
		WindowSeconds:        60,
		ProblemCode:          "auth.rate_limited",
		RetryAfterCapSeconds: 5,
	}
	handler := Middleware(limiter, policy, func(*http.Request) string { return "phone-hmac:login" }, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "5" {
		t.Fatalf("expected capped 429 retry header, got code=%d headers=%v", rec.Code, rec.Header())
	}
	var problem api.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatalf("429 body is not a problem envelope: %v; body=%s", err, rec.Body.String())
	}
	if problem.Code != "auth.rate_limited" || problem.Status != http.StatusTooManyRequests {
		t.Fatalf("429 problem = %#v, want auth.rate_limited envelope", problem)
	}
}

func TestRateLimitMiddlewareFailsClosedForDynamicWindowPolicy(t *testing.T) {
	limiter := NewLimiter()
	now := time.Unix(2_000, 0)
	limiter.Now = func() time.Time { return now }
	policy := Policy{
		PolicyKey:            "auth.step_up_proof_verify.challenge_ttl.v1",
		PolicyVersion:        1,
		Limit:                5,
		WindowSeconds:        0,
		WindowSource:         "challenge_ttl",
		ProblemCode:          "auth.step_up_proof_invalid",
		RetryAfterCapSeconds: 3600,
	}
	handler := Middleware(limiter, policy, func(*http.Request) string { return "challenge" }, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/auth/step-up/challenges/challenge/verify", nil))
	if rec.Code != http.StatusBadRequest || rec.Header().Get("Retry-After") != "3600" {
		t.Fatalf("expected fail-closed auth.step_up_proof_invalid response for unresolved dynamic window, got code=%d headers=%v", rec.Code, rec.Header())
	}
	var problem api.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem body is invalid: %v; body=%s", err, rec.Body.String())
	}
	if problem.Code != "auth.step_up_proof_invalid" || problem.Status != http.StatusBadRequest {
		t.Fatalf("problem = %#v, want auth.step_up_proof_invalid envelope", problem)
	}
}
