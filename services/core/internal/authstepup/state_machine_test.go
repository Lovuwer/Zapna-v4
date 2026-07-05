package authstepup

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestStateMachineAllowsOnlyV2026SpecTransitions(t *testing.T) {
	matrices := map[AuthStateMachine]map[string][]string{
		StateMachineProofSendDecision: {
			string(ProofSendStatusCreated):             {string(ProofSendStatusQueued), string(ProofSendStatusSuppressed), string(ProofSendStatusRiskDenied), string(ProofSendStatusProviderUnavailable)},
			string(ProofSendStatusQueued):              {string(ProofSendStatusSent), string(ProofSendStatusProviderUnavailable)},
			string(ProofSendStatusSent):                {string(ProofSendStatusFlowCompleted), string(ProofSendStatusExpired)},
			string(ProofSendStatusSuppressed):          {string(ProofSendStatusExpired)},
			string(ProofSendStatusRiskDenied):          nil,
			string(ProofSendStatusProviderUnavailable): nil,
			string(ProofSendStatusFlowCompleted):       nil,
			string(ProofSendStatusExpired):             nil,
		},
		StateMachineKratosAdapterContext: {
			"unverified":      {"active", "denied"},
			"active":          {"reauth_required", "risk_locked", "revoked", "expired"},
			"reauth_required": {"active", "denied"},
			"risk_locked":     {"active", "revoked"},
			"revoked":         nil,
			"expired":         nil,
			"denied":          nil,
		},
		StateMachineStepUpChallengeToken: {
			ChallengeStatusCreated:       {ChallengeStatusProofPending, ChallengeStatusDenied, ChallengeStatusExpired},
			ChallengeStatusProofPending:  {ChallengeStatusProofVerified, ChallengeStatusDenied, ChallengeStatusExpired},
			ChallengeStatusProofVerified: {ChallengeStatusTokenIssued, ChallengeStatusExpired},
			ChallengeStatusTokenIssued:   {ChallengeStatusConsumed, ChallengeStatusExpired, StepUpTokenStatusRevoked},
			ChallengeStatusConsumed:      nil,
			ChallengeStatusDenied:        nil,
			ChallengeStatusExpired:       nil,
			StepUpTokenStatusRevoked:     nil,
		},
		StateMachineTwoPersonApproval: {
			TwoPersonApprovalStatusRequested:       {TwoPersonApprovalStatusPendingApproval, TwoPersonApprovalStatusCancelled, TwoPersonApprovalStatusExpired},
			TwoPersonApprovalStatusPendingApproval: {TwoPersonApprovalStatusApproved, TwoPersonApprovalStatusRejected, TwoPersonApprovalStatusExpired},
			TwoPersonApprovalStatusApproved:        {TwoPersonApprovalStatusExecuted, TwoPersonApprovalStatusCancelled, TwoPersonApprovalStatusExpired},
			TwoPersonApprovalStatusExecuted:        nil,
			TwoPersonApprovalStatusRejected:        nil,
			TwoPersonApprovalStatusCancelled:       nil,
			TwoPersonApprovalStatusExpired:         nil,
		},
		StateMachineSupportRecoveryCase: {
			SupportRecoveryStatusOpened:                {SupportRecoveryStatusAwaitingEvidence, SupportRecoveryStatusDenied, SupportRecoveryStatusExpired},
			SupportRecoveryStatusAwaitingEvidence:      {SupportRecoveryStatusPendingSecondApproval, SupportRecoveryStatusDenied, SupportRecoveryStatusExpired},
			SupportRecoveryStatusPendingSecondApproval: {SupportRecoveryStatusApproved, SupportRecoveryStatusDenied, SupportRecoveryStatusExpired},
			SupportRecoveryStatusApproved:              {SupportRecoveryStatusExecuted, SupportRecoveryStatusRolledBack, SupportRecoveryStatusExpired},
			SupportRecoveryStatusExecuted:              {SupportRecoveryStatusRolledBack},
			SupportRecoveryStatusDenied:                nil,
			SupportRecoveryStatusRolledBack:            nil,
			SupportRecoveryStatusExpired:               nil,
		},
	}

	for machine, matrix := range matrices {
		allStates := make([]string, 0, len(matrix))
		for state := range matrix {
			allStates = append(allStates, state)
		}
		for from, allowed := range matrix {
			for _, to := range allStates {
				want := containsState(allowed, to)
				if got := CanStateTransition(machine, from, to); got != want {
					t.Fatalf("%s %s -> %s allowed = %t, want %t", machine, from, to, got, want)
				}
			}
		}
	}
}

func TestStateMachineRejectsTerminalTransitionsAndUnknownStates(t *testing.T) {
	for _, tc := range []struct {
		name    string
		machine AuthStateMachine
		from    string
		to      string
	}{
		{"proof terminal", StateMachineProofSendDecision, string(ProofSendStatusFlowCompleted), string(ProofSendStatusQueued)},
		{"adapter terminal", StateMachineKratosAdapterContext, "denied", "active"},
		{"token terminal", StateMachineStepUpChallengeToken, ChallengeStatusConsumed, ChallengeStatusTokenIssued},
		{"two person terminal", StateMachineTwoPersonApproval, TwoPersonApprovalStatusExecuted, TwoPersonApprovalStatusApproved},
		{"support terminal", StateMachineSupportRecoveryCase, SupportRecoveryStatusRolledBack, SupportRecoveryStatusExecuted},
		{"unknown state", StateMachineSupportRecoveryCase, "bogus", SupportRecoveryStatusOpened},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateStateTransition(tc.machine, tc.from, tc.to, StateTransitionGuardData{})
			if !errors.Is(err, ErrInvalidStateTransition) {
				t.Fatalf("ValidateStateTransition error = %v, want ErrInvalidStateTransition", err)
			}
		})
	}
}

func TestStateTransitionGuardsEnforceFreshProofNonceProviderAndAuditRequirements(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	freshProof := StateTransitionGuardData{
		ChallengeCreatedAt: now.Add(-time.Minute),
		ChallengeExpiresAt: now.Add(time.Minute),
		ProofVerifiedAt:    now,
		NonceMatches:       true,
	}
	if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusProofPending, ChallengeStatusProofVerified, freshProof); err != nil {
		t.Fatalf("fresh proof transition returned error: %v", err)
	}
	staleProof := freshProof
	staleProof.ProofVerifiedAt = now.Add(-2 * time.Minute)
	if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusProofPending, ChallengeStatusProofVerified, staleProof); !errors.Is(err, ErrStateTransitionGuardFailed) {
		t.Fatalf("stale proof error = %v, want ErrStateTransitionGuardFailed", err)
	}
	nonceMismatch := freshProof
	nonceMismatch.NonceMatches = false
	if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusProofPending, ChallengeStatusProofVerified, nonceMismatch); !errors.Is(err, ErrStateTransitionGuardFailed) {
		t.Fatalf("nonce mismatch error = %v, want ErrStateTransitionGuardFailed", err)
	}
	if err := ValidateStateTransition(StateMachineProofSendDecision, string(ProofSendStatusQueued), string(ProofSendStatusSent), StateTransitionGuardData{}); !errors.Is(err, ErrStateTransitionGuardFailed) {
		t.Fatalf("provider unavailable send error = %v, want ErrStateTransitionGuardFailed", err)
	}
	if err := ValidateStateTransition(StateMachineProofSendDecision, string(ProofSendStatusQueued), string(ProofSendStatusSent), StateTransitionGuardData{ProviderAvailable: true}); err != nil {
		t.Fatalf("provider available send returned error: %v", err)
	}
	if err := ValidateStateTransition(StateMachineKratosAdapterContext, "active", "risk_locked", StateTransitionGuardData{}); !errors.Is(err, ErrStateTransitionGuardFailed) {
		t.Fatalf("adapter context missing audit error = %v, want ErrStateTransitionGuardFailed", err)
	}
	if err := ValidateStateTransition(StateMachineKratosAdapterContext, "active", "risk_locked", StateTransitionGuardData{AuditWritten: true}); err != nil {
		t.Fatalf("adapter context audited risk lock returned error: %v", err)
	}
}

func TestStateTransitionGuardsEnforceApprovalSeparationAndSupportRecoveryCaseExecution(t *testing.T) {
	distinctApprover := StateTransitionGuardData{
		RequesterActorID:         "requester",
		RequesterSessionID:       "session-a",
		RequesterDeviceBindingID: "device-a",
		ApproverActorID:          "approver",
		ApproverSessionID:        "session-b",
		ApproverDeviceBindingID:  "device-b",
		StaffStrongProofVerified: true,
		AuditWritten:             true,
	}
	if err := ValidateStateTransition(StateMachineTwoPersonApproval, TwoPersonApprovalStatusPendingApproval, TwoPersonApprovalStatusApproved, distinctApprover); err != nil {
		t.Fatalf("distinct two-person approval returned error: %v", err)
	}
	sameActor := distinctApprover
	sameActor.ApproverActorID = sameActor.RequesterActorID
	if err := ValidateStateTransition(StateMachineTwoPersonApproval, TwoPersonApprovalStatusPendingApproval, TwoPersonApprovalStatusApproved, sameActor); !errors.Is(err, ErrStateTransitionGuardFailed) {
		t.Fatalf("same actor approval error = %v, want ErrStateTransitionGuardFailed", err)
	}
	missingAudit := distinctApprover
	missingAudit.AuditWritten = false
	if err := ValidateStateTransition(StateMachineTwoPersonApproval, TwoPersonApprovalStatusPendingApproval, TwoPersonApprovalStatusApproved, missingAudit); !errors.Is(err, ErrStateTransitionGuardFailed) {
		t.Fatalf("missing audit error = %v, want ErrStateTransitionGuardFailed", err)
	}

	executableCase := StateTransitionGuardData{
		CaseStatus:              SupportRecoveryStatusApproved,
		StepUpProofVerified:     true,
		TwoPersonApprovalStatus: TwoPersonApprovalStatusApproved,
		AuditWritten:            true,
	}
	if err := ValidateStateTransition(StateMachineSupportRecoveryCase, SupportRecoveryStatusApproved, SupportRecoveryStatusExecuted, executableCase); err != nil {
		t.Fatalf("approved support recovery execution returned error: %v", err)
	}
	executableCase.CaseStatus = SupportRecoveryStatusPendingSecondApproval
	if err := ValidateStateTransition(StateMachineSupportRecoveryCase, SupportRecoveryStatusApproved, SupportRecoveryStatusExecuted, executableCase); !errors.Is(err, ErrStateTransitionGuardFailed) {
		t.Fatalf("unapproved support recovery execution error = %v, want ErrStateTransitionGuardFailed", err)
	}
}

func TestStateMachineRuntimeStatusMutationsUseValidators(t *testing.T) {
	for _, tc := range []struct {
		name     string
		file     string
		function string
	}{
		{"OTP send decision initial write", "otp_store.go", "RecordOTPSendDecision"},
		{"OTP verified handoff", "otp_store.go", "RecordOTPVerifiedHandoff"},
		{"adapter context mutation", "adapter_context_store.go", "UpdateDeviceStatusWithSecurityEventAndIdempotency"},
		{"challenge creation", "challenge_store.go", "RecordStepUpChallengeCreation"},
		{"challenge proof denial", "challenge_store.go", "RecordStepUpProofVerifyDenial"},
		{"challenge expiry cleanup", "challenge_store.go", "lockActiveStepUpChallenge"},
		{"step-up token expiry", "step_up_proof_verifier.go", "expireStepUpProofTokenAndChallenge"},
		{"two-person active expiry", "two_person_store.go", "expireActiveTwoPersonApprovals"},
		{"two-person lookup expiry", "two_person_store.go", "markTwoPersonApprovalExpired"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := stateMutationFunctionBody(t, tc.file, tc.function)
			if !strings.Contains(body, "ValidateStateTransition(") {
				t.Fatalf("%s.%s mutates auth state without ValidateStateTransition", tc.file, tc.function)
			}
		})
	}
}

func stateMutationFunctionBody(t *testing.T, file string, function string) string {
	t.Helper()
	body, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}
	source := string(body)
	start := strings.Index(source, "func "+function)
	if start < 0 {
		methodMarker := ") " + function + "("
		methodName := strings.Index(source, methodMarker)
		if methodName < 0 {
			t.Fatalf("function %s not found in %s", function, file)
		}
		start = strings.LastIndex(source[:methodName], "\nfunc ")
		if start < 0 {
			start = 0
		} else {
			start++
		}
	}
	next := strings.Index(source[start+len("func "):], "\nfunc ")
	if next < 0 {
		return source[start:]
	}
	return source[start : start+len("func ")+next]
}

func containsState(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
