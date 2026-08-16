package mapping

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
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
	setPlan04RecoveryGuards(t, ctx, pool, fixture)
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
	byID, err := store.Profile(ctx, ProfilePersistenceQuery{
		Context: request, ProfileID: active.MappingProfileID,
	})
	if err != nil || byID.MappingProfileID != active.MappingProfileID {
		t.Fatalf("profile by ID after restore=%#v err=%v", byID, err)
	}

	otherTenant := request
	otherTenant.Scope.TenantID = uuid.NewString()
	otherTenant.RequestID = uuid.NewString()
	if _, err := store.ActiveProfile(ctx, ActiveProfilePersistenceQuery{
		Context: otherTenant, ImportKind: run.ImportKind,
	}); !errors.Is(err, ErrMappingNotFound) {
		t.Fatalf("cross-tenant active read error=%v, want not found", err)
	}
	if _, err := store.Profile(ctx, ProfilePersistenceQuery{
		Context: otherTenant, ProfileID: active.MappingProfileID,
	}); !errors.Is(err, ErrMappingNotFound) {
		t.Fatalf("cross-tenant profile-by-ID read error=%v, want not found", err)
	}
}

func TestV2035Plan04PostgresRevokeRestoresExactActivationPredecessor(t *testing.T) {
	t.Run("version gap restores v1 around approved v2", func(t *testing.T) {
		state := newPlan04LiveState(t, "v2035-plan04-predecessor-gap")
		reviewAllPlan04Suggestions(t, state)
		enablePlan04Activation(t, state.ctx, state.pool, state.fixture)

		first := createPlan04Profile(
			t, state.ctx, state.store, state.request, state.run.MappingRunID,
			"plan04-predecessor-gap-v1",
		).Profile
		firstActive, err := state.store.ActivateProfile(
			state.ctx,
			plan04ProfileMutation(
				state.request, first.MappingProfileID, first.StateVersion,
				"plan04-predecessor-gap-activate-v1", "predecessor-gap-activate-v1",
			),
		)
		if err != nil {
			t.Fatalf("activate v1: %v", err)
		}
		_ = createPlan04Profile(
			t, state.ctx, state.store, state.request, state.run.MappingRunID,
			"plan04-predecessor-gap-v2",
		)
		third := createPlan04Profile(
			t, state.ctx, state.store, state.request, state.run.MappingRunID,
			"plan04-predecessor-gap-v3",
		).Profile
		thirdActive, err := state.store.ActivateProfile(
			state.ctx,
			plan04ProfileMutation(
				state.request, third.MappingProfileID, third.StateVersion,
				"plan04-predecessor-gap-activate-v3", "predecessor-gap-activate-v3",
			),
		)
		if err != nil {
			t.Fatalf("activate v3: %v", err)
		}
		revoked, err := state.store.RevokeProfile(
			state.ctx,
			plan04ProfileMutation(
				state.request, thirdActive.Profile.MappingProfileID,
				thirdActive.Profile.StateVersion, "plan04-predecessor-gap-revoke-v3",
				"predecessor-gap-revoke-v3",
			),
		)
		if err != nil ||
			revoked.Restored == nil ||
			revoked.Restored.MappingProfileID != firstActive.Profile.MappingProfileID {
			t.Fatalf("gap revoke result=%#v err=%v", revoked, err)
		}
	})

	t.Run("nonmonotonic activation restores v3 after v2", func(t *testing.T) {
		state := newPlan04LiveState(t, "v2035-plan04-predecessor-nonmonotonic")
		reviewAllPlan04Suggestions(t, state)
		enablePlan04Activation(t, state.ctx, state.pool, state.fixture)

		_ = createPlan04Profile(
			t, state.ctx, state.store, state.request, state.run.MappingRunID,
			"plan04-predecessor-nonmonotonic-v1",
		)
		second := createPlan04Profile(
			t, state.ctx, state.store, state.request, state.run.MappingRunID,
			"plan04-predecessor-nonmonotonic-v2",
		).Profile
		third := createPlan04Profile(
			t, state.ctx, state.store, state.request, state.run.MappingRunID,
			"plan04-predecessor-nonmonotonic-v3",
		).Profile
		thirdActive, err := state.store.ActivateProfile(
			state.ctx,
			plan04ProfileMutation(
				state.request, third.MappingProfileID, third.StateVersion,
				"plan04-predecessor-nonmonotonic-activate-v3",
				"predecessor-nonmonotonic-activate-v3",
			),
		)
		if err != nil {
			t.Fatalf("activate v3: %v", err)
		}
		secondActive, err := state.store.ActivateProfile(
			state.ctx,
			plan04ProfileMutation(
				state.request, second.MappingProfileID, second.StateVersion,
				"plan04-predecessor-nonmonotonic-activate-v2",
				"predecessor-nonmonotonic-activate-v2",
			),
		)
		if err != nil {
			t.Fatalf("activate v2: %v", err)
		}
		revoked, err := state.store.RevokeProfile(
			state.ctx,
			plan04ProfileMutation(
				state.request, secondActive.Profile.MappingProfileID,
				secondActive.Profile.StateVersion,
				"plan04-predecessor-nonmonotonic-revoke-v2",
				"predecessor-nonmonotonic-revoke-v2",
			),
		)
		if err != nil ||
			revoked.Restored == nil ||
			revoked.Restored.MappingProfileID != thirdActive.Profile.MappingProfileID {
			t.Fatalf("nonmonotonic revoke result=%#v err=%v", revoked, err)
		}
	})
}

func setPlan04RecoveryGuards(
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
			SET enabled = CASE
			  WHEN guard_key='mapping.emergency_stop' THEN true
			  WHEN guard_key='mapping.profile.activation.enabled' THEN false
			  ELSE enabled
			END,
			version=version+1,
			updated_at=now()
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND guard_key IN (
			    'mapping.emergency_stop',
			    'mapping.profile.activation.enabled'
			  )
		`, fixture.scope.TenantID, fixture.scope.StoreID, fixture.scope.OutletID)
		return err
	})
	if err != nil {
		t.Fatalf("set Plan04 recovery guards: %v", err)
	}
}

func TestV2035Plan04PostgresRollbackInjectionLeavesNoResidue(t *testing.T) {
	exercisePlan04RollbackInvariants(t)
}

func TestV2035Plan04PostgresBarrierControlledConcurrentContenders(t *testing.T) {
	exercisePlan04ConcurrentInvariants(t)
}

func TestV2035MappingProfileTargetSourceResolvesTenantBoundChallenge(t *testing.T) {
	state := newPlan04LiveState(t, "v2035-profile-target-challenge")
	reviewAllPlan04Suggestions(t, state)
	profile := createPlan04Profile(
		t,
		state.ctx,
		state.store,
		state.request,
		state.run.MappingRunID,
		"plan04-profile-target",
	).Profile
	source := NewMappingProfileTargetSource(state.store)
	ctx := authstepup.ContextWithTargetLookup(state.ctx, authstepup.TargetLookupContext{
		RequestID:          state.request.RequestID,
		ActorID:            state.request.ActorID,
		ActorType:          authstepup.ActorTypeTenantMember,
		TenantID:           state.request.Scope.TenantID,
		CandidateTenantIDs: []string{state.request.Scope.TenantID},
	})

	target, err := source.LoadStepUpResourceTarget(
		ctx,
		MappingProfileTargetType,
		profile.MappingProfileID,
	)
	if err != nil {
		t.Fatalf("load tenant-bound challenge target: %v", err)
	}
	if !target.Exists || target.TargetID != profile.MappingProfileID ||
		target.TenantID != state.request.Scope.TenantID ||
		target.AuthoritativeVersion == nil ||
		*target.AuthoritativeVersion != uint64(profile.StateVersion) {
		t.Fatalf("tenant-bound challenge target = %#v", target)
	}
}

type plan04LiveState struct {
	ctx     context.Context
	pool    *pgxpool.Pool
	fixture v2035MappingFixture
	store   *PostgresMappingStore
	run     MappingRun
	request RequestContext
}

func newPlan04LiveState(t *testing.T, label string) plan04LiveState {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		filepath.Join("..", "..", "migrations"),
		label,
	)
	if err != nil {
		t.Fatalf("allocate V2-035 Plan04 database: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cleanupCancel()
		if err := cleanup(cleanupCtx); err != nil {
			t.Errorf("clean V2-035 Plan04 database: %v", err)
		}
	})
	fixture := seedV2035MappingFixture(t, ctx, pool)
	store := NewPostgresMappingStore(pool, &mappingRecordingEnqueuer{})
	run := createPlan04ReviewReadyRun(t, ctx, store, fixture)
	return plan04LiveState{
		ctx: ctx, pool: pool, fixture: fixture, store: store, run: run,
		request: RequestContext{
			Scope: fixture.scope, ActorID: fixture.actorID, RequestID: uuid.NewString(),
		},
	}
}

type plan04FailingAuditWriter struct {
	inner  audit.TxWriter
	action string
}

func (writer plan04FailingAuditWriter) WriteAuditTx(
	ctx context.Context,
	tx coredb.Tx,
	entry audit.Entry,
) error {
	if entry.Action == writer.action {
		return errors.New("injected Plan04 audit failure")
	}
	return writer.inner.WriteAuditTx(ctx, tx, entry)
}

func exercisePlan04RollbackInvariants(t *testing.T) {
	t.Helper()
	state := newPlan04LiveState(t, "v2035-plan04-rollback")
	suggestions := plan04Suggestions(t, state)
	target := suggestions[0]

	t.Run("decision", func(t *testing.T) {
		key := "plan04-rollback-decision-" + uuid.NewString()
		store := plan04StoreWithFailingAudit(state, "mapping.suggestion.reviewed")
		_, err := store.Decide(state.ctx, DecisionPersistenceRequest{
			Context: state.request, SuggestionID: target.SuggestionID,
			ExpectedVersion: target.Version, IdempotencyKey: key,
			RequestHash: mappingDigest("plan04-rollback-decision", []byte(key)),
			ReviewState: ReviewStateAccepted, Now: fixedMappingNow(),
		})
		if err == nil {
			t.Fatal("injected decision audit failure committed")
		}
		assertPlan04IdempotencyAndAuditCount(
			t, state, MappingDecisionIdempotencyScope, key,
			"mapping.suggestion.reviewed", target.SuggestionID, 0, 0,
		)
		var reviewState string
		var version int64
		plan04TenantScan(
			t, state,
			`SELECT review_state, version FROM public.mapping_suggestion
			 WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			   AND suggestion_id=$4::uuid`,
			[]any{
				state.request.Scope.TenantID,
				state.request.Scope.StoreID,
				state.request.Scope.OutletID,
				target.SuggestionID,
			},
			&reviewState, &version,
		)
		if reviewState != string(ReviewStateSuggested) || version != target.Version {
			t.Fatalf("decision rollback state/version = %s/%d", reviewState, version)
		}
	})

	reviewAllPlan04Suggestions(t, state)
	t.Run("profile create", func(t *testing.T) {
		key := "plan04-rollback-create-" + uuid.NewString()
		profileID := uuid.NewString()
		store := plan04StoreWithFailingAudit(state, "mapping.profile.created")
		_, err := store.CreateProfile(state.ctx, CreateProfilePersistenceRequest{
			Context: state.request, MappingRunID: state.run.MappingRunID,
			ProfileID: profileID, IdempotencyKey: key,
			RequestHash: mappingDigest("plan04-rollback-create", []byte(key)),
			Now:         fixedMappingNow(),
		})
		if err == nil {
			t.Fatal("injected profile-create audit failure committed")
		}
		assertPlan04IdempotencyAndAuditCount(
			t, state, MappingProfileCreateIdempotencyScope, key,
			"mapping.profile.created", profileID, 0, 0,
		)
		if count := plan04TenantCount(
			t, state,
			`SELECT count(*) FROM public.mapping_profile
			 WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			   AND mapping_profile_id=$4::uuid`,
			state.request.Scope.TenantID,
			state.request.Scope.StoreID,
			state.request.Scope.OutletID,
			profileID,
		); count != 0 {
			t.Fatalf("failed profile create left %d profiles", count)
		}
	})

	profile := createPlan04Profile(
		t, state.ctx, state.store, state.request,
		state.run.MappingRunID, "plan04-rollback-profile-setup-"+uuid.NewString(),
	).Profile
	enablePlan04Activation(t, state.ctx, state.pool, state.fixture)
	t.Run("activate", func(t *testing.T) {
		key := "plan04-rollback-activate-" + uuid.NewString()
		store := plan04StoreWithFailingAudit(state, "mapping.profile.activated")
		_, err := store.ActivateProfile(state.ctx, plan04ProfileMutation(
			state.request, profile.MappingProfileID, profile.StateVersion,
			key, "rollback-activate",
		))
		if err == nil {
			t.Fatal("injected activation audit failure committed")
		}
		assertPlan04IdempotencyAndAuditCount(
			t, state, MappingProfileActivateIdempotencyScope, key,
			"mapping.profile.activated", profile.MappingProfileID, 0, 0,
		)
		assertPlan04ProfileState(t, state, profile.MappingProfileID, ProfileStateApproved, profile.StateVersion)
	})

	activated, err := state.store.ActivateProfile(state.ctx, plan04ProfileMutation(
		state.request, profile.MappingProfileID, profile.StateVersion,
		"plan04-rollback-activate-setup-"+uuid.NewString(), "activate-setup",
	))
	if err != nil {
		t.Fatalf("activate rollback fixture: %v", err)
	}
	t.Run("revoke", func(t *testing.T) {
		key := "plan04-rollback-revoke-" + uuid.NewString()
		store := plan04StoreWithFailingAudit(state, "mapping.profile.revoked")
		_, err := store.RevokeProfile(state.ctx, plan04ProfileMutation(
			state.request, activated.Profile.MappingProfileID,
			activated.Profile.StateVersion, key, "rollback-revoke",
		))
		if err == nil {
			t.Fatal("injected revoke audit failure committed")
		}
		assertPlan04IdempotencyAndAuditCount(
			t, state, MappingProfileRevokeIdempotencyScope, key,
			"mapping.profile.revoked", activated.Profile.MappingProfileID, 0, 0,
		)
		assertPlan04ProfileState(
			t, state, activated.Profile.MappingProfileID,
			ProfileStateActive, activated.Profile.StateVersion,
		)
	})
}

func exercisePlan04ConcurrentInvariants(t *testing.T) {
	t.Helper()
	state := newPlan04LiveState(t, "v2035-plan04-concurrent")
	suggestions := plan04Suggestions(t, state)
	target := suggestions[0]

	decisionKeys := [2]string{
		"plan04-concurrent-decision-a-" + uuid.NewString(),
		"plan04-concurrent-decision-b-" + uuid.NewString(),
	}
	decisionResults := runPlan04Contenders(
		t, state,
		func(ctx context.Context, store *PostgresMappingStore, index int) (DecisionResult, error) {
			return store.Decide(ctx, DecisionPersistenceRequest{
				Context: state.request, SuggestionID: target.SuggestionID,
				ExpectedVersion: target.Version, IdempotencyKey: decisionKeys[index],
				RequestHash: mappingDigest("plan04-concurrent-decision", []byte(decisionKeys[index])),
				ReviewState: ReviewStateAccepted, Now: fixedMappingNow(),
			})
		},
	)
	assertOnePlan04WinnerAndStale(t, decisionResults)
	assertPlan04ActionResidue(
		t, state, "mapping.suggestion.reviewed", target.SuggestionID,
		MappingDecisionIdempotencyScope, decisionKeys[:], 1, 1,
	)

	reviewAllPlan04Suggestions(t, state)
	createKey := "plan04-concurrent-create-" + uuid.NewString()
	createHash := mappingDigest("plan04-concurrent-create", []byte(createKey))
	createResults := runPlan04Contenders(
		t, state,
		func(ctx context.Context, store *PostgresMappingStore, index int) (ProfileMutationResult, error) {
			return store.CreateProfile(ctx, CreateProfilePersistenceRequest{
				Context: state.request, MappingRunID: state.run.MappingRunID,
				ProfileID: uuid.NewString(), IdempotencyKey: createKey,
				RequestHash: createHash, Now: fixedMappingNow(),
			})
		},
	)
	if createResults[0].err != nil || createResults[1].err != nil ||
		createResults[0].value.Profile.MappingProfileID != createResults[1].value.Profile.MappingProfileID ||
		createResults[0].value.Replayed == createResults[1].value.Replayed {
		t.Fatalf("concurrent profile create results = %#v", createResults)
	}
	profile := createResults[0].value.Profile
	if createResults[0].value.Replayed {
		profile = createResults[1].value.Profile
	}
	assertPlan04ActionResidue(
		t, state, "mapping.profile.created", profile.MappingProfileID,
		MappingProfileCreateIdempotencyScope, []string{createKey}, 1, 1,
	)

	enablePlan04Activation(t, state.ctx, state.pool, state.fixture)
	activateKeys := [2]string{
		"plan04-concurrent-activate-a-" + uuid.NewString(),
		"plan04-concurrent-activate-b-" + uuid.NewString(),
	}
	activateResults := runPlan04Contenders(
		t, state,
		func(ctx context.Context, store *PostgresMappingStore, index int) (ProfileMutationResult, error) {
			return store.ActivateProfile(ctx, plan04ProfileMutation(
				state.request, profile.MappingProfileID, profile.StateVersion,
				activateKeys[index], "concurrent-activate-"+string(rune('a'+index)),
			))
		},
	)
	assertOnePlan04WinnerAndStale(t, activateResults)
	assertPlan04ActionResidue(
		t, state, "mapping.profile.activated", profile.MappingProfileID,
		MappingProfileActivateIdempotencyScope, activateKeys[:], 1, 1,
	)
	active := plan04SuccessfulProfileResult(t, activateResults).Profile

	revokeKeys := [2]string{
		"plan04-concurrent-revoke-a-" + uuid.NewString(),
		"plan04-concurrent-revoke-b-" + uuid.NewString(),
	}
	revokeResults := runPlan04Contenders(
		t, state,
		func(ctx context.Context, store *PostgresMappingStore, index int) (ProfileMutationResult, error) {
			return store.RevokeProfile(ctx, plan04ProfileMutation(
				state.request, active.MappingProfileID, active.StateVersion,
				revokeKeys[index], "concurrent-revoke-"+string(rune('a'+index)),
			))
		},
	)
	assertOnePlan04WinnerAndStale(t, revokeResults)
	assertPlan04ActionResidue(
		t, state, "mapping.profile.revoked", active.MappingProfileID,
		MappingProfileRevokeIdempotencyScope, revokeKeys[:], 1, 1,
	)
	assertPlan04CrossTenantRLS(t, state, plan04CrossTenantRows{
		SuggestionID:     target.SuggestionID,
		ProfileID:        active.MappingProfileID,
		IdempotencyScope: MappingProfileCreateIdempotencyScope,
		IdempotencyKey:   createKey,
		AuditAction:      "mapping.profile.created",
		AuditTargetID:    profile.MappingProfileID,
	})
}

type plan04ContenderResult[T any] struct {
	value T
	err   error
}

func runPlan04Contenders[T any](
	t *testing.T,
	state plan04LiveState,
	call func(context.Context, *PostgresMappingStore, int) (T, error),
) [2]plan04ContenderResult[T] {
	t.Helper()
	connections := [2]*pgxpool.Conn{}
	backendPIDs := [2]int32{}
	for index := range connections {
		connection, err := state.pool.Acquire(state.ctx)
		if err != nil {
			t.Fatalf("acquire contender connection %d: %v", index, err)
		}
		connections[index] = connection
		t.Cleanup(connection.Release)
		if err := connection.QueryRow(state.ctx, "SELECT pg_backend_pid()").Scan(&backendPIDs[index]); err != nil {
			t.Fatalf("read contender backend PID %d: %v", index, err)
		}
	}
	if backendPIDs[0] == backendPIDs[1] {
		t.Fatalf("contenders share backend PID %d", backendPIDs[0])
	}

	ready := make(chan struct{}, 2)
	start := make(chan struct{})
	results := make(chan struct {
		index  int
		result plan04ContenderResult[T]
	}, 2)
	var group sync.WaitGroup
	group.Add(2)
	for index := range connections {
		go func() {
			defer group.Done()
			ready <- struct{}{}
			<-start
			callCtx, cancel := context.WithTimeout(state.ctx, 15*time.Second)
			defer cancel()
			store := NewPostgresMappingStore(connections[index], &mappingRecordingEnqueuer{})
			value, err := call(callCtx, store, index)
			results <- struct {
				index  int
				result plan04ContenderResult[T]
			}{index: index, result: plan04ContenderResult[T]{value: value, err: err}}
		}()
	}
	for range 2 {
		select {
		case <-ready:
		case <-state.ctx.Done():
			t.Fatalf("contenders did not reach barrier: %v", state.ctx.Err())
		}
	}
	close(start)
	group.Wait()
	close(results)
	var collected [2]plan04ContenderResult[T]
	for result := range results {
		collected[result.index] = result.result
	}
	return collected
}

func assertOnePlan04WinnerAndStale[T any](
	t *testing.T,
	results [2]plan04ContenderResult[T],
) {
	t.Helper()
	winners, stale := 0, 0
	for _, result := range results {
		switch {
		case result.err == nil:
			winners++
		case errors.Is(result.err, ErrMappingStaleVersion):
			stale++
		default:
			t.Fatalf("unexpected contender error: %v", result.err)
		}
	}
	if winners != 1 || stale != 1 {
		t.Fatalf("contender outcomes winners=%d stale=%d results=%#v", winners, stale, results)
	}
}

func plan04SuccessfulProfileResult(
	t *testing.T,
	results [2]plan04ContenderResult[ProfileMutationResult],
) ProfileMutationResult {
	t.Helper()
	for _, result := range results {
		if result.err == nil {
			return result.value
		}
	}
	t.Fatal("missing successful profile contender")
	return ProfileMutationResult{}
}

func plan04StoreWithFailingAudit(
	state plan04LiveState,
	action string,
) *PostgresMappingStore {
	store := NewPostgresMappingStore(state.pool, &mappingRecordingEnqueuer{})
	store.audit = plan04FailingAuditWriter{
		inner: audit.NewPostgresWriter(state.pool), action: action,
	}
	return store
}

func plan04Suggestions(t *testing.T, state plan04LiveState) []StoredSuggestion {
	t.Helper()
	page, err := state.store.Suggestions(state.ctx, SuggestionPagePersistenceQuery{
		Context: state.request, MappingRunID: state.run.MappingRunID, Limit: 100,
	})
	if err != nil || len(page) == 0 {
		t.Fatalf("list Plan04 suggestions: count=%d err=%v", len(page), err)
	}
	return page
}

func reviewAllPlan04Suggestions(t *testing.T, state plan04LiveState) {
	t.Helper()
	for _, suggestion := range plan04Suggestions(t, state) {
		if suggestion.ReviewState != ReviewStateSuggested {
			continue
		}
		key := "plan04-review-all-" + uuid.NewString()
		if _, err := state.store.Decide(state.ctx, DecisionPersistenceRequest{
			Context: state.request, SuggestionID: suggestion.SuggestionID,
			ExpectedVersion: suggestion.Version, IdempotencyKey: key,
			RequestHash: mappingDigest("plan04-review-all", []byte(key)),
			ReviewState: ReviewStateAccepted, Now: fixedMappingNow(),
		}); err != nil {
			t.Fatalf("review suggestion %s: %v", suggestion.SuggestionID, err)
		}
	}
}

func assertPlan04IdempotencyAndAuditCount(
	t *testing.T,
	state plan04LiveState,
	scope string,
	key string,
	action string,
	targetID string,
	wantIdempotency int,
	wantAudit int,
) {
	t.Helper()
	if count := plan04TenantCount(
		t, state,
		`SELECT count(*) FROM public.idempotency_record
		 WHERE tenant_id=$1::uuid AND scope=$2 AND key=$3`,
		state.request.Scope.TenantID, scope, key,
	); count != wantIdempotency {
		t.Fatalf("idempotency residue %s/%s = %d, want %d", scope, key, count, wantIdempotency)
	}
	if count := plan04TenantCount(
		t, state,
		`SELECT count(*) FROM public.api_audit_log
		 WHERE tenant_id=$1::uuid AND action=$2 AND target_id=$3`,
		state.request.Scope.TenantID, action, targetID,
	); count != wantAudit {
		t.Fatalf("audit residue %s/%s = %d, want %d", action, targetID, count, wantAudit)
	}
}

func assertPlan04ActionResidue(
	t *testing.T,
	state plan04LiveState,
	action string,
	targetID string,
	scope string,
	keys []string,
	wantIdempotency int,
	wantAudit int,
) {
	t.Helper()
	var idempotencyCount int
	for _, key := range keys {
		idempotencyCount += plan04TenantCount(
			t, state,
			`SELECT count(*) FROM public.idempotency_record
			 WHERE tenant_id=$1::uuid AND scope=$2 AND key=$3`,
			state.request.Scope.TenantID, scope, key,
		)
	}
	if idempotencyCount != wantIdempotency {
		t.Fatalf("concurrent idempotency residue %s = %d, want %d", scope, idempotencyCount, wantIdempotency)
	}
	if count := plan04TenantCount(
		t, state,
		`SELECT count(*) FROM public.api_audit_log
		 WHERE tenant_id=$1::uuid AND action=$2 AND target_id=$3`,
		state.request.Scope.TenantID, action, targetID,
	); count != wantAudit {
		t.Fatalf("concurrent audit residue %s/%s = %d, want %d", action, targetID, count, wantAudit)
	}
}

func assertPlan04ProfileState(
	t *testing.T,
	state plan04LiveState,
	profileID string,
	wantState ProfileState,
	wantVersion int64,
) {
	t.Helper()
	var gotState string
	var gotVersion int64
	plan04TenantScan(
		t, state,
		`SELECT state, state_version FROM public.mapping_profile
		 WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
		   AND mapping_profile_id=$4::uuid`,
		[]any{
			state.request.Scope.TenantID,
			state.request.Scope.StoreID,
			state.request.Scope.OutletID,
			profileID,
		},
		&gotState, &gotVersion,
	)
	if gotState != string(wantState) || gotVersion != wantVersion {
		t.Fatalf("profile state/version = %s/%d, want %s/%d", gotState, gotVersion, wantState, wantVersion)
	}
}

type plan04CrossTenantRows struct {
	SuggestionID     string
	ProfileID        string
	IdempotencyScope string
	IdempotencyKey   string
	AuditAction      string
	AuditTargetID    string
}

func assertPlan04CrossTenantRLS(
	t *testing.T,
	state plan04LiveState,
	rows plan04CrossTenantRows,
) {
	t.Helper()
	originalTenantID := state.request.Scope.TenantID
	checks := []struct {
		name  string
		query string
		args  []any
	}{
		{
			name: "suggestion",
			query: `SELECT count(*) FROM public.mapping_suggestion
			 WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			   AND suggestion_id=$4::uuid`,
			args: []any{
				originalTenantID,
				state.request.Scope.StoreID,
				state.request.Scope.OutletID,
				rows.SuggestionID,
			},
		},
		{
			name: "profile",
			query: `SELECT count(*) FROM public.mapping_profile
			 WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			   AND mapping_profile_id=$4::uuid`,
			args: []any{
				originalTenantID,
				state.request.Scope.StoreID,
				state.request.Scope.OutletID,
				rows.ProfileID,
			},
		},
		{
			name: "idempotency",
			query: `SELECT count(*) FROM public.idempotency_record
			 WHERE tenant_id=$1::uuid AND scope=$2 AND key=$3`,
			args: []any{originalTenantID, rows.IdempotencyScope, rows.IdempotencyKey},
		},
		{
			name: "audit",
			query: `SELECT count(*) FROM public.api_audit_log
			 WHERE tenant_id=$1::uuid AND action=$2 AND target_id=$3`,
			args: []any{originalTenantID, rows.AuditAction, rows.AuditTargetID},
		},
	}
	for _, check := range checks {
		if count := plan04TenantCount(t, state, check.query, check.args...); count != 1 {
			t.Fatalf("original-tenant %s positive control count=%d, want 1", check.name, count)
		}
	}

	hostile := state
	hostile.request.Scope.TenantID = uuid.NewString()
	hostile.request.RequestID = uuid.NewString()
	for _, check := range checks {
		if count := plan04TenantCount(
			t, hostile, check.query, check.args...,
		); count != 0 {
			t.Fatalf(
				"hostile tenant exposed %d original-tenant %s rows",
				count,
				check.name,
			)
		}
	}
}

func plan04TenantCount(
	t *testing.T,
	state plan04LiveState,
	query string,
	args ...any,
) int {
	t.Helper()
	var count int
	plan04TenantScan(t, state, query, args, &count)
	return count
}

func plan04TenantScan(
	t *testing.T,
	state plan04LiveState,
	query string,
	args []any,
	destinations ...any,
) {
	t.Helper()
	err := coredb.WithTenant(
		state.ctx,
		state.pool,
		coredb.TenantContext{
			TenantID: state.request.Scope.TenantID,
			ActorID:  state.request.ActorID, RequestID: uuid.NewString(),
		},
		func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, query, args...).Scan(destinations...)
		},
	)
	if err != nil {
		t.Fatalf("query Plan04 tenant residue: %v", err)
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
