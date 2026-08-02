-- +goose Up
-- The original V2-050 seed classified the OpenAPI contract endpoint as public,
-- while the runtime route uses the internal-network adapter.  V2-050 registry
-- auth classes use the normalized `service` value for that adapter.  Keep this
-- repair forward-only so an already-applied migration is never rewritten.
UPDATE api_route_version
SET auth_class = 'service',
    updated_at = now()
WHERE route_pattern = '/v1/openapi.json'
  AND method = 'GET'
  AND api_major = 1
  AND auth_class = 'public';

-- +goose Down
-- Intentionally empty: the V2-050 registry seed is immutable once applied.
