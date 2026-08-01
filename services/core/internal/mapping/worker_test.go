package mapping

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMappingWorkerProviderOutsideTransactionAndDuplicateDelivery(t *testing.T) {
	store, run, job := providerPendingMemoryStore(t)
	provider := &recordingProvider{
		key:     ProviderFake,
		counter: &providerCallCounter{},
		suggest: func(input ProviderInput) ([]Suggestion, error) {
			if store.inTransaction {
				t.Fatal("provider called while persistence transaction is open")
			}
			return DecodeStructuredOutput([]byte(validStructuredOutput()), input)
		},
	}
	worker := NewMappingWorker(MappingWorkerConfig{
		Persistence: store,
		Provider:    provider,
		Now:         fixedMappingNow,
		Lease:       time.Minute,
	})

	if err := worker.Execute(context.Background(), job); err != nil {
		t.Fatalf("first delivery: %v", err)
	}
	if err := worker.Execute(context.Background(), job); err != nil {
		t.Fatalf("duplicate delivery: %v", err)
	}
	if provider.calls() != 1 {
		t.Fatalf("provider calls = %d, want 1", provider.calls())
	}
	persisted := store.runs[run.MappingRunID]
	if persisted.State != RunStateReviewReady ||
		persisted.ProviderOutcome != ProviderOutcomeSuggested ||
		persisted.ProviderResultHash == "" {
		t.Fatalf("persisted provider state = %#v", persisted)
	}
}

func TestMappingJobWorkerReturnsDeliverySuccessWithDurableTerminalOutcome(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		outcome ProviderOutcome
	}{
		{"unavailable", ErrProviderUnavailable, ProviderOutcomeUnavailable},
		{"timed_out", ErrProviderTimeout, ProviderOutcomeTimedOut},
		{"rejected", ErrStructuredOutputInvalid, ProviderOutcomeRejected},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store, run, job := providerPendingMemoryStore(t)
			provider := &recordingProvider{
				key: ProviderFake, counter: &providerCallCounter{},
				suggest: func(ProviderInput) ([]Suggestion, error) {
					return nil, test.err
				},
			}
			worker := NewMappingWorker(MappingWorkerConfig{
				Persistence: store, Provider: provider,
				Now: fixedMappingNow, Lease: time.Minute,
			})
			execution, err := worker.ExecuteResult(context.Background(), job)
			if err != nil {
				t.Fatalf("terminal result requested retry: %v", err)
			}
			persisted := store.runs[run.MappingRunID]
			if execution.ProviderOutcome != test.outcome ||
				persisted.ProviderOutcome != test.outcome {
				t.Fatalf("execution=%#v persisted=%#v", execution, persisted)
			}
		})
	}
}

func TestMappingWorkerCancellationDurablyFinishesBuiltInTimeoutWithoutRetry(t *testing.T) {
	store, run, job := providerPendingMemoryStore(t)
	valueKey := struct{ name string }{"mapping-finish-value"}
	persistence := &cancellationFinishPersistence{
		memoryRunPersistence: store,
		valueKey:             valueKey,
	}
	worker := NewMappingWorker(MappingWorkerConfig{
		Persistence: persistence,
		Provider:    FakeProvider{Mode: FakeProviderTimeout},
		Now:         fixedMappingNow,
		Lease:       time.Minute,
	})
	ctx := context.WithValue(context.Background(), valueKey, "preserved")
	ctx, cancel := context.WithCancel(ctx)
	cancel()

	execution, err := worker.ExecuteResult(ctx, job)
	if err != nil {
		t.Fatalf("terminal cancellation requested retry: %v", err)
	}
	persisted := store.runs[run.MappingRunID]
	if persistence.finishContextErr != nil ||
		persistence.finishValue != "preserved" ||
		execution.ProviderOutcome != ProviderOutcomeTimedOut ||
		persisted.ProviderOutcome != ProviderOutcomeTimedOut ||
		persisted.ProviderAttemptID != "" ||
		persisted.ProviderLeaseExpiresAt != nil {
		t.Fatalf(
			"finish ctx/value/execution/run = %v/%#v/%#v/%#v",
			persistence.finishContextErr,
			persistence.finishValue,
			execution,
			persisted,
		)
	}
}

func TestMappingWorkerCrashBeforeAndAfterProviderRecoversWithFreshAttempts(t *testing.T) {
	for _, crashPoint := range []string{"before_provider", "after_provider"} {
		t.Run(crashPoint, func(t *testing.T) {
			store, _, job := providerPendingMemoryStore(t)
			now := fixedMappingNow()
			claim, err := store.ClaimProvider(context.Background(), ProviderClaimRequest{
				MappingRunID:        job.MappingRunID,
				RequestRef:          job.RequestRef,
				IdempotencyRef:      job.IdempotencyRef,
				ExpectedProviderKey: ProviderFake,
				Now:                 now,
				Lease:               time.Minute,
			})
			if err != nil {
				t.Fatal(err)
			}
			firstMappingAttempt := claim.AttemptID
			firstIdempotencyAttempt := claim.IdempotencyAttemptID
			if crashPoint == "after_provider" {
				input, err := newProviderInput(claim.Sample, TargetFields())
				if err != nil {
					t.Fatal(err)
				}
				if _, err := (FakeProvider{Raw: []byte(validStructuredOutput())}).Suggest(context.Background(), input); err != nil {
					t.Fatal(err)
				}
			}
			recoveryNow := func() time.Time { return now.Add(2 * time.Minute) }
			provider := &recordingProvider{
				key:     ProviderFake,
				counter: &providerCallCounter{},
				suggest: func(input ProviderInput) ([]Suggestion, error) {
					return DecodeStructuredOutput([]byte(validStructuredOutput()), input)
				},
			}
			worker := NewMappingWorker(MappingWorkerConfig{
				Persistence: store, Provider: provider, Now: recoveryNow, Lease: time.Minute,
			})
			if err := worker.Execute(context.Background(), job); err != nil {
				t.Fatalf("recovery: %v", err)
			}
			record := store.providerKeys[job.IdempotencyRef]
			if store.restartCount != 1 || provider.calls() != 1 ||
				record.attemptID == firstIdempotencyAttempt ||
				len(store.providerAttemptHistory) != 2 ||
				store.providerAttemptHistory[1] == firstMappingAttempt {
				t.Fatalf(
					"restart/provider/fresh attempts = %d/%d/%t/%t",
					store.restartCount,
					provider.calls(),
					record.attemptID != firstIdempotencyAttempt,
					len(store.providerAttemptHistory) == 2 &&
						store.providerAttemptHistory[1] != firstMappingAttempt,
				)
			}
		})
	}
}

type cancellationFinishPersistence struct {
	*memoryRunPersistence
	valueKey         any
	finishContextErr error
	finishValue      any
}

func (store *cancellationFinishPersistence) FinishProvider(
	ctx context.Context,
	request ProviderFinishRequest,
) error {
	store.finishContextErr = ctx.Err()
	store.finishValue = ctx.Value(store.valueKey)
	if err := ctx.Err(); err != nil {
		return err
	}
	return store.memoryRunPersistence.FinishProvider(ctx, request)
}

func TestMappingWorkerRejectsStaleVersionAndSnapshotDrift(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*memoryRunPersistence, ProviderClaim)
		want   error
	}{
		{
			name: "stale version",
			mutate: func(store *memoryRunPersistence, claim ProviderClaim) {
				run := store.runs[claim.Run.MappingRunID]
				run.StateVersion++
				store.runs[run.MappingRunID] = run
			},
			want: ErrMappingStaleVersion,
		},
		{
			name: "snapshot drift",
			mutate: func(store *memoryRunPersistence, _ ProviderClaim) {
				store.sample.InputSnapshotHash = "sha256:drift"
			},
			want: ErrMappingSnapshotDrift,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store, run, job := providerPendingMemoryStore(t)
			claim, err := store.ClaimProvider(context.Background(), ProviderClaimRequest{
				MappingRunID:        job.MappingRunID,
				RequestRef:          job.RequestRef,
				IdempotencyRef:      job.IdempotencyRef,
				ExpectedProviderKey: ProviderFake,
				Now:                 fixedMappingNow(),
				Lease:               time.Minute,
			})
			if err != nil {
				t.Fatal(err)
			}
			test.mutate(store, claim)
			err = store.FinishProvider(context.Background(), ProviderFinishRequest{
				Claim: claim,
				Suggestions: []Suggestion{{
					Type: SuggestionTypeColumnMapping, SourceRef: "column:1",
					Target: TargetDisplayName, Confidence: 90,
					ReasonCode: ReasonProviderHeaderMatch,
					ImportKind: run.ImportKind,
				}},
				Now: fixedMappingNow(),
			})
			if !errors.Is(err, test.want) {
				t.Fatalf("finish error = %v, want %v", err, test.want)
			}
			if len(store.providerSuggestions(run.MappingRunID)) != 0 {
				t.Fatal("stale provider result was partially persisted")
			}
		})
	}
}

func TestMappingWorkerWholeProviderResponseRollsBackOnInvalidOrDuplicateElement(t *testing.T) {
	tests := []struct {
		name        string
		suggestions func(Suggestion) []Suggestion
	}{
		{
			name: "invalid element",
			suggestions: func(valid Suggestion) []Suggestion {
				invalid := valid
				invalid.Target = TargetField("publish")
				return []Suggestion{valid, invalid}
			},
		},
		{
			name: "duplicate element",
			suggestions: func(valid Suggestion) []Suggestion {
				return []Suggestion{valid, valid}
			},
		},
		{
			name: "column outside exact sample",
			suggestions: func(valid Suggestion) []Suggestion {
				valid.SourceRef = "column:999"
				return []Suggestion{valid}
			},
		},
		{
			name: "row outside exact sample",
			suggestions: func(valid Suggestion) []Suggestion {
				return []Suggestion{{
					Type:       SuggestionTypeRowWarning,
					SourceRef:  "row:00000000-0000-4000-8000-000000000999",
					Confidence: 90,
					ReasonCode: ReasonProviderRowSuspicious,
					ImportKind: valid.ImportKind,
				}}
			},
		},
		{
			name: "normalized value outside exact sample",
			suggestions: func(valid Suggestion) []Suggestion {
				return []Suggestion{{
					Type:           SuggestionTypeDisplayName,
					SourceRef:      "row:00000000-0000-4000-8000-000000000133",
					Target:         TargetDisplayName,
					SuggestedValue: "Untrusted replacement",
					Confidence:     90,
					ReasonCode:     ReasonProviderNormalizedValue,
					ImportKind:     valid.ImportKind,
				}}
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store, run, job := providerPendingMemoryStore(t)
			claim, err := store.ClaimProvider(context.Background(), ProviderClaimRequest{
				MappingRunID:        job.MappingRunID,
				RequestRef:          job.RequestRef,
				IdempotencyRef:      job.IdempotencyRef,
				ExpectedProviderKey: ProviderFake,
				Now:                 fixedMappingNow(),
				Lease:               time.Minute,
			})
			if err != nil {
				t.Fatal(err)
			}
			valid := Suggestion{
				Type: SuggestionTypeColumnMapping, SourceRef: "column:1",
				Target: TargetDisplayName, Confidence: 90,
				ReasonCode: ReasonProviderHeaderMatch, ImportKind: run.ImportKind,
			}
			err = store.FinishProvider(context.Background(), ProviderFinishRequest{
				Claim: claim, Suggestions: test.suggestions(valid), Now: fixedMappingNow(),
			})
			if !errors.Is(err, ErrInvalidSuggestion) {
				t.Fatalf("invalid response error = %v", err)
			}
			if len(store.providerSuggestions(run.MappingRunID)) != 0 {
				t.Fatal("invalid provider response was partially persisted")
			}
		})
	}
}

func TestMappingWorkerEmergencyStopBlocksNewProviderButPreservesRun(t *testing.T) {
	store, run, job := providerPendingMemoryStore(t)
	store.guards[GuardEmergencyStop] = true
	provider := &recordingProvider{
		key: ProviderFake, counter: &providerCallCounter{},
		suggest: func(ProviderInput) ([]Suggestion, error) { return nil, nil },
	}
	worker := NewMappingWorker(MappingWorkerConfig{
		Persistence: store, Provider: provider, Now: fixedMappingNow, Lease: time.Minute,
	})
	err := worker.Execute(context.Background(), job)
	if !errors.Is(err, ErrMappingEmergencyStop) {
		t.Fatalf("worker error = %v", err)
	}
	if provider.calls() != 0 || store.runs[run.MappingRunID].State != RunStateProviderPending {
		t.Fatalf("emergency stop calls/state = %d/%s", provider.calls(), store.runs[run.MappingRunID].State)
	}
	if got, ok := store.ReadRun(run.MappingRunID); !ok || got.MappingRunID != run.MappingRunID {
		t.Fatal("emergency stop hid existing run")
	}
}

func TestMappingWorkerRejectsWrongProviderBeforeClaimMutation(t *testing.T) {
	store, run, job := providerPendingMemoryStore(t)
	provider := &recordingProvider{
		key: ProviderGemini, counter: &providerCallCounter{},
		suggest: func(ProviderInput) ([]Suggestion, error) { return nil, nil },
	}
	worker := NewMappingWorker(MappingWorkerConfig{
		Persistence: store, Provider: provider, Now: fixedMappingNow, Lease: time.Minute,
	})
	err := worker.Execute(context.Background(), job)
	if !errors.Is(err, ErrMappingConfiguration) {
		t.Fatalf("wrong provider error = %v", err)
	}
	persisted := store.runs[run.MappingRunID]
	if provider.calls() != 0 ||
		persisted.ProviderAttemptID != "" ||
		persisted.ProviderLeaseExpiresAt != nil ||
		persisted.StateVersion != run.StateVersion {
		t.Fatalf("wrong provider mutated run/calls = %#v/%d", persisted, provider.calls())
	}
}

func TestMappingWorkerEmergencyStopPreservesClaimedResultRecovery(t *testing.T) {
	store, run, job := providerPendingMemoryStore(t)
	claim, err := store.ClaimProvider(context.Background(), ProviderClaimRequest{
		MappingRunID:        job.MappingRunID,
		RequestRef:          job.RequestRef,
		IdempotencyRef:      job.IdempotencyRef,
		ExpectedProviderKey: ProviderFake,
		Now:                 fixedMappingNow(),
		Lease:               time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	input, err := newProviderInput(claim.Sample, TargetFields())
	if err != nil {
		t.Fatal(err)
	}
	suggestions, err := DecodeStructuredOutput([]byte(validStructuredOutput()), input)
	if err != nil {
		t.Fatal(err)
	}

	store.guards[GuardEmergencyStop] = true
	if err := store.FinishProvider(context.Background(), ProviderFinishRequest{
		Claim: claim, Suggestions: suggestions, Now: fixedMappingNow(),
	}); err != nil {
		t.Fatalf("finish claimed provider result during emergency stop: %v", err)
	}
	persisted := store.runs[run.MappingRunID]
	if persisted.State != RunStateReviewReady ||
		persisted.ProviderOutcome != ProviderOutcomeSuggested ||
		persisted.ProviderResultHash == "" {
		t.Fatalf("recovered provider state = %#v", persisted)
	}
}

type recordingProvider struct {
	key     ProviderKey
	suggest func(ProviderInput) ([]Suggestion, error)
	counter *providerCallCounter
}

type providerCallCounter struct {
	mu    sync.Mutex
	count int
}

func (provider *recordingProvider) Key() ProviderKey { return provider.key }

func (provider *recordingProvider) Suggest(_ context.Context, input ProviderInput) ([]Suggestion, error) {
	if provider.counter == nil {
		panic("recordingProvider requires shared counter")
	}
	provider.counter.mu.Lock()
	provider.counter.count++
	provider.counter.mu.Unlock()
	return provider.suggest(input)
}

func (provider *recordingProvider) calls() int {
	if provider.counter == nil {
		return 0
	}
	provider.counter.mu.Lock()
	defer provider.counter.mu.Unlock()
	return provider.counter.count
}

func providerPendingMemoryStore(t *testing.T) (*memoryRunPersistence, MappingRun, MappingProviderJob) {
	t.Helper()
	store := newMemoryRunPersistence()
	service := NewRunService(RunServiceConfig{
		Persistence: store,
		ProviderKey: ProviderFake,
		ModelID:     "fake-v1",
		NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000355"),
		Now:         fixedMappingNow,
	})
	command := validCreateRunCommand()
	command.Mode = RunModeProviderIfAvailable
	result, err := service.Create(context.Background(), command)
	if err != nil {
		t.Fatal(err)
	}
	if result.Run.State != RunStateProviderPending || len(store.jobs) != 1 {
		t.Fatalf("provider run state/jobs = %s/%d", result.Run.State, len(store.jobs))
	}
	job := store.jobs[0]
	if job.RequestRef != "mapping_run:"+result.Run.MappingRunID ||
		!strings.HasPrefix(job.IdempotencyRef, "sha256:") ||
		len(job.IdempotencyRef) != len("sha256:")+64 {
		t.Fatalf("provider job references = %#v", job)
	}
	return store, result.Run, job
}
