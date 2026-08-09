package authstepup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup/stagingproof"
	"github.com/zapna/core/internal/db"
)

type PostgresStepUpChallengeStore struct {
	DB                    db.Beginner
	SecurityEventWriter   audit.SecurityEventTxWriter
	tokenStagingAuthority *stagingproof.Authority
	tokenStagingError     error
}

func NewPostgresStepUpChallengeStore(database db.Beginner, writer audit.SecurityEventTxWriter) *PostgresStepUpChallengeStore {
	authority, err := stagingproof.NewAuthority()
	return &PostgresStepUpChallengeStore{
		DB:                    database,
		SecurityEventWriter:   writer,
		tokenStagingAuthority: authority,
		tokenStagingError:     err,
	}
}

func (s *PostgresStepUpChallengeStore) BindTransactionBoundTokenSigner(signer StepUpTokenSigner) (StepUpTokenSigner, error) {
	if s == nil || s.tokenStagingAuthority == nil || s.tokenStagingError != nil {
		return StepUpTokenSigner{}, ErrStepUpChallengeStoreUnavailable
	}
	signer.transactionProofVerifier = s.tokenStagingAuthority.Verifier()
	signer.transactionProofBound = true
	return signer, nil
}

func (s *PostgresStepUpChallengeStore) RecordStepUpChallengeCreation(ctx context.Context, record StepUpChallengeRecord, event audit.SecurityEvent, completion StepUpChallengeIdempotencyCompletion) error {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return ErrStepUpChallengeStoreUnavailable
	}
	if err := validateStepUpChallengeRecord(record); err != nil {
		return err
	}
	if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusCreated, record.Status, StateTransitionGuardData{}); err != nil {
		return err
	}
	write := func(ctx context.Context, tx db.Tx) error {
		if err := lockActiveStepUpChallenge(ctx, tx, record); err != nil {
			return err
		}
		return RequireStepUpChallengeCreationSecurityEventTx(ctx, s.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
			if err := db.New(tx).CreateAuthStepUpChallenge(ctx, authStepUpChallengeDBParams(record)); err != nil {
				return err
			}
			return completeStepUpChallengeIdempotencyTx(ctx, tx, completion)
		})
	}
	if record.TenantID != "" {
		return db.WithTenant(ctx, s.DB, db.TenantContext{
			TenantID:  record.TenantID,
			RequestID: completion.RequestID,
			ActorID:   "service:auth-step-up-challenge-store",
		}, write)
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.step_up.challenge_created",
		RequestID: completion.RequestID,
		ActorID:   "service:auth-step-up-challenge-store",
	}, write)
}

func (s *PostgresStepUpChallengeStore) RecordStepUpChallengeDenial(ctx context.Context, event audit.SecurityEvent, completion StepUpChallengeIdempotencyCompletion) error {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return ErrStepUpChallengeStoreUnavailable
	}
	write := func(ctx context.Context, tx db.Tx) error {
		return RequireStepUpChallengeCreationSecurityEventTx(ctx, s.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
			return completeStepUpChallengeIdempotencyTx(ctx, tx, completion)
		})
	}
	if tenantID := strings.TrimSpace(completion.TenantID); tenantID != "" && tenantID != db.PlatformTenantID {
		return db.WithTenant(ctx, s.DB, db.TenantContext{
			TenantID:  tenantID,
			RequestID: completion.RequestID,
			ActorID:   "service:auth-step-up-challenge-store",
		}, write)
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.step_up.challenge_denied",
		RequestID: completion.RequestID,
		ActorID:   "service:auth-step-up-challenge-store",
	}, write)
}

func (s *PostgresStepUpChallengeStore) LoadStepUpChallengeForVerify(ctx context.Context, lookup StepUpChallengeVerifyLookup) (StepUpChallengeRecord, error) {
	if s == nil || s.DB == nil {
		return StepUpChallengeRecord{}, ErrStepUpChallengeStoreUnavailable
	}
	if strings.TrimSpace(lookup.ChallengeID) == "" || strings.TrimSpace(lookup.RequestID) == "" || strings.TrimSpace(lookup.ActorID) == "" {
		return StepUpChallengeRecord{}, errors.New("step-up challenge verify lookup context is required")
	}
	var record StepUpChallengeRecord
	read := func(ctx context.Context, tx db.Tx) error {
		var recordTenantID sql.NullString
		var deviceBindingID sql.NullString
		var caseID sql.NullString
		var proofMethod sql.NullString
		var proofVerifiedAt sql.NullTime
		err := tx.QueryRow(ctx, `
			SELECT
			  id::text,
			  action_key,
			  capability,
			  registry_version,
			  tenant_id::text,
			  actor_id::text,
			  session_id,
			  device_binding_id::text,
			  target_type,
			  target_id,
			  target_hash,
			  case_id::text,
			  risk_decision_id::text,
			  challenge_nonce_hash,
			  nonce_version,
			  proof_method,
			  status,
			  created_at,
			  expires_at,
			  proof_verified_at,
			  proof_attempt_count
			FROM auth_step_up_challenge
			WHERE id = $1::uuid
		`, lookup.ChallengeID).Scan(
			&record.ID,
			&record.ActionKey,
			&record.Capability,
			&record.RegistryVersion,
			&recordTenantID,
			&record.ActorID,
			&record.SessionID,
			&deviceBindingID,
			&record.TargetType,
			&record.TargetID,
			&record.TargetHash,
			&caseID,
			&record.RiskDecisionID,
			&record.ChallengeNonceHash,
			&record.NonceVersion,
			&proofMethod,
			&record.Status,
			&record.CreatedAt,
			&record.ExpiresAt,
			&proofVerifiedAt,
			&record.ProofAttemptCount,
		)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return ErrStepUpChallengeNotFound
		}
		if err != nil {
			return err
		}
		record.TenantID = recordTenantID.String
		record.DeviceBindingID = deviceBindingID.String
		record.CaseID = caseID.String
		record.ProofMethod = proofMethod.String
		if proofVerifiedAt.Valid {
			record.ProofVerifiedAt = proofVerifiedAt.Time
		}
		return nil
	}
	if tenantID := strings.TrimSpace(lookup.TenantID); tenantID != "" && tenantID != db.PlatformTenantID {
		err := db.WithTenant(ctx, s.DB, db.TenantContext{
			TenantID:  tenantID,
			RequestID: lookup.RequestID,
			ActorID:   lookup.ActorID,
		}, read)
		return record, err
	}
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "step_up.challenge_verify",
		RequestID: lookup.RequestID,
		ActorID:   lookup.ActorID,
	}, read)
	return record, err
}

func (s *PostgresStepUpChallengeStore) RecordStepUpTokenIssue(ctx context.Context, issue StepUpTokenIssueRecord, event audit.SecurityEvent, finalizer StepUpTokenIssueFinalizer) (SignedStepUpToken, error) {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return SignedStepUpToken{}, ErrStepUpChallengeStoreUnavailable
	}
	if err := validateStepUpTokenIssueRecord(issue); err != nil {
		return SignedStepUpToken{}, err
	}
	if finalizer == nil {
		return SignedStepUpToken{}, ErrStepUpChallengeStoreUnavailable
	}
	var committed SignedStepUpToken
	write := func(ctx context.Context, tx db.Tx) error {
		return RequireTokenIssuanceSecurityEventTx(ctx, s.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
			var createdAt time.Time
			var expiresAt time.Time
			var challengeNonceHash string
			if err := tx.QueryRow(ctx, `
				SELECT created_at, expires_at, challenge_nonce_hash
				FROM auth_step_up_challenge
				WHERE id = $1::uuid
				FOR UPDATE
			`, issue.ChallengeID).Scan(&createdAt, &expiresAt, &challengeNonceHash); err != nil {
				if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
					return ErrStepUpChallengeNotFound
				}
				return err
			}
			if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusProofPending, ChallengeStatusProofVerified, StateTransitionGuardData{
				ChallengeCreatedAt: createdAt,
				ChallengeExpiresAt: expiresAt,
				ProofVerifiedAt:    issue.ProofVerifiedAt,
				NonceMatches:       challengeNonceHash == issue.ChallengeNonceHash,
			}); err != nil {
				return err
			}
			tag, err := tx.Exec(ctx, `
				UPDATE auth_step_up_challenge
				SET status = 'proof_verified',
				    proof_verified_at = $2,
				    proof_attempt_count = proof_attempt_count + 1
				WHERE id = $1::uuid
				  AND status = 'proof_pending'
				  AND proof_attempt_count < 5
				  AND expires_at > $3
			`, issue.ChallengeID, issue.ProofVerifiedAt, issue.IssuedAt)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrStepUpChallengeNotFound
			}
			if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusProofVerified, ChallengeStatusTokenIssued, StateTransitionGuardData{AuditWritten: true}); err != nil {
				return err
			}
			tag, err = tx.Exec(ctx, `
				UPDATE auth_step_up_challenge
				SET status = 'token_issued'
				WHERE id = $1::uuid
				  AND status = 'proof_verified'
				  AND expires_at > $2
			`, issue.ChallengeID, issue.IssuedAt)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrStepUpChallengeNotFound
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO auth_step_up_token (
				  jti_hash,
				  challenge_id,
				  action_key,
				  capability,
				  registry_version,
				  session_id,
				  device_binding_id,
				  tenant_id,
				  target_hash,
				  challenge_nonce_hash,
				  status,
				  issued_at,
				  expires_at,
				  consumed_at,
				  consuming_request_id
				)
				VALUES (
				  $1,
				  $2::uuid,
				  $3,
				  $4,
				  $5,
				  $6,
				  $7::uuid,
				  $8::uuid,
				  $9,
				  $10,
				  $11,
				  $12,
				  $13,
				  NULL,
				  NULL
				)
			`, issue.JTIHash, issue.ChallengeID, issue.ActionKey, issue.Capability, issue.RegistryVersion, nullableText(issue.SessionID), nullableUUIDAny(issue.DeviceBindingID), nullableUUIDAny(issue.TenantID), issue.TargetHash, issue.ChallengeNonceHash, issue.Status, issue.IssuedAt, issue.ExpiresAt); err != nil {
				return err
			}
			if s.tokenStagingAuthority == nil || s.tokenStagingError != nil {
				return ErrStepUpChallengeStoreUnavailable
			}
			sealed, err := s.tokenStagingAuthority.Issue(stepUpTokenStagingPayload(issue))
			if err != nil {
				return ErrStepUpChallengeStoreUnavailable
			}
			signed, completion, err := finalizer(ctx, stepUpTokenRowStagingProof{sealed: sealed})
			if err != nil {
				return err
			}
			if strings.TrimSpace(signed.Compact) == "" ||
				completion.TenantID != issue.TenantID ||
				completion.RequestID != issue.RequestID ||
				completion.ActorID != issue.ActorID ||
				completion.Scope != DefaultStepUpProofVerifyIdempotencyScope ||
				strings.TrimSpace(completion.Key) == "" ||
				completion.Status != http.StatusOK ||
				len(completion.Body) == 0 {
				return ErrStepUpChallengeStoreUnavailable
			}
			committed = signed
			return completeStepUpChallengeIdempotencyTx(ctx, tx, completion)
		})
	}
	if err := s.withStepUpTokenTenant(ctx, issue.TenantID, issue.RequestID, "auth.step_up.proof_verified", write); err != nil {
		return SignedStepUpToken{}, err
	}
	return committed, nil
}

func (s *PostgresStepUpChallengeStore) RecordStepUpProofVerifyDenial(ctx context.Context, tenantID string, challengeID string, event audit.SecurityEvent, completion StepUpChallengeIdempotencyCompletion) error {
	if s == nil || s.DB == nil || s.SecurityEventWriter == nil {
		return ErrStepUpChallengeStoreUnavailable
	}
	write := func(ctx context.Context, tx db.Tx) error {
		return RequireTokenIssuanceSecurityEventTx(ctx, s.SecurityEventWriter, tx, event, func(ctx context.Context, tx db.Tx) error {
			if strings.TrimSpace(challengeID) != "" {
				var currentStatus string
				var proofAttemptCount int
				err := tx.QueryRow(ctx, `
					SELECT status, proof_attempt_count
					FROM auth_step_up_challenge
					WHERE id = $1::uuid
					FOR UPDATE
				`, challengeID).Scan(&currentStatus, &proofAttemptCount)
				if err != nil && !errors.Is(err, pgx.ErrNoRows) && !errors.Is(err, sql.ErrNoRows) {
					return err
				}
				if err == nil && currentStatus == ChallengeStatusProofPending && proofAttemptCount < 5 && proofAttemptCount+1 >= 5 {
					if err := ValidateStateTransition(StateMachineStepUpChallengeToken, currentStatus, ChallengeStatusDenied, StateTransitionGuardData{}); err != nil {
						return err
					}
				}
				if _, err := tx.Exec(ctx, `
					UPDATE auth_step_up_challenge
					SET proof_attempt_count = LEAST(proof_attempt_count + 1, 5),
					    status = CASE
					      WHEN proof_attempt_count + 1 >= 5 THEN 'denied'
					      ELSE status
					    END
					WHERE id = $1::uuid
					  AND status = 'proof_pending'
					  AND proof_attempt_count < 5
				`, challengeID); err != nil {
					return err
				}
			}
			return completeStepUpChallengeIdempotencyTx(ctx, tx, completion)
		})
	}
	return s.withStepUpTokenTenant(ctx, firstNonEmpty(tenantID, completion.TenantID), completion.RequestID, "step_up.proof_denied", write)
}

func (s *PostgresStepUpChallengeStore) LoadOTPVerifiedHandoffProof(ctx context.Context, proofFlowRefHash []byte) (OTPVerifiedHandoffProofRecord, error) {
	if s == nil || s.DB == nil {
		return OTPVerifiedHandoffProofRecord{}, ErrStepUpChallengeStoreUnavailable
	}
	if err := validateRequiredDigest("proof_flow_ref_hash", proofFlowRefHash); err != nil {
		return OTPVerifiedHandoffProofRecord{}, err
	}
	var record OTPVerifiedHandoffProofRecord
	err := db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "step_up_proof_handoff_read",
		RequestID: "step-up-proof-handoff-read",
		ActorID:   "service:auth-step-up-token-store",
	}, func(ctx context.Context, tx db.Tx) error {
		var tenantID sql.NullString
		err := tx.QueryRow(ctx, `
			SELECT proof_flow_ref_hash,
			       tenant_id::text,
			       purpose,
			       actor_id::text,
			       actor_type,
			       session_id,
			       device_binding_id::text,
			       assurance_level,
			       risk_level,
			       verified_at,
			       expires_at
			FROM auth_otp_verified_handoff
			WHERE proof_flow_ref_hash = $1
		`, proofFlowRefHash).Scan(
			&record.ProofFlowRefHash,
			&tenantID,
			&record.Purpose,
			&record.ActorID,
			&record.ActorType,
			&record.SessionID,
			&record.DeviceBindingID,
			&record.AssuranceLevel,
			&record.RiskLevel,
			&record.VerifiedAt,
			&record.ExpiresAt,
		)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return ErrOTPVerifiedHandoffNotFound
		}
		record.TenantID = tenantID.String
		return err
	})
	if err != nil {
		return OTPVerifiedHandoffProofRecord{}, err
	}
	return record, nil
}

func (s *PostgresStepUpChallengeStore) withStepUpTokenTenant(ctx context.Context, tenantID string, requestID string, action string, run func(context.Context, db.Tx) error) error {
	if tenantID := strings.TrimSpace(tenantID); tenantID != "" && tenantID != db.PlatformTenantID {
		return db.WithTenant(ctx, s.DB, db.TenantContext{
			TenantID:  tenantID,
			RequestID: requestID,
			ActorID:   "service:auth-step-up-token-store",
		}, run)
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    action,
		RequestID: requestID,
		ActorID:   "service:auth-step-up-token-store",
	}, run)
}

func lockActiveStepUpChallenge(ctx context.Context, tx db.Tx, record StepUpChallengeRecord) error {
	if _, err := tx.Exec(ctx, `
		SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))
	`, record.SessionID, activeChallengeLockKey(record)); err != nil {
		return err
	}
	for _, status := range []string{ChallengeStatusCreated, ChallengeStatusProofPending, ChallengeStatusProofVerified, ChallengeStatusTokenIssued} {
		if err := ValidateStateTransition(StateMachineStepUpChallengeToken, status, ChallengeStatusExpired, StateTransitionGuardData{}); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE auth_step_up_challenge
		SET status = 'expired'
		WHERE session_id = $1
		  AND action_key = $2
		  AND target_hash = $3
		  AND status IN ('created', 'proof_pending', 'proof_verified', 'token_issued')
		  AND expires_at <= $4
	`, record.SessionID, record.ActionKey, record.TargetHash, record.CreatedAt); err != nil {
		return err
	}
	var existingID string
	err := tx.QueryRow(ctx, `
		SELECT id::text
		FROM auth_step_up_challenge
		WHERE session_id = $1
		  AND action_key = $2
		  AND target_hash = $3
		  AND status IN ('created', 'proof_pending', 'proof_verified', 'token_issued')
		  AND expires_at > $4
		ORDER BY created_at DESC
		LIMIT 1
		FOR UPDATE
	`, record.SessionID, record.ActionKey, record.TargetHash, record.CreatedAt).Scan(&existingID)
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrActiveStepUpChallengeExists
}

func activeChallengeLockKey(record StepUpChallengeRecord) string {
	return fmt.Sprintf("%d:%s:%s", len(record.ActionKey), record.ActionKey, record.TargetHash)
}

func completeStepUpChallengeIdempotencyTx(ctx context.Context, tx db.Tx, completion StepUpChallengeIdempotencyCompletion) error {
	bodyJSON := strings.TrimSpace(string(completion.Body))
	if bodyJSON == "" {
		bodyJSON = "null"
	}
	tag, err := tx.Exec(ctx, `
		UPDATE idempotency_record
		SET state = 'completed',
		    response_status = $4,
		    response_body = $5::jsonb,
		    updated_at = now()
		WHERE tenant_id = $1::uuid
		  AND scope = $2
		  AND key = $3
		  AND state = 'in_progress'
	`, nullableUUIDForIdempotency(completion.TenantID), completion.Scope, completion.Key, completion.Status, bodyJSON)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return idempotencyRecordMissingError()
	}
	return nil
}

func authStepUpChallengeDBParams(record StepUpChallengeRecord) db.CreateAuthStepUpChallengeParams {
	return db.CreateAuthStepUpChallengeParams{
		ID:                 record.ID,
		ActionKey:          record.ActionKey,
		Capability:         record.Capability,
		RegistryVersion:    stepUpChallengeInt32(record.RegistryVersion),
		TenantID:           nullableSQLNullString(record.TenantID),
		ActorID:            record.ActorID,
		SessionID:          record.SessionID,
		DeviceBindingID:    nullableSQLNullString(record.DeviceBindingID),
		TargetType:         record.TargetType,
		TargetID:           record.TargetID,
		TargetHash:         record.TargetHash,
		CaseID:             nullableSQLNullString(record.CaseID),
		RiskDecisionID:     record.RiskDecisionID,
		ChallengeNonceHash: record.ChallengeNonceHash,
		NonceVersion:       record.NonceVersion,
		ProofMethod:        nullableSQLNullString(record.ProofMethod),
		Status:             record.Status,
		CreatedAt:          record.CreatedAt,
		ExpiresAt:          record.ExpiresAt,
		ProofVerifiedAt:    sql.NullTime{Time: record.ProofVerifiedAt, Valid: !record.ProofVerifiedAt.IsZero()},
		ProofAttemptCount:  stepUpChallengeInt32(record.ProofAttemptCount),
	}
}

func validateStepUpChallengeRecord(record StepUpChallengeRecord) error {
	for field, value := range map[string]string{
		"id":                   record.ID,
		"action_key":           record.ActionKey,
		"capability":           record.Capability,
		"actor_id":             record.ActorID,
		"session_id":           record.SessionID,
		"target_type":          record.TargetType,
		"target_id":            record.TargetID,
		"target_hash":          record.TargetHash,
		"risk_decision_id":     record.RiskDecisionID,
		"challenge_nonce_hash": record.ChallengeNonceHash,
		"nonce_version":        record.NonceVersion,
		"status":               record.Status,
	} {
		if strings.TrimSpace(value) == "" {
			return errors.New("step-up challenge " + field + " is required")
		}
	}
	if record.CreatedAt.IsZero() || record.ExpiresAt.IsZero() || !record.ExpiresAt.After(record.CreatedAt) {
		return errors.New("step-up challenge expiry is invalid")
	}
	if record.RegistryVersion < 1 {
		return errors.New("step-up challenge registry version is invalid")
	}
	if record.RegistryVersion > maxStepUpChallengeInt32 {
		return errors.New("step-up challenge registry version is out of range")
	}
	if record.ProofAttemptCount < 0 {
		return errors.New("step-up challenge proof attempt count is invalid")
	}
	if record.ProofAttemptCount > maxStepUpChallengeInt32 {
		return errors.New("step-up challenge proof attempt count is out of range")
	}
	if err := ValidateStateTransition(StateMachineStepUpChallengeToken, ChallengeStatusCreated, record.Status, StateTransitionGuardData{}); err != nil {
		return err
	}
	return nil
}

const maxStepUpChallengeInt32 = int(^uint32(0) >> 1)

func stepUpChallengeInt32(value int) int32 {
	return int32(value) // #nosec G115 -- validateStepUpChallengeRecord bounds this value before DB params are built.
}

func validateStepUpTokenIssueRecord(record StepUpTokenIssueRecord) error {
	if len(record.JTIHash) != 32 {
		return errors.New("step-up token jti hash is required")
	}
	for field, value := range map[string]string{
		"challenge_id":         record.ChallengeID,
		"action_key":           record.ActionKey,
		"capability":           record.Capability,
		"session_id":           record.SessionID,
		"device_binding_id":    record.DeviceBindingID,
		"target_hash":          record.TargetHash,
		"challenge_nonce_hash": record.ChallengeNonceHash,
		"status":               record.Status,
	} {
		if strings.TrimSpace(value) == "" {
			return errors.New("step-up token " + field + " is required")
		}
	}
	if record.RegistryVersion < 1 {
		return errors.New("step-up token registry version is invalid")
	}
	if record.Status != StepUpTokenStatusIssued {
		return errors.New("step-up token status is invalid for issue")
	}
	if record.IssuedAt.IsZero() || record.ExpiresAt.IsZero() || !record.ExpiresAt.After(record.IssuedAt) {
		return errors.New("step-up token expiry is invalid")
	}
	if record.ProofVerifiedAt.IsZero() || record.ProofVerifiedAt.After(record.IssuedAt) {
		return errors.New("step-up token proof timestamp is invalid")
	}
	return nil
}

func nullableSQLNullString(value string) sql.NullString {
	return sql.NullString{String: strings.TrimSpace(value), Valid: strings.TrimSpace(value) != ""}
}

func nullableText(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func nullableUUIDAny(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func nullableUUIDForIdempotency(value string) any {
	if strings.TrimSpace(value) == "" {
		return db.PlatformTenantID
	}
	return strings.TrimSpace(value)
}

func idempotencyRecordMissingError() error {
	return errors.New("step-up challenge idempotency record missing")
}
