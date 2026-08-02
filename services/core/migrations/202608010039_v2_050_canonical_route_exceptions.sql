-- +goose Up
ALTER TABLE api_route_version
  DROP CONSTRAINT IF EXISTS api_route_version_force_upgrade_allowed_check;

ALTER TABLE api_route_version
  DROP CONSTRAINT IF EXISTS api_route_version_kill_switch_allowed_check;

UPDATE api_route_version
SET force_upgrade_allowed = route_pattern IN (
      '/v1/auth/logout',
      '/v1/_meta/version-policy',
      '/v1/_meta/support/blocked-client'
    ),
    kill_switch_allowed = route_pattern IN (
      '/v1/_meta/version-policy',
      '/v1/_meta/support/blocked-client'
    ),
    updated_at = now()
WHERE force_upgrade_allowed IS DISTINCT FROM (
        route_pattern IN (
          '/v1/auth/logout',
          '/v1/_meta/version-policy',
          '/v1/_meta/support/blocked-client'
        )
      )
   OR kill_switch_allowed IS DISTINCT FROM (
        route_pattern IN (
          '/v1/_meta/version-policy',
          '/v1/_meta/support/blocked-client'
        )
      );

UPDATE api_route_version
SET idempotency_required = true,
    updated_at = now()
WHERE route_pattern = '/v1/auth/session/context'
  AND method = 'POST'
  AND api_major = 1
  AND idempotency_required = false;

ALTER TABLE api_route_version
  ADD CONSTRAINT api_route_version_force_upgrade_allowed_check CHECK (
    force_upgrade_allowed = false
    OR route_pattern IN (
      '/v1/auth/logout',
      '/v1/_meta/version-policy',
      '/v1/_meta/support/blocked-client'
    )
  );

ALTER TABLE api_route_version
  ADD CONSTRAINT api_route_version_kill_switch_allowed_check CHECK (
    kill_switch_allowed = false
    OR route_pattern IN (
      '/v1/_meta/version-policy',
      '/v1/_meta/support/blocked-client'
    )
  );

-- +goose Down
-- Intentionally empty: route-exception metadata is corrected forward-only.
