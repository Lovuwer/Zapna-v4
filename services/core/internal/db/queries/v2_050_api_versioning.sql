-- name: ListAPINamespaces :many
SELECT namespace_id, path_prefix, api_major, owner_spec_id, owner_team, surface,
       allowed_callers, allowed_template_values, status, created_at, updated_at
FROM api_namespace_registry
WHERE (@surface::text = '' OR surface = @surface)
  AND (@status::text = '' OR status = @status)
  AND (@api_major::int = 0 OR api_major = @api_major)
ORDER BY path_prefix;

-- name: CreateAPINamespace :one
INSERT INTO api_namespace_registry (
  namespace_id, path_prefix, owner_spec_id, owner_team, surface,
  allowed_callers, allowed_template_values, status, created_by_actor_id
)
VALUES (
  @namespace_id, @path_prefix, @owner_spec_id, @owner_team, @surface,
  @allowed_callers, @allowed_template_values, @status, @created_by_actor_id
)
RETURNING namespace_id, path_prefix, api_major, owner_spec_id, owner_team, surface,
          allowed_callers, allowed_template_values, status, created_at, updated_at;

-- name: GetAPINamespaceByPrefix :one
SELECT namespace_id, path_prefix, api_major, owner_spec_id, owner_team, surface,
       allowed_callers, allowed_template_values, status, created_at, updated_at
FROM api_namespace_registry
WHERE path_prefix = @path_prefix;

-- name: GetAPINamespaceForRoute :one
SELECT namespace_id, path_prefix, api_major, owner_spec_id, owner_team, surface,
       allowed_callers, allowed_template_values, status, created_at, updated_at
FROM api_namespace_registry
WHERE status = 'active'
  AND api_segment_boundary_prefix_match(path_prefix, @route_pattern)
ORDER BY length(path_prefix) DESC
LIMIT 1;

-- name: ListAPIRouteVersions :many
SELECT route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
       status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
       mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
       replacement_route, migration_doc_url, emergency_exception_id, expected_version,
       created_at, updated_at
FROM api_route_version
WHERE (@namespace_id::uuid IS NULL OR namespace_id = @namespace_id)
  AND (@status::text = '' OR status = @status)
  AND (@route_pattern::text = '' OR route_pattern = @route_pattern)
  AND (@method::text = '' OR method = @method)
  AND (@api_major::int = 0 OR api_major = @api_major)
ORDER BY route_pattern, method, api_major;

-- name: GetAPIRouteVersionByMethodPattern :one
SELECT route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
       status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
       mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
       replacement_route, migration_doc_url, emergency_exception_id, expected_version,
       created_at, updated_at
FROM api_route_version
WHERE method = @method
  AND route_pattern = @route_pattern
  AND api_major = @api_major;

-- name: RegisterAPIRouteVersion :one
INSERT INTO api_route_version (
  route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
  status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
  mobile_impact_matrix, sunset_gate_evidence, replacement_route, migration_doc_url
)
VALUES (
  @route_version_id, @namespace_id, @route_pattern, @method, @api_major, @schema_version,
  @status, @auth_class, @idempotency_required, @force_upgrade_allowed, @kill_switch_allowed,
  @mobile_impact_matrix, @sunset_gate_evidence, @replacement_route, @migration_doc_url
)
RETURNING route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
          status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
          mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
          replacement_route, migration_doc_url, emergency_exception_id, expected_version,
          created_at, updated_at;

-- name: PatchAPIRouteState :one
UPDATE api_route_version
SET status = @status,
    deprecated_at = @deprecated_at,
    sunset_at = @sunset_at,
    replacement_route = @replacement_route,
    migration_doc_url = @migration_doc_url,
    mobile_impact_matrix = @mobile_impact_matrix,
    sunset_gate_evidence = @sunset_gate_evidence,
    emergency_exception_id = @emergency_exception_id,
    expected_version = expected_version + 1,
    updated_at = now()
WHERE route_version_id = @route_version_id
  AND expected_version = @expected_version
  AND status = @current_status
RETURNING route_version_id, namespace_id, route_pattern, method, api_major, schema_version,
          status, auth_class, idempotency_required, force_upgrade_allowed, kill_switch_allowed,
          mobile_impact_matrix, sunset_gate_evidence, deprecated_at, sunset_at,
          replacement_route, migration_doc_url, emergency_exception_id, expected_version,
          created_at, updated_at;

-- name: GetSupportRouteAllowFlags :one
SELECT force_upgrade_allowed, kill_switch_allowed
FROM api_route_version
WHERE method = @method
  AND route_pattern = @route_pattern;

-- name: InsertAPIContractSnapshot :one
INSERT INTO api_contract_snapshot (
  snapshot_id, api_major, openapi_sha256, client_package_version,
  git_sha, change_class, generated_at, approved_by_actor_id
)
VALUES (
  @snapshot_id, @api_major, @openapi_sha256, @client_package_version,
  @git_sha, @change_class, @generated_at, @approved_by_actor_id
)
RETURNING snapshot_id, api_major, openapi_sha256, client_package_version,
          git_sha, change_class, generated_at, approved_by_actor_id;

-- name: GetLatestAPIContractSnapshotByMajor :one
SELECT snapshot_id, api_major, openapi_sha256, client_package_version,
       git_sha, change_class, generated_at, approved_by_actor_id
FROM api_contract_snapshot
WHERE api_major = @api_major
ORDER BY generated_at DESC
LIMIT 1;

-- name: InsertMobileAppRelease :one
INSERT INTO mobile_app_release (
  release_id, app, platform, native_version, build_number, runtime_version,
  update_channel, api_client_version, eas_build_id, store_release_track, status,
  production_release_sequence, production_activated_at, released_at
)
VALUES (
  @release_id, @app, @platform, @native_version, @build_number, @runtime_version,
  @update_channel, @api_client_version, @eas_build_id, @store_release_track, @status,
  @production_release_sequence, @production_activated_at, @released_at
)
RETURNING release_id, app, platform, native_version, build_number, runtime_version,
          update_channel, api_client_version, eas_build_id, store_release_track, status,
          production_release_sequence, production_activated_at, released_at, created_at, updated_at;

-- name: ListMobileAppReleases :many
SELECT release_id, app, platform, native_version, build_number, runtime_version,
       update_channel, api_client_version, eas_build_id, store_release_track, status,
       production_release_sequence, production_activated_at, released_at, created_at, updated_at
FROM mobile_app_release
WHERE (@app::text = '' OR app = @app)
  AND (@platform::text = '' OR platform = @platform)
  AND (@update_channel::text = '' OR update_channel = @update_channel)
  AND (@status::text = '' OR status = @status)
ORDER BY app, platform, production_release_sequence NULLS LAST, released_at NULLS LAST;

-- name: ListActiveProductionReleaseCycles :many
SELECT release_id, app, platform, native_version, build_number, runtime_version,
       update_channel, api_client_version, eas_build_id, store_release_track, status,
       production_release_sequence, production_activated_at, released_at, created_at, updated_at
FROM mobile_app_release
WHERE app = @app
  AND platform = @platform
  AND update_channel = 'production'
  AND status = 'production_active'
  AND released_at IS NOT NULL
ORDER BY production_release_sequence, released_at;

-- name: ListCandidateProductionReleaseCycles :many
SELECT release_id, app, platform, native_version, build_number, runtime_version,
       update_channel, api_client_version, eas_build_id, store_release_track, status,
       production_release_sequence, production_activated_at, released_at, created_at, updated_at
FROM mobile_app_release
WHERE mobile_app_release.app = @app
  AND mobile_app_release.platform = @platform
  AND update_channel = 'production'
  AND status = 'production_active'
  AND released_at IS NOT NULL
  AND production_release_sequence > (
    SELECT COALESCE(MAX(production_release_sequence), 0)
    FROM mobile_app_release
    WHERE app = @app
      AND platform = @platform
      AND update_channel = 'production'
      AND status = 'production_active'
      AND released_at IS NOT NULL
      AND mobile_app_release.released_at <= @support_started_at
  )
ORDER BY production_release_sequence, released_at;

-- name: CreateMobileCompatibilityPolicy :one
INSERT INTO mobile_compatibility_policy (
  policy_id, app, platform, environment, min_supported_native_version,
  recommended_native_version, min_supported_runtime_version, min_supported_api_client_version,
  grace_period_days, grace_started_at, store_url, release_notes_url, decision_mode,
  status, reason, approved_by_actor_id
)
VALUES (
  @policy_id, @app, @platform, @environment, @min_supported_native_version,
  @recommended_native_version, @min_supported_runtime_version, @min_supported_api_client_version,
  @grace_period_days, @grace_started_at, @store_url, @release_notes_url, @decision_mode,
  @status, @reason, @approved_by_actor_id
)
RETURNING policy_id, app, platform, environment, min_supported_native_version,
          recommended_native_version, min_supported_runtime_version, min_supported_api_client_version,
          grace_period_days, grace_started_at, store_url, release_notes_url, decision_mode,
          status, reason, approved_by_actor_id, expected_version, created_at, updated_at;

-- name: StageMobileCompatibilityPolicy :one
UPDATE mobile_compatibility_policy
SET status = 'staged',
    reason = @reason,
    expected_version = expected_version + 1,
    updated_at = now()
WHERE policy_id = @policy_id
  AND expected_version = @expected_version
RETURNING policy_id, app, platform, environment, status, decision_mode, expected_version, updated_at;

-- name: ActivateMobileCompatibilityPolicy :one
UPDATE mobile_compatibility_policy
SET status = 'active',
    reason = @reason,
    approved_by_actor_id = @approved_by_actor_id,
    expected_version = expected_version + 1,
    updated_at = now()
WHERE policy_id = @policy_id
  AND expected_version = @expected_version
RETURNING policy_id, app, platform, environment, status, decision_mode, expected_version, updated_at;

-- name: SupersedeMobileCompatibilityPolicy :one
UPDATE mobile_compatibility_policy
SET status = 'superseded',
    reason = @reason,
    expected_version = expected_version + 1,
    updated_at = now()
WHERE policy_id = @policy_id
  AND expected_version = @expected_version
RETURNING policy_id, app, platform, environment, status, decision_mode, expected_version, updated_at;

-- name: ListMobileCompatibilityPolicies :many
SELECT policy_id, app, platform, environment, min_supported_native_version,
       recommended_native_version, min_supported_runtime_version, min_supported_api_client_version,
       grace_period_days, grace_started_at, store_url, release_notes_url, decision_mode,
       status, reason, approved_by_actor_id, expected_version, created_at, updated_at
FROM mobile_compatibility_policy
WHERE (@app::text = '' OR app = @app)
  AND (@platform::text = '' OR platform = @platform)
  AND (@environment::text = '' OR environment = @environment)
  AND (@status::text = '' OR status = @status)
ORDER BY app, platform, environment, status, updated_at DESC;

-- name: InsertCompatibilityObservation :exec
INSERT INTO api_compatibility_observation (
  bucket_start, bucket_duration_minutes, app, platform, native_version, runtime_version,
  api_client_version, route_pattern, method, decision, cohort_type, request_count,
  unsupported_request_count, distinct_install_hll, distinct_install_hll_cardinality,
  distinct_install_count_rounded, privacy_threshold_met, source_window_start, source_window_end
)
VALUES (
  @bucket_start, @bucket_duration_minutes, @app, @platform, @native_version, @runtime_version,
  @api_client_version, @route_pattern, @method, @decision, @cohort_type, @request_count,
  @unsupported_request_count, @distinct_install_hll, @distinct_install_hll_cardinality,
  @distinct_install_count_rounded, @privacy_threshold_met, @source_window_start, @source_window_end
);

-- name: FetchCompleteUTCObservationWindows :many
SELECT route_pattern, method, app, platform, native_version, api_client_version, cohort_type,
       source_window_start, source_window_end, request_count, unsupported_request_count,
       distinct_install_hll, distinct_install_hll_cardinality,
       distinct_install_count_rounded, privacy_threshold_met
FROM api_compatibility_observation
WHERE route_pattern = @route_pattern
  AND method = @method
  AND source_window_start >= @window_start
  AND source_window_end <= @window_end
ORDER BY source_window_start, app, platform, cohort_type;

-- name: CreateEASRolloutRecord :one
INSERT INTO eas_rollout_record (
  rollout_id, app, platform, channel, runtime_version, native_version,
  branch_name, eas_update_group_id, commit_sha, current_state, current_percentage
)
VALUES (
  @rollout_id, @app, @platform, @channel, @runtime_version, @native_version,
  @branch_name, @eas_update_group_id, @commit_sha, @current_state, @current_percentage
)
RETURNING rollout_id, app, platform, channel, runtime_version, native_version,
          branch_name, eas_update_group_id, commit_sha, current_state, current_percentage,
          active_decision_id, expected_version, created_at, updated_at;

-- name: GetNonTerminalEASRolloutConflict :one
SELECT rollout_id, app, platform, channel, runtime_version, current_state, current_percentage, expected_version
FROM eas_rollout_record
WHERE app = @app
  AND platform = @platform
  AND channel = @channel
  AND runtime_version = @runtime_version
  AND current_state NOT IN ('production_active', 'reverted', 'rolled_back')
LIMIT 1;

-- name: AppendEASRolloutDecision :one
INSERT INTO eas_rollout_decision (
  decision_id, rollout_id, decision, from_state, to_state, from_percentage, to_percentage,
  eas_update_group_id, rollback_artifact_id, evidence, reason, idempotency_record_scope,
  idempotency_record_ref_hash, approved_by_actor_id, audit_event_id
)
VALUES (
  @decision_id, @rollout_id, @decision, @from_state, @to_state, @from_percentage, @to_percentage,
  @eas_update_group_id, @rollback_artifact_id, @evidence, @reason, @idempotency_record_scope,
  @idempotency_record_ref_hash, @approved_by_actor_id, @audit_event_id
)
RETURNING decision_id, rollout_id, decision, from_state, to_state, from_percentage, to_percentage,
          eas_update_group_id, rollback_artifact_id, evidence, reason, idempotency_record_scope,
          idempotency_record_ref_hash, approved_by_actor_id, audit_event_id, created_at;

-- name: UpdateEASRolloutActiveDecision :one
UPDATE eas_rollout_record
SET current_state = decision.to_state,
    current_percentage = COALESCE(decision.to_percentage, eas_rollout_record.current_percentage),
    active_decision_id = decision.decision_id,
    expected_version = expected_version + 1,
    updated_at = now()
FROM eas_rollout_decision AS decision
WHERE eas_rollout_record.rollout_id = @rollout_id
  AND expected_version = @expected_version
  AND decision.rollout_id = eas_rollout_record.rollout_id
  AND decision.decision_id = @decision_id
  AND decision.audit_event_id IS NOT NULL
  AND decision.to_state = @to_state
  AND (
    decision.to_percentage = @to_percentage
    OR (decision.to_percentage IS NULL AND eas_rollout_record.current_percentage = @to_percentage)
  )
RETURNING eas_rollout_record.rollout_id, app, platform, channel, runtime_version, native_version,
          branch_name, eas_rollout_record.eas_update_group_id, commit_sha, current_state, current_percentage,
          active_decision_id, expected_version, eas_rollout_record.created_at, updated_at;

-- name: ListActiveEASRolloutMonitorTargets :many
SELECT rollout_id, app, platform, channel, runtime_version
FROM eas_rollout_record
WHERE current_state IN ('production_rollout_started', 'production_rollout_increased', 'frozen')
ORDER BY app, platform, channel, runtime_version, rollout_id;

-- name: InsertEASRolloutMonitorEvidence :exec
INSERT INTO eas_rollout_monitor_evidence (
  idempotency_key, rollout_id, app, platform, channel, runtime_version,
  window_start, window_end, crash_free_sessions_percent, api_error_rate_percent,
  version_policy_error_rate_percent, update_failure_rate_percent, support_spike_count,
  minimum_crash_free_sessions_percent, maximum_api_error_rate_percent,
  maximum_version_policy_error_rate_percent, maximum_update_failure_rate_percent,
  maximum_support_spike_count, can_increase, block_reasons,
  consecutive_breach_duration_ms, alert_release_threshold_exceeded, idempotency_scope
)
VALUES (
  @idempotency_key, @rollout_id, @app, @platform, @channel, @runtime_version,
  @window_start, @window_end, @crash_free_sessions_percent, @api_error_rate_percent,
  @version_policy_error_rate_percent, @update_failure_rate_percent, @support_spike_count,
  @minimum_crash_free_sessions_percent, @maximum_api_error_rate_percent,
  @maximum_version_policy_error_rate_percent, @maximum_update_failure_rate_percent,
  @maximum_support_spike_count, @can_increase, @block_reasons,
  @consecutive_breach_duration_ms, @alert_release_threshold_exceeded, @idempotency_scope
);

-- name: GetEASRolloutPreviousBreachDuration :one
SELECT COALESCE((
  SELECT consecutive_breach_duration_ms
  FROM eas_rollout_monitor_evidence
  WHERE rollout_id = @rollout_id
    AND window_end = @window_start
    AND can_increase = false
  ORDER BY window_start DESC
  LIMIT 1
), 0)::bigint;

-- name: CreateAPIVersionEmergencyException :one
INSERT INTO api_version_emergency_exception (
  emergency_exception_id, incident_id, scope, route_version_id, policy_id, rollout_id,
  reason_code, user_impact_note, support_note, fallback_plan, approved_by_actor_id,
  security_sre_approved_by_actor_id, post_incident_review_due_at, status
)
VALUES (
  @emergency_exception_id, @incident_id, @scope, @route_version_id, @policy_id, @rollout_id,
  @reason_code, @user_impact_note, @support_note, @fallback_plan, @approved_by_actor_id,
  @security_sre_approved_by_actor_id, @post_incident_review_due_at, 'open'
)
RETURNING emergency_exception_id, incident_id, scope, route_version_id, policy_id, rollout_id,
          reason_code, user_impact_note, support_note, fallback_plan, approved_by_actor_id,
          security_sre_approved_by_actor_id, post_incident_review_due_at,
          post_incident_review_completed_at, status, created_at, updated_at;

-- name: CloseAPIVersionEmergencyException :one
UPDATE api_version_emergency_exception
SET status = 'closed',
    post_incident_review_completed_at = @post_incident_review_completed_at,
    updated_at = now()
WHERE emergency_exception_id = @emergency_exception_id
  AND status IN ('open', 'review_due')
RETURNING emergency_exception_id, incident_id, scope, route_version_id, policy_id, rollout_id,
          reason_code, user_impact_note, support_note, fallback_plan, approved_by_actor_id,
          security_sre_approved_by_actor_id, post_incident_review_due_at,
          post_incident_review_completed_at, status, created_at, updated_at;
