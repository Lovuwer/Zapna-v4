package authstepup

import (
	"context"
	"crypto/hmac"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

var (
	ErrOTPDecisionStoreUnavailable = errors.New("otp decision store unavailable")
	ErrOTPSendDecisionNotFound     = errors.New("otp send decision not found")
)

var otpIdempotencyReferencePattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

type PostgresOTPDecisionStore struct {
	DB                  db.Beginner
	SecurityEventWriter audit.SecurityEventTxWriter
}

func NewPostgresOTPDecisionStore(database db.Beginner, writer audit.SecurityEventTxWriter) *PostgresOTPDecisionStore {
	return &PostgresOTPDecisionStore{DB: database, SecurityEventWriter: writer}
}

func (s *PostgresOTPDecisionStore) LookupOTPSendDecision(ctx context.Context, flowHash []byte) (ProofSendDecisionRecord, error) {
	if s == nil || s.DB == nil {
		return ProofSendDecisionRecord{}, ErrOTPDecisionStoreUnavailable
	}
	if err := validateRequiredDigest("kratos_flow_ref_hash", flowHash); err != nil {
		return ProofSendDecisionRecord{}, err
	}
	var record ProofSendDecisionRecord
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.otp.decision.lookup",
		RequestID: "otp-decision-lookup",
		ActorID:   "service:auth-otp-decision-store",
	}, func(ctx context.Context, tx db.Tx) error {
		var tenantID sql.NullString
		var actorID sql.NullString
		var providerMessageRef sql.NullString
		var providerMessageRefHash []byte
		var clientSurface sql.NullString
		row := tx.QueryRow(ctx, `
			SELECT id::text, kratos_flow_ref_hash, tenant_id::text, actor_id::text,
			       phone_hmac, purpose, channel, status, provider_message_ref,
			       provider_message_ref_hash, client_surface, register_if_missing,
			       risk_decision_id::text, created_at, expires_at
			FROM auth_proof_send_decision
			WHERE kratos_flow_ref_hash = $1
			ORDER BY created_at DESC
			LIMIT 1
		`, flowHash)
		err := row.Scan(
			&record.ID,
			&record.KratosFlowRefHash,
			&tenantID,
			&actorID,
			&record.PhoneHMAC,
			&record.Purpose,
			&record.Channel,
			&record.Status,
			&providerMessageRef,
			&providerMessageRefHash,
			&clientSurface,
			&record.RegisterIfMissing,
			&record.RiskDecisionID,
			&record.CreatedAt,
			&record.ExpiresAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOTPSendDecisionNotFound
		}
		if err != nil {
			return err
		}
		record.TenantID = tenantID.String
		record.ActorID = actorID.String
		record.ProviderMessageRef = providerMessageRef.String
		record.ProviderMessageRefHash = append([]byte(nil), providerMessageRefHash...)
		record.ClientSurface = clientSurface.String
		return nil
	})
	if err != nil {
		return ProofSendDecisionRecord{}, err
	}
	return record, nil
}

func (s *PostgresOTPDecisionStore) LookupOTPVerifiedHandoff(
	ctx context.Context,
	flowHash []byte,
) (OTPVerifiedHandoffRecord, error) {
	if s == nil || s.DB == nil {
		return OTPVerifiedHandoffRecord{}, ErrOTPDecisionStoreUnavailable
	}
	if err := validateRequiredDigest("proof_flow_ref_hash", flowHash); err != nil {
		return OTPVerifiedHandoffRecord{}, err
	}
	var record OTPVerifiedHandoffRecord
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.otp.verified_handoff.read",
		RequestID: "otp-verified-handoff-read",
		ActorID:   "service:auth-otp-decision-store",
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COALESCE(tenant_id::text, ''), purpose, actor_id::text,
			       actor_type, session_id, device_binding_id::text,
			       assurance_level, risk_level, verify_idempotency_key_hash,
			       verified_at, expires_at
			FROM auth_otp_verified_handoff
			WHERE proof_flow_ref_hash = $1
		`, flowHash).Scan(
			&record.TenantID,
			&record.Purpose,
			&record.ActorID,
			&record.ActorType,
			&record.SessionID,
			&record.DeviceBindingID,
			&record.AssuranceLevel,
			&record.RiskLevel,
			&record.IdempotencyKeyHash,
			&record.VerifiedAt,
			&record.ExpiresAt,
		)
	})
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return OTPVerifiedHandoffRecord{}, ErrOTPSendDecisionNotFound
	}
	if err != nil {
		return OTPVerifiedHandoffRecord{}, err
	}
	record.TenantID = strings.TrimSpace(record.TenantID)
	return record, nil
}

func (s *PostgresOTPDecisionStore) RecordOTPSendDecision(ctx context.Context, record ProofSendDecisionRecord, event audit.SecurityEvent) error {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return ErrOTPDecisionStoreUnavailable
	}
	if err := ValidateStateTransition(StateMachineProofSendDecision, string(ProofSendStatusCreated), string(record.Status), StateTransitionGuardData{}); err != nil {
		return err
	}
	write := func(ctx context.Context, tx db.Tx) error {
		if err := audit.RequiredSecurityEventWriteTx(ctx, s.SecurityEventWriter, tx, event); err != nil {
			recordAuthAuditWriteFailureFromContext(ctx, event.EventName)
			return otpProblem("auth.audit_unavailable", 0, err)
		}
		if err := db.New(tx).CreateProofSendDecision(ctx, db.CreateProofSendDecisionParams{
			ID:                     record.ID,
			KratosFlowRefHash:      record.KratosFlowRefHash,
			TenantID:               sql.NullString{String: record.TenantID, Valid: record.TenantID != ""},
			ActorID:                sql.NullString{String: record.ActorID, Valid: record.ActorID != ""},
			PhoneHMAC:              record.PhoneHMAC,
			Purpose:                string(record.Purpose),
			Channel:                string(record.Channel),
			Status:                 string(record.Status),
			ProviderMessageRefHash: record.ProviderMessageRefHash,
			RiskDecisionID:         record.RiskDecisionID,
			CreatedAt:              record.CreatedAt,
			ExpiresAt:              record.ExpiresAt,
		}); err != nil {
			return err
		}
		if strings.TrimSpace(record.ClientSurface) == "" {
			return nil
		}
		tag, err := tx.Exec(ctx, `
			UPDATE auth_proof_send_decision
			SET client_surface = $2,
			    register_if_missing = $3
			WHERE id = $1::uuid
		`, record.ID, strings.TrimSpace(record.ClientSurface), record.RegisterIfMissing)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrOTPDecisionStoreUnavailable
		}
		return nil
	}
	if record.TenantID != "" {
		return db.WithTenant(ctx, s.DB, db.TenantContext{
			TenantID:  record.TenantID,
			RequestID: event.RequestID,
			ActorID:   "service:auth-otp-decision-store",
		}, write)
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.otp.send_decision.write",
		RequestID: event.RequestID,
		ActorID:   "service:auth-otp-decision-store",
	}, write)
}

func (s *PostgresOTPDecisionStore) RecordOTPSendProviderAccepted(ctx context.Context, flowHash []byte, providerMessageRefHash []byte, expiresAt time.Time, event audit.SecurityEvent) error {
	return s.recordOTPSendProviderAccepted(
		ctx,
		flowHash,
		providerMessageRefHash,
		expiresAt,
		event,
	)
}

func (s *PostgresOTPDecisionStore) RecordOTPSendWidgetProviderAccepted(
	ctx context.Context,
	flowHash []byte,
	dispatchClaimHash []byte,
	providerMessageRef string,
	providerMessageRefHash []byte,
	expiresAt time.Time,
	event audit.SecurityEvent,
) error {
	providerMessageRef = strings.TrimSpace(providerMessageRef)
	if !msg91TokenPattern.MatchString(providerMessageRef) {
		return ErrMSG91Request
	}
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return ErrOTPDecisionStoreUnavailable
	}
	if err := validateRequiredDigest("kratos_flow_ref_hash", flowHash); err != nil {
		return err
	}
	if err := validateOptionalDigest("provider_message_ref_hash", providerMessageRefHash); err != nil {
		return err
	}
	if err := validateRequiredDigest("provider_dispatch_claim_ref_hash", dispatchClaimHash); err != nil {
		return err
	}
	if expiresAt.IsZero() {
		return errors.New("OTP provider accepted expiry is required")
	}
	return s.withOTPDecisionWriteScope(ctx, event, "auth.otp.provider_accepted.write", func(ctx context.Context, tx db.Tx) error {
		if err := audit.RequiredSecurityEventWriteTx(ctx, s.SecurityEventWriter, tx, event); err != nil {
			recordAuthAuditWriteFailureFromContext(ctx, event.EventName)
			return otpProblem("auth.audit_unavailable", 0, err)
		}
		var (
			currentStatus   string
			storedClaimHash []byte
		)
		if err := tx.QueryRow(ctx, `
			SELECT status, provider_dispatch_claim_ref_hash
			FROM auth_proof_send_decision
			WHERE kratos_flow_ref_hash = $1
			FOR UPDATE
		`, flowHash).Scan(&currentStatus, &storedClaimHash); err != nil {
			if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
				return ErrOTPSendDecisionNotFound
			}
			return err
		}
		if err := ValidateStateTransition(StateMachineProofSendDecision, currentStatus, string(ProofSendStatusSent), StateTransitionGuardData{ProviderAvailable: true}); err != nil {
			return err
		}
		if !hmac.Equal(storedClaimHash, dispatchClaimHash) {
			return ErrOTPDecisionStoreUnavailable
		}
		tag, err := tx.Exec(ctx, `
			UPDATE auth_proof_send_decision
			SET status = 'sent',
			    provider_message_ref = NULLIF($2, ''),
			    provider_message_ref_hash = $3,
			    expires_at = $4
			WHERE kratos_flow_ref_hash = $1
			  AND status = $5
			  AND provider_dispatch_claim_ref_hash = $6
		`,
			flowHash,
			providerMessageRef,
			nullableBytes(providerMessageRefHash),
			expiresAt,
			currentStatus,
			dispatchClaimHash,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrOTPSendDecisionNotFound
		}
		return nil
	})
}

func (s *PostgresOTPDecisionStore) recordOTPSendProviderAccepted(
	ctx context.Context,
	flowHash []byte,
	providerMessageRefHash []byte,
	expiresAt time.Time,
	event audit.SecurityEvent,
) error {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return ErrOTPDecisionStoreUnavailable
	}
	if err := validateRequiredDigest("kratos_flow_ref_hash", flowHash); err != nil {
		return err
	}
	if err := validateOptionalDigest("provider_message_ref_hash", providerMessageRefHash); err != nil {
		return err
	}
	if expiresAt.IsZero() {
		return errors.New("OTP provider accepted expiry is required")
	}
	return s.withOTPDecisionWriteScope(ctx, event, "auth.otp.provider_accepted.write", func(ctx context.Context, tx db.Tx) error {
		if err := audit.RequiredSecurityEventWriteTx(ctx, s.SecurityEventWriter, tx, event); err != nil {
			recordAuthAuditWriteFailureFromContext(ctx, event.EventName)
			return otpProblem("auth.audit_unavailable", 0, err)
		}
		var currentStatus string
		if err := tx.QueryRow(ctx, `
			SELECT status
			FROM auth_proof_send_decision
			WHERE kratos_flow_ref_hash = $1
			FOR UPDATE
		`, flowHash).Scan(&currentStatus); err != nil {
			if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
				return ErrOTPSendDecisionNotFound
			}
			return err
		}
		if err := ValidateStateTransition(StateMachineProofSendDecision, currentStatus, string(ProofSendStatusSent), StateTransitionGuardData{ProviderAvailable: true}); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE auth_proof_send_decision
			SET status = 'sent',
			    provider_message_ref_hash = $2,
			    expires_at = $3
			WHERE kratos_flow_ref_hash = $1
			  AND status = $4
		`,
			flowHash,
			nullableBytes(providerMessageRefHash),
			expiresAt,
			currentStatus,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrOTPSendDecisionNotFound
		}
		return nil
	})
}

func (s *PostgresOTPDecisionStore) ClaimOTPSendWidgetDispatch(
	ctx context.Context,
	flowHash []byte,
	dispatchClaimHash []byte,
	claimedAt time.Time,
	event audit.SecurityEvent,
) (bool, error) {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return false, ErrOTPDecisionStoreUnavailable
	}
	if err := validateRequiredDigest("kratos_flow_ref_hash", flowHash); err != nil {
		return false, err
	}
	if err := validateRequiredDigest("provider_dispatch_claim_ref_hash", dispatchClaimHash); err != nil {
		return false, err
	}
	if claimedAt.IsZero() {
		return false, errors.New("OTP provider dispatch claim time is required")
	}
	claimed := false
	err := s.withOTPDecisionWriteScope(
		ctx,
		event,
		"auth.otp.provider_dispatch.claim",
		func(ctx context.Context, tx db.Tx) error {
			var decisionID string
			err := tx.QueryRow(ctx, `
				UPDATE auth_proof_send_decision
				SET provider_dispatch_claim_ref_hash = $2,
				    provider_dispatch_claimed_at = $3
				WHERE kratos_flow_ref_hash = $1
				  AND purpose IN ('login', 'initial_owner_signup')
				  AND status = 'queued'
				  AND provider_dispatch_claim_ref_hash IS NULL
				  AND provider_dispatch_claimed_at IS NULL
				  AND expires_at > $3
				RETURNING id::text
			`, flowHash, dispatchClaimHash, claimedAt).Scan(&decisionID)
			if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			if err := audit.RequiredSecurityEventWriteTx(
				ctx,
				s.SecurityEventWriter,
				tx,
				event,
			); err != nil {
				recordAuthAuditWriteFailureFromContext(ctx, event.EventName)
				return otpProblem("auth.audit_unavailable", 0, err)
			}
			claimed = true
			return nil
		},
	)
	return claimed, err
}

func (s *PostgresOTPDecisionStore) BindOTPSendDecisionActor(
	ctx context.Context,
	flowHash []byte,
	actorID string,
	actorType ActorType,
	tenantID string,
	event audit.SecurityEvent,
) error {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return ErrOTPDecisionStoreUnavailable
	}
	if err := validateRequiredDigest("kratos_flow_ref_hash", flowHash); err != nil {
		return err
	}
	if _, err := uuid.Parse(strings.TrimSpace(actorID)); err != nil {
		return ErrOTPDecisionStoreUnavailable
	}
	if _, err := uuid.Parse(strings.TrimSpace(tenantID)); err != nil {
		return ErrOTPDecisionStoreUnavailable
	}
	switch actorType {
	case ActorTypeCustomer, ActorTypeTenantMember:
	default:
		return ErrOTPDecisionStoreUnavailable
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.otp.actor_binding.write",
		RequestID: event.RequestID,
		ActorID:   "service:auth-otp-decision-store",
	}, func(ctx context.Context, tx db.Tx) error {
		if err := audit.RequiredSecurityEventWriteTx(ctx, s.SecurityEventWriter, tx, event); err != nil {
			return otpProblem("auth.audit_unavailable", 0, err)
		}
		tag, err := tx.Exec(ctx, `
			UPDATE auth_proof_send_decision AS decision
			SET actor_id = $2::uuid,
			    tenant_id = $3::uuid
			WHERE decision.kratos_flow_ref_hash = $1
			  AND decision.status = 'sent'
			  AND (decision.actor_id IS NULL OR decision.actor_id = $2::uuid)
			  AND (decision.tenant_id IS NULL OR decision.tenant_id = $3::uuid)
			  AND EXISTS (
			    SELECT 1
			    FROM auth_actor_identity AS identity
			    WHERE identity.actor_id = $2::uuid
			      AND identity.actor_type = $4
			      AND identity.status = 'active'
			  )
		`, flowHash, strings.TrimSpace(actorID), strings.TrimSpace(tenantID), string(actorType))
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrOTPSendDecisionNotFound
		}
		return nil
	})
}

func (s *PostgresOTPDecisionStore) RecordOTPSendProviderUnavailable(ctx context.Context, flowHash []byte, event audit.SecurityEvent) error {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return ErrOTPDecisionStoreUnavailable
	}
	if err := validateRequiredDigest("kratos_flow_ref_hash", flowHash); err != nil {
		return err
	}
	return s.withOTPDecisionWriteScope(ctx, event, "auth.otp.provider_unavailable.write", func(ctx context.Context, tx db.Tx) error {
		if err := audit.RequiredSecurityEventWriteTx(ctx, s.SecurityEventWriter, tx, event); err != nil {
			recordAuthAuditWriteFailureFromContext(ctx, event.EventName)
			return otpProblem("auth.audit_unavailable", 0, err)
		}
		var currentStatus string
		if err := tx.QueryRow(ctx, `
			SELECT status
			FROM auth_proof_send_decision
			WHERE kratos_flow_ref_hash = $1
			FOR UPDATE
		`, flowHash).Scan(&currentStatus); err != nil {
			if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
				return ErrOTPSendDecisionNotFound
			}
			return err
		}
		if err := ValidateStateTransition(StateMachineProofSendDecision, currentStatus, string(ProofSendStatusProviderUnavailable), StateTransitionGuardData{}); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE auth_proof_send_decision
			SET status = 'provider_unavailable',
			    channel = 'none_denied'
			WHERE kratos_flow_ref_hash = $1
			  AND status = $2
		`, flowHash, currentStatus)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrOTPSendDecisionNotFound
		}
		return nil
	})
}

func (s *PostgresOTPDecisionStore) withOTPDecisionWriteScope(ctx context.Context, event audit.SecurityEvent, action string, fn func(context.Context, db.Tx) error) error {
	const actorID = "service:auth-otp-decision-store"
	if event.TenantID != "" {
		return db.WithTenant(ctx, s.DB, db.TenantContext{
			TenantID:  event.TenantID,
			RequestID: event.RequestID,
			ActorID:   actorID,
		}, fn)
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    action,
		RequestID: event.RequestID,
		ActorID:   actorID,
	}, fn)
}

func (s *PostgresOTPDecisionStore) RecordOTPVerifiedHandoff(ctx context.Context, handoff OTPVerifiedHandoff, event audit.SecurityEvent) error {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return ErrOTPDecisionStoreUnavailable
	}
	if err := validateOTPVerifiedHandoff(handoff); err != nil {
		return err
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.otp.verified_handoff.write",
		RequestID: event.RequestID,
		ActorID:   "service:auth-otp-decision-store",
	}, func(ctx context.Context, tx db.Tx) error {
		if err := audit.RequiredSecurityEventWriteTx(ctx, s.SecurityEventWriter, tx, event); err != nil {
			recordAuthAuditWriteFailureFromContext(ctx, event.EventName)
			return otpProblem("auth.audit_unavailable", 0, err)
		}
		var currentStatus string
		if err := tx.QueryRow(ctx, `
			SELECT status
			FROM auth_proof_send_decision
			WHERE kratos_flow_ref_hash = $1
			  AND (
			    actor_id = $2::uuid
			    OR (
			      actor_id IS NULL
			      AND register_if_missing = TRUE
			      AND purpose = 'login'
			      AND client_surface IN ('customer_app', 'customer_web')
			    )
			  )
			  AND (
			    ($3::uuid IS NULL AND tenant_id IS NULL)
			    OR tenant_id = $3::uuid
			  )
			FOR UPDATE
		`, handoff.ProofFlowRefHash, handoff.ActorID, sql.NullString{String: handoff.TenantID, Valid: handoff.TenantID != ""}).Scan(&currentStatus); err != nil {
			if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
				return ErrOTPSendDecisionNotFound
			}
			return err
		}
		if currentStatus == string(ProofSendStatusFlowCompleted) {
			tag, err := tx.Exec(ctx, `
				UPDATE auth_otp_verified_handoff
				SET session_id = $4,
				    assurance_level = $6,
				    risk_level = $7,
				    verified_at = $8,
				    expires_at = $9
				WHERE proof_flow_ref_hash = $1
				  AND purpose = $2
				  AND actor_id = $3::uuid
				  AND device_binding_id = $5::uuid
				  AND verify_idempotency_key_hash = $11
				  AND (
				    ($10::uuid IS NULL AND tenant_id IS NULL)
				    OR tenant_id = $10::uuid
				  )
			`,
				handoff.ProofFlowRefHash,
				string(handoff.Purpose),
				handoff.ActorID,
				handoff.SessionID,
				handoff.DeviceBindingID,
				string(handoff.AssuranceLevel),
				handoff.RiskLevel,
				handoff.VerifiedAt,
				handoff.ExpiresAt,
				sql.NullString{String: handoff.TenantID, Valid: handoff.TenantID != ""},
				handoff.IdempotencyKeyHash,
			)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrOTPSendDecisionNotFound
			}
			return nil
		}
		if err := ValidateStateTransition(StateMachineProofSendDecision, currentStatus, string(ProofSendStatusFlowCompleted), StateTransitionGuardData{}); err != nil {
			return err
		}
		var proofSendDecisionID string
		err := tx.QueryRow(ctx, `
			WITH completed AS (
				UPDATE auth_proof_send_decision
				SET status = 'flow_completed',
				    actor_id = COALESCE(actor_id, $3::uuid)
				WHERE kratos_flow_ref_hash = $1
				  AND status = $12
				  AND (
				    actor_id = $3::uuid
				    OR (
				      actor_id IS NULL
				      AND register_if_missing = TRUE
				      AND purpose = 'login'
				      AND client_surface IN ('customer_app', 'customer_web')
				    )
				  )
				  AND (
				    ($11::uuid IS NULL AND tenant_id IS NULL)
				    OR tenant_id = $11::uuid
				  )
				RETURNING id
			)
			INSERT INTO auth_otp_verified_handoff (
				proof_flow_ref_hash,
				proof_send_decision_id,
				tenant_id,
				purpose,
				actor_id,
				actor_type,
				session_id,
				device_binding_id,
				assurance_level,
				risk_level,
				verify_idempotency_key_hash,
				verified_at,
				expires_at
			)
			SELECT
				$1,
				completed.id,
				$11::uuid,
				$2,
				$3::uuid,
				$4,
				$5,
				$6::uuid,
				$7,
				$8,
				$13,
				$9,
				$10
			FROM completed
			RETURNING proof_send_decision_id::text
		`,
			handoff.ProofFlowRefHash,
			string(handoff.Purpose),
			handoff.ActorID,
			string(handoff.ActorType),
			handoff.SessionID,
			handoff.DeviceBindingID,
			string(handoff.AssuranceLevel),
			handoff.RiskLevel,
			handoff.VerifiedAt,
			handoff.ExpiresAt,
			sql.NullString{String: handoff.TenantID, Valid: handoff.TenantID != ""},
			currentStatus,
			handoff.IdempotencyKeyHash,
		).Scan(&proofSendDecisionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrOTPSendDecisionNotFound
		}
		return err
	})
}

func nullableBytes(value []byte) []byte {
	if len(value) == 0 {
		return nil
	}
	return value
}

func validateOTPVerifiedHandoff(handoff OTPVerifiedHandoff) error {
	if err := validateRequiredDigest("proof_flow_ref_hash", handoff.ProofFlowRefHash); err != nil {
		return err
	}
	switch handoff.Purpose {
	case ProofPurposeLogin, ProofPurposeStepUp, ProofPurposePhoneChange, ProofPurposeAccountRecovery, ProofPurposeInitialOwnerSignup:
	default:
		return errors.New("OTP verified handoff purpose is invalid")
	}
	if strings.TrimSpace(handoff.ActorID) == "" {
		return errors.New("OTP verified handoff actor is required")
	}
	switch handoff.ActorType {
	case ActorTypeCustomer, ActorTypeTenantMember, ActorTypePlatformMember, ActorTypeService:
	default:
		return errors.New("OTP verified handoff actor type is invalid")
	}
	if !safeZapnaSessionID(handoff.SessionID) {
		return errors.New("OTP verified handoff session reference is invalid")
	}
	if strings.TrimSpace(handoff.DeviceBindingID) == "" {
		return errors.New("OTP verified handoff device binding is required")
	}
	if !assuranceSupported(handoff.AssuranceLevel) {
		return errors.New("OTP verified handoff assurance level is invalid")
	}
	if !validAuthSecurityRiskLevel(handoff.RiskLevel) {
		return errors.New("OTP verified handoff risk level is invalid")
	}
	if !otpIdempotencyReferencePattern.MatchString(handoff.IdempotencyKeyHash) {
		return errors.New("OTP verified handoff idempotency reference is invalid")
	}
	if handoff.VerifiedAt.IsZero() || handoff.ExpiresAt.IsZero() || !handoff.ExpiresAt.After(handoff.VerifiedAt) {
		return errors.New("OTP verified handoff expiry is invalid")
	}
	return nil
}
