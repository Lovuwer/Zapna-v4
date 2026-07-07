package authstepup

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

func TestSupportRecoveryServiceIdempotencyReplayDoesNotDuplicateRiskUnlock(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	caseID := testSupportCaseID
	idempotencyStore := idempotency.NewMemoryStoreWithClock(func() time.Time { return now })
	securityEvents := &audit.MemorySecurityEventWriter{}
	resolved := validResolvedSessionEvidence(now)
	resolved.TenantID = ""

	adapterStore := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: testSessionActorID, ActorType: ActorTypePlatformMember},
		device: DevicePosture{
			DeviceBindingID: testSessionDeviceID,
			Trusted:         true,
		},
		capabilities: CapabilitySnapshot{
			ActorID:      testSessionActorID,
			ActorType:    ActorTypePlatformMember,
			Version:      "test",
			Capabilities: []string{"platform.support.read"},
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(5 * time.Minute),
		},
	}
	adapterContext := testAdapterContextService(t, adapterStore, securityEvents, now)
	adapterContext.IdempotencyStore = idempotencyStore
	verifier := &countingStepUpVerifier{allowed: true}
	store := &countingSupportRecoveryStore{
		response: SupportRecoveryRiskUnlockResponse{
			CaseID:          caseID,
			Status:          SupportRecoveryStatusExecuted,
			RiskStateBefore: PhoneRiskStateSupportReview,
			RiskStateAfter:  PhoneRiskStateClear,
			ExecutedAt:      now,
		},
	}
	service := &SupportRecoveryService{
		AdapterContext:      adapterContext,
		EvidenceResolver:    &fakeSessionEvidenceResolver{resolved: resolved},
		IdempotencyStore:    idempotencyStore,
		Authorizer:          fakeSupportRecoveryAuthorizer{allowed: true},
		RateLimiter:         &fakeSupportRecoveryRateLimiter{decision: SupportRecoveryRateLimitDecision{Allowed: true}},
		PepperProvider:      targetHashTestPepperProvider(),
		StepUpProofVerifier: verifier,
		Store:               store,
		Now:                 func() time.Time { return now },
	}
	request := validSupportRecoveryServiceRiskUnlockRequest(caseID)

	first, err := service.RiskUnlock(context.Background(), request)
	if err != nil {
		t.Fatalf("first RiskUnlock error = %v", err)
	}
	replayRequest := request
	replayRequest.RequestID = "77777777-7777-4777-8777-777777777778"
	replay, err := service.RiskUnlock(context.Background(), replayRequest)
	if err != nil {
		t.Fatalf("replay RiskUnlock error = %v", err)
	}

	if !replay.Replayed || replay.CaseID != first.CaseID || replay.ExecutedAt != first.ExecutedAt {
		t.Fatalf("replay response = %#v, first=%#v", replay, first)
	}
	if store.calls.Load() != 1 {
		t.Fatalf("support recovery store calls = %d, want exactly one", store.calls.Load())
	}
	if verifier.calls.Load() != 1 {
		t.Fatalf("step-up verifier calls = %d, want exactly one", verifier.calls.Load())
	}
	if verifier.last.TargetHash == "" || verifier.last.TargetType != "platform_case" || verifier.last.TargetID != caseID {
		t.Fatalf("step-up verifier target binding = %#v, want case-bound target hash", verifier.last)
	}
	if len(securityEvents.Events) != 2 {
		t.Fatalf("adapter context replay duplicated security events: %#v", securityEvents.Events)
	}
}

func TestSupportRecoveryServiceRateLimitDenialDoesNotConsumeProofOrMutate(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	caseID := testSupportCaseID
	idempotencyStore := idempotency.NewMemoryStoreWithClock(func() time.Time { return now })
	resolved := validResolvedSessionEvidence(now)
	resolved.TenantID = ""
	adapterStore := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: testSessionActorID, ActorType: ActorTypePlatformMember},
		device: DevicePosture{
			DeviceBindingID: testSessionDeviceID,
			Trusted:         true,
		},
		capabilities: CapabilitySnapshot{
			ActorID:      testSessionActorID,
			ActorType:    ActorTypePlatformMember,
			Version:      "test",
			Capabilities: []string{"platform.support.read"},
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(5 * time.Minute),
		},
	}
	adapterContext := testAdapterContextService(t, adapterStore, &audit.MemorySecurityEventWriter{}, now)
	adapterContext.IdempotencyStore = idempotencyStore
	verifier := &countingStepUpVerifier{allowed: true}
	store := &countingSupportRecoveryStore{}
	rateLimiter := &fakeSupportRecoveryRateLimiter{
		decision: SupportRecoveryRateLimitDecision{Allowed: false, Code: "auth.rate_limited", RetryAfterSeconds: 120},
	}
	service := &SupportRecoveryService{
		AdapterContext:      adapterContext,
		EvidenceResolver:    &fakeSessionEvidenceResolver{resolved: resolved},
		IdempotencyStore:    idempotencyStore,
		Authorizer:          fakeSupportRecoveryAuthorizer{allowed: true},
		RateLimiter:         rateLimiter,
		PepperProvider:      targetHashTestPepperProvider(),
		StepUpProofVerifier: verifier,
		Store:               store,
		Now:                 func() time.Time { return now },
	}
	request := validSupportRecoveryServiceRiskUnlockRequest(caseID)

	_, err := service.RiskUnlock(context.Background(), request)
	if problem := SessionProblemFromError(err); problem.Code != "auth.rate_limited" || problem.RetryAfterSeconds != 120 {
		t.Fatalf("problem = %#v, err=%v, want auth.rate_limited with retry after", problem, err)
	}
	if verifier.calls.Load() != 0 || store.calls.Load() != 0 {
		t.Fatalf("rate-limited request consumed proof or mutated store: verifier=%d store=%d", verifier.calls.Load(), store.calls.Load())
	}

	replayRequest := request
	replayRequest.RequestID = "77777777-7777-4777-8777-777777777779"
	_, replayErr := service.RiskUnlock(context.Background(), replayRequest)
	if problem := SessionProblemFromError(replayErr); problem.Code != "auth.rate_limited" || problem.RetryAfterSeconds != 120 {
		t.Fatalf("replay problem = %#v, err=%v, want stored auth.rate_limited retry after", problem, replayErr)
	}
	if !sessionProblemReplayed(replayErr) {
		t.Fatalf("expected replayed rate-limit problem")
	}
	if rateLimiter.calls.Load() != 1 || verifier.calls.Load() != 0 || store.calls.Load() != 0 {
		t.Fatalf("replay duplicated side effects: limiter=%d verifier=%d store=%d", rateLimiter.calls.Load(), verifier.calls.Load(), store.calls.Load())
	}
}

func TestSupportRecoveryServiceIdempotencyConflictDoesNotConsumeProofOrMutate(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	caseID := testSupportCaseID
	idempotencyStore := idempotency.NewMemoryStoreWithClock(func() time.Time { return now })
	resolved := validResolvedSessionEvidence(now)
	resolved.TenantID = ""
	adapterStore := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: testSessionActorID, ActorType: ActorTypePlatformMember},
		device: DevicePosture{
			DeviceBindingID: testSessionDeviceID,
			Trusted:         true,
		},
		capabilities: CapabilitySnapshot{
			ActorID:      testSessionActorID,
			ActorType:    ActorTypePlatformMember,
			Version:      "test",
			Capabilities: []string{"platform.support.read"},
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(5 * time.Minute),
		},
	}
	adapterContext := testAdapterContextService(t, adapterStore, &audit.MemorySecurityEventWriter{}, now)
	adapterContext.IdempotencyStore = idempotencyStore
	verifier := &countingStepUpVerifier{allowed: true}
	store := &countingSupportRecoveryStore{
		response: SupportRecoveryRiskUnlockResponse{
			CaseID:          caseID,
			Status:          SupportRecoveryStatusExecuted,
			RiskStateBefore: PhoneRiskStateSupportReview,
			RiskStateAfter:  PhoneRiskStateClear,
			ExecutedAt:      now,
		},
	}
	service := &SupportRecoveryService{
		AdapterContext:      adapterContext,
		EvidenceResolver:    &fakeSessionEvidenceResolver{resolved: resolved},
		IdempotencyStore:    idempotencyStore,
		Authorizer:          fakeSupportRecoveryAuthorizer{allowed: true},
		RateLimiter:         &fakeSupportRecoveryRateLimiter{decision: SupportRecoveryRateLimitDecision{Allowed: true}},
		PepperProvider:      targetHashTestPepperProvider(),
		StepUpProofVerifier: verifier,
		Store:               store,
		Now:                 func() time.Time { return now },
	}
	request := validSupportRecoveryServiceRiskUnlockRequest(caseID)
	if _, err := service.RiskUnlock(context.Background(), request); err != nil {
		t.Fatalf("first RiskUnlock error = %v", err)
	}
	conflict := request
	conflict.RiskStateAfter = PhoneRiskStateManualMonitoring
	conflict.ReasonCode = "manual_monitoring"
	conflict.Body = []byte(`{"risk_state_after":"manual_monitoring","reason_code":"manual_monitoring","evidence_refs":["case-evidence:review-001"]}`)
	conflict.RequestID = "77777777-7777-4777-8777-777777777780"

	_, err := service.RiskUnlock(context.Background(), conflict)
	if problem := SessionProblemFromError(err); problem.Code != "idempotency.key_reuse" {
		t.Fatalf("problem = %#v, err=%v, want idempotency.key_reuse", problem, err)
	}
	if verifier.calls.Load() != 1 || store.calls.Load() != 1 {
		t.Fatalf("conflicting replay consumed proof or mutated store: verifier=%d store=%d", verifier.calls.Load(), store.calls.Load())
	}
}

func validSupportRecoveryServiceRiskUnlockRequest(caseID string) SupportRecoveryRiskUnlockRequest {
	return SupportRecoveryRiskUnlockRequest{
		RiskStateAfter:     PhoneRiskStateClear,
		ReasonCode:         "none",
		EvidenceRefs:       []string{"case-evidence:review-001"},
		CaseID:             caseID,
		Method:             "POST",
		Path:               "/v1/admin/auth-support-recovery/" + caseID + "/risk-unlock",
		RoutePattern:       SupportRecoveryRiskUnlockRoutePattern,
		Body:               []byte(`{"risk_state_after":"clear","reason_code":"none","evidence_refs":["case-evidence:review-001"]}`),
		RequestID:          "77777777-7777-4777-8777-777777777777",
		IdempotencyKey:     "support-recovery-service-key-026",
		RawSessionEvidence: "Bearer kratos-session-proof",
		StepUpToken:        "step-up-token-support-recovery-026",
	}
}

type fakeSupportRecoveryRateLimiter struct {
	decision SupportRecoveryRateLimitDecision
	err      error
	calls    atomic.Int64
}

func (f *fakeSupportRecoveryRateLimiter) EvaluateSupportRecoveryRiskUnlock(context.Context, SupportRecoveryRateLimitInput) (SupportRecoveryRateLimitDecision, error) {
	f.calls.Add(1)
	return f.decision, f.err
}

type countingSupportRecoveryStore struct {
	calls    atomic.Int64
	response SupportRecoveryRiskUnlockResponse
	err      error
}

func (s *countingSupportRecoveryStore) RiskUnlock(_ context.Context, mutation SupportRecoveryRiskUnlockMutation) (SupportRecoveryRiskUnlockResponse, error) {
	s.calls.Add(1)
	if s.err != nil {
		return SupportRecoveryRiskUnlockResponse{}, s.err
	}
	if mutation.CaseID == "" || mutation.AuthContext.ActorType != ActorTypePlatformMember || mutation.ExpectedTargetHash == "" {
		return SupportRecoveryRiskUnlockResponse{}, errors.New("invalid support recovery mutation")
	}
	return s.response, nil
}

func (s *countingSupportRecoveryStore) Rollback(context.Context, SupportRecoveryRollbackMutation) (SupportRecoveryRollbackResponse, error) {
	return SupportRecoveryRollbackResponse{}, errors.New("unexpected rollback")
}

type fakeSupportRecoveryAuthorizer struct {
	allowed bool
	err     error
}

func (f fakeSupportRecoveryAuthorizer) CurrentCapabilitySnapshot(_ context.Context, actor ActorBinding, tenantID string) (CapabilitySnapshot, error) {
	return CapabilitySnapshot{ActorID: actor.ActorID, ActorType: actor.ActorType, TenantID: tenantID, Version: "test"}, nil
}

func (f fakeSupportRecoveryAuthorizer) LookupCaseCapability(_ context.Context, _ ActorBinding, _ string, capability string) (AuthorizationDecision, error) {
	if f.err != nil {
		return denyAuthorization(CodeIdentityAdapterUnavailable, DenialReasonAdapterUnavailable, AuditEventCapabilityDenied, map[string]any{"capability": capability}), f.err
	}
	if !f.allowed {
		return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{"capability": capability}), nil
	}
	return allowAuthorization(AuditEventCapabilityAllowed, map[string]any{"capability": capability}), nil
}

func (f fakeSupportRecoveryAuthorizer) LookupTenantCapability(_ context.Context, _ ActorBinding, _ string, capability string) (AuthorizationDecision, error) {
	return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{"capability": capability}), nil
}

func (f fakeSupportRecoveryAuthorizer) RequireExactCapability(_ context.Context, snapshot CapabilitySnapshot, capability string) (AuthorizationDecision, error) {
	return snapshot.RequireExactCapability(capability), nil
}
