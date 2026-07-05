package jobs

import (
	"context"
	"errors"
	"time"
)

type RouteRegistryReconcileJob struct {
	Store RouteRegistryReconcileStore
}

type RouteRegistryReconcilePlan struct {
	Environment string
	RunAt       time.Time
	Compare     []string
}

type RouteRegistryReconcileStore interface {
	CompareRouteRegistry(context.Context, RouteRegistryReconcilePlan) ([]string, error)
	RecordRouteRegistryReconcileAudit(context.Context, string, RouteRegistryReconcileResult) error
}

type RouteRegistryReconcileResult struct {
	Plan           RouteRegistryReconcilePlan
	WindowStart    time.Time
	IdempotencyKey string
	Mismatches     []string
	Alert          bool
}

func (RouteRegistryReconcileJob) Plan(environment string, runAt time.Time) RouteRegistryReconcilePlan {
	if environment == "" {
		environment = "local"
	}
	return RouteRegistryReconcilePlan{
		Environment: environment,
		RunAt:       runAt.UTC(),
		Compare:     []string{"runtime_routes", "openapi_snapshot", "api_route_version_registry"},
	}
}

func (j RouteRegistryReconcileJob) Run(ctx context.Context, environment string, runAt time.Time) (RouteRegistryReconcileResult, error) {
	if j.Store == nil {
		return RouteRegistryReconcileResult{}, errors.New("route registry reconcile store is required")
	}
	plan := RouteRegistryReconcileJob{}.Plan(environment, runAt)
	mismatches, err := j.Store.CompareRouteRegistry(ctx, plan)
	if err != nil {
		return RouteRegistryReconcileResult{}, err
	}
	windowStart := scheduledJobWindowStart(runAt)
	result := RouteRegistryReconcileResult{
		Plan:           plan,
		WindowStart:    windowStart,
		IdempotencyKey: scheduledJobIdempotencyKey("api_route_registry_reconcile", windowStart, plan.Environment),
		Mismatches:     mismatches,
		Alert:          len(mismatches) > 0,
	}
	if len(mismatches) > 0 {
		recordGeneratedClientContractDrift("packages/api-client-ts/src/generated/core.ts")
	}
	if err := j.Store.RecordRouteRegistryReconcileAudit(ctx, "api.route_registry_reconcile", result); err != nil {
		return RouteRegistryReconcileResult{}, err
	}
	return result, nil
}
