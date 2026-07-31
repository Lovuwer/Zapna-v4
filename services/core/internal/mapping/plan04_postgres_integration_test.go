package mapping

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestV2035Plan04PostgresCASReplayProfilesAndTenantIsolation(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"v2035-plan04-cas-1e0f31ac-0801",
	)
	if err != nil {
		t.Fatalf("allocate V2-035 Plan04 database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean V2-035 Plan04 database: %v", err)
		}
	})

	fixture := seedV2035MappingFixture(t, ctx, pool)
	store := NewPostgresMappingStore(pool, &mappingRecordingEnqueuer{})
	run := createPlan04ReviewReadyRun(t, ctx, store, fixture)
	request := RequestContext{
		Scope: fixture.scope, ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}
	page, err := store.Suggestions(ctx, SuggestionPagePersistenceQuery{
		Context: request, MappingRunID: run.MappingRunID, Limit: 100,
	})
	if err != nil || len(page) == 0 {
		t.Fatalf("list mapping suggestions: count=%d err=%v", len(page), err)
	}

	for index, suggestion := range page {
		decision := DecisionAccept
		edited := ""
		if suggestion.Suggestion.Type != SuggestionTypeColumnMapping &&
			suggestion.Suggestion.SuggestedValue != "" {
			decision = DecisionEdit
			edited = suggestion.Suggestion.SuggestedValue + " reviewed"
		}
		result, err := store.Decide(ctx, DecisionPersistenceRequest{
			Context: request, SuggestionID: suggestion.SuggestionID,
			ExpectedVersion: suggestion.Version,
			IdempotencyKey:  "plan04-decision-" + uuid.NewString(),
			RequestHash:     mappingDigest("plan04-decision", []byte(suggestion.SuggestionID)),
			ReviewState:     mustDecisionState(t, decision),
			EditedValue:     edited,
			Now:             fixedMappingNow(),
		})
		if err != nil {
			t.Fatalf("decide suggestion %d: %v", index, err)
		}
		if result.Suggestion.Version != suggestion.Version+1 {
			t.Fatalf("decision version=%d, want %d", result.Suggestion.Version, suggestion.Version+1)
		}
		if _, err := store.Decide(ctx, DecisionPersistenceRequest{
			Context: request, SuggestionID: suggestion.SuggestionID,
			ExpectedVersion: suggestion.Version,
			IdempotencyKey:  "plan04-stale-" + uuid.NewString(),
			RequestHash:     mappingDigest("plan04-stale", []byte(suggestion.SuggestionID)),
			ReviewState:     ReviewStateAccepted,
			Now:             fixedMappingNow(),
		}); !errors.Is(err, ErrMappingStaleVersion) {
			t.Fatalf("stale decision error=%v, want stale version", err)
		}
	}

	first := createPlan04Profile(t, ctx, store, request, run.MappingRunID, "plan04-profile-one")
	enablePlan04Activation(t, ctx, pool, fixture)
	activated, err := store.ActivateProfile(ctx, plan04ProfileMutation(
		request, first.Profile.MappingProfileID, first.Profile.StateVersion,
		"plan04-activate-one", "activate-one",
	))
	if err != nil || activated.Profile.State != ProfileStateActive {
		t.Fatalf("activate first profile: result=%#v err=%v", activated, err)
	}
	replayedCreate := createPlan04Profile(
		t, ctx, store, request, run.MappingRunID, "plan04-profile-one",
	)
	if !replayedCreate.Replayed ||
		replayedCreate.Profile.State != ProfileStateApproved ||
		replayedCreate.Profile.MappingProfileID != first.Profile.MappingProfileID {
		t.Fatalf("create replay did not preserve exact approved response: %#v", replayedCreate)
	}

	second := createPlan04Profile(t, ctx, store, request, run.MappingRunID, "plan04-profile-two")
	activatedSecond, err := store.ActivateProfile(ctx, plan04ProfileMutation(
		request, second.Profile.MappingProfileID, second.Profile.StateVersion,
		"plan04-activate-two", "activate-two",
	))
	if err != nil || activatedSecond.Profile.State != ProfileStateActive {
		t.Fatalf("activate second profile: result=%#v err=%v", activatedSecond, err)
	}
	revoked, err := store.RevokeProfile(ctx, plan04ProfileMutation(
		request, activatedSecond.Profile.MappingProfileID, activatedSecond.Profile.StateVersion,
		"plan04-revoke-two", "revoke-two",
	))
	if err != nil ||
		revoked.Profile.State != ProfileStateRevoked ||
		revoked.Restored == nil ||
		revoked.Restored.MappingProfileID != first.Profile.MappingProfileID ||
		revoked.Restored.State != ProfileStateActive {
		t.Fatalf("revoke and exact predecessor restore: result=%#v err=%v", revoked, err)
	}
	active, err := store.ActiveProfile(ctx, ActiveProfilePersistenceQuery{
		Context: request, ImportKind: run.ImportKind,
	})
	if err != nil || active.MappingProfileID != first.Profile.MappingProfileID {
		t.Fatalf("active profile after restore=%#v err=%v", active, err)
	}

	otherTenant := request
	otherTenant.Scope.TenantID = uuid.NewString()
	otherTenant.RequestID = uuid.NewString()
	if _, err := store.ActiveProfile(ctx, ActiveProfilePersistenceQuery{
		Context: otherTenant, ImportKind: run.ImportKind,
	}); !errors.Is(err, ErrMappingNotFound) {
		t.Fatalf("cross-tenant active read error=%v, want not found", err)
	}
}

func createPlan04ReviewReadyRun(
	t *testing.T,
	ctx context.Context,
	store *PostgresMappingStore,
	fixture v2035MappingFixture,
) MappingRun {
	t.Helper()
	service := NewRunService(RunServiceConfig{
		Persistence: store, NewID: uuid.NewString, Now: fixedMappingNow,
	})
	result, err := service.Create(ctx, fixture.createCommand(
		"plan04-review-ready-"+uuid.NewString(),
		RunModeDeterministicOnly,
	))
	if err != nil {
		t.Fatalf("create Plan04 review-ready run: %v", err)
	}
	return result.Run
}

func createPlan04Profile(
	t *testing.T,
	ctx context.Context,
	store *PostgresMappingStore,
	request RequestContext,
	runID string,
	key string,
) ProfileMutationResult {
	t.Helper()
	result, err := store.CreateProfile(ctx, CreateProfilePersistenceRequest{
		Context: request, MappingRunID: runID, ProfileID: uuid.NewString(),
		IdempotencyKey: key,
		RequestHash:    mappingDigest("plan04-profile", []byte(key)),
		Now:            fixedMappingNow(),
	})
	if err != nil {
		t.Fatalf("create profile %q: %v", key, err)
	}
	return result
}

func plan04ProfileMutation(
	request RequestContext,
	profileID string,
	version int64,
	key string,
	hash string,
) ProfileMutationRequest {
	return ProfileMutationRequest{
		Context: request, ProfileID: profileID, ExpectedVersion: version,
		IdempotencyKey:  key,
		RequestHash:     mappingDigest("plan04-profile-mutation", []byte(hash)),
		ProtectedAction: hash, Capability: mappingMutationCapability,
		AuthorizationTargetHash: mappingDigest("plan04-profile-authorization", []byte(hash)),
		AuthorizationDiff:       map[string]any{"decision": "allow"},
		Now:                     fixedMappingNow(),
	}
}

func enablePlan04Activation(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	fixture v2035MappingFixture,
) {
	t.Helper()
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: fixture.scope.TenantID, ActorID: fixture.actorID, RequestID: uuid.NewString(),
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE public.mapping_guard_policy
			SET enabled=true, version=version+1, updated_at=now()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND guard_key='mapping.profile.activation.enabled'
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID)
		return err
	})
	if err != nil {
		t.Fatalf("enable Plan04 activation guard: %v", err)
	}
}

func mustDecisionState(t *testing.T, decision Decision) ReviewState {
	t.Helper()
	state, ok := decision.reviewState()
	if !ok {
		t.Fatalf("invalid decision %q", decision)
	}
	return state
}
