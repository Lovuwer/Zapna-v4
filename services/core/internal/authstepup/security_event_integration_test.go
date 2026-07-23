package authstepup

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestSecurityEventIntegrationAppendOnlyAndTenantRLS(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	eventID := integrationUUID(runID, 70)
	actorID := integrationUUID(runID, 71)

	input := completeSecurityEventInput()
	input.EventID = eventID
	input.TenantID = storeTestTenantA
	input.ActorID = actorID
	input.RequestID = integrationUUID(runID, 72)
	input.DeviceBindingID = integrationUUID(runID, 73)
	input.CaseID = integrationUUID(runID, 74)
	input.Payload["challenge_id"] = integrationUUID(runID, 75)

	event, err := NewSecurityEvent(EventAuthStepUpChallengeCreated, input)
	if err != nil {
		t.Fatalf("NewSecurityEvent: %v", err)
	}

	writer := audit.NewPostgresWriter(pool)
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return RequireStepUpChallengeCreationSecurityEventTx(ctx, writer, tx, event, func(context.Context, db.Tx) error { return nil })
	}); err != nil {
		t.Fatalf("RequireStepUpChallengeCreationSecurityEventTx: %v", err)
	}

	var noContextCount int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", eventID).Scan(&noContextCount); err != nil {
		t.Fatalf("select security event without tenant context: %v", err)
	}
	if noContextCount != 0 {
		t.Fatalf("security event visible without tenant context = %d, want 0", noContextCount)
	}

	var tenantACount int
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", eventID).Scan(&tenantACount)
	}); err != nil {
		t.Fatalf("tenant A security event select: %v", err)
	}
	if tenantACount != 1 {
		t.Fatalf("tenant A security event rows = %d, want 1", tenantACount)
	}

	var tenantBCount int
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantB,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", eventID).Scan(&tenantBCount)
	}); err != nil {
		t.Fatalf("tenant B security event select: %v", err)
	}
	if tenantBCount != 0 {
		t.Fatalf("tenant B security event rows = %d, want 0", tenantBCount)
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, updateErr := tx.Exec(ctx, "UPDATE auth_security_event SET result = 'denied' WHERE event_id = $1", eventID)
		return updateErr
	})
	if err == nil {
		t.Fatalf("auth_security_event update succeeded, want append-only failure")
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, deleteErr := tx.Exec(ctx, "DELETE FROM auth_security_event WHERE event_id = $1", eventID)
		return deleteErr
	})
	if err == nil {
		t.Fatalf("auth_security_event delete succeeded, want append-only failure")
	}
}

func TestSecurityEventIntegrationRejectsUnsafeDigestShape(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	input := completeSecurityEventInput()
	input.EventID = integrationUUID(runID, 80)
	input.RequestID = integrationUUID(runID, 81)
	input.TenantID = storeTestTenantA
	input.ActorID = integrationUUID(runID, 82)
	input.PhoneHMAC = []byte("short")

	if _, err := NewSecurityEvent(EventAuthOTPRequested, input); err == nil {
		t.Fatalf("NewSecurityEvent accepted short phone HMAC")
	}

	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + integrationUUID(runID, 82),
	}, func(ctx context.Context, tx db.Tx) error {
		_, insertErr := tx.Exec(ctx, `
			INSERT INTO auth_security_event (
			  event_id, schema_version, event_name, tenant_id, phone_hmac,
			  request_id, result, reason_code, risk_level, created_at
			)
			VALUES ($1, 'auth-security-event-v1', 'auth.otp.requested', $2, $3, $4, 'requested', 'none', 'low', now())
		`, integrationUUID(runID, 83), storeTestTenantA, []byte("short"), integrationUUID(runID, 84))
		return insertErr
	})
	if err == nil {
		t.Fatalf("direct SQL inserted short phone HMAC")
	}
}

func TestSecurityEventIntegrationWritesAnonymousOTPViaPlatformContext(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	input := completeSecurityEventInput()
	input.EventID = integrationUUID(runID, 90)
	input.TenantID = ""
	input.ActorID = ""
	input.SessionID = ""
	input.DeviceBindingID = ""
	input.CaseID = ""
	input.RequestID = integrationUUID(runID, 91)
	input.ActionKey = ""
	input.TargetHash = ""
	input.Result = "requested"
	input.Payload["purpose"] = "login"

	event, err := NewSecurityEvent(EventAuthOTPRequested, input)
	if err != nil {
		t.Fatalf("NewSecurityEvent anonymous OTP: %v", err)
	}
	writer := audit.NewPostgresWriter(pool)
	if err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.security_event.write",
		RequestID: storeTestRequest,
		ActorID:   fmt.Sprintf("service:auth-security-event-%d", runID),
	}, func(ctx context.Context, tx db.Tx) error {
		return RequireProofDispatchSecurityEventTx(ctx, writer, tx, event, func(context.Context, db.Tx) error { return nil })
	}); err != nil {
		t.Fatalf("RequireProofDispatchSecurityEventTx anonymous OTP: %v", err)
	}

	var count int
	if err := db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.security_event.read",
		RequestID: storeTestRequest,
		ActorID:   fmt.Sprintf("service:auth-security-event-%d", runID),
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1 AND tenant_id IS NULL", input.EventID).Scan(&count)
	}); err != nil {
		t.Fatalf("platform global select anonymous OTP event: %v", err)
	}
	if count != 1 {
		t.Fatalf("anonymous OTP security event rows = %d, want 1", count)
	}
}

func TestSecurityEventIntegrationRawPhoneAccessSafePayloadPersistsProviderPurpose(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	input := completeSecurityEventInput()
	input.EventID = integrationUUID(runID, 100)
	input.TenantID = storeTestTenantA
	input.ActorID = integrationUUID(runID, 101)
	input.RequestID = integrationUUID(runID, 102)
	input.DeviceBindingID = ""
	input.ActionKey = ""
	input.TargetHash = ""
	input.CaseID = integrationUUID(runID, 103)
	input.Result = "accepted"
	input.Payload["provider"] = "msg91"
	input.Payload["purpose"] = "login"

	event, err := NewSecurityEvent(EventAuthRawPhoneAccessed, input)
	if err != nil {
		t.Fatalf("NewSecurityEvent raw phone access: %v", err)
	}
	writer := audit.NewPostgresWriter(pool)
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + input.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return RequireProofDispatchSecurityEventTx(ctx, writer, tx, event, func(context.Context, db.Tx) error { return nil })
	}); err != nil {
		t.Fatalf("RequireProofDispatchSecurityEventTx raw phone access: %v", err)
	}

	var provider string
	var purpose string
	if err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + input.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT safe_payload->>'provider', safe_payload->>'purpose'
			FROM auth_security_event
			WHERE event_id = $1
		`, input.EventID).Scan(&provider, &purpose)
	}); err != nil {
		t.Fatalf("select raw phone access safe payload: %v", err)
	}
	if provider != "msg91" || purpose != "login" {
		t.Fatalf("safe payload provider=%q purpose=%q, want msg91/login", provider, purpose)
	}
}

func TestSecurityEventIntegrationRejectsUnsafeSafePayloadViaDirectSQL(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 111)
	requestID := integrationUUID(runID, 112)

	for index, payload := range []string{
		`{"providerPayload":{"phone":"+91 98765 43210"}}`,
		`{"contact_ref":"98765 43210"}`,
		`{"verification_code":"123456"}`,
		`{"otpcode":"123456"}`,
		`{"oneTimePassword":"123456"}`,
		`{"TOTP":"123456"}`,
		`{"totpURI":"otpauth://totp/zapna"}`,
		`{"verificationCode":"123456"}`,
		`{"smsCode":"123456"}`,
		`{"passCode":"123456"}`,
		`{"mfaCode":"123456"}`,
		`{"securityCode":"123456"}`,
		`{"authCode":"123456"}`,
		`{"verificationPin":"123456"}`,
		`{"recoveryCode":"123456"}`,
		`{"confirmation_code":"123456"}`,
		`{"backup_pin":"123456"}`,
		`{"code":123456}`,
		`{"sessionToken":"redacted"}`,
		`{"clientToken":"redacted"}`,
		`{"rawUserAgent":"redacted"}`,
		`{"requestUserAgent":"redacted"}`,
		`{"rawrequestbody":{"raw":"body"}}`,
		`{"rawresponsebody":{"raw":"body"}}`,
		`{"clientSecret":"redacted"}`,
		`{"shippingAddress":"Bengaluru"}`,
		`{"billingAddressLine":"Bengaluru"}`,
		`{"APIKey":"redacted"}`,
		`{"apikey":"redacted"}`,
		`{"APIKEY":"redacted"}`,
		`{"privatekey":"redacted"}`,
		`{"providerpayload":"redacted"}`,
		`{"WebAuthn":"redacted"}`,
		`{"clientDataJSON":"redacted"}`,
		`{"attestationObject":"redacted"}`,
		`{"authenticatorData":"redacted"}`,
		`{"phoneHmac":"redacted"}`,
		`{"ip-hash":"redacted"}`,
		`{"idempotencyRecordRefHash":"redacted"}`,
		`{"kratos_identity_id":"kratos-identity-raw"}`,
		`{"kratosSessionID":"kratos-session-raw"}`,
		`{"raw_kratos_session_id":"kratos-session-raw"}`,
		`{"rawKratosIdentityID":"kratos-identity-raw"}`,
		`{"kratos_identity_id_hash_prefix":"kratos-identity-raw"}`,
		`{"kratos_session_id_hash_prefix":"kratos-session-raw"}`,
		`{"kratosIdentityIDHashPrefix":"kratos-identity-raw"}`,
		`{"kratosSessionIDHashPrefix":"kratos-session-raw"}`,
	} {
		t.Run(payload, func(t *testing.T) {
			err := db.WithTenant(ctx, pool, db.TenantContext{
				TenantID:  storeTestTenantA,
				RequestID: storeTestRequest,
				ActorID:   "tenant-member:" + actorID,
			}, func(ctx context.Context, tx db.Tx) error {
				_, insertErr := tx.Exec(ctx, `
					INSERT INTO auth_security_event (
					  event_id, schema_version, event_name, tenant_id, actor_id,
					  request_id, result, reason_code, risk_level, safe_payload, created_at
					)
					VALUES (
					  $1, 'auth-security-event-v1', 'auth.raw_phone_accessed', $2, $3,
					  $4, 'accepted', 'none', 'low', $5::jsonb, now()
					)
				`, integrationUUID(runID, int64(110+index)), storeTestTenantA, actorID, requestID, payload)
				return insertErr
			})
			if err == nil {
				t.Fatalf("direct SQL inserted unsafe auth_security_event safe_payload %s", payload)
			}
		})
	}
}

func TestSecurityEventIntegrationAcceptsSafeHMACPrefixPayloadWithPhoneLikeDigits(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 116)
	requestID := integrationUUID(runID, 117)

	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, insertErr := tx.Exec(ctx, `
			INSERT INTO auth_security_event (
			  event_id, schema_version, event_name, tenant_id, actor_id,
			  request_id, result, reason_code, risk_level, safe_payload, created_at
			)
			VALUES (
			  $1, 'auth-security-event-v1', 'auth.identity_adapter.denied', $2, $3,
			  $4, 'denied', 'session_revoked', 'low',
			  '{"kratos_session_id_hash_prefix":"hmac-sha256:aa8462945328","kratos_identity_id_hash_prefix":"hmac-sha256:bb8462945328"}'::jsonb,
			  now()
			)
		`, integrationUUID(runID, 118), storeTestTenantA, actorID, requestID)
		return insertErr
	})
	if err != nil {
		t.Fatalf("direct SQL rejected safe HMAC prefix auth_security_event payload: %v", err)
	}
}

func TestSecurityEventIntegrationRejectsWritesOutsideMatchingRLSContext(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 120)
	requestID := integrationUUID(runID, 121)

	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_security_event (
		  event_id, schema_version, event_name, tenant_id, actor_id,
		  request_id, result, reason_code, risk_level, safe_payload, created_at
		)
		VALUES ($1, 'auth-security-event-v1', 'auth.step_up.denied', $2, $3, $4, 'denied', 'capability_denied', 'medium', '{}'::jsonb, now())
	`, integrationUUID(runID, 122), storeTestTenantA, actorID, requestID); err == nil {
		t.Fatalf("direct SQL inserted tenant auth_security_event without tenant context")
	}

	err := db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantB,
		RequestID: storeTestRequest,
		ActorID:   "tenant-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, insertErr := tx.Exec(ctx, `
			INSERT INTO auth_security_event (
			  event_id, schema_version, event_name, tenant_id, actor_id,
			  request_id, result, reason_code, risk_level, safe_payload, created_at
			)
			VALUES ($1, 'auth-security-event-v1', 'auth.step_up.denied', $2, $3, $4, 'denied', 'capability_denied', 'medium', '{}'::jsonb, now())
		`, integrationUUID(runID, 123), storeTestTenantA, actorID, requestID)
		return insertErr
	})
	if err == nil {
		t.Fatalf("direct SQL inserted tenant A auth_security_event from tenant B context")
	}

	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.security_event.write",
		RequestID: storeTestRequest,
		ActorID:   "platform-member:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, insertErr := tx.Exec(ctx, `
			INSERT INTO auth_security_event (
			  event_id, schema_version, event_name, tenant_id, actor_id,
			  request_id, result, reason_code, risk_level, safe_payload, created_at
			)
			VALUES ($1, 'auth-security-event-v1', 'auth.step_up.denied', $2, $3, $4, 'denied', 'capability_denied', 'medium', '{}'::jsonb, now())
		`, integrationUUID(runID, 124), storeTestTenantA, actorID, requestID)
		return insertErr
	})
	if err == nil {
		t.Fatalf("direct SQL inserted tenant auth_security_event from platform-global context")
	}
}

func TestSecurityEventIntegrationMigration057RepairsStalePayloadBeforeSafeConstraint(t *testing.T) {
	ctx := context.Background()
	runID := time.Now().UTC().UnixNano()
	schema := fmt.Sprintf("v2026_stale_%x", runID&0xffffffff)

	sqlDB, cleanup, err := integrationdb.OpenDedicatedPreCutoverFixture(ctx)
	if err != nil {
		t.Fatalf("allocate stale-migration database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean stale-migration database: %v", err)
		}
	})

	if _, err := sqlDB.ExecContext(ctx, "CREATE SCHEMA "+quoteIdentifier(schema)); err != nil {
		t.Fatalf("create stale schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = sqlDB.ExecContext(context.Background(), "DROP SCHEMA IF EXISTS "+quoteIdentifier(schema)+" CASCADE")
	})
	if _, err := sqlDB.ExecContext(ctx, "SET search_path = "+quoteIdentifier(schema)+", public"); err != nil {
		t.Fatalf("set stale schema search path: %v", err)
	}
	if _, err := sqlDB.ExecContext(ctx, `
		CREATE TABLE auth_security_event (
		  event_id UUID,
		  schema_version TEXT,
		  event_name TEXT,
		  tenant_id UUID,
		  actor_id UUID,
		  session_id TEXT,
		  device_binding_id UUID,
		  phone_hmac BYTEA,
		  ip_hash BYTEA,
		  action_key TEXT,
		  target_hash TEXT,
		  case_id UUID,
		  request_id UUID,
		  idempotency_record_ref_hash BYTEA,
		  result TEXT,
		  reason_code TEXT,
		  risk_level TEXT,
		  safe_payload JSONB DEFAULT '{}'::jsonb,
		  created_at TIMESTAMPTZ DEFAULT now()
		)
	`); err != nil {
		t.Fatalf("create stale auth_security_event: %v", err)
	}
	if _, err := sqlDB.ExecContext(ctx, `
		CREATE TABLE goose_db_version (
		  id integer PRIMARY KEY GENERATED BY DEFAULT AS IDENTITY,
		  version_id bigint NOT NULL,
		  is_applied boolean NOT NULL,
		  tstamp timestamp NOT NULL DEFAULT now()
		)
	`); err != nil {
		t.Fatalf("create stale goose version table: %v", err)
	}
	for _, version := range []int64{
		0,
		202606280001,
		202606280050,
		202606290050,
		202606290051,
		202606290052,
		202606290053,
		202606290054,
		202606290055,
		202606290056,
	} {
		if _, err := sqlDB.ExecContext(ctx, `INSERT INTO goose_db_version (version_id, is_applied) VALUES ($1, true)`, version); err != nil {
			t.Fatalf("insert stale goose version %d: %v", version, err)
		}
	}
	legacyEventID := integrationUUID(runID, 129)
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO auth_security_event (
		  event_id, schema_version, event_name, tenant_id, request_id, result, reason_code, risk_level, safe_payload, created_at
		)
		VALUES ($1, 'auth-security-event-v1', 'auth.raw_phone_accessed', $2, $3, 'accepted', 'none', 'low', '{"verification_code":"123456"}'::jsonb, now())
	`, legacyEventID, storeTestTenantA, integrationUUID(runID, 128)); err != nil {
		t.Fatalf("insert stale unsafe auth_security_event row: %v", err)
	}
	migrationDir := filepath.Join("..", "..", "migrations")
	if err := goose.UpTo(sqlDB, migrationDir, 202606290058); err != nil {
		t.Fatalf("goose.Up from pre-057 stale schema: %v", err)
	}

	var hasSafePayloadCheck bool
	if err := sqlDB.QueryRowContext(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_constraint
		  WHERE conrelid = to_regclass('auth_security_event')
		    AND conname = 'auth_security_event_safe_payload_safe_check'
		)
	`).Scan(&hasSafePayloadCheck); err != nil {
		t.Fatalf("read stale repair constraints: %v", err)
	}
	if !hasSafePayloadCheck {
		t.Fatalf("migration 058 did not add auth_security_event safe payload constraint")
	}
	var hasAppendOnlyTrigger bool
	if err := sqlDB.QueryRowContext(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_trigger
		  WHERE tgrelid = to_regclass('auth_security_event')
		    AND tgname = 'auth_security_event_append_only'
		    AND NOT tgisinternal
		)
	`).Scan(&hasAppendOnlyTrigger); err != nil {
		t.Fatalf("read stale repair append-only trigger: %v", err)
	}
	if !hasAppendOnlyTrigger {
		t.Fatalf("migration 058 did not restore auth_security_event append-only trigger")
	}
	var rlsForced bool
	if err := sqlDB.QueryRowContext(ctx, `
		SELECT relrowsecurity AND relforcerowsecurity
		FROM pg_class
		WHERE oid = to_regclass('auth_security_event')
	`).Scan(&rlsForced); err != nil {
		t.Fatalf("read stale repair RLS state: %v", err)
	}
	if !rlsForced {
		t.Fatalf("migration 058 did not restore forced RLS")
	}
	var hasCreatedAtIndex bool
	if err := sqlDB.QueryRowContext(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM pg_indexes
		  WHERE schemaname = current_schema()
		    AND tablename = 'auth_security_event'
		    AND indexname = 'auth_security_event_created_at_idx'
		)
	`).Scan(&hasCreatedAtIndex); err != nil {
		t.Fatalf("read stale repair created_at index: %v", err)
	}
	if !hasCreatedAtIndex {
		t.Fatalf("migration 058 did not restore auth_security_event audit lookup indexes")
	}
	if _, err := sqlDB.ExecContext(ctx, "SET app.tenant_id = '"+storeTestTenantA+"'"); err != nil {
		t.Fatalf("set tenant id in stale schema: %v", err)
	}
	var payloadRepaired string
	if err := sqlDB.QueryRowContext(ctx, `
		SELECT safe_payload->>'payload_repaired'
		FROM auth_security_event
		WHERE event_id = $1
	`, legacyEventID).Scan(&payloadRepaired); err != nil {
		t.Fatalf("read repaired legacy safe_payload: %v", err)
	}
	if payloadRepaired != "true" {
		t.Fatalf("legacy unsafe safe_payload was not repaired before strict constraint: payload_repaired=%q", payloadRepaired)
	}
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO auth_security_event (
		  event_id, schema_version, event_name, tenant_id, request_id, result, reason_code, risk_level, safe_payload, created_at
		)
		VALUES ($1, 'auth-security-event-v1', 'auth.raw_phone_accessed', $2, $3, 'accepted', 'none', 'low', '{"verification_code":"123456"}'::jsonb, now())
	`, integrationUUID(runID, 130), storeTestTenantA, integrationUUID(runID, 131)); err == nil {
		t.Fatalf("stale-repaired auth_security_event accepted unsafe safe_payload")
	}
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO auth_security_event (
		  event_id, schema_version, event_name, tenant_id, request_id, result, reason_code, risk_level, safe_payload, created_at
		)
		VALUES ($1, 'auth-security-event-v1', 'auth.raw_phone_accessed', $2, $3, 'accepted', 'none', 'low', '{"provider":"msg91","purpose":"login"}'::jsonb, now())
	`, integrationUUID(runID, 132), storeTestTenantA, integrationUUID(runID, 133)); err != nil {
		t.Fatalf("stale-repaired auth_security_event rejected safe payload: %v", err)
	}
	if _, err := sqlDB.ExecContext(ctx, "UPDATE auth_security_event SET result = 'denied' WHERE event_id = $1", integrationUUID(runID, 132)); err == nil {
		t.Fatalf("stale-repaired auth_security_event remained mutable")
	}
}

func quoteIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}
