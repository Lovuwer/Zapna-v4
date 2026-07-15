package authz

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/zapna/core/internal/tenantscope"
)

func TestUploadObjectPredicateGrantRequiresAuthoritativeResolverSuccess(t *testing.T) {
	resolver := &fakeExactUploadAuthorityResolver{scope: validUploadPredicateScope()}
	grant, err := ResolveExactUploadSupportGrant(
		context.Background(), resolver, uploadPredicateActorID, uploadPredicateCaseID, uploadPredicateUploadID,
	)
	if err != nil || grant == nil || resolver.calls != 1 {
		t.Fatalf("ResolveExactUploadSupportGrant = %#v, %v; resolver calls = %d", grant, err, resolver.calls)
	}

	resolver.err = errors.New("binding not active")
	grant, err = ResolveExactUploadSupportGrant(
		context.Background(), resolver, uploadPredicateActorID, uploadPredicateCaseID, uploadPredicateUploadID,
	)
	if err == nil || grant != nil {
		t.Fatalf("resolver denial issued grant %#v with error %v", grant, err)
	}
}

const (
	uploadPredicateActorID  = "11111111-1111-4111-8111-111111111111"
	uploadPredicateCaseID   = "22222222-2222-4222-8222-222222222222"
	uploadPredicateTenantID = "33333333-3333-4333-8333-333333333333"
	uploadPredicateStoreID  = "44444444-4444-4444-8444-444444444444"
	uploadPredicateOutletID = "55555555-5555-4555-8555-555555555555"
	uploadPredicateUploadID = "66666666-6666-4666-8666-666666666666"
)

func TestUploadObjectPredicateTenantAllowsCapableMemberWithCompleteExactScope(t *testing.T) {
	decision := EvaluateObjectPredicate(
		Actor{
			ID:                  uploadPredicateActorID,
			Type:                "tenant_member",
			TenantID:            uploadPredicateTenantID,
			Capabilities:        []string{CapabilityUploadMetadataRead},
			MembershipTenantIDs: []string{uploadPredicateTenantID},
		},
		validUploadPredicateObject(),
		CapabilityUploadMetadataRead,
		PredicateTenantUploadScopeOrExactSupportCase,
	)

	if !decision.Allowed || decision.AuditEvent != "authorization.tenant_upload_scope.allowed" {
		t.Fatalf("complete tenant upload scope decision = %#v, want allow", decision)
	}
}

func TestUploadObjectPredicateTenantHidesIncompleteCrossTenantAndMissingCapability(t *testing.T) {
	baseActor := Actor{
		ID:                  uploadPredicateActorID,
		Type:                "tenant_member",
		TenantID:            uploadPredicateTenantID,
		Capabilities:        []string{CapabilityUploadMetadataRead},
		MembershipTenantIDs: []string{uploadPredicateTenantID},
	}
	baseObject := validUploadPredicateObject()

	tests := []struct {
		name         string
		mutateActor  func(*Actor)
		mutateObject func(*Object)
		capability   string
	}{
		{name: "missing tenant", mutateObject: func(object *Object) { object.TenantID = "" }},
		{name: "missing store", mutateObject: func(object *Object) { object.StoreID = "" }},
		{name: "missing outlet", mutateObject: func(object *Object) { object.OutletID = "" }},
		{name: "missing upload", mutateObject: func(object *Object) { object.ID = "" }},
		{name: "wrong object type", mutateObject: func(object *Object) { object.Type = "catalog" }},
		{name: "noncanonical scope", mutateObject: func(object *Object) { object.StoreID = " " + object.StoreID }},
		{name: "cross tenant", mutateObject: func(object *Object) { object.TenantID = "77777777-7777-4777-8777-777777777777" }},
		{name: "missing capability", mutateActor: func(actor *Actor) { actor.Capabilities = nil }},
		{name: "platform snapshot cannot use tenant path", mutateActor: func(actor *Actor) {
			actor.Type = "platform_member"
			actor.SupportCaseTenantIDs = []string{uploadPredicateTenantID}
			actor.SupportCaseObjectIDs = []string{uploadPredicateUploadID}
		}},
		{name: "expired actor", mutateActor: func(actor *Actor) { actor.TokenExpired = true }},
		{name: "wrong route capability", capability: CapabilityUploadCancel},
		{name: "missing object", mutateObject: func(object *Object) { object.Exists = false }},
		{name: "deleted object", mutateObject: func(object *Object) { object.SoftDeleted = true }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actor := baseActor
			actor.Capabilities = append([]string(nil), baseActor.Capabilities...)
			object := baseObject
			if test.mutateActor != nil {
				test.mutateActor(&actor)
			}
			if test.mutateObject != nil {
				test.mutateObject(&object)
			}
			capability := test.capability
			if capability == "" {
				capability = CapabilityUploadMetadataRead
			}

			assertHiddenUploadPredicateDecision(t, EvaluateObjectPredicate(
				actor,
				object,
				capability,
				PredicateTenantUploadScopeOrExactSupportCase,
			))
		})
	}
}

func TestUploadObjectPredicateExactSupportAllowsResolverVerifiedGrantWithoutJWTCapability(t *testing.T) {
	object := validUploadPredicateObject()
	object.SupportCaseID = uploadPredicateCaseID
	object.ExactUploadSupportGrant = resolvedExactUploadSupportGrant(t,
		uploadPredicateActorID,
		uploadPredicateCaseID,
		uploadPredicateUploadID,
		validUploadPredicateScope(),
	)
	actor := Actor{ID: uploadPredicateActorID, Type: "platform_member"}

	decision := EvaluateObjectPredicate(
		actor,
		object,
		CapabilityUploadMetadataRead,
		PredicateTenantUploadScopeOrExactSupportCase,
	)

	if !decision.Allowed || decision.AuditEvent != "authorization.exact_upload_support_case.allowed" {
		t.Fatalf("exact support grant decision = %#v, want allow", decision)
	}
	if actor.HasCapability(CapabilityUploadMetadataRead) {
		t.Fatal("test setup unexpectedly put exact-case capability in the normal actor snapshot")
	}
}

func TestUploadObjectPredicateSupportCaseContextAlwaysForcesExactGrantPath(t *testing.T) {
	actor := Actor{
		ID:                  uploadPredicateActorID,
		Type:                "tenant_member",
		TenantID:            uploadPredicateTenantID,
		Capabilities:        []string{CapabilityUploadMetadataRead},
		MembershipTenantIDs: []string{uploadPredicateTenantID},
	}
	object := validUploadPredicateObject()
	object.SupportCaseID = uploadPredicateCaseID

	assertHiddenUploadPredicateDecision(t, EvaluateObjectPredicate(
		actor,
		object,
		CapabilityUploadMetadataRead,
		PredicateTenantUploadScopeOrExactSupportCase,
	))
}

func TestUploadObjectPredicateExactSupportHidesEveryGrantMismatch(t *testing.T) {
	baseObject := validUploadPredicateObject()
	baseObject.SupportCaseID = uploadPredicateCaseID
	baseActor := Actor{ID: uploadPredicateActorID, Type: "platform_member"}

	tests := []struct {
		name            string
		actor           Actor
		object          Object
		grantActor      string
		grantCase       string
		grantUpload     string
		grantScope      tenantscope.Scope
		capability      string
		missingGrant    bool
		opaqueZeroGrant bool
	}{
		{name: "missing grant", actor: baseActor, object: baseObject, missingGrant: true},
		{name: "opaque zero grant", actor: baseActor, object: baseObject, opaqueZeroGrant: true},
		{name: "missing case context", actor: baseActor, object: func() Object { value := baseObject; value.SupportCaseID = ""; return value }()},
		{name: "actor mismatch", actor: baseActor, object: baseObject, grantActor: "77777777-7777-4777-8777-777777777777"},
		{name: "case mismatch", actor: baseActor, object: baseObject, grantCase: "77777777-7777-4777-8777-777777777777"},
		{name: "tenant mismatch", actor: baseActor, object: baseObject, grantScope: tenantscope.Scope{TenantID: "77777777-7777-4777-8777-777777777777", StoreID: uploadPredicateStoreID, OutletID: uploadPredicateOutletID}},
		{name: "store mismatch", actor: baseActor, object: baseObject, grantScope: tenantscope.Scope{TenantID: uploadPredicateTenantID, StoreID: "77777777-7777-4777-8777-777777777777", OutletID: uploadPredicateOutletID}},
		{name: "outlet mismatch", actor: baseActor, object: baseObject, grantScope: tenantscope.Scope{TenantID: uploadPredicateTenantID, StoreID: uploadPredicateStoreID, OutletID: "77777777-7777-4777-8777-777777777777"}},
		{name: "upload mismatch", actor: baseActor, object: baseObject, grantUpload: "77777777-7777-4777-8777-777777777777"},
		{name: "wrong route capability", actor: baseActor, object: baseObject, capability: CapabilityUploadCancel},
		{name: "wrong actor type", actor: Actor{ID: uploadPredicateActorID, Type: "tenant_member"}, object: baseObject},
		{name: "expired actor", actor: Actor{ID: uploadPredicateActorID, Type: "platform_member", TokenExpired: true}, object: baseObject},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			object := test.object
			switch {
			case test.missingGrant:
				object.ExactUploadSupportGrant = nil
			case test.opaqueZeroGrant:
				object.ExactUploadSupportGrant = &ExactUploadSupportGrant{}
			default:
				actorID := firstNonEmptyUploadPredicateTestValue(test.grantActor, uploadPredicateActorID)
				caseID := firstNonEmptyUploadPredicateTestValue(test.grantCase, uploadPredicateCaseID)
				uploadID := firstNonEmptyUploadPredicateTestValue(test.grantUpload, uploadPredicateUploadID)
				scope := test.grantScope
				if !scope.Complete() {
					scope = validUploadPredicateScope()
				}
				object.ExactUploadSupportGrant = resolvedExactUploadSupportGrant(t, actorID, caseID, uploadID, scope)
			}
			capability := firstNonEmptyUploadPredicateTestValue(test.capability, CapabilityUploadMetadataRead)

			assertHiddenUploadPredicateDecision(t, EvaluateObjectPredicate(
				test.actor,
				object,
				capability,
				PredicateTenantUploadScopeOrExactSupportCase,
			))
		})
	}
}

func TestUploadObjectPredicateGrantIssuerRejectsIncompleteAuthority(t *testing.T) {
	for _, test := range []struct {
		name     string
		actorID  string
		caseID   string
		uploadID string
		scope    tenantscope.Scope
	}{
		{name: "empty actor", caseID: uploadPredicateCaseID, uploadID: uploadPredicateUploadID, scope: validUploadPredicateScope()},
		{name: "empty case", actorID: uploadPredicateActorID, uploadID: uploadPredicateUploadID, scope: validUploadPredicateScope()},
		{name: "empty upload", actorID: uploadPredicateActorID, caseID: uploadPredicateCaseID, scope: validUploadPredicateScope()},
		{name: "tenant-only scope", actorID: uploadPredicateActorID, caseID: uploadPredicateCaseID, uploadID: uploadPredicateUploadID, scope: tenantscope.Scope{TenantID: uploadPredicateTenantID}},
		{name: "noncanonical actor", actorID: " " + uploadPredicateActorID, caseID: uploadPredicateCaseID, uploadID: uploadPredicateUploadID, scope: validUploadPredicateScope()},
	} {
		t.Run(test.name, func(t *testing.T) {
			resolver := &fakeExactUploadAuthorityResolver{scope: test.scope}
			grant, err := ResolveExactUploadSupportGrant(context.Background(), resolver, test.actorID, test.caseID, test.uploadID)
			if grant != nil || err == nil {
				t.Fatalf("issuer returned grant for incomplete authority: %#v, %v", grant, err)
			}
		})
	}
}

func TestUploadObjectPredicateGrantIsNotPartOfActorSnapshot(t *testing.T) {
	actorType := reflect.TypeOf(Actor{})
	for _, fieldName := range []string{"ExactUploadSupportGrant", "SupportGrant", "SupportCaseGrant"} {
		if _, exists := actorType.FieldByName(fieldName); exists {
			t.Fatalf("Actor exposes request-local exact support grant field %q", fieldName)
		}
	}
}

func validUploadPredicateObject() Object {
	return Object{
		ID:       uploadPredicateUploadID,
		Type:     "upload",
		TenantID: uploadPredicateTenantID,
		StoreID:  uploadPredicateStoreID,
		OutletID: uploadPredicateOutletID,
		Exists:   true,
	}
}

func validUploadPredicateScope() tenantscope.Scope {
	return tenantscope.Scope{
		TenantID: uploadPredicateTenantID,
		StoreID:  uploadPredicateStoreID,
		OutletID: uploadPredicateOutletID,
	}
}

func assertHiddenUploadPredicateDecision(t *testing.T, decision Decision) {
	t.Helper()
	if decision.Allowed || decision.Code != "object.not_found" || decision.AuditEvent != "authorization.object_hidden.denied" {
		t.Fatalf("decision = %#v, want uniform hidden-object denial", decision)
	}
	for _, forbidden := range []string{
		uploadPredicateCaseID,
		uploadPredicateTenantID,
		uploadPredicateStoreID,
		uploadPredicateOutletID,
		uploadPredicateUploadID,
	} {
		for _, value := range decision.SafeDiff {
			if text, ok := value.(string); ok && text == forbidden {
				t.Fatalf("hidden decision leaked raw authority value %q: %#v", forbidden, decision.SafeDiff)
			}
		}
	}
}

func firstNonEmptyUploadPredicateTestValue(value string, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func resolvedExactUploadSupportGrant(
	t *testing.T,
	actorID string,
	caseID string,
	uploadID string,
	scope tenantscope.Scope,
) *ExactUploadSupportGrant {
	t.Helper()
	grant, err := ResolveExactUploadSupportGrant(
		context.Background(),
		&fakeExactUploadAuthorityResolver{scope: scope},
		actorID,
		caseID,
		uploadID,
	)
	if err != nil || grant == nil {
		t.Fatalf("resolve exact upload support grant = %#v, %v", grant, err)
	}
	return grant
}

type fakeExactUploadAuthorityResolver struct {
	scope tenantscope.Scope
	err   error
	calls int
}

func (resolver *fakeExactUploadAuthorityResolver) ResolveExactUploadSupportAuthority(
	_ context.Context,
	actorID string,
	caseID string,
	uploadID string,
) (tenantscope.Scope, error) {
	resolver.calls++
	if actorID == "" || caseID == "" || uploadID == "" {
		return tenantscope.Scope{}, errors.New("incomplete request")
	}
	return resolver.scope, resolver.err
}
