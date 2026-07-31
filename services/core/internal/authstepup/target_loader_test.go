package authstepup

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zapna/core/internal/tenantscope"
)

func TestTargetLoaderRejectsClientProvidedAuthority(t *testing.T) {
	loader := NewTargetLoader(TargetSources{})
	request := TargetLoadRequest{
		ActionKey:        StepUpActionAccountDelete,
		ActorID:          "actor-1",
		Binding:          TargetBindingActor,
		RouteTargetID:    "actor-1",
		ClientTargetHash: "v1:client:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
	}

	_, decision, err := loader.Load(context.Background(), request)
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetMismatch {
		t.Fatalf("decision = %#v, want target mismatch denial", decision)
	}
}

func TestTargetLoaderRequiresActorSourceForActorBinding(t *testing.T) {
	loader := NewTargetLoader(TargetSources{})

	_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:     StepUpActionAccountDelete,
		ActorID:       "actor-1",
		Binding:       TargetBindingActor,
		RouteTargetID: "actor-1",
	})
	if err == nil {
		t.Fatalf("Load returned nil error")
	}
	if decision.Allowed || decision.Code != CodeStepUpUnavailable {
		t.Fatalf("decision = %#v, want unavailable", decision)
	}
}

func TestTargetLoaderRejectsClientProvidedTenantAuthority(t *testing.T) {
	loader := NewTargetLoader(TargetSources{
		Tenants: fakeTenantTargets{byID: map[string]TenantTarget{
			"tenant-a": {TenantID: "tenant-a", Exists: true},
		}},
	})

	_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:       StepUpActionPayoutConfigChange,
		ActorID:         "actor-1",
		TenantID:        "tenant-a",
		Binding:         TargetBindingTenant,
		RouteTargetID:   "tenant-a",
		ClientTenantID:  "tenant-b",
		Capability:      "tenant.payout.write",
		ActorTenantIDs:  []string{"tenant-a"},
		RouteTargetType: "tenant",
	})
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetNotOwned {
		t.Fatalf("decision = %#v, want target not owned", decision)
	}
	if decision.SafeDiff["target_tenant_id"] == "tenant-b" {
		t.Fatalf("SafeDiff leaked client tenant: %#v", decision.SafeDiff)
	}
}

func TestTargetLoaderRejectsTenantWhenActorLacksCapability(t *testing.T) {
	loader := NewTargetLoader(TargetSources{
		Tenants: fakeTenantTargets{byID: map[string]TenantTarget{
			"tenant-a": {TenantID: "tenant-a", Exists: true},
		}},
		Capabilities: fakeTargetCapabilities{},
	})

	_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:       StepUpActionPayoutConfigChange,
		ActorID:         "actor-1",
		TenantID:        "tenant-a",
		Binding:         TargetBindingTenant,
		RouteTargetType: "tenant",
		RouteTargetID:   "tenant-a",
		Capability:      "tenant.payout.write",
		ActorTenantIDs:  []string{"tenant-a"},
	})
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodePermissionDenied {
		t.Fatalf("decision = %#v, want permission denied", decision)
	}
}

func TestTargetLoaderRejectsCrossTenantAndSoftDeletedResourcesWithoutDisclosure(t *testing.T) {
	loader := NewTargetLoader(TargetSources{
		Resources: fakeResourceTargets{byID: map[string]ResourceTarget{
			"payment_method:pm_cross": {
				TargetType:   "payment_method",
				TargetID:     "pm_cross",
				TenantID:     "tenant-b",
				OwnerActorID: "actor-1",
				Exists:       true,
			},
			"payment_method:pm_deleted": {
				TargetType:   "payment_method",
				TargetID:     "pm_deleted",
				TenantID:     "tenant-a",
				OwnerActorID: "actor-1",
				Exists:       true,
				SoftDeleted:  true,
			},
		}},
		Capabilities: fakeTargetCapabilities{
			snapshots: map[string]CapabilitySnapshot{
				"actor-1|tenant-a": {ActorID: "actor-1", TenantID: "tenant-a", Capabilities: []string{"payment.method.write"}},
				"actor-1|tenant-b": {ActorID: "actor-1", TenantID: "tenant-b", Capabilities: []string{"payment.method.write"}},
			},
		},
	})

	for _, test := range []struct {
		name     string
		targetID string
	}{
		{name: "cross tenant", targetID: "pm_cross"},
		{name: "soft deleted", targetID: "pm_deleted"},
		{name: "missing", targetID: "pm_missing"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
				ActionKey:       StepUpActionPaymentMethodRemove,
				ActorID:         "actor-1",
				TenantID:        "tenant-a",
				Binding:         TargetBindingResource,
				RouteTargetType: "payment_method",
				RouteTargetID:   test.targetID,
				Capability:      "payment.method.write",
				ActorTenantIDs:  []string{"tenant-a"},
			})
			if err != nil {
				t.Fatalf("Load returned unexpected error: %v", err)
			}
			if decision.Allowed || decision.Code != CodeStepUpTargetNotOwned {
				t.Fatalf("decision = %#v, want target not owned", decision)
			}
			if _, ok := decision.SafeDiff["target_id"]; ok {
				t.Fatalf("SafeDiff leaked target id: %#v", decision.SafeDiff)
			}
		})
	}
}

func TestTargetLoaderRejectsExpiredCasesWithoutDisclosure(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	loader := NewTargetLoader(TargetSources{
		Cases: fakeCaseTargets{byID: map[string]PlatformCaseTarget{
			"case-expired": {
				CaseID:           "case-expired",
				AssignedActorIDs: []string{"actor-1"},
				Exists:           true,
				ExpiresAt:        now.Add(-time.Minute),
			},
		}},
	})

	_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:       StepUpActionComplianceQueryRun,
		ActorID:         "actor-1",
		Binding:         TargetBindingCase,
		RouteTargetType: "platform_case",
		RouteTargetID:   "case-expired",
		CaseID:          "case-expired",
		Now:             now,
	})
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetNotOwned {
		t.Fatalf("decision = %#v, want target not owned", decision)
	}
	if _, ok := decision.SafeDiff["case_id"]; ok {
		t.Fatalf("SafeDiff leaked case id: %#v", decision.SafeDiff)
	}
}

func TestTargetLoaderRejectsCaseThatDoesNotAuthorizeRequestedObject(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	loader := NewTargetLoader(TargetSources{
		Cases: fakeCaseTargets{byID: map[string]PlatformCaseTarget{
			"case-active": {
				CaseID:           "case-active",
				AssignedActorIDs: []string{"actor-1"},
				AuthorizedTargets: []CaseAuthorizedTarget{
					{TargetType: "compliance_query", TargetID: "query-allowed"},
				},
				Exists:    true,
				ExpiresAt: now.Add(time.Hour),
			},
		}},
	})

	_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:       StepUpActionComplianceQueryRun,
		ActorID:         "actor-1",
		Binding:         TargetBindingCase,
		RouteTargetType: "compliance_query",
		RouteTargetID:   "query-denied",
		CaseID:          "case-active",
		Now:             now,
	})
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetNotOwned {
		t.Fatalf("decision = %#v, want target not owned", decision)
	}
}

func TestTargetLoaderRejectsCaseWithoutRequestedRouteTarget(t *testing.T) {
	now := time.Date(2026, 6, 29, 10, 0, 0, 0, time.UTC)
	loader := NewTargetLoader(TargetSources{
		Cases: fakeCaseTargets{byID: map[string]PlatformCaseTarget{
			"case-active": {
				CaseID:           "case-active",
				AssignedActorIDs: []string{"actor-1"},
				Exists:           true,
				ExpiresAt:        now.Add(time.Hour),
			},
		}},
		Capabilities: fakeTargetCapabilities{
			caseCapabilities: map[string]bool{"actor-1|case-active|compliance.query.run": true},
		},
	})

	_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:  StepUpActionComplianceQueryRun,
		ActorID:    "actor-1",
		Binding:    TargetBindingCase,
		CaseID:     "case-active",
		Capability: "compliance.query.run",
		Now:        now,
	})
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetNotOwned {
		t.Fatalf("decision = %#v, want target not owned", decision)
	}
}

func TestTargetLoaderRejectsNoneBindingWithRouteTarget(t *testing.T) {
	loader := NewTargetLoader(TargetSources{})
	_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:       StepUpActionAccountDelete,
		ActorID:         "actor-1",
		Binding:         TargetBindingNone,
		RouteTargetType: "account",
		RouteTargetID:   "actor-1",
	})
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetNotOwned {
		t.Fatalf("decision = %#v, want target not owned", decision)
	}
}

func TestTargetLoaderReturnsCanonicalTargetForOwnedResource(t *testing.T) {
	loader := NewTargetLoader(TargetSources{
		Resources: fakeResourceTargets{byID: map[string]ResourceTarget{
			"payment_method:pm_123": {
				TargetType:   "payment_method",
				TargetID:     "pm_123",
				TenantID:     "tenant-a",
				OwnerActorID: "actor-1",
				Exists:       true,
			},
		}},
		Capabilities: fakeTargetCapabilities{
			snapshots: map[string]CapabilitySnapshot{
				"actor-1|tenant-a": {ActorID: "actor-1", TenantID: "tenant-a", Capabilities: []string{"payment.method.write"}},
			},
		},
	})

	target, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:       StepUpActionPaymentMethodRemove,
		ActorID:         "actor-1",
		TenantID:        "tenant-a",
		Binding:         TargetBindingResource,
		RouteTargetType: "payment_method",
		RouteTargetID:   "pm_123",
		Capability:      "payment.method.write",
		ActorTenantIDs:  []string{"tenant-a"},
	})
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if !decision.Allowed {
		t.Fatalf("decision = %#v, want allowed", decision)
	}
	if target.OwnerActorID != "actor-1" || target.TenantID != "tenant-a" {
		t.Fatalf("target = %#v", target)
	}
}

func TestTargetLoaderAllowsTenantlessCustomerOwnedResource(t *testing.T) {
	loader := NewTargetLoader(TargetSources{
		Resources: fakeResourceTargets{byID: map[string]ResourceTarget{
			"payment_method:pm_123": {
				TargetType:   "payment_method",
				TargetID:     "pm_123",
				OwnerActorID: "actor-1",
				Exists:       true,
			},
		}},
		Capabilities: fakeTargetCapabilities{
			snapshots: map[string]CapabilitySnapshot{
				"actor-1|": {ActorID: "actor-1", Capabilities: []string{"payment.method.write"}},
			},
		},
	})

	target, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:       StepUpActionPaymentMethodRemove,
		ActorID:         "actor-1",
		Binding:         TargetBindingResource,
		RouteTargetType: "payment_method",
		RouteTargetID:   "pm_123",
		Capability:      "payment.method.write",
	})
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if !decision.Allowed {
		t.Fatalf("decision = %#v, want allowed", decision)
	}
	if target.TenantID != "" || target.OwnerActorID != "actor-1" {
		t.Fatalf("target = %#v", target)
	}
}

func TestTargetLoaderRequiresCurrentCapabilityForResourcePredicate(t *testing.T) {
	loader := NewTargetLoader(TargetSources{
		Resources: fakeResourceTargets{byID: map[string]ResourceTarget{
			"payment_method:pm_123": {
				TargetType:   "payment_method",
				TargetID:     "pm_123",
				OwnerActorID: "actor-1",
				Exists:       true,
			},
		}},
		Capabilities: fakeTargetCapabilities{
			snapshots: map[string]CapabilitySnapshot{
				"actor-1|": {ActorID: "actor-1"},
			},
		},
	})

	_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:       StepUpActionPaymentMethodRemove,
		ActorID:         "actor-1",
		Binding:         TargetBindingResource,
		RouteTargetType: "payment_method",
		RouteTargetID:   "pm_123",
		Capability:      "payment.method.write",
	})
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetNotOwned {
		t.Fatalf("decision = %#v, want target not owned", decision)
	}
}

func TestTargetLoaderFailsClosedWhenSourceUnavailable(t *testing.T) {
	loader := NewTargetLoader(TargetSources{
		Resources: fakeResourceTargets{err: errors.New("resource db unavailable")},
		Capabilities: fakeTargetCapabilities{
			snapshots: map[string]CapabilitySnapshot{
				"actor-1|tenant-a": {Capabilities: []string{"payment.method.write"}},
			},
		},
	})
	_, decision, err := loader.Load(context.Background(), TargetLoadRequest{
		ActionKey:       StepUpActionPaymentMethodRemove,
		ActorID:         "actor-1",
		TenantID:        "tenant-a",
		Binding:         TargetBindingResource,
		RouteTargetType: "payment_method",
		RouteTargetID:   "pm_123",
		Capability:      "payment.method.write",
		ActorTenantIDs:  []string{"tenant-a"},
	})
	if err == nil {
		t.Fatalf("Load returned nil error")
	}
	if decision.Allowed || decision.Code != CodeStepUpUnavailable {
		t.Fatalf("decision = %#v, want unavailable", decision)
	}
}

func TestCommercialConfigurationTargetLoaderChecksCapabilityBeforeResource(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)

	tests := []struct {
		name                string
		capability          string
		capabilitySource    *recordingTargetCapabilitySource
		wantCode            string
		wantErr             bool
		wantCapabilityCalls int
	}{
		{
			name:     "blank capability",
			wantCode: CodeStepUpTargetNotOwned,
		},
		{
			name:       "missing capability source",
			capability: "commercial.configuration.activate",
			wantCode:   CodeStepUpUnavailable,
			wantErr:    true,
		},
		{
			name:                "capability revoked",
			capability:          "commercial.configuration.activate",
			capabilitySource:    &recordingTargetCapabilitySource{},
			wantCode:            CodeStepUpTargetNotOwned,
			wantCapabilityCalls: 1,
		},
		{
			name:                "capability source unavailable",
			capability:          "commercial.configuration.activate",
			capabilitySource:    &recordingTargetCapabilitySource{err: errors.New("capability store unavailable")},
			wantCode:            CodeStepUpUnavailable,
			wantErr:             true,
			wantCapabilityCalls: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resourceSource := &recordingResourceTargetSource{
				resource: validCommercialConfigurationResourceTarget(t, 4),
			}
			loader := NewTargetLoader(TargetSources{
				Resources:    resourceSource,
				Capabilities: test.capabilitySource,
			})
			request := commercialConfigurationTargetLoadRequest(t, targetID)
			request.Capability = test.capability

			_, decision, err := loader.Load(commercialTargetLookupContext(context.Background()), request)
			if test.wantErr != (err != nil) {
				t.Fatalf("error = %v, wantErr=%t", err, test.wantErr)
			}
			if decision.Allowed || decision.Code != test.wantCode {
				t.Fatalf("decision = %#v, want denial %s", decision, test.wantCode)
			}
			if resourceSource.calls != 0 {
				t.Fatalf("resource source calls = %d, want 0", resourceSource.calls)
			}
			if test.capabilitySource != nil && test.capabilitySource.calls != test.wantCapabilityCalls {
				t.Fatalf("capability source calls = %d, want %d", test.capabilitySource.calls, test.wantCapabilityCalls)
			}
		})
	}
}

func TestCommercialConfigurationTargetLoaderUsesAuthenticatedCapabilityLookupOnce(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	resourceSource := &recordingResourceTargetSource{
		resource: validCommercialConfigurationResourceTarget(t, 7),
	}
	capabilitySource := &recordingTargetCapabilitySource{
		snapshot: CapabilitySnapshot{
			Capabilities: []string{"commercial.configuration.activate"},
		},
	}
	loader := NewTargetLoader(TargetSources{
		Resources:    resourceSource,
		Capabilities: capabilitySource,
	})

	target, decision, err := loader.Load(
		commercialTargetLookupContext(context.Background()),
		commercialConfigurationTargetLoadRequest(t, targetID),
	)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if !decision.Allowed {
		t.Fatalf("decision = %#v, want allowed", decision)
	}
	if capabilitySource.calls != 1 || resourceSource.calls != 1 {
		t.Fatalf("capability/resource calls = %d/%d, want 1/1", capabilitySource.calls, resourceSource.calls)
	}
	if capabilitySource.lastActor != (ActorBinding{ActorID: commercialTestActorID, ActorType: ActorTypeTenantMember}) {
		t.Fatalf("capability actor = %#v", capabilitySource.lastActor)
	}
	if capabilitySource.lastTenantID != commercialTestTenantID {
		t.Fatalf("capability tenant = %q, want authenticated tenant %q", capabilitySource.lastTenantID, commercialTestTenantID)
	}
	if target.resourceScope != validCommercialConfigurationTargetFacts(0).Scope {
		t.Fatalf("target resource scope = %#v", target.resourceScope)
	}
	if target.authoritativeVersion == nil || *target.authoritativeVersion != 7 {
		t.Fatalf("target authoritative version = %v, want 7", target.authoritativeVersion)
	}

	*resourceSource.resource.AuthoritativeVersion = 99
	if *target.authoritativeVersion != 7 {
		t.Fatalf("target retained mutable source version pointer: %d", *target.authoritativeVersion)
	}
}

func TestCommercialConfigurationTargetLoaderCallsResourceOnlyAfterCurrentCapability(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	capabilitySource := &recordingTargetCapabilitySource{
		snapshot: CapabilitySnapshot{Capabilities: []string{"commercial.configuration.activate"}},
	}

	for _, test := range []struct {
		name      string
		resources ResourceTargetSource
		wantCode  string
		wantErr   bool
	}{
		{
			name:     "missing resource source",
			wantCode: CodeStepUpUnavailable,
			wantErr:  true,
		},
		{
			name:      "resource source error",
			resources: &recordingResourceTargetSource{err: errors.New("resource unavailable")},
			wantCode:  CodeStepUpUnavailable,
			wantErr:   true,
		},
		{
			name:      "absent resource",
			resources: &recordingResourceTargetSource{},
			wantCode:  CodeStepUpTargetNotOwned,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			capabilitySource.calls = 0
			loader := NewTargetLoader(TargetSources{
				Resources:    test.resources,
				Capabilities: capabilitySource,
			})
			_, decision, err := loader.Load(
				commercialTargetLookupContext(context.Background()),
				commercialConfigurationTargetLoadRequest(t, targetID),
			)
			if test.wantErr != (err != nil) {
				t.Fatalf("error = %v, wantErr=%t", err, test.wantErr)
			}
			if decision.Allowed || decision.Code != test.wantCode {
				t.Fatalf("decision = %#v, want denial %s", decision, test.wantCode)
			}
			if capabilitySource.calls != 1 {
				t.Fatalf("capability source calls = %d, want 1", capabilitySource.calls)
			}
			if resourceSource, ok := test.resources.(*recordingResourceTargetSource); ok && resourceSource.calls != 1 {
				t.Fatalf("resource source calls = %d, want 1", resourceSource.calls)
			}
		})
	}
}

func TestCommercialConfigurationTargetLoaderRejectsTenantAndScopeAuthorityFailures(t *testing.T) {
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	differentTenant := "66666666-6666-4666-8666-666666666666"
	differentStore := "77777777-7777-4777-8777-777777777777"
	differentOutlet := "88888888-8888-4888-8888-888888888888"

	tests := []struct {
		name     string
		resource ResourceTarget
		wantCode string
		wantErr  bool
	}{
		{
			name: "cross tenant is unowned",
			resource: ResourceTarget{
				TargetType: CommercialConfigurationTargetType,
				TargetID:   targetID,
				TenantID:   differentTenant,
				Scope:      tenantscope.Scope{TenantID: differentTenant, StoreID: commercialTestStoreID, OutletID: commercialTestOutletID},
				Exists:     true,
			},
			wantCode: CodeStepUpTargetNotOwned,
		},
		{
			name: "missing commercial scope is unavailable",
			resource: ResourceTarget{
				TargetType: CommercialConfigurationTargetType,
				TargetID:   targetID,
				TenantID:   commercialTestTenantID,
				Exists:     true,
			},
			wantCode: CodeStepUpUnavailable,
			wantErr:  true,
		},
		{
			name: "scope tenant mismatch is unavailable",
			resource: ResourceTarget{
				TargetType: CommercialConfigurationTargetType,
				TargetID:   targetID,
				TenantID:   commercialTestTenantID,
				Scope:      tenantscope.Scope{TenantID: differentTenant, StoreID: commercialTestStoreID, OutletID: commercialTestOutletID},
				Exists:     true,
			},
			wantCode: CodeStepUpUnavailable,
			wantErr:  true,
		},
		{
			name: "scope store mismatch is unavailable",
			resource: ResourceTarget{
				TargetType: CommercialConfigurationTargetType,
				TargetID:   targetID,
				TenantID:   commercialTestTenantID,
				Scope:      tenantscope.Scope{TenantID: commercialTestTenantID, StoreID: differentStore, OutletID: commercialTestOutletID},
				Exists:     true,
			},
			wantCode: CodeStepUpUnavailable,
			wantErr:  true,
		},
		{
			name: "scope outlet mismatch is unavailable",
			resource: ResourceTarget{
				TargetType: CommercialConfigurationTargetType,
				TargetID:   targetID,
				TenantID:   commercialTestTenantID,
				Scope:      tenantscope.Scope{TenantID: commercialTestTenantID, StoreID: commercialTestStoreID, OutletID: differentOutlet},
				Exists:     true,
			},
			wantCode: CodeStepUpUnavailable,
			wantErr:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resourceSource := &recordingResourceTargetSource{resource: test.resource}
			capabilitySource := &recordingTargetCapabilitySource{
				snapshot: CapabilitySnapshot{Capabilities: []string{"commercial.configuration.activate"}},
			}
			loader := NewTargetLoader(TargetSources{
				Resources:    resourceSource,
				Capabilities: capabilitySource,
			})

			_, decision, err := loader.Load(
				commercialTargetLookupContext(context.Background()),
				commercialConfigurationTargetLoadRequest(t, targetID),
			)
			if test.wantErr != (err != nil) {
				t.Fatalf("error = %v, wantErr=%t", err, test.wantErr)
			}
			if decision.Allowed || decision.Code != test.wantCode {
				t.Fatalf("decision = %#v, want denial %s", decision, test.wantCode)
			}
			if capabilitySource.calls != 1 || resourceSource.calls != 1 {
				t.Fatalf("capability/resource calls = %d/%d, want 1/1", capabilitySource.calls, resourceSource.calls)
			}
		})
	}
}

func TestCommercialConfigurationTargetLoaderDoesNotReachFactsWithoutCapability(t *testing.T) {
	factsSource := &recordingCommercialConfigurationTargetFactsSource{
		facts: validCommercialConfigurationTargetFacts(3),
	}
	resourceSource, err := NewCommercialConfigurationResourceTargetSource(factsSource)
	if err != nil {
		t.Fatal(err)
	}
	capabilitySource := &recordingTargetCapabilitySource{}
	loader := NewTargetLoader(TargetSources{
		Resources:    resourceSource,
		Capabilities: capabilitySource,
	})
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)

	_, decision, err := loader.Load(
		commercialTargetLookupContext(context.Background()),
		commercialConfigurationTargetLoadRequest(t, targetID),
	)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetNotOwned {
		t.Fatalf("decision = %#v, want stable not-owned denial", decision)
	}
	if capabilitySource.calls != 1 || factsSource.calls != 0 {
		t.Fatalf("capability/facts calls = %d/%d, want 1/0", capabilitySource.calls, factsSource.calls)
	}
}

func commercialConfigurationTargetLoadRequest(t *testing.T, targetID string) TargetLoadRequest {
	t.Helper()
	return TargetLoadRequest{
		ActionKey:       StepUpActionCommercialConfigurationActivate,
		ActorID:         commercialTestActorID,
		TenantID:        commercialTestTenantID,
		Binding:         TargetBindingResource,
		RouteTargetType: CommercialConfigurationTargetType,
		RouteTargetID:   targetID,
		Capability:      "commercial.configuration.activate",
		ActorTenantIDs:  []string{commercialTestTenantID},
	}
}

func validCommercialConfigurationResourceTarget(t *testing.T, version uint64) ResourceTarget {
	t.Helper()
	targetID := mustCommercialConfigurationTargetID(t, commercialTestStoreID, commercialTestOutletID)
	versionCopy := version
	return ResourceTarget{
		TargetType:           CommercialConfigurationTargetType,
		TargetID:             targetID,
		TenantID:             commercialTestTenantID,
		Scope:                validCommercialConfigurationTargetFacts(0).Scope,
		AuthoritativeVersion: &versionCopy,
		Exists:               true,
	}
}

type recordingTargetCapabilitySource struct {
	calls        int
	lastActor    ActorBinding
	lastTenantID string
	snapshot     CapabilitySnapshot
	err          error
}

func (source *recordingTargetCapabilitySource) CurrentCapabilitySnapshot(
	_ context.Context,
	actor ActorBinding,
	tenantID string,
) (CapabilitySnapshot, error) {
	source.calls++
	source.lastActor = actor
	source.lastTenantID = tenantID
	if source.err != nil {
		return CapabilitySnapshot{}, source.err
	}
	snapshot := source.snapshot
	if snapshot.ActorID == "" {
		snapshot.ActorID = actor.ActorID
	}
	if snapshot.ActorType == "" {
		snapshot.ActorType = actor.ActorType
	}
	if snapshot.TenantID == "" {
		snapshot.TenantID = tenantID
	}
	snapshot.Capabilities = append([]string(nil), snapshot.Capabilities...)
	return snapshot, nil
}

func (source *recordingTargetCapabilitySource) LookupTenantCapability(
	context.Context,
	ActorBinding,
	string,
	string,
) (AuthorizationDecision, error) {
	return allowAuthorization(AuditEventCapabilityAllowed, nil), nil
}

func (source *recordingTargetCapabilitySource) LookupCaseCapability(
	context.Context,
	ActorBinding,
	string,
	string,
) (AuthorizationDecision, error) {
	return allowAuthorization(AuditEventCapabilityAllowed, nil), nil
}

type fakeTenantTargets struct {
	byID map[string]TenantTarget
	err  error
}

func (f fakeTenantTargets) LoadStepUpTenantTarget(_ context.Context, tenantID string) (TenantTarget, error) {
	if f.err != nil {
		return TenantTarget{}, f.err
	}
	return f.byID[tenantID], nil
}

type fakeActorTargets struct {
	byID map[string]ActorTarget
	err  error
}

func (f fakeActorTargets) LoadStepUpActorTarget(_ context.Context, actorID string) (ActorTarget, error) {
	if f.err != nil {
		return ActorTarget{}, f.err
	}
	return f.byID[actorID], nil
}

type fakeResourceTargets struct {
	byID map[string]ResourceTarget
	err  error
}

func (f fakeResourceTargets) LoadStepUpResourceTarget(_ context.Context, targetType string, targetID string) (ResourceTarget, error) {
	if f.err != nil {
		return ResourceTarget{}, f.err
	}
	return f.byID[targetType+":"+targetID], nil
}

type fakeCaseTargets struct {
	byID map[string]PlatformCaseTarget
	err  error
}

func (f fakeCaseTargets) LoadStepUpPlatformCaseTarget(_ context.Context, caseID string) (PlatformCaseTarget, error) {
	if f.err != nil {
		return PlatformCaseTarget{}, f.err
	}
	return f.byID[caseID], nil
}

type fakeTargetCapabilities struct {
	snapshots          map[string]CapabilitySnapshot
	tenantCapabilities map[string]bool
	caseCapabilities   map[string]bool
	err                error
}

func (f fakeTargetCapabilities) CurrentCapabilitySnapshot(_ context.Context, actor ActorBinding, tenantID string) (CapabilitySnapshot, error) {
	if f.err != nil {
		return CapabilitySnapshot{}, f.err
	}
	snapshot := f.snapshots[actor.ActorID+"|"+tenantID]
	if snapshot.ActorID == "" {
		snapshot.ActorID = actor.ActorID
	}
	snapshot.ActorType = actor.ActorType
	snapshot.TenantID = tenantID
	return snapshot, nil
}

func (f fakeTargetCapabilities) LookupTenantCapability(_ context.Context, actor ActorBinding, tenantID string, capability string) (AuthorizationDecision, error) {
	if f.err != nil {
		return denyAuthorization(CodeStepUpUnavailable, DenialReasonAdapterUnavailable, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), f.err
	}
	if !f.tenantCapabilities[actor.ActorID+"|"+tenantID+"|"+capability] {
		return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), nil
	}
	return allowAuthorization(AuditEventCapabilityAllowed, map[string]any{"capability": capability}), nil
}

func (f fakeTargetCapabilities) LookupCaseCapability(_ context.Context, actor ActorBinding, caseID string, capability string) (AuthorizationDecision, error) {
	if f.err != nil {
		return denyAuthorization(CodeStepUpUnavailable, DenialReasonAdapterUnavailable, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), f.err
	}
	if !f.caseCapabilities[actor.ActorID+"|"+caseID+"|"+capability] {
		return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), nil
	}
	return allowAuthorization(AuditEventCapabilityAllowed, map[string]any{"capability": capability}), nil
}
