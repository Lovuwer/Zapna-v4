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

type recordingPolicyRepository struct {
	repository
	lastError error
}

func (repository *recordingPolicyRepository) ConfigurePolicy(
	ctx context.Context,
	tx db.Tx,
	command ConfigurePolicyPersistenceCommand,
) (PolicySnapshot, error) {
	var result PolicySnapshot
	err := tx.QueryRow(ctx, `
		SELECT store_id::text, outlet_id::text, version,
		       center_latitude_e7, center_longitude_e7,
		       delivery_radius_meters
		FROM public.v2_014_configure_outlet_delivery_policy(
		  $1::uuid, $2::uuid, $3, $4, $5, $6
		)
	`, command.Authorization.TenantID, command.Authorization.ActorID,
		command.Command.ExpectedVersion, command.Command.CenterLatitudeE7,
		command.Command.CenterLongitudeE7, command.Command.DeliveryRadiusMeters,
	).Scan(
		&result.StoreID, &result.OutletID, &result.Version,
		&result.CenterLatitudeE7, &result.CenterLongitudeE7,
		&result.DeliveryRadiusMeters,
	)
	repository.lastError = err
	return result, err
}

type recordingPolicyIdempotencyStore struct {
	idempotencyStore
	lastError error
}

func (store *recordingPolicyIdempotencyStore) BeginTx(
	ctx context.Context,
	tx db.Tx,
	record idempotency.Record,
) (idempotency.BeginResult, error) {
	result, err := store.idempotencyStore.BeginTx(ctx, tx, record)
	store.lastError = err
	return result, err
}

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

	idempotencyStore := &recordingPolicyIdempotencyStore{
		idempotencyStore: idempotency.NewPostgresStore(pool),
	}
	repository := &recordingPolicyRepository{repository: NewPostgresRepository()}
	service := NewService(pool, idempotencyStore, audit.NewPostgresWriter(pool), repository)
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
		t.Fatalf(
			"configure first policy: %v (idempotency: %v; repository: %v)",
			err,
			idempotencyStore.lastError,
			repository.lastError,
		)
	}
	if first.Replayed || first.StoreID != serviceabilityIntegrationStore ||
		first.OutletID != serviceabilityIntegrationOutlet || first.Version != 1 {
		t.Fatalf("first policy = %#v", first)
	}
	readAuthorization := authorization
	readAuthorization.Capability = readPolicyCapability
	read, err := service.ReadPolicy(
		ctx,
		readAuthorization,
		"68888888-8888-4888-8888-888888888888",
	)
	if err != nil {
		t.Fatalf("read configured policy: %v", err)
	}
	if read != first {
		t.Fatalf("read policy = %#v, want %#v", read, first)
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

func TestPostgresStoreSettingsPersistAndReadBackTheSameServerScope(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"v2013-phase1-store-settings",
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

	service := NewStoreSettingsService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		NewPostgresStoreSettingsRepository(),
	)
	readAuthorization := Authorization{
		TenantID: serviceabilityIntegrationTenant, ActorID: serviceabilityIntegrationOwner,
		ActorType: "tenant_member", Capability: readStoreSettingsCapability,
	}
	initial, err := service.Read(
		ctx, readAuthorization, "69999999-9999-4999-8999-999999999999",
	)
	if err != nil {
		t.Fatalf("read initial settings: %v", err)
	}
	if initial.Configured || initial.Version != 0 ||
		initial.StoreID != serviceabilityIntegrationStore ||
		initial.OutletID != serviceabilityIntegrationOutlet {
		t.Fatalf("initial settings = %#v", initial)
	}

	command := validStoreSettingsCommand()
	command.RequestID = "6aaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	updated, err := service.Update(ctx, Authorization{
		TenantID: serviceabilityIntegrationTenant, ActorID: serviceabilityIntegrationOwner,
		ActorType: "tenant_member", Capability: updateStoreSettingsCapability,
	}, command)
	if err != nil {
		t.Fatalf("update settings: %v", err)
	}
	if !updated.Configured || updated.Version != 1 ||
		updated.StoreID != serviceabilityIntegrationStore ||
		updated.OutletID != serviceabilityIntegrationOutlet {
		t.Fatalf("updated settings = %#v", updated)
	}

	readback, err := service.Read(
		ctx, readAuthorization, "6bbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
	)
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if readback != updated {
		t.Fatalf("readback = %#v, want %#v", readback, updated)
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
