package authstepup

import (
	"context"
	"slices"
	"time"
)

type CapabilitySnapshot struct {
	ActorID      string    `json:"actor_id"`
	ActorType    ActorType `json:"actor_type"`
	TenantID     string    `json:"tenant_id,omitempty"`
	CaseID       string    `json:"case_id,omitempty"`
	Version      string    `json:"version,omitempty"`
	Capabilities []string  `json:"capabilities,omitempty"`
	DisplayRoles []string  `json:"-"`
	LoadedAt     time.Time `json:"loaded_at,omitempty"`
	ExpiresAt    time.Time `json:"expires_at,omitempty"`
}

type AuthorizationDecision struct {
	Allowed      bool
	Code         string
	DenialReason DenialReason
	AuditEvent   string
	SafeDiff     map[string]any
}

type Authorizer interface {
	CurrentCapabilitySnapshot(ctx context.Context, actor ActorBinding, tenantID string) (CapabilitySnapshot, error)
	LookupCaseCapability(ctx context.Context, actor ActorBinding, caseID string, capability string) (AuthorizationDecision, error)
	LookupTenantCapability(ctx context.Context, actor ActorBinding, tenantID string, capability string) (AuthorizationDecision, error)
	RequireExactCapability(ctx context.Context, snapshot CapabilitySnapshot, capability string) (AuthorizationDecision, error)
}

type ProtectedActionChecks struct {
	ActionKey          string
	Capability         string
	Registry           VerifiedPrerequisite
	Target             VerifiedPrerequisite
	Tenant             VerifiedPrerequisite
	Device             VerifiedPrerequisite
	PhoneRisk          VerifiedPrerequisite
	Nonce              VerifiedPrerequisite
	TokenState         VerifiedPrerequisite
	Audit              VerifiedPrerequisite
	ChallengeCreatedAt time.Time
	ProofTime          time.Time
	ProofMaxAge        time.Duration
	Now                time.Time
	ProtectedRouteKey  string
}

type VerifiedPrerequisite struct {
	verified  bool
	reference string
}

func VerifiedRegistry(reference string) VerifiedPrerequisite {
	return verifiedPrerequisite(reference)
}

func VerifiedTarget(reference string) VerifiedPrerequisite {
	return verifiedPrerequisite(reference)
}

func VerifiedTenant(reference string) VerifiedPrerequisite {
	return verifiedPrerequisite(reference)
}

func VerifiedDevice(reference string) VerifiedPrerequisite {
	return verifiedPrerequisite(reference)
}

func VerifiedPhoneRisk(reference string) VerifiedPrerequisite {
	return verifiedPrerequisite(reference)
}

func VerifiedNonce(reference string) VerifiedPrerequisite {
	return verifiedPrerequisite(reference)
}

func VerifiedTokenState(reference string) VerifiedPrerequisite {
	return verifiedPrerequisite(reference)
}

func VerifiedAudit(reference string) VerifiedPrerequisite {
	return verifiedPrerequisite(reference)
}

func verifiedPrerequisite(reference string) VerifiedPrerequisite {
	return VerifiedPrerequisite{verified: reference != "", reference: reference}
}

func (p VerifiedPrerequisite) satisfied() bool {
	return p.verified && p.reference != ""
}

func (s CapabilitySnapshot) HasExactCapability(capability string) bool {
	return capability != "" && slices.Contains(s.Capabilities, capability)
}

func (s CapabilitySnapshot) RequireExactCapability(capability string) AuthorizationDecision {
	if !s.HasExactCapability(capability) {
		return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		})
	}
	return allowAuthorization(AuditEventCapabilityAllowed, map[string]any{
		"capability": capability,
	})
}

func (c AuthContext) EvaluateProtectedActionReadiness(checks ProtectedActionChecks) AuthorizationDecision {
	if decision := c.validateCapabilitySnapshot(checks); !decision.Allowed {
		return decision
	}
	if decision := c.Capabilities.RequireExactCapability(checks.Capability); !decision.Allowed {
		return decision
	}

	missing := missingProtectedActionPrerequisites(checks)
	if len(missing) > 0 {
		return denyAuthorization(CodeStepUpRequired, DenialReasonStepUpRequired, AuditEventProtectedActionDenied, map[string]any{
			"action_key":            checks.ActionKey,
			"capability":            checks.Capability,
			"missing_prerequisites": missing,
		})
	}

	return allowAuthorization(AuditEventProtectedActionAllowed, map[string]any{
		"action_key":             checks.ActionKey,
		"capability":             checks.Capability,
		"protected_route_key":    checks.ProtectedRouteKey,
		"protected_action_ready": true,
	})
}

func (c AuthContext) validateCapabilitySnapshot(checks ProtectedActionChecks) AuthorizationDecision {
	if c.Capabilities.ActorID != c.ActorID {
		return denyCapabilitySnapshot("actor_mismatch")
	}
	if c.Capabilities.ActorType != c.ActorType {
		return denyCapabilitySnapshot("actor_type_mismatch")
	}
	if c.Capabilities.TenantID != c.TenantID {
		return denyCapabilitySnapshot("tenant_mismatch")
	}
	if c.Capabilities.LoadedAt.IsZero() {
		return denyCapabilitySnapshot("missing_loaded_at")
	}
	if !c.Capabilities.ExpiresAt.IsZero() {
		if checks.Now.IsZero() || !c.Capabilities.ExpiresAt.After(checks.Now) {
			return denyCapabilitySnapshot("expired")
		}
	}
	return allowAuthorization(AuditEventCapabilityAllowed, map[string]any{
		"capability_snapshot": "current",
	})
}

func denyCapabilitySnapshot(reason string) AuthorizationDecision {
	return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{
		"capability_snapshot": reason,
	})
}

func (d AuthorizationDecision) HasMissingPrerequisite(prerequisite string) bool {
	if d.SafeDiff == nil {
		return false
	}
	values, ok := d.SafeDiff["missing_prerequisites"].([]string)
	return ok && slices.Contains(values, prerequisite)
}

func missingProtectedActionPrerequisites(checks ProtectedActionChecks) []string {
	missing := []string{}
	if !checks.Registry.satisfied() {
		missing = append(missing, "registry")
	}
	if !checks.Target.satisfied() {
		missing = append(missing, "target")
	}
	if !checks.Tenant.satisfied() {
		missing = append(missing, "tenant")
	}
	if !checks.Device.satisfied() {
		missing = append(missing, "device")
	}
	if !checks.PhoneRisk.satisfied() {
		missing = append(missing, "phone_risk")
	}
	if !checks.Nonce.satisfied() {
		missing = append(missing, "nonce")
	}
	if !checks.TokenState.satisfied() {
		missing = append(missing, "token_state")
	}
	if !checks.Audit.satisfied() {
		missing = append(missing, "audit")
	}
	if !proofFresh(checks) {
		missing = append(missing, "proof")
	}
	return missing
}

func proofFresh(checks ProtectedActionChecks) bool {
	if checks.Now.IsZero() || checks.ChallengeCreatedAt.IsZero() || checks.ProofTime.IsZero() || checks.ProofMaxAge <= 0 {
		return false
	}
	if checks.ProofTime.Before(checks.ChallengeCreatedAt) {
		return false
	}
	if checks.ProofTime.After(checks.Now) {
		return false
	}
	return !checks.ProofTime.Add(checks.ProofMaxAge).Before(checks.Now)
}

func denyAuthorization(code string, reason DenialReason, event string, diff map[string]any) AuthorizationDecision {
	if diff == nil {
		diff = map[string]any{}
	}
	diff["authz_outcome"] = "deny"
	return AuthorizationDecision{
		Code:         code,
		DenialReason: reason,
		AuditEvent:   event,
		SafeDiff:     diff,
	}
}

func allowAuthorization(event string, diff map[string]any) AuthorizationDecision {
	if diff == nil {
		diff = map[string]any{}
	}
	diff["authz_outcome"] = "allow"
	return AuthorizationDecision{
		Allowed:    true,
		AuditEvent: event,
		SafeDiff:   diff,
	}
}
