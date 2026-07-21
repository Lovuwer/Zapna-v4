-- +goose Up
-- V2-033 extends the V2-050 registry with the public imports namespace and
-- parse-start route. Capability grants remain V2-026 actor data; this seed
-- does not invent roles or grant capability to any actor.
ALTER TABLE api_namespace_registry
  DROP CONSTRAINT IF EXISTS api_namespace_registry_surface_check;

ALTER TABLE api_namespace_registry
  ADD CONSTRAINT api_namespace_registry_surface_check CHECK (
    surface IN ('customer', 'operator', 'owner', 'admin', 'auth', 'mobile', 'web', 'webhook', 'meta', 'support', 'uploads', 'imports', 'internal')
  );

INSERT INTO api_namespace_registry (
  namespace_id,
  path_prefix,
  owner_spec_id,
  owner_team,
  surface,
  allowed_callers,
  allowed_template_values,
  status,
  created_by_actor_id
)
VALUES (
  '00000000-0000-0000-0000-000000033101',
  '/v1/imports',
  'V2-033',
  'Import Parser',
  'imports',
  ARRAY['tenant_owner', 'tenant_operator', 'generated_ui_client']::TEXT[],
  '{}'::jsonb,
  'active',
  '00000000-0000-0000-0000-000000033000'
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
  status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
  mobile_impact_matrix, sunset_gate_evidence
)
VALUES (
  '00000000-0000-0000-0000-000000033201',
  '00000000-0000-0000-0000-000000033101',
  '/v1/imports/parse-runs',
  'POST',
  1,
  '1.0.0',
  'active',
  'bearer',
  true,
  false,
  false,
  '{}'::jsonb,
  '{}'::jsonb
)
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
-- Expand-only namespace and route registry evidence is intentionally retained.
