-- +goose Up
-- V2-050 guarded, expand-only projection for the already-implemented V2-024
-- catalog HTTP records. Product behavior and cutover flags remain unchanged.

INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed,
  kill_switch_allowed, mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  (
    '00000000-0000-0000-0000-000000050322',
    '00000000-0000-0000-0000-000000050113',
    '/v1/catalog/categories', 'GET', 1, '1.0.0', 'active', 'bearer',
    false, false, false, '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000050323',
    '00000000-0000-0000-0000-000000050113',
    '/v1/catalog/listings', 'GET', 1, '1.0.0', 'active', 'bearer',
    false, false, false, '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000050324',
    '00000000-0000-0000-0000-000000050113',
    '/v1/catalog/listings/{listing_id}', 'GET', 1, '1.0.0', 'active', 'bearer',
    false, false, false, '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000050325',
    '00000000-0000-0000-0000-000000050102',
    '/v1/operator/catalog/listings/{listing_id}/visibility',
    'POST', 1, '1.0.0', 'active', 'bearer',
    true, false, false, '{}'::jsonb, '{}'::jsonb
  )
ON CONFLICT (route_pattern, method, api_major) DO NOTHING;

-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    WITH expected (
      method, route_pattern, route_id_suffix, namespace_id, idempotency_required
    ) AS (
      VALUES
        ('GET', '/v1/catalog/categories', '050322', '00000000-0000-0000-0000-000000050113', false),
        ('GET', '/v1/catalog/listings', '050323', '00000000-0000-0000-0000-000000050113', false),
        ('GET', '/v1/catalog/listings/{listing_id}', '050324', '00000000-0000-0000-0000-000000050113', false),
        ('POST', '/v1/operator/catalog/listings/{listing_id}/visibility', '050325', '00000000-0000-0000-0000-000000050102', true)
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
       OR actual.auth_class <> 'bearer'
       OR actual.idempotency_required <> expected.idempotency_required
       OR actual.force_upgrade_allowed
       OR actual.kill_switch_allowed
       OR actual.mobile_impact_matrix <> '{}'::jsonb
       OR actual.sunset_gate_evidence <> '{}'::jsonb
  ) THEN
    RAISE EXCEPTION 'V2-050 catalog route registry conflict';
  END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Expand-only route registry evidence is intentionally retained.
