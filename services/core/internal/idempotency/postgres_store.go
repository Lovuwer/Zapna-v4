package idempotency

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/observability"
)

var ErrStoreUnavailable = errors.New("idempotency store unavailable")
var ErrResourceCompletionInvalid = errors.New("idempotency resource completion is invalid")

type PostgresStore struct {
	DB db.Beginner
}

func NewPostgresStore(database db.Beginner) *PostgresStore {
	return &PostgresStore{DB: database}
}

func (s *PostgresStore) Begin(ctx context.Context, record Record) (BeginResult, error) {
	if s == nil || s.DB == nil {
		return BeginResult{}, ErrStoreUnavailable
	}
	cutoff := time.Now().UTC()
	if record.ExpiresAt.IsZero() || !cutoff.Before(record.ExpiresAt) {
		record.ExpiresAt = cutoff.Add(24 * time.Hour)
	}

	var result BeginResult
	err := db.WithTenant(ctx, s.DB, db.TenantContext{
		TenantID:  record.TenantID,
		RequestID: record.RequestID,
		ActorID:   record.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var err error
		result, err = s.beginTxAt(ctx, tx, record, cutoff)
		return err
	})
	return result, err
}

func (s *PostgresStore) BeginTx(ctx context.Context, tx db.Tx, record Record) (BeginResult, error) {
	if s == nil || tx == nil {
		return BeginResult{}, ErrStoreUnavailable
	}
	cutoff := time.Now().UTC()
	if record.ExpiresAt.IsZero() || !cutoff.Before(record.ExpiresAt) {
		record.ExpiresAt = cutoff.Add(24 * time.Hour)
	}
	return s.beginTxAt(ctx, tx, record, cutoff)
}

func (s *PostgresStore) beginTxAt(ctx context.Context, tx db.Tx, record Record, cutoff time.Time) (BeginResult, error) {
	if _, err := tx.Exec(ctx, `
			DELETE FROM idempotency_record
			WHERE tenant_id = $1 AND scope = $2 AND key = $3 AND expires_at <= $4
			  AND (retention_hold_until IS NULL OR retention_hold_until <= $4)
			  AND (reconciliation_hold_until IS NULL OR reconciliation_hold_until <= $4)
	`, record.TenantID, record.Scope, record.Key, cutoff); err != nil {
		return BeginResult{}, err
	}
	inserted, err := tx.Exec(ctx, `
			INSERT INTO idempotency_record (
				tenant_id, scope, key, request_hash, state, actor_type, actor_id,
				request_id, expires_at, created_at, updated_at
			)
			VALUES ($1, $2, $3, $4, 'in_progress', $5, $6, $7, $8, now(), now())
			ON CONFLICT (tenant_id, scope, key) DO NOTHING
	`, record.TenantID, record.Scope, record.Key, record.RequestHash, record.ActorType, record.ActorID, record.RequestID, record.ExpiresAt)
	if err != nil {
		return BeginResult{}, err
	}
	if inserted.RowsAffected() == 1 {
		record.State = StateInProgress
		return BeginResult{Outcome: BeginStarted, Record: record}, nil
	}

	existing := Record{TenantID: record.TenantID, Scope: record.Scope, Key: record.Key}
	var existingAgeSeconds float64
	err = tx.QueryRow(ctx, `
			SELECT request_hash, COALESCE(response_status, 0),
			       COALESCE(response_body_bytes, convert_to(response_body::text, 'UTF8'), ''::bytea), state,
			       COALESCE(resource_type, ''), COALESCE(resource_id, ''),
			       actor_type, actor_id, request_id::text, expires_at,
			       EXTRACT(EPOCH FROM ($4::timestamptz - created_at))::float8
			FROM idempotency_record
			WHERE tenant_id = $1 AND scope = $2 AND key = $3
		`, record.TenantID, record.Scope, record.Key, cutoff).Scan(
		&existing.RequestHash,
		&existing.ResponseStatus,
		&existing.ResponseBody,
		&existing.State,
		&existing.ResourceType,
		&existing.ResourceID,
		&existing.ActorType,
		&existing.ActorID,
		&existing.RequestID,
		&existing.ExpiresAt,
		&existingAgeSeconds,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return BeginResult{}, ErrRecordNotFound
	}
	if err != nil {
		return BeginResult{}, err
	}
	if existing.RequestHash != record.RequestHash {
		return BeginResult{Outcome: BeginKeyReuse, Record: existing}, nil
	}
	if existing.State == StateCompleted {
		return BeginResult{Outcome: BeginReplay, Record: existing}, nil
	}
	_ = observability.RecordStorefrontGauge("storefront_api_idempotency_in_progress_age_seconds", map[string]string{
		"scope": record.Scope,
	}, existingAgeSeconds)
	return BeginResult{Outcome: BeginInProgress, Record: existing}, nil
}

func (s *PostgresStore) Complete(ctx context.Context, tenantID string, scope string, key string, status int, body []byte) error {
	if s == nil || s.DB == nil {
		return ErrStoreUnavailable
	}
	return db.WithTenant(ctx, s.DB, db.TenantContext{
		TenantID:  tenantID,
		RequestID: "00000000-0000-4000-8000-000000000000",
		ActorID:   "idempotency-complete",
	}, func(ctx context.Context, tx db.Tx) error {
		return s.CompleteTx(ctx, tx, tenantID, scope, key, status, body)
	})
}

func (s *PostgresStore) CompleteTx(ctx context.Context, tx db.Tx, tenantID string, scope string, key string, status int, body []byte) error {
	if s == nil || tx == nil {
		return ErrStoreUnavailable
	}
	bodyJSON := strings.TrimSpace(string(body))
	if bodyJSON == "" {
		bodyJSON = "null"
	}

	updated, err := tx.Exec(ctx, `
			UPDATE idempotency_record
			SET state = 'completed',
			    response_status = $4,
			    response_body = $5::jsonb,
			    response_body_bytes = $6::bytea,
			    updated_at = now()
			WHERE tenant_id = $1 AND scope = $2 AND key = $3
		`, tenantID, scope, key, status, bodyJSON, body)
	if err != nil {
		return err
	}
	if updated.RowsAffected() == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func (s *PostgresStore) CompleteInProgress(ctx context.Context, tenantID string, scope string, key string, status int, body []byte) error {
	if s == nil || s.DB == nil {
		return ErrStoreUnavailable
	}
	bodyJSON := strings.TrimSpace(string(body))
	if bodyJSON == "" {
		bodyJSON = "null"
	}
	return db.WithTenant(ctx, s.DB, db.TenantContext{
		TenantID: tenantID, RequestID: "00000000-0000-4000-8000-000000000000", ActorID: "idempotency-complete",
	}, func(ctx context.Context, tx db.Tx) error {
		updated, err := tx.Exec(ctx, `
			UPDATE idempotency_record
			SET state = 'completed', response_status = $4, response_body = $5::jsonb,
			    response_body_bytes = $6::bytea, updated_at = now()
			WHERE tenant_id = $1 AND scope = $2 AND key = $3 AND state = 'in_progress'
		`, tenantID, scope, key, status, bodyJSON, body)
		if err != nil {
			return err
		}
		if updated.RowsAffected() == 0 {
			return ErrRecordNotFound
		}
		return nil
	})
}

func (s *PostgresStore) CompleteStoredResponseTx(ctx context.Context, tx db.Tx, completion StoredResponseCompletion) error {
	if s == nil || tx == nil || !validStoredResponseCompletion(completion) {
		return ErrStoreUnavailable
	}
	bodyJSON := strings.TrimSpace(string(completion.ResponseBody))
	if bodyJSON == "" {
		bodyJSON = "null"
	}
	updated, err := tx.Exec(ctx, `
		UPDATE idempotency_record
		SET state = 'completed',
		    response_status = $4,
		    response_body = $5::jsonb,
		    response_body_bytes = $6::bytea,
		    updated_at = now()
		WHERE tenant_id = $1 AND scope = $2 AND key = $3
		  AND state = 'in_progress'
		  AND resource_type IS NULL
		  AND resource_id IS NULL
	`, completion.TenantID, completion.Scope, completion.Key, completion.ResponseStatus, bodyJSON, completion.ResponseBody)
	if err != nil {
		return err
	}
	if updated.RowsAffected() == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func validStoredResponseCompletion(completion StoredResponseCompletion) bool {
	for _, value := range []string{completion.TenantID, completion.Scope, completion.Key} {
		if value == "" || value != strings.TrimSpace(value) {
			return false
		}
	}
	return completion.ResponseStatus >= 100 && completion.ResponseStatus <= 599 && len(completion.ResponseBody) > 0
}

func (s *PostgresStore) CompleteResourceTx(ctx context.Context, tx db.Tx, completion ResourceCompletion) error {
	if s == nil || tx == nil {
		return ErrStoreUnavailable
	}
	if !validResourceCompletion(completion) {
		return ErrResourceCompletionInvalid
	}
	updated, err := tx.Exec(ctx, `
		UPDATE idempotency_record
		SET state = 'completed',
		    resource_type = $4,
		    resource_id = $5,
		    response_status = NULL,
		    response_body = NULL,
		    response_body_bytes = NULL,
		    updated_at = now()
		WHERE tenant_id = $1 AND scope = $2 AND key = $3
		  AND state = 'in_progress'
		  AND resource_type IS NULL
		  AND resource_id IS NULL
	`, completion.TenantID, completion.Scope, completion.Key, completion.ResourceType, completion.ResourceID)
	if err != nil {
		return err
	}
	if updated.RowsAffected() == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func validResourceCompletion(completion ResourceCompletion) bool {
	for _, value := range []string{
		completion.TenantID,
		completion.Scope,
		completion.Key,
		completion.ResourceType,
		completion.ResourceID,
	} {
		if value == "" || value != strings.TrimSpace(value) {
			return false
		}
	}
	return true
}
