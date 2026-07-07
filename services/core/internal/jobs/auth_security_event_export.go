package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zapna/core/internal/idempotency"
)

type AuthSecurityEventExportInput struct {
	Cursor      string
	WindowStart time.Time
	WindowEnd   time.Time
}

type AuthSecurityEventExportResult struct {
	IdempotencyKey string
	Exported       bool
	Retry          AuthJobRetryPolicy
}

type AuthSecurityEventExportStore interface {
	ExportAuthSecurityEvents(context.Context, AuthSecurityEventExportInput) error
	AdvanceAuthSecurityEventCursor(context.Context, AuthSecurityEventExportInput) error
	DeleteExportedAuthSecurityEvents(context.Context, AuthSecurityEventExportInput) error
}

type AuthSecurityEventExportJob struct {
	Store            AuthSecurityEventExportStore
	IdempotencyStore idempotency.Store
	Options          WorkerRunOptions
}

func (j AuthSecurityEventExportJob) Run(ctx context.Context, input AuthSecurityEventExportInput) (AuthSecurityEventExportResult, error) {
	descriptor := authJobDescriptorByName("auth_security_event_export")
	if !safeOpaqueIdentifier(input.Cursor) || input.WindowStart.IsZero() || !input.WindowEnd.After(input.WindowStart) {
		return AuthSecurityEventExportResult{}, ErrUnsafeAuthJobPayload
	}
	if j.Store == nil {
		return AuthSecurityEventExportResult{}, errors.New("auth security event export store is required")
	}
	result := AuthSecurityEventExportResult{
		IdempotencyKey: fmt.Sprintf("%s/%s/%s", input.Cursor, input.WindowStart.UTC().Format(time.RFC3339), input.WindowEnd.UTC().Format(time.RFC3339)),
		Retry:          descriptor.Retry,
	}
	err := runPlatformAuthJob(ctx, j.IdempotencyStore, j.Options, "auth.security_event_export.v1", result.IdempotencyKey, descriptor.Name, input, &result, func(unitCtx context.Context) error {
		if err := j.Store.ExportAuthSecurityEvents(unitCtx, input); err != nil {
			return err
		}
		if err := j.Store.AdvanceAuthSecurityEventCursor(unitCtx, input); err != nil {
			return err
		}
		result.Exported = true
		return nil
	})
	if err != nil {
		return AuthSecurityEventExportResult{}, err
	}
	return result, nil
}
