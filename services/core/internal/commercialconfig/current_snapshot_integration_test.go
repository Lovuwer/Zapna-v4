//go:build integration

package commercialconfig

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
)

func TestCurrentSnapshotIntegration(t *testing.T) {
	ctx, pool := openCommercialIntegrationFixture(t, "v2039-current-snapshot")
	assertCommercialTargetRuntimeAuthority(t, ctx, pool)
	configured := newCommercialIntegrationScope()
	unconfigured := newCommercialIntegrationScope()
	otherTenant := tenantscope.Scope{
		TenantID: uuid.NewString(), StoreID: configured.StoreID, OutletID: configured.OutletID,
	}
	seedCommercialRevisionScope(t, ctx, pool, integrationRevisionScope(configured))
	seedCommercialRevisionScope(t, ctx, pool, integrationRevisionScope(unconfigured))
	seedCommercialRevisionScope(t, ctx, pool, integrationRevisionScope(otherTenant))
	configuredFacts := Facts{
		Scope: configured, Version: 4,
		MinimumOrderSubtotalPaise: 12_000, DeliveryFeePaise: 500,
		FreeDeliverySubtotalThresholdPaise: 20_000,
	}
	insertCommercialIntegrationFacts(t, ctx, pool, configuredFacts)
	query := integrationReadQuery(configured)

	t.Run("configured", func(t *testing.T) {
		got, err := NewPostgresCurrentSnapshotReader(pool).ReadCurrentSnapshot(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		want := CurrentSnapshot{OutletExists: true, Configured: true, Facts: configuredFacts}
		if got != want {
			t.Fatalf("snapshot = %#v, want %#v", got, want)
		}
	})

	t.Run("existing_without_revision", func(t *testing.T) {
		query := integrationReadQuery(unconfigured)
		got, err := NewPostgresCurrentSnapshotReader(pool).ReadCurrentSnapshot(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		if got != (CurrentSnapshot{OutletExists: true}) {
			t.Fatalf("snapshot = %#v, want existing unconfigured outlet", got)
		}
	})

	t.Run("absent_outlet_is_hidden", func(t *testing.T) {
		missing := configured
		missing.OutletID = uuid.NewString()
		got, err := NewPostgresCurrentSnapshotReader(pool).ReadCurrentSnapshot(ctx, integrationReadQuery(missing))
		if err != nil {
			t.Fatal(err)
		}
		if got != (CurrentSnapshot{}) {
			t.Fatalf("snapshot = %#v, want zero absent snapshot", got)
		}
	})

	t.Run("same_store_and_outlet_other_tenant_is_hidden", func(t *testing.T) {
		query := integrationReadQuery(otherTenant)
		query.RequestID = uuid.NewString()
		err := withCommercialTenant(ctx, pool, configured.TenantID, func(ctx context.Context, tx db.Tx) error {
			got, err := NewTransactionCurrentSnapshotReader(tx).ReadCurrentSnapshot(ctx, query)
			if err != nil {
				return err
			}
			if got != (CurrentSnapshot{}) {
				t.Fatalf("snapshot = %#v, want zero cross-tenant snapshot", got)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("cancellation_is_safe", func(t *testing.T) {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		_, err := NewPostgresCurrentSnapshotReader(pool).ReadCurrentSnapshot(cancelled, query)
		if !errors.Is(err, ErrCurrentRead) || !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want safe cancellation", err)
		}
	})

	t.Run("concurrent_read_and_activation_revision", func(t *testing.T) {
		activationScope := newCommercialIntegrationScope()
		seedCommercialRevisionScope(t, ctx, pool, integrationRevisionScope(activationScope))
		insertCommercialIntegrationFacts(t, ctx, pool, Facts{
			Scope: activationScope, Version: 1, MinimumOrderSubtotalPaise: 1_000,
			DeliveryFeePaise: 0, FreeDeliverySubtotalThresholdPaise: 1_000,
		})
		query := integrationReadQuery(activationScope)
		start := make(chan struct{})
		var wg sync.WaitGroup
		var readErr, activationErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			_, readErr = NewPostgresCurrentSnapshotReader(pool).ReadCurrentSnapshot(ctx, query)
		}()
		go func() {
			defer wg.Done()
			<-start
			activationErr = insertCommercialRevision(
				ctx, pool, integrationRevisionScope(activationScope), 2, 2_000, 100, 3_000,
				"v2-039-concurrent-activation",
			)
		}()
		close(start)
		wg.Wait()
		if readErr != nil {
			t.Fatalf("concurrent snapshot read: %v", readErr)
		}
		if activationErr != nil {
			t.Fatalf("concurrent activation: %v", activationErr)
		}
	})

	t.Run("deadline_is_safe", func(t *testing.T) {
		deadline, cancel := context.WithTimeout(ctx, time.Nanosecond)
		defer cancel()
		_, err := NewPostgresCurrentSnapshotReader(pool).ReadCurrentSnapshot(deadline, query)
		if err != nil && !errors.Is(err, ErrCurrentRead) {
			t.Fatalf("error = %v, want safe timeout or completed read", err)
		}
	})

	t.Run("database_failure_is_safe", func(t *testing.T) {
		pool.Close()
		_, err := NewPostgresCurrentSnapshotReader(pool).ReadCurrentSnapshot(ctx, query)
		if !errors.Is(err, ErrCurrentRead) {
			t.Fatalf("error = %v, want safe database failure", err)
		}
	})
}
