package audit

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zapna/core/internal/db"
)

var ErrAuditStoreUnavailable = errors.New("audit store unavailable")

type PostgresWriter struct {
	DB db.Beginner
}

type SecurityEventTxWriter interface {
	WriteSecurityEventTx(ctx context.Context, tx db.Tx, event SecurityEvent) error
}

func NewPostgresWriter(database db.Beginner) *PostgresWriter {
	return &PostgresWriter{DB: database}
}

func (w *PostgresWriter) WriteAudit(ctx context.Context, entry Entry) error {
	if w == nil || w.DB == nil {
		return ErrAuditStoreUnavailable
	}
	entry.TenantID = strings.TrimSpace(entry.TenantID)
	if entry.TenantID == db.PlatformTenantID {
		return db.WithPlatformGlobal(ctx, w.DB, db.PlatformContext{
			TenantID:  db.PlatformTenantID,
			Action:    strings.TrimSpace(entry.Action),
			RequestID: entry.RequestID,
			ActorID:   entry.ActorID,
		}, func(ctx context.Context, tx db.Tx) error {
			return w.WriteAuditTx(ctx, tx, entry)
		})
	}
	return db.WithTenant(ctx, w.DB, db.TenantContext{
		TenantID:  entry.TenantID,
		RequestID: entry.RequestID,
		ActorID:   entry.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		return w.WriteAuditTx(ctx, tx, entry)
	})
}

func (w *PostgresWriter) WriteAuditTx(ctx context.Context, tx db.Tx, entry Entry) error {
	if w == nil || tx == nil {
		return ErrAuditStoreUnavailable
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	if entry.RetentionClass == "" {
		entry.RetentionClass = RetentionClassSecurity
	}
	id, err := newUUID()
	if err != nil {
		return err
	}
	safeOld, err := jsonOrNil(entry.SafeOld)
	if err != nil {
		return err
	}
	safeNew, err := jsonOrNil(entry.SafeNew)
	if err != nil {
		return err
	}
	safeDiff, err := jsonOrNil(entry.SafeDiff)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
			INSERT INTO api_audit_log (
				id, tenant_id, request_id, trace_id, actor_type, actor_id, capability,
				action, target_type, target_id, decision, reason, idempotency_scope,
				idempotency_key, safe_old, safe_new, safe_diff, ip_hash,
				user_agent_hash, device_hash, retention_class, created_at
			)
			VALUES (
				$1, $2, $3, $4, $5, $6, $7,
				$8, $9, $10, $11, $12, $13,
				$14, $15::jsonb, $16::jsonb, $17::jsonb, $18,
				$19, $20, $21, $22
			)
		`, id, entry.TenantID, entry.RequestID, entry.TraceID, entry.ActorType, entry.ActorID, entry.Capability,
		entry.Action, entry.TargetType, entry.TargetID, entry.Decision, entry.Reason, entry.IdempotencyScope,
		entry.IdempotencyKey, safeOld, safeNew, safeDiff, entry.IPHash,
		entry.UserAgentHash, entry.DeviceHash, entry.RetentionClass, entry.CreatedAt)
	return err
}

func (w *PostgresWriter) WriteSecurityEvent(ctx context.Context, event SecurityEvent) error {
	if w == nil || w.DB == nil {
		return ErrAuditStoreUnavailable
	}
	prepared, safePayload, err := prepareSecurityEvent(event)
	if err != nil {
		return err
	}

	write := func(ctx context.Context, tx db.Tx) error {
		return insertSecurityEvent(ctx, tx, prepared, safePayload)
	}

	contextActor := securityEventContextActor(prepared.ActorID)
	if prepared.TenantID != "" {
		return db.WithTenant(ctx, w.DB, db.TenantContext{
			TenantID:  prepared.TenantID,
			RequestID: prepared.RequestID,
			ActorID:   contextActor,
		}, write)
	}
	return db.WithPlatformGlobal(ctx, w.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "auth.security_event.write",
		RequestID: prepared.RequestID,
		ActorID:   contextActor,
	}, write)
}

func (w *PostgresWriter) WriteSecurityEventTx(ctx context.Context, tx db.Tx, event SecurityEvent) error {
	if w == nil || tx == nil {
		return ErrAuditStoreUnavailable
	}
	prepared, safePayload, err := prepareSecurityEvent(event)
	if err != nil {
		return err
	}
	return insertSecurityEvent(ctx, tx, prepared, safePayload)
}

func (w *MemorySecurityEventWriter) WriteSecurityEventTx(ctx context.Context, _ db.Tx, event SecurityEvent) error {
	return w.WriteSecurityEvent(ctx, event)
}

func RequiredSecurityEventWriteTx(ctx context.Context, writer SecurityEventTxWriter, tx db.Tx, event SecurityEvent) error {
	if err := ValidateSecurityEvent(event); err != nil {
		return err
	}
	if writer == nil || tx == nil {
		return fmt.Errorf("%w: %v", ErrAuditWriteFailed, ErrAuditStoreUnavailable)
	}
	if err := writer.WriteSecurityEventTx(ctx, tx, event); err != nil {
		return fmt.Errorf("%w: %v", ErrAuditWriteFailed, err)
	}
	return nil
}

func prepareSecurityEvent(event SecurityEvent) (SecurityEvent, string, error) {
	if event.EventID == "" {
		id, err := newUUID()
		if err != nil {
			return SecurityEvent{}, "", err
		}
		event.EventID = id
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now().UTC()
	}
	if err := ValidateSecurityEvent(event); err != nil {
		return SecurityEvent{}, "", err
	}
	safePayload, err := jsonOrNil(event.Payload)
	if err != nil {
		return SecurityEvent{}, "", err
	}
	return event, stringOrEmpty(safePayload), nil
}

func insertSecurityEvent(ctx context.Context, tx db.Tx, event SecurityEvent, safePayload string) error {
	if err := db.New(tx).CreateAuthSecurityEvent(ctx, db.CreateAuthSecurityEventParams{
		EventID:                  event.EventID,
		SchemaVersion:            event.SchemaVersion,
		EventName:                event.EventName,
		TenantID:                 nullableSQLString(event.TenantID),
		ActorID:                  nullableSQLString(event.ActorID),
		SessionID:                nullableSQLString(event.SessionID),
		DeviceBindingID:          nullableSQLString(event.DeviceBindingID),
		PhoneHMAC:                event.PhoneHMAC,
		IPHash:                   event.IPHash,
		ActionKey:                nullableSQLString(event.ActionKey),
		TargetHash:               nullableSQLString(event.TargetHash),
		CaseID:                   nullableSQLString(event.CaseID),
		RequestID:                event.RequestID,
		IdempotencyRecordRefHash: event.IdempotencyRecordRefHash,
		Result:                   event.Result,
		ReasonCode:               event.ReasonCode,
		RiskLevel:                event.RiskLevel,
		SafePayload:              safePayload,
		CreatedAt:                event.CreatedAt,
	}); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, "SELECT set_config('app.auth_security_event_written', $1, true)", event.EventID)
	return err
}

func jsonOrNil(value map[string]any) (any, error) {
	if len(value) == 0 {
		return nil, nil
	}
	body, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return string(body), nil
}

func nullableSQLString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func stringOrEmpty(value any) string {
	if value == nil {
		return ""
	}
	if typed, ok := value.(string); ok {
		return typed
	}
	return ""
}

func securityEventContextActor(actorID string) string {
	if actorID != "" {
		return actorID
	}
	return "service:auth-security-event-writer"
}

func newUUID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	encoded := make([]byte, 32)
	hex.Encode(encoded, bytes[:])
	return string(encoded[0:8]) + "-" +
		string(encoded[8:12]) + "-" +
		string(encoded[12:16]) + "-" +
		string(encoded[16:20]) + "-" +
		string(encoded[20:32]), nil
}
