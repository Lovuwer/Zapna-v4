-- +goose Up
-- V2-050 serialized operator-import route registry projection. The namespace
-- approval covers /v1/catalog-import and its nine V2-025 routes; mapping,
-- commercial configuration, and confirmation rows are owned by their
-- reviewed product handoffs and are intentionally represented separately.

ALTER TABLE api_namespace_registry
  DROP CONSTRAINT IF EXISTS api_namespace_registry_surface_check;

ALTER TABLE api_namespace_registry
  ADD CONSTRAINT api_namespace_registry_surface_check CHECK (
    surface IN ('customer', 'operator', 'owner', 'admin', 'auth', 'mobile', 'web', 'webhook', 'meta', 'support', 'uploads', 'imports', 'internal', 'catalog_import')
  );

INSERT INTO api_namespace_registry (
  namespace_id, path_prefix, owner_spec_id, owner_team, surface,
  allowed_callers, allowed_template_values, status, created_by_actor_id
)
VALUES
  (
    '00000000-0000-0000-0000-000000050116', '/v1/mapping', 'V2-035',
    'Import Mapping', 'operator',
    ARRAY['tenant_operator', 'tenant_manager', 'generated_ui_client']::TEXT[],
    '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'
  ),
  (
    '00000000-0000-0000-0000-000000050117', '/v1/catalog-import', 'V2-025',
    'Catalog Import', 'catalog_import',
    ARRAY['tenant_owner', 'tenant_operator', 'generated_ui_client', 'internal_service']::TEXT[],
    '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'
  )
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
  status, auth_class, idempotency_required, force_upgrade_allowed,
  kill_switch_allowed, mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  -- V2-035 mapping (seven public operations)
  ('00000000-0000-0000-0000-000000050301', '00000000-0000-0000-0000-000000050116', '/v1/mapping/runs', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050302', '00000000-0000-0000-0000-000000050116', '/v1/mapping/runs/{mapping_run_id}', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050303', '00000000-0000-0000-0000-000000050116', '/v1/mapping/runs/{mapping_run_id}/suggestions', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050304', '00000000-0000-0000-0000-000000050116', '/v1/mapping/suggestions/{suggestion_id}/decision', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050305', '00000000-0000-0000-0000-000000050116', '/v1/mapping/runs/{mapping_run_id}/profiles', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050306', '00000000-0000-0000-0000-000000050116', '/v1/mapping/profiles/{mapping_profile_id}/activate', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050307', '00000000-0000-0000-0000-000000050116', '/v1/mapping/profiles/{mapping_profile_id}/revoke', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  -- V2-025 catalog import (nine API-platform-approved operations)
  ('00000000-0000-0000-0000-000000050308', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/runs', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050309', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/runs/{import_run_id}', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050310', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/runs/{import_run_id}/validate', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050311', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/runs/{import_run_id}/preview', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050312', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/rows/{decision_id}', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050313', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/rows/{decision_id}/identity-binding', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050314', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/runs/{import_run_id}/approve', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050315', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/runs/{import_run_id}/apply', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050316', '00000000-0000-0000-0000-000000050117', '/v1/catalog-import/runs/{import_run_id}/repair', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  -- V2-039 commercial configuration and V2-024 confirmation (operator namespace)
  ('00000000-0000-0000-0000-000000050317', '00000000-0000-0000-0000-000000050102', '/v1/operator/commercial-configuration', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050318', '00000000-0000-0000-0000-000000050102', '/v1/operator/commercial-configuration/activations', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050319', '00000000-0000-0000-0000-000000050102', '/v1/operator/imports/{import_run_id}/published-confirmation', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb)
ON CONFLICT (route_pattern, method, api_major) DO UPDATE
SET namespace_id = EXCLUDED.namespace_id,
    schema_version = EXCLUDED.schema_version,
    status = EXCLUDED.status,
    auth_class = EXCLUDED.auth_class,
    idempotency_required = EXCLUDED.idempotency_required,
    force_upgrade_allowed = EXCLUDED.force_upgrade_allowed,
    kill_switch_allowed = EXCLUDED.kill_switch_allowed,
    mobile_impact_matrix = EXCLUDED.mobile_impact_matrix,
    sunset_gate_evidence = EXCLUDED.sunset_gate_evidence,
    updated_at = now();

-- +goose Down
-- Expand-only route registry evidence is intentionally retained.
