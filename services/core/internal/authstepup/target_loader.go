package authstepup

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/tenantscope"
)

type ActorTargetSource interface {
	LoadStepUpActorTarget(ctx context.Context, actorID string) (ActorTarget, error)
}

type TenantTargetSource interface {
	LoadStepUpTenantTarget(ctx context.Context, tenantID string) (TenantTarget, error)
}

type ResourceTargetSource interface {
	LoadStepUpResourceTarget(ctx context.Context, targetType string, targetID string) (ResourceTarget, error)
}

type PlatformCaseTargetSource interface {
	LoadStepUpPlatformCaseTarget(ctx context.Context, caseID string) (PlatformCaseTarget, error)
}

type TargetCapabilitySource interface {
	CurrentCapabilitySnapshot(ctx context.Context, actor ActorBinding, tenantID string) (CapabilitySnapshot, error)
	LookupTenantCapability(ctx context.Context, actor ActorBinding, tenantID string, capability string) (AuthorizationDecision, error)
	LookupCaseCapability(ctx context.Context, actor ActorBinding, caseID string, capability string) (AuthorizationDecision, error)
}

type TargetSources struct {
	Actors       ActorTargetSource
	Tenants      TenantTargetSource
	Resources    ResourceTargetSource
	Cases        PlatformCaseTargetSource
	Capabilities TargetCapabilitySource
}

type TargetLoader struct {
	sources TargetSources
}

type TargetLoadRequest struct {
	ActionKey        string
	ActorID          string
	TenantID         string
	Binding          TargetBinding
	RouteTargetType  string
	RouteTargetID    string
	CaseID           string
	Capability       string
	ActorTenantIDs   []string
	ClientTargetHash string
	ClientTenantID   string
	Now              time.Time
}

type TargetLookupContext struct {
	RequestID          string
	ActorID            string
	ActorType          ActorType
	TenantID           string
	CandidateTenantIDs []string
}

type targetLookupContextKey struct{}

func ContextWithTargetLookup(ctx context.Context, lookup TargetLookupContext) context.Context {
	return context.WithValue(ctx, targetLookupContextKey{}, lookup)
}

func TargetLookupFromContext(ctx context.Context) TargetLookupContext {
	if lookup, ok := ctx.Value(targetLookupContextKey{}).(TargetLookupContext); ok {
		lookup.CandidateTenantIDs = append([]string(nil), lookup.CandidateTenantIDs...)
		return lookup
	}
	return TargetLookupContext{}
}

type ActorTarget struct {
	ActorID string
	Exists  bool
}

type TenantTarget struct {
	TenantID string
	Exists   bool
}

type ResourceTarget struct {
	TargetType           string
	TargetID             string
	TenantID             string
	OwnerActorID         string
	Scope                tenantscope.Scope
	AuthoritativeVersion *uint64
	Exists               bool
	SoftDeleted          bool
}

type PlatformCaseTarget struct {
	CaseID            string
	AssignedActorIDs  []string
	AuthorizedTargets []CaseAuthorizedTarget
	Exists            bool
	ExpiresAt         time.Time
}

type CaseAuthorizedTarget struct {
	TargetType string
	TargetID   string
	TenantID   string
}

func NewTargetLoader(sources TargetSources) TargetLoader {
	return TargetLoader{sources: sources}
}

func (l TargetLoader) Load(ctx context.Context, request TargetLoadRequest) (Target, AuthorizationDecision, error) {
	if request.ClientTargetHash != "" {
		return Target{}, targetMismatchDecision("client_target_hash"), nil
	}
	if request.ClientTenantID != "" {
		return Target{}, targetNotOwnedDecision("client_tenant_authority"), nil
	}

	switch request.Binding {
	case TargetBindingActor:
		return l.loadActor(ctx, request)
	case TargetBindingTenant:
		return l.loadTenant(ctx, request)
	case TargetBindingResource:
		return l.loadResource(ctx, request)
	case TargetBindingCase:
		return l.loadCase(ctx, request)
	case TargetBindingNone:
		if request.RouteTargetType != "" || request.RouteTargetID != "" {
			return Target{}, targetNotOwnedDecision("none_binding_targetful_route"), nil
		}
		target := Target{ActionKey: request.ActionKey, ActorID: request.ActorID, Binding: TargetBindingNone, TargetType: "none", TargetID: "none"}
		if _, err := CanonicalTargetJSON(target); err != nil {
			return Target{}, targetNotOwnedDecision("invalid_none_target"), nil
		}
		return target, allowAuthorization(string(EventAuthStepUpChallengeCreated), map[string]any{"target_binding": TargetBindingNone}), nil
	default:
		return Target{}, targetNotOwnedDecision("invalid_binding"), nil
	}
}

func (l TargetLoader) loadActor(ctx context.Context, request TargetLoadRequest) (Target, AuthorizationDecision, error) {
	if request.RouteTargetID != "" && request.RouteTargetID != request.ActorID {
		return Target{}, targetNotOwnedDecision("actor_mismatch"), nil
	}
	if l.sources.Actors == nil {
		return Target{}, targetSourceUnavailableDecision("actor"), fmt.Errorf("actor target source is required")
	}
	actor, err := l.sources.Actors.LoadStepUpActorTarget(ctx, request.ActorID)
	if err != nil {
		return Target{}, targetSourceUnavailableDecision("actor"), err
	}
	if !actor.Exists || actor.ActorID != request.ActorID {
		return Target{}, targetNotOwnedDecision("actor_missing"), nil
	}
	target := Target{
		ActionKey:    request.ActionKey,
		ActorID:      request.ActorID,
		Binding:      TargetBindingActor,
		OwnerActorID: request.ActorID,
		TargetID:     request.ActorID,
		TargetType:   "actor",
	}
	if _, err := CanonicalTargetJSON(target); err != nil {
		return Target{}, targetNotOwnedDecision("invalid_actor_target"), nil
	}
	return target, targetLoadedDecision(TargetBindingActor), nil
}

func (l TargetLoader) loadTenant(ctx context.Context, request TargetLoadRequest) (Target, AuthorizationDecision, error) {
	if l.sources.Tenants == nil {
		return Target{}, targetSourceUnavailableDecision("tenant"), fmt.Errorf("tenant target source is required")
	}
	tenant, err := l.sources.Tenants.LoadStepUpTenantTarget(ctx, request.RouteTargetID)
	if err != nil {
		return Target{}, targetSourceUnavailableDecision("tenant"), err
	}
	if !tenant.Exists || tenant.TenantID == "" || tenant.TenantID != request.TenantID || !slices.Contains(request.ActorTenantIDs, tenant.TenantID) {
		return Target{}, targetNotOwnedDecision("tenant_not_owned"), nil
	}
	capabilityDecision, err := l.requireTenantCapability(ctx, request, tenant.TenantID)
	if err != nil || !capabilityDecision.Allowed {
		return Target{}, capabilityDecision, err
	}
	target := Target{
		ActionKey:  request.ActionKey,
		ActorID:    request.ActorID,
		Binding:    TargetBindingTenant,
		TargetID:   tenant.TenantID,
		TargetType: "tenant",
		TenantID:   tenant.TenantID,
	}
	if _, err := CanonicalTargetJSON(target); err != nil {
		return Target{}, targetNotOwnedDecision("invalid_tenant_target"), nil
	}
	return target, targetLoadedDecision(TargetBindingTenant), nil
}

func (l TargetLoader) loadResource(ctx context.Context, request TargetLoadRequest) (Target, AuthorizationDecision, error) {
	if strings.TrimSpace(request.Capability) == "" {
		return Target{}, targetNotOwnedDecision("missing_capability"), nil
	}
	if interfaceValueIsNil(l.sources.Capabilities) {
		return Target{}, targetSourceUnavailableDecision("capability"), fmt.Errorf("capability target source is required")
	}
	actorBinding := actorBindingFromRequest(ctx, request)
	snapshot, err := l.sources.Capabilities.CurrentCapabilitySnapshot(ctx, actorBinding, request.TenantID)
	if err != nil {
		return Target{}, targetSourceUnavailableDecision("capability"), err
	}
	capabilityDecision := snapshot.RequireExactCapability(request.Capability)
	if !capabilityDecision.Allowed {
		return Target{}, targetNotOwnedDecision("resource_not_owned"), nil
	}
	if interfaceValueIsNil(l.sources.Resources) {
		return Target{}, targetSourceUnavailableDecision("resource"), fmt.Errorf("resource target source is required")
	}
	resource, err := l.sources.Resources.LoadStepUpResourceTarget(ctx, request.RouteTargetType, request.RouteTargetID)
	if err != nil {
		return Target{}, targetSourceUnavailableDecision("resource"), err
	}
	if !resource.Exists ||
		resource.TargetType != request.RouteTargetType ||
		resource.TargetID != request.RouteTargetID ||
		resource.TenantID != request.TenantID {
		return Target{}, targetNotOwnedDecision("resource_not_owned"), nil
	}
	resourceScope, err := validatedResourceTargetScope(resource)
	if err != nil {
		return Target{}, targetSourceUnavailableDecision("resource"), err
	}
	actor := authz.Actor{
		ID:                  request.ActorID,
		Type:                string(actorBinding.ActorType),
		TenantID:            request.TenantID,
		MembershipTenantIDs: request.ActorTenantIDs,
		Capabilities:        append([]string(nil), snapshot.Capabilities...),
	}
	predicate := authz.PredicateOwnerCapability
	if resource.OwnerActorID != "" {
		predicate = authz.PredicateCustomerOwnership
	}
	authzDecision := authz.EvaluateObjectPredicate(actor, authz.Object{
		ID:           resource.TargetID,
		Type:         resource.TargetType,
		TenantID:     resource.TenantID,
		StoreID:      resourceScope.StoreID,
		OutletID:     resourceScope.OutletID,
		OwnerActorID: resource.OwnerActorID,
		Exists:       resource.Exists,
		SoftDeleted:  resource.SoftDeleted,
	}, request.Capability, predicate)
	if !authzDecision.Allowed {
		return Target{}, targetNotOwnedDecision("resource_not_owned"), nil
	}
	target, err := normalizeTarget(Target{
		ActionKey:            request.ActionKey,
		ActorID:              request.ActorID,
		Binding:              TargetBindingResource,
		OwnerActorID:         resource.OwnerActorID,
		TargetID:             resource.TargetID,
		TargetType:           resource.TargetType,
		TenantID:             resource.TenantID,
		resourceScope:        resourceScope,
		authoritativeVersion: cloneExpectedVersion(resource.AuthoritativeVersion),
	})
	if err != nil {
		return Target{}, targetNotOwnedDecision("invalid_resource_target"), nil
	}
	if _, err := CanonicalTargetJSON(target); err != nil {
		return Target{}, targetNotOwnedDecision("invalid_resource_target"), nil
	}
	return target, targetLoadedDecision(TargetBindingResource), nil
}

func (l TargetLoader) loadCase(ctx context.Context, request TargetLoadRequest) (Target, AuthorizationDecision, error) {
	if l.sources.Cases == nil {
		return Target{}, targetSourceUnavailableDecision("case"), fmt.Errorf("platform case target source is required")
	}
	caseID := request.CaseID
	if caseID == "" {
		caseID = request.RouteTargetID
	}
	platformCase, err := l.sources.Cases.LoadStepUpPlatformCaseTarget(ctx, caseID)
	if err != nil {
		return Target{}, targetSourceUnavailableDecision("case"), err
	}
	now := request.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if !platformCase.Exists || platformCase.CaseID != caseID || (!platformCase.ExpiresAt.IsZero() && !platformCase.ExpiresAt.After(now)) || !slices.Contains(platformCase.AssignedActorIDs, request.ActorID) {
		return Target{}, targetNotOwnedDecision("case_not_owned"), nil
	}
	authorizedTarget, ok := caseAuthorizesRouteTarget(platformCase, request.RouteTargetType, request.RouteTargetID)
	if !ok {
		return Target{}, targetNotOwnedDecision("case_not_owned"), nil
	}
	capabilityDecision, err := l.requireCaseCapability(ctx, request, platformCase.CaseID)
	if err != nil || !capabilityDecision.Allowed {
		return Target{}, capabilityDecision, err
	}
	target := Target{
		ActionKey:          request.ActionKey,
		ActorID:            request.ActorID,
		Binding:            TargetBindingCase,
		CaseID:             platformCase.CaseID,
		TargetID:           platformCase.CaseID,
		TargetType:         "platform_case",
		AuthorizedTenantID: lowerUUID(authorizedTarget.TenantID),
	}
	if _, err := CanonicalTargetJSON(target); err != nil {
		return Target{}, targetNotOwnedDecision("invalid_case_target"), nil
	}
	return target, targetLoadedDecision(TargetBindingCase), nil
}

func caseAuthorizesRouteTarget(platformCase PlatformCaseTarget, targetType string, targetID string) (CaseAuthorizedTarget, bool) {
	if targetType == "" || targetID == "" {
		return CaseAuthorizedTarget{}, false
	}
	if targetType == "platform_case" && targetID == platformCase.CaseID {
		return CaseAuthorizedTarget{TargetType: targetType, TargetID: targetID}, true
	}
	for _, target := range platformCase.AuthorizedTargets {
		if target.TargetType == targetType && target.TargetID == targetID {
			return target, true
		}
	}
	return CaseAuthorizedTarget{}, false
}

func (l TargetLoader) requireTenantCapability(ctx context.Context, request TargetLoadRequest, tenantID string) (AuthorizationDecision, error) {
	if interfaceValueIsNil(l.sources.Capabilities) {
		return targetSourceUnavailableDecision("capability"), fmt.Errorf("capability target source is required")
	}
	decision, err := l.sources.Capabilities.LookupTenantCapability(ctx, actorBindingFromRequest(ctx, request), tenantID, request.Capability)
	if err != nil {
		return targetSourceUnavailableDecision("capability"), err
	}
	return decision, nil
}

func (l TargetLoader) requireCaseCapability(ctx context.Context, request TargetLoadRequest, caseID string) (AuthorizationDecision, error) {
	if interfaceValueIsNil(l.sources.Capabilities) {
		return targetSourceUnavailableDecision("capability"), fmt.Errorf("capability target source is required")
	}
	decision, err := l.sources.Capabilities.LookupCaseCapability(ctx, actorBindingFromRequest(ctx, request), caseID, request.Capability)
	if err != nil {
		return targetSourceUnavailableDecision("capability"), err
	}
	return decision, nil
}

func actorBindingFromRequest(ctx context.Context, request TargetLoadRequest) ActorBinding {
	binding := ActorBinding{ActorID: request.ActorID}
	lookup := TargetLookupFromContext(ctx)
	if lookup.ActorID == request.ActorID && lookup.TenantID == request.TenantID {
		binding.ActorType = lookup.ActorType
	}
	return binding
}

func validatedResourceTargetScope(resource ResourceTarget) (tenantscope.Scope, error) {
	scope := resource.Scope
	if scope == (tenantscope.Scope{}) {
		if resource.TargetType == CommercialConfigurationTargetType {
			return tenantscope.Scope{}, fmt.Errorf("commercial configuration target scope is required")
		}
		return tenantscope.Scope{}, nil
	}
	if !scope.CanonicalUUIDs() || scope.TenantID != resource.TenantID {
		return tenantscope.Scope{}, fmt.Errorf("resource target scope is invalid")
	}
	if resource.TargetType == CommercialConfigurationTargetType {
		storeID, outletID, ok := parseCommercialConfigurationTargetID(resource.TargetID)
		if !ok || scope.StoreID != storeID || scope.OutletID != outletID {
			return tenantscope.Scope{}, fmt.Errorf("commercial configuration target scope is inconsistent")
		}
	}
	return scope, nil
}

func targetLoadedDecision(binding TargetBinding) AuthorizationDecision {
	return allowAuthorization(string(EventAuthStepUpChallengeCreated), map[string]any{
		"target_binding": binding,
		"target_loaded":  true,
	})
}

func targetMismatchDecision(reason string) AuthorizationDecision {
	return denyAuthorization(CodeStepUpTargetMismatch, DenialReasonStepUpRequired, string(EventAuthStepUpDenied), map[string]any{
		"target_hash": reason,
	})
}

func targetNotOwnedDecision(reason string) AuthorizationDecision {
	return denyAuthorization(CodeStepUpTargetNotOwned, DenialReasonStepUpRequired, string(EventAuthStepUpDenied), map[string]any{
		"target_authority": reason,
	})
}

func targetSourceUnavailableDecision(source string) AuthorizationDecision {
	return denyAuthorization(CodeStepUpUnavailable, DenialReasonAdapterUnavailable, string(EventAuthStepUpDenied), map[string]any{
		"target_source": source,
	})
}
