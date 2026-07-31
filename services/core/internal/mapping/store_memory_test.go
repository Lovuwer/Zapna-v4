package mapping

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/importparser"
)

type memoryRunPersistence struct {
	mu                     sync.Mutex
	sample                 importparser.ParseRunSample
	guards                 GuardSnapshot
	runs                   map[string]MappingRun
	suggestions            map[string][]StoredSuggestion
	jobs                   []MappingProviderJob
	createKeys             map[string]memoryCreateRecord
	providerKeys           map[string]memoryProviderRecord
	providerAttemptHistory []string
	inTransaction          bool
	createCalls            int
	restartCount           int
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
		runs:         map[string]MappingRun{},
		suggestions:  map[string][]StoredSuggestion{},
		createKeys:   map[string]memoryCreateRecord{},
		providerKeys: map[string]memoryProviderRecord{},
	}
}

func (store *memoryRunPersistence) CreateRun(
	_ context.Context,
	request CreateRunPersistenceRequest,
	build func(importparser.ParseRunSample, GuardSnapshot) (PreparedRun, error),
) (result CreateRunResult, err error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.createCalls++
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
		runID:       prepared.Run.MappingRunID,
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
	if !request.matches(run.MappingRunID) {
		return ProviderClaim{}, ErrMappingConfiguration
	}
	if request.ExpectedProviderKey != run.ProviderKey {
		return ProviderClaim{}, ErrMappingConfiguration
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
	if !sameMappingSample(run, store.sample) {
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
	mappingAttemptID := uuid.NewString()
	idempotencyAttemptID := uuid.NewString()
	store.providerAttemptHistory = append(store.providerAttemptHistory, mappingAttemptID)
	leaseUntil := now.Add(request.Lease)
	run.ProviderAttemptID = mappingAttemptID
	run.ProviderLeaseExpiresAt = &leaseUntil
	run.StateVersion++
	run.UpdatedAt = now
	store.runs[run.MappingRunID] = run
	store.providerKeys[request.IdempotencyRef] = memoryProviderRecord{
		requestHash: requestHash,
		attemptID:   idempotencyAttemptID,
	}
	return ProviderClaim{
		Run:                  run,
		Sample:               cloneParseRunSample(store.sample),
		AttemptID:            mappingAttemptID,
		IdempotencyAttemptID: idempotencyAttemptID,
		IdempotencyKey:       request.IdempotencyRef,
		RequestHash:          requestHash,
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
		current.ProviderAttemptID != request.Claim.AttemptID ||
		current.State != RunStateProviderPending {
		return ErrMappingStaleVersion
	}
	idempotencyRecord, ok := store.providerKeys[request.Claim.IdempotencyKey]
	if !ok ||
		idempotencyRecord.requestHash != request.Claim.RequestHash ||
		idempotencyRecord.attemptID != request.Claim.IdempotencyAttemptID {
		return ErrMappingStaleVersion
	}
	if !sameMappingSample(current, store.sample) {
		return ErrMappingSnapshotDrift
	}
	if request.ProviderErr != nil && len(request.Suggestions) != 0 {
		return ErrInvalidSuggestion
	}
	if request.ProviderErr == nil {
		resultHash, err := providerResultHashForSample(
			store.sample,
			request.Suggestions,
		)
		if err != nil {
			return err
		}
		proposals := make([]StoredSuggestion, 0, len(request.Suggestions))
		for _, suggestion := range request.Suggestions {
			proposals = append(proposals, StoredSuggestion{
				Scope: current.Scope, MappingRunID: current.MappingRunID,
				ParseRunID: current.ParseRunID, SuggestionID: uuid.NewString(),
				SuggestionKey: suggestionKey(current.ProviderKey, suggestion),
				ProviderKey:   current.ProviderKey, ProviderResultHash: resultHash,
				Suggestion: suggestion, ReviewState: ReviewStateSuggested, Version: 1,
				CreatedAt: request.Now.UTC(), UpdatedAt: request.Now.UTC(),
			})
		}
		store.suggestions[current.MappingRunID] = append(store.suggestions[current.MappingRunID], proposals...)
		current.ProviderResultHash = resultHash
		current.ProviderOutcome = ProviderOutcomeSuggested
		current.State = RunStateReviewReady
		current.StateVersion += 2
	} else {
		current.State, current.ProviderOutcome = providerFailureState(request.ProviderErr)
		current.StateVersion++
	}
	current.ProviderAttemptID = ""
	current.ProviderLeaseExpiresAt = nil
	current.UpdatedAt = request.Now.UTC()
	store.runs[current.MappingRunID] = current
	idempotencyRecord.completed = true
	store.providerKeys[request.Claim.IdempotencyKey] = idempotencyRecord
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

var _ RunPersistence = (*memoryRunPersistence)(nil)
