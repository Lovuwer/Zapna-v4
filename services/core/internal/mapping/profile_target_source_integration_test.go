package mapping

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/tenantscope"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestMappingProfileTargetSourceResolvesChallengeScopeFromTenant(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"v2035-profile-target-challenge",
	)
	if err != nil {
		t.Fatalf("allocate V2-035 mapping-profile target database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean V2-035 mapping-profile target database: %v", err)
		}
	})

	fixture := seedV2035MappingFixture(t, ctx, pool)
	store := NewPostgresMappingStore(pool, &mappingRecordingEnqueuer{})
	run := createPlan04ReviewReadyRun(t, ctx, store, fixture)
	reviewAllPlan04Suggestions(t, plan04LiveState{
		ctx:     ctx,
		pool:    pool,
		store:   store,
		fixture: fixture,
		run:     run,
		request: RequestContext{
			Scope: fixture.scope, ActorID: fixture.actorID, RequestID: uuid.NewString(),
		},
	})
	profile := createPlan04Profile(
		t,
		ctx,
		store,
		RequestContext{
			Scope: fixture.scope, ActorID: fixture.actorID, RequestID: uuid.NewString(),
		},
		run.MappingRunID,
		"profile-target-challenge",
	).Profile

	targetContext := authstepup.ContextWithTargetLookup(ctx, authstepup.TargetLookupContext{
		RequestID:          uuid.NewString(),
		ActorID:            fixture.actorID,
		ActorType:          authstepup.ActorTypeTenantMember,
		TenantID:           fixture.scope.TenantID,
		CandidateTenantIDs: []string{fixture.scope.TenantID},
	})
	target, err := NewMappingProfileTargetSource(store).LoadStepUpResourceTarget(
		targetContext,
		MappingProfileTargetType,
		profile.MappingProfileID,
	)
	if err != nil {
		t.Fatalf("resolve mapping-profile challenge target: %v", err)
	}
	if !target.Exists ||
		target.TargetID != profile.MappingProfileID ||
		target.TenantID != fixture.scope.TenantID ||
		target.Scope != tenantscope.Scope(fixture.scope) ||
		target.AuthoritativeVersion == nil ||
		*target.AuthoritativeVersion != uint64(profile.StateVersion) {
		t.Fatalf("mapping-profile challenge target = %#v", target)
	}

	wrongTenantID := uuid.NewString()
	wrongTenantContext := authstepup.ContextWithTargetLookup(ctx, authstepup.TargetLookupContext{
		RequestID:          uuid.NewString(),
		ActorID:            fixture.actorID,
		ActorType:          authstepup.ActorTypeTenantMember,
		TenantID:           wrongTenantID,
		CandidateTenantIDs: []string{wrongTenantID},
	})
	wrongTenantTarget, err := NewMappingProfileTargetSource(store).LoadStepUpResourceTarget(
		wrongTenantContext,
		MappingProfileTargetType,
		profile.MappingProfileID,
	)
	if err != nil {
		t.Fatalf("resolve cross-tenant mapping-profile challenge target: %v", err)
	}
	if wrongTenantTarget.Exists {
		t.Fatalf("cross-tenant mapping-profile target leaked: %#v", wrongTenantTarget)
	}
}
