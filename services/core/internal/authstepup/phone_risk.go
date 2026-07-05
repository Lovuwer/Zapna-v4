package authstepup

import (
	"errors"
	"time"
)

type PhoneRiskState string

const (
	PhoneRiskStateClear             PhoneRiskState = "clear"
	PhoneRiskStateManualMonitoring  PhoneRiskState = "manual_monitoring"
	PhoneRiskStateRecentPort        PhoneRiskState = "recent_port"
	PhoneRiskStateRecycledSuspected PhoneRiskState = "recycled_suspected"
	PhoneRiskStateBlocklisted       PhoneRiskState = "blocklisted"
	PhoneRiskStateDPDPPhoneLock     PhoneRiskState = "dpdp_phone_lock"
	PhoneRiskStateProviderUnknown   PhoneRiskState = "provider_unknown"
	PhoneRiskStateSupportReview     PhoneRiskState = "support_review"
	PhoneRiskStateDenied            PhoneRiskState = "denied"
)

type PhoneRiskSource string

const (
	PhoneRiskSourceMSG91HLR            PhoneRiskSource = "msg91_hlr"
	PhoneRiskSourceManual              PhoneRiskSource = "manual"
	PhoneRiskSourceSupportRecovery     PhoneRiskSource = "support_recovery"
	PhoneRiskSourceDPDPErasurePipeline PhoneRiskSource = "dpdp_erasure_pipeline"
	PhoneRiskSourceFraudSignal         PhoneRiskSource = "fraud_signal"
	PhoneRiskSourcePhoneChange         PhoneRiskSource = "phone_change"
	PhoneRiskSourceProviderOutage      PhoneRiskSource = "provider_outage"
)

type PhoneRisk struct {
	PhoneHMAC      []byte
	State          PhoneRiskState
	Reasons        []string
	Source         PhoneRiskSource
	EffectiveUntil time.Time
	LastCheckedAt  time.Time
}

type PhoneRiskDecision struct {
	Allowed                 bool
	ProviderDispatchAllowed bool
	HighRiskProofAllowed    bool
	ReasonCode              string
	State                   PhoneRiskState
}

func ValidatePhoneRiskRecord(risk PhoneRisk) error {
	if err := validateRequiredDigest("phone_hmac", risk.PhoneHMAC); err != nil {
		return err
	}
	if !validPhoneRiskState(risk.State) {
		return errors.New("phone risk state is invalid")
	}
	for _, reason := range risk.Reasons {
		if !validAuthReasonCode(reason) {
			return errors.New("phone risk reason code is invalid")
		}
	}
	if !validPhoneRiskSource(risk.Source) {
		return errors.New("phone risk source is invalid")
	}
	if risk.LastCheckedAt.IsZero() {
		return errors.New("last_checked_at is required")
	}
	if transientPhoneRiskState(risk.State) && risk.EffectiveUntil.IsZero() {
		return errors.New("effective_until is required for temporary phone risk states")
	}
	return nil
}

func (r PhoneRisk) ApplySupportRecoveryReview(target PhoneRiskState, now time.Time) (PhoneRisk, PhoneRiskDecision) {
	if lockedPhoneRiskState(r.State) {
		return r, PhoneRiskDecision{
			ReasonCode: "locked_phone_risk_state",
			State:      r.State,
		}
	}
	if !supportRecoveryTargetAllowed(target) || !supportRecoverySourceAllowed(r.State) {
		return r, PhoneRiskDecision{
			ReasonCode: "support_recovery_not_allowed",
			State:      r.State,
		}
	}

	updated := r
	updated.State = target
	updated.Source = PhoneRiskSourceSupportRecovery
	updated.LastCheckedAt = now.UTC()
	if target == PhoneRiskStateClear {
		updated.EffectiveUntil = time.Time{}
	}
	return updated, PhoneRiskDecision{
		Allowed:                 true,
		ProviderDispatchAllowed: target == PhoneRiskStateClear,
		HighRiskProofAllowed:    target == PhoneRiskStateClear,
		State:                   target,
	}
}

func (r PhoneRisk) EvaluateForPurpose(purpose ProofPurpose, now time.Time) PhoneRiskDecision {
	state := r.State
	if state == "" {
		state = PhoneRiskStateProviderUnknown
	}
	if transientPhoneRiskState(state) && !r.EffectiveUntil.IsZero() && !now.IsZero() && !now.Before(r.EffectiveUntil) {
		state = PhoneRiskStateClear
	}

	switch state {
	case PhoneRiskStateClear:
		return PhoneRiskDecision{
			Allowed:                 true,
			ProviderDispatchAllowed: true,
			HighRiskProofAllowed:    true,
			State:                   state,
		}
	case PhoneRiskStateProviderUnknown:
		return PhoneRiskDecision{ReasonCode: "provider_unknown", State: state}
	case PhoneRiskStateBlocklisted:
		return PhoneRiskDecision{ReasonCode: "blocklisted", State: state}
	case PhoneRiskStateDPDPPhoneLock:
		return PhoneRiskDecision{ReasonCode: "dpdp_phone_lock", State: state}
	case PhoneRiskStateDenied:
		return PhoneRiskDecision{ReasonCode: "denied", State: state}
	case PhoneRiskStateManualMonitoring, PhoneRiskStateRecentPort, PhoneRiskStateRecycledSuspected, PhoneRiskStateSupportReview:
		if purpose == ProofPurposeLogin {
			return PhoneRiskDecision{
				Allowed:                 true,
				ProviderDispatchAllowed: true,
				ReasonCode:              string(state),
				State:                   state,
			}
		}
		return PhoneRiskDecision{ReasonCode: string(state), State: state}
	default:
		return PhoneRiskDecision{ReasonCode: "unknown_phone_risk", State: state}
	}
}

func lockedPhoneRiskState(state PhoneRiskState) bool {
	return state == PhoneRiskStateBlocklisted || state == PhoneRiskStateDPDPPhoneLock || state == PhoneRiskStateDenied
}

func transientPhoneRiskState(state PhoneRiskState) bool {
	return state == PhoneRiskStateManualMonitoring ||
		state == PhoneRiskStateRecentPort ||
		state == PhoneRiskStateRecycledSuspected ||
		state == PhoneRiskStateProviderUnknown ||
		state == PhoneRiskStateSupportReview
}

func supportRecoverySourceAllowed(state PhoneRiskState) bool {
	return state == PhoneRiskStateSupportReview || state == PhoneRiskStateRecentPort || state == PhoneRiskStateRecycledSuspected
}

func supportRecoveryTargetAllowed(state PhoneRiskState) bool {
	return state == PhoneRiskStateClear || state == PhoneRiskStateManualMonitoring
}

func validPhoneRiskState(state PhoneRiskState) bool {
	switch state {
	case PhoneRiskStateClear,
		PhoneRiskStateManualMonitoring,
		PhoneRiskStateRecentPort,
		PhoneRiskStateRecycledSuspected,
		PhoneRiskStateBlocklisted,
		PhoneRiskStateDPDPPhoneLock,
		PhoneRiskStateProviderUnknown,
		PhoneRiskStateSupportReview,
		PhoneRiskStateDenied:
		return true
	default:
		return false
	}
}

func validPhoneRiskSource(source PhoneRiskSource) bool {
	switch source {
	case PhoneRiskSourceMSG91HLR,
		PhoneRiskSourceManual,
		PhoneRiskSourceSupportRecovery,
		PhoneRiskSourceDPDPErasurePipeline,
		PhoneRiskSourceFraudSignal,
		PhoneRiskSourcePhoneChange,
		PhoneRiskSourceProviderOutage:
		return true
	default:
		return false
	}
}

func validAuthReasonCode(reason string) bool {
	switch reason {
	case "none",
		"rate_limit_phone",
		"rate_limit_ip",
		"rate_limit_device",
		"rate_limit_actor_action",
		"invalid_phone",
		"unsupported_client",
		"provider_timeout",
		"provider_5xx",
		"audit_write_failed",
		"otp_wrong",
		"otp_expired",
		"otp_max_attempts",
		"phone_blocklisted",
		"dpdp_phone_lock",
		"sim_swap_risk",
		"recycled_number_risk",
		"provider_unknown",
		"manual_monitoring",
		"device_binding_failed",
		"session_missing",
		"session_expired",
		"session_revoked",
		"kratos_unavailable",
		"identity_ambiguous",
		"assurance_downgraded",
		"reauth_required",
		"registry_missing",
		"registry_disabled",
		"capability_denied",
		"case_required",
		"target_not_owned",
		"target_mismatch",
		"nonce_mismatch",
		"token_consumed",
		"token_expired",
		"same_actor_denied",
		"two_person_required",
		"support_recovery_not_approved",
		"redis_unavailable",
		"kms_unavailable":
		return true
	default:
		return false
	}
}
