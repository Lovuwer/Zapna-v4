package db

import (
	"context"
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) Row
}

type Row = pgx.Row
type Rows = pgx.Rows

type Queries struct {
	db any
}

func New(db any) *Queries {
	return &Queries{db: db}
}

type IdempotencyRecord struct {
	TenantID       string
	Scope          string
	Key            string
	RequestHash    string
	ResponseStatus sql.NullInt32
	ResponseBody   sql.NullString
	State          string
	ResourceType   sql.NullString
	ResourceID     sql.NullString
	ActorType      string
	ActorID        string
	RequestID      string
	ExpiresAt      time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type InsertIdempotencyRecordParams struct {
	TenantID     string
	Scope        string
	Key          string
	RequestHash  string
	State        string
	ResourceType sql.NullString
	ResourceID   sql.NullString
	ActorType    string
	ActorID      string
	RequestID    string
	ExpiresAt    time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type LookupIdempotencyReplayParams struct {
	TenantID    string
	Scope       string
	Key         string
	RequestHash string
}

type CompleteIdempotencyRecordParams struct {
	TenantID       string
	Scope          string
	Key            string
	RequestHash    string
	ResponseStatus int32
	ResponseBody   []byte
	UpdatedAt      time.Time
}

type LookupIdempotencyMismatchParams struct {
	TenantID    string
	Scope       string
	Key         string
	RequestHash string
}

func (q *Queries) InsertIdempotencyRecord(ctx context.Context, arg InsertIdempotencyRecordParams) (IdempotencyRecord, error) {
	return scanIdempotencyRecord(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO idempotency_record (
			tenant_id, scope, key, request_hash, state, resource_type, resource_id,
			actor_type, actor_id, request_id, expires_at, created_at, updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13
		)
		RETURNING tenant_id::text, scope, key, request_hash, response_status,
			COALESCE(response_body_bytes, convert_to(response_body::text, 'UTF8')), state, resource_type, resource_id, actor_type,
			actor_id, request_id::text, expires_at, created_at, updated_at
	`, arg.TenantID, arg.Scope, arg.Key, arg.RequestHash, arg.State, nullStringArg(arg.ResourceType), nullStringArg(arg.ResourceID),
		arg.ActorType, arg.ActorID, arg.RequestID, arg.ExpiresAt, arg.CreatedAt, arg.UpdatedAt))
}

func (q *Queries) LookupIdempotencyReplay(ctx context.Context, arg LookupIdempotencyReplayParams) (IdempotencyRecord, error) {
	return scanIdempotencyRecord(queryRower(q.db).QueryRow(ctx, `
		SELECT tenant_id::text, scope, key, request_hash, response_status,
			COALESCE(response_body_bytes, convert_to(response_body::text, 'UTF8')), state, resource_type, resource_id, actor_type,
			actor_id, request_id::text, expires_at, created_at, updated_at
		FROM idempotency_record
		WHERE tenant_id = $1
		  AND scope = $2
		  AND key = $3
		  AND request_hash = $4
	`, arg.TenantID, arg.Scope, arg.Key, arg.RequestHash))
}

func (q *Queries) CompleteIdempotencyRecord(ctx context.Context, arg CompleteIdempotencyRecordParams) (IdempotencyRecord, error) {
	return scanIdempotencyRecord(queryRower(q.db).QueryRow(ctx, `
		UPDATE idempotency_record
		SET state = 'completed',
			response_status = $5,
			response_body = CASE WHEN length($6::bytea) = 0 THEN NULL ELSE convert_from($6::bytea, 'UTF8')::jsonb END,
			response_body_bytes = $6::bytea,
			updated_at = $7
		WHERE tenant_id = $1
		  AND scope = $2
		  AND key = $3
		  AND request_hash = $4
		RETURNING tenant_id::text, scope, key, request_hash, response_status,
			response_body_bytes, state, resource_type, resource_id, actor_type,
			actor_id, request_id::text, expires_at, created_at, updated_at
	`, arg.TenantID, arg.Scope, arg.Key, arg.RequestHash, arg.ResponseStatus, arg.ResponseBody, arg.UpdatedAt))
}

func (q *Queries) LookupIdempotencyMismatch(ctx context.Context, arg LookupIdempotencyMismatchParams) (IdempotencyRecord, error) {
	return scanIdempotencyRecord(queryRower(q.db).QueryRow(ctx, `
		SELECT tenant_id::text, scope, key, request_hash, response_status,
			COALESCE(response_body_bytes, convert_to(response_body::text, 'UTF8')), state, resource_type, resource_id, actor_type,
			actor_id, request_id::text, expires_at, created_at, updated_at
		FROM idempotency_record
		WHERE tenant_id = $1
		  AND scope = $2
		  AND key = $3
		  AND request_hash <> $4
	`, arg.TenantID, arg.Scope, arg.Key, arg.RequestHash))
}

type APIWebhookReceipt struct {
	ID                 string
	Provider           string
	ProviderEventID    sql.NullString
	RawBodyHash        string
	SignatureStatus    string
	ProviderAccountRef string
	ResolvedTenantID   sql.NullString
	ObjectRefType      sql.NullString
	ObjectRefID        sql.NullString
	State              string
	ErrorCode          sql.NullString
	RequestID          string
	ReceivedAt         time.Time
	ProcessedAt        sql.NullTime
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type InsertWebhookReceiptParams struct {
	ID                 string
	Provider           string
	ProviderEventID    sql.NullString
	RawBodyHash        string
	SignatureStatus    string
	ProviderAccountRef string
	ResolvedTenantID   sql.NullString
	ObjectRefType      sql.NullString
	ObjectRefID        sql.NullString
	State              string
	ErrorCode          sql.NullString
	RequestID          string
	ReceivedAt         time.Time
	ProcessedAt        sql.NullTime
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type UpdateWebhookReceiptStateParams struct {
	ID               string
	State            string
	ErrorCode        sql.NullString
	ResolvedTenantID sql.NullString
	ProcessedAt      sql.NullTime
	UpdatedAt        time.Time
}

func (q *Queries) InsertWebhookReceipt(ctx context.Context, arg InsertWebhookReceiptParams) (APIWebhookReceipt, error) {
	return scanAPIWebhookReceipt(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO api_webhook_receipt (
			id, provider, provider_event_id, raw_body_hash, signature_status,
			provider_account_ref, resolved_tenant_id, object_ref_type, object_ref_id,
			state, error_code, request_id, received_at, processed_at, created_at,
			updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5,
			$6, $7::uuid, $8, $9,
			$10, $11, $12, $13, $14, $15,
			$16
		)
		RETURNING id::text, provider, provider_event_id, raw_body_hash,
			signature_status, provider_account_ref, resolved_tenant_id::text,
			object_ref_type, object_ref_id, state, error_code, request_id::text,
			received_at, processed_at, created_at, updated_at
	`, arg.ID, arg.Provider, nullStringArg(arg.ProviderEventID), arg.RawBodyHash, arg.SignatureStatus,
		arg.ProviderAccountRef, nullStringArg(arg.ResolvedTenantID), nullStringArg(arg.ObjectRefType), nullStringArg(arg.ObjectRefID),
		arg.State, nullStringArg(arg.ErrorCode), arg.RequestID, arg.ReceivedAt, nullTimeArg(arg.ProcessedAt), arg.CreatedAt,
		arg.UpdatedAt))
}

func (q *Queries) UpdateWebhookReceiptState(ctx context.Context, arg UpdateWebhookReceiptStateParams) (APIWebhookReceipt, error) {
	return scanAPIWebhookReceipt(queryRower(q.db).QueryRow(ctx, `
		UPDATE api_webhook_receipt
		SET state = $2,
			error_code = $3,
			resolved_tenant_id = $4::uuid,
			processed_at = $5,
			updated_at = $6
		WHERE id = $1
		RETURNING id::text, provider, provider_event_id, raw_body_hash,
			signature_status, provider_account_ref, resolved_tenant_id::text,
			object_ref_type, object_ref_id, state, error_code, request_id::text,
			received_at, processed_at, created_at, updated_at
	`, arg.ID, arg.State, nullStringArg(arg.ErrorCode), nullStringArg(arg.ResolvedTenantID), nullTimeArg(arg.ProcessedAt), arg.UpdatedAt))
}

type SelectUnresolvedWebhookReceiptsParams struct {
	OlderThan time.Time
}

type SelectUnresolvedWebhookReceiptsRow struct {
	ID               string
	Provider         string
	ProviderEventID  string
	RawBodyHash      string
	State            string
	ErrorCode        string
	ResolvedTenantID NullableUUID
	ReceivedAt       time.Time
}

type SelectWebhookDeadLetterAlertReceiptsParams struct {
	OlderThan time.Time
}

type SelectWebhookDeadLetterAlertReceiptsRow struct {
	ID          string
	Provider    string
	RawBodyHash string
	State       string
	ErrorCode   string
	ReceivedAt  time.Time
}

type NullableUUID struct {
	String string
	Valid  bool
}

func (q *Queries) SelectUnresolvedWebhookReceipts(ctx context.Context, arg SelectUnresolvedWebhookReceiptsParams) ([]SelectUnresolvedWebhookReceiptsRow, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT id::text, provider, COALESCE(provider_event_id, ''), raw_body_hash,
		       state, COALESCE(error_code, ''), COALESCE(resolved_tenant_id::text, ''),
		       resolved_tenant_id IS NOT NULL, received_at
		FROM api_webhook_receipt
		WHERE state = 'tenant_unresolved'
		  AND error_code = 'webhook.tenant_unresolved'
		  AND resolved_tenant_id IS NULL
		  AND received_at < $1
		ORDER BY received_at ASC
	`, arg.OlderThan)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []SelectUnresolvedWebhookReceiptsRow{}
	for rows.Next() {
		var row SelectUnresolvedWebhookReceiptsRow
		if err := rows.Scan(
			&row.ID,
			&row.Provider,
			&row.ProviderEventID,
			&row.RawBodyHash,
			&row.State,
			&row.ErrorCode,
			&row.ResolvedTenantID.String,
			&row.ResolvedTenantID.Valid,
			&row.ReceivedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (q *Queries) SelectWebhookDeadLetterAlertReceipts(ctx context.Context, arg SelectWebhookDeadLetterAlertReceiptsParams) ([]SelectWebhookDeadLetterAlertReceiptsRow, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT id::text, provider, raw_body_hash, state, COALESCE(error_code, ''), received_at
		FROM api_webhook_receipt
		WHERE received_at < $1
		  AND (
		    (
		      state = 'tenant_unresolved'
		      AND error_code = 'webhook.tenant_unresolved'
		      AND resolved_tenant_id IS NULL
		    )
		    OR state = 'dead_lettered'
		  )
		ORDER BY received_at ASC
	`, arg.OlderThan)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []SelectWebhookDeadLetterAlertReceiptsRow{}
	for rows.Next() {
		var row SelectWebhookDeadLetterAlertReceiptsRow
		if err := rows.Scan(
			&row.ID,
			&row.Provider,
			&row.RawBodyHash,
			&row.State,
			&row.ErrorCode,
			&row.ReceivedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

type RateLimitPolicy struct {
	PolicyKey     string
	PolicyVersion int32
	RoutePattern  string
	Method        string
}

func (q *Queries) ListRateLimitPolicies(ctx context.Context) ([]RateLimitPolicy, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT policy_key, policy_version, route_pattern, method
		FROM api_rate_limit_policy
		ORDER BY policy_key
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []RateLimitPolicy{}
	for rows.Next() {
		var row RateLimitPolicy
		if err := rows.Scan(&row.PolicyKey, &row.PolicyVersion, &row.RoutePattern, &row.Method); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (q *Queries) GetRateLimitPolicyVersion(ctx context.Context, policyKey string) (int32, error) {
	var policyVersion int32
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT policy_version
		FROM api_rate_limit_policy
		WHERE policy_key = $1
	`, policyKey).Scan(&policyVersion)
	return policyVersion, err
}

type AppendAPIAuditLogParams struct {
	ID               string
	TenantID         string
	RequestID        string
	TraceID          sql.NullString
	ActorType        string
	ActorID          string
	Capability       sql.NullString
	Action           string
	TargetType       sql.NullString
	TargetID         sql.NullString
	Decision         string
	Reason           sql.NullString
	IdempotencyScope sql.NullString
	IdempotencyKey   sql.NullString
	SafeOld          []byte
	SafeNew          []byte
	SafeDiff         []byte
	IPHash           sql.NullString
	UserAgentHash    sql.NullString
	DeviceHash       sql.NullString
	RetentionClass   string
	CreatedAt        time.Time
}

func (q *Queries) AppendAPIAuditLog(ctx context.Context, arg AppendAPIAuditLogParams) error {
	_, err := execer(q.db).Exec(ctx, `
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
	`, arg.ID, arg.TenantID, arg.RequestID, nullStringArg(arg.TraceID), arg.ActorType, arg.ActorID, nullStringArg(arg.Capability),
		arg.Action, nullStringArg(arg.TargetType), nullStringArg(arg.TargetID), arg.Decision, nullStringArg(arg.Reason), nullStringArg(arg.IdempotencyScope),
		nullStringArg(arg.IdempotencyKey), nullableJSONArg(arg.SafeOld), nullableJSONArg(arg.SafeNew), nullableJSONArg(arg.SafeDiff), nullStringArg(arg.IPHash),
		nullStringArg(arg.UserAgentHash), nullStringArg(arg.DeviceHash), arg.RetentionClass, arg.CreatedAt)
	return err
}

type queryOnly interface {
	Query(ctx context.Context, sql string, args ...any) (Rows, error)
}

func queryer(db any) queryOnly {
	return db.(queryOnly)
}

func scanIdempotencyRecord(row Row) (IdempotencyRecord, error) {
	var record IdempotencyRecord
	err := row.Scan(
		&record.TenantID,
		&record.Scope,
		&record.Key,
		&record.RequestHash,
		&record.ResponseStatus,
		&record.ResponseBody,
		&record.State,
		&record.ResourceType,
		&record.ResourceID,
		&record.ActorType,
		&record.ActorID,
		&record.RequestID,
		&record.ExpiresAt,
		&record.CreatedAt,
		&record.UpdatedAt,
	)
	return record, err
}

func scanAPIWebhookReceipt(row Row) (APIWebhookReceipt, error) {
	var receipt APIWebhookReceipt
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
		&receipt.CreatedAt,
		&receipt.UpdatedAt,
	)
	return receipt, err
}

func nullableJSONArg(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return string(value)
}
