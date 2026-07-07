-- +goose Up
CREATE TABLE IF NOT EXISTS api_namespace_registry (
  namespace_id UUID PRIMARY KEY,
  path_prefix TEXT NOT NULL,
  api_major INTEGER GENERATED ALWAYS AS (substring(path_prefix from '^/v([1-9][0-9]*)/')::INTEGER) STORED NOT NULL,
  owner_spec_id TEXT NOT NULL,
  owner_team TEXT NOT NULL,
  surface TEXT NOT NULL,
  allowed_callers TEXT[] NOT NULL,
  allowed_template_values JSONB NOT NULL DEFAULT '{}'::jsonb,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_by_actor_id UUID NOT NULL,
  CONSTRAINT api_namespace_registry_path_prefix_regex_check CHECK (
    path_prefix ~ '^/v[1-9][0-9]*/([a-z0-9_-]+|_meta|openapi\.json)(/([a-z0-9_-]+|\{[a-z][a-z0-9_]*\})){0,2}$'
  ),
  CONSTRAINT api_namespace_registry_api_major_check CHECK (api_major >= 1),
  CONSTRAINT api_namespace_registry_surface_check CHECK (
    surface IN ('customer', 'operator', 'owner', 'admin', 'auth', 'mobile', 'web', 'webhook', 'meta')
  ),
  CONSTRAINT api_namespace_registry_status_check CHECK (status IN ('active', 'deprecated', 'blocked')),
  CONSTRAINT api_namespace_registry_allowed_callers_check CHECK (cardinality(allowed_callers) > 0),
  CONSTRAINT api_namespace_registry_forbidden_alias_check CHECK (
    path_prefix NOT IN ('/v1/op', '/v1/platform', '/operator')
    AND path_prefix NOT LIKE '/v1/op/%'
    AND path_prefix NOT LIKE '/v1/platform/%'
    AND path_prefix NOT LIKE '/operator/%'
  ),
  CONSTRAINT api_namespace_registry_template_values_check CHECK (
    path_prefix !~ '\{[a-z][a-z0-9_]*\}'
    OR (jsonb_typeof(allowed_template_values) = 'object' AND allowed_template_values <> '{}'::jsonb)
  )
);

CREATE UNIQUE INDEX IF NOT EXISTS api_namespace_registry_path_prefix_idx
  ON api_namespace_registry (path_prefix);

CREATE UNIQUE INDEX IF NOT EXISTS api_namespace_registry_id_major_idx
  ON api_namespace_registry (namespace_id, api_major);

CREATE INDEX IF NOT EXISTS api_namespace_registry_surface_status_idx
  ON api_namespace_registry (surface, status);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION api_add_business_days(start_at TIMESTAMPTZ, business_days INTEGER)
RETURNS TIMESTAMPTZ
LANGUAGE plpgsql
IMMUTABLE
AS $$
DECLARE
  cursor_at TIMESTAMP := start_at AT TIME ZONE 'UTC';
  remaining INTEGER := business_days;
BEGIN
  IF business_days < 0 THEN
    RAISE EXCEPTION 'business_days must be non-negative'
      USING ERRCODE = '22023', CONSTRAINT = 'api_add_business_days_non_negative';
  END IF;

  WHILE remaining > 0 LOOP
    cursor_at := cursor_at + INTERVAL '1 day';
    IF EXTRACT(ISODOW FROM cursor_at) < 6 THEN
      remaining := remaining - 1;
    END IF;
  END LOOP;

  RETURN cursor_at AT TIME ZONE 'UTC';
END;
$$;
-- +goose StatementEnd

CREATE TABLE IF NOT EXISTS api_version_emergency_exception (
  emergency_exception_id UUID PRIMARY KEY,
  incident_id TEXT NOT NULL,
  scope TEXT NOT NULL,
  route_version_id UUID,
  policy_id UUID,
  rollout_id UUID,
  reason_code TEXT NOT NULL,
  user_impact_note TEXT NOT NULL,
  support_note TEXT NOT NULL,
  fallback_plan TEXT NOT NULL,
  approved_by_actor_id UUID NOT NULL,
  security_sre_approved_by_actor_id UUID NOT NULL,
  post_incident_review_due_at TIMESTAMPTZ NOT NULL,
  post_incident_review_completed_at TIMESTAMPTZ,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT api_version_emergency_exception_scope_check CHECK (
    scope IN ('route', 'mobile_policy', 'eas_rollout', 'telemetry_retention')
  ),
  CONSTRAINT api_version_emergency_exception_status_check CHECK (status IN ('open', 'review_due', 'closed', 'revoked')),
  CONSTRAINT api_version_emergency_exception_reference_check CHECK (
    (scope = 'route' AND route_version_id IS NOT NULL AND policy_id IS NULL AND rollout_id IS NULL)
    OR (scope = 'mobile_policy' AND route_version_id IS NULL AND policy_id IS NOT NULL AND rollout_id IS NULL)
    OR (scope = 'eas_rollout' AND route_version_id IS NULL AND policy_id IS NULL AND rollout_id IS NOT NULL)
    OR (scope = 'telemetry_retention' AND route_version_id IS NULL AND policy_id IS NULL AND rollout_id IS NULL)
  ),
  CONSTRAINT api_version_emergency_exception_review_window_check CHECK (
    post_incident_review_due_at <= api_add_business_days(created_at, 5)
  )
);

ALTER TABLE api_version_emergency_exception
  DROP CONSTRAINT IF EXISTS api_version_emergency_exception_review_window_check;

ALTER TABLE api_version_emergency_exception
  DROP CONSTRAINT IF EXISTS api_version_emergency_exception_reference_check;

ALTER TABLE api_version_emergency_exception
  ADD CONSTRAINT api_version_emergency_exception_reference_check CHECK (
    (scope = 'route' AND route_version_id IS NOT NULL AND policy_id IS NULL AND rollout_id IS NULL)
    OR (scope = 'mobile_policy' AND route_version_id IS NULL AND policy_id IS NOT NULL AND rollout_id IS NULL)
    OR (scope = 'eas_rollout' AND route_version_id IS NULL AND policy_id IS NULL AND rollout_id IS NOT NULL)
    OR (scope = 'telemetry_retention' AND route_version_id IS NULL AND policy_id IS NULL AND rollout_id IS NULL)
  );

ALTER TABLE api_version_emergency_exception
  ADD CONSTRAINT api_version_emergency_exception_review_window_check CHECK (
    post_incident_review_due_at <= api_add_business_days(created_at, 5)
  );

CREATE TABLE IF NOT EXISTS api_route_version (
  route_version_id UUID PRIMARY KEY,
  namespace_id UUID NOT NULL REFERENCES api_namespace_registry(namespace_id),
  route_pattern TEXT NOT NULL,
  method TEXT NOT NULL,
  api_major INTEGER NOT NULL,
  schema_version TEXT NOT NULL,
  status TEXT NOT NULL,
  auth_class TEXT NOT NULL,
  idempotency_required BOOLEAN NOT NULL,
  force_upgrade_allowed BOOLEAN NOT NULL DEFAULT false,
  kill_switch_allowed BOOLEAN NOT NULL DEFAULT false,
  mobile_impact_matrix JSONB NOT NULL DEFAULT '{}'::jsonb,
  sunset_gate_evidence JSONB NOT NULL DEFAULT '{}'::jsonb,
  deprecated_at TIMESTAMPTZ,
  sunset_at TIMESTAMPTZ,
  replacement_route TEXT,
  migration_doc_url TEXT,
  emergency_exception_id UUID REFERENCES api_version_emergency_exception(emergency_exception_id),
  expected_version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT api_route_version_method_check CHECK (method IN ('GET', 'POST', 'PATCH', 'PUT', 'DELETE', 'OPTIONS')),
  CONSTRAINT api_route_version_status_check CHECK (status IN ('proposed', 'active', 'deprecated', 'sunset', 'archived')),
  CONSTRAINT api_route_version_auth_class_check CHECK (auth_class IN ('public', 'bearer', 'service', 'provider_signature')),
  CONSTRAINT api_route_version_api_major_check CHECK (api_major >= 1),
  CONSTRAINT api_route_version_schema_version_check CHECK (
    schema_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  ),
  CONSTRAINT api_route_version_route_pattern_check CHECK (
    route_pattern ~ '^/v[1-9][0-9]*/([a-z0-9_.-]+|_meta|openapi\.json|\{[a-z][a-z0-9_]*\})(/([a-z0-9_.-]+|\{[a-z][a-z0-9_]*\}))*$'
  ),
  CONSTRAINT api_route_version_route_major_check CHECK (
    api_major = substring(route_pattern from '^/v([1-9][0-9]*)/')::INTEGER
  ),
  CONSTRAINT api_route_version_deprecated_fields_check CHECK (
    status NOT IN ('deprecated', 'sunset', 'archived')
    OR deprecated_at IS NOT NULL
  ),
  CONSTRAINT api_route_version_sunset_fields_check CHECK (
    status NOT IN ('sunset', 'archived')
    OR sunset_at IS NOT NULL
  ),
  CONSTRAINT api_route_version_sunset_window_check CHECK (
    sunset_at IS NULL
    OR deprecated_at IS NULL
    OR emergency_exception_id IS NOT NULL
    OR sunset_at >= deprecated_at + INTERVAL '180 days'
  ),
  CONSTRAINT api_route_version_replacement_or_doc_check CHECK (
    status NOT IN ('deprecated', 'sunset')
    OR replacement_route IS NOT NULL
    OR migration_doc_url IS NOT NULL
    OR emergency_exception_id IS NOT NULL
  ),
  CONSTRAINT api_route_version_force_upgrade_allowed_check CHECK (
    force_upgrade_allowed = false
    OR route_pattern IN ('/v1/auth/logout', '/v1/auth/otp/send', '/v1/auth/otp/verify', '/v1/_meta/version-policy', '/v1/_meta/support/blocked-client')
  ),
  CONSTRAINT api_route_version_kill_switch_allowed_check CHECK (
    kill_switch_allowed = false
    OR route_pattern IN ('/v1/auth/otp/send', '/v1/auth/otp/verify', '/v1/_meta/version-policy', '/v1/_meta/support/blocked-client')
  ),
  CONSTRAINT api_route_version_expected_version_check CHECK (expected_version >= 1)
);

CREATE UNIQUE INDEX IF NOT EXISTS api_route_version_pattern_method_major_idx
  ON api_route_version (route_pattern, method, api_major);

CREATE INDEX IF NOT EXISTS api_route_version_status_sunset_idx
  ON api_route_version (status, sunset_at);

CREATE INDEX IF NOT EXISTS api_route_version_namespace_status_idx
  ON api_route_version (namespace_id, status);

CREATE INDEX IF NOT EXISTS api_route_version_pattern_method_idx
  ON api_route_version (route_pattern, method);

-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'api_route_version_route_pattern_method_unique'
  ) THEN
    ALTER TABLE api_route_version
      ADD CONSTRAINT api_route_version_route_pattern_method_unique UNIQUE (route_pattern, method);
  END IF;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION api_segment_boundary_prefix_match(path_prefix TEXT, route_pattern TEXT)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  SELECT route_pattern = path_prefix
    OR (
      length(route_pattern) > length(path_prefix)
      AND left(route_pattern, length(path_prefix)) = path_prefix
      AND substring(route_pattern from length(path_prefix) + 1 for 1) = '/'
    );
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION api_route_version_validate_namespace()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
  namespace_prefix TEXT;
  namespace_major INTEGER;
BEGIN
  SELECT path_prefix, api_major
    INTO namespace_prefix, namespace_major
  FROM api_namespace_registry
  WHERE namespace_id = NEW.namespace_id;

  IF namespace_prefix IS NULL THEN
    RAISE EXCEPTION 'api_route_version namespace_id % does not exist', NEW.namespace_id
      USING ERRCODE = '23503', CONSTRAINT = 'api_route_version_namespace_id_fkey';
  END IF;

  IF NEW.api_major <> namespace_major THEN
    RAISE EXCEPTION 'api_route_version api_major % does not match namespace api_major %', NEW.api_major, namespace_major
      USING ERRCODE = '23514', CONSTRAINT = 'api_route_version_namespace_major_check';
  END IF;

  IF NOT api_segment_boundary_prefix_match(namespace_prefix, NEW.route_pattern) THEN
    RAISE EXCEPTION 'api_route_version route_pattern % is outside namespace %', NEW.route_pattern, namespace_prefix
      USING ERRCODE = '23514', CONSTRAINT = 'api_route_version_namespace_prefix_check';
  END IF;

  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS api_route_version_namespace_consistency ON api_route_version;
CREATE TRIGGER api_route_version_namespace_consistency
  BEFORE INSERT OR UPDATE OF namespace_id, route_pattern, api_major ON api_route_version
  FOR EACH ROW
  EXECUTE FUNCTION api_route_version_validate_namespace();

CREATE TABLE IF NOT EXISTS api_contract_snapshot (
  snapshot_id UUID PRIMARY KEY,
  api_major INTEGER NOT NULL,
  openapi_sha256 TEXT NOT NULL,
  client_package_version TEXT NOT NULL,
  git_sha TEXT NOT NULL,
  change_class TEXT NOT NULL,
  generated_at TIMESTAMPTZ NOT NULL,
  approved_by_actor_id UUID,
  CONSTRAINT api_contract_snapshot_api_major_check CHECK (api_major >= 1),
  CONSTRAINT api_contract_snapshot_openapi_sha256_check CHECK (openapi_sha256 ~ '^[a-f0-9]{64}$'),
  CONSTRAINT api_contract_snapshot_client_version_check CHECK (
    client_package_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  ),
  CONSTRAINT api_contract_snapshot_git_sha_check CHECK (git_sha ~ '^[A-Fa-f0-9]{7,64}$'),
  CONSTRAINT api_contract_snapshot_change_class_check CHECK (change_class IN ('none', 'patch', 'additive', 'breaking')),
  CONSTRAINT api_contract_snapshot_breaking_approver_check CHECK (
    change_class <> 'breaking' OR approved_by_actor_id IS NOT NULL
  )
);

CREATE INDEX IF NOT EXISTS api_contract_snapshot_major_generated_idx
  ON api_contract_snapshot (api_major, generated_at DESC);

CREATE TABLE IF NOT EXISTS mobile_app_release (
  release_id UUID PRIMARY KEY,
  app TEXT NOT NULL,
  platform TEXT NOT NULL,
  native_version TEXT NOT NULL,
  build_number TEXT NOT NULL,
  runtime_version TEXT NOT NULL,
  update_channel TEXT NOT NULL,
  api_client_version TEXT NOT NULL,
  eas_build_id TEXT NOT NULL,
  store_release_track TEXT NOT NULL,
  status TEXT NOT NULL,
  production_release_sequence INTEGER,
  production_activated_at TIMESTAMPTZ,
  released_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT mobile_app_release_app_check CHECK (app IN ('customer', 'picker', 'rider')),
  CONSTRAINT mobile_app_release_platform_check CHECK (platform IN ('android', 'ios')),
  CONSTRAINT mobile_app_release_native_version_check CHECK (
    native_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  ),
  CONSTRAINT mobile_app_release_api_client_version_check CHECK (
    api_client_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  ),
  CONSTRAINT mobile_app_release_channel_check CHECK (update_channel IN ('development', 'preview', 'staging', 'production')),
  CONSTRAINT mobile_app_release_store_track_check CHECK (
    store_release_track IN ('internal', 'closed', 'testflight', 'production', 'not_submitted')
  ),
  CONSTRAINT mobile_app_release_status_check CHECK (
    status IN ('draft', 'internal_test', 'beta', 'production_rollout', 'production_active', 'deprecated', 'blocked', 'archived')
  ),
  CONSTRAINT mobile_app_release_production_sequence_check CHECK (
    (update_channel = 'production' AND status = 'production_active' AND production_release_sequence IS NOT NULL AND production_activated_at IS NOT NULL AND released_at IS NOT NULL)
    OR (status <> 'production_active' AND production_release_sequence IS NULL)
  )
);

ALTER TABLE mobile_app_release
  DROP CONSTRAINT IF EXISTS mobile_app_release_production_sequence_check;

ALTER TABLE mobile_app_release
  ADD CONSTRAINT mobile_app_release_production_sequence_check CHECK (
    (update_channel = 'production' AND status = 'production_active' AND production_release_sequence IS NOT NULL AND production_activated_at IS NOT NULL AND released_at IS NOT NULL)
    OR (status <> 'production_active' AND production_release_sequence IS NULL)
  );

CREATE UNIQUE INDEX IF NOT EXISTS mobile_app_release_version_build_idx
  ON mobile_app_release (app, platform, native_version, build_number);

CREATE UNIQUE INDEX IF NOT EXISTS mobile_app_release_active_runtime_idx
  ON mobile_app_release (app, platform, runtime_version, update_channel, status)
  WHERE status IN ('production_active', 'production_rollout');

CREATE UNIQUE INDEX IF NOT EXISTS mobile_app_release_production_sequence_idx
  ON mobile_app_release (app, platform, production_release_sequence)
  WHERE production_release_sequence IS NOT NULL;

CREATE INDEX IF NOT EXISTS mobile_app_release_cycles_idx
  ON mobile_app_release (app, platform, update_channel, status, production_release_sequence, released_at);

CREATE TABLE IF NOT EXISTS mobile_compatibility_policy (
  policy_id UUID PRIMARY KEY,
  app TEXT NOT NULL,
  platform TEXT NOT NULL,
  environment TEXT NOT NULL,
  min_supported_native_version TEXT NOT NULL,
  recommended_native_version TEXT NOT NULL,
  min_supported_runtime_version TEXT NOT NULL,
  min_supported_api_client_version TEXT NOT NULL,
  grace_period_days INTEGER NOT NULL DEFAULT 30,
  grace_started_at TIMESTAMPTZ,
  store_url TEXT NOT NULL,
  release_notes_url TEXT NOT NULL,
  decision_mode TEXT NOT NULL,
  status TEXT NOT NULL,
  reason TEXT NOT NULL,
  approved_by_actor_id UUID,
  expected_version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT mobile_compatibility_policy_app_check CHECK (app IN ('customer', 'picker', 'rider')),
  CONSTRAINT mobile_compatibility_policy_platform_check CHECK (platform IN ('android', 'ios')),
  CONSTRAINT mobile_compatibility_policy_environment_check CHECK (environment IN ('development', 'preview', 'staging', 'production')),
  CONSTRAINT mobile_compatibility_policy_native_version_check CHECK (
    min_supported_native_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
    AND recommended_native_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  ),
  CONSTRAINT mobile_compatibility_policy_api_client_version_check CHECK (
    min_supported_api_client_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  ),
  CONSTRAINT mobile_compatibility_policy_grace_period_check CHECK (grace_period_days >= 0),
  CONSTRAINT mobile_compatibility_policy_decision_mode_check CHECK (
    decision_mode IN ('observe', 'warn', 'enforce', 'emergency_enforce')
  ),
  CONSTRAINT mobile_compatibility_policy_status_check CHECK (status IN ('draft', 'staged', 'active', 'superseded', 'archived')),
  CONSTRAINT mobile_compatibility_policy_active_approval_check CHECK (
    status <> 'active' OR approved_by_actor_id IS NOT NULL
  ),
  CONSTRAINT mobile_compatibility_policy_force_upgrade_url_check CHECK (
    decision_mode NOT IN ('enforce', 'emergency_enforce') OR store_url <> ''
  ),
  CONSTRAINT mobile_compatibility_policy_expected_version_check CHECK (expected_version >= 1)
);

CREATE UNIQUE INDEX IF NOT EXISTS mobile_compatibility_policy_one_active_idx
  ON mobile_compatibility_policy (app, platform, environment)
  WHERE status = 'active';

CREATE INDEX IF NOT EXISTS mobile_compatibility_policy_lookup_idx
  ON mobile_compatibility_policy (app, platform, environment, status);

CREATE TABLE IF NOT EXISTS api_compatibility_observation (
  observation_id TEXT NOT NULL DEFAULT ('obs_' || md5(clock_timestamp()::text || random()::text || txid_current()::text)),
  bucket_start TIMESTAMPTZ NOT NULL,
  bucket_duration_minutes INTEGER NOT NULL,
  app TEXT,
  platform TEXT,
  native_version TEXT,
  runtime_version TEXT,
  api_client_version TEXT,
  route_pattern TEXT NOT NULL,
  method TEXT NOT NULL,
  decision TEXT NOT NULL,
  cohort_type TEXT NOT NULL,
  request_count BIGINT NOT NULL,
  unsupported_request_count BIGINT NOT NULL DEFAULT 0,
  distinct_install_hll BYTEA,
  distinct_install_hll_cardinality BIGINT NOT NULL DEFAULT 0,
  distinct_install_count_rounded BIGINT,
  privacy_threshold_met BOOLEAN NOT NULL DEFAULT false,
  source_window_start TIMESTAMPTZ NOT NULL,
  source_window_end TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT api_compatibility_observation_bucket_duration_check CHECK (bucket_duration_minutes > 0),
  CONSTRAINT api_compatibility_observation_app_check CHECK (app IS NULL OR app IN ('customer', 'picker', 'rider')),
  CONSTRAINT api_compatibility_observation_platform_check CHECK (platform IS NULL OR platform IN ('android', 'ios')),
  CONSTRAINT api_compatibility_observation_method_check CHECK (method IN ('GET', 'POST', 'PATCH', 'PUT', 'DELETE', 'OPTIONS')),
  CONSTRAINT api_compatibility_observation_cohort_type_check CHECK (
    cohort_type IN ('active_install', 'route_request', 'sunset_gate')
  ),
  CONSTRAINT api_compatibility_observation_count_check CHECK (
    request_count >= 0 AND unsupported_request_count >= 0 AND unsupported_request_count <= request_count
  ),
  CONSTRAINT api_compatibility_observation_source_window_check CHECK (
    source_window_end > source_window_start
    AND date_trunc('minute', source_window_start) = source_window_start
    AND date_trunc('minute', source_window_end) = source_window_end
  ),
  CONSTRAINT api_compatibility_observation_privacy_threshold_check CHECK (
    (privacy_threshold_met = false AND distinct_install_count_rounded IS NULL)
    OR (
      privacy_threshold_met = true
      AND distinct_install_hll_cardinality >= 50
      AND distinct_install_count_rounded >= 50
    )
  )
);

CREATE UNIQUE INDEX IF NOT EXISTS api_compatibility_observation_observation_id_idx
  ON api_compatibility_observation (observation_id);

CREATE INDEX IF NOT EXISTS api_compatibility_observation_gate_idx
  ON api_compatibility_observation (route_pattern, method, app, platform, cohort_type, source_window_start, source_window_end);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION validate_api_compatibility_observation_window()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
  window_seconds BIGINT;
  current_complete_window_end TIMESTAMPTZ;
BEGIN
  window_seconds := NEW.bucket_duration_minutes * 60;
  current_complete_window_end := to_timestamp(floor(extract(epoch FROM now()) / window_seconds) * window_seconds);

  IF NEW.bucket_duration_minutes <= 0 OR 1440 % NEW.bucket_duration_minutes <> 0 THEN
    RAISE EXCEPTION 'compatibility observation window duration must divide a UTC day'
      USING ERRCODE = '23514', CONSTRAINT = 'api_compatibility_observation_complete_window_check';
  END IF;

  IF mod(extract(epoch FROM NEW.source_window_start)::BIGINT, window_seconds) <> 0 THEN
    RAISE EXCEPTION 'compatibility observation source_window_start must align to bucket duration'
      USING ERRCODE = '23514', CONSTRAINT = 'api_compatibility_observation_complete_window_check';
  END IF;

  IF NEW.source_window_end <> NEW.source_window_start + (NEW.bucket_duration_minutes * interval '1 minute') THEN
    RAISE EXCEPTION 'compatibility observation source_window_end must match bucket duration'
      USING ERRCODE = '23514', CONSTRAINT = 'api_compatibility_observation_complete_window_check';
  END IF;

  IF NEW.source_window_end > current_complete_window_end THEN
    RAISE EXCEPTION 'compatibility observation cannot include the current partial UTC window'
      USING ERRCODE = '23514', CONSTRAINT = 'api_compatibility_observation_complete_window_check';
  END IF;

  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS api_compatibility_observation_complete_utc_day_check ON api_compatibility_observation;
DROP TRIGGER IF EXISTS api_compatibility_observation_complete_window_check ON api_compatibility_observation;
CREATE TRIGGER api_compatibility_observation_complete_window_check
  BEFORE INSERT OR UPDATE ON api_compatibility_observation
  FOR EACH ROW
  EXECUTE FUNCTION validate_api_compatibility_observation_window();

-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'api_compatibility_observation_route_fkey'
  ) THEN
    ALTER TABLE api_compatibility_observation
      ADD CONSTRAINT api_compatibility_observation_route_fkey
      FOREIGN KEY (route_pattern, method) REFERENCES api_route_version(route_pattern, method);
  END IF;
END;
$$;
-- +goose StatementEnd

CREATE TABLE IF NOT EXISTS eas_rollout_record (
  rollout_id UUID PRIMARY KEY,
  app TEXT NOT NULL,
  platform TEXT NOT NULL,
  channel TEXT NOT NULL,
  runtime_version TEXT NOT NULL,
  native_version TEXT NOT NULL,
  branch_name TEXT NOT NULL,
  eas_update_group_id TEXT NOT NULL,
  commit_sha TEXT NOT NULL,
  current_state TEXT NOT NULL,
  current_percentage INTEGER NOT NULL,
  active_decision_id UUID,
  expected_version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT eas_rollout_record_app_check CHECK (app IN ('customer', 'picker', 'rider')),
  CONSTRAINT eas_rollout_record_platform_check CHECK (platform IN ('android', 'ios')),
  CONSTRAINT eas_rollout_record_channel_check CHECK (channel IN ('staging', 'production')),
  CONSTRAINT eas_rollout_record_native_version_check CHECK (
    native_version ~ '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
  ),
  CONSTRAINT eas_rollout_record_commit_sha_check CHECK (commit_sha ~ '^[A-Fa-f0-9]{7,64}$'),
  CONSTRAINT eas_rollout_record_state_check CHECK (
    current_state IN ('planned', 'staging_published', 'production_rollout_started', 'production_rollout_increased', 'production_active', 'reverted', 'rolled_back', 'frozen')
  ),
  CONSTRAINT eas_rollout_record_percentage_check CHECK (current_percentage BETWEEN 0 AND 100),
  CONSTRAINT eas_rollout_record_active_decision_required_check CHECK (
    current_state = 'planned' OR active_decision_id IS NOT NULL
  ),
  CONSTRAINT eas_rollout_record_expected_version_check CHECK (expected_version >= 1)
);

CREATE UNIQUE INDEX IF NOT EXISTS eas_rollout_record_non_terminal_idx
  ON eas_rollout_record (app, platform, channel, runtime_version)
  WHERE current_state NOT IN ('production_active', 'reverted', 'rolled_back');

ALTER TABLE eas_rollout_record
  DROP CONSTRAINT IF EXISTS eas_rollout_record_active_decision_required_check;

ALTER TABLE eas_rollout_record
  ADD CONSTRAINT eas_rollout_record_active_decision_required_check CHECK (
    current_state = 'planned' OR active_decision_id IS NOT NULL
  ) NOT VALID;

CREATE TABLE IF NOT EXISTS eas_rollout_decision (
  decision_id UUID PRIMARY KEY,
  rollout_id UUID NOT NULL REFERENCES eas_rollout_record(rollout_id),
  decision TEXT NOT NULL,
  from_state TEXT NOT NULL,
  to_state TEXT NOT NULL,
  from_percentage INTEGER,
  to_percentage INTEGER,
  eas_update_group_id TEXT NOT NULL,
  rollback_artifact_id TEXT,
  evidence JSONB NOT NULL,
  reason TEXT NOT NULL,
  idempotency_record_scope TEXT NOT NULL,
  idempotency_record_ref_hash TEXT NOT NULL,
  approved_by_actor_id UUID NOT NULL,
  audit_event_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT eas_rollout_decision_decision_check CHECK (
    decision IN ('publish_staging', 'start_production_rollout', 'increase_rollout', 'freeze_rollout', 'revert_update', 'republish_previous', 'mark_production_active', 'rollback_binary')
  ),
  CONSTRAINT eas_rollout_decision_percentage_check CHECK (
    (from_percentage IS NULL OR from_percentage BETWEEN 0 AND 100)
    AND (to_percentage IS NULL OR to_percentage BETWEEN 0 AND 100)
  ),
  CONSTRAINT eas_rollout_decision_rollback_artifact_check CHECK (
    decision NOT IN ('revert_update', 'republish_previous', 'rollback_binary')
    OR rollback_artifact_id IS NOT NULL
  ),
  CONSTRAINT eas_rollout_decision_evidence_check CHECK (jsonb_typeof(evidence) = 'object' AND evidence <> '{}'::jsonb)
);

CREATE INDEX IF NOT EXISTS eas_rollout_decision_rollout_created_idx
  ON eas_rollout_decision (rollout_id, created_at DESC);

ALTER TABLE eas_rollout_decision
  ALTER COLUMN audit_event_id SET NOT NULL;

-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'eas_rollout_decision_audit_event_fkey'
  ) THEN
    ALTER TABLE eas_rollout_decision
      ADD CONSTRAINT eas_rollout_decision_audit_event_fkey
      FOREIGN KEY (audit_event_id) REFERENCES api_audit_log(id);
  END IF;
END;
$$;
-- +goose StatementEnd

CREATE TABLE IF NOT EXISTS eas_rollout_monitor_evidence (
  idempotency_key TEXT PRIMARY KEY,
  rollout_id UUID NOT NULL REFERENCES eas_rollout_record(rollout_id),
  app TEXT NOT NULL,
  platform TEXT NOT NULL,
  channel TEXT NOT NULL,
  runtime_version TEXT NOT NULL,
  window_start TIMESTAMPTZ NOT NULL,
  window_end TIMESTAMPTZ NOT NULL,
  crash_free_sessions_percent NUMERIC(6,3) NOT NULL,
  api_error_rate_percent NUMERIC(6,3) NOT NULL,
  version_policy_error_rate_percent NUMERIC(6,3) NOT NULL,
  update_failure_rate_percent NUMERIC(6,3) NOT NULL,
  support_spike_count INTEGER NOT NULL,
  minimum_crash_free_sessions_percent NUMERIC(6,3) NOT NULL,
  maximum_api_error_rate_percent NUMERIC(6,3) NOT NULL,
  maximum_version_policy_error_rate_percent NUMERIC(6,3) NOT NULL,
  maximum_update_failure_rate_percent NUMERIC(6,3) NOT NULL,
  maximum_support_spike_count INTEGER NOT NULL,
  can_increase BOOLEAN NOT NULL,
  block_reasons TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
  consecutive_breach_duration_ms BIGINT NOT NULL DEFAULT 0,
  alert_release_threshold_exceeded BOOLEAN NOT NULL DEFAULT false,
  idempotency_scope TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT eas_rollout_monitor_evidence_app_check CHECK (app IN ('customer', 'picker', 'rider')),
  CONSTRAINT eas_rollout_monitor_evidence_platform_check CHECK (platform IN ('android', 'ios')),
  CONSTRAINT eas_rollout_monitor_evidence_channel_check CHECK (channel IN ('staging', 'production')),
  CONSTRAINT eas_rollout_monitor_evidence_window_check CHECK (window_end > window_start),
  CONSTRAINT eas_rollout_monitor_evidence_metric_check CHECK (
    crash_free_sessions_percent BETWEEN 0 AND 100
    AND api_error_rate_percent BETWEEN 0 AND 100
    AND version_policy_error_rate_percent BETWEEN 0 AND 100
    AND update_failure_rate_percent BETWEEN 0 AND 100
    AND support_spike_count >= 0
  ),
  CONSTRAINT eas_rollout_monitor_evidence_threshold_check CHECK (
    minimum_crash_free_sessions_percent BETWEEN 0 AND 100
    AND maximum_api_error_rate_percent BETWEEN 0 AND 100
    AND maximum_version_policy_error_rate_percent BETWEEN 0 AND 100
    AND maximum_update_failure_rate_percent BETWEEN 0 AND 100
    AND maximum_support_spike_count >= 0
  ),
  CONSTRAINT eas_rollout_monitor_evidence_idempotency_scope_check CHECK (idempotency_scope = 'api.eas_rollout_monitor')
);

CREATE UNIQUE INDEX IF NOT EXISTS eas_rollout_monitor_evidence_window_idx
  ON eas_rollout_monitor_evidence (rollout_id, window_start);

CREATE INDEX IF NOT EXISTS eas_rollout_monitor_evidence_previous_breach_idx
  ON eas_rollout_monitor_evidence (rollout_id, window_end, can_increase);

ALTER TABLE eas_rollout_decision
  DROP CONSTRAINT IF EXISTS eas_rollout_decision_production_percent_check;

ALTER TABLE eas_rollout_decision
  ADD CONSTRAINT eas_rollout_decision_production_percent_check CHECK (
    decision NOT IN ('start_production_rollout', 'increase_rollout', 'freeze_rollout', 'mark_production_active')
    OR (from_percentage IS NOT NULL AND to_percentage IS NOT NULL)
  );

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION validate_eas_rollout_decision_transition()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
  rollout_state TEXT;
  rollout_percentage INTEGER;
  transition_allowed BOOLEAN := false;
BEGIN
  SELECT current_state, current_percentage
    INTO rollout_state, rollout_percentage
  FROM eas_rollout_record
  WHERE rollout_id = NEW.rollout_id;

  IF rollout_state IS NULL THEN
    RAISE EXCEPTION 'eas_rollout_decision rollout_id % does not exist', NEW.rollout_id
      USING ERRCODE = '23503', CONSTRAINT = 'eas_rollout_decision_rollout_id_fkey';
  END IF;

  IF NEW.from_state <> rollout_state THEN
    RAISE EXCEPTION 'eas rollout decision from_state % does not match current rollout state %', NEW.from_state, rollout_state
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_decision_from_state_check';
  END IF;

  IF NEW.from_percentage IS NOT NULL AND NEW.from_percentage <> rollout_percentage THEN
    RAISE EXCEPTION 'eas rollout decision from_percentage % does not match current rollout percentage %', NEW.from_percentage, rollout_percentage
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_decision_from_percentage_check';
  END IF;

  transition_allowed :=
    (NEW.decision = 'publish_staging'
      AND NEW.from_state = 'planned'
      AND NEW.to_state = 'staging_published')
    OR (NEW.decision = 'start_production_rollout'
      AND NEW.from_state = 'staging_published'
      AND NEW.to_state = 'production_rollout_started')
    OR (NEW.decision = 'increase_rollout'
      AND NEW.from_state IN ('production_rollout_started', 'production_rollout_increased')
      AND NEW.to_state = 'production_rollout_increased')
    OR (NEW.decision = 'freeze_rollout'
      AND NEW.from_state IN ('production_rollout_started', 'production_rollout_increased')
      AND NEW.to_state = 'frozen')
    OR (NEW.decision = 'revert_update'
      AND NEW.from_state IN ('production_rollout_started', 'production_rollout_increased', 'frozen')
      AND NEW.to_state = 'reverted')
    OR (NEW.decision = 'republish_previous'
      AND NEW.from_state = 'reverted'
      AND NEW.to_state = 'production_rollout_started')
    OR (NEW.decision = 'mark_production_active'
      AND NEW.from_state = 'production_rollout_increased'
      AND NEW.to_state = 'production_active')
    OR (NEW.decision = 'rollback_binary'
      AND NEW.from_state = 'production_active'
      AND NEW.to_state = 'rolled_back');

  IF NOT transition_allowed THEN
    RAISE EXCEPTION 'invalid eas rollout transition %: % -> %', NEW.decision, NEW.from_state, NEW.to_state
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_decision_transition_check';
  END IF;

  IF NEW.decision IN ('start_production_rollout', 'increase_rollout') AND NEW.to_percentage <= NEW.from_percentage THEN
    RAISE EXCEPTION 'eas production rollout percentage must increase'
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_decision_percentage_increase_check';
  END IF;

  IF NEW.decision = 'freeze_rollout' AND NEW.to_percentage <> NEW.from_percentage THEN
    RAISE EXCEPTION 'eas rollout freeze must preserve the current rollout percentage'
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_decision_freeze_percentage_check';
  END IF;

  IF NEW.decision = 'mark_production_active' AND (NEW.from_percentage <> 100 OR NEW.to_percentage <> 100) THEN
    RAISE EXCEPTION 'eas rollout activation requires 100 percent rollout'
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_decision_activation_percentage_check';
  END IF;

  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS eas_rollout_decision_transition_check ON eas_rollout_decision;
CREATE TRIGGER eas_rollout_decision_transition_check
  BEFORE INSERT ON eas_rollout_decision
  FOR EACH ROW
  EXECUTE FUNCTION validate_eas_rollout_decision_transition();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_eas_rollout_decision_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'eas_rollout_decision rows are append-only'
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_decision_append_only';
  END IF;

  RAISE EXCEPTION 'eas_rollout_decision rows are insert-only and require audit_event_id at insert time'
    USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_decision_append_only';
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS eas_rollout_decision_append_only ON eas_rollout_decision;
CREATE TRIGGER eas_rollout_decision_append_only
  BEFORE UPDATE OR DELETE ON eas_rollout_decision
  FOR EACH ROW
  EXECUTE FUNCTION prevent_eas_rollout_decision_mutation();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_api_audit_log_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'api_audit_log rows are append-only'
    USING ERRCODE = '23514', CONSTRAINT = 'api_audit_log_append_only';
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS api_audit_log_append_only ON api_audit_log;
CREATE TRIGGER api_audit_log_append_only
  BEFORE UPDATE OR DELETE ON api_audit_log
  FOR EACH ROW
  EXECUTE FUNCTION prevent_api_audit_log_mutation();

ALTER TABLE eas_rollout_record
  DROP CONSTRAINT IF EXISTS eas_rollout_record_active_decision_fkey;

ALTER TABLE eas_rollout_decision
  DROP CONSTRAINT IF EXISTS eas_rollout_decision_rollout_decision_unique;

ALTER TABLE eas_rollout_decision
  ADD CONSTRAINT eas_rollout_decision_rollout_decision_unique UNIQUE (rollout_id, decision_id);

ALTER TABLE eas_rollout_record
  ADD CONSTRAINT eas_rollout_record_active_decision_fkey
  FOREIGN KEY (rollout_id, active_decision_id) REFERENCES eas_rollout_decision(rollout_id, decision_id);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION validate_eas_rollout_record_active_decision()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
  decision_to_state TEXT;
  decision_to_percentage INTEGER;
  decision_audit_event_id UUID;
BEGIN
  IF NEW.current_state = 'planned' AND NEW.active_decision_id IS NULL THEN
    RETURN NEW;
  END IF;

  IF NEW.current_state <> 'planned' AND NEW.active_decision_id IS NULL THEN
    RAISE EXCEPTION 'non-planned EAS rollout state requires active decision evidence'
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_record_active_decision_required_check';
  END IF;

  SELECT to_state, to_percentage, audit_event_id
    INTO decision_to_state, decision_to_percentage, decision_audit_event_id
  FROM eas_rollout_decision
  WHERE rollout_id = NEW.rollout_id
    AND decision_id = NEW.active_decision_id;

  IF decision_to_state IS NULL THEN
    RAISE EXCEPTION 'active EAS rollout decision evidence was not found'
      USING ERRCODE = '23503', CONSTRAINT = 'eas_rollout_record_active_decision_fkey';
  END IF;

  IF decision_audit_event_id IS NULL THEN
    RAISE EXCEPTION 'EAS rollout state change requires audited active decision evidence'
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_record_active_decision_audit_check';
  END IF;

  IF NEW.current_state <> decision_to_state THEN
    RAISE EXCEPTION 'EAS rollout state % does not match active decision state %', NEW.current_state, decision_to_state
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_record_active_decision_state_match_check';
  END IF;

  IF decision_to_percentage IS NOT NULL AND NEW.current_percentage <> decision_to_percentage THEN
    RAISE EXCEPTION 'EAS rollout percentage % does not match active decision percentage %', NEW.current_percentage, decision_to_percentage
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_record_active_decision_percentage_match_check';
  END IF;

  IF TG_OP = 'UPDATE' AND decision_to_percentage IS NULL AND NEW.current_percentage <> OLD.current_percentage THEN
    RAISE EXCEPTION 'EAS rollout percentage change requires active decision percentage evidence'
      USING ERRCODE = '23514', CONSTRAINT = 'eas_rollout_record_active_decision_percentage_match_check';
  END IF;

  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS eas_rollout_record_active_decision_match_check ON eas_rollout_record;
CREATE TRIGGER eas_rollout_record_active_decision_match_check
  BEFORE INSERT OR UPDATE ON eas_rollout_record
  FOR EACH ROW
  EXECUTE FUNCTION validate_eas_rollout_record_active_decision();

ALTER TABLE api_version_emergency_exception
  DROP CONSTRAINT IF EXISTS api_version_emergency_exception_route_fkey;

ALTER TABLE api_version_emergency_exception
  ADD CONSTRAINT api_version_emergency_exception_route_fkey
  FOREIGN KEY (route_version_id) REFERENCES api_route_version(route_version_id);

ALTER TABLE api_version_emergency_exception
  DROP CONSTRAINT IF EXISTS api_version_emergency_exception_policy_fkey;

ALTER TABLE api_version_emergency_exception
  ADD CONSTRAINT api_version_emergency_exception_policy_fkey
  FOREIGN KEY (policy_id) REFERENCES mobile_compatibility_policy(policy_id);

ALTER TABLE api_version_emergency_exception
  DROP CONSTRAINT IF EXISTS api_version_emergency_exception_rollout_fkey;

ALTER TABLE api_version_emergency_exception
  ADD CONSTRAINT api_version_emergency_exception_rollout_fkey
  FOREIGN KEY (rollout_id) REFERENCES eas_rollout_record(rollout_id);

INSERT INTO api_namespace_registry (
  namespace_id, path_prefix, owner_spec_id, owner_team, surface,
  allowed_callers, allowed_template_values, status, created_by_actor_id
)
VALUES
  ('00000000-0000-0000-0000-000000050101', '/v1/customer', 'V2-050', 'Customer Commerce', 'customer', ARRAY['authenticated_customer', 'generated_ui_client'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050102', '/v1/operator', 'V2-050', 'Store Operations', 'operator', ARRAY['tenant_operator', 'tenant_manager', 'support_scoped_action'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050103', '/v1/owner', 'V2-050', 'Owner Portal', 'owner', ARRAY['tenant_owner', 'owner_delegate'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050104', '/v1/admin', 'V2-050', 'Platform Admin', 'admin', ARRAY['platform_operator_with_capability'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050105', '/v1/auth', 'V2-026', 'Auth Platform', 'auth', ARRAY['public', 'authenticated_user'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050106', '/v1/mobile/customer', 'V2-010', 'Mobile Platform', 'mobile', ARRAY['customer-app'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050107', '/v1/mobile/picker', 'V2-016', 'Mobile Platform', 'mobile', ARRAY['picker-app'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050108', '/v1/mobile/rider', 'V2-015', 'Mobile Platform', 'mobile', ARRAY['rider-app'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050109', '/v1/web/{surface}', 'V2-050', 'Web Platform', 'web', ARRAY['web_client', 'generated_ui_client'], '{"surface":["operator","admin","owner","customer-web","onboarding"]}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050110', '/v1/webhooks/{provider}', 'V2-050', 'Provider Integrations', 'webhook', ARRAY['external_provider_callback'], '{"provider":["razorpay","msg91","eas","mailgun","3pl","storefront-test"]}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050111', '/v1/_meta', 'V2-050', 'API Platform', 'meta', ARRAY['public', 'generated_ui_client', 'support_tooling'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000'),
  ('00000000-0000-0000-0000-000000050112', '/v1/openapi.json', 'V2-004', 'API Platform', 'meta', ARRAY['public', 'internal_contract_check'], '{}'::jsonb, 'active', '00000000-0000-0000-0000-000000050000')
ON CONFLICT (path_prefix) DO UPDATE
SET owner_spec_id = EXCLUDED.owner_spec_id,
    owner_team = EXCLUDED.owner_team,
    surface = EXCLUDED.surface,
    allowed_callers = EXCLUDED.allowed_callers,
    allowed_template_values = EXCLUDED.allowed_template_values,
    status = EXCLUDED.status,
    updated_at = now();

INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
  mobile_impact_matrix, sunset_gate_evidence
)
VALUES
  ('00000000-0000-0000-0000-000000050201', '00000000-0000-0000-0000-000000050111', '/v1/_meta/version-policy', 'GET', 1, '1.0.0', 'active', 'public', false, true, true, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050202', '00000000-0000-0000-0000-000000050111', '/v1/_meta/routes', 'GET', 1, '1.0.0', 'active', 'public', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050203', '00000000-0000-0000-0000-000000050111', '/v1/_meta/api-namespaces', 'GET', 1, '1.0.0', 'active', 'public', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050204', '00000000-0000-0000-0000-000000050112', '/v1/openapi.json', 'GET', 1, '1.0.0', 'active', 'public', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050205', '00000000-0000-0000-0000-000000050111', '/v1/_meta/support/blocked-client', 'GET', 1, '1.0.0', 'active', 'public', false, true, true, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050206', '00000000-0000-0000-0000-000000050111', '/v1/_meta/web-build', 'GET', 1, '1.0.0', 'active', 'public', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050207', '00000000-0000-0000-0000-000000050105', '/v1/auth/logout', 'POST', 1, '1.0.0', 'proposed', 'bearer', true, true, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050208', '00000000-0000-0000-0000-000000050105', '/v1/auth/.well-known/jwks.json', 'GET', 1, '1.0.0', 'active', 'public', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050209', '00000000-0000-0000-0000-000000050105', '/v1/auth/otp/send', 'POST', 1, '1.0.0', 'active', 'public', true, true, true, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050210', '00000000-0000-0000-0000-000000050105', '/v1/auth/otp/verify', 'POST', 1, '1.0.0', 'active', 'public', true, true, true, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050211', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/namespaces', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050212', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/namespaces', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050213', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/routes', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050214', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/routes', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050215', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/routes/{route_version_id}', 'PATCH', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050216', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050217', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/mobile-policies', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050218', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/mobile-policies', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050219', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/mobile-policies/{policy_id}', 'PATCH', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050220', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/compatibility', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb),
  ('00000000-0000-0000-0000-000000050221', '00000000-0000-0000-0000-000000050104', '/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision', 'POST', 1, '1.0.0', 'active', 'bearer', true, false, false, '{}'::jsonb, '{}'::jsonb)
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
-- Expand-only V2-050 registry migration. Evidence tables and seed rows are intentionally preserved.
