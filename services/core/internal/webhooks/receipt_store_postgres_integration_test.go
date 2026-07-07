package webhooks

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/zapna/core/internal/api"
	coredb "github.com/zapna/core/internal/db"
)

func TestPostgresReceiptStorePersistsReceiptsAndDuplicateSemantics(t *testing.T) {
	pool := openReceiptStoreTestDB(t)
	ctx := context.Background()
	store := NewPostgresReceiptStore(pool)

	receiptID, _ := api.ResolveRequestID("")
	requestID, _ := api.ResolveRequestID("")
	tenantID, _ := api.ResolveRequestID("")
	providerEventID := "evt_pg_" + receiptID
	receipt := WebhookReceipt{
		ID:                 receiptID,
		Provider:           "testpay",
		ProviderEventID:    providerEventID,
		RawBodyHash:        "sha256:raw-body-" + receiptID,
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		ResolvedTenantID:   tenantID,
		ObjectRefType:      "payment",
		ObjectRefID:        "pay_" + receiptID,
		State:              ReceiptTenantResolved,
		RequestID:          requestID,
		ReceivedAt:         fixedNow(),
	}

	inserted, err := store.Insert(ctx, receipt, DuplicatePolicy{})
	if err != nil {
		t.Fatalf("first insert returned error: %v", err)
	}
	if inserted.Duplicate {
		t.Fatalf("first insert marked duplicate")
	}
	assertReceiptPersisted(t, ctx, pool, receipt)

	replay, err := store.Insert(ctx, receipt, DuplicatePolicy{})
	if err != nil {
		t.Fatalf("exact replay returned error: %v", err)
	}
	if !replay.Duplicate || replay.Receipt.State != ReceiptDuplicate {
		t.Fatalf("exact replay = %#v, want duplicate receipt state", replay)
	}

	conflicting := receipt
	conflicting.ID, _ = api.ResolveRequestID("")
	conflicting.RawBodyHash = "sha256:different-" + conflicting.ID
	_, err = store.Insert(ctx, conflicting, DuplicatePolicy{})
	if !errors.Is(err, ErrDuplicateReceiptConflict) {
		t.Fatalf("conflicting duplicate error = %v, want ErrDuplicateReceiptConflict", err)
	}
}

func TestPostgresReceiptStoreRawBodyHashDeduplicationRequiresOptIn(t *testing.T) {
	pool := openReceiptStoreTestDB(t)
	ctx := context.Background()
	store := NewPostgresReceiptStore(pool)

	rawBodyHash := "sha256:raw-body-no-event-" + uniqueTestSuffix(t)
	first := postgresTestReceipt(t, WebhookReceipt{
		Provider:           "testpay",
		RawBodyHash:        rawBodyHash,
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		State:              ReceiptVerified,
	})
	if _, err := store.Insert(ctx, first, DuplicatePolicy{}); err != nil {
		t.Fatalf("first non-opt-in insert returned error: %v", err)
	}
	second := postgresTestReceipt(t, first)
	second.ID, _ = api.ResolveRequestID("")
	second.RequestID, _ = api.ResolveRequestID("")
	inserted, err := store.Insert(ctx, second, DuplicatePolicy{})
	if err != nil {
		t.Fatalf("second non-opt-in insert returned error: %v", err)
	}
	if inserted.Duplicate {
		t.Fatalf("second non-opt-in insert = %#v, want independent receipt", inserted)
	}

	optInHash := "sha256:raw-body-opt-in-" + uniqueTestSuffix(t)
	optInFirst := postgresTestReceipt(t, WebhookReceipt{
		Provider:           "testpay",
		RawBodyHash:        optInHash,
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		State:              ReceiptVerified,
	})
	if _, err := store.Insert(ctx, optInFirst, DuplicatePolicy{RawBodyHashUnique: true}); err != nil {
		t.Fatalf("first opt-in insert returned error: %v", err)
	}
	optInSecond := postgresTestReceipt(t, optInFirst)
	optInSecond.ID, _ = api.ResolveRequestID("")
	optInSecond.RequestID, _ = api.ResolveRequestID("")
	replay, err := store.Insert(ctx, optInSecond, DuplicatePolicy{RawBodyHashUnique: true})
	if err != nil {
		t.Fatalf("second opt-in insert returned error: %v", err)
	}
	if !replay.Duplicate || replay.Receipt.State != ReceiptDuplicate {
		t.Fatalf("second opt-in insert = %#v, want duplicate receipt", replay)
	}
}

func TestPostgresReceiptStorePersistsUnresolvedDeadLetterAndReplayStates(t *testing.T) {
	pool := openReceiptStoreTestDB(t)
	ctx := context.Background()
	store := NewPostgresReceiptStore(pool)

	receiptID, _ := api.ResolveRequestID("")
	requestID, _ := api.ResolveRequestID("")
	receipt := WebhookReceipt{
		ID:                 receiptID,
		Provider:           "testpay",
		ProviderEventID:    "evt_unresolved_" + receiptID,
		RawBodyHash:        "sha256:unresolved-" + receiptID,
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		ObjectRefType:      "payment",
		ObjectRefID:        "pay_unresolved_" + receiptID,
		State:              ReceiptTenantUnresolved,
		ErrorCode:          "webhook.tenant_unresolved",
		RequestID:          requestID,
		ReceivedAt:         fixedNow().Add(-20 * time.Minute),
	}

	if _, err := store.Insert(ctx, receipt, DuplicatePolicy{RawBodyHashUnique: true}); err != nil {
		t.Fatalf("insert unresolved receipt returned error: %v", err)
	}

	deadLettered, err := store.UpdateState(ctx, receipt.ID, ReceiptDeadLettered, TransitionAudit{
		Capability: "webhook.receipt.dead_letter",
		Reason:     "tenant mapping SLA elapsed",
	}, "webhook.tenant_unresolved", time.Time{})
	if err != nil {
		t.Fatalf("dead-letter transition returned error: %v", err)
	}
	if deadLettered.State != ReceiptDeadLettered || deadLettered.ErrorCode != "webhook.tenant_unresolved" {
		t.Fatalf("dead-lettered receipt = %#v, want dead_lettered with preserved error", deadLettered)
	}

	_, err = store.UpdateState(ctx, receipt.ID, ReceiptDispatched, TransitionAudit{
		Capability: "webhook.receipt.replay",
		Reason:     "operator requested safe replay",
		ActorID:    "99999999-9999-4999-8999-999999999999",
		RequestID:  requestID,
		At:         fixedNow(),
	}, "", fixedNow().Add(time.Minute))
	if !errors.Is(err, ErrReceiptInvariantViolation) {
		t.Fatalf("unresolved dead-letter replay error = %v, want ErrReceiptInvariantViolation", err)
	}

	resolvedDeadLetter := postgresTestReceipt(t, WebhookReceipt{
		Provider:           "testpay",
		ProviderEventID:    "evt_resolved_deadletter_" + uniqueTestSuffix(t),
		RawBodyHash:        "sha256:resolved-deadletter-" + uniqueTestSuffix(t),
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		ResolvedTenantID:   tenantIDForPostgresTest(t),
		ObjectRefType:      "payment",
		ObjectRefID:        "pay_resolved_deadletter_" + uniqueTestSuffix(t),
		State:              ReceiptDeadLettered,
		ErrorCode:          "webhook.dispatch_failed",
	})
	if _, err := store.Insert(ctx, resolvedDeadLetter, DuplicatePolicy{}); err != nil {
		t.Fatalf("insert resolved dead-letter receipt returned error: %v", err)
	}

	auditor := &recordingReceiptTransitionAuditor{}
	storeWithAudit := NewPostgresReceiptStoreWithAuditor(pool, auditor)
	dispatchedAt := fixedNow().Add(time.Minute)
	dispatched, err := storeWithAudit.UpdateState(ctx, resolvedDeadLetter.ID, ReceiptDispatched, TransitionAudit{
		Capability: "webhook.receipt.replay",
		Reason:     "operator requested safe replay",
		ActorID:    "99999999-9999-4999-8999-999999999999",
		RequestID:  requestID,
		At:         fixedNow(),
	}, "", dispatchedAt)
	if err != nil {
		t.Fatalf("audited replay transition returned error: %v", err)
	}
	if dispatched.State != ReceiptDispatched || !dispatched.ProcessedAt.Equal(dispatchedAt) || dispatched.ErrorCode != "" {
		t.Fatalf("dispatched receipt = %#v, want dispatch timestamp and cleared error", dispatched)
	}
	if len(auditor.events) != 1 ||
		auditor.events[0].Capability != "webhook.receipt.replay" ||
		auditor.events[0].Reason != "operator requested safe replay" ||
		auditor.events[0].ReceiptID != resolvedDeadLetter.ID {
		t.Fatalf("replay audit events = %#v, want exact replay evidence", auditor.events)
	}

	_, err = storeWithAudit.UpdateState(ctx, resolvedDeadLetter.ID, ReceiptDispatched, TransitionAudit{
		Capability: "webhook.receipt.replay",
	}, "", time.Time{})
	if !errors.Is(err, ErrReceiptTransitionDenied) {
		t.Fatalf("unaudited replay error = %v, want ErrReceiptTransitionDenied", err)
	}
}

func TestPostgresReceiptStoreResolvesUnresolvedReceiptWithServerOwnedTenantID(t *testing.T) {
	pool := openReceiptStoreTestDB(t)
	ctx := context.Background()
	store := NewPostgresReceiptStore(pool)

	tenantID := tenantIDForPostgresTest(t)
	receipt := postgresTestReceipt(t, WebhookReceipt{
		Provider:           "testpay",
		ProviderEventID:    "evt_late_resolve_" + uniqueTestSuffix(t),
		RawBodyHash:        "sha256:late-resolve-" + uniqueTestSuffix(t),
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		ObjectRefType:      "payment",
		ObjectRefID:        "pay_late_resolve_" + uniqueTestSuffix(t),
		State:              ReceiptTenantUnresolved,
		ErrorCode:          "webhook.tenant_unresolved",
	})
	if _, err := store.Insert(ctx, receipt, DuplicatePolicy{}); err != nil {
		t.Fatalf("insert unresolved receipt returned error: %v", err)
	}

	resolved, err := store.ResolveTenant(ctx, receipt.ID, tenantID)
	if err != nil {
		t.Fatalf("ResolveTenant returned error: %v", err)
	}
	if resolved.State != ReceiptTenantResolved ||
		resolved.ResolvedTenantID != tenantID ||
		resolved.ErrorCode != "" ||
		resolved.SignatureStatus != SignatureVerified {
		t.Fatalf("resolved receipt = %#v, want tenant_resolved with tenant id and cleared unresolved error", resolved)
	}
	assertReceiptPersisted(t, ctx, pool, resolved)
}

func TestPostgresWebhookReceiptStateConstraintsRejectMissingTenant(t *testing.T) {
	pool := openReceiptStoreTestDB(t)
	ctx := context.Background()

	receiptID, _ := api.ResolveRequestID("")
	requestID, _ := api.ResolveRequestID("")
	err := coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "webhook.receipt.insert",
		RequestID: requestID,
		ActorID:   "service:webhook-receipt-store",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_webhook_receipt (
				id, provider, raw_body_hash, signature_status, provider_account_ref,
				state, request_id, received_at, created_at, updated_at
			)
			VALUES (
				$1::uuid, 'testpay', $2, 'verified', 'acct_test',
				'dispatched', $3::uuid, $4, now(), now()
			)
		`, receiptID, "sha256:invalid-dispatched-"+receiptID, requestID, fixedNow())
		return err
	})
	if err == nil {
		t.Fatalf("invalid dispatched receipt without resolved tenant inserted successfully")
	}
}

func TestPostgresReceiptReplayAuditUsesTenantContextForNonSuperuser(t *testing.T) {
	pool := openReceiptStoreTestDB(t)
	ctx := context.Background()
	requireNonSuperuserNoBypassRLS(t, ctx, pool)

	tenantID := tenantIDForPostgresTest(t)
	requestID, _ := api.ResolveRequestID("")
	actorID := "99999999-9999-4999-8999-999999999999"
	receipt := postgresTestReceipt(t, WebhookReceipt{
		Provider:           "testpay",
		ProviderEventID:    "evt_rls_replay_" + uniqueTestSuffix(t),
		RawBodyHash:        "sha256:rls-replay-" + uniqueTestSuffix(t),
		SignatureStatus:    SignatureVerified,
		ProviderAccountRef: "acct_test",
		ResolvedTenantID:   tenantID,
		ObjectRefType:      "payment",
		ObjectRefID:        "pay_rls_replay_" + uniqueTestSuffix(t),
		State:              ReceiptDeadLettered,
		ErrorCode:          "webhook.dispatch_failed",
	})

	if _, err := NewPostgresReceiptStore(pool).Insert(ctx, receipt, DuplicatePolicy{}); err != nil {
		t.Fatalf("insert resolved dead-letter receipt: %v", err)
	}
	store := NewPostgresReceiptStoreWithAuditor(pool, NewPostgresReceiptTransitionAuditor(pool))
	if _, err := store.UpdateState(ctx, receipt.ID, ReceiptDispatched, TransitionAudit{
		Capability: "webhook.receipt.replay",
		Reason:     "case CASE-456 non-superuser replay audit proof",
		ActorID:    actorID,
		RequestID:  requestID,
		At:         fixedNow(),
	}, "", fixedNow().Add(time.Minute)); err != nil {
		t.Fatalf("replay transition with tenant-scoped audit returned error: %v", err)
	}

	var visibleWithTenant int
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  tenantID,
		RequestID: requestID,
		ActorID:   actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM api_audit_log
			WHERE action = 'webhook.receipt.replay'
			  AND target_id = $1
			  AND request_id = $2::uuid
		`, receipt.ID, requestID).Scan(&visibleWithTenant)
	})
	if err != nil {
		t.Fatalf("read replay audit under tenant context: %v", err)
	}
	if visibleWithTenant != 1 {
		t.Fatalf("tenant-visible replay audit rows = %d, want 1", visibleWithTenant)
	}

	var visibleWithoutContext int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM api_audit_log
		WHERE action = 'webhook.receipt.replay'
		  AND target_id = $1
		  AND request_id = $2::uuid
	`, receipt.ID, requestID).Scan(&visibleWithoutContext); err != nil {
		t.Fatalf("read replay audit without tenant context: %v", err)
	}
	if visibleWithoutContext != 0 {
		t.Fatalf("replay audit visible without tenant context = %d, want 0", visibleWithoutContext)
	}
}

func TestPostgresProviderSecurityAuditorUsesPlatformContextForNonSuperuser(t *testing.T) {
	pool := openReceiptStoreTestDB(t)
	ctx := context.Background()
	requireNonSuperuserNoBypassRLS(t, ctx, pool)

	requestID, _ := api.ResolveRequestID("")
	auditor := NewPostgresProviderSecurityAuditor(pool)
	if err := auditor.RecordProviderSecurity(ctx, SecurityAuditEvent{
		Provider:           "testpay",
		ProviderAccountRef: "acct_test",
		RequestID:          requestID,
		Code:               "webhook.signature_invalid",
		At:                 fixedNow(),
	}); err != nil {
		t.Fatalf("provider security audit returned error: %v", err)
	}

	var visibleWithPlatformContext int
	err := coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "webhook.provider_security.audit",
		RequestID: requestID,
		ActorID:   "service:webhook-security-auditor",
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM api_audit_log
			WHERE tenant_id = $1::uuid
			  AND action = 'webhook.signature_invalid'
			  AND request_id = $2::uuid
		`, coredb.PlatformTenantID, requestID).Scan(&visibleWithPlatformContext)
	})
	if err != nil {
		t.Fatalf("read provider security audit under platform context: %v", err)
	}
	if visibleWithPlatformContext != 1 {
		t.Fatalf("platform-visible provider security audit rows = %d, want 1", visibleWithPlatformContext)
	}

	var visibleWithoutContext int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM api_audit_log
		WHERE action = 'webhook.signature_invalid'
		  AND request_id = $1::uuid
	`, requestID).Scan(&visibleWithoutContext); err != nil {
		t.Fatalf("read provider security audit without tenant context: %v", err)
	}
	if visibleWithoutContext != 0 {
		t.Fatalf("provider security audit visible without tenant context = %d, want 0", visibleWithoutContext)
	}
}

func openReceiptStoreTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("ZAPNA_TEST_DATABASE_URL is not set")
	}
	runReceiptStoreMigrations(t, dsn)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func requireNonSuperuserNoBypassRLS(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	var isSuperuser, bypassesRLS bool
	if err := pool.QueryRow(ctx, `
		SELECT rolsuper, rolbypassrls
		FROM pg_roles
		WHERE rolname = current_user
	`).Scan(&isSuperuser, &bypassesRLS); err != nil {
		t.Fatalf("read current database role privileges: %v", err)
	}
	if isSuperuser || bypassesRLS {
		t.Fatalf("ZAPNA_TEST_DATABASE_URL must use a role without SUPERUSER or BYPASSRLS; superuser=%t bypassrls=%t", isSuperuser, bypassesRLS)
	}
}

func runReceiptStoreMigrations(t *testing.T, dsn string) {
	t.Helper()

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

func assertReceiptPersisted(t *testing.T, ctx context.Context, pool *pgxpool.Pool, want WebhookReceipt) {
	t.Helper()

	var got WebhookReceipt
	requestID := want.RequestID
	if requestID == "" {
		requestID, _ = api.ResolveRequestID("")
	}
	err := coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "webhook.receipt.update_state.lookup",
		RequestID: requestID,
		ActorID:   "service:webhook-receipt-store",
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT id::text, provider, COALESCE(provider_event_id, ''), raw_body_hash,
			       signature_status, provider_account_ref, COALESCE(resolved_tenant_id::text, ''),
			       COALESCE(object_ref_type, ''), COALESCE(object_ref_id, ''), state,
			       COALESCE(error_code, ''), request_id::text, received_at
			FROM api_webhook_receipt
			WHERE id = $1::uuid
		`, want.ID).Scan(
			&got.ID,
			&got.Provider,
			&got.ProviderEventID,
			&got.RawBodyHash,
			&got.SignatureStatus,
			&got.ProviderAccountRef,
			&got.ResolvedTenantID,
			&got.ObjectRefType,
			&got.ObjectRefID,
			&got.State,
			&got.ErrorCode,
			&got.RequestID,
			&got.ReceivedAt,
		)
	})
	if err != nil {
		t.Fatalf("read persisted receipt: %v", err)
	}
	if got.ID != want.ID ||
		got.Provider != want.Provider ||
		got.ProviderEventID != want.ProviderEventID ||
		got.RawBodyHash != want.RawBodyHash ||
		got.SignatureStatus != want.SignatureStatus ||
		got.ProviderAccountRef != want.ProviderAccountRef ||
		got.ResolvedTenantID != want.ResolvedTenantID ||
		got.ObjectRefType != want.ObjectRefType ||
		got.ObjectRefID != want.ObjectRefID ||
		got.State != want.State ||
		got.ErrorCode != want.ErrorCode ||
		got.RequestID != want.RequestID ||
		!got.ReceivedAt.Equal(want.ReceivedAt) {
		t.Fatalf("persisted receipt = %#v, want %#v", got, want)
	}
}

func postgresTestReceipt(t *testing.T, receipt WebhookReceipt) WebhookReceipt {
	t.Helper()
	if receipt.ID == "" {
		receipt.ID, _ = api.ResolveRequestID("")
	}
	if receipt.RequestID == "" {
		receipt.RequestID, _ = api.ResolveRequestID("")
	}
	if receipt.ReceivedAt.IsZero() {
		receipt.ReceivedAt = fixedNow()
	}
	return receipt
}

func uniqueTestSuffix(t *testing.T) string {
	t.Helper()
	value, _ := api.ResolveRequestID("")
	return value
}

func tenantIDForPostgresTest(t *testing.T) string {
	t.Helper()
	value, _ := api.ResolveRequestID("")
	return value
}
