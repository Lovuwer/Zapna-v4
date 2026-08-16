package authstepup

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/zapna/core/internal/audit"
)

type ActorType string

const (
	ActorTypeCustomer       ActorType = "customer"
	ActorTypeTenantMember   ActorType = "tenant_member"
	ActorTypePlatformMember ActorType = "platform_member"
	ActorTypeService        ActorType = "service"
)

type AssuranceLevel string

const (
	AssuranceLevel1 AssuranceLevel = "aal1"
	AssuranceLevel2 AssuranceLevel = "aal2"
)

type ProofMethod string

const (
	ProofMethodPassword ProofMethod = "password"
	ProofMethodOTP      ProofMethod = "otp"
	ProofMethodTOTP     ProofMethod = "totp"
	ProofMethodPasskey  ProofMethod = "passkey"
	ProofMethodWebAuthn ProofMethod = "webauthn"
)

type DenialReason string

const (
	DenialReasonNone                   DenialReason = ""
	DenialReasonSessionMissing         DenialReason = "session_missing"
	DenialReasonSessionExpired         DenialReason = "session_expired"
	DenialReasonSessionRevoked         DenialReason = "session_revoked"
	DenialReasonSessionDowngraded      DenialReason = "session_downgraded"
	DenialReasonSessionReused          DenialReason = "session_reused"
	DenialReasonSessionUnsupported     DenialReason = "session_unsupported"
	DenialReasonAdapterUnavailable     DenialReason = "adapter_unavailable"
	DenialReasonIdentityAmbiguous      DenialReason = "identity_ambiguous"
	DenialReasonIdentityUnsafe         DenialReason = "identity_unsafe"
	DenialReasonAssuranceUnsupported   DenialReason = "assurance_unsupported"
	DenialReasonReferenceUnavailable   DenialReason = "reference_unavailable"
	DenialReasonProofMethodUnsupported DenialReason = "proof_method_unsupported"
	DenialReasonCapabilityMissing      DenialReason = "capability_missing"
	DenialReasonCaseRequired           DenialReason = "case_required"
	DenialReasonDeviceRiskLocked       DenialReason = "device_risk_locked"
	DenialReasonStepUpRequired         DenialReason = "step_up_required"
	DenialReasonRegistryMissing        DenialReason = "registry_missing"
	DenialReasonRegistryDisabled       DenialReason = "registry_disabled"
	DenialReasonTwoPersonRequired      DenialReason = "two_person_required"
	DenialReasonSameActorDenied        DenialReason = "same_actor_denied"
)

const (
	CodeIdentitySessionInvalid         = "auth.identity_session_invalid"
	CodeIdentityAdapterUnavailable     = "auth.identity_adapter_unavailable"
	CodeIdentityReauthentication       = "auth.identity_reauthentication_required"
	CodeCaseRequired                   = "auth.case_required"
	CodeDeviceRiskLocked               = "auth.device_risk_locked"
	CodePermissionDenied               = "permission.denied"
	CodeCapabilityDenied               = "auth.capability_denied"
	CodeAuditUnavailable               = "auth.audit_unavailable"
	CodeStepUpRequired                 = "auth.step_up_required"
	CodeStepUpActionNotRegistered      = "auth.step_up_action_not_registered"
	CodeStepUpActionDisabled           = "auth.step_up_action_disabled"
	CodeStepUpTargetNotOwned           = "auth.step_up_target_not_owned"
	CodeStepUpTargetMismatch           = "auth.step_up_target_mismatch"
	CodeStepUpUnavailable              = "auth.step_up_unavailable"
	CodeStepUpFreshProofRequired       = "auth.step_up_fresh_proof_required"
	CodeStepUpFreshProofUnavailable    = "auth.step_up_fresh_proof_unavailable"
	CodeStepUpNonceMismatch            = "auth.step_up_nonce_mismatch"
	CodeStepUpProofInvalid             = "auth.step_up_proof_invalid"
	CodeStepUpTokenConsumed            = "auth.step_up_token_consumed" // #nosec G101 -- problem code string, not token material.
	CodeStepUpTokenExpired             = "auth.step_up_token_expired"  // #nosec G101 -- problem code string, not token material.
	CodeTwoPersonRequired              = "auth.two_person_required"
	CodeTwoPersonSameActorDenied       = "auth.two_person_same_actor_denied"
	CodeSupportRecoveryNotApproved     = "auth.support_recovery_not_approved"
	CodeSIMSwapRisk                    = "auth.sim_swap_risk"
	CodeRecycledNumberRisk             = "auth.recycled_number_risk"
	CodeProviderUnavailableFailClosed  = "auth.provider_unavailable_fail_closed"
	AuditEventIdentityAdapterDenied    = "auth.identity_adapter.denied"
	AuditEventIdentityAdapterValidated = "auth.identity_adapter.validated"
	AuditEventCapabilityDenied         = "auth.capability.denied"
	AuditEventCapabilityAllowed        = "auth.capability.allowed"
	AuditEventProtectedActionDenied    = "auth.protected_action.denied"
	AuditEventProtectedActionAllowed   = "auth.protected_action.allowed"
)

type AuthContext struct {
	ActorID             string             `json:"actor_id"`
	ActorType           ActorType          `json:"actor_type"`
	TenantID            string             `json:"tenant_id,omitempty"`
	KratosSessionIDHash string             `json:"kratos_session_id_hash,omitempty"`
	SessionID           string             `json:"session_id"`
	DeviceBindingID     string             `json:"device_binding_id,omitempty"`
	ClientSurface       string             `json:"-"`
	AuthenticatedAt     time.Time          `json:"-"`
	AssuranceLevel      AssuranceLevel     `json:"assurance_level"`
	ProofMethods        []ProofMethod      `json:"proof_methods,omitempty"`
	Capabilities        CapabilitySnapshot `json:"capabilities"`
	DenialReason        DenialReason       `json:"safe_denial_reason,omitempty"`
}

var ErrReferenceHashKeyRequired = errors.New("authstepup reference hash key is required")

type ReferenceHasher struct {
	key []byte
}

func NewReferenceHasher(key []byte) (ReferenceHasher, error) {
	if len(key) < 32 {
		return ReferenceHasher{}, ErrReferenceHashKeyRequired
	}
	copied := make([]byte, len(key))
	copy(copied, key)
	return ReferenceHasher{key: copied}, nil
}

func (h ReferenceHasher) Available() bool {
	return len(h.key) >= 32
}

func (h ReferenceHasher) KratosSessionHash(rawSessionID string) string {
	return h.reference("kratos_session_id", rawSessionID)
}

func (h ReferenceHasher) KratosIdentityHash(rawIdentityID string) string {
	return h.reference("kratos_identity_id", rawIdentityID)
}

func (h ReferenceHasher) DeviceBindingSecretDigest(deviceBindingID string, secret string) ([]byte, error) {
	return digestBytesFromReference(h.reference("device_binding_secret", strings.TrimSpace(deviceBindingID)+"\x00"+strings.TrimSpace(secret)))
}

func (h ReferenceHasher) ProofFlowRefDigest(proofFlowRef string) ([]byte, error) {
	proofFlowRef = strings.TrimSpace(proofFlowRef)
	if proofFlowRef == "" {
		return nil, ErrReferenceHashKeyRequired
	}
	return digestBytesFromReference(h.reference("proof_flow_ref", proofFlowRef))
}

func (h ReferenceHasher) reference(kind string, value string) string {
	if value == "" || !h.Available() {
		return ""
	}
	mac := hmac.New(sha256.New, h.key)
	mac.Write([]byte(kind))
	mac.Write([]byte{0})
	mac.Write([]byte(value))
	return "hmac-sha256:" + hex.EncodeToString(mac.Sum(nil))
}

func (c AuthContext) SafeAuditFields() map[string]any {
	fields := map[string]any{
		"actor_type":      c.ActorType,
		"assurance_level": safeAssuranceLevel(c.AssuranceLevel),
	}
	if c.ActorID != "" {
		fields["actor_id_hash"] = audit.HashValue("actor_id", c.ActorID)
	}
	if c.TenantID != "" {
		fields["tenant_id_hash"] = audit.HashValue("tenant_id", c.TenantID)
	}
	if c.KratosSessionIDHash != "" {
		fields["kratos_session_id_hash"] = c.KratosSessionIDHash
	}
	if c.SessionID != "" {
		fields["session_id_hash"] = audit.HashValue("session_id", c.SessionID)
	}
	if c.DeviceBindingID != "" {
		fields["device_binding_id_hash"] = audit.HashValue("device_binding_id", c.DeviceBindingID)
	}
	if len(c.ProofMethods) > 0 && proofMethodsSupported(c.ProofMethods) {
		fields["proof_methods"] = c.ProofMethods
	} else if len(c.ProofMethods) > 0 {
		fields["proof_methods_count"] = len(c.ProofMethods)
		fields["proof_methods_supported"] = false
	}
	if c.Capabilities.Version != "" {
		fields["capability_version"] = c.Capabilities.Version
	}
	if c.DenialReason != DenialReasonNone {
		fields["safe_denial_reason"] = c.DenialReason
	}
	return fields
}
