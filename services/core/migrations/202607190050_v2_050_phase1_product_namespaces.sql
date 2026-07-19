-- +goose Up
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
    '00000000-0000-0000-0000-000000050113',
    '/v1/catalog',
    'V2-024/V2-025/V2-018',
    'Catalog',
    'customer',
    ARRAY['customer-app', 'picker-app', 'tenant_operator', 'internal_service']::TEXT[],
    '{}'::jsonb,
    'active',
    '00000000-0000-0000-0000-000000050000'
  ),
  (
    '00000000-0000-0000-0000-000000050114',
    '/v1/picker',
    'V2-016',
    'Store Operations',
    'mobile',
    ARRAY['picker-app', 'tenant_operator', 'internal_service']::TEXT[],
    '{}'::jsonb,
    'active',
    '00000000-0000-0000-0000-000000050000'
  ),
  (
    '00000000-0000-0000-0000-000000050115',
    '/v1/rider',
    'V2-015/V2-028',
    'Delivery Operations',
    'mobile',
    ARRAY['rider-app', 'tenant_operator', 'internal_service']::TEXT[],
    '{}'::jsonb,
    'active',
    '00000000-0000-0000-0000-000000050000'
  );
