package authstepup

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

func TestTokenConsumeIntegrationConsumesDurableChallengeAndRejectsReplay(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := tokenTestNow()
	createdAt := now.Add(-2 * time.Second)
	expiresAt := createdAt.Add(120 * time.Second)
	actorID := integrationUUID(runID, 501)
	deviceID := integrationUUID(runID, 502)
	challengeID := integrationUUID(runID, 503)
	riskDecisionID := integrationUUID(runID, 504)
	requestID := integrationUUID(runID, 505)
	replayRequestID := integrationUUID(runID, 506)
	eventID := integrationUUID(runID, 507)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("proof-actor-%d", runID)), ActorTypeCustomer, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, CapabilityAuthSessionRevokeAny)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, StepUpActionSessionRevokeAny, 7)

	tokenInput := validTokenIssueInput(now)
	tokenInput.ChallengeID = challengeID
	tokenInput.SessionID = challengeTestSession
	tokenInput.DeviceBindingID = deviceID
	tokenInput.TenantID = storeTestTenantA
	tokenInput.ActionKey = StepUpActionSessionRevokeAny
	tokenInput.Capability = CapabilityAuthSessionRevokeAny
	tokenInput.TargetHash = tokenTestTargetHash
	tokenInput.NonceHash = tokenTestNonceHash
	tokenInput.ChallengeNonceHash = tokenTestNonceHash
	tokenInput.ChallengeTargetHash = tokenTestTargetHash
	tokenInput.RegistryVersion = 7
	tokenInput.ChallengeRegistryVersion = 7
	tokenInput.TTLSeconds = 120
	tokenInput.ProofVerifiedAt = now.Add(-time.Second)
	tokenInput.ExpiresAt = expiresAt
	issued := mustSignToken(t, now, tokenInput)
	hasher := mustReferenceHasher(t)

	if err := insertIssuedStepUpChallenge(ctx, pool, issuedChallengeFixture{
		ChallengeID:       challengeID,
		ActorID:           actorID,
		DeviceBindingID:   deviceID,
		RiskDecisionID:    riskDecisionID,
		SessionID:         tokenInput.SessionID,
		ActionKey:         tokenInput.ActionKey,
		Capability:        tokenInput.Capability,
		TargetID:          actorID,
		TargetHash:        tokenInput.TargetHash,
		NonceHash:         tokenInput.NonceHash,
		RegistryVersion:   tokenInput.RegistryVersion,
		CreatedAt:         createdAt,
		ExpiresAt:         expiresAt,
		ProofVerifiedAt:   tokenInput.ProofVerifiedAt,
		TenantID:          tokenInput.TenantID,
		ProofMethod:       string(ProofMethodOTP),
		ChallengeNonceVer: ChallengeNonceVersion,
	}); err != nil {
		t.Fatalf("insert issued step-up challenge: %v", err)
	}

	verifier := NewPostgresStepUpProofVerifier(pool, tokenTestVerifier(now), audit.NewPostgresWriter(pool))
	verifier.ReferenceHasher = hasher
	verifier.Now = func() time.Time { return now }
	verifier.NewEventID = func() string { return eventID }
	request := StepUpProofRequest{
		ActorID:         actorID,
		ActionKey:       StepUpActionSessionRevokeAny,
		Capability:      CapabilityAuthSessionRevokeAny,
		TargetActorID:   actorID,
		TenantID:        storeTestTenantA,
		SessionID:       tokenInput.SessionID,
		DeviceBindingID: deviceID,
		StepUpToken:     issued.Compact,
		RequestID:       requestID,
	}

	missingTargetRequest := request
	missingTargetRequest.TargetActorID = ""
	missingTargetDecision, err := verifier.VerifyStepUpProof(ctx, missingTargetRequest)
	if err != nil {
		t.Fatalf("VerifyStepUpProof missing target returned error: %v", err)
	}
	if missingTargetDecision.Allowed || missingTargetDecision.Code != CodeStepUpProofInvalid {
		t.Fatalf("missing target decision = %#v, want denied %s", missingTargetDecision, CodeStepUpProofInvalid)
	}
	assertChallengeConsumptionState(t, ctx, pool, challengeID, eventID, ChallengeStatusTokenIssued, 0)

	missingTokenDecision, err := verifier.VerifyStepUpProof(ctx, request)
	if err != nil {
		t.Fatalf("VerifyStepUpProof without durable token returned error: %v", err)
	}
	if missingTokenDecision.Allowed || missingTokenDecision.Code != CodeStepUpProofInvalid {
		t.Fatalf("missing token decision = %#v, want denied %s", missingTokenDecision, CodeStepUpProofInvalid)
	}
	assertStepUpTokenConsumptionState(t, ctx, pool, challengeID, eventID, ChallengeStatusTokenIssued, "", 0)

	if err := insertIssuedStepUpToken(ctx, pool, hasher, issued.Claims.JTI, issuedTokenFixture{
		ChallengeID:     challengeID,
		ActionKey:       tokenInput.ActionKey,
		Capability:      tokenInput.Capability,
		RegistryVersion: tokenInput.RegistryVersion,
		SessionID:       tokenInput.SessionID,
		DeviceBindingID: deviceID,
		TenantID:        tokenInput.TenantID,
		TargetHash:      tokenInput.TargetHash,
		NonceHash:       tokenInput.NonceHash,
		IssuedAt:        issued.Claims.IssuedAt,
		ExpiresAt:       issued.Claims.ExpiresAt,
	}); err != nil {
		t.Fatalf("insert issued step-up token: %v", err)
	}

	mismatchedTargetRequest := request
	mismatchedTargetRequest.TargetHash = mustActorTargetHash(t, StepUpActionSessionRevokeAny, integrationUUID(runID, 508))
	mismatchedTargetDecision, err := verifier.VerifyStepUpProof(ctx, mismatchedTargetRequest)
	if err != nil {
		t.Fatalf("VerifyStepUpProof target mismatch returned error: %v", err)
	}
	if mismatchedTargetDecision.Allowed || mismatchedTargetDecision.Code != CodeStepUpProofInvalid {
		t.Fatalf("target mismatch decision = %#v, want denied %s", mismatchedTargetDecision, CodeStepUpProofInvalid)
	}
	assertStepUpTokenConsumptionState(t, ctx, pool, challengeID, eventID, ChallengeStatusTokenIssued, StepUpTokenStatusIssued, 0)

	request.TargetType = "actor"
	request.TargetID = actorID
	request.TargetHash = tokenInput.TargetHash

	decision, err := verifier.VerifyStepUpProof(ctx, request)
	if err != nil {
		t.Fatalf("VerifyStepUpProof valid token returned error: %v", err)
	}
	if !decision.Allowed {
		t.Fatalf("valid step-up proof denied: %#v", decision)
	}
	assertStepUpTokenConsumptionState(t, ctx, pool, challengeID, eventID, ChallengeStatusConsumed, StepUpTokenStatusConsumed, 1)

	request.RequestID = replayRequestID
	replayDecision, err := verifier.VerifyStepUpProof(ctx, request)
	if err != nil {
		t.Fatalf("VerifyStepUpProof replay returned error: %v", err)
	}
	if replayDecision.Allowed || replayDecision.Code != CodeStepUpTokenConsumed {
		t.Fatalf("replay decision = %#v, want denied %s", replayDecision, CodeStepUpTokenConsumed)
	}
	assertStepUpTokenConsumptionState(t, ctx, pool, challengeID, eventID, ChallengeStatusConsumed, StepUpTokenStatusConsumed, 1)
}

func TestTokenConsumeIntegrationRejectsSupportRecoveryTokenWhenRegistryDisabledBeforeConsume(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := tokenTestNow()
	createdAt := now.Add(-2 * time.Second)
	expiresAt := createdAt.Add(120 * time.Second)
	actorID := integrationUUID(runID, 521)
	deviceID := integrationUUID(runID, 522)
	challengeID := integrationUUID(runID, 523)
	riskDecisionID := integrationUUID(runID, 524)
	caseID := integrationUUID(runID, 525)
	requestID := integrationUUID(runID, 526)
	eventID := integrationUUID(runID, 527)
	action := twoPersonCaseAction()
	targetHash := twoPersonCaseTargetHash(t, ctx, action.ActionKey, actorID, caseID)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("support-recovery-proof-actor-%d", runID)), ActorTypePlatformMember, ActorStatusActive)
	insertPlatformCaseCapability(t, ctx, pool, actorID, caseID, CapabilitySupportAuthRecoveryRiskUnlock)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, action.ActionKey, action.RegistryVersion)

	tokenInput := validTokenIssueInput(now)
	tokenInput.JTI = fmt.Sprintf("support-recovery-token-v2-026-%d", runID)
	tokenInput.ChallengeID = challengeID
	tokenInput.SessionID = supportRecoveryRequesterSessionID
	tokenInput.DeviceBindingID = deviceID
	tokenInput.TenantID = ""
	tokenInput.ActionKey = StepUpActionSupportRecoveryRiskUnlock
	tokenInput.Capability = CapabilitySupportAuthRecoveryRiskUnlock
	tokenInput.TargetHash = targetHash
	tokenInput.NonceHash = tokenTestNonceHash
	tokenInput.ChallengeNonceHash = tokenTestNonceHash
	tokenInput.ChallengeTargetHash = targetHash
	tokenInput.RegistryVersion = action.RegistryVersion
	tokenInput.ChallengeRegistryVersion = action.RegistryVersion
	tokenInput.TTLSeconds = action.TTLSeconds
	tokenInput.ProofVerifiedAt = now.Add(-time.Second)
	tokenInput.ExpiresAt = expiresAt
	issued := mustSignToken(t, now, tokenInput)
	hasher := mustReferenceHasher(t)

	insertIssuedPlatformCaseStepUpProof(t, ctx, pool, issuedChallengeFixture{
		ChallengeID:       challengeID,
		ActorID:           actorID,
		DeviceBindingID:   deviceID,
		RiskDecisionID:    riskDecisionID,
		SessionID:         tokenInput.SessionID,
		ActionKey:         tokenInput.ActionKey,
		Capability:        tokenInput.Capability,
		TargetID:          caseID,
		TargetHash:        tokenInput.TargetHash,
		NonceHash:         tokenInput.NonceHash,
		RegistryVersion:   tokenInput.RegistryVersion,
		CreatedAt:         createdAt,
		ExpiresAt:         expiresAt,
		ProofVerifiedAt:   tokenInput.ProofVerifiedAt,
		ProofMethod:       string(ProofMethodTOTP),
		ChallengeNonceVer: ChallengeNonceVersion,
	}, caseID)
	insertIssuedPlatformStepUpToken(t, ctx, pool, hasher, issued.Claims.JTI, issuedTokenFixture{
		ChallengeID:     challengeID,
		ActionKey:       tokenInput.ActionKey,
		Capability:      tokenInput.Capability,
		RegistryVersion: tokenInput.RegistryVersion,
		SessionID:       tokenInput.SessionID,
		DeviceBindingID: deviceID,
		TargetHash:      tokenInput.TargetHash,
		NonceHash:       tokenInput.NonceHash,
		IssuedAt:        issued.Claims.IssuedAt,
		ExpiresAt:       issued.Claims.ExpiresAt,
	})
	disableStepUpActionForTest(t, ctx, pool, action.ActionKey, actorID, now)

	verifier := NewPostgresStepUpProofVerifier(pool, tokenTestVerifier(now), audit.NewPostgresWriter(pool))
	verifier.ReferenceHasher = hasher
	verifier.Now = func() time.Time { return now }
	verifier.NewEventID = func() string { return eventID }
	decision, err := verifier.VerifyStepUpProof(ctx, StepUpProofRequest{
		ActorID:         actorID,
		ActorType:       ActorTypePlatformMember,
		ActionKey:       StepUpActionSupportRecoveryRiskUnlock,
		Capability:      CapabilitySupportAuthRecoveryRiskUnlock,
		RouteMethod:     "POST",
		RoutePattern:    SupportRecoveryRiskUnlockRoutePattern,
		TargetType:      "platform_case",
		TargetID:        caseID,
		TargetHash:      targetHash,
		CaseID:          caseID,
		SessionID:       tokenInput.SessionID,
		DeviceBindingID: deviceID,
		StepUpToken:     issued.Compact,
		RequestID:       requestID,
	})
	if err != nil {
		t.Fatalf("VerifyStepUpProof returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpActionDisabled {
		t.Fatalf("decision = %#v, want denied %s", decision, CodeStepUpActionDisabled)
	}
	assertPlatformStepUpTokenConsumptionState(t, ctx, pool, challengeID, eventID, actorID, ChallengeStatusTokenIssued, StepUpTokenStatusIssued, 1, "registry_disabled")
}

func TestTokenConsumeIntegrationConcurrentConsumersAllowExactlyOne(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := tokenTestNow()
	createdAt := now.Add(-2 * time.Second)
	expiresAt := createdAt.Add(120 * time.Second)
	actorID := integrationUUID(runID, 601)
	deviceID := integrationUUID(runID, 602)
	challengeID := integrationUUID(runID, 603)
	riskDecisionID := integrationUUID(runID, 604)
	eventID := integrationUUID(runID, 605)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("concurrent-proof-actor-%d", runID)), ActorTypeCustomer, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, CapabilityAuthSessionRevokeAny)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")
	enableTwoPersonStepUpAction(t, ctx, pool, StepUpActionSessionRevokeAny, 7)

	tokenInput := validTokenIssueInput(now)
	tokenInput.ChallengeID = challengeID
	tokenInput.SessionID = challengeTestSession
	tokenInput.DeviceBindingID = deviceID
	tokenInput.TenantID = storeTestTenantA
	tokenInput.ActionKey = StepUpActionSessionRevokeAny
	tokenInput.Capability = CapabilityAuthSessionRevokeAny
	tokenInput.TargetHash = tokenTestTargetHash
	tokenInput.NonceHash = tokenTestNonceHash
	tokenInput.ChallengeNonceHash = tokenTestNonceHash
	tokenInput.ChallengeTargetHash = tokenTestTargetHash
	tokenInput.RegistryVersion = 7
	tokenInput.ChallengeRegistryVersion = 7
	tokenInput.TTLSeconds = 120
	tokenInput.ProofVerifiedAt = now.Add(-time.Second)
	tokenInput.ExpiresAt = expiresAt
	issued := mustSignToken(t, now, tokenInput)
	hasher := mustReferenceHasher(t)

	if err := insertIssuedStepUpChallenge(ctx, pool, issuedChallengeFixture{
		ChallengeID:       challengeID,
		ActorID:           actorID,
		DeviceBindingID:   deviceID,
		RiskDecisionID:    riskDecisionID,
		SessionID:         tokenInput.SessionID,
		ActionKey:         tokenInput.ActionKey,
		Capability:        tokenInput.Capability,
		TargetID:          actorID,
		TargetHash:        tokenInput.TargetHash,
		NonceHash:         tokenInput.NonceHash,
		RegistryVersion:   tokenInput.RegistryVersion,
		CreatedAt:         createdAt,
		ExpiresAt:         expiresAt,
		ProofVerifiedAt:   tokenInput.ProofVerifiedAt,
		TenantID:          tokenInput.TenantID,
		ProofMethod:       string(ProofMethodOTP),
		ChallengeNonceVer: ChallengeNonceVersion,
	}); err != nil {
		t.Fatalf("insert issued step-up challenge: %v", err)
	}
	if err := insertIssuedStepUpToken(ctx, pool, hasher, issued.Claims.JTI, issuedTokenFixture{
		ChallengeID:     challengeID,
		ActionKey:       tokenInput.ActionKey,
		Capability:      tokenInput.Capability,
		RegistryVersion: tokenInput.RegistryVersion,
		SessionID:       tokenInput.SessionID,
		DeviceBindingID: deviceID,
		TenantID:        tokenInput.TenantID,
		TargetHash:      tokenInput.TargetHash,
		NonceHash:       tokenInput.NonceHash,
		IssuedAt:        issued.Claims.IssuedAt,
		ExpiresAt:       issued.Claims.ExpiresAt,
	}); err != nil {
		t.Fatalf("insert issued step-up token: %v", err)
	}

	verifier := NewPostgresStepUpProofVerifier(pool, tokenTestVerifier(now), audit.NewPostgresWriter(pool))
	verifier.ReferenceHasher = hasher
	verifier.Now = func() time.Time { return now }
	verifier.NewEventID = func() string { return eventID }

	baseRequest := StepUpProofRequest{
		ActorID:         actorID,
		ActionKey:       StepUpActionSessionRevokeAny,
		Capability:      CapabilityAuthSessionRevokeAny,
		TargetActorID:   actorID,
		TargetType:      "actor",
		TargetID:        actorID,
		TargetHash:      tokenInput.TargetHash,
		TenantID:        storeTestTenantA,
		SessionID:       tokenInput.SessionID,
		DeviceBindingID: deviceID,
		StepUpToken:     issued.Compact,
	}

	start := make(chan struct{})
	results := make(chan AuthorizationDecision, 2)
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			request := baseRequest
			request.RequestID = integrationUUID(runID, int64(610+index))
			decision, err := verifier.VerifyStepUpProof(ctx, request)
			results <- decision
			errs <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	close(errs)

	allowed := 0
	consumed := 0
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent VerifyStepUpProof returned error: %v", err)
		}
	}
	for decision := range results {
		switch {
		case decision.Allowed:
			allowed++
		case decision.Code == CodeStepUpTokenConsumed:
			consumed++
		default:
			t.Fatalf("concurrent consume decision = %#v, want one allow and one consumed denial", decision)
		}
	}
	if allowed != 1 || consumed != 1 {
		t.Fatalf("concurrent consume outcomes allowed=%d consumed=%d, want 1/1", allowed, consumed)
	}
	assertStepUpTokenConsumptionState(t, ctx, pool, challengeID, eventID, ChallengeStatusConsumed, StepUpTokenStatusConsumed, 1)
}

func TestTokenConsumeIntegrationRejectsBoundStateMismatches(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := tokenTestNow()
	createdAt := now.Add(-2 * time.Second)
	actorID := integrationUUID(runID, 701)
	hasher := mustReferenceHasher(t)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("matrix-proof-actor-%d", runID)), ActorTypeCustomer, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, CapabilityAuthSessionRevokeAny)
	enableTwoPersonStepUpAction(t, ctx, pool, StepUpActionSessionRevokeAny, 7)

	baseInput := validTokenIssueInput(now)
	baseInput.SessionID = challengeTestSession
	baseInput.DeviceBindingID = integrationUUID(runID, 702)
	baseInput.TenantID = storeTestTenantA
	baseInput.ActionKey = StepUpActionSessionRevokeAny
	baseInput.Capability = CapabilityAuthSessionRevokeAny
	baseInput.TargetHash = tokenTestTargetHash
	baseInput.ChallengeTargetHash = tokenTestTargetHash
	baseInput.NonceHash = tokenTestNonceHash
	baseInput.ChallengeNonceHash = tokenTestNonceHash
	baseInput.RegistryVersion = 7
	baseInput.ChallengeRegistryVersion = 7
	baseInput.TTLSeconds = 120
	baseInput.ProofVerifiedAt = now.Add(-time.Second)
	baseInput.ExpiresAt = now.Add(120 * time.Second)

	tests := []struct {
		name                string
		mutateInput         func(*StepUpTokenIssueInput)
		mutateRequest       func(*StepUpProofRequest)
		mutateRows          func(context.Context, db.Beginner, string, string)
		wantCode            string
		wantChallengeStatus string
		wantTokenStatus     string
	}{
		{
			name: "actor mismatch",
			mutateRequest: func(request *StepUpProofRequest) {
				request.ActorID = integrationUUID(runID, 706)
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "action mismatch",
			mutateRequest: func(request *StepUpProofRequest) {
				request.ActionKey = StepUpActionSessionLogoutAll
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "capability mismatch",
			mutateRequest: func(request *StepUpProofRequest) {
				request.Capability = CapabilityAuthSessionLogoutAllOwn
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "session mismatch",
			mutateRequest: func(request *StepUpProofRequest) {
				request.SessionID = integrationZapnaSessionID(runID, 799)
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "device mismatch",
			mutateRequest: func(request *StepUpProofRequest) {
				request.DeviceBindingID = integrationUUID(runID, 704)
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "tenant mismatch",
			mutateRequest: func(request *StepUpProofRequest) {
				request.TenantID = storeTestTenantB
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "target hash mismatch",
			mutateRequest: func(request *StepUpProofRequest) {
				request.TargetHash = mustActorTargetHash(t, StepUpActionSessionRevokeAny, integrationUUID(runID, 705))
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "target id mismatch",
			mutateRequest: func(request *StepUpProofRequest) {
				request.TargetActorID = integrationUUID(runID, 707)
				request.TargetID = request.TargetActorID
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "case mismatch",
			mutateRequest: func(request *StepUpProofRequest) {
				request.CaseID = integrationUUID(runID, 708)
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "nonce mismatch",
			mutateRows: func(ctx context.Context, pool db.Beginner, challengeID string, _ string) {
				otherNonceHash := "v1:test:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
				updateStepUpProofNonceHashForTest(t, ctx, pool, challengeID, otherNonceHash)
			},
			wantCode: CodeStepUpNonceMismatch,
		},
		{
			name: "token row registry version drift",
			mutateRows: func(ctx context.Context, pool db.Beginner, challengeID string, _ string) {
				updateStepUpTokenRegistryVersionForTest(t, ctx, pool, challengeID, 8)
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "token row target hash drift",
			mutateRows: func(ctx context.Context, pool db.Beginner, challengeID string, _ string) {
				otherTargetHash := mustActorTargetHash(t, StepUpActionSessionRevokeAny, integrationUUID(runID, 709))
				updateStepUpTokenTargetHashForTest(t, ctx, pool, challengeID, otherTargetHash)
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "jwt session claim mismatch",
			mutateRows: func(ctx context.Context, pool db.Beginner, challengeID string, _ string) {
				updateStepUpProofSessionForTest(t, ctx, pool, challengeID, integrationZapnaSessionID(runID, 810))
			},
			mutateRequest: func(request *StepUpProofRequest) {
				request.SessionID = integrationZapnaSessionID(runID, 810)
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "jwt registry version claim mismatch",
			mutateRows: func(ctx context.Context, pool db.Beginner, challengeID string, _ string) {
				updateStepUpProofRegistryVersionForTest(t, ctx, pool, challengeID, 8)
			},
			wantCode: CodeStepUpProofInvalid,
		},
		{
			name: "revoked bound device row",
			mutateRows: func(ctx context.Context, pool db.Beginner, _ string, deviceID string) {
				updateStepUpProofDeviceStatusForTest(t, ctx, pool, deviceID, DeviceStatusRevoked)
			},
			wantCode: CodeDeviceRiskLocked,
		},
		{
			name: "expired token row",
			mutateRows: func(ctx context.Context, pool db.Beginner, challengeID string, _ string) {
				expireStepUpProofTokenRowsForTest(t, ctx, pool, challengeID, now.Add(-time.Second))
			},
			wantCode:            CodeStepUpTokenExpired,
			wantChallengeStatus: ChallengeStatusExpired,
			wantTokenStatus:     StepUpTokenStatusExpired,
		},
		{
			name: "revoked token row",
			mutateRows: func(ctx context.Context, pool db.Beginner, challengeID string, _ string) {
				updateStepUpTokenStatusForTest(t, ctx, pool, challengeID, StepUpTokenStatusRevoked)
			},
			wantCode:        CodeStepUpTokenConsumed,
			wantTokenStatus: StepUpTokenStatusRevoked,
		},
	}

	for index, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tokenInput := baseInput
			tokenInput.JTI = fmt.Sprintf("token-v2-026-%d-%02d", runID, index)
			tokenInput.ChallengeID = integrationUUID(runID, int64(710+index))
			tokenInput.SessionID = integrationZapnaSessionID(runID, index)
			tokenInput.DeviceBindingID = integrationUUID(runID, int64(780+index))
			if test.mutateInput != nil {
				test.mutateInput(&tokenInput)
			}
			issued := mustSignToken(t, now, tokenInput)
			insertDeviceBinding(t, ctx, pool, actorID, tokenInput.DeviceBindingID, DeviceStatusActive, "verified")
			if err := insertIssuedStepUpChallenge(ctx, pool, issuedChallengeFixture{
				ChallengeID:       tokenInput.ChallengeID,
				ActorID:           actorID,
				DeviceBindingID:   tokenInput.DeviceBindingID,
				RiskDecisionID:    integrationUUID(runID, int64(730+index)),
				SessionID:         tokenInput.SessionID,
				ActionKey:         tokenInput.ActionKey,
				Capability:        tokenInput.Capability,
				TargetID:          actorID,
				TargetHash:        tokenInput.TargetHash,
				NonceHash:         tokenInput.NonceHash,
				RegistryVersion:   tokenInput.RegistryVersion,
				CreatedAt:         createdAt,
				ExpiresAt:         now.Add(120 * time.Second),
				ProofVerifiedAt:   tokenInput.ProofVerifiedAt,
				TenantID:          tokenInput.TenantID,
				ProofMethod:       string(ProofMethodOTP),
				ChallengeNonceVer: ChallengeNonceVersion,
			}); err != nil {
				t.Fatalf("insert issued step-up challenge: %v", err)
			}
			if err := insertIssuedStepUpToken(ctx, pool, hasher, issued.Claims.JTI, issuedTokenFixture{
				ChallengeID:     tokenInput.ChallengeID,
				ActionKey:       tokenInput.ActionKey,
				Capability:      tokenInput.Capability,
				RegistryVersion: tokenInput.RegistryVersion,
				SessionID:       tokenInput.SessionID,
				DeviceBindingID: tokenInput.DeviceBindingID,
				TenantID:        tokenInput.TenantID,
				TargetHash:      tokenInput.TargetHash,
				NonceHash:       tokenInput.NonceHash,
				IssuedAt:        issued.Claims.IssuedAt,
				ExpiresAt:       tokenInput.ExpiresAt,
			}); err != nil {
				t.Fatalf("insert issued step-up token: %v", err)
			}
			if test.mutateRows != nil {
				test.mutateRows(ctx, pool, tokenInput.ChallengeID, tokenInput.DeviceBindingID)
			}

			eventID := integrationUUID(runID, int64(750+index))
			verifier := NewPostgresStepUpProofVerifier(pool, tokenTestVerifier(now), audit.NewPostgresWriter(pool))
			verifier.ReferenceHasher = hasher
			verifier.Now = func() time.Time { return now }
			verifier.NewEventID = func() string { return eventID }
			request := StepUpProofRequest{
				ActorID:         actorID,
				ActionKey:       tokenInput.ActionKey,
				Capability:      tokenInput.Capability,
				TargetActorID:   actorID,
				TargetType:      "actor",
				TargetID:        actorID,
				TargetHash:      tokenInput.TargetHash,
				TenantID:        tokenInput.TenantID,
				SessionID:       tokenInput.SessionID,
				DeviceBindingID: tokenInput.DeviceBindingID,
				StepUpToken:     issued.Compact,
				RequestID:       integrationUUID(runID, int64(770+index)),
			}
			if test.mutateRequest != nil {
				test.mutateRequest(&request)
			}

			decision, err := verifier.VerifyStepUpProof(ctx, request)
			if err != nil {
				t.Fatalf("VerifyStepUpProof returned error: %v", err)
			}
			if decision.Allowed || decision.Code != test.wantCode {
				t.Fatalf("decision = %#v, want denied %s", decision, test.wantCode)
			}
			wantChallengeStatus := firstNonEmpty(test.wantChallengeStatus, ChallengeStatusTokenIssued)
			wantTokenStatus := firstNonEmpty(test.wantTokenStatus, StepUpTokenStatusIssued)
			assertStepUpTokenConsumptionState(t, ctx, pool, tokenInput.ChallengeID, eventID, wantChallengeStatus, wantTokenStatus, 0)
		})
	}
}

type issuedChallengeFixture struct {
	ChallengeID       string
	ActorID           string
	DeviceBindingID   string
	RiskDecisionID    string
	SessionID         string
	ActionKey         string
	Capability        string
	TargetID          string
	TargetHash        string
	NonceHash         string
	RegistryVersion   int
	CreatedAt         time.Time
	ExpiresAt         time.Time
	ProofVerifiedAt   time.Time
	TenantID          string
	ProofMethod       string
	ChallengeNonceVer string
}

func insertIssuedStepUpChallenge(ctx context.Context, pool db.Beginner, fixture issuedChallengeFixture) error {
	return db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  fixture.TenantID,
		RequestID: storeTestRequest,
		ActorID:   "customer:" + fixture.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_step_up_challenge (
			  id, action_key, capability, registry_version, tenant_id, actor_id,
			  session_id, device_binding_id, target_type, target_id, target_hash,
			  risk_decision_id, challenge_nonce_hash, nonce_version, proof_method,
			  status, created_at, expires_at, proof_verified_at, proof_attempt_count
			)
			VALUES ($1::uuid, $2, $3, $4, $5::uuid, $6::uuid,
			  $7, $8::uuid, 'actor', $9, $10,
			  $11::uuid, $12, $13, $14,
			  'token_issued', $15, $16, $17, 0)
		`, fixture.ChallengeID, fixture.ActionKey, fixture.Capability, fixture.RegistryVersion, fixture.TenantID, fixture.ActorID,
			fixture.SessionID, fixture.DeviceBindingID, fixture.TargetID, fixture.TargetHash,
			fixture.RiskDecisionID, fixture.NonceHash, fixture.ChallengeNonceVer, fixture.ProofMethod,
			fixture.CreatedAt, fixture.ExpiresAt, fixture.ProofVerifiedAt)
		return err
	})
}

type issuedTokenFixture struct {
	ChallengeID     string
	ActionKey       string
	Capability      string
	RegistryVersion int
	SessionID       string
	DeviceBindingID string
	TenantID        string
	TargetHash      string
	NonceHash       string
	IssuedAt        time.Time
	ExpiresAt       time.Time
}

func insertIssuedStepUpToken(ctx context.Context, pool db.Beginner, hasher ReferenceHasher, jti string, fixture issuedTokenFixture) error {
	jtiHash, err := digestBytesFromReference(hasher.reference("step_up_token_jti", jti))
	if err != nil {
		return err
	}
	return db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  fixture.TenantID,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_step_up_token (
			  jti_hash, challenge_id, action_key, capability, registry_version,
			  session_id, device_binding_id, tenant_id, target_hash,
			  challenge_nonce_hash, status, issued_at, expires_at
			)
			VALUES ($1, $2::uuid, $3, $4, $5, $6, $7::uuid, $8::uuid, $9, $10, 'issued', $11, $12)
		`, jtiHash, fixture.ChallengeID, fixture.ActionKey, fixture.Capability, fixture.RegistryVersion,
			fixture.SessionID, fixture.DeviceBindingID, fixture.TenantID, fixture.TargetHash,
			fixture.NonceHash, fixture.IssuedAt, fixture.ExpiresAt)
		return err
	})
}

func insertIssuedPlatformCaseStepUpProof(t *testing.T, ctx context.Context, pool db.Beginner, fixture issuedChallengeFixture, caseID string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "step_up.platform_case_proof_fixture",
		RequestID: storeTestRequest,
		ActorID:   "platform-member:" + fixture.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_step_up_challenge (
			  id, action_key, capability, registry_version, tenant_id, actor_id,
			  session_id, device_binding_id, target_type, target_id, target_hash,
			  case_id, risk_decision_id, challenge_nonce_hash, nonce_version, proof_method,
			  status, created_at, expires_at, proof_verified_at, proof_attempt_count
			)
			VALUES ($1::uuid, $2, $3, $4, NULL, $5::uuid,
			  $6, $7::uuid, 'platform_case', $8, $9,
			  $10::uuid, $11::uuid, $12, $13, $14,
			  'token_issued', $15, $16, $17, 0)
		`, fixture.ChallengeID, fixture.ActionKey, fixture.Capability, fixture.RegistryVersion, fixture.ActorID,
			fixture.SessionID, fixture.DeviceBindingID, fixture.TargetID, fixture.TargetHash,
			caseID, fixture.RiskDecisionID, fixture.NonceHash, fixture.ChallengeNonceVer, fixture.ProofMethod,
			fixture.CreatedAt, fixture.ExpiresAt, fixture.ProofVerifiedAt)
		return err
	})
	if err != nil {
		t.Fatalf("insert issued platform case step-up proof: %v", err)
	}
}

func insertIssuedPlatformStepUpToken(t *testing.T, ctx context.Context, pool db.Beginner, hasher ReferenceHasher, jti string, fixture issuedTokenFixture) {
	t.Helper()
	jtiHash, err := digestBytesFromReference(hasher.reference("step_up_token_jti", jti))
	if err != nil {
		t.Fatalf("compute token jti hash: %v", err)
	}
	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "step_up.platform_token_fixture",
		RequestID: storeTestRequest,
		ActorID:   "service:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_step_up_token (
			  jti_hash, challenge_id, action_key, capability, registry_version,
			  session_id, device_binding_id, tenant_id, target_hash,
			  challenge_nonce_hash, status, issued_at, expires_at
			)
			VALUES ($1, $2::uuid, $3, $4, $5, $6, $7::uuid, NULL, $8, $9, 'issued', $10, $11)
		`, jtiHash, fixture.ChallengeID, fixture.ActionKey, fixture.Capability, fixture.RegistryVersion,
			fixture.SessionID, fixture.DeviceBindingID, fixture.TargetHash,
			fixture.NonceHash, fixture.IssuedAt, fixture.ExpiresAt)
		return err
	})
	if err != nil {
		t.Fatalf("insert issued platform step-up token: %v", err)
	}
}

func disableStepUpActionForTest(t *testing.T, ctx context.Context, pool db.Beginner, actionKey string, actorID string, disabledAt time.Time) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "step_up.registry_disable_fixture",
		RequestID: storeTestRequest,
		ActorID:   "platform-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE auth_step_up_action
			SET enabled = false,
			    enforcement_mode = 'disabled',
			    disabled_at = $2,
			    disabled_reason = 'support_recovery_consume_regression',
			    disabled_by_actor_id = $3::uuid
			WHERE action_key = $1
		`, actionKey, disabledAt, actorID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("step-up action %s not found", actionKey)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("disable step-up action %s: %v", actionKey, err)
	}
}

func updateStepUpProofNonceHashForTest(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, nonceHash string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE auth_step_up_challenge SET challenge_nonce_hash = $2 WHERE id = $1::uuid", challengeID, nonceHash); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE auth_step_up_token SET challenge_nonce_hash = $2 WHERE challenge_id = $1::uuid", challengeID, nonceHash)
		return err
	})
	if err != nil {
		t.Fatalf("update nonce hash fixture: %v", err)
	}
}

func updateStepUpTokenRegistryVersionForTest(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, registryVersion int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE auth_step_up_token SET registry_version = $2 WHERE challenge_id = $1::uuid", challengeID, registryVersion)
		return err
	})
	if err != nil {
		t.Fatalf("update token registry version fixture: %v", err)
	}
}

func updateStepUpProofRegistryVersionForTest(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, registryVersion int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE auth_step_up_challenge SET registry_version = $2 WHERE id = $1::uuid", challengeID, registryVersion); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE auth_step_up_token SET registry_version = $2 WHERE challenge_id = $1::uuid", challengeID, registryVersion)
		return err
	})
	if err != nil {
		t.Fatalf("update proof registry version fixture: %v", err)
	}
}

func updateStepUpTokenTargetHashForTest(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, targetHash string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE auth_step_up_token SET target_hash = $2 WHERE challenge_id = $1::uuid", challengeID, targetHash)
		return err
	})
	if err != nil {
		t.Fatalf("update token target hash fixture: %v", err)
	}
}

func updateStepUpProofSessionForTest(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, sessionID string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE auth_step_up_challenge SET session_id = $2 WHERE id = $1::uuid", challengeID, sessionID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE auth_step_up_token SET session_id = $2 WHERE challenge_id = $1::uuid", challengeID, sessionID)
		return err
	})
	if err != nil {
		t.Fatalf("update proof session fixture: %v", err)
	}
}

func updateStepUpProofDeviceStatusForTest(t *testing.T, ctx context.Context, pool db.Beginner, deviceID string, status string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.step_up.device_status.fixture",
		RequestID: storeTestRequest,
		ActorID:   "service:auth-step-up-test",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE auth_device_binding SET status = $2 WHERE id = $1::uuid", deviceID, status)
		return err
	})
	if err != nil {
		t.Fatalf("update device status fixture: %v", err)
	}
}

func expireStepUpProofTokenRowsForTest(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, expiresAt time.Time) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE auth_step_up_challenge SET expires_at = $2 WHERE id = $1::uuid", challengeID, expiresAt); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE auth_step_up_token SET issued_at = $2, expires_at = $3 WHERE challenge_id = $1::uuid", challengeID, expiresAt.Add(-120*time.Second), expiresAt)
		return err
	})
	if err != nil {
		t.Fatalf("expire token consume fixture: %v", err)
	}
}

func updateStepUpTokenStatusForTest(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, status string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE auth_step_up_token SET status = $2 WHERE challenge_id = $1::uuid", challengeID, status)
		return err
	})
	if err != nil {
		t.Fatalf("update token status fixture: %v", err)
	}
}

func integrationZapnaSessionID(runID int64, index int) string {
	return fmt.Sprintf("zs_%08x-%08x-%08x-%08x",
		uint32(runID),
		uint32(runID>>32),
		uint32(0x70000000)+uint32(index),
		uint32(0x80000000)+uint32(index),
	)
}

func assertChallengeConsumptionState(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, eventID string, wantStatus string, wantEventCount int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, "SELECT status FROM auth_step_up_challenge WHERE id = $1", challengeID).Scan(&status); err != nil {
			return err
		}
		if status != wantStatus {
			t.Fatalf("challenge status = %s, want %s", status, wantStatus)
		}
		var eventCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", eventID).Scan(&eventCount); err != nil {
			return err
		}
		if eventCount != wantEventCount {
			t.Fatalf("consumption security events = %d, want %d", eventCount, wantEventCount)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert challenge consumption state: %v", err)
	}
}

func assertStepUpTokenConsumptionState(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, eventID string, wantChallengeStatus string, wantTokenStatus string, wantEventCount int) {
	t.Helper()
	assertChallengeConsumptionState(t, ctx, pool, challengeID, eventID, wantChallengeStatus, wantEventCount)
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "customer:step-up-proof-test",
	}, func(ctx context.Context, tx db.Tx) error {
		var tokenCount int
		var tokenStatus string
		if err := tx.QueryRow(ctx, "SELECT count(*), COALESCE(max(status), '') FROM auth_step_up_token WHERE challenge_id = $1", challengeID).Scan(&tokenCount, &tokenStatus); err != nil {
			return err
		}
		if wantTokenStatus == "" {
			if tokenCount != 0 {
				t.Fatalf("token rows = %d, want 0", tokenCount)
			}
			return nil
		}
		if tokenCount != 1 || tokenStatus != wantTokenStatus {
			t.Fatalf("token rows/status = %d/%s, want 1/%s", tokenCount, tokenStatus, wantTokenStatus)
		}
		var consumedAtCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_step_up_token WHERE challenge_id = $1 AND consumed_at IS NOT NULL AND consuming_request_id IS NOT NULL", challengeID).Scan(&consumedAtCount); err != nil {
			return err
		}
		if wantTokenStatus == StepUpTokenStatusConsumed && consumedAtCount != 1 {
			t.Fatalf("consumed token metadata rows = %d, want 1", consumedAtCount)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert token consumption state: %v", err)
	}
}

func assertPlatformStepUpTokenConsumptionState(t *testing.T, ctx context.Context, pool db.Beginner, challengeID string, eventID string, actorID string, wantChallengeStatus string, wantTokenStatus string, wantEventCount int, wantReasonCode string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "step_up.platform_assert",
		RequestID: storeTestRequest,
		ActorID:   "platform-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var challengeStatus string
		if err := tx.QueryRow(ctx, "SELECT status FROM auth_step_up_challenge WHERE id = $1", challengeID).Scan(&challengeStatus); err != nil {
			return err
		}
		if challengeStatus != wantChallengeStatus {
			t.Fatalf("challenge status = %s, want %s", challengeStatus, wantChallengeStatus)
		}
		var tokenCount int
		var tokenStatus string
		if err := tx.QueryRow(ctx, "SELECT count(*), COALESCE(max(status), '') FROM auth_step_up_token WHERE challenge_id = $1", challengeID).Scan(&tokenCount, &tokenStatus); err != nil {
			return err
		}
		if tokenCount != 1 || tokenStatus != wantTokenStatus {
			t.Fatalf("token rows/status = %d/%s, want 1/%s", tokenCount, tokenStatus, wantTokenStatus)
		}
		var eventCount int
		var reasonCode string
		if err := tx.QueryRow(ctx, "SELECT count(*), COALESCE(max(reason_code), '') FROM auth_security_event WHERE event_id = $1", eventID).Scan(&eventCount, &reasonCode); err != nil {
			return err
		}
		if eventCount != wantEventCount || reasonCode != wantReasonCode {
			t.Fatalf("security events/reason = %d/%s, want %d/%s", eventCount, reasonCode, wantEventCount, wantReasonCode)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("assert platform token consumption state: %v", err)
	}
}
