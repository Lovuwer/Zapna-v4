package authstepup

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/idempotency"
)

func TestStepUpChallengeHTTPHandlerPropagatesFactsAndReturnsCreated(t *testing.T) {
	service := &fakeChallengeAPI{response: StepUpChallengeResponse{
		ChallengeID:          "aaaaaaaa-aaaa-4aaa-8aaa-000000000001",
		ActionKey:            StepUpActionPaymentMethodRemove,
		RequiredProofMethods: []string{"otp"},
		ExpiresInSeconds:     180,
		Nonce:                "AAAAAAAAAAAAAAAAAAAAAA",
	}}
	handler := NewStepUpChallengeHTTPHandler(service)
	body := `{"action_key":"payment_method_remove","target_type":"payment_method","target_id":"55555555-5555-4555-8555-555555555555","case_id":null}`
	request := httptest.NewRequest(http.MethodPost, DefaultStepUpChallengePath+"?trace=1", strings.NewReader(body))
	request.Header.Set(api.RequestIDHeader, challengeTestRequest)
	request.Header.Set("Authorization", "Bearer kratos-session")
	request.Header.Set(idempotency.Header, "idem-handler-001")
	request.Header.Set("X-Correlation-ID", "corr-handler")
	request.Header.Set("X-Client-Operation-ID", "op-handler")
	recorder := httptest.NewRecorder()

	handler.Create(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data StepUpChallengeResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	response := envelope.Data
	if response.ChallengeID != service.response.ChallengeID || response.Nonce == "" {
		t.Fatalf("response = %#v", response)
	}
	if service.last.Method != http.MethodPost || service.last.Path != DefaultStepUpChallengePath || service.last.RawQuery != "trace=1" {
		t.Fatalf("request facts = %#v", service.last)
	}
	if string(service.last.Body) != body || service.last.IdempotencyKey != "idem-handler-001" {
		t.Fatalf("body/idempotency facts = %q/%q", service.last.Body, service.last.IdempotencyKey)
	}
	if service.last.RawSessionEvidence != "Bearer kratos-session" || service.last.WebSocketCredential {
		t.Fatalf("session facts = evidence:%q ws:%t", service.last.RawSessionEvidence, service.last.WebSocketCredential)
	}
}

func TestStepUpChallengeHTTPHandlerMarksWebSocketOnlyCredential(t *testing.T) {
	service := &fakeChallengeAPI{err: StepUpChallengeProblem(CodeIdentitySessionInvalid, 0, context.Canceled)}
	handler := NewStepUpChallengeHTTPHandler(service)
	request := httptest.NewRequest(http.MethodPost, DefaultStepUpChallengePath, strings.NewReader(`{"action_key":"payment_method_remove","target_type":"payment_method","target_id":"55555555-5555-4555-8555-555555555555"}`))
	request.Header.Set(api.RequestIDHeader, challengeTestRequest)
	request.Header.Set(idempotency.Header, "idem-handler-002")
	request.Header.Set("Upgrade", "websocket")
	recorder := httptest.NewRecorder()

	handler.Create(recorder, request)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401, body=%s", recorder.Code, recorder.Body.String())
	}
	if !service.last.WebSocketCredential {
		t.Fatalf("expected websocket-only credential marker")
	}
	if service.last.RawSessionEvidence != "" {
		t.Fatalf("unexpected session evidence: %q", service.last.RawSessionEvidence)
	}
}

func TestStepUpChallengeHTTPHandlerVerifyPropagatesFactsAndReturnsToken(t *testing.T) {
	challengeID := "aaaaaaaa-aaaa-4aaa-8aaa-000000000001"
	service := &fakeChallengeAPI{verifyResponse: StepUpChallengeVerifyResponse{
		StepUpToken:      "compact.step-up.token",
		ActionKey:        StepUpActionPaymentMethodRemove,
		ExpiresInSeconds: 180,
		TokenClaims: StepUpTokenPublicClaims{
			Audience:   StepUpTokenAudience,
			Capability: "customer.payment_method.delete",
			TargetHash: "v1:target_hash",
			NonceHash:  "v1:nonce_hash",
		},
	}}
	handler := NewStepUpChallengeHTTPHandler(service)
	body := `{"proof_method":"otp","proof_evidence_ref":"kratos-proof-ref","challenge_nonce":"AAAAAAAAAAAAAAAAAAAAAA"}`
	request := httptest.NewRequest(http.MethodPost, DefaultStepUpChallengePath+"/"+challengeID+"/verify?trace=1", strings.NewReader(body))
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("challenge_id", challengeID)
	request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeContext))
	request.Header.Set(api.RequestIDHeader, challengeTestRequest)
	request.Header.Set("Authorization", "Bearer kratos-session")
	request.Header.Set("X-Device-Binding-Proof", "v1:device-binding:opaque")
	request.Header.Set(idempotency.Header, "idem-handler-verify-001")
	request.Header.Set("X-Correlation-ID", "corr-handler")
	request.Header.Set("X-Client-Operation-ID", "op-handler")
	recorder := httptest.NewRecorder()

	handler.Verify(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data StepUpChallengeVerifyResponse `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	response := envelope.Data
	if response.StepUpToken != service.verifyResponse.StepUpToken || response.TokenClaims.Audience != StepUpTokenAudience {
		t.Fatalf("response = %#v", response)
	}
	if service.verifyLast.ChallengeID != challengeID || service.verifyLast.Method != http.MethodPost || service.verifyLast.RawQuery != "trace=1" {
		t.Fatalf("request facts = %#v", service.verifyLast)
	}
	if string(service.verifyLast.Body) != body || service.verifyLast.IdempotencyKey != "idem-handler-verify-001" {
		t.Fatalf("body/idempotency facts = %q/%q", service.verifyLast.Body, service.verifyLast.IdempotencyKey)
	}
	if service.verifyLast.ProofEvidenceRef != "kratos-proof-ref" || service.verifyLast.ChallengeNonce == "" {
		t.Fatalf("proof fields = %#v", service.verifyLast)
	}
	if service.verifyLast.DeviceBindingProof != "v1:device-binding:opaque" {
		t.Fatalf("device binding proof was not propagated")
	}
	if service.verifyLast.RawSessionEvidence != "Bearer kratos-session" || service.verifyLast.WebSocketCredential {
		t.Fatalf("session facts = evidence:%q ws:%t", service.verifyLast.RawSessionEvidence, service.verifyLast.WebSocketCredential)
	}
}

func TestStepUpChallengeHTTPHandlerReplaysStoredFailureBody(t *testing.T) {
	storedBody := []byte(`{"type":"https://api.zapna.example/problems/auth.rate_limited","title":"Rate limited","status":429,"code":"auth.rate_limited","detail":"stored detail","request_id":"original-request","retryable":true,"fields":[],"meta":{"source":"stored"}}`)
	service := &fakeChallengeAPI{err: replayedStepUpChallengeProblem(idempotency.Record{
		ResponseStatus: http.StatusTooManyRequests,
		ResponseBody:   storedBody,
	})}
	handler := NewStepUpChallengeHTTPHandler(service)
	request := httptest.NewRequest(http.MethodPost, DefaultStepUpChallengePath, strings.NewReader(`{"action_key":"payment_method_remove","target_type":"payment_method","target_id":"55555555-5555-4555-8555-555555555555"}`))
	request.Header.Set(api.RequestIDHeader, challengeTestRequest)
	request.Header.Set(idempotency.Header, "idem-handler-003")
	request.Header.Set("Authorization", "Bearer kratos-session")
	recorder := httptest.NewRecorder()

	handler.Create(recorder, request)

	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429, body=%s", recorder.Code, recorder.Body.String())
	}
	if strings.TrimSpace(recorder.Body.String()) != string(storedBody) {
		t.Fatalf("replayed body = %s, want stored body %s", recorder.Body.String(), storedBody)
	}
	if recorder.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("missing replay marker header: %#v", recorder.Header())
	}
}

func TestStepUpChallengeProblemIncludesRetryAfterSecondsInBodyMeta(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, DefaultStepUpChallengePath, nil)
	request.Header.Set(api.RequestIDHeader, challengeTestRequest)
	response := httptest.NewRecorder()

	writeStepUpChallengeProblem(response, request, StepUpChallengeProblem("auth.rate_limited", 120, context.Canceled))

	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429: %s", response.Code, response.Body.String())
	}
	if response.Header().Get("Retry-After") != "120" {
		t.Fatalf("Retry-After = %q, want 120", response.Header().Get("Retry-After"))
	}
	var problem api.Problem
	if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	if got := problem.Meta["retry_after_seconds"]; got != float64(120) {
		t.Fatalf("retry_after_seconds meta = %#v, want 120", got)
	}
}

type fakeChallengeAPI struct {
	response       StepUpChallengeResponse
	err            error
	last           StepUpChallengeRequest
	verifyResponse StepUpChallengeVerifyResponse
	verifyErr      error
	verifyLast     StepUpChallengeVerifyRequest
}

func (f *fakeChallengeAPI) CreateStepUpChallenge(_ context.Context, request StepUpChallengeRequest) (StepUpChallengeResponse, error) {
	f.last = request
	if f.err != nil {
		return StepUpChallengeResponse{}, f.err
	}
	return f.response, nil
}

func (f *fakeChallengeAPI) VerifyStepUpChallenge(_ context.Context, request StepUpChallengeVerifyRequest) (StepUpChallengeVerifyResponse, error) {
	f.verifyLast = request
	if f.verifyErr != nil {
		return StepUpChallengeVerifyResponse{}, f.verifyErr
	}
	return f.verifyResponse, nil
}
