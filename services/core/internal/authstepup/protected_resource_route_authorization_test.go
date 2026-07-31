package authstepup

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/tenantscope"
)

func TestProtectedResourceRouteAuthorizationZeroValueAndConstructionAreSealed(t *testing.T) {
	t.Parallel()

	var authorization ProtectedResourceRouteAuthorization
	if snapshot, ok := authorization.Snapshot(); ok || snapshot != (ProtectedResourceRouteAuthorizationSnapshot{}) {
		t.Fatalf("zero authorization snapshot = %#v/%t, want zero/false", snapshot, ok)
	}

	authorizationType := reflect.TypeOf(authorization)
	if authorizationType.NumField() != 1 {
		t.Fatalf("authorization field count = %d, want one sealed state field", authorizationType.NumField())
	}
	field := authorizationType.Field(0)
	if field.Name != "state" || field.PkgPath == "" {
		t.Fatalf("authorization field = %#v, want unexported state", field)
	}
	if _, ok := reflect.TypeOf(ProtectedResourceRouteAuthorizationSnapshot{}).FieldByName("Authorized"); ok {
		t.Fatal("constructible snapshot exposes a boolean authority shortcut")
	}
}

func TestProtectedResourceRouteAuthorizationReturnsExactCommercialSnapshot(t *testing.T) {
	harness := newCommercialProtectedRouteGuardHarness(t, 7)

	authorization, decision, err := harness.guard.AuthorizeProtectedResourceRoute(
		context.Background(),
		harness.request,
	)
	if err != nil {
		t.Fatalf("AuthorizeProtectedResourceRoute returned error: %v", err)
	}
	if !decision.Allowed {
		t.Fatalf("decision = %#v, want allowed", decision)
	}
	if harness.consumer.calls != 1 {
		t.Fatalf("token consumer calls = %d, want 1", harness.consumer.calls)
	}

	snapshot, ok := authorization.Snapshot()
	if !ok {
		t.Fatal("authorization snapshot rejected")
	}
	wantScope := tenantscope.Scope{
		TenantID: commercialTestTenantID,
		StoreID:  commercialTestStoreID,
		OutletID: commercialTestOutletID,
	}
	if snapshot.ActionKey != StepUpActionCommercialConfigurationActivate ||
		snapshot.Capability != "commercial.configuration.activate" ||
		snapshot.ActorID != challengeTestActorID ||
		snapshot.ActorType != ActorTypeTenantMember ||
		snapshot.Scope != wantScope ||
		snapshot.TargetType != CommercialConfigurationTargetType ||
		snapshot.TargetID != harness.request.TargetID ||
		snapshot.TargetHash != harness.targetHash ||
		snapshot.ExpectedVersion != 7 {
		t.Fatalf("snapshot = %#v, want exact verified commercial authorization", snapshot)
	}

	snapshot.ActionKey = "mutated"
	snapshot.Scope.TenantID = "99999999-9999-4999-8999-999999999999"
	snapshot.ExpectedVersion = 99
	again, ok := authorization.Snapshot()
	if !ok {
		t.Fatal("authorization snapshot rejected after copy mutation")
	}
	if again.ActionKey != StepUpActionCommercialConfigurationActivate ||
		again.Scope != wantScope ||
		again.ExpectedVersion != 7 {
		t.Fatalf("snapshot mutation changed sealed state: %#v", again)
	}
}

func TestProtectedResourceRouteAuthorizationRejectsChangedVerifiedInputs(t *testing.T) {
	otherTenant := "66666666-6666-4666-8666-666666666666"
	otherStore := "77777777-7777-4777-8777-777777777777"
	otherOutlet := "88888888-8888-4888-8888-888888888888"
	otherActor := "99999999-9999-4999-8999-999999999999"

	tests := []struct {
		name   string
		mutate func(*commercialProtectedRouteGuardHarness)
	}{
		{
			name: "tenant",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.request.AuthContext.TenantID = otherTenant
				h.request.AuthContext.Capabilities.TenantID = otherTenant
				h.request.ActorTenantIDs = []string{otherTenant}
			},
		},
		{
			name: "store",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.resourceSource.resource.Scope.StoreID = otherStore
			},
		},
		{
			name: "outlet",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.resourceSource.resource.Scope.OutletID = otherOutlet
			},
		},
		{
			name: "target type",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.request.TargetType = "commercial_configuration_v2"
			},
		},
		{
			name: "target id",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.request.TargetID = mustCommercialConfigurationTargetID(t, otherStore, commercialTestOutletID)
			},
		},
		{
			name: "target hash",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				otherHash := commercialConfigurationTargetHash(t, challengeTestActorID, h.request.TargetID, 8)
				h.request.StepUpToken = guardSignedToken(
					t,
					h.now,
					StepUpActionCommercialConfigurationActivate,
					"commercial.configuration.activate",
					otherHash,
				)
			},
		},
		{
			name: "expected version",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				stale := uint64(6)
				h.request.ExpectedVersion = &stale
			},
		},
		{
			name: "action",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.request.ActionKey = StepUpActionCatalogImportApprove
			},
		},
		{
			name: "capability",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.request.Capability = "catalog.import.approve"
			},
		},
		{
			name: "actor",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.request.AuthContext.ActorID = otherActor
				h.request.AuthContext.Capabilities.ActorID = otherActor
			},
		},
		{
			name: "actor type",
			mutate: func(h *commercialProtectedRouteGuardHarness) {
				h.request.AuthContext.ActorType = ActorTypeCustomer
				h.request.AuthContext.Capabilities.ActorType = ActorTypeCustomer
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			harness := newCommercialProtectedRouteGuardHarness(t, 7)
			test.mutate(harness)

			authorization, decision, err := harness.guard.AuthorizeProtectedResourceRoute(
				context.Background(),
				harness.request,
			)
			if err == nil && decision.Allowed {
				t.Fatalf("AuthorizeProtectedResourceRoute allowed changed %s", test.name)
			}
			if snapshot, ok := authorization.Snapshot(); ok || snapshot != (ProtectedResourceRouteAuthorizationSnapshot{}) {
				t.Fatalf("authorization snapshot = %#v/%t, want zero/false", snapshot, ok)
			}
		})
	}
}

func TestProtectedResourceRouteAuthorizationReturnsZeroOnConsumeAndPostConsumeDenial(t *testing.T) {
	t.Run("consume denial", func(t *testing.T) {
		harness := newCommercialProtectedRouteGuardHarness(t, 7)
		harness.consumer.decision = stepUpProofDenied(CodeStepUpTokenConsumed, "token_consumed")

		authorization, decision, err := harness.guard.AuthorizeProtectedResourceRoute(context.Background(), harness.request)
		if err != nil {
			t.Fatalf("AuthorizeProtectedResourceRoute returned error: %v", err)
		}
		if decision.Allowed || decision.Code != CodeStepUpTokenConsumed {
			t.Fatalf("decision = %#v, want consumed denial", decision)
		}
		if _, ok := authorization.Snapshot(); ok {
			t.Fatal("consume denial returned authority")
		}
	})

	t.Run("post consume action drift", func(t *testing.T) {
		harness := newCommercialProtectedRouteGuardHarness(t, 7)
		postConsumeAction := harness.action
		postConsumeAction.Capability = "commercial.configuration.changed"
		harness.guard.Registry = &sequencedGuardRegistry{
			actions: []StepUpAction{harness.action, postConsumeAction},
		}

		authorization, decision, err := harness.guard.AuthorizeProtectedResourceRoute(context.Background(), harness.request)
		if err != nil {
			t.Fatalf("AuthorizeProtectedResourceRoute returned error: %v", err)
		}
		if decision.Allowed || decision.Code != CodeStepUpProofInvalid {
			t.Fatalf("decision = %#v, want post-consume context denial", decision)
		}
		if harness.consumer.calls != 1 {
			t.Fatalf("token consumer calls = %d, want 1", harness.consumer.calls)
		}
		if _, ok := authorization.Snapshot(); ok {
			t.Fatal("post-consume denial returned authority")
		}
	})
}

func TestProtectedResourceRouteAuthorizationConstructionFailureAfterConsumeIsUnavailable(t *testing.T) {
	now := tokenTestNow()
	targetHash := mustActorTargetHash(t, StepUpActionSessionLogoutAll, challengeTestActorID)
	consumer := &recordingStepUpTokenConsumer{
		decision: allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{"token_consumed": true}),
	}
	guard := protectedRouteGuardForTest(
		t,
		defaultGuardAction(),
		consumer,
		&audit.MemorySecurityEventWriter{},
		now,
	)
	request := ProtectedRouteGuardRequest{
		AuthContext:   guardAuthContext(now),
		RouteMethod:   "POST",
		RoutePattern:  "/v1/auth/logout-all",
		ActionKey:     StepUpActionSessionLogoutAll,
		Capability:    CapabilityAuthSessionLogoutAllOwn,
		TargetActorID: challengeTestActorID,
		StepUpToken:   guardSignedToken(t, now, StepUpActionSessionLogoutAll, CapabilityAuthSessionLogoutAllOwn, targetHash),
		RequestID:     "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	}

	authorization, decision, err := guard.AuthorizeProtectedResourceRoute(context.Background(), request)
	if err != nil {
		t.Fatalf("AuthorizeProtectedResourceRoute returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpUnavailable {
		t.Fatalf("decision = %#v, want construction unavailable", decision)
	}
	if consumer.calls != 1 {
		t.Fatalf("token consumer calls = %d, want 1", consumer.calls)
	}
	if _, ok := authorization.Snapshot(); ok {
		t.Fatal("construction failure returned authority")
	}
}

type commercialProtectedRouteGuardHarness struct {
	action           StepUpAction
	guard            ProtectedRouteGuard
	request          ProtectedRouteGuardRequest
	resourceSource   *recordingResourceTargetSource
	capabilitySource *recordingTargetCapabilitySource
	consumer         *recordingStepUpTokenConsumer
	now              time.Time
	targetHash       string
}

func newCommercialProtectedRouteGuardHarness(
	t *testing.T,
	authoritativeVersion uint64,
) *commercialProtectedRouteGuardHarness {
	t.Helper()
	now := tokenTestNow()
	action := commercialConfigurationTestAction()
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	version := authoritativeVersion
	resourceSource := &recordingResourceTargetSource{resource: ResourceTarget{
		TargetType:           CommercialConfigurationTargetType,
		TargetID:             targetID,
		TenantID:             commercialTestTenantID,
		Scope:                validCommercialConfigurationTargetFacts(0).Scope,
		AuthoritativeVersion: &version,
		Exists:               true,
	}}
	capabilitySource := &recordingTargetCapabilitySource{
		snapshot: CapabilitySnapshot{Capabilities: []string{action.Capability}},
	}
	loader := NewTargetLoader(TargetSources{
		Resources:    resourceSource,
		Capabilities: capabilitySource,
	})
	consumer := &recordingStepUpTokenConsumer{
		decision: allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{"token_consumed": true}),
	}
	guard := ProtectedRouteGuard{
		Registry:            fakeChallengeRegistry{action: action, decision: allowAuthorization(AuditEventProtectedActionAllowed, nil)},
		TargetLoader:        &loader,
		PepperProvider:      targetHashTestPepperProvider(),
		TokenConsumer:       consumer,
		SecurityEventWriter: &audit.MemorySecurityEventWriter{},
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return "bbbbbbbb-bbbb-4ccc-8ddd-eeeeeeeeeeee" },
	}
	targetHash := commercialConfigurationTargetHash(t, challengeTestActorID, targetID, authoritativeVersion)
	expectedVersion := authoritativeVersion
	authContext := guardAuthContext(now)
	authContext.ActorType = ActorTypeTenantMember
	authContext.TenantID = commercialTestTenantID
	authContext.Capabilities.ActorType = ActorTypeTenantMember
	authContext.Capabilities.TenantID = commercialTestTenantID
	authContext.Capabilities.Capabilities = []string{action.Capability}
	request := ProtectedRouteGuardRequest{
		AuthContext:     authContext,
		RouteMethod:     "POST",
		RoutePattern:    "/v1/operator/commercial-configuration/activations",
		ActionKey:       action.ActionKey,
		Capability:      action.Capability,
		TargetType:      CommercialConfigurationTargetType,
		TargetID:        targetID,
		ExpectedVersion: &expectedVersion,
		ActorTenantIDs:  []string{commercialTestTenantID},
		StepUpToken:     guardSignedToken(t, now, action.ActionKey, action.Capability, targetHash),
		RequestID:       "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
	}
	return &commercialProtectedRouteGuardHarness{
		action:           action,
		guard:            guard,
		request:          request,
		resourceSource:   resourceSource,
		capabilitySource: capabilitySource,
		consumer:         consumer,
		now:              now,
		targetHash:       targetHash,
	}
}

func commercialConfigurationTargetHash(
	t *testing.T,
	actorID string,
	targetID string,
	expectedVersion uint64,
) string {
	t.Helper()
	authority := expectedVersion
	targetHash, err := ComputeTargetHash(context.Background(), targetHashTestPepperProvider(), Target{
		ActionKey:            StepUpActionCommercialConfigurationActivate,
		ActorID:              actorID,
		Binding:              TargetBindingResource,
		TargetID:             targetID,
		TargetType:           CommercialConfigurationTargetType,
		TenantID:             commercialTestTenantID,
		ExpectedVersion:      &expectedVersion,
		resourceScope:        validCommercialConfigurationTargetFacts(0).Scope,
		authoritativeVersion: &authority,
	})
	if err != nil {
		t.Fatalf("ComputeTargetHash: %v", err)
	}
	return targetHash.Value
}
