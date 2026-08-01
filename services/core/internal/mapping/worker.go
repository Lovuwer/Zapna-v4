package mapping

import (
	"context"
	"errors"
	"time"
)

const mappingProviderFinishTimeout = 5 * time.Second

type MappingWorkerConfig struct {
	Persistence RunPersistence
	Provider    Provider
	Now         func() time.Time
	Lease       time.Duration
}

type MappingWorker struct {
	config MappingWorkerConfig
}

// MappingJobExecution describes the provider result already persisted by the
// worker. A nil delivery error means River must acknowledge the job even when
// this outcome is unavailable, timed_out, or rejected.
type MappingJobExecution struct {
	ProviderOutcome ProviderOutcome
}

func NewMappingWorker(config MappingWorkerConfig) *MappingWorker {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	if config.Lease <= 0 {
		config.Lease = 5 * time.Minute
	}
	return &MappingWorker{config: config}
}

func (worker *MappingWorker) Execute(ctx context.Context, job MappingProviderJob) error {
	_, err := worker.ExecuteResult(ctx, job)
	return err
}

func (worker *MappingWorker) ExecuteResult(
	ctx context.Context,
	job MappingProviderJob,
) (MappingJobExecution, error) {
	if worker == nil || worker.config.Persistence == nil ||
		worker.config.Provider == nil || !job.valid() {
		return MappingJobExecution{}, ErrMappingConfiguration
	}
	providerKey := worker.config.Provider.Key()
	if !providerKey.Valid() || providerKey == ProviderNone {
		return MappingJobExecution{}, ErrMappingConfiguration
	}
	claim, err := worker.config.Persistence.ClaimProvider(ctx, ProviderClaimRequest{
		MappingRunID:        job.MappingRunID,
		RequestRef:          job.RequestRef,
		IdempotencyRef:      job.IdempotencyRef,
		ExpectedProviderKey: providerKey,
		Now:                 worker.config.Now().UTC(),
		Lease:               worker.config.Lease,
	})
	if err != nil {
		return MappingJobExecution{}, err
	}
	if claim.AlreadyCompleted {
		return MappingJobExecution{ProviderOutcome: claim.Run.ProviderOutcome}, nil
	}

	input, err := newProviderInput(claim.Sample, TargetFields())
	if err != nil {
		finishErr := worker.finishProvider(ctx, ProviderFinishRequest{
			Claim:       claim,
			ProviderErr: err,
			Now:         worker.config.Now().UTC(),
		})
		if finishErr != nil {
			return MappingJobExecution{}, finishErr
		}
		_, outcome := providerFailureState(err)
		if terminalMappingProviderError(err) {
			return MappingJobExecution{ProviderOutcome: outcome}, nil
		}
		return MappingJobExecution{ProviderOutcome: outcome}, err
	}

	suggestions, providerErr := worker.config.Provider.Suggest(ctx, input)
	finishErr := worker.finishProvider(ctx, ProviderFinishRequest{
		Claim:       claim,
		Suggestions: suggestions,
		ProviderErr: providerErr,
		Now:         worker.config.Now().UTC(),
	})
	if finishErr != nil {
		return MappingJobExecution{}, finishErr
	}
	outcome := ProviderOutcomeSuggested
	if providerErr != nil {
		_, outcome = providerFailureState(providerErr)
	}
	if terminalMappingProviderError(providerErr) {
		return MappingJobExecution{ProviderOutcome: outcome}, nil
	}
	return MappingJobExecution{ProviderOutcome: outcome}, providerErr
}

func (worker *MappingWorker) finishProvider(
	ctx context.Context,
	request ProviderFinishRequest,
) error {
	finishContext, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		mappingProviderFinishTimeout,
	)
	defer cancel()
	return worker.config.Persistence.FinishProvider(finishContext, request)
}

func terminalMappingProviderError(err error) bool {
	return err == nil ||
		errors.Is(err, ErrProviderUnavailable) ||
		errors.Is(err, ErrProviderTimeout) ||
		errors.Is(err, ErrStructuredOutputInvalid) ||
		errors.Is(err, ErrPromptInjectionDetected) ||
		errors.Is(err, ErrProviderConfiguration)
}
