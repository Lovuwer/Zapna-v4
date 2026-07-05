-- +goose Up
-- V2-026 runtime routes must be present in the V2-050 route registry before
-- core can pass fail-closed startup reconciliation in ci/staging/production.
-- Stale V2-026 auth-security-event repair paths can replay post-057 migrations
-- in schemas that record the V2-050 baseline without carrying its route
-- registry tables. In that pre-baseline shape, this seed is intentionally a
-- no-op so audit repair can still fail closed and restore auth_security_event.

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regclass('api_route_version') IS NULL THEN
    RETURN;
  END IF;

  EXECUTE $route_seed$
    ALTER TABLE api_route_version
      DROP CONSTRAINT IF EXISTS api_route_version_force_upgrade_allowed_check;

    ALTER TABLE api_route_version
      ADD CONSTRAINT api_route_version_force_upgrade_allowed_check CHECK (
        force_upgrade_allowed = false
        OR route_pattern IN (
          '/v1/auth/logout',
          '/v1/auth/logout-all',
          '/v1/auth/otp/send',
          '/v1/auth/otp/verify',
          '/v1/auth/session/context',
          '/v1/auth/sessions',
          '/v1/auth/sessions/{session_id}',
          '/v1/auth/step-up/challenges',
          '/v1/auth/step-up/challenges/{challenge_id}/verify',
          '/v1/_meta/version-policy',
          '/v1/_meta/support/blocked-client'
        )
      );

    ALTER TABLE api_route_version
      DROP CONSTRAINT IF EXISTS api_route_version_kill_switch_allowed_check;

    ALTER TABLE api_route_version
      ADD CONSTRAINT api_route_version_kill_switch_allowed_check CHECK (
        kill_switch_allowed = false
        OR route_pattern IN (
          '/v1/auth/logout',
          '/v1/auth/logout-all',
          '/v1/auth/otp/send',
          '/v1/auth/otp/verify',
          '/v1/auth/session/context',
          '/v1/auth/sessions',
          '/v1/auth/sessions/{session_id}',
          '/v1/auth/step-up/challenges',
          '/v1/auth/step-up/challenges/{challenge_id}/verify',
          '/v1/_meta/version-policy',
          '/v1/_meta/support/blocked-client'
        )
      );

    INSERT INTO api_route_version (
      route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
      status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
      mobile_impact_matrix, sunset_gate_evidence
    )
    VALUES
      ('00000000-0000-0000-0000-000000026201', '00000000-0000-0000-0000-000000050105', '/v1/auth/session/context', 'POST', 1, '1.0.0', 'active', 'bearer', false, true, true, '{}'::jsonb, '{}'::jsonb),
      ('00000000-0000-0000-0000-000000026202', '00000000-0000-0000-0000-000000050105', '/v1/auth/step-up/challenges', 'POST', 1, '1.0.0', 'active', 'bearer', true, true, true, '{}'::jsonb, '{}'::jsonb),
      ('00000000-0000-0000-0000-000000026203', '00000000-0000-0000-0000-000000050105', '/v1/auth/step-up/challenges/{challenge_id}/verify', 'POST', 1, '1.0.0', 'active', 'bearer', true, true, true, '{}'::jsonb, '{}'::jsonb),
      ('00000000-0000-0000-0000-000000026204', '00000000-0000-0000-0000-000000050105', '/v1/auth/logout', 'POST', 1, '1.0.0', 'active', 'bearer', true, true, true, '{}'::jsonb, '{}'::jsonb),
      ('00000000-0000-0000-0000-000000026205', '00000000-0000-0000-0000-000000050105', '/v1/auth/logout-all', 'POST', 1, '1.0.0', 'active', 'bearer', true, true, true, '{}'::jsonb, '{}'::jsonb),
      ('00000000-0000-0000-0000-000000026206', '00000000-0000-0000-0000-000000050105', '/v1/auth/sessions', 'GET', 1, '1.0.0', 'active', 'bearer', false, true, true, '{}'::jsonb, '{}'::jsonb),
      ('00000000-0000-0000-0000-000000026207', '00000000-0000-0000-0000-000000050105', '/v1/auth/sessions/{session_id}', 'DELETE', 1, '1.0.0', 'active', 'bearer', true, true, true, '{}'::jsonb, '{}'::jsonb),
      ('00000000-0000-0000-0000-000000026208', '00000000-0000-0000-0000-000000050104', '/v1/admin/auth-support-recovery/{case_id}/risk-unlock', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb)
    ON CONFLICT (route_pattern, method, api_major) DO UPDATE
    SET namespace_id = EXCLUDED.namespace_id,
        schema_version = EXCLUDED.schema_version,
        status = EXCLUDED.status,
        auth_class = EXCLUDED.auth_class,
        idempotency_required = EXCLUDED.idempotency_required,
        force_upgrade_allowed = EXCLUDED.force_upgrade_allowed,
        kill_switch_allowed = EXCLUDED.kill_switch_allowed,
        updated_at = now();
  $route_seed$;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- Expand-only route registry seed. Rows and widened constraints are preserved.
