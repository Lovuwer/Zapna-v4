-- +goose Up
DROP POLICY IF EXISTS api_audit_log_tenant_isolation ON api_audit_log;
CREATE POLICY api_audit_log_tenant_isolation ON api_audit_log
  USING (
    tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
    AND tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
    AND tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );

DROP POLICY IF EXISTS api_audit_log_platform_denial_insert ON api_audit_log;
CREATE POLICY api_audit_log_platform_denial_insert ON api_audit_log
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = action
    AND current_setting('app.actor_id', true) = actor_id
    AND action IN ('authorization.route.denied', 'rate_limit.exceeded')
    AND decision = 'deny'
    AND retention_class = 'security'
  );

DROP POLICY IF EXISTS api_audit_log_platform_provider_security_select ON api_audit_log;
DROP POLICY IF EXISTS api_audit_log_platform_provider_security_insert ON api_audit_log;
CREATE POLICY api_audit_log_platform_provider_security_select ON api_audit_log
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'webhook.provider_security.audit'
    AND current_setting('app.actor_id', true) = 'service:webhook-security-auditor'
    AND actor_id = 'service:webhook-security-auditor'
    AND capability = 'provider.webhook.security.audit'
    AND action IN (
      'webhook.signature_invalid',
      'webhook.tenant_authority_prohibited',
      'webhook.duplicate_conflict'
    )
    AND decision = 'deny'
    AND target_type = 'provider_webhook'
    AND retention_class = 'security'
  );
CREATE POLICY api_audit_log_platform_provider_security_insert ON api_audit_log
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'webhook.provider_security.audit'
    AND current_setting('app.actor_id', true) = 'service:webhook-security-auditor'
    AND actor_id = 'service:webhook-security-auditor'
    AND capability = 'provider.webhook.security.audit'
    AND action IN (
      'webhook.signature_invalid',
      'webhook.tenant_authority_prohibited',
      'webhook.duplicate_conflict'
    )
    AND decision = 'deny'
    AND target_type = 'provider_webhook'
    AND retention_class = 'security'
  );

-- +goose Down
DROP POLICY IF EXISTS api_audit_log_platform_provider_security_insert ON api_audit_log;
DROP POLICY IF EXISTS api_audit_log_platform_provider_security_select ON api_audit_log;
DROP POLICY IF EXISTS api_audit_log_platform_denial_insert ON api_audit_log;
DROP POLICY IF EXISTS api_audit_log_tenant_isolation ON api_audit_log;
CREATE POLICY api_audit_log_tenant_isolation ON api_audit_log
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
