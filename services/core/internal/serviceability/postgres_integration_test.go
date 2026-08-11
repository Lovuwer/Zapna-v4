//go:build integration

package serviceability

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

const (
	serviceabilityIntegrationTenant = "61111111-1111-4111-8111-111111111111"
	serviceabilityIntegrationStore  = "62222222-2222-4222-8222-222222222222"
	serviceabilityIntegrationOutlet = "63333333-3333-4333-8333-333333333333"
	serviceabilityIntegrationOwner  = "64444444-4444-4444-8444-444444444444"
)

func TestPostgresPolicyConfigurationDerivesSoleOutletVersionsAndReplays(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"v2014-serviceability-policy",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cleanupErr := cleanup(context.Background()); cleanupErr != nil {
			t.Errorf("cleanup: %v", cleanupErr)
		}
	}()
	seedServiceabilityScope(t, ctx, pool)

	service := NewService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		NewPostgresRepository(),
	)
	authorization := Authorization{
		TenantID:   serviceabilityIntegrationTenant,
		ActorID:    serviceabilityIntegrationOwner,
		ActorType:  "tenant_member",
		Capability: configurePolicyCapability,
	}
	command := ConfigurePolicyCommand{
		ExpectedVersion: 0, CenterLatitudeE7: 95940000,
		CenterLongitudeE7: 765238000, DeliveryRadiusMeters: 5000,
		IdempotencyKey: "serviceability-policy-integration-0001",
		RequestID:      "65555555-5555-4555-8555-555555555555",
	}
	first, err := service.ConfigurePolicy(ctx, authorization, command)
	if err != nil {
		t.Fatalf("configure first policy: %v", err)
	}
	if first.Replayed || first.StoreID != serviceabilityIntegrationStore ||
		first.OutletID != serviceabilityIntegrationOutlet || first.Version != 1 {
		t.Fatalf("first policy = %#v", first)
	}

	command.RequestID = "66666666-6666-4666-8666-666666666666"
	replay, err := service.ConfigurePolicy(ctx, authorization, command)
	if err != nil {
		t.Fatalf("replay policy: %v", err)
	}
	if !replay.Replayed || replay != (PolicySnapshot{
		StoreID: serviceabilityIntegrationStore, OutletID: serviceabilityIntegrationOutlet,
		Version: 1, CenterLatitudeE7: 95940000, CenterLongitudeE7: 765238000,
		DeliveryRadiusMeters: 5000, Replayed: true,
	}) {
		t.Fatalf("replay policy = %#v", replay)
	}

	conflict := command
	conflict.RequestID = "67777777-7777-4777-8777-777777777777"
	conflict.IdempotencyKey = "serviceability-policy-integration-0002"
	conflict.CenterLatitudeE7++
	if _, err := service.ConfigurePolicy(ctx, authorization, conflict); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale version error = %v", err)
	}
}

func seedServiceabilityScope(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  serviceabilityIntegrationTenant,
		RequestID: "68888888-8888-4888-8888-888888888888",
		ActorID:   serviceabilityIntegrationOwner,
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.store (tenant_id, store_id, name, status)
			VALUES ($1::uuid, $2::uuid, 'Serviceability Pilot', 'active')
		`, serviceabilityIntegrationTenant, serviceabilityIntegrationStore); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO public.outlet (tenant_id, store_id, outlet_id, name, status)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'Serviceability Outlet', 'active')
		`, serviceabilityIntegrationTenant, serviceabilityIntegrationStore, serviceabilityIntegrationOutlet)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
