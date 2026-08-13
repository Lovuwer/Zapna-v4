package owneronboarding

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
)

type PostgresStore struct {
	db             any
	securityWriter audit.SecurityEventTxWriter
}

func NewPostgresStore(beginner any) *PostgresStore {
	store := &PostgresStore{db: beginner}
	if database, ok := beginner.(db.Beginner); ok {
		store.securityWriter = audit.NewPostgresWriter(database)
	}
	return store
}

func (s *PostgresStore) CreatePending(ctx context.Context, invitation Invitation) error {
	if s == nil || s.db == nil {
		return errors.New("owner onboarding store unavailable")
	}
	err := db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    ProvisionAction,
		RequestID: invitation.RequestID,
		ActorID:   ProvisionerActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO public.initial_owner_invitation (
				invitation_id,
				supermarket_ref,
				store_name,
				owner_phone_hmac,
				invitation_digest,
				state,
				version,
				created_by_actor_id,
				created_request_id,
				created_at,
				expires_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		`,
			invitation.ID,
			invitation.SupermarketRef,
			invitation.StoreName,
			invitation.PhoneHMAC[:],
			invitation.InvitationDigest[:],
			invitation.State,
			invitation.Version,
			invitation.CreatedByActorID,
			invitation.RequestID,
			invitation.CreatedAt,
			invitation.ExpiresAt,
		)
		return err
	})
	if isUniqueViolation(err) {
		return ErrInviteAlreadyExists
	}
	return err
}

func (s *PostgresStore) GetStatus(
	ctx context.Context,
	invitationID uuid.UUID,
	requestID string,
) (InvitationStatus, error) {
	if s == nil || s.db == nil || invitationID == uuid.Nil || !safeOperatorReference(requestID) {
		return InvitationStatus{}, ErrInvalidProvisioning
	}
	var (
		status    InvitationStatus
		phoneHMAC []byte
	)
	err := db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    ProvisionAction,
		RequestID: requestID,
		ActorID:   ProvisionerActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				invitation.invitation_id::text,
				invitation.owner_phone_hmac,
				CASE
					WHEN bootstrap.signup_attempt_id IS NULL
						THEN invitation.state
					ELSE bootstrap.state
				END,
				invitation.version,
				invitation.expires_at
			FROM public.initial_owner_invitation AS invitation
			LEFT JOIN public.initial_owner_bootstrap AS bootstrap
			  ON bootstrap.invitation_id = invitation.invitation_id
			WHERE invitation.invitation_id = $1
		`, invitationID).Scan(
			&status.InvitationID,
			&phoneHMAC,
			&status.State,
			&status.Version,
			&status.ExpiresAt,
		)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return InvitationStatus{}, ErrInviteNotFound
	}
	if err != nil {
		return InvitationStatus{}, err
	}
	if len(phoneHMAC) != 32 {
		return InvitationStatus{}, errors.New("invalid stored owner phone binding")
	}
	status.PhoneBindingRef = hex.EncodeToString(phoneHMAC)
	status.ExpiresAt = status.ExpiresAt.UTC()
	return status, nil
}

func (s *PostgresStore) PrepareSignupAttempt(
	ctx context.Context,
	request PrepareSignupAttemptRequest,
) (SignupAttempt, error) {
	if s == nil || s.db == nil ||
		request.Attempt.ID == uuid.Nil ||
		request.ExpectedInviteState != InviteStatePending ||
		!safeOperatorReference(request.RequestID) {
		return SignupAttempt{}, ErrInvalidSignupStart
	}
	attempt := request.Attempt
	err := db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupStartAction,
		RequestID: request.RequestID,
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var inviteExpiresAt time.Time
		// Keep the invitation immutable to the runtime role. PostgreSQL row
		// locks require UPDATE privilege, so the append-only signup-attempt
		// uniqueness constraint serializes concurrent starts instead.
		if err := tx.QueryRow(ctx, `
			SELECT invitation_id, expires_at
			FROM public.initial_owner_invitation
			WHERE invitation_digest = $1
			  AND owner_phone_hmac = $2
			  AND state = $3
			  AND expires_at > $4
			  AND NOT EXISTS (
				SELECT 1
				FROM public.initial_owner_bootstrap AS bootstrap
				WHERE bootstrap.invitation_id =
				  initial_owner_invitation.invitation_id
			  )
		`,
			request.InvitationDigest[:],
			request.Attempt.PhoneHMAC[:],
			request.ExpectedInviteState,
			request.Attempt.CreatedAt,
		).Scan(&attempt.InvitationID, &inviteExpiresAt); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInviteUnavailable
			}
			return err
		}
		if !inviteExpiresAt.After(attempt.CreatedAt) {
			return ErrInviteUnavailable
		}
		if attempt.ExpiresAt.After(inviteExpiresAt) {
			attempt.ExpiresAt = inviteExpiresAt.UTC()
		}
		result, err := tx.Exec(ctx, `
			INSERT INTO public.initial_owner_signup_attempt (
				signup_attempt_id,
				invitation_id,
				owner_phone_hmac,
				idempotency_key_hash,
				state,
				version,
				created_request_id,
				created_at,
				expires_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT DO NOTHING
		`,
			attempt.ID,
			attempt.InvitationID,
			attempt.PhoneHMAC[:],
			attempt.IdempotencyKeyHash[:],
			attempt.State,
			attempt.Version,
			request.RequestID,
			attempt.CreatedAt,
			attempt.ExpiresAt,
		)
		if err != nil {
			return err
		}
		if result.RowsAffected() == 1 {
			return nil
		}
		var (
			storedPhone        []byte
			storedIdempotency  []byte
			storedProof        []byte
			storedOTPExpiresAt *time.Time
			storedDigest       []byte
		)
		replayErr := tx.QueryRow(ctx, `
			SELECT
				attempt.signup_attempt_id,
				attempt.invitation_id,
				attempt.owner_phone_hmac,
				attempt.idempotency_key_hash,
				otp_start.proof_flow_ref_hash,
				CASE
					WHEN otp_start.signup_attempt_id IS NULL THEN $2
					ELSE $3
				END,
				CASE
					WHEN otp_start.signup_attempt_id IS NULL THEN 1
					ELSE 2
				END,
				attempt.created_at,
				attempt.expires_at,
				otp_start.otp_expires_at,
				invite.invitation_digest
			FROM public.initial_owner_signup_attempt AS attempt
			JOIN public.initial_owner_invitation AS invite
			  ON invite.invitation_id = attempt.invitation_id
			LEFT JOIN public.initial_owner_signup_otp_start AS otp_start
			  ON otp_start.signup_attempt_id = attempt.signup_attempt_id
			WHERE attempt.idempotency_key_hash = $1
			  AND attempt.expires_at > $4
			  AND NOT EXISTS (
				SELECT 1
				FROM public.initial_owner_bootstrap AS bootstrap
				WHERE bootstrap.signup_attempt_id = attempt.signup_attempt_id
			  )
		`,
			request.Attempt.IdempotencyKeyHash[:],
			SignupStatePrepared,
			SignupStateOTPSent,
			request.Attempt.CreatedAt,
		).Scan(
			&attempt.ID,
			&attempt.InvitationID,
			&storedPhone,
			&storedIdempotency,
			&storedProof,
			&attempt.State,
			&attempt.Version,
			&attempt.CreatedAt,
			&attempt.ExpiresAt,
			&storedOTPExpiresAt,
			&storedDigest,
		)
		if errors.Is(replayErr, pgx.ErrNoRows) {
			replayErr = tx.QueryRow(ctx, `
				WITH eligible AS (
					SELECT
						attempt.signup_attempt_id,
						attempt.idempotency_key_hash AS prior_idempotency_key_hash,
						otp_start.proof_flow_ref_hash AS prior_proof_flow_ref_hash,
						otp_start.otp_expires_at AS prior_otp_expires_at,
						LEAST(
							invite.expires_at,
							statement_timestamp() + INTERVAL '5 minutes'
						) AS recovered_expires_at
					FROM public.initial_owner_signup_attempt AS attempt
					JOIN public.initial_owner_invitation AS invite
					  ON invite.invitation_id = attempt.invitation_id
					LEFT JOIN public.initial_owner_signup_otp_start AS otp_start
					  ON otp_start.signup_attempt_id =
					    attempt.signup_attempt_id
					WHERE invite.invitation_digest = $1
					  AND invite.owner_phone_hmac = $2
					  AND invite.state = $3
					  AND invite.expires_at > statement_timestamp()
					  AND attempt.expires_at <= statement_timestamp()
					  AND attempt.idempotency_key_hash <> $4
					  AND (
						otp_start.signup_attempt_id IS NULL
						OR otp_start.otp_expires_at <= statement_timestamp()
					  )
					  AND NOT EXISTS (
						SELECT 1
						FROM public.initial_owner_signup_otp_verified AS verified
						WHERE verified.signup_attempt_id =
						  attempt.signup_attempt_id
					  )
					  AND NOT EXISTS (
						SELECT 1
						FROM public.initial_owner_bootstrap AS bootstrap
						WHERE bootstrap.signup_attempt_id =
						  attempt.signup_attempt_id
					  )
					FOR UPDATE OF attempt
				),
				rearmed AS (
					UPDATE public.initial_owner_signup_attempt AS attempt
					SET idempotency_key_hash = $4,
					    created_request_id = $5,
					    created_at = statement_timestamp(),
					    expires_at = eligible.recovered_expires_at
					FROM eligible
					WHERE attempt.signup_attempt_id =
					  eligible.signup_attempt_id
					RETURNING
						attempt.signup_attempt_id,
						attempt.invitation_id,
						attempt.owner_phone_hmac,
						attempt.idempotency_key_hash,
						attempt.state,
						attempt.version,
						attempt.created_at,
						attempt.expires_at,
						eligible.prior_idempotency_key_hash,
						eligible.prior_proof_flow_ref_hash,
						eligible.prior_otp_expires_at
				),
				recovery_receipt AS (
					INSERT INTO public.initial_owner_signup_otp_recovery (
						recovery_id,
						signup_attempt_id,
						prior_idempotency_key_hash,
						new_idempotency_key_hash,
						request_id,
						reason,
						recovered_at,
						prior_proof_flow_ref_hash,
						prior_otp_expires_at
					)
					SELECT
						gen_random_uuid(),
						rearmed.signup_attempt_id,
						rearmed.prior_idempotency_key_hash,
						rearmed.idempotency_key_hash,
						$5,
						CASE
							WHEN rearmed.prior_proof_flow_ref_hash IS NULL
								THEN 'expired_unstarted_dispatch'
							ELSE 'expired_sent_challenge'
						END,
						statement_timestamp(),
						rearmed.prior_proof_flow_ref_hash,
						rearmed.prior_otp_expires_at
					FROM rearmed
					ON CONFLICT (signup_attempt_id, reason) DO NOTHING
					RETURNING signup_attempt_id
				)
				SELECT
					rearmed.signup_attempt_id,
					rearmed.invitation_id,
					rearmed.owner_phone_hmac,
					rearmed.idempotency_key_hash,
					NULL::bytea,
					rearmed.state,
					rearmed.version,
					rearmed.created_at,
					rearmed.expires_at,
					NULL::timestamptz,
					invite.invitation_digest
				FROM rearmed
				JOIN recovery_receipt
				  ON recovery_receipt.signup_attempt_id =
				    rearmed.signup_attempt_id
				JOIN public.initial_owner_invitation AS invite
				  ON invite.invitation_id = rearmed.invitation_id
			`,
				request.InvitationDigest[:],
				request.Attempt.PhoneHMAC[:],
				request.ExpectedInviteState,
				request.Attempt.IdempotencyKeyHash[:],
				request.RequestID,
			).Scan(
				&attempt.ID,
				&attempt.InvitationID,
				&storedPhone,
				&storedIdempotency,
				&storedProof,
				&attempt.State,
				&attempt.Version,
				&attempt.CreatedAt,
				&attempt.ExpiresAt,
				&storedOTPExpiresAt,
				&storedDigest,
			)
		}
		if replayErr != nil {
			if errors.Is(replayErr, pgx.ErrNoRows) {
				return ErrInviteUnavailable
			}
			return replayErr
		}
		if len(storedPhone) != 32 ||
			len(storedIdempotency) != 32 ||
			len(storedDigest) != 32 ||
			!equalDigest(storedPhone, request.Attempt.PhoneHMAC[:]) ||
			!equalDigest(storedIdempotency, request.Attempt.IdempotencyKeyHash[:]) ||
			!equalDigest(storedDigest, request.InvitationDigest[:]) {
			return ErrInviteUnavailable
		}
		copy(attempt.PhoneHMAC[:], storedPhone)
		copy(attempt.IdempotencyKeyHash[:], storedIdempotency)
		if len(storedProof) == sha256.Size {
			copy(attempt.ProofFlowHash[:], storedProof)
		}
		if storedOTPExpiresAt != nil {
			attempt.OTPExpiresAt = storedOTPExpiresAt.UTC()
		}
		return nil
	})
	if err != nil {
		return SignupAttempt{}, err
	}
	return attempt, nil
}

func (s *PostgresStore) MarkSignupOTPSent(
	ctx context.Context,
	request MarkSignupOTPSentRequest,
) error {
	if s == nil || s.db == nil ||
		request.AttemptID == uuid.Nil ||
		request.ExpectedVersion < 1 ||
		request.ProofFlowHash == ([32]byte{}) ||
		request.OTPExpiresAt.IsZero() ||
		!safeOperatorReference(request.RequestID) {
		return ErrInvalidSignupStart
	}
	return db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupStartAction,
		RequestID: request.RequestID,
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var insertedID uuid.UUID
		err := tx.QueryRow(ctx, `
			INSERT INTO public.initial_owner_signup_otp_start (
				signup_attempt_id,
				proof_flow_ref_hash,
				recorded_request_id,
				recorded_at,
				otp_expires_at
			)
			SELECT
				attempt.signup_attempt_id,
				$2,
				$3,
				statement_timestamp(),
				$4
			FROM public.initial_owner_signup_attempt AS attempt
			JOIN public.auth_proof_send_decision AS decision
			  ON decision.kratos_flow_ref_hash = $2
			 AND decision.phone_hmac = attempt.owner_phone_hmac
			 AND decision.purpose = $5
			 AND decision.status = $6
			 AND decision.expires_at >= $4
			WHERE attempt.signup_attempt_id = $1
			  AND attempt.state = $7
			  AND attempt.version = $8
			  AND attempt.expires_at >= $4
			  AND $4 > statement_timestamp()
			ON CONFLICT (signup_attempt_id) DO UPDATE
			SET proof_flow_ref_hash = EXCLUDED.proof_flow_ref_hash,
			    recorded_request_id = EXCLUDED.recorded_request_id,
			    recorded_at = EXCLUDED.recorded_at,
			    otp_expires_at = EXCLUDED.otp_expires_at
			WHERE initial_owner_signup_otp_start.otp_expires_at <=
			      statement_timestamp()
			  AND EXISTS (
				SELECT 1
				FROM public.initial_owner_signup_attempt AS recovered_attempt
				JOIN public.initial_owner_signup_otp_recovery AS recovery
				  ON recovery.signup_attempt_id =
				    recovered_attempt.signup_attempt_id
				 AND recovery.new_idempotency_key_hash =
				    recovered_attempt.idempotency_key_hash
				 AND recovery.reason = 'expired_sent_challenge'
				WHERE recovered_attempt.signup_attempt_id =
				  EXCLUDED.signup_attempt_id
			  )
			RETURNING signup_attempt_id
		`,
			request.AttemptID,
			request.ProofFlowHash[:],
			request.RequestID,
			request.OTPExpiresAt.UTC(),
			authstepup.ProofPurposeInitialOwnerSignup,
			authstepup.ProofSendStatusSent,
			SignupStatePrepared,
			request.ExpectedVersion,
		).Scan(&insertedID)
		if err == nil {
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var (
			storedHash      []byte
			storedExpiresAt time.Time
		)
		if err := tx.QueryRow(ctx, `
			SELECT proof_flow_ref_hash, otp_expires_at
			FROM public.initial_owner_signup_otp_start
			WHERE signup_attempt_id = $1
		`, request.AttemptID).Scan(&storedHash, &storedExpiresAt); err != nil {
			return ErrSignupUnavailable
		}
		if len(storedHash) != sha256.Size ||
			!equalDigest(storedHash, request.ProofFlowHash[:]) ||
			!storedExpiresAt.Equal(request.OTPExpiresAt.UTC()) {
			return ErrSignupUnavailable
		}
		return nil
	})
}

func (s *PostgresStore) PrepareSignupOTPVerification(
	ctx context.Context,
	request PrepareSignupOTPVerificationRequest,
) (SignupOTPVerificationClaim, error) {
	if s == nil || s.db == nil ||
		request.Claim.ID == uuid.Nil ||
		request.Claim.SignupAttemptID == uuid.Nil ||
		request.Claim.ProofFlowHash == ([sha256.Size]byte{}) ||
		request.Claim.PhoneHMAC == ([sha256.Size]byte{}) ||
		request.IdempotencyKeyHash == ([sha256.Size]byte{}) ||
		request.ExpectedSignupState != SignupStateOTPSent ||
		!safeOperatorReference(request.RequestID) {
		return SignupOTPVerificationClaim{}, ErrInvalidSignupStart
	}
	claim := request.Claim
	err := db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupCompleteAction,
		RequestID: request.RequestID,
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		if _, err := tx.Exec(ctx,
			`SELECT pg_advisory_xact_lock(hashtextextended($1::text, 130013))`,
			claim.SignupAttemptID,
		); err != nil {
			return err
		}

		var (
			storedPhone     []byte
			storedProof     []byte
			storedInvite    []byte
			authorityValid  bool
			failureReason   *string
			verifiedClaimID *uuid.UUID
		)
		err := tx.QueryRow(ctx, `
			SELECT
				claim.verification_claim_id,
				claim.signup_attempt_id,
				claim.proof_flow_ref_hash,
				claim.owner_phone_hmac,
				claim.created_at,
				claim.expires_at,
				failure.reason_code,
				verified.verification_claim_id,
				invitation.invitation_digest,
				bootstrap.signup_attempt_id IS NOT NULL OR (
					invitation.state = 'pending'
					AND invitation.expires_at > statement_timestamp()
					AND attempt.expires_at > statement_timestamp()
				)
			FROM public.initial_owner_signup_otp_verification_claim AS claim
			JOIN public.initial_owner_signup_attempt AS attempt
			  ON attempt.signup_attempt_id = claim.signup_attempt_id
			JOIN public.initial_owner_invitation AS invitation
			  ON invitation.invitation_id = attempt.invitation_id
			LEFT JOIN public.initial_owner_signup_otp_failure AS failure
			  ON failure.verification_claim_id = claim.verification_claim_id
			LEFT JOIN public.initial_owner_signup_otp_verified AS verified
			  ON verified.verification_claim_id = claim.verification_claim_id
			LEFT JOIN public.initial_owner_bootstrap AS bootstrap
			  ON bootstrap.signup_attempt_id = claim.signup_attempt_id
			WHERE claim.idempotency_key_hash = $1
		`, request.IdempotencyKeyHash[:]).Scan(
			&claim.ID,
			&claim.SignupAttemptID,
			&storedProof,
			&storedPhone,
			&claim.CreatedAt,
			&claim.ExpiresAt,
			&failureReason,
			&verifiedClaimID,
			&storedInvite,
			&authorityValid,
		)
		if err == nil {
			if claim.SignupAttemptID != request.Claim.SignupAttemptID ||
				!equalDigest(storedProof, request.Claim.ProofFlowHash[:]) ||
				!equalDigest(storedPhone, request.Claim.PhoneHMAC[:]) ||
				!equalDigest(storedInvite, request.InvitationDigest[:]) ||
				!authorityValid {
				return ErrInviteUnavailable
			}
			copy(claim.ProofFlowHash[:], storedProof)
			copy(claim.PhoneHMAC[:], storedPhone)
			if failureReason != nil {
				switch *failureReason {
				case "otp_wrong":
					return ErrSignupOTPInvalid
				case "otp_expired":
					return ErrSignupOTPExpired
				default:
					return ErrSignupUnavailable
				}
			}
			claim.AlreadyVerified = verifiedClaimID != nil
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		var (
			authorityExpiresAt time.Time
			claimCount         int
		)
		if err := tx.QueryRow(ctx, `
			SELECT
				LEAST(attempt.expires_at, otp_start.otp_expires_at),
				(
					SELECT count(*)
					FROM public.initial_owner_signup_otp_verification_claim AS existing
					WHERE existing.signup_attempt_id = attempt.signup_attempt_id
				)
			FROM public.initial_owner_signup_attempt AS attempt
			JOIN public.initial_owner_invitation AS invite
			  ON invite.invitation_id = attempt.invitation_id
			JOIN public.initial_owner_signup_otp_start AS otp_start
			  ON otp_start.signup_attempt_id = attempt.signup_attempt_id
			JOIN public.auth_proof_send_decision AS decision
			  ON decision.kratos_flow_ref_hash = otp_start.proof_flow_ref_hash
			 AND decision.phone_hmac = attempt.owner_phone_hmac
			 AND decision.purpose = $6
			 AND decision.status = $7
			WHERE attempt.signup_attempt_id = $1
			  AND invite.invitation_digest = $2
			  AND invite.owner_phone_hmac = $3
			  AND attempt.owner_phone_hmac = $3
			  AND otp_start.proof_flow_ref_hash = $4
			  AND invite.state = $5
			  AND invite.expires_at > $8
			  AND attempt.expires_at > $8
			  AND otp_start.otp_expires_at > $8
			  AND decision.expires_at > $8
			  AND NOT EXISTS (
				SELECT 1
				FROM public.initial_owner_signup_otp_verified AS verified
				WHERE verified.signup_attempt_id = attempt.signup_attempt_id
			  )
			  AND NOT EXISTS (
				SELECT 1
				FROM public.initial_owner_bootstrap AS bootstrap
				WHERE bootstrap.signup_attempt_id = attempt.signup_attempt_id
			  )
		`,
			claim.SignupAttemptID,
			request.InvitationDigest[:],
			claim.PhoneHMAC[:],
			claim.ProofFlowHash[:],
			InviteStatePending,
			authstepup.ProofPurposeInitialOwnerSignup,
			authstepup.ProofSendStatusSent,
			claim.CreatedAt,
		).Scan(&authorityExpiresAt, &claimCount); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInviteUnavailable
			}
			return err
		}
		if claimCount >= 5 {
			return ErrSignupOTPAttempts
		}
		claim.ExpiresAt = authorityExpiresAt.UTC()
		if !claim.ExpiresAt.After(claim.CreatedAt) {
			return ErrInviteUnavailable
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO public.initial_owner_signup_otp_verification_claim (
				verification_claim_id,
				signup_attempt_id,
				idempotency_key_hash,
				proof_flow_ref_hash,
				owner_phone_hmac,
				created_request_id,
				created_at,
				expires_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`,
			claim.ID,
			claim.SignupAttemptID,
			request.IdempotencyKeyHash[:],
			claim.ProofFlowHash[:],
			claim.PhoneHMAC[:],
			request.RequestID,
			claim.CreatedAt,
			claim.ExpiresAt,
		)
		return err
	})
	if isUniqueViolation(err) {
		return SignupOTPVerificationClaim{}, ErrSignupUnavailable
	}
	if err != nil {
		return SignupOTPVerificationClaim{}, err
	}
	return claim, nil
}

func (s *PostgresStore) RecordSignupOTPVerified(
	ctx context.Context,
	request RecordSignupOTPVerificationRequest,
) error {
	if s == nil || s.db == nil || s.securityWriter == nil ||
		request.ClaimID == uuid.Nil ||
		request.SignupAttemptID == uuid.Nil ||
		request.ProofFlowHash == ([sha256.Size]byte{}) ||
		request.PhoneHMAC == ([sha256.Size]byte{}) ||
		request.RecordedAt.IsZero() ||
		!safeOperatorReference(request.RequestID) {
		return ErrSignupUnavailable
	}
	return db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupCompleteAction,
		RequestID: request.RequestID,
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return authstepup.RequireProofDispatchSecurityEventTx(
			ctx,
			s.securityWriter,
			tx,
			request.SecurityEvent,
			func(ctx context.Context, tx db.Tx) error {
				result, err := tx.Exec(ctx, `
					INSERT INTO public.initial_owner_signup_otp_verified (
						signup_attempt_id,
						verification_claim_id,
						proof_flow_ref_hash,
						owner_phone_hmac,
						recorded_request_id,
						verified_at
					)
					SELECT
						claim.signup_attempt_id,
						claim.verification_claim_id,
						claim.proof_flow_ref_hash,
						claim.owner_phone_hmac,
						$5,
						$6
					FROM public.initial_owner_signup_otp_verification_claim AS claim
					WHERE claim.verification_claim_id = $1
					  AND claim.signup_attempt_id = $2
					  AND claim.proof_flow_ref_hash = $3
					  AND claim.owner_phone_hmac = $4
					  AND claim.expires_at >= $6
					  AND NOT EXISTS (
						SELECT 1
						FROM public.initial_owner_signup_otp_failure AS failure
						WHERE failure.verification_claim_id = claim.verification_claim_id
					  )
					ON CONFLICT DO NOTHING
				`,
					request.ClaimID,
					request.SignupAttemptID,
					request.ProofFlowHash[:],
					request.PhoneHMAC[:],
					request.RequestID,
					request.RecordedAt.UTC(),
				)
				if err != nil {
					return err
				}
				if result.RowsAffected() == 1 {
					return nil
				}
				var (
					storedClaim uuid.UUID
					storedProof []byte
					storedPhone []byte
				)
				if err := tx.QueryRow(ctx, `
					SELECT verification_claim_id, proof_flow_ref_hash, owner_phone_hmac
					FROM public.initial_owner_signup_otp_verified
					WHERE signup_attempt_id = $1
				`, request.SignupAttemptID).Scan(
					&storedClaim,
					&storedProof,
					&storedPhone,
				); err != nil {
					return ErrSignupUnavailable
				}
				if storedClaim != request.ClaimID ||
					!equalDigest(storedProof, request.ProofFlowHash[:]) ||
					!equalDigest(storedPhone, request.PhoneHMAC[:]) {
					return ErrSignupUnavailable
				}
				return nil
			},
		)
	})
}

func (s *PostgresStore) RecordSignupOTPFailure(
	ctx context.Context,
	request RecordSignupOTPFailureRequest,
) error {
	if s == nil || s.db == nil || s.securityWriter == nil ||
		request.ClaimID == uuid.Nil ||
		request.SignupAttemptID == uuid.Nil ||
		request.RecordedAt.IsZero() ||
		(request.ReasonCode != "otp_wrong" && request.ReasonCode != "otp_expired") ||
		!safeOperatorReference(request.RequestID) {
		return ErrSignupUnavailable
	}
	return db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupCompleteAction,
		RequestID: request.RequestID,
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return authstepup.RequireProofDispatchSecurityEventTx(
			ctx,
			s.securityWriter,
			tx,
			request.SecurityEvent,
			func(ctx context.Context, tx db.Tx) error {
				result, err := tx.Exec(ctx, `
					INSERT INTO public.initial_owner_signup_otp_failure (
						verification_claim_id,
						signup_attempt_id,
						reason_code,
						recorded_request_id,
						recorded_at
					)
					SELECT
						claim.verification_claim_id,
						claim.signup_attempt_id,
						$3,
						$4,
						$5
					FROM public.initial_owner_signup_otp_verification_claim AS claim
					WHERE claim.verification_claim_id = $1
					  AND claim.signup_attempt_id = $2
					  AND claim.expires_at >= $5
					  AND NOT EXISTS (
						SELECT 1
						FROM public.initial_owner_signup_otp_verified AS verified
						WHERE verified.signup_attempt_id = claim.signup_attempt_id
					  )
					ON CONFLICT DO NOTHING
				`,
					request.ClaimID,
					request.SignupAttemptID,
					request.ReasonCode,
					request.RequestID,
					request.RecordedAt.UTC(),
				)
				if err != nil {
					return err
				}
				if result.RowsAffected() == 1 {
					return nil
				}
				var storedReason string
				if err := tx.QueryRow(ctx, `
					SELECT reason_code
					FROM public.initial_owner_signup_otp_failure
					WHERE verification_claim_id = $1
					  AND signup_attempt_id = $2
				`, request.ClaimID, request.SignupAttemptID).Scan(&storedReason); err != nil {
					return ErrSignupUnavailable
				}
				if storedReason != request.ReasonCode {
					return ErrSignupUnavailable
				}
				return nil
			},
		)
	})
}

func (s *PostgresStore) ReserveInitialOwnerBootstrap(
	ctx context.Context,
	request ReserveInitialOwnerBootstrapRequest,
) (InitialOwnerBootstrapReservation, error) {
	if s == nil || s.db == nil ||
		request.SignupAttemptID == uuid.Nil ||
		!safeOperatorReference(request.RequestID) {
		return InitialOwnerBootstrapReservation{}, ErrSignupUnavailable
	}
	var reservation InitialOwnerBootstrapReservation
	err := db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupCompleteAction,
		RequestID: request.RequestID,
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				signup_attempt_id::text,
				owner_actor_id::text,
				tenant_id::text,
				store_id::text,
				state
			FROM public.owner_signup_reserve(
				$1::uuid,
				$2::text
			)
		`,
			request.SignupAttemptID,
			request.RequestID,
		).Scan(
			&reservation.SignupAttemptID,
			&reservation.OwnerActorID,
			&reservation.TenantID,
			&reservation.StoreID,
			&reservation.State,
		)
	})
	if err != nil {
		if isUniqueViolation(err) || errors.Is(err, pgx.ErrNoRows) {
			return InitialOwnerBootstrapReservation{}, ErrSignupUnavailable
		}
		return InitialOwnerBootstrapReservation{}, err
	}
	if reservation.State != "reserved" {
		return InitialOwnerBootstrapReservation{}, ErrSignupUnavailable
	}
	return reservation, nil
}

func (s *PostgresStore) CommitInitialOwnerBootstrap(
	ctx context.Context,
	request CommitInitialOwnerBootstrapRequest,
) (InitialOwnerBootstrap, error) {
	if s == nil || s.db == nil ||
		request.SignupAttemptID == uuid.Nil ||
		request.KratosIdentityHash == ([sha256.Size]byte{}) ||
		!safeOperatorReference(request.RequestID) {
		return InitialOwnerBootstrap{}, ErrSignupUnavailable
	}
	var bootstrap InitialOwnerBootstrap
	err := db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    SignupCompleteAction,
		RequestID: request.RequestID,
		ActorID:   OnboardingActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT
				signup_attempt_id::text,
				owner_actor_id::text,
				tenant_id::text,
				store_id::text,
				state
			FROM public.owner_signup_commit_with_operator_access(
				$1::uuid,
				$2::bytea,
				$3::text
			)
		`,
			request.SignupAttemptID,
			request.KratosIdentityHash[:],
			request.RequestID,
		).Scan(
			&bootstrap.SignupAttemptID,
			&bootstrap.OwnerActorID,
			&bootstrap.TenantID,
			&bootstrap.StoreID,
			&bootstrap.State,
		)
	})
	if err != nil {
		if isUniqueViolation(err) || errors.Is(err, pgx.ErrNoRows) {
			return InitialOwnerBootstrap{}, ErrSignupUnavailable
		}
		return InitialOwnerBootstrap{}, err
	}
	if bootstrap.State != SignupStateBootstrapped {
		return InitialOwnerBootstrap{}, ErrSignupUnavailable
	}
	return bootstrap, nil
}

func equalDigest(left []byte, right []byte) bool {
	if len(left) != len(right) {
		return false
	}
	return subtle.ConstantTimeCompare(left, right) == 1
}

func isUniqueViolation(err error) bool {
	var postgresError *pgconn.PgError
	return errors.As(err, &postgresError) && postgresError.Code == "23505"
}
