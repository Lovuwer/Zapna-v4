-- name: CreateImportParseRun :one
INSERT INTO stock_import_parse_run AS created (
  tenant_id, store_id, outlet_id, parse_run_id, upload_id, upload_sha256,
  parser_version, state, source_format, started_by_actor_id,
  row_count_total, row_count_staged, row_count_error,
  version, created_at, updated_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @parse_run_id, @upload_id, @upload_sha256,
  @parser_version, 'created', @source_format, @started_by_actor_id,
  0, 0, 0, 1, now(), now()
)
RETURNING created.parse_run_id;

-- name: GetImportParseRun :one
SELECT parse_record.tenant_id, parse_record.store_id, parse_record.outlet_id,
  parse_record.parse_run_id AS result_parse_run_id, parse_record.upload_id, parse_record.upload_sha256,
  parse_record.parser_version, parse_record.state, parse_record.source_format,
  parse_record.row_count_total, parse_record.row_count_staged,
  parse_record.row_count_error, parse_record.started_by_actor_id,
  parse_record.started_at, parse_record.completed_at, parse_record.version,
  parse_record.created_at, parse_record.updated_at
FROM stock_import_parse_run AS parse_record
WHERE parse_record.tenant_id = @tenant_id
  AND parse_record.store_id = @store_id
  AND parse_record.outlet_id = @outlet_id
  AND parse_record.parse_run_id = @parse_run_id;

-- name: SetImportParseRunWorkerContext :exec
SELECT set_config('app.import_parse_run_id', @parse_run_id::text, true);

-- name: ResolveImportParseRunWorkerScope :one
SELECT resolved.tenant_id::uuid AS tenant_id,
  resolved.store_id::uuid AS store_id,
  resolved.outlet_id::uuid AS outlet_id,
  resolved.result_parse_run_id::uuid AS result_parse_run_id,
  resolved.upload_id::uuid AS upload_id,
  resolved.upload_sha256::text AS upload_sha256,
  resolved.parser_version::text AS parser_version,
  resolved.state::text AS state,
  resolved.source_format::text AS source_format,
  resolved.version::bigint AS version
FROM public.resolve_import_parse_run_worker_scope_v1(
  @parse_run_id::uuid
) AS resolved(
  tenant_id, store_id, outlet_id, result_parse_run_id, upload_id,
  upload_sha256, parser_version, state, source_format, version
);

-- name: TransitionImportParseRun :one
SELECT transitioned.tenant_id::uuid AS tenant_id,
  transitioned.store_id::uuid AS store_id,
  transitioned.outlet_id::uuid AS outlet_id,
  transitioned.result_parse_run_id::uuid AS result_parse_run_id,
  transitioned.upload_id::uuid AS upload_id,
  transitioned.upload_sha256::text AS upload_sha256,
  transitioned.parser_version::text AS parser_version,
  transitioned.state::text AS state,
  transitioned.source_format::text AS source_format,
  transitioned.row_count_total::integer AS row_count_total,
  transitioned.row_count_staged::integer AS row_count_staged,
  transitioned.row_count_error::integer AS row_count_error,
  transitioned.started_by_actor_id::text AS started_by_actor_id,
  transitioned.started_at::timestamptz AS started_at,
  transitioned.completed_at::timestamptz AS completed_at,
  transitioned.version::bigint AS version,
  transitioned.created_at::timestamptz AS created_at,
  transitioned.updated_at::timestamptz AS updated_at
FROM public.transition_import_parse_run_v1(
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @parse_run_id::uuid,
  @from_state::text, @to_state::text, @expected_version::bigint
) AS transitioned(
  tenant_id, store_id, outlet_id, result_parse_run_id, upload_id,
  upload_sha256, parser_version, state, source_format, row_count_total,
  row_count_staged, row_count_error, started_by_actor_id, started_at,
  completed_at, version, created_at, updated_at
);

-- name: ClaimImportParseRunForParsing :one
SELECT claimed.tenant_id::uuid AS tenant_id,
  claimed.store_id::uuid AS store_id,
  claimed.outlet_id::uuid AS outlet_id,
  claimed.result_parse_run_id::uuid AS result_parse_run_id,
  claimed.upload_id::uuid AS upload_id,
  claimed.upload_sha256::text AS upload_sha256,
  claimed.parser_version::text AS parser_version,
  claimed.state::text AS state,
  claimed.source_format::text AS source_format,
  claimed.row_count_total::integer AS row_count_total,
  claimed.row_count_staged::integer AS row_count_staged,
  claimed.row_count_error::integer AS row_count_error,
  claimed.started_by_actor_id::text AS started_by_actor_id,
  claimed.started_at::timestamptz AS started_at,
  claimed.completed_at::timestamptz AS completed_at,
  claimed.version::bigint AS version,
  claimed.created_at::timestamptz AS created_at,
  claimed.updated_at::timestamptz AS updated_at
FROM public.claim_import_parse_run_for_parsing_v1(
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid
) AS claimed(
  tenant_id, store_id, outlet_id, result_parse_run_id, upload_id,
  upload_sha256, parser_version, state, source_format, row_count_total,
  row_count_staged, row_count_error, started_by_actor_id, started_at,
  completed_at, version, created_at, updated_at
);

-- name: FinalizeImportParseRunCounts :one
SELECT finalized.tenant_id::uuid AS tenant_id,
  finalized.store_id::uuid AS store_id,
  finalized.outlet_id::uuid AS outlet_id,
  finalized.result_parse_run_id::uuid AS result_parse_run_id,
  finalized.upload_id::uuid AS upload_id,
  finalized.upload_sha256::text AS upload_sha256,
  finalized.parser_version::text AS parser_version,
  finalized.state::text AS state,
  finalized.source_format::text AS source_format,
  finalized.row_count_total::integer AS row_count_total,
  finalized.row_count_staged::integer AS row_count_staged,
  finalized.row_count_error::integer AS row_count_error,
  finalized.started_by_actor_id::text AS started_by_actor_id,
  finalized.started_at::timestamptz AS started_at,
  finalized.completed_at::timestamptz AS completed_at,
  finalized.version::bigint AS version,
  finalized.created_at::timestamptz AS created_at,
  finalized.updated_at::timestamptz AS updated_at
FROM public.finalize_import_parse_run_v1(
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @parse_run_id::uuid,
  @expected_version::bigint, @row_count_total::integer
) AS finalized(
  tenant_id, store_id, outlet_id, result_parse_run_id, upload_id,
  upload_sha256, parser_version, state, source_format, row_count_total,
  row_count_staged, row_count_error, started_by_actor_id, started_at,
  completed_at, version, created_at, updated_at
);

-- name: InsertImportStagedRow :one
INSERT INTO stock_import_staged_row AS inserted (
  tenant_id, store_id, outlet_id, parse_run_id, staged_row_id,
  source_sheet_name, source_row_number, source_columns_json, raw_values_json,
  normalized_values_json, parser_errors_json, row_hash, row_state
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @parse_run_id, @staged_row_id,
  @source_sheet_name, @source_row_number, @source_columns_json, @raw_values_json,
  @normalized_values_json, @parser_errors_json, @row_hash, @row_state
)
RETURNING inserted.tenant_id, inserted.store_id, inserted.outlet_id,
  inserted.parse_run_id, inserted.staged_row_id AS result_staged_row_id, inserted.source_sheet_name,
  inserted.source_row_number, inserted.source_columns_json,
  inserted.normalized_values_json, inserted.parser_errors_json,
  inserted.row_hash, inserted.row_state, inserted.created_at;

-- name: ListImportStagedRowsSafe :many
SELECT tenant_id, store_id, outlet_id, parse_run_id, staged_row_id,
  source_sheet_name, source_row_number, source_columns_json,
  normalized_values_json, parser_errors_json, row_hash, row_state, created_at
FROM stock_import_staged_row
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND parse_run_id = @parse_run_id
  AND (
    @after_source_sheet_name::text = ''
    OR (source_sheet_name, source_row_number, staged_row_id) > (
      @after_source_sheet_name::text,
      @after_source_row_number::integer,
      @after_staged_row_id::uuid
    )
  )
ORDER BY source_sheet_name, source_row_number, staged_row_id
LIMIT @limit_count;

-- name: ListImportStagedRowsElevatedRaw :many
SELECT raw.tenant_id::uuid AS tenant_id,
  raw.store_id::uuid AS store_id,
  raw.outlet_id::uuid AS outlet_id,
  raw.result_parse_run_id::uuid AS result_parse_run_id,
  raw.result_staged_row_id::uuid AS result_staged_row_id,
  raw.source_sheet_name::text AS source_sheet_name,
  raw.source_row_number::integer AS source_row_number,
  raw.source_columns_json::jsonb AS source_columns_json,
  raw.raw_values_json::jsonb AS raw_values_json,
  raw.normalized_values_json::jsonb AS normalized_values_json,
  raw.parser_errors_json::jsonb AS parser_errors_json,
  raw.row_hash::text AS row_hash,
  raw.row_state::text AS row_state,
  raw.created_at::timestamptz AS created_at
FROM public.list_import_parser_raw_values_v1(
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @parse_run_id::uuid,
  @actor_id::uuid, @request_id::text, @after_source_sheet_name::text,
  @after_source_row_number::integer, @after_staged_row_id::uuid,
  @limit_count::integer
) AS raw(
  tenant_id, store_id, outlet_id, result_parse_run_id, result_staged_row_id,
  source_sheet_name, source_row_number, source_columns_json, raw_values_json,
  normalized_values_json, parser_errors_json, row_hash, row_state, created_at
);

-- name: ListImportProfileSourceValues :many
SELECT source.tenant_id::uuid AS tenant_id,
  source.store_id::uuid AS store_id,
  source.outlet_id::uuid AS outlet_id,
  source.parse_run_id::uuid AS parse_run_id,
  source.staged_row_id::uuid AS staged_row_id,
  source.source_values_json::jsonb AS source_values_json,
  source.source_layout_digest::text AS source_layout_digest,
  source.row_state::text AS row_state
FROM public.list_import_profile_source_values_v1(
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @parse_run_id::uuid,
  @source_refs::text[]
) AS source(
  tenant_id, store_id, outlet_id, parse_run_id, staged_row_id,
  source_values_json, source_layout_digest, row_state
);

-- name: ListImportParserScrubbedSampleInput :many
SELECT staged.staged_row_id, staged.source_sheet_name, staged.source_row_number,
  staged.source_columns_json, staged.normalized_values_json,
  staged.parser_errors_json, staged.row_hash, staged.row_state
FROM stock_import_staged_row AS staged
JOIN stock_import_parse_run AS parent
  ON parent.tenant_id = staged.tenant_id
  AND parent.store_id = staged.store_id
  AND parent.outlet_id = staged.outlet_id
  AND parent.parse_run_id = staged.parse_run_id
  AND parent.state = 'staged'
WHERE staged.tenant_id = @tenant_id
  AND staged.store_id = @store_id
  AND staged.outlet_id = @outlet_id
  AND staged.parse_run_id = @parse_run_id
ORDER BY staged.source_sheet_name, staged.source_row_number, staged.staged_row_id
LIMIT @limit_count;

-- name: ListImportParserHandoffRefs :many
SELECT staged.staged_row_id, staged.source_sheet_name, staged.source_row_number,
  staged.normalized_values_json, staged.parser_errors_json,
  staged.row_hash, staged.row_state
FROM stock_import_staged_row AS staged
JOIN stock_import_parse_run AS parent
  ON parent.tenant_id = staged.tenant_id
  AND parent.store_id = staged.store_id
  AND parent.outlet_id = staged.outlet_id
  AND parent.parse_run_id = staged.parse_run_id
  AND parent.state = 'staged'
WHERE staged.tenant_id = @tenant_id
  AND staged.store_id = @store_id
  AND staged.outlet_id = @outlet_id
  AND staged.parse_run_id = @parse_run_id
ORDER BY staged.source_sheet_name, staged.source_row_number, staged.staged_row_id
LIMIT @limit_count;

-- name: GetImportParserHandoffCounts :one
SELECT parse_record.parse_run_id, parse_record.upload_sha256, parse_record.parser_version, parse_record.source_format,
  parse_record.row_count_total, parse_record.row_count_staged, parse_record.row_count_error,
  count(row.staged_row_id)::integer AS row_ref_count
FROM stock_import_parse_run AS parse_record
LEFT JOIN stock_import_staged_row AS row
  ON row.tenant_id = parse_record.tenant_id
  AND row.store_id = parse_record.store_id
  AND row.outlet_id = parse_record.outlet_id
  AND row.parse_run_id = parse_record.parse_run_id
WHERE parse_record.tenant_id = @tenant_id
  AND parse_record.store_id = @store_id
  AND parse_record.outlet_id = @outlet_id
  AND parse_record.parse_run_id = @parse_run_id
  AND parse_record.state = 'staged'
GROUP BY parse_record.tenant_id, parse_record.store_id, parse_record.outlet_id, parse_record.parse_run_id;

-- name: GetImportParserGuardSnapshot :many
WITH expected(guard_key) AS (
  SELECT 'import.parser.enabled'::text
  UNION ALL SELECT 'import.parser.xlsx.enabled'::text
  UNION ALL SELECT 'import.parser.safe_raw_values.enabled'::text
  UNION ALL SELECT 'import.parser.emergency_stop'::text
)
SELECT expected.guard_key, COALESCE(policy.enabled, false)::boolean AS enabled,
  COALESCE(policy.version, 0)::bigint AS version,
  policy.updated_by_actor_id, policy.updated_at
FROM expected
LEFT JOIN import_parser_guard_policy AS policy
  ON policy.tenant_id = @tenant_id
  AND policy.store_id = @store_id
  AND policy.outlet_id = @outlet_id
  AND policy.guard_key = expected.guard_key
ORDER BY expected.guard_key;

-- name: CreateImportParseRunV2 :one
INSERT INTO stock_import_parse_run AS created (
  tenant_id, store_id, outlet_id, parse_run_id, upload_id, upload_sha256,
  parser_version, state, source_format, import_kind, started_by_actor_id,
  row_count_total, row_count_staged, row_count_error,
  version, created_at, updated_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @parse_run_id, @upload_id, @upload_sha256,
  @parser_version, 'created', @source_format, @import_kind, @started_by_actor_id,
  0, 0, 0, 1, now(), now()
)
RETURNING created.parse_run_id, created.import_kind, created.version;

-- name: GetImportParseRunV2 :one
SELECT parse_record.tenant_id, parse_record.store_id, parse_record.outlet_id,
  parse_record.parse_run_id AS result_parse_run_id, parse_record.upload_id,
  parse_record.upload_sha256, parse_record.parser_version, parse_record.state,
  parse_record.source_format, parse_record.import_kind,
  parse_record.row_count_total, parse_record.row_count_staged,
  parse_record.row_count_error, parse_record.started_by_actor_id,
  parse_record.started_at, parse_record.completed_at, parse_record.version,
  parse_record.created_at, parse_record.updated_at
FROM stock_import_parse_run AS parse_record
WHERE parse_record.tenant_id = @tenant_id
  AND parse_record.store_id = @store_id
  AND parse_record.outlet_id = @outlet_id
  AND parse_record.parse_run_id = @parse_run_id;

-- name: ResolveImportParseRunWorkerScopeV2 :one
SELECT resolved.tenant_id::uuid AS tenant_id,
  resolved.store_id::uuid AS store_id,
  resolved.outlet_id::uuid AS outlet_id,
  resolved.result_parse_run_id::uuid AS result_parse_run_id,
  resolved.upload_id::uuid AS upload_id,
  resolved.upload_sha256::text AS upload_sha256,
  resolved.parser_version::text AS parser_version,
  resolved.state::text AS state,
  resolved.source_format::text AS source_format,
  resolved.import_kind::text AS import_kind,
  resolved.version::bigint AS version
FROM public.resolve_import_parse_run_worker_scope_v2(
  @parse_run_id::uuid
) AS resolved(
  tenant_id, store_id, outlet_id, result_parse_run_id, upload_id,
  upload_sha256, parser_version, state, source_format, import_kind, version
);

-- name: TransitionImportParseRunV2 :one
SELECT transitioned.tenant_id::uuid AS tenant_id,
  transitioned.store_id::uuid AS store_id,
  transitioned.outlet_id::uuid AS outlet_id,
  transitioned.result_parse_run_id::uuid AS result_parse_run_id,
  transitioned.upload_id::uuid AS upload_id,
  transitioned.upload_sha256::text AS upload_sha256,
  transitioned.parser_version::text AS parser_version,
  transitioned.state::text AS state,
  transitioned.source_format::text AS source_format,
  transitioned.import_kind::text AS import_kind,
  transitioned.row_count_total::integer AS row_count_total,
  transitioned.row_count_staged::integer AS row_count_staged,
  transitioned.row_count_error::integer AS row_count_error,
  transitioned.started_by_actor_id::text AS started_by_actor_id,
  transitioned.started_at::timestamptz AS started_at,
  transitioned.completed_at::timestamptz AS completed_at,
  transitioned.version::bigint AS version,
  transitioned.created_at::timestamptz AS created_at,
  transitioned.updated_at::timestamptz AS updated_at
FROM public.transition_import_parse_run_v2(
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @parse_run_id::uuid,
  @from_state::text, @to_state::text, @expected_version::bigint
) AS transitioned(
  tenant_id, store_id, outlet_id, result_parse_run_id, upload_id,
  upload_sha256, parser_version, state, source_format, import_kind,
  row_count_total, row_count_staged, row_count_error, started_by_actor_id,
  started_at, completed_at, version, created_at, updated_at
);

-- name: ClaimImportParseRunForParsingV2 :one
SELECT claimed.tenant_id::uuid AS tenant_id,
  claimed.store_id::uuid AS store_id,
  claimed.outlet_id::uuid AS outlet_id,
  claimed.result_parse_run_id::uuid AS result_parse_run_id,
  claimed.upload_id::uuid AS upload_id,
  claimed.upload_sha256::text AS upload_sha256,
  claimed.parser_version::text AS parser_version,
  claimed.state::text AS state,
  claimed.source_format::text AS source_format,
  claimed.import_kind::text AS import_kind,
  claimed.row_count_total::integer AS row_count_total,
  claimed.row_count_staged::integer AS row_count_staged,
  claimed.row_count_error::integer AS row_count_error,
  claimed.started_by_actor_id::text AS started_by_actor_id,
  claimed.started_at::timestamptz AS started_at,
  claimed.completed_at::timestamptz AS completed_at,
  claimed.version::bigint AS version,
  claimed.created_at::timestamptz AS created_at,
  claimed.updated_at::timestamptz AS updated_at
FROM public.claim_import_parse_run_for_parsing_v2(
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid
) AS claimed(
  tenant_id, store_id, outlet_id, result_parse_run_id, upload_id,
  upload_sha256, parser_version, state, source_format, import_kind,
  row_count_total, row_count_staged, row_count_error, started_by_actor_id,
  started_at, completed_at, version, created_at, updated_at
);

-- name: FinalizeImportParseRunCountsV2 :one
SELECT finalized.tenant_id::uuid AS tenant_id,
  finalized.store_id::uuid AS store_id,
  finalized.outlet_id::uuid AS outlet_id,
  finalized.result_parse_run_id::uuid AS result_parse_run_id,
  finalized.upload_id::uuid AS upload_id,
  finalized.upload_sha256::text AS upload_sha256,
  finalized.parser_version::text AS parser_version,
  finalized.state::text AS state,
  finalized.source_format::text AS source_format,
  finalized.import_kind::text AS import_kind,
  finalized.row_count_total::integer AS row_count_total,
  finalized.row_count_staged::integer AS row_count_staged,
  finalized.row_count_error::integer AS row_count_error,
  finalized.started_by_actor_id::text AS started_by_actor_id,
  finalized.started_at::timestamptz AS started_at,
  finalized.completed_at::timestamptz AS completed_at,
  finalized.version::bigint AS version,
  finalized.created_at::timestamptz AS created_at,
  finalized.updated_at::timestamptz AS updated_at
FROM public.finalize_import_parse_run_v2(
  @tenant_id::uuid, @store_id::uuid, @outlet_id::uuid, @parse_run_id::uuid,
  @expected_version::bigint, @row_count_total::integer
) AS finalized(
  tenant_id, store_id, outlet_id, result_parse_run_id, upload_id,
  upload_sha256, parser_version, state, source_format, import_kind,
  row_count_total, row_count_staged, row_count_error, started_by_actor_id,
  started_at, completed_at, version, created_at, updated_at
);

-- name: GetImportParserHandoffCountsV2 :one
SELECT parse_record.parse_run_id, parse_record.upload_sha256,
  parse_record.parser_version, parse_record.source_format,
  parse_record.import_kind, parse_record.row_count_total,
  parse_record.row_count_staged, parse_record.row_count_error,
  count(row.staged_row_id)::integer AS row_ref_count
FROM stock_import_parse_run AS parse_record
LEFT JOIN stock_import_staged_row AS row
  ON row.tenant_id = parse_record.tenant_id
  AND row.store_id = parse_record.store_id
  AND row.outlet_id = parse_record.outlet_id
  AND row.parse_run_id = parse_record.parse_run_id
WHERE parse_record.tenant_id = @tenant_id
  AND parse_record.store_id = @store_id
  AND parse_record.outlet_id = @outlet_id
  AND parse_record.parse_run_id = @parse_run_id
  AND parse_record.state = 'staged'
GROUP BY parse_record.tenant_id, parse_record.store_id,
  parse_record.outlet_id, parse_record.parse_run_id;
