package mapping

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestMappingWorkerProviderOutsideTransactionAndDuplicateDelivery(t *testing.T) {
	store, run := providerPendingMemoryStore(t)
	provider := &recordingProvider{
		key: ProviderFake,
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
	job := MappingProviderJob{
		MappingRunID: run.MappingRunID,
		RequestRef:  "request:provider",
		IdempotencyRef: "mapping-provider-key",
	}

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
	if persisted.State != RunStateReviewReady || persisted.ProviderOutcome != ProviderOutcomeSuggested {
		t.Fatalf("persisted provider state = %#v", persisted)
	}
}

func TestMappingWorkerCrashBeforeAndAfterProviderRecoversOnceLeaseExpires(t *testing.T) {
	for _, crashPoint := range []string{"before_provider", "after_provider"} {
		t.Run(crashPoint, func(t *testing.T) {
			store, run := providerPendingMemoryStore(t)
			now := fixedMappingNow()
			claim, err := store.ClaimProvider(context.Background(), ProviderClaimRequest{
				MappingRunID: run.MappingRunID,
				RequestRef: "request:crash",
				IdempotencyRef: "mapping-provider-crash",
				Now: now,
				Lease: time.Minute,
			})
			if err != nil {
				t.Fatal(err)
			}
			if crashPoint == "after_provider" {
				input, err := newProviderInput(claim.Sample, TargetFields())
				if err != nil {
					t.Fatal(err)
				}
				if _, err := (FakeProvider{Raw: []byte(validStructuredOutput())}).Suggest(context.Background(), input); err != nil {
					t.Fatal(err)
				}
			}
			store.now = func() time.Time { return now.Add(2 * time.Minute) }
			provider := &recordingProvider{
				key: ProviderFake,
				counter: &providerCallCounter{},
				suggest: func(input ProviderInput) ([]Suggestion, error) {
					return DecodeStructuredOutput([]byte(validStructuredOutput()), input)
				},
			}
			worker := NewMappingWorker(MappingWorkerConfig{
				Persistence: store, Provider: provider, Now: store.now, Lease: time.Minute,
			})
			if err := worker.Execute(context.Background(), MappingProviderJob{
				MappingRunID: run.MappingRunID,
				RequestRef: "request:recovery",
				IdempotencyRef: "mapping-provider-crash",
			}); err != nil {
				t.Fatalf("recovery: %v", err)
			}
			if store.restartCount != 1 || provider.calls() != 1 {
				t.Fatalf("restart/provider counts = %d/%d", store.restartCount, provider.calls())
			}
		})
	}
}

func TestMappingWorkerRejectsStaleVersionAndSnapshotDrift(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*memoryRunPersistence, *ProviderClaim)
		want   error
	}{
		{
			name: "stale version",
			mutate: func(store *memoryRunPersistence, claim *ProviderClaim) {
				run := store.runs[claim.Run.MappingRunID]
				run.StateVersion++
				store.runs[run.MappingRunID] = run
			},
			want: ErrMappingStaleVersion,
		},
		{
			name: "snapshot drift",
			mutate: func(store *memoryRunPersistence, _ *ProviderClaim) {
				store.sample.InputSnapshotHash = "sha256:drift"
			},
			want: ErrMappingSnapshotDrift,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store, run := providerPendingMemoryStore(t)
			claim, err := store.ClaimProvider(context.Background(), ProviderClaimRequest{
				MappingRunID: run.MappingRunID,
				RequestRef: "request:claim",
				IdempotencyRef: "mapping-provider-stale",
				Now: fixedMappingNow(),
				Lease: time.Minute,
			})
			if err != nil {
				t.Fatal(err)
			}
			test.mutate(store, &claim)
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

func TestMappingWorkerWholeProviderResponseRollsBackOnInvalidElement(t *testing.T) {
	store, run := providerPendingMemoryStore(t)
	claim, err := store.ClaimProvider(context.Background(), ProviderClaimRequest{
		MappingRunID: run.MappingRunID,
		RequestRef: "request:invalid",
		IdempotencyRef: "mapping-provider-invalid",
		Now: fixedMappingNow(),
		Lease: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	valid := Suggestion{
		Type: SuggestionTypeColumnMapping, SourceRef: "column:1",
		Target: TargetDisplayName, Confidence: 90,
		ReasonCode: ReasonProviderHeaderMatch, ImportKind: run.ImportKind,
	}
	invalid := valid
	invalid.Target = TargetField("publish")
	err = store.FinishProvider(context.Background(), ProviderFinishRequest{
		Claim: claim, Suggestions: []Suggestion{valid, invalid}, Now: fixedMappingNow(),
	})
	if !errors.Is(err, ErrInvalidSuggestion) {
		t.Fatalf("invalid response error = %v", err)
	}
	if len(store.providerSuggestions(run.MappingRunID)) != 0 {
		t.Fatal("invalid provider response was partially persisted")
	}
}

func TestMappingWorkerEmergencyStopBlocksProviderButPreservesRun(t *testing.T) {
	store, run := providerPendingMemoryStore(t)
	store.guards[GuardEmergencyStop] = true
	provider := &recordingProvider{key: ProviderFake, counter: &providerCallCounter{}, suggest: func(ProviderInput) ([]Suggestion, error) {
		return nil, nil
	}}
	worker := NewMappingWorker(MappingWorkerConfig{
		Persistence: store, Provider: provider, Now: fixedMappingNow, Lease: time.Minute,
	})
	err := worker.Execute(context.Background(), MappingProviderJob{
		MappingRunID: run.MappingRunID,
		RequestRef: "request:stopped",
		IdempotencyRef: "mapping-provider-stopped",
	})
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

func (provider *recordingProvider) Suggest(ctx context.Context, input ProviderInput) ([]Suggestion, error) {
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

func providerPendingMemoryStore(t *testing.T) (*memoryRunPersistence, MappingRun) {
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
	if result.Run.State != RunStateProviderPending {
		t.Fatalf("provider run state = %s", result.Run.State)
	}
	return store, result.Run
}
