-- +goose Up
-- V2-050 guarded, expand-only projection for the owner bootstrap, operator
-- workspace, and operator device-binding routes introduced after the retained
-- host's previous route-registry head.

INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed,
  kill_switch_allowed, mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  (
    '00000000-0000-0000-0000-000000050326',
    '00000000-0000-0000-0000-000000050103',
    '/v1/owner/signup/start', 'POST', 1, '1.0.0', 'active', 'public',
    true, false, false, '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000050327',
    '00000000-0000-0000-0000-000000050103',
    '/v1/owner/signup/complete', 'POST', 1, '1.0.0', 'active', 'public',
    true, false, false, '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000050328',
    '00000000-0000-0000-0000-000000050103',
    '/v1/owner/store-shell', 'GET', 1, '1.0.0', 'active', 'bearer',
    false, false, false, '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000050329',
    '00000000-0000-0000-0000-000000050102',
    '/v1/operator/workspace', 'GET', 1, '1.0.0', 'active', 'bearer',
    false, false, false, '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000050330',
    '00000000-0000-0000-0000-000000050105',
    '/v1/auth/session/device-bind', 'POST', 1, '1.0.0', 'active', 'bearer',
    true, false, false, '{}'::jsonb, '{}'::jsonb
  )
ON CONFLICT (route_pattern, method, api_major) DO NOTHING;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    WITH expected (
      method, route_pattern, route_id_suffix, namespace_id, auth_class,
      idempotency_required
    ) AS (
      VALUES
        ('POST', '/v1/owner/signup/start', '050326', '00000000-0000-0000-0000-000000050103', 'public', true),
        ('POST', '/v1/owner/signup/complete', '050327', '00000000-0000-0000-0000-000000050103', 'public', true),
        ('GET', '/v1/owner/store-shell', '050328', '00000000-0000-0000-0000-000000050103', 'bearer', false),
        ('GET', '/v1/operator/workspace', '050329', '00000000-0000-0000-0000-000000050102', 'bearer', false),
        ('POST', '/v1/auth/session/device-bind', '050330', '00000000-0000-0000-0000-000000050105', 'bearer', true)
    )
    SELECT 1
    FROM expected
    LEFT JOIN api_route_version AS actual
      ON actual.route_pattern = expected.route_pattern
     AND actual.method = expected.method
     AND actual.api_major = 1
    WHERE actual.route_version_id IS NULL
       OR actual.route_version_id::text <> '00000000-0000-0000-0000-000000' || expected.route_id_suffix
       OR actual.namespace_id::text <> expected.namespace_id
       OR actual.schema_version <> '1.0.0'
       OR actual.status <> 'active'
       OR actual.auth_class <> expected.auth_class
       OR actual.idempotency_required <> expected.idempotency_required
       OR actual.force_upgrade_allowed
       OR actual.kill_switch_allowed
       OR actual.mobile_impact_matrix <> '{}'::jsonb
       OR actual.sunset_gate_evidence <> '{}'::jsonb
  ) THEN
    RAISE EXCEPTION 'V2-050 owner/operator route registry conflict';
  END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Expand-only route registry evidence is intentionally retained.
