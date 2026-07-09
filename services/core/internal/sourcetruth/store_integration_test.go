package sourcetruth

import (
	"context"
	"database/sql"
	"errors"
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
	coredb "github.com/zapna/core/internal/db"
)

func TestPostgresGuardrailEventStore(t *testing.T) {
	ctx, pool := sourceTruthGuardrailEventIntegrationPool(t)
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	store := NewPostgresGuardrailEventStore(pool)
	store.Now = func() time.Time { return now }
	store.NewUUID = fixedSourceTruthGuardrailEventUUIDs(
		sourceTruthGuardrailEventPassedID,
		sourceTruthGuardrailEventBlockedID,
		sourceTruthGuardrailAuditID,
	)

	passedRequest := CheckRequest{
		StoreID:        sourceTruthGuardrailTenantA,
		OutletID:       sourceTruthGuardrailOutletID,
		SourceSpec:     SourceSpecV2024,
		CurrentState:   AuthorityStateZapnaPublishedAuthority,
		ProposedAction: ProposedActionCheckoutAuthority,
		SafeRef:        "listing:published001",
	}
	passedResponse, err := EvaluateCheck(passedRequest)
	if err != nil {
		t.Fatalf("evaluate passed guardrail check: %v", err)
	}
	passedEvent, err := store.RecordCheck(ctx, GuardrailCheckEventInput{
		RequestID: sourceTruthGuardrailRequestA,
		ActorID:   "service:source-truth-integration-test",
		Request:   passedRequest,
		Response:  passedResponse,
		CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("record passed guardrail event: %v", err)
	}
	if passedEvent.EventID != sourceTruthGuardrailEventPassedID || passedEvent.AuditEventID != "" {
		t.Fatalf("passed event = %#v, want event id %s and no audit id", passedEvent, sourceTruthGuardrailEventPassedID)
	}

	blockedRequest := CheckRequest{
		StoreID:        sourceTruthGuardrailTenantA,
		OutletID:       sourceTruthGuardrailOutletID,
		SourceSpec:     SourceSpecV2029,
		CurrentState:   AuthorityStateSourceEvidenceUploaded,
		ProposedAction: ProposedActionCheckoutAuthority,
		SafeRef:        "upload:batch001",
	}
	blockedResponse, err := EvaluateCheck(blockedRequest)
	if err != nil {
		t.Fatalf("evaluate blocked guardrail check: %v", err)
	}
	blockedEvent, err := store.RecordCheck(ctx, GuardrailCheckEventInput{
		RequestID: sourceTruthGuardrailRequestB,
		ActorID:   "service:source-truth-integration-test",
		Request:   blockedRequest,
		Response:  blockedResponse,
		CreatedAt: now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("record blocked guardrail event: %v", err)
	}
	if blockedEvent.AuditEventID != sourceTruthGuardrailAuditID {
		t.Fatalf("blocked event audit id = %q, want %q", blockedEvent.AuditEventID, sourceTruthGuardrailAuditID)
	}
	assertSourceTruthGuardrailAuditRow(t, ctx, pool, sourceTruthGuardrailAuditID, "upload:batch001", string(GuardrailSourceFileNotCheckoutAuthority))

	tenantEvents, err := store.ListTenantEvents(ctx, GuardrailEventListFilter{
		TenantID:  sourceTruthGuardrailTenantA,
		StoreID:   sourceTruthGuardrailTenantA,
		OutletID:  sourceTruthGuardrailOutletID,
		RequestID: sourceTruthGuardrailRequestC,
		ActorID:   "service:source-truth-integration-test",
		Since:     now.Add(-time.Hour),
		Before:    now.Add(time.Hour),
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("list tenant guardrail events: %v", err)
	}
	assertGuardrailEventIDs(t, tenantEvents, sourceTruthGuardrailEventBlockedID, sourceTruthGuardrailEventPassedID)

	wrongTenantEvents, err := store.ListTenantEvents(ctx, GuardrailEventListFilter{
		TenantID:  sourceTruthGuardrailTenantB,
		StoreID:   sourceTruthGuardrailTenantA,
		OutletID:  sourceTruthGuardrailOutletID,
		RequestID: sourceTruthGuardrailRequestD,
		ActorID:   "service:source-truth-integration-test",
		Since:     now.Add(-time.Hour),
		Before:    now.Add(time.Hour),
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("list wrong-tenant guardrail events: %v", err)
	}
	if len(wrongTenantEvents) != 0 {
		t.Fatalf("wrong tenant saw %d guardrail events, want 0", len(wrongTenantEvents))
	}

	supportEvents, err := store.ListSupportEvents(ctx, GuardrailEventListFilter{
		StoreID:             sourceTruthGuardrailTenantA,
		OutletID:            sourceTruthGuardrailOutletID,
		SupportCaseID:       sourceTruthGuardrailSupportCaseID,
		SupportCaseStoreID:  sourceTruthGuardrailTenantA,
		SupportCaseOutletID: sourceTruthGuardrailOutletID,
		RequestID:           sourceTruthGuardrailRequestE,
		ActorID:             sourceTruthGuardrailRequesterActorID,
		Since:               now.Add(-time.Hour),
		Before:              now.Add(time.Hour),
		Limit:               10,
	})
	if err == nil {
		t.Fatal("list support guardrail events without an authoritative case scope row succeeded")
	}
	seedSourceTruthGuardrailCanonicalSupportCase(t, ctx, pool, now)
	assertSourceTruthGuardrailSupportCaseScopeInsertRequiresBinding(t, ctx, pool, now)
	assertSourceTruthGuardrailSupportCaseScopeRejectsOrphanCase(t, ctx, pool, now)
	seedSourceTruthGuardrailSupportCaseScope(t, ctx, pool, sourceTruthGuardrailSupportCaseID, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, time.Now().UTC().Add(time.Hour))

	supportEvents, err = store.ListSupportEvents(ctx, GuardrailEventListFilter{
		StoreID:             sourceTruthGuardrailTenantA,
		OutletID:            sourceTruthGuardrailOutletID,
		SupportCaseID:       sourceTruthGuardrailSupportCaseID,
		SupportCaseStoreID:  sourceTruthGuardrailTenantA,
		SupportCaseOutletID: sourceTruthGuardrailOutletID,
		RequestID:           sourceTruthGuardrailRequestE,
		ActorID:             sourceTruthGuardrailRequesterActorID,
		Since:               now.Add(-time.Hour),
		Before:              now.Add(time.Hour),
		Limit:               10,
	})
	if err == nil {
		t.Fatal("list support guardrail events with scope row but without canonical case target binding succeeded")
	}
	seedSourceTruthGuardrailCanonicalSupportCaseWithTargetBinding(t, ctx, pool, now)
	seedSourceTruthGuardrailSupportCaseScope(t, ctx, pool, sourceTruthGuardrailAuthorizedSupportCaseID, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, time.Now().UTC().Add(time.Hour))

	supportEvents, err = store.ListSupportEvents(ctx, GuardrailEventListFilter{
		StoreID:             sourceTruthGuardrailTenantA,
		OutletID:            sourceTruthGuardrailOutletID,
		SupportCaseID:       sourceTruthGuardrailAuthorizedSupportCaseID,
		SupportCaseStoreID:  sourceTruthGuardrailTenantA,
		SupportCaseOutletID: sourceTruthGuardrailOutletID,
		RequestID:           sourceTruthGuardrailRequestE,
		ActorID:             sourceTruthGuardrailRequesterActorID,
		Since:               now.Add(-time.Hour),
		Before:              now.Add(time.Hour),
		Limit:               10,
	})
	if err != nil {
		t.Fatalf("list support guardrail events: %v", err)
	}
	assertGuardrailEventIDs(t, supportEvents, sourceTruthGuardrailEventBlockedID, sourceTruthGuardrailEventPassedID)

	unsafeRequest := passedRequest
	unsafeRequest.SafeRef = "listing:pay_card"
	unsafeResponse := passedResponse
	unsafeResponse.SafeRef = unsafeRequest.SafeRef
	if _, err := store.RecordCheck(ctx, GuardrailCheckEventInput{
		RequestID: sourceTruthGuardrailRequestF,
		ActorID:   "service:source-truth-integration-test",
		Request:   unsafeRequest,
		Response:  unsafeResponse,
		CreatedAt: now.Add(2 * time.Minute),
	}); err == nil {
		t.Fatal("record guardrail event with provider-token-shaped safe_ref succeeded, want rejection")
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  sourceTruthGuardrailTenantA,
		RequestID: sourceTruthGuardrailRequestI,
		ActorID:   "service:source-truth-integration-test",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_event (
				event_id, tenant_id, store_id, outlet_id, source_spec,
				guardrail_code, result, safe_ref, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'passed', 'order:customer-98765-43210', $7)
		`, sourceTruthGuardrailDecoratedPhoneEventID, sourceTruthGuardrailTenantA, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, string(SourceSpecV2024), string(GuardrailPublishedCatalogRequiredCheckout), now.Add(3*time.Minute))
		return err
	})
	if err == nil {
		t.Fatal("direct SQL insert with decorated phone-like safe_ref succeeded, want database safe_ref check rejection")
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  sourceTruthGuardrailTenantA,
		RequestID: sourceTruthGuardrailRequestK,
		ActorID:   "service:source-truth-integration-test",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_event (
				event_id, tenant_id, store_id, outlet_id, source_spec,
				guardrail_code, result, safe_ref, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'passed', 'order:customer-abc123', $7)
		`, sourceTruthGuardrailCustomerMarkerEventID, sourceTruthGuardrailTenantA, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, string(SourceSpecV2024), string(GuardrailPublishedCatalogRequiredCheckout), now.Add(4*time.Minute))
		return err
	})
	if err == nil {
		t.Fatal("direct SQL insert with customer-marker safe_ref succeeded, want database safe_ref check rejection")
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  sourceTruthGuardrailTenantA,
		RequestID: sourceTruthGuardrailRequestM,
		ActorID:   "service:source-truth-integration-test",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_event (
				event_id, tenant_id, store_id, outlet_id, source_spec,
				guardrail_code, result, safe_ref, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'passed', 'listing:reviewpiabc', $7)
		`, sourceTruthGuardrailPIMarkerEventID, sourceTruthGuardrailTenantA, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, string(SourceSpecV2024), string(GuardrailPublishedCatalogRequiredCheckout), now.Add(5*time.Minute))
		return err
	})
	if err == nil {
		t.Fatal("direct SQL insert with pi-marker safe_ref succeeded, want database safe_ref check rejection")
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  sourceTruthGuardrailTenantA,
		RequestID: sourceTruthGuardrailRequestJ,
		ActorID:   "service:source-truth-integration-test",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_event (
				event_id, tenant_id, store_id, outlet_id, source_spec,
				guardrail_code, result, safe_ref, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'passed', 'listing:paymentx', $7)
		`, sourceTruthGuardrailPaymentMarkerEventID, sourceTruthGuardrailTenantA, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, string(SourceSpecV2024), string(GuardrailPublishedCatalogRequiredCheckout), now.Add(6*time.Minute))
		return err
	})
	if err == nil {
		t.Fatal("direct SQL insert with payment-marker-shaped safe_ref succeeded, want database safe_ref check rejection")
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  sourceTruthGuardrailTenantA,
		RequestID: sourceTruthGuardrailRequestN,
		ActorID:   "service:source-truth-integration-test",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_event (
				event_id, tenant_id, store_id, outlet_id, source_spec,
				guardrail_code, result, safe_ref, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'passed', 'listing:pos_payload_export_123', $7)
		`, sourceTruthGuardrailPOSPayloadEventID, sourceTruthGuardrailTenantA, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, string(SourceSpecV2024), string(GuardrailPublishedCatalogRequiredCheckout), now.Add(7*time.Minute))
		return err
	})
	if err == nil {
		t.Fatal("direct SQL insert with POS-payload-shaped safe_ref succeeded, want database safe_ref check rejection")
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  sourceTruthGuardrailTenantA,
		RequestID: sourceTruthGuardrailRequestO,
		ActorID:   "service:source-truth-integration-test",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_event (
				event_id, tenant_id, store_id, outlet_id, source_spec,
				guardrail_code, result, safe_ref, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'passed', 'flag:source_truth.pos_writeback', $7)
		`, sourceTruthGuardrailFlagPolicyMarkerEventID, sourceTruthGuardrailTenantA, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, string(SourceSpecV2035), string(GuardrailDomainGuardCannotWeakenSecurity), now.Add(8*time.Minute))
		return err
	})
	if err != nil {
		t.Fatalf("direct SQL insert with canonical policy-marker flag safe_ref failed: %v", err)
	}

	err = coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  sourceTruthGuardrailTenantA,
		RequestID: sourceTruthGuardrailRequestP,
		ActorID:   "service:source-truth-integration-test",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_event (
				event_id, tenant_id, store_id, outlet_id, source_spec,
				guardrail_code, result, safe_ref, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'passed', 'listing:mismatched-store-001', $7)
		`, sourceTruthGuardrailMismatchedStoreEventID, sourceTruthGuardrailTenantA, sourceTruthGuardrailTenantB, sourceTruthGuardrailOutletID, string(SourceSpecV2024), string(GuardrailPublishedCatalogRequiredCheckout), now.Add(9*time.Minute))
		return err
	})
	if err == nil {
		t.Fatal("direct SQL insert with tenant_id/store_id mismatch succeeded, want database scope constraint rejection")
	}

	err = coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "source_truth.guardrail_event.support_read",
		RequestID: sourceTruthGuardrailRequestH,
		ActorID:   "service:source-truth-diagnostics",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_event (
				event_id, tenant_id, store_id, outlet_id, source_spec,
				guardrail_code, result, safe_ref, created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, 'passed', 'listing:platformwrite001', $7)
		`, sourceTruthGuardrailPlatformWriteEventID, coredb.PlatformTenantID, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, string(SourceSpecV2024), string(GuardrailPublishedCatalogRequiredCheckout), now.Add(10*time.Minute))
		return err
	})
	if err == nil {
		t.Fatal("platform support context inserted source_truth_guardrail_event row, want RLS denial")
	}
}

func sourceTruthGuardrailEventIntegrationPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()

	dsn := os.Getenv("ZAPNA_TEST_DATABASE_URL")
	if dsn == "" {
		if sourceTruthGuardrailEventIntegrationDBRequired(t) {
			t.Fatalf("ZAPNA_TEST_DATABASE_URL is required for %s; required V2-032-03 integration verification must not skip", t.Name())
		}
		t.Skip("ZAPNA_TEST_DATABASE_URL is required for source-truth guardrail event integration tests")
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
	assertSourceTruthGuardrailIntegrationRoleEnforcesRLS(t, ctx, sqlDB)

	schema := freshSourceTruthGuardrailEventSchemaName(t)
	if _, err := sqlDB.ExecContext(ctx, "CREATE SCHEMA "+quoteSourceTruthGuardrailIdentifier(schema)); err != nil {
		t.Fatalf("create fresh integration schema %s: %v", schema, err)
	}
	t.Cleanup(func() {
		cleanupDB, err := sql.Open("pgx", dsn)
		if err != nil {
			t.Logf("open cleanup database for %s: %v", schema, err)
			return
		}
		defer cleanupDB.Close()
		if _, err := cleanupDB.ExecContext(context.Background(), "DROP SCHEMA IF EXISTS "+quoteSourceTruthGuardrailIdentifier(schema)+" CASCADE"); err != nil {
			t.Logf("drop fresh integration schema %s: %v", schema, err)
		}
	})
	if _, err := sqlDB.ExecContext(ctx, "SET search_path = "+quoteSourceTruthGuardrailIdentifier(schema)); err != nil {
		t.Fatalf("set fresh integration search_path: %v", err)
	}
	assertSourceTruthGuardrailFreshSchema(t, ctx, sqlDB)

	migrationDir := filepath.Join("..", "..", "migrations")
	if err := goose.Up(sqlDB, migrationDir); err != nil {
		t.Fatalf("goose.Up: %v", err)
	}
	assertSourceTruthGuardrailMigrationApplied(t, ctx, sqlDB)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("pgxpool.ParseConfig: %v", err)
	}
	if poolConfig.ConnConfig.RuntimeParams == nil {
		poolConfig.ConnConfig.RuntimeParams = map[string]string{}
	}
	poolConfig.ConnConfig.RuntimeParams["search_path"] = schema + ",public"
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatalf("pgxpool.NewWithConfig: %v", err)
	}
	t.Cleanup(pool.Close)
	return ctx, pool
}

func sourceTruthGuardrailEventIntegrationDBRequired(t *testing.T) bool {
	if os.Getenv("ZAPNA_REQUIRE_INTEGRATION_DB") == "1" {
		return true
	}
	runFlag := flag.Lookup("test.run")
	return runFlag != nil && strings.Contains(runFlag.Value.String(), "TestPostgresGuardrailEventStore")
}

func assertSourceTruthGuardrailIntegrationRoleEnforcesRLS(t *testing.T, ctx context.Context, dbConn *sql.DB) {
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

func assertSourceTruthGuardrailFreshSchema(t *testing.T, ctx context.Context, dbConn *sql.DB) {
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

func assertSourceTruthGuardrailMigrationApplied(t *testing.T, ctx context.Context, dbConn *sql.DB) {
	t.Helper()

	var migrationApplied bool
	if err := dbConn.QueryRowContext(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM goose_db_version
		  WHERE version_id = 202607050032
		    AND is_applied
		)
	`).Scan(&migrationApplied); err != nil {
		t.Fatalf("read V2-032 guardrail event migration version: %v", err)
	}
	if !migrationApplied {
		t.Fatal("goose version 202607050032 is not marked applied")
	}

	var hasGuardrailEventTable bool
	if err := dbConn.QueryRowContext(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_class c
		  JOIN pg_namespace n ON n.oid = c.relnamespace
		  WHERE n.nspname = current_schema()
		    AND c.relname = 'source_truth_guardrail_event'
		    AND c.relkind IN ('r', 'p')
		)
	`).Scan(&hasGuardrailEventTable); err != nil {
		t.Fatalf("read source_truth_guardrail_event table metadata: %v", err)
	}
	if !hasGuardrailEventTable {
		t.Fatal("source_truth_guardrail_event table does not exist after migrations")
	}
}

func assertSourceTruthGuardrailAuditRow(t *testing.T, ctx context.Context, pool *pgxpool.Pool, auditID string, safeRef string, reason string) {
	t.Helper()

	var gotAction string
	var gotTargetID string
	var gotReason string
	err := coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID:  sourceTruthGuardrailTenantA,
		RequestID: sourceTruthGuardrailRequestG,
		ActorID:   "service:source-truth-integration-test",
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT action, COALESCE(target_id, ''), COALESCE(reason, '')
			FROM api_audit_log
			WHERE id = $1
		`, auditID).Scan(&gotAction, &gotTargetID, &gotReason)
	})
	if err != nil {
		t.Fatalf("read blocked guardrail audit row %s: %v", auditID, err)
	}
	if gotAction != "source_truth.guardrail.blocked" || gotTargetID != safeRef || gotReason != reason {
		t.Fatalf("audit row = action %q target %q reason %q, want blocked action target %q reason %q", gotAction, gotTargetID, gotReason, safeRef, reason)
	}
}

func assertGuardrailEventIDs(t *testing.T, events []GuardrailEvent, want ...string) {
	t.Helper()

	gotIDs := map[string]struct{}{}
	for _, event := range events {
		gotIDs[event.EventID] = struct{}{}
	}
	for _, eventID := range want {
		if _, ok := gotIDs[eventID]; !ok {
			t.Fatalf("guardrail events missing event id %s in %#v", eventID, events)
		}
	}
}

func seedSourceTruthGuardrailSupportCaseScope(t *testing.T, ctx context.Context, pool *pgxpool.Pool, caseID string, storeID string, outletID string, expiresAt time.Time) {
	t.Helper()

	err := coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "source_truth.guardrail_event.support_case_scope.write",
		RequestID: sourceTruthGuardrailRequestL,
		ActorID:   sourceTruthGuardrailRequesterActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if err := setSourceTruthGuardrailSupportCaseSettings(ctx, tx, caseID, storeID, outletID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_support_case_scope (
				support_case_id, store_id, outlet_id, status, expires_at, created_at
			)
			VALUES ($1, $2, $3, 'active', $4, $5)
		`, caseID, storeID, outletID, expiresAt, expiresAt.Add(-time.Hour))
		return err
	})
	if err != nil {
		t.Fatalf("seed source-truth support case scope: %v", err)
	}
}

func assertSourceTruthGuardrailSupportCaseScopeInsertRequiresBinding(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time) {
	t.Helper()

	err := coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "source_truth.guardrail_event.support_case_scope.write",
		RequestID: sourceTruthGuardrailRequestQ,
		ActorID:   sourceTruthGuardrailRequesterActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if err := setSourceTruthGuardrailSupportCaseSettings(ctx, tx, sourceTruthGuardrailSupportCaseID, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_support_case_scope (
				support_case_id, store_id, outlet_id, status, expires_at, created_at
			)
			VALUES ($1, $2, $3, 'active', $4, $5)
		`, sourceTruthGuardrailSupportCaseID, sourceTruthGuardrailTenantB, sourceTruthGuardrailOutletID, now.Add(time.Hour), now)
		return err
	})
	if err == nil {
		t.Fatal("support case scope insert with mismatched transaction-local store binding succeeded")
	}
}

func assertSourceTruthGuardrailSupportCaseScopeRejectsOrphanCase(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time) {
	t.Helper()

	err := coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "source_truth.guardrail_event.support_case_scope.write",
		RequestID: sourceTruthGuardrailRequestR,
		ActorID:   sourceTruthGuardrailRequesterActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if err := setSourceTruthGuardrailSupportCaseSettings(ctx, tx, sourceTruthGuardrailOrphanSupportCaseID, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO source_truth_guardrail_support_case_scope (
				support_case_id, store_id, outlet_id, status, expires_at, created_at
			)
			VALUES ($1, $2, $3, 'active', $4, $5)
		`, sourceTruthGuardrailOrphanSupportCaseID, sourceTruthGuardrailTenantA, sourceTruthGuardrailOutletID, now.Add(time.Hour), now)
		return err
	})
	if err == nil {
		t.Fatal("support case scope insert for nonexistent canonical support case succeeded")
	}
}

func seedSourceTruthGuardrailCanonicalSupportCase(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time) {
	t.Helper()

	seedSourceTruthGuardrailCanonicalSupportCaseFixture(t, ctx, pool, now, sourceTruthGuardrailSupportCaseID, []string{"source_truth_guardrail_event_scope"})
}

func seedSourceTruthGuardrailCanonicalSupportCaseWithTargetBinding(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time) {
	t.Helper()

	seedSourceTruthGuardrailCanonicalSupportCaseFixture(t, ctx, pool, now, sourceTruthGuardrailAuthorizedSupportCaseID, []string{
		"source_truth_guardrail_event_scope",
		sourceTruthGuardrailSupportCaseTargetEvidenceRef(),
	})
}

func seedSourceTruthGuardrailCanonicalSupportCaseFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time, caseID string, evidenceRefs []string) {
	t.Helper()
	caseNow := time.Now().UTC()
	err := coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "source_truth.guardrail_event.support_case.fixture",
		RequestID: sourceTruthGuardrailRequestS,
		ActorID:   sourceTruthGuardrailRequesterActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO auth_actor_identity (actor_id, kratos_identity_id_hash, actor_type, status)
			VALUES
				($1::uuid, decode(repeat('11', 32), 'hex'), 'platform_member', 'active'),
				($2::uuid, decode(repeat('22', 32), 'hex'), 'platform_member', 'active'),
				($3::uuid, decode(repeat('33', 32), 'hex'), 'platform_member', 'active'),
				($4::uuid, decode(repeat('44', 32), 'hex'), 'customer', 'active')
			ON CONFLICT (actor_id) DO NOTHING
		`, sourceTruthGuardrailSupportActorID, sourceTruthGuardrailRequesterActorID, sourceTruthGuardrailApproverActorID, sourceTruthGuardrailTargetActorID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO auth_actor_capability (
				actor_id, tenant_id, capability, source, status, case_id, granted_at
			)
			VALUES ($1::uuid, NULL, 'support.auth_recovery.risk_unlock', 'support_case', 'active', $2::uuid, $3)
		`, sourceTruthGuardrailRequesterActorID, caseID, caseNow); err != nil {
			return err
		}
		var supportCaseVisible bool
		if err := tx.QueryRow(ctx, `
			SELECT auth_two_person_approval_scope_visible(NULL, $1::uuid)
		`, caseID).Scan(&supportCaseVisible); err != nil {
			return err
		}
		if !supportCaseVisible {
			var actorSetting string
			var tenantSetting string
			var visibleCapabilityCount int
			if err := tx.QueryRow(ctx, `
				SELECT
					current_setting('app.actor_id', true),
					current_setting('app.tenant_id', true),
					count(*)
				FROM auth_actor_capability
				WHERE actor_id = $1::uuid
				  AND source = 'support_case'
				  AND case_id = $2::uuid
				  AND status = 'active'
			`, sourceTruthGuardrailRequesterActorID, caseID).Scan(&actorSetting, &tenantSetting, &visibleCapabilityCount); err != nil {
				return err
			}
			return fmt.Errorf("seed canonical auth_support_recovery_case: requester support-case capability is not visible through V2-026 RLS (actor_setting=%s tenant_setting=%s visible_capabilities=%d)", actorSetting, tenantSetting, visibleCapabilityCount)
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_support_recovery_case (
				case_id,
				phone_hmac,
				target_actor_id,
				risk_state_before,
				risk_state_after,
				requester_actor_id,
				approver_actor_id,
				status,
				evidence_refs,
				created_at,
				expires_at,
				approved_at
			)
			VALUES (
				$1::uuid,
				decode(repeat('55', 32), 'hex'),
				$2::uuid,
				'support_review',
				'clear',
				$3::uuid,
				$4::uuid,
				'approved',
				$5::text[],
				$6,
				$7,
				$6
			)
		`, caseID, sourceTruthGuardrailTargetActorID, sourceTruthGuardrailRequesterActorID, sourceTruthGuardrailApproverActorID, evidenceRefs, caseNow, caseNow.Add(time.Hour))
		return err
	})
	if err != nil {
		t.Fatalf("seed canonical auth_support_recovery_case: %v", err)
	}
}

func sourceTruthGuardrailSupportCaseTargetEvidenceRef() string {
	return "source_truth_guardrail_scope:" + sourceTruthGuardrailTenantA + ":" + sourceTruthGuardrailOutletID
}

func setSourceTruthGuardrailSupportCaseSettings(ctx context.Context, tx coredb.Tx, caseID string, storeID string, outletID string) error {
	for _, setting := range []struct {
		name  string
		value string
	}{
		{name: "app.support_case_id", value: caseID},
		{name: "app.support_case_store_id", value: storeID},
		{name: "app.support_case_outlet_id", value: outletID},
	} {
		if _, err := tx.Exec(ctx, "SET LOCAL "+setting.name+" = '"+escapeSQLLiteral(setting.value)+"'"); err != nil {
			return err
		}
	}
	return nil
}

func fixedSourceTruthGuardrailEventUUIDs(values ...string) func() (string, error) {
	index := 0
	return func() (string, error) {
		if index >= len(values) {
			return "", errors.New("source truth guardrail event UUID fixture exhausted")
		}
		value := values[index]
		index++
		return value, nil
	}
}

func freshSourceTruthGuardrailEventSchemaName(t *testing.T) string {
	t.Helper()
	name := strings.ToLower(t.Name())
	replacer := strings.NewReplacer("/", "_", " ", "_", "-", "_")
	name = replacer.Replace(name)
	var builder strings.Builder
	for _, char := range name {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '_' {
			builder.WriteRune(char)
		}
	}
	return fmt.Sprintf("v2032_it_%d_%s", time.Now().UTC().UnixNano(), builder.String())
}

func quoteSourceTruthGuardrailIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

const (
	sourceTruthGuardrailTenantA                 = "10101010-1010-4010-8010-101010101010"
	sourceTruthGuardrailTenantB                 = "20202020-2020-4020-8020-202020202020"
	sourceTruthGuardrailOutletID                = "30303030-3030-4030-8030-303030303030"
	sourceTruthGuardrailRequestA                = "40404040-4040-4040-8040-404040404040"
	sourceTruthGuardrailRequestB                = "50505050-5050-4050-8050-505050505050"
	sourceTruthGuardrailRequestC                = "60606060-6060-4060-8060-606060606060"
	sourceTruthGuardrailRequestD                = "70707070-7070-4070-8070-707070707070"
	sourceTruthGuardrailRequestE                = "80808080-8080-4080-8080-808080808080"
	sourceTruthGuardrailRequestF                = "90909090-9090-4090-8090-909090909090"
	sourceTruthGuardrailRequestG                = "a0a0a0a0-a0a0-40a0-80a0-a0a0a0a0a0a0"
	sourceTruthGuardrailRequestH                = "a1a1a1a1-a1a1-41a1-81a1-a1a1a1a1a1a1"
	sourceTruthGuardrailRequestI                = "a2a2a2a2-a2a2-42a2-82a2-a2a2a2a2a2a2"
	sourceTruthGuardrailRequestJ                = "a3a3a3a3-a3a3-43a3-83a3-a3a3a3a3a3a3"
	sourceTruthGuardrailRequestK                = "a4a4a4a4-a4a4-44a4-84a4-a4a4a4a4a4a4"
	sourceTruthGuardrailRequestL                = "a5a5a5a5-a5a5-45a5-85a5-a5a5a5a5a5a5"
	sourceTruthGuardrailRequestM                = "a6a6a6a6-a6a6-46a6-86a6-a6a6a6a6a6a6"
	sourceTruthGuardrailRequestN                = "a7a7a7a7-a7a7-47a7-87a7-a7a7a7a7a7a7"
	sourceTruthGuardrailRequestO                = "a8a8a8a8-a8a8-48a8-88a8-a8a8a8a8a8a8"
	sourceTruthGuardrailRequestP                = "a9a9a9a9-a9a9-49a9-89a9-a9a9a9a9a9a9"
	sourceTruthGuardrailRequestQ                = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	sourceTruthGuardrailRequestR                = "abababab-abab-4bab-8bab-abababababab"
	sourceTruthGuardrailRequestS                = "acacacac-acac-4cac-8cac-acacacacacac"
	sourceTruthGuardrailSupportActorID          = "b1b1b1b1-b1b1-41b1-81b1-b1b1b1b1b1b1"
	sourceTruthGuardrailRequesterActorID        = "b2b2b2b2-b2b2-42b2-82b2-b2b2b2b2b2b2"
	sourceTruthGuardrailApproverActorID         = "b3b3b3b3-b3b3-43b3-83b3-b3b3b3b3b3b3"
	sourceTruthGuardrailTargetActorID           = "b4b4b4b4-b4b4-44b4-84b4-b4b4b4b4b4b4"
	sourceTruthGuardrailEventPassedID           = "b0b0b0b0-b0b0-40b0-80b0-b0b0b0b0b0b0"
	sourceTruthGuardrailEventBlockedID          = "c0c0c0c0-c0c0-40c0-80c0-c0c0c0c0c0c0"
	sourceTruthGuardrailPlatformWriteEventID    = "c1c1c1c1-c1c1-41c1-81c1-c1c1c1c1c1c1"
	sourceTruthGuardrailDecoratedPhoneEventID   = "c2c2c2c2-c2c2-42c2-82c2-c2c2c2c2c2c2"
	sourceTruthGuardrailPaymentMarkerEventID    = "c3c3c3c3-c3c3-43c3-83c3-c3c3c3c3c3c3"
	sourceTruthGuardrailCustomerMarkerEventID   = "c4c4c4c4-c4c4-44c4-84c4-c4c4c4c4c4c4"
	sourceTruthGuardrailPIMarkerEventID         = "c5c5c5c5-c5c5-45c5-85c5-c5c5c5c5c5c5"
	sourceTruthGuardrailPOSPayloadEventID       = "c6c6c6c6-c6c6-46c6-86c6-c6c6c6c6c6c6"
	sourceTruthGuardrailFlagPolicyMarkerEventID = "c7c7c7c7-c7c7-47c7-87c7-c7c7c7c7c7c7"
	sourceTruthGuardrailMismatchedStoreEventID  = "c8c8c8c8-c8c8-48c8-88c8-c8c8c8c8c8c8"
	sourceTruthGuardrailAuditID                 = "d0d0d0d0-d0d0-40d0-80d0-d0d0d0d0d0d0"
	sourceTruthGuardrailSupportCaseID           = "e0e0e0e0-e0e0-40e0-80e0-e0e0e0e0e0e0"
	sourceTruthGuardrailOrphanSupportCaseID     = "e1e1e1e1-e1e1-41e1-81e1-e1e1e1e1e1e1"
	sourceTruthGuardrailAuthorizedSupportCaseID = "e2e2e2e2-e2e2-42e2-82e2-e2e2e2e2e2e2"
)
