package authstepup

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zapna/core/internal/db"
)

type ProofPolicy string

const (
	ProofPolicyCustomerOTPDevice            ProofPolicy = "customer_otp_device"
	ProofPolicyCustomerOldAndNewPhoneDevice ProofPolicy = "customer_old_and_new_phone_device"
	ProofPolicyStaffTOTPOrWebAuthn          ProofPolicy = "staff_totp_or_webauthn"
	ProofPolicyStaffStrongPlusTwoPerson     ProofPolicy = "staff_strong_plus_two_person"
	ProofPolicyCustomerOrStaffStrong        ProofPolicy = "customer_or_staff_strong"
)

type TargetBinding string

const (
	TargetBindingNone     TargetBinding = "none"
	TargetBindingActor    TargetBinding = "actor"
	TargetBindingTenant   TargetBinding = "tenant"
	TargetBindingResource TargetBinding = "resource"
	TargetBindingCase     TargetBinding = "case"
)

type TwoPersonPolicy string

const (
	TwoPersonPolicyNotRequired          TwoPersonPolicy = "not_required"
	TwoPersonPolicyRequired             TwoPersonPolicy = "required"
	TwoPersonPolicyConditionalByPayload TwoPersonPolicy = "conditional_by_payload"
)

type EnforcementMode string

const (
	EnforcementModeShadow   EnforcementMode = "shadow"
	EnforcementModeEnforce  EnforcementMode = "enforce"
	EnforcementModeDisabled EnforcementMode = "disabled"
)

type StepUpAction struct {
	ActionKey         string
	OwnerSpecID       string
	Capability        string
	AllowedActorTypes []ActorType
	ProofPolicy       ProofPolicy
	TTLSeconds        int
	TargetBinding     TargetBinding
	TwoPersonPolicy   TwoPersonPolicy
	RoutePatterns     []string
	AuditEvent        string
	Enabled           bool
	EnforcementMode   EnforcementMode
	RegistryVersion   int
	DisabledAt        time.Time
	DisabledReason    string
	DisabledByActorID string
}

func (a StepUpAction) RequiresExpectedVersion() bool {
	generated, ok := GeneratedStepUpActionMetadataByKey(strings.TrimSpace(a.ActionKey))
	return ok && generated.RequiresExpectedVersion
}

func ValidateStepUpAction(action StepUpAction) error {
	if strings.TrimSpace(action.ActionKey) == "" {
		return errors.New("step-up action key is required")
	}
	if strings.TrimSpace(action.OwnerSpecID) == "" {
		return errors.New("step-up action owner spec is required")
	}
	if strings.TrimSpace(action.Capability) == "" {
		return errors.New("step-up action capability is required")
	}
	if len(action.AllowedActorTypes) == 0 {
		return errors.New("step-up action allowed actor types are required")
	}
	for _, actorType := range action.AllowedActorTypes {
		if !validStepUpActorType(actorType) {
			return errors.New("step-up action actor type is invalid")
		}
	}
	if !ValidProofPolicy(action.ProofPolicy) {
		return errors.New("step-up action proof policy is invalid")
	}
	if action.TTLSeconds < StepUpTokenMinTTLSeconds || action.TTLSeconds > StepUpTokenMaxTTLSeconds {
		return errors.New("step-up action TTL is outside 60-300 seconds")
	}
	if !ValidTargetBinding(action.TargetBinding) {
		return errors.New("step-up action target binding is invalid")
	}
	if !ValidTwoPersonPolicy(action.TwoPersonPolicy) {
		return errors.New("step-up action two-person policy is invalid")
	}
	if len(action.RoutePatterns) == 0 {
		return errors.New("step-up action route patterns are required")
	}
	for _, routePattern := range action.RoutePatterns {
		if strings.TrimSpace(routePattern) == "" {
			return errors.New("step-up action route pattern is blank")
		}
	}
	if !validStepUpRegistryAuditEvent(action.AuditEvent) {
		return errors.New("step-up action audit event is invalid")
	}
	if !ValidEnforcementMode(action.EnforcementMode) {
		return errors.New("step-up action enforcement mode is invalid")
	}
	if action.RegistryVersion < 1 {
		return errors.New("step-up action registry version is invalid")
	}
	if action.EnforcementMode == EnforcementModeDisabled {
		if action.DisabledAt.IsZero() || action.DisabledReason == "" || action.DisabledByActorID == "" {
			return errors.New("disabled step-up action metadata is required")
		}
		return nil
	}
	if !action.DisabledAt.IsZero() || action.DisabledReason != "" || action.DisabledByActorID != "" {
		return errors.New("step-up action disable metadata requires disabled enforcement mode")
	}
	return nil
}

func ValidProofPolicy(policy ProofPolicy) bool {
	switch policy {
	case ProofPolicyCustomerOTPDevice,
		ProofPolicyCustomerOldAndNewPhoneDevice,
		ProofPolicyStaffTOTPOrWebAuthn,
		ProofPolicyStaffStrongPlusTwoPerson,
		ProofPolicyCustomerOrStaffStrong:
		return true
	default:
		return false
	}
}

func ValidTargetBinding(binding TargetBinding) bool {
	switch binding {
	case TargetBindingNone, TargetBindingActor, TargetBindingTenant, TargetBindingResource, TargetBindingCase:
		return true
	default:
		return false
	}
}

func ValidTwoPersonPolicy(policy TwoPersonPolicy) bool {
	switch policy {
	case TwoPersonPolicyNotRequired, TwoPersonPolicyRequired, TwoPersonPolicyConditionalByPayload:
		return true
	default:
		return false
	}
}

func ValidEnforcementMode(mode EnforcementMode) bool {
	switch mode {
	case EnforcementModeShadow, EnforcementModeEnforce, EnforcementModeDisabled:
		return true
	default:
		return false
	}
}

func (a StepUpAction) RequiresTwoPersonApproval() bool {
	return a.TwoPersonPolicy == TwoPersonPolicyRequired || a.ProofPolicy == ProofPolicyStaffStrongPlusTwoPerson
}

func (a StepUpAction) MayRequireTwoPersonApproval() bool {
	return a.RequiresTwoPersonApproval() || a.TwoPersonPolicy == TwoPersonPolicyConditionalByPayload
}

func (a StepUpAction) EvaluateChallengeCreation(actorType ActorType, routePattern string) AuthorizationDecision {
	if err := ValidateStepUpAction(a); err != nil {
		return registryUnavailableDecision(err.Error())
	}
	if !a.routeMatches(routePattern) {
		return registryMissingDecision(a.ActionKey, routePattern)
	}
	if !slices.Contains(a.AllowedActorTypes, actorType) {
		return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, string(EventAuthStepUpDenied), map[string]any{
			"action_key": a.ActionKey,
			"actor_type": actorType,
		})
	}
	if !a.Enabled || a.EnforcementMode == EnforcementModeDisabled {
		return registryDisabledDecision(a.ActionKey, a.EnforcementMode)
	}
	return allowAuthorization(string(EventAuthStepUpChallengeCreated), map[string]any{
		"action_key":        a.ActionKey,
		"registry_version":  a.RegistryVersion,
		"enforcement_mode":  a.EnforcementMode,
		"challenge_allowed": true,
	})
}

func (a StepUpAction) EvaluateProductionMutation(routePattern string) AuthorizationDecision {
	if err := ValidateStepUpAction(a); err != nil {
		return registryUnavailableDecision(err.Error())
	}
	if !a.routeMatches(routePattern) {
		return registryMissingDecision(a.ActionKey, routePattern)
	}
	if !a.Enabled || a.EnforcementMode != EnforcementModeEnforce {
		return registryDisabledDecision(a.ActionKey, a.EnforcementMode)
	}
	return allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{
		"action_key":                 a.ActionKey,
		"registry_version":           a.RegistryVersion,
		"protected_mutation_allowed": true,
	})
}

func (a StepUpAction) routeMatches(routePattern string) bool {
	if routePattern == "" {
		return false
	}
	return slices.Contains(a.RoutePatterns, routePattern)
}

func stepUpActionFromDB(row db.AuthStepUpAction) (StepUpAction, error) {
	action := StepUpAction{
		ActionKey:       row.ActionKey,
		OwnerSpecID:     row.OwnerSpecID,
		Capability:      row.Capability,
		ProofPolicy:     ProofPolicy(row.ProofPolicy),
		TTLSeconds:      int(row.TTLSeconds),
		TargetBinding:   TargetBinding(row.TargetBinding),
		TwoPersonPolicy: TwoPersonPolicy(row.TwoPersonPolicy),
		RoutePatterns:   append([]string(nil), row.RoutePatterns...),
		AuditEvent:      row.AuditEvent,
		Enabled:         row.Enabled,
		EnforcementMode: EnforcementMode(row.EnforcementMode),
		RegistryVersion: int(row.RegistryVersion),
		DisabledAt:      row.DisabledAt.Time,
		DisabledReason:  row.DisabledReason.String,
	}
	if !row.DisabledAt.Valid {
		action.DisabledAt = time.Time{}
	}
	if !row.DisabledReason.Valid {
		action.DisabledReason = ""
	}
	if row.DisabledByActorID.Valid {
		action.DisabledByActorID = row.DisabledByActorID.String
	}
	action.AllowedActorTypes = make([]ActorType, 0, len(row.AllowedActorTypes))
	for _, actorType := range row.AllowedActorTypes {
		action.AllowedActorTypes = append(action.AllowedActorTypes, ActorType(actorType))
	}
	if err := ValidateStepUpAction(action); err != nil {
		return StepUpAction{}, err
	}
	if err := validateGeneratedStepUpActionMetadata(action); err != nil {
		return StepUpAction{}, err
	}
	return action, nil
}

func validateGeneratedStepUpActionMetadata(action StepUpAction) error {
	generated, ok := GeneratedStepUpActionMetadataByKey(action.ActionKey)
	if !ok {
		return fmt.Errorf("step-up action %q is absent from generated metadata", action.ActionKey)
	}
	if action.OwnerSpecID != generated.OwnerSpecID ||
		action.Capability != generated.Capability ||
		!slices.Equal(action.AllowedActorTypes, generated.AllowedActorTypes) ||
		action.ProofPolicy != generated.ProofPolicy ||
		action.TTLSeconds != generated.TTLSeconds ||
		action.TargetBinding != generated.TargetBinding ||
		action.TwoPersonPolicy != generated.TwoPersonPolicy ||
		!slices.Equal(action.RoutePatterns, generated.RoutePatterns) ||
		action.AuditEvent != generated.AuditEvent ||
		action.RegistryVersion != generated.RegistryVersion {
		return fmt.Errorf("step-up action %q stable metadata differs from generated metadata", action.ActionKey)
	}
	return nil
}

func validStepUpRegistryAuditEvent(event string) bool {
	switch SecurityEventName(strings.TrimSpace(event)) {
	case EventAuthStepUpChallengeCreated,
		EventAuthStepUpProofVerified,
		EventAuthStepUpDenied,
		EventAuthStepUpConsumed:
		return true
	default:
		return false
	}
}

func validStepUpActorType(actorType ActorType) bool {
	switch actorType {
	case ActorTypeCustomer, ActorTypeTenantMember, ActorTypePlatformMember:
		return true
	default:
		return false
	}
}

func registryMissingDecision(actionKey string, routePattern string) AuthorizationDecision {
	return denyAuthorization(CodeStepUpActionNotRegistered, DenialReasonRegistryMissing, string(EventAuthStepUpDenied), map[string]any{
		"action_key":    actionKey,
		"route_pattern": routePattern,
	})
}

func registryDisabledDecision(actionKey string, mode EnforcementMode) AuthorizationDecision {
	return denyAuthorization(CodeStepUpActionDisabled, DenialReasonRegistryDisabled, string(EventAuthStepUpDenied), map[string]any{
		"action_key":       actionKey,
		"enforcement_mode": mode,
	})
}

func registryUnavailableDecision(reason string) AuthorizationDecision {
	return denyAuthorization(CodeStepUpUnavailable, DenialReasonReferenceUnavailable, string(EventAuthStepUpDenied), map[string]any{
		"registry": reason,
	})
}
