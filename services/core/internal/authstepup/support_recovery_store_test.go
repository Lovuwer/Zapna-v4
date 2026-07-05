package authstepup

import (
	"context"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

func TestSupportRecoveryStoreFailsClosedWithoutTwoPersonApproval(t *testing.T) {
	store := &PostgresSupportRecoveryStore{
		TwoPerson: fakeSupportRecoveryTwoPersonStore{
			approval: TwoPersonApproval{},
			decision: twoPersonRequiredDecision("approval_missing"),
		},
		Now: func() time.Time { return time.Date(2026, 6, 30, 9, 0, 0, 0, time.UTC) },
	}

	_, err := store.RiskUnlock(context.Background(), SupportRecoveryRiskUnlockMutation{
		AuthContext:        supportRecoveryStoreAuthContext(),
		CaseID:             "11111111-1111-4111-8111-111111111111",
		RiskStateAfter:     PhoneRiskStateClear,
		ReasonCode:         "none",
		EvidenceRefs:       []string{"case-evidence:review-001"},
		RequestID:          "55555555-5555-4555-8555-555555555555",
		ExpectedTargetHash: "v1:support-recovery-target",
	})

	if problem := SessionProblemFromError(err); problem.Code != CodeTwoPersonRequired {
		t.Fatalf("problem = %#v, err=%v, want two-person required", problem, err)
	}
}

func TestSupportRecoveryStoreMapsAuditFailureToAuditUnavailable(t *testing.T) {
	store := &PostgresSupportRecoveryStore{
		TwoPerson: fakeSupportRecoveryTwoPersonStore{
			approval:   supportRecoveryApprovedTwoPersonApproval(),
			decision:   allowAuthorization(string(EventAuthTwoPersonApproved), nil),
			consumeErr: audit.ErrAuditWriteFailed,
		},
		Now: func() time.Time { return time.Date(2026, 6, 30, 9, 0, 0, 0, time.UTC) },
	}

	_, err := store.RiskUnlock(context.Background(), SupportRecoveryRiskUnlockMutation{
		AuthContext:        supportRecoveryStoreAuthContext(),
		CaseID:             "11111111-1111-4111-8111-111111111111",
		RiskStateAfter:     PhoneRiskStateClear,
		ReasonCode:         "none",
		EvidenceRefs:       []string{"case-evidence:review-001"},
		RequestID:          "55555555-5555-4555-8555-555555555555",
		ExpectedTargetHash: "v1:support-recovery-target",
	})

	if problem := SessionProblemFromError(err); problem.Code != CodeAuditUnavailable {
		t.Fatalf("problem = %#v, err=%v, want audit unavailable", problem, err)
	}
}

func TestSupportRecoveryRollbackRestoreDecision(t *testing.T) {
	tests := []struct {
		name string
		risk PhoneRisk
		c    SupportRecoveryCase
		want bool
	}{
		{
			name: "restores unchanged support recovery state",
			risk: PhoneRisk{State: PhoneRiskStateClear, Source: PhoneRiskSourceSupportRecovery},
			c:    SupportRecoveryCase{RiskStateAfter: PhoneRiskStateClear},
			want: true,
		},
		{
			name: "restores support recovery source even if target state moved",
			risk: PhoneRisk{State: PhoneRiskStateManualMonitoring, Source: PhoneRiskSourceSupportRecovery},
			c:    SupportRecoveryCase{RiskStateAfter: PhoneRiskStateClear},
			want: true,
		},
		{
			name: "skips externally owned stricter state",
			risk: PhoneRisk{State: PhoneRiskStateManualMonitoring, Source: PhoneRiskSourceManual},
			c:    SupportRecoveryCase{RiskStateAfter: PhoneRiskStateClear},
			want: false,
		},
		{
			name: "skips locked state",
			risk: PhoneRisk{State: PhoneRiskStateDPDPPhoneLock, Source: PhoneRiskSourceSupportRecovery},
			c:    SupportRecoveryCase{RiskStateAfter: PhoneRiskStateClear},
			want: false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := supportRecoveryRollbackCanRestore(test.risk, test.c); got != test.want {
				t.Fatalf("supportRecoveryRollbackCanRestore() = %v, want %v", got, test.want)
			}
		})
	}
}

func supportRecoveryStoreAuthContext() AuthContext {
	now := time.Date(2026, 6, 30, 8, 55, 0, 0, time.UTC)
	return AuthContext{
		ActorID:         "33333333-3333-4333-8333-333333333333",
		ActorType:       ActorTypePlatformMember,
		SessionID:       "session-1",
		DeviceBindingID: "66666666-6666-4666-8666-666666666666",
		AssuranceLevel:  AssuranceLevel2,
		Capabilities: CapabilitySnapshot{
			ActorID:      "33333333-3333-4333-8333-333333333333",
			ActorType:    ActorTypePlatformMember,
			CaseID:       "11111111-1111-4111-8111-111111111111",
			Capabilities: []string{CapabilitySupportAuthRecoveryRiskUnlock},
			LoadedAt:     now,
			ExpiresAt:    now.Add(10 * time.Minute),
		},
	}
}

func supportRecoveryApprovedTwoPersonApproval() TwoPersonApproval {
	return TwoPersonApproval{
		RequestID:                "77777777-7777-4777-8777-777777777777",
		ActionKey:                StepUpActionSupportRecoveryRiskUnlock,
		TargetHash:               "v1:support-recovery-target",
		CaseID:                   "11111111-1111-4111-8111-111111111111",
		RequesterActorID:         "33333333-3333-4333-8333-333333333333",
		RequesterSessionID:       "session-1",
		RequesterDeviceBindingID: "66666666-6666-4666-8666-666666666666",
		ApproverActorID:          "44444444-4444-4444-8444-444444444444",
		Status:                   TwoPersonApprovalStatusApproved,
		CreatedAt:                time.Date(2026, 6, 30, 8, 50, 0, 0, time.UTC),
		ExpiresAt:                time.Date(2026, 6, 30, 9, 5, 0, 0, time.UTC),
		ApprovedAt:               time.Date(2026, 6, 30, 8, 58, 0, 0, time.UTC),
	}
}

type fakeSupportRecoveryTwoPersonStore struct {
	approval   TwoPersonApproval
	decision   AuthorizationDecision
	consumeErr error
	consumed   bool
}

func (f fakeSupportRecoveryTwoPersonStore) RequireApprovedTwoPersonApproval(context.Context, TwoPersonApprovalLookupRequest) (TwoPersonApproval, AuthorizationDecision, error) {
	return f.approval, f.decision, nil
}

func (f fakeSupportRecoveryTwoPersonStore) ConsumeApprovedTwoPersonApproval(context.Context, TwoPersonApprovalConsumeRequest, TwoPersonApprovalMutation) (AuthorizationDecision, error) {
	if f.consumeErr != nil {
		return f.decision, f.consumeErr
	}
	return f.decision, nil
}
