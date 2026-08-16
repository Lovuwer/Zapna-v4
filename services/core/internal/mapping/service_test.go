package mapping

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zapna/core/internal/importparser"
)

func TestMappingRunSameKeyReplayAndConflict(t *testing.T) {
	store := newMemoryRunPersistence()
	service := NewRunService(RunServiceConfig{
		Persistence: store,
		NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000350"),
		Now:         fixedMappingNow,
	})
	command := validCreateRunCommand()

	first, err := service.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	replay, err := service.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("exact replay: %v", err)
	}
	if replay.Run.MappingRunID != first.Run.MappingRunID || !replay.Replayed {
		t.Fatalf("replay = %#v, want same run and replay marker", replay)
	}

	conflict := command
	conflict.ParseRunID = "00000000-0000-4000-8000-000000000351"
	if _, err := service.Create(context.Background(), conflict); !errors.Is(err, ErrMappingIdempotencyConflict) {
		t.Fatalf("conflicting replay error = %v", err)
	}
}

func TestMappingRunPersistsDeterministicSuggestionsAndImmutableLineage(t *testing.T) {
	store := newMemoryRunPersistence()
	service := NewRunService(RunServiceConfig{
		Persistence: store,
		NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000352"),
		Now:         fixedMappingNow,
	})
	command := validCreateRunCommand()

	result, err := service.Create(context.Background(), command)
	if err != nil {
		t.Fatal(err)
	}
	if result.Run.ParseRunID != command.ParseRunID ||
		result.Run.ImportKind != importparser.ImportKindStockSheet ||
		result.Run.SampleHash != trustedSample(importparser.ImportKindStockSheet).SampleHash ||
		result.Run.InputSnapshotHash != trustedSample(importparser.ImportKindStockSheet).InputSnapshotHash ||
		result.Run.DeterministicRulesVersion != DeterministicRulesVersionV1 ||
		result.Run.ResponseSchemaVersion != ResponseSchemaVersionV1 ||
		result.Run.State != RunStateReviewReady {
		t.Fatalf("persisted run lineage/state = %#v", result.Run)
	}
	if len(store.suggestions[result.Run.MappingRunID]) == 0 {
		t.Fatal("deterministic suggestions were not persisted")
	}
	for _, suggestion := range store.suggestions[result.Run.MappingRunID] {
		if suggestion.ProviderKey != ProviderNone {
			t.Fatalf("deterministic suggestion provider = %q", suggestion.ProviderKey)
		}
	}
}

func TestMappingRunEmergencyStopAndDisabledGuardsFailClosed(t *testing.T) {
	tests := []struct {
		name   string
		guards GuardSnapshot
		want   error
	}{
		{
			name: "suggestions disabled",
			guards: GuardSnapshot{
				GuardSuggestionsEnabled: false,
				GuardGeminiEnabled:      true,
				GuardEmergencyStop:      false,
			},
			want: ErrMappingSuggestionsDisabled,
		},
		{
			name: "emergency stop",
			guards: GuardSnapshot{
				GuardSuggestionsEnabled: true,
				GuardGeminiEnabled:      true,
				GuardEmergencyStop:      true,
			},
			want: ErrMappingEmergencyStop,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := newMemoryRunPersistence()
			store.guards = test.guards
			service := NewRunService(RunServiceConfig{
				Persistence: store,
				NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000353"),
				Now:         fixedMappingNow,
			})
			if _, err := service.Create(context.Background(), validCreateRunCommand()); !errors.Is(err, test.want) {
				t.Fatalf("create error = %v, want %v", err, test.want)
			}
			if len(store.runs) != 0 {
				t.Fatalf("blocked create persisted %d runs", len(store.runs))
			}
		})
	}
}

func TestMappingRunProviderGuardFallsBackToDeterministicReview(t *testing.T) {
	store := newMemoryRunPersistence()
	store.guards[GuardGeminiEnabled] = false
	service := NewRunService(RunServiceConfig{
		Persistence: store,
		ProviderKey: ProviderGemini,
		ModelID:     "gemini-2.5-flash",
		NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000354"),
		Now:         fixedMappingNow,
	})
	command := validCreateRunCommand()
	command.Mode = RunModeProviderIfAvailable

	result, err := service.Create(context.Background(), command)
	if err != nil {
		t.Fatal(err)
	}
	if result.Run.State != RunStateReviewReady || result.Run.ProviderOutcome != ProviderOutcomeUnavailable {
		t.Fatalf("guarded provider run = %#v", result.Run)
	}
	if len(store.jobs) != 0 {
		t.Fatalf("guarded provider enqueued %d jobs", len(store.jobs))
	}
}

func validCreateRunCommand() CreateRunCommand {
	return CreateRunCommand{
		Context: RequestContext{
			Scope: Scope{
				TenantID: "00000000-0000-4000-8000-000000000301",
				StoreID:  "00000000-0000-4000-8000-000000000302",
				OutletID: "00000000-0000-4000-8000-000000000303",
			},
			ActorID:  "00000000-0000-4000-8000-000000000304",
			RequestID: "00000000-0000-4000-8000-000000000305",
		},
		ParseRunID:    trustedSample(importparser.ImportKindStockSheet).ParseRunID,
		IdempotencyKey: "mapping-create-key",
		Mode:           RunModeDeterministicOnly,
	}
}

func fixedMappingNow() time.Time {
	return time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
}

