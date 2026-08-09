//go:build integration

package orderroot

import (
	"context"
	"crypto/sha256"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
)

func TestForcedRLS(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	defer pool.Close()
	ctx := context.Background()

	var currentUser string
	var superuser, bypassRLS bool
	if err := pool.QueryRow(ctx, `
		SELECT current_user,rolsuper,rolbypassrls FROM pg_roles WHERE rolname=current_user
	`).Scan(&currentUser, &superuser, &bypassRLS); err != nil {
		t.Fatalf("inspect runtime role: %v", err)
	}
	if superuser || bypassRLS {
		t.Fatalf("runtime role %s superuser=%t bypassrls=%t", currentUser, superuser, bypassRLS)
	}

	for _, table := range orderRootTables {
		var enabled, forced, ownerIsRuntime bool
		var policyCount int
		if err := pool.QueryRow(ctx, `
			SELECT c.relrowsecurity,c.relforcerowsecurity,c.relowner=(SELECT oid FROM pg_roles WHERE rolname=current_user),
			       (SELECT count(*) FROM pg_policy WHERE polrelid=c.oid AND polname=$1||'_tenant_isolation')
			FROM pg_class AS c WHERE c.oid=$1::regclass
		`, table).Scan(&enabled, &forced, &ownerIsRuntime, &policyCount); err != nil {
			t.Fatalf("inspect RLS metadata for %s: %v", table, err)
		}
		if !enabled || !forced || ownerIsRuntime || policyCount != 1 {
			t.Errorf("%s enabled=%t forced=%t runtime_owner=%t policies=%d", table, enabled, forced, ownerIsRuntime, policyCount)
		}
	}

	tenantA := seedOrderRootFixture(t, ctx, pool)
	tenantB := seedOrderRootFixture(t, ctx, pool)

	var withoutContext int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM order_root WHERE tenant_id IN ($1,$2)", tenantA.tenantID, tenantB.tenantID).Scan(&withoutContext); err != nil {
		t.Fatalf("read without tenant context: %v", err)
	}
	if withoutContext != 0 {
		t.Fatalf("missing tenant context exposed %d order rows", withoutContext)
	}

	var visible int
	if err := withOrderRootTenant(ctx, pool, tenantA.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM order_root").Scan(&visible)
	}); err != nil {
		t.Fatalf("tenant A permissive read: %v", err)
	}
	if visible != 1 {
		t.Fatalf("tenant A visible orders=%d, want 1", visible)
	}

	err := withOrderRootTenant(ctx, pool, tenantA.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO commerce_configuration_revision
			(tenant_id,store_id,outlet_id,version,minimum_order_subtotal_paise,delivery_fee_paise,free_delivery_subtotal_threshold_paise,effective_at,created_by_actor_id)
			VALUES ($1,$2,$3,99,5000,1000,20000,now(),'actor:cross-tenant')
		`, tenantB.tenantID, tenantB.storeID, tenantB.outletID)
		return err
	})
	assertOrderRootSQLState(t, err, "42501", "cross-tenant write")

	var updated int64
	if err := withOrderRootTenant(ctx, pool, tenantA.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		tag, err := tx.Exec(ctx, "UPDATE customer_cart SET version=version+1,updated_at=now() WHERE tenant_id=$1", tenantB.tenantID)
		updated = tag.RowsAffected()
		return err
	}); err != nil {
		t.Fatalf("cross-tenant update: %v", err)
	}
	if updated != 0 {
		t.Fatalf("cross-tenant update affected %d rows", updated)
	}

	rollbackCart := uuid.NewString()
	emptyFactsHash := sha256.Sum256(nil)
	rollbackErr := errors.New("force rollback")
	err = withOrderRootTenant(ctx, pool, tenantA.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO customer_cart (tenant_id,store_id,outlet_id,cart_id,customer_id,reconciled_facts_sha256)
			VALUES ($1,$2,$3,$4,$5,$6)
		`, tenantA.tenantID, tenantA.storeID, tenantA.outletID, rollbackCart, uuid.NewString(), emptyFactsHash[:]); err != nil {
			return err
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("rollback callback error=%v", err)
	}
	if err := withOrderRootTenant(ctx, pool, tenantA.tenantID, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM customer_cart WHERE cart_id=$1", rollbackCart).Scan(&visible)
	}); err != nil {
		t.Fatalf("verify rollback: %v", err)
	}
	if visible != 0 {
		t.Fatalf("rolled-back cart count=%d", visible)
	}
}

func TestCommercialActivationSerialization(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	defer pool.Close()
	ctx := context.Background()
	fixture := seedOrderRootFixture(t, ctx, pool)

	t.Run("equal scope contends and different outlet does not", func(t *testing.T) {
		tx1, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx1.Rollback(ctx) }()
		setOrderRootTenantOnTx(t, ctx, tx1, fixture.tenantID)
		var quoteRevision int64
		if err := tx1.QueryRow(ctx, `SELECT commercial_revision FROM checkout_quote WHERE tenant_id=$1 AND quote_id=$2 FOR UPDATE`, fixture.tenantID, fixture.quoteID).Scan(&quoteRevision); err != nil {
			t.Fatalf("lock admission quote: %v", err)
		}
		if quoteRevision != 1 {
			t.Fatalf("admission quote revision=%d, want 1", quoteRevision)
		}
		if _, err := tx1.Exec(ctx, "SELECT orderroot_lock_commercial_revision($1,$2,$3)", fixture.tenantID, fixture.storeID, fixture.outletID); err != nil {
			t.Fatalf("first commercial lock: %v", err)
		}

		tx2, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		setOrderRootTenantOnTx(t, ctx, tx2, fixture.tenantID)
		if _, err := tx2.Exec(ctx, "SET LOCAL statement_timeout='2s'"); err != nil {
			t.Fatal(err)
		}
		blocked := make(chan error, 1)
		go func() {
			_, err := tx2.Exec(ctx, `
				WITH locked AS (SELECT orderroot_lock_commercial_revision($1,$2,$3))
				INSERT INTO commerce_configuration_revision
				(tenant_id,store_id,outlet_id,version,minimum_order_subtotal_paise,delivery_fee_paise,free_delivery_subtotal_threshold_paise,effective_at,created_by_actor_id)
				SELECT $1,$2,$3,9,5000,1000,20000,now(),'actor:v2-013' FROM locked
			`, fixture.tenantID, fixture.storeID, fixture.outletID)
			blocked <- err
		}()
		select {
		case err := <-blocked:
			assertOrderRootSQLState(t, err, "57014", "equal commercial scope contention")
		case <-time.After(3 * time.Second):
			t.Fatal("equal commercial scope did not resolve at the two-second statement timeout")
		}
		_ = tx2.Rollback(ctx)

		tx3, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx3.Rollback(ctx) }()
		setOrderRootTenantOnTx(t, ctx, tx3, fixture.tenantID)
		if _, err := tx3.Exec(ctx, "SET LOCAL statement_timeout='2s'"); err != nil {
			t.Fatal(err)
		}
		if _, err := tx3.Exec(ctx, "SELECT orderroot_lock_commercial_revision($1,$2,$3)", fixture.tenantID, fixture.storeID, fixture.otherOutletID); err != nil {
			t.Fatalf("different outlet lock contended: %v", err)
		}
	})

	t.Run("activation winner makes admission stale", func(t *testing.T) {
		configTx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		setOrderRootTenantOnTx(t, ctx, configTx, fixture.tenantID)
		if _, err := configTx.Exec(ctx, "SELECT orderroot_lock_commercial_revision($1,$2,$3)", fixture.tenantID, fixture.storeID, fixture.outletID); err != nil {
			t.Fatal(err)
		}
		if _, err := configTx.Exec(ctx, `
			INSERT INTO commerce_configuration_revision
			(tenant_id,store_id,outlet_id,version,minimum_order_subtotal_paise,delivery_fee_paise,free_delivery_subtotal_threshold_paise,effective_at,created_by_actor_id)
			VALUES ($1,$2,$3,2,6000,1000,20000,now(),'actor:v2-013')
		`, fixture.tenantID, fixture.storeID, fixture.outletID); err != nil {
			t.Fatal(err)
		}
		if err := configTx.Commit(ctx); err != nil {
			t.Fatal(err)
		}

		admissionTx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = admissionTx.Rollback(ctx) }()
		setOrderRootTenantOnTx(t, ctx, admissionTx, fixture.tenantID)
		var quoteRevision int64
		if err := admissionTx.QueryRow(ctx, "SELECT commercial_revision FROM checkout_quote WHERE tenant_id=$1 AND quote_id=$2 FOR UPDATE", fixture.tenantID, fixture.quoteID).Scan(&quoteRevision); err != nil {
			t.Fatal(err)
		}
		if _, err := admissionTx.Exec(ctx, "SELECT orderroot_lock_commercial_revision($1,$2,$3)", fixture.tenantID, fixture.storeID, fixture.outletID); err != nil {
			t.Fatal(err)
		}
		var currentRevision, orderCount int64
		if err := admissionTx.QueryRow(ctx, `
			SELECT version FROM commerce_configuration_revision
			WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND effective_at<=now()
			ORDER BY effective_at DESC,version DESC LIMIT 1
		`, fixture.tenantID, fixture.storeID, fixture.outletID).Scan(&currentRevision); err != nil {
			t.Fatal(err)
		}
		if quoteRevision != 1 || currentRevision != 2 {
			t.Fatalf("quote revision=%d current revision=%d, want 1/2 quote-stale", quoteRevision, currentRevision)
		}
		if err := admissionTx.QueryRow(ctx, "SELECT count(*) FROM order_root WHERE tenant_id=$1 AND quote_id=$2", fixture.tenantID, fixture.quoteID).Scan(&orderCount); err != nil {
			t.Fatal(err)
		}
		if orderCount != 1 {
			t.Fatalf("stale check changed order count=%d, want existing fixture only", orderCount)
		}
	})
}

func setOrderRootTenantOnTx(t *testing.T, ctx context.Context, tx pgx.Tx, tenantID string) {
	t.Helper()
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id',$1,true)", tenantID); err != nil {
		t.Fatalf("set tenant context: %v", err)
	}
}

func assertOrderRootSQLState(t *testing.T, err error, code, action string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("%s error=%v, want SQLSTATE %s", action, err, code)
	}
	if pgErr.Code != code {
		t.Fatalf("%s SQLSTATE=%s constraint=%s, want %s", action, pgErr.Code, pgErr.ConstraintName, code)
	}
}
