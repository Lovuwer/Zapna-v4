package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/db"
)

type AuditWriteHealth struct {
	RequestID   string
	Action      string
	Decision    string
	ContainsPII bool
	SafeDiff    map[string]string
}

type AuditWriteHealthOptions struct {
	RequestID string
}

type AuditWriteHealthResult struct {
	Writable    bool
	GeneratedAt time.Time
	Proof       AuditWriteHealth
}

type AuditWriteHealthStore interface {
	RecordAuditWriteHealth(context.Context, AuditWriteHealth) error
}

type AuditWriteHealthJob struct {
	Store AuditWriteHealthStore
	Now   func() time.Time
}

var (
	ErrAuditWriteHealthStoreRequired = errors.New("audit write health store required")
	ErrAuditWriteHealthContainsPII   = errors.New("audit write health probe must not contain PII")
)

func AuditWriteHealthProbe(requestID string) AuditWriteHealth {
	return AuditWriteHealth{
		RequestID: requestID,
		Action:    "api.audit_write_health",
		Decision:  "system",
		SafeDiff:  map[string]string{"probe": "audit_sink_writable"},
	}
}

func (j AuditWriteHealthJob) Run(ctx context.Context, options AuditWriteHealthOptions) (AuditWriteHealthResult, error) {
	if j.Store == nil {
		return AuditWriteHealthResult{}, ErrAuditWriteHealthStoreRequired
	}
	requestID, _ := api.ResolveRequestID(options.RequestID)
	proof := AuditWriteHealthProbe(requestID)
	if proof.ContainsPII {
		return AuditWriteHealthResult{}, ErrAuditWriteHealthContainsPII
	}
	if err := j.Store.RecordAuditWriteHealth(ctx, proof); err != nil {
		return AuditWriteHealthResult{}, err
	}
	now := time.Now().UTC()
	if j.Now != nil {
		now = j.Now().UTC()
	}
	return AuditWriteHealthResult{Writable: true, GeneratedAt: now, Proof: proof}, nil
}

type PostgresAuditWriteHealthStore struct {
	DB any
}

func NewPostgresAuditWriteHealthStore(database any) PostgresAuditWriteHealthStore {
	return PostgresAuditWriteHealthStore{DB: database}
}

func (s PostgresAuditWriteHealthStore) RecordAuditWriteHealth(ctx context.Context, proof AuditWriteHealth) error {
	if s.DB == nil {
		return ErrAuditWriteHealthStoreRequired
	}
	if proof.ContainsPII {
		return ErrAuditWriteHealthContainsPII
	}
	requestID, _ := api.ResolveRequestID(proof.RequestID)
	auditID, _ := api.ResolveRequestID("")
	safeDiff, err := json.Marshal(proof.SafeDiff)
	if err != nil {
		return err
	}
	return db.WithPlatformGlobal(ctx, s.DB, db.PlatformContext{
		TenantID:  db.PlatformTenantID,
		Action:    "api.audit_write_health",
		RequestID: requestID,
		ActorID:   "service:audit-write-health",
	}, func(ctx context.Context, tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			INSERT INTO api_audit_log (
				id, tenant_id, request_id, actor_type, actor_id, capability, action,
				target_type, target_id, decision, reason, safe_diff, retention_class, created_at
			)
			VALUES (
				$1::uuid, $2::uuid, $3::uuid, 'system', 'service:audit-write-health',
				'api.audit_write_health', 'api.audit_write_health', 'audit_sink',
				'audit_write_health', 'system', 'readiness_probe', $4::jsonb, 'operational_audit', now()
			)
		`, auditID, db.PlatformTenantID, requestID, string(safeDiff))
		return err
	})
}
