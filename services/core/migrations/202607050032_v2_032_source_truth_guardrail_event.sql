-- +goose Up
CREATE OR REPLACE FUNCTION source_truth_guardrail_safe_ref_is_safe(value TEXT)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  SELECT value IS NOT NULL
    AND length(value) BETWEEN 3 AND 160
    AND value ~ '^[a-z_]+:[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$'
    AND value !~ '[[:space:]]'
    AND value !~* '^[a-z][a-z0-9+.-]*://'
    AND value !~* '[?&](x-amz-|signature=|expires=|token=|x-goog-)'
    AND value !~* '^[[:space:]]*[\{\[]'
    AND value !~* '[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}'
    AND regexp_replace(split_part(value, ':', 2), '[^0-9]', '', 'g') !~ '(91|0)?[6-9][0-9]{9}'
    AND split_part(value, ':', 1) IN ('upload', 'parse_run', 'mapping_run', 'import_run', 'listing', 'order', 'flag')
    AND (
      (
        split_part(value, ':', 1) = 'flag'
        AND value ~ '^flag:source_truth\.[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$'
        AND (
          lower(regexp_replace(substring(value from '^flag:source_truth\.(.*)$'), '[.-]', '_', 'g')) IN (
            'auth_bypass', 'bypass_auth', 'disable_auth', 'auth_disabled',
            'rls_bypass', 'bypass_rls', 'disable_rls', 'rls_disabled',
            'audit_bypass', 'bypass_audit', 'disable_audit', 'audit_disabled',
            'idempotency_bypass', 'bypass_idempotency', 'disable_idempotency', 'idempotency_disabled',
            'tenant_bypass', 'disable_tenant', 'outlet_bypass', 'disable_outlet', 'tenant_outlet_bypass',
            'skip_scan_clean', 'disable_scan_clean', 'skip_validation', 'skip_approval',
            'disable_validation', 'disable_approval', 'live_pos_authority', 'pos_authority',
            'checkout_pos_authority', 'ai_publish_authority', 'ai_direct_publish',
            'pos_writeback', 'direct_erp_access', 'erp_direct_access'
          )
          OR substring(value from '^flag:source_truth\.(.*)$') !~* '(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key)'
        )
      )
      OR (
        split_part(value, ':', 1) <> 'flag'
        AND value !~ '\.'
        AND split_part(value, ':', 2) !~* '(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key)'
      )
    )
$$;

CREATE TABLE IF NOT EXISTS source_truth_guardrail_support_case_scope (
  support_case_id UUID NOT NULL REFERENCES auth_support_recovery_case(case_id),
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  status TEXT NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (support_case_id, store_id, outlet_id),
  CONSTRAINT source_truth_guardrail_support_case_scope_status_check CHECK (status IN ('active', 'revoked', 'expired')),
  CONSTRAINT source_truth_guardrail_support_case_scope_expires_after_created_check CHECK (expires_at > created_at)
);

CREATE INDEX IF NOT EXISTS source_truth_guardrail_support_case_scope_active_idx
  ON source_truth_guardrail_support_case_scope (support_case_id, store_id, outlet_id, expires_at)
  WHERE status = 'active';

ALTER TABLE source_truth_guardrail_support_case_scope ENABLE ROW LEVEL SECURITY;
ALTER TABLE source_truth_guardrail_support_case_scope FORCE ROW LEVEL SECURITY;

CREATE OR REPLACE FUNCTION source_truth_guardrail_support_case_authorizes_target(
  support_case_id_arg UUID,
  store_id_arg UUID,
  outlet_id_arg UUID,
  now_at TIMESTAMPTZ
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
AS $$
  SELECT auth_two_person_approval_scope_visible(NULL, support_case_id_arg)
    AND EXISTS (
      SELECT 1
      FROM auth_support_recovery_case support_case
      WHERE support_case.case_id = support_case_id_arg
        AND support_case.status IN ('approved', 'executed')
        AND support_case.expires_at > now_at
        AND (
          'source_truth_guardrail_scope:' || store_id_arg::text || ':' || outlet_id_arg::text
        ) = ANY(support_case.evidence_refs)
    )
$$;

DROP POLICY IF EXISTS source_truth_guardrail_support_case_scope_platform_select ON source_truth_guardrail_support_case_scope;
DROP POLICY IF EXISTS source_truth_guardrail_support_case_scope_platform_insert ON source_truth_guardrail_support_case_scope;
CREATE POLICY source_truth_guardrail_support_case_scope_platform_select ON source_truth_guardrail_support_case_scope
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'source_truth.guardrail_event.support_read'
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_id', true) = support_case_id::text
    AND current_setting('app.support_case_store_id', true) = store_id::text
    AND current_setting('app.support_case_outlet_id', true) = outlet_id::text
    AND auth_two_person_approval_scope_visible(NULL, support_case_id)
    AND status = 'active'
    AND expires_at > now()
  );
CREATE POLICY source_truth_guardrail_support_case_scope_platform_insert ON source_truth_guardrail_support_case_scope
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'source_truth.guardrail_event.support_case_scope.write'
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_id', true) = support_case_id::text
    AND current_setting('app.support_case_store_id', true) = store_id::text
    AND current_setting('app.support_case_outlet_id', true) = outlet_id::text
    AND auth_two_person_approval_scope_visible(NULL, support_case_id)
  );

CREATE TABLE IF NOT EXISTS source_truth_guardrail_event (
  event_id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  source_spec TEXT NOT NULL,
  guardrail_code TEXT NOT NULL,
  result TEXT NOT NULL,
  safe_ref TEXT NOT NULL,
  audit_event_id UUID REFERENCES api_audit_log(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT source_truth_guardrail_event_source_spec_check CHECK (source_spec IN ('V2-029', 'V2-033', 'V2-035', 'V2-025', 'V2-024')),
  CONSTRAINT source_truth_guardrail_event_guardrail_code_check CHECK (guardrail_code IN (
    'guardrail.source_file_not_checkout_authority',
    'guardrail.staged_row_not_checkout_authority',
    'guardrail.ai_not_publish_authority',
    'guardrail.approval_required_before_apply',
    'guardrail.published_catalog_required_for_checkout',
    'guardrail.pending_import_invisible_to_customer',
    'guardrail.phase2_pos_not_phase1_blocker',
    'guardrail.domain_guard_cannot_weaken_security'
  )),
  CONSTRAINT source_truth_guardrail_event_result_check CHECK (result IN ('passed', 'blocked', 'warned')),
  CONSTRAINT source_truth_guardrail_event_tenant_store_match_check CHECK (tenant_id = store_id),
  CONSTRAINT source_truth_guardrail_event_safe_ref_check CHECK (source_truth_guardrail_safe_ref_is_safe(safe_ref)),
  CONSTRAINT source_truth_guardrail_event_blocked_audit_required_check CHECK (
    result <> 'blocked'
    OR guardrail_code = 'guardrail.phase2_pos_not_phase1_blocker'
    OR audit_event_id IS NOT NULL
  )
);

CREATE INDEX IF NOT EXISTS source_truth_guardrail_event_scope_created_idx
  ON source_truth_guardrail_event (tenant_id, store_id, outlet_id, created_at DESC);
CREATE INDEX IF NOT EXISTS source_truth_guardrail_event_code_result_created_idx
  ON source_truth_guardrail_event (guardrail_code, result, created_at DESC);
CREATE INDEX IF NOT EXISTS source_truth_guardrail_event_safe_ref_created_idx
  ON source_truth_guardrail_event (safe_ref, created_at DESC);

ALTER TABLE source_truth_guardrail_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE source_truth_guardrail_event FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS source_truth_guardrail_event_tenant_read_write ON source_truth_guardrail_event;
DROP POLICY IF EXISTS source_truth_guardrail_event_platform_support_select ON source_truth_guardrail_event;
CREATE POLICY source_truth_guardrail_event_tenant_read_write ON source_truth_guardrail_event
  FOR ALL
  USING (
    tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
    AND tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
    AND tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );
CREATE POLICY source_truth_guardrail_event_platform_support_select ON source_truth_guardrail_event
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'source_truth.guardrail_event.support_read'
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_store_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_outlet_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_store_id', true) = store_id::text
    AND current_setting('app.support_case_outlet_id', true) = outlet_id::text
    AND source_truth_guardrail_support_case_authorizes_target(
      current_setting('app.support_case_id', true)::uuid,
      store_id,
      outlet_id,
      now()
    )
    AND EXISTS (
      SELECT 1
      FROM source_truth_guardrail_support_case_scope scope
      WHERE scope.support_case_id = current_setting('app.support_case_id', true)::uuid
        AND scope.store_id = source_truth_guardrail_event.store_id
        AND scope.outlet_id = source_truth_guardrail_event.outlet_id
        AND scope.status = 'active'
        AND scope.expires_at > now()
    )
  );

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_source_truth_guardrail_event_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'source_truth_guardrail_event rows are append-only'
    USING ERRCODE = '23514', CONSTRAINT = 'source_truth_guardrail_event_append_only';
END;
$$;
-- +goose StatementEnd
DROP TRIGGER IF EXISTS source_truth_guardrail_event_append_only ON source_truth_guardrail_event;
CREATE TRIGGER source_truth_guardrail_event_append_only
  BEFORE UPDATE OR DELETE ON source_truth_guardrail_event
  FOR EACH ROW
  EXECUTE FUNCTION prevent_source_truth_guardrail_event_mutation();

ALTER TABLE api_namespace_registry
  DROP CONSTRAINT IF EXISTS api_namespace_registry_surface_check;

ALTER TABLE api_namespace_registry
  ADD CONSTRAINT api_namespace_registry_surface_check CHECK (
    surface IN ('customer', 'operator', 'owner', 'admin', 'auth', 'mobile', 'web', 'webhook', 'meta', 'support')
  );

INSERT INTO api_namespace_registry (
  namespace_id, path_prefix, owner_spec_id, owner_team, surface,
  allowed_callers, allowed_template_values, status, created_by_actor_id
)
VALUES
  ('00000000-0000-0000-0000-000000032101', '/v1/support', 'V2-032', 'Support Operations', 'support', ARRAY['support_tooling', 'platform_operator_with_case'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000032000')
ON CONFLICT (path_prefix) DO UPDATE
SET owner_spec_id = EXCLUDED.owner_spec_id,
    owner_team = EXCLUDED.owner_team,
    surface = EXCLUDED.surface,
    allowed_callers = EXCLUDED.allowed_callers,
    allowed_template_values = EXCLUDED.allowed_template_values,
    status = EXCLUDED.status,
    updated_at = now();

INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
  mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  ('00000000-0000-0000-0000-000000032201', '00000000-0000-0000-0000-000000032101', '/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb)
ON CONFLICT (route_pattern, method, api_major) DO UPDATE
SET namespace_id = EXCLUDED.namespace_id,
    schema_version = EXCLUDED.schema_version,
    status = EXCLUDED.status,
    auth_class = EXCLUDED.auth_class,
    idempotency_required = EXCLUDED.idempotency_required,
    force_upgrade_allowed = EXCLUDED.force_upgrade_allowed,
    kill_switch_allowed = EXCLUDED.kill_switch_allowed,
    updated_at = now();

-- +goose Down
-- Expand-only guardrail evidence migration. Events are intentionally preserved.
