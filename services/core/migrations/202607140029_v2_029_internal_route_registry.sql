-- +goose Up
INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
  mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  ('00000000-0000-0000-0000-000000029208', '00000000-0000-0000-0000-000000029102', '/v1/internal/uploads/variant-origin/{variant_ref}', 'GET', 1, '1.0.0', 'active', 'service', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000029209', '00000000-0000-0000-0000-000000029102', '/v1/internal/uploads/variant-authorize/{variant_ref}', 'GET', 1, '1.0.0', 'active', 'service', false, false, false, '{}'::jsonb, '{}'::jsonb)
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
