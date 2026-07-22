//go:build integration

package orderroot

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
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

	tenantA := seedOrderRootFixture(t, ctx)
	tenantB := seedOrderRootFixture(t, ctx)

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

func TestForcedRLSClosedCartTempShadow(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	defer pool.Close()
	ctx := context.Background()
	fixture := seedOrderRootFixture(t, ctx)
	if err := execOrderRootTenant(ctx, pool, fixture.tenantID, `
		UPDATE customer_cart SET version=version+1,closed_at=now(),updated_at=now()
		WHERE tenant_id=$1 AND cart_id=$2
	`, fixture.tenantID, fixture.cartID); err != nil {
		t.Fatalf("close cart: %v", err)
	}

	for name, query := range map[string]string{
		"update": "UPDATE public.customer_cart_line SET quantity_whole_packs=3,updated_at=now() WHERE tenant_id=$1 AND cart_id=$2",
		"delete": "DELETE FROM public.customer_cart_line WHERE tenant_id=$1 AND cart_id=$2",
	} {
		t.Run(name, func(t *testing.T) {
			bypassed := errors.New("closed-cart temp shadow bypass")
			err := withOrderRootTenant(ctx, pool, fixture.tenantID, func(ctx context.Context, tx coredb.Tx) error {
				if _, err := tx.Exec(ctx, "CREATE TEMP TABLE customer_cart (tenant_id uuid,cart_id uuid,closed_at timestamptz) ON COMMIT DROP"); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, "INSERT INTO pg_temp.customer_cart VALUES ($1,$2,NULL)", fixture.tenantID, fixture.cartID); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, "SET LOCAL search_path=pg_temp,public"); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, query, fixture.tenantID, fixture.cartID); err != nil {
					return err
				}
				return bypassed
			})
			if errors.Is(err, bypassed) {
				t.Fatal("closed-cart line mutation bypassed the public parent")
			}
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.ConstraintName != "customer_cart_line_parent_open" {
				t.Fatalf("closed-cart mutation error=%v, want customer_cart_line_parent_open", err)
			}
		})
	}

	var config []string
	var body string
	if err := pool.QueryRow(ctx, `
		SELECT coalesce(proconfig,'{}'::text[]),prosrc
		FROM pg_proc WHERE oid='public.orderroot_reject_closed_cart_line()'::regprocedure
	`).Scan(&config, &body); err != nil {
		t.Fatalf("inspect closed-cart trigger function: %v", err)
	}
	if len(config) != 1 || config[0] != "search_path=pg_catalog, public" {
		t.Errorf("closed-cart function config=%v, want pinned pg_catalog, public", config)
	}
	if !strings.Contains(body, "public.customer_cart") {
		t.Errorf("closed-cart function body does not qualify public.customer_cart: %s", body)
	}
}

func TestForcedRLSProductionACLs(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	defer pool.Close()
	ctx := context.Background()

	var member bool
	if err := pool.QueryRow(ctx, "SELECT pg_has_role(current_user,'zapna_core_runtime','MEMBER')").Scan(&member); err != nil {
		t.Fatal(err)
	}
	if !member {
		t.Fatal("runtime integration role is not a zapna_core_runtime member")
	}

	privileges := []string{"SELECT", "INSERT", "UPDATE", "DELETE", "TRUNCATE", "REFERENCES", "TRIGGER"}
	expected := map[string]map[string]bool{}
	add := func(objects []string, allowed ...string) {
		for _, object := range objects {
			expected[object] = map[string]bool{}
			for _, privilege := range allowed {
				expected[object][privilege] = true
			}
		}
	}
	add([]string{"commerce_configuration_revision", "checkout_quote_line", "order_applied_fact", "order_timeline_event", "stock_consumption_ledger", "stock_overcommitment_exception"}, "SELECT", "INSERT")
	add([]string{"customer_cart", "checkout_quote", "order_root", "order_line", "listing_stock_account", "stock_commitment_group", "stock_commitment", "order_root_outbox_event"}, "SELECT", "INSERT", "UPDATE")
	add([]string{"customer_cart_line"}, "SELECT", "INSERT", "UPDATE", "DELETE")
	add([]string{"orderroot_catalog_stock_projection"}, "SELECT")
	for object, allowed := range expected {
		for _, privilege := range privileges {
			var got bool
			if err := pool.QueryRow(ctx, "SELECT has_table_privilege(current_user,$1,$2)", "public."+object, privilege).Scan(&got); err != nil {
				t.Fatalf("inspect %s %s: %v", object, privilege, err)
			}
			if got != allowed[privilege] {
				t.Errorf("runtime %s on %s=%t, want %t", privilege, object, got, allowed[privilege])
			}
		}
	}

	objects := make([]string, 0, len(expected))
	for object := range expected {
		objects = append(objects, object)
	}
	var publicTableGrants, sequenceGrants int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM information_schema.role_table_grants
		WHERE table_schema='public' AND table_name=ANY($1) AND grantee='PUBLIC'
	`, objects).Scan(&publicTableGrants); err != nil {
		t.Fatalf("inspect PUBLIC table grants: %v", err)
	}
	if publicTableGrants != 0 {
		t.Errorf("PUBLIC retains %d Plan03 table/view grants", publicTableGrants)
	}
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM information_schema.role_usage_grants
		WHERE object_schema='public' AND object_type='SEQUENCE' AND grantee IN (current_user,'zapna_core_runtime')
	`).Scan(&sequenceGrants); err != nil {
		t.Fatalf("inspect sequence grants: %v", err)
	}
	if sequenceGrants != 0 {
		t.Errorf("runtime has %d public sequence grants, want none", sequenceGrants)
	}

	functions := []string{
		"public.orderroot_lock_commercial_revision(uuid,uuid,uuid)",
		"public.orderroot_reject_quote_business_update()", "public.orderroot_reject_all_update()",
		"public.orderroot_guard_root_update()", "public.orderroot_guard_line_update()",
		"public.orderroot_guard_cart_update()", "public.orderroot_reject_closed_cart_line()",
		"public.orderroot_guard_outbox_update()", "public.orderroot_guard_commitment_group_update()",
		"public.orderroot_guard_commitment_update()",
	}
	for _, function := range functions {
		var runtimeExecute bool
		if err := pool.QueryRow(ctx, "SELECT has_function_privilege(current_user,$1,'EXECUTE')", function).Scan(&runtimeExecute); err != nil {
			t.Fatalf("inspect runtime EXECUTE on %s: %v", function, err)
		}
		want := function == functions[0]
		if runtimeExecute != want {
			t.Errorf("runtime EXECUTE on %s=%t, want %t", function, runtimeExecute, want)
		}
	}
	var publicFunctionGrants int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM pg_proc AS p
		CROSS JOIN LATERAL aclexplode(coalesce(p.proacl,acldefault('f',p.proowner))) AS a
		WHERE p.oid=ANY($1::regprocedure[]) AND a.grantee=0 AND a.privilege_type='EXECUTE'
	`, functions).Scan(&publicFunctionGrants); err != nil {
		t.Fatalf("inspect PUBLIC function grants: %v", err)
	}
	if publicFunctionGrants != 0 {
		t.Errorf("PUBLIC retains EXECUTE on %d Plan03 functions", publicFunctionGrants)
	}
}

func TestCommercialActivationSerialization(t *testing.T) {
	pool := openOrderRootIntegrationPool(t)
	defer pool.Close()
	ctx := context.Background()
	fixture := seedOrderRootFixture(t, ctx)

	t.Run("authorization and lock denial", func(t *testing.T) {
		assertCommercialLockDeniedWithoutLock(t, ctx, pool, "", fixture.tenantID, fixture.storeID, fixture.outletID)
		assertCommercialLockDeniedWithoutLock(t, ctx, pool, fixture.tenantID, uuid.NewString(), fixture.storeID, fixture.outletID)

		unprivilegedDSN := os.Getenv("ZAPNA_TEST_UNPRIVILEGED_DATABASE_URL")
		if unprivilegedDSN == "" {
			t.Fatal("ZAPNA_TEST_UNPRIVILEGED_DATABASE_URL is required")
		}
		unprivileged, err := pgxpool.New(ctx, unprivilegedDSN)
		if err != nil {
			t.Fatal(err)
		}
		defer unprivileged.Close()
		assertCommercialLockDeniedWithoutLock(t, ctx, unprivileged, fixture.tenantID, fixture.tenantID, fixture.storeID, fixture.outletID)

		var securityDefiner bool
		var config []string
		var body string
		if err := pool.QueryRow(ctx, `
			SELECT prosecdef,coalesce(proconfig,'{}'::text[]),prosrc
			FROM pg_proc WHERE oid='public.orderroot_lock_commercial_revision(uuid,uuid,uuid)'::regprocedure
		`).Scan(&securityDefiner, &config, &body); err != nil {
			t.Fatal(err)
		}
		if securityDefiner || len(config) != 1 || config[0] != "search_path=pg_catalog, public" {
			t.Errorf("commercial function security_definer=%t config=%v", securityDefiner, config)
		}
		for _, fragment := range []string{"current_setting('app.tenant_id',true)", "pg_has_role(session_user,'zapna_core_runtime','MEMBER')"} {
			if !strings.Contains(body, fragment) {
				t.Errorf("commercial function body missing %q", fragment)
			}
		}
	})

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

func assertCommercialLockDeniedWithoutLock(t *testing.T, ctx context.Context, pool *pgxpool.Pool, configuredTenant, tenantID, storeID, outletID string) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SAVEPOINT commercial_auth"); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id',$1,true)", configuredTenant); err != nil {
		t.Fatal(err)
	}
	_, callErr := tx.Exec(ctx, "SELECT orderroot_lock_commercial_revision($1,$2,$3)", tenantID, storeID, outletID)
	if callErr == nil {
		var locks int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM pg_locks WHERE pid=pg_backend_pid() AND locktype='advisory'").Scan(&locks); err != nil {
			t.Fatal(err)
		}
		t.Fatalf("unauthorized commercial lock succeeded and acquired %d advisory locks", locks)
	}
	if _, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT commercial_auth"); err != nil {
		t.Fatalf("recover denied commercial lock: %v", err)
	}
	assertOrderRootSQLState(t, callErr, "42501", "unauthorized commercial lock")
	var locks int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM pg_locks WHERE pid=pg_backend_pid() AND locktype='advisory'").Scan(&locks); err != nil {
		t.Fatal(err)
	}
	if locks != 0 {
		t.Fatalf("denied commercial call retained %d advisory locks", locks)
	}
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
