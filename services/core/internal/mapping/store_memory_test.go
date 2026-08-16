package mapping

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/importparser"
)

type memoryRunPersistence struct {
	mu           sync.Mutex
	sample       importparser.ParseRunSample
	guards       GuardSnapshot
	runs         map[string]MappingRun
	suggestions  map[string][]StoredSuggestion
	jobs         []MappingProviderJob
	createKeys   map[string]memoryCreateRecord
	providerKeys map[string]memoryProviderRecord
	inTransaction bool
	restartCount int
	now          func() time.Time
}

type memoryCreateRecord struct {
	requestHash string
	runID       string
}

type memoryProviderRecord struct {
	requestHash string
	attemptID   string
	completed   bool
}

func newMemoryRunPersistence() *memoryRunPersistence {
	return &memoryRunPersistence{
		sample: trustedSample(importparser.ImportKindStockSheet),
		guards: GuardSnapshot{
			GuardSuggestionsEnabled: true,
			GuardGeminiEnabled:      true,
			GuardProfileActivation:  false,
			GuardEmergencyStop:      false,
		},
		runs: map[string]MappingRun{},
		suggestions: map[string][]StoredSuggestion{},
		createKeys: map[string]memoryCreateRecord{},
		providerKeys: map[string]memoryProviderRecord{},
		now: fixedMappingNow,
	}
}

func (store *memoryRunPersistence) CreateRun(
	_ context.Context,
	request CreateRunPersistenceRequest,
	build func(importparser.ParseRunSample, GuardSnapshot) (PreparedRun, error),
) (result CreateRunResult, err error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.inTransaction = true
	defer func() { store.inTransaction = false }()
	if existing, ok := store.createKeys[request.IdempotencyKey]; ok {
		if existing.requestHash != request.RequestHash {
			return CreateRunResult{}, ErrMappingIdempotencyConflict
		}
		return CreateRunResult{Run: store.runs[existing.runID], Replayed: true}, nil
	}
	prepared, err := build(cloneParseRunSample(store.sample), cloneGuardSnapshot(store.guards))
	if err != nil {
		return CreateRunResult{}, err
	}
	store.runs[prepared.Run.MappingRunID] = prepared.Run
	store.suggestions[prepared.Run.MappingRunID] = append([]StoredSuggestion(nil), prepared.Suggestions...)
	if prepared.ProviderJob != nil {
		store.jobs = append(store.jobs, *prepared.ProviderJob)
	}
	store.createKeys[request.IdempotencyKey] = memoryCreateRecord{
		requestHash: request.RequestHash,
		runID: prepared.Run.MappingRunID,
	}
	return CreateRunResult{Run: prepared.Run}, nil
}

func (store *memoryRunPersistence) ClaimProvider(
	_ context.Context,
	request ProviderClaimRequest,
) (ProviderClaim, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.inTransaction = true
	defer func() { store.inTransaction = false }()
	run, ok := store.runs[request.MappingRunID]
	if !ok {
		return ProviderClaim{}, ErrMappingNotFound
	}
	if err := store.guards.allowsProvider(run.ProviderKey); err != nil {
		return ProviderClaim{}, err
	}
	if run.State == RunStateReviewReady && run.ProviderResultHash != "" {
		return ProviderClaim{Run: run, AlreadyCompleted: true}, nil
	}
	if run.State != RunStateProviderPending {
		return ProviderClaim{}, ErrMappingStaleVersion
	}
	if store.sample.InputSnapshotHash != run.InputSnapshotHash ||
		store.sample.SampleHash != run.SampleHash ||
		store.sample.ParseRunID != run.ParseRunID ||
		store.sample.ImportKind != run.ImportKind {
		return ProviderClaim{}, ErrMappingSnapshotDrift
	}
	requestHash := providerRequestHash(run)
	idempotencyRecord, exists := store.providerKeys[request.IdempotencyRef]
	if exists && idempotencyRecord.requestHash != requestHash {
		return ProviderClaim{}, ErrMappingIdempotencyConflict
	}
	if exists && idempotencyRecord.completed {
		return ProviderClaim{Run: run, AlreadyCompleted: true}, nil
	}
	now := request.Now.UTC()
	if exists && run.ProviderLeaseExpiresAt != nil && now.Before(*run.ProviderLeaseExpiresAt) {
		return ProviderClaim{}, ErrMappingInProgress
	}
	if exists {
		store.restartCount++
	}
	attemptID := uuid.NewString()
	leaseUntil := now.Add(request.Lease)
	run.ProviderAttemptID = attemptID
	run.ProviderLeaseExpiresAt = &leaseUntil
	run.StateVersion++
	run.UpdatedAt = now
	store.runs[run.MappingRunID] = run
	store.providerKeys[request.IdempotencyRef] = memoryProviderRecord{
		requestHash: requestHash,
		attemptID: attemptID,
	}
	return ProviderClaim{
		Run: run,
		Sample: cloneParseRunSample(store.sample),
		AttemptID: attemptID,
		IdempotencyKey: request.IdempotencyRef,
		RequestHash: requestHash,
	}, nil
}

func (store *memoryRunPersistence) FinishProvider(
	_ context.Context,
	request ProviderFinishRequest,
) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.inTransaction = true
	defer func() { store.inTransaction = false }()
	current, ok := store.runs[request.Claim.Run.MappingRunID]
	if !ok {
		return ErrMappingNotFound
	}
	if current.StateVersion != request.Claim.Run.StateVersion ||
		current.ProviderAttemptID != request.Claim.AttemptID {
		return ErrMappingStaleVersion
	}
	if store.sample.InputSnapshotHash != current.InputSnapshotHash ||
		store.sample.SampleHash != current.SampleHash ||
		store.sample.ParseRunID != current.ParseRunID ||
		store.sample.ImportKind != current.ImportKind {
		return ErrMappingSnapshotDrift
	}
	for _, suggestion := range request.Suggestions {
		if err := ValidateSuggestion(suggestion); err != nil {
			return err
		}
		if suggestion.ImportKind != current.ImportKind {
			return ErrInvalidSuggestion
		}
	}
	if request.ProviderErr == nil {
		resultHash, err := providerResultHash(request.Suggestions)
		if err != nil {
			return err
		}
		proposals := make([]StoredSuggestion, 0, len(request.Suggestions))
		for _, suggestion := range request.Suggestions {
			proposals = append(proposals, StoredSuggestion{
				Scope: current.Scope,
				MappingRunID: current.MappingRunID,
				ParseRunID: current.ParseRunID,
				SuggestionID: uuid.NewString(),
				SuggestionKey: suggestionKey(current.ProviderKey, suggestion),
				ProviderKey: current.ProviderKey,
				ProviderResultHash: resultHash,
				Suggestion: suggestion,
				ReviewState: ReviewStateSuggested,
				Version: 1,
				CreatedAt: request.Now.UTC(),
				UpdatedAt: request.Now.UTC(),
			})
		}
		store.suggestions[current.MappingRunID] = append(store.suggestions[current.MappingRunID], proposals...)
		current.ProviderResultHash = resultHash
		current.ProviderOutcome = ProviderOutcomeSuggested
		current.State = RunStateReviewReady
		current.StateVersion += 2
	} else {
		switch {
		case errors.Is(request.ProviderErr, ErrProviderUnavailable):
			current.ProviderOutcome = ProviderOutcomeUnavailable
			current.State = RunStateReviewReady
		case errors.Is(request.ProviderErr, ErrProviderTimeout):
			current.ProviderOutcome = ProviderOutcomeTimedOut
			current.State = RunStateReviewReady
		case errors.Is(request.ProviderErr, ErrPromptInjectionDetected):
			current.ProviderOutcome = ProviderOutcomeRejected
			current.State = RunStateRejectedSuspicious
		case errors.Is(request.ProviderErr, ErrStructuredOutputInvalid),
			errors.Is(request.ProviderErr, ErrProviderConfiguration):
			current.ProviderOutcome = ProviderOutcomeRejected
			current.State = RunStateFailedSchema
		default:
			current.ProviderOutcome = ProviderOutcomeUnavailable
			current.State = RunStateFailedProvider
		}
		current.StateVersion++
	}
	current.ProviderAttemptID = ""
	current.ProviderLeaseExpiresAt = nil
	current.UpdatedAt = request.Now.UTC()
	store.runs[current.MappingRunID] = current
	record := store.providerKeys[request.Claim.IdempotencyKey]
	if record.attemptID != request.Claim.AttemptID {
		return ErrMappingStaleVersion
	}
	record.completed = true
	store.providerKeys[request.Claim.IdempotencyKey] = record
	return nil
}

func (store *memoryRunPersistence) providerSuggestions(runID string) []StoredSuggestion {
	store.mu.Lock()
	defer store.mu.Unlock()
	var provider []StoredSuggestion
	for _, suggestion := range store.suggestions[runID] {
		if suggestion.ProviderKey != ProviderNone {
			provider = append(provider, suggestion)
		}
	}
	return provider
}

func (store *memoryRunPersistence) ReadRun(runID string) (MappingRun, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()
	run, ok := store.runs[runID]
	return run, ok
}

func cloneGuardSnapshot(snapshot GuardSnapshot) GuardSnapshot {
	clone := make(GuardSnapshot, len(snapshot))
	for key, value := range snapshot {
		clone[key] = value
	}
	return clone
}

func cloneParseRunSample(sample importparser.ParseRunSample) importparser.ParseRunSample {
	encoded, _ := json.Marshal(sample)
	var clone importparser.ParseRunSample
	_ = json.Unmarshal(encoded, &clone)
	return clone
}

func sequenceMappingID(first string) func() string {
	used := false
	return func() string {
		if !used {
			used = true
			return first
		}
		return uuid.NewString()
	}
}
