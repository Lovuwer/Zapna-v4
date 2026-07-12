-- +goose Up
INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
  mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  ('00000000-0000-0000-0000-000000029201', '00000000-0000-0000-0000-000000029101', '/v1/uploads/stock-sheets', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000029202', '00000000-0000-0000-0000-000000029101', '/v1/uploads/product-images', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000029203', '00000000-0000-0000-0000-000000029101', '/v1/uploads/{upload_id}/finalize', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000029204', '00000000-0000-0000-0000-000000029101', '/v1/uploads/{upload_id}', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000029205', '00000000-0000-0000-0000-000000029101', '/v1/uploads/{upload_id}/cancel', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb)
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
