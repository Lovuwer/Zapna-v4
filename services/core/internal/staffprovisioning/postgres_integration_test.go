//go:build integration

package staffprovisioning

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestPhase1StaffProvisioningPersistsExactCapabilitiesAndReplays(t *testing.T) {
	pool := openStaffProvisioningIntegrationDatabase(t)
	ctx := context.Background()
	tenantID := uuid.NewString()
	storeID := uuid.NewString()
	outletID := uuid.NewString()
	seedStaffProvisioningOutlet(t, ctx, pool, tenantID, storeID, outletID)

	store := NewPostgresStore(pool, audit.NewPostgresWriter(pool))
	mutation := integrationStaffMutation(tenantID, storeID, outletID, RolePicker)
	result, err := store.Provision(ctx, mutation)
	if err != nil {
		t.Fatalf(
			"Provision: %v; function_probe=%v",
			err,
			probeStaffProvisioningFunction(ctx, pool, mutation),
		)
	}
	if result.ActorID != mutation.ActorID || result.Replayed {
		t.Fatalf("first result = %#v", result)
	}
	assertStaffProvisioningAuditCount(t, ctx, pool, mutation, 1)

	wantCapabilities := []string{
		"picker.task.claim",
		"picker.task.pack",
		"picker.task.read",
		"picker.task.update",
	}
	gotCapabilities := readStaffCapabilities(
		t, ctx, pool, tenantID, mutation.ActorID,
	)
	if !equalStrings(gotCapabilities, wantCapabilities) {
		t.Fatalf("capabilities = %v, want %v", gotCapabilities, wantCapabilities)
	}

	mutation.RequestID = uuid.NewString()
	replayed, err := store.Provision(ctx, mutation)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if replayed.ActorID != mutation.ActorID || !replayed.Replayed {
		t.Fatalf("replay result = %#v", replayed)
	}

	conflict := mutation
	conflict.RequestID = uuid.NewString()
	conflict.RequestHash = bytes.Repeat([]byte{0x7a}, 32)
	if _, err := store.Provision(ctx, conflict); !errors.Is(err, ErrConflict) {
		t.Fatalf("mismatched replay error = %v", err)
	}
}

func TestPhase1StaffProvisioningRejectsUnknownOutletAndAuditFailureRollsBack(t *testing.T) {
	pool := openStaffProvisioningIntegrationDatabase(t)
	ctx := context.Background()
	tenantID := uuid.NewString()
	storeID := uuid.NewString()
	outletID := uuid.NewString()
	seedStaffProvisioningOutlet(t, ctx, pool, tenantID, storeID, outletID)

	unknownOutlet := integrationStaffMutation(
		tenantID, storeID, uuid.NewString(), RoleRider,
	)
	store := NewPostgresStore(pool, audit.NewPostgresWriter(pool))
	if _, err := store.Provision(ctx, unknownOutlet); !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf(
			"unknown outlet error = %v; function_probe=%v",
			err,
			probeStaffProvisioningFunction(ctx, pool, unknownOutlet),
		)
	}
	assertStaffIdentityCount(t, ctx, pool, tenantID, unknownOutlet.ActorID, 0)

	auditFailure := integrationStaffMutation(
		tenantID, storeID, outletID, RoleRider,
	)
	store = NewPostgresStore(pool, failingStaffAuditWriter{})
	if _, err := store.Provision(ctx, auditFailure); !errors.Is(err, audit.ErrAuditStoreUnavailable) {
		t.Fatalf("audit failure error = %v", err)
	}
	assertStaffIdentityCount(t, ctx, pool, tenantID, auditFailure.ActorID, 0)
}

func TestPhase1StaffProvisioningMigrationAppliesAfterAcceptedAuthorityCutover(t *testing.T) {
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	fixture, cleanup, err := integrationdb.OpenMigratedStagedAtVersion(
		context.Background(),
		migrationDirectory,
		"phase1-staff-upgrade",
		202608100025,
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })

	if err := fixture.ApplyRepositoryHead(context.Background()); err != nil {
		t.Fatalf("apply staff provisioning migration after authority cutover: %v", err)
	}
	var functionPresent bool
	if err := fixture.Runtime.QueryRow(context.Background(), `
		SELECT to_regprocedure(
		  'public.v2_013_provision_phase1_staff(uuid,uuid,uuid,uuid,bytea,bytea,text,bytea,bytea)'
		) IS NOT NULL
	`).Scan(&functionPresent); err != nil {
		t.Fatalf("inspect upgraded staff surface: %v", err)
	}
	if !functionPresent {
		t.Fatal("staff provisioning function is absent after repository-head apply")
	}
}

func openStaffProvisioningIntegrationDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if os.Getenv("ZAPNA_AUTHORITY_TEST_CLUSTER_URL") == "" {
		t.Fatal("ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required")
	}
	migrationDirectory, err := filepath.Abs(filepath.Join("..", "..", "migrations"))
	if err != nil {
		t.Fatal(err)
	}
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		context.Background(),
		migrationDirectory,
		"phase1-staff",
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cleanup(context.Background()) })
	return pool
}

func seedStaffProvisioningOutlet(
	t *testing.T,
	ctx context.Context,
	pool any,
	tenantID string,
	storeID string,
	outletID string,
) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: uuid.NewString(),
		ActorID:   "service:phase1-staff-integration-seed",
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO public.store (tenant_id, store_id, name, status)
			VALUES ($1::uuid, $2::uuid, 'Phase 1 staff integration store', 'active')
		`, tenantID, storeID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO public.outlet (
			  tenant_id, store_id, outlet_id, name, status
			) VALUES (
			  $1::uuid, $2::uuid, $3::uuid,
			  'Phase 1 staff integration outlet', 'active'
			)
		`, tenantID, storeID, outletID)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func integrationStaffMutation(
	tenantID string,
	storeID string,
	outletID string,
	role Role,
) Mutation {
	return Mutation{
		ActorID:              uuid.NewString(),
		TenantID:             tenantID,
		StoreID:              storeID,
		OutletID:             outletID,
		Role:                 role,
		KratosIdentityDigest: bytes.Repeat([]byte{0x41}, 32),
		PhoneHMAC:            bytes.Repeat([]byte{0x42}, 32),
		IdempotencyKeyHash:   bytes.Repeat([]byte{0x43}, 32),
		RequestHash:          bytes.Repeat([]byte{0x44}, 32),
		RequestID:            uuid.NewString(),
	}
}

func readStaffCapabilities(
	t *testing.T,
	ctx context.Context,
	pool any,
	tenantID string,
	actorID string,
) []string {
	t.Helper()
	var capabilities []string
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: uuid.NewString(),
		ActorID:   "service:phase1-staff-integration-read",
	}, func(ctx context.Context, tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT capability
			FROM public.auth_actor_capability
			WHERE actor_id = $1::uuid
			  AND tenant_id = $2::uuid
			  AND status = 'active'
		`, actorID, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var capability string
			if err := rows.Scan(&capability); err != nil {
				return err
			}
			capabilities = append(capabilities, capability)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(capabilities)
	return capabilities
}

func assertStaffIdentityCount(
	t *testing.T,
	ctx context.Context,
	pool any,
	tenantID string,
	actorID string,
	want int,
) {
	t.Helper()
	var count int
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: uuid.NewString(),
		ActorID:   "service:phase1-staff-integration-read",
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.auth_actor_identity
			WHERE actor_id = $1::uuid
		`, actorID).Scan(&count)
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != want {
		t.Fatalf("identity count = %d, want %d", count, want)
	}
}

func assertStaffProvisioningAuditCount(
	t *testing.T,
	ctx context.Context,
	pool any,
	mutation Mutation,
	want int,
) {
	t.Helper()
	var count int
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  mutation.TenantID,
		RequestID: uuid.NewString(),
		ActorID:   "service:phase1-staff-integration-read",
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM public.api_audit_log
			WHERE tenant_id = $1::uuid
			  AND request_id = $2::uuid
			  AND action = $3
			  AND target_type = 'tenant_staff_assignment'
			  AND target_id = $4
			  AND decision = 'allow'
		`,
			mutation.TenantID,
			mutation.RequestID,
			pilotStaffProvisioningAction,
			mutation.ActorID,
		).Scan(&count)
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != want {
		t.Fatalf("staff provisioning audit count = %d, want %d", count, want)
	}
}

func equalStrings(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

var errStaffProbeRollback = errors.New("staff provisioning probe rollback")

func probeStaffProvisioningFunction(
	ctx context.Context,
	pool any,
	mutation Mutation,
) error {
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    pilotStaffProvisioningAction,
		RequestID: mutation.RequestID,
		ActorID:   pilotStaffProvisioningActor,
	}, func(ctx context.Context, tx db.Tx) error {
		var actorID string
		var replayed bool
		if err := tx.QueryRow(ctx, `
			SELECT staff_actor_id::text, replayed
			FROM public.v2_013_provision_phase1_staff(
			  $1::uuid, $2::uuid, $3::uuid, $4::uuid,
			  $5::bytea, $6::bytea, $7::text, $8::bytea, $9::bytea
			)
		`,
			mutation.TenantID,
			mutation.StoreID,
			mutation.OutletID,
			mutation.ActorID,
			mutation.KratosIdentityDigest,
			mutation.PhoneHMAC,
			string(mutation.Role),
			mutation.IdempotencyKeyHash,
			mutation.RequestHash,
		).Scan(&actorID, &replayed); err != nil {
			return err
		}
		return errStaffProbeRollback
	})
	if errors.Is(err, errStaffProbeRollback) {
		return nil
	}
	return err
}

type failingStaffAuditWriter struct{}

func (failingStaffAuditWriter) WriteAuditTx(
	context.Context,
	db.Tx,
	audit.Entry,
) error {
	return audit.ErrAuditStoreUnavailable
}
