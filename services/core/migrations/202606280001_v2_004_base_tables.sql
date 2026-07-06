-- +goose Up
CREATE TABLE IF NOT EXISTS idempotency_record (
  tenant_id UUID NOT NULL,
  scope TEXT NOT NULL,
  key TEXT NOT NULL,
  request_hash TEXT NOT NULL,
  response_status INT,
  response_body JSONB,
  state TEXT NOT NULL,
  resource_type TEXT,
  resource_id TEXT,
  actor_type TEXT NOT NULL,
  actor_id TEXT NOT NULL,
  request_id UUID NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT idempotency_record_state_check CHECK (state IN ('in_progress', 'completed', 'failed_retryable', 'failed_terminal')),
  CONSTRAINT idempotency_record_key_shape_check CHECK (key ~ '^[!-~]{8,128}$'),
  PRIMARY KEY (tenant_id, scope, key)
);

CREATE UNIQUE INDEX IF NOT EXISTS idempotency_record_resource_once_idx
  ON idempotency_record (tenant_id, scope, resource_type, resource_id)
  WHERE resource_type IS NOT NULL AND resource_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idempotency_record_expires_at_idx
  ON idempotency_record (expires_at);

ALTER TABLE idempotency_record ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency_record FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS idempotency_record_tenant_isolation ON idempotency_record;
CREATE POLICY idempotency_record_tenant_isolation ON idempotency_record
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

CREATE TABLE IF NOT EXISTS api_webhook_receipt (
  id UUID PRIMARY KEY,
  provider TEXT NOT NULL,
  provider_event_id TEXT,
  raw_body_hash TEXT NOT NULL,
  signature_status TEXT NOT NULL,
  provider_account_ref TEXT NOT NULL,
  resolved_tenant_id UUID,
  object_ref_type TEXT,
  object_ref_id TEXT,
  state TEXT NOT NULL,
  error_code TEXT,
  request_id UUID NOT NULL,
  received_at TIMESTAMPTZ NOT NULL,
  processed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT api_webhook_receipt_signature_status_check CHECK (signature_status IN ('verified', 'failed', 'not_applicable_for_internal_test_fixture')),
  CONSTRAINT api_webhook_receipt_state_check CHECK (state IN ('received', 'verified', 'tenant_unresolved', 'tenant_resolved', 'dispatched', 'processed', 'duplicate', 'dead_lettered')),
  CONSTRAINT api_webhook_receipt_unresolved_check CHECK (
    state <> 'tenant_unresolved'
    OR (error_code = 'webhook.tenant_unresolved' AND resolved_tenant_id IS NULL)
  )
);

CREATE UNIQUE INDEX IF NOT EXISTS api_webhook_receipt_provider_event_idx
  ON api_webhook_receipt (provider, provider_event_id)
  WHERE provider_event_id IS NOT NULL;

ALTER TABLE api_webhook_receipt ENABLE ROW LEVEL SECURITY;
ALTER TABLE api_webhook_receipt FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS api_webhook_receipt_controlled_access ON api_webhook_receipt;
DROP POLICY IF EXISTS api_webhook_receipt_tenant_resolved_access ON api_webhook_receipt;
DROP POLICY IF EXISTS api_webhook_receipt_platform_select ON api_webhook_receipt;
DROP POLICY IF EXISTS api_webhook_receipt_platform_insert ON api_webhook_receipt;
DROP POLICY IF EXISTS api_webhook_receipt_platform_update ON api_webhook_receipt;
CREATE POLICY api_webhook_receipt_tenant_resolved_access ON api_webhook_receipt
  FOR SELECT
  USING (
    resolved_tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );
CREATE POLICY api_webhook_receipt_platform_select ON api_webhook_receipt
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND (
      (
        current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
        AND current_setting('app.platform_action', true) IN (
          'webhook.receipt.insert',
          'webhook.receipt.update_state.lookup',
          'webhook.receipt.update_state',
          'webhook.receipt.resolve_tenant',
          'webhook.receipt.replay'
        )
      )
      OR (
        current_setting('app.actor_id', true) = 'service:storefront-api-base-jobs'
        AND current_setting('app.platform_action', true) = 'api.webhook_dead_letter_alert.select'
      )
    )
  );
CREATE POLICY api_webhook_receipt_platform_insert ON api_webhook_receipt
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
    AND current_setting('app.platform_action', true) = 'webhook.receipt.insert'
  );
CREATE POLICY api_webhook_receipt_platform_update ON api_webhook_receipt
  FOR UPDATE
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
    AND current_setting('app.platform_action', true) IN (
      'webhook.receipt.update_state',
      'webhook.receipt.resolve_tenant',
      'webhook.receipt.replay'
    )
  )
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
    AND current_setting('app.platform_action', true) IN (
      'webhook.receipt.update_state',
      'webhook.receipt.resolve_tenant',
      'webhook.receipt.replay'
    )
  );

CREATE TABLE IF NOT EXISTS api_audit_log (
  id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  request_id UUID NOT NULL,
  trace_id TEXT,
  actor_type TEXT NOT NULL,
  actor_id TEXT NOT NULL,
  capability TEXT,
  action TEXT NOT NULL,
  target_type TEXT,
  target_id TEXT,
  decision TEXT NOT NULL,
  reason TEXT,
  idempotency_scope TEXT,
  idempotency_key TEXT,
  safe_old JSONB,
  safe_new JSONB,
  safe_diff JSONB,
  ip_hash TEXT,
  user_agent_hash TEXT,
  device_hash TEXT,
  retention_class TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT api_audit_log_decision_check CHECK (decision IN ('allow', 'deny', 'replay', 'noop', 'system'))
);

ALTER TABLE api_audit_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE api_audit_log FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS api_audit_log_tenant_isolation ON api_audit_log;
DROP POLICY IF EXISTS api_audit_log_platform_webhook_replay_insert ON api_audit_log;
CREATE POLICY api_audit_log_tenant_isolation ON api_audit_log
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY api_audit_log_platform_webhook_replay_insert ON api_audit_log
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
    AND current_setting('app.platform_action', true) = 'webhook.receipt.replay'
    AND action = 'webhook.receipt.replay'
    AND decision = 'replay'
  );

CREATE TABLE IF NOT EXISTS api_rate_limit_policy (
  policy_key TEXT PRIMARY KEY,
  policy_version INT NOT NULL,
  route_pattern TEXT NOT NULL,
  method TEXT NOT NULL,
  bucket_key_template TEXT NOT NULL,
  "limit" INT NOT NULL,
  window_seconds INT NOT NULL,
  burst INT NOT NULL,
  scope TEXT NOT NULL,
  owner TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO api_rate_limit_policy (
  policy_key, policy_version, route_pattern, method, bucket_key_template,
  "limit", window_seconds, burst, scope, owner, created_at, updated_at
)
VALUES
  ('openapi.contract.read.v1', 1, '/v1/openapi.json', 'GET', 'actor:route', 60, 60, 10, 'internal_contract', 'SRE', now(), now()),
  ('public.read.default.v1', 1, '/v1/public/*', 'GET', 'ip:route', 60, 60, 20, 'public_read', 'SRE', now(), now()),
  ('customer.read.default.v1', 1, '/v1/customer/*', 'GET', 'actor:tenant:route', 600, 60, 100, 'customer_read', 'SRE', now(), now()),
  ('customer.mutation.default.v1', 1, '/v1/customer/*', 'POST', 'actor:tenant:route', 60, 60, 20, 'customer_mutation', 'SRE', now(), now()),
  ('operator.read.default.v1', 1, '/v1/operator/*', 'GET', 'actor:tenant:route', 1200, 60, 200, 'operator_read', 'SRE', now(), now()),
  ('operator.mutation.default.v1', 1, '/v1/operator/*', 'POST', 'actor:tenant:route', 120, 60, 30, 'operator_mutation', 'SRE', now(), now()),
  ('admin.read.default.v1', 1, '/v1/admin/*', 'GET', 'actor:route', 300, 60, 50, 'admin_read', 'SRE', now(), now()),
  ('admin.high_risk.default.v1', 1, '/v1/admin/*', 'POST', 'actor:route:target_tenant', 20, 60, 5, 'admin_high_risk', 'SRE', now(), now()),
  ('provider.webhook.default.v1', 1, '/v1/webhooks/{provider}/*', 'POST', 'provider_account:route', 1000, 60, 200, 'provider_webhook', 'SRE', now(), now()),
  ('system.worker.default.v1', 1, '/v1/system/*', 'POST', 'worker:tenant:job', 600, 60, 100, 'system_worker', 'SRE', now(), now())
ON CONFLICT (policy_key) DO UPDATE
SET policy_version = EXCLUDED.policy_version,
    route_pattern = EXCLUDED.route_pattern,
    method = EXCLUDED.method,
    bucket_key_template = EXCLUDED.bucket_key_template,
    "limit" = EXCLUDED."limit",
    window_seconds = EXCLUDED.window_seconds,
    burst = EXCLUDED.burst,
    scope = EXCLUDED.scope,
    owner = EXCLUDED.owner,
    updated_at = EXCLUDED.updated_at;

-- +goose Down
-- Expand-only foundation migration. Evidence tables are intentionally preserved.
