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
	providerKey := worker.config.Provider.Key()
	if !providerKey.Valid() || providerKey == ProviderNone {
		return ErrMappingConfiguration
	}
	claim, err := worker.config.Persistence.ClaimProvider(ctx, ProviderClaimRequest{
		MappingRunID:        job.MappingRunID,
		RequestRef:          job.RequestRef,
		IdempotencyRef:      job.IdempotencyRef,
		ExpectedProviderKey: providerKey,
		Now:                 worker.config.Now().UTC(),
		Lease:               worker.config.Lease,
	})
	if err != nil || claim.AlreadyCompleted {
		return err
	}

	input, err := newProviderInput(claim.Sample, TargetFields())
	if err != nil {
		finishErr := worker.config.Persistence.FinishProvider(ctx, ProviderFinishRequest{
			Claim:       claim,
			ProviderErr: err,
			Now:         worker.config.Now().UTC(),
		})
		if finishErr != nil {
			return finishErr
		}
		return err
	}

	suggestions, providerErr := worker.config.Provider.Suggest(ctx, input)
	finishErr := worker.config.Persistence.FinishProvider(ctx, ProviderFinishRequest{
		Claim:       claim,
		Suggestions: suggestions,
		ProviderErr: providerErr,
		Now:         worker.config.Now().UTC(),
	})
	if finishErr != nil {
		return finishErr
	}
	if terminalMappingProviderError(providerErr) {
		return nil
	}
	return providerErr
}

func terminalMappingProviderError(err error) bool {
	return err == nil ||
		errors.Is(err, ErrProviderUnavailable) ||
		errors.Is(err, ErrProviderTimeout) ||
		errors.Is(err, ErrStructuredOutputInvalid) ||
		errors.Is(err, ErrPromptInjectionDetected) ||
		errors.Is(err, ErrProviderConfiguration)
}
