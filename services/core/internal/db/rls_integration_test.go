package db

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func TestRLSTenantIsolation(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	runID := time.Now().UTC().Format("20060102T150405.000000000")
	scope := "test.rls.v1." + runID
	keyA := "rls-key-a-" + runID
	keyB := "rls-key-b-" + runID
	insertIdempotencyFixture(t, ctx, pool, testTenantA, scope, keyA)
	insertIdempotencyFixture(t, ctx, pool, testTenantB, scope, keyB)

	var noContextCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM idempotency_record WHERE scope = $1", scope).Scan(&noContextCount); err != nil {
		t.Fatalf("select without tenant context: %v", err)
	}
	if noContextCount != 0 {
		t.Fatalf("select without tenant context returned %d rows, want 0", noContextCount)
	}

	var tenantACount int
	if err := WithTenant(ctx, pool, TenantContext{TenantID: testTenantA, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM idempotency_record WHERE scope = $1", scope).Scan(&tenantACount)
	}); err != nil {
		t.Fatalf("tenant A select: %v", err)
	}
	if tenantACount != 1 {
		t.Fatalf("tenant A permissive select returned %d rows, want 1", tenantACount)
	}

	var updatedB int
	if err := WithTenant(ctx, pool, TenantContext{TenantID: testTenantA, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, "UPDATE idempotency_record SET state = 'completed', response_status = 200, response_body = '{}'::jsonb, updated_at = now() WHERE scope = $1 AND key = $2 RETURNING 1", scope, keyB).Scan(&updatedB)
	}); err != nil && err != pgx.ErrNoRows {
		t.Fatalf("tenant A update tenant B row: %v", err)
	}
	if updatedB != 0 {
		t.Fatalf("tenant A updated tenant B rows = %d, want 0", updatedB)
	}

	if err := WithTenant(ctx, pool, TenantContext{TenantID: testTenantA, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
		var visible int
		return tx.QueryRow(ctx, "SELECT count(*) FROM idempotency_record WHERE scope = $1", scope).Scan(&visible)
	}); err != nil {
		t.Fatalf("tenant context transaction: %v", err)
	}
	var afterContextCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM idempotency_record WHERE scope = $1", scope).Scan(&afterContextCount); err != nil {
		t.Fatalf("select after tenant transaction: %v", err)
	}
	if afterContextCount != 0 {
		t.Fatalf("tenant context leaked into pooled transaction: got %d rows without context", afterContextCount)
	}
}

func TestRLSBaseTableMetadata(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	for _, table := range []string{"idempotency_record", "api_audit_log"} {
		var enabled, forced bool
		err := pool.QueryRow(ctx, `
			SELECT relrowsecurity, relforcerowsecurity
			FROM pg_class
			WHERE oid = $1::regclass
		`, table).Scan(&enabled, &forced)
		if err != nil {
			t.Fatalf("read RLS metadata for %s: %v", table, err)
		}
		if !enabled || !forced {
			t.Fatalf("%s RLS enabled=%v forced=%v, want both true", table, enabled, forced)
		}
	}
}

func TestRLSAPIAuditLogTenantIsolation(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	runID := time.Now().UTC().Format("20060102T150405.000000000")
	action := "test.audit.rls." + runID
	auditSuffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	auditA := "aaaaaaaa-aaaa-4aaa-8aaa-" + auditSuffix
	auditB := "bbbbbbbb-bbbb-4bbb-8bbb-" + auditSuffix
	insertAuditFixture(t, ctx, pool, auditA, testTenantA, action)
	insertAuditFixture(t, ctx, pool, auditB, testTenantB, action)

	var noContextCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM api_audit_log WHERE action = $1", action).Scan(&noContextCount); err != nil {
		t.Fatalf("select audit without tenant context: %v", err)
	}
	if noContextCount != 0 {
		t.Fatalf("select audit without tenant context returned %d rows, want 0", noContextCount)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO api_audit_log (
			id, tenant_id, request_id, actor_type, actor_id, action, decision,
			retention_class, created_at
		)
		VALUES (
			'cccccccc-cccc-4ccc-8ccc-cccccccccccc', $1, $2, 'operator', $3,
			$4, 'allow', 'security', now()
		)
	`, testTenantA, testRequest, testActor, action)
	if err == nil {
		t.Fatalf("insert audit without tenant context succeeded, want RLS denial")
	}

	var tenantACount int
	if err := WithTenant(ctx, pool, TenantContext{TenantID: testTenantA, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM api_audit_log WHERE action = $1", action).Scan(&tenantACount)
	}); err != nil {
		t.Fatalf("tenant A audit select: %v", err)
	}
	if tenantACount != 1 {
		t.Fatalf("tenant A audit permissive select returned %d rows, want 1", tenantACount)
	}

	var tenantBVisible int
	if err := WithTenant(ctx, pool, TenantContext{TenantID: testTenantA, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM api_audit_log WHERE id = $1", auditB).Scan(&tenantBVisible)
	}); err != nil {
		t.Fatalf("tenant A read tenant B audit: %v", err)
	}
	if tenantBVisible != 0 {
		t.Fatalf("tenant A saw tenant B audit rows = %d, want 0", tenantBVisible)
	}

	var updatedB int
	if err := WithTenant(ctx, pool, TenantContext{TenantID: testTenantA, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, "UPDATE api_audit_log SET reason = 'cross-tenant update' WHERE id = $1 RETURNING 1", auditB).Scan(&updatedB)
	}); err != nil && err != pgx.ErrNoRows {
		t.Fatalf("tenant A update tenant B audit: %v", err)
	}
	if updatedB != 0 {
		t.Fatalf("tenant A updated tenant B audit rows = %d, want 0", updatedB)
	}

	var afterContextCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM api_audit_log WHERE action = $1", action).Scan(&afterContextCount); err != nil {
		t.Fatalf("select audit after tenant transaction: %v", err)
	}
	if afterContextCount != 0 {
		t.Fatalf("tenant context leaked into pooled audit transaction: got %d rows without context", afterContextCount)
	}
}

func TestRLSAPIAuditLogAllowsAuditedPlatformDenialInsert(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	runID := time.Now().UTC().Format("20060102T150405.000000000")
	auditID := "cccccccc-cccc-4ccc-8ccc-" + fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	err = WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "authorization.route.denied",
		RequestID: testRequest,
		ActorID:   "service:route-authorization",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_audit_log (
				id, tenant_id, request_id, actor_type, actor_id, action, decision,
				reason, retention_class, created_at
			)
			VALUES ($1, $2, $3, 'service', 'service:route-authorization',
				'authorization.route.denied', 'deny', $4, 'security', now())
		`, auditID, PlatformTenantID, testRequest, "tenant.required."+runID)
		return err
	})
	if err != nil {
		t.Fatalf("insert audited platform denial: %v", err)
	}

	deniedID := "dddddddd-dddd-4ddd-8ddd-" + fmt.Sprintf("%012x", (time.Now().UnixNano()+1)&0xffffffffffff)
	err = WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "api.unapproved_platform_action",
		RequestID: testRequest,
		ActorID:   "service:route-authorization",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_audit_log (
				id, tenant_id, request_id, actor_type, actor_id, action, decision,
				reason, retention_class, created_at
			)
			VALUES ($1, $2, $3, 'service', 'service:route-authorization',
				'api.unapproved_platform_action', 'deny', $4, 'security', now())
		`, deniedID, PlatformTenantID, testRequest, "tenant.required."+runID)
		return err
	})
	if err == nil {
		t.Fatalf("unapproved platform audit action inserted, want RLS denial")
	}

	providerAuditID := "eeeeeeee-eeee-4eee-8eee-" + fmt.Sprintf("%012x", (time.Now().UnixNano()+2)&0xffffffffffff)
	err = WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "webhook.provider_security.audit",
		RequestID: testRequest,
		ActorID:   "service:webhook-security-auditor",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_audit_log (
				id, tenant_id, request_id, actor_type, actor_id, capability, action,
				target_type, target_id, decision, reason, retention_class, created_at
			)
			VALUES (
				$1, $2, $3, 'system', 'service:webhook-security-auditor',
				'provider.webhook.security.audit', 'webhook.signature_invalid',
				'provider_webhook', 'testpay/acct_test', 'deny',
				'webhook.signature_invalid', 'security', now()
			)
		`, providerAuditID, PlatformTenantID, testRequest)
		return err
	})
	if err != nil {
		t.Fatalf("insert provider security platform audit: %v", err)
	}

	var providerVisibleWithPlatformContext int
	err = WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "webhook.provider_security.audit",
		RequestID: testRequest,
		ActorID:   "service:webhook-security-auditor",
	}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM api_audit_log
			WHERE id = $1::uuid
		`, providerAuditID).Scan(&providerVisibleWithPlatformContext)
	})
	if err != nil {
		t.Fatalf("read provider security platform audit: %v", err)
	}
	if providerVisibleWithPlatformContext != 1 {
		t.Fatalf("provider security platform audit visible with platform context = %d, want 1", providerVisibleWithPlatformContext)
	}

	var providerVisibleWithoutContext int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM api_audit_log
		WHERE id = $1::uuid
	`, providerAuditID).Scan(&providerVisibleWithoutContext); err != nil {
		t.Fatalf("read provider security platform audit without context: %v", err)
	}
	if providerVisibleWithoutContext != 0 {
		t.Fatalf("provider security platform audit visible without platform context = %d, want 0", providerVisibleWithoutContext)
	}
}

func TestRLSControlledWebhookAndRatePolicyQueries(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	receiptID := "55555555-5555-5555-5555-555555555555"
	var rows []SelectUnresolvedWebhookReceiptsRow
	if err := WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "webhook.receipt.insert",
		RequestID: testRequest,
		ActorID:   "service:webhook-receipt-store",
	}, func(ctx context.Context, tx Tx) error {
		_, err = tx.Exec(ctx, `
			INSERT INTO api_webhook_receipt (
				id, provider, provider_event_id, raw_body_hash, signature_status,
				provider_account_ref, resolved_tenant_id, object_ref_type, object_ref_id,
				state, error_code, request_id, received_at, created_at, updated_at
			)
			VALUES (
				$1, 'test_provider', 'event-' || extract(epoch from clock_timestamp())::text,
				'sha256:test-webhook-body', 'verified', 'acct_test', NULL, 'payment',
				'pay_test', 'tenant_unresolved', 'webhook.tenant_unresolved', $2,
				now() - interval '20 minutes', now(), now()
			)
			ON CONFLICT DO NOTHING
		`, receiptID, testRequest)
		if err != nil {
			return fmt.Errorf("insert unresolved webhook receipt: %w", err)
		}
		rows, err = New(tx).SelectUnresolvedWebhookReceipts(ctx, SelectUnresolvedWebhookReceiptsParams{OlderThan: time.Now().UTC()})
		if err != nil {
			return fmt.Errorf("select unresolved webhook receipts: %w", err)
		}
		return nil
	}); err != nil {
		t.Fatalf("platform webhook query: %v", err)
	}
	if len(rows) == 0 {
		t.Fatalf("unresolved webhook query returned no rows")
	}
	for _, row := range rows {
		if row.State != "tenant_unresolved" || row.ResolvedTenantID.Valid {
			t.Fatalf("unresolved receipt = %#v, want tenant_unresolved with NULL resolved tenant", row)
		}
	}

	policies, err := New(pool).ListRateLimitPolicies(ctx)
	if err != nil {
		t.Fatalf("list rate limit policies: %v", err)
	}
	if len(policies) < 10 {
		t.Fatalf("rate limit policies = %d, want at least 10 seeded base policies", len(policies))
	}
}

func TestRLSPlatformWebhookReceiptAccessIsPurposeBound(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	receiptID := "55555555-5555-4555-8555-" + suffix
	if err := WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "webhook.receipt.insert",
		RequestID: testRequest,
		ActorID:   "service:webhook-receipt-store",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_webhook_receipt (
				id, provider, provider_event_id, raw_body_hash, signature_status,
				provider_account_ref, resolved_tenant_id, object_ref_type, object_ref_id,
				state, error_code, request_id, received_at, created_at, updated_at
			)
			VALUES (
				$1, 'test_provider', $2, 'sha256:test-platform-purpose-bound',
				'verified', 'acct_test', NULL, 'payment', 'pay_test',
				'tenant_unresolved', 'webhook.tenant_unresolved', $3,
				now() - interval '20 minutes', now(), now()
			)
		`, receiptID, "event-purpose-bound-"+suffix, testRequest)
		return err
	}); err != nil {
		t.Fatalf("insert approved webhook fixture: %v", err)
	}

	var arbitraryPlatformVisible int
	if err := WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "test.webhook.unresolved.fixture",
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM api_webhook_receipt WHERE id = $1", receiptID).Scan(&arbitraryPlatformVisible)
	}); err != nil {
		t.Fatalf("arbitrary platform select: %v", err)
	}
	if arbitraryPlatformVisible != 0 {
		t.Fatalf("arbitrary platform action saw %d webhook receipt rows, want 0", arbitraryPlatformVisible)
	}

	err = WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "test.webhook.unresolved.fixture",
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_webhook_receipt (
				id, provider, provider_event_id, raw_body_hash, signature_status,
				provider_account_ref, state, error_code, request_id, received_at, created_at, updated_at
			)
			VALUES (
				$1, 'test_provider', $2, 'sha256:test-platform-purpose-bound-denied',
				'verified', 'acct_test', 'tenant_unresolved',
				'webhook.tenant_unresolved', $3, now(), now(), now()
			)
		`, "66666666-6666-4666-8666-"+suffix, "event-purpose-bound-denied-"+suffix, testRequest)
		return err
	})
	if err == nil {
		t.Fatalf("arbitrary platform action inserted webhook receipt, want RLS denial")
	}
}

func TestRLSWebhookReceiptTenantAccessIsReadOnly(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	receiptID := "77777777-7777-4777-8777-" + suffix
	if err := WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "webhook.receipt.insert",
		RequestID: testRequest,
		ActorID:   "service:webhook-receipt-store",
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_webhook_receipt (
				id, provider, provider_event_id, raw_body_hash, signature_status,
				provider_account_ref, resolved_tenant_id, object_ref_type, object_ref_id,
				state, error_code, request_id, received_at, created_at, updated_at
			)
			VALUES (
				$1, 'test_provider', $2, 'sha256:test-tenant-read-only',
				'verified', 'acct_test', $3, 'payment', 'pay_test',
				'tenant_resolved', NULL, $4, now() - interval '20 minutes', now(), now()
			)
		`, receiptID, "event-tenant-read-only-"+suffix, testTenantA, testRequest)
		return err
	}); err != nil {
		t.Fatalf("insert resolved webhook fixture: %v", err)
	}

	var tenantVisible int
	var tenantUpdated, tenantDeleted int64
	if err := WithTenant(ctx, pool, TenantContext{
		TenantID:  testTenantA,
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM api_webhook_receipt WHERE id = $1", receiptID).Scan(&tenantVisible); err != nil {
			return err
		}
		updateTag, err := tx.Exec(ctx, "UPDATE api_webhook_receipt SET state = 'processed', processed_at = now(), updated_at = now() WHERE id = $1", receiptID)
		if err != nil {
			return err
		}
		deleteTag, err := tx.Exec(ctx, "DELETE FROM api_webhook_receipt WHERE id = $1", receiptID)
		if err != nil {
			return err
		}
		tenantUpdated = updateTag.RowsAffected()
		tenantDeleted = deleteTag.RowsAffected()
		return nil
	}); err != nil {
		t.Fatalf("tenant webhook receipt DML probe: %v", err)
	}
	if tenantVisible != 1 {
		t.Fatalf("tenant visible webhook rows = %d, want 1 read-only row", tenantVisible)
	}
	if tenantUpdated != 0 || tenantDeleted != 0 {
		t.Fatalf("tenant webhook receipt DML updated=%d deleted=%d, want read-only access", tenantUpdated, tenantDeleted)
	}
}

func TestRLSIdempotencyCleanupPolicyRestrictsBroadMaintenanceQueries(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	now := time.Now().UTC()
	scope := "test.cleanup.rls." + now.Format("20060102T150405.000000000")
	insertCleanupFixture := func(key string, expiresAt time.Time, retentionHoldUntil any, reconciliationHoldUntil any) {
		t.Helper()
		err := WithTenant(ctx, pool, TenantContext{
			TenantID:  testTenantA,
			RequestID: testRequest,
			ActorID:   testActor,
		}, func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO idempotency_record (
					tenant_id, scope, key, request_hash, state, actor_type, actor_id,
					request_id, expires_at, retention_hold_until, reconciliation_hold_until,
					created_at, updated_at
				)
				VALUES (
					$1, $2, $3, 'sha256:cleanup-policy', 'completed', 'operator', $4,
					$5, $6, $7, $8, now() - interval '2 hours', now() - interval '2 hours'
				)
			`, testTenantA, scope, key, testActor, testRequest, expiresAt, retentionHoldUntil, reconciliationHoldUntil)
			return err
		})
		if err != nil {
			t.Fatalf("insert cleanup fixture %s: %v", key, err)
		}
	}
	insertCleanupFixture("cleanup-policy-eligible", now.Add(-2*time.Hour), nil, nil)
	insertCleanupFixture("cleanup-policy-retention-hold", now.Add(-2*time.Hour), now.Add(time.Hour), nil)
	insertCleanupFixture("cleanup-policy-reconciliation-hold", now.Add(-2*time.Hour), nil, now.Add(time.Hour))
	insertCleanupFixture("cleanup-policy-not-expired", now.Add(time.Hour), nil, nil)

	var tenantDeletedHeld int64
	if err := WithTenant(ctx, pool, TenantContext{
		TenantID:  testTenantA,
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		tag, err := tx.Exec(ctx, "DELETE FROM idempotency_record WHERE scope = $1 AND key = 'cleanup-policy-retention-hold'", scope)
		if err != nil {
			return err
		}
		tenantDeletedHeld = tag.RowsAffected()
		return nil
	}); err != nil {
		t.Fatalf("tenant held idempotency delete probe: %v", err)
	}
	if tenantDeletedHeld != 0 {
		t.Fatalf("tenant deleted held idempotency rows = %d, want 0", tenantDeletedHeld)
	}

	var visibleUnderBroadQuery int
	var deletedUnderBroadQuery int64
	if err := WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "api.idempotency_cleanup.delete",
		RequestID: testRequest,
		ActorID:   "service:storefront-api-base-jobs",
	}, func(ctx context.Context, tx Tx) error {
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM idempotency_record WHERE scope = $1", scope).Scan(&visibleUnderBroadQuery); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, "DELETE FROM idempotency_record WHERE scope = $1", scope)
		if err != nil {
			return err
		}
		deletedUnderBroadQuery = tag.RowsAffected()
		return nil
	}); err != nil {
		t.Fatalf("cleanup broad maintenance query: %v", err)
	}
	if visibleUnderBroadQuery != 1 {
		t.Fatalf("cleanup RLS visible rows = %d, want only one eligible expired row", visibleUnderBroadQuery)
	}
	if deletedUnderBroadQuery != 1 {
		t.Fatalf("cleanup RLS deleted rows = %d, want only one eligible expired row", deletedUnderBroadQuery)
	}

	var remaining int
	if err := WithTenant(ctx, pool, TenantContext{
		TenantID:  testTenantA,
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM idempotency_record WHERE scope = $1", scope).Scan(&remaining)
	}); err != nil {
		t.Fatalf("tenant count remaining cleanup rows: %v", err)
	}
	if remaining != 3 {
		t.Fatalf("remaining cleanup rows = %d, want held and fresh rows preserved", remaining)
	}
}

func TestRLSV2004QueryMethods(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	runID := time.Now().UTC().Format("20060102T150405.000000000")
	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	scope := "test.query.v1"
	key := "idem-query-" + suffix
	requestHash := "sha256:query-" + suffix
	mismatchHash := "sha256:mismatch-" + suffix

	if err := WithTenant(ctx, pool, TenantContext{TenantID: testTenantA, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
		queries := New(tx)
		inserted, err := queries.InsertIdempotencyRecord(ctx, InsertIdempotencyRecordParams{
			TenantID:     testTenantA,
			Scope:        scope,
			Key:          key,
			RequestHash:  requestHash,
			State:        "in_progress",
			ResourceType: sql.NullString{String: "query_fixture", Valid: true},
			ResourceID:   sql.NullString{String: "resource-" + suffix, Valid: true},
			ActorType:    "operator",
			ActorID:      testActor,
			RequestID:    testRequest,
			ExpiresAt:    time.Now().UTC().Add(24 * time.Hour),
			CreatedAt:    time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
		})
		if err != nil {
			return fmt.Errorf("insert idempotency record: %w", err)
		}
		if inserted.State != "in_progress" || inserted.Key != key {
			return fmt.Errorf("inserted idempotency record = %#v", inserted)
		}

		replay, err := queries.LookupIdempotencyReplay(ctx, LookupIdempotencyReplayParams{
			TenantID:    testTenantA,
			Scope:       scope,
			Key:         key,
			RequestHash: requestHash,
		})
		if err != nil {
			return fmt.Errorf("lookup idempotency replay: %w", err)
		}
		if replay.RequestHash != requestHash {
			return fmt.Errorf("replay request hash = %q, want %q", replay.RequestHash, requestHash)
		}

		mismatch, err := queries.LookupIdempotencyMismatch(ctx, LookupIdempotencyMismatchParams{
			TenantID:    testTenantA,
			Scope:       scope,
			Key:         key,
			RequestHash: mismatchHash,
		})
		if err != nil {
			return fmt.Errorf("lookup idempotency mismatch: %w", err)
		}
		if mismatch.RequestHash == mismatchHash {
			return fmt.Errorf("mismatch lookup returned same request hash")
		}

		completed, err := queries.CompleteIdempotencyRecord(ctx, CompleteIdempotencyRecordParams{
			TenantID:       testTenantA,
			Scope:          scope,
			Key:            key,
			RequestHash:    requestHash,
			ResponseStatus: 201,
			ResponseBody:   []byte(`{"ok":true}`),
			UpdatedAt:      time.Now().UTC(),
		})
		if err != nil {
			return fmt.Errorf("complete idempotency record: %w", err)
		}
		if completed.State != "completed" || !completed.ResponseStatus.Valid || completed.ResponseStatus.Int32 != 201 || !completed.ResponseBody.Valid {
			return fmt.Errorf("completed idempotency record = %#v", completed)
		}

		if err := queries.AppendAPIAuditLog(ctx, AppendAPIAuditLogParams{
			ID:               "dddddddd-dddd-4ddd-8ddd-" + suffix,
			TenantID:         testTenantA,
			RequestID:        testRequest,
			TraceID:          sql.NullString{String: "trace-" + suffix, Valid: true},
			ActorType:        "operator",
			ActorID:          testActor,
			Capability:       sql.NullString{String: "tenant.audit.write", Valid: true},
			Action:           "test.query.audit." + runID,
			Decision:         "allow",
			Reason:           sql.NullString{String: "query coverage", Valid: true},
			IdempotencyScope: sql.NullString{String: scope, Valid: true},
			IdempotencyKey:   sql.NullString{String: key, Valid: true},
			SafeNew:          []byte(`{"state":"completed"}`),
			RetentionClass:   "security",
			CreatedAt:        time.Now().UTC(),
		}); err != nil {
			return fmt.Errorf("append api audit log: %w", err)
		}
		return nil
	}); err != nil {
		t.Fatalf("tenant query methods: %v", err)
	}

	if err := WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "webhook.receipt.insert",
		RequestID: testRequest,
		ActorID:   "service:webhook-receipt-store",
	}, func(ctx context.Context, tx Tx) error {
		queries := New(tx)
		receipt, err := queries.InsertWebhookReceipt(ctx, InsertWebhookReceiptParams{
			ID:                 "eeeeeeee-eeee-4eee-8eee-" + suffix,
			Provider:           "storefront-test",
			ProviderEventID:    sql.NullString{String: "evt-" + suffix, Valid: true},
			RawBodyHash:        "sha256:webhook-" + suffix,
			SignatureStatus:    "verified",
			ProviderAccountRef: "acct_test",
			State:              "tenant_unresolved",
			ErrorCode:          sql.NullString{String: "webhook.tenant_unresolved", Valid: true},
			RequestID:          testRequest,
			ReceivedAt:         time.Now().UTC().Add(-20 * time.Minute),
			CreatedAt:          time.Now().UTC(),
			UpdatedAt:          time.Now().UTC(),
		})
		if err != nil {
			return fmt.Errorf("insert webhook receipt: %w", err)
		}

		unresolved, err := queries.SelectUnresolvedWebhookReceipts(ctx, SelectUnresolvedWebhookReceiptsParams{OlderThan: time.Now().UTC()})
		if err != nil {
			return fmt.Errorf("select unresolved webhook receipts: %w", err)
		}
		foundReceipt := false
		for _, row := range unresolved {
			if row.ID == receipt.ID {
				foundReceipt = true
				break
			}
		}
		if !foundReceipt {
			return fmt.Errorf("unresolved webhook selection did not include inserted receipt %s", receipt.ID)
		}
		return nil
	}); err != nil {
		t.Fatalf("platform webhook insert/query methods: %v", err)
	}

	if err := WithPlatformGlobal(ctx, pool, PlatformContext{
		TenantID:  PlatformTenantID,
		Action:    "webhook.receipt.update_state",
		RequestID: testRequest,
		ActorID:   "service:webhook-receipt-store",
	}, func(ctx context.Context, tx Tx) error {
		queries := New(tx)
		updatedReceipt, err := queries.UpdateWebhookReceiptState(ctx, UpdateWebhookReceiptStateParams{
			ID:          "eeeeeeee-eeee-4eee-8eee-" + suffix,
			State:       "dead_lettered",
			ErrorCode:   sql.NullString{String: "webhook.processing_failed", Valid: true},
			ProcessedAt: sql.NullTime{Time: time.Now().UTC(), Valid: true},
			UpdatedAt:   time.Now().UTC(),
		})
		if err != nil {
			return fmt.Errorf("update webhook receipt state: %w", err)
		}
		if updatedReceipt.State != "dead_lettered" || !updatedReceipt.ProcessedAt.Valid {
			return fmt.Errorf("updated webhook receipt = %#v", updatedReceipt)
		}
		return nil
	}); err != nil {
		t.Fatalf("platform webhook update methods: %v", err)
	}

	policies, err := New(pool).ListRateLimitPolicies(ctx)
	if err != nil {
		t.Fatalf("list rate limit policies: %v", err)
	}
	if len(policies) < 10 {
		t.Fatalf("rate limit policies = %d, want at least 10", len(policies))
	}
	version, err := New(pool).GetRateLimitPolicyVersion(ctx, "customer.read.default.v1")
	if err != nil {
		t.Fatalf("get rate limit policy version: %v", err)
	}
	if version != 1 {
		t.Fatalf("customer.read.default.v1 policy version = %d, want 1", version)
	}
}

func TestV2024CatalogRLS(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	storeA := testTenantA
	outletA := "aaaaaaaa-aaaa-4aaa-8aaa-" + suffix
	outletOther := "bbbbbbbb-bbbb-4bbb-8bbb-" + suffix
	storeB := testTenantB
	outletB := "cccccccc-cccc-4ccc-8ccc-" + suffix
	sourceImportRunID := "77777777-7777-4777-8777-" + suffix

	fixtureA := v2024CatalogFixture{
		tenantID:          testTenantA,
		storeID:           storeA,
		outletID:          outletA,
		categoryID:        "11111111-aaaa-4aaa-8aaa-" + suffix,
		productID:         "22222222-aaaa-4aaa-8aaa-" + suffix,
		listingID:         "33333333-aaaa-4aaa-8aaa-" + suffix,
		stockSnapshotID:   "44444444-aaaa-4aaa-8aaa-" + suffix,
		publishLedgerID:   "55555555-aaaa-4aaa-8aaa-" + suffix,
		sourceImportRunID: sourceImportRunID,
		displayName:       "Tenant A rice " + suffix,
	}
	fixtureOtherOutlet := v2024CatalogFixture{
		tenantID:          testTenantA,
		storeID:           storeA,
		outletID:          outletOther,
		categoryID:        "11111111-bbbb-4bbb-8bbb-" + suffix,
		productID:         "22222222-bbbb-4bbb-8bbb-" + suffix,
		listingID:         "33333333-bbbb-4bbb-8bbb-" + suffix,
		stockSnapshotID:   "44444444-bbbb-4bbb-8bbb-" + suffix,
		publishLedgerID:   "55555555-bbbb-4bbb-8bbb-" + suffix,
		sourceImportRunID: sourceImportRunID,
		displayName:       "Tenant A other outlet rice " + suffix,
	}
	fixtureB := v2024CatalogFixture{
		tenantID:          testTenantB,
		storeID:           storeB,
		outletID:          outletB,
		categoryID:        "11111111-cccc-4ccc-8ccc-" + suffix,
		productID:         "22222222-cccc-4ccc-8ccc-" + suffix,
		listingID:         "33333333-cccc-4ccc-8ccc-" + suffix,
		stockSnapshotID:   "44444444-cccc-4ccc-8ccc-" + suffix,
		publishLedgerID:   "55555555-cccc-4ccc-8ccc-" + suffix,
		sourceImportRunID: sourceImportRunID,
		displayName:       "Tenant B rice " + suffix,
	}
	fixtureNoStock := v2024CatalogFixture{
		tenantID:          testTenantA,
		storeID:           storeA,
		outletID:          outletA,
		categoryID:        fixtureA.categoryID,
		productID:         "22222222-dddd-4ddd-8ddd-" + suffix,
		listingID:         "33333333-dddd-4ddd-8ddd-" + suffix,
		stockSnapshotID:   "44444444-dddd-4ddd-8ddd-" + suffix,
		publishLedgerID:   "55555555-dddd-4ddd-8ddd-" + suffix,
		sourceImportRunID: "88888888-7777-4777-8777-" + suffix,
		displayName:       "Tenant A no stock item",
		skipStock:         true,
	}
	fixtureDraft := v2024CatalogFixture{
		tenantID:          testTenantA,
		storeID:           storeA,
		outletID:          outletA,
		categoryID:        fixtureA.categoryID,
		productID:         "22222222-eeee-4eee-8eee-" + suffix,
		listingID:         "33333333-eeee-4eee-8eee-" + suffix,
		stockSnapshotID:   "44444444-eeee-4eee-8eee-" + suffix,
		publishLedgerID:   "55555555-eeee-4eee-8eee-" + suffix,
		sourceImportRunID: "99999999-7777-4777-8777-" + suffix,
		displayName:       "Tenant A draft item",
		listingStatus:     "draft",
		skipStock:         true,
	}

	insertV2024CatalogFixture(t, ctx, pool, fixtureA)
	insertV2024CatalogFixture(t, ctx, pool, fixtureNoStock)
	insertV2024CatalogFixture(t, ctx, pool, fixtureDraft)
	insertV2024CatalogFixture(t, ctx, pool, fixtureOtherOutlet)
	insertV2024CatalogFixture(t, ctx, pool, fixtureB)

	var noContextCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM listing WHERE listing_id = $1", fixtureA.listingID).Scan(&noContextCount); err != nil {
		t.Fatalf("select V2-024 listing without tenant context: %v", err)
	}
	if noContextCount != 0 {
		t.Fatalf("select V2-024 listing without tenant context returned %d rows, want 0", noContextCount)
	}

	if err := WithTenant(ctx, pool, TenantContext{TenantID: testTenantA, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
		queries := New(tx)
		categories, err := queries.ListPublishedCategories(ctx, ListPublishedCategoriesParams{
			TenantID:   testTenantA,
			StoreID:    storeA,
			OutletID:   outletA,
			LimitCount: 10,
		})
		if err != nil {
			return fmt.Errorf("list published categories: %w", err)
		}
		if len(categories) != 1 || categories[0].CategoryID != fixtureA.categoryID {
			return fmt.Errorf("published categories = %#v, want fixture category", categories)
		}

		listings, err := queries.ListPublishedListings(ctx, ListPublishedListingsParams{
			TenantID:   testTenantA,
			StoreID:    storeA,
			OutletID:   outletA,
			SearchText: suffix,
			LimitCount: 10,
		})
		if err != nil {
			return fmt.Errorf("list published listings: %w", err)
		}
		if len(listings) != 1 || listings[0].ListingID != fixtureA.listingID || listings[0].SellingPricePaise.Int32 != 9900 {
			return fmt.Errorf("published listings = %#v, want fixture listing with paise price", listings)
		}

		snapshot, err := queries.ReadCheckoutListingSnapshot(ctx, ReadCheckoutListingSnapshotParams{
			TenantID:               testTenantA,
			StoreID:                storeA,
			OutletID:               outletA,
			ListingID:              fixtureA.listingID,
			ExpectedListingVersion: 1,
		})
		if err != nil {
			return fmt.Errorf("read checkout listing snapshot: %w", err)
		}
		if snapshot.QuantityAvailable.String != "4.000" || snapshot.StockState.String != "in_stock" {
			return fmt.Errorf("checkout snapshot = %#v, want published stock", snapshot)
		}
		noStockSnapshot, err := queries.ReadCheckoutListingSnapshot(ctx, ReadCheckoutListingSnapshotParams{
			TenantID:               testTenantA,
			StoreID:                storeA,
			OutletID:               outletA,
			ListingID:              fixtureNoStock.listingID,
			ExpectedListingVersion: 1,
		})
		if err != nil {
			return fmt.Errorf("read checkout listing snapshot without stock: %w", err)
		}
		if noStockSnapshot.ListingID != fixtureNoStock.listingID ||
			noStockSnapshot.QuantityAvailable.Valid || noStockSnapshot.StockState.Valid ||
			noStockSnapshot.StockVersion.Valid || noStockSnapshot.FreshnessAt.Valid {
			return fmt.Errorf("checkout snapshot without stock = %#v, want listing with unknown stock", noStockSnapshot)
		}

		ledgers, err := queries.GetCatalogPublishLedgersBySourceImportRun(ctx, GetCatalogPublishLedgersBySourceImportRunParams{
			TenantID:          testTenantA,
			StoreID:           storeA,
			OutletID:          outletA,
			SourceImportRunID: sourceImportRunID,
		})
		if err != nil {
			return fmt.Errorf("lookup publish ledger: %w", err)
		}
		if len(ledgers) != 1 || ledgers[0].PublishLedgerID != fixtureA.publishLedgerID {
			return fmt.Errorf("publish ledgers = %#v, want fixture ledger", ledgers)
		}

		_, err = queries.UpdateListingVisibility(ctx, UpdateListingVisibilityParams{
			TenantID:       testTenantA,
			StoreID:        storeA,
			OutletID:       outletA,
			ListingID:      fixtureA.listingID,
			CurrentVersion: 1,
			Status:         "draft",
			IsOrderable:    false,
			UpdatedAt:      time.Now().UTC(),
		})
		if err != pgx.ErrNoRows {
			return fmt.Errorf("visibility update to draft err = %v, want pgx.ErrNoRows", err)
		}

		hidden, err := queries.UpdateListingVisibility(ctx, UpdateListingVisibilityParams{
			TenantID:       testTenantA,
			StoreID:        storeA,
			OutletID:       outletA,
			ListingID:      fixtureA.listingID,
			CurrentVersion: 1,
			Status:         "hidden",
			IsOrderable:    false,
			UpdatedAt:      time.Now().UTC(),
		})
		if err != nil {
			return fmt.Errorf("hide published listing: %w", err)
		}
		if hidden.Status != "hidden" || hidden.IsOrderable || hidden.Version != 2 {
			return fmt.Errorf("hidden listing = %#v, want hidden version 2", hidden)
		}

		_, err = queries.UpdateListingVisibility(ctx, UpdateListingVisibilityParams{
			TenantID:       testTenantA,
			StoreID:        storeA,
			OutletID:       outletA,
			ListingID:      fixtureA.listingID,
			CurrentVersion: 2,
			Status:         "archived",
			IsOrderable:    false,
			UpdatedAt:      time.Now().UTC(),
		})
		if err != pgx.ErrNoRows {
			return fmt.Errorf("visibility update to archived err = %v, want pgx.ErrNoRows", err)
		}

		unhidden, err := queries.UpdateListingVisibility(ctx, UpdateListingVisibilityParams{
			TenantID:       testTenantA,
			StoreID:        storeA,
			OutletID:       outletA,
			ListingID:      fixtureA.listingID,
			CurrentVersion: 2,
			Status:         "published",
			IsOrderable:    true,
			UpdatedAt:      time.Now().UTC(),
		})
		if err != nil {
			return fmt.Errorf("unhide listing: %w", err)
		}
		if unhidden.Status != "published" || !unhidden.IsOrderable || unhidden.Version != 3 {
			return fmt.Errorf("unhidden listing = %#v, want published orderable version 3", unhidden)
		}

		paused, err := queries.UpdateListingVisibility(ctx, UpdateListingVisibilityParams{
			TenantID:       testTenantA,
			StoreID:        storeA,
			OutletID:       outletA,
			ListingID:      fixtureA.listingID,
			CurrentVersion: 3,
			Status:         "published",
			IsOrderable:    false,
			UpdatedAt:      time.Now().UTC(),
		})
		if err != nil {
			return fmt.Errorf("pause listing ordering: %w", err)
		}
		if paused.Status != "published" || paused.IsOrderable || paused.Version != 4 {
			return fmt.Errorf("paused listing = %#v, want published non-orderable version 4", paused)
		}

		_, err = queries.UpdateListingVisibility(ctx, UpdateListingVisibilityParams{
			TenantID:       testTenantA,
			StoreID:        storeA,
			OutletID:       outletA,
			ListingID:      fixtureA.listingID,
			CurrentVersion: 4,
			Status:         "published",
			IsOrderable:    false,
			UpdatedAt:      time.Now().UTC(),
		})
		if err != pgx.ErrNoRows {
			return fmt.Errorf("replayed pause listing ordering err = %v, want pgx.ErrNoRows", err)
		}

		resumed, err := queries.UpdateListingVisibility(ctx, UpdateListingVisibilityParams{
			TenantID:       testTenantA,
			StoreID:        storeA,
			OutletID:       outletA,
			ListingID:      fixtureA.listingID,
			CurrentVersion: 4,
			Status:         "published",
			IsOrderable:    true,
			UpdatedAt:      time.Now().UTC(),
		})
		if err != nil {
			return fmt.Errorf("resume listing ordering: %w", err)
		}
		if resumed.Status != "published" || !resumed.IsOrderable || resumed.Version != 5 {
			return fmt.Errorf("resumed listing = %#v, want published orderable version 5", resumed)
		}

		_, err = queries.UpdateListingVisibility(ctx, UpdateListingVisibilityParams{
			TenantID:       testTenantA,
			StoreID:        storeA,
			OutletID:       outletA,
			ListingID:      fixtureDraft.listingID,
			CurrentVersion: 1,
			Status:         "published",
			IsOrderable:    true,
			UpdatedAt:      time.Now().UTC(),
		})
		if err != pgx.ErrNoRows {
			return fmt.Errorf("draft visibility publish err = %v, want pgx.ErrNoRows", err)
		}

		if err := tx.QueryRow(ctx, "SELECT count(*) FROM listing WHERE listing_id = $1", fixtureB.listingID).Scan(&noContextCount); err != nil {
			return fmt.Errorf("tenant A read tenant B listing count: %w", err)
		}
		if noContextCount != 0 {
			return fmt.Errorf("tenant A saw tenant B V2-024 listing rows = %d, want 0", noContextCount)
		}

		_, err = queries.UpdateListingVisibility(ctx, UpdateListingVisibilityParams{
			TenantID:       testTenantA,
			StoreID:        storeA,
			OutletID:       outletA,
			ListingID:      fixtureOtherOutlet.listingID,
			CurrentVersion: 1,
			Status:         "hidden",
			IsOrderable:    false,
			UpdatedAt:      time.Now().UTC(),
		})
		if err != pgx.ErrNoRows {
			return fmt.Errorf("outlet A visibility update for outlet B listing err = %v, want pgx.ErrNoRows", err)
		}
		return nil
	}); err != nil {
		t.Fatalf("tenant A V2-024 query isolation: %v", err)
	}

	var afterContextCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM listing WHERE listing_id IN ($1, $2, $3)", fixtureA.listingID, fixtureOtherOutlet.listingID, fixtureB.listingID).Scan(&afterContextCount); err != nil {
		t.Fatalf("select V2-024 listing after tenant transaction: %v", err)
	}
	if afterContextCount != 0 {
		t.Fatalf("tenant context leaked into pooled V2-024 transaction: got %d rows without context", afterContextCount)
	}
}

func TestV2033ImportParserRLS(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}

	ctx := context.Background()
	runMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	storeA := testTenantA
	outletA := "aaaaaaaa-aaaa-4aaa-8aaa-" + suffix
	storeOther := "bbbbbbbb-bbbb-4bbb-8bbb-" + suffix
	outletOther := "cccccccc-cccc-4ccc-8ccc-" + suffix
	storeB := testTenantB
	outletB := "dddddddd-dddd-4ddd-8ddd-" + suffix
	parseRunID := "eeeeeeee-eeee-4eee-8eee-" + suffix
	uploadID := "ffffffff-ffff-4fff-8fff-" + suffix
	stagedRowID := "99999999-9999-4999-8999-" + suffix
	authorizedActorID := "44444444-4444-4444-8444-" + suffix
	requiredCapability := "import.parser.raw_values.read"

	insertV2033ScopeFixture(t, ctx, pool, testTenantA, storeA, outletA)
	insertV2033ScopeFixture(t, ctx, pool, testTenantA, storeOther, outletOther)
	insertV2033ScopeFixture(t, ctx, pool, testTenantB, storeB, outletB)

	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (
			actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at
		)
		VALUES (
			$1::uuid,
			decode(md5($1::text) || md5('v2-033:' || $1::text), 'hex'),
			'tenant_member', 'active', now(), now()
		)
		ON CONFLICT (actor_id) DO NOTHING
	`, authorizedActorID); err != nil {
		t.Fatalf("insert V2-033 authorized actor fixture: %v", err)
	}

	tenantUUID := mustV2033UUID(t, testTenantA)
	storeUUID := mustV2033UUID(t, storeA)
	outletUUID := mustV2033UUID(t, outletA)
	parseRunUUID := mustV2033UUID(t, parseRunID)
	queries := New(pool)
	if err := WithTenant(ctx, pool, TenantContext{
		TenantID: testTenantA, RequestID: testRequest, ActorID: authorizedActorID,
	}, func(ctx context.Context, tx Tx) error {
		createdID, err := queries.CreateImportParseRun(ctx, tx, CreateImportParseRunParams{
			TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID,
			ParseRunID: parseRunUUID, UploadID: mustV2033UUID(t, uploadID),
			UploadSha256:  "sha256:" + strings.Repeat("a", 64),
			ParserVersion: "v2.033-test.1", SourceFormat: "csv",
			StartedByActorID: authorizedActorID,
		})
		if err != nil {
			return fmt.Errorf("create parse run: %w", err)
		}
		if createdID != parseRunUUID {
			return fmt.Errorf("created parse run ID = %v, want %v", createdID, parseRunUUID)
		}
		if _, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
			ToState: "upload_verified", TenantID: tenantUUID, StoreID: storeUUID,
			OutletID: outletUUID, ParseRunID: parseRunUUID, FromState: "created", ExpectedVersion: 1,
		}); err != nil {
			return fmt.Errorf("verify parse run upload: %w", err)
		}
		if _, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
			ToState: "parsing", TenantID: tenantUUID, StoreID: storeUUID,
			OutletID: outletUUID, ParseRunID: parseRunUUID, FromState: "upload_verified", ExpectedVersion: 2,
		}); err != nil {
			return fmt.Errorf("start parse run: %w", err)
		}
		if _, err := queries.InsertImportStagedRow(ctx, tx, InsertImportStagedRowParams{
			TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID,
			ParseRunID: parseRunUUID, StagedRowID: mustV2033UUID(t, stagedRowID),
			SourceSheetName: "csv", SourceRowNumber: 2,
			SourceColumnsJson:    []byte(`["Phone","Address","Item"]`),
			RawValuesJson:        []byte(`{"Phone":"+919999999999","Address":"12 Test Road","Item":"Rice"}`),
			NormalizedValuesJson: []byte(`{"display_name":"Test Rice"}`),
			ParserErrorsJson:     []byte(`[]`),
			RowHash:              "sha256:" + strings.Repeat("b", 64), RowState: "staged",
		}); err != nil {
			return fmt.Errorf("insert staged row: %w", err)
		}
		for index, rowID := range []string{
			"77777777-7777-4777-8777-" + suffix,
			"aaaaaaaa-7777-4777-8777-" + suffix,
		} {
			if _, err := queries.InsertImportStagedRow(ctx, tx, InsertImportStagedRowParams{
				TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID,
				ParseRunID: parseRunUUID, StagedRowID: mustV2033UUID(t, rowID),
				SourceSheetName: "csv", SourceRowNumber: 2,
				SourceColumnsJson: []byte(`["Item"]`), RawValuesJson: []byte(`{"Item":"Rice"}`),
				NormalizedValuesJson: []byte(`{"display_name":"Rice"}`), ParserErrorsJson: []byte(`[]`),
				RowHash: "sha256:" + strings.Repeat(fmt.Sprintf("%x", index+3), 64), RowState: "staged",
			}); err != nil {
				return fmt.Errorf("insert duplicate-position staged row %d: %w", index, err)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("insert V2-033 scoped fixtures: %v", err)
	}

	var noContextRuns, noContextRows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM stock_import_parse_run WHERE parse_run_id = $1`, parseRunID).Scan(&noContextRuns); err != nil {
		t.Fatalf("read parse run without context: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM stock_import_staged_row WHERE staged_row_id = $1`, stagedRowID).Scan(&noContextRows); err != nil {
		t.Fatalf("read staged row without context: %v", err)
	}
	if noContextRuns != 0 || noContextRows != 0 {
		t.Fatalf("no-context V2-033 reads returned runs=%d rows=%d, want zero", noContextRuns, noContextRows)
	}

	if err := WithTenant(ctx, pool, TenantContext{
		TenantID: testTenantB, RequestID: testRequest, ActorID: authorizedActorID,
	}, func(ctx context.Context, tx Tx) error {
		_, err := queries.GetImportParseRun(ctx, tx, GetImportParseRunParams{
			TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID, ParseRunID: parseRunUUID,
		})
		if err != pgx.ErrNoRows {
			return fmt.Errorf("cross-tenant GetImportParseRun error = %v, want pgx.ErrNoRows", err)
		}
		return nil
	}); err != nil {
		t.Fatalf("cross-tenant V2-033 isolation: %v", err)
	}

	if err := WithTenant(ctx, pool, TenantContext{
		TenantID: testTenantA, RequestID: testRequest, ActorID: authorizedActorID,
	}, func(ctx context.Context, tx Tx) error {
		_, err := queries.GetImportParseRun(ctx, tx, GetImportParseRunParams{
			TenantID:   tenantUUID,
			StoreID:    mustV2033UUID(t, storeOther),
			OutletID:   mustV2033UUID(t, outletOther),
			ParseRunID: parseRunUUID,
		})
		if err != pgx.ErrNoRows {
			return fmt.Errorf("cross-store/outlet GetImportParseRun error = %v, want pgx.ErrNoRows", err)
		}
		return nil
	}); err != nil {
		t.Fatalf("cross-store/outlet V2-033 isolation: %v", err)
	}

	crossScopeInsertErr := WithTenant(ctx, pool, TenantContext{
		TenantID: testTenantA, RequestID: testRequest, ActorID: authorizedActorID,
	}, func(ctx context.Context, tx Tx) error {
		_, err := queries.InsertImportStagedRow(ctx, tx, InsertImportStagedRowParams{
			TenantID:        tenantUUID,
			StoreID:         mustV2033UUID(t, storeOther),
			OutletID:        mustV2033UUID(t, outletOther),
			ParseRunID:      parseRunUUID,
			StagedRowID:     mustV2033UUID(t, "88888888-8888-4888-8888-"+suffix),
			SourceSheetName: "csv", SourceRowNumber: 3,
			SourceColumnsJson: []byte(`["Item"]`), RawValuesJson: []byte(`{"Item":"Rice"}`),
			NormalizedValuesJson: []byte(`{"display_name":"Rice"}`), ParserErrorsJson: []byte(`[]`),
			RowHash: "sha256:" + strings.Repeat("c", 64), RowState: "staged",
		})
		return err
	})
	if crossScopeInsertErr == nil {
		t.Fatalf("cross-scope staged-row insert unexpectedly succeeded")
	}

	for _, mutation := range []string{
		`UPDATE stock_import_staged_row SET row_state = 'parser_error' WHERE staged_row_id = $1`,
		`DELETE FROM stock_import_staged_row WHERE staged_row_id = $1`,
	} {
		err := WithTenant(ctx, pool, TenantContext{
			TenantID: testTenantA, RequestID: testRequest, ActorID: authorizedActorID,
		}, func(ctx context.Context, tx Tx) error {
			_, err := tx.Exec(ctx, mutation, stagedRowID)
			return err
		})
		assertV2033SQLState(t, err, "42501", "runtime staged-row mutation")
	}

	if err := WithTenant(ctx, pool, TenantContext{
		TenantID: testTenantA, RequestID: testRequest, ActorID: authorizedActorID,
	}, func(ctx context.Context, tx Tx) error {
		var enabledCount int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM import_parser_guard_policy
			WHERE store_id = $1 AND outlet_id = $2 AND enabled
		`, storeA, outletA).Scan(&enabledCount); err != nil {
			return err
		}
		if enabledCount != 0 {
			return fmt.Errorf("default-enabled parser guards = %d, want zero", enabledCount)
		}

		rawParams := ListImportStagedRowsElevatedRawParams{
			TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID,
			ParseRunID: parseRunUUID, AuthorizedActorID: mustV2033UUID(t, authorizedActorID),
			RequiredCapability: requiredCapability, LimitCount: 10,
		}
		rows, err := queries.ListImportStagedRowsElevatedRaw(ctx, tx, rawParams)
		if err != nil {
			return fmt.Errorf("elevated raw read without capability: %w", err)
		}
		if len(rows) != 0 {
			return fmt.Errorf("elevated raw read without capability returned %d rows", len(rows))
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO auth_actor_capability (
				actor_id, tenant_id, capability, source, status, granted_at
			)
			VALUES ($1::uuid, $2::uuid, $3, 'tenant_membership', 'active', now())
		`, authorizedActorID, testTenantA, requiredCapability); err != nil {
			return fmt.Errorf("grant raw-read capability: %w", err)
		}
		rows, err = queries.ListImportStagedRowsElevatedRaw(ctx, tx, rawParams)
		if err != nil {
			return fmt.Errorf("elevated raw read with guard disabled: %w", err)
		}
		if len(rows) != 0 {
			return fmt.Errorf("elevated raw read with guard disabled returned %d rows", len(rows))
		}

		if _, err := tx.Exec(ctx, `
			UPDATE import_parser_guard_policy
			SET enabled = true, updated_by_actor_id = $3, version = version + 1, updated_at = now()
			WHERE store_id = $1 AND outlet_id = $2
			  AND guard_key = 'import.parser.safe_raw_values.enabled'
		`, storeA, outletA, authorizedActorID); err != nil {
			return fmt.Errorf("enable safe raw values guard: %w", err)
		}
		rows, err = queries.ListImportStagedRowsElevatedRaw(ctx, tx, rawParams)
		if err != nil {
			return fmt.Errorf("authorized elevated raw read: %w", err)
		}
		if len(rows) != 3 || string(rows[0].RawValuesJson) == "" {
			return fmt.Errorf("authorized elevated raw row count=%d raw_present=%t, want three present raw projections", len(rows), len(rows) > 0 && len(rows[0].RawValuesJson) > 0)
		}

		safeRows, err := queries.ListImportStagedRowsSafe(ctx, tx, ListImportStagedRowsSafeParams{
			TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID,
			ParseRunID: parseRunUUID, LimitCount: 10,
		})
		if err != nil {
			return fmt.Errorf("safe staged-row page: %w", err)
		}
		if len(safeRows) != 3 {
			return fmt.Errorf("safe staged-row page returned %d rows, want three", len(safeRows))
		}

		safeFirst, err := queries.ListImportStagedRowsSafe(ctx, tx, ListImportStagedRowsSafeParams{
			TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID,
			ParseRunID: parseRunUUID, LimitCount: 2,
		})
		if err != nil || len(safeFirst) != 2 {
			return fmt.Errorf("safe first UUID-keyset page len=%d err=%v", len(safeFirst), err)
		}
		safeSecond, err := queries.ListImportStagedRowsSafe(ctx, tx, ListImportStagedRowsSafeParams{
			TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID, ParseRunID: parseRunUUID,
			AfterSourceSheetName: safeFirst[1].SourceSheetName,
			AfterSourceRowNumber: safeFirst[1].SourceRowNumber,
			AfterStagedRowID:     safeFirst[1].StagedRowID, LimitCount: 2,
		})
		if err != nil || len(safeSecond) != 1 {
			return fmt.Errorf("safe second UUID-keyset page len=%d err=%v", len(safeSecond), err)
		}
		if safeFirst[0].StagedRowID != safeRows[0].StagedRowID ||
			safeFirst[1].StagedRowID != safeRows[1].StagedRowID ||
			safeSecond[0].StagedRowID != safeRows[2].StagedRowID {
			return fmt.Errorf("safe UUID-keyset pages duplicated, omitted, or reordered rows")
		}
		rawFirstParams := rawParams
		rawFirstParams.LimitCount = 2
		rawFirst, err := queries.ListImportStagedRowsElevatedRaw(ctx, tx, rawFirstParams)
		if err != nil || len(rawFirst) != 2 {
			return fmt.Errorf("raw first UUID-keyset page len=%d err=%v", len(rawFirst), err)
		}
		rawSecondParams := rawParams
		rawSecondParams.AfterSourceSheetName = rawFirst[1].SourceSheetName
		rawSecondParams.AfterSourceRowNumber = rawFirst[1].SourceRowNumber
		rawSecondParams.AfterStagedRowID = rawFirst[1].ResultStagedRowID
		rawSecondParams.LimitCount = 2
		rawSecond, err := queries.ListImportStagedRowsElevatedRaw(ctx, tx, rawSecondParams)
		if err != nil || len(rawSecond) != 1 {
			return fmt.Errorf("raw second UUID-keyset page len=%d err=%v", len(rawSecond), err)
		}
		if safeFirst[0].StagedRowID != rawFirst[0].ResultStagedRowID ||
			safeFirst[1].StagedRowID != rawFirst[1].ResultStagedRowID ||
			safeSecond[0].StagedRowID != rawSecond[0].ResultStagedRowID {
			return fmt.Errorf("safe/raw UUID-keyset page order differs")
		}
		return nil
	}); err != nil {
		t.Fatalf("V2-033 safe/elevated projection authorization: %v", err)
	}

	assertV2033NonStagedDownstreamRowsHidden(
		t, ctx, pool, testTenantA, storeA, outletA, authorizedActorID, suffix,
	)

	var pooledCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM stock_import_parse_run WHERE parse_run_id = $1`, parseRunID).Scan(&pooledCount); err != nil {
		t.Fatalf("read parse run after tenant transaction: %v", err)
	}
	if pooledCount != 0 {
		t.Fatalf("tenant context leaked into pooled V2-033 connection: got %d rows", pooledCount)
	}
}

func TestV2033ImportParserRuntimeMutations(t *testing.T) {
	migratorDSN, runtimeDSN := requireV2033Plan01ADSNS(t)
	ctx := context.Background()
	runMigrations(t, migratorDSN)
	runtimePool, err := pgxpool.New(ctx, runtimeDSN)
	if err != nil {
		t.Fatalf("connect runtime database: %v", err)
	}
	t.Cleanup(runtimePool.Close)
	migratorPool, err := pgxpool.New(ctx, migratorDSN)
	if err != nil {
		t.Fatalf("connect migrator database: %v", err)
	}
	t.Cleanup(migratorPool.Close)
	assertV2033Plan01ARoleIdentity(t, ctx, runtimePool, "zapna_test_runtime", true)
	assertV2033Plan01ARoleIdentity(t, ctx, migratorPool, "zapna_test_migrator", false)

	t.Run("runtime direct update is denied", func(t *testing.T) {
		scope := newV2033Plan01AScope(t, ctx, runtimePool, "runtime-direct-update")
		const runID = "81000000-0000-4000-8000-000000000001"
		err := WithTenant(ctx, runtimePool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
			if err := scope.createRun(ctx, tx, runID, "created"); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `
				UPDATE stock_import_parse_run
				SET state='upload_verified', version=version+1, updated_at=clock_timestamp()
				WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND parse_run_id=$4::uuid
			`, scope.tenantID, scope.storeID, scope.outletID, runID)
			return err
		})
		assertV2033SQLState(t, err, "42501", "runtime direct parse-run update")
	})

	t.Run("fixed functions authorize runtime and derive mixed counts", func(t *testing.T) {
		scope := newV2033Plan01AScope(t, ctx, runtimePool, "runtime-functions")
		const runID = "81000000-0000-4000-8000-000000000002"
		err := WithTenant(ctx, runtimePool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
			queries := New(tx)
			if err := scope.createRun(ctx, tx, runID, "created"); err != nil {
				return fmt.Errorf("create mixed-count run: %w", err)
			}
			for index, edge := range [][2]string{{"created", "upload_verified"}, {"upload_verified", "parsing"}} {
				row, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
					ToState: edge[1], TenantID: mustV2033UUID(t, scope.tenantID),
					StoreID: mustV2033UUID(t, scope.storeID), OutletID: mustV2033UUID(t, scope.outletID),
					ParseRunID: mustV2033UUID(t, runID), FromState: edge[0], ExpectedVersion: int64(index + 1),
				})
				if err != nil || row.State != edge[1] {
					return fmt.Errorf("fixed transition %s-to-%s row=%#v err=%w", edge[0], edge[1], row, err)
				}
			}
			for index, state := range []string{"staged", "parser_error", "ignored_blank"} {
				rowID := fmt.Sprintf("82000000-0000-4000-8000-%012d", index+1)
				if err := scope.insertRow(ctx, tx, runID, rowID, index+1, state); err != nil {
					return fmt.Errorf("insert mixed-count row %s: %w", state, err)
				}
			}
			finalized, err := queries.FinalizeImportParseRunCounts(ctx, tx, FinalizeImportParseRunCountsParams{
				TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
				OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, runID),
				ExpectedVersion: 3, RowCountTotal: 3,
			})
			if err != nil {
				return fmt.Errorf("finalize mixed-count run: %w", err)
			}
			if finalized.State != "staged" || finalized.RowCountTotal != 3 || finalized.RowCountStaged != 1 || finalized.RowCountError != 1 {
				return fmt.Errorf("mixed final counts = %#v", finalized)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("fixed claim function authorizes runtime", func(t *testing.T) {
		scope := newV2033Plan01AScope(t, ctx, runtimePool, "runtime-claim")
		const runID = "81000000-0000-4000-8000-000000000003"
		err := WithTenant(ctx, runtimePool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
			queries := New(tx)
			if err := scope.createRun(ctx, tx, runID, "created"); err != nil {
				return err
			}
			if _, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
				ToState: "upload_verified", TenantID: mustV2033UUID(t, scope.tenantID),
				StoreID: mustV2033UUID(t, scope.storeID), OutletID: mustV2033UUID(t, scope.outletID),
				ParseRunID: mustV2033UUID(t, runID), FromState: "created", ExpectedVersion: 1,
			}); err != nil {
				return err
			}
			claimed, err := queries.ClaimImportParseRunForParsing(ctx, tx, ClaimImportParseRunForParsingParams{
				TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID), OutletID: mustV2033UUID(t, scope.outletID),
			})
			if err != nil || claimed.ResultParseRunID != mustV2033UUID(t, runID) || claimed.State != "parsing" {
				return fmt.Errorf("fixed claim row=%#v err=%w", claimed, err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("missing context and non-member fail closed", func(t *testing.T) {
		const call = `SELECT count(*) FROM public.transition_import_parse_run_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,'created','upload_verified',1)`
		ids := []string{testTenantA, testTenantA, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "83000000-0000-4000-8000-000000000001"}
		var count int
		err := runtimePool.QueryRow(ctx, call, ids[0], ids[1], ids[2], ids[3]).Scan(&count)
		assertV2033SQLState(t, err, "42501", "fixed transition without tenant context")
		err = WithTenant(ctx, runtimePool, TenantContext{TenantID: testTenantB, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
			return tx.QueryRow(ctx, call, ids[0], ids[1], ids[2], ids[3]).Scan(&count)
		})
		assertV2033SQLState(t, err, "42501", "fixed transition with mismatched tenant context")
		tx, beginErr := runtimePool.Begin(ctx)
		if beginErr != nil {
			t.Fatalf("begin malformed-context transaction: %v", beginErr)
		}
		defer func() { rollbackV2033Plan01ATx(tx) }()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', 'not-a-uuid', true)`); err != nil {
			t.Fatalf("set malformed tenant context: %v", err)
		}
		err = tx.QueryRow(ctx, call, ids[0], ids[1], ids[2], ids[3]).Scan(&count)
		assertV2033SQLState(t, err, "42501", "fixed transition with malformed tenant context")
		err = WithTenant(ctx, migratorPool, TenantContext{TenantID: testTenantA, RequestID: testRequest, ActorID: testActor}, func(ctx context.Context, tx Tx) error {
			return tx.QueryRow(ctx, call, ids[0], ids[1], ids[2], ids[3]).Scan(&count)
		})
		assertV2033SQLState(t, err, "42501", "fixed transition from non-runtime migrator")
	})
}

func TestV2033ImportParserFullReturnContract(t *testing.T) {
	migratorDSN, runtimeDSN := requireV2033Plan01ADSNS(t)
	ctx := context.Background()
	runMigrations(t, migratorDSN)
	pool, err := pgxpool.New(ctx, runtimeDSN)
	if err != nil {
		t.Fatalf("connect runtime database: %v", err)
	}
	t.Cleanup(pool.Close)
	migratorPool, err := pgxpool.New(ctx, migratorDSN)
	if err != nil {
		t.Fatalf("connect migrator database: %v", err)
	}
	t.Cleanup(migratorPool.Close)

	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	tenantID := "91000000-0000-4000-8000-000000000001"
	storeID := "92000000-0000-4000-8000-000000000002"
	outletID := fmt.Sprintf("93000000-0000-4000-8000-%s", suffix)
	transitionRun := fmt.Sprintf("94000000-0000-4000-8000-%s", suffix)
	claimRun := fmt.Sprintf("95000000-0000-4000-8000-%s", suffix)
	transitionUp := fmt.Sprintf("96000000-0000-4000-8000-%s", suffix)
	claimUpload := fmt.Sprintf("97000000-0000-4000-8000-%s", suffix)
	actorID := fmt.Sprintf("98000000-0000-4000-8000-%s", suffix)
	assertV2033PairwiseDistinctUUIDs(t, tenantID, storeID, outletID, transitionRun, transitionUp, actorID)
	assertV2033PairwiseDistinctUUIDs(t, tenantID, storeID, outletID, claimRun, claimUpload, actorID)
	insertV2033ScopeFixture(t, ctx, migratorPool, tenantID, storeID, outletID)

	tenantContext := TenantContext{TenantID: tenantID, RequestID: testRequest, ActorID: actorID}
	if err := WithTenant(ctx, pool, tenantContext, func(ctx context.Context, tx Tx) error {
		const createdAt = "2026-07-11T12:34:56Z"
		for _, fixture := range []struct {
			runID    string
			uploadID string
			created  string
		}{
			{transitionRun, transitionUp, createdAt},
			{claimRun, claimUpload, "2026-07-11T12:35:56Z"},
		} {
			if _, err := tx.Exec(ctx, `
				INSERT INTO stock_import_parse_run (
					tenant_id, store_id, outlet_id, parse_run_id, upload_id,
					upload_sha256, parser_version, state, source_format,
					started_by_actor_id, created_at, updated_at
				) VALUES (
					$1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,
					$6,'v2.033-full-return.1','created','csv',$7,$8::timestamptz,$8::timestamptz
				)
			`, tenantID, storeID, outletID, fixture.runID, fixture.uploadID,
				"sha256:"+strings.Repeat("b", 64), actorID, fixture.created); err != nil {
				return fmt.Errorf("insert full-return fixture %s: %w", fixture.runID, err)
			}
		}

		queries := New(tx)
		transitioned, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
			TenantID: mustV2033UUID(t, tenantID), StoreID: mustV2033UUID(t, storeID),
			OutletID: mustV2033UUID(t, outletID), ParseRunID: mustV2033UUID(t, transitionRun),
			FromState: "created", ToState: "upload_verified", ExpectedVersion: 1,
		})
		if err != nil {
			return fmt.Errorf("transition full-return fixture: %w", err)
		}
		assertV2033FullReturnRow(t, transitioned, v2033FullReturnWant{
			tenantID: tenantID, storeID: storeID, outletID: outletID,
			parseRunID: transitionRun, uploadID: transitionUp,
			uploadSHA256:  "sha256:" + strings.Repeat("b", 64),
			parserVersion: "v2.033-full-return.1", state: "upload_verified",
			sourceFormat: "csv", actorID: actorID, version: 2,
			startedValid: false, completedValid: false,
			createdAt: createdAt,
		})
		if _, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
			TenantID: mustV2033UUID(t, tenantID), StoreID: mustV2033UUID(t, storeID),
			OutletID: mustV2033UUID(t, outletID), ParseRunID: mustV2033UUID(t, transitionRun),
			FromState: "upload_verified", ToState: "cancelled", ExpectedVersion: 2,
		}); err != nil {
			return fmt.Errorf("remove transition fixture from claim queue: %w", err)
		}
		if _, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
			TenantID: mustV2033UUID(t, tenantID), StoreID: mustV2033UUID(t, storeID),
			OutletID: mustV2033UUID(t, outletID), ParseRunID: mustV2033UUID(t, claimRun),
			FromState: "created", ToState: "upload_verified", ExpectedVersion: 1,
		}); err != nil {
			return fmt.Errorf("prepare claim fixture: %w", err)
		}
		claimed, err := queries.ClaimImportParseRunForParsing(ctx, tx, ClaimImportParseRunForParsingParams{
			TenantID: mustV2033UUID(t, tenantID), StoreID: mustV2033UUID(t, storeID),
			OutletID: mustV2033UUID(t, outletID),
		})
		if err != nil {
			return fmt.Errorf("claim full-return fixture: %w", err)
		}
		assertV2033FullReturnRow(t, claimed, v2033FullReturnWant{
			tenantID: tenantID, storeID: storeID, outletID: outletID,
			parseRunID: claimRun, uploadID: claimUpload,
			uploadSHA256:  "sha256:" + strings.Repeat("b", 64),
			parserVersion: "v2.033-full-return.1", state: "parsing",
			sourceFormat: "csv", actorID: actorID, version: 3,
			startedValid: true, completedValid: false,
			createdAt: "2026-07-11T12:35:56Z",
		})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestV2033ImportParserInsertInvariants(t *testing.T) {
	migratorDSN, _ := requireV2033Plan01ADSNS(t)
	ctx := context.Background()
	runMigrations(t, migratorDSN)
	pool, err := pgxpool.New(ctx, migratorDSN)
	if err != nil {
		t.Fatalf("connect migrator database: %v", err)
	}
	t.Cleanup(pool.Close)
	scope := newV2033Plan01AScope(t, ctx, pool, "insert-invariants")
	cases := []struct {
		name, state string
		total       int
		staged      int
		parserError int
		version     int
		started     bool
		completed   bool
	}{
		{name: "state", state: "parsing", version: 1, started: true},
		{name: "total count", state: "created", total: 1, version: 1},
		{name: "staged count", state: "created", staged: 1, version: 1},
		{name: "error count", state: "created", parserError: 1, version: 1},
		{name: "version", state: "created", version: 2},
		{name: "started", state: "created", version: 1, started: true},
		{name: "completed", state: "created", version: 1, completed: true},
	}
	for index, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runID := fmt.Sprintf("84000000-0000-4000-8000-%012d", index+1)
			err := WithTenant(ctx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
				_, err := tx.Exec(ctx, `
					INSERT INTO stock_import_parse_run (
						tenant_id,store_id,outlet_id,parse_run_id,upload_id,upload_sha256,
						parser_version,state,source_format,row_count_total,row_count_staged,row_count_error,
						started_by_actor_id,started_at,completed_at,version
					) VALUES ($1,$2,$3,$4::uuid,gen_random_uuid(),$5,'v2.033-insert-test',$6,'csv',$7,$8,$9,$10,
						CASE WHEN $11::boolean THEN clock_timestamp() END,
						CASE WHEN $12::boolean THEN clock_timestamp() END,$13)
				`, scope.tenantID, scope.storeID, scope.outletID, runID,
					"sha256:"+strings.Repeat("d", 64), tc.state, tc.total, tc.staged, tc.parserError,
					testActor, tc.started, tc.completed, tc.version)
				return err
			})
			assertV2033SQLState(t, err, "55000", "invalid initial parse-run "+tc.name)
		})
	}
}

func TestV2033ImportParserOwnerTriggerInvariants(t *testing.T) {
	migratorDSN, _ := requireV2033Plan01ADSNS(t)
	ctx := context.Background()
	runMigrations(t, migratorDSN)
	pool, err := pgxpool.New(ctx, migratorDSN)
	if err != nil {
		t.Fatalf("connect migrator database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertV2033Plan01ARoleIdentity(t, ctx, pool, "zapna_test_migrator", false)
	scope := newV2033Plan01AScope(t, ctx, pool, "owner-trigger")
	cases := []struct {
		name, setClause string
	}{
		{name: "version increment", setClause: "state='upload_verified', version=version+2, updated_at=clock_timestamp()"},
		{name: "counts outside finalization", setClause: "state='upload_verified', row_count_total=1, version=version+1, updated_at=clock_timestamp()"},
		{name: "started outside parsing", setClause: "state='upload_verified', started_at=clock_timestamp(), version=version+1, updated_at=clock_timestamp()"},
		{name: "missing terminal completion", setClause: "state='failed_upload_not_ready', version=version+1, updated_at=clock_timestamp()"},
		{name: "unchanged updated timestamp", setClause: "state='upload_verified', version=version+1"},
	}
	for index, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runID := fmt.Sprintf("85000000-0000-4000-8000-%012d", index+1)
			err := WithTenant(ctx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
				if err := scope.createRun(ctx, tx, runID, "created"); err != nil {
					return err
				}
				_, err := tx.Exec(ctx, `UPDATE stock_import_parse_run SET `+tc.setClause+`
					WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND parse_run_id=$4::uuid`,
					scope.tenantID, scope.storeID, scope.outletID, runID)
				return err
			})
			assertV2033SQLState(t, err, "55000", "owner trigger invariant "+tc.name)
		})
	}
}

func TestV2033ImportParserStateGraph(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}
	ctx := context.Background()
	runMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	assertRLSRoleCannotBypass(t, ctx, pool)

	scope := newV2033Plan01AScope(t, ctx, pool, "state")
	queries := New(pool)
	states := []string{
		"created", "upload_verified", "parsing", "staged",
		"failed_upload_not_ready", "failed_unsafe_file", "failed_parser_error",
		"cancelled", "superseded",
	}
	allowedGeneric := map[string]map[string]bool{
		"created":         {"upload_verified": true, "failed_upload_not_ready": true, "cancelled": true},
		"upload_verified": {"parsing": true, "failed_unsafe_file": true, "failed_parser_error": true, "cancelled": true},
		"parsing":         {"failed_unsafe_file": true, "failed_parser_error": true, "cancelled": true},
		"staged":          {"superseded": true},
	}
	expectedVersions := map[string]int64{
		"created": 1, "upload_verified": 2, "parsing": 3, "staged": 4,
		"failed_upload_not_ready": 2, "failed_unsafe_file": 3,
		"failed_parser_error": 3, "cancelled": 2, "superseded": 5,
	}
	err = WithTenant(ctx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
		for fromIndex, fromState := range states {
			for toIndex, toState := range states {
				runID := fmt.Sprintf("71000000-%04x-4000-8000-%012x", fromIndex+1, (fromIndex+1)*100+toIndex+1)
				if err := scope.createRun(ctx, tx, runID, fromState); err != nil {
					return fmt.Errorf("create %s-to-%s fixture: %w", fromState, toState, err)
				}
				row, transitionErr := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
					ToState: toState, TenantID: mustV2033UUID(t, scope.tenantID),
					StoreID: mustV2033UUID(t, scope.storeID), OutletID: mustV2033UUID(t, scope.outletID),
					ParseRunID: mustV2033UUID(t, runID), FromState: fromState, ExpectedVersion: expectedVersions[fromState],
				})
				if allowedGeneric[fromState][toState] {
					if transitionErr != nil {
						return fmt.Errorf("allowed %s-to-%s transition: %w", fromState, toState, transitionErr)
					}
					if row.Version != expectedVersions[fromState]+1 || row.RowCountTotal != 0 || row.RowCountStaged != 0 || row.RowCountError != 0 {
						return fmt.Errorf("%s-to-%s version/count drift: %#v", fromState, toState, row)
					}
					expectStarted := fromState == "parsing" || fromState == "staged" || toState == "parsing"
					if expectStarted != row.StartedAt.Valid {
						return fmt.Errorf("%s-to-%s started_at valid=%t", fromState, toState, row.StartedAt.Valid)
					}
					terminal := toState == "failed_upload_not_ready" || toState == "failed_unsafe_file" || toState == "failed_parser_error" || toState == "cancelled" || toState == "superseded"
					if terminal != row.CompletedAt.Valid {
						return fmt.Errorf("%s-to-%s completed_at valid=%t", fromState, toState, row.CompletedAt.Valid)
					}
				} else if transitionErr != pgx.ErrNoRows {
					return fmt.Errorf("forbidden %s-to-%s error=%v, want pgx.ErrNoRows", fromState, toState, transitionErr)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// A direct update must not bypass the exact transition graph.
	err = WithTenant(ctx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
		if err := scope.createRun(ctx, tx, "10000000-0000-4000-8000-000000000001", "created"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE stock_import_parse_run
			SET state = 'parsing', started_at = now(), version = version + 1, updated_at = now()
			WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
			  AND parse_run_id = $4::uuid
		`, scope.tenantID, scope.storeID, scope.outletID, "10000000-0000-4000-8000-000000000001")
		return err
	})
	assertV2033SQLState(t, err, "42501", "runtime direct created-to-parsing update")

	// Failure/cancellation is unavailable once exact-scope child evidence exists.
	err = WithTenant(ctx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
		const runID = "10000000-0000-4000-8000-000000000002"
		if err := scope.createRun(ctx, tx, runID, "parsing"); err != nil {
			return err
		}
		if err := scope.insertRow(ctx, tx, runID, "20000000-0000-4000-8000-000000000001", 1, "staged"); err != nil {
			return err
		}
		for _, toState := range []string{"failed_unsafe_file", "failed_parser_error", "cancelled"} {
			_, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
				TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
				OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, runID),
				ToState: toState, FromState: "parsing", ExpectedVersion: 3,
			})
			if err != pgx.ErrNoRows {
				return fmt.Errorf("%s transition with child err = %v, want pgx.ErrNoRows", toState, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// A stale version changes no row, and staged -> superseded retains completion time.
	err = WithTenant(ctx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
		const runID = "10000000-0000-4000-8000-000000000003"
		if err := scope.createRun(ctx, tx, runID, "staged"); err != nil {
			return err
		}
		if _, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, runID),
			ToState: "superseded", FromState: "staged", ExpectedVersion: 99,
		}); err != pgx.ErrNoRows {
			return fmt.Errorf("stale transition err = %v, want pgx.ErrNoRows", err)
		}
		var before time.Time
		if err := tx.QueryRow(ctx, `SELECT completed_at FROM stock_import_parse_run WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND parse_run_id=$4::uuid`, scope.tenantID, scope.storeID, scope.outletID, runID).Scan(&before); err != nil {
			return err
		}
		row, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
			TenantID: mustV2033UUID(t, scope.tenantID), StoreID: mustV2033UUID(t, scope.storeID),
			OutletID: mustV2033UUID(t, scope.outletID), ParseRunID: mustV2033UUID(t, runID),
			ToState: "superseded", FromState: "staged", ExpectedVersion: 4,
		})
		if err != nil {
			return err
		}
		if row.Version != 5 || !row.CompletedAt.Time.Equal(before) {
			return fmt.Errorf("superseded version/completion = %d/%v, want 5/%v", row.Version, row.CompletedAt.Time, before)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestV2033ImportParserFinalizeCounts(t *testing.T) {
	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		requireRLSIntegrationDatabaseOrSkip(t)
	}
	ctx := context.Background()
	runMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	scope := newV2033Plan01AScope(t, ctx, pool, "finalize")

	err = WithTenant(ctx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
		const runID = "30000000-0000-4000-8000-000000000001"
		if err := scope.createRun(ctx, tx, runID, "parsing"); err != nil {
			return err
		}
		for index, state := range []string{"staged", "parser_error", "ignored_blank"} {
			rowID := fmt.Sprintf("40000000-0000-4000-8000-%012d", index+1)
			if err := scope.insertRow(ctx, tx, runID, rowID, index+1, state); err != nil {
				return err
			}
		}
		var count int
		err := tx.QueryRow(ctx, `SELECT count(*) FROM public.finalize_import_parse_run_v1($1,$2,$3,$4::uuid,3,2)`, scope.tenantID, scope.storeID, scope.outletID, runID).Scan(&count)
		if err != nil {
			return fmt.Errorf("call exact finalizer: %w", err)
		}
		if count != 0 {
			return fmt.Errorf("mismatched physical total finalized %d rows, want zero", count)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestV2033ImportParserHostileOrdering(t *testing.T) {
	migratorDSN, dsn := requireV2033Plan01ADSNS(t)
	ctx := context.Background()
	runMigrations(t, dsn)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	migratorPool, err := pgxpool.New(ctx, migratorDSN)
	if err != nil {
		t.Fatalf("connect hostile-order migrator database: %v", err)
	}
	t.Cleanup(migratorPool.Close)

	t.Run("insert lock wins and finalizer counts committed row", func(t *testing.T) {
		testCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		scope := newV2033Plan01AScope(t, testCtx, pool, "hostile-insert")
		const runID = "50000000-0000-4000-8000-000000000001"
		if err := WithTenant(testCtx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
			return scope.createRun(ctx, tx, runID, "parsing")
		}); err != nil {
			t.Fatal(err)
		}

		insertTx, insertPID := beginV2033Plan01ATx(t, testCtx, pool, scope, "v2033-hostile-insert-a")
		defer func() { rollbackV2033Plan01ATx(insertTx) }()
		if err := scope.insertRow(testCtx, insertTx, runID, "60000000-0000-4000-8000-000000000001", 1, "staged"); err != nil {
			t.Fatalf("insert row while holding parent share lock: %v", err)
		}
		finalizeTx, finalizePID := beginV2033Plan01ATx(t, testCtx, pool, scope, "v2033-hostile-finalize-a")
		defer func() { rollbackV2033Plan01ATx(finalizeTx) }()
		if insertPID == finalizePID {
			t.Fatalf("hostile schedule reused backend PID %d", insertPID)
		}
		t.Logf("schedule A backend PIDs insert=%d finalizer=%d", insertPID, finalizePID)
		started := make(chan struct{})
		result := make(chan error, 1)
		joined := false
		go func() {
			close(started)
			var returned int
			err := finalizeTx.QueryRow(testCtx, `SELECT count(*) FROM public.finalize_import_parse_run_v1($1,$2,$3,$4::uuid,3,1)`, scope.tenantID, scope.storeID, scope.outletID, runID).Scan(&returned)
			if err == nil && returned != 1 {
				err = fmt.Errorf("finalizer returned rows=%d, want 1", returned)
			}
			result <- err
		}()
		defer func() {
			if !joined {
				cancel()
				rollbackV2033Plan01ATx(insertTx)
				rollbackV2033Plan01ATx(finalizeTx)
				joinV2033Plan01AGoroutine(t, result, "schedule A finalizer cleanup")
			}
		}()
		awaitV2033Plan01AStarted(t, testCtx, started, "schedule A finalizer")
		if err := waitV2033Plan01ALock(testCtx, pool, "v2033-hostile-finalize-a"); err != nil {
			t.Fatal(err)
		}
		t.Logf("schedule A observed finalizer lock wait")
		if err := insertTx.Commit(testCtx); err != nil {
			t.Fatalf("commit insert transaction: %v", err)
		}
		finalizeErr := awaitV2033Plan01AResult(t, testCtx, result, "schedule A finalizer")
		joined = true
		if finalizeErr != nil {
			t.Fatalf("finalize after insert commit: %v", finalizeErr)
		}
		if err := finalizeTx.Commit(testCtx); err != nil {
			t.Fatalf("commit finalizer transaction: %v", err)
		}
		assertV2033Plan01ARunCounts(t, testCtx, pool, scope, runID, 1, 1, 0)
	})

	t.Run("finalizer lock wins and later insert fails closed", func(t *testing.T) {
		testCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		scope := newV2033Plan01AScope(t, testCtx, pool, "hostile-finalize")
		const runID = "50000000-0000-4000-8000-000000000002"
		if err := WithTenant(testCtx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
			return scope.createRun(ctx, tx, runID, "parsing")
		}); err != nil {
			t.Fatal(err)
		}

		finalizeTx, finalizePID := beginV2033Plan01ATx(t, testCtx, migratorPool, scope, "v2033-hostile-finalize-b")
		defer func() { rollbackV2033Plan01ATx(finalizeTx) }()
		if _, err := finalizeTx.Exec(testCtx, `
			SELECT parse_run_id FROM stock_import_parse_run
			WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND parse_run_id=$4::uuid
			FOR UPDATE
		`, scope.tenantID, scope.storeID, scope.outletID, runID); err != nil {
			t.Fatalf("hold finalizer parent lock: %v", err)
		}
		insertTx, insertPID := beginV2033Plan01ATx(t, testCtx, pool, scope, "v2033-hostile-insert-b")
		defer func() { rollbackV2033Plan01ATx(insertTx) }()
		if finalizePID == insertPID {
			t.Fatalf("hostile schedule reused backend PID %d", finalizePID)
		}
		t.Logf("schedule B backend PIDs finalizer=%d insert=%d", finalizePID, insertPID)
		started := make(chan struct{})
		result := make(chan error, 1)
		joined := false
		go func() {
			close(started)
			result <- scope.insertRow(testCtx, insertTx, runID, "60000000-0000-4000-8000-000000000002", 1, "staged")
		}()
		defer func() {
			if !joined {
				cancel()
				rollbackV2033Plan01ATx(insertTx)
				rollbackV2033Plan01ATx(finalizeTx)
				joinV2033Plan01AGoroutine(t, result, "schedule B insert cleanup")
			}
		}()
		awaitV2033Plan01AStarted(t, testCtx, started, "schedule B insert")
		if err := waitV2033Plan01ALock(testCtx, pool, "v2033-hostile-insert-b"); err != nil {
			t.Fatal(err)
		}
		t.Logf("schedule B observed insert lock wait")
		command, err := finalizeTx.Exec(testCtx, `
			UPDATE stock_import_parse_run
			SET state='staged', row_count_total=0, row_count_staged=0, row_count_error=0,
				completed_at=clock_timestamp(), version=version+1, updated_at=clock_timestamp()
			WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND parse_run_id=$4::uuid
			  AND state='parsing' AND version=3
		`, scope.tenantID, scope.storeID, scope.outletID, runID)
		if err != nil || command.RowsAffected() != 1 {
			t.Fatalf("owner finalization while holding parent lock rows=%d err=%v", command.RowsAffected(), err)
		}
		if err := finalizeTx.Commit(testCtx); err != nil {
			t.Fatalf("commit finalizer transaction: %v", err)
		}
		insertErr := awaitV2033Plan01AResult(t, testCtx, result, "schedule B insert")
		joined = true
		assertV2033SQLState(t, insertErr, "55000", "insert after finalization")
		_ = insertTx.Rollback(testCtx)
		assertV2033Plan01ARunCounts(t, testCtx, pool, scope, runID, 0, 0, 0)
	})
}

type v2033FullReturnWant struct {
	tenantID, storeID, outletID, parseRunID, uploadID string
	uploadSHA256, parserVersion, state, sourceFormat  string
	rowCountTotal, rowCountStaged, rowCountError      int32
	actorID                                           string
	startedValid, completedValid                      bool
	version                                           int64
	createdAt                                         string
}

func assertV2033PairwiseDistinctUUIDs(t *testing.T, values ...string) {
	t.Helper()
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		_ = mustV2033UUID(t, value)
		if _, exists := seen[value]; exists {
			t.Fatalf("full-return UUID sentinel %s is not pairwise distinct", value)
		}
		seen[value] = struct{}{}
	}
}

func assertV2033FullReturnRow(t *testing.T, row any, want v2033FullReturnWant) {
	t.Helper()
	value := reflect.ValueOf(row)
	typ := value.Type()
	expectedFields := []string{
		"TenantID", "StoreID", "OutletID", "ResultParseRunID", "UploadID",
		"UploadSha256", "ParserVersion", "State", "SourceFormat",
		"RowCountTotal", "RowCountStaged", "RowCountError", "StartedByActorID",
		"StartedAt", "CompletedAt", "Version", "CreatedAt", "UpdatedAt",
	}
	if typ.NumField() != len(expectedFields) {
		t.Fatalf("%s full-return field count=%d, want %d", typ.Name(), typ.NumField(), len(expectedFields))
	}
	for index, name := range expectedFields {
		if typ.Field(index).Name != name {
			t.Fatalf("%s full-return field %d=%s, want %s", typ.Name(), index, typ.Field(index).Name, name)
		}
	}

	wantUUIDs := []string{want.tenantID, want.storeID, want.outletID, want.parseRunID, want.uploadID}
	for index, expected := range wantUUIDs {
		got, ok := value.Field(index).Interface().(pgtype.UUID)
		if !ok || got != mustV2033UUID(t, expected) {
			t.Fatalf("%s %s=%v, want %s", typ.Name(), expectedFields[index], got, expected)
		}
	}
	wantStrings := map[int]string{
		5: want.uploadSHA256, 6: want.parserVersion, 7: want.state,
		8: want.sourceFormat, 12: want.actorID,
	}
	for index, expected := range wantStrings {
		if got := value.Field(index).String(); got != expected {
			t.Fatalf("%s %s=%q, want %q", typ.Name(), expectedFields[index], got, expected)
		}
	}
	wantCounts := []int64{
		int64(want.rowCountTotal), int64(want.rowCountStaged), int64(want.rowCountError),
	}
	for offset, expected := range wantCounts {
		index := 9 + offset
		if got := value.Field(index).Int(); got != expected {
			t.Fatalf("%s %s=%d, want %d", typ.Name(), expectedFields[index], got, expected)
		}
	}
	if got := value.Field(15).Int(); got != want.version {
		t.Fatalf("%s Version=%d, want %d", typ.Name(), got, want.version)
	}
	started := value.Field(13).Interface().(pgtype.Timestamptz)
	completed := value.Field(14).Interface().(pgtype.Timestamptz)
	if started.Valid != want.startedValid || completed.Valid != want.completedValid {
		t.Fatalf("%s lifecycle timestamps started=%t completed=%t, want %t/%t",
			typ.Name(), started.Valid, completed.Valid, want.startedValid, want.completedValid)
	}
	created := value.Field(16).Interface().(pgtype.Timestamptz)
	updated := value.Field(17).Interface().(pgtype.Timestamptz)
	wantCreated, err := time.Parse(time.RFC3339, want.createdAt)
	if err != nil {
		t.Fatalf("parse expected created_at: %v", err)
	}
	if !created.Valid || !created.Time.Equal(wantCreated) {
		t.Fatalf("%s CreatedAt=%v valid=%t, want %v", typ.Name(), created.Time, created.Valid, wantCreated)
	}
	if !updated.Valid || updated.Time.Before(created.Time) {
		t.Fatalf("%s UpdatedAt=%v valid=%t, want at or after %v", typ.Name(), updated.Time, updated.Valid, created.Time)
	}
}

type v2033Plan01AScope struct {
	tenantID string
	storeID  string
	outletID string
}

func requireV2033Plan01ADSNS(t *testing.T) (string, string) {
	t.Helper()
	migratorDSN := os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL")
	runtimeDSN := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if migratorDSN == "" || runtimeDSN == "" {
		t.Fatalf("ZAPNA_TEST_MIGRATOR_DATABASE_URL and ZAPNA_TEST_DATABASE_URL are required for %s", t.Name())
	}
	if migratorDSN == runtimeDSN {
		t.Fatalf("migrator and runtime DSNs must be distinct for %s", t.Name())
	}
	return migratorDSN, runtimeDSN
}

func assertV2033Plan01ARoleIdentity(t *testing.T, ctx context.Context, pool *pgxpool.Pool, expectedLogin string, expectRuntimeMembership bool) {
	t.Helper()
	var currentUser string
	var superuser, bypassRLS, runtimeMember bool
	if err := pool.QueryRow(ctx, `
		SELECT current_user, role.rolsuper, role.rolbypassrls,
			pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
		FROM pg_roles AS role WHERE role.rolname = current_user
	`).Scan(&currentUser, &superuser, &bypassRLS, &runtimeMember); err != nil {
		t.Fatalf("inspect %s role identity: %v", expectedLogin, err)
	}
	if currentUser != expectedLogin || superuser || bypassRLS || runtimeMember != expectRuntimeMembership {
		t.Fatalf("role identity user=%s superuser=%t bypassrls=%t runtime_member=%t, want %s/false/false/%t", currentUser, superuser, bypassRLS, runtimeMember, expectedLogin, expectRuntimeMembership)
	}
}

func newV2033Plan01AScope(t *testing.T, ctx context.Context, pool *pgxpool.Pool, label string) v2033Plan01AScope {
	t.Helper()
	suffix := fmt.Sprintf("%012x", time.Now().UnixNano()&0xffffffffffff)
	scope := v2033Plan01AScope{
		tenantID: testTenantA,
		storeID:  testTenantA,
		outletID: fmt.Sprintf("%08x-0000-4000-8000-%s", len(label)+1, suffix),
	}
	insertV2033ScopeFixture(t, ctx, pool, scope.tenantID, scope.storeID, scope.outletID)
	return scope
}

func (scope v2033Plan01AScope) tenantContext() TenantContext {
	return TenantContext{TenantID: scope.tenantID, RequestID: testRequest, ActorID: testActor}
}

func (scope v2033Plan01AScope) createRun(ctx context.Context, tx Tx, runID, state string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO stock_import_parse_run (
			tenant_id, store_id, outlet_id, parse_run_id, upload_id, upload_sha256,
			parser_version, state, source_format, started_by_actor_id
		) VALUES ($1,$2,$3,$4::uuid,gen_random_uuid(),$5,'v2.033-plan01a.1','created','csv',$6)
	`, scope.tenantID, scope.storeID, scope.outletID, runID, "sha256:"+strings.Repeat("a", 64), testActor)
	if err != nil || state == "created" {
		return err
	}
	version := int64(1)
	transition := func(fromState, toState string) error {
		var count int
		err := tx.QueryRow(ctx, `
			SELECT count(*) FROM public.transition_import_parse_run_v1(
				$1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6,$7
			)
		`, scope.tenantID, scope.storeID, scope.outletID, runID, fromState, toState, version).Scan(&count)
		if err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf("fixture transition %s-to-%s returned %d rows", fromState, toState, count)
		}
		version++
		return nil
	}
	switch state {
	case "upload_verified":
		return transition("created", "upload_verified")
	case "parsing", "staged", "superseded", "failed_unsafe_file", "failed_parser_error":
		if err := transition("created", "upload_verified"); err != nil {
			return err
		}
		if state == "failed_unsafe_file" || state == "failed_parser_error" {
			return transition("upload_verified", state)
		}
		if err := transition("upload_verified", "parsing"); err != nil {
			return err
		}
		if state == "parsing" {
			return nil
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM public.finalize_import_parse_run_v1($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,0)`, scope.tenantID, scope.storeID, scope.outletID, runID, version).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return fmt.Errorf("fixture finalization returned %d rows", count)
		}
		version++
		if state == "superseded" {
			return transition("staged", "superseded")
		}
		return nil
	case "failed_upload_not_ready", "cancelled":
		return transition("created", state)
	default:
		return fmt.Errorf("unsupported V2-033 fixture state %q", state)
	}
}

func (scope v2033Plan01AScope) insertRow(ctx context.Context, tx Tx, runID, rowID string, rowNumber int, state string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO stock_import_staged_row (
			tenant_id,store_id,outlet_id,parse_run_id,staged_row_id,source_sheet_name,
			source_row_number,source_columns_json,raw_values_json,normalized_values_json,
			parser_errors_json,row_hash,row_state
		) VALUES ($1,$2,$3,$4::uuid,$5::uuid,'csv',$6,'["Item"]','{"Item":"Rice"}','{}','[]',$7,$8)
	`, scope.tenantID, scope.storeID, scope.outletID, runID, rowID, rowNumber,
		"sha256:"+fmt.Sprintf("%064x", rowNumber), state)
	return err
}

func beginV2033Plan01ATx(t *testing.T, ctx context.Context, pool *pgxpool.Pool, scope v2033Plan01AScope, applicationName string) (pgx.Tx, int) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin %s transaction: %v", applicationName, err)
	}
	for key, value := range map[string]string{
		"app.tenant_id":  scope.tenantID,
		"app.request_id": testRequest,
		"app.actor_id":   testActor,
	} {
		if _, err := tx.Exec(ctx, `SELECT set_config($1, $2, true)`, key, value); err != nil {
			_ = tx.Rollback(ctx)
			t.Fatalf("set %s for %s: %v", key, applicationName, err)
		}
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('application_name', $1, true)`, applicationName); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("set application_name %s: %v", applicationName, err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('statement_timeout', '5000', true)`); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("set statement timeout %s: %v", applicationName, err)
	}
	var backendPID int
	if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&backendPID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("read backend PID %s: %v", applicationName, err)
	}
	return tx, backendPID
}

func rollbackV2033Plan01ATx(tx pgx.Tx) {
	rollbackCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = tx.Rollback(rollbackCtx)
}

func joinV2033Plan01AGoroutine(t *testing.T, result <-chan error, action string) {
	t.Helper()
	joinCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	select {
	case <-result:
	case <-joinCtx.Done():
		t.Errorf("%s did not join after rollback: %v", action, joinCtx.Err())
	}
}

func waitV2033Plan01ALock(ctx context.Context, pool *pgxpool.Pool, applicationName string) error {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiting bool
		if err := pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM pg_stat_activity
				WHERE application_name = $1 AND wait_event_type = 'Lock'
			)
		`, applicationName).Scan(&waiting); err != nil {
			return fmt.Errorf("observe %s lock wait: %w", applicationName, err)
		}
		if waiting {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s did not reach a lock wait: %w", applicationName, ctx.Err())
		case <-ticker.C:
		}
	}
}

func awaitV2033Plan01AStarted(t *testing.T, ctx context.Context, started <-chan struct{}, action string) {
	t.Helper()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatalf("%s did not start: %v", action, ctx.Err())
	}
}

func awaitV2033Plan01AResult(t *testing.T, ctx context.Context, result <-chan error, action string) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		t.Fatalf("%s did not join: %v", action, ctx.Err())
		return ctx.Err()
	}
}

func assertV2033Plan01ARunCounts(t *testing.T, ctx context.Context, pool *pgxpool.Pool, scope v2033Plan01AScope, runID string, total, staged, parserError int) {
	t.Helper()
	if err := WithTenant(ctx, pool, scope.tenantContext(), func(ctx context.Context, tx Tx) error {
		var state string
		var gotTotal, gotStaged, gotError int
		if err := tx.QueryRow(ctx, `
			SELECT state,row_count_total,row_count_staged,row_count_error
			FROM stock_import_parse_run
			WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND parse_run_id=$4::uuid
		`, scope.tenantID, scope.storeID, scope.outletID, runID).Scan(&state, &gotTotal, &gotStaged, &gotError); err != nil {
			return err
		}
		if state != "staged" || gotTotal != total || gotStaged != staged || gotError != parserError {
			return fmt.Errorf("run state/counts=%s/%d/%d/%d, want staged/%d/%d/%d", state, gotTotal, gotStaged, gotError, total, staged, parserError)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func assertV2033SQLState(t *testing.T, err error, want, action string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != want {
		t.Fatalf("%s error = %v, want SQLSTATE %s", action, err, want)
	}
}

func assertV2033NonStagedDownstreamRowsHidden(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	tenantID string,
	storeID string,
	outletID string,
	actorID string,
	suffix string,
) {
	t.Helper()
	queries := New(pool)
	states := []string{"parsing", "failed_parser_error", "cancelled", "superseded"}
	tenantUUID := mustV2033UUID(t, tenantID)
	storeUUID := mustV2033UUID(t, storeID)
	outletUUID := mustV2033UUID(t, outletID)
	scope := v2033Plan01AScope{tenantID: tenantID, storeID: storeID, outletID: outletID}

	if err := WithTenant(ctx, pool, TenantContext{
		TenantID: tenantID, RequestID: testRequest, ActorID: actorID,
	}, func(ctx context.Context, tx Tx) error {
		for index, state := range states {
			parseRunID := fmt.Sprintf("%08x-0330-4033-8033-%s", index+1, suffix)
			stagedRowID := fmt.Sprintf("%08x-2330-4033-8033-%s", index+1, suffix)
			fixtureState := state
			if state == "superseded" {
				fixtureState = "parsing"
			}
			if err := scope.createRun(ctx, tx, parseRunID, fixtureState); err != nil {
				return fmt.Errorf("create %s parse run: %w", state, err)
			}
			if fixtureState == "parsing" {
				if err := scope.insertRow(ctx, tx, parseRunID, stagedRowID, 2, "staged"); err != nil {
					return fmt.Errorf("insert %s staged row: %w", state, err)
				}
			}
			if state == "superseded" {
				if _, err := tx.Exec(ctx, `SELECT * FROM public.finalize_import_parse_run_v1($1,$2,$3,$4::uuid,3,1)`, tenantID, storeID, outletID, parseRunID); err != nil {
					return fmt.Errorf("finalize superseded fixture: %w", err)
				}
				if _, err := queries.TransitionImportParseRun(ctx, tx, TransitionImportParseRunParams{
					ToState: "superseded", TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID,
					ParseRunID: mustV2033UUID(t, parseRunID), FromState: "staged", ExpectedVersion: 4,
				}); err != nil {
					return fmt.Errorf("supersede fixture: %w", err)
				}
			}

			parseRunUUID := mustV2033UUID(t, parseRunID)
			sampleRows, err := queries.ListImportParserScrubbedSampleInput(ctx, tx, ListImportParserScrubbedSampleInputParams{
				TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID,
				ParseRunID: parseRunUUID, LimitCount: 10,
			})
			if err != nil {
				return fmt.Errorf("read %s sample rows: %w", state, err)
			}
			if len(sampleRows) != 0 {
				return fmt.Errorf("%s parent exposed %d sample rows, want zero", state, len(sampleRows))
			}

			handoffRows, err := queries.ListImportParserHandoffRefs(ctx, tx, ListImportParserHandoffRefsParams{
				TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID,
				ParseRunID: parseRunUUID, LimitCount: 10,
			})
			if err != nil {
				return fmt.Errorf("read %s handoff rows: %w", state, err)
			}
			if len(handoffRows) != 0 {
				return fmt.Errorf("%s parent exposed %d handoff rows, want zero", state, len(handoffRows))
			}

			_, err = queries.GetImportParserHandoffCounts(ctx, tx, GetImportParserHandoffCountsParams{
				TenantID: tenantUUID, StoreID: storeUUID, OutletID: outletUUID, ParseRunID: parseRunUUID,
			})
			if err != pgx.ErrNoRows {
				return fmt.Errorf("%s handoff counts error = %v, want pgx.ErrNoRows", state, err)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("non-staged downstream row visibility: %v", err)
	}
}

func insertV2033ScopeFixture(t *testing.T, ctx context.Context, db Beginner, tenantID, storeID, outletID string) {
	t.Helper()
	if err := WithTenant(ctx, db, TenantContext{
		TenantID: tenantID, RequestID: testRequest, ActorID: testActor,
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status)
			VALUES ($1::uuid, $2::uuid, 'V2-033 test store', 'active')
			ON CONFLICT (tenant_id, store_id) DO NOTHING
		`, tenantID, storeID); err != nil {
			return fmt.Errorf("insert V2-033 store: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'V2-033 test outlet', 'active')
			ON CONFLICT (tenant_id, store_id, outlet_id) DO NOTHING
		`, tenantID, storeID, outletID); err != nil {
			return fmt.Errorf("insert V2-033 outlet: %w", err)
		}
		return nil
	}); err != nil {
		t.Fatalf("insert V2-033 scope tenant=%s store=%s outlet=%s: %v", tenantID, storeID, outletID, err)
	}
}

func mustV2033UUID(t *testing.T, value string) pgtype.UUID {
	t.Helper()
	var result pgtype.UUID
	if err := result.Scan(value); err != nil {
		t.Fatalf("parse V2-033 UUID %q: %v", value, err)
	}
	return result
}

type v2024CatalogFixture struct {
	tenantID          string
	storeID           string
	outletID          string
	categoryID        string
	productID         string
	listingID         string
	stockSnapshotID   string
	publishLedgerID   string
	sourceImportRunID string
	displayName       string
	listingStatus     string
	skipStock         bool
}

func insertV2024CatalogFixture(t *testing.T, ctx context.Context, db Beginner, fixture v2024CatalogFixture) {
	t.Helper()

	err := WithTenant(ctx, db, TenantContext{
		TenantID:  fixture.tenantID,
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'Zapna test store', 'active', now(), now())
			ON CONFLICT (tenant_id, store_id) DO UPDATE
			SET status = EXCLUDED.status,
			    updated_at = now()
		`, fixture.tenantID, fixture.storeID); err != nil {
			return fmt.Errorf("insert store: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'Zapna test outlet', 'active', now(), now())
			ON CONFLICT (tenant_id, store_id, outlet_id) DO UPDATE
			SET status = EXCLUDED.status,
			    updated_at = now()
		`, fixture.tenantID, fixture.storeID, fixture.outletID); err != nil {
			return fmt.Errorf("insert outlet: %w", err)
		}

		queries := New(tx)
		if _, err := queries.UpsertCatalogCategory(ctx, UpsertCatalogCategoryParams{
			TenantID:    fixture.tenantID,
			StoreID:     fixture.storeID,
			OutletID:    fixture.outletID,
			CategoryID:  fixture.categoryID,
			DisplayName: "Staples",
			SortOrder:   10,
			Status:      "active",
		}); err != nil {
			return fmt.Errorf("upsert category: %w", err)
		}
		if _, err := queries.UpsertCatalogProduct(ctx, UpsertCatalogProductParams{
			TenantID:      fixture.tenantID,
			StoreID:       fixture.storeID,
			OutletID:      fixture.outletID,
			ProductID:     fixture.productID,
			DisplayName:   fixture.displayName,
			Brand:         sql.NullString{String: "Zapna Test", Valid: true},
			PackSize:      "1 kg",
			UnitOfMeasure: "kg",
			Barcode:       sql.NullString{String: "890" + fixture.productID[24:], Valid: true},
			LocalSKU:      sql.NullString{String: "sku-" + fixture.productID[24:], Valid: true},
			Status:        "published",
		}); err != nil {
			return fmt.Errorf("upsert product: %w", err)
		}
		listingStatus := fixture.listingStatus
		if listingStatus == "" {
			listingStatus = "published"
		}
		if _, err := queries.UpsertCatalogListing(ctx, UpsertCatalogListingParams{
			TenantID:          fixture.tenantID,
			StoreID:           fixture.storeID,
			OutletID:          fixture.outletID,
			ListingID:         fixture.listingID,
			ProductID:         fixture.productID,
			CategoryID:        fixture.categoryID,
			MRPpaise:          sql.NullInt32{Int32: 12000, Valid: true},
			SellingPricePaise: sql.NullInt32{Int32: 9900, Valid: true},
			IsOrderable:       listingStatus == "published",
			Status:            listingStatus,
			SourceImportRunID: fixture.sourceImportRunID,
			Version:           1,
		}); err != nil {
			return fmt.Errorf("upsert listing: %w", err)
		}
		stockRowCount := int32(0)
		if !fixture.skipStock {
			if _, err := queries.UpsertStockSnapshot(ctx, UpsertStockSnapshotParams{
				TenantID:          fixture.tenantID,
				StoreID:           fixture.storeID,
				OutletID:          fixture.outletID,
				StockSnapshotID:   fixture.stockSnapshotID,
				ListingID:         fixture.listingID,
				QuantityAvailable: "4.000",
				StockState:        "in_stock",
				SourceImportRunID: fixture.sourceImportRunID,
				FreshnessAt:       time.Now().UTC(),
				Version:           1,
			}); err != nil {
				return fmt.Errorf("upsert stock snapshot: %w", err)
			}
			stockRowCount = 1
		}
		if _, err := queries.InsertCatalogPublishLedger(ctx, InsertCatalogPublishLedgerParams{
			TenantID:             fixture.tenantID,
			StoreID:              fixture.storeID,
			OutletID:             fixture.outletID,
			PublishLedgerID:      fixture.publishLedgerID,
			SourceImportRunID:    fixture.sourceImportRunID,
			ActorID:              testActor,
			ApprovedByActorID:    "owner:aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
			ApprovedAt:           time.Now().UTC(),
			Classification:       "applied",
			BeforeHash:           "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			AfterHash:            "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			CategoryRowCount:     1,
			ProductRowCount:      1,
			ListingRowCount:      1,
			StockRowCount:        stockRowCount,
			CategoryCreatedCount: 1,
			ProductCreatedCount:  1,
			ListingCreatedCount:  1,
			StockCreatedCount:    stockRowCount,
			IdempotencyKeyHash:   "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		}); err != nil {
			return fmt.Errorf("insert publish ledger: %w", err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("insert V2-024 catalog fixture %+v: %v", fixture, err)
	}
}

func assertRLSRoleCannotBypass(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	rows, err := pool.Query(ctx, `
		SELECT role_name, rolsuper, rolbypassrls
		FROM (
			VALUES
				('current_user'::text, current_user),
				('session_user'::text, session_user)
		) AS active_roles(source, role_name)
		JOIN pg_roles ON pg_roles.rolname = active_roles.role_name
	`)
	if err != nil {
		t.Fatalf("inspect RLS database role: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var roleName string
		var superuser, bypassRLS bool
		if err := rows.Scan(&roleName, &superuser, &bypassRLS); err != nil {
			t.Fatalf("scan RLS database role: %v", err)
		}
		if superuser || bypassRLS {
			t.Fatalf("ZAPNA_TEST_DATABASE_URL must use roles without SUPERUSER or BYPASSRLS; role=%s superuser=%t bypassrls=%t", roleName, superuser, bypassRLS)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("inspect RLS database role rows: %v", err)
	}
}

func requireRLSIntegrationDatabaseOrSkip(t *testing.T) {
	t.Helper()
	if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") == "1" {
		t.Fatalf("ZAPNA_TEST_DATABASE_URL is required for %s; required RLS verification must not skip", t.Name())
	}
	runFlag := flag.Lookup("test.run")
	if runFlag != nil {
		pattern := runFlag.Value.String()
		if strings.Contains(pattern, "RLS") || strings.Contains(pattern, "Integration") {
			t.Fatalf("ZAPNA_TEST_DATABASE_URL is required for %s; required RLS verification must not skip", t.Name())
		}
	}
	t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
}

func runMigrations(t *testing.T, dsn string) {
	t.Helper()
	if migratorDSN := os.Getenv("ZAPNA_TEST_MIGRATOR_DATABASE_URL"); migratorDSN != "" {
		dsn = migratorDSN
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open migration database: %v", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set goose dialect: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), "SELECT pg_advisory_lock(2004, 1)"); err != nil {
		t.Fatalf("lock integration migrations: %v", err)
	}
	defer func() {
		if _, err := db.ExecContext(context.Background(), "SELECT pg_advisory_unlock(2004, 1)"); err != nil {
			t.Fatalf("unlock integration migrations: %v", err)
		}
	}()
	migrationDir := filepath.Join("..", "..", "migrations")
	if err := goose.Up(db, migrationDir); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
}

func insertAuditFixture(t *testing.T, ctx context.Context, db Beginner, auditID, tenantID, action string) {
	t.Helper()

	err := WithTenant(ctx, db, TenantContext{
		TenantID:  tenantID,
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_audit_log (
				id, tenant_id, request_id, actor_type, actor_id, action, decision,
				reason, retention_class, created_at
			)
			VALUES ($1, $2, $3, 'operator', $4, $5, 'allow', 'rls fixture', 'security', now())
			ON CONFLICT (id) DO NOTHING
		`, auditID, tenantID, testRequest, testActor, action)
		return err
	})
	if err != nil {
		t.Fatalf("insert audit fixture for tenant %s: %v", tenantID, err)
	}
}

func insertIdempotencyFixture(t *testing.T, ctx context.Context, db Beginner, tenantID, scope, key string) {
	t.Helper()

	err := WithTenant(ctx, db, TenantContext{
		TenantID:  tenantID,
		RequestID: testRequest,
		ActorID:   testActor,
	}, func(ctx context.Context, tx Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO idempotency_record (
				tenant_id, scope, key, request_hash, state, actor_type, actor_id,
				request_id, expires_at, created_at, updated_at
			)
			VALUES ($1, $2, $3, 'sha256:test-request', 'in_progress', 'operator', $4, $5, now() + interval '1 day', now(), now())
			ON CONFLICT (tenant_id, scope, key) DO NOTHING
		`, tenantID, scope, key, testActor, testRequest)
		return err
	})
	if err != nil {
		t.Fatalf("insert idempotency fixture for tenant %s: %v", tenantID, err)
	}
}

type poolBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

var _ Beginner = (*pgxpool.Pool)(nil)
var _ Tx = (*recordingTx)(nil)

func assertCommandTag(_ pgconn.CommandTag) {}
