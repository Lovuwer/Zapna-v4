package authstepup

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/testsupport/integrationdb"
)

func TestDecisionStoreIntegrationRecordsVerifiedHandoff(t *testing.T) {
	ctx := context.Background()
	pool, cleanup, err := integrationdb.OpenMigratedHead(
		ctx,
		filepath.Join("..", "..", "migrations"),
		"widget-otp-handoff",
	)
	if err != nil {
		t.Fatalf("allocate widget OTP database: %v", err)
	}
	t.Cleanup(func() {
		if err := cleanup(context.Background()); err != nil {
			t.Errorf("clean widget OTP database: %v", err)
		}
	})
	runID := time.Now().UTC().UnixNano()
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	actorID := integrationUUID(runID, 150)
	deviceID := integrationUUID(runID, 151)
	sessionID := "zs_11111111-22222222-33333333-44444444"
	proofFlowRefHash := testDigest(fmt.Sprintf("otp-proof-flow-%d", runID))

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("identity-hash-%d", runID)), ActorTypeCustomer, ActorStatusActive)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, "active", "verified")

	store := NewPostgresOTPDecisionStore(pool, audit.NewPostgresWriter(pool))
	sendRecord, err := NewProofSendDecisionRecord(ProofSendDecisionInput{
		ID:                integrationUUID(runID, 152),
		KratosFlowRefHash: proofFlowRefHash,
		TenantID:          storeTestTenantA,
		PhoneHMAC:         testDigest(fmt.Sprintf("phone-hmac-%d", runID)),
		Purpose:           ProofPurposeLogin,
		Channel:           ProofChannelSMS,
		Status:            ProofSendStatusQueued,
		ClientSurface:     CustomerAppClientSurface,
		RegisterIfMissing: true,
		RiskDecisionID:    integrationUUID(runID, 153),
		CreatedAt:         now,
		ExpiresAt:         now.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatalf("NewProofSendDecisionRecord: %v", err)
	}
	sendEvent, err := otpStoreIntegrationSendEvent(runID, sendRecord)
	if err != nil {
		t.Fatalf("otpStoreIntegrationSendEvent: %v", err)
	}
	if err := store.RecordOTPSendDecision(ctx, sendRecord, sendEvent); err != nil {
		t.Fatalf("RecordOTPSendDecision: %v", err)
	}
	providerAcceptedEvent := sendEvent
	providerAcceptedEvent.EventID = integrationUUID(runID, 158)
	providerAcceptedEvent.RequestID = integrationUUID(runID, 159)
	providerAcceptedEvent.Result = string(ProofSendStatusSent)
	if err := store.RecordOTPSendProviderAccepted(ctx, proofFlowRefHash, testDigest(fmt.Sprintf("provider-ref-%d", runID)), now.Add(5*time.Minute), providerAcceptedEvent); err != nil {
		t.Fatalf("RecordOTPSendProviderAccepted: %v", err)
	}

	verifyEvent, err := otpStoreIntegrationVerifyEvent(runID, actorID, sessionID, deviceID, proofFlowRefHash, now)
	if err != nil {
		t.Fatalf("otpStoreIntegrationVerifyEvent: %v", err)
	}
	handoff := OTPVerifiedHandoff{
		ProofFlowRefHash:   proofFlowRefHash,
		TenantID:           storeTestTenantA,
		Purpose:            ProofPurposeLogin,
		ActorID:            actorID,
		ActorType:          ActorTypeCustomer,
		SessionID:          sessionID,
		DeviceBindingID:    deviceID,
		AssuranceLevel:     AssuranceLevel1,
		RiskLevel:          "low",
		IdempotencyKeyHash: audit.SafeIdempotencyReference("otp-verify-integration"),
		VerifiedAt:         now.Add(time.Minute),
		ExpiresAt:          now.Add(6 * time.Minute),
	}
	if err := store.RecordOTPVerifiedHandoff(ctx, handoff, verifyEvent); err != nil {
		t.Fatalf("RecordOTPVerifiedHandoff: %v", err)
	}
	replayEvent := verifyEvent
	replayEvent.EventID = integrationUUID(runID, 160)
	replayEvent.RequestID = integrationUUID(runID, 161)
	refreshedSessionID := "zs_55555555-66666666-77777777-88888888"
	refreshedHandoff := handoff
	refreshedHandoff.SessionID = refreshedSessionID
	refreshedHandoff.VerifiedAt = now.Add(2 * time.Minute)
	refreshedHandoff.ExpiresAt = now.Add(7 * time.Minute)
	if err := store.RecordOTPVerifiedHandoff(ctx, refreshedHandoff, replayEvent); err != nil {
		t.Fatalf("RecordOTPVerifiedHandoff exact replay: %v", err)
	}
	mismatchedHandoff := handoff
	mismatchedHandoff.IdempotencyKeyHash = audit.SafeIdempotencyReference("otp-verify-mismatch")
	mismatchEvent := verifyEvent
	mismatchEvent.EventID = integrationUUID(runID, 162)
	mismatchEvent.RequestID = integrationUUID(runID, 163)
	if err := store.RecordOTPVerifiedHandoff(ctx, mismatchedHandoff, mismatchEvent); !errors.Is(err, ErrOTPSendDecisionNotFound) {
		t.Fatalf("RecordOTPVerifiedHandoff mismatch error = %v, want %v", err, ErrOTPSendDecisionNotFound)
	}

	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.otp.verified_handoff.read",
		RequestID: storeTestRequest,
		ActorID:   "service:otp-store-integration",
	}, func(ctx context.Context, tx db.Tx) error {
		var actorType string
		var sessionRef string
		var handoffTenantID string
		var tenantID string
		var decisionActorID string
		var status string
		var eventRows int
		var verifyIdempotencyKeyHash string
		if err := tx.QueryRow(ctx, `
			SELECT actor_type, session_id, COALESCE(tenant_id::text, ''), verify_idempotency_key_hash
			FROM auth_otp_verified_handoff
			WHERE proof_flow_ref_hash = $1
		`, proofFlowRefHash).Scan(&actorType, &sessionRef, &handoffTenantID, &verifyIdempotencyKeyHash); err != nil {
			return err
		}
		if actorType != string(ActorTypeCustomer) || sessionRef != refreshedSessionID {
			return fmt.Errorf("verified handoff row actor_type=%q session=%q", actorType, sessionRef)
		}
		if handoffTenantID != storeTestTenantA {
			return fmt.Errorf("verified handoff tenant = %q, want %q", handoffTenantID, storeTestTenantA)
		}
		if verifyIdempotencyKeyHash != handoff.IdempotencyKeyHash {
			return fmt.Errorf("verified handoff idempotency hash = %q, want %q", verifyIdempotencyKeyHash, handoff.IdempotencyKeyHash)
		}
		if err := tx.QueryRow(ctx, `
			SELECT status, COALESCE(tenant_id::text, ''), COALESCE(actor_id::text, '')
			FROM auth_proof_send_decision
			WHERE kratos_flow_ref_hash = $1
		`, proofFlowRefHash).Scan(&status, &tenantID, &decisionActorID); err != nil {
			return err
		}
		if status != string(ProofSendStatusFlowCompleted) {
			return fmt.Errorf("proof send decision status = %q, want %q", status, ProofSendStatusFlowCompleted)
		}
		if tenantID != storeTestTenantA {
			return fmt.Errorf("proof send decision tenant = %q, want %q", tenantID, storeTestTenantA)
		}
		if decisionActorID != actorID {
			return fmt.Errorf("proof send decision actor = %q, want verified actor %q", decisionActorID, actorID)
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM auth_security_event
			WHERE event_id = $1
			  AND event_name = $2
		`, verifyEvent.EventID, string(EventAuthOTPVerified)).Scan(&eventRows); err != nil {
			return err
		}
		if eventRows != 1 {
			return fmt.Errorf("verified audit rows = %d, want 1", eventRows)
		}
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM auth_security_event
			WHERE event_id IN ($1, $2)
			  AND event_name = $3
		`, replayEvent.EventID, mismatchEvent.EventID, string(EventAuthOTPVerified)).Scan(&eventRows); err != nil {
			return err
		}
		if eventRows != 1 {
			return fmt.Errorf("verified replay/mismatch audit rows = %d, want exact replay only", eventRows)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("verified handoff durable assertions: %v", err)
	}

	err = db.WithTenant(ctx, pool, db.TenantContext{
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		ActorID:   "service:otp-store-integration",
	}, func(ctx context.Context, tx db.Tx) error {
		var providerAcceptedRows int
		if err := tx.QueryRow(ctx, `
			SELECT count(*)
			FROM auth_security_event
			WHERE event_id = $1
			  AND tenant_id = $2::uuid
			  AND result = $3
		`, providerAcceptedEvent.EventID, storeTestTenantA, string(ProofSendStatusSent)).Scan(&providerAcceptedRows); err != nil {
			return err
		}
		if providerAcceptedRows != 1 {
			return fmt.Errorf("provider accepted audit rows = %d, want 1", providerAcceptedRows)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("provider accepted tenant audit assertion: %v", err)
	}
}

func TestDecisionStoreIntegrationProviderUnavailableDoesNotTransitionSentDecision(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	actorID := integrationUUID(runID, 250)
	deviceID := integrationUUID(runID, 251)
	proofFlowRefHash := testDigest(fmt.Sprintf("otp-provider-unavailable-sent-%d", runID))

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("identity-hash-%d", runID)), ActorTypeCustomer, ActorStatusActive)
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, "active", "verified")

	store := NewPostgresOTPDecisionStore(pool, audit.NewPostgresWriter(pool))
	sendRecord, err := NewProofSendDecisionRecord(ProofSendDecisionInput{
		ID:                integrationUUID(runID, 252),
		KratosFlowRefHash: proofFlowRefHash,
		TenantID:          storeTestTenantA,
		ActorID:           actorID,
		PhoneHMAC:         testDigest(fmt.Sprintf("phone-hmac-%d", runID)),
		Purpose:           ProofPurposeLogin,
		Channel:           ProofChannelSMS,
		Status:            ProofSendStatusQueued,
		RiskDecisionID:    integrationUUID(runID, 253),
		CreatedAt:         now,
		ExpiresAt:         now.Add(5 * time.Minute),
	})
	if err != nil {
		t.Fatalf("NewProofSendDecisionRecord: %v", err)
	}
	sendEvent, err := otpStoreIntegrationSendEvent(runID, sendRecord)
	if err != nil {
		t.Fatalf("otpStoreIntegrationSendEvent: %v", err)
	}
	if err := store.RecordOTPSendDecision(ctx, sendRecord, sendEvent); err != nil {
		t.Fatalf("RecordOTPSendDecision: %v", err)
	}
	providerAcceptedEvent := sendEvent
	providerAcceptedEvent.EventID = integrationUUID(runID, 258)
	providerAcceptedEvent.RequestID = integrationUUID(runID, 259)
	providerAcceptedEvent.Result = string(ProofSendStatusSent)
	if err := store.RecordOTPSendProviderAccepted(ctx, proofFlowRefHash, testDigest(fmt.Sprintf("provider-ref-%d", runID)), now.Add(5*time.Minute), providerAcceptedEvent); err != nil {
		t.Fatalf("RecordOTPSendProviderAccepted: %v", err)
	}
	providerUnavailableEvent, err := otpStoreIntegrationProviderUnavailableEvent(runID, actorID, proofFlowRefHash, now)
	if err != nil {
		t.Fatalf("otpStoreIntegrationProviderUnavailableEvent: %v", err)
	}
	if err := store.RecordOTPSendProviderUnavailable(ctx, proofFlowRefHash, providerUnavailableEvent); !errors.Is(err, ErrInvalidStateTransition) {
		t.Fatalf("RecordOTPSendProviderUnavailable on sent decision error = %v, want ErrInvalidStateTransition", err)
	}

	err = db.WithPlatformGlobal(ctx, pool, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.otp.provider_unavailable.read",
		RequestID: storeTestRequest,
		ActorID:   "service:otp-store-integration",
	}, func(ctx context.Context, tx db.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `
			SELECT status
			FROM auth_proof_send_decision
			WHERE kratos_flow_ref_hash = $1
		`, proofFlowRefHash).Scan(&status); err != nil {
			return err
		}
		if status != string(ProofSendStatusSent) {
			return fmt.Errorf("proof send decision status = %q, want %q", status, ProofSendStatusSent)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("provider unavailable transition assertion: %v", err)
	}
}

func otpStoreIntegrationSendEvent(runID int64, record ProofSendDecisionRecord) (audit.SecurityEvent, error) {
	input := completeSecurityEventInput()
	input.EventID = integrationUUID(runID, 154)
	input.TenantID = record.TenantID
	input.ActorID = record.ActorID
	input.SessionID = ""
	input.DeviceBindingID = ""
	input.ActionKey = ""
	input.TargetHash = ""
	input.CaseID = ""
	input.RequestID = integrationUUID(runID, 155)
	input.PhoneHMAC = record.PhoneHMAC
	input.Result = string(record.Status)
	input.ReasonCode = "none"
	input.Payload["purpose"] = string(record.Purpose)
	input.Payload["retry_after_seconds"] = 30
	return NewSecurityEvent(EventAuthOTPRequested, input)
}

func otpStoreIntegrationVerifyEvent(runID int64, actorID string, sessionID string, deviceID string, proofFlowRefHash []byte, now time.Time) (audit.SecurityEvent, error) {
	input := completeSecurityEventInput()
	input.EventID = integrationUUID(runID, 156)
	input.TenantID = ""
	input.ActorID = actorID
	input.SessionID = sessionID
	input.DeviceBindingID = deviceID
	input.ActionKey = ""
	input.TargetHash = ""
	input.CaseID = ""
	input.RequestID = integrationUUID(runID, 157)
	input.Result = "verified"
	input.ReasonCode = "none"
	input.RiskLevel = "low"
	input.CreatedAt = now.Add(time.Minute)
	input.Payload["proof_flow_ref_hash_prefix"] = hmacDigestPrefix(proofFlowRefHash)
	input.Payload["purpose"] = string(ProofPurposeLogin)
	return NewSecurityEvent(EventAuthOTPVerified, input)
}

func otpStoreIntegrationProviderUnavailableEvent(runID int64, actorID string, proofFlowRefHash []byte, now time.Time) (audit.SecurityEvent, error) {
	input := completeSecurityEventInput()
	input.EventID = integrationUUID(runID, 254)
	input.TenantID = ""
	input.ActorID = actorID
	input.SessionID = "zs_11111111-22222222-33333333-44444444"
	input.DeviceBindingID = integrationUUID(runID, 251)
	input.ActionKey = ""
	input.TargetHash = ""
	input.CaseID = ""
	input.RequestID = integrationUUID(runID, 255)
	input.Result = "failed"
	input.ReasonCode = "provider_timeout"
	input.RiskLevel = "medium"
	input.CreatedAt = now.Add(time.Minute)
	input.Payload["proof_flow_ref_hash_prefix"] = hmacDigestPrefix(proofFlowRefHash)
	input.Payload["purpose"] = string(ProofPurposeLogin)
	input.Payload["actor_id"] = actorID
	input.Payload["session_id"] = input.SessionID
	input.Payload["device_binding_id"] = input.DeviceBindingID
	return NewSecurityEvent(EventAuthOTPFailed, input)
}
