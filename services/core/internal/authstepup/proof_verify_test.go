package authstepup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

func TestProofVerifyIssuesDurableNonceBoundTokenAfterFreshProof(t *testing.T) {
	service, store := newChallengeTestService(t)
	now := service.Now()
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: now.Add(time.Second),
		},
	}
	service.TokenStore = store
	signedAfterStore := false
	service.TokenSigner = observingTokenSigner{delegate: tokenTestSigner(now), store: store, signedAfterStore: &signedAfterStore}
	service.ReferenceHasher = mustReferenceHasher(t)
	service.NewTokenJTI = func() string { return "token-jti-proof-verify-001" }

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	service.Now = func() time.Time { return now.Add(2 * time.Second) }
	service.TokenSigner = observingTokenSigner{delegate: tokenTestSigner(service.Now()), store: store, signedAfterStore: &signedAfterStore}
	request := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)

	response, err := service.VerifyStepUpChallenge(context.Background(), request)
	if err != nil {
		t.Fatalf("VerifyStepUpChallenge returned error: %v", err)
	}
	if response.StepUpToken == "" || !strings.Contains(response.StepUpToken, ".") {
		t.Fatalf("response token = %q, want compact JWT", response.StepUpToken)
	}
	if !signedAfterStore {
		t.Fatalf("token was signed before durable token store write")
	}
	if response.ActionKey != StepUpActionPaymentMethodRemove || response.TokenClaims.Audience != StepUpTokenAudience {
		t.Fatalf("response = %#v", response)
	}
	if response.TokenClaims.NonceHash != store.records[0].ChallengeNonceHash || response.TokenClaims.TargetHash != store.records[0].TargetHash {
		t.Fatalf("token public claims do not match challenge row: %#v vs %#v", response.TokenClaims, store.records[0])
	}
	if len(store.tokenIssues) != 1 {
		t.Fatalf("token issues = %d, want 1", len(store.tokenIssues))
	}
	issue := store.tokenIssues[0]
	if issue.Status != StepUpTokenStatusIssued || len(issue.JTIHash) == 0 {
		t.Fatalf("token issue = %#v, want issued with hashed jti", issue)
	}
	if issue.ChallengeNonceHash != store.records[0].ChallengeNonceHash || issue.TargetHash != store.records[0].TargetHash {
		t.Fatalf("token issue is not challenge-bound: %#v", issue)
	}
	if store.records[0].Status != ChallengeStatusTokenIssued || store.records[0].ProofVerifiedAt.IsZero() {
		t.Fatalf("challenge row status/proof = %s/%s", store.records[0].Status, store.records[0].ProofVerifiedAt)
	}
	serialized, _ := json.Marshal(struct {
		Records []StepUpChallengeRecord
		Tokens  []StepUpTokenIssueRecord
		Events  []audit.SecurityEvent
	}{Records: store.records, Tokens: store.tokenIssues, Events: store.events})
	for _, raw := range []string{request.ChallengeNonce, request.ProofEvidenceRef, "token-jti-proof-verify-001"} {
		if strings.Contains(string(serialized), raw) {
			t.Fatalf("raw proof material leaked into durable token/audit records: %q in %s", raw, serialized)
		}
	}
	if len(store.completions) != 2 || store.completions[1].Scope != DefaultStepUpProofVerifyIdempotencyScope {
		t.Fatalf("idempotency completions = %#v", store.completions)
	}
	if strings.Contains(string(store.completions[1].Body), response.StepUpToken) {
		t.Fatalf("raw step-up token persisted in idempotency completion: %s", store.completions[1].Body)
	}
	if strings.Contains(string(store.completions[1].Body), "step_up_token") {
		t.Fatalf("idempotency completion persisted token response field: %s", store.completions[1].Body)
	}
	replay, err := service.VerifyStepUpChallenge(context.Background(), request)
	if err != nil {
		t.Fatalf("replay VerifyStepUpChallenge returned error: %v", err)
	}
	if !replay.Replayed || replay.StepUpToken == "" {
		t.Fatalf("replay response = %#v, want replayed token response", replay)
	}
	if replay.StepUpToken != response.StepUpToken {
		t.Fatalf("replay token changed:\nfirst=%s\nreplay=%s", response.StepUpToken, replay.StepUpToken)
	}
}

func TestProofVerifyAtomicallyCompletesSingleReplayResponse(t *testing.T) {
	TestProofVerifyIssuesDurableNonceBoundTokenAfterFreshProof(t)
}

func TestProofVerifyAmbiguousCommitReturnsNoTokenAndRetryReplaysCommittedDescriptor(t *testing.T) {
	service, store := newChallengeTestService(t)
	now := service.Now()
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: now.Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = tokenTestSigner(now.Add(2 * time.Second))
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	service.Now = func() time.Time { return now.Add(2 * time.Second) }
	store.errAfterCommit = errors.New("commit result ambiguous")
	request := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)

	first, err := service.VerifyStepUpChallenge(context.Background(), request)
	if err == nil {
		t.Fatalf("expected ambiguous commit error")
	}
	if first.StepUpToken != "" {
		t.Fatalf("ambiguous commit returned token %q", first.StepUpToken)
	}
	if len(store.tokenIssues) != 1 {
		t.Fatalf("committed token issues = %d, want 1", len(store.tokenIssues))
	}

	store.errAfterCommit = nil
	replay, err := service.VerifyStepUpChallenge(context.Background(), request)
	if err != nil {
		t.Fatalf("retry after ambiguous commit: %v", err)
	}
	if !replay.Replayed || replay.StepUpToken == "" {
		t.Fatalf("retry response = %#v, want committed semantic replay", replay)
	}
	if len(store.tokenIssues) != 1 {
		t.Fatalf("retry duplicated token issue: %d", len(store.tokenIssues))
	}
}

func TestProofVerifyStoreFailureReturnsNoSignedToken(t *testing.T) {
	service, store := newChallengeTestService(t)
	now := service.Now()
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: now.Add(time.Second),
		},
	}
	service.TokenStore = store
	signed := false
	service.TokenSigner = observingTokenSigner{
		delegate: tokenTestSigner(now.Add(2 * time.Second)),
		signed:   &signed,
	}
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	service.Now = func() time.Time { return now.Add(2 * time.Second) }
	store.errAfterFinalizer = errors.New("transaction completion failed")

	response, err := service.VerifyStepUpChallenge(context.Background(), baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce))
	if err == nil {
		t.Fatalf("expected store failure")
	}
	if !signed {
		t.Fatalf("store failure did not exercise post-sign rollback path")
	}
	if response.StepUpToken != "" {
		t.Fatalf("store failure returned token %q", response.StepUpToken)
	}
	if len(store.tokenIssues) != 0 {
		t.Fatalf("store failure persisted token issues: %#v", store.tokenIssues)
	}
	for _, completion := range store.completions {
		if completion.Scope == DefaultStepUpProofVerifyIdempotencyScope && completion.Status == http.StatusOK {
			t.Fatalf("store failure persisted successful completion: %#v", completion)
		}
	}
}

func TestProofVerifyReplayAfterRestartAndKeyRotationPreservesCanonicalClaims(t *testing.T) {
	service, store := newChallengeTestService(t)
	now := service.Now()
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: now.Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = tokenTestSigner(now.Add(2 * time.Second))
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	service.Now = func() time.Time { return now.Add(2 * time.Second) }
	request := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)
	first, err := service.VerifyStepUpChallenge(context.Background(), request)
	if err != nil {
		t.Fatalf("first VerifyStepUpChallenge: %v", err)
	}

	service.TokenSigner = tokenTestSignerWithKey(now.Add(2*time.Second), "kid-rotated", "v2-026-step-up-token-rotated-test-key")
	replay, err := service.VerifyStepUpChallenge(context.Background(), request)
	if err != nil {
		t.Fatalf("rotated replay VerifyStepUpChallenge: %v", err)
	}
	if !replay.Replayed || replay.StepUpToken == "" || replay.StepUpToken == first.StepUpToken {
		t.Fatalf("rotated replay = %#v, want new compact token with semantic replay", replay)
	}
	firstClaims, err := DecodeStepUpTokenDiagnostics(first.StepUpToken)
	if err != nil {
		t.Fatalf("decode first token: %v", err)
	}
	replayClaims, err := DecodeStepUpTokenDiagnostics(replay.StepUpToken)
	if err != nil {
		t.Fatalf("decode replay token: %v", err)
	}
	if firstClaims.Claims != replayClaims.Claims {
		t.Fatalf("rotated replay claims changed:\nfirst=%#v\nreplay=%#v", firstClaims.Claims, replayClaims.Claims)
	}
	if got := tokenHeader(t, replay.StepUpToken)["kid"]; got != "kid-rotated" {
		t.Fatalf("rotated replay kid = %v, want kid-rotated", got)
	}
	for _, completion := range store.completions {
		if strings.Contains(string(completion.Body), first.StepUpToken) || strings.Contains(string(completion.Body), replay.StepUpToken) {
			t.Fatalf("completion persisted compact token: %s", completion.Body)
		}
	}
}

func TestProofVerifySignerFailureDoesNotLeaveReplayableSuccess(t *testing.T) {
	service, store := newChallengeTestService(t)
	now := service.Now()
	signErr := errors.New("token signer unavailable")
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: now.Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = failingTokenSigner{err: signErr}
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	request := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)

	_, err = service.VerifyStepUpChallenge(context.Background(), request)
	if err == nil {
		t.Fatalf("expected signer failure")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeProviderUnavailableFailClosed {
		t.Fatalf("problem code = %s, want %s", problem.Code, CodeProviderUnavailableFailClosed)
	}
	for _, completion := range store.completions {
		if completion.Scope == DefaultStepUpProofVerifyIdempotencyScope && completion.Status == http.StatusOK {
			t.Fatalf("signer failure persisted successful proof verify completion: %#v", completion)
		}
	}

	service.TokenSigner = tokenTestSigner(now)
	replay, err := service.VerifyStepUpChallenge(context.Background(), request)
	if err == nil {
		t.Fatalf("replay after signer recovery returned token response: %#v", replay)
	}
	if replay.StepUpToken != "" {
		t.Fatalf("replay after signer recovery minted token %q", replay.StepUpToken)
	}
}

func TestProofVerifyDeniesBaseSessionOnlyProof(t *testing.T) {
	service, _ := newChallengeTestService(t)
	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodPassword,
			CompletedAt: service.Now().Add(-time.Hour),
		},
	}
	request := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)
	request.ProofMethod = string(ProofMethodPassword)

	_, err = service.VerifyStepUpChallenge(context.Background(), request)
	if err == nil {
		t.Fatalf("expected stale base-session proof error")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeStepUpFreshProofRequired {
		t.Fatalf("problem code = %s, want %s", problem.Code, CodeStepUpFreshProofRequired)
	}
}

func TestProofVerifyDeniesNonceMismatch(t *testing.T) {
	service, store := newChallengeTestService(t)
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: service.Now().Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = tokenTestSigner(service.Now())
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	request := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)
	request.ChallengeNonce = "BBBBBBBBBBBBBBBBBBBBBB"

	_, err = service.VerifyStepUpChallenge(context.Background(), request)
	if err == nil {
		t.Fatalf("expected nonce mismatch error")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeStepUpNonceMismatch {
		t.Fatalf("problem code = %s, want %s", problem.Code, CodeStepUpNonceMismatch)
	}
	if len(store.tokenIssues) != 0 {
		t.Fatalf("nonce mismatch issued tokens: %#v", store.tokenIssues)
	}
}

func TestProofVerifyRejectsMalformedAuditFieldsBeforeDenialPersistence(t *testing.T) {
	service, store := newChallengeTestService(t)
	request := baseProofVerifyRequest("Bearer raw-provider-token", "AAAAAAAAAAAAAAAAAAAAAA")
	request.ProofMethod = "provider-payload:opaque-raw-proof"
	request.Path = DefaultStepUpChallengePath + "/" + request.ChallengeID + "/verify"
	request.Body = []byte(`{"proof_method":"provider-payload:opaque-raw-proof","proof_evidence_ref":"opaque","challenge_nonce":"AAAAAAAAAAAAAAAAAAAAAA"}`)

	_, err := service.VerifyStepUpChallenge(context.Background(), request)

	if err == nil {
		t.Fatalf("expected malformed proof verify request to fail")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != "request.validation_failed" {
		t.Fatalf("problem code = %s, want request.validation_failed", problem.Code)
	}
	if len(store.events) != 0 || len(store.completions) != 0 {
		t.Fatalf("malformed request reached audit/idempotency events=%#v completions=%#v", store.events, store.completions)
	}
}

func TestStepUpChallengeRequestFromVerifyCarriesDeviceBindingProof(t *testing.T) {
	request := stepUpChallengeRequestFromVerify(StepUpChallengeVerifyRequest{
		ChallengeID:        "aaaaaaaa-aaaa-4aaa-8aaa-000000000001",
		DeviceBindingProof: "v1:device-binding:opaque",
	})
	if request.DeviceBindingProof != "v1:device-binding:opaque" {
		t.Fatal("device binding proof was not carried into verification authentication")
	}
}

func TestProofVerifyDenialAuditCarriesLoadedChallengeSafeContext(t *testing.T) {
	service, store := newChallengeTestService(t)
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: service.Now().Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = tokenTestSigner(service.Now())
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	request := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)
	request.ChallengeNonce = "BBBBBBBBBBBBBBBBBBBBBB"

	_, err = service.VerifyStepUpChallenge(context.Background(), request)

	if err == nil {
		t.Fatalf("expected nonce mismatch denial")
	}
	if len(store.events) != 2 {
		t.Fatalf("events = %#v, want creation plus denial", store.events)
	}
	payload := store.events[1].Payload
	for field, want := range map[string]any{
		"challenge_id":      createResponse.ChallengeID,
		"action_key":        StepUpActionPaymentMethodRemove,
		"nonce_hash_prefix": nonceHashPrefix(store.records[0].ChallengeNonceHash),
		"proof_method":      string(ProofMethodOTP),
		"outcome":           "denied",
	} {
		if got := payload[field]; got != want {
			t.Fatalf("denial payload[%s] = %#v, want %#v in %#v", field, got, want, payload)
		}
	}
}

func TestProofVerifyDeniesDisabledActionBeforeTokenIssue(t *testing.T) {
	service, store := newChallengeTestService(t)
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: service.Now().Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = tokenTestSigner(service.Now())
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	disabled := defaultChallengeAction()
	disabled.Enabled = false
	disabled.EnforcementMode = EnforcementModeDisabled
	disabled.DisabledAt = service.Now()
	disabled.DisabledReason = "risk_policy_disabled"
	disabled.DisabledByActorID = challengeTestActorID
	service.Registry = fakeChallengeRegistry{action: disabled, decision: registryDisabledDecision(disabled.ActionKey, disabled.EnforcementMode)}

	_, err = service.VerifyStepUpChallenge(context.Background(), baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce))
	if err == nil {
		t.Fatalf("expected disabled action error")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeStepUpActionDisabled {
		t.Fatalf("problem code = %s, want %s", problem.Code, CodeStepUpActionDisabled)
	}
	if len(store.tokenIssues) != 0 {
		t.Fatalf("disabled action issued tokens: %#v", store.tokenIssues)
	}
}

func TestProofVerifyDeniesPolicyMethodMismatch(t *testing.T) {
	service, store := newChallengeTestService(t)
	staffAction := defaultChallengeAction()
	staffAction.AllowedActorTypes = []ActorType{ActorTypeTenantMember}
	staffAction.ProofPolicy = ProofPolicyStaffTOTPOrWebAuthn
	staffAction.Capability = "tenant.member.manage"
	service.Registry = fakeChallengeRegistry{action: staffAction, decision: allowAuthorization(AuditEventProtectedActionAllowed, nil)}
	service.Authenticator = fakeChallengeAuthenticator{result: StepUpChallengeAuthResult{
		Context: AuthContext{
			ActorID:         challengeTestActorID,
			ActorType:       ActorTypeTenantMember,
			TenantID:        challengeTestTenantID,
			SessionID:       challengeTestSession,
			DeviceBindingID: challengeTestDeviceID,
			AssuranceLevel:  AssuranceLevel1,
			Capabilities: CapabilitySnapshot{
				ActorID:      challengeTestActorID,
				ActorType:    ActorTypeTenantMember,
				TenantID:     challengeTestTenantID,
				Capabilities: []string{staffAction.Capability},
				Version:      "test",
			},
		},
		Evidence: KratosEvidence{
			RawKratosSessionID: "kratos-session-1",
			AssuranceLevel:     AssuranceLevel1,
			AuthenticatedAt:    service.Now(),
			ExpiresAt:          service.Now().Add(time.Hour),
			ActiveMethods:      []ProofMethod{ProofMethodOTP},
			SessionState:       SessionStateActive,
			IdentityState:      IdentityStateActive,
		},
		Decision: allowAuthorization(AuditEventIdentityAdapterValidated, nil),
	}}
	service.TargetLoader = ptrTargetLoader(NewTargetLoader(TargetSources{
		Resources: fakeResourceTargetSource{resource: ResourceTarget{
			TargetType:   "payment_method",
			TargetID:     challengeTestPMID,
			TenantID:     challengeTestTenantID,
			OwnerActorID: challengeTestActorID,
			Exists:       true,
		}},
		Capabilities: fakeTargetCapabilitySource{capabilities: []string{staffAction.Capability}},
	}))
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: service.Now().Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = tokenTestSigner(service.Now())
	service.ReferenceHasher = mustReferenceHasher(t)

	createRequest := baseChallengeRequest()
	createRequest.IdempotencyKey = "idem-step-up-staff-create-001"
	createResponse, err := service.CreateStepUpChallenge(context.Background(), createRequest)
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	verifyRequest := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)
	verifyRequest.IdempotencyKey = "idem-step-up-staff-verify-001"
	verifyRequest.ProofMethod = string(ProofMethodOTP)

	_, err = service.VerifyStepUpChallenge(context.Background(), verifyRequest)
	if err == nil {
		t.Fatalf("expected proof method mismatch error")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeStepUpProofInvalid {
		t.Fatalf("problem code = %s, want %s", problem.Code, CodeStepUpProofInvalid)
	}
	if len(store.tokenIssues) != 0 {
		t.Fatalf("method mismatch issued tokens: %#v", store.tokenIssues)
	}
}

func TestProofVerifyRechecksRiskBeforeTokenIssue(t *testing.T) {
	service, store := newChallengeTestService(t)
	now := service.Now()
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: now.Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = tokenTestSigner(now)
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	service.RiskChecker = fakeChallengeRiskChecker{
		decision: StepUpChallengeRiskDecision{
			Allowed:        false,
			Code:           CodeSIMSwapRisk,
			ReasonCode:     "sim_swap_risk",
			RiskDecisionID: challengeTestRiskID,
			RiskLevel:      "high",
		},
	}

	_, err = service.VerifyStepUpChallenge(context.Background(), baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce))
	if err == nil {
		t.Fatalf("expected risk denial before token issue")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeSIMSwapRisk {
		t.Fatalf("problem code = %s, want %s", problem.Code, CodeSIMSwapRisk)
	}
	if len(store.tokenIssues) != 0 {
		t.Fatalf("risk denial issued tokens: %#v", store.tokenIssues)
	}
}

func TestProofVerifyFailsClosedWhenRiskRecheckProviderUnavailable(t *testing.T) {
	service, store := newChallengeTestService(t)
	now := service.Now()
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    true,
			Method:      ProofMethodOTP,
			CompletedAt: now.Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = tokenTestSigner(now)
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	service.RiskChecker = fakeChallengeRiskChecker{err: errors.New("risk provider unavailable")}

	_, err = service.VerifyStepUpChallenge(context.Background(), baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce))
	if err == nil {
		t.Fatalf("expected risk provider fail-closed error")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeProviderUnavailableFailClosed {
		t.Fatalf("problem code = %s, want %s", problem.Code, CodeProviderUnavailableFailClosed)
	}
	if len(store.tokenIssues) != 0 {
		t.Fatalf("risk provider outage issued tokens: %#v", store.tokenIssues)
	}
}

func TestProofVerifyCurrentSessionEvidenceVerifierRequiresBoundAdapterReference(t *testing.T) {
	now := time.Now().UTC()
	request := StepUpProofEvidenceRequest{
		ChallengeID:        "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ActorID:            challengeTestActorID,
		TenantID:           challengeTestTenantID,
		SessionID:          challengeTestSession,
		DeviceBindingID:    challengeTestDeviceID,
		ProofMethod:        ProofMethodOTP,
		ProofEvidenceRef:   "wrong-proof-ref",
		ChallengeCreatedAt: now.Add(-time.Second),
		ChallengeExpiresAt: now.Add(time.Minute),
		CurrentEvidence: KratosEvidence{
			AuthenticatedAt: now,
			ActiveMethods:   []ProofMethod{ProofMethodOTP},
		},
	}
	result, err := (CurrentSessionProofEvidenceVerifier{}).VerifyStepUpProofEvidence(context.Background(), request)
	if err != nil {
		t.Fatalf("VerifyStepUpProofEvidence: %v", err)
	}
	if result.Verified {
		t.Fatalf("wrong proof ref verified: %#v", result)
	}

	request.ProofEvidenceRef = CurrentSessionProofEvidenceRef(request)
	result, err = (CurrentSessionProofEvidenceVerifier{}).VerifyStepUpProofEvidence(context.Background(), request)
	if err != nil {
		t.Fatalf("VerifyStepUpProofEvidence bound ref: %v", err)
	}
	if !result.Verified {
		t.Fatalf("bound proof ref was not verified: %#v", result)
	}
}

func TestProofVerifyCountsFailedProofAttemptsAndBlocksAfterBudget(t *testing.T) {
	service, store := newChallengeTestService(t)
	now := service.Now()
	service.ProofEvidenceVerifier = fakeStepUpProofEvidenceVerifier{
		result: StepUpProofEvidenceResult{
			Verified:    false,
			Code:        CodeStepUpProofInvalid,
			Method:      ProofMethodOTP,
			CompletedAt: now.Add(time.Second),
		},
	}
	service.TokenStore = store
	service.TokenSigner = tokenTestSigner(now)
	service.ReferenceHasher = mustReferenceHasher(t)

	createResponse, err := service.CreateStepUpChallenge(context.Background(), baseChallengeRequest())
	if err != nil {
		t.Fatalf("CreateStepUpChallenge: %v", err)
	}
	for attempt := 1; attempt <= 5; attempt++ {
		request := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)
		request.IdempotencyKey = "idem-step-up-verify-fail-" + fixedWidthNumber(attempt)
		request.RequestID = "44444444-4444-4444-8444-" + fixedWidthNumber(attempt)
		_, err := service.VerifyStepUpChallenge(context.Background(), request)
		if err == nil {
			t.Fatalf("attempt %d unexpectedly verified", attempt)
		}
		if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeStepUpProofInvalid {
			t.Fatalf("attempt %d problem code = %s, want %s", attempt, problem.Code, CodeStepUpProofInvalid)
		}
		if store.records[0].ProofAttemptCount != attempt {
			t.Fatalf("attempt count after attempt %d = %d, want %d", attempt, store.records[0].ProofAttemptCount, attempt)
		}
	}
	blocked := baseProofVerifyRequest(createResponse.ChallengeID, createResponse.Nonce)
	blocked.IdempotencyKey = "idem-step-up-verify-fail-blocked"
	blocked.RequestID = "44444444-4444-4444-8444-999999999999"
	_, err = service.VerifyStepUpChallenge(context.Background(), blocked)
	if err == nil {
		t.Fatalf("expected exhausted proof attempt budget to deny")
	}
	if problem := StepUpChallengeProblemFromError(err); problem.Code != CodeStepUpProofInvalid {
		t.Fatalf("blocked problem code = %s, want %s", problem.Code, CodeStepUpProofInvalid)
	}
	if store.records[0].ProofAttemptCount != 5 {
		t.Fatalf("blocked attempt count = %d, want capped at 5", store.records[0].ProofAttemptCount)
	}
	if len(store.tokenIssues) != 0 {
		t.Fatalf("failed proof attempts issued tokens: %#v", store.tokenIssues)
	}
}

func baseProofVerifyRequest(challengeID string, nonce string) StepUpChallengeVerifyRequest {
	return StepUpChallengeVerifyRequest{
		ChallengeID:        challengeID,
		ProofMethod:        string(ProofMethodOTP),
		ProofEvidenceRef:   "kratos-proof-ref-001",
		ChallengeNonce:     nonce,
		Method:             "POST",
		Path:               DefaultStepUpChallengePath + "/" + challengeID + "/verify",
		Body:               []byte(`{"proof_method":"otp","proof_evidence_ref":"kratos-proof-ref-001","challenge_nonce":"` + nonce + `"}`),
		RequestID:          challengeTestRequest,
		CorrelationID:      "corr-step-up",
		ClientOperationID:  "op-step-up",
		IdempotencyKey:     "idem-step-up-verify-001",
		RawSessionEvidence: "Bearer kratos-session",
	}
}

type fakeStepUpProofEvidenceVerifier struct {
	result StepUpProofEvidenceResult
	err    error
	last   StepUpProofEvidenceRequest
}

func (f fakeStepUpProofEvidenceVerifier) VerifyStepUpProofEvidence(_ context.Context, request StepUpProofEvidenceRequest) (StepUpProofEvidenceResult, error) {
	f.last = request
	if f.err != nil {
		return StepUpProofEvidenceResult{}, f.err
	}
	return f.result, nil
}

type observingTokenSigner struct {
	delegate         StepUpTokenSigner
	store            *fakeChallengeStore
	signedAfterStore *bool
	signed           *bool
}

func (s observingTokenSigner) Sign(ctx context.Context, input StepUpTokenIssueInput) (SignedStepUpToken, error) {
	if s.signedAfterStore != nil && s.store != nil && len(s.store.tokenIssues) > 0 {
		*s.signedAfterStore = true
	}
	return s.delegate.Sign(ctx, input)
}

func (s observingTokenSigner) SignTransactionBound(ctx context.Context, input StepUpTokenIssueInput, jtiHash []byte, proof stepUpTokenRowStagingProof) (SignedStepUpToken, error) {
	if s.signed != nil {
		*s.signed = true
	}
	if s.signedAfterStore != nil && proof.present() {
		*s.signedAfterStore = true
	}
	return s.delegate.SignTransactionBound(ctx, input, jtiHash, proof)
}

type failingTokenSigner struct {
	err error
}

func (s failingTokenSigner) Sign(context.Context, StepUpTokenIssueInput) (SignedStepUpToken, error) {
	if s.err != nil {
		return SignedStepUpToken{}, s.err
	}
	return SignedStepUpToken{}, errors.New("token signer unavailable")
}

func (s failingTokenSigner) SignTransactionBound(context.Context, StepUpTokenIssueInput, []byte, stepUpTokenRowStagingProof) (SignedStepUpToken, error) {
	if s.err != nil {
		return SignedStepUpToken{}, s.err
	}
	return SignedStepUpToken{}, errors.New("token signer unavailable")
}

func mustReferenceHasher(t *testing.T) ReferenceHasher {
	t.Helper()
	hasher, err := NewReferenceHasher([]byte("reference-hasher-key-for-step-up-tests-32"))
	if err != nil {
		t.Fatalf("NewReferenceHasher: %v", err)
	}
	return hasher
}
