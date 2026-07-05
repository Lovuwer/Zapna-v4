package jobs

import (
	"context"
	"errors"
	"sort"
	"strconv"

	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/observability"
)

type RateLimitPolicyVersions struct {
	Committed map[string]int
	Runtime   map[string]int
}

type RateLimitPolicySyncResult struct {
	InSync     bool
	Mismatches []RateLimitPolicyMismatch
}

type RateLimitPolicyMismatch struct {
	PolicyKey        string
	CommittedVersion int
	RuntimeVersion   int
}

type RateLimitPolicySyncJob struct {
	Store   RateLimitPolicyStore
	Runtime RateLimitPolicyRuntime
}

type RateLimitPolicyStore interface {
	CommittedRateLimitPolicyVersions(context.Context) (map[string]int, error)
}

type RateLimitPolicyRuntime interface {
	RuntimeRateLimitPolicyVersions(context.Context) (map[string]int, error)
}

var (
	ErrRateLimitPolicyStoreRequired   = errors.New("rate-limit policy store required")
	ErrRateLimitPolicyRuntimeRequired = errors.New("rate-limit policy runtime required")
)

func (RateLimitPolicySyncJob) Compare(versions RateLimitPolicyVersions) RateLimitPolicySyncResult {
	keys := make(map[string]struct{})
	for key := range versions.Committed {
		keys[key] = struct{}{}
	}
	for key := range versions.Runtime {
		keys[key] = struct{}{}
	}
	ordered := make([]string, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	sort.Strings(ordered)

	result := RateLimitPolicySyncResult{InSync: true}
	for _, key := range ordered {
		committed := versions.Committed[key]
		runtime := versions.Runtime[key]
		if committed != runtime {
			result.InSync = false
			result.Mismatches = append(result.Mismatches, RateLimitPolicyMismatch{
				PolicyKey:        key,
				CommittedVersion: committed,
				RuntimeVersion:   runtime,
			})
			recordRateLimitPolicySyncMetric(committed, "mismatch")
			continue
		}
		recordRateLimitPolicySyncMetric(committed, "synced")
	}
	return result
}

func recordRateLimitPolicySyncMetric(policyVersion int, outcome string) {
	_ = observability.RecordStorefrontMetric("storefront_api_rate_limit_policy_sync_total", map[string]string{
		"policy_version": strconv.Itoa(policyVersion),
		"outcome":        outcome,
	})
}

func (j RateLimitPolicySyncJob) Run(ctx context.Context) (RateLimitPolicySyncResult, error) {
	if j.Store == nil {
		return RateLimitPolicySyncResult{}, ErrRateLimitPolicyStoreRequired
	}
	if j.Runtime == nil {
		return RateLimitPolicySyncResult{}, ErrRateLimitPolicyRuntimeRequired
	}
	committed, err := j.Store.CommittedRateLimitPolicyVersions(ctx)
	if err != nil {
		return RateLimitPolicySyncResult{}, err
	}
	runtime, err := j.Runtime.RuntimeRateLimitPolicyVersions(ctx)
	if err != nil {
		return RateLimitPolicySyncResult{}, err
	}
	return j.Compare(RateLimitPolicyVersions{Committed: committed, Runtime: runtime}), nil
}

type RateLimitPolicyQueryStore struct {
	Queries RateLimitPolicyQueries
}

type RateLimitPolicyQueries interface {
	ListRateLimitPolicies(context.Context) ([]db.RateLimitPolicy, error)
}

func NewRateLimitPolicyQueryStore(queries RateLimitPolicyQueries) RateLimitPolicyQueryStore {
	return RateLimitPolicyQueryStore{Queries: queries}
}

func (s RateLimitPolicyQueryStore) CommittedRateLimitPolicyVersions(ctx context.Context) (map[string]int, error) {
	if s.Queries == nil {
		return nil, ErrRateLimitPolicyStoreRequired
	}
	rows, err := s.Queries.ListRateLimitPolicies(ctx)
	if err != nil {
		return nil, err
	}
	versions := make(map[string]int, len(rows))
	for _, row := range rows {
		versions[row.PolicyKey] = int(row.PolicyVersion)
	}
	return versions, nil
}
