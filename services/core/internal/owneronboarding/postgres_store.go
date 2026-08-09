package owneronboarding

import (
	"context"
	"encoding/hex"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func isUniqueViolation(err error) bool {
	var postgresError *pgconn.PgError
	return errors.As(err, &postgresError) && postgresError.Code == "23505"
}
