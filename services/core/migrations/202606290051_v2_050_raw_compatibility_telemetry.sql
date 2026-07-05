-- +goose Up
CREATE TABLE IF NOT EXISTS api_raw_compatibility_observation (
  observation_id BIGSERIAL PRIMARY KEY,
  observed_at TIMESTAMPTZ NOT NULL,
  install_id_hash TEXT,
  app TEXT NOT NULL,
  platform TEXT NOT NULL,
  native_version TEXT NOT NULL,
  runtime_version TEXT NOT NULL,
  api_client_version TEXT NOT NULL,
  update_channel TEXT NOT NULL,
  route_pattern TEXT NOT NULL,
  method TEXT NOT NULL,
  decision TEXT NOT NULL,
  cohort_type TEXT NOT NULL,
  request_count BIGINT NOT NULL DEFAULT 1,
  unsupported_client BOOLEAN NOT NULL DEFAULT false,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT api_raw_compatibility_observation_app_check CHECK (app IN ('customer', 'picker', 'rider')),
  CONSTRAINT api_raw_compatibility_observation_platform_check CHECK (platform IN ('android', 'ios')),
  CONSTRAINT api_raw_compatibility_observation_version_check CHECK (
    native_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
    AND runtime_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
    AND api_client_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  ),
  CONSTRAINT api_raw_compatibility_observation_channel_check CHECK (
    update_channel IN ('development', 'preview', 'staging', 'production')
  ),
  CONSTRAINT api_raw_compatibility_observation_install_hash_check CHECK (
    install_id_hash IS NULL OR install_id_hash ~ '^sha256:[0-9a-f]{64}$'
  ),
  CONSTRAINT api_raw_compatibility_observation_method_check CHECK (
    method IN ('GET', 'POST', 'PATCH', 'PUT', 'DELETE', 'OPTIONS')
  ),
  CONSTRAINT api_raw_compatibility_observation_cohort_type_check CHECK (
    cohort_type IN ('active_install', 'route_request', 'sunset_gate')
  ),
  CONSTRAINT api_raw_compatibility_observation_count_check CHECK (request_count > 0)
);

CREATE INDEX IF NOT EXISTS api_raw_compatibility_observation_window_idx
  ON api_raw_compatibility_observation (observed_at);

CREATE INDEX IF NOT EXISTS api_raw_compatibility_observation_active_mobile_idx
  ON api_raw_compatibility_observation (cohort_type, observed_at, app, platform)
  WHERE cohort_type = 'active_install';

CREATE INDEX IF NOT EXISTS api_raw_compatibility_observation_route_idx
  ON api_raw_compatibility_observation (route_pattern, method, observed_at);

-- +goose Down
DROP TABLE IF EXISTS api_raw_compatibility_observation;
