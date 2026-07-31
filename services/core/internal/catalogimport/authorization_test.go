package catalogimport

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/tenantscope"
)

func TestApproveConsumesExactV2026ProtectedResourceAuthorization(t *testing.T) {
	baseScope := validScope()
	baseScope.ActorID = "77777777-7777-4777-8777-777777777777"
	targetID := "44444444-4444-4444-8444-444444444444"
	command := validApprovalCommand(t, baseScope, targetID, 2)

	store := &recordingWorkflowStore{}
	guards := &recordingGuards{snapshot: GuardSnapshot{ApproveEnabled: true}}
	service := NewService(store, guards)
	if _, err := service.Approve(context.Background(), baseScope, command); err != nil {
		t.Fatalf("exact protected approval failed: %v", err)
	}
	if guards.calls != 1 || store.approval.authorizationHash == "" {
		t.Fatalf("protected authorization was not consumed: guards=%d command=%#v", guards.calls, store.approval)
	}

	tests := []struct {
		name    string
		scope   Scope
		command ApprovalCommand
	}{
		{name: "zero", scope: baseScope, command: func() ApprovalCommand {
			value := command
			value.Authorization = authstepup.ProtectedResourceRouteAuthorization{}
			return value
		}()},
		{name: "actor", scope: func() Scope {
			value := baseScope
			value.ActorID = "88888888-8888-4888-8888-888888888888"
			return value
		}(), command: command},
		{name: "scope", scope: func() Scope {
			value := baseScope
			value.OutletID = "99999999-9999-4999-8999-999999999999"
			return value
		}(), command: command},
		{name: "target", scope: baseScope, command: func() ApprovalCommand {
			value := command
			value.ImportRunID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
			return value
		}()},
		{name: "expected_version", scope: baseScope, command: func() ApprovalCommand {
			value := command
			value.ExpectedRunVersion = 3
			return value
		}()},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rejectedStore := &recordingWorkflowStore{}
			rejectedGuards := &recordingGuards{snapshot: GuardSnapshot{ApproveEnabled: true}}
			rejectedService := NewService(rejectedStore, rejectedGuards)
			_, err := rejectedService.Approve(context.Background(), test.scope, test.command)
			assertProblemCode(t, err, ProblemApprovalRequired)
			if rejectedGuards.calls != 0 || rejectedStore.approval.ImportRunID != "" {
				t.Fatalf("changed authorization reached guard/repository: guards=%d approval=%#v", rejectedGuards.calls, rejectedStore.approval)
			}
		})
	}
}

func validApprovalCommand(t *testing.T, scope Scope, targetID string, version uint64) ApprovalCommand {
	t.Helper()
	return ApprovalCommand{
		ImportRunID: targetID, ExpectedRunVersion: version,
		ExpectedPreviewHash: validHash(), IdempotencyKey: "approve-protected-1",
		ApprovalEvidenceRef: "approval:protected",
		Authorization:       issueCatalogImportApprovalAuthorization(t, scope, targetID, version),
	}
}

func issueCatalogImportApprovalAuthorization(
	t *testing.T,
	scope Scope,
	targetID string,
	version uint64,
) authstepup.ProtectedResourceRouteAuthorization {
	t.Helper()
	now := time.Date(2026, 8, 1, 10, 0, 0, 0, time.UTC)
	metadata, ok := authstepup.GeneratedStepUpActionMetadataByKey(authstepup.StepUpActionCatalogImportApprove)
	if !ok {
		t.Fatal("catalog import approval action metadata missing")
	}
	action := authstepup.StepUpAction{
		ActionKey: metadata.ActionKey, OwnerSpecID: metadata.OwnerSpecID,
		Capability: metadata.Capability, AllowedActorTypes: metadata.AllowedActorTypes,
		ProofPolicy: metadata.ProofPolicy, TTLSeconds: metadata.TTLSeconds,
		TargetBinding: metadata.TargetBinding, TwoPersonPolicy: metadata.TwoPersonPolicy,
		RoutePatterns: metadata.RoutePatterns, AuditEvent: metadata.AuditEvent,
		Enabled: true, EnforcementMode: authstepup.EnforcementModeEnforce, RegistryVersion: metadata.RegistryVersion,
	}
	provider, err := authstepup.NewDerivedPepperProvider("catalog-import-approval-test-pepper-reference")
	if err != nil {
		t.Fatal(err)
	}
	expectedVersion := version
	targetHash, err := authstepup.ComputeTargetHash(context.Background(), provider, authstepup.Target{
		ActionKey: action.ActionKey, ActorID: scope.ActorID,
		Binding: authstepup.TargetBindingResource, TargetType: "catalog_import_run",
		TargetID: targetID, TenantID: scope.TenantID, ExpectedVersion: &expectedVersion,
	})
	if err != nil {
		t.Fatal(err)
	}
	privateSeed := sha256.Sum256([]byte("catalog-import-approval-test-signing-key"))
	privateKey := ed25519.NewKeyFromSeed(privateSeed[:])
	signer, err := authstepup.NewStepUpTokenSigner(authstepup.StepUpTokenSignerConfig{
		Issuer: "https://catalog-import.test.invalid",
		Key: authstepup.StepUpSigningKey{
			KeyID: "catalog-import-test", Algorithm: authstepup.StepUpTokenAlgorithm,
			Audience: authstepup.StepUpTokenAudience, Use: authstepup.StepUpKeyUseSignature,
			PrivateKey: privateKey, PublicKey: privateKey.Public().(ed25519.PublicKey),
			PublishAt: now.Add(-time.Minute),
		},
		Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	const nonceHash = "v1:test:HsIsSRrL8OyInSNdHWIpFIkxUCs7E70_Sjdrh-K9IMc"
	token, err := signer.Sign(context.Background(), authstepup.StepUpTokenIssueInput{
		JTI: "catalog-import-token-1", ChallengeID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		SessionID: "catalog-import-session", DeviceBindingID: "catalog-import-device",
		TenantID: scope.TenantID, ActionKey: action.ActionKey, Capability: action.Capability,
		TargetHash: targetHash.Value, NonceHash: nonceHash, RegistryVersion: action.RegistryVersion,
		TTLSeconds: 120, ChallengeDurablyStored: true, ProofVerifiedAt: now.Add(-time.Second),
		TokenRowDurablyStored: true, IssuedAt: now, ExpiresAt: now.Add(2 * time.Minute),
		ChallengeNonceHash: nonceHash, ChallengeTargetHash: targetHash.Value,
		ChallengeRegistryVersion: action.RegistryVersion,
	})
	if err != nil {
		t.Fatal(err)
	}
	resource := &catalogImportApprovalResourceSource{resource: authstepup.ResourceTarget{
		TargetType: "catalog_import_run", TargetID: targetID, TenantID: scope.TenantID,
		Scope:                tenantscope.Scope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID},
		AuthoritativeVersion: &expectedVersion, Exists: true,
	}}
	capabilities := &catalogImportApprovalCapabilitySource{snapshot: authstepup.CapabilitySnapshot{
		ActorID: scope.ActorID, ActorType: authstepup.ActorTypeTenantMember, TenantID: scope.TenantID,
		Capabilities: []string{string(CapabilityApprove)}, LoadedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}}
	loader := authstepup.NewTargetLoader(authstepup.TargetSources{
		Resources: resource, Capabilities: capabilities,
	})
	guard := authstepup.ProtectedRouteGuard{
		Registry: &catalogImportApprovalRegistry{action: action}, TargetLoader: &loader,
		PepperProvider: provider, TokenConsumer: catalogImportApprovalTokenConsumer{},
		SecurityEventWriter: &audit.MemorySecurityEventWriter{}, Now: func() time.Time { return now },
		NewEventID: func() string { return "bbbbbbbb-bbbb-4ccc-8ddd-eeeeeeeeeeee" },
	}
	requestVersion := version
	authorization, decision, err := guard.AuthorizeProtectedResourceRoute(
		context.Background(),
		authstepup.ProtectedRouteGuardRequest{
			AuthContext: authstepup.AuthContext{
				ActorID: scope.ActorID, ActorType: authstepup.ActorTypeTenantMember,
				TenantID: scope.TenantID, SessionID: "catalog-import-session",
				DeviceBindingID: "catalog-import-device", AssuranceLevel: authstepup.AssuranceLevel2,
				Capabilities: capabilities.snapshot,
			},
			RouteMethod: "POST", RoutePattern: "/v1/catalog-import/runs/{import_run_id}/approve",
			ActionKey: action.ActionKey, Capability: action.Capability,
			TargetType: "catalog_import_run", TargetID: targetID,
			ExpectedVersion: &requestVersion, ActorTenantIDs: []string{scope.TenantID},
			StepUpToken: token.Compact, RequestID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc",
		},
	)
	if err != nil || !decision.Allowed {
		t.Fatalf("issue protected approval authorization: decision=%#v err=%v", decision, err)
	}
	return authorization
}

type catalogImportApprovalRegistry struct {
	action authstepup.StepUpAction
}

func (registry *catalogImportApprovalRegistry) LookupStepUpAction(
	context.Context,
	string,
) (authstepup.StepUpAction, authstepup.AuthorizationDecision, error) {
	return registry.action, authstepup.AuthorizationDecision{Allowed: true}, nil
}

type catalogImportApprovalResourceSource struct {
	resource authstepup.ResourceTarget
}

func (source *catalogImportApprovalResourceSource) LoadStepUpResourceTarget(
	context.Context,
	string,
	string,
) (authstepup.ResourceTarget, error) {
	return source.resource, nil
}

type catalogImportApprovalCapabilitySource struct {
	snapshot authstepup.CapabilitySnapshot
}

func (source *catalogImportApprovalCapabilitySource) CurrentCapabilitySnapshot(
	context.Context,
	authstepup.ActorBinding,
	string,
) (authstepup.CapabilitySnapshot, error) {
	return source.snapshot, nil
}

func (*catalogImportApprovalCapabilitySource) LookupTenantCapability(
	context.Context,
	authstepup.ActorBinding,
	string,
	string,
) (authstepup.AuthorizationDecision, error) {
	return authstepup.AuthorizationDecision{Allowed: true}, nil
}

func (*catalogImportApprovalCapabilitySource) LookupCaseCapability(
	context.Context,
	authstepup.ActorBinding,
	string,
	string,
) (authstepup.AuthorizationDecision, error) {
	return authstepup.AuthorizationDecision{Allowed: true}, nil
}

type catalogImportApprovalTokenConsumer struct{}

func (catalogImportApprovalTokenConsumer) ConsumeStepUpToken(
	context.Context,
	authstepup.StepUpTokenConsumeRequest,
) (authstepup.AuthorizationDecision, error) {
	return authstepup.AuthorizationDecision{Allowed: true}, nil
}
