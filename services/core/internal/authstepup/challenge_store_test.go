package authstepup

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

func TestActiveChallengeLockKeyIsPostgresTextSafe(t *testing.T) {
	record := StepUpChallengeRecord{
		ActionKey:  StepUpActionPaymentMethodRemove,
		TargetHash: "v1:active:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}
	key := activeChallengeLockKey(record)
	if strings.ContainsRune(key, '\x00') {
		t.Fatalf("active challenge lock key contains NUL")
	}
	if key == activeChallengeLockKey(StepUpChallengeRecord{
		ActionKey:  StepUpActionPaymentMethodRemove + "_extra",
		TargetHash: record.TargetHash,
	}) {
		t.Fatalf("active challenge lock key must include an unambiguous action prefix")
	}
}

func TestStepUpChallengeRecordRejectsDirectTokenIssuedMaterialization(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	record := StepUpChallengeRecord{
		ID:                 "11111111-1111-4111-8111-111111111111",
		ActionKey:          StepUpActionPaymentMethodRemove,
		Capability:         defaultChallengeAction().Capability,
		RegistryVersion:    1,
		ActorID:            "22222222-2222-4222-8222-222222222222",
		SessionID:          "zs_11111111-22222222-33333333-44444444",
		DeviceBindingID:    "33333333-3333-4333-8333-333333333333",
		TargetType:         "actor",
		TargetID:           "22222222-2222-4222-8222-222222222222",
		TargetHash:         "v1:target:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		RiskDecisionID:     "44444444-4444-4444-8444-444444444444",
		ChallengeNonceHash: "v1:nonce:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		NonceVersion:       ChallengeNonceVersion,
		Status:             ChallengeStatusTokenIssued,
		CreatedAt:          now,
		ExpiresAt:          now.Add(5 * time.Minute),
	}
	if err := validateStepUpChallengeRecord(record); !errors.Is(err, ErrInvalidStateTransition) {
		t.Fatalf("validateStepUpChallengeRecord direct token_issued err = %v, want ErrInvalidStateTransition", err)
	}
}

func TestChallengeStoreIntegrationRecordsChallengeAuditAndIdempotency(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 201)
	deviceID := integrationUUID(runID, 202)
	requestID := integrationUUID(runID, 203)
	challengeID := integrationUUID(runID, 204)
	eventID := integrationUUID(runID, 205)
	riskDecisionID := integrationUUID(runID, 206)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest("challenge-actor"), ActorTypeCustomer, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, defaultChallengeAction().Capability)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")

	idempotencyStore := idempotency.NewPostgresStore(pool)
	begin, err := idempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    storeTestTenantA,
		Scope:       DefaultStepUpChallengeIdempotencyScope,
		Key:         "idem-store-001",
		RequestHash: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		ActorType:   string(ActorTypeCustomer),
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("begin idempotency: %v", err)
	}
	if begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("idempotency outcome = %s, want started", begin.Outcome)
	}

	provider := multiPurposePepperProvider{
		TargetHashPepperPurpose: Pepper{ID: "target", Secret: []byte("target-hash-pepper-for-store-test")},
		NoncePepperPurpose:      Pepper{ID: "nonce", Secret: []byte("nonce-hash-pepper-for-store-test")},
	}
	target := Target{
		ActionKey:    StepUpActionPaymentMethodRemove,
		ActorID:      actorID,
		Binding:      TargetBindingResource,
		OwnerActorID: actorID,
		TargetID:     challengeTestPMID,
		TargetType:   "payment_method",
		TenantID:     storeTestTenantA,
	}
	targetHash, err := ComputeTargetHash(ctx, provider, target)
	if err != nil {
		t.Fatalf("ComputeTargetHash: %v", err)
	}
	nonceHash, err := ComputeNonceHash(ctx, provider, challengeID, "AAAAAAAAAAAAAAAAAAAAAA")
	if err != nil {
		t.Fatalf("ComputeNonceHash: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	record := StepUpChallengeRecord{
		ID:                 challengeID,
		ActionKey:          StepUpActionPaymentMethodRemove,
		Capability:         defaultChallengeAction().Capability,
		RegistryVersion:    7,
		TenantID:           storeTestTenantA,
		ActorID:            actorID,
		SessionID:          challengeTestSession,
		DeviceBindingID:    deviceID,
		TargetType:         target.TargetType,
		TargetID:           target.TargetID,
		TargetHash:         targetHash.Value,
		RiskDecisionID:     riskDecisionID,
		ChallengeNonceHash: nonceHash.Value,
		NonceVersion:       ChallengeNonceVersion,
		ProofMethod:        string(ProofMethodOTP),
		Status:             ChallengeStatusProofPending,
		CreatedAt:          now,
		ExpiresAt:          now.Add(180 * time.Second),
	}
	event, err := NewSecurityEvent(EventAuthStepUpChallengeCreated, SecurityEventInput{
		EventID:                  eventID,
		TenantID:                 storeTestTenantA,
		ActorID:                  actorID,
		SessionID:                challengeTestSession,
		DeviceBindingID:          deviceID,
		ActionKey:                StepUpActionPaymentMethodRemove,
		TargetHash:               targetHash.Value,
		RequestID:                requestID,
		IdempotencyRecordRefHash: testDigest("challenge-idempotency-ref"),
		Result:                   "created",
		ReasonCode:               "none",
		RiskLevel:                "low",
		CreatedAt:                now,
		Payload: map[string]any{
			"challenge_id":     challengeID,
			"action_key":       StepUpActionPaymentMethodRemove,
			"capability":       defaultChallengeAction().Capability,
			"target_hash":      targetHash.Value,
			"case_id":          nil,
			"registry_version": 7,
		},
	})
	if err != nil {
		t.Fatalf("NewSecurityEvent: %v", err)
	}
	store := NewPostgresStepUpChallengeStore(pool, audit.NewPostgresWriter(pool))
	if err := store.RecordStepUpChallengeCreation(ctx, record, event, StepUpChallengeIdempotencyCompletion{
		TenantID:  storeTestTenantA,
		Scope:     DefaultStepUpChallengeIdempotencyScope,
		Key:       "idem-store-001",
		Status:    http.StatusCreated,
		Body:      []byte(`{"challenge_id":"` + challengeID + `"}`),
		RequestID: requestID,
		ActorID:   actorID,
	}); err != nil {
		t.Fatalf("RecordStepUpChallengeCreation: %v", err)
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: requestID,
		ActorID:   "customer:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, "SELECT status FROM auth_step_up_challenge WHERE id = $1", challengeID).Scan(&status); err != nil {
			return err
		}
		if status != ChallengeStatusProofPending {
			t.Fatalf("challenge status = %s, want proof_pending", status)
		}
		var eventCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", eventID).Scan(&eventCount); err != nil {
			return err
		}
		if eventCount != 1 {
			t.Fatalf("security event rows = %d, want 1", eventCount)
		}
		var idemState string
		if err := tx.QueryRow(ctx, "SELECT state FROM idempotency_record WHERE tenant_id = $1 AND scope = $2 AND key = $3", storeTestTenantA, DefaultStepUpChallengeIdempotencyScope, "idem-store-001").Scan(&idemState); err != nil {
			return err
		}
		if idemState != idempotency.StateCompleted {
			t.Fatalf("idempotency state = %s, want completed", idemState)
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO auth_step_up_challenge (
			  id, action_key, capability, registry_version, tenant_id, actor_id,
			  session_id, device_binding_id, target_type, target_id, target_hash,
			  risk_decision_id, challenge_nonce_hash, nonce_version, proof_method,
			  status, created_at, expires_at, proof_attempt_count
			)
			VALUES ($1::uuid, $2, $3, $4, $5::uuid, $6::uuid,
			  $7, $8::uuid, $9, $10, $11,
			  $12::uuid, $13, $14, $15,
			  $16, $17, $18, 0)
			ON CONFLICT DO NOTHING
		`, integrationUUID(runID, 209), record.ActionKey, record.Capability, record.RegistryVersion, record.TenantID, record.ActorID,
			record.SessionID, record.DeviceBindingID, record.TargetType, record.TargetID, record.TargetHash,
			integrationUUID(runID, 210), record.ChallengeNonceHash, record.NonceVersion, record.ProofMethod,
			record.Status, record.CreatedAt, record.ExpiresAt)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 0 {
			t.Fatalf("duplicate active challenge direct insert was not blocked by the unique active index")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify committed records: %v", err)
	}

	_, err = idempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    storeTestTenantA,
		Scope:       DefaultStepUpChallengeIdempotencyScope,
		Key:         "idem-store-002",
		RequestHash: "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		ActorType:   string(ActorTypeCustomer),
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("begin duplicate idempotency: %v", err)
	}
	duplicate := record
	duplicate.ID = integrationUUID(runID, 207)
	duplicate.RiskDecisionID = integrationUUID(runID, 208)
	if err := store.RecordStepUpChallengeCreation(ctx, duplicate, event, StepUpChallengeIdempotencyCompletion{
		TenantID:  storeTestTenantA,
		Scope:     DefaultStepUpChallengeIdempotencyScope,
		Key:       "idem-store-002",
		Status:    http.StatusCreated,
		Body:      []byte(`{"challenge_id":"` + duplicate.ID + `"}`),
		RequestID: requestID,
		ActorID:   actorID,
	}); !errors.Is(err, ErrActiveStepUpChallengeExists) {
		t.Fatalf("duplicate active challenge err = %v, want ErrActiveStepUpChallengeExists", err)
	}

	rollbackKey := "idem-store-rollback"
	if _, err := idempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    storeTestTenantA,
		Scope:       DefaultStepUpChallengeIdempotencyScope,
		Key:         rollbackKey,
		RequestHash: "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		ActorType:   string(ActorTypeCustomer),
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	}); err != nil {
		t.Fatalf("begin rollback idempotency: %v", err)
	}
	rollbackChallengeID := integrationUUID(runID, 211)
	rollbackEventID := integrationUUID(runID, 212)
	rollbackTarget := target
	rollbackTarget.TargetID = challengeTestPMID + "-rollback"
	rollbackTargetHash, err := ComputeTargetHash(ctx, provider, rollbackTarget)
	if err != nil {
		t.Fatalf("ComputeTargetHash rollback: %v", err)
	}
	rollbackNonceHash, err := ComputeNonceHash(ctx, provider, rollbackChallengeID, "BBBBBBBBBBBBBBBBBBBBBB")
	if err != nil {
		t.Fatalf("ComputeNonceHash rollback: %v", err)
	}
	rollbackRecord := record
	rollbackRecord.ID = rollbackChallengeID
	rollbackRecord.TargetID = rollbackTarget.TargetID
	rollbackRecord.TargetHash = rollbackTargetHash.Value
	rollbackRecord.RiskDecisionID = integrationUUID(runID, 213)
	rollbackRecord.ChallengeNonceHash = rollbackNonceHash.Value
	rollbackEvent, err := NewSecurityEvent(EventAuthStepUpChallengeCreated, SecurityEventInput{
		EventID:                  rollbackEventID,
		TenantID:                 storeTestTenantA,
		ActorID:                  actorID,
		SessionID:                challengeTestSession,
		DeviceBindingID:          deviceID,
		ActionKey:                StepUpActionPaymentMethodRemove,
		TargetHash:               rollbackTargetHash.Value,
		RequestID:                requestID,
		IdempotencyRecordRefHash: testDigest("challenge-rollback-idempotency-ref"),
		Result:                   "created",
		ReasonCode:               "none",
		RiskLevel:                "low",
		CreatedAt:                now,
		Payload: map[string]any{
			"challenge_id":     rollbackChallengeID,
			"action_key":       StepUpActionPaymentMethodRemove,
			"capability":       defaultChallengeAction().Capability,
			"target_hash":      rollbackTargetHash.Value,
			"case_id":          nil,
			"registry_version": 7,
		},
	})
	if err != nil {
		t.Fatalf("NewSecurityEvent rollback: %v", err)
	}
	rollbackStore := NewPostgresStepUpChallengeStore(pool, failingAfterSecurityEventWriter{})
	if err := rollbackStore.RecordStepUpChallengeCreation(ctx, rollbackRecord, rollbackEvent, StepUpChallengeIdempotencyCompletion{
		TenantID:  storeTestTenantA,
		Scope:     DefaultStepUpChallengeIdempotencyScope,
		Key:       rollbackKey,
		Status:    http.StatusCreated,
		Body:      []byte(`{"challenge_id":"` + rollbackChallengeID + `"}`),
		RequestID: requestID,
		ActorID:   actorID,
	}); err == nil {
		t.Fatalf("expected forced audit failure")
	}
	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: requestID,
		ActorID:   "customer:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var challengeCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_step_up_challenge WHERE id = $1", rollbackChallengeID).Scan(&challengeCount); err != nil {
			return err
		}
		if challengeCount != 0 {
			t.Fatalf("rollback challenge rows = %d, want 0", challengeCount)
		}
		var eventCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", rollbackEventID).Scan(&eventCount); err != nil {
			return err
		}
		if eventCount != 0 {
			t.Fatalf("rollback security event rows = %d, want 0", eventCount)
		}
		var idemState string
		if err := tx.QueryRow(ctx, "SELECT state FROM idempotency_record WHERE tenant_id = $1 AND scope = $2 AND key = $3", storeTestTenantA, DefaultStepUpChallengeIdempotencyScope, rollbackKey).Scan(&idemState); err != nil {
			return err
		}
		if idemState != idempotency.StateInProgress {
			t.Fatalf("rollback idempotency state = %s, want in_progress", idemState)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify audit failure rollback: %v", err)
	}

	denialKey := "idem-store-denial"
	if _, err := idempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    storeTestTenantA,
		Scope:       DefaultStepUpChallengeIdempotencyScope,
		Key:         denialKey,
		RequestHash: "sha256:dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd",
		ActorType:   string(ActorTypeCustomer),
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	}); err != nil {
		t.Fatalf("begin denial idempotency: %v", err)
	}
	denialEventID := integrationUUID(runID, 214)
	denialEvent, err := NewSecurityEvent(EventAuthStepUpDenied, SecurityEventInput{
		EventID:                  denialEventID,
		TenantID:                 storeTestTenantA,
		ActorID:                  actorID,
		SessionID:                challengeTestSession,
		DeviceBindingID:          deviceID,
		ActionKey:                StepUpActionPaymentMethodRemove,
		TargetHash:               targetHash.Value,
		RequestID:                requestID,
		IdempotencyRecordRefHash: testDigest("challenge-denial-idempotency-ref"),
		Result:                   "denied",
		ReasonCode:               "capability_denied",
		RiskLevel:                "medium",
		CreatedAt:                now,
		Payload: map[string]any{
			"challenge_id":      "unavailable",
			"action_key":        StepUpActionPaymentMethodRemove,
			"reason_code":       "capability_denied",
			"nonce_hash_prefix": "unavailable",
			"proof_method":      "unavailable",
			"outcome":           "denied",
		},
	})
	if err != nil {
		t.Fatalf("NewSecurityEvent denial: %v", err)
	}
	if err := store.RecordStepUpChallengeDenial(ctx, denialEvent, StepUpChallengeIdempotencyCompletion{
		TenantID:  storeTestTenantA,
		Scope:     DefaultStepUpChallengeIdempotencyScope,
		Key:       denialKey,
		Status:    http.StatusForbidden,
		Body:      []byte(`{"code":"auth.capability_denied"}`),
		RequestID: requestID,
		ActorID:   actorID,
	}); err != nil {
		t.Fatalf("RecordStepUpChallengeDenial: %v", err)
	}
	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: requestID,
		ActorID:   "customer:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var eventCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", denialEventID).Scan(&eventCount); err != nil {
			return err
		}
		if eventCount != 1 {
			t.Fatalf("denial security event rows = %d, want 1", eventCount)
		}
		var idemState string
		if err := tx.QueryRow(ctx, "SELECT state FROM idempotency_record WHERE tenant_id = $1 AND scope = $2 AND key = $3", storeTestTenantA, DefaultStepUpChallengeIdempotencyScope, denialKey).Scan(&idemState); err != nil {
			return err
		}
		if idemState != idempotency.StateCompleted {
			t.Fatalf("denial idempotency state = %s, want completed", idemState)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify denial records: %v", err)
	}
}

func TestTokenStoreIntegrationIssuesTokenAuditAndIdempotency(t *testing.T) {
	testTokenStoreIntegrationIssuesTokenAuditAndIdempotency(t, false)
}

func TestTokenStoreIntegrationRollsBackWhenTransactionFinalizerFails(t *testing.T) {
	testTokenStoreIntegrationIssuesTokenAuditAndIdempotency(t, true)
}

func testTokenStoreIntegrationIssuesTokenAuditAndIdempotency(t *testing.T, failFinalizer bool) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 301)
	deviceID := integrationUUID(runID, 302)
	requestID := integrationUUID(runID, 303)
	challengeID := integrationUUID(runID, 304)
	createEventID := integrationUUID(runID, 305)
	verifyEventID := integrationUUID(runID, 306)
	riskDecisionID := integrationUUID(runID, 307)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest("token-store-actor"), ActorTypeCustomer, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, defaultChallengeAction().Capability)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")

	idempotencyStore := idempotency.NewPostgresStore(pool)
	if begin, err := idempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    storeTestTenantA,
		Scope:       DefaultStepUpChallengeIdempotencyScope,
		Key:         "idem-token-store-create",
		RequestHash: "sha256:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		ActorType:   string(ActorTypeCustomer),
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	}); err != nil || begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("begin create idempotency = %#v/%v, want started", begin, err)
	}
	if begin, err := idempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    storeTestTenantA,
		Scope:       DefaultStepUpProofVerifyIdempotencyScope,
		Key:         "idem-token-store-verify",
		RequestHash: "sha256:ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
		ActorType:   string(ActorTypeCustomer),
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	}); err != nil || begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("begin verify idempotency = %#v/%v, want started", begin, err)
	}

	provider := multiPurposePepperProvider{
		TargetHashPepperPurpose: Pepper{ID: "target", Secret: []byte("target-hash-pepper-for-token-test")},
		NoncePepperPurpose:      Pepper{ID: "nonce", Secret: []byte("nonce-hash-pepper-for-token-test")},
	}
	target := Target{
		ActionKey:    StepUpActionPaymentMethodRemove,
		ActorID:      actorID,
		Binding:      TargetBindingResource,
		OwnerActorID: actorID,
		TargetID:     challengeTestPMID,
		TargetType:   "payment_method",
		TenantID:     storeTestTenantA,
	}
	targetHash, err := ComputeTargetHash(ctx, provider, target)
	if err != nil {
		t.Fatalf("ComputeTargetHash: %v", err)
	}
	nonceHash, err := ComputeNonceHash(ctx, provider, challengeID, "AAAAAAAAAAAAAAAAAAAAAA")
	if err != nil {
		t.Fatalf("ComputeNonceHash: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	record := StepUpChallengeRecord{
		ID:                 challengeID,
		ActionKey:          StepUpActionPaymentMethodRemove,
		Capability:         defaultChallengeAction().Capability,
		RegistryVersion:    7,
		TenantID:           storeTestTenantA,
		ActorID:            actorID,
		SessionID:          challengeTestSession,
		DeviceBindingID:    deviceID,
		TargetType:         target.TargetType,
		TargetID:           target.TargetID,
		TargetHash:         targetHash.Value,
		RiskDecisionID:     riskDecisionID,
		ChallengeNonceHash: nonceHash.Value,
		NonceVersion:       ChallengeNonceVersion,
		ProofMethod:        string(ProofMethodOTP),
		Status:             ChallengeStatusProofPending,
		CreatedAt:          now,
		ExpiresAt:          now.Add(180 * time.Second),
	}
	createEvent, err := NewSecurityEvent(EventAuthStepUpChallengeCreated, SecurityEventInput{
		EventID:                  createEventID,
		TenantID:                 storeTestTenantA,
		ActorID:                  actorID,
		SessionID:                challengeTestSession,
		DeviceBindingID:          deviceID,
		ActionKey:                StepUpActionPaymentMethodRemove,
		TargetHash:               targetHash.Value,
		RequestID:                requestID,
		IdempotencyRecordRefHash: testDigest("token-store-create-idem-ref"),
		Result:                   "created",
		ReasonCode:               "none",
		RiskLevel:                "low",
		CreatedAt:                now,
		Payload: map[string]any{
			"challenge_id":     challengeID,
			"action_key":       StepUpActionPaymentMethodRemove,
			"capability":       defaultChallengeAction().Capability,
			"target_hash":      targetHash.Value,
			"case_id":          nil,
			"registry_version": 7,
		},
	})
	if err != nil {
		t.Fatalf("NewSecurityEvent create: %v", err)
	}
	store := NewPostgresStepUpChallengeStore(pool, audit.NewPostgresWriter(pool))
	if err := store.RecordStepUpChallengeCreation(ctx, record, createEvent, StepUpChallengeIdempotencyCompletion{
		TenantID:  storeTestTenantA,
		Scope:     DefaultStepUpChallengeIdempotencyScope,
		Key:       "idem-token-store-create",
		Status:    http.StatusCreated,
		Body:      []byte(`{"challenge_id":"` + challengeID + `"}`),
		RequestID: requestID,
		ActorID:   actorID,
	}); err != nil {
		t.Fatalf("RecordStepUpChallengeCreation: %v", err)
	}

	loaded, err := store.LoadStepUpChallengeForVerify(ctx, StepUpChallengeVerifyLookup{
		TenantID:    storeTestTenantA,
		ChallengeID: challengeID,
		RequestID:   requestID,
		ActorID:     actorID,
	})
	if err != nil {
		t.Fatalf("LoadStepUpChallengeForVerify: %v", err)
	}
	if loaded.ID != challengeID || loaded.ChallengeNonceHash != nonceHash.Value {
		t.Fatalf("loaded challenge = %#v", loaded)
	}
	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: requestID,
		ActorID:   "customer:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			CREATE TEMP TABLE auth_step_up_challenge_transition_log (
			  old_status text NOT NULL,
			  new_status text NOT NULL,
			  sequence bigserial PRIMARY KEY
			) ON COMMIT PRESERVE ROWS;
			CREATE OR REPLACE FUNCTION pg_temp.auth_step_up_challenge_transition_logger()
			RETURNS trigger
			LANGUAGE plpgsql
			AS $$
			BEGIN
			  IF OLD.status IS DISTINCT FROM NEW.status THEN
			    INSERT INTO auth_step_up_challenge_transition_log (old_status, new_status)
			    VALUES (OLD.status, NEW.status);
			  END IF;
			  RETURN NEW;
			END;
			$$;
			CREATE TRIGGER auth_step_up_challenge_transition_logger
			AFTER UPDATE ON auth_step_up_challenge
			FOR EACH ROW EXECUTE FUNCTION pg_temp.auth_step_up_challenge_transition_logger();
		`)
		return err
	})
	if err != nil {
		t.Fatalf("install challenge transition logger: %v", err)
	}

	verifyEvent, err := NewSecurityEvent(EventAuthStepUpProofVerified, SecurityEventInput{
		EventID:                  verifyEventID,
		TenantID:                 storeTestTenantA,
		ActorID:                  actorID,
		SessionID:                challengeTestSession,
		DeviceBindingID:          deviceID,
		ActionKey:                StepUpActionPaymentMethodRemove,
		TargetHash:               targetHash.Value,
		RequestID:                requestID,
		IdempotencyRecordRefHash: testDigest("token-store-verify-idem-ref"),
		Result:                   "verified",
		ReasonCode:               "none",
		RiskLevel:                "low",
		CreatedAt:                now.Add(3 * time.Second),
		Payload: map[string]any{
			"challenge_id":      challengeID,
			"action_key":        StepUpActionPaymentMethodRemove,
			"reason_code":       "none",
			"nonce_hash_prefix": nonceHashPrefix(nonceHash.Value),
			"proof_method":      string(ProofMethodOTP),
			"outcome":           "verified",
		},
	})
	if err != nil {
		t.Fatalf("NewSecurityEvent verify: %v", err)
	}
	jtiHash := testDigest("token-store-jti")
	issue := StepUpTokenIssueRecord{
		JTIHash:            jtiHash,
		ChallengeID:        challengeID,
		ActionKey:          StepUpActionPaymentMethodRemove,
		Capability:         defaultChallengeAction().Capability,
		RegistryVersion:    7,
		SessionID:          challengeTestSession,
		DeviceBindingID:    deviceID,
		TenantID:           storeTestTenantA,
		TargetHash:         targetHash.Value,
		ChallengeNonceHash: nonceHash.Value,
		Status:             StepUpTokenStatusIssued,
		IssuedAt:           now.Add(3 * time.Second),
		ExpiresAt:          now.Add(180 * time.Second),
		RequestID:          requestID,
		ActorID:            actorID,
		ProofVerifiedAt:    now.Add(2 * time.Second),
	}
	completion := StepUpChallengeIdempotencyCompletion{
		TenantID:  storeTestTenantA,
		Scope:     DefaultStepUpProofVerifyIdempotencyScope,
		Key:       "idem-token-store-verify",
		Status:    http.StatusOK,
		Body:      []byte(`{"replay_type":"proof_verify_replay.v1","challenge_id":"` + challengeID + `","action_key":"payment_method_remove"}`),
		RequestID: requestID,
		ActorID:   actorID,
	}
	_, err = store.RecordStepUpTokenIssue(ctx, issue, verifyEvent, func(context.Context, stepUpTokenRowStagingProof) (SignedStepUpToken, StepUpChallengeIdempotencyCompletion, error) {
		if failFinalizer {
			return SignedStepUpToken{}, StepUpChallengeIdempotencyCompletion{}, errors.New("forced transaction finalizer failure")
		}
		return SignedStepUpToken{Compact: "test-compact-token"}, completion, nil
	})
	if failFinalizer {
		if err == nil {
			t.Fatalf("expected forced transaction finalizer failure")
		}
		err = db.WithTenant(ctx, pool, db.TenantContext{
			TenantID:  storeTestTenantA,
			RequestID: requestID,
			ActorID:   "customer:" + actorID,
		}, func(ctx context.Context, tx db.Tx) error {
			var status string
			var tokenCount int
			var eventCount int
			var idempotencyState string
			if err := tx.QueryRow(ctx, "SELECT status FROM auth_step_up_challenge WHERE id = $1", challengeID).Scan(&status); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_step_up_token WHERE challenge_id = $1", challengeID).Scan(&tokenCount); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", verifyEventID).Scan(&eventCount); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, "SELECT state FROM idempotency_record WHERE tenant_id = $1 AND scope = $2 AND key = $3", storeTestTenantA, DefaultStepUpProofVerifyIdempotencyScope, completion.Key).Scan(&idempotencyState); err != nil {
				return err
			}
			if status != ChallengeStatusProofPending || tokenCount != 0 || eventCount != 0 || idempotencyState != idempotency.StateInProgress {
				t.Fatalf("rollback state = status:%s tokens:%d events:%d idempotency:%s", status, tokenCount, eventCount, idempotencyState)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("verify finalizer rollback: %v", err)
		}
		return
	}
	if err != nil {
		t.Fatalf("RecordStepUpTokenIssue: %v", err)
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: requestID,
		ActorID:   "customer:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		var attempts int
		if err := tx.QueryRow(ctx, "SELECT status, proof_attempt_count FROM auth_step_up_challenge WHERE id = $1", challengeID).Scan(&status, &attempts); err != nil {
			return err
		}
		if status != ChallengeStatusTokenIssued || attempts != 1 {
			t.Fatalf("challenge status/attempts = %s/%d, want token_issued/1", status, attempts)
		}
		var tokenStatus string
		var hashLength int
		var tokenTargetHash string
		if err := tx.QueryRow(ctx, "SELECT status, octet_length(jti_hash), target_hash FROM auth_step_up_token WHERE challenge_id = $1", challengeID).Scan(&tokenStatus, &hashLength, &tokenTargetHash); err != nil {
			return err
		}
		if tokenStatus != StepUpTokenStatusIssued || hashLength != 32 || tokenTargetHash != targetHash.Value {
			t.Fatalf("token status/hash/target = %s/%d/%s", tokenStatus, hashLength, tokenTargetHash)
		}
		var eventCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", verifyEventID).Scan(&eventCount); err != nil {
			return err
		}
		if eventCount != 1 {
			t.Fatalf("verify security event rows = %d, want 1", eventCount)
		}
		rows, err := tx.Query(ctx, `
			SELECT old_status, new_status
			FROM auth_step_up_challenge_transition_log
			ORDER BY sequence
		`)
		if err != nil {
			return err
		}
		defer rows.Close()
		var transitions []string
		for rows.Next() {
			var oldStatus string
			var newStatus string
			if err := rows.Scan(&oldStatus, &newStatus); err != nil {
				return err
			}
			transitions = append(transitions, oldStatus+"->"+newStatus)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if !reflect.DeepEqual(transitions, []string{
			ChallengeStatusProofPending + "->" + ChallengeStatusProofVerified,
			ChallengeStatusProofVerified + "->" + ChallengeStatusTokenIssued,
		}) {
			t.Fatalf("challenge transition order = %#v, want proof_pending->proof_verified->token_issued", transitions)
		}
		var idemState string
		if err := tx.QueryRow(ctx, "SELECT state FROM idempotency_record WHERE tenant_id = $1 AND scope = $2 AND key = $3", storeTestTenantA, DefaultStepUpProofVerifyIdempotencyScope, "idem-token-store-verify").Scan(&idemState); err != nil {
			return err
		}
		if idemState != idempotency.StateCompleted {
			t.Fatalf("verify idempotency state = %s, want completed", idemState)
		}
		var replayBody string
		if err := tx.QueryRow(ctx, "SELECT response_body::text FROM idempotency_record WHERE tenant_id = $1 AND scope = $2 AND key = $3", storeTestTenantA, DefaultStepUpProofVerifyIdempotencyScope, "idem-token-store-verify").Scan(&replayBody); err != nil {
			return err
		}
		if strings.Contains(replayBody, "step_up_token") || strings.Contains(replayBody, "compact.step-up.token") {
			t.Fatalf("verify idempotency persisted raw step-up token response: %s", replayBody)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify token issue records: %v", err)
	}
}

func TestTokenStoreIntegrationRollsBackTokenIssueWhenAuditFails(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 351)
	deviceID := integrationUUID(runID, 352)
	requestID := integrationUUID(runID, 353)
	challengeID := integrationUUID(runID, 354)
	createEventID := integrationUUID(runID, 355)
	verifyEventID := integrationUUID(runID, 356)
	riskDecisionID := integrationUUID(runID, 357)
	createKey := "idem-token-store-rollback-create"
	verifyKey := "idem-token-store-rollback-verify"

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest("token-store-rollback-actor"), ActorTypeCustomer, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, defaultChallengeAction().Capability)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")

	idempotencyStore := idempotency.NewPostgresStore(pool)
	if begin, err := idempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    storeTestTenantA,
		Scope:       DefaultStepUpChallengeIdempotencyScope,
		Key:         createKey,
		RequestHash: "sha256:1111111111111111111111111111111111111111111111111111111111111111",
		ActorType:   string(ActorTypeCustomer),
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	}); err != nil || begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("begin rollback create idempotency = %#v/%v, want started", begin, err)
	}
	if begin, err := idempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    storeTestTenantA,
		Scope:       DefaultStepUpProofVerifyIdempotencyScope,
		Key:         verifyKey,
		RequestHash: "sha256:2222222222222222222222222222222222222222222222222222222222222222",
		ActorType:   string(ActorTypeCustomer),
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(time.Hour),
	}); err != nil || begin.Outcome != idempotency.BeginStarted {
		t.Fatalf("begin rollback verify idempotency = %#v/%v, want started", begin, err)
	}

	provider := multiPurposePepperProvider{
		TargetHashPepperPurpose: Pepper{ID: "target", Secret: []byte("target-hash-pepper-for-token-rollback")},
		NoncePepperPurpose:      Pepper{ID: "nonce", Secret: []byte("nonce-hash-pepper-for-token-rollback")},
	}
	target := Target{
		ActionKey:    StepUpActionPaymentMethodRemove,
		ActorID:      actorID,
		Binding:      TargetBindingResource,
		OwnerActorID: actorID,
		TargetID:     challengeTestPMID + "-rollback",
		TargetType:   "payment_method",
		TenantID:     storeTestTenantA,
	}
	targetHash, err := ComputeTargetHash(ctx, provider, target)
	if err != nil {
		t.Fatalf("ComputeTargetHash rollback: %v", err)
	}
	nonceHash, err := ComputeNonceHash(ctx, provider, challengeID, "CCCCCCCCCCCCCCCCCCCCCC")
	if err != nil {
		t.Fatalf("ComputeNonceHash rollback: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	record := StepUpChallengeRecord{
		ID:                 challengeID,
		ActionKey:          StepUpActionPaymentMethodRemove,
		Capability:         defaultChallengeAction().Capability,
		RegistryVersion:    7,
		TenantID:           storeTestTenantA,
		ActorID:            actorID,
		SessionID:          challengeTestSession,
		DeviceBindingID:    deviceID,
		TargetType:         target.TargetType,
		TargetID:           target.TargetID,
		TargetHash:         targetHash.Value,
		RiskDecisionID:     riskDecisionID,
		ChallengeNonceHash: nonceHash.Value,
		NonceVersion:       ChallengeNonceVersion,
		ProofMethod:        string(ProofMethodOTP),
		Status:             ChallengeStatusProofPending,
		CreatedAt:          now,
		ExpiresAt:          now.Add(180 * time.Second),
	}
	createEvent, err := NewSecurityEvent(EventAuthStepUpChallengeCreated, SecurityEventInput{
		EventID:                  createEventID,
		TenantID:                 storeTestTenantA,
		ActorID:                  actorID,
		SessionID:                challengeTestSession,
		DeviceBindingID:          deviceID,
		ActionKey:                StepUpActionPaymentMethodRemove,
		TargetHash:               targetHash.Value,
		RequestID:                requestID,
		IdempotencyRecordRefHash: testDigest("token-store-rollback-create-idem-ref"),
		Result:                   "created",
		ReasonCode:               "none",
		RiskLevel:                "low",
		CreatedAt:                now,
		Payload: map[string]any{
			"challenge_id":     challengeID,
			"action_key":       StepUpActionPaymentMethodRemove,
			"capability":       defaultChallengeAction().Capability,
			"target_hash":      targetHash.Value,
			"case_id":          nil,
			"registry_version": 7,
		},
	})
	if err != nil {
		t.Fatalf("NewSecurityEvent create rollback: %v", err)
	}
	store := NewPostgresStepUpChallengeStore(pool, audit.NewPostgresWriter(pool))
	if err := store.RecordStepUpChallengeCreation(ctx, record, createEvent, StepUpChallengeIdempotencyCompletion{
		TenantID:  storeTestTenantA,
		Scope:     DefaultStepUpChallengeIdempotencyScope,
		Key:       createKey,
		Status:    http.StatusCreated,
		Body:      []byte(`{"challenge_id":"` + challengeID + `"}`),
		RequestID: requestID,
		ActorID:   actorID,
	}); err != nil {
		t.Fatalf("RecordStepUpChallengeCreation rollback: %v", err)
	}

	verifyEvent, err := NewSecurityEvent(EventAuthStepUpProofVerified, SecurityEventInput{
		EventID:                  verifyEventID,
		TenantID:                 storeTestTenantA,
		ActorID:                  actorID,
		SessionID:                challengeTestSession,
		DeviceBindingID:          deviceID,
		ActionKey:                StepUpActionPaymentMethodRemove,
		TargetHash:               targetHash.Value,
		RequestID:                requestID,
		IdempotencyRecordRefHash: testDigest("token-store-rollback-verify-idem-ref"),
		Result:                   "verified",
		ReasonCode:               "none",
		RiskLevel:                "low",
		CreatedAt:                now.Add(3 * time.Second),
		Payload: map[string]any{
			"challenge_id":      challengeID,
			"action_key":        StepUpActionPaymentMethodRemove,
			"reason_code":       "none",
			"nonce_hash_prefix": nonceHashPrefix(nonceHash.Value),
			"proof_method":      string(ProofMethodOTP),
			"outcome":           "verified",
		},
	})
	if err != nil {
		t.Fatalf("NewSecurityEvent verify rollback: %v", err)
	}
	issue := StepUpTokenIssueRecord{
		JTIHash:            testDigest("token-store-rollback-jti"),
		ChallengeID:        challengeID,
		ActionKey:          StepUpActionPaymentMethodRemove,
		Capability:         defaultChallengeAction().Capability,
		RegistryVersion:    7,
		SessionID:          challengeTestSession,
		DeviceBindingID:    deviceID,
		TenantID:           storeTestTenantA,
		TargetHash:         targetHash.Value,
		ChallengeNonceHash: nonceHash.Value,
		Status:             StepUpTokenStatusIssued,
		IssuedAt:           now.Add(3 * time.Second),
		ExpiresAt:          now.Add(180 * time.Second),
		RequestID:          requestID,
		ActorID:            actorID,
		ProofVerifiedAt:    now.Add(2 * time.Second),
	}
	rollbackStore := NewPostgresStepUpChallengeStore(pool, failingAfterSecurityEventWriter{})
	completion := StepUpChallengeIdempotencyCompletion{
		TenantID:  storeTestTenantA,
		Scope:     DefaultStepUpProofVerifyIdempotencyScope,
		Key:       verifyKey,
		Status:    http.StatusOK,
		Body:      []byte(`{"replay_type":"proof_verify_replay.v1","challenge_id":"` + challengeID + `"}`),
		RequestID: requestID,
		ActorID:   actorID,
	}
	if _, err := rollbackStore.RecordStepUpTokenIssue(ctx, issue, verifyEvent, func(context.Context, stepUpTokenRowStagingProof) (SignedStepUpToken, StepUpChallengeIdempotencyCompletion, error) {
		t.Fatalf("transaction finalizer called after audit failure")
		return SignedStepUpToken{}, completion, nil
	}); err == nil {
		t.Fatalf("expected forced token issue audit failure")
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: requestID,
		ActorID:   "customer:" + actorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		var attempts int
		if err := tx.QueryRow(ctx, "SELECT status, proof_attempt_count FROM auth_step_up_challenge WHERE id = $1", challengeID).Scan(&status, &attempts); err != nil {
			return err
		}
		if status != ChallengeStatusProofPending || attempts != 0 {
			t.Fatalf("rollback challenge status/attempts = %s/%d, want proof_pending/0", status, attempts)
		}
		var tokenCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_step_up_token WHERE challenge_id = $1", challengeID).Scan(&tokenCount); err != nil {
			return err
		}
		if tokenCount != 0 {
			t.Fatalf("rollback token rows = %d, want 0", tokenCount)
		}
		var eventCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM auth_security_event WHERE event_id = $1", verifyEventID).Scan(&eventCount); err != nil {
			return err
		}
		if eventCount != 0 {
			t.Fatalf("rollback verify security event rows = %d, want 0", eventCount)
		}
		var idemState string
		if err := tx.QueryRow(ctx, "SELECT state FROM idempotency_record WHERE tenant_id = $1 AND scope = $2 AND key = $3", storeTestTenantA, DefaultStepUpProofVerifyIdempotencyScope, verifyKey).Scan(&idemState); err != nil {
			return err
		}
		if idemState != idempotency.StateInProgress {
			t.Fatalf("rollback verify idempotency state = %s, want in_progress", idemState)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verify token issue audit failure rollback: %v", err)
	}
}

type failingAfterSecurityEventWriter struct{}

func (failingAfterSecurityEventWriter) WriteSecurityEventTx(ctx context.Context, tx db.Tx, event audit.SecurityEvent) error {
	if err := (&audit.PostgresWriter{}).WriteSecurityEventTx(ctx, tx, event); err != nil {
		return err
	}
	return errors.New("forced audit writer failure after security event insert")
}
