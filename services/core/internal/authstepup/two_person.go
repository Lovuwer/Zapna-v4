package authstepup

import (
	"bytes"
	"errors"
	"strings"
	"time"
)

const (
	CapabilityGovernanceApprovalApprove = "governance.approval.approve"

	TwoPersonApprovalStatusRequested       = "requested"
	TwoPersonApprovalStatusPendingApproval = "pending_approval"
	TwoPersonApprovalStatusApproved        = "approved"
	TwoPersonApprovalStatusRejected        = "rejected"
	TwoPersonApprovalStatusExpired         = "expired"
	TwoPersonApprovalStatusCancelled       = "cancelled"
	TwoPersonApprovalStatusExecuted        = "executed"

	TwoPersonApprovalMaxTTL = 15 * time.Minute
)

var ErrTwoPersonApprovalUnavailable = errors.New("two-person approval store unavailable")
var ErrTwoPersonRequesterProofMissing = errors.New("two-person requester proof missing")

type TwoPersonPolicyInput struct {
	Policy              TwoPersonPolicy
	ConditionalRequired bool
	ApprovedAvailable   bool
}

type TwoPersonActorEvidence struct {
	ActorID         string
	SessionID       string
	DeviceBindingID string
}

type TwoPersonStepUpProofBinding struct {
	JTIHash         []byte
	ActionKey       string
	Capability      string
	TargetHash      string
	TenantID        string
	CaseID          string
	ActorID         string
	SessionID       string
	DeviceBindingID string
}

type TwoPersonApprovalCreateRequest struct {
	RequestID                   string
	Action                      StepUpAction
	TenantID                    string
	CaseID                      string
	TargetHash                  string
	Requester                   AuthContext
	RequesterStepUpTokenJTIHash []byte
	RequesterStepUpProof        TwoPersonStepUpProofBinding
	CreatedAt                   time.Time
	ExpiresAt                   time.Time
}

type TwoPersonApprovalApproveRequest struct {
	RequestID                  string
	ExpectedActionKey          string
	TargetHash                 string
	Approver                   AuthContext
	ApproverStepUpTokenJTIHash []byte
	ApproverStepUpProof        TwoPersonStepUpProofBinding
	ApprovedAt                 time.Time
}

type TwoPersonApprovalLookupRequest struct {
	RequestID             string
	ActionKey             string
	TargetHash            string
	RequesterActorID      string
	TenantID              string
	CaseID                string
	RequestContextID      string
	RequestContextActorID string
	Now                   time.Time
}

type TwoPersonApprovalConsumeRequest struct {
	RequestID             string
	ActionKey             string
	TargetHash            string
	RequesterActorID      string
	TenantID              string
	CaseID                string
	RequestContextID      string
	RequestContextActorID string
	ExecutedAt            time.Time
}

type TwoPersonApproval struct {
	RequestID                   string
	ActionKey                   string
	TargetHash                  string
	TenantID                    string
	CaseID                      string
	RequesterActorID            string
	RequesterSessionID          string
	RequesterDeviceBindingID    string
	ApproverActorID             string
	ApproverSessionID           string
	ApproverDeviceBindingID     string
	RequesterStepUpTokenJTIHash []byte
	ApproverStepUpTokenJTIHash  []byte
	Status                      string
	CreatedAt                   time.Time
	ExpiresAt                   time.Time
	ApprovedAt                  time.Time
	ExecutedAt                  time.Time
	ReasonCode                  string
}

func EvaluateTwoPersonPolicy(input TwoPersonPolicyInput) AuthorizationDecision {
	required := false
	switch input.Policy {
	case TwoPersonPolicyNotRequired:
		required = false
	case TwoPersonPolicyRequired:
		required = true
	case TwoPersonPolicyConditionalByPayload:
		required = input.ConditionalRequired
	default:
		required = true
	}
	if !required || input.ApprovedAvailable {
		return allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{
			"two_person_policy": input.Policy,
			"approval_required": required,
		})
	}
	return twoPersonRequiredDecision("approval_missing")
}

func EvaluateActionTwoPersonPolicy(action StepUpAction, conditionalRequired bool, approvedAvailable bool) AuthorizationDecision {
	policy := action.TwoPersonPolicy
	if action.ProofPolicy == ProofPolicyStaffStrongPlusTwoPerson && policy == TwoPersonPolicyNotRequired {
		policy = TwoPersonPolicyRequired
	}
	return EvaluateTwoPersonPolicy(TwoPersonPolicyInput{
		Policy:              policy,
		ConditionalRequired: conditionalRequired,
		ApprovedAvailable:   approvedAvailable,
	})
}

func ValidateTwoPersonSeparation(requester TwoPersonActorEvidence, approver TwoPersonActorEvidence) AuthorizationDecision {
	requester.ActorID = strings.TrimSpace(requester.ActorID)
	requester.SessionID = strings.TrimSpace(requester.SessionID)
	requester.DeviceBindingID = strings.TrimSpace(requester.DeviceBindingID)
	approver.ActorID = strings.TrimSpace(approver.ActorID)
	approver.SessionID = strings.TrimSpace(approver.SessionID)
	approver.DeviceBindingID = strings.TrimSpace(approver.DeviceBindingID)

	switch {
	case requester.ActorID == "" || requester.SessionID == "" || requester.DeviceBindingID == "" ||
		approver.ActorID == "" || approver.SessionID == "" || approver.DeviceBindingID == "":
		return twoPersonSameActorDecision("evidence_missing")
	case requester.ActorID == approver.ActorID:
		return twoPersonSameActorDecision("same_actor")
	case requester.SessionID == approver.SessionID:
		return twoPersonSameActorDecision("same_session")
	case requester.DeviceBindingID == approver.DeviceBindingID:
		return twoPersonSameActorDecision("same_device")
	default:
		return allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{"two_person_separation": "independent"})
	}
}

func ValidateTwoPersonApprovalCreateRequest(request TwoPersonApprovalCreateRequest) error {
	tenantID := strings.TrimSpace(request.TenantID)
	caseID := strings.TrimSpace(request.CaseID)
	targetHash := strings.TrimSpace(request.TargetHash)
	if !uuidStringPattern.MatchString(strings.TrimSpace(request.RequestID)) {
		return errors.New("two-person approval request_id is required")
	}
	if err := ValidateStepUpAction(request.Action); err != nil {
		return err
	}
	if !request.Action.MayRequireTwoPersonApproval() {
		return errors.New("two-person approval action does not require approval")
	}
	if targetHash == "" {
		return errors.New("two-person approval target_hash is required")
	}
	if request.Action.TargetBinding == TargetBindingTenant && tenantID == "" {
		return errors.New("tenant-scoped two-person approval tenant is required")
	}
	if request.Action.TargetBinding == TargetBindingCase && caseID == "" {
		return errors.New("case-scoped two-person approval case is required")
	}
	if tenantID != strings.TrimSpace(request.Requester.TenantID) {
		return errors.New("two-person approval tenant mismatch")
	}
	if len(request.RequesterStepUpTokenJTIHash) == 0 || len(request.RequesterStepUpProof.JTIHash) == 0 {
		return ErrTwoPersonRequesterProofMissing
	}
	if err := validateTokenDigest("requester_step_up_token_jti_hash", request.RequesterStepUpTokenJTIHash, true); err != nil {
		return err
	}
	if err := validateTwoPersonProofBinding("requester", request.RequesterStepUpProof, request.Requester, request.Action.ActionKey, request.Action.Capability, targetHash, tenantID, caseID); err != nil {
		return err
	}
	if !bytes.Equal(request.RequesterStepUpTokenJTIHash, request.RequesterStepUpProof.JTIHash) {
		return errors.New("requester step-up proof hash mismatch")
	}
	if request.CreatedAt.IsZero() || request.ExpiresAt.IsZero() || !request.ExpiresAt.After(request.CreatedAt) {
		return errors.New("two-person approval expiry is invalid")
	}
	if err := validateTwoPersonAuthContext(request.Requester, request.Action.Capability, request.CreatedAt, caseID); err != nil {
		return err
	}
	if request.ExpiresAt.Sub(request.CreatedAt) > TwoPersonApprovalMaxTTL {
		return errors.New("two-person approval expiry exceeds 15 minutes")
	}
	return nil
}

func ValidateTwoPersonApprovalApproveRequest(request TwoPersonApprovalApproveRequest) AuthorizationDecision {
	if !uuidStringPattern.MatchString(strings.TrimSpace(request.RequestID)) {
		return stepUpProofDenied(CodeStepUpProofInvalid, "request_context_missing")
	}
	if strings.TrimSpace(request.TargetHash) == "" {
		return targetMismatchDecision("target_hash_missing")
	}
	if strings.TrimSpace(request.Approver.TenantID) != "" &&
		strings.TrimSpace(request.ApproverStepUpProof.CaseID) != "" &&
		strings.TrimSpace(request.ExpectedActionKey) == "" {
		return stepUpProofDenied(CodeStepUpProofInvalid, "expected_action_key_missing")
	}
	if err := validateTwoPersonAuthContext(request.Approver, CapabilityGovernanceApprovalApprove, request.ApprovedAt, strings.TrimSpace(request.ApproverStepUpProof.CaseID)); err != nil {
		return denyAuthorization(CodeCapabilityDenied, DenialReasonCapabilityMissing, string(EventAuthStepUpDenied), map[string]any{
			"two_person_approval": err.Error(),
		})
	}
	if err := validateTokenDigest("approver_step_up_token_jti_hash", request.ApproverStepUpTokenJTIHash, true); err != nil {
		return stepUpProofDenied(CodeStepUpRequired, "approver_proof_missing")
	}
	approverProofTargetHash := strings.TrimSpace(request.ApproverStepUpProof.TargetHash)
	if approverProofTargetHash == "" {
		return stepUpProofDenied(CodeStepUpProofInvalid, "approver_proof_target_missing")
	}
	if err := validateTwoPersonProofBinding("approver", request.ApproverStepUpProof, request.Approver, StepUpActionTwoPersonApprove, CapabilityGovernanceApprovalApprove, approverProofTargetHash, strings.TrimSpace(request.Approver.TenantID), strings.TrimSpace(request.ApproverStepUpProof.CaseID)); err != nil {
		return twoPersonProofBindingDenied(err)
	}
	if !bytes.Equal(request.ApproverStepUpTokenJTIHash, request.ApproverStepUpProof.JTIHash) {
		return stepUpProofDenied(CodeStepUpProofInvalid, "approver_proof_hash_mismatch")
	}
	return allowAuthorization(string(EventAuthTwoPersonApproved), map[string]any{"approval_request": "valid"})
}

func twoPersonRequiredDecision(reason string) AuthorizationDecision {
	return denyAuthorization(CodeTwoPersonRequired, DenialReasonTwoPersonRequired, string(EventAuthStepUpDenied), map[string]any{
		"two_person_approval": reason,
	})
}

func twoPersonSameActorDecision(reason string) AuthorizationDecision {
	return denyAuthorization(CodeTwoPersonSameActorDenied, DenialReasonSameActorDenied, string(EventAuthStepUpDenied), map[string]any{
		"two_person_approval": reason,
	})
}

func validateTwoPersonAuthContext(context AuthContext, capability string, decisionAt time.Time, caseID string) error {
	if strings.TrimSpace(context.ActorID) == "" || strings.TrimSpace(context.SessionID) == "" || strings.TrimSpace(context.DeviceBindingID) == "" {
		return errors.New("auth context actor session and device are required")
	}
	if context.ActorType != ActorTypeTenantMember && context.ActorType != ActorTypePlatformMember {
		return errors.New("two-person approval requires staff actor")
	}
	if context.ActorType == ActorTypeTenantMember && strings.TrimSpace(context.TenantID) == "" {
		return errors.New("tenant member two-person approval tenant is required")
	}
	if !context.Capabilities.HasExactCapability(capability) {
		return errors.New("required capability missing")
	}
	if context.Capabilities.ActorID != "" && context.Capabilities.ActorID != context.ActorID {
		return errors.New("capability snapshot actor mismatch")
	}
	if context.Capabilities.ActorType != "" && context.Capabilities.ActorType != context.ActorType {
		return errors.New("capability snapshot actor type mismatch")
	}
	if context.Capabilities.TenantID != context.TenantID {
		return errors.New("capability snapshot tenant mismatch")
	}
	if strings.TrimSpace(caseID) != "" && strings.TrimSpace(context.Capabilities.CaseID) != strings.TrimSpace(caseID) {
		return errors.New("capability snapshot case mismatch")
	}
	if context.Capabilities.LoadedAt.IsZero() {
		return errors.New("capability snapshot missing")
	}
	if !context.Capabilities.ExpiresAt.IsZero() {
		if decisionAt.IsZero() || !context.Capabilities.ExpiresAt.After(decisionAt.UTC()) {
			return errors.New("capability snapshot expired")
		}
	}
	return nil
}

func validateTwoPersonProofBinding(role string, proof TwoPersonStepUpProofBinding, actor AuthContext, actionKey string, capability string, targetHash string, tenantID string, caseID string) error {
	if err := validateTokenDigest(role+"_step_up_token_jti_hash", proof.JTIHash, true); err != nil {
		return err
	}
	if strings.TrimSpace(proof.ActionKey) != strings.TrimSpace(actionKey) {
		return errors.New(role + " proof action mismatch")
	}
	if strings.TrimSpace(proof.Capability) != strings.TrimSpace(capability) {
		return errors.New(role + " proof capability mismatch")
	}
	if strings.TrimSpace(proof.TargetHash) != strings.TrimSpace(targetHash) {
		return errors.New(role + " proof target mismatch")
	}
	if strings.TrimSpace(proof.TenantID) != strings.TrimSpace(tenantID) {
		return errors.New(role + " proof tenant mismatch")
	}
	if strings.TrimSpace(proof.CaseID) != strings.TrimSpace(caseID) {
		return errors.New(role + " proof case mismatch")
	}
	if strings.TrimSpace(proof.ActorID) != strings.TrimSpace(actor.ActorID) {
		return errors.New(role + " proof actor mismatch")
	}
	if strings.TrimSpace(proof.SessionID) != strings.TrimSpace(actor.SessionID) {
		return errors.New(role + " proof session mismatch")
	}
	if strings.TrimSpace(proof.DeviceBindingID) != strings.TrimSpace(actor.DeviceBindingID) {
		return errors.New(role + " proof device mismatch")
	}
	return nil
}

func twoPersonProofBindingDenied(err error) AuthorizationDecision {
	reason := err.Error()
	if strings.Contains(reason, "target") || strings.Contains(reason, "tenant") || strings.Contains(reason, "case") {
		return targetMismatchDecision("two_person_proof_binding_mismatch")
	}
	return stepUpProofDenied(CodeStepUpProofInvalid, "two_person_proof_binding_invalid")
}

func validateTokenDigest(field string, value []byte, required bool) error {
	if len(value) == 0 && !required {
		return nil
	}
	if len(value) != 32 {
		return errors.New(field + " must be 32 bytes")
	}
	if bytes.Equal(value, make([]byte, 32)) {
		return errors.New(field + " must be non-zero")
	}
	return nil
}

func authContextTwoPersonEvidence(context AuthContext) TwoPersonActorEvidence {
	return TwoPersonActorEvidence{
		ActorID:         context.ActorID,
		SessionID:       context.SessionID,
		DeviceBindingID: context.DeviceBindingID,
	}
}
