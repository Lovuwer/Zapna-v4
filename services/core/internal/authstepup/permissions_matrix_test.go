package authstepup_test

import (
	"slices"
	"testing"
	"time"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authstepup/testfixtures"
)

func TestPermissionsMatrixCoversEveryV2026SpecRow(t *testing.T) {
	rows := testfixtures.PermissionMatrixRows()
	want := []string{
		"login_proof_request",
		"identity_context",
		"challenge_create",
		"proof_verify",
		"token_consume",
		"two_person_approval",
		"support_recovery_unlock",
		"phone_blocklist_write",
		"read_another_actor_sessions",
		"revoke_another_actor_session",
		"registry_migration_ownership",
	}
	seen := map[string]testfixtures.PermissionMatrixRow{}
	for _, row := range rows {
		if row.Name == "" || row.Surface == "" {
			t.Fatalf("permission row missing review label: %#v", row)
		}
		if row.RequiresAudit && row.ExpectedAuditEvent == "" {
			t.Fatalf("%s requires audit but has no expected audit event", row.Name)
		}
		if len(row.ExpectedDenialCodes) == 0 {
			t.Fatalf("%s does not document explicit deny outcomes", row.Name)
		}
		seen[row.Name] = row
	}
	for _, name := range want {
		if _, ok := seen[name]; !ok {
			t.Fatalf("permission matrix missing %s", name)
		}
	}
	if len(seen) != len(want) {
		t.Fatalf("permission matrix has %d rows, want %d: %#v", len(seen), len(want), seen)
	}
}

func TestRegistryBackedPermissionRowsMatchGeneratedMetadata(t *testing.T) {
	for _, row := range testfixtures.PermissionMatrixRows() {
		if row.ActionKey == "" {
			continue
		}
		metadata, ok := authstepup.GeneratedStepUpActionMetadataByKey(row.ActionKey)
		if !ok {
			t.Fatalf("%s action %q missing from generated metadata", row.Name, row.ActionKey)
		}
		if row.Capability != metadata.Capability {
			t.Fatalf("%s capability = %s, want %s", row.Name, row.Capability, metadata.Capability)
		}
		if row.ProofPolicy != metadata.ProofPolicy {
			t.Fatalf("%s proof policy = %s, want %s", row.Name, row.ProofPolicy, metadata.ProofPolicy)
		}
		if row.TargetBinding != metadata.TargetBinding {
			t.Fatalf("%s target binding = %s, want %s", row.Name, row.TargetBinding, metadata.TargetBinding)
		}
		if row.TwoPersonPolicy != "" && row.TwoPersonPolicy != metadata.TwoPersonPolicy {
			t.Fatalf("%s two-person policy = %s, want %s", row.Name, row.TwoPersonPolicy, metadata.TwoPersonPolicy)
		}
		for _, actorType := range row.ActorTypes {
			if !slices.Contains(metadata.AllowedActorTypes, actorType) {
				t.Fatalf("%s actor type %s not allowed by generated metadata %#v", row.Name, actorType, metadata.AllowedActorTypes)
			}
		}
		if row.RoutePattern != "" && !slices.Contains(metadata.RoutePatterns, row.RoutePattern) && row.RoutePattern != authstepup.DefaultStepUpChallengePath && row.RoutePattern != authstepup.DefaultStepUpChallengeVerifyPath {
			t.Fatalf("%s route %s not covered by generated metadata %#v", row.Name, row.RoutePattern, metadata.RoutePatterns)
		}
	}
}

func TestCaseScopedPermissionRowsRequireCaseCapability(t *testing.T) {
	caseRows := map[string]bool{
		"support_recovery_unlock":      true,
		"read_another_actor_sessions":  true,
		"revoke_another_actor_session": true,
	}
	for _, row := range testfixtures.PermissionMatrixRows() {
		if caseRows[row.Name] && !row.RequiresCaseCapability {
			t.Fatalf("%s must require case capability", row.Name)
		}
		if row.RequiresCaseCapability && row.TargetBinding != authstepup.TargetBindingCase {
			t.Fatalf("%s requires case capability but target binding is %s", row.Name, row.TargetBinding)
		}
	}
}

func TestPermissionRowsExerciseProtectedActionReadiness(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 30, 0, 0, time.UTC)
	for _, row := range testfixtures.PermissionMatrixRows() {
		if row.ActionKey == "" {
			continue
		}
		t.Run(row.Name, func(t *testing.T) {
			authContext := testfixtures.PermissionAuthContextForRow(row, now, []string{row.Capability})
			checks := testfixtures.ReadyProtectedActionChecks(now, row.ActionKey, row.Capability)
			decision := authContext.EvaluateProtectedActionReadiness(checks)
			if !decision.Allowed || decision.AuditEvent == "" {
				t.Fatalf("ready decision = %#v, want allowed with audit event", decision)
			}

			displayRoleOnly := testfixtures.PermissionAuthContextForRow(row, now, nil)
			displayRoleOnly.Capabilities.DisplayRoles = []string{row.Capability}
			denied := displayRoleOnly.EvaluateProtectedActionReadiness(checks)
			if denied.Allowed || denied.Code != authstepup.CodePermissionDenied || denied.AuditEvent != authstepup.AuditEventCapabilityDenied {
				t.Fatalf("display-role-only decision = %#v, want exact capability denial", denied)
			}

			missingTarget := checks
			missingTarget.Target = authstepup.VerifiedTarget("")
			denied = authContext.EvaluateProtectedActionReadiness(missingTarget)
			if denied.Allowed || denied.Code != authstepup.CodeStepUpRequired || !denied.HasMissingPrerequisite("target") {
				t.Fatalf("missing target decision = %#v, want step-up-required target prerequisite denial", denied)
			}

			missingAudit := checks
			missingAudit.Audit = authstepup.VerifiedAudit("")
			denied = authContext.EvaluateProtectedActionReadiness(missingAudit)
			if denied.Allowed || denied.Code != authstepup.CodeStepUpRequired || !denied.HasMissingPrerequisite("audit") {
				t.Fatalf("missing audit decision = %#v, want audit prerequisite denial", denied)
			}

			staleProof := checks
			staleProof.ProofTime = now.Add(-10 * time.Minute)
			denied = authContext.EvaluateProtectedActionReadiness(staleProof)
			if denied.Allowed || denied.Code != authstepup.CodeStepUpRequired || !denied.HasMissingPrerequisite("proof") {
				t.Fatalf("stale proof decision = %#v, want fresh-proof prerequisite denial", denied)
			}
		})
	}
}

func TestPermissionRowsExerciseTargetAuthorityLoading(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 45, 0, 0, time.UTC)
	for _, row := range testfixtures.PermissionMatrixRows() {
		if row.ActionKey == "" {
			continue
		}
		t.Run(row.Name, func(t *testing.T) {
			loader, request, ctx := testfixtures.PermissionTargetLoaderFixture(row, now, true)
			target, decision, err := loader.Load(ctx, request)
			if err != nil {
				t.Fatalf("Load returned error: %v", err)
			}
			if !decision.Allowed || decision.AuditEvent == "" {
				t.Fatalf("target decision = %#v, want allowed with audit event", decision)
			}
			if target.Binding != row.TargetBinding || target.ActionKey != row.ActionKey || target.ActorID != request.ActorID {
				t.Fatalf("target = %#v, want binding/action/actor from row %#v", target, row)
			}

			clientHashRequest := request
			clientHashRequest.ClientTargetHash = "v1:client-supplied-target-hash"
			_, decision, err = loader.Load(ctx, clientHashRequest)
			if err != nil {
				t.Fatalf("client hash Load returned error: %v", err)
			}
			if decision.Allowed || decision.Code != authstepup.CodeStepUpTargetMismatch || decision.AuditEvent != string(authstepup.EventAuthStepUpDenied) {
				t.Fatalf("client target-hash decision = %#v, want target mismatch denial", decision)
			}

			switch row.TargetBinding {
			case authstepup.TargetBindingResource:
				crossTenant := request
				crossTenant.ActorTenantIDs = nil
				crossTenant.TenantID = "99999999-9999-4999-8999-999999999999"
				_, decision, err = loader.Load(ctx, crossTenant)
				if err != nil {
					t.Fatalf("cross-tenant resource Load returned error: %v", err)
				}
				if decision.Allowed || decision.Code != authstepup.CodeStepUpTargetNotOwned {
					t.Fatalf("cross-tenant resource decision = %#v, want target ownership denial", decision)
				}
			case authstepup.TargetBindingTenant, authstepup.TargetBindingCase:
				denyingLoader, denyingRequest, denyingCtx := testfixtures.PermissionTargetLoaderFixture(row, now, false)
				_, decision, err = denyingLoader.Load(denyingCtx, denyingRequest)
				if err != nil {
					t.Fatalf("capability-denied Load returned error: %v", err)
				}
				if decision.Allowed || decision.Code == "" || decision.AuditEvent == "" {
					t.Fatalf("capability-denied decision = %#v, want explicit denial with audit event", decision)
				}
			case authstepup.TargetBindingActor:
				actorMismatch := request
				actorMismatch.RouteTargetID = testfixtures.PlatformActorID()
				_, decision, err = loader.Load(ctx, actorMismatch)
				if err != nil {
					t.Fatalf("actor-mismatch Load returned error: %v", err)
				}
				if decision.Allowed || decision.Code != authstepup.CodeStepUpTargetNotOwned {
					t.Fatalf("actor-mismatch decision = %#v, want target ownership denial", decision)
				}
			}
		})
	}
}
