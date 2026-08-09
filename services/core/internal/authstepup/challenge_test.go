package authstepup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup/stagingproof"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
)

const (
	challengeTestActorID  = "11111111-1111-4111-8111-111111111111"
	challengeTestDeviceID = "22222222-2222-4222-8222-222222222222"
	challengeTestTenantID = "33333333-3333-4333-8333-333333333333"
	challengeTestRequest  = "44444444-4444-4444-8444-444444444444"
	challengeTestPMID     = "55555555-5555-4555-8555-555555555555"
	challengeTestRiskID   = "66666666-6666-4666-8666-666666666666"
	challengeTestSession  = "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd"
)

func TestStepUpChallengeCreatePersistsNonceAuditAndIdempotencyReplay(t *testing.T) {
	service, store := newChallengeTestService(t)
	request := baseChallengeRequest()

	response, err := service.CreateStepUpChallenge(context.Background(), request)
	if err != nil {
		t.Fatalf("CreateStepUpChallenge returned error: %v", err)
	}
	if response.ChallengeID == "" || response.ActionKey != StepUpActionPaymentMethodRemove || response.ExpiresInSeconds != 180 {
		t.Fatalf("response = %#v", response)
	}
	if got := strings.Join(response.RequiredProofMethods, ","); got != "otp" {
		t.Fatalf("required proof methods = %q, want otp", got)
	}
	if response.Nonce == "" {
		t.Fatalf("nonce missing from response")
	}
	if len(store.records) != 1 {
		t.Fatalf("records = %d, want 1", len(store.records))
	}
	record := store.records[0]
	if record.ChallengeNonceHash == response.Nonce {
		t.Fatalf("raw nonce was persisted as challenge_nonce_hash")
	}
	if _, err := ParseNonceHash(record.ChallengeNonceHash); err != nil {
		t.Fatalf("challenge nonce hash is malformed: %v", err)
	}
	if record.NonceVersion != ChallengeNonceVersion || record.Status != ChallengeStatusProofPending {
		t.Fatalf("record nonce/status = %s/%s", record.NonceVersion, record.Status)
	}
	if len(store.events) != 1 || store.events[0].EventName != string(EventAuthStepUpChallengeCreated) {
		t.Fatalf("security events = %#v", store.events)
	}
	serialized, _ := json.Marshal(struct {
		Records []StepUpChallengeRecord
		Events  []audit.SecurityEvent
	}{Records: store.records, Events: store.events})
	if strings.Contains(string(serialized), response.Nonce) {
		t.Fatalf("raw nonce leaked into persisted record or audit event")
	}
	if len(store.completions) != 1 {
		t.Fatalf("idempotency completions = %d, want 1", len(store.completions))
	}
	if store.records[0].TenantID != "" || store.completions[0].TenantID != "00000000-0000-0000-0000-000000000000" {
		t.Fatalf("record/idempotency tenant mismatch: record=%q completion=%q", store.records[0].TenantID, store.completions[0].TenantID)
	}
	var persistedReplay StepUpChallengeResponse
	if err := json.Unmarshal(store.completions[0].Body, &persistedReplay); err != nil {
		t.Fatalf("persisted idempotency body is not a challenge response: %v", err)
	}
	if persistedReplay.ChallengeID != response.ChallengeID || persistedReplay.Nonce != response.Nonce {
		t.Fatalf("persisted replay response = %#v, want original nonce-bearing response", persistedReplay)
	}

	replayed, err := service.CreateStepUpChallenge(context.Background(), request)
	if err != nil {
		t.Fatalf("replay returned error: %v", err)
	}
	if !replayed.Replayed {
		t.Fatalf("expected idempotency replay")
	}
	if replayed.ChallengeID != response.ChallengeID || replayed.Nonce != response.Nonce {
		t.Fatalf("replay response drifted from original nonce-bearing response: %#v vs %#v", replayed, response)
	}
	if len(store.records) != 1 {
		t.Fatalf("replay created another challenge record")
	}
}

func TestStepUpChallengeTelemetryCarriesProofPolicyAndSafeKnownContext(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	observability.ResetRuntimeTraceSpansForTest()
	service, _ := newChallengeTestService(t)
	authenticated := challengeAuthResultWithCapabilities([]string{defaultChallengeAction().Capability})
	authenticated.Context.TenantID = challengeTestTenantID
	authenticated.Context.Capabilities.TenantID = challengeTestTenantID
	service.Authenticator = fakeChallengeAuthenticator{result: authenticated}
	setChallengeTestResourceTenant(service, challengeTestTenantID)

	ctx := observability.ContextWithTraceparent(context.Background(), "00-11111111111111111111111111111111-1111111111111111-01")
	if _, err := service.CreateStepUpChallenge(ctx, baseChallengeRequest()); err != nil {
		t.Fatalf("CreateStepUpChallenge returned error: %v", err)
	}

	logs := observability.RuntimeAuthLogFields()
	if len(logs) == 0 {
		t.Fatalf("expected auth operational log")
	}
	log := logs[len(logs)-1]
	for field, prefix := range map[string]string{
		"tenant_id":         "tenant:sha256:",
		"actor_id":          "actor:sha256:",
		"session_id":        "session:sha256:",
		"device_binding_id": "device:sha256:",
	} {
		if !strings.HasPrefix(log[field], prefix) {
			t.Fatalf("log field %s = %q, want safe %s reference in %#v", field, log[field], prefix, log)
		}
	}
	if log["action_key"] != StepUpActionPaymentMethodRemove || log["target_hash"] == "" || log["target_hash"] == "unknown" {
		t.Fatalf("challenge log missing action/target context: %#v", log)
	}

	foundMetric := false
	for _, sample := range observability.AuthMetricSamples() {
		if sample.Name == "auth_step_up_challenge_total" && sample.Labels["action_key"] == StepUpActionPaymentMethodRemove {
			foundMetric = true
			if sample.Labels["proof_policy"] != string(ProofPolicyCustomerOTPDevice) {
				t.Fatalf("challenge metric proof_policy = %q, want %q", sample.Labels["proof_policy"], ProofPolicyCustomerOTPDevice)
			}
		}
	}
	if !foundMetric {
		t.Fatalf("auth_step_up_challenge_total sample missing: %#v", observability.AuthMetricSamples())
	}
	spans := observability.RuntimeTraceSpans()
	if len(spans) == 0 {
		t.Fatalf("expected auth challenge trace span")
	}
	span := spans[len(spans)-1]
	if span.Name != "auth.step_up.challenge.create" || span.Attributes["proof_policy"] != string(ProofPolicyCustomerOTPDevice) {
		t.Fatalf("challenge span = %#v, want proof policy %q", span, ProofPolicyCustomerOTPDevice)
	}
}

func TestStepUpChallengeTelemetryCollapsesUnsafeUnknownActionKey(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	observability.ResetRuntimeTraceSpansForTest()
	service, _ := newChallengeTestService(t)
	request := baseChallengeRequest()
	request.ActionKey = "attacker@example.com"
	request.IdempotencyKey = "idem-unsafe-action-key"
	service.Registry = fakeChallengeRegistry{decision: registryMissingDecision(request.ActionKey, "")}

	_, err := service.CreateStepUpChallenge(context.Background(), request)
	if err == nil {
		t.Fatalf("CreateStepUpChallenge unexpectedly succeeded")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeStepUpActionNotRegistered {
		t.Fatalf("problem code = %s, want %s", problem.Code, CodeStepUpActionNotRegistered)
	}
	logs := observability.RuntimeAuthLogFields()
	if len(logs) == 0 {
		t.Fatalf("expected auth operational log")
	}
	if got := logs[len(logs)-1]["action_key"]; got != "unknown" {
		t.Fatalf("log action_key = %q, want unknown in %#v", got, logs[len(logs)-1])
	}
	foundDeniedMetric := false
	for _, sample := range observability.AuthMetricSamples() {
		if sample.Name == "auth_step_up_denied_total" {
			foundDeniedMetric = true
			if sample.Labels["action_key"] != "unknown" || sample.Labels["reason_code"] != "registry_missing" {
				t.Fatalf("denied metric labels = %#v, want unknown/registry_missing", sample.Labels)
			}
		}
	}
	if !foundDeniedMetric {
		t.Fatalf("auth_step_up_denied_total missing: %#v", observability.AuthMetricSamples())
	}
}

func TestStepUpChallengeRecordTenantPrefersLoadedTargetTenant(t *testing.T) {
	authContext := AuthContext{TenantID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"}
	target := Target{Binding: TargetBindingResource, TenantID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"}

	if tenantID := challengeRecordTenant(authContext, target); tenantID != target.TenantID {
		t.Fatalf("record tenant = %q, want loaded target tenant %q", tenantID, target.TenantID)
	}
}

func TestStepUpChallengeCreatePassesRawDeviceProofToSessionAuth(t *testing.T) {
	service, store := newChallengeTestService(t)
	now := service.Now()
	sessionService, _, _ := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      challengeTestActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{defaultChallengeAction().Capability},
		LoadedAt:     now,
	})
	service.Authenticator = nil
	service.AdapterContext = sessionService.AdapterContext
	service.EvidenceResolver = sessionService.EvidenceResolver
	setChallengeTestResourceTenant(service, testSessionTenantID)
	request := baseChallengeRequest()
	request.DeviceBindingProof = testDeviceBindingProofValue(testSessionDeviceID)
	request.Body = []byte(`{"action_key":"payment_method_remove","target_type":"payment_method","target_id":"55555555-5555-4555-8555-555555555555","case_id":null,"device_binding_proof":"` + request.DeviceBindingProof + `"}`)

	response, err := service.CreateStepUpChallenge(context.Background(), request)
	if err != nil {
		t.Fatalf("CreateStepUpChallenge returned error: %v", err)
	}
	if response.ChallengeID == "" {
		t.Fatalf("challenge response missing id: %#v", response)
	}
	if len(store.records) != 1 || store.records[0].DeviceBindingID != testSessionDeviceID {
		t.Fatalf("challenge record device binding = %#v, want %s", store.records, testSessionDeviceID)
	}
	adapterStore := concreteAdapterContextForTest(t, sessionService).Store.(*fakeAdapterContextStore)
	if adapterStore.lastDeviceProof.DeviceBindingID != testSessionDeviceID || len(adapterStore.lastDeviceProof.SecretHash) == 0 || adapterStore.lastDeviceProof.AllowMissingSecret {
		t.Fatalf("adapter device proof = %#v, want parsed raw proof with secret hash", adapterStore.lastDeviceProof)
	}
}

func TestStepUpChallengeCreateDenialsBeforeMutation(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*StepUpChallengeService, *fakeChallengeStore)
		code   string
	}{
		{
			name: "missing registry",
			mutate: func(service *StepUpChallengeService, _ *fakeChallengeStore) {
				service.Registry = fakeChallengeRegistry{decision: registryMissingDecision(StepUpActionPaymentMethodRemove, "")}
			},
			code: CodeStepUpActionNotRegistered,
		},
		{
			name: "disabled action",
			mutate: func(service *StepUpChallengeService, _ *fakeChallengeStore) {
				action := defaultChallengeAction()
				action.Enabled = false
				action.EnforcementMode = EnforcementModeDisabled
				service.Registry = fakeChallengeRegistry{action: action, decision: registryDisabledDecision(action.ActionKey, action.EnforcementMode)}
			},
			code: CodeStepUpActionDisabled,
		},
		{
			name: "missing capability",
			mutate: func(service *StepUpChallengeService, _ *fakeChallengeStore) {
				service.Authenticator = fakeChallengeAuthenticator{result: challengeAuthResultWithCapabilities(nil)}
			},
			code: CodeCapabilityDenied,
		},
		{
			name: "target not owned",
			mutate: func(service *StepUpChallengeService, _ *fakeChallengeStore) {
				service.TargetLoader = ptrTargetLoader(NewTargetLoader(TargetSources{
					Resources:    fakeResourceTargetSource{resource: ResourceTarget{TargetType: "payment_method", TargetID: challengeTestPMID, OwnerActorID: "77777777-7777-4777-8777-777777777777", Exists: true}},
					Capabilities: fakeTargetCapabilitySource{capabilities: []string{defaultChallengeAction().Capability}},
				}))
			},
			code: CodeStepUpTargetNotOwned,
		},
		{
			name: "sim swap risk",
			mutate: func(service *StepUpChallengeService, _ *fakeChallengeStore) {
				service.RiskChecker = fakeChallengeRiskChecker{decision: StepUpChallengeRiskDecision{Allowed: false, Code: CodeSIMSwapRisk, ReasonCode: "sim_swap_risk", RiskDecisionID: challengeTestRiskID, RiskLevel: "high"}}
			},
			code: CodeSIMSwapRisk,
		},
		{
			name: "recycled number risk",
			mutate: func(service *StepUpChallengeService, _ *fakeChallengeStore) {
				service.RiskChecker = fakeChallengeRiskChecker{decision: StepUpChallengeRiskDecision{Allowed: false, Code: CodeRecycledNumberRisk, ReasonCode: "recycled_number_risk", RiskDecisionID: challengeTestRiskID, RiskLevel: "high"}}
			},
			code: CodeRecycledNumberRisk,
		},
		{
			name: "device locked",
			mutate: func(service *StepUpChallengeService, _ *fakeChallengeStore) {
				service.RiskChecker = fakeChallengeRiskChecker{decision: StepUpChallengeRiskDecision{Allowed: false, Code: CodeDeviceRiskLocked, ReasonCode: "device_binding_failed", RiskDecisionID: challengeTestRiskID, RiskLevel: "high"}}
			},
			code: CodeDeviceRiskLocked,
		},
		{
			name: "provider unavailable",
			mutate: func(service *StepUpChallengeService, _ *fakeChallengeStore) {
				service.ProofGate = fakeChallengeProofGate{decision: StepUpChallengeProofDecision{Available: false, Code: CodeProviderUnavailableFailClosed}}
			},
			code: CodeProviderUnavailableFailClosed,
		},
		{
			name: "target pepper unavailable",
			mutate: func(service *StepUpChallengeService, _ *fakeChallengeStore) {
				service.PepperProvider = multiPurposePepperProvider{
					NoncePepperPurpose: Pepper{ID: "nonce", Secret: []byte("nonce-hash-pepper-for-challenge-tests-32")},
				}
			},
			code: CodeStepUpUnavailable,
		},
		{
			name: "audit unavailable",
			mutate: func(_ *StepUpChallengeService, store *fakeChallengeStore) {
				store.err = audit.ErrAuditWriteFailed
			},
			code: "auth.audit_unavailable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, store := newChallengeTestService(t)
			test.mutate(service, store)
			_, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
			if err == nil {
				t.Fatalf("expected error")
			}
			if problem := StepUpChallengeProblemFromError(err); problem.Code != test.code {
				t.Fatalf("problem code = %s, want %s (err=%v)", problem.Code, test.code, err)
			}
			if len(store.records) != 0 {
				t.Fatalf("denial persisted %d challenge records", len(store.records))
			}
		})
	}
}

func TestStepUpChallengeCreateDenialWritesSecurityEventAndFailsClosedOnAuditUnavailable(t *testing.T) {
	service, store := newChallengeTestService(t)
	service.Authenticator = fakeChallengeAuthenticator{result: challengeAuthResultWithCapabilities(nil)}

	_, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err == nil {
		t.Fatalf("expected missing capability error")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeCapabilityDenied {
		t.Fatalf("problem code = %s, want %s", problem.Code, CodeCapabilityDenied)
	}
	if len(store.records) != 0 {
		t.Fatalf("denial persisted %d challenge records", len(store.records))
	}
	writer := service.SecurityEventWriter.(*audit.MemorySecurityEventWriter)
	if len(writer.Events) != 0 {
		t.Fatalf("denial bypassed challenge store and wrote %d direct events", len(writer.Events))
	}
	if len(store.events) != 1 {
		t.Fatalf("denial events = %d, want 1", len(store.events))
	}
	if len(store.completions) != 1 {
		t.Fatalf("denial idempotency completions = %d, want 1", len(store.completions))
	}
	event := store.events[0]
	if event.EventName != string(EventAuthStepUpDenied) || event.Result != "denied" || event.ReasonCode != "capability_denied" {
		t.Fatalf("denial event = %#v", event)
	}
	if event.Payload["challenge_id"] != "unavailable" || event.Payload["nonce_hash_prefix"] != "unavailable" {
		t.Fatalf("denial payload should not invent challenge/nonce material: %#v", event.Payload)
	}

	auditDown, auditDownStore := newChallengeTestService(t)
	auditDown.Authenticator = fakeChallengeAuthenticator{result: challengeAuthResultWithCapabilities(nil)}
	auditDownStore.err = errors.New("audit down")
	_, err = auditDown.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err == nil {
		t.Fatalf("expected audit unavailable error")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != "auth.audit_unavailable" {
		t.Fatalf("problem code = %s, want auth.audit_unavailable", problem.Code)
	}
}

func TestStepUpChallengeCreateInProgressIdempotencyHasRetryAfter(t *testing.T) {
	service, _ := newChallengeTestService(t)
	request := baseChallengeRequest()
	authenticated := challengeAuthResultWithCapabilities([]string{defaultChallengeAction().Capability})
	body := requestBodyOrMarshal(request.Body, request)
	begin, err := service.beginIdempotency(context.Background(), request, authenticated.Context, authenticated.Evidence, body)
	if err != nil {
		t.Fatalf("beginIdempotency: %v", err)
	}
	if begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("begin outcome = %s, want started", begin.Outcome)
	}

	_, err = service.CreateStepUpChallenge(context.Background(), request)
	if err == nil {
		t.Fatalf("expected in-progress idempotency error")
	}
	problem := StepUpChallengeProblemFromError(err)
	if problem.Code != "idempotency.in_progress" || problem.RetryAfterSeconds != 1 {
		t.Fatalf("problem = %#v, want idempotency.in_progress with RetryAfterSeconds=1", problem)
	}
}

func TestStepUpChallengeFailureIdempotencyPersistsRetryAfterMeta(t *testing.T) {
	service, _ := newChallengeTestService(t)
	service.RateLimiter = fakeChallengeRateLimiter{
		decision: StepUpChallengeRateLimitDecision{Allowed: false, Code: "auth.rate_limited", RetryAfterSeconds: 120},
	}
	request := baseChallengeRequest()

	_, err := service.CreateStepUpChallenge(context.Background(), request)
	if err == nil {
		t.Fatalf("expected rate-limit error")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != "auth.rate_limited" || problem.RetryAfterSeconds != 120 {
		t.Fatalf("first problem = %#v, want rate-limited retry after", problem)
	}
	_, replayErr := service.CreateStepUpChallenge(context.Background(), request)
	if replayErr == nil {
		t.Fatalf("expected replayed rate-limit error")
	}
	status, body, ok := stepUpChallengeProblemReplayBody(replayErr)
	if !ok || status != http.StatusTooManyRequests {
		t.Fatalf("replay status/body ok = %d/%t, want stored 429 body", status, ok)
	}
	var problem struct {
		Code string         `json:"code"`
		Meta map[string]any `json:"meta"`
	}
	if err := json.Unmarshal(body, &problem); err != nil {
		t.Fatalf("decode replay body: %v", err)
	}
	if problem.Code != "auth.rate_limited" || problem.Meta["retry_after_seconds"] != float64(120) {
		t.Fatalf("replay problem = %#v, want retry_after_seconds meta", problem)
	}
	replayedProblem := StepUpChallengeProblemFromError(replayErr)
	if replayedProblem.RetryAfterSeconds != 120 {
		t.Fatalf("replayed retry after = %d, want 120", replayedProblem.RetryAfterSeconds)
	}
}

func TestStepUpChallengeCreateRecordsLatencyUnder300ms(t *testing.T) {
	service, _ := newChallengeTestService(t)
	metrics := &challengeLatencyMetrics{}
	service.Metrics = metrics
	service.NonceReader = bytes.NewReader(bytes.Repeat([]byte{0x42}, StepUpNonceBytes*110))
	for i := 0; i < 100; i++ {
		request := baseChallengeRequest()
		request.IdempotencyKey = "idem-latency-" + fixedWidthNumber(i)
		_, err := service.CreateStepUpChallenge(context.Background(), request)
		if err != nil {
			t.Fatalf("CreateStepUpChallenge %d: %v", i, err)
		}
	}
	if got := metrics.p95(); got > 300*time.Millisecond {
		t.Fatalf("p95 latency = %s, want <= 300ms", got)
	}
}

func TestCommercialConfigurationChallengeBindsAuthoritativeExpectedVersion(t *testing.T) {
	zero := uint64(0)
	current := uint64(7)
	stale := uint64(6)

	for _, test := range []struct {
		name          string
		authoritative *uint64
		expected      *uint64
		wantCode      string
	}{
		{name: "zero version", authoritative: &zero, expected: &zero},
		{name: "current version", authoritative: &current, expected: &current},
		{name: "stale version", authoritative: &current, expected: &stale, wantCode: CodeStepUpTargetMismatch},
		{name: "missing authoritative version", expected: &current, wantCode: CodeStepUpUnavailable},
		{name: "missing caller version", authoritative: &current, wantCode: CodeStepUpProofInvalid},
	} {
		t.Run(test.name, func(t *testing.T) {
			service, store, request := commercialConfigurationChallengeTestService(t, test.authoritative)
			request.ExpectedVersion = cloneExpectedVersion(test.expected)

			response, err := service.CreateStepUpChallenge(context.Background(), request)
			if test.wantCode != "" {
				if err == nil {
					t.Fatalf("CreateStepUpChallenge unexpectedly succeeded: %#v", response)
				}
				if problem := StepUpChallengeProblemFromError(err); problem.Code != test.wantCode {
					t.Fatalf("problem code = %q, want %q (err=%v)", problem.Code, test.wantCode, err)
				}
				if len(store.records) != 0 {
					t.Fatalf("denied challenge persisted %d records", len(store.records))
				}
				return
			}
			if err != nil {
				t.Fatalf("CreateStepUpChallenge returned error: %v", err)
			}
			if len(store.records) != 1 || response.TargetHash == "" {
				t.Fatalf("records/response = %d/%#v, want one version-bound challenge", len(store.records), response)
			}
			wantTarget := Target{
				ActionKey:            StepUpActionCommercialConfigurationActivate,
				ActorID:              challengeTestActorID,
				Binding:              TargetBindingResource,
				TargetType:           CommercialConfigurationTargetType,
				TargetID:             request.TargetID,
				TenantID:             commercialTestTenantID,
				ExpectedVersion:      cloneExpectedVersion(test.expected),
				resourceScope:        validCommercialConfigurationTargetFacts(0).Scope,
				authoritativeVersion: cloneExpectedVersion(test.authoritative),
			}
			wantHash, err := ComputeTargetHash(context.Background(), service.PepperProvider, wantTarget)
			if err != nil {
				t.Fatal(err)
			}
			if response.TargetHash != wantHash.Value || store.records[0].TargetHash != wantHash.Value {
				t.Fatalf("target hash = %q/%q, want %q", response.TargetHash, store.records[0].TargetHash, wantHash.Value)
			}
		})
	}
}

func commercialConfigurationChallengeTestService(
	t *testing.T,
	authoritativeVersion *uint64,
) (*StepUpChallengeService, *fakeChallengeStore, StepUpChallengeRequest) {
	t.Helper()
	service, store := newChallengeTestService(t)
	action := commercialConfigurationTestAction()
	service.Registry = fakeChallengeRegistry{
		action:   action,
		decision: allowAuthorization(AuditEventProtectedActionAllowed, nil),
	}
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	service.TargetLoader = ptrTargetLoader(NewTargetLoader(TargetSources{
		Resources: fakeResourceTargetSource{resource: ResourceTarget{
			TargetType:           CommercialConfigurationTargetType,
			TargetID:             targetID,
			TenantID:             commercialTestTenantID,
			Scope:                validCommercialConfigurationTargetFacts(0).Scope,
			AuthoritativeVersion: cloneExpectedVersion(authoritativeVersion),
			Exists:               true,
		}},
		Capabilities: fakeTargetCapabilitySource{capabilities: []string{action.Capability}},
	}))
	authenticated := challengeAuthResultWithCapabilities([]string{action.Capability})
	authenticated.Context.ActorType = ActorTypeTenantMember
	authenticated.Context.TenantID = commercialTestTenantID
	authenticated.Context.Capabilities.ActorType = ActorTypeTenantMember
	authenticated.Context.Capabilities.TenantID = commercialTestTenantID
	service.Authenticator = fakeChallengeAuthenticator{result: authenticated}

	request := baseChallengeRequest()
	request.ActionKey = action.ActionKey
	request.TargetType = CommercialConfigurationTargetType
	request.TargetID = targetID
	request.IdempotencyKey = "idem-commercial-configuration-step-up"
	return service, store, request
}

func commercialConfigurationTestAction() StepUpAction {
	return StepUpAction{
		ActionKey:         StepUpActionCommercialConfigurationActivate,
		OwnerSpecID:       "V2-039",
		Capability:        "commercial.configuration.activate",
		AllowedActorTypes: []ActorType{ActorTypeTenantMember},
		ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"POST /v1/operator/commercial-configuration/activations"},
		AuditEvent:        string(EventAuthStepUpChallengeCreated),
		Enabled:           true,
		EnforcementMode:   EnforcementModeEnforce,
		RegistryVersion:   7,
	}
}

func setChallengeTestResourceTenant(service *StepUpChallengeService, tenantID string) {
	action := defaultChallengeAction()
	service.TargetLoader = ptrTargetLoader(NewTargetLoader(TargetSources{
		Resources: fakeResourceTargetSource{resource: ResourceTarget{
			TargetType:   "payment_method",
			TargetID:     challengeTestPMID,
			TenantID:     tenantID,
			OwnerActorID: challengeTestActorID,
			Exists:       true,
		}},
		Capabilities: fakeTargetCapabilitySource{capabilities: []string{action.Capability}},
	}))
}

func newChallengeTestService(t *testing.T) (*StepUpChallengeService, *fakeChallengeStore) {
	t.Helper()
	idempotencyStore := idempotency.NewMemoryStore()
	store := &fakeChallengeStore{
		idempotency:           idempotencyStore,
		tokenStagingAuthority: tokenTestStagingAuthority,
	}
	service := &StepUpChallengeService{
		IdempotencyStore: idempotencyStore,
		Registry:         fakeChallengeRegistry{action: defaultChallengeAction(), decision: allowAuthorization(AuditEventProtectedActionAllowed, nil)},
		TargetLoader: ptrTargetLoader(NewTargetLoader(TargetSources{
			Resources:    fakeResourceTargetSource{resource: ResourceTarget{TargetType: "payment_method", TargetID: challengeTestPMID, OwnerActorID: challengeTestActorID, Exists: true}},
			Capabilities: fakeTargetCapabilitySource{capabilities: []string{defaultChallengeAction().Capability}},
		})),
		PepperProvider: multiPurposePepperProvider{
			TargetHashPepperPurpose: Pepper{ID: "target", Secret: []byte("target-hash-pepper-for-challenge-tests-32")},
			NoncePepperPurpose:      Pepper{ID: "nonce", Secret: []byte("nonce-hash-pepper-for-challenge-tests-32")},
		},
		RateLimiter:         fakeChallengeRateLimiter{decision: StepUpChallengeRateLimitDecision{Allowed: true}},
		RiskChecker:         fakeChallengeRiskChecker{decision: StepUpChallengeRiskDecision{Allowed: true, RiskDecisionID: challengeTestRiskID, RiskLevel: "low"}},
		ProofGate:           fakeChallengeProofGate{decision: StepUpChallengeProofDecision{Available: true}},
		Store:               store,
		Authenticator:       fakeChallengeAuthenticator{result: challengeAuthResultWithCapabilities([]string{defaultChallengeAction().Capability})},
		SecurityEventWriter: &audit.MemorySecurityEventWriter{},
		Now:                 func() time.Time { return time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC) },
		NewChallengeID:      incrementingUUID("aaaaaaaa-aaaa-4aaa-8aaa-"),
		NewEventID:          incrementingUUID("bbbbbbbb-bbbb-4bbb-8bbb-"),
		NonceReader:         bytes.NewReader(bytes.Repeat([]byte{0x01}, StepUpNonceBytes*4)),
	}
	return service, store
}

func baseChallengeRequest() StepUpChallengeRequest {
	return StepUpChallengeRequest{
		ActionKey:          StepUpActionPaymentMethodRemove,
		TargetType:         "payment_method",
		TargetID:           challengeTestPMID,
		Method:             "POST",
		Path:               DefaultStepUpChallengePath,
		DeviceBindingProof: testDeviceBindingProofValue(testSessionDeviceID),
		Body:               []byte(`{"action_key":"payment_method_remove","target_type":"payment_method","target_id":"55555555-5555-4555-8555-555555555555","case_id":null,"device_binding_proof":"v1:33333333-3333-4333-8333-333333333333:test-device-secret-026"}`),
		RequestID:          challengeTestRequest,
		CorrelationID:      "corr-step-up",
		ClientOperationID:  "op-step-up",
		IdempotencyKey:     "idem-step-up-001",
		RawSessionEvidence: "Bearer kratos-session",
	}
}

func defaultChallengeAction() StepUpAction {
	return StepUpAction{
		ActionKey:         StepUpActionPaymentMethodRemove,
		OwnerSpecID:       "V2-026",
		Capability:        "customer.payment_method.delete",
		AllowedActorTypes: []ActorType{ActorTypeCustomer},
		ProofPolicy:       ProofPolicyCustomerOTPDevice,
		TTLSeconds:        180,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"DELETE /v1/users/me/payment-methods/{token_id}"},
		AuditEvent:        string(EventAuthStepUpChallengeCreated),
		Enabled:           true,
		EnforcementMode:   EnforcementModeEnforce,
		RegistryVersion:   7,
	}
}

func challengeAuthResultWithCapabilities(capabilities []string) StepUpChallengeAuthResult {
	return StepUpChallengeAuthResult{
		Context: AuthContext{
			ActorID:         challengeTestActorID,
			ActorType:       ActorTypeCustomer,
			SessionID:       challengeTestSession,
			DeviceBindingID: challengeTestDeviceID,
			AssuranceLevel:  AssuranceLevel1,
			Capabilities: CapabilitySnapshot{
				ActorID:      challengeTestActorID,
				ActorType:    ActorTypeCustomer,
				Capabilities: append([]string(nil), capabilities...),
				Version:      "test",
			},
		},
		Evidence: KratosEvidence{
			KratosIdentityID:   "kratos-user-1",
			RawKratosSessionID: "kratos-session-1",
			AssuranceLevel:     AssuranceLevel1,
			AuthenticatedAt:    time.Date(2026, 6, 30, 9, 0, 0, 0, time.UTC),
			ExpiresAt:          time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC),
			ActiveMethods:      []ProofMethod{ProofMethodPassword},
			IdentityState:      IdentityStateActive,
			SessionState:       SessionStateActive,
		},
		Decision: allowAuthorization(AuditEventIdentityAdapterValidated, nil),
	}
}

type fakeChallengeAuthenticator struct {
	result StepUpChallengeAuthResult
	err    error
}

func (f fakeChallengeAuthenticator) AuthenticateStepUpChallenge(context.Context, StepUpChallengeAuthRequest) (StepUpChallengeAuthResult, error) {
	if f.err != nil {
		return StepUpChallengeAuthResult{}, f.err
	}
	return f.result, nil
}

type fakeChallengeRegistry struct {
	action   StepUpAction
	decision AuthorizationDecision
	err      error
}

func (f fakeChallengeRegistry) LookupStepUpAction(context.Context, string) (StepUpAction, AuthorizationDecision, error) {
	return f.action, f.decision, f.err
}

type fakeResourceTargetSource struct {
	resource ResourceTarget
	err      error
}

func (f fakeResourceTargetSource) LoadStepUpResourceTarget(context.Context, string, string) (ResourceTarget, error) {
	return f.resource, f.err
}

type fakeTargetCapabilitySource struct {
	capabilities []string
	err          error
}

func (f fakeTargetCapabilitySource) CurrentCapabilitySnapshot(_ context.Context, actor ActorBinding, tenantID string) (CapabilitySnapshot, error) {
	return CapabilitySnapshot{ActorID: actor.ActorID, ActorType: actor.ActorType, TenantID: tenantID, Capabilities: append([]string(nil), f.capabilities...), Version: "test"}, f.err
}

func (f fakeTargetCapabilitySource) LookupTenantCapability(context.Context, ActorBinding, string, string) (AuthorizationDecision, error) {
	return allowAuthorization(AuditEventCapabilityAllowed, nil), f.err
}

func (f fakeTargetCapabilitySource) LookupCaseCapability(context.Context, ActorBinding, string, string) (AuthorizationDecision, error) {
	return allowAuthorization(AuditEventCapabilityAllowed, nil), f.err
}

type fakeChallengeRateLimiter struct {
	decision StepUpChallengeRateLimitDecision
	err      error
}

func (f fakeChallengeRateLimiter) EvaluateStepUpChallenge(context.Context, StepUpChallengeRateLimitInput) (StepUpChallengeRateLimitDecision, error) {
	return f.decision, f.err
}

type fakeChallengeRiskChecker struct {
	decision StepUpChallengeRiskDecision
	err      error
}

func (f fakeChallengeRiskChecker) EvaluateStepUpChallengeRisk(context.Context, StepUpChallengeRiskInput) (StepUpChallengeRiskDecision, error) {
	return f.decision, f.err
}

type fakeChallengeProofGate struct {
	decision StepUpChallengeProofDecision
	err      error
}

func (f fakeChallengeProofGate) EvaluateStepUpChallengeProof(context.Context, StepUpChallengeProofInput) (StepUpChallengeProofDecision, error) {
	return f.decision, f.err
}

type fakeChallengeStore struct {
	idempotency           idempotency.Store
	tokenStagingAuthority *stagingproof.Authority
	records               []StepUpChallengeRecord
	tokenIssues           []StepUpTokenIssueRecord
	events                []audit.SecurityEvent
	completions           []StepUpChallengeIdempotencyCompletion
	err                   error
	errAfterFinalizer     error
	errAfterCommit        error
}

func (f *fakeChallengeStore) RecordStepUpChallengeCreation(ctx context.Context, record StepUpChallengeRecord, event audit.SecurityEvent, completion StepUpChallengeIdempotencyCompletion) error {
	if f.err != nil {
		return f.err
	}
	f.records = append(f.records, record)
	f.events = append(f.events, event)
	f.completions = append(f.completions, completion)
	if f.idempotency != nil {
		if err := f.idempotency.Complete(ctx, completion.TenantID, completion.Scope, completion.Key, completion.Status, completion.Body); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeChallengeStore) RecordStepUpChallengeDenial(ctx context.Context, event audit.SecurityEvent, completion StepUpChallengeIdempotencyCompletion) error {
	if f.err != nil {
		return f.err
	}
	f.events = append(f.events, event)
	f.completions = append(f.completions, completion)
	if f.idempotency != nil {
		if err := f.idempotency.Complete(ctx, completion.TenantID, completion.Scope, completion.Key, completion.Status, completion.Body); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeChallengeStore) LoadStepUpChallengeForVerify(_ context.Context, lookup StepUpChallengeVerifyLookup) (StepUpChallengeRecord, error) {
	for _, record := range f.records {
		if record.ID == lookup.ChallengeID {
			return record, nil
		}
	}
	return StepUpChallengeRecord{}, ErrStepUpChallengeNotFound
}

func (f *fakeChallengeStore) RecordStepUpTokenIssue(ctx context.Context, issue StepUpTokenIssueRecord, event audit.SecurityEvent, finalizer StepUpTokenIssueFinalizer) (SignedStepUpToken, error) {
	if f.err != nil {
		return SignedStepUpToken{}, f.err
	}
	recordIndex := -1
	for index := range f.records {
		if f.records[index].ID == issue.ChallengeID {
			recordIndex = index
			break
		}
	}
	if recordIndex < 0 {
		return SignedStepUpToken{}, ErrStepUpChallengeNotFound
	}
	sealed, err := f.tokenStagingAuthority.Issue(stepUpTokenStagingPayload(issue))
	if err != nil {
		return SignedStepUpToken{}, err
	}
	signed, completion, err := finalizer(ctx, stepUpTokenRowStagingProof{sealed: sealed})
	if err != nil {
		return SignedStepUpToken{}, err
	}
	if f.errAfterFinalizer != nil {
		return SignedStepUpToken{}, f.errAfterFinalizer
	}
	if f.idempotency != nil {
		if err := f.idempotency.Complete(ctx, completion.TenantID, completion.Scope, completion.Key, completion.Status, completion.Body); err != nil {
			return SignedStepUpToken{}, err
		}
	}
	f.records[recordIndex].Status = ChallengeStatusTokenIssued
	f.records[recordIndex].ProofVerifiedAt = issue.ProofVerifiedAt
	f.records[recordIndex].ProofAttemptCount++
	f.tokenIssues = append(f.tokenIssues, issue)
	f.events = append(f.events, event)
	f.completions = append(f.completions, completion)
	if f.errAfterCommit != nil {
		return SignedStepUpToken{}, f.errAfterCommit
	}
	return signed, nil
}

func (f *fakeChallengeStore) RecordStepUpProofVerifyDenial(ctx context.Context, _ string, challengeID string, event audit.SecurityEvent, completion StepUpChallengeIdempotencyCompletion) error {
	if f.err != nil {
		return f.err
	}
	for index := range f.records {
		if f.records[index].ID == challengeID && f.records[index].Status == ChallengeStatusProofPending && f.records[index].ProofAttemptCount < 5 {
			f.records[index].ProofAttemptCount++
			if f.records[index].ProofAttemptCount >= 5 {
				f.records[index].Status = ChallengeStatusDenied
			}
			break
		}
	}
	f.events = append(f.events, event)
	f.completions = append(f.completions, completion)
	if f.idempotency != nil {
		if err := f.idempotency.Complete(ctx, completion.TenantID, completion.Scope, completion.Key, completion.Status, completion.Body); err != nil {
			return err
		}
	}
	return nil
}

type multiPurposePepperProvider map[string]Pepper

func (p multiPurposePepperProvider) ActivePepper(_ context.Context, purpose string) (Pepper, error) {
	pepper, ok := p[purpose]
	if !ok {
		return Pepper{}, ErrPepperUnavailable
	}
	return validatePepperForWrite(pepper, time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC))
}

func (p multiPurposePepperProvider) PepperByID(_ context.Context, purpose string, pepperID string) (Pepper, error) {
	pepper, ok := p[purpose]
	if !ok || pepper.ID != pepperID {
		return Pepper{}, ErrPepperUnavailable
	}
	return validatePepperForRead(pepper, time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC))
}

type challengeLatencyMetrics struct {
	mu        sync.Mutex
	durations []time.Duration
}

func (m *challengeLatencyMetrics) ObserveStepUpChallengeCreate(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.durations = append(m.durations, duration)
}

func (m *challengeLatencyMetrics) p95() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.durations) == 0 {
		return 0
	}
	values := append([]time.Duration(nil), m.durations...)
	sortDurations(values)
	index := int(float64(len(values))*0.95) - 1
	if index < 0 {
		index = 0
	}
	return values[index]
}

func sortDurations(values []time.Duration) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func ptrTargetLoader(loader TargetLoader) *TargetLoader {
	return &loader
}

func incrementingUUID(prefix string) func() string {
	var mu sync.Mutex
	counter := 0
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		counter++
		return prefix + fixedWidthNumber(counter)
	}
}

func fixedWidthNumber(value int) string {
	digits := "000000000000" + strconv.Itoa(value)
	return digits[len(digits)-12:]
}
