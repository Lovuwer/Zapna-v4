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
  'not_requested', 'created', 1, @created_by_actor_id::uuid,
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
)
ON CONFLICT (
  tenant_id, store_id, outlet_id, mapping_run_id, suggestion_key
) DO NOTHING;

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
