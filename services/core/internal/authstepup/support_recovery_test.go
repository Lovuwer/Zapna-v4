package authstepup

import (
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/observability"
)

func TestSupportRecoveryRiskUnlockValidationAllowsOnlySafeLowering(t *testing.T) {
	request := SupportRecoveryRiskUnlockRequest{
		CaseID:         "11111111-1111-4111-8111-111111111111",
		RiskStateAfter: PhoneRiskStateClear,
		ReasonCode:     "none",
		EvidenceRefs:   []string{"case-evidence:review-001"},
	}

	if err := ValidateSupportRecoveryRiskUnlockRequest(request); err != nil {
		t.Fatalf("ValidateSupportRecoveryRiskUnlockRequest returned error: %v", err)
	}

	for _, riskState := range []PhoneRiskState{
		PhoneRiskStateRecentPort,
		PhoneRiskStateRecycledSuspected,
		PhoneRiskStateBlocklisted,
		PhoneRiskStateDPDPPhoneLock,
		PhoneRiskStateDenied,
		PhoneRiskStateProviderUnknown,
		PhoneRiskStateSupportReview,
	} {
		invalid := request
		invalid.RiskStateAfter = riskState
		if err := ValidateSupportRecoveryRiskUnlockRequest(invalid); err == nil {
			t.Fatalf("risk_state_after %q was accepted; support recovery may only lower to clear/manual_monitoring", riskState)
		}
	}
}

func TestSupportRecoveryRiskUnlockValidationRejectsRawEvidenceMaterial(t *testing.T) {
	request := SupportRecoveryRiskUnlockRequest{
		CaseID:         "11111111-1111-4111-8111-111111111111",
		RiskStateAfter: PhoneRiskStateManualMonitoring,
		ReasonCode:     "manual_monitoring",
		EvidenceRefs:   []string{"call-note:+919876543210"},
	}

	err := ValidateSupportRecoveryRiskUnlockRequest(request)
	if err == nil {
		t.Fatalf("raw phone evidence reference was accepted")
	}
	if !strings.Contains(err.Error(), "evidence_refs") {
		t.Fatalf("validation error = %v, want evidence_refs context", err)
	}
}

func TestSupportRecoveryCasePreconditionsRequireApprovedDistinctUnexpiredCase(t *testing.T) {
	now := time.Date(2026, 6, 30, 9, 0, 0, 0, time.UTC)
	base := SupportRecoveryCase{
		CaseID:           "11111111-1111-4111-8111-111111111111",
		PhoneHMAC:        testSupportRecoveryDigest(1),
		TargetActorID:    "22222222-2222-4222-8222-222222222222",
		RequesterActorID: "33333333-3333-4333-8333-333333333333",
		ApproverActorID:  "44444444-4444-4444-8444-444444444444",
		RiskStateBefore:  PhoneRiskStateSupportReview,
		RiskStateAfter:   PhoneRiskStateClear,
		Status:           SupportRecoveryStatusApproved,
		EvidenceRefs:     []string{"case-evidence:review-001"},
		CreatedAt:        now.Add(-time.Hour),
		ExpiresAt:        now.Add(time.Hour),
		ApprovedAt:       now.Add(-30 * time.Minute),
	}

	for _, tc := range []struct {
		name   string
		mutate func(*SupportRecoveryCase)
	}{
		{name: "unapproved", mutate: func(c *SupportRecoveryCase) { c.Status = SupportRecoveryStatusPendingSecondApproval }},
		{name: "same approver", mutate: func(c *SupportRecoveryCase) { c.ApproverActorID = c.RequesterActorID }},
		{name: "expired", mutate: func(c *SupportRecoveryCase) { c.ExpiresAt = now.Add(-time.Second) }},
		{name: "locked source", mutate: func(c *SupportRecoveryCase) { c.RiskStateBefore = PhoneRiskStateBlocklisted }},
		{name: "unsupported target", mutate: func(c *SupportRecoveryCase) { c.RiskStateAfter = PhoneRiskStateRecentPort }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := base
			tc.mutate(&candidate)

			decision := candidate.ApprovedRiskUnlockDecision(now, base.RequesterActorID, base.RiskStateAfter)
			if decision.Allowed || decision.Code != CodeSupportRecoveryNotApproved {
				t.Fatalf("decision = %#v, want support recovery denial", decision)
			}
		})
	}

	decision := base.ApprovedRiskUnlockDecision(now, base.RequesterActorID, base.RiskStateAfter)
	if !decision.Allowed {
		t.Fatalf("approved case decision = %#v, want allow", decision)
	}
}

func TestSupportRecoveryProblemPreservesTwoPersonCodes(t *testing.T) {
	for _, code := range []string{CodeTwoPersonRequired, CodeTwoPersonSameActorDenied} {
		decision := denyAuthorization(code, DenialReasonTwoPersonRequired, string(EventAuthStepUpDenied), nil)
		err := supportRecoveryProblemFromDecision(decision)
		if problem := SessionProblemFromError(err); problem.Code != code {
			t.Fatalf("problem code = %s, want %s", problem.Code, code)
		}
	}
	permissionErr := supportRecoveryProblemFromDecision(denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, nil))
	if problem := SessionProblemFromError(permissionErr); problem.Code != CodeSupportRecoveryNotApproved {
		t.Fatalf("permission problem code = %s, want %s", problem.Code, CodeSupportRecoveryNotApproved)
	}
}

func TestSupportRecoveryTwoPersonViolationRecordsAlertableMetric(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	now := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	approval := TwoPersonApproval{
		RequestID:        "11111111-1111-4111-8111-111111111111",
		ActionKey:        StepUpActionSupportRecoveryRiskUnlock,
		TargetHash:       "v1:targetpepper:aaaaaaaa",
		CaseID:           "22222222-2222-4222-8222-222222222222",
		RequesterActorID: "33333333-3333-4333-8333-333333333333",
		ApproverActorID:  "33333333-3333-4333-8333-333333333333",
		Status:           TwoPersonApprovalStatusApproved,
		ApprovedAt:       now,
	}
	supportCase := SupportRecoveryCase{
		CaseID:           approval.CaseID,
		RequesterActorID: approval.RequesterActorID,
		ApproverActorID:  approval.ApproverActorID,
	}

	reason := supportRecoveryTwoPersonViolationReason(supportCase, approval, approval.RequesterActorID)
	if reason != "same_actor_denied" {
		t.Fatalf("violation reason = %s, want same_actor_denied", reason)
	}
	recordSupportRecoveryTwoPersonViolation(reason)

	for _, sample := range observability.AuthMetricSamples() {
		if sample.Name == "auth_support_recovery_two_person_violation_total" &&
			sample.Labels["reason_code"] == "same_actor_denied" &&
			sample.Count == 1 {
			return
		}
	}
	t.Fatalf("support recovery violation metric missing: %#v", observability.AuthMetricSamples())
}

func testSupportRecoveryDigest(seed byte) []byte {
	digest := make([]byte, 32)
	for i := range digest {
		digest[i] = seed
	}
	return digest
}
