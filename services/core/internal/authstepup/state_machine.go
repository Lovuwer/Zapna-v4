package authstepup

import (
	"errors"
	"time"
)

type AuthStateMachine string

const (
	StateMachineProofSendDecision    AuthStateMachine = "proof_send_decision"
	StateMachineKratosAdapterContext AuthStateMachine = "kratos_adapter_context"
	StateMachineStepUpChallengeToken AuthStateMachine = "step_up_challenge_token"
	StateMachineTwoPersonApproval    AuthStateMachine = "two_person_approval"
	StateMachineSupportRecoveryCase  AuthStateMachine = "support_recovery_case"
)

var (
	ErrInvalidStateTransition     = errors.New("authstepup invalid state transition")
	ErrStateTransitionGuardFailed = errors.New("authstepup state transition guard failed")
)

type StateTransitionGuardData struct {
	ProviderAvailable bool
	AuditWritten      bool

	ChallengeCreatedAt time.Time
	ChallengeExpiresAt time.Time
	ProofVerifiedAt    time.Time
	NonceMatches       bool

	RequesterActorID         string
	RequesterSessionID       string
	RequesterDeviceBindingID string
	ApproverActorID          string
	ApproverSessionID        string
	ApproverDeviceBindingID  string
	StaffStrongProofVerified bool

	CaseStatus              string
	StepUpProofVerified     bool
	TwoPersonApprovalStatus string
}

func CanStateTransition(machine AuthStateMachine, from string, to string) bool {
	allowed, ok := allowedTransitions(machine)[from]
	if !ok {
		return false
	}
	for _, candidate := range allowed {
		if candidate == to {
			return true
		}
	}
	return false
}

func ValidateStateTransition(machine AuthStateMachine, from string, to string, guard StateTransitionGuardData) error {
	if !CanStateTransition(machine, from, to) {
		return ErrInvalidStateTransition
	}
	if !transitionGuardAllows(machine, from, to, guard) {
		return ErrStateTransitionGuardFailed
	}
	return nil
}

func allowedTransitions(machine AuthStateMachine) map[string][]string {
	switch machine {
	case StateMachineProofSendDecision:
		return map[string][]string{
			string(ProofSendStatusCreated):             {string(ProofSendStatusQueued), string(ProofSendStatusSuppressed), string(ProofSendStatusRiskDenied), string(ProofSendStatusProviderUnavailable)},
			string(ProofSendStatusQueued):              {string(ProofSendStatusSent), string(ProofSendStatusProviderUnavailable)},
			string(ProofSendStatusSent):                {string(ProofSendStatusFlowCompleted), string(ProofSendStatusExpired)},
			string(ProofSendStatusSuppressed):          {string(ProofSendStatusExpired)},
			string(ProofSendStatusRiskDenied):          nil,
			string(ProofSendStatusProviderUnavailable): nil,
			string(ProofSendStatusFlowCompleted):       nil,
			string(ProofSendStatusExpired):             nil,
		}
	case StateMachineKratosAdapterContext:
		return map[string][]string{
			"unverified":      {"active", "denied"},
			"active":          {"reauth_required", "risk_locked", "revoked", "expired"},
			"reauth_required": {"active", "denied"},
			"risk_locked":     {"active", "revoked"},
			"revoked":         nil,
			"expired":         nil,
			"denied":          nil,
		}
	case StateMachineStepUpChallengeToken:
		return map[string][]string{
			ChallengeStatusCreated:       {ChallengeStatusProofPending, ChallengeStatusDenied, ChallengeStatusExpired},
			ChallengeStatusProofPending:  {ChallengeStatusProofVerified, ChallengeStatusDenied, ChallengeStatusExpired},
			ChallengeStatusProofVerified: {ChallengeStatusTokenIssued, ChallengeStatusExpired},
			ChallengeStatusTokenIssued:   {ChallengeStatusConsumed, ChallengeStatusExpired, StepUpTokenStatusRevoked},
			ChallengeStatusConsumed:      nil,
			ChallengeStatusDenied:        nil,
			ChallengeStatusExpired:       nil,
			StepUpTokenStatusRevoked:     nil,
		}
	case StateMachineTwoPersonApproval:
		return map[string][]string{
			TwoPersonApprovalStatusRequested:       {TwoPersonApprovalStatusPendingApproval, TwoPersonApprovalStatusCancelled, TwoPersonApprovalStatusExpired},
			TwoPersonApprovalStatusPendingApproval: {TwoPersonApprovalStatusApproved, TwoPersonApprovalStatusRejected, TwoPersonApprovalStatusExpired},
			TwoPersonApprovalStatusApproved:        {TwoPersonApprovalStatusExecuted, TwoPersonApprovalStatusCancelled, TwoPersonApprovalStatusExpired},
			TwoPersonApprovalStatusExecuted:        nil,
			TwoPersonApprovalStatusRejected:        nil,
			TwoPersonApprovalStatusCancelled:       nil,
			TwoPersonApprovalStatusExpired:         nil,
		}
	case StateMachineSupportRecoveryCase:
		return map[string][]string{
			SupportRecoveryStatusOpened:                {SupportRecoveryStatusAwaitingEvidence, SupportRecoveryStatusDenied, SupportRecoveryStatusExpired},
			SupportRecoveryStatusAwaitingEvidence:      {SupportRecoveryStatusPendingSecondApproval, SupportRecoveryStatusDenied, SupportRecoveryStatusExpired},
			SupportRecoveryStatusPendingSecondApproval: {SupportRecoveryStatusApproved, SupportRecoveryStatusDenied, SupportRecoveryStatusExpired},
			SupportRecoveryStatusApproved:              {SupportRecoveryStatusExecuted, SupportRecoveryStatusRolledBack, SupportRecoveryStatusExpired},
			SupportRecoveryStatusExecuted:              {SupportRecoveryStatusRolledBack},
			SupportRecoveryStatusDenied:                nil,
			SupportRecoveryStatusRolledBack:            nil,
			SupportRecoveryStatusExpired:               nil,
		}
	default:
		return map[string][]string{}
	}
}

func transitionGuardAllows(machine AuthStateMachine, from string, to string, guard StateTransitionGuardData) bool {
	switch machine {
	case StateMachineProofSendDecision:
		return proofSendTransitionGuardAllows(from, to, guard)
	case StateMachineKratosAdapterContext:
		return adapterContextTransitionGuardAllows(from, to, guard)
	case StateMachineStepUpChallengeToken:
		return stepUpTransitionGuardAllows(from, to, guard)
	case StateMachineTwoPersonApproval:
		return twoPersonTransitionGuardAllows(from, to, guard)
	case StateMachineSupportRecoveryCase:
		return supportRecoveryTransitionGuardAllows(from, to, guard)
	default:
		return true
	}
}

func adapterContextTransitionGuardAllows(from string, to string, guard StateTransitionGuardData) bool {
	switch {
	case from == "unverified" && (to == "active" || to == "denied"):
		return guard.AuditWritten
	case from == "active" && (to == "reauth_required" || to == "risk_locked" || to == "revoked" || to == "expired"):
		return guard.AuditWritten
	case from == "reauth_required" && (to == "active" || to == "denied"):
		return guard.AuditWritten
	case from == "risk_locked" && (to == "active" || to == "revoked"):
		return guard.AuditWritten
	default:
		return true
	}
}

func proofSendTransitionGuardAllows(from string, to string, guard StateTransitionGuardData) bool {
	if from == string(ProofSendStatusQueued) && to == string(ProofSendStatusSent) {
		return guard.ProviderAvailable
	}
	return true
}

func stepUpTransitionGuardAllows(from string, to string, guard StateTransitionGuardData) bool {
	if from == ChallengeStatusProofPending && to == ChallengeStatusProofVerified {
		return proofFreshForChallenge(guard) && guard.NonceMatches
	}
	if from == ChallengeStatusProofVerified && to == ChallengeStatusTokenIssued {
		return guard.AuditWritten
	}
	if from == ChallengeStatusTokenIssued && to == ChallengeStatusConsumed {
		return guard.AuditWritten
	}
	return true
}

func proofFreshForChallenge(guard StateTransitionGuardData) bool {
	if guard.ChallengeCreatedAt.IsZero() || guard.ChallengeExpiresAt.IsZero() || guard.ProofVerifiedAt.IsZero() {
		return false
	}
	return !guard.ProofVerifiedAt.Before(guard.ChallengeCreatedAt) && !guard.ProofVerifiedAt.After(guard.ChallengeExpiresAt)
}

func twoPersonTransitionGuardAllows(from string, to string, guard StateTransitionGuardData) bool {
	if from == TwoPersonApprovalStatusPendingApproval && to == TwoPersonApprovalStatusApproved {
		return distinctNonEmpty(guard.RequesterActorID, guard.ApproverActorID) &&
			distinctNonEmpty(guard.RequesterSessionID, guard.ApproverSessionID) &&
			distinctNonEmpty(guard.RequesterDeviceBindingID, guard.ApproverDeviceBindingID) &&
			guard.StaffStrongProofVerified &&
			guard.AuditWritten
	}
	if from == TwoPersonApprovalStatusApproved && to == TwoPersonApprovalStatusExecuted {
		return guard.AuditWritten
	}
	return true
}

func supportRecoveryTransitionGuardAllows(from string, to string, guard StateTransitionGuardData) bool {
	if from == SupportRecoveryStatusPendingSecondApproval && to == SupportRecoveryStatusApproved {
		return distinctNonEmpty(guard.RequesterActorID, guard.ApproverActorID) &&
			guard.StaffStrongProofVerified &&
			guard.AuditWritten
	}
	if from == SupportRecoveryStatusApproved && to == SupportRecoveryStatusExecuted {
		return guard.CaseStatus == SupportRecoveryStatusApproved &&
			guard.StepUpProofVerified &&
			guard.TwoPersonApprovalStatus == TwoPersonApprovalStatusApproved &&
			guard.AuditWritten
	}
	if from == SupportRecoveryStatusExecuted && to == SupportRecoveryStatusRolledBack {
		return guard.AuditWritten
	}
	return true
}

func distinctNonEmpty(left string, right string) bool {
	return left != "" && right != "" && left != right
}
