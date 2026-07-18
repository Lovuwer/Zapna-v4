-- +goose Up
-- V2-033 completes the V2-050 route registry for the bounded parser/staging API.
INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
  mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  (
    '00000000-0000-0000-0000-000000033201', '00000000-0000-0000-0000-000000033101',
    '/v1/imports/parse-runs', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false,
    '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000033202', '00000000-0000-0000-0000-000000033101',
    '/v1/imports/parse-runs/{parse_run_id}', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false,
    '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000033203', '00000000-0000-0000-0000-000000033101',
    '/v1/imports/parse-runs/{parse_run_id}/rows', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false,
    '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000033204', '00000000-0000-0000-0000-000000029102',
    '/v1/internal/imports/parse-runs/{parse_run_id}/sample', 'GET', 1, '1.0.0', 'active', 'service_token', false, false, false,
    '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000033205', '00000000-0000-0000-0000-000000029102',
    '/v1/internal/imports/parse-runs/{parse_run_id}/handoff', 'GET', 1, '1.0.0', 'active', 'service_token', false, false, false,
    '{}'::jsonb, '{}'::jsonb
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
-- Expand-only route registry evidence is intentionally retained.
