package authstepup

import (
	"context"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
)

func TestTwoPersonPolicyDecisionRequiresApprovalOnlyWhenPolicyRequiresIt(t *testing.T) {
	tests := []struct {
		name                string
		policy              TwoPersonPolicy
		conditionalRequired bool
		approvedAvailable   bool
		wantAllowed         bool
		wantCode            string
	}{
		{name: "not required", policy: TwoPersonPolicyNotRequired, wantAllowed: true},
		{name: "required missing approval", policy: TwoPersonPolicyRequired, wantCode: CodeTwoPersonRequired},
		{name: "required approved", policy: TwoPersonPolicyRequired, approvedAvailable: true, wantAllowed: true},
		{name: "conditional not triggered", policy: TwoPersonPolicyConditionalByPayload, wantAllowed: true},
		{name: "conditional triggered missing approval", policy: TwoPersonPolicyConditionalByPayload, conditionalRequired: true, wantCode: CodeTwoPersonRequired},
		{name: "conditional triggered approved", policy: TwoPersonPolicyConditionalByPayload, conditionalRequired: true, approvedAvailable: true, wantAllowed: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := EvaluateTwoPersonPolicy(TwoPersonPolicyInput{
				Policy:              test.policy,
				ConditionalRequired: test.conditionalRequired,
				ApprovedAvailable:   test.approvedAvailable,
			})
			if decision.Allowed != test.wantAllowed || decision.Code != test.wantCode {
				t.Fatalf("decision = %#v, want allowed=%t code=%q", decision, test.wantAllowed, test.wantCode)
			}
		})
	}
}

func TestTwoPersonApproverMustBeIndependentFromRequester(t *testing.T) {
	requester := TwoPersonActorEvidence{
		ActorID:         "11111111-1111-4111-8111-111111111111",
		SessionID:       "zs_11111111-22222222-33333333-44444444",
		DeviceBindingID: "55555555-5555-4555-8555-555555555555",
	}
	independent := TwoPersonActorEvidence{
		ActorID:         "22222222-2222-4222-8222-222222222222",
		SessionID:       "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd",
		DeviceBindingID: "66666666-6666-4666-8666-666666666666",
	}

	if decision := ValidateTwoPersonSeparation(requester, independent); !decision.Allowed {
		t.Fatalf("independent approver denied: %#v", decision)
	}

	for _, test := range []struct {
		name     string
		approver TwoPersonActorEvidence
	}{
		{name: "same actor", approver: TwoPersonActorEvidence{ActorID: requester.ActorID, SessionID: independent.SessionID, DeviceBindingID: independent.DeviceBindingID}},
		{name: "same session", approver: TwoPersonActorEvidence{ActorID: independent.ActorID, SessionID: requester.SessionID, DeviceBindingID: independent.DeviceBindingID}},
		{name: "same device", approver: TwoPersonActorEvidence{ActorID: independent.ActorID, SessionID: independent.SessionID, DeviceBindingID: requester.DeviceBindingID}},
	} {
		t.Run(test.name, func(t *testing.T) {
			decision := ValidateTwoPersonSeparation(requester, test.approver)
			if decision.Allowed || decision.Code != CodeTwoPersonSameActorDenied {
				t.Fatalf("decision = %#v, want %s", decision, CodeTwoPersonSameActorDenied)
			}
		})
	}
}

func TestTwoPersonApprovalValidationRequiresBoundProofAndShortExpiry(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	request := validTwoPersonApprovalCreateRequest(now)
	if err := ValidateTwoPersonApprovalCreateRequest(request); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}

	missingProof := request
	missingProof.RequesterStepUpTokenJTIHash = nil
	if err := ValidateTwoPersonApprovalCreateRequest(missingProof); err == nil {
		t.Fatalf("missing requester step-up token hash was accepted")
	}

	tooLong := request
	tooLong.ExpiresAt = now.Add(16 * time.Minute)
	if err := ValidateTwoPersonApprovalCreateRequest(tooLong); err == nil {
		t.Fatalf("approval expiry beyond 15 minutes was accepted")
	}

	wrongTarget := request
	wrongTarget.RequesterStepUpProof.TargetHash = "v1:target:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if err := ValidateTwoPersonApprovalCreateRequest(wrongTarget); err == nil {
		t.Fatalf("requester proof bound to a different target was accepted")
	}

	wrongAction := request
	wrongAction.RequesterStepUpProof.ActionKey = StepUpActionSessionLogoutAll
	if err := ValidateTwoPersonApprovalCreateRequest(wrongAction); err == nil {
		t.Fatalf("requester proof bound to a different action was accepted")
	}
}

func TestTwoPersonApprovalValidationFailsClosedForTenantMembersWithoutTenant(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	request := validTwoPersonApprovalCreateRequest(now)
	request.Action.TargetBinding = TargetBindingTenant
	request.Requester.ActorType = ActorTypeTenantMember
	request.Requester.TenantID = ""
	request.Requester.Capabilities.ActorType = ActorTypeTenantMember
	request.Requester.Capabilities.TenantID = ""
	request.RequesterStepUpProof.ActorID = request.Requester.ActorID
	request.RequesterStepUpProof.TenantID = ""

	if err := ValidateTwoPersonApprovalCreateRequest(request); err == nil {
		t.Fatalf("tenant-member two-person approval without tenant was accepted")
	}
}

func TestTwoPersonApprovalValidationFailsClosedForCaseActionsWithoutCase(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	request := validTwoPersonApprovalCreateRequest(now)
	request.Action.ActionKey = StepUpActionLegalHoldWrite
	request.Action.Capability = "legal_hold.write"
	request.Action.TargetBinding = TargetBindingCase
	request.Action.RoutePatterns = []string{"POST /v1/admin/legal-holds"}
	request.Requester.Capabilities.Capabilities = []string{request.Action.Capability}
	request.RequesterStepUpProof.ActionKey = request.Action.ActionKey
	request.RequesterStepUpProof.Capability = request.Action.Capability

	if err := ValidateTwoPersonApprovalCreateRequest(request); err == nil {
		t.Fatalf("case-bound approval without case_id was accepted")
	}

	request.CaseID = "99999999-9999-4999-8999-999999999999"
	request.RequesterStepUpProof.CaseID = request.CaseID
	if err := ValidateTwoPersonApprovalCreateRequest(request); err == nil {
		t.Fatalf("case-bound approval without case capability binding was accepted")
	}

	request.Requester.Capabilities.CaseID = request.CaseID
	if err := ValidateTwoPersonApprovalCreateRequest(request); err != nil {
		t.Fatalf("case-bound approval with matching case capability rejected: %v", err)
	}
}

func TestTwoPersonApprovalValidationRejectsExpiredCapabilitySnapshots(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	request := validTwoPersonApprovalCreateRequest(now)
	request.Requester.Capabilities.ExpiresAt = now.Add(-time.Second)
	if err := ValidateTwoPersonApprovalCreateRequest(request); err == nil {
		t.Fatalf("requester with expired capability snapshot was accepted")
	}

	targetHash := "v1:target:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	approver := staffAuthContext(now, "22222222-2222-4222-8222-222222222222", "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd", "66666666-6666-4666-8666-666666666666", CapabilityGovernanceApprovalApprove)
	approver.Capabilities.ExpiresAt = now.Add(-time.Second)
	approveRequest := TwoPersonApprovalApproveRequest{
		RequestID:                  "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		TargetHash:                 targetHash,
		Approver:                   approver,
		ApproverStepUpTokenJTIHash: testDigest("approver-step-up-jti"),
		ApproverStepUpProof: TwoPersonStepUpProofBinding{
			JTIHash:         testDigest("approver-step-up-jti"),
			ActionKey:       StepUpActionTwoPersonApprove,
			Capability:      CapabilityGovernanceApprovalApprove,
			TargetHash:      targetHash,
			ActorID:         approver.ActorID,
			SessionID:       approver.SessionID,
			DeviceBindingID: approver.DeviceBindingID,
		},
		ApprovedAt: now,
	}
	if decision := ValidateTwoPersonApprovalApproveRequest(approveRequest); decision.Allowed || decision.Code != CodeCapabilityDenied {
		t.Fatalf("expired approver capability decision = %#v, want %s", decision, CodeCapabilityDenied)
	}
}

func TestTwoPersonApprovalStoreMapsMissingRequesterProofToStepUpRequired(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	request := validTwoPersonApprovalCreateRequest(now)
	request.RequesterStepUpTokenJTIHash = nil
	request.RequesterStepUpProof.JTIHash = nil

	store := NewPostgresTwoPersonApprovalStore(struct{}{}, &audit.MemorySecurityEventWriter{})
	_, decision, err := store.RequestTwoPersonApproval(context.Background(), request)
	if err != nil {
		t.Fatalf("RequestTwoPersonApproval returned error before validation decision: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpRequired {
		t.Fatalf("missing requester proof decision = %#v, want %s", decision, CodeStepUpRequired)
	}
}

func TestTwoPersonApproverValidationRequiresApprovalProofBinding(t *testing.T) {
	now := time.Date(2026, 6, 30, 10, 0, 0, 0, time.UTC)
	targetHash := "v1:target:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	approvalProofTargetHash := "v1:two_person_approval:ccccccccccccccccccccccccccccccccccccccccccc"
	approver := staffAuthContext(now, "22222222-2222-4222-8222-222222222222", "zs_aaaaaaaa-bbbbbbbb-cccccccc-dddddddd", "66666666-6666-4666-8666-666666666666", CapabilityGovernanceApprovalApprove)
	request := TwoPersonApprovalApproveRequest{
		RequestID:                  "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		TargetHash:                 targetHash,
		Approver:                   approver,
		ApproverStepUpTokenJTIHash: testDigest("approver-step-up-jti"),
		ApproverStepUpProof: TwoPersonStepUpProofBinding{
			JTIHash:         testDigest("approver-step-up-jti"),
			ActionKey:       StepUpActionTwoPersonApprove,
			Capability:      CapabilityGovernanceApprovalApprove,
			TargetHash:      approvalProofTargetHash,
			ActorID:         approver.ActorID,
			SessionID:       approver.SessionID,
			DeviceBindingID: approver.DeviceBindingID,
		},
		ApprovedAt: now,
	}
	if decision := ValidateTwoPersonApprovalApproveRequest(request); !decision.Allowed {
		t.Fatalf("valid approver proof rejected: %#v", decision)
	}

	combinedScope := request
	combinedScope.Approver.TenantID = "33333333-3333-4333-8333-333333333333"
	combinedScope.Approver.Capabilities.TenantID = combinedScope.Approver.TenantID
	combinedScope.Approver.Capabilities.CaseID = "44444444-4444-4444-8444-444444444444"
	combinedScope.ApproverStepUpProof.TenantID = combinedScope.Approver.TenantID
	combinedScope.ApproverStepUpProof.CaseID = combinedScope.Approver.Capabilities.CaseID
	if decision := ValidateTwoPersonApprovalApproveRequest(combinedScope); decision.Allowed || decision.Code != CodeStepUpProofInvalid {
		t.Fatalf("combined scope without expected action decision = %#v, want %s", decision, CodeStepUpProofInvalid)
	}
	combinedScope.ExpectedActionKey = V2029UploadSupportBindAction
	if decision := ValidateTwoPersonApprovalApproveRequest(combinedScope); !decision.Allowed {
		t.Fatalf("combined scope with expected action rejected: %#v", decision)
	}

	wrongAction := request
	wrongAction.ApproverStepUpProof.ActionKey = StepUpActionSessionLogoutAll
	if decision := ValidateTwoPersonApprovalApproveRequest(wrongAction); decision.Allowed || decision.Code != CodeStepUpProofInvalid {
		t.Fatalf("wrong approver proof action decision = %#v, want %s", decision, CodeStepUpProofInvalid)
	}

	missingProofTarget := request
	missingProofTarget.ApproverStepUpProof.TargetHash = ""
	if decision := ValidateTwoPersonApprovalApproveRequest(missingProofTarget); decision.Allowed || decision.Code != CodeStepUpProofInvalid {
		t.Fatalf("missing approver proof target decision = %#v, want %s", decision, CodeStepUpProofInvalid)
	}
}

func validTwoPersonApprovalCreateRequest(now time.Time) TwoPersonApprovalCreateRequest {
	action := StepUpAction{
		ActionKey:         StepUpActionPlatformConfigPricingWrite,
		OwnerSpecID:       "V2-030/V2-039",
		Capability:        "platform.config.pricing.write",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"PUT /v1/platform/config/pricing/{key}"},
		AuditEvent:        string(EventAuthStepUpDenied),
		Enabled:           true,
		EnforcementMode:   EnforcementModeEnforce,
		RegistryVersion:   7,
	}
	requester := staffAuthContext(now, "11111111-1111-4111-8111-111111111111", "zs_11111111-22222222-33333333-44444444", "55555555-5555-4555-8555-555555555555", action.Capability)
	jtiHash := testDigest("requester-step-up-jti")
	targetHash := "v1:target:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	return TwoPersonApprovalCreateRequest{
		RequestID:                   "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		Action:                      action,
		TargetHash:                  targetHash,
		Requester:                   requester,
		RequesterStepUpTokenJTIHash: jtiHash,
		RequesterStepUpProof: TwoPersonStepUpProofBinding{
			JTIHash:         jtiHash,
			ActionKey:       action.ActionKey,
			Capability:      action.Capability,
			TargetHash:      targetHash,
			ActorID:         requester.ActorID,
			SessionID:       requester.SessionID,
			DeviceBindingID: requester.DeviceBindingID,
		},
		CreatedAt: now,
		ExpiresAt: now.Add(15 * time.Minute),
	}
}

func staffAuthContext(now time.Time, actorID string, sessionID string, deviceBindingID string, capabilities ...string) AuthContext {
	return AuthContext{
		ActorID:         actorID,
		ActorType:       ActorTypePlatformMember,
		SessionID:       sessionID,
		DeviceBindingID: deviceBindingID,
		AssuranceLevel:  AssuranceLevel2,
		ProofMethods:    []ProofMethod{ProofMethodWebAuthn},
		Capabilities: CapabilitySnapshot{
			ActorID:      actorID,
			ActorType:    ActorTypePlatformMember,
			Capabilities: append([]string(nil), capabilities...),
			Version:      "test",
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(time.Minute),
		},
	}
}
