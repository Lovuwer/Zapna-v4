package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/observability"
)

type ContractSnapshotGenerateJob struct {
	Store  ContractSnapshotStore
	Now    func() time.Time
	GitSHA string
}

type ContractSnapshotTarget struct {
	OpenAPISnapshotPath string
	TypeScriptClient    string
	CIOnly              bool
}

type ContractSnapshotStore interface {
	GenerateContractSnapshot(context.Context, ContractSnapshotTarget) error
	RecordContractSnapshotAudit(context.Context, string, ContractSnapshotRunResult) error
}

type ContractSnapshotRunResult struct {
	WindowStart      time.Time
	IdempotencyKey   string
	GeneratedTargets int
}

func (ContractSnapshotGenerateJob) Targets() []ContractSnapshotTarget {
	return []ContractSnapshotTarget{
		{
			OpenAPISnapshotPath: "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
			TypeScriptClient:    "packages/api-client-ts/src/generated/core.ts",
			CIOnly:              true,
		},
	}
}

func (j ContractSnapshotGenerateJob) Run(ctx context.Context) (ContractSnapshotRunResult, error) {
	if j.Store == nil {
		return ContractSnapshotRunResult{}, errors.New("contract snapshot store is required")
	}
	windowStart := scheduledJobWindowStart(j.now())
	policyOrRouteID := j.GitSHA
	if policyOrRouteID == "" {
		policyOrRouteID = "local"
	}
	result := ContractSnapshotRunResult{
		WindowStart:    windowStart,
		IdempotencyKey: scheduledJobIdempotencyKey("api_contract_snapshot_generate", windowStart, policyOrRouteID),
	}
	for _, target := range j.Targets() {
		if err := j.Store.GenerateContractSnapshot(ctx, target); err != nil {
			apiversioning.RecordAPIContractBreakingChange("snapshot_generation_failed")
			recordGeneratedClientContractDrift(target.TypeScriptClient)
			return ContractSnapshotRunResult{}, err
		}
		result.GeneratedTargets++
	}
	if err := j.Store.RecordContractSnapshotAudit(ctx, "api.contract_snapshot_generate", result); err != nil {
		return ContractSnapshotRunResult{}, err
	}
	return result, nil
}

func recordGeneratedClientContractDrift(clientPath string) {
	client := "api-client-ts"
	if clientPath == "" {
		client = "unknown"
	}
	_ = observability.RecordStorefrontMetric("storefront_api_generated_client_contract_drift_total", map[string]string{
		"client": client,
	})
}

func (j ContractSnapshotGenerateJob) now() time.Time {
	if j.Now != nil {
		return j.Now().UTC()
	}
	return time.Now().UTC()
}
