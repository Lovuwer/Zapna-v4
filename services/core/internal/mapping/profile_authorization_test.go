package mapping

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/tenantscope"
)

type mappingProfileAuthorizationHarness struct {
	guard         *authstepup.ProtectedRouteGuard
	request       authstepup.ProtectedRouteGuardRequest
	targetContext context.Context
	reader        *mappingProfileFactsReaderStub
	capabilities  *mappingProfileCapabilitySource
}

func newMappingProfileAuthorizationHarness(
	t *testing.T,
	request RequestContext,
	profileID string,
	expectedVersion int64,
	activate bool,
) *mappingProfileAuthorizationHarness {
	t.Helper()
	now := time.Unix(1_800_000_000, 0).UTC()
	actionKey := authstepup.StepUpActionMappingProfileRevoke
	capability := authz.CapabilityMappingProfileRevoke
	route := "/v1/mapping/profiles/{mapping_profile_id}/revoke"
	if activate {
		actionKey = authstepup.StepUpActionMappingProfileActivate
		capability = authz.CapabilityMappingProfileActivate
		route = "/v1/mapping/profiles/{mapping_profile_id}/activate"
	}
	action := mappingProfileStepUpAction(t, actionKey)
	reader := &mappingProfileFactsReaderStub{facts: MappingProfileTargetFacts{
		Scope: request.Scope, ProfileID: profileID,
		StateVersion: expectedVersion, Exists: true,
	}}
	capabilities := &mappingProfileCapabilitySource{capabilities: []string{capability}}
	source := NewMappingProfileTargetSource(reader)
	loader := authstepup.NewTargetLoader(authstepup.TargetSources{
		Resources: source, Capabilities: capabilities,
	})
	peppers, err := authstepup.NewDerivedPepperProvider("mapping-profile-authorization-test-secret")
	if err != nil {
		t.Fatal(err)
	}
	authContext := authstepup.AuthContext{
		ActorID: request.ActorID, ActorType: authstepup.ActorTypeTenantMember,
		TenantID: request.Scope.TenantID, SessionID: uuid.NewString(),
		DeviceBindingID: uuid.NewString(),
		Capabilities: authstepup.CapabilitySnapshot{
			ActorID: request.ActorID, ActorType: authstepup.ActorTypeTenantMember,
			TenantID: request.Scope.TenantID, Version: "mapping-test",
			Capabilities: []string{capability}, LoadedAt: now.Add(-time.Minute),
			ExpiresAt: now.Add(time.Minute),
		},
	}
	targetContext := contextWithMappingProfileTargetScope(context.Background(), request.Scope)
	targetContext = authstepup.ContextWithTargetLookup(targetContext, authstepup.TargetLookupContext{
		RequestID: request.RequestID, ActorID: request.ActorID,
		ActorType: authstepup.ActorTypeTenantMember, TenantID: request.Scope.TenantID,
		CandidateTenantIDs: []string{request.Scope.TenantID},
	})
	prepared, decision, err := authstepup.NewTargetHashGuard(loader, peppers).
		PrepareChallengeTargetHash(targetContext, authstepup.TargetLoadRequest{
			ActionKey: actionKey, ActorID: request.ActorID,
			TenantID: request.Scope.TenantID, Binding: authstepup.TargetBindingResource,
			RouteTargetType: mappingProfileTargetType, RouteTargetID: profileID,
			Capability: capability, ActorTenantIDs: []string{request.Scope.TenantID}, Now: now,
		})
	if err != nil || !decision.Allowed {
		t.Fatalf("prepare profile target hash: decision=%#v err=%v", decision, err)
	}
	version := uint64(expectedVersion)
	prepared.Target.ExpectedVersion = &version
	targetHash, err := authstepup.ComputeTargetHash(targetContext, peppers, prepared.Target)
	if err != nil {
		t.Fatal(err)
	}
	token := mappingProfileSignedToken(t, peppers, now, action, authContext, targetHash.Value)
	guard := &authstepup.ProtectedRouteGuard{
		Registry:     mappingProfileRegistry{action: action},
		TargetLoader: &loader, PepperProvider: peppers,
		TokenConsumer:       mappingProfileTokenConsumer{},
		SecurityEventWriter: &audit.MemorySecurityEventWriter{},
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return uuid.NewString() },
	}
	return &mappingProfileAuthorizationHarness{
		guard: guard,
		request: authstepup.ProtectedRouteGuardRequest{
			AuthContext: authContext, RouteMethod: "POST", RoutePattern: route,
			ActionKey: actionKey, Capability: capability,
			TargetType: mappingProfileTargetType, TargetID: profileID,
			ExpectedVersion: &version, ActorTenantIDs: []string{request.Scope.TenantID},
			StepUpToken: token, RequestID: request.RequestID,
		},
		targetContext: contextWithMappingProfileTargetScope(context.Background(), request.Scope),
		reader:        reader, capabilities: capabilities,
	}
}

func (h *mappingProfileAuthorizationHarness) authorize(
	t *testing.T,
) authstepup.ProtectedResourceRouteAuthorization {
	t.Helper()
	authorization, decision, err := h.guard.AuthorizeProtectedResourceRoute(h.targetContext, h.request)
	if err != nil || !decision.Allowed {
		t.Fatalf("authorize profile route: decision=%#v err=%v", decision, err)
	}
	return authorization
}

func mappingProfileStepUpAction(t *testing.T, actionKey string) authstepup.StepUpAction {
	t.Helper()
	metadata, ok := authstepup.GeneratedStepUpActionMetadataByKey(actionKey)
	if !ok {
		t.Fatalf("missing generated action %q", actionKey)
	}
	return authstepup.StepUpAction{
		ActionKey: metadata.ActionKey, OwnerSpecID: metadata.OwnerSpecID,
		Capability:        metadata.Capability,
		AllowedActorTypes: append([]authstepup.ActorType(nil), metadata.AllowedActorTypes...),
		ProofPolicy:       metadata.ProofPolicy, TTLSeconds: metadata.TTLSeconds,
		TargetBinding: metadata.TargetBinding, TwoPersonPolicy: metadata.TwoPersonPolicy,
		RoutePatterns: append([]string(nil), metadata.RoutePatterns...),
		AuditEvent:    metadata.AuditEvent, Enabled: true,
		EnforcementMode: authstepup.EnforcementModeEnforce,
		RegistryVersion: metadata.RegistryVersion,
	}
}

func mappingProfileSignedToken(
	t *testing.T,
	peppers authstepup.PepperProvider,
	now time.Time,
	action authstepup.StepUpAction,
	authContext authstepup.AuthContext,
	targetHash string,
) string {
	t.Helper()
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := authstepup.NewStepUpTokenSigner(authstepup.StepUpTokenSignerConfig{
		Issuer: "mapping-profile-test",
		Key: authstepup.StepUpSigningKey{
			KeyID: "mapping-profile-test-key", Algorithm: authstepup.StepUpTokenAlgorithm,
			Audience: authstepup.StepUpTokenAudience, Use: authstepup.StepUpKeyUseSignature,
			PrivateKey: privateKey, PublicKey: privateKey.Public().(ed25519.PublicKey),
			PublishAt: now.Add(-time.Hour), NotBefore: now.Add(-time.Hour),
		},
		Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	challengeID := uuid.NewString()
	nonce, err := authstepup.GenerateStepUpNonce(
		bytes.NewReader(bytes.Repeat([]byte{'n'}, authstepup.StepUpNonceBytes)),
	)
	if err != nil {
		t.Fatal(err)
	}
	nonceHash, err := authstepup.ComputeNonceHash(
		context.Background(),
		peppers,
		challengeID,
		nonce,
	)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := signer.Sign(context.Background(), authstepup.StepUpTokenIssueInput{
		JTI: uuid.NewString(), ChallengeID: challengeID,
		SessionID: authContext.SessionID, DeviceBindingID: authContext.DeviceBindingID,
		TenantID: authContext.TenantID, ActionKey: action.ActionKey,
		Capability: action.Capability, TargetHash: targetHash, NonceHash: nonceHash.Value,
		RegistryVersion: action.RegistryVersion, TTLSeconds: action.TTLSeconds,
		ChallengeDurablyStored: true, ProofVerifiedAt: now.Add(-time.Second),
		TokenRowDurablyStored: true, IssuedAt: now, ExpiresAt: now.Add(time.Duration(action.TTLSeconds) * time.Second),
		ChallengeNonceHash: nonceHash.Value, ChallengeTargetHash: targetHash,
		ChallengeRegistryVersion: action.RegistryVersion,
	})
	if err != nil {
		t.Fatal(err)
	}
	return signed.Compact
}

type mappingProfileFactsReaderStub struct {
	facts             MappingProfileTargetFacts
	err               error
	tenantLookupCount int
	tenantID          string
	profileID         string
}

func (reader *mappingProfileFactsReaderStub) LoadMappingProfileTargetFacts(
	context.Context,
	Scope,
	string,
) (MappingProfileTargetFacts, error) {
	return reader.facts, reader.err
}

func (reader *mappingProfileFactsReaderStub) LoadMappingProfileTargetFactsForTenant(
	_ context.Context,
	tenantID string,
	profileID string,
) (MappingProfileTargetFacts, error) {
	reader.tenantLookupCount++
	reader.tenantID = tenantID
	reader.profileID = profileID
	return reader.facts, reader.err
}

func TestMappingProfileTargetSourceLoadsChallengeTargetFromTenantLookup(t *testing.T) {
	scope := Scope{
		TenantID: uuid.NewString(),
		StoreID:  uuid.NewString(),
		OutletID: uuid.NewString(),
	}
	profileID := uuid.NewString()
	reader := &mappingProfileFactsReaderStub{facts: MappingProfileTargetFacts{
		Scope:        scope,
		ProfileID:    profileID,
		StateVersion: 3,
		Exists:       true,
	}}
	source := NewMappingProfileTargetSource(reader)
	ctx := authstepup.ContextWithTargetLookup(context.Background(), authstepup.TargetLookupContext{
		RequestID:          uuid.NewString(),
		ActorID:            uuid.NewString(),
		ActorType:          authstepup.ActorTypeTenantMember,
		TenantID:           scope.TenantID,
		CandidateTenantIDs: []string{scope.TenantID},
	})

	target, err := source.LoadStepUpResourceTarget(ctx, mappingProfileTargetType, profileID)
	if err != nil {
		t.Fatalf("LoadStepUpResourceTarget returned error: %v", err)
	}
	if !target.Exists ||
		target.TargetType != mappingProfileTargetType ||
		target.TargetID != profileID ||
		target.TenantID != scope.TenantID ||
		target.Scope != tenantscope.Scope(scope) ||
		target.AuthoritativeVersion == nil ||
		*target.AuthoritativeVersion != 3 {
		t.Fatalf("target = %#v", target)
	}
	if reader.tenantLookupCount != 1 ||
		reader.tenantID != scope.TenantID ||
		reader.profileID != profileID {
		t.Fatalf(
			"tenant lookup = count %d tenant %q profile %q",
			reader.tenantLookupCount,
			reader.tenantID,
			reader.profileID,
		)
	}
}

type mappingProfileCapabilitySource struct {
	capabilities []string
}

func (source *mappingProfileCapabilitySource) CurrentCapabilitySnapshot(
	_ context.Context,
	actor authstepup.ActorBinding,
	tenantID string,
) (authstepup.CapabilitySnapshot, error) {
	return authstepup.CapabilitySnapshot{
		ActorID: actor.ActorID, ActorType: actor.ActorType,
		TenantID: tenantID, Version: "mapping-profile-test",
		Capabilities: append([]string(nil), source.capabilities...),
	}, nil
}

func (*mappingProfileCapabilitySource) LookupTenantCapability(
	context.Context,
	authstepup.ActorBinding,
	string,
	string,
) (authstepup.AuthorizationDecision, error) {
	return authstepup.AuthorizationDecision{Allowed: true, AuditEvent: authstepup.AuditEventCapabilityAllowed}, nil
}

func (*mappingProfileCapabilitySource) LookupCaseCapability(
	context.Context,
	authstepup.ActorBinding,
	string,
	string,
) (authstepup.AuthorizationDecision, error) {
	return authstepup.AuthorizationDecision{Allowed: true, AuditEvent: authstepup.AuditEventCapabilityAllowed}, nil
}

type mappingProfileRegistry struct {
	action authstepup.StepUpAction
}

func (registry mappingProfileRegistry) LookupStepUpAction(
	context.Context,
	string,
) (authstepup.StepUpAction, authstepup.AuthorizationDecision, error) {
	return registry.action, authstepup.AuthorizationDecision{
		Allowed: true, AuditEvent: authstepup.AuditEventProtectedActionAllowed,
	}, nil
}

type mappingProfileTokenConsumer struct{}

func (mappingProfileTokenConsumer) ConsumeStepUpToken(
	context.Context,
	authstepup.StepUpTokenConsumeRequest,
) (authstepup.AuthorizationDecision, error) {
	return authstepup.AuthorizationDecision{
		Allowed: true, AuditEvent: string(authstepup.EventAuthStepUpConsumed),
	}, nil
}

func TestMappingProfileGuardBindsProfileScopeIdentityAndStateVersion(t *testing.T) {
	request := validMappingRequestContext()
	profileID := uuid.NewString()
	tests := []struct {
		name   string
		mutate func(*mappingProfileAuthorizationHarness)
	}{
		{name: "valid"},
		{name: "cross scope", mutate: func(h *mappingProfileAuthorizationHarness) {
			h.reader.facts.Scope.StoreID = uuid.NewString()
		}},
		{name: "cross profile", mutate: func(h *mappingProfileAuthorizationHarness) {
			h.reader.facts.ProfileID = uuid.NewString()
		}},
		{name: "stale version", mutate: func(h *mappingProfileAuthorizationHarness) {
			h.reader.facts.StateVersion++
		}},
		{name: "capability removed", mutate: func(h *mappingProfileAuthorizationHarness) {
			h.capabilities.capabilities = nil
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			harness := newMappingProfileAuthorizationHarness(t, request, profileID, 3, true)
			if test.mutate != nil {
				test.mutate(harness)
			}
			authorization, decision, err := harness.guard.AuthorizeProtectedResourceRoute(
				harness.targetContext,
				harness.request,
			)
			_, sealed := authorization.Snapshot()
			if test.name == "valid" {
				if err != nil || !decision.Allowed || !sealed {
					t.Fatalf("valid guard decision=%#v sealed=%t err=%v", decision, sealed, err)
				}
				return
			}
			if decision.Allowed || sealed {
				t.Fatalf("changed target allowed: decision=%#v sealed=%t err=%v", decision, sealed, err)
			}
		})
	}
}
