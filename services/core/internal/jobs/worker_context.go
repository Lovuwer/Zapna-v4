package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
)

var (
	ErrSpoofedTenant                   = errors.New("worker payload tenant does not match server-owned source tenant")
	ErrInvalidWorkerSource             = errors.New("worker source could not derive tenant")
	ErrWorkerIdempotencyRequired       = errors.New("worker idempotency scope, key, and durable store are required")
	ErrWorkerIdempotencyInProgress     = errors.New("worker idempotency record is already in progress")
	ErrWorkerIdempotencyKeyReuse       = errors.New("worker idempotency key reused with different source payload")
	defaultWorkerIdempotencyReplayBody = []byte(`{"worker_processed":true}`)
)

type SourceRef struct {
	Type string
	ID   string
}

type WorkerPayload struct {
	Source           SourceRef
	IdempotencyScope string
	IdempotencyKey   string
	ClaimedTenantID  string
}

type ResolvedSource struct {
	TenantID string
	ObjectID string
}

type SourceResolver interface {
	ResolveSource(context.Context, SourceRef) (ResolvedSource, error)
}

type SourceResolverFunc func(context.Context, SourceRef) (ResolvedSource, error)

func (f SourceResolverFunc) ResolveSource(ctx context.Context, source SourceRef) (ResolvedSource, error) {
	return f(ctx, source)
}

type WorkerContext struct {
	RequestID        string
	Traceparent      string
	ActorID          string
	Reason           string
	IdempotencyScope string
	IdempotencyKey   string
}

type WorkerRunOptions struct {
	RequestID        string
	Traceparent      string
	ActorID          string
	Reason           string
	IdempotencyStore idempotency.Store
	AuditWriter      audit.Writer
	IdempotencyTTL   time.Duration
	Now              func() time.Time
}

type TenantWork struct {
	TenantID         string
	RequestID        string
	ActorID          string
	Reason           string
	IdempotencyScope string
	IdempotencyKey   string
	SourceType       string
	SourceID         string
	ResolvedObjectID string
}

type TenantRunner interface {
	WithTenant(context.Context, TenantWork, func(context.Context) error) error
}

type WorkerProcessor interface {
	ProcessWorker(context.Context, WorkerContext, ResolvedSource) error
}

type WorkerProcessorFunc func(context.Context, WorkerContext, ResolvedSource) error

func (f WorkerProcessorFunc) ProcessWorker(ctx context.Context, wc WorkerContext, source ResolvedSource) error {
	return f(ctx, wc, source)
}

func RunWorkerUnit(ctx context.Context, payload WorkerPayload, resolver SourceResolver, runner TenantRunner, processor WorkerProcessor, options WorkerRunOptions) error {
	if resolver == nil || runner == nil || processor == nil {
		return ErrInvalidWorkerSource
	}
	source, err := resolver.ResolveSource(ctx, payload.Source)
	if err != nil {
		return err
	}
	if source.TenantID == "" {
		return ErrInvalidWorkerSource
	}
	if payload.ClaimedTenantID != "" && payload.ClaimedTenantID != source.TenantID {
		return ErrSpoofedTenant
	}

	requestID, _ := api.ResolveRequestID(options.RequestID)
	traceparent, _ := api.ResolveTraceparent(options.Traceparent)
	actorID := options.ActorID
	if actorID == "" {
		actorID = "system:worker"
	}
	wc := WorkerContext{
		RequestID:        requestID,
		Traceparent:      traceparent,
		ActorID:          actorID,
		Reason:           options.Reason,
		IdempotencyScope: payload.IdempotencyScope,
		IdempotencyKey:   payload.IdempotencyKey,
	}
	ctx = observability.ContextWithTraceparent(ctx, traceparent)
	observability.RecordRuntimeTraceSpan(traceparent, "worker.unit", map[string]string{
		"request_id": requestID,
		"job":        payload.Source.Type,
	})
	begin, err := beginWorkerIdempotency(ctx, payload, source.TenantID, actorID, requestID, options)
	if err != nil {
		return err
	}
	switch begin.Outcome {
	case idempotency.BeginReplay:
		recordWorkerStorefrontIdempotencyReplay(payload.IdempotencyScope, "replayed")
		return recordWorkerIdempotencyAudit(ctx, payload, source.TenantID, actorID, requestID, options, "idempotency.replay", "replay", "completed_worker_run_replayed")
	case idempotency.BeginInProgress:
		recordWorkerStorefrontIdempotencyConflict(payload.IdempotencyScope, "in_progress")
		if err := recordWorkerIdempotencyAudit(ctx, payload, source.TenantID, actorID, requestID, options, "idempotency.in_progress", "deny", "same_worker_run_in_progress"); err != nil {
			return err
		}
		return ErrWorkerIdempotencyInProgress
	case idempotency.BeginKeyReuse:
		recordWorkerStorefrontIdempotencyConflict(payload.IdempotencyScope, "key_reuse")
		if err := recordWorkerIdempotencyAudit(ctx, payload, source.TenantID, actorID, requestID, options, "idempotency.key_reuse", "deny", "worker_source_hash_mismatch"); err != nil {
			return err
		}
		return ErrWorkerIdempotencyKeyReuse
	}
	work := TenantWork{
		TenantID:         source.TenantID,
		RequestID:        requestID,
		ActorID:          actorID,
		Reason:           options.Reason,
		IdempotencyScope: payload.IdempotencyScope,
		IdempotencyKey:   payload.IdempotencyKey,
		SourceType:       payload.Source.Type,
		SourceID:         payload.Source.ID,
		ResolvedObjectID: source.ObjectID,
	}
	if err := runner.WithTenant(ctx, work, func(unitCtx context.Context) error {
		if err := processor.ProcessWorker(unitCtx, wc, source); err != nil {
			if auditErr := recordWorkerIdempotencyAudit(unitCtx, payload, source.TenantID, actorID, requestID, options, "worker.failed", "deny", "worker_unit_failed"); auditErr != nil {
				return errors.Join(err, auditErr)
			}
			return err
		}
		if err := recordWorkerIdempotencyAudit(unitCtx, payload, source.TenantID, actorID, requestID, options, "worker.processed", "allow", "worker_unit_processed"); err != nil {
			return err
		}
		return completeWorkerIdempotency(unitCtx, options.IdempotencyStore, source.TenantID, payload.IdempotencyScope, payload.IdempotencyKey, 200, defaultWorkerIdempotencyReplayBody)
	}); err != nil {
		return err
	}
	return nil
}

func recordWorkerStorefrontIdempotencyReplay(scope string, outcome string) {
	_ = observability.RecordStorefrontMetric("storefront_api_idempotency_replays_total", map[string]string{
		"scope":   scope,
		"outcome": outcome,
	})
}

func recordWorkerStorefrontIdempotencyConflict(scope string, reason string) {
	_ = observability.RecordStorefrontMetric("storefront_api_idempotency_conflicts_total", map[string]string{
		"scope":  scope,
		"reason": reason,
	})
}

func RunWorkerBatch(ctx context.Context, payloads []WorkerPayload, resolver SourceResolver, runner TenantRunner, processor WorkerProcessor, options WorkerRunOptions) error {
	for _, payload := range payloads {
		if err := RunWorkerUnit(ctx, payload, resolver, runner, processor, options); err != nil {
			return err
		}
	}
	return nil
}

func beginWorkerIdempotency(ctx context.Context, payload WorkerPayload, tenantID string, actorID string, requestID string, options WorkerRunOptions) (idempotency.BeginResult, error) {
	if payload.IdempotencyScope == "" || payload.IdempotencyKey == "" || options.IdempotencyStore == nil {
		return idempotency.BeginResult{}, ErrWorkerIdempotencyRequired
	}
	requestHash, err := WorkerIdempotencyRequestHash(payload, tenantID, actorID)
	if err != nil {
		return idempotency.BeginResult{}, err
	}
	now := time.Now
	if options.Now != nil {
		now = options.Now
	}
	ttl := options.IdempotencyTTL
	if ttl == 0 {
		ttl = 24 * time.Hour
	}
	return options.IdempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    tenantID,
		Scope:       payload.IdempotencyScope,
		Key:         payload.IdempotencyKey,
		RequestHash: requestHash,
		ActorType:   "worker",
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   now().UTC().Add(ttl),
	})
}

func WorkerIdempotencyRequestHash(payload WorkerPayload, tenantID string, actorID string) (string, error) {
	body, err := json.Marshal(map[string]string{
		"source_type": payload.Source.Type,
		"source_id":   payload.Source.ID,
	})
	if err != nil {
		return "", err
	}
	return idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:      "WORKER",
		Path:        "/_worker/" + payload.Source.Type,
		Body:        body,
		ActorType:   "worker",
		ActorID:     actorID,
		TenantID:    tenantID,
		OperationID: payload.IdempotencyScope,
		Scope:       payload.IdempotencyScope,
	})
}

func recordWorkerIdempotencyAudit(ctx context.Context, payload WorkerPayload, tenantID string, actorID string, requestID string, options WorkerRunOptions, action string, decision string, reason string) error {
	startedAt := time.Now()
	observability.RecordRuntimeTraceSpan(observability.TraceparentFromContext(ctx), "api.audit_write", map[string]string{
		"request_id":  requestID,
		"audit_event": action,
	})
	entry := audit.Entry{
		TenantID:          tenantID,
		RequestID:         requestID,
		ActorType:         "worker",
		ActorID:           actorID,
		Capability:        payload.IdempotencyScope,
		Action:            action,
		TargetType:        "idempotency_record",
		Decision:          decision,
		Reason:            reason,
		IdempotencyScope:  payload.IdempotencyScope,
		IdempotencyKey:    audit.SafeIdempotencyReference(payload.IdempotencyKey),
		SafeDiff:          map[string]any{"source_type": payload.Source.Type},
		RetentionClass:    audit.RetentionClassSecurity,
		CreatedAt:         time.Now().UTC(),
		OperationID:       payload.IdempotencyScope,
		HighRiskAbortable: true,
	}
	err := requiredWorkerAuditWrite(ctx, options.AuditWriter, entry)
	_ = observability.RecordStorefrontHistogram("storefront_api_audit_write_duration_seconds_bucket", map[string]string{
		"event_class": "worker",
	}, time.Since(startedAt).Seconds())
	_ = observability.RecordStorefrontMetric("storefront_api_audit_events_total", map[string]string{
		"event_class": "worker",
		"risk":        "high",
	})
	if err != nil {
		_ = observability.RecordStorefrontMetric("storefront_api_audit_write_failures_total", map[string]string{
			"event_class": "worker",
		})
	}
	return err
}

type workerAuditTxWriter interface {
	WriteAuditTx(context.Context, db.Tx, audit.Entry) error
}

func requiredWorkerAuditWrite(ctx context.Context, writer audit.Writer, entry audit.Entry) error {
	if tx, ok := TxFromContext(ctx); ok {
		if txWriter, ok := writer.(workerAuditTxWriter); ok {
			if err := audit.ValidateEntry(entry); err != nil {
				return err
			}
			if err := txWriter.WriteAuditTx(ctx, tx, entry); err != nil {
				if entry.HighRiskAbortable {
					return fmt.Errorf("%w: %v", audit.ErrAuditWriteFailed, err)
				}
				return nil
			}
			return nil
		}
	}
	return audit.RequiredWrite(ctx, writer, entry)
}

type workerIdempotencyTxCompleter interface {
	CompleteTx(context.Context, db.Tx, string, string, string, int, []byte) error
}

func completeWorkerIdempotency(ctx context.Context, store idempotency.Store, tenantID string, scope string, key string, status int, body []byte) error {
	if tx, ok := TxFromContext(ctx); ok {
		if txStore, ok := store.(workerIdempotencyTxCompleter); ok {
			return txStore.CompleteTx(ctx, tx, tenantID, scope, key, status, body)
		}
	}
	return store.Complete(ctx, tenantID, scope, key, status, body)
}

type DBTenantRunner struct {
	Beginner any
}

func (r DBTenantRunner) WithTenant(ctx context.Context, work TenantWork, fn func(context.Context) error) error {
	return db.WithTenant(ctx, r.Beginner, db.TenantContext{
		TenantID:  work.TenantID,
		RequestID: work.RequestID,
		ActorID:   work.ActorID,
	}, func(unitCtx context.Context, tx db.Tx) error {
		return fn(context.WithValue(unitCtx, tenantTxContextKey{}, tx))
	})
}

type tenantTxContextKey struct{}

func TxFromContext(ctx context.Context) (db.Tx, bool) {
	tx, ok := ctx.Value(tenantTxContextKey{}).(db.Tx)
	return tx, ok
}
