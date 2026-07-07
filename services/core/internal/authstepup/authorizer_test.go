package authstepup

import (
	"testing"
	"time"
)

func TestAuthorizerRequiresExactCapabilityNotDisplayRole(t *testing.T) {
	snapshot := CapabilitySnapshot{
		ActorID:      "actor-1",
		ActorType:    ActorTypePlatformMember,
		DisplayRoles: []string{"role:platform_admin", "support_lead"},
		Capabilities: []string{"support.case.read"},
	}

	if !snapshot.HasExactCapability("support.case.read") {
		t.Fatalf("expected exact capability to be present")
	}

	decision := snapshot.RequireExactCapability("support.case.write")
	if decision.Allowed {
		t.Fatalf("display roles must not satisfy missing capability: %#v", decision)
	}
	if decision.Code != CodePermissionDenied || decision.AuditEvent != AuditEventCapabilityDenied {
		t.Fatalf("decision = %#v", decision)
	}
}

func TestAuthorizerDoesNotTreatKratosAssuranceAsProtectedActionAuthorization(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	hasher := testReferenceHasher(t)
	authContext := AuthContext{
		ActorID:             "actor-1",
		ActorType:           ActorTypeCustomer,
		TenantID:            "tenant-1",
		KratosSessionIDHash: hasher.KratosSessionHash("kratos-session-ref-001"),
		SessionID:           "zapna-session-1",
		DeviceBindingID:     "device-1",
		AssuranceLevel:      AssuranceLevel2,
		ProofMethods:        []ProofMethod{ProofMethodOTP},
		Capabilities: CapabilitySnapshot{
			ActorID:      "actor-1",
			ActorType:    ActorTypeCustomer,
			TenantID:     "tenant-1",
			Capabilities: []string{"account.delete"},
			LoadedAt:     now.Add(-2 * time.Minute),
			ExpiresAt:    now.Add(30 * time.Minute),
		},
	}

	decision := authContext.EvaluateProtectedActionReadiness(ProtectedActionChecks{
		ActionKey:          StepUpActionAccountDelete,
		Capability:         "account.delete",
		ChallengeCreatedAt: now.Add(-time.Minute),
		ProofTime:          now,
		ProofMaxAge:        5 * time.Minute,
		Now:                now.Add(time.Minute),
	})

	if decision.Allowed {
		t.Fatalf("AAL2 proof evidence alone must not authorize protected action execution: %#v", decision)
	}
	if decision.Code != CodeStepUpRequired {
		t.Fatalf("Code = %q, want %q", decision.Code, CodeStepUpRequired)
	}
	for _, required := range []string{
		"registry",
		"target",
		"tenant",
		"device",
		"phone_risk",
		"nonce",
		"token_state",
		"audit",
	} {
		if !decision.HasMissingPrerequisite(required) {
			t.Fatalf("missing protected-action prerequisite %q in %#v", required, decision.SafeDiff)
		}
	}
}

func TestAuthorizerRequiresFreshProofForProtectedActionReadiness(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	authContext := AuthContext{
		ActorID:             "actor-1",
		ActorType:           ActorTypeCustomer,
		TenantID:            "tenant-1",
		KratosSessionIDHash: testReferenceHasher(t).KratosSessionHash("kratos-session-ref-001"),
		SessionID:           "zapna-session-1",
		DeviceBindingID:     "device-1",
		AssuranceLevel:      AssuranceLevel2,
		ProofMethods:        []ProofMethod{ProofMethodOTP},
		Capabilities: CapabilitySnapshot{
			ActorID:      "actor-1",
			ActorType:    ActorTypeCustomer,
			TenantID:     "tenant-1",
			Capabilities: []string{"account.delete"},
			LoadedAt:     now.Add(-2 * time.Minute),
			ExpiresAt:    now.Add(30 * time.Minute),
		},
	}

	missingProof := completeProtectedActionChecks()
	missingProof.ProofTime = time.Time{}

	proofBeforeChallenge := completeProtectedActionChecks()
	proofBeforeChallenge.ChallengeCreatedAt = now.Add(-time.Minute)
	proofBeforeChallenge.ProofTime = now.Add(-2 * time.Minute)
	proofBeforeChallenge.Now = now

	staleProof := completeProtectedActionChecks()
	staleProof.ChallengeCreatedAt = now.Add(-30 * time.Minute)
	staleProof.ProofTime = now.Add(-10 * time.Minute)
	staleProof.ProofMaxAge = 5 * time.Minute
	staleProof.Now = now

	futureProof := completeProtectedActionChecks()
	futureProof.ProofTime = now.Add(time.Minute)
	futureProof.Now = now

	tests := []struct {
		name   string
		checks ProtectedActionChecks
	}{
		{
			name:   "missing proof timestamp",
			checks: missingProof,
		},
		{
			name:   "proof before challenge",
			checks: proofBeforeChallenge,
		},
		{
			name:   "stale proof",
			checks: staleProof,
		},
		{
			name:   "future proof",
			checks: futureProof,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := authContext.EvaluateProtectedActionReadiness(test.checks)
			if decision.Allowed {
				t.Fatalf("expected stale or missing proof to deny, got %#v", decision)
			}
			if decision.Code != CodeStepUpRequired || !decision.HasMissingPrerequisite("proof") {
				t.Fatalf("decision = %#v", decision)
			}
		})
	}
}

func TestAuthorizerAllowsProtectedActionOnlyAfterAllLocalChecks(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	authContext := AuthContext{
		ActorID:             "actor-1",
		ActorType:           ActorTypeCustomer,
		TenantID:            "tenant-1",
		KratosSessionIDHash: testReferenceHasher(t).KratosSessionHash("kratos-session-ref-001"),
		SessionID:           "zapna-session-1",
		DeviceBindingID:     "device-1",
		AssuranceLevel:      AssuranceLevel2,
		ProofMethods:        []ProofMethod{ProofMethodOTP},
		Capabilities: CapabilitySnapshot{
			ActorID:      "actor-1",
			ActorType:    ActorTypeCustomer,
			TenantID:     "tenant-1",
			Capabilities: []string{"account.delete"},
			LoadedAt:     now.Add(-2 * time.Minute),
			ExpiresAt:    now.Add(30 * time.Minute),
		},
	}
	checks := completeProtectedActionChecks()
	checks.ProtectedRouteKey = "/v1/customer/account/delete"
	checks.ChallengeCreatedAt = now.Add(-time.Minute)
	checks.ProofTime = now
	checks.ProofMaxAge = 5 * time.Minute
	checks.Now = now.Add(time.Minute)

	decision := authContext.EvaluateProtectedActionReadiness(checks)

	if !decision.Allowed {
		t.Fatalf("expected all local checks plus exact capability to authorize readiness, got %#v", decision)
	}
}

func TestAuthorizerRejectsWrongActorOrTenantCapabilitySnapshot(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	baseContext := AuthContext{
		ActorID:             "actor-1",
		ActorType:           ActorTypeTenantMember,
		TenantID:            "tenant-1",
		KratosSessionIDHash: testReferenceHasher(t).KratosSessionHash("kratos-session-ref-001"),
		SessionID:           "zapna-session-1",
		DeviceBindingID:     "device-1",
		AssuranceLevel:      AssuranceLevel2,
		ProofMethods:        []ProofMethod{ProofMethodOTP},
		Capabilities: CapabilitySnapshot{
			ActorID:      "actor-1",
			ActorType:    ActorTypeTenantMember,
			TenantID:     "tenant-1",
			Capabilities: []string{"tenant.payout.write"},
			LoadedAt:     now.Add(-2 * time.Minute),
			ExpiresAt:    now.Add(30 * time.Minute),
		},
	}
	checks := completeProtectedActionChecks()
	checks.Capability = "tenant.payout.write"
	checks.Now = now
	checks.ProofTime = now.Add(-time.Minute)
	checks.ChallengeCreatedAt = now.Add(-2 * time.Minute)

	for _, test := range []struct {
		name   string
		mutate func(*CapabilitySnapshot)
		reason string
	}{
		{name: "actor", mutate: func(s *CapabilitySnapshot) { s.ActorID = "actor-2" }, reason: "actor_mismatch"},
		{name: "tenant", mutate: func(s *CapabilitySnapshot) { s.TenantID = "tenant-2" }, reason: "tenant_mismatch"},
		{name: "expired", mutate: func(s *CapabilitySnapshot) { s.ExpiresAt = now.Add(-time.Second) }, reason: "expired"},
	} {
		t.Run(test.name, func(t *testing.T) {
			authContext := baseContext
			test.mutate(&authContext.Capabilities)

			decision := authContext.EvaluateProtectedActionReadiness(checks)
			if decision.Allowed {
				t.Fatalf("mismatched snapshot authorized protected action: %#v", decision)
			}
			if decision.SafeDiff["capability_snapshot"] != test.reason {
				t.Fatalf("decision = %#v, want capability_snapshot=%s", decision, test.reason)
			}
		})
	}
}

func completeProtectedActionChecks() ProtectedActionChecks {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	return ProtectedActionChecks{
		ActionKey:          StepUpActionAccountDelete,
		Capability:         "account.delete",
		Registry:           VerifiedRegistry("registry-version:v1"),
		Target:             VerifiedTarget("target-hash:account-1"),
		Tenant:             VerifiedTenant("tenant:tenant-1"),
		Device:             VerifiedDevice("device:device-1"),
		PhoneRisk:          VerifiedPhoneRisk("phone-risk:allowed"),
		Nonce:              VerifiedNonce("nonce-hash:nonce-1"),
		TokenState:         VerifiedTokenState("token-state:usable"),
		Audit:              VerifiedAudit("audit-event:auth.step_up.verify"),
		ChallengeCreatedAt: now.Add(-time.Minute),
		ProofTime:          now,
		ProofMaxAge:        5 * time.Minute,
		Now:                now.Add(time.Minute),
	}
}
