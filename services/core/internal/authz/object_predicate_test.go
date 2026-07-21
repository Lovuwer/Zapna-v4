package authz

import (
	"errors"
	"testing"

	"github.com/zapna/core/internal/api"
)

func TestResolveTenantRejectsSpoofedHeader(t *testing.T) {
	_, err := ResolveTenant(TenantResolutionInput{
		Source:                api.TenantSourceJWTMembership,
		AuthenticatedTenantID: "tenant-a",
		HeaderTenantID:        "tenant-b",
		HeaderAllowed:         true,
	})
	if !errors.Is(err, ErrTenantContextAmbiguous) {
		t.Fatalf("expected ambiguous tenant context, got %v", err)
	}
}

func TestResolveTenantRequiresAuthoritativeSource(t *testing.T) {
	_, err := ResolveTenant(TenantResolutionInput{Source: api.TenantSourceProviderMapping})
	if !errors.Is(err, ErrTenantRequired) {
		t.Fatalf("expected tenant required, got %v", err)
	}
}

func TestEvaluateObjectPredicateAllowsPositiveCustomerOwner(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{ID: "customer-1", TenantID: "tenant-a", Capabilities: []string{"customer.orders.read"}},
		Object{ID: "order-1", TenantID: "tenant-a", OwnerActorID: "customer-1", Exists: true},
		"customer.orders.read",
		PredicateCustomerOwnership,
	)
	if !decision.Allowed {
		t.Fatalf("expected allow, got %#v", decision)
	}
}

func TestUploadOwnerUploaderPredicateAllowsExactUploaderAndHidesGuessedUpload(t *testing.T) {
	actor := Actor{
		ID: "11111111-1111-4111-8111-111111111111", Type: "tenant_member",
		TenantID:     "22222222-2222-4222-8222-222222222222",
		Capabilities: []string{CapabilityUploadCancel}, MembershipTenantIDs: []string{"22222222-2222-4222-8222-222222222222"},
	}
	object := Object{
		ID: "33333333-3333-4333-8333-333333333333", Type: "upload",
		TenantID: actor.TenantID, OwnerActorID: actor.ID, Exists: true,
	}
	decision := EvaluateObjectPredicate(actor, object, CapabilityUploadCancel, PredicateUploadOwnerUploaderPending)
	if !decision.Allowed {
		t.Fatalf("exact uploader decision = %#v, want allow", decision)
	}

	object.OwnerActorID = "44444444-4444-4444-8444-444444444444"
	decision = EvaluateObjectPredicate(actor, object, CapabilityUploadCancel, PredicateUploadOwnerUploaderPending)
	if decision.Allowed || decision.Code != "object.not_found" || decision.AuditEvent != "authorization.object_hidden.denied" {
		t.Fatalf("guessed upload decision = %#v, want hidden", decision)
	}
}

func TestServiceTenantScopeRequiresExactServiceScopeAndCapability(t *testing.T) {
	actor := Actor{
		ID: "service:v2-033-parser", Type: "service", TenantID: uploadPredicateTenantID,
		Capabilities: []string{CapabilityUploadReadyForParseRead}, MembershipTenantIDs: []string{uploadPredicateTenantID},
	}
	object := Object{
		ID: uploadPredicateUploadID, Type: "upload_readiness", TenantID: uploadPredicateTenantID,
		StoreID: uploadPredicateStoreID, OutletID: uploadPredicateOutletID, Exists: true,
	}
	if decision := EvaluateObjectPredicate(actor, object, CapabilityUploadReadyForParseRead, PredicateServiceTenantScope); !decision.Allowed {
		t.Fatalf("exact service scope denied: %#v", decision)
	}
	for _, mutate := range []func(*Actor, *Object){
		func(actor *Actor, _ *Object) { actor.Capabilities = []string{CapabilityUploadReadyImageRead} },
		func(_ *Actor, object *Object) { object.StoreID = "" },
		func(_ *Actor, object *Object) { object.OutletID = "" },
		func(actor *Actor, _ *Object) { actor.Type = "tenant_member" },
	} {
		candidateActor, candidateObject := actor, object
		mutate(&candidateActor, &candidateObject)
		if decision := EvaluateObjectPredicate(candidateActor, candidateObject, CapabilityUploadReadyForParseRead, PredicateServiceTenantScope); decision.Allowed {
			t.Fatalf("incomplete service scope allowed: actor=%#v object=%#v", candidateActor, candidateObject)
		}
	}
}

func TestEvaluateObjectPredicateHidesCrossTenantObject(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{ID: "customer-1", TenantID: "tenant-a", Capabilities: []string{"customer.orders.read"}},
		Object{ID: "order-2", TenantID: "tenant-b", OwnerActorID: "customer-1", Exists: true},
		"customer.orders.read",
		PredicateCustomerOwnership,
	)
	if decision.Allowed || decision.Code != "object.not_found" {
		t.Fatalf("expected hidden 404, got %#v", decision)
	}
	if decision.SafeDiff["target_tenant_hint"] == "tenant-b" {
		t.Fatalf("safe diff leaked raw tenant id: %#v", decision.SafeDiff)
	}
}

func TestEvaluateObjectPredicateHidesSoftDeletedObject(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{ID: "customer-1", TenantID: "tenant-a", Capabilities: []string{"customer.orders.read"}},
		Object{ID: "order-1", TenantID: "tenant-a", OwnerActorID: "customer-1", Exists: true, SoftDeleted: true},
		"customer.orders.read",
		PredicateCustomerOwnership,
	)
	if decision.Allowed || decision.Code != "object.not_found" {
		t.Fatalf("expected hidden 404 for soft-deleted object, got %#v", decision)
	}
	if _, ok := decision.SafeDiff["target_id"]; ok {
		t.Fatalf("soft-deleted object denial leaked target id: %#v", decision.SafeDiff)
	}
}

func TestEvaluateObjectPredicateHidesPlatformCaseObjectWithoutCaseAccess(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{
			ID:            "platform-1",
			Type:          "platform_member",
			PlatformAdmin: true,
			Capabilities:  []string{"support.case.read"},
		},
		Object{ID: "case-object-1", TenantID: "tenant-b", Exists: true},
		"support.case.read",
		PredicatePlatformAdminCase,
	)
	if decision.Allowed || decision.Code != "object.not_found" {
		t.Fatalf("expected hidden 404 for platform object without case access, got %#v", decision)
	}
	if decision.SafeDiff["target_tenant_hint"] == "tenant-b" {
		t.Fatalf("safe diff leaked raw tenant id: %#v", decision.SafeDiff)
	}
}

func TestEvaluateObjectPredicateAllowsSupportCaseAccessForCaseTenant(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{
			ID:                   "support-1",
			Type:                 "platform_member",
			Capabilities:         []string{"support.case.read"},
			SupportCaseTenantIDs: []string{"tenant-b"},
		},
		Object{ID: "case-object-1", TenantID: "tenant-b", Exists: true},
		"support.case.read",
		PredicateSupportCaseAccess,
	)
	if !decision.Allowed {
		t.Fatalf("expected support case access to allow case tenant object, got %#v", decision)
	}
}

func TestEvaluateObjectPredicateRequiresExactSupportCaseWhenActorIsCaseBound(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{
			ID:                   "support-1",
			Type:                 "platform_member",
			Capabilities:         []string{"support.case.read"},
			SupportCaseTenantIDs: []string{"tenant-b"},
			SupportCaseObjectIDs: []string{"case-object-1"},
		},
		Object{ID: "case-object-2", TenantID: "tenant-b", Exists: true},
		"support.case.read",
		PredicateSupportCaseAccess,
	)
	if decision.Allowed || decision.Code != "object.not_found" {
		t.Fatalf("expected support case access to deny wrong exact case, got %#v", decision)
	}
}

func TestEvaluateObjectPredicateAllowsExactSupportCaseWhenActorIsCaseBound(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{
			ID:                   "support-1",
			Type:                 "platform_member",
			Capabilities:         []string{"support.case.read"},
			SupportCaseTenantIDs: []string{"tenant-b"},
			SupportCaseObjectIDs: []string{"case-object-1"},
		},
		Object{ID: "case-object-1", TenantID: "tenant-b", Exists: true},
		"support.case.read",
		PredicateSupportCaseAccess,
	)
	if !decision.Allowed {
		t.Fatalf("expected support case access to allow exact case, got %#v", decision)
	}
}

func TestEvaluateObjectPredicateHidesProviderMappingForNonProviderActor(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{
			ID:           "operator-1",
			Type:         "tenant_member",
			Capabilities: []string{"provider.mapping.read"},
		},
		Object{ID: "provider-object-1", TenantID: "tenant-b", ProviderAccountRef: "provider-acct-1", Exists: true},
		"provider.mapping.read",
		PredicateProviderServerMapping,
	)
	if decision.Allowed || decision.Code != "object.not_found" {
		t.Fatalf("expected hidden 404 for non-provider mapping access, got %#v", decision)
	}
}

func TestEvaluateObjectPredicateHidesProviderMappingWithoutProviderReference(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{
			ID:           "provider-1",
			Type:         "provider",
			Capabilities: []string{"provider.mapping.read"},
		},
		Object{ID: "provider-object-1", TenantID: "tenant-b", Exists: true},
		"provider.mapping.read",
		PredicateProviderServerMapping,
	)
	if decision.Allowed || decision.Code != "object.not_found" {
		t.Fatalf("expected hidden 404 for provider mapping without provider reference, got %#v", decision)
	}
}

func TestEvaluateObjectPredicateAllowsProviderMappingForProviderReference(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{
			ID:           "provider-1",
			Type:         "provider",
			Capabilities: []string{"provider.mapping.read"},
		},
		Object{ID: "provider-object-1", TenantID: "tenant-b", ProviderAccountRef: "provider-acct-1", Exists: true},
		"provider.mapping.read",
		PredicateProviderServerMapping,
	)
	if !decision.Allowed {
		t.Fatalf("expected provider mapping to allow provider-owned reference, got %#v", decision)
	}
}

func TestEvaluateObjectPredicateRejectsMissingCapabilityAndExpiredToken(t *testing.T) {
	decision := EvaluateObjectPredicate(Actor{TenantID: "tenant-a"}, Object{TenantID: "tenant-a", Exists: true}, "operator.orders.read", PredicateOperatorTenantMembership)
	if decision.Code != "permission.denied" {
		t.Fatalf("expected permission denied, got %#v", decision)
	}
	decision = EvaluateObjectPredicate(Actor{TenantID: "tenant-a", TokenExpired: true, Capabilities: []string{"operator.orders.read"}}, Object{TenantID: "tenant-a", Exists: true}, "operator.orders.read", PredicateOperatorTenantMembership)
	if decision.Code != "auth.identity_session_invalid" {
		t.Fatalf("expected token expired, got %#v", decision)
	}
}

func TestRequireCapabilityIgnoresDisplayRoleStrings(t *testing.T) {
	actor := Actor{
		ID:                   "platform-1",
		Type:                 "platform_member",
		TenantID:             "tenant-a",
		PlatformAdmin:        true,
		SupportCaseTenantIDs: []string{"tenant-a"},
		Capabilities:         []string{"role:platform_admin", "support_lead"},
	}

	if err := RequireCapability(actor, "support.case.read"); !errors.Is(err, ErrCapabilityMissing) {
		t.Fatalf("display role strings must not satisfy capability checks, got %v", err)
	}

	decision := EvaluateObjectPredicate(
		actor,
		Object{ID: "case-1", TenantID: "tenant-a", Exists: true},
		"support.case.read",
		PredicatePlatformAdminCase,
	)
	if decision.Allowed || decision.Code != "permission.denied" {
		t.Fatalf("display role strings must not authorize object access, got %#v", decision)
	}
}

func TestPickerOutletMembershipRequiresExactActivePickerScope(t *testing.T) {
	tenantID := "22222222-2222-4222-8222-222222222222"
	actor := Actor{
		ID:                  "11111111-1111-4111-8111-111111111111",
		Type:                "tenant_member",
		TenantID:            tenantID,
		Capabilities:        []string{CapabilityPickerTasksRead, CapabilityPickerTasksClaim},
		MembershipTenantIDs: []string{tenantID},
		OutletScopes: []OutletScope{{
			TenantID: tenantID,
			StoreID:  "33333333-3333-4333-8333-333333333333",
			OutletID: "44444444-4444-4444-8444-444444444444",
		}},
	}
	object := Object{
		ID:       "55555555-5555-4555-8555-555555555555",
		TenantID: tenantID,
		StoreID:  actor.OutletScopes[0].StoreID,
		OutletID: actor.OutletScopes[0].OutletID,
		Exists:   true,
	}
	for _, capability := range []string{CapabilityPickerTasksRead, CapabilityPickerTasksClaim} {
		if decision := EvaluateObjectPredicate(actor, object, capability, PredicatePickerOutletMembership); !decision.Allowed {
			t.Fatalf("exact picker outlet membership denied %q: %#v", capability, decision)
		}
	}

	cases := map[string]func(*Actor, *Object){
		"wrong actor type":   func(a *Actor, _ *Object) { a.Type = "service" },
		"expired token":      func(a *Actor, _ *Object) { a.TokenExpired = true },
		"missing membership": func(a *Actor, _ *Object) { a.MembershipTenantIDs = nil; a.TenantID = "" },
		"missing capability": func(a *Actor, _ *Object) { a.Capabilities = nil },
		"missing scope":      func(a *Actor, _ *Object) { a.OutletScopes = nil },
		"wrong tenant":       func(_ *Actor, o *Object) { o.TenantID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" },
		"wrong store":        func(_ *Actor, o *Object) { o.StoreID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb" },
		"wrong outlet":       func(_ *Actor, o *Object) { o.OutletID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc" },
		"inactive object":    func(_ *Actor, o *Object) { o.SoftDeleted = true },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			candidateActor, candidateObject := actor, object
			mutate(&candidateActor, &candidateObject)
			decision := EvaluateObjectPredicate(candidateActor, candidateObject, CapabilityPickerTasksRead, PredicatePickerOutletMembership)
			if decision.Allowed || decision.Code != "object.not_found" {
				t.Fatalf("decision = %#v, want hidden object", decision)
			}
		})
	}
}

func TestPickerOutletMembershipNeverReplacesClaimedTaskAssignment(t *testing.T) {
	actor := Actor{
		ID:                  "11111111-1111-4111-8111-111111111111",
		Type:                "tenant_member",
		TenantID:            "22222222-2222-4222-8222-222222222222",
		Capabilities:        []string{CapabilityPickerOrdersPack},
		MembershipTenantIDs: []string{"22222222-2222-4222-8222-222222222222"},
		OutletScopes: []OutletScope{{
			TenantID: "22222222-2222-4222-8222-222222222222",
			StoreID:  "33333333-3333-4333-8333-333333333333",
			OutletID: "44444444-4444-4444-8444-444444444444",
		}},
	}
	claimed := Object{
		ID:              "55555555-5555-4555-8555-555555555555",
		TenantID:        actor.TenantID,
		StoreID:         actor.OutletScopes[0].StoreID,
		OutletID:        actor.OutletScopes[0].OutletID,
		AssignedActorID: "66666666-6666-4666-8666-666666666666",
		Exists:          true,
	}
	decision := EvaluateObjectPredicate(actor, claimed, CapabilityPickerOrdersPack, PredicatePickerAssignment)
	if decision.Allowed {
		t.Fatalf("outlet membership replaced claimed-task assignment: %#v", decision)
	}
}

func TestPickerOutletMembershipOnlyAuthorizesQueueAndClaimCapabilities(t *testing.T) {
	tenantID := "22222222-2222-4222-8222-222222222222"
	actor := Actor{
		ID:                  "11111111-1111-4111-8111-111111111111",
		Type:                "tenant_member",
		TenantID:            tenantID,
		MembershipTenantIDs: []string{tenantID},
		OutletScopes: []OutletScope{{
			TenantID: tenantID,
			StoreID:  "33333333-3333-4333-8333-333333333333",
			OutletID: "44444444-4444-4444-8444-444444444444",
		}},
	}
	object := Object{
		ID:       "55555555-5555-4555-8555-555555555555",
		TenantID: tenantID,
		StoreID:  actor.OutletScopes[0].StoreID,
		OutletID: actor.OutletScopes[0].OutletID,
		Exists:   true,
	}

	for _, capability := range []string{
		CapabilityPickerOrdersRead,
		CapabilityPickerLinesResolve,
		CapabilityPickerOrdersPack,
		CapabilityPickerPickupHandoff,
	} {
		t.Run(capability, func(t *testing.T) {
			candidate := actor
			candidate.Capabilities = []string{capability}
			decision := EvaluateObjectPredicate(candidate, object, capability, PredicatePickerOutletMembership)
			if decision.Allowed || decision.Code != "object.not_found" {
				t.Fatalf("outlet membership authorized claimed-operation capability %q: %#v", capability, decision)
			}
		})
	}
}
