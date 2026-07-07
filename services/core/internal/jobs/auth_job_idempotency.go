package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

var (
	ErrAuthJobIdempotencyStoreRequired = errors.New("auth job idempotency store is required")
	ErrAuthJobIdempotencyKeyReuse      = errors.New("idempotency.key_reuse")
	ErrAuthJobIdempotencyInProgress    = errors.New("idempotency.in_progress")
)

const authJobIdempotencyTTL = 24 * time.Hour

type authJobFingerprint struct {
	SourceType       string `json:"source_type"`
	SourceID         string `json:"source_id"`
	ResolvedObjectID string `json:"resolved_object_id,omitempty"`
	Reason           string `json:"reason"`
}

func NewDBAuthTenantContext(resolver SourceResolver, beginner db.Beginner, options WorkerRunOptions) AuthTenantContext {
	return AuthTenantContext{
		Resolver:         resolver,
		Runner:           DBTenantRunner{Beginner: beginner},
		IdempotencyStore: idempotency.NewPostgresStore(beginner),
		Options:          options,
	}
}

func (tenant AuthTenantContext) run(ctx context.Context, input authTenantWorkInput, fn func(context.Context) error) error {
	return tenant.runResult(ctx, input, nil, fn)
}

func (tenant AuthTenantContext) runResult(ctx context.Context, input authTenantWorkInput, result any, fn func(context.Context) error) error {
	if tenant.Resolver == nil || tenant.Runner == nil {
		return ErrInvalidWorkerSource
	}
	if tenant.IdempotencyStore == nil {
		return ErrAuthJobIdempotencyStoreRequired
	}
	source, err := tenant.Resolver.ResolveSource(ctx, SourceRef{Type: input.SourceType, ID: input.SourceID})
	if err != nil {
		return err
	}
	if source.TenantID == "" {
		return ErrInvalidWorkerSource
	}

	options := tenant.Options
	if options.Reason == "" {
		options.Reason = input.Reason
	}
	requestID, _ := api.ResolveRequestID(options.RequestID)
	actorID := options.ActorID
	if actorID == "" {
		actorID = "system:worker"
	}

	requestHash, err := authJobRequestHash(input, source, actorID)
	if err != nil {
		return err
	}
	begin, err := tenant.IdempotencyStore.Begin(ctx, idempotency.Record{
		TenantID:    source.TenantID,
		Scope:       input.IdempotencyScope,
		Key:         input.IdempotencyKey,
		RequestHash: requestHash,
		ActorType:   "service",
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   tenant.now().Add(authJobIdempotencyTTL),
	})
	if err != nil {
		return err
	}
	switch begin.Outcome {
	case idempotency.BeginReplay:
		if result != nil {
			if err := json.Unmarshal(begin.Record.ResponseBody, result); err != nil {
				return err
			}
		}
		return nil
	case idempotency.BeginKeyReuse:
		return ErrAuthJobIdempotencyKeyReuse
	case idempotency.BeginInProgress:
		return ErrAuthJobIdempotencyInProgress
	case idempotency.BeginStarted:
	default:
		return ErrAuthJobIdempotencyInProgress
	}

	work := TenantWork{
		TenantID:         source.TenantID,
		RequestID:        requestID,
		ActorID:          actorID,
		Reason:           options.Reason,
		IdempotencyScope: input.IdempotencyScope,
		IdempotencyKey:   input.IdempotencyKey,
		SourceType:       input.SourceType,
		SourceID:         input.SourceID,
		ResolvedObjectID: source.ObjectID,
	}
	if err := tenant.Runner.WithTenant(ctx, work, func(unitCtx context.Context) error {
		return fn(unitCtx)
	}); err != nil {
		return err
	}

	body := []byte(`{}`)
	if result != nil {
		body, err = json.Marshal(result)
		if err != nil {
			return err
		}
	}
	return tenant.IdempotencyStore.Complete(ctx, source.TenantID, input.IdempotencyScope, input.IdempotencyKey, 200, body)
}

func runPlatformAuthJob(ctx context.Context, store idempotency.Store, options WorkerRunOptions, scope string, key string, jobName string, fingerprint any, result any, fn func(context.Context) error) error {
	if store == nil {
		return ErrAuthJobIdempotencyStoreRequired
	}
	requestID, _ := api.ResolveRequestID(options.RequestID)
	actorID := options.ActorID
	if actorID == "" {
		actorID = "system:worker"
	}
	requestHash, err := platformAuthJobRequestHash(scope, jobName, fingerprint, actorID)
	if err != nil {
		return err
	}
	begin, err := store.Begin(ctx, idempotency.Record{
		TenantID:    db.PlatformTenantID,
		Scope:       scope,
		Key:         key,
		RequestHash: requestHash,
		ActorType:   "service",
		ActorID:     actorID,
		RequestID:   requestID,
		ExpiresAt:   time.Now().UTC().Add(authJobIdempotencyTTL),
	})
	if err != nil {
		return err
	}
	switch begin.Outcome {
	case idempotency.BeginReplay:
		if result != nil {
			if err := json.Unmarshal(begin.Record.ResponseBody, result); err != nil {
				return err
			}
		}
		return nil
	case idempotency.BeginKeyReuse:
		return ErrAuthJobIdempotencyKeyReuse
	case idempotency.BeginInProgress:
		return ErrAuthJobIdempotencyInProgress
	case idempotency.BeginStarted:
	default:
		return ErrAuthJobIdempotencyInProgress
	}

	if err := fn(ctx); err != nil {
		return err
	}
	body := []byte(`{}`)
	if result != nil {
		body, err = json.Marshal(result)
		if err != nil {
			return err
		}
	}
	return store.Complete(ctx, db.PlatformTenantID, scope, key, 200, body)
}

func authJobRequestHash(input authTenantWorkInput, source ResolvedSource, actorID string) (string, error) {
	fingerprint := authJobFingerprint{
		SourceType:       input.SourceType,
		SourceID:         input.SourceID,
		ResolvedObjectID: source.ObjectID,
		Reason:           input.Reason,
	}
	body, err := json.Marshal(fingerprint)
	if err != nil {
		return "", err
	}
	return idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:      "JOB",
		Path:        "/internal/jobs/" + safeJobPath(input.Reason),
		Body:        body,
		ActorID:     actorID,
		ActorType:   "service",
		TenantID:    source.TenantID,
		OperationID: input.Reason,
		Scope:       input.IdempotencyScope,
	})
}

func platformAuthJobRequestHash(scope string, jobName string, fingerprint any, actorID string) (string, error) {
	body, err := json.Marshal(fingerprint)
	if err != nil {
		return "", err
	}
	return idempotency.CanonicalRequestHash(idempotency.HashInput{
		Method:      "JOB",
		Path:        "/internal/jobs/" + safeJobPath(jobName),
		Body:        body,
		ActorID:     actorID,
		ActorType:   "service",
		TenantID:    db.PlatformTenantID,
		OperationID: jobName,
		Scope:       scope,
	})
}

func safeJobPath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "unknown"
	}
	return strings.ReplaceAll(value, " ", "_")
}

func (tenant AuthTenantContext) now() time.Time {
	return time.Now().UTC()
}
