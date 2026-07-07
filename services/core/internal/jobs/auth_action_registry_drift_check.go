package jobs

import (
	"context"
	"errors"

	"github.com/zapna/core/internal/idempotency"
)

var ErrAuthActionRegistryDrift = errors.New("auth action registry drift detected")

type AuthActionRegistryDriftCheckInput struct {
	RouteInventoryHash string
	RegistryVersion    string
	CI                 bool
}

type AuthActionRegistryDriftCheckResult struct {
	IdempotencyKey                string
	Mismatches                    []string
	BlockProtectedRouteEnablement bool
	Retry                         AuthJobRetryPolicy
}

type AuthActionRegistryDriftStore interface {
	CompareAuthActionRegistry(context.Context, AuthActionRegistryDriftCheckInput) ([]string, error)
}

type AuthActionRegistryDriftCheckJob struct {
	Store            AuthActionRegistryDriftStore
	IdempotencyStore idempotency.Store
	Options          WorkerRunOptions
}

func (j AuthActionRegistryDriftCheckJob) Run(ctx context.Context, input AuthActionRegistryDriftCheckInput) (AuthActionRegistryDriftCheckResult, error) {
	descriptor := authJobDescriptorByName("auth_action_registry_drift_check")
	if !safeHMACHex(input.RouteInventoryHash) || !safeOpaqueIdentifier(input.RegistryVersion) {
		return AuthActionRegistryDriftCheckResult{}, ErrUnsafeAuthJobPayload
	}
	if j.Store == nil {
		return AuthActionRegistryDriftCheckResult{}, errors.New("auth action registry drift store is required")
	}
	result := AuthActionRegistryDriftCheckResult{
		IdempotencyKey: input.RegistryVersion,
		Retry:          descriptor.Retry,
	}
	err := runPlatformAuthJob(ctx, j.IdempotencyStore, j.Options, "auth.action_registry_drift_check.v1", result.IdempotencyKey, descriptor.Name, input, &result, func(unitCtx context.Context) error {
		mismatches, err := j.Store.CompareAuthActionRegistry(unitCtx, input)
		if err != nil {
			return err
		}
		result.Mismatches = append([]string(nil), mismatches...)
		result.BlockProtectedRouteEnablement = len(mismatches) > 0
		return nil
	})
	if err != nil {
		return AuthActionRegistryDriftCheckResult{}, err
	}
	if result.BlockProtectedRouteEnablement {
		return result, ErrAuthActionRegistryDrift
	}
	return result, nil
}
