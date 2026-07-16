-- name: InsertIdempotencyRecord :one
INSERT INTO idempotency_record (
  tenant_id, scope, key, request_hash, state, resource_type, resource_id,
  actor_type, actor_id, request_id, expires_at, created_at, updated_at
)
VALUES (
  @tenant_id, @scope, @key, @request_hash, @state, @resource_type, @resource_id,
  @actor_type, @actor_id, @request_id, @expires_at, @created_at, @updated_at
)
RETURNING tenant_id, scope, key, request_hash, response_status,
  COALESCE(response_body_bytes, convert_to(response_body::text, 'UTF8')) AS response_body,
  state, resource_type, resource_id, actor_type, actor_id, request_id,
  expires_at, created_at, updated_at;

-- name: LookupIdempotencyReplay :one
SELECT tenant_id, scope, key, request_hash, response_status,
  COALESCE(response_body_bytes, convert_to(response_body::text, 'UTF8')) AS response_body,
  state, resource_type, resource_id, actor_type, actor_id, request_id,
  expires_at, created_at, updated_at
FROM idempotency_record
WHERE tenant_id = @tenant_id
  AND scope = @scope
  AND key = @key
  AND request_hash = @request_hash;

-- name: CompleteIdempotencyRecord :one
UPDATE idempotency_record
SET state = 'completed',
  response_status = @response_status,
  response_body = CASE WHEN length(@response_body::bytea) = 0 THEN NULL ELSE convert_from(@response_body::bytea, 'UTF8')::jsonb END,
  response_body_bytes = @response_body::bytea,
  updated_at = @updated_at
WHERE tenant_id = @tenant_id
  AND scope = @scope
  AND key = @key
  AND request_hash = @request_hash
RETURNING tenant_id, scope, key, request_hash, response_status,
  response_body_bytes AS response_body,
  state, resource_type, resource_id, actor_type, actor_id, request_id,
  expires_at, created_at, updated_at;

-- name: LookupIdempotencyMismatch :one
SELECT tenant_id, scope, key, request_hash, response_status,
  COALESCE(response_body_bytes, convert_to(response_body::text, 'UTF8')) AS response_body,
  state, resource_type, resource_id, actor_type, actor_id, request_id,
  expires_at, created_at, updated_at
FROM idempotency_record
WHERE tenant_id = @tenant_id
  AND scope = @scope
  AND key = @key
  AND request_hash <> @request_hash;

-- name: InsertWebhookReceipt :one
INSERT INTO api_webhook_receipt (
  id, provider, provider_event_id, raw_body_hash, signature_status,
  provider_account_ref, resolved_tenant_id, object_ref_type, object_ref_id,
  state, error_code, request_id, received_at, processed_at, created_at,
  updated_at
)
VALUES (
  @id, @provider, @provider_event_id, @raw_body_hash, @signature_status,
  @provider_account_ref, @resolved_tenant_id, @object_ref_type, @object_ref_id,
  @state, @error_code, @request_id, @received_at, @processed_at, @created_at,
  @updated_at
)
RETURNING id, provider, provider_event_id, raw_body_hash, signature_status,
  provider_account_ref, resolved_tenant_id, object_ref_type, object_ref_id,
  state, error_code, request_id, received_at, processed_at, created_at,
  updated_at;

-- name: UpdateWebhookReceiptState :one
UPDATE api_webhook_receipt
SET state = @state,
  error_code = @error_code,
  resolved_tenant_id = @resolved_tenant_id,
  processed_at = @processed_at,
  updated_at = @updated_at
WHERE id = @id
RETURNING id, provider, provider_event_id, raw_body_hash, signature_status,
  provider_account_ref, resolved_tenant_id, object_ref_type, object_ref_id,
  state, error_code, request_id, received_at, processed_at, created_at,
  updated_at;

-- name: SelectUnresolvedWebhookReceipts :many
SELECT id, provider, provider_event_id, raw_body_hash, state, error_code, resolved_tenant_id, received_at
FROM api_webhook_receipt
WHERE state = 'tenant_unresolved'
  AND error_code = 'webhook.tenant_unresolved'
  AND resolved_tenant_id IS NULL
  AND received_at < @older_than
ORDER BY received_at ASC;

-- name: SelectWebhookDeadLetterAlertReceipts :many
SELECT id, provider, raw_body_hash, state, error_code, received_at
FROM api_webhook_receipt
WHERE received_at < @older_than
  AND (
    (
      state = 'tenant_unresolved'
      AND error_code = 'webhook.tenant_unresolved'
      AND resolved_tenant_id IS NULL
    )
    OR state = 'dead_lettered'
  )
ORDER BY received_at ASC;

-- name: ListRateLimitPolicies :many
SELECT policy_key, policy_version, route_pattern, method
FROM api_rate_limit_policy
ORDER BY policy_key;

-- name: GetRateLimitPolicyVersion :one
SELECT policy_version
FROM api_rate_limit_policy
WHERE policy_key = @policy_key;

-- name: AppendAPIAuditLog :exec
INSERT INTO api_audit_log (
  id, tenant_id, request_id, trace_id, actor_type, actor_id, capability,
  action, target_type, target_id, decision, reason, idempotency_scope,
  idempotency_key, safe_old, safe_new, safe_diff, ip_hash,
  user_agent_hash, device_hash, retention_class, created_at
)
VALUES (
  @id, @tenant_id, @request_id, @trace_id, @actor_type, @actor_id, @capability,
  @action, @target_type, @target_id, @decision, @reason, @idempotency_scope,
  @idempotency_key, @safe_old, @safe_new, @safe_diff, @ip_hash,
  @user_agent_hash, @device_hash, @retention_class, @created_at
);
