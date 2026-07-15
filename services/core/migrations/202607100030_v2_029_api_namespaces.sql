-- +goose Up
ALTER TABLE api_namespace_registry
  DROP CONSTRAINT IF EXISTS api_namespace_registry_surface_check;

ALTER TABLE api_namespace_registry
  ADD CONSTRAINT api_namespace_registry_surface_check CHECK (
    surface IN ('customer', 'operator', 'owner', 'admin', 'auth', 'mobile', 'web', 'webhook', 'meta', 'support', 'uploads', 'internal')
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
VALUES
  (
    '00000000-0000-0000-0000-000000029101',
    '/v1/uploads',
    'V2-029',
    'Upload Operations',
    'uploads',
    ARRAY['tenant_owner', 'tenant_operator', 'generated_ui_client', 'platform_operator_with_case']::TEXT[],
    '{}'::jsonb,
    'active',
    '00000000-0000-0000-0000-000000029000'
  ),
  (
    '00000000-0000-0000-0000-000000029102',
    '/v1/internal',
    'V2-004/V2-050',
    'API Platform',
    'internal',
    ARRAY['internal_service']::TEXT[],
    '{}'::jsonb,
    'active',
    '00000000-0000-0000-0000-000000029000'
  )
ON CONFLICT (path_prefix) DO UPDATE
SET owner_spec_id = EXCLUDED.owner_spec_id,
    owner_team = EXCLUDED.owner_team,
    surface = EXCLUDED.surface,
    allowed_callers = EXCLUDED.allowed_callers,
    allowed_template_values = EXCLUDED.allowed_template_values,
    status = EXCLUDED.status,
    updated_at = now();
