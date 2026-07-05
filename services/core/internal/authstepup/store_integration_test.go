package authstepup

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/zapna/core/internal/db"
)

const (
	storeTestTenantA = "11111111-1111-4111-8111-111111111111"
	storeTestTenantB = "22222222-2222-4222-8222-222222222222"
	storeTestRequest = "33333333-3333-4333-8333-333333333333"
)

func TestStoreIntegrationTenantRLSAndPlatformCasePath(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 1)
	caseID := integrationUUID(runID, 2)
	capability := fmt.Sprintf("tenant.payout.write.%d", runID)
	caseCapability := fmt.Sprintf("auth.session.read_any.%d", runID)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("identity-hash-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, capability)
	insertTenantCapability(t, ctx, pool, storeTestTenantB, actorID, capability)
	insertPlatformCaseCapability(t, ctx, pool, actorID, caseID, caseCapability)

	actor := ActorBinding{ActorID: actorID, ActorType: ActorTypeTenantMember}
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		store := NewStore(tx)
		snapshot, err := store.CurrentCapabilitySnapshot(ctx, actor, storeTestTenantA)
		if err != nil {
			return err
		}
		if !snapshot.HasExactCapability(capability) {
			return fmt.Errorf("tenant A capability snapshot = %#v, want %s", snapshot.Capabilities, capability)
		}

		decision, err := store.LookupTenantCapability(ctx, actor, storeTestTenantB, capability)
		if err != nil {
			return err
		}
		if decision.Allowed {
			return fmt.Errorf("tenant A context read tenant B capability: %#v", decision)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("tenant RLS assertions: %v", err)
	}

	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.session.read_any",
		RequestID: storeTestRequest,
		ActorID:   "platform-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		store := NewStore(tx)
		snapshot, err := store.CurrentCapabilitySnapshot(ctx, actor, "")
		if err != nil {
			return err
		}
		if snapshot.HasExactCapability(caseCapability) {
			return fmt.Errorf("case capability leaked into generic platform snapshot: %#v", snapshot.Capabilities)
		}

		tenantDecision, err := store.LookupTenantCapability(ctx, actor, storeTestTenantB, capability)
		if err != nil {
			return err
		}
		if tenantDecision.Allowed {
			return fmt.Errorf("platform global context read tenant-scoped grant without case path: %#v", tenantDecision)
		}

		caseDecision, err := store.LookupCaseCapability(ctx, actor, caseID, caseCapability)
		if err != nil {
			return err
		}
		if !caseDecision.Allowed {
			return fmt.Errorf("platform case capability denied: %#v", caseDecision)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("platform case path assertions: %v", err)
	}
}

func TestStoreIntegrationRejectsMalformedCapabilityScopes(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 5)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("scope-identity-hash-%d", runID)), ActorTypePlatformMember, ActorStatusActive)

	assertCapabilityScopeRejected(t, "tenant_membership_without_tenant", func() error {
		return db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
			TenantID:  db.PlatformTenantID,
			Action:    "capability.scope_test",
			RequestID: storeTestRequest,
			ActorID:   "platform-member:" + actorID,
		}, func(ctx context.Context, tx db.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO auth_actor_capability (
				  actor_id, tenant_id, capability, source, status, granted_at
				)
				VALUES ($1, NULL, $2, 'tenant_membership', 'active', now())
			`, actorID, fmt.Sprintf("tenant.scope.malformed.%d", runID))
			return err
		})
	})

	assertCapabilityScopeRejected(t, "platform_membership_with_tenant", func() error {
		return db.WithTenant(ctx, pool, db.TenantContext{
			TenantID:  storeTestTenantA,
			RequestID: storeTestRequest,
			ActorID:   "tenant-member:" + actorID,
		}, func(ctx context.Context, tx db.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO auth_actor_capability (
				  actor_id, tenant_id, capability, source, status, granted_at
				)
				VALUES ($1, $2, $3, 'platform_membership', 'active', now())
			`, actorID, storeTestTenantA, fmt.Sprintf("platform.scope.malformed.%d", runID))
			return err
		})
	})

	assertCapabilityScopeRejected(t, "support_case_with_tenant", func() error {
		return db.WithTenant(ctx, pool, db.TenantContext{
			TenantID:  storeTestTenantA,
			RequestID: storeTestRequest,
			ActorID:   "tenant-member:" + actorID,
		}, func(ctx context.Context, tx db.Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO auth_actor_capability (
				  actor_id, tenant_id, capability, source, status, case_id, granted_at
				)
				VALUES ($1, $2, $3, 'support_case', 'active', $4, now())
			`, actorID, storeTestTenantA, fmt.Sprintf("case.scope.malformed.%d", runID), integrationUUID(runID, 6))
			return err
		})
	})
}

func TestStoreIntegrationInactiveActorAndRiskyDeviceDeny(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	activeActorID := integrationUUID(runID, 10)
	disabledActorID := integrationUUID(runID, 11)

	insertAuthActorIdentity(t, ctx, pool, activeActorID, testDigest(fmt.Sprintf("active-identity-hash-%d", runID)), ActorTypeCustomer, ActorStatusActive)
	disabledHash := testDigest(fmt.Sprintf("disabled-identity-hash-%d", runID))
	insertAuthActorIdentity(t, ctx, pool, disabledActorID, disabledHash, ActorTypeCustomer, "disabled")

	store := NewStore(pool)
	_, actorDecision, err := store.LookupActiveActorByKratosIdentityHash(ctx, disabledHash)
	if err != nil {
		t.Fatalf("LookupActiveActorByKratosIdentityHash: %v", err)
	}
	if actorDecision.Allowed || actorDecision.DenialReason != DenialReasonIdentityUnsafe {
		t.Fatalf("inactive actor decision = %#v", actorDecision)
	}

	riskyDevices := []struct {
		name              string
		status            string
		attestationStatus string
	}{
		{name: "failed_attestation", status: "active", attestationStatus: "failed"},
		{name: "lost", status: "lost", attestationStatus: "verified"},
		{name: "revoked", status: "revoked", attestationStatus: "verified"},
		{name: "risk_locked", status: "risk_locked", attestationStatus: "verified"},
	}
	for i, test := range riskyDevices {
		t.Run(test.name, func(t *testing.T) {
			deviceID := integrationUUID(runID, int64(20+i))
			insertDeviceBinding(t, ctx, pool, activeActorID, deviceID, test.status, test.attestationStatus)

			posture, deviceDecision, err := store.LookupActiveDevice(ctx, ActorBinding{
				ActorID:   activeActorID,
				ActorType: ActorTypeCustomer,
			}, "", integrationDeviceBindingProof(deviceID))
			if err != nil {
				t.Fatalf("LookupActiveDevice: %v", err)
			}
			if deviceDecision.Allowed || !posture.Revoked || deviceDecision.Code != CodeDeviceRiskLocked {
				t.Fatalf("risky device posture=%#v decision=%#v", posture, deviceDecision)
			}
		})
	}
}

func TestStoreIntegrationTenantDeviceRequiresTenantContext(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 40)
	deviceID := integrationUUID(runID, 41)
	capability := fmt.Sprintf("tenant.device.use.%d", runID)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("tenant-device-identity-hash-%d", runID)), ActorTypeTenantMember, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, capability)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")

	store := NewStore(pool)
	_, noContextDecision, err := store.LookupActiveDevice(ctx, ActorBinding{
		ActorID:   actorID,
		ActorType: ActorTypeTenantMember,
	}, storeTestTenantA, integrationDeviceBindingProof(deviceID))
	if err != nil {
		t.Fatalf("LookupActiveDevice without tenant context: %v", err)
	}
	if noContextDecision.Allowed {
		t.Fatalf("tenant device lookup without tenant context was allowed: %#v", noContextDecision)
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		store := NewStore(tx)
		posture, decision, err := store.LookupActiveDevice(ctx, ActorBinding{
			ActorID:   actorID,
			ActorType: ActorTypeTenantMember,
		}, storeTestTenantA, integrationDeviceBindingProof(deviceID))
		if err != nil {
			return err
		}
		if !decision.Allowed || !posture.Trusted {
			return fmt.Errorf("tenant device lookup posture=%#v decision=%#v", posture, decision)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("tenant-context device lookup: %v", err)
	}
}

func assertCapabilityScopeRejected(t *testing.T, name string, insert func() error) {
	t.Helper()
	if err := insert(); err == nil {
		t.Fatalf("%s insert succeeded, want capability scope constraint failure", name)
	}
}

func authStoreIntegrationPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()

	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		if authStoreIntegrationDBRequired(t) {
			t.Fatalf("ZAPNA_TEST_DATABASE_URL is required for %s; required integration verification must not skip", t.Name())
		}
		t.Skip("ZAPNA_TEST_DATABASE_URL is required for auth step-up store integration tests")
	}

	ctx := context.Background()
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("goose.SetDialect: %v", err)
	}
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	assertIntegrationRoleEnforcesRLS(t, ctx, sqlDB)

	schema := freshIntegrationSchemaName(t)
	if _, err := sqlDB.ExecContext(ctx, "CREATE SCHEMA "+quoteIdentifier(schema)); err != nil {
		t.Fatalf("create fresh integration schema %s: %v", schema, err)
	}
	t.Cleanup(func() {
		cleanupDB, err := sql.Open("pgx", dsn)
		if err != nil {
			t.Logf("open cleanup DB for %s: %v", schema, err)
			return
		}
		defer cleanupDB.Close()
		if _, err := cleanupDB.ExecContext(context.Background(), "DROP SCHEMA IF EXISTS "+quoteIdentifier(schema)+" CASCADE"); err != nil {
			t.Logf("drop fresh integration schema %s: %v", schema, err)
		}
	})
	if _, err := sqlDB.ExecContext(ctx, "SET search_path = "+quoteIdentifier(schema)); err != nil {
		t.Fatalf("set fresh integration schema search_path: %v", err)
	}
	assertFreshIntegrationSchema(t, ctx, sqlDB)

	migrationDir := filepath.Join("..", "..", "migrations")
	if err := goose.Up(sqlDB, migrationDir); err != nil {
		t.Fatalf("goose.Up: %v", err)
	}
	assertV2026MigrationApplied(t, ctx, sqlDB)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("pgxpool.ParseConfig: %v", err)
	}
	poolConfig.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatalf("pgxpool.NewWithConfig: %v", err)
	}
	t.Cleanup(pool.Close)
	return ctx, pool
}

func freshIntegrationSchemaName(t *testing.T) string {
	t.Helper()
	name := strings.ToLower(t.Name())
	replacer := strings.NewReplacer("/", "_", " ", "_", "-", "_")
	name = replacer.Replace(name)
	var builder strings.Builder
	for _, char := range name {
		if char >= 'a' && char <= 'z' || char >= '0' && char <= '9' || char == '_' {
			builder.WriteRune(char)
		}
	}
	return fmt.Sprintf("v2026_it_%d_%s", time.Now().UTC().UnixNano(), builder.String())
}

func assertFreshIntegrationSchema(t *testing.T, ctx context.Context, dbConn *sql.DB) {
	t.Helper()

	var hasGooseVersionTable bool
	if err := dbConn.QueryRowContext(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_class c
		  JOIN pg_namespace n ON n.oid = c.relnamespace
		  WHERE n.nspname = current_schema()
		    AND c.relname = 'goose_db_version'
		    AND c.relkind IN ('r', 'p')
		)
	`).Scan(&hasGooseVersionTable); err != nil {
		t.Fatalf("read fresh integration schema goose metadata: %v", err)
	}
	if hasGooseVersionTable {
		t.Fatalf("fresh integration schema unexpectedly has goose_db_version before migrations")
	}
}

func authStoreIntegrationDBRequired(t *testing.T) bool {
	if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") == "1" {
		return true
	}
	runFlag := flag.Lookup("test.run")
	if runFlag == nil {
		return false
	}
	pattern := runFlag.Value.String()
	return strings.Contains(pattern, "Integration") ||
		strings.Contains(pattern, "RLS") ||
		strings.Contains(pattern, "TestSecurityEventIntegration") ||
		strings.Contains(pattern, "TestStoreIntegration") ||
		strings.Contains(pattern, "TestSessionStoreIntegration") ||
		strings.Contains(pattern, "TestSessionRLS") ||
		strings.Contains(pattern, "TestStepUpProofIntegration") ||
		strings.Contains(pattern, "TestTokenConsumeIntegration") ||
		strings.Contains(pattern, "TestPhoneRiskIntegration") ||
		strings.Contains(pattern, "TestSupportRecoveryIntegration") ||
		strings.Contains(pattern, "TestDecisionStoreIntegration") ||
		strings.Contains(pattern, "TestChallengeStoreIntegration") ||
		strings.Contains(pattern, "TestTwoPersonIntegration")
}

func assertIntegrationRoleEnforcesRLS(t *testing.T, ctx context.Context, dbConn *sql.DB) {
	t.Helper()

	var isSuperuser bool
	var bypassesRLS bool
	if err := dbConn.QueryRowContext(ctx, `
		SELECT rolsuper, rolbypassrls
		FROM pg_roles
		WHERE rolname = current_user
	`).Scan(&isSuperuser, &bypassesRLS); err != nil {
		t.Fatalf("read integration database role privileges: %v", err)
	}
	if isSuperuser || bypassesRLS {
		t.Fatalf("ZAPNA_TEST_DATABASE_URL must use a role without SUPERUSER or BYPASSRLS; superuser=%t bypassrls=%t", isSuperuser, bypassesRLS)
	}
}

func assertV2026MigrationApplied(t *testing.T, ctx context.Context, dbConn *sql.DB) {
	t.Helper()

	for _, version := range []int64{202606290053, 202606290054, 202606290055, 202606290056, 202606290057, 202606290058} {
		assertGooseVersionApplied(t, ctx, dbConn, version)
	}

	for _, table := range []string{"auth_actor_capability", "auth_proof_send_decision", "auth_otp_verified_handoff", "auth_device_binding_tenant_access", "auth_security_event", "auth_step_up_challenge", "auth_two_person_approval", "auth_support_recovery_case"} {
		assertTableExists(t, ctx, dbConn, table)
	}
}

func assertGooseVersionApplied(t *testing.T, ctx context.Context, dbConn *sql.DB, version int64) {
	t.Helper()

	var versionApplied bool
	if err := dbConn.QueryRowContext(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM goose_db_version
		  WHERE version_id = $1
		    AND is_applied
		)
	`, version).Scan(&versionApplied); err != nil {
		t.Fatalf("read goose V2-026 migration version %d: %v", version, err)
	}
	if !versionApplied {
		t.Fatalf("goose version %d is not marked applied", version)
	}
}

func assertTableExists(t *testing.T, ctx context.Context, dbConn *sql.DB, table string) {
	t.Helper()

	var tableExists bool
	if err := dbConn.QueryRowContext(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_class c
		  JOIN pg_namespace n ON n.oid = c.relnamespace
		  WHERE n.nspname = current_schema()
		    AND c.relname = $1
		    AND c.relkind IN ('r', 'p', 'v', 'm')
		)
	`, table).Scan(&tableExists); err != nil {
		t.Fatalf("read V2-026 table metadata for %s: %v", table, err)
	}
	if !tableExists {
		t.Fatalf("%s table missing after Goose migration", table)
	}
}

func insertAuthActorIdentity(t *testing.T, ctx context.Context, pool *pgxpool.Pool, actorID string, identityHash []byte, actorType ActorType, status string) {
	t.Helper()
	_, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (
		  actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, now(), now())
	`, actorID, identityHash, actorType, status)
	if err != nil {
		t.Fatalf("insert auth_actor_identity: %v", err)
	}
}

func insertTenantCapability(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID string, actorID string, capability string) {
	t.Helper()
	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  tenantID,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_actor_capability (
			  actor_id, tenant_id, capability, source, status, granted_at
			)
			VALUES ($1, $2, $3, 'tenant_membership', 'active', now())
		`, actorID, tenantID, capability)
		return err
	})
	if err != nil {
		t.Fatalf("insert tenant capability for %s: %v", tenantID, err)
	}
}

func insertPlatformCaseCapability(t *testing.T, ctx context.Context, pool *pgxpool.Pool, actorID string, caseID string, capability string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.session.read_any",
		RequestID: storeTestRequest,
		ActorID:   "platform-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_actor_capability (
			  actor_id, tenant_id, capability, source, status, case_id, granted_at
			)
			VALUES ($1, NULL, $2, 'support_case', 'active', $3, now())
		`, actorID, capability, caseID)
		return err
	})
	if err != nil {
		t.Fatalf("insert platform case capability: %v", err)
	}
}

func insertDeviceBinding(t *testing.T, ctx context.Context, pool *pgxpool.Pool, actorID string, deviceID string, status string, attestationStatus string) {
	t.Helper()
	err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.device_binding.seed",
		RequestID: storeTestRequest,
		ActorID:   "service:auth-step-up-test",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_device_binding (
			  id, actor_id, client_surface, binding_secret_hash, attestation_status,
			  app_version, runtime_version, status, last_seen_ip_hash, last_seen_at
			)
			VALUES ($1, $2, 'customer_app', $3, $4, '1.0.0', '1.0.0', $5, $6, now())
		`, deviceID, actorID, testDigest("device-secret-hash:"+deviceID), attestationStatus, status, testDigest("ip-hash:"+deviceID))
		return err
	})
	if err != nil {
		t.Fatalf("insert auth_device_binding: %v", err)
	}
}

func integrationDeviceBindingProof(deviceID string) DeviceBindingProof {
	return DeviceBindingProof{DeviceBindingID: deviceID, SecretHash: testDigest("device-secret-hash:" + deviceID)}
}

func integrationUUID(runID int64, suffix int64) string {
	value := (runID + suffix) & 0xffffffffffff
	return fmt.Sprintf("02600000-0000-4000-8000-%012x", value)
}
