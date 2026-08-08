-- name: GetV2035MappingGuardSnapshot :many
SELECT guard_key, enabled, version
FROM public.mapping_guard_policy
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND guard_key = ANY(ARRAY[
    'mapping.suggestions.enabled',
    'mapping.gemini.enabled',
    'mapping.profile.activation.enabled',
    'mapping.emergency_stop'
  ]::text[])
ORDER BY guard_key;

-- name: CreateV2035MappingRun :one
INSERT INTO public.mapping_run (
  tenant_id, store_id, outlet_id, mapping_run_id, parse_run_id,
  import_kind, sample_hash, input_snapshot_hash,
  deterministic_rules_version, provider_key, model_id,
  response_schema_version, provider_outcome, state, state_version,
  created_by_actor_id, created_at, updated_at
) VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid,
  @mapping_run_id::uuid, @parse_run_id::uuid, @import_kind::text,
  @sample_hash::text, @input_snapshot_hash::text,
  @deterministic_rules_version::text, @provider_key::text,
  NULLIF(@model_id::text, ''), @response_schema_version::text,
  'not_requested', 'created', 1, @created_by_actor_id::text,
  @created_at::timestamptz, @created_at::timestamptz
)
RETURNING *;

-- name: GetV2035MappingRun :one
SELECT *
FROM public.mapping_run
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_run_id = @mapping_run_id::uuid;

-- name: GetV2035MappingRunForUpdate :one
SELECT *
FROM public.mapping_run
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_run_id = @mapping_run_id::uuid
FOR UPDATE;

-- name: TransitionV2035MappingRun :one
UPDATE public.mapping_run
SET state = @to_state::text,
    state_version = state_version + 1,
    provider_outcome = @provider_outcome::text,
    provider_result_hash = NULLIF(@provider_result_hash::text, ''),
    provider_attempt_id = CASE
      WHEN @clear_provider_lease::boolean THEN NULL
      ELSE provider_attempt_id
    END,
    provider_lease_expires_at = CASE
      WHEN @clear_provider_lease::boolean THEN NULL
      ELSE provider_lease_expires_at
    END,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_run_id = @mapping_run_id::uuid
  AND state = @from_state::text
  AND state_version = @expected_state_version::bigint
RETURNING *;

-- name: ClaimV2035MappingProviderLease :one
UPDATE public.mapping_run
SET provider_attempt_id = @provider_attempt_id::uuid,
    provider_lease_expires_at = @provider_lease_expires_at::timestamptz,
    state_version = state_version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_run_id = @mapping_run_id::uuid
  AND state = 'provider_pending'
  AND state_version = @expected_state_version::bigint
  AND (
    provider_lease_expires_at IS NULL
    OR provider_lease_expires_at <= @updated_at::timestamptz
  )
RETURNING *;

-- name: InsertV2035MappingSuggestion :exec
INSERT INTO public.mapping_suggestion (
  tenant_id, store_id, outlet_id, mapping_run_id, parse_run_id,
  suggestion_id, suggestion_key, provider_key, provider_result_hash,
  suggestion_type, source_ref_kind, source_column_index, staged_row_id,
  target_field, suggested_value, confidence, reason_code, review_state,
  version, created_at, updated_at
) VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid,
  @mapping_run_id::uuid, @parse_run_id::uuid, @suggestion_id::uuid,
  @suggestion_key::text, @provider_key::text,
  NULLIF(@provider_result_hash::text, ''),
  @suggestion_type::text, @source_ref_kind::text,
  NULLIF(@source_column_index::integer, 0),
  NULLIF(@staged_row_id::text, '')::uuid,
  NULLIF(@target_field::text, ''),
  NULLIF(@suggested_value::text, ''),
  @confidence::integer, @reason_code::text, 'suggested', 1,
  @created_at::timestamptz, @created_at::timestamptz
);

-- name: CountV2035MappingSuggestionsByProvider :one
SELECT count(*)::integer
FROM public.mapping_suggestion
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_run_id = @mapping_run_id::uuid
  AND provider_key = @provider_key::text;

-- name: SetV2035MappingWorkerContext :exec
SELECT set_config('app.mapping_run_id', @mapping_run_id::text, true);

-- name: ResolveV2035MappingWorkerScope :one
SELECT resolved.tenant_id::uuid AS tenant_id,
  resolved.store_id::uuid AS store_id,
  resolved.outlet_id::uuid AS outlet_id,
  resolved.result_mapping_run_id::uuid AS mapping_run_id
FROM public.resolve_mapping_run_worker_scope_v1(
  @mapping_run_id::uuid
) AS resolved(
  tenant_id, store_id, outlet_id, result_mapping_run_id
);

-- name: GetV2035MappingSuggestionForUpdate :one
SELECT *
FROM public.mapping_suggestion
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND suggestion_id = @suggestion_id::uuid
FOR UPDATE;

-- name: ReviewV2035MappingSuggestion :one
UPDATE public.mapping_suggestion
SET review_state = @review_state::text,
    reviewed_by_actor_id = @reviewed_by_actor_id::text,
    suggested_value = CASE
      WHEN @review_state::text = 'edited' THEN @edited_value::text
      ELSE suggested_value
    END,
    version = version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND suggestion_id = @suggestion_id::uuid
  AND review_state = 'suggested'
  AND version = @expected_version::bigint
RETURNING *;

-- name: ListV2035MappingSuggestionsPage :many
SELECT *
FROM public.mapping_suggestion
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_run_id = @mapping_run_id::uuid
  AND (
    NOT @has_cursor::boolean
    OR (
      source_ref_kind,
      COALESCE(source_column_index, 0),
      COALESCE(staged_row_id, '00000000-0000-0000-0000-000000000000'::uuid),
      suggestion_id
    ) > (
      @after_source_kind::text,
      @after_source_column_index::integer,
      COALESCE(NULLIF(@after_staged_row_id::text, '')::uuid,
        '00000000-0000-0000-0000-000000000000'::uuid),
      COALESCE(NULLIF(@after_suggestion_id::text, '')::uuid,
        '00000000-0000-0000-0000-000000000000'::uuid)
    )
  )
ORDER BY source_ref_kind,
  COALESCE(source_column_index, 0),
  COALESCE(staged_row_id, '00000000-0000-0000-0000-000000000000'::uuid),
  suggestion_id
LIMIT @page_limit::integer;

-- name: ListV2035MappingSuggestionsForProfile :many
SELECT *
FROM public.mapping_suggestion
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_run_id = @mapping_run_id::uuid
ORDER BY suggestion_id
FOR UPDATE;

-- name: LockV2035MappingProfileScope :one
SELECT outlet_id
FROM public.outlet
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
FOR UPDATE;

-- name: NextV2035MappingProfileVersion :one
SELECT (COALESCE(MAX(profile_version), 0) + 1)::bigint
FROM public.mapping_profile
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND import_kind = @import_kind::text;

-- name: CreateV2035MappingProfile :one
INSERT INTO public.mapping_profile (
  tenant_id, store_id, outlet_id, mapping_profile_id, parse_run_id,
  import_kind, profile_version, field_map_json, created_from_run_id,
  approved_by_actor_id, state, state_version, created_at, updated_at
) VALUES (
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid,
  @mapping_profile_id::uuid, @parse_run_id::uuid, @import_kind::text,
  @profile_version::bigint, @field_map_json::jsonb,
  @created_from_run_id::uuid, @approved_by_actor_id::text,
  'approved', 1, @created_at::timestamptz, @created_at::timestamptz
)
RETURNING *;

-- name: GetV2035MappingProfileForUpdate :one
SELECT *
FROM public.mapping_profile
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_profile_id = @mapping_profile_id::uuid
FOR UPDATE;

-- name: GetV2035MappingProfile :one
SELECT *
FROM public.mapping_profile
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_profile_id = @mapping_profile_id::uuid;

-- name: ListV2035MappingProfileTargetsForTenant :many
SELECT tenant_id, store_id, outlet_id, mapping_profile_id, state_version
FROM public.mapping_profile
WHERE tenant_id = @tenant_id::uuid
  AND mapping_profile_id = @mapping_profile_id::uuid
ORDER BY store_id, outlet_id
LIMIT 2;

-- name: GetV2035ActiveMappingProfileForUpdate :one
SELECT *
FROM public.mapping_profile
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND import_kind = @import_kind::text
  AND state = 'active'
FOR UPDATE;

-- name: GetV2035ActivationPredecessorForUpdate :one
SELECT *
FROM public.mapping_profile
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND import_kind = @import_kind::text
  AND mapping_profile_id = @activation_predecessor_profile_id::uuid
  AND profile_version = @activation_predecessor_profile_version::bigint
  AND state = 'superseded'
FOR UPDATE;

-- name: ActivateV2035MappingProfile :one
UPDATE public.mapping_profile
SET state = 'active',
    state_version = state_version + 1,
    activation_predecessor_profile_id =
      sqlc.narg(activation_predecessor_profile_id)::uuid,
    activation_predecessor_profile_version =
      sqlc.narg(activation_predecessor_profile_version)::bigint,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_profile_id = @mapping_profile_id::uuid
  AND state = 'approved'
  AND state_version = @expected_state_version::bigint
RETURNING *;

-- name: TransitionV2035MappingProfile :one
UPDATE public.mapping_profile
SET state = @to_state::text,
    state_version = state_version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_profile_id = @mapping_profile_id::uuid
  AND state = @from_state::text
  AND state_version = @expected_state_version::bigint
RETURNING *;

-- name: GetV2035ActiveMappingProfile :one
SELECT *
FROM public.mapping_profile
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND import_kind = @import_kind::text
  AND state = 'active';
