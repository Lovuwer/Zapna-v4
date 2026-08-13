package idempotency

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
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

func (s *PostgresStore) withContext(
	ctx context.Context,
	tenantID string,
	requestID string,
	actorID string,
	platformAction string,
	fn func(context.Context, db.Tx) error,
) error {
	if tenantID == db.PlatformTenantID {
		return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
			TenantID:  tenantID,
			RequestID: requestID,
			ActorID:   actorID,
			Action:    platformAction,
		}, fn)
	}
	return db.WithTenant(ctx, s.DB, db.TenantContext{
		TenantID:  tenantID,
		RequestID: requestID,
		ActorID:   actorID,
	}, fn)
}

func (s *PostgresStore) Begin(ctx context.Context, record Record) (BeginResult, error) {
	if s == nil || s.DB == nil {
		return BeginResult{}, ErrStoreUnavailable
	}
	cutoff := time.Now().UTC()
	if record.ExpiresAt.IsZero() || !cutoff.Before(record.ExpiresAt) {
		record.ExpiresAt = cutoff.Add(24 * time.Hour)
	}
	if record.RequestID == "" {
		var err error
		record.RequestID, err = newAttemptID()
		if err != nil {
			return BeginResult{}, err
		}
	}
	if !validPostgresAttemptID(record.RequestID) {
		return BeginResult{}, ErrStaleAttempt
	}

	var result BeginResult
	err := s.withContext(ctx, record.TenantID, record.RequestID, record.ActorID, "api.idempotency.begin", func(ctx context.Context, tx db.Tx) error {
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
	if record.RequestID == "" {
		var err error
		record.RequestID, err = newAttemptID()
		if err != nil {
			return BeginResult{}, err
		}
	}
	return s.beginTxAt(ctx, tx, record, cutoff)
}

func (s *PostgresStore) beginTxAt(ctx context.Context, tx db.Tx, record Record, cutoff time.Time) (BeginResult, error) {
	if !validIdentity(record.TenantID, record.Scope, record.Key) {
		return BeginResult{}, ErrTenantIdentityInvalid
	}
	if !validRequestHash(record.RequestHash) {
		return BeginResult{}, ErrWrongRequestHash
	}
	if !validPostgresAttemptID(record.RequestID) {
		return BeginResult{}, ErrStaleAttempt
	}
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
				request_id, expires_at, resource_type, resource_id, created_at, updated_at
			)
			VALUES (
				$1, $2, $3, $4, 'in_progress', $5, $6, $7, $8,
				NULLIF($9, ''), NULLIF($10, ''), now(), now()
			)
			ON CONFLICT (tenant_id, scope, key) DO NOTHING
	`, record.TenantID, record.Scope, record.Key, record.RequestHash, record.ActorType, record.ActorID, record.RequestID, record.ExpiresAt, record.ResourceType, record.ResourceID)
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
	if existing.State == StateFailedTerminal {
		return BeginResult{Outcome: BeginTerminalReplay, Record: existing}, nil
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
	if !validIdentity(tenantID, scope, key) {
		return ErrTenantIdentityInvalid
	}
	return s.withContext(ctx, tenantID, "00000000-0000-4000-8000-000000000000", "idempotency-complete", "api.idempotency.complete", func(ctx context.Context, tx db.Tx) error {
		return s.CompleteTx(ctx, tx, tenantID, scope, key, status, body)
	})
}

func (s *PostgresStore) CompleteTx(ctx context.Context, tx db.Tx, tenantID string, scope string, key string, status int, body []byte) error {
	if s == nil || tx == nil {
		return ErrStoreUnavailable
	}
	record, err := s.loadRecordTx(ctx, tx, tenantID, scope, key, true)
	if err != nil {
		return err
	}
	attemptID, ok := idempotencyAttemptFromContext(ctx)
	if !ok {
		if record.restarted {
			return ErrStaleAttempt
		}
		attemptID = record.RequestID
	}
	return s.CompleteInProgressCASTx(ctx, tx, tenantID, scope, key, record.RequestHash, attemptID, status, body)
}

func (s *PostgresStore) CompleteInProgress(ctx context.Context, tenantID string, scope string, key string, status int, body []byte) error {
	if s == nil || s.DB == nil {
		return ErrStoreUnavailable
	}
	if !validIdentity(tenantID, scope, key) {
		return ErrTenantIdentityInvalid
	}
	return s.withContext(ctx, tenantID, "00000000-0000-4000-8000-000000000000", "idempotency-complete", "api.idempotency.complete", func(ctx context.Context, tx db.Tx) error {
		record, err := s.loadRecordTx(ctx, tx, tenantID, scope, key, true)
		if err != nil {
			return err
		}
		attemptID, ok := idempotencyAttemptFromContext(ctx)
		if !ok {
			if record.restarted {
				return ErrStaleAttempt
			}
			attemptID = record.RequestID
		}
		return s.CompleteInProgressCASTx(ctx, tx, tenantID, scope, key, record.RequestHash, attemptID, status, body)
	})
}

func (s *PostgresStore) CompleteInProgressCAS(ctx context.Context, tenantID string, scope string, key string, requestHash string, expectedAttemptID string, status int, body []byte) error {
	if s == nil || s.DB == nil {
		return ErrStoreUnavailable
	}
	if !validIdentity(tenantID, scope, key) {
		return ErrTenantIdentityInvalid
	}
	if !validRequestHash(requestHash) {
		return ErrWrongRequestHash
	}
	if !validPostgresAttemptID(expectedAttemptID) {
		return ErrStaleAttempt
	}
	return s.withContext(ctx, tenantID, "00000000-0000-4000-8000-000000000000", "idempotency-complete", "api.idempotency.complete", func(ctx context.Context, tx db.Tx) error {
		return s.CompleteInProgressCASTx(ctx, tx, tenantID, scope, key, requestHash, expectedAttemptID, status, body)
	})
}

func (s *PostgresStore) CompleteInProgressCASTx(ctx context.Context, tx db.Tx, tenantID string, scope string, key string, requestHash string, expectedAttemptID string, status int, body []byte) error {
	if s == nil || tx == nil {
		return ErrStoreUnavailable
	}
	if !validIdentity(tenantID, scope, key) {
		return ErrTenantIdentityInvalid
	}
	if !validRequestHash(requestHash) {
		return ErrWrongRequestHash
	}
	if !validPostgresAttemptID(expectedAttemptID) {
		return ErrStaleAttempt
	}
	if !validReplayResponse(status, body) {
		return ErrDurableReplayUnverified
	}
	bodyJSON := replayBodyJSON(body)
	updated, err := tx.Exec(ctx, `
		UPDATE idempotency_record
		SET state = 'completed', response_status = $6, response_body = $7::jsonb,
		    response_body_bytes = $8::bytea, updated_at = now()
		WHERE tenant_id = $1 AND scope = $2 AND key = $3
		  AND request_hash = $4 AND request_id = $5::uuid AND state = 'in_progress'
	`, tenantID, scope, key, requestHash, expectedAttemptID, status, bodyJSON, body)
	if err != nil {
		return err
	}
	if updated.RowsAffected() == 1 {
		return nil
	}
	record, err := s.loadRecordTx(ctx, tx, tenantID, scope, key, false)
	if err != nil {
		return err
	}
	if record.RequestHash != requestHash {
		return ErrWrongRequestHash
	}
	if record.RequestID != expectedAttemptID {
		return ErrStaleAttempt
	}
	return ErrTerminalStateProtected
}

func (s *PostgresStore) CompleteStoredResponseTx(ctx context.Context, tx db.Tx, completion StoredResponseCompletion) error {
	if s == nil || tx == nil {
		return ErrStoreUnavailable
	}
	if !validIdentity(completion.TenantID, completion.Scope, completion.Key) ||
		!validReplayResponse(completion.ResponseStatus, completion.ResponseBody) {
		return ErrStoredResponseCompletionMismatch
	}
	record, err := s.loadRecordTx(ctx, tx, completion.TenantID, completion.Scope, completion.Key, true)
	if err != nil {
		return err
	}
	if completion.RequestHash == "" {
		completion.RequestHash = record.RequestHash
	} else if completion.RequestHash != record.RequestHash {
		return ErrWrongRequestHash
	}
	if completion.AttemptID == "" {
		if attemptID, ok := idempotencyAttemptFromContext(ctx); ok {
			completion.AttemptID = attemptID
		} else if !record.restarted {
			completion.AttemptID = record.RequestID
		}
	}
	if completion.AttemptID == "" {
		return ErrStaleAttempt
	}
	if completion.AttemptID != record.RequestID {
		return ErrStaleAttempt
	}
	if !validStoredResponseCompletion(completion) {
		return ErrStoredResponseCompletionMismatch
	}
	digest, err := replayDigest(completion.TenantID, completion.Scope, completion.Key, completion.RequestHash, completion.ResponseStatus, completion.ResponseBody)
	if err != nil || len(completion.ExecutionDigest) > 0 && !bytes.Equal(completion.ExecutionDigest, digest[:]) {
		return ErrStoredResponseCompletionMismatch
	}
	return s.CompleteInProgressCASTx(ctx, tx, completion.TenantID, completion.Scope, completion.Key, completion.RequestHash, completion.AttemptID, completion.ResponseStatus, completion.ResponseBody)
}

func validStoredResponseCompletion(completion StoredResponseCompletion) bool {
	return validIdentity(completion.TenantID, completion.Scope, completion.Key) &&
		validRequestHash(completion.RequestHash) && validPostgresAttemptID(completion.AttemptID) &&
		validReplayResponse(completion.ResponseStatus, completion.ResponseBody)
}

func (s *PostgresStore) MarkFailedRetryable(ctx context.Context, tenantID string, scope string, key string, failure RetryableFailure) (RetryCASResult, error) {
	if s == nil || s.DB == nil {
		return RetryCASResult{}, ErrStoreUnavailable
	}
	if !validIdentity(tenantID, scope, key) {
		return RetryCASResult{}, ErrTenantIdentityInvalid
	}
	var result RetryCASResult
	err := s.withContext(ctx, tenantID, "00000000-0000-4000-8000-000000000000", "idempotency-retry", "api.idempotency.retry", func(ctx context.Context, tx db.Tx) error {
		var err error
		result, err = s.MarkFailedRetryableTx(ctx, tx, tenantID, scope, key, failure)
		return err
	})
	return result, err
}

func (s *PostgresStore) MarkFailedRetryableTx(ctx context.Context, tx db.Tx, tenantID string, scope string, key string, failure RetryableFailure) (RetryCASResult, error) {
	if s == nil || tx == nil {
		return RetryCASResult{}, ErrStoreUnavailable
	}
	if !validIdentity(tenantID, scope, key) {
		return RetryCASResult{}, ErrTenantIdentityInvalid
	}
	if !validRequestHash(failure.RequestHash) {
		return RetryCASResult{}, ErrWrongRequestHash
	}
	if !validPostgresAttemptID(failure.ExpectedAttemptID) {
		return RetryCASResult{}, ErrStaleAttempt
	}
	if !validProofReference(failure.ProofReference, tenantID, scope, key, failure.RequestHash, failure.SafeResponse) {
		return RetryCASResult{}, ErrProofReferenceInvalid
	}
	if !validReplayResponse(failure.SafeStatus, failure.SafeResponse) {
		return RetryCASResult{}, ErrDurableReplayUnverified
	}
	updated, err := tx.Exec(ctx, `
		UPDATE idempotency_record
		SET state = 'failed_retryable', response_status = $6,
		    response_body = $7::jsonb, response_body_bytes = $8::bytea, updated_at = now()
		WHERE tenant_id = $1 AND scope = $2 AND key = $3
		  AND request_hash = $4 AND request_id = $5::uuid AND state = 'in_progress'
	`, tenantID, scope, key, failure.RequestHash, failure.ExpectedAttemptID, failure.SafeStatus, replayBodyJSON(failure.SafeResponse), failure.SafeResponse)
	if err != nil {
		return RetryCASResult{}, err
	}
	record, err := s.loadRecordTx(ctx, tx, tenantID, scope, key, true)
	if err != nil {
		return RetryCASResult{}, err
	}
	if record.RequestHash != failure.RequestHash {
		return RetryCASResult{Record: record}, ErrWrongRequestHash
	}
	if record.RequestID != failure.ExpectedAttemptID {
		return RetryCASResult{Record: record}, ErrStaleAttempt
	}
	if updated.RowsAffected() == 1 {
		return RetryCASResult{Won: true, Record: record}, nil
	}
	return RetryCASResult{Record: record}, ErrTerminalStateProtected
}

func (s *PostgresStore) RestartFailedRetryable(ctx context.Context, tenantID string, scope string, key string, requestHash string) (RetryCASResult, error) {
	if s == nil || s.DB == nil {
		return RetryCASResult{}, ErrStoreUnavailable
	}
	if !validIdentity(tenantID, scope, key) {
		return RetryCASResult{}, ErrTenantIdentityInvalid
	}
	if !validRequestHash(requestHash) {
		return RetryCASResult{}, ErrWrongRequestHash
	}
	var result RetryCASResult
	err := s.withContext(ctx, tenantID, "00000000-0000-4000-8000-000000000000", "idempotency-restart", "api.idempotency.restart", func(ctx context.Context, tx db.Tx) error {
		var err error
		result, err = s.RestartFailedRetryableTx(ctx, tx, tenantID, scope, key, requestHash)
		return err
	})
	return result, err
}

func (s *PostgresStore) RestartFailedRetryableTx(ctx context.Context, tx db.Tx, tenantID string, scope string, key string, requestHash string) (RetryCASResult, error) {
	if s == nil || tx == nil {
		return RetryCASResult{}, ErrStoreUnavailable
	}
	if !validIdentity(tenantID, scope, key) {
		return RetryCASResult{}, ErrTenantIdentityInvalid
	}
	if !validRequestHash(requestHash) {
		return RetryCASResult{}, ErrWrongRequestHash
	}
	current, err := s.loadRecordTx(ctx, tx, tenantID, scope, key, true)
	if err != nil {
		return RetryCASResult{}, err
	}
	if current.RequestHash != requestHash {
		return RetryCASResult{Record: current}, ErrWrongRequestHash
	}
	switch current.State {
	case StateInProgress:
		return RetryCASResult{Record: current}, nil
	case StateFailedRetry:
	default:
		return RetryCASResult{Record: current}, ErrRestartNotAllowed
	}
	nextAttemptID, err := newDistinctAttemptID(current.RequestID)
	if err != nil {
		return RetryCASResult{}, err
	}
	updated, err := tx.Exec(ctx, `
		UPDATE idempotency_record
		SET state = 'in_progress', request_id = $5::uuid, response_status = NULL, response_body = NULL,
		    -- Empty non-NULL bytes mark a restarted generation; replay states never consume them.
		    response_body_bytes = ''::bytea, updated_at = now()
		WHERE tenant_id = $1 AND scope = $2 AND key = $3
		  AND request_hash = $4 AND state = 'failed_retryable'
	`, tenantID, scope, key, requestHash, nextAttemptID)
	if err != nil {
		return RetryCASResult{}, err
	}
	record, err := s.loadRecordTx(ctx, tx, tenantID, scope, key, true)
	if err != nil {
		return RetryCASResult{}, err
	}
	if record.RequestHash != requestHash {
		return RetryCASResult{Record: record}, ErrWrongRequestHash
	}
	if updated.RowsAffected() == 1 {
		return RetryCASResult{Won: true, Record: record}, nil
	}
	return RetryCASResult{Record: record}, ErrRestartNotAllowed
}

func validPostgresAttemptID(attemptID string) bool {
	if !validAttemptID(attemptID) {
		return false
	}
	_, err := uuid.Parse(attemptID)
	return err == nil
}

func (s *PostgresStore) LoadStoredReplay(ctx context.Context, tenantID string, scope string, key string, requestHash string) (Record, error) {
	if s == nil || s.DB == nil {
		return Record{}, ErrStoreUnavailable
	}
	if !validIdentity(tenantID, scope, key) {
		return Record{}, ErrTenantIdentityInvalid
	}
	var record Record
	err := s.withContext(ctx, tenantID, "00000000-0000-4000-8000-000000000000", "idempotency-replay", "api.idempotency.replay", func(ctx context.Context, tx db.Tx) error {
		var err error
		record, err = s.LoadStoredReplayTx(ctx, tx, tenantID, scope, key, requestHash)
		return err
	})
	return record, err
}

func (s *PostgresStore) LoadStoredReplayTx(ctx context.Context, tx db.Tx, tenantID string, scope string, key string, requestHash string) (Record, error) {
	if s == nil || tx == nil {
		return Record{}, ErrStoreUnavailable
	}
	record, err := s.loadRecordTx(ctx, tx, tenantID, scope, key, false)
	if err != nil {
		return Record{}, err
	}
	if record.RequestHash != requestHash {
		return Record{}, ErrWrongRequestHash
	}
	if record.State != StateCompleted && record.State != StateFailedTerminal ||
		!validReplayResponse(record.ResponseStatus, record.ResponseBody) {
		return Record{}, ErrDurableReplayUnverified
	}
	digest, err := replayDigest(tenantID, scope, key, requestHash, record.ResponseStatus, record.ResponseBody)
	if err != nil {
		return Record{}, ErrDurableReplayUnverified
	}
	record.ExecutionDigest = append([]byte(nil), digest[:]...)
	return record, nil
}

func (s *PostgresStore) loadRecordTx(ctx context.Context, tx db.Tx, tenantID string, scope string, key string, lock bool) (Record, error) {
	if !validIdentity(tenantID, scope, key) {
		return Record{}, ErrTenantIdentityInvalid
	}
	lockClause := ""
	if lock {
		lockClause = " FOR UPDATE"
	}
	record := Record{TenantID: tenantID, Scope: scope, Key: key}
	err := tx.QueryRow(ctx, `
		SELECT request_hash, COALESCE(response_status, 0),
		       COALESCE(response_body_bytes, convert_to(response_body::text, 'UTF8'), ''::bytea),
		       state, COALESCE(resource_type, ''), COALESCE(resource_id, ''),
		       actor_type, actor_id, request_id::text, expires_at,
		       state = 'in_progress' AND response_status IS NULL AND response_body IS NULL
		         AND response_body_bytes IS NOT NULL AND octet_length(response_body_bytes) = 0
		FROM idempotency_record
		WHERE tenant_id = $1 AND scope = $2 AND key = $3`+lockClause,
		tenantID, scope, key,
	).Scan(
		&record.RequestHash, &record.ResponseStatus, &record.ResponseBody,
		&record.State, &record.ResourceType, &record.ResourceID,
		&record.ActorType, &record.ActorID, &record.RequestID, &record.ExpiresAt, &record.restarted,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Record{}, ErrRecordNotFound
	}
	return record, err
}

func replayBodyJSON(body []byte) string {
	value := strings.TrimSpace(string(body))
	if value == "" {
		return "null"
	}
	return value
}

func (s *PostgresStore) CompleteResourceTx(ctx context.Context, tx db.Tx, completion ResourceCompletion) error {
	if s == nil || tx == nil {
		return ErrStoreUnavailable
	}
	if !validResourceCompletion(completion) {
		return ErrResourceCompletionInvalid
	}
	record, err := s.loadRecordTx(ctx, tx, completion.TenantID, completion.Scope, completion.Key, true)
	if err != nil {
		return err
	}
	attemptID, ok := idempotencyAttemptFromContext(ctx)
	if !ok {
		if record.restarted {
			return ErrStaleAttempt
		}
		attemptID = record.RequestID
	}
	if record.RequestID != attemptID {
		return ErrStaleAttempt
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
		  AND request_id = $6::uuid
		  AND state = 'in_progress'
		  AND resource_type IS NULL
		  AND resource_id IS NULL
	`, completion.TenantID, completion.Scope, completion.Key, completion.ResourceType, completion.ResourceID, attemptID)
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
