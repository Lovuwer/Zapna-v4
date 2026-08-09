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
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
)

type PostgresStore struct {
	db any
}

func NewPostgresStore(beginner any) *PostgresStore {
	return &PostgresStore{db: beginner}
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
				invitation_id::text,
				owner_phone_hmac,
				state,
				version,
				expires_at
			FROM public.initial_owner_invitation
			WHERE invitation_id = $1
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
		if err := tx.QueryRow(ctx, `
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
		`,
			request.Attempt.IdempotencyKeyHash[:],
			SignupStatePrepared,
			SignupStateOTPSent,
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
		); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInviteUnavailable
			}
			return err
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
			ON CONFLICT DO NOTHING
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
