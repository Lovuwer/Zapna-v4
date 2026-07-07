package authstepup_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authstepup/testfixtures"
)

func TestNegativeMatrixCoversRequiredFailureClasses(t *testing.T) {
	required := []string{
		"base_session_only_challenge_verify",
		"stolen_session_without_proof",
		"expired_kratos_proof_evidence",
		"staff_sms_otp_for_staff_proof",
		"same_approver_actor",
		"same_approver_session",
		"same_approver_device",
		"unsupported_support_recovery_state",
		"platform_member_without_case",
		"role_string_without_capability",
		"cross_tenant_target_id",
		"token_replay",
		"nonce_mismatch",
		"target_mismatch",
		"route_mismatch",
		"action_mismatch",
		"capability_mismatch",
		"device_mismatch",
		"stale_session",
		"revoked_session",
		"disabled_registry_row",
		"expired_token",
	}
	seen := map[string]testfixtures.NegativeCase{}
	for _, row := range testfixtures.NegativeCaseRows() {
		if row.Name == "" || row.ExpectedProblemCode == "" || row.Control == "" {
			t.Fatalf("negative matrix row is incomplete: %#v", row)
		}
		seen[row.Name] = row
	}
	for _, name := range required {
		if _, ok := seen[name]; !ok {
			t.Fatalf("negative matrix missing %s", name)
		}
	}
}

func TestNegativeMatrixProtectedActionRequiresFreshProofAndExactCapability(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	authContext := testfixtures.FreshCustomerAuthContext(now)
	checks := testfixtures.ReadyProtectedActionChecks(now, authstepup.StepUpActionSessionLogoutAll, authstepup.CapabilityAuthSessionLogoutAllOwn)

	missingProof := checks
	missingProof.ProofTime = time.Time{}
	decision := authContext.EvaluateProtectedActionReadiness(missingProof)
	if decision.Allowed || decision.Code != authstepup.CodeStepUpRequired || !decision.HasMissingPrerequisite("proof") {
		t.Fatalf("missing proof decision = %#v, want step-up required proof prerequisite", decision)
	}

	roleOnly := authContext
	roleOnly.Capabilities.Capabilities = nil
	roleOnly.Capabilities.DisplayRoles = []string{authstepup.CapabilityAuthSessionLogoutAllOwn}
	decision = roleOnly.EvaluateProtectedActionReadiness(checks)
	if decision.Allowed || decision.Code != authstepup.CodePermissionDenied {
		t.Fatalf("role-only capability decision = %#v, want exact capability denial", decision)
	}
}

func TestNegativeMatrixTwoPersonSeparationDeniesSameActorSessionAndDevice(t *testing.T) {
	requester := authstepup.TwoPersonActorEvidence{
		ActorID:         testfixtures.CustomerActorID(),
		SessionID:       testfixtures.SessionID(),
		DeviceBindingID: testfixtures.DeviceBindingID(),
	}
	independent := authstepup.TwoPersonActorEvidence{
		ActorID:         testfixtures.ApproverActorID(),
		SessionID:       testfixtures.ApproverSessionID(),
		DeviceBindingID: testfixtures.ApproverDeviceBindingID(),
	}
	if decision := authstepup.ValidateTwoPersonSeparation(requester, independent); !decision.Allowed {
		t.Fatalf("independent two-person evidence denied: %#v", decision)
	}
	tests := []struct {
		name   string
		mutate func(*authstepup.TwoPersonActorEvidence)
		reason string
	}{
		{name: "actor", mutate: func(a *authstepup.TwoPersonActorEvidence) { a.ActorID = requester.ActorID }, reason: "same_actor"},
		{name: "session", mutate: func(a *authstepup.TwoPersonActorEvidence) { a.SessionID = requester.SessionID }, reason: "same_session"},
		{name: "device", mutate: func(a *authstepup.TwoPersonActorEvidence) { a.DeviceBindingID = requester.DeviceBindingID }, reason: "same_device"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			approver := independent
			test.mutate(&approver)
			decision := authstepup.ValidateTwoPersonSeparation(requester, approver)
			if decision.Allowed || decision.Code != authstepup.CodeTwoPersonSameActorDenied || decision.SafeDiff["two_person_approval"] != test.reason {
				t.Fatalf("decision = %#v, want %s", decision, test.reason)
			}
		})
	}
}

func TestNegativeMatrixSupportRecoveryRejectsUnsupportedStatesAndRawEvidence(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	base := testfixtures.ApprovedSupportRecoveryCase(now)
	tests := []struct {
		name   string
		mutate func(*authstepup.SupportRecoveryCase)
	}{
		{name: "unapproved", mutate: func(c *authstepup.SupportRecoveryCase) {
			c.Status = authstepup.SupportRecoveryStatusPendingSecondApproval
		}},
		{name: "locked source", mutate: func(c *authstepup.SupportRecoveryCase) { c.RiskStateBefore = authstepup.PhoneRiskStateBlocklisted }},
		{name: "unsupported target", mutate: func(c *authstepup.SupportRecoveryCase) { c.RiskStateAfter = authstepup.PhoneRiskStateRecentPort }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := base
			test.mutate(&c)
			decision := c.ApprovedRiskUnlockDecision(now, testfixtures.PlatformActorID(), c.RiskStateAfter)
			if decision.Allowed || decision.Code != authstepup.CodeSupportRecoveryNotApproved {
				t.Fatalf("support recovery decision = %#v, want not approved", decision)
			}
		})
	}

	request := authstepup.SupportRecoveryRiskUnlockRequest{
		CaseID:         testfixtures.SupportCaseID(),
		RiskStateAfter: authstepup.PhoneRiskStateClear,
		ReasonCode:     "none",
		EvidenceRefs:   []string{"raw evidence ref", "case://support/evidence-redacted-001"},
	}
	if err := authstepup.ValidateSupportRecoveryRiskUnlockRequest(request); err == nil || !strings.Contains(err.Error(), "opaque references") {
		t.Fatalf("raw evidence refs err = %v, want opaque-reference rejection", err)
	}
}

func TestNegativeMatrixKratosEvidenceFailsClosedForExpiredRevokedAndDowngraded(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	hasher, err := authstepup.NewReferenceHasher([]byte("v2-026-negative-matrix-hasher-32-bytes"))
	if err != nil {
		t.Fatalf("NewReferenceHasher: %v", err)
	}
	base := authstepup.KratosEvidence{
		KratosIdentityID:   "kratos-identity-v2-026",
		RawKratosSessionID: "kratos-session-v2-026",
		AssuranceLevel:     authstepup.AssuranceLevel2,
		AuthTime:           now.Add(-10 * time.Minute),
		AuthenticatedAt:    now.Add(-time.Minute),
		ExpiresAt:          now.Add(time.Minute),
		ActiveMethods:      []authstepup.ProofMethod{authstepup.ProofMethodTOTP},
		IdentityState:      authstepup.IdentityStateActive,
		SessionState:       authstepup.SessionStateActive,
	}
	tests := []struct {
		name   string
		mutate func(*authstepup.KratosEvidence)
		reason authstepup.DenialReason
	}{
		{name: "expired", mutate: func(e *authstepup.KratosEvidence) { e.ExpiresAt = now.Add(-time.Second) }, reason: authstepup.DenialReasonSessionExpired},
		{name: "revoked", mutate: func(e *authstepup.KratosEvidence) { e.SessionState = authstepup.SessionStateRevoked }, reason: authstepup.DenialReasonSessionRevoked},
		{name: "downgraded", mutate: func(e *authstepup.KratosEvidence) { e.AssuranceLevel = authstepup.AssuranceLevel1 }, reason: authstepup.DenialReasonSessionDowngraded},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			evidence := base
			test.mutate(&evidence)
			decision := authstepup.ValidateKratosEvidence(evidence, authstepup.EvidencePolicy{
				Now:                    now,
				RequiredAssuranceLevel: authstepup.AssuranceLevel2,
				ReferenceHasher:        hasher,
			})
			if decision.Allowed || decision.Code != authstepup.CodeIdentitySessionInvalid || decision.DenialReason != test.reason {
				t.Fatalf("evidence decision = %#v, want %s/%s", decision, authstepup.CodeIdentitySessionInvalid, test.reason)
			}
		})
	}
}

func TestNegativeMatrixCurrentSessionProofRejectsMismatchedAndExpiredEvidence(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	request := authstepup.StepUpProofEvidenceRequest{
		ChallengeID:        "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ActorID:            testfixtures.CustomerActorID(),
		ActorType:          authstepup.ActorTypeCustomer,
		SessionID:          testfixtures.SessionID(),
		DeviceBindingID:    testfixtures.DeviceBindingID(),
		ProofMethod:        authstepup.ProofMethodOTP,
		ChallengeCreatedAt: now.Add(-time.Minute),
		ChallengeExpiresAt: now.Add(time.Minute),
		CurrentEvidence: authstepup.KratosEvidence{
			AuthenticatedAt: now,
			ActiveMethods:   []authstepup.ProofMethod{authstepup.ProofMethodOTP},
		},
	}
	request.ProofEvidenceRef = authstepup.CurrentSessionProofEvidenceRef(request)
	expired := request
	expired.CurrentEvidence.AuthenticatedAt = now.Add(-2 * time.Minute)
	expired.ProofEvidenceRef = authstepup.CurrentSessionProofEvidenceRef(expired)

	result, err := (authstepup.CurrentSessionProofEvidenceVerifier{}).VerifyStepUpProofEvidence(context.Background(), expired)
	if err != nil {
		t.Fatalf("expired proof evidence returned error: %v", err)
	}
	if result.Verified || result.Code != authstepup.CodeStepUpFreshProofRequired {
		t.Fatalf("expired proof result = %#v, want fresh-proof-required", result)
	}

	mismatch := request
	mismatch.ProofEvidenceRef = "wrong-proof-reference"
	result, err = (authstepup.CurrentSessionProofEvidenceVerifier{}).VerifyStepUpProofEvidence(context.Background(), mismatch)
	if err != nil {
		t.Fatalf("mismatched proof evidence returned error: %v", err)
	}
	if result.Verified || result.Code != authstepup.CodeStepUpProofInvalid {
		t.Fatalf("mismatched proof result = %#v, want proof-invalid", result)
	}
}
