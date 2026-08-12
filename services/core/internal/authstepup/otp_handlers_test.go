package authstepup

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/observability"
)

func TestOTPSendChecksRateLimitAndRiskBeforeAccountLookup(t *testing.T) {
	now := otpTestNow()
	tracker := &otpOrderTracker{}
	service := testOTPService(t, now, tracker)

	result, err := service.SendOTP(context.Background(), validOTPSendRequest())
	if err != nil {
		t.Fatalf("SendOTP error = %v", err)
	}
	if result.ProofFlowRef == "" || result.DeliveryHint != "if_allowed" || result.ExpiresInSeconds != 300 {
		t.Fatalf("SendOTP result = %#v", result)
	}

	tracker.assertPrefix(t, "rate_limit_send", "phone_risk", "account_lookup")
	if tracker.index("account_lookup") < tracker.index("phone_risk") {
		t.Fatalf("account lookup happened before phone-risk gate: %v", tracker.snapshot())
	}
	if service.ProofProvider.(*fakeOTPProofProvider).sendCalls != 1 {
		t.Fatalf("provider send calls = %d, want 1", service.ProofProvider.(*fakeOTPProofProvider).sendCalls)
	}
	if service.ProofProvider.(*fakeOTPProofProvider).lastSend.ProofFlowRef != result.ProofFlowRef ||
		len(service.ProofProvider.(*fakeOTPProofProvider).lastSend.ProofFlowRefHash) != sha256.Size {
		t.Fatalf("provider send proof flow ref/hash = %#v, result=%#v", service.ProofProvider.(*fakeOTPProofProvider).lastSend, result)
	}
}

func TestOTPSendPersistsKnownTenantInDecisionAndAudit(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	tenantID := "22222222-2222-4222-8222-222222222222"
	service.AccountResolver.(*fakeOTPAccountResolver).result.TenantID = tenantID

	ctx := observability.ContextWithTraceparent(context.Background(), "00-11111111111111111111111111111111-1111111111111111-01")
	if _, err := service.SendOTP(ctx, validOTPSendRequest()); err != nil {
		t.Fatalf("SendOTP error = %v", err)
	}

	store := service.DecisionStore.(*fakeOTPDecisionStore)
	if store.lastSend.TenantID != tenantID {
		t.Fatalf("send decision tenant = %q, want %q", store.lastSend.TenantID, tenantID)
	}
	events := service.SecurityEventWriter.(*audit.MemorySecurityEventWriter).Events
	if len(events) == 0 {
		t.Fatalf("expected OTP send audit event")
	}
	if events[0].TenantID != tenantID || events[0].Payload["tenant_id"] != tenantID {
		t.Fatalf("send audit tenant event=%q payload=%#v, want %q", events[0].TenantID, events[0].Payload, tenantID)
	}
}

func TestOTPSendOperationalLogIncludesSafeKnownContext(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	tenantID := "22222222-2222-4222-8222-222222222222"
	service.AccountResolver.(*fakeOTPAccountResolver).result.TenantID = tenantID

	ctx := observability.ContextWithTraceparent(context.Background(), "00-11111111111111111111111111111111-1111111111111111-01")
	if _, err := service.SendOTP(ctx, validOTPSendRequest()); err != nil {
		t.Fatalf("SendOTP error = %v", err)
	}

	logs := observability.RuntimeAuthLogFields()
	if len(logs) == 0 {
		t.Fatalf("expected OTP operational log")
	}
	log := logs[len(logs)-1]
	for field, prefix := range map[string]string{
		"tenant_id":         "tenant:sha256:",
		"actor_id":          "actor:sha256:",
		"phone_hmac_prefix": "hmac-sha256:",
		"ip_hash_prefix":    "hmac-sha256:",
	} {
		if !strings.HasPrefix(log[field], prefix) {
			t.Fatalf("log field %s = %q, want safe %s reference in %#v", field, log[field], prefix, log)
		}
	}
}

func TestOTPSendTelemetryCollapsesUnsafePurposeBeforeMetrics(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	request := validOTPSendRequest()
	request.Purpose = ProofPurpose("attacker@example.com")

	_, _ = service.SendOTP(context.Background(), request)

	for _, sample := range observability.AuthMetricSamples() {
		if sample.Labels["purpose"] == "attacker@example.com" {
			t.Fatalf("metric %s kept attacker-controlled purpose label: %#v", sample.Name, sample.Labels)
		}
	}
}

func TestOTPSendPersistsProviderAcceptedMetadata(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	providerRefHash := otpDigest("provider-message-ref")
	service.ProofProvider.(*fakeOTPProofProvider).sendResult = OTPProviderSendResult{
		ExpiresInSeconds:       180,
		RetryAfterSeconds:      45,
		ProviderMessageRefHash: providerRefHash,
	}

	result, err := service.SendOTP(context.Background(), validOTPSendRequest())
	if err != nil {
		t.Fatalf("SendOTP error = %v", err)
	}
	store := service.DecisionStore.(*fakeOTPDecisionStore)
	if store.providerAcceptedRecords != 1 {
		t.Fatalf("provider accepted updates = %d, want 1", store.providerAcceptedRecords)
	}
	if store.lastSend.Status != ProofSendStatusSent {
		t.Fatalf("send decision status = %q, want sent", store.lastSend.Status)
	}
	if !bytes.Equal(store.lastSend.ProviderMessageRefHash, providerRefHash) {
		t.Fatalf("provider ref hash = %x, want %x", store.lastSend.ProviderMessageRefHash, providerRefHash)
	}
	if !store.lastSend.ExpiresAt.Equal(now.Add(180 * time.Second)) {
		t.Fatalf("send decision expiry = %s, want %s", store.lastSend.ExpiresAt, now.Add(180*time.Second))
	}
	if result.ExpiresInSeconds != 180 || result.RetryAfterSeconds != 45 {
		t.Fatalf("response did not use provider TTL/retry metadata: %#v", result)
	}
}

func TestOTPSendUsesKeyedIPHashInAudit(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)

	if _, err := service.SendOTP(context.Background(), validOTPSendRequest()); err != nil {
		t.Fatalf("SendOTP error = %v", err)
	}

	events := service.SecurityEventWriter.(*audit.MemorySecurityEventWriter).Events
	if len(events) == 0 {
		t.Fatalf("expected OTP send audit event")
	}
	plainSHA := sha256.Sum256([]byte("otp-ip-network-v1\x00" + "203.0.113.42"))
	if bytes.Equal(events[0].IPHash, plainSHA[:]) {
		t.Fatalf("OTP send audit used unkeyed IP SHA digest")
	}
	if len(events[0].IPHash) != sha256.Size {
		t.Fatalf("OTP send IP hash length = %d, want %d", len(events[0].IPHash), sha256.Size)
	}
}

func TestOTPSendDoesNotDiscloseKnownUnknownOrBlocklistedPhones(t *testing.T) {
	now := otpTestNow()

	known := testOTPService(t, now, nil)
	knownResult, err := known.SendOTP(context.Background(), validOTPSendRequest())
	if err != nil {
		t.Fatalf("known SendOTP error = %v", err)
	}

	unknown := testOTPService(t, now, nil)
	unknown.AccountResolver.(*fakeOTPAccountResolver).result = OTPAccountLookupResult{Known: false}
	unknownResult, err := unknown.SendOTP(context.Background(), validOTPSendRequest())
	if err != nil {
		t.Fatalf("unknown SendOTP error = %v", err)
	}

	blocked := testOTPService(t, now, nil)
	blocked.RiskStore.(*fakeOTPRiskStore).risk = PhoneRisk{State: PhoneRiskStateBlocklisted, LastCheckedAt: now}
	blockedResult, err := blocked.SendOTP(context.Background(), validOTPSendRequest())
	if err != nil {
		t.Fatalf("blocklisted SendOTP error = %v", err)
	}

	for name, result := range map[string]OTPSendResponse{
		"known":       knownResult,
		"unknown":     unknownResult,
		"blocklisted": blockedResult,
	} {
		if result.DeliveryHint != knownResult.DeliveryHint ||
			result.ExpiresInSeconds != knownResult.ExpiresInSeconds ||
			result.RetryAfterSeconds != knownResult.RetryAfterSeconds {
			t.Fatalf("%s response shape differs: known=%#v got=%#v", name, knownResult, result)
		}
		body, err := json.Marshal(result)
		if err != nil {
			t.Fatalf("marshal %s response: %v", name, err)
		}
		for _, forbidden := range []string{"known", "account_exists", "blocklisted", "+919876543210"} {
			if strings.Contains(string(body), forbidden) {
				t.Fatalf("%s response leaked %q: %s", name, forbidden, body)
			}
		}
	}

	if calls := unknown.ProofProvider.(*fakeOTPProofProvider).sendCalls; calls != 0 {
		t.Fatalf("unknown account provider sends = %d, want suppressed no-dispatch", calls)
	}
	if calls := blocked.ProofProvider.(*fakeOTPProofProvider).sendCalls; calls != 0 {
		t.Fatalf("blocklisted provider sends = %d, want suppressed no-dispatch", calls)
	}
}

func TestOTPSendAllowsUnknownPhoneOnlyForExplicitRegistration(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	service.AccountResolver.(*fakeOTPAccountResolver).result = OTPAccountLookupResult{Known: false}
	request := validOTPSendRequest()
	request.Purpose = ProofPurposeInitialOwnerSignup
	request.RegisterIfMissing = true
	request.ClientSurface = "owner_portal"
	request.TenantHint = "10000000-0000-4000-8000-000000000011"

	result, err := service.SendOTP(context.Background(), request)
	if err != nil {
		t.Fatalf("registration SendOTP error = %v", err)
	}
	if calls := service.ProofProvider.(*fakeOTPProofProvider).sendCalls; calls != 1 {
		t.Fatalf("registration provider sends = %d, want 1", calls)
	}
	if result.ProofFlowRef == "" || result.DeliveryHint == "" {
		t.Fatalf("registration response omitted opaque challenge metadata: %#v", result)
	}
	store := service.DecisionStore.(*fakeOTPDecisionStore)
	if store.lastSend.Purpose != ProofPurposeInitialOwnerSignup ||
		store.lastSend.Status != ProofSendStatusSent {
		t.Fatalf("registration send decision = %#v", store.lastSend)
	}
}

func TestOTPSendAppliesTimingEnvelopeToPublicSuccessPaths(t *testing.T) {
	now := otpTestNow()
	for _, tc := range []struct {
		name  string
		setup func(*OTPService)
	}{
		{name: "known", setup: func(*OTPService) {}},
		{name: "unknown", setup: func(service *OTPService) {
			service.AccountResolver.(*fakeOTPAccountResolver).result = OTPAccountLookupResult{Known: false}
		}},
		{name: "blocklisted", setup: func(service *OTPService) {
			service.RiskStore.(*fakeOTPRiskStore).risk = PhoneRisk{State: PhoneRiskStateBlocklisted, LastCheckedAt: now}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service := testOTPService(t, now, nil)
			var slept []time.Duration
			service.Sleep = func(_ context.Context, delay time.Duration) error {
				slept = append(slept, delay)
				return nil
			}
			service.SendTimingFloor = time.Millisecond
			service.SendTimingJitter = time.Nanosecond
			tc.setup(service)

			if _, err := service.SendOTP(context.Background(), validOTPSendRequest()); err != nil {
				t.Fatalf("SendOTP error = %v", err)
			}
			if len(slept) != 1 || slept[0] <= 0 || slept[0] > 2*time.Millisecond {
				t.Fatalf("%s timing envelope sleeps = %v, want one bounded delay", tc.name, slept)
			}
		})
	}
}

func TestOTPSendStableFailuresAndAuditFailClosed(t *testing.T) {
	now := otpTestNow()

	rateLimited := testOTPService(t, now, nil)
	rateLimited.RateLimiter.(*fakeOTPRateLimiter).sendDecision = ProofSendGateDecision{Allowed: false, ReasonCode: "rate_limit_phone", RetryAfterSeconds: 120}
	_, err := rateLimited.SendOTP(context.Background(), validOTPSendRequest())
	assertOTPProblem(t, err, "auth.rate_limited", 120)

	providerDown := testOTPService(t, now, nil)
	providerDown.ProofProvider.(*fakeOTPProofProvider).health = ProviderHealth{Available: false, ErrorClass: ProviderErrorTimeout}
	_, err = providerDown.SendOTP(context.Background(), validOTPSendRequest())
	assertOTPProblem(t, err, "auth.provider_unavailable_fail_closed", 0)
	if providerDown.DecisionStore.(*fakeOTPDecisionStore).sendRecords != 1 {
		t.Fatalf("provider-down send decisions = %d, want 1", providerDown.DecisionStore.(*fakeOTPDecisionStore).sendRecords)
	}
	if got := providerDown.DecisionStore.(*fakeOTPDecisionStore).lastSend; got.Status != ProofSendStatusProviderUnavailable || got.Channel != ProofChannelNoneDenied {
		t.Fatalf("provider-down decision = %#v, want provider_unavailable/none_denied", got)
	}

	riskDenied := testOTPService(t, now, nil)
	riskDenied.RiskStore.(*fakeOTPRiskStore).risk = PhoneRisk{State: PhoneRiskStateDenied, LastCheckedAt: now}
	_, err = riskDenied.SendOTP(context.Background(), validOTPSendRequest())
	assertOTPProblem(t, err, "auth.device_risk_locked", 0)
	if riskDenied.DecisionStore.(*fakeOTPDecisionStore).sendRecords != 1 {
		t.Fatalf("risk-denied send decisions = %d, want 1", riskDenied.DecisionStore.(*fakeOTPDecisionStore).sendRecords)
	}
	if got := riskDenied.DecisionStore.(*fakeOTPDecisionStore).lastSend; got.Status != ProofSendStatusRiskDenied || got.Channel != ProofChannelNoneDenied {
		t.Fatalf("risk-denied decision = %#v, want risk_denied/none_denied", got)
	}

	deviceLocked := testOTPService(t, now, nil)
	deviceLocked.DeviceRisk.(*fakeOTPDeviceRiskChecker).decision = OTPDeviceRiskDecision{Allowed: false, Code: "auth.device_risk_locked", ReasonCode: "device_binding_failed"}
	_, err = deviceLocked.SendOTP(context.Background(), validOTPSendRequest())
	assertOTPProblem(t, err, "auth.device_risk_locked", 0)

	invalidPhone := testOTPService(t, now, nil)
	_, err = invalidPhone.SendOTP(context.Background(), OTPSendRequest{
		PhoneE164:      "not-a-phone",
		Purpose:        ProofPurposeLogin,
		ClientSurface:  "customer_app",
		RequestID:      "33333333-3333-4333-8333-333333333333",
		RemoteAddr:     "203.0.113.42:443",
		UserAgent:      "ZapnaTest/1.0",
		IdempotencyKey: "otp-send-invalid-phone",
	})
	assertOTPProblem(t, err, "auth.invalid_phone_format", 0)

	unsupportedClient := testOTPService(t, now, nil)
	req := validOTPSendRequest()
	req.ClientSurface = "legacy_app"
	_, err = unsupportedClient.SendOTP(context.Background(), req)
	assertOTPProblem(t, err, "auth.unsupported_client_version", 0)

	auditDown := testOTPService(t, now, nil)
	auditDown.SecurityEventWriter.(*audit.MemorySecurityEventWriter).Err = errors.New("audit down")
	_, err = auditDown.SendOTP(context.Background(), validOTPSendRequest())
	assertOTPProblem(t, err, "auth.audit_unavailable", 0)
	if auditDown.DecisionStore.(*fakeOTPDecisionStore).sendRecords != 0 {
		t.Fatalf("send decision mutated despite audit failure")
	}
	if auditDown.ProofProvider.(*fakeOTPProofProvider).sendCalls != 0 {
		t.Fatalf("provider dispatch ran despite audit failure")
	}

	storeDown := testOTPService(t, now, nil)
	storeDown.DecisionStore.(*fakeOTPDecisionStore).err = errors.New("decision store down")
	_, err = storeDown.SendOTP(context.Background(), validOTPSendRequest())
	assertOTPProblem(t, err, "auth.provider_unavailable_fail_closed", 0)
	if storeDown.ProofProvider.(*fakeOTPProofProvider).sendCalls != 0 {
		t.Fatalf("provider dispatch ran despite decision-store failure")
	}

	providerErrorAfterDecision := testOTPService(t, now, nil)
	providerErrorAfterDecision.ProofProvider.(*fakeOTPProofProvider).err = errors.New("provider dispatch failed")
	_, err = providerErrorAfterDecision.SendOTP(context.Background(), validOTPSendRequest())
	assertOTPProblem(t, err, "auth.provider_unavailable_fail_closed", 0)
	providerErrorStore := providerErrorAfterDecision.DecisionStore.(*fakeOTPDecisionStore)
	if providerErrorStore.providerUnavailableRecords != 1 {
		t.Fatalf("provider unavailable status writes = %d, want 1", providerErrorStore.providerUnavailableRecords)
	}
	if providerErrorStore.lastSend.Status != ProofSendStatusProviderUnavailable || providerErrorStore.lastSend.Channel != ProofChannelNoneDenied {
		t.Fatalf("send decision after provider error = %#v, want provider_unavailable/none_denied", providerErrorStore.lastSend)
	}
}

func TestOTPSendRecordsNumberIntelligenceSpan(t *testing.T) {
	observability.ResetRuntimeTraceSpansForTest()
	now := otpTestNow()
	service := testOTPService(t, now, nil)

	ctx := observability.ContextWithTraceparent(context.Background(), "00-11111111111111111111111111111111-1111111111111111-01")
	if _, err := service.SendOTP(ctx, validOTPSendRequest()); err != nil {
		t.Fatalf("SendOTP error = %v", err)
	}

	span := findRuntimeTraceSpan("auth.number_intelligence.check")
	if span == nil {
		t.Fatalf("auth.number_intelligence.check span was not emitted: %#v", observability.RuntimeTraceSpans())
	}
	if span.Attributes["provider"] != "number_intelligence" ||
		span.Attributes["outcome"] != "accepted" ||
		span.Attributes["risk_state"] != "clear" ||
		span.Attributes["reason_code"] != "none" {
		t.Fatalf("number-intelligence span attributes = %#v", span.Attributes)
	}
}

func TestOTPRateLimitTelemetryUsesExactBucketIDs(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	now := otpTestNow()
	sendLimited := testOTPService(t, now, nil)
	sendLimited.RateLimiter.(*fakeOTPRateLimiter).sendDecision = ProofSendGateDecision{
		Allowed:           false,
		ReasonCode:        "rate_limit_phone",
		RetryAfterSeconds: 120,
		ExceededBuckets: []RateLimitBucketID{
			BucketOTPSendPhonePurpose10m,
			BucketOTPSendIPNetworkPurpose10m,
		},
	}

	_, err := sendLimited.SendOTP(context.Background(), validOTPSendRequest())
	assertOTPProblem(t, err, "auth.rate_limited", 120)

	assertAuthMetricCount(t, "auth_rate_limit_denied_total", map[string]string{
		"bucket":  string(BucketOTPSendPhonePurpose10m),
		"purpose": string(ProofPurposeLogin),
	}, 1)
	assertAuthMetricCount(t, "auth_rate_limit_denied_total", map[string]string{
		"bucket":  string(BucketOTPSendIPNetworkPurpose10m),
		"purpose": string(ProofPurposeLogin),
	}, 1)
	assertNoAuthMetricBucket(t, "auth_rate_limit_denied_total", "otp_send")

	observability.ResetAuthRuntimeTelemetryForTest()
	verifyLimited := testOTPService(t, now, nil)
	verifyLimited.RateLimiter.(*fakeOTPRateLimiter).verifyDecision = OTPVerifyRateLimitDecision{
		Allowed:           false,
		Code:              "auth.otp_max_attempts",
		ReasonCode:        "otp_max_attempts",
		RetryAfterSeconds: 60,
		ExceededBuckets:   []RateLimitBucketID{BucketProofVerifyHandoffFlowTTL},
	}

	_, err = verifyLimited.VerifyOTP(context.Background(), validOTPVerifyRequest())
	assertOTPProblem(t, err, "auth.otp_max_attempts", 60)
	assertAuthMetricCount(t, "auth_rate_limit_denied_total", map[string]string{
		"bucket":  string(BucketProofVerifyHandoffFlowTTL),
		"purpose": string(ProofPurposeLogin),
	}, 1)
	assertNoAuthMetricBucket(t, "auth_rate_limit_denied_total", "otp_verify")
}

func TestOTPVerifyUsesKratosProofHandoffWithoutLocalOTPAuthority(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	provider := service.ProofProvider.(*fakeOTPProofProvider)
	provider.verifyResult = verifiedOTPProviderResult(now)

	request := validOTPVerifyRequest()
	request.OTPCode = "000000"
	result, err := service.VerifyOTP(context.Background(), request)
	if err != nil {
		t.Fatalf("VerifyOTP error = %v", err)
	}
	if result.IdentityContext.ActorID != "11111111-1111-4111-8111-111111111111" ||
		result.IdentityContext.ActorType != ActorTypeCustomer ||
		result.IdentityContext.AssuranceLevel != AssuranceLevel1 ||
		result.IdentityContext.RiskLevel != "low" {
		t.Fatalf("VerifyOTP result = %#v", result)
	}
	if provider.lastVerify.OTPCode != "000000" {
		t.Fatalf("provider did not receive submitted proof code")
	}
	if service.DecisionStore.(*fakeOTPDecisionStore).verifiedHandoffs != 1 {
		t.Fatalf("verified handoff mutations = %d, want 1", service.DecisionStore.(*fakeOTPDecisionStore).verifiedHandoffs)
	}

	events := service.SecurityEventWriter.(*audit.MemorySecurityEventWriter).Events
	body, err := json.Marshal(events)
	if err != nil {
		t.Fatalf("marshal security events: %v", err)
	}
	for _, forbidden := range []string{"000000", "opaque-client-device-proof", "kratos-flow-abc", "+919876543210"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("verify audit leaked %q: %s", forbidden, body)
		}
	}
}

func TestOTPVerifyRejectsNonVerifiableSendDecisionBeforeProvider(t *testing.T) {
	now := otpTestNow()
	for _, tc := range []struct {
		status ProofSendStatus
		code   string
	}{
		{ProofSendStatusSuppressed, "auth.otp_invalid"},
		{ProofSendStatusRiskDenied, "auth.otp_risk_denied"},
		{ProofSendStatusProviderUnavailable, "auth.identity_adapter_unavailable"},
		{ProofSendStatusExpired, "auth.otp_expired"},
		{ProofSendStatusQueued, "auth.identity_adapter_unavailable"},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			service := testOTPService(t, now, nil)
			store := service.DecisionStore.(*fakeOTPDecisionStore)
			store.lookupRecord.Status = tc.status
			service.ProofProvider.(*fakeOTPProofProvider).verifyResult = verifiedOTPProviderResult(now)

			_, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest())
			assertOTPProblem(t, err, tc.code, 0)
			if service.ProofProvider.(*fakeOTPProofProvider).verifyCalls != 0 {
				t.Fatalf("provider verification calls = %d, want 0", service.ProofProvider.(*fakeOTPProofProvider).verifyCalls)
			}
			if store.verifiedHandoffs != 0 {
				t.Fatalf("verified handoffs = %d, want 0", store.verifiedHandoffs)
			}
		})
	}
}

func TestOTPVerifyRefreshesCompletedFlowThroughProvider(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	store := service.DecisionStore.(*fakeOTPDecisionStore)
	store.lookupRecord.Status = ProofSendStatusFlowCompleted
	store.lookupRecord.ExpiresAt = now.Add(-time.Minute)
	service.ProofProvider.(*fakeOTPProofProvider).verifyResult = verifiedOTPProviderResult(now)

	if _, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest()); err != nil {
		t.Fatalf("VerifyOTP error = %v", err)
	}
	if service.ProofProvider.(*fakeOTPProofProvider).verifyCalls != 0 ||
		service.ProofProvider.(*fakeOTPProofProvider).refreshCalls != 1 {
		t.Fatalf(
			"provider verification/refresh calls = %d/%d, want 0/1",
			service.ProofProvider.(*fakeOTPProofProvider).verifyCalls,
			service.ProofProvider.(*fakeOTPProofProvider).refreshCalls,
		)
	}
	if store.verifiedHandoffs != 1 {
		t.Fatalf("verified handoffs = %d, want 1", store.verifiedHandoffs)
	}
	if service.RateLimiter.(*fakeOTPRateLimiter).tracker.index("rate_limit_verify") >= 0 {
		t.Fatal("committed refresh consumed another OTP verification attempt")
	}
}

func TestOTPVerifyBindsProviderActorToSendDecision(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	store := service.DecisionStore.(*fakeOTPDecisionStore)
	store.lookupRecord.Status = ProofSendStatusSent
	store.lookupRecord.ActorID = "99999999-9999-4999-8999-999999999999"
	service.ProofProvider.(*fakeOTPProofProvider).verifyResult = verifiedOTPProviderResult(now)

	_, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest())
	assertOTPProblem(t, err, "auth.identity_adapter_unavailable", 0)
	if store.verifiedHandoffs != 0 {
		t.Fatalf("verified handoffs = %d, want 0", store.verifiedHandoffs)
	}
}

func TestOTPVerifyRateLimitUsesSendDecisionPhoneAndPurpose(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	phoneHMAC := otpDigest("same-phone-across-flows")
	store := service.DecisionStore.(*fakeOTPDecisionStore)
	store.lookupRecord.Status = ProofSendStatusSent
	store.lookupRecord.PhoneHMAC = phoneHMAC
	store.lookupRecord.Purpose = ProofPurposeAccountRecovery
	result := verifiedOTPProviderResult(now)
	result.Purpose = ProofPurposeAccountRecovery
	service.ProofProvider.(*fakeOTPProofProvider).verifyResult = result

	if _, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest()); err != nil {
		t.Fatalf("VerifyOTP error = %v", err)
	}

	input := service.RateLimiter.(*fakeOTPRateLimiter).lastVerify
	if !bytes.Equal(input.PhoneHMAC, phoneHMAC) || input.Purpose != ProofPurposeAccountRecovery {
		t.Fatalf("verify rate-limit input = %#v, want send-decision phone/purpose", input)
	}
	if input.ProofFlowTTL <= 0 || input.ProofFlowTTL > 5*time.Minute {
		t.Fatalf("verify rate-limit TTL = %s, want remaining flow TTL", input.ProofFlowTTL)
	}
}

func TestOTPVerifyMapsStableProviderFailures(t *testing.T) {
	now := otpTestNow()
	for _, tc := range []struct {
		status OTPVerifyStatus
		code   string
	}{
		{OTPVerifyStatusInvalid, "auth.otp_invalid"},
		{OTPVerifyStatusExpired, "auth.otp_expired"},
		{OTPVerifyStatusMaxAttempts, "auth.otp_max_attempts"},
		{OTPVerifyStatusRiskDenied, "auth.otp_risk_denied"},
		{OTPVerifyStatusDeviceBindingFailed, "auth.device_binding_failed"},
		{OTPVerifyStatusAdapterUnavailable, "auth.identity_adapter_unavailable"},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			service := testOTPService(t, now, nil)
			service.ProofProvider.(*fakeOTPProofProvider).verifyResult = OTPProviderVerifyResult{
				Status:          tc.status,
				Purpose:         ProofPurposeLogin,
				ProofFlowTTL:    5 * time.Minute,
				SessionID:       "zs_11111111-22222222-33333333-44444444",
				DeviceBindingID: "22222222-2222-4222-8222-222222222222",
			}
			_, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest())
			assertOTPProblem(t, err, tc.code, 0)
		})
	}
}

func TestOTPVerifyAuditFailureAbortsHandoffMutation(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	service.SecurityEventWriter.(*audit.MemorySecurityEventWriter).Err = errors.New("audit down")
	service.ProofProvider.(*fakeOTPProofProvider).verifyResult = verifiedOTPProviderResult(now)

	_, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest())
	assertOTPProblem(t, err, "auth.audit_unavailable", 0)
	if service.DecisionStore.(*fakeOTPDecisionStore).verifiedHandoffs != 0 {
		t.Fatalf("verified handoff mutated despite audit failure")
	}
}

func TestOTPVerifyRequiresDurableHandoffStore(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	service.DecisionStore = nil
	service.ProofProvider.(*fakeOTPProofProvider).verifyResult = verifiedOTPProviderResult(now)

	_, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest())
	assertOTPProblem(t, err, "auth.identity_adapter_unavailable", 0)
	if len(service.SecurityEventWriter.(*audit.MemorySecurityEventWriter).Events) != 0 {
		t.Fatalf("success audit written without durable handoff store")
	}
}

func TestOTPVerifyRequiresCurrentSessionEvidenceForStepUpAndPhoneChange(t *testing.T) {
	now := otpTestNow()
	for _, purpose := range []ProofPurpose{ProofPurposeStepUp, ProofPurposePhoneChange} {
		t.Run(string(purpose), func(t *testing.T) {
			service := testOTPService(t, now, nil)
			store := service.DecisionStore.(*fakeOTPDecisionStore)
			store.lookupRecord.Purpose = purpose
			result := verifiedOTPProviderResult(now)
			result.Purpose = purpose
			service.ProofProvider.(*fakeOTPProofProvider).verifyResult = result

			_, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest())
			assertOTPProblem(t, err, "auth.identity_session_invalid", 0)
			if service.DecisionStore.(*fakeOTPDecisionStore).verifiedHandoffs != 0 {
				t.Fatalf("verified handoff mutated without current session evidence")
			}
			if service.ProofProvider.(*fakeOTPProofProvider).verifyCalls != 0 {
				t.Fatalf("provider verification consumed proof before current session evidence gate")
			}

			request := validOTPVerifyRequest()
			request.CurrentSessionEvidence = "Bearer current-session-proof"
			if _, err := service.VerifyOTP(context.Background(), request); err != nil {
				t.Fatalf("VerifyOTP with current session evidence error = %v", err)
			}
			if got := service.ProofProvider.(*fakeOTPProofProvider).lastVerify.CurrentSessionEvidence; got == "" {
				t.Fatalf("provider did not receive current session evidence")
			}
		})
	}
}

func TestOTPVerifyRejectsUnsafeProviderSessionReferenceBeforeAuditOrHandoff(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	result := verifiedOTPProviderResult(now)
	result.SessionID = "kratos-session-raw"
	service.ProofProvider.(*fakeOTPProofProvider).verifyResult = result

	_, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest())
	assertOTPProblem(t, err, "auth.identity_adapter_unavailable", 0)
	if service.DecisionStore.(*fakeOTPDecisionStore).verifiedHandoffs != 0 {
		t.Fatalf("verified handoff mutated with unsafe session reference")
	}
	body, marshalErr := json.Marshal(service.SecurityEventWriter.(*audit.MemorySecurityEventWriter).Events)
	if marshalErr != nil {
		t.Fatalf("marshal security events: %v", marshalErr)
	}
	if strings.Contains(string(body), "kratos-session-raw") {
		t.Fatalf("unsafe provider session reference leaked to audit: %s", body)
	}
}

func TestOTPVerifyFailedAuditScrubsUnsafeProviderSessionReference(t *testing.T) {
	now := otpTestNow()
	service := testOTPService(t, now, nil)
	service.ProofProvider.(*fakeOTPProofProvider).verifyResult = OTPProviderVerifyResult{
		Status:          OTPVerifyStatusInvalid,
		Purpose:         ProofPurposeLogin,
		ProofFlowTTL:    5 * time.Minute,
		SessionID:       "kratos-session-raw",
		DeviceBindingID: "22222222-2222-4222-8222-222222222222",
	}

	_, err := service.VerifyOTP(context.Background(), validOTPVerifyRequest())
	assertOTPProblem(t, err, "auth.otp_invalid", 0)
	body, marshalErr := json.Marshal(service.SecurityEventWriter.(*audit.MemorySecurityEventWriter).Events)
	if marshalErr != nil {
		t.Fatalf("marshal security events: %v", marshalErr)
	}
	if strings.Contains(string(body), "kratos-session-raw") {
		t.Fatalf("unsafe provider session reference leaked to failure audit: %s", body)
	}
	if !strings.Contains(string(body), `"session_id":"unavailable"`) {
		t.Fatalf("failure audit did not use unavailable safe session marker: %s", body)
	}
}

func TestOTPProblemIncludesRetryAfterSecondsInBodyMeta(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/v1/auth/otp/send", nil)
	request.Header.Set(api.RequestIDHeader, "11111111-1111-4111-8111-111111111111")
	response := httptest.NewRecorder()

	writeOTPProblem(response, request, otpProblem("auth.rate_limited", 120, errors.New("limited")))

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

func TestOTPLatencyRecordersCollectP95Evidence(t *testing.T) {
	now := otpTestNow()
	metrics := &OTPLatencyRecorder{}
	service := testOTPService(t, now, nil)
	service.Metrics = metrics
	service.ProofProvider.(*fakeOTPProofProvider).verifyResult = verifiedOTPProviderResult(now)

	for i := 0; i < 100; i++ {
		sendReq := validOTPSendRequest()
		sendReq.IdempotencyKey = "otp-send-latency-" + string(rune('A'+i%26)) + strings.Repeat("x", i%7)
		if _, err := service.SendOTP(context.Background(), sendReq); err != nil {
			t.Fatalf("SendOTP latency run %d: %v", i, err)
		}
		verifyReq := validOTPVerifyRequest()
		verifyReq.IdempotencyKey = "otp-verify-latency-" + string(rune('A'+i%26)) + strings.Repeat("y", i%7)
		if _, err := service.VerifyOTP(context.Background(), verifyReq); err != nil {
			t.Fatalf("VerifyOTP latency run %d: %v", i, err)
		}
	}

	if metrics.SendCount() != 100 || metrics.VerifyCount() != 100 {
		t.Fatalf("latency counts send=%d verify=%d", metrics.SendCount(), metrics.VerifyCount())
	}
	if p95 := metrics.SendP95(); p95 <= 0 || p95 > 250*time.Millisecond {
		t.Fatalf("OTP send p95 = %s, want <= 250ms", p95)
	}
	if p95 := metrics.VerifyP95(); p95 <= 0 || p95 > 200*time.Millisecond {
		t.Fatalf("OTP verify p95 = %s, want <= 200ms", p95)
	}
}

func TestOTPLatencyRecorderClampsZeroDurationObservations(t *testing.T) {
	metrics := &OTPLatencyRecorder{}

	metrics.ObserveOTPSend(0)
	metrics.ObserveOTPVerify(0)

	if p95 := metrics.SendP95(); p95 <= 0 {
		t.Fatalf("OTP send p95 = %s, want positive latency evidence", p95)
	}
	if p95 := metrics.VerifyP95(); p95 <= 0 {
		t.Fatalf("OTP verify p95 = %s, want positive latency evidence", p95)
	}
}

func TestOTPPersistentRecordsDoNotExposeRawProofFields(t *testing.T) {
	for _, typ := range []reflect.Type{
		reflect.TypeOf(OTPVerifiedHandoff{}),
		reflect.TypeOf(ProofSendDecisionRecord{}),
	} {
		for _, forbidden := range []string{"RawOTP", "OTPCode", "DeviceBindingProof", "RawProof", "RawPhone", "ProviderPayload"} {
			if _, ok := typ.FieldByName(forbidden); ok {
				t.Fatalf("%s exposes forbidden field %s", typ.Name(), forbidden)
			}
		}
	}
}

func testOTPService(t *testing.T, now time.Time, tracker *otpOrderTracker) *OTPService {
	t.Helper()
	phoneHasher := NewPhoneHasher([]byte("0123456789abcdef0123456789abcdef"))
	referenceHasher, err := NewReferenceHasher([]byte("abcdef0123456789abcdef0123456789"))
	if err != nil {
		t.Fatalf("NewReferenceHasher: %v", err)
	}
	writer := &audit.MemorySecurityEventWriter{}
	return &OTPService{
		PhoneNormalizer:     NewIndiaPhoneNormalizer(),
		PhoneHasher:         phoneHasher,
		ReferenceHasher:     referenceHasher,
		RateLimiter:         &fakeOTPRateLimiter{tracker: tracker, sendDecision: ProofSendGateDecision{Allowed: true}, verifyDecision: OTPVerifyRateLimitDecision{Allowed: true}},
		RiskStore:           &fakeOTPRiskStore{tracker: tracker, risk: PhoneRisk{State: PhoneRiskStateClear, LastCheckedAt: now}},
		AccountResolver:     &fakeOTPAccountResolver{tracker: tracker, result: OTPAccountLookupResult{Known: true, ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeCustomer}},
		DeviceRisk:          &fakeOTPDeviceRiskChecker{decision: OTPDeviceRiskDecision{Allowed: true, ReasonCode: "none"}},
		ProofProvider:       &fakeOTPProofProvider{tracker: tracker, health: ProviderHealth{Available: true}, sendResult: OTPProviderSendResult{ExpiresInSeconds: 300, RetryAfterSeconds: 30}},
		DecisionStore:       &fakeOTPDecisionStore{writer: writer},
		SecurityEventWriter: writer,
		SMSDispatchGate:     allowedIndiaSMSDispatchGate(),
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return "44444444-4444-4444-8444-444444444444" },
		NewDecisionID:       func() string { return "55555555-5555-4555-8555-555555555555" },
		NewProofFlowRef:     func() string { return "suppressed-flow-opaque" },
	}
}

func validOTPSendRequest() OTPSendRequest {
	return OTPSendRequest{
		PhoneE164:             "+919876543210",
		Purpose:               ProofPurposeLogin,
		TenantHint:            "tenant-public-hint",
		RegisterIfMissing:     false,
		ClientSurface:         "customer_app",
		RequestID:             "33333333-3333-4333-8333-333333333333",
		RemoteAddr:            "203.0.113.42:443",
		UserAgent:             "ZapnaTest/1.0",
		ClientFingerprintHash: otpHMACReference("client-fingerprint"),
		IdempotencyKey:        "otp-send-key-1",
	}
}

func validOTPVerifyRequest() OTPVerifyRequest {
	return OTPVerifyRequest{
		ProofFlowRef:       "kratos-flow-abc",
		PhoneE164:          "+919876543210",
		OTPCode:            "123456",
		DeviceBindingProof: "v1:22222222-2222-4222-8222-222222222222:abcdefghijklmnopqrstuvwxyzABCDEFGH",
		ClientSurface:      "customer_app",
		AppVersion:         "1.0.0",
		RuntimeVersion:     "1.0.0",
		RequestID:          "33333333-3333-4333-8333-333333333333",
		IdempotencyKey:     "otp-verify-key-1",
	}
}

func verifiedOTPProviderResult(now time.Time) OTPProviderVerifyResult {
	return OTPProviderVerifyResult{
		Status:          OTPVerifyStatusVerified,
		Purpose:         ProofPurposeLogin,
		ProofFlowTTL:    5 * time.Minute,
		SessionID:       "zs_11111111-22222222-33333333-44444444",
		DeviceBindingID: "22222222-2222-4222-8222-222222222222",
		SessionToken:    "ory_st_test_session_token_123456",
		IdentityContext: OTPIdentityContext{
			ActorID:        "11111111-1111-4111-8111-111111111111",
			ActorType:      ActorTypeCustomer,
			AssuranceLevel: AssuranceLevel1,
			RiskLevel:      "low",
			ExpiresAt:      now.Add(10 * time.Minute),
		},
	}
}

func assertOTPProblem(t *testing.T, err error, code string, retryAfter int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s error, got nil", code)
	}
	problem := OTPProblemFromError(err)
	if problem.Code != code {
		t.Fatalf("problem code = %q, want %q; err=%v", problem.Code, code, err)
	}
	if problem.RetryAfterSeconds != retryAfter {
		t.Fatalf("retry_after = %d, want %d", problem.RetryAfterSeconds, retryAfter)
	}
}

func findRuntimeTraceSpan(name string) *observability.RuntimeTraceSpan {
	for _, span := range observability.RuntimeTraceSpans() {
		if span.Name == name {
			copied := span
			return &copied
		}
	}
	return nil
}

func assertAuthMetricCount(t *testing.T, name string, labels map[string]string, count uint64) {
	t.Helper()
	for _, sample := range observability.AuthMetricSamples() {
		if sample.Name != name {
			continue
		}
		matches := true
		for key, value := range labels {
			if sample.Labels[key] != value {
				matches = false
				break
			}
		}
		if matches {
			if sample.Count != count {
				t.Fatalf("%s labels %#v count = %d, want %d", name, labels, sample.Count, count)
			}
			return
		}
	}
	t.Fatalf("%s labels %#v not found in samples %#v", name, labels, observability.AuthMetricSamples())
}

func assertNoAuthMetricBucket(t *testing.T, name string, bucket string) {
	t.Helper()
	for _, sample := range observability.AuthMetricSamples() {
		if sample.Name == name && sample.Labels["bucket"] == bucket {
			t.Fatalf("%s unexpectedly recorded coarse bucket %q in sample %#v", name, bucket, sample)
		}
	}
}

func otpTestNow() time.Time {
	return time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
}

func otpDigest(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}

func otpHMACReference(value string) string {
	sum := sha256.Sum256([]byte(value))
	return "hmac-sha256:" + strings.Repeat("0", 0) + strings.ToLower(hexString(sum[:]))
}

func hexString(value []byte) string {
	const alphabet = "0123456789abcdef"
	out := make([]byte, len(value)*2)
	for i, b := range value {
		out[i*2] = alphabet[b>>4]
		out[i*2+1] = alphabet[b&0x0f]
	}
	return string(out)
}

type otpOrderTracker struct {
	mu    sync.Mutex
	steps []string
}

func (t *otpOrderTracker) add(step string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.steps = append(t.steps, step)
}

func (t *otpOrderTracker) snapshot() []string {
	if t == nil {
		return nil
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]string(nil), t.steps...)
}

func (t *otpOrderTracker) index(step string) int {
	for i, got := range t.snapshot() {
		if got == step {
			return i
		}
	}
	return -1
}

func (t *otpOrderTracker) assertPrefix(tb testing.TB, expected ...string) {
	tb.Helper()
	steps := t.snapshot()
	if len(steps) < len(expected) {
		tb.Fatalf("steps = %v, want prefix %v", steps, expected)
	}
	for i, want := range expected {
		if steps[i] != want {
			tb.Fatalf("steps = %v, want prefix %v", steps, expected)
		}
	}
}

type fakeOTPRateLimiter struct {
	tracker        *otpOrderTracker
	sendDecision   ProofSendGateDecision
	verifyDecision OTPVerifyRateLimitDecision
	lastVerify     OTPVerifyRateLimitInput
	err            error
}

func (f *fakeOTPRateLimiter) EvaluateOTPSend(context.Context, OTPRateLimitInput) (ProofSendGateDecision, error) {
	f.tracker.add("rate_limit_send")
	if f.err != nil {
		return ProofSendGateDecision{}, f.err
	}
	return f.sendDecision, nil
}

func (f *fakeOTPRateLimiter) EvaluateOTPVerify(_ context.Context, input OTPVerifyRateLimitInput) (OTPVerifyRateLimitDecision, error) {
	f.tracker.add("rate_limit_verify")
	f.lastVerify = input
	if f.err != nil {
		return OTPVerifyRateLimitDecision{}, f.err
	}
	return f.verifyDecision, nil
}

type fakeOTPRiskStore struct {
	tracker *otpOrderTracker
	risk    PhoneRisk
	err     error
}

func (f *fakeOTPRiskStore) LookupPhoneRisk(context.Context, []byte) (PhoneRisk, error) {
	f.tracker.add("phone_risk")
	return f.risk, f.err
}

type fakeOTPAccountResolver struct {
	tracker *otpOrderTracker
	result  OTPAccountLookupResult
	err     error
}

func (f *fakeOTPAccountResolver) LookupActorByPhone(context.Context, OTPAccountLookupRequest) (OTPAccountLookupResult, error) {
	f.tracker.add("account_lookup")
	return f.result, f.err
}

type fakeOTPDeviceRiskChecker struct {
	decision OTPDeviceRiskDecision
	err      error
}

func (f *fakeOTPDeviceRiskChecker) EvaluateOTPDeviceRisk(context.Context, OTPDeviceRiskInput) (OTPDeviceRiskDecision, error) {
	if f.err != nil {
		return OTPDeviceRiskDecision{}, f.err
	}
	return f.decision, nil
}

type fakeOTPProofProvider struct {
	tracker       *otpOrderTracker
	health        ProviderHealth
	sendResult    OTPProviderSendResult
	verifyResult  OTPProviderVerifyResult
	refreshResult OTPProviderVerifyResult
	sendCalls     int
	verifyCalls   int
	refreshCalls  int
	lastSend      OTPProviderSendRequest
	lastVerify    OTPProviderVerifyRequest
	err           error
}

func (f *fakeOTPProofProvider) OTPProviderHealth(context.Context) ProviderHealth {
	f.tracker.add("provider_health")
	return f.health
}

func (f *fakeOTPProofProvider) StartOTPFlow(_ context.Context, request OTPProviderSendRequest) (OTPProviderSendResult, error) {
	f.tracker.add("provider_start")
	f.sendCalls++
	f.lastSend = request
	return f.sendResult, f.err
}

func (f *fakeOTPProofProvider) VerifyOTPFlow(_ context.Context, request OTPProviderVerifyRequest) (OTPProviderVerifyResult, error) {
	f.tracker.add("provider_verify")
	f.verifyCalls++
	f.lastVerify = request
	return f.verifyResult, f.err
}

func (f *fakeOTPProofProvider) RefreshVerifiedOTPFlow(_ context.Context, _ OTPProviderRefreshRequest) (OTPProviderVerifyResult, error) {
	f.tracker.add("provider_refresh")
	f.refreshCalls++
	if f.refreshResult.Status != "" {
		return f.refreshResult, f.err
	}
	return f.verifyResult, f.err
}

type fakeOTPDecisionStore struct {
	sendRecords                int
	providerAcceptedRecords    int
	providerUnavailableRecords int
	verifiedHandoffs           int
	lastSend                   ProofSendDecisionRecord
	lastHandoff                OTPVerifiedHandoff
	lookupRecord               ProofSendDecisionRecord
	writer                     audit.SecurityEventWriter
	err                        error
}

func (f *fakeOTPDecisionStore) LookupOTPSendDecision(context.Context, []byte) (ProofSendDecisionRecord, error) {
	if f.err != nil {
		return ProofSendDecisionRecord{}, f.err
	}
	record := f.lookupRecord
	if record.Purpose == "" {
		record.Purpose = ProofPurposeLogin
	}
	if record.Status == "" {
		record.Status = ProofSendStatusSent
	}
	if len(record.PhoneHMAC) == 0 {
		record.PhoneHMAC = otpDigest("lookup-phone")
	}
	if record.ActorID == "" {
		record.ActorID = "11111111-1111-4111-8111-111111111111"
	}
	if record.ExpiresAt.IsZero() {
		record.ExpiresAt = otpTestNow().Add(5 * time.Minute)
	}
	if record.ClientSurface == "" {
		record.ClientSurface = "customer_app"
	}
	return record, nil
}

func (f *fakeOTPDecisionStore) LookupOTPVerifiedHandoff(context.Context, []byte) (OTPVerifiedHandoffRecord, error) {
	if f.err != nil {
		return OTPVerifiedHandoffRecord{}, f.err
	}
	return OTPVerifiedHandoffRecord{
		TenantID:           f.lookupRecord.TenantID,
		Purpose:            ProofPurposeLogin,
		ActorID:            firstNonEmpty(f.lookupRecord.ActorID, "11111111-1111-4111-8111-111111111111"),
		ActorType:          ActorTypeCustomer,
		SessionID:          "zs_11111111-22222222-33333333-44444444",
		DeviceBindingID:    "22222222-2222-4222-8222-222222222222",
		AssuranceLevel:     AssuranceLevel1,
		RiskLevel:          "low",
		IdempotencyKeyHash: safeIdempotencyKeyHash("otp-verify-key-1"),
		VerifiedAt:         otpTestNow(),
		ExpiresAt:          otpTestNow().Add(10 * time.Minute),
	}, nil
}

func (f *fakeOTPDecisionStore) RecordOTPSendDecision(ctx context.Context, record ProofSendDecisionRecord, event audit.SecurityEvent) error {
	if f.err != nil {
		return f.err
	}
	if err := audit.RequiredSecurityEventWrite(ctx, f.writer, event); err != nil {
		return otpProblem("auth.audit_unavailable", 0, err)
	}
	f.sendRecords++
	f.lastSend = record
	f.lookupRecord = record
	return nil
}

func (f *fakeOTPDecisionStore) RecordOTPSendProviderAccepted(ctx context.Context, flowHash []byte, providerMessageRefHash []byte, expiresAt time.Time, event audit.SecurityEvent) error {
	if f.err != nil {
		return f.err
	}
	if err := audit.RequiredSecurityEventWrite(ctx, f.writer, event); err != nil {
		return otpProblem("auth.audit_unavailable", 0, err)
	}
	f.providerAcceptedRecords++
	f.lastSend.KratosFlowRefHash = append([]byte(nil), flowHash...)
	f.lastSend.ProviderMessageRefHash = append([]byte(nil), providerMessageRefHash...)
	f.lastSend.ExpiresAt = expiresAt
	f.lastSend.Status = ProofSendStatusSent
	f.lookupRecord = f.lastSend
	return nil
}

func (f *fakeOTPDecisionStore) RecordOTPSendProviderUnavailable(ctx context.Context, flowHash []byte, event audit.SecurityEvent) error {
	if f.err != nil {
		return f.err
	}
	if err := audit.RequiredSecurityEventWrite(ctx, f.writer, event); err != nil {
		return otpProblem("auth.audit_unavailable", 0, err)
	}
	f.providerUnavailableRecords++
	f.lastSend.KratosFlowRefHash = append([]byte(nil), flowHash...)
	f.lastSend.Status = ProofSendStatusProviderUnavailable
	f.lastSend.Channel = ProofChannelNoneDenied
	f.lookupRecord = f.lastSend
	return nil
}

func (f *fakeOTPDecisionStore) RecordOTPVerifiedHandoff(ctx context.Context, handoff OTPVerifiedHandoff, event audit.SecurityEvent) error {
	if f.err != nil {
		return f.err
	}
	if err := audit.RequiredSecurityEventWrite(ctx, f.writer, event); err != nil {
		return otpProblem("auth.audit_unavailable", 0, err)
	}
	f.verifiedHandoffs++
	f.lastHandoff = handoff
	return nil
}
