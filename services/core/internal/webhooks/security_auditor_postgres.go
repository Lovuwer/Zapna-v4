package webhooks

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/db"
)

type PostgresProviderSecurityAuditor struct {
	db  any
	now func() time.Time
}

func NewPostgresProviderSecurityAuditor(database any) PostgresProviderSecurityAuditor {
	return PostgresProviderSecurityAuditor{db: database, now: time.Now}
}

func (a PostgresProviderSecurityAuditor) RecordProviderSecurity(ctx context.Context, event SecurityAuditEvent) error {
	if a.db == nil ||
		event.Provider == "" ||
		event.ProviderAccountRef == "" ||
		event.RequestID == "" ||
		event.Code == "" {
		return ErrSecurityAuditorRequired
	}
	at := event.At
	if at.IsZero() {
		at = a.now().UTC()
	}
	write := func(ctx context.Context, tx db.Tx) error {
		return a.recordProviderSecurityTx(ctx, tx, event, at)
	}
	if event.TenantID != "" {
		return db.WithTenant(ctx, a.db, db.TenantContext{
			TenantID:  event.TenantID,
			RequestID: event.RequestID,
			ActorID:   providerSecurityAuditActor,
		}, write)
	}
	return db.WithPlatformGlobal(ctx, a.db, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "webhook.provider_security.audit",
		RequestID: event.RequestID,
		ActorID:   providerSecurityAuditActor,
	}, write)
}

const providerSecurityAuditActor = "service:webhook-security-auditor"

func (a PostgresProviderSecurityAuditor) recordProviderSecurityTx(ctx context.Context, tx db.Tx, event SecurityAuditEvent, at time.Time) error {
	auditID, _ := api.ResolveRequestID("")
	tenantID := event.TenantID
	if tenantID == "" {
		tenantID = db.PlatformTenantID
	}
	safeNew, err := json.Marshal(map[string]any{
		"provider":             event.Provider,
		"provider_account_ref": event.ProviderAccountRef,
		"code":                 event.Code,
		"privacy_class":        "internal_operational",
	})
	if err != nil {
		return fmt.Errorf("build provider security audit payload: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO api_audit_log (
			id, tenant_id, request_id, actor_type, actor_id, capability, action,
			target_type, target_id, decision, reason, safe_new, retention_class, created_at
		)
		VALUES (
			$1::uuid, $2::uuid, $3::uuid, 'system', $4, 'provider.webhook.security.audit', $5,
			'provider_webhook', $6, 'deny', $7, $8::jsonb, 'security', $9
		)
	`, auditID,
		tenantID,
		event.RequestID,
		providerSecurityAuditActor,
		event.Code,
		event.Provider+"/"+event.ProviderAccountRef,
		event.Code,
		string(safeNew),
		at,
	)
	return err
}
