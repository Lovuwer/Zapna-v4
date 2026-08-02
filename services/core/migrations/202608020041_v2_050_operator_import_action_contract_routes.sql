-- +goose Up
-- V2-050 additive route-registry projection for the two read-only action
-- contract seams. Namespace ownership is already established by
-- 202608010040_v2_050_operator_import_route_registry.sql; this migration
-- inserts only the newly approved route rows.

INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed,
  kill_switch_allowed, mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  (
    '00000000-0000-0000-0000-000000050320',
    '00000000-0000-0000-0000-000000050116',
    '/v1/mapping/profiles/{mapping_profile_id}', 'GET', 1, '1.0.0', 'active',
    'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb
  ),
  (
    '00000000-0000-0000-0000-000000050321',
    '00000000-0000-0000-0000-000000050117',
    '/v1/catalog-import/runs/{import_run_id}/rows/{staged_row_id}/action-coordinate',
    'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb
  )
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
