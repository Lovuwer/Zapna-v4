package mapping

import (
	"context"
	"errors"
	"strings"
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
	replayCommand := command
	replayCommand.Context.RequestID = "00000000-0000-4000-8000-000000000306"
	replay, err := service.Create(context.Background(), replayCommand)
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

	otherActor := replayCommand
	otherActor.Context.ActorID = "00000000-0000-4000-8000-000000000307"
	if _, err := service.Create(context.Background(), otherActor); !errors.Is(err, ErrMappingIdempotencyConflict) {
		t.Fatalf("cross-actor replay error = %v", err)
	}
}

func TestMappingRunPersistsDeterministicSuggestionsAndImmutableLineage(t *testing.T) {
	store := newMemoryRunPersistence()
	service := NewRunService(RunServiceConfig{
		Persistence: store,
		NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000352"),
		Now:         fixedMappingNow,
	})

	result, err := service.Create(context.Background(), validCreateRunCommand())
	if err != nil {
		t.Fatal(err)
	}
	sample := trustedSample(importparser.ImportKindStockSheet)
	if result.Run.ParseRunID != sample.ParseRunID ||
		result.Run.ImportKind != sample.ImportKind ||
		result.Run.SampleHash != sample.SampleHash ||
		result.Run.InputSnapshotHash != sample.InputSnapshotHash ||
		result.Run.DeterministicRulesVersion != DeterministicRulesVersionV1 ||
		result.Run.ResponseSchemaVersion != ResponseSchemaVersionV1 ||
		result.Run.State != RunStateReviewReady ||
		result.Run.StateVersion != 3 {
		t.Fatalf("persisted run lineage/state = %#v", result.Run)
	}
	if len(store.suggestions[result.Run.MappingRunID]) == 0 {
		t.Fatal("deterministic suggestions were not persisted")
	}
	for _, suggestion := range store.suggestions[result.Run.MappingRunID] {
		if suggestion.ProviderKey != ProviderNone || suggestion.ReviewState != ReviewStateSuggested {
			t.Fatalf("deterministic suggestion authority = %#v", suggestion)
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
	if result.Run.State != RunStateReviewReady ||
		result.Run.ProviderKey != ProviderGemini ||
		result.Run.ProviderOutcome != ProviderOutcomeUnavailable {
		t.Fatalf("guarded provider run = %#v", result.Run)
	}
	if len(store.jobs) != 0 {
		t.Fatalf("guarded provider enqueued %d jobs", len(store.jobs))
	}
}

func TestMappingRunProviderConfigurationFailsBeforePersistence(t *testing.T) {
	for _, test := range []struct {
		name  string
		key   ProviderKey
		model string
	}{
		{name: "unknown provider", key: ProviderKey("other"), model: "other-v1"},
		{name: "fake provider missing model", key: ProviderFake},
		{name: "gemini provider missing model", key: ProviderGemini},
		{name: "provider blank model", key: ProviderFake, model: "   "},
		{name: "provider model too long", key: ProviderFake, model: strings.Repeat("m", 129)},
		{name: "none with model", key: ProviderNone, model: "unexpected"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := newMemoryRunPersistence()
			service := NewRunService(RunServiceConfig{
				Persistence: store,
				ProviderKey: test.key,
				ModelID:     test.model,
				NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000356"),
				Now:         fixedMappingNow,
			})
			command := validCreateRunCommand()
			command.Mode = RunModeProviderIfAvailable
			if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrMappingConfiguration) {
				t.Fatalf("create error = %v, want configuration error", err)
			}
			if store.createCalls != 0 {
				t.Fatalf("invalid provider reached persistence %d times", store.createCalls)
			}
		})
	}
}

func TestMappingRunRejectsIdempotencyKeysOutsideV2004Shape(t *testing.T) {
	for _, key := range []string{
		"short",
		" leading-space",
		"contains\ncontrol",
		"bearer-secret",
		"otp:123456",
		"user@example.com",
		"9999999999",
		strings.Repeat("k", 129),
	} {
		store := newMemoryRunPersistence()
		service := NewRunService(RunServiceConfig{
			Persistence: store,
			NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000357"),
			Now:         fixedMappingNow,
		})
		command := validCreateRunCommand()
		command.IdempotencyKey = key
		if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrMappingConfiguration) {
			t.Fatalf("idempotency key %q error = %v", key, err)
		}
		if store.createCalls != 0 {
			t.Fatalf("invalid idempotency key reached persistence %d times", store.createCalls)
		}
	}
	providerKey := mappingDigest(
		"mapping-provider-job-v1",
		[]byte("00000000-0000-4000-8000-000000000358"),
	)
	if !validOpaqueMappingKey(providerKey) {
		t.Fatalf("provider idempotency digest rejected: %q", providerKey)
	}
}

func TestMappingRunActorReferencePolicy(t *testing.T) {
	for _, actorID := range []string{
		"00000000-0000-4000-8000-000000000304",
		"service:v2-035-mapping-worker",
		"worker:v2-035-mapping-worker",
		"owner:store-owner-01",
		"manager:store-manager-01",
		"operator:import-operator-01",
		"tenant_member:member-01",
		"platform_member:member-01",
		"human:approval-owner-01",
	} {
		t.Run(actorID, func(t *testing.T) {
			store := newMemoryRunPersistence()
			service := NewRunService(RunServiceConfig{
				Persistence: store,
				NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000358"),
				Now:         fixedMappingNow,
			})
			command := validCreateRunCommand()
			command.Context.ActorID = actorID

			result, err := service.Create(context.Background(), command)
			if err != nil {
				t.Fatalf("create with actor reference %q: %v", actorID, err)
			}
			if result.Run.CreatedByActorID != actorID {
				t.Fatalf(
					"created actor reference = %q, want %q",
					result.Run.CreatedByActorID,
					actorID,
				)
			}
		})
	}

	for _, actorID := range []string{
		"",
		" SERVICE:v2-035-mapping-worker",
		"service:v2-035/mapping-worker",
		"backend:v2-035-mapping-worker",
		"sha256:" + strings.Repeat("a", 64),
		"service:" + strings.Repeat("a", 129),
		"00000000-0000-0000-0000-000000000000",
		"00000000-0000-4000-8000-00000000030A",
	} {
		t.Run("reject_"+actorID, func(t *testing.T) {
			store := newMemoryRunPersistence()
			service := NewRunService(RunServiceConfig{
				Persistence: store,
				NewID:       sequenceMappingID("00000000-0000-4000-8000-000000000359"),
				Now:         fixedMappingNow,
			})
			command := validCreateRunCommand()
			command.Context.ActorID = actorID

			if _, err := service.Create(context.Background(), command); !errors.Is(err, ErrMappingConfiguration) {
				t.Fatalf("unsafe actor reference %q error = %v", actorID, err)
			}
			if store.createCalls != 0 {
				t.Fatalf(
					"unsafe actor reference %q reached persistence %d times",
					actorID,
					store.createCalls,
				)
			}
		})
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
			ActorID:   "00000000-0000-4000-8000-000000000304",
			RequestID: "00000000-0000-4000-8000-000000000305",
		},
		ParseRunID:     trustedSample(importparser.ImportKindStockSheet).ParseRunID,
		IdempotencyKey: "mapping-create-key",
		Mode:           RunModeDeterministicOnly,
	}
}

func fixedMappingNow() time.Time {
	return time.Date(2026, 7, 30, 12, 0, 0, 0, time.UTC)
}
