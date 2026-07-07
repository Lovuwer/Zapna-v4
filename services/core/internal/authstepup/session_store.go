package authstepup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	coredb "github.com/zapna/core/internal/db"
)

type PostgresLocalSessionStore struct {
	DB  any
	Now func() time.Time
}

func NewPostgresLocalSessionStore(database any) *PostgresLocalSessionStore {
	return &PostgresLocalSessionStore{DB: database}
}

func (s *PostgresLocalSessionStore) RevokeCurrentSession(ctx context.Context, mutation LogoutMutation) error {
	if s == nil || s.DB == nil {
		return ErrAdapterContextStoreUnavailable
	}
	return s.withContext(ctx, mutation.Context.ActorBinding(), mutation.Context.TenantID, mutation.RequestID, "auth.session.logout.local_revoke", func(ctx context.Context, tx coredb.Tx) error {
		if err := s.revokeStepUpArtifacts(ctx, tx, stepUpArtifactRevocation{
			Actor:           mutation.Context.ActorBinding(),
			TenantID:        mutation.Context.TenantID,
			SessionID:       mutation.SessionID,
			DeviceBindingID: mutation.DeviceBindingID,
			CurrentOnly:     true,
		}); err != nil {
			return err
		}
		err := NewStore(tx).UpdateDeviceStatus(ctx, mutation.Context.ActorBinding(), mutation.Context.TenantID, mutation.DeviceBindingID, DeviceStatusRevoked, s.now())
		if errors.Is(err, ErrDeviceBindingNotFound) {
			return nil
		}
		return err
	})
}

func (s *PostgresLocalSessionStore) ActiveDeviceCount(ctx context.Context, actor ActorBinding, tenantID string) (int, error) {
	if s == nil || s.DB == nil {
		return 0, ErrAdapterContextStoreUnavailable
	}
	var count int
	err := s.withContext(ctx, actor, tenantID, "00000000-0000-4000-8000-000000000000", "auth.session.active_device_count", func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT COUNT(*)::int
			FROM auth_device_binding
			WHERE actor_id = $1::uuid
			  AND status = 'active'
			  AND (
			    NULLIF($2, '')::uuid IS NULL
			    OR EXISTS (
			      SELECT 1
			      FROM auth_actor_capability
			      WHERE auth_actor_capability.actor_id = auth_device_binding.actor_id
			        AND auth_actor_capability.tenant_id = NULLIF($2, '')::uuid
			        AND auth_actor_capability.case_id IS NULL
			        AND auth_actor_capability.status = 'active'
			        AND (auth_actor_capability.expires_at IS NULL OR auth_actor_capability.expires_at > now())
			    )
			  )
		`, actor.ActorID, tenantID).Scan(&count)
	})
	return count, err
}

func (s *PostgresLocalSessionStore) RevokeActorSessions(ctx context.Context, mutation LogoutAllMutation) (LogoutAllResult, error) {
	if s == nil || s.DB == nil {
		return LogoutAllResult{}, ErrAdapterContextStoreUnavailable
	}
	var result LogoutAllResult
	err := s.withContext(ctx, mutation.Context.ActorBinding(), mutation.TenantID, mutation.RequestID, "auth.session.logout_all.local_revoke", func(ctx context.Context, tx coredb.Tx) error {
		if err := s.revokeStepUpArtifacts(ctx, tx, stepUpArtifactRevocation{
			Actor:    ActorBinding{ActorID: mutation.TargetActorID},
			TenantID: mutation.TenantID,
		}); err != nil {
			return err
		}
		alreadyRevokedRows, err := tx.Query(ctx, `
			SELECT id::text
			FROM auth_device_binding
			WHERE actor_id = $1::uuid
			  AND status = 'revoked'
			  AND (
			    NULLIF($2, '')::uuid IS NULL
			    OR EXISTS (
			      SELECT 1
			      FROM auth_actor_capability
			      WHERE auth_actor_capability.actor_id = auth_device_binding.actor_id
			        AND auth_actor_capability.tenant_id = NULLIF($2, '')::uuid
			        AND auth_actor_capability.case_id IS NULL
			        AND auth_actor_capability.status = 'active'
			        AND (auth_actor_capability.expires_at IS NULL OR auth_actor_capability.expires_at > now())
			    )
			  )
			ORDER BY id::text
		`, mutation.TargetActorID, mutation.TenantID)
		if err != nil {
			return err
		}
		for alreadyRevokedRows.Next() {
			var bindingID string
			if err := alreadyRevokedRows.Scan(&bindingID); err != nil {
				alreadyRevokedRows.Close()
				return err
			}
			result.AlreadyRevokedSessionIDs = append(result.AlreadyRevokedSessionIDs, zapnaSessionIDFromLocalBinding(bindingID))
		}
		if err := alreadyRevokedRows.Err(); err != nil {
			alreadyRevokedRows.Close()
			return err
		}
		alreadyRevokedRows.Close()

		rows, err := tx.Query(ctx, `
			UPDATE auth_device_binding
			SET status = 'revoked',
			    last_seen_at = $3
			WHERE actor_id = $1::uuid
			  AND status = 'active'
			  AND (
			    NULLIF($2, '')::uuid IS NULL
			    OR EXISTS (
			      SELECT 1
			      FROM auth_actor_capability
			      WHERE auth_actor_capability.actor_id = auth_device_binding.actor_id
			        AND auth_actor_capability.tenant_id = NULLIF($2, '')::uuid
			        AND auth_actor_capability.case_id IS NULL
			        AND auth_actor_capability.status = 'active'
			        AND (auth_actor_capability.expires_at IS NULL OR auth_actor_capability.expires_at > now())
			    )
			  )
			RETURNING id::text
		`, mutation.TargetActorID, mutation.TenantID, s.now())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var bindingID string
			if err := rows.Scan(&bindingID); err != nil {
				return err
			}
			result.RevokedSessionIDs = append(result.RevokedSessionIDs, zapnaSessionIDFromLocalBinding(bindingID))
		}
		return rows.Err()
	})
	return result, err
}

func (s *PostgresLocalSessionStore) ListSessions(ctx context.Context, query SessionListQuery) ([]SessionRecord, error) {
	if s == nil || s.DB == nil {
		return nil, ErrAdapterContextStoreUnavailable
	}
	sessions := []SessionRecord{}
	err := s.withContext(ctx, query.Context.ActorBinding(), query.TenantID, query.RequestID, "auth.session.list", func(ctx context.Context, tx coredb.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text,
			       actor_id::text,
			       client_surface,
			       status,
			       attestation_status,
			       created_at,
			       COALESCE(last_seen_at, created_at, $3::timestamptz)
			FROM auth_device_binding
			WHERE actor_id = $1::uuid
			  AND (
			    NULLIF($2, '')::uuid IS NULL
			    OR EXISTS (
			      SELECT 1
			      FROM auth_actor_capability
			      WHERE auth_actor_capability.actor_id = auth_device_binding.actor_id
			        AND auth_actor_capability.tenant_id = NULLIF($2, '')::uuid
			        AND auth_actor_capability.case_id IS NULL
			        AND auth_actor_capability.status = 'active'
			        AND (auth_actor_capability.expires_at IS NULL OR auth_actor_capability.expires_at > now())
			    )
			  )
			ORDER BY last_seen_at DESC NULLS LAST, id::text
		`, query.TargetActorID, query.TenantID, s.now())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			session, err := s.scanSessionRecord(rows.Scan, query.Context, query.TenantID)
			if err != nil {
				return err
			}
			sessions = append(sessions, session)
		}
		return rows.Err()
	})
	return sessions, err
}

func (s *PostgresLocalSessionStore) LookupSession(ctx context.Context, query SessionLookupQuery) (SessionRecord, error) {
	if s == nil || s.DB == nil {
		return SessionRecord{}, ErrAdapterContextStoreUnavailable
	}
	bindingID, ok := localBindingIDFromZapnaSessionID(query.SessionID)
	if !ok {
		return SessionRecord{}, ErrDeviceBindingNotFound
	}
	var session SessionRecord
	err := s.withContext(ctx, query.Context.ActorBinding(), query.TenantID, query.RequestID, "auth.session.lookup", func(ctx context.Context, tx coredb.Tx) error {
		row := tx.QueryRow(ctx, `
			SELECT id::text,
			       actor_id::text,
			       client_surface,
			       status,
			       attestation_status,
			       created_at,
			       COALESCE(last_seen_at, created_at, $3::timestamptz)
			FROM auth_device_binding
			WHERE id = $1::uuid
			  AND (NULLIF($4, '')::uuid IS NULL OR actor_id = NULLIF($4, '')::uuid)
			  AND (
			    NULLIF($2, '')::uuid IS NULL
			    OR EXISTS (
			      SELECT 1
			      FROM auth_actor_capability
			      WHERE auth_actor_capability.actor_id = auth_device_binding.actor_id
			        AND auth_actor_capability.tenant_id = NULLIF($2, '')::uuid
			        AND auth_actor_capability.case_id IS NULL
			        AND auth_actor_capability.status = 'active'
			        AND (auth_actor_capability.expires_at IS NULL OR auth_actor_capability.expires_at > now())
			    )
			  )
		`, bindingID, query.TenantID, s.now(), query.ActorID)
		var scanErr error
		session, scanErr = s.scanSessionRecord(row.Scan, query.Context, query.TenantID)
		return scanErr
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return SessionRecord{}, ErrDeviceBindingNotFound
	}
	return session, err
}

func (s *PostgresLocalSessionStore) RevokeSession(ctx context.Context, mutation SessionRevokeMutation) (SessionRevokeResult, error) {
	if s == nil || s.DB == nil {
		return SessionRevokeResult{}, ErrAdapterContextStoreUnavailable
	}
	bindingID, ok := localBindingIDFromZapnaSessionID(mutation.Session.SessionID)
	if !ok {
		return SessionRevokeResult{}, ErrDeviceBindingNotFound
	}
	revokedAt := mutation.RevokedAt
	if revokedAt.IsZero() {
		revokedAt = s.now()
	}
	result := SessionRevokeResult{
		SessionID: mutation.Session.SessionID,
		Status:    "revoked",
		RevokedAt: revokedAt.UTC(),
	}
	err := s.withContext(ctx, mutation.Context.ActorBinding(), mutation.TenantID, mutation.RequestID, "auth.session.revoke.local_revoke", func(ctx context.Context, tx coredb.Tx) error {
		if err := s.revokeStepUpArtifacts(ctx, tx, stepUpArtifactRevocation{
			Actor:           ActorBinding{ActorID: mutation.Session.ActorID},
			TenantID:        mutation.TenantID,
			SessionID:       mutation.Session.SessionID,
			DeviceBindingID: bindingID,
			CurrentOnly:     true,
		}); err != nil {
			return err
		}
		var updatedID string
		err := tx.QueryRow(ctx, `
			UPDATE auth_device_binding
			SET status = 'revoked',
			    last_seen_at = $3
			WHERE id = $1::uuid
			  AND actor_id = $2::uuid
			  AND status = 'active'
			RETURNING id::text
		`, bindingID, mutation.Session.ActorID, revokedAt).Scan(&updatedID)
		if err == nil {
			result.SessionID = zapnaSessionIDFromLocalBinding(updatedID)
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var status string
		if err := tx.QueryRow(ctx, `
			SELECT status
			FROM auth_device_binding
			WHERE id = $1::uuid
			  AND actor_id = $2::uuid
		`, bindingID, mutation.Session.ActorID).Scan(&status); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrDeviceBindingNotFound
			}
			return err
		}
		result.Status = status
		result.AlreadyRevoked = status == "revoked"
		if status != "revoked" {
			result.Status = "revoked"
		}
		return nil
	})
	return result, err
}

type stepUpArtifactRevocation struct {
	Actor           ActorBinding
	TenantID        string
	SessionID       string
	DeviceBindingID string
	CurrentOnly     bool
}

func (s *PostgresLocalSessionStore) revokeStepUpArtifacts(ctx context.Context, tx coredb.Tx, input stepUpArtifactRevocation) error {
	challengeExists, err := postgresTableExists(ctx, tx, "public.auth_step_up_challenge")
	if err != nil || !challengeExists {
		return err
	}
	if input.CurrentOnly {
		if _, err := tx.Exec(ctx, `
			UPDATE auth_step_up_challenge
			SET status = 'cancelled'
			WHERE actor_id = $1::uuid
			  AND tenant_id IS NOT DISTINCT FROM NULLIF($2, '')::uuid
			  AND ($3 = '' OR session_id::text = $3)
			  AND ($4 = '' OR device_binding_id IS NOT DISTINCT FROM NULLIF($4, '')::uuid)
			  AND status IN ('created', 'proof_pending', 'proof_verified', 'token_issued')
		`, input.Actor.ActorID, input.TenantID, input.SessionID, input.DeviceBindingID); err != nil {
			return err
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE auth_step_up_challenge
			SET status = 'cancelled'
			WHERE actor_id = $1::uuid
			  AND tenant_id IS NOT DISTINCT FROM NULLIF($2, '')::uuid
			  AND status IN ('created', 'proof_pending', 'proof_verified', 'token_issued')
		`, input.Actor.ActorID, input.TenantID); err != nil {
			return err
		}
	}

	tokenExists, err := postgresTableExists(ctx, tx, "public.auth_step_up_token")
	if err != nil || !tokenExists {
		return err
	}
	if input.CurrentOnly {
		_, err = tx.Exec(ctx, `
			UPDATE auth_step_up_token token
			SET status = 'revoked'
			FROM auth_step_up_challenge challenge
			WHERE token.challenge_id = challenge.id
			  AND challenge.actor_id = $1::uuid
			  AND token.tenant_id IS NOT DISTINCT FROM NULLIF($2, '')::uuid
			  AND ($3 = '' OR token.session_id::text = $3)
			  AND ($4 = '' OR token.device_binding_id IS NOT DISTINCT FROM NULLIF($4, '')::uuid)
			  AND token.status = 'issued'
		`, input.Actor.ActorID, input.TenantID, input.SessionID, input.DeviceBindingID)
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE auth_step_up_token token
		SET status = 'revoked'
		FROM auth_step_up_challenge challenge
		WHERE token.challenge_id = challenge.id
		  AND challenge.actor_id = $1::uuid
		  AND token.tenant_id IS NOT DISTINCT FROM NULLIF($2, '')::uuid
		  AND token.status = 'issued'
	`, input.Actor.ActorID, input.TenantID)
	return err
}

func postgresTableExists(ctx context.Context, tx coredb.Tx, name string) (bool, error) {
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, name).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (s *PostgresLocalSessionStore) withContext(ctx context.Context, actor ActorBinding, tenantID string, requestID string, action string, fn func(context.Context, coredb.Tx) error) error {
	contextActor := actor.ActorID
	if contextActor == "" {
		contextActor = "service:auth-session"
	}
	if strings.TrimSpace(requestID) == "" {
		requestID = "00000000-0000-4000-8000-000000000000"
	}
	if tenantID != "" {
		return coredb.WithTenant(ctx, s.DB, coredb.TenantContext{TenantID: tenantID, RequestID: requestID, ActorID: contextActor}, fn)
	}
	return coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    action,
		RequestID: requestID,
		ActorID:   contextActor,
	}, fn)
}

func (s *PostgresLocalSessionStore) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

type sessionRecordScanner func(dest ...any) error

func (s *PostgresLocalSessionStore) scanSessionRecord(scan sessionRecordScanner, authContext AuthContext, tenantID string) (SessionRecord, error) {
	var bindingID string
	var actorID string
	var clientSurface string
	var status string
	var attestationStatus string
	var createdAt time.Time
	var lastSeenAt time.Time
	if err := scan(&bindingID, &actorID, &clientSurface, &status, &attestationStatus, &createdAt, &lastSeenAt); err != nil {
		return SessionRecord{}, err
	}
	sessionID := zapnaSessionIDFromLocalBinding(bindingID)
	return SessionRecord{
		SessionID:       sessionID,
		DeviceBindingID: bindingID,
		ClientSurface:   clientSurface,
		Status:          publicSessionStatus(status),
		RiskLevel:       sessionRiskLevel(status, attestationStatus),
		CreatedAt:       createdAt.UTC(),
		LastSeenAt:      lastSeenAt.UTC(),
		ExpiresAt:       lastSeenAt.Add(24 * time.Hour).UTC(),
		Current:         bindingID == authContext.DeviceBindingID || sessionID == authContext.SessionID,
		ActorID:         actorID,
		TenantID:        tenantID,
	}, nil
}

func (c AuthContext) ActorBinding() ActorBinding {
	return ActorBinding{ActorID: c.ActorID, ActorType: c.ActorType}
}

func zapnaSessionIDFromLocalBinding(bindingID string) string {
	clean := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(bindingID), "-", ""))
	if len(clean) >= 32 && hexOnly(clean[:32]) {
		return "zs_" + clean[:8] + "-" + clean[8:16] + "-" + clean[16:24] + "-" + clean[24:32]
	}
	sum := sha256.Sum256([]byte("auth-local-session-binding-v1\x00" + bindingID))
	encoded := hex.EncodeToString(sum[:16])
	return "zs_" + encoded[:8] + "-" + encoded[8:16] + "-" + encoded[16:24] + "-" + encoded[24:32]
}

func localBindingIDFromZapnaSessionID(sessionID string) (string, bool) {
	if !safeZapnaSessionID(sessionID) {
		return "", false
	}
	clean := strings.ReplaceAll(strings.TrimPrefix(strings.TrimSpace(sessionID), "zs_"), "-", "")
	if len(clean) != 32 || !hexOnly(clean) {
		return "", false
	}
	return clean[:8] + "-" + clean[8:12] + "-" + clean[12:16] + "-" + clean[16:20] + "-" + clean[20:], true
}

func publicSessionStatus(status string) string {
	switch strings.TrimSpace(status) {
	case "active", "rotated", "lost", "revoked", "risk_locked":
		return strings.TrimSpace(status)
	default:
		return "revoked"
	}
}

func sessionRiskLevel(status string, attestationStatus string) string {
	switch strings.TrimSpace(status) {
	case "lost", "risk_locked":
		return "high"
	}
	switch strings.TrimSpace(attestationStatus) {
	case "failed", "expired":
		return "high"
	default:
		return "low"
	}
}

func hexOnly(value string) bool {
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
