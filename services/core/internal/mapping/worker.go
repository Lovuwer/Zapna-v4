package mapping

import (
	"context"
	"errors"
	"time"
)

type MappingWorkerConfig struct {
	Persistence RunPersistence
	Provider    Provider
	Now         func() time.Time
	Lease       time.Duration
}

type MappingWorker struct {
	config MappingWorkerConfig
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
	if worker == nil || worker.config.Persistence == nil ||
		worker.config.Provider == nil || !job.valid() {
		return ErrMappingConfiguration
	}
	claim, err := worker.config.Persistence.ClaimProvider(ctx, ProviderClaimRequest{
		MappingRunID: job.MappingRunID,
		RequestRef: job.RequestRef,
		IdempotencyRef: job.IdempotencyRef,
		Now: worker.config.Now().UTC(),
		Lease: worker.config.Lease,
	})
	if err != nil || claim.AlreadyCompleted {
		return err
	}
	if claim.Run.ProviderKey != worker.config.Provider.Key() {
		return ErrMappingConfiguration
	}
	input, err := newProviderInput(claim.Sample, TargetFields())
	if err != nil {
		return worker.config.Persistence.FinishProvider(ctx, ProviderFinishRequest{
			Claim: claim, ProviderErr: err, Now: worker.config.Now().UTC(),
		})
	}
	suggestions, providerErr := worker.config.Provider.Suggest(ctx, input)
	finishErr := worker.config.Persistence.FinishProvider(ctx, ProviderFinishRequest{
		Claim: claim,
		Suggestions: suggestions,
		ProviderErr: providerErr,
		Now: worker.config.Now().UTC(),
	})
	if finishErr != nil {
		return finishErr
	}
	if providerErr != nil &&
		!errors.Is(providerErr, ErrProviderUnavailable) &&
		!errors.Is(providerErr, ErrProviderTimeout) &&
		!errors.Is(providerErr, ErrStructuredOutputInvalid) &&
		!errors.Is(providerErr, ErrPromptInjectionDetected) {
		return providerErr
	}
	return nil
}

