package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zapna/core/internal/idempotency"
)

type AuthRateLimitRollupInput struct {
	BucketID    string
	WindowStart time.Time
	WindowEnd   time.Time
}

type AuthRateLimitRollupResult struct {
	IdempotencyKey string
	Outcome        string
	BestEffort     bool
	Retry          AuthJobRetryPolicy
}

type AuthRateLimitRollupStore interface {
	RollupAuthRateLimitMetrics(context.Context, AuthRateLimitRollupInput) error
}

type AuthRateLimitRollupJob struct {
	Store            AuthRateLimitRollupStore
	IdempotencyStore idempotency.Store
	Options          WorkerRunOptions
}

func (j AuthRateLimitRollupJob) Run(ctx context.Context, input AuthRateLimitRollupInput) (AuthRateLimitRollupResult, error) {
	descriptor := authJobDescriptorByName("auth_rate_limit_rollup")
	if !safeHMACHex(input.BucketID) || input.WindowStart.IsZero() || !input.WindowEnd.After(input.WindowStart) {
		return AuthRateLimitRollupResult{}, ErrUnsafeAuthJobPayload
	}
	if j.Store == nil {
		return AuthRateLimitRollupResult{}, errors.New("auth rate-limit rollup store is required")
	}
	result := AuthRateLimitRollupResult{
		IdempotencyKey: fmt.Sprintf("%s/%s/%s", input.BucketID, input.WindowStart.UTC().Format(time.RFC3339), input.WindowEnd.UTC().Format(time.RFC3339)),
		BestEffort:     true,
		Retry:          descriptor.Retry,
	}
	err := runPlatformAuthJob(ctx, j.IdempotencyStore, j.Options, "auth.rate_limit_rollup.v1", result.IdempotencyKey, descriptor.Name, input, &result, func(unitCtx context.Context) error {
		if err := j.Store.RollupAuthRateLimitMetrics(unitCtx, input); err != nil {
			result.Outcome = "metrics_unavailable"
			return nil
		}
		result.Outcome = "rolled_up"
		return nil
	})
	if err != nil {
		return AuthRateLimitRollupResult{}, err
	}
	return result, nil
}
