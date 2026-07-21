package authstepup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/db"
)

const (
	pickerMembershipMigrationVersion   = int64(202607210026)
	pickerMembershipPreviousVersion    = int64(202607200016)
	pickerProvisionServiceActorID      = "a0260000-0016-4026-8026-000000000001"
	pickerProvisionServiceIdentityHash = "2bc93fb9413ff09b4ad7d33d79b44a9c6c8cff25044b734a818ba049299b285e"
)

func TestPickerOutletMembershipMigrationRoundTrip(t *testing.T) {
	dsn := strings.TrimSpace(os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL"))
	if dsn == "" {
		if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") == "1" {
			t.Fatal("ZAPNA_TEST_MIGRATOR_DATABASE_URL is required")
		}
		t.Skip("ZAPNA_TEST_MIGRATOR_DATABASE_URL is not set")
	}
	ctx := context.Background()
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open migrator database: %v", err)
	}
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = database.Close() })
	assertIntegrationRoleEnforcesRLS(t, ctx, database)

	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set Goose dialect: %v", err)
	}
	migrationDir := filepath.Join("..", "..", "migrations")
	if err := goose.UpTo(database, migrationDir, pickerMembershipMigrationVersion); err != nil {
		t.Fatalf("goose up to picker membership: %v", err)
	}
	for _, prerequisite := range []int64{202606280001, 202606290053, 202607090024} {
		assertGooseVersionApplied(t, ctx, database, prerequisite)
	}
	assertPickerMembershipMigrationMetadata(t, ctx, database)
	if _, err := database.ExecContext(ctx, `UPDATE auth_actor_identity SET status='disabled'
		WHERE actor_id=$1`, pickerProvisionServiceActorID); err != nil {
		t.Fatalf("introduce service seed drift: %v", err)
	}
	if err := goose.DownTo(database, migrationDir, pickerMembershipPreviousVersion); err == nil || !strings.Contains(err.Error(), "picker_provision_service_identity_drift") {
		t.Fatalf("down with service seed drift error=%v, want exact drift rejection", err)
	}
	assertPickerMembershipTableExists(t, ctx, database, true)
	if _, err := database.ExecContext(ctx, `UPDATE auth_actor_identity SET status='active'
		WHERE actor_id=$1`, pickerProvisionServiceActorID); err != nil {
		t.Fatalf("restore service seed: %v", err)
	}

	if err := goose.DownTo(database, migrationDir, pickerMembershipPreviousVersion); err != nil {
		t.Fatalf("goose down picker membership: %v", err)
	}
	assertPickerMembershipTableExists(t, ctx, database, false)
	if err := goose.UpTo(database, migrationDir, pickerMembershipMigrationVersion); err != nil {
		t.Fatalf("goose re-up picker membership: %v", err)
	}
	assertPickerMembershipMigrationMetadata(t, ctx, database)
}

func TestPickerOutletMembershipRLS(t *testing.T) {
	ctx, migratorPool, pool := pickerMembershipIntegrationPools(t)
	runID := time.Now().UTC().UnixNano()
	tenantA := integrationUUID(runID, 100)
	tenantB := integrationUUID(runID, 101)
	storeA := integrationUUID(runID, 102)
	outletA := integrationUUID(runID, 103)
	actorID := integrationUUID(runID, 104)

	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID: db.PlatformTenantID, Action: "picker_membership_fixture", RequestID: storeTestRequest, ActorID: pickerProvisionServiceActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO auth_actor_identity
			(actor_id, kratos_identity_id_hash, actor_type, status)
			VALUES ($1, $2, 'tenant_member', 'active')`, actorID, testDigest(fmt.Sprintf("picker-member-%d", runID)))
		return err
	})
	if err != nil {
		t.Fatalf("seed target actor: %v", err)
	}
	for _, tenantID := range []string{tenantA, tenantB} {
		err = db.WithTenant(ctx, pool, db.TenantContext{TenantID: tenantID, RequestID: storeTestRequest, ActorID: actorID}, func(ctx context.Context, tx db.Tx) error {
			if _, err := tx.Exec(ctx, `INSERT INTO store (tenant_id, store_id, name, status) VALUES ($1,$2,'Picker test','active')`, tenantID, storeA); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status) VALUES ($1,$2,$3,'Picker outlet','active')`, tenantID, storeA, outletA); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO auth_actor_capability
				(actor_id, tenant_id, capability, source, status)
				VALUES ($1,$2,'tenant.data_export.download','tenant_membership','active')`, actorID, tenantID)
			return err
		})
		if err != nil {
			t.Fatalf("seed tenant %s: %v", tenantID, err)
		}
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{TenantID: tenantA, RequestID: storeTestRequest, ActorID: actorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO auth_picker_outlet_membership
			(tenant_id, store_id, outlet_id, actor_id, status)
			VALUES ($1,$2,$3,$4,'active')`, tenantA, storeA, outletA, actorID)
		return err
	})
	if err != nil {
		t.Fatalf("insert matching membership: %v", err)
	}
	for name, mutation := range map[string]string{
		"positive_version": `UPDATE auth_picker_outlet_membership SET version=0
			WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND actor_id=$4`,
		"status_coherence": `UPDATE auth_picker_outlet_membership SET status='revoked', revoked_at=NULL
			WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND actor_id=$4`,
	} {
		t.Run(name, func(t *testing.T) {
			err := db.WithTenant(ctx, pool, db.TenantContext{TenantID: tenantA, RequestID: storeTestRequest, ActorID: actorID}, func(ctx context.Context, tx db.Tx) error {
				_, err := tx.Exec(ctx, mutation, tenantA, storeA, outletA, actorID)
				return err
			})
			if err == nil {
				t.Fatalf("invalid membership mutation succeeded")
			}
		})
	}
	err = db.WithTenant(ctx, pool, db.TenantContext{TenantID: tenantA, RequestID: storeTestRequest, ActorID: actorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO auth_picker_outlet_membership
			(tenant_id,store_id,outlet_id,actor_id,status) VALUES ($1,$2,$3,$4,'active')`, tenantA, storeA, integrationUUID(runID, 999), actorID)
		return err
	})
	if err == nil {
		t.Fatal("membership without canonical outlet succeeded")
	}
	for name, test := range map[string]struct {
		tenant string
		count  int
	}{
		"matching": {tenantA, 1},
		"cross":    {tenantB, 0},
	} {
		t.Run(name, func(t *testing.T) {
			err := db.WithTenant(ctx, pool, db.TenantContext{TenantID: test.tenant, RequestID: storeTestRequest, ActorID: actorID}, func(ctx context.Context, tx db.Tx) error {
				var count int
				if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_picker_outlet_membership WHERE actor_id=$1`, actorID).Scan(&count); err != nil {
					return err
				}
				if count != test.count {
					return fmt.Errorf("visible membership count=%d, want %d", count, test.count)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{TenantID: tenantA, RequestID: storeTestRequest, ActorID: actorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO auth_picker_outlet_membership
			(tenant_id, store_id, outlet_id, actor_id, status)
			VALUES ($1,$2,$3,$4,'active')`, tenantB, storeA, outletA, actorID)
		return err
	})
	if err == nil {
		t.Fatal("cross-tenant membership insert succeeded")
	}

	err = db.WithTenant(ctx, migratorPool, db.TenantContext{TenantID: tenantB, RequestID: storeTestRequest, ActorID: actorID}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_picker_outlet_membership WHERE actor_id=$1`, actorID).Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return fmt.Errorf("table owner bypassed forced RLS: count=%d", count)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("table-owner forced RLS: %v", err)
	}
}

func TestPickerOutletMembershipLifecycleReplayAndRollback(t *testing.T) {
	ctx, _, pool := pickerMembershipIntegrationPools(t)
	fixture := seedPickerMembershipFixture(t, ctx, pool, time.Now().UTC().UnixNano(), 200)
	store := NewPostgresPickerOutletMembershipStore(pool)

	bound, err := store.Bind(ctx, fixture.bindRequest(0, "bind-a"))
	if err != nil {
		t.Fatalf("bind outlet A: %v", err)
	}
	if bound.Status != "active" || bound.Version != 1 {
		t.Fatalf("bind result=%+v, want active version 1", bound)
	}
	assertPickerCapabilityCount(t, ctx, pool, fixture, 6)

	replayed, err := store.Bind(ctx, fixture.bindRequest(0, "bind-a"))
	if err != nil || replayed.Version != bound.Version || !replayed.GrantedAt.Equal(bound.GrantedAt) {
		t.Fatalf("exact replay result=%+v err=%v", replayed, err)
	}
	reused := fixture.bindRequest(1, "bind-a")
	if _, err := store.Bind(ctx, reused); pickerMembershipProblemCode(err) != PickerOutletMembershipProblemKeyReuse {
		t.Fatalf("same-key changed tuple error=%v, want %s", err, PickerOutletMembershipProblemKeyReuse)
	}

	stale := fixture.revokeRequest(0, "stale-a", 99)
	if _, err := store.Revoke(ctx, stale); pickerMembershipProblemCode(err) != PickerOutletMembershipProblemVersionConflict {
		t.Fatalf("stale revoke error=%v, want version conflict", err)
	} else {
		var problem *PickerOutletMembershipProblem
		if !errors.As(err, &problem) || !problem.Retryable || problem.Current == nil || problem.Current.Version != 1 {
			t.Fatalf("unsafe or incomplete version-conflict projection: %#v", problem)
		}
	}

	revoked, err := store.Revoke(ctx, fixture.revokeRequest(0, "revoke-a", 1))
	if err != nil || revoked.Status != "revoked" || revoked.Version != 2 || revoked.RevokedAt == nil {
		t.Fatalf("revoke result=%+v err=%v", revoked, err)
	}
	assertPickerCapabilityCount(t, ctx, pool, fixture, 0)

	rebound, err := store.Bind(ctx, fixture.bindRequest(0, "rebind-a"))
	if err != nil || rebound.Status != "active" || rebound.Version != 3 || rebound.RevokedAt != nil {
		t.Fatalf("rebind result=%+v err=%v", rebound, err)
	}
	assertPickerCapabilityCount(t, ctx, pool, fixture, 6)
	activeNoOp, err := store.Bind(ctx, fixture.bindRequest(0, "active-noop-a"))
	if err != nil || activeNoOp.Version != rebound.Version || !activeNoOp.GrantedAt.Equal(rebound.GrantedAt) {
		t.Fatalf("active bind changed membership: result=%+v err=%v", activeNoOp, err)
	}

	boundB, err := store.Bind(ctx, fixture.bindRequest(1, "bind-b"))
	if err != nil {
		t.Fatalf("bind outlet B: %v", err)
	}
	listed, err := store.ListActivePickerOutletMemberships(ctx, fixture.actorID, fixture.tenantID)
	if err != nil || len(listed) != 2 || listed[0].OutletID != fixture.outletIDs[0] || listed[1].OutletID != fixture.outletIDs[1] {
		t.Fatalf("deterministic active list=%+v err=%v", listed, err)
	}

	if _, err := store.Revoke(ctx, fixture.revokeRequest(0, "revoke-a-final", rebound.Version)); err != nil {
		t.Fatalf("non-final revoke: %v", err)
	}
	assertPickerCapabilityCount(t, ctx, pool, fixture, 6)
	if _, err := store.Revoke(ctx, fixture.revokeRequest(1, "revoke-b-final", boundB.Version)); err != nil {
		t.Fatalf("final revoke: %v", err)
	}
	assertPickerCapabilityCount(t, ctx, pool, fixture, 0)
	assertActivePickerMembershipCount(t, ctx, pool, fixture, 0)

	rollbackFixture := seedPickerMembershipFixture(t, ctx, pool, time.Now().UTC().UnixNano(), 300)
	failing := NewPostgresPickerOutletMembershipStore(pool)
	failing.AuditWriter = pickerFailingAuditWriter{}
	if _, err := failing.Bind(ctx, rollbackFixture.bindRequest(0, "audit-failure")); pickerMembershipProblemCode(err) != PickerOutletMembershipProblemAuditUnavailable {
		t.Fatalf("audit failure error=%v, want %s", err, PickerOutletMembershipProblemAuditUnavailable)
	}
	assertActivePickerMembershipCount(t, ctx, pool, rollbackFixture, 0)
	assertPickerCapabilityCount(t, ctx, pool, rollbackFixture, 0)
}

func TestPickerOutletMembershipAuthorizationAndInactiveOutletAreHidden(t *testing.T) {
	ctx, _, pool := pickerMembershipIntegrationPools(t)
	fixture := seedPickerMembershipFixture(t, ctx, pool, time.Now().UTC().UnixNano(), 350)
	store := NewPostgresPickerOutletMembershipStore(pool)

	for _, status := range []string{"setup", "paused", "closed"} {
		err := db.WithTenant(ctx, pool, db.TenantContext{TenantID: fixture.tenantID, RequestID: integrationUUID(fixture.runID, int64(1000+len(status))), ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE outlet SET status=$4
				WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3`, fixture.tenantID, fixture.storeID, fixture.outletIDs[0], status)
			return err
		})
		if err != nil {
			t.Fatalf("set outlet %s: %v", status, err)
		}
		if _, err := store.Bind(ctx, fixture.bindRequest(0, "inactive-"+status)); pickerMembershipProblemCode(err) != PickerOutletMembershipProblemNotFound {
			t.Fatalf("%s outlet bind error=%v, want hidden not found", status, err)
		}
		assertActivePickerMembershipCount(t, ctx, pool, fixture, 0)
		assertPickerCapabilityCount(t, ctx, pool, fixture, 0)
	}

	err := db.WithTenant(ctx, pool, db.TenantContext{TenantID: fixture.tenantID, RequestID: integrationUUID(fixture.runID, 1010), ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE outlet SET status='active'
			WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3`, fixture.tenantID, fixture.storeID, fixture.outletIDs[0])
		return err
	})
	if err != nil {
		t.Fatalf("restore active outlet: %v", err)
	}
	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{TenantID: db.PlatformTenantID, Action: "picker_actor_fixture", RequestID: integrationUUID(fixture.runID, 1011), ActorID: pickerProvisionServiceActorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE auth_actor_identity SET status='disabled' WHERE actor_id=$1`, fixture.actorID)
		return err
	})
	if err != nil {
		t.Fatalf("disable target actor: %v", err)
	}
	if _, err := store.Bind(ctx, fixture.bindRequest(0, "disabled-target")); pickerMembershipProblemCode(err) != PickerOutletMembershipProblemNotFound {
		t.Fatalf("disabled target bind error=%v, want hidden not found", err)
	}
	assertActivePickerMembershipCount(t, ctx, pool, fixture, 0)

	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{TenantID: db.PlatformTenantID, Action: "picker_target_fixture_restore", RequestID: integrationUUID(fixture.runID, 1012), ActorID: pickerProvisionServiceActorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE auth_actor_identity SET status='active' WHERE actor_id=$1`, fixture.actorID)
		return err
	})
	if err != nil {
		t.Fatalf("restore target actor: %v", err)
	}
	err = db.WithTenant(ctx, pool, db.TenantContext{TenantID: fixture.tenantID, RequestID: integrationUUID(fixture.runID, 1013), ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM auth_actor_capability
			WHERE actor_id=$1 AND tenant_id=$2 AND capability='tenant.data_export.download' AND source='tenant_membership'`, fixture.actorID, fixture.tenantID)
		return err
	})
	if err != nil {
		t.Fatalf("remove generic tenant membership: %v", err)
	}
	if _, err := store.Bind(ctx, fixture.bindRequest(0, "missing-tenant-membership")); pickerMembershipProblemCode(err) != PickerOutletMembershipProblemNotFound {
		t.Fatalf("target without generic membership error=%v, want hidden not found", err)
	}
	assertActivePickerMembershipCount(t, ctx, pool, fixture, 0)

	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{TenantID: db.PlatformTenantID, Action: "picker_requester_fixture", RequestID: integrationUUID(fixture.runID, 1012), ActorID: pickerProvisionServiceActorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE auth_actor_identity SET status='disabled' WHERE actor_id=$1`, pickerProvisionServiceActorID)
		return err
	})
	if err != nil {
		t.Fatalf("disable requester actor: %v", err)
	}
	t.Cleanup(func() {
		_ = db.WithPlatformGlobal(context.Background(), pool, db.PlatformContext{TenantID: db.PlatformTenantID, Action: "picker_requester_fixture_restore", RequestID: integrationUUID(fixture.runID, 1013), ActorID: pickerProvisionServiceActorID}, func(ctx context.Context, tx db.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE auth_actor_identity SET status='active' WHERE actor_id=$1`, pickerProvisionServiceActorID)
			return err
		})
	})
	if _, err := store.Bind(ctx, fixture.bindRequest(0, "disabled-requester")); pickerMembershipProblemCode(err) != PickerOutletMembershipProblemNotFound {
		t.Fatalf("disabled requester bind error=%v, want hidden not found", err)
	}
	assertActivePickerMembershipCount(t, ctx, pool, fixture, 0)
}

func TestPickerOutletMembershipPickerGrantsDoNotReplaceGenericTenantMembership(t *testing.T) {
	ctx, _, pool := pickerMembershipIntegrationPools(t)
	fixture := seedPickerMembershipFixture(t, ctx, pool, time.Now().UTC().UnixNano(), 375)
	store := NewPostgresPickerOutletMembershipStore(pool)

	if _, err := store.Bind(ctx, fixture.bindRequest(0, "initial-bind")); err != nil {
		t.Fatalf("initial bind: %v", err)
	}
	err := db.WithTenant(ctx, pool, db.TenantContext{TenantID: fixture.tenantID, RequestID: integrationUUID(fixture.runID, 1020), ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM auth_actor_capability
			WHERE actor_id=$1 AND tenant_id=$2 AND capability='tenant.data_export.download' AND source='tenant_membership'`, fixture.actorID, fixture.tenantID)
		return err
	})
	if err != nil {
		t.Fatalf("remove generic tenant membership: %v", err)
	}

	if _, err := store.Bind(ctx, fixture.bindRequest(1, "bind-with-picker-grants-only")); pickerMembershipProblemCode(err) != PickerOutletMembershipProblemNotFound {
		t.Fatalf("picker grants replaced generic tenant membership: error=%v, want hidden not found", err)
	}
	assertActivePickerMembershipCount(t, ctx, pool, fixture, 1)
}

func TestPickerOutletMembershipConcurrentFinalRevokePreservesGrantInvariant(t *testing.T) {
	ctx, _, pool := pickerMembershipIntegrationPools(t)
	fixture := seedPickerMembershipFixture(t, ctx, pool, time.Now().UTC().UnixNano(), 400)
	store := NewPostgresPickerOutletMembershipStore(pool)
	versions := make([]int64, 2)
	for index := range fixture.outletIDs {
		result, err := store.Bind(ctx, fixture.bindRequest(index, fmt.Sprintf("race-bind-%d", index)))
		if err != nil {
			t.Fatalf("bind outlet %d: %v", index, err)
		}
		versions[index] = result.Version
	}

	errorsByIndex := make([]error, 2)
	var wait sync.WaitGroup
	for index := range fixture.outletIDs {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			_, errorsByIndex[index] = store.Revoke(ctx, fixture.revokeRequest(index, fmt.Sprintf("race-revoke-%d", index), versions[index]))
		}(index)
	}
	wait.Wait()
	for index, err := range errorsByIndex {
		if err != nil {
			t.Fatalf("concurrent revoke %d: %v", index, err)
		}
	}
	assertActivePickerMembershipCount(t, ctx, pool, fixture, 0)
	assertPickerCapabilityCount(t, ctx, pool, fixture, 0)
}

func assertPickerMembershipMigrationMetadata(t *testing.T, ctx context.Context, database *sql.DB) {
	t.Helper()
	assertPickerMembershipTableExists(t, ctx, database, true)
	var rowSecurity, forceRowSecurity bool
	if err := database.QueryRowContext(ctx, `SELECT relrowsecurity, relforcerowsecurity
		FROM pg_class WHERE oid='auth_picker_outlet_membership'::regclass`).Scan(&rowSecurity, &forceRowSecurity); err != nil {
		t.Fatalf("read membership RLS metadata: %v", err)
	}
	if !rowSecurity || !forceRowSecurity {
		t.Fatalf("membership RLS enabled=%t forced=%t", rowSecurity, forceRowSecurity)
	}
	var policyCount int
	if err := database.QueryRowContext(ctx, `SELECT count(*) FROM pg_policies
		WHERE schemaname='public' AND tablename='auth_picker_outlet_membership'
		AND cmd='ALL' AND qual=with_check`).Scan(&policyCount); err != nil {
		t.Fatalf("read membership RLS policy: %v", err)
	}
	if policyCount != 1 {
		t.Fatalf("exact symmetric membership policy count=%d, want 1", policyCount)
	}
	if _, err := database.ExecContext(ctx, `SELECT set_config('app.tenant_id',$1,false), set_config('app.platform_action','picker_membership_test',false)`, db.PlatformTenantID); err != nil {
		t.Fatalf("set platform context: %v", err)
	}
	var actorType, status, hash string
	if err := database.QueryRowContext(ctx, `SELECT actor_type,status,encode(kratos_identity_id_hash,'hex')
		FROM auth_actor_identity WHERE actor_id=$1`, pickerProvisionServiceActorID).Scan(&actorType, &status, &hash); err != nil {
		t.Fatalf("read provision service seed: %v", err)
	}
	if actorType != "service" || status != "active" || hash != pickerProvisionServiceIdentityHash {
		t.Fatalf("provision service seed drift type=%s status=%s hash=%s", actorType, status, hash)
	}
}

func pickerMembershipIntegrationPools(t *testing.T) (context.Context, *pgxpool.Pool, *pgxpool.Pool) {
	t.Helper()
	migratorDSN := strings.TrimSpace(os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL"))
	runtimeDSN := strings.TrimSpace(os.Getenv("ZAPNA_TEST_DATABASE_URL"))
	if migratorDSN == "" || runtimeDSN == "" {
		if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") != "1" {
			t.Skip("picker membership integration database URLs are not set")
		}
		t.Fatal("ZAPNA_TEST_MIGRATOR_DATABASE_URL and ZAPNA_TEST_DATABASE_URL are required")
	}
	if migratorDSN == runtimeDSN {
		t.Fatal("distinct ZAPNA_TEST_MIGRATOR_DATABASE_URL and ZAPNA_TEST_DATABASE_URL are required")
	}
	ctx := context.Background()
	migrationDB, err := sql.Open("pgx", migratorDSN)
	if err != nil {
		t.Fatalf("open migrator database: %v", err)
	}
	migrationDB.SetMaxOpenConns(1)
	migrationDB.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = migrationDB.Close() })
	assertIntegrationRoleEnforcesRLS(t, ctx, migrationDB)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set Goose dialect: %v", err)
	}
	if err := goose.UpTo(migrationDB, filepath.Join("..", "..", "migrations"), pickerMembershipMigrationVersion); err != nil {
		t.Fatalf("migrate picker membership: %v", err)
	}

	runtimeIdentityDB, err := sql.Open("pgx", runtimeDSN)
	if err != nil {
		t.Fatalf("open runtime identity database: %v", err)
	}
	defer runtimeIdentityDB.Close()
	assertIntegrationRoleEnforcesRLS(t, ctx, runtimeIdentityDB)
	var runtimeUser string
	if err := runtimeIdentityDB.QueryRowContext(ctx, `SELECT current_user`).Scan(&runtimeUser); err != nil {
		t.Fatalf("read runtime identity: %v", err)
	}
	if _, err := migrationDB.ExecContext(ctx, fmt.Sprintf(`
		GRANT USAGE ON SCHEMA public TO %s;
		GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO %s;
		GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO %s
	`, quoteIdentifier(runtimeUser), quoteIdentifier(runtimeUser), quoteIdentifier(runtimeUser))); err != nil {
		t.Fatalf("grant disposable runtime privileges: %v", err)
	}

	openPool := func(name, dsn string) *pgxpool.Pool {
		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			t.Fatalf("open %s pool: %v", name, err)
		}
		t.Cleanup(pool.Close)
		return pool
	}
	return ctx, openPool("migrator", migratorDSN), openPool("runtime", runtimeDSN)
}

func assertPickerMembershipTableExists(t *testing.T, ctx context.Context, database *sql.DB, want bool) {
	t.Helper()
	var exists bool
	if err := database.QueryRowContext(ctx, `SELECT to_regclass('auth_picker_outlet_membership') IS NOT NULL`).Scan(&exists); err != nil {
		t.Fatalf("read picker membership table existence: %v", err)
	}
	if exists != want {
		t.Fatalf("picker membership table exists=%t, want %t", exists, want)
	}
}

func TestPickerOutletMembershipConcurrentBindSameOutletCommitsOnce(t *testing.T) {
	ctx, _, pool := pickerMembershipIntegrationPools(t)
	fixture := seedPickerMembershipFixture(t, ctx, pool, time.Now().UTC().UnixNano(), 450)
	store := NewPostgresPickerOutletMembershipStore(pool)

	results := make([]PickerOutletMembershipResult, 2)
	errorsByIndex := make([]error, 2)
	keys := []string{"parallel-bind-short", "parallel-bind-a-little-longer"}
	var wait sync.WaitGroup
	for index := range results {
		wait.Add(1)
		go func(index int) {
			defer wait.Done()
			results[index], errorsByIndex[index] = store.Bind(ctx, fixture.bindRequest(0, keys[index]))
		}(index)
	}
	wait.Wait()
	for index, err := range errorsByIndex {
		if err != nil {
			t.Fatalf("concurrent bind %d: %v", index, err)
		}
		if results[index].Status != "active" || results[index].Version != 1 {
			t.Fatalf("concurrent bind result %d=%#v, want one active version", index, results[index])
		}
	}
	assertActivePickerMembershipCount(t, ctx, pool, fixture, 1)
	assertPickerCapabilityCount(t, ctx, pool, fixture, len(authz.PickerCapabilities()))
}

func TestPickerOutletMembershipConcurrentBindAndFinalRevokePreserveGrantInvariant(t *testing.T) {
	ctx, _, pool := pickerMembershipIntegrationPools(t)
	fixture := seedPickerMembershipFixture(t, ctx, pool, time.Now().UTC().UnixNano(), 500)
	store := NewPostgresPickerOutletMembershipStore(pool)

	initial, err := store.Bind(ctx, fixture.bindRequest(0, "bind-before-race"))
	if err != nil {
		t.Fatalf("initial bind: %v", err)
	}
	errorsByIndex := make([]error, 2)
	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		_, errorsByIndex[0] = store.Bind(ctx, fixture.bindRequest(1, "parallel-bind-second-outlet"))
	}()
	go func() {
		defer wait.Done()
		_, errorsByIndex[1] = store.Revoke(ctx, fixture.revokeRequest(0, "parallel-final-revoke", initial.Version))
	}()
	wait.Wait()
	for index, err := range errorsByIndex {
		if err != nil {
			t.Fatalf("concurrent bind/final revoke operation %d: %v", index, err)
		}
	}
	assertActivePickerMembershipCount(t, ctx, pool, fixture, 1)
	assertPickerCapabilityCount(t, ctx, pool, fixture, len(authz.PickerCapabilities()))
}

type pickerMembershipFixture struct {
	runID     int64
	actorID   string
	tenantID  string
	storeID   string
	outletIDs []string
}

func seedPickerMembershipFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, runID, offset int64) pickerMembershipFixture {
	t.Helper()
	fixture := pickerMembershipFixture{
		runID: runID, actorID: integrationUUID(runID, offset+1), tenantID: integrationUUID(runID, offset+2),
		storeID:   integrationUUID(runID, offset+3),
		outletIDs: []string{integrationUUID(runID, offset+4), integrationUUID(runID, offset+5)},
	}
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID: db.PlatformTenantID, Action: "picker_membership_fixture", RequestID: integrationUUID(runID, offset+6), ActorID: pickerProvisionServiceActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO auth_actor_identity
			(actor_id, kratos_identity_id_hash, actor_type, status)
			VALUES ($1,$2,'tenant_member','active')`, fixture.actorID, testDigest(fmt.Sprintf("picker-fixture-%d-%d", runID, offset)))
		return err
	})
	if err != nil {
		t.Fatalf("seed picker actor: %v", err)
	}
	err = db.WithTenant(ctx, pool, db.TenantContext{TenantID: fixture.tenantID, RequestID: integrationUUID(runID, offset+7), ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO store (tenant_id,store_id,name,status)
			VALUES ($1,$2,'Picker membership store','active')`, fixture.tenantID, fixture.storeID); err != nil {
			return err
		}
		for index, outletID := range fixture.outletIDs {
			if _, err := tx.Exec(ctx, `INSERT INTO outlet (tenant_id,store_id,outlet_id,name,status)
				VALUES ($1,$2,$3,$4,'active')`, fixture.tenantID, fixture.storeID, outletID, fmt.Sprintf("Picker outlet %d", index)); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO auth_actor_capability
			(actor_id,tenant_id,capability,source,status,case_id)
			VALUES ($1,$2,'tenant.data_export.download','tenant_membership','active',NULL)`, fixture.actorID, fixture.tenantID)
		return err
	})
	if err != nil {
		t.Fatalf("seed picker tenant fixture: %v", err)
	}
	return fixture
}

func (fixture pickerMembershipFixture) bindRequest(outletIndex int, key string) PickerOutletMembershipBindRequest {
	return PickerOutletMembershipBindRequest{
		RequesterActorID: PickerOutletMembershipRequesterID, TargetActorID: fixture.actorID,
		TenantID: fixture.tenantID, StoreID: fixture.storeID, OutletID: fixture.outletIDs[outletIndex],
		IdempotencyKey: fmt.Sprintf("%s-%d", key, fixture.runID), RequestID: integrationUUID(fixture.runID, int64(700+outletIndex)+int64(len(key))),
	}
}

func (fixture pickerMembershipFixture) revokeRequest(outletIndex int, key string, version int64) PickerOutletMembershipRevokeRequest {
	return PickerOutletMembershipRevokeRequest{
		RequesterActorID: PickerOutletMembershipRequesterID, TargetActorID: fixture.actorID,
		TenantID: fixture.tenantID, StoreID: fixture.storeID, OutletID: fixture.outletIDs[outletIndex],
		IdempotencyKey: fmt.Sprintf("%s-%d", key, fixture.runID), RequestID: integrationUUID(fixture.runID, int64(800+outletIndex)+int64(len(key))),
		ExpectedVersion: version,
	}
}

func assertPickerCapabilityCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture pickerMembershipFixture, want int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{TenantID: fixture.tenantID, RequestID: integrationUUID(fixture.runID, 900), ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_actor_capability
			WHERE actor_id=$1 AND tenant_id=$2 AND capability=ANY($3::text[])
			AND source='tenant_membership' AND status='active' AND case_id IS NULL
			AND (expires_at IS NULL OR expires_at>now())`, fixture.actorID, fixture.tenantID, authz.PickerCapabilities()).Scan(&count); err != nil {
			return err
		}
		if count != want {
			return fmt.Errorf("active picker capability count=%d, want %d", count, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func assertActivePickerMembershipCount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, fixture pickerMembershipFixture, want int) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{TenantID: fixture.tenantID, RequestID: integrationUUID(fixture.runID, 901), ActorID: fixture.actorID}, func(ctx context.Context, tx db.Tx) error {
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM auth_picker_outlet_membership
			WHERE tenant_id=$1 AND actor_id=$2 AND status='active'`, fixture.tenantID, fixture.actorID).Scan(&count); err != nil {
			return err
		}
		if count != want {
			return fmt.Errorf("active picker membership count=%d, want %d", count, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func pickerMembershipProblemCode(err error) string {
	var problem *PickerOutletMembershipProblem
	if errors.As(err, &problem) {
		return problem.Code
	}
	return ""
}

type pickerFailingAuditWriter struct{}

func (pickerFailingAuditWriter) WriteAuditTx(context.Context, db.Tx, audit.Entry) error {
	return errors.New("injected picker membership audit failure")
}
