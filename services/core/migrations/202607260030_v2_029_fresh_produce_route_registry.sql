-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
  affected integer;
BEGIN
  INSERT INTO api_route_version (
    route_version_id, namespace_id, route_pattern, method, api_major,
    schema_version, status, auth_class, idempotency_required,
    force_upgrade_allowed, kill_switch_allowed, mobile_impact_matrix,
    sunset_gate_evidence
  )
  VALUES (
    '00000000-0000-0000-0000-000000029210',
    '00000000-0000-0000-0000-000000029101',
    '/v1/uploads/fresh-produce-sheets',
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
  SET route_pattern = EXCLUDED.route_pattern
  WHERE api_route_version.route_version_id = EXCLUDED.route_version_id
    AND api_route_version.namespace_id = EXCLUDED.namespace_id
    AND api_route_version.schema_version = EXCLUDED.schema_version
    AND api_route_version.status = EXCLUDED.status
    AND api_route_version.auth_class = EXCLUDED.auth_class
    AND api_route_version.idempotency_required = EXCLUDED.idempotency_required
    AND api_route_version.force_upgrade_allowed = EXCLUDED.force_upgrade_allowed
    AND api_route_version.kill_switch_allowed = EXCLUDED.kill_switch_allowed
    AND api_route_version.mobile_impact_matrix = EXCLUDED.mobile_impact_matrix
    AND api_route_version.sunset_gate_evidence = EXCLUDED.sunset_gate_evidence;

  GET DIAGNOSTICS affected = ROW_COUNT;
  IF affected <> 1 THEN
    RAISE EXCEPTION 'V2-029 fresh-produce route registry conflict'
      USING ERRCODE = '23514';
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Expand-only route registry evidence is intentionally retained.
