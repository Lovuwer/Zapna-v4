package webhooks

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/db"
)

type PostgresReceiptStore struct {
	db                db.DBTX
	transitionAuditor ReceiptTransitionAuditor
}

func NewPostgresReceiptStore(dbt db.DBTX) *PostgresReceiptStore {
	return &PostgresReceiptStore{db: dbt}
}

func NewPostgresReceiptStoreWithAuditor(dbt db.DBTX, auditor ReceiptTransitionAuditor) *PostgresReceiptStore {
	return &PostgresReceiptStore{db: dbt, transitionAuditor: auditor}
}

type receiptAuditExecer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

type PostgresReceiptTransitionAuditor struct {
	db  receiptAuditExecer
	now func() time.Time
}

func NewPostgresReceiptTransitionAuditor(dbt receiptAuditExecer) PostgresReceiptTransitionAuditor {
	return PostgresReceiptTransitionAuditor{db: dbt, now: time.Now}
}

func (a PostgresReceiptTransitionAuditor) RecordReceiptTransition(ctx context.Context, event ReceiptTransitionAuditEvent) error {
	if a.db == nil {
		return ErrReceiptAuditRequired
	}
	return db.WithTenant(ctx, a.db, db.TenantContext{
		TenantID:  event.ResolvedTenantID,
		RequestID: event.RequestID,
		ActorID:   event.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return a.RecordReceiptTransitionTx(ctx, tx, event)
	})
}

func (a PostgresReceiptTransitionAuditor) RecordReceiptTransitionTx(ctx context.Context, tx db.Tx, event ReceiptTransitionAuditEvent) error {
	if a.db == nil ||
		tx == nil ||
		event.ReceiptID == "" ||
		event.ResolvedTenantID == "" ||
		event.RequestID == "" ||
		event.ActorID == "" ||
		event.Capability != "webhook.receipt.replay" ||
		event.Reason == "" ||
		event.FromState != ReceiptDeadLettered ||
		event.ToState != ReceiptDispatched {
		return ErrReceiptAuditRequired
	}
	at := event.At
	if at.IsZero() {
		at = a.now().UTC()
	}
	auditID, _ := api.ResolveRequestID("")
	safeNew, err := json.Marshal(map[string]any{
		"provider":             event.Provider,
		"provider_account_ref": event.ProviderAccountRef,
		"from_state":           event.FromState,
		"to_state":             event.ToState,
		"privacy_class":        "internal_operational",
	})
	if err != nil {
		return fmt.Errorf("build receipt replay audit payload: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO api_audit_log (
			id, tenant_id, request_id, actor_type, actor_id, capability, action,
			target_type, target_id, decision, reason, safe_new, retention_class, created_at
		)
		VALUES (
			$1::uuid, $2::uuid, $3::uuid, 'platform_admin', $4, $5, 'webhook.receipt.replay',
			$6, $7, 'replay', $8, $9::jsonb, 'security', $10
		)
	`, auditID,
		event.ResolvedTenantID,
		event.RequestID,
		event.ActorID,
		event.Capability,
		"api_webhook_receipt",
		event.ReceiptID,
		event.Reason,
		string(safeNew),
		at,
	)
	return err
}

func (s *PostgresReceiptStore) Insert(ctx context.Context, receipt WebhookReceipt, policy DuplicatePolicy) (InsertReceiptResult, error) {
	receipt = prepareReceipt(receipt)
	var result InsertReceiptResult
	err := s.withPlatformControl(ctx, "webhook.receipt.insert", receipt.RequestID, func(ctx context.Context, tx db.Tx) error {
		inserted, err := (&PostgresReceiptStore{db: tx, transitionAuditor: s.transitionAuditor}).insert(ctx, receipt, policy)
		if err != nil {
			return err
		}
		result = inserted
		return nil
	})
	return result, err
}

func (s *PostgresReceiptStore) insert(ctx context.Context, receipt WebhookReceipt, policy DuplicatePolicy) (InsertReceiptResult, error) {
	receipt = prepareReceipt(receipt)
	if err := ValidateReceiptInvariants(receipt); err != nil {
		return InsertReceiptResult{}, err
	}

	inserted, err := scanReceipt(s.db.QueryRow(ctx, `
		INSERT INTO api_webhook_receipt (
			id, provider, provider_event_id, raw_body_hash, signature_status,
			provider_account_ref, resolved_tenant_id, object_ref_type, object_ref_id,
			state, error_code, request_id, received_at, processed_at,
			raw_body_hash_dedupe_enabled, created_at, updated_at
		)
		VALUES (
			$1::uuid, $2, NULLIF($3, ''), $4, $5, $6, NULLIF($7, '')::uuid,
			NULLIF($8, ''), NULLIF($9, ''), $10, NULLIF($11, ''), $12::uuid,
			$13, $14, $15, now(), now()
		)
		ON CONFLICT DO NOTHING
		RETURNING `+receiptColumns(),
		receipt.ID,
		receipt.Provider,
		receipt.ProviderEventID,
		receipt.RawBodyHash,
		string(receipt.SignatureStatus),
		receipt.ProviderAccountRef,
		receipt.ResolvedTenantID,
		receipt.ObjectRefType,
		receipt.ObjectRefID,
		string(receipt.State),
		receipt.ErrorCode,
		receipt.RequestID,
		receipt.ReceivedAt,
		nullableTime(receipt.ProcessedAt),
		policy.RawBodyHashUnique,
	))
	if err == nil {
		return InsertReceiptResult{Receipt: inserted}, nil
	}
	if err != pgx.ErrNoRows {
		return InsertReceiptResult{}, err
	}
	existing, err := s.receiptByProviderEvent(ctx, receipt.Provider, receipt.ProviderEventID)
	if err == nil {
		return duplicateResult(existing, receipt)
	}
	if err != pgx.ErrNoRows {
		return InsertReceiptResult{}, err
	}
	if policy.RawBodyHashUnique {
		existing, err = s.receiptByRawBodyHash(ctx, receipt.Provider, receipt.RawBodyHash)
		if err == nil {
			return duplicateResult(existing, receipt)
		}
		if err != pgx.ErrNoRows {
			return InsertReceiptResult{}, err
		}
	}
	existing, err = s.receiptByID(ctx, receipt.ID)
	if err == nil {
		return duplicateResult(existing, receipt)
	}
	return InsertReceiptResult{}, err
}

func (s *PostgresReceiptStore) UpdateState(ctx context.Context, id string, to ReceiptState, audit TransitionAudit, errorCode string, processedAt time.Time) (WebhookReceipt, error) {
	var existing WebhookReceipt
	requestID := audit.RequestID
	if requestID == "" {
		requestID, _ = api.ResolveRequestID("")
	}
	err := s.withPlatformControl(ctx, "webhook.receipt.update_state.lookup", requestID, func(ctx context.Context, tx db.Tx) error {
		row, err := (&PostgresReceiptStore{db: tx, transitionAuditor: s.transitionAuditor}).receiptByID(ctx, id)
		if err != nil {
			return err
		}
		existing = row
		return nil
	})
	if err != nil {
		return WebhookReceipt{}, err
	}
	if existing.State == ReceiptDeadLettered && to == ReceiptDispatched {
		return s.updateStateWithReplayAudit(ctx, id, audit, errorCode, processedAt, existing.ResolvedTenantID)
	}
	var updated WebhookReceipt
	err = s.withPlatformControl(ctx, "webhook.receipt.update_state", requestID, func(ctx context.Context, tx db.Tx) error {
		row, err := (&PostgresReceiptStore{db: tx, transitionAuditor: s.transitionAuditor}).updateStateFromExisting(ctx, id, to, audit, errorCode, processedAt, existing)
		if err != nil {
			return err
		}
		updated = row
		return nil
	})
	return updated, err
}

func (s *PostgresReceiptStore) updateStateFromExisting(ctx context.Context, id string, to ReceiptState, audit TransitionAudit, errorCode string, processedAt time.Time, existing WebhookReceipt) (WebhookReceipt, error) {
	candidate := existing
	candidate.ErrorCode = errorCode
	candidate.ProcessedAt = processedAt
	transitioned, err := ApplyReceiptTransition(ctx, candidate, to, audit, s.transitionAuditor)
	if err != nil {
		return WebhookReceipt{}, err
	}

	updated, err := scanReceipt(s.db.QueryRow(ctx, `
		UPDATE api_webhook_receipt
		SET state = $2,
		    error_code = NULLIF($3, ''),
		    processed_at = $4,
		    updated_at = now()
		WHERE id = $1::uuid
		  AND state = $5
		RETURNING `+receiptColumns(),
		id,
		string(transitioned.State),
		transitioned.ErrorCode,
		nullableTime(transitioned.ProcessedAt),
		string(existing.State),
	))
	if err == pgx.ErrNoRows {
		return WebhookReceipt{}, ErrReceiptTransitionDenied
	}
	return updated, err
}

type receiptTransitionTxAuditor interface {
	RecordReceiptTransitionTx(context.Context, db.Tx, ReceiptTransitionAuditEvent) error
}

func (s *PostgresReceiptStore) updateStateWithReplayAudit(ctx context.Context, id string, audit TransitionAudit, errorCode string, processedAt time.Time, tenantID string) (WebhookReceipt, error) {
	if tenantID == "" {
		return WebhookReceipt{}, ErrReceiptInvariantViolation
	}
	if s.transitionAuditor == nil {
		return WebhookReceipt{}, ErrReceiptAuditRequired
	}
	if audit.ActorID == "" || audit.RequestID == "" || audit.At.IsZero() {
		return WebhookReceipt{}, ErrReceiptAuditRequired
	}
	var updated WebhookReceipt
	err := db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "webhook.receipt.replay",
		RequestID: audit.RequestID,
		ActorID:   "service:webhook-receipt-store",
	}, func(ctx context.Context, tx db.Tx) error {
		existing, err := s.receiptByIDForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		candidate := existing
		candidate.ErrorCode = errorCode
		candidate.ProcessedAt = processedAt
		transitioned, event, needsAudit, err := prepareReceiptTransition(candidate, ReceiptDispatched, audit)
		if err != nil {
			return err
		}
		if !needsAudit {
			return ErrReceiptAuditRequired
		}
		if txAuditor, ok := s.transitionAuditor.(receiptTransitionTxAuditor); ok {
			if err := txAuditor.RecordReceiptTransitionTx(ctx, tx, event); err != nil {
				return err
			}
		} else if err := s.transitionAuditor.RecordReceiptTransition(ctx, event); err != nil {
			return err
		}
		row, err := scanReceipt(tx.QueryRow(ctx, `
			UPDATE api_webhook_receipt
			SET state = $2,
			    error_code = NULLIF($3, ''),
			    processed_at = $4,
			    updated_at = now()
			WHERE id = $1::uuid
			  AND state = $5
			RETURNING `+receiptColumns(),
			id,
			string(transitioned.State),
			transitioned.ErrorCode,
			nullableTime(transitioned.ProcessedAt),
			string(existing.State),
		))
		if err == pgx.ErrNoRows {
			return ErrReceiptTransitionDenied
		}
		if err != nil {
			return err
		}
		updated = row
		return nil
	})
	return updated, err
}

func (s *PostgresReceiptStore) ResolveTenant(ctx context.Context, id string, tenantID string) (WebhookReceipt, error) {
	var resolved WebhookReceipt
	requestID, _ := api.ResolveRequestID("")
	err := s.withPlatformControl(ctx, "webhook.receipt.resolve_tenant", requestID, func(ctx context.Context, tx db.Tx) error {
		row, err := (&PostgresReceiptStore{db: tx, transitionAuditor: s.transitionAuditor}).resolveTenant(ctx, id, tenantID)
		if err != nil {
			return err
		}
		resolved = row
		return nil
	})
	return resolved, err
}

func (s *PostgresReceiptStore) resolveTenant(ctx context.Context, id string, tenantID string) (WebhookReceipt, error) {
	existing, err := s.receiptByID(ctx, id)
	if err != nil {
		return WebhookReceipt{}, err
	}
	transitioned, err := ApplyReceiptTenantResolution(ctx, existing, tenantID)
	if err != nil {
		return WebhookReceipt{}, err
	}

	updated, err := scanReceipt(s.db.QueryRow(ctx, `
		UPDATE api_webhook_receipt
		SET state = $2,
		    resolved_tenant_id = $3::uuid,
		    error_code = NULL,
		    updated_at = now()
		WHERE id = $1::uuid
		  AND state = $4
		RETURNING `+receiptColumns(),
		id,
		string(transitioned.State),
		transitioned.ResolvedTenantID,
		string(existing.State),
	))
	if err == pgx.ErrNoRows {
		return WebhookReceipt{}, ErrReceiptTransitionDenied
	}
	return updated, err
}

func (s *PostgresReceiptStore) withPlatformControl(ctx context.Context, action string, requestID string, fn func(context.Context, db.Tx) error) error {
	if s == nil || s.db == nil {
		return ErrReceiptInvariantViolation
	}
	requestID, _ = api.ResolveRequestID(requestID)
	return db.WithPlatformGlobal(ctx, s.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    action,
		RequestID: requestID,
		ActorID:   "service:webhook-receipt-store",
	}, fn)
}

func (s *PostgresReceiptStore) receiptByProviderEvent(ctx context.Context, provider string, providerEventID string) (WebhookReceipt, error) {
	if providerEventID == "" {
		return WebhookReceipt{}, pgx.ErrNoRows
	}
	return scanReceipt(s.db.QueryRow(ctx, `
		SELECT `+receiptColumns()+`
		FROM api_webhook_receipt
		WHERE provider = $1
		  AND provider_event_id = $2
	`, provider, providerEventID))
}

func (s *PostgresReceiptStore) receiptByRawBodyHash(ctx context.Context, provider string, rawBodyHash string) (WebhookReceipt, error) {
	if rawBodyHash == "" {
		return WebhookReceipt{}, pgx.ErrNoRows
	}
	return scanReceipt(s.db.QueryRow(ctx, `
		SELECT `+receiptColumns()+`
		FROM api_webhook_receipt
		WHERE provider = $1
		  AND raw_body_hash = $2
		  AND raw_body_hash_dedupe_enabled
		ORDER BY received_at ASC, id ASC
		LIMIT 1
	`, provider, rawBodyHash))
}

func (s *PostgresReceiptStore) receiptByID(ctx context.Context, id string) (WebhookReceipt, error) {
	return scanReceipt(s.db.QueryRow(ctx, `
		SELECT `+receiptColumns()+`
		FROM api_webhook_receipt
		WHERE id = $1::uuid
	`, id))
}

func (s *PostgresReceiptStore) receiptByIDForUpdate(ctx context.Context, tx db.Tx, id string) (WebhookReceipt, error) {
	return scanReceipt(tx.QueryRow(ctx, `
		SELECT `+receiptColumns()+`
		FROM api_webhook_receipt
		WHERE id = $1::uuid
		FOR UPDATE
	`, id))
}

func prepareReceipt(receipt WebhookReceipt) WebhookReceipt {
	if receipt.ID == "" {
		receipt.ID, _ = api.ResolveRequestID("")
	}
	if receipt.RequestID == "" {
		receipt.RequestID, _ = api.ResolveRequestID("")
	}
	if receipt.ReceivedAt.IsZero() {
		receipt.ReceivedAt = time.Now().UTC()
	}
	return receipt
}

func receiptColumns() string {
	return `
		id::text,
		provider,
		COALESCE(provider_event_id, ''),
		raw_body_hash,
		signature_status,
		provider_account_ref,
		COALESCE(resolved_tenant_id::text, ''),
		COALESCE(object_ref_type, ''),
		COALESCE(object_ref_id, ''),
		state,
		COALESCE(error_code, ''),
		request_id::text,
		received_at,
		COALESCE(processed_at, '0001-01-01 00:00:00+00'::timestamptz)
	`
}

func scanReceipt(row db.Row) (WebhookReceipt, error) {
	var receipt WebhookReceipt
	err := row.Scan(
		&receipt.ID,
		&receipt.Provider,
		&receipt.ProviderEventID,
		&receipt.RawBodyHash,
		&receipt.SignatureStatus,
		&receipt.ProviderAccountRef,
		&receipt.ResolvedTenantID,
		&receipt.ObjectRefType,
		&receipt.ObjectRefID,
		&receipt.State,
		&receipt.ErrorCode,
		&receipt.RequestID,
		&receipt.ReceivedAt,
		&receipt.ProcessedAt,
	)
	return receipt, err
}

func nullableTime(value time.Time) any {
	if value.IsZero() {
		return nil
	}
	return value
}
