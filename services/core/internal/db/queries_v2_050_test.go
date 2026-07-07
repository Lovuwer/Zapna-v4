package db

import "context"

type v2050QuerySurface interface {
	ListAPINamespaces(context.Context, ListAPINamespacesParams) ([]APINamespace, error)
	GetAPINamespaceForRoute(context.Context, string) (APINamespace, error)
	ListAPIRouteVersions(context.Context, ListAPIRouteVersionsParams) ([]APIRouteVersion, error)
	PatchAPIRouteState(context.Context, PatchAPIRouteStateParams) (APIRouteVersion, error)
	ListCandidateProductionReleaseCycles(context.Context, ListCandidateProductionReleaseCyclesParams) ([]MobileAppRelease, error)
	CreateMobileCompatibilityPolicy(context.Context, CreateMobileCompatibilityPolicyParams) (MobileCompatibilityPolicy, error)
	StageMobileCompatibilityPolicy(context.Context, StageMobileCompatibilityPolicyParams) (MobileCompatibilityPolicyState, error)
	ActivateMobileCompatibilityPolicy(context.Context, ActivateMobileCompatibilityPolicyParams) (MobileCompatibilityPolicyState, error)
	SupersedeMobileCompatibilityPolicy(context.Context, SupersedeMobileCompatibilityPolicyParams) (MobileCompatibilityPolicyState, error)
	ListMobileCompatibilityPolicies(context.Context, ListMobileCompatibilityPoliciesParams) ([]MobileCompatibilityPolicy, error)
	InsertCompatibilityObservation(context.Context, InsertCompatibilityObservationParams) error
	AppendEASRolloutDecision(context.Context, AppendEASRolloutDecisionParams) (EASRolloutDecision, error)
	UpdateEASRolloutActiveDecision(context.Context, UpdateEASRolloutActiveDecisionParams) (EASRolloutRecord, error)
	ListActiveEASRolloutMonitorTargets(context.Context) ([]EASRolloutMonitorTarget, error)
	InsertEASRolloutMonitorEvidence(context.Context, InsertEASRolloutMonitorEvidenceParams) error
	GetEASRolloutPreviousBreachDuration(context.Context, GetEASRolloutPreviousBreachDurationParams) (int64, error)
	CreateAPIVersionEmergencyException(context.Context, CreateAPIVersionEmergencyExceptionParams) (APIVersionEmergencyException, error)
}

var _ v2050QuerySurface = (*Queries)(nil)
