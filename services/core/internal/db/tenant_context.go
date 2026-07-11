package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zapna/core/internal/observability"
)

const PlatformTenantID = "00000000-0000-0000-0000-000000000000"

const tenantScopeRestoreTimeout = 5 * time.Second

type Beginner interface{}

type Tx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type TenantContext struct {
	TenantID           string
	CandidateTenantIDs []string
	RequestID          string
	ActorID            string
}

type PlatformContext struct {
	TenantID  string
	Action    string
	RequestID string
	ActorID   string
}

var rlsForceTelemetry struct {
	mu       sync.Mutex
	recorded bool
}

type rlsForceSample struct {
	table  string
	forced bool
}

type codedError struct {
	code string
	err  error
}

func (e codedError) Error() string {
	return e.err.Error()
}

func (e codedError) Unwrap() error {
	return e.err
}

func ErrorCode(err error) string {
	var coded codedError
	if errors.As(err, &coded) {
		return coded.code
	}
	return ""
}

func WithTenant(ctx context.Context, beginner any, tenant TenantContext, fn func(context.Context, Tx) error) error {
	tenantID, err := normalizedTenantScopeID(tenant.TenantID)
	if err != nil {
		recordRLSDenial("tenant_context", "validate")
		return err
	}
	if ambiguousTenant(tenantID, tenant.CandidateTenantIDs) {
		recordRLSDenial("tenant_context", "validate")
		return codedError{code: "tenant.context_ambiguous", err: errors.New("tenant context is ambiguous")}
	}
	if tenant.RequestID == "" || tenant.ActorID == "" {
		recordRLSDenial("tenant_context", "validate")
		return codedError{code: "tenant.required", err: errors.New("request and actor context are required")}
	}
	return withLocalSettings(ctx, beginner, tenantID, tenant.RequestID, tenant.ActorID, "", fn)
}

// WithTenantScopeTx temporarily narrows a caller-owned transaction to one
// tenant and restores its prior tenant context before returning. A platform
// caller must already carry an audited platform action; request, actor, and
// platform-action settings remain unchanged.
func WithTenantScopeTx(ctx context.Context, tx Tx, tenantID string, fn func(context.Context, Tx) error) (err error) {
	if tx == nil || fn == nil {
		return codedError{code: "tenant.required", err: errors.New("tenant transaction and callback are required")}
	}
	normalizedTenantID, err := normalizedTenantScopeID(tenantID)
	if err != nil {
		recordRLSDenial("tenant_context", "switch_tx")
		return err
	}

	var previous sql.NullString
	var platformAction sql.NullString
	if err := tx.QueryRow(ctx, `SELECT
		current_setting('app.tenant_id', true),
		current_setting('app.platform_action', true)`).Scan(&previous, &platformAction); err != nil {
		return fmt.Errorf("read prior tenant transaction context: %w", err)
	}
	previousTenantID, err := normalizedTransactionTenantID(previous)
	if err != nil {
		recordRLSDenial("tenant_context", "switch_tx")
		return err
	}
	if previousTenantID != PlatformTenantID && previousTenantID != normalizedTenantID {
		recordRLSDenial("tenant_context", "switch_tx")
		return codedError{
			code: "tenant.context_ambiguous",
			err:  errors.New("caller transaction cannot switch between tenant scopes"),
		}
	}
	if previousTenantID == PlatformTenantID && (!platformAction.Valid || strings.TrimSpace(platformAction.String) == "") {
		recordRLSDenial("tenant_context", "switch_tx")
		return codedError{
			code: "tenant.context_ambiguous",
			err:  errors.New("platform caller transaction requires an audited action"),
		}
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", normalizedTenantID); err != nil {
		return fmt.Errorf("set tenant transaction context: %w", err)
	}

	defer func() {
		restoreCtx, cancelRestore := context.WithTimeout(context.WithoutCancel(ctx), tenantScopeRestoreTimeout)
		defer cancelRestore()
		_, restoreErr := tx.Exec(restoreCtx, "SELECT set_config('app.tenant_id', $1, true)", previousTenantID)
		if restoreErr != nil {
			err = errors.Join(err, fmt.Errorf("restore tenant transaction context: %w", restoreErr))
		}
	}()
	return fn(ctx, tx)
}

func WithPlatformGlobal(ctx context.Context, beginner any, platform PlatformContext, fn func(context.Context, Tx) error) error {
	if platform.TenantID != PlatformTenantID || platform.Action == "" || platform.RequestID == "" || platform.ActorID == "" {
		recordRLSDenial("platform_context", "validate")
		return codedError{code: "tenant.context_ambiguous", err: errors.New("platform global context requires sentinel tenant, request, actor, and audited action")}
	}
	return withLocalSettings(ctx, beginner, platform.TenantID, platform.RequestID, platform.ActorID, platform.Action, fn)
}

func ambiguousTenant(selected string, candidates []string) bool {
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate) == "" {
			continue
		}
		normalized, err := normalizedTenantScopeID(candidate)
		if err != nil || normalized != selected {
			return true
		}
	}
	return false
}

func normalizedTenantScopeID(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", codedError{code: "tenant.required", err: errors.New("tenant context is required")}
	}
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return "", codedError{code: "tenant.required", err: errors.New("tenant context must be a UUID")}
	}
	normalized := parsed.String()
	if normalized == PlatformTenantID {
		return "", codedError{code: "tenant.context_ambiguous", err: errors.New("platform sentinel tenant requires audited platform context")}
	}
	return normalized, nil
}

func normalizedTransactionTenantID(value sql.NullString) (string, error) {
	if !value.Valid || strings.TrimSpace(value.String) == "" {
		return "", codedError{code: "tenant.required", err: errors.New("caller transaction has no tenant context")}
	}
	parsed, err := uuid.Parse(strings.TrimSpace(value.String))
	if err != nil {
		return "", codedError{code: "tenant.required", err: errors.New("caller transaction tenant context must be a UUID")}
	}
	return parsed.String(), nil
}

func withLocalSettings(ctx context.Context, beginner any, tenantID string, requestID string, actorID string, platformAction string, fn func(context.Context, Tx) error) error {
	tx, err := begin(ctx, beginner)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	for _, setting := range []struct {
		name  string
		value string
	}{
		{name: "app.tenant_id", value: tenantID},
		{name: "app.request_id", value: requestID},
		{name: "app.actor_id", value: actorID},
	} {
		if _, err := tx.Exec(ctx, fmt.Sprintf("SET LOCAL %s = '%s'", setting.name, escapeSQLLiteral(setting.value))); err != nil {
			return err
		}
	}
	if platformAction != "" {
		if _, err := tx.Exec(ctx, fmt.Sprintf("SET LOCAL app.platform_action = '%s'", escapeSQLLiteral(platformAction))); err != nil {
			return err
		}
	}
	traceparent := observability.TraceparentFromContext(ctx)
	observability.RecordRuntimeTraceSpan(traceparent, "db.transaction", map[string]string{
		"request_id":   requestID,
		"operation_id": "tenant_context",
	})
	observability.RecordRuntimeTraceSpan(traceparent, "db.rls_query", map[string]string{
		"request_id": requestID,
		"table":      "tenant_scoped",
		"operation":  "set_local",
	})
	recordRLSForceTelemetry(ctx, tx)

	if err := fn(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

func recordRLSDenial(table string, operation string) {
	_ = observability.RecordStorefrontMetric("storefront_api_rls_denials_total", map[string]string{
		"table":     table,
		"operation": operation,
	})
}

func recordRLSForceTelemetry(ctx context.Context, tx Tx) {
	rlsForceTelemetry.mu.Lock()
	if rlsForceTelemetry.recorded {
		rlsForceTelemetry.mu.Unlock()
		return
	}
	rlsForceTelemetry.mu.Unlock()

	samples, ok := queryRLSForceSamples(ctx, tx)
	if !ok {
		return
	}
	for _, sample := range samples {
		value := 0.0
		if sample.forced {
			value = 1.0
		}
		_ = observability.RecordStorefrontGauge("storefront_api_rls_force_enabled", map[string]string{
			"table": sample.table,
		}, value)
	}
	rlsForceTelemetry.mu.Lock()
	rlsForceTelemetry.recorded = true
	rlsForceTelemetry.mu.Unlock()
}

func queryRLSForceSamples(ctx context.Context, tx Tx) (samples []rlsForceSample, ok bool) {
	defer func() {
		if recover() != nil {
			samples = nil
			ok = false
		}
	}()
	rows, err := tx.Query(ctx, `
		SELECT relname, relforcerowsecurity
		FROM pg_class
		WHERE relname IN ('api_audit_log', 'api_rate_limit_policy', 'api_webhook_receipt', 'idempotency_record')
		ORDER BY relname
	`)
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	for rows.Next() {
		var sample rlsForceSample
		if err := rows.Scan(&sample.table, &sample.forced); err != nil {
			return nil, false
		}
		samples = append(samples, sample)
	}
	if rows.Err() != nil || len(samples) == 0 {
		return nil, false
	}
	return samples, true
}

type localBeginner interface {
	Begin(context.Context) (Tx, error)
}

type pgxBeginner interface {
	Begin(context.Context) (pgx.Tx, error)
}

func begin(ctx context.Context, beginner any) (Tx, error) {
	if local, ok := beginner.(localBeginner); ok {
		return local.Begin(ctx)
	}
	if pgxSource, ok := beginner.(pgxBeginner); ok {
		return pgxSource.Begin(ctx)
	}
	return nil, fmt.Errorf("unsupported tenant transaction source %T", beginner)
}

func escapeSQLLiteral(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}
