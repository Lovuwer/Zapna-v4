package authstepup

import (
	"context"
	"time"
)

type SessionState string

const (
	SessionStateActive      SessionState = "active"
	SessionStateMissing     SessionState = "missing"
	SessionStateExpired     SessionState = "expired"
	SessionStateRevoked     SessionState = "revoked"
	SessionStateDowngraded  SessionState = "downgraded"
	SessionStateReused      SessionState = "reused"
	SessionStateUnavailable SessionState = "unavailable"
	SessionStateAmbiguous   SessionState = "ambiguous"
	SessionStateMismatched  SessionState = "mismatched"
)

type IdentityState string

const (
	IdentityStateActive               IdentityState = "active"
	IdentityStateRecoveryPending      IdentityState = "recovery_pending"
	IdentityStateVerificationRequired IdentityState = "verification_required"
	IdentityStateDisabled             IdentityState = "disabled"
	IdentityStateUnknown              IdentityState = "unknown"
	IdentityStateAmbiguous            IdentityState = "ambiguous"
)

type KratosEvidence struct {
	KratosIdentityID   string         `json:"kratos_identity_id"`
	RawKratosSessionID string         `json:"-"`
	AssuranceLevel     AssuranceLevel `json:"assurance_level"`
	AuthTime           time.Time      `json:"auth_time"`
	AuthenticatedAt    time.Time      `json:"authenticated_at"`
	ExpiresAt          time.Time      `json:"expires_at"`
	ActiveMethods      []ProofMethod  `json:"active_methods,omitempty"`
	IdentityState      IdentityState  `json:"identity_state"`
	SessionState       SessionState   `json:"session_state,omitempty"`
}

type EvidencePolicy struct {
	Now                    time.Time
	RequiredAssuranceLevel AssuranceLevel
	ReferenceHasher        ReferenceHasher
}

type AdapterDecision struct {
	Allowed         bool
	Code            string
	DenialReason    DenialReason
	AuditEvent      string
	SafeAuditFields map[string]any
}

type ActorBinding struct {
	ActorID   string
	ActorType ActorType
}

type TenantBinding struct {
	TenantID string
	ActorID  string
}

type PlatformBinding struct {
	ActorID       string
	SupportCaseID string
	Capability    string
}

type DevicePosture struct {
	DeviceBindingID string
	ClientSurface   string
	Trusted         bool
	Revoked         bool
}

type AdapterAuditEvent struct {
	Event      string
	ActorID    string
	ActorType  ActorType
	TenantID   string
	Decision   string
	Reason     DenialReason
	SafeFields map[string]any
}

type ZapnaAuthAdapter interface {
	ValidateKratosEvidence(ctx context.Context, evidence KratosEvidence, policy EvidencePolicy) (AdapterDecision, error)
	MapKratosIdentity(ctx context.Context, kratosIdentityID string) (ActorBinding, error)
	BindTenantMembership(ctx context.Context, actor ActorBinding, tenantID string) (TenantBinding, error)
	BindPlatformMembership(ctx context.Context, actor ActorBinding, supportCaseID string, capability string) (PlatformBinding, error)
	BindDevicePosture(ctx context.Context, actor ActorBinding, deviceBindingID string) (DevicePosture, error)
	SetTenantContext(ctx context.Context, authContext AuthContext, fn func(context.Context) error) error
	EmitIdentityAudit(ctx context.Context, event AdapterAuditEvent) error
}

func ValidateKratosEvidence(evidence KratosEvidence, policy EvidencePolicy) AdapterDecision {
	now := policy.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}

	switch {
	case evidence.SessionState == SessionStateUnavailable:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentityAdapterUnavailable, DenialReasonAdapterUnavailable, "session_state", evidence.SessionState)
	case evidence.KratosIdentityID == "" || evidence.RawKratosSessionID == "" || evidence.SessionState == SessionStateMissing:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionMissing, "session_state", SessionStateMissing)
	case evidence.SessionState == SessionStateExpired:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionExpired, "session_state", evidence.SessionState)
	case evidence.SessionState == SessionStateRevoked:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionRevoked, "session_state", evidence.SessionState)
	case evidence.SessionState == SessionStateDowngraded:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionDowngraded, "session_state", evidence.SessionState)
	case evidence.SessionState == SessionStateReused:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionReused, "session_state", evidence.SessionState)
	case evidence.SessionState == SessionStateAmbiguous || evidence.SessionState == SessionStateMismatched:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonIdentityAmbiguous, "session_state", evidence.SessionState)
	case evidence.SessionState == "":
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionMissing, "session_state", SessionStateMissing)
	case evidence.SessionState != SessionStateActive:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionUnsupported, "session_state", "unsupported")
	case evidence.IdentityState == "":
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionMissing, "identity_state", "missing")
	case evidence.IdentityState == IdentityStateAmbiguous:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonIdentityAmbiguous, "identity_state", IdentityStateUnknown)
	case !identityStateSupported(evidence.IdentityState):
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonIdentityUnsafe, "identity_state", IdentityStateUnknown)
	case evidence.IdentityState != "" && evidence.IdentityState != IdentityStateActive:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonIdentityUnsafe, "identity_state", evidence.IdentityState)
	case evidence.AssuranceLevel == "":
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionMissing, "assurance_level", "missing")
	case !assuranceSupported(evidence.AssuranceLevel):
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonAssuranceUnsupported, "assurance_level", "unsupported")
	case policy.RequiredAssuranceLevel != "" && !assuranceSupported(policy.RequiredAssuranceLevel):
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonAssuranceUnsupported, "required_assurance_level", "unsupported")
	case evidence.AuthTime.IsZero():
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionMissing, "auth_time", "missing")
	case evidence.AuthenticatedAt.IsZero():
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionMissing, "authenticated_at", "missing")
	case evidence.ExpiresAt.IsZero():
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionMissing, "expires_at", "missing")
	case len(evidence.ActiveMethods) == 0:
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionMissing, "active_methods", "missing")
	case !evidence.ExpiresAt.IsZero() && !evidence.ExpiresAt.After(now):
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionExpired, "expires_at", evidence.ExpiresAt.UTC().Format(time.RFC3339))
	case !assuranceAtLeast(evidence.AssuranceLevel, policy.RequiredAssuranceLevel):
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonSessionDowngraded, "assurance_level", evidence.AssuranceLevel)
	case !proofMethodsSupported(evidence.ActiveMethods):
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentitySessionInvalid, DenialReasonProofMethodUnsupported, "active_methods_supported", false)
	case !policy.ReferenceHasher.Available():
		return denyEvidence(evidence, policy.ReferenceHasher, CodeIdentityAdapterUnavailable, DenialReasonReferenceUnavailable, "reference_hasher", "unavailable")
	}

	return AdapterDecision{
		Allowed:         true,
		AuditEvent:      AuditEventIdentityAdapterValidated,
		SafeAuditFields: evidence.SafeAuditFields(policy.ReferenceHasher),
	}
}

func (e KratosEvidence) SafeAuditFields(hasher ReferenceHasher) map[string]any {
	fields := map[string]any{
		"assurance_level": safeAssuranceLevel(e.AssuranceLevel),
		"identity_state":  safeIdentityState(e.IdentityState),
		"session_state":   safeSessionState(e.SessionState),
	}
	if e.KratosIdentityID != "" && hasher.Available() {
		fields["kratos_identity_id_hash"] = hasher.KratosIdentityHash(e.KratosIdentityID)
	}
	if e.RawKratosSessionID != "" && hasher.Available() {
		fields["kratos_session_id_hash"] = hasher.KratosSessionHash(e.RawKratosSessionID)
	}
	if !e.AuthTime.IsZero() {
		fields["auth_time"] = e.AuthTime.UTC().Format(time.RFC3339)
	}
	if !e.AuthenticatedAt.IsZero() {
		fields["authenticated_at"] = e.AuthenticatedAt.UTC().Format(time.RFC3339)
	}
	if !e.ExpiresAt.IsZero() {
		fields["expires_at"] = e.ExpiresAt.UTC().Format(time.RFC3339)
	}
	if len(e.ActiveMethods) > 0 && proofMethodsSupported(e.ActiveMethods) {
		fields["active_methods"] = e.ActiveMethods
	} else if len(e.ActiveMethods) > 0 {
		fields["active_methods_count"] = len(e.ActiveMethods)
	}
	return fields
}

func denyEvidence(evidence KratosEvidence, hasher ReferenceHasher, code string, reason DenialReason, factKey string, factValue any) AdapterDecision {
	fields := evidence.SafeAuditFields(hasher)
	fields[factKey] = factValue
	fields["safe_denial_reason"] = reason

	return AdapterDecision{
		Code:            code,
		DenialReason:    reason,
		AuditEvent:      AuditEventIdentityAdapterDenied,
		SafeAuditFields: fields,
	}
}

func assuranceAtLeast(got AssuranceLevel, required AssuranceLevel) bool {
	if required == "" {
		return assuranceSupported(got)
	}
	return assuranceRank(got) >= assuranceRank(required)
}

func assuranceSupported(level AssuranceLevel) bool {
	return assuranceRank(level) > 0
}

func assuranceRank(level AssuranceLevel) int {
	switch level {
	case AssuranceLevel1:
		return 1
	case AssuranceLevel2:
		return 2
	default:
		return 0
	}
}

func proofMethodsSupported(methods []ProofMethod) bool {
	for _, method := range methods {
		switch method {
		case ProofMethodPassword, ProofMethodOTP, ProofMethodTOTP, ProofMethodPasskey, ProofMethodWebAuthn:
		default:
			return false
		}
	}
	return true
}

func safeAssuranceLevel(level AssuranceLevel) any {
	if assuranceSupported(level) {
		return level
	}
	if level == "" {
		return ""
	}
	return "unsupported"
}

func safeIdentityState(state IdentityState) IdentityState {
	switch state {
	case IdentityStateActive, IdentityStateRecoveryPending, IdentityStateVerificationRequired, IdentityStateDisabled, IdentityStateUnknown:
		return state
	default:
		return IdentityStateUnknown
	}
}

func identityStateSupported(state IdentityState) bool {
	switch state {
	case IdentityStateActive, IdentityStateRecoveryPending, IdentityStateVerificationRequired, IdentityStateDisabled, IdentityStateUnknown:
		return true
	default:
		return false
	}
}

func safeSessionState(state SessionState) any {
	switch state {
	case SessionStateActive, SessionStateMissing, SessionStateExpired, SessionStateRevoked, SessionStateDowngraded, SessionStateReused, SessionStateUnavailable, SessionStateAmbiguous, SessionStateMismatched:
		return state
	case "":
		return ""
	default:
		return "unsupported"
	}
}
