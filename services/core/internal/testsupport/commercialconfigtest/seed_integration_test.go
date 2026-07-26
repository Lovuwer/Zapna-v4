//go:build integration

package commercialconfigtest

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/commercialconfig"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/tenantscope"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestSeedRevisionIntegration(t *testing.T) {
	ctx, pool := openSeedRevisionFixture(t)
	scope := tenantscope.Scope{
		TenantID: uuid.NewString(),
		StoreID:  uuid.NewString(),
		OutletID: uuid.NewString(),
	}
	seedRevisionParents(t, ctx, pool, scope)
	facts := commercialconfig.Facts{
		Scope:                              scope,
		Version:                            7,
		MinimumOrderSubtotalPaise:          15_000,
		DeliveryFeePaise:                   750,
		FreeDeliverySubtotalThresholdPaise: 25_000,
	}

	t.Run("rejects invalid facts before database access", func(t *testing.T) {
		invalid := facts
		invalid.Version = 0
		err := SeedRevision(ctx, nil, invalid)
		if !errors.Is(err, commercialconfig.ErrInvalidVersion) {
			t.Fatalf("SeedRevision() error = %v, want %v", err, commercialconfig.ErrInvalidVersion)
		}
	})

	t.Run("uses the commercial lock and inserts one exact revision", func(t *testing.T) {
		assertSeedRevisionUsesCommercialLock(t, ctx, pool, facts)
		assertSeededRevision(t, ctx, pool, facts)
	})

	t.Run("rejects a duplicate revision", func(t *testing.T) {
		assertPostgresState(t, SeedRevision(ctx, pool, facts), "23505")
		assertSeededRevision(t, ctx, pool, facts)
	})

	t.Run("rejects a cross-tenant parent attempt", func(t *testing.T) {
		crossTenant := facts
		crossTenant.Scope.TenantID = uuid.NewString()
		crossTenant.Version++
		assertPostgresState(t, SeedRevision(ctx, pool, crossTenant), "23503")
	})
}

func openSeedRevisionFixture(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") != "1" {
		t.Fatal("ZAPNA_REQUIRE_INTEGRATION_DB=1 is required")
	}
	if strings.TrimSpace(os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL")) == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(ctx, migrationDirectory, "v2039-seeder")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean up commercial seeder fixture: %v", err)
		}
	})
	return ctx, pool
}

func seedRevisionParents(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	scope tenantscope.Scope,
) {
	t.Helper()
	err := db.WithTenant(ctx, pool, seedTenantContext(scope.TenantID), func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.store (tenant_id, store_id, name, status)
			VALUES ($1::uuid, $2::uuid, 'V2-039 seeder store', 'active')
		`, scope.TenantID, scope.StoreID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO public.outlet (tenant_id, store_id, outlet_id, name, status)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'V2-039 seeder outlet', 'active')
		`, scope.TenantID, scope.StoreID, scope.OutletID)
		return err
	})
	if err != nil {
		t.Fatalf("seed revision parents: %v", err)
	}
}

func assertSeedRevisionUsesCommercialLock(
	t *testing.T,
	parent context.Context,
	pool *pgxpool.Pool,
	facts commercialconfig.Facts,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()

	holderPID := make(chan int32, 1)
	holderAcquired := make(chan struct{})
	holderRelease := make(chan struct{}, 1)
	holderDone := make(chan error, 1)
	go func() {
		holderDone <- db.WithTenant(
			ctx,
			pool,
			seedTenantContext(facts.Scope.TenantID),
			func(ctx context.Context, tx db.Tx) error {
				var pid int32
				if err := tx.QueryRow(ctx, `SELECT pg_catalog.pg_backend_pid()`).Scan(&pid); err != nil {
					return err
				}
				holderPID <- pid
				if err := commercialconfig.LockScope(ctx, tx, facts.Scope); err != nil {
					return err
				}
				close(holderAcquired)
				select {
				case <-holderRelease:
					return nil
				case <-ctx.Done():
					return ctx.Err()
				}
			},
		)
	}()
	released := false
	defer func() {
		if !released {
			holderRelease <- struct{}{}
		}
	}()

	pid := receiveSeedSignal(t, ctx, holderPID, "holder backend PID")
	receiveSeedSignal(t, ctx, holderAcquired, "holder commercial lock")

	seedStarted := make(chan struct{})
	seedDone := make(chan error, 1)
	go func() {
		close(seedStarted)
		seedDone <- SeedRevision(ctx, pool, facts)
	}()
	receiveSeedSignal(t, ctx, seedStarted, "seeder start")
	waitForSeedRevisionWaiter(t, ctx, pool, pid)
	select {
	case err := <-seedDone:
		t.Fatalf("SeedRevision() completed before the holder transaction ended: %v", err)
	default:
	}

	holderRelease <- struct{}{}
	released = true
	if err := receiveSeedSignal(t, ctx, holderDone, "holder completion"); err != nil {
		t.Fatalf("holder transaction: %v", err)
	}
	if err := receiveSeedSignal(t, ctx, seedDone, "seeder completion"); err != nil {
		t.Fatalf("SeedRevision(): %v", err)
	}
}

func waitForSeedRevisionWaiter(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	holderPID int32,
) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiting bool
		err := pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM pg_catalog.pg_locks AS waiter
				JOIN pg_catalog.pg_locks AS holder
				  ON holder.locktype = waiter.locktype
				 AND holder.database IS NOT DISTINCT FROM waiter.database
				 AND holder.classid IS NOT DISTINCT FROM waiter.classid
				 AND holder.objid IS NOT DISTINCT FROM waiter.objid
				 AND holder.objsubid IS NOT DISTINCT FROM waiter.objsubid
				WHERE holder.pid = $1
				  AND waiter.pid <> holder.pid
				  AND waiter.locktype = 'advisory'
				  AND holder.granted
				  AND NOT waiter.granted
			)
		`, holderPID).Scan(&waiting)
		if err != nil {
			t.Fatalf("inspect seeder advisory waiter: %v", err)
		}
		if waiting {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("seeder advisory waiter was not observed: %v", ctx.Err())
		case <-ticker.C:
		}
	}
}

func assertSeededRevision(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	want commercialconfig.Facts,
) {
	t.Helper()
	var count int
	var got commercialconfig.Facts
	var actor string
	err := db.WithTenant(ctx, pool, seedTenantContext(want.Scope.TenantID), func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*) OVER (),
				tenant_id::text,
				store_id::text,
				outlet_id::text,
				version,
				minimum_order_subtotal_paise,
				delivery_fee_paise,
				free_delivery_subtotal_threshold_paise,
				created_by_actor_id
			FROM public.commerce_configuration_revision
			WHERE tenant_id = $1::uuid
			  AND store_id = $2::uuid
			  AND outlet_id = $3::uuid
			ORDER BY version DESC
			LIMIT 1
		`, want.Scope.TenantID, want.Scope.StoreID, want.Scope.OutletID).Scan(
			&count,
			&got.Scope.TenantID,
			&got.Scope.StoreID,
			&got.Scope.OutletID,
			&got.Version,
			&got.MinimumOrderSubtotalPaise,
			&got.DeliveryFeePaise,
			&got.FreeDeliverySubtotalThresholdPaise,
			&actor,
		)
	})
	if err != nil {
		t.Fatalf("read seeded revision: %v", err)
	}
	if count != 1 || got != want || actor != "v2-039-commercialconfigtest" {
		t.Fatalf("seeded count=%d facts=%#v actor=%q, want count=1 facts=%#v actor=%q",
			count, got, actor, want, "v2-039-commercialconfigtest")
	}
}

func seedTenantContext(tenantID string) db.TenantContext {
	return db.TenantContext{
		TenantID:  tenantID,
		RequestID: uuid.NewString(),
		ActorID:   "v2-039-commercialconfigtest",
	}
}

func assertPostgresState(t *testing.T, err error, want string) {
	t.Helper()
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		t.Fatalf("error = %v, want PostgreSQL SQLSTATE %s", err, want)
	}
	if postgresError.Code != want {
		t.Fatalf("SQLSTATE = %s (%v), want %s", postgresError.Code, err, want)
	}
}

func receiveSeedSignal[T any](
	t *testing.T,
	ctx context.Context,
	channel <-chan T,
	label string,
) T {
	t.Helper()
	select {
	case value := <-channel:
		return value
	case <-ctx.Done():
		t.Fatalf("wait for %s: %v", label, ctx.Err())
		var zero T
		return zero
	}
}
