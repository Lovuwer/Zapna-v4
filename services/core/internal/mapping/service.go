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
		config.NewID = uuid.NewString
	}
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &RunService{config: config}
}

func (service *RunService) Create(ctx context.Context, command CreateRunCommand) (CreateRunResult, error) {
	if service == nil || service.config.Persistence == nil ||
		!command.valid() ||
		!validProviderConfiguration(service.config.ProviderKey, service.config.ModelID) {
		return CreateRunResult{}, ErrMappingConfiguration
	}
	now := service.config.Now().UTC()
	if now.IsZero() {
		return CreateRunResult{}, ErrMappingConfiguration
	}
	request := CreateRunPersistenceRequest{
		Context:        command.Context,
		ParseRunID:     command.ParseRunID,
		IdempotencyKey: command.IdempotencyKey,
		RequestHash:    createRunRequestHash(command),
		Now:            now,
	}
	return service.config.Persistence.CreateRun(
		ctx,
		request,
		func(sample importparser.ParseRunSample, guards GuardSnapshot) (PreparedRun, error) {
			if err := guards.allowsNewRun(); err != nil {
				return PreparedRun{}, err
			}
			if sample.ParseRunID != command.ParseRunID {
				return PreparedRun{}, ErrMappingSnapshotDrift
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
				Scope:                     command.Context.Scope,
				MappingRunID:              runID,
				ParseRunID:                sample.ParseRunID,
				ImportKind:                sample.ImportKind,
				SampleHash:                sample.SampleHash,
				InputSnapshotHash:         sample.InputSnapshotHash,
				DeterministicRulesVersion: DeterministicRulesVersionV1,
				ProviderKey:               ProviderNone,
				ResponseSchemaVersion:     ResponseSchemaVersionV1,
				ProviderOutcome:           ProviderOutcomeNotRequested,
				State:                     RunStateReviewReady,
				StateVersion:              3,
				CreatedByActorID:          command.Context.ActorID,
				CreatedAt:                 now,
				UpdatedAt:                 now,
			}
			var job *MappingProviderJob
			if command.Mode == RunModeProviderIfAvailable &&
				service.config.ProviderKey != ProviderNone {
				run.ProviderKey = service.config.ProviderKey
				run.ModelID = service.config.ModelID
				providerErr := guards.allowsProvider(service.config.ProviderKey)
				switch {
				case providerErr == nil:
					run.State = RunStateProviderPending
					job = &MappingProviderJob{
						MappingRunID: runID,
						RequestRef:   "mapping_run:" + runID,
						IdempotencyRef: mappingDigest(
							"mapping-provider-job-v1",
							[]byte(runID),
						),
					}
				case errors.Is(providerErr, ErrMappingProviderDisabled):
					run.ProviderOutcome = ProviderOutcomeUnavailable
				default:
					return PreparedRun{}, providerErr
				}
			}
			stored := make([]StoredSuggestion, 0, len(suggestions))
			for _, suggestion := range suggestions {
				suggestionID := service.config.NewID()
				if !canonicalMappingUUID(suggestionID) {
					return PreparedRun{}, ErrMappingConfiguration
				}
				stored = append(stored, StoredSuggestion{
					Scope:         run.Scope,
					MappingRunID:  run.MappingRunID,
					ParseRunID:    run.ParseRunID,
					SuggestionID:  suggestionID,
					SuggestionKey: suggestionKey(ProviderNone, suggestion),
					ProviderKey:   ProviderNone,
					Suggestion:    suggestion,
					ReviewState:   ReviewStateSuggested,
					Version:       1,
					CreatedAt:     now,
					UpdatedAt:     now,
				})
			}
			return PreparedRun{Run: run, Suggestions: stored, ProviderJob: job}, nil
		},
	)
}

func validProviderConfiguration(key ProviderKey, modelID string) bool {
	switch key {
	case ProviderNone:
		return modelID == ""
	case ProviderFake, ProviderGemini:
		return validMappingModel(modelID)
	default:
		return false
	}
}
