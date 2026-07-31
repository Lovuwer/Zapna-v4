//go:build integration

package commercialconfig

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/tenantscope"
)

func TestActivationIntegration(t *testing.T) {
	ctx, pool := openCommercialIntegrationFixture(t, "v2039-activation")
	scope := newCommercialIntegrationScope()
	seedCommercialRevisionScope(t, ctx, pool, integrationRevisionScope(scope))
	service := NewActivationService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
	)

	t.Run("first_append_replay_and_next_version", func(t *testing.T) {
		firstCommand := integrationActivationCommand(scope, 0, "v2039-activation-first-key")
		firstAuthorization := activationTestAuthorization(t, scope, 0, true)
		first, err := service.Activate(ctx, firstAuthorization, firstCommand)
		if err != nil {
			t.Fatal(err)
		}
		if first.Facts.Version != 1 || first.Replayed || first.Status != 200 {
			t.Fatalf("first result = %#v, want fresh version 1", first)
		}
		if count := countActivationRevisions(t, ctx, pool, scope); count != 1 {
			t.Fatalf("revision count = %d, want 1", count)
		}

		replayCommand := firstCommand
		replayCommand.RequestID = uuid.NewString()
		replayed, err := service.Activate(
			ctx,
			activationTestAuthorization(t, scope, 0, true),
			replayCommand,
		)
		if err != nil {
			t.Fatal(err)
		}
		if !replayed.Replayed ||
			replayed.Status != first.Status ||
			!bytes.Equal(replayed.Body, first.Body) ||
			replayed.Facts != first.Facts {
			t.Fatalf("replay = %#v, want byte-identical stored first response", replayed)
		}
		if count := countActivationRevisions(t, ctx, pool, scope); count != 1 {
			t.Fatalf("replay revision count = %d, want 1", count)
		}

		secondCommand := integrationActivationCommand(scope, 1, "v2039-activation-second-key")
		second, err := service.Activate(
			ctx,
			activationTestAuthorization(t, scope, 1, true),
			secondCommand,
		)
		if err != nil {
			t.Fatal(err)
		}
		if second.Facts.Version != 2 || countActivationRevisions(t, ctx, pool, scope) != 2 {
			t.Fatalf("second result = %#v, want exactly version 2", second)
		}
	})

	t.Run("stale_and_concurrent_claimants_create_no_extra_row", func(t *testing.T) {
		stale := integrationActivationCommand(scope, 0, "v2039-activation-stale-key")
		if _, err := service.Activate(ctx, activationTestAuthorization(t, scope, 0, true), stale); err == nil {
			t.Fatal("stale activation returned nil error")
		}
		if count := countActivationRevisions(t, ctx, pool, scope); count != 2 {
			t.Fatalf("stale revision count = %d, want 2", count)
		}

		start := make(chan struct{})
		results := make(chan error, 2)
		commands := []ActivationCommand{
			integrationActivationCommand(scope, 2, "v2039-activation-concurrent-key-a"),
			integrationActivationCommand(scope, 2, "v2039-activation-concurrent-key-b"),
		}
		authorizations := []authstepup.ProtectedResourceRouteAuthorization{
			activationTestAuthorization(t, scope, 2, true),
			activationTestAuthorization(t, scope, 2, true),
		}
		var ready sync.WaitGroup
		ready.Add(2)
		for index := 0; index < 2; index++ {
			index := index
			go func() {
				ready.Done()
				<-start
				bounded, cancel := context.WithTimeout(ctx, 10*time.Second)
				defer cancel()
				_, err := service.Activate(bounded, authorizations[index], commands[index])
				results <- err
			}()
		}
		ready.Wait()
		close(start)
		var succeeded, failed int
		for index := 0; index < 2; index++ {
			if err := <-results; err == nil {
				succeeded++
			} else {
				failed++
			}
		}
		if succeeded != 1 || failed != 1 {
			t.Fatalf("concurrent success/failure = %d/%d, want 1/1", succeeded, failed)
		}
		if count := countActivationRevisions(t, ctx, pool, scope); count != 3 {
			t.Fatalf("concurrent revision count = %d, want 3", count)
		}
	})

	t.Run("audit_and_completion_failure_rollback_revision", func(t *testing.T) {
		before := countActivationRevisions(t, ctx, pool, scope)
		failingAudit := NewActivationService(
			pool,
			idempotency.NewPostgresStore(pool),
			activationIntegrationFailingAudit{},
		)
		auditCommand := integrationActivationCommand(scope, uint64(before), "v2039-activation-audit-failure-key")
		if _, err := failingAudit.Activate(
			ctx,
			activationTestAuthorization(t, scope, uint64(before), true),
			auditCommand,
		); err == nil {
			t.Fatal("audit failure returned nil error")
		}
		if count := countActivationRevisions(t, ctx, pool, scope); count != before {
			t.Fatalf("audit failure revision count changed from %d", before)
		}

		delegate := idempotency.NewPostgresStore(pool)
		failingCompletion := &ActivationService{
			database:         pool,
			idempotencyStore: activationIntegrationFailingCompletion{delegate: delegate},
			auditWriter:      audit.NewPostgresWriter(pool),
		}
		completionCommand := integrationActivationCommand(scope, uint64(before), "v2039-activation-completion-failure-key")
		if _, err := failingCompletion.Activate(
			ctx,
			activationTestAuthorization(t, scope, uint64(before), true),
			completionCommand,
		); err == nil {
			t.Fatal("completion failure returned nil error")
		}
		if count := countActivationRevisions(t, ctx, pool, scope); count != before {
			t.Fatalf("completion failure revision count changed from %d", before)
		}
	})

	t.Run("same_store_and_outlet_ids_remain_tenant_isolated", func(t *testing.T) {
		other := tenantscope.Scope{
			TenantID: uuid.NewString(),
			StoreID:  scope.StoreID,
			OutletID: scope.OutletID,
		}
		seedCommercialRevisionScope(t, ctx, pool, integrationRevisionScope(other))
		command := integrationActivationCommand(other, 0, "v2039-activation-other-tenant-key")
		if _, err := service.Activate(ctx, activationTestAuthorization(t, other, 0, true), command); err != nil {
			t.Fatal(err)
		}
		if countActivationRevisions(t, ctx, pool, other) != 1 {
			t.Fatal("other tenant did not receive its own first revision")
		}
		if countActivationRevisions(t, ctx, pool, scope) != 3 {
			t.Fatal("other tenant activation changed original tenant revisions")
		}
	})

	t.Run("cancelled_context_fails_without_insert", func(t *testing.T) {
		before := countActivationRevisions(t, ctx, pool, scope)
		command := integrationActivationCommand(scope, uint64(before), "v2039-activation-cancelled-key")
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := service.Activate(
			cancelled,
			activationTestAuthorization(t, scope, uint64(before), true),
			command,
		); err == nil {
			t.Fatal("cancelled activation returned nil error")
		}
		if countActivationRevisions(t, ctx, pool, scope) != before {
			t.Fatal("cancelled activation inserted a revision")
		}
	})
}

func integrationActivationCommand(scope tenantscope.Scope, expectedVersion uint64, key string) ActivationCommand {
	return ActivationCommand{
		Scope: scope, ExpectedVersion: expectedVersion,
		MinimumOrderSubtotalPaise: 10000, DeliveryFeePaise: 500,
		FreeDeliverySubtotalThresholdPaise: 20000,
		IdempotencyKey:                     key, RequestID: uuid.NewString(),
	}
}

func countActivationRevisions(
	t *testing.T,
	ctx context.Context,
	database db.Beginner,
	scope tenantscope.Scope,
) int {
	t.Helper()
	count := -1
	err := db.WithTenant(ctx, database, db.TenantContext{
		TenantID: scope.TenantID, RequestID: uuid.NewString(), ActorID: activationTestActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.commerce_configuration_revision
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
		`, scope.TenantID, scope.StoreID, scope.OutletID).Scan(&count)
	})
	if err != nil {
		t.Fatal(err)
	}
	return count
}

type activationIntegrationFailingAudit struct{}

func (activationIntegrationFailingAudit) WriteAuditTx(context.Context, db.Tx, audit.Entry) error {
	return errors.New("forced activation audit failure")
}

type activationIntegrationFailingCompletion struct {
	delegate *idempotency.PostgresStore
}

func (store activationIntegrationFailingCompletion) BeginTx(
	ctx context.Context,
	tx db.Tx,
	record idempotency.Record,
) (idempotency.BeginResult, error) {
	return store.delegate.BeginTx(ctx, tx, record)
}

func (store activationIntegrationFailingCompletion) LoadStoredReplayTx(
	ctx context.Context,
	tx db.Tx,
	tenantID string,
	scope string,
	key string,
	requestHash string,
) (idempotency.Record, error) {
	return store.delegate.LoadStoredReplayTx(ctx, tx, tenantID, scope, key, requestHash)
}

func (activationIntegrationFailingCompletion) CompleteStoredResponseTx(
	context.Context,
	db.Tx,
	idempotency.StoredResponseCompletion,
) error {
	return errors.New("forced activation completion failure")
}
