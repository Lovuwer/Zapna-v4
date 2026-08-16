package mapping

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/importparser"
)

type RunServiceConfig struct {
	Persistence RunPersistence
	ProviderKey ProviderKey
	ModelID     string
	NewID       func() string
	Now         func() time.Time
}

type RunService struct {
	config RunServiceConfig
}

func NewRunService(config RunServiceConfig) *RunService {
	if config.ProviderKey == "" {
		config.ProviderKey = ProviderNone
	}
	if config.NewID == nil {
		config.NewID = func() string { return uuid.NewString() }
	}
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &RunService{config: config}
}

func (service *RunService) Create(ctx context.Context, command CreateRunCommand) (CreateRunResult, error) {
	if service == nil || service.config.Persistence == nil ||
		!service.config.ProviderKey.Valid() || !command.valid() {
		return CreateRunResult{}, ErrMappingConfiguration
	}
	if command.Mode == RunModeDeterministicOnly && service.config.ProviderKey != ProviderNone {
		// The configured provider is ignored for a deterministic-only request.
	}
	request := CreateRunPersistenceRequest{
		Context: command.Context,
		ParseRunID: command.ParseRunID,
		IdempotencyKey: command.IdempotencyKey,
		RequestHash: createRunRequestHash(command),
		Now: service.config.Now().UTC(),
	}
	return service.config.Persistence.CreateRun(ctx, request,
		func(sample importparser.ParseRunSample, guards GuardSnapshot) (PreparedRun, error) {
			if err := guards.allowsNewRun(); err != nil {
				return PreparedRun{}, err
			}
			input, err := newDeterministicInput(sample)
			if err != nil {
				return PreparedRun{}, err
			}
			suggestions, err := DeterministicSuggestions(input)
			if err != nil {
				return PreparedRun{}, err
			}
			runID := service.config.NewID()
			if !canonicalMappingUUID(runID) {
				return PreparedRun{}, ErrMappingConfiguration
			}
			run := MappingRun{
				Scope: command.Context.Scope,
				MappingRunID: runID,
				ParseRunID: sample.ParseRunID,
				ImportKind: sample.ImportKind,
				SampleHash: sample.SampleHash,
				InputSnapshotHash: sample.InputSnapshotHash,
				DeterministicRulesVersion: DeterministicRulesVersionV1,
				ProviderKey: ProviderNone,
				ResponseSchemaVersion: ResponseSchemaVersionV1,
				ProviderOutcome: ProviderOutcomeNotRequested,
				State: RunStateReviewReady,
				StateVersion: 3,
				CreatedByActorID: command.Context.ActorID,
				CreatedAt: request.Now,
				UpdatedAt: request.Now,
			}
			var job *MappingProviderJob
			if command.Mode == RunModeProviderIfAvailable && service.config.ProviderKey != ProviderNone {
				if providerErr := guards.allowsProvider(service.config.ProviderKey); providerErr == nil {
					run.ProviderKey = service.config.ProviderKey
					run.ModelID = service.config.ModelID
					run.State = RunStateProviderPending
					run.StateVersion = 3
					run.ProviderOutcome = ProviderOutcomeNotRequested
					job = &MappingProviderJob{
						MappingRunID: runID,
						RequestRef: "mapping_run:" + runID,
						IdempotencyRef: mappingDigest("mapping-provider-job-v1", []byte(runID)),
					}
				} else if errors.Is(providerErr, ErrMappingProviderDisabled) {
					run.ProviderKey = service.config.ProviderKey
					run.ModelID = service.config.ModelID
					run.ProviderOutcome = ProviderOutcomeUnavailable
				} else {
					return PreparedRun{}, providerErr
				}
			}
			stored := make([]StoredSuggestion, 0, len(suggestions))
			for _, suggestion := range suggestions {
				stored = append(stored, StoredSuggestion{
					Scope: run.Scope,
					MappingRunID: run.MappingRunID,
					ParseRunID: run.ParseRunID,
					SuggestionID: service.config.NewID(),
					SuggestionKey: suggestionKey(ProviderNone, suggestion),
					ProviderKey: ProviderNone,
					Suggestion: suggestion,
					ReviewState: ReviewStateSuggested,
					Version: 1,
					CreatedAt: request.Now,
					UpdatedAt: request.Now,
				})
			}
			return PreparedRun{Run: run, Suggestions: stored, ProviderJob: job}, nil
		})
}

