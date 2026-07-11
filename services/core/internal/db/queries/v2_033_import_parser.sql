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

-- name: TransitionImportParseRun :one
UPDATE stock_import_parse_run AS parse_record
SET state = @to_state,
    started_at = CASE WHEN @to_state::text = 'parsing' THEN COALESCE(parse_record.started_at, clock_timestamp()) ELSE parse_record.started_at END,
    completed_at = CASE
      WHEN @to_state::text IN ('failed_upload_not_ready', 'failed_unsafe_file', 'failed_parser_error', 'cancelled')
      THEN COALESCE(parse_record.completed_at, clock_timestamp())
      ELSE parse_record.completed_at
    END,
    version = parse_record.version + 1,
    updated_at = clock_timestamp()
WHERE parse_record.tenant_id = @tenant_id
  AND parse_record.store_id = @store_id
  AND parse_record.outlet_id = @outlet_id
  AND parse_record.parse_run_id = @parse_run_id
  AND parse_record.state = @from_state
  AND parse_record.version = @expected_version
  AND (
    (@from_state::text = 'created' AND @to_state::text IN ('upload_verified', 'failed_upload_not_ready', 'cancelled'))
    OR (@from_state::text = 'upload_verified' AND @to_state::text IN ('parsing', 'failed_unsafe_file', 'failed_parser_error', 'cancelled'))
    OR (@from_state::text = 'parsing' AND @to_state::text IN ('failed_unsafe_file', 'failed_parser_error', 'cancelled'))
    OR (@from_state::text = 'staged' AND @to_state::text = 'superseded')
  )
  AND (
    @to_state::text NOT IN ('failed_upload_not_ready', 'failed_unsafe_file', 'failed_parser_error', 'cancelled')
    OR NOT EXISTS (
      SELECT 1
      FROM stock_import_staged_row AS child
      WHERE child.tenant_id = parse_record.tenant_id
        AND child.store_id = parse_record.store_id
        AND child.outlet_id = parse_record.outlet_id
        AND child.parse_run_id = parse_record.parse_run_id
    )
  )
RETURNING parse_record.tenant_id, parse_record.store_id, parse_record.outlet_id,
  parse_record.parse_run_id AS result_parse_run_id, parse_record.upload_id, parse_record.upload_sha256,
  parse_record.parser_version, parse_record.state, parse_record.source_format,
  parse_record.row_count_total, parse_record.row_count_staged, parse_record.row_count_error,
  parse_record.started_by_actor_id, parse_record.started_at, parse_record.completed_at,
  parse_record.version, parse_record.created_at, parse_record.updated_at;

-- name: ClaimImportParseRunForParsing :one
WITH candidate AS (
  SELECT parse_run_id
  FROM stock_import_parse_run
  WHERE tenant_id = @tenant_id
    AND store_id = @store_id
    AND outlet_id = @outlet_id
    AND state = 'upload_verified'
  ORDER BY created_at, parse_run_id
  FOR UPDATE SKIP LOCKED
  LIMIT 1
)
UPDATE stock_import_parse_run AS parse_record
SET state = 'parsing',
    started_at = COALESCE(parse_record.started_at, clock_timestamp()),
    version = parse_record.version + 1,
    updated_at = clock_timestamp()
FROM candidate
WHERE parse_record.tenant_id = @tenant_id
  AND parse_record.store_id = @store_id
  AND parse_record.outlet_id = @outlet_id
  AND parse_record.parse_run_id = candidate.parse_run_id
RETURNING parse_record.tenant_id, parse_record.store_id, parse_record.outlet_id, parse_record.parse_run_id AS result_parse_run_id,
  parse_record.upload_id, parse_record.upload_sha256, parse_record.parser_version, parse_record.state,
  parse_record.source_format, parse_record.row_count_total, parse_record.row_count_staged,
  parse_record.row_count_error, parse_record.started_by_actor_id, parse_record.started_at,
  parse_record.completed_at, parse_record.version, parse_record.created_at, parse_record.updated_at;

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
  normalized_values_json, parser_errors_json, row_hash, row_state, created_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @parse_run_id, @staged_row_id,
  @source_sheet_name, @source_row_number, @source_columns_json, @raw_values_json,
  @normalized_values_json, @parser_errors_json, @row_hash, @row_state, now()
)
RETURNING inserted.tenant_id, inserted.store_id, inserted.outlet_id,
  inserted.parse_run_id, inserted.staged_row_id AS result_staged_row_id, inserted.source_sheet_name,
  inserted.source_row_number, inserted.source_columns_json,
  inserted.raw_values_json, inserted.normalized_values_json,
  inserted.parser_errors_json, inserted.row_hash, inserted.row_state,
  inserted.created_at;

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
SELECT row.tenant_id, row.store_id, row.outlet_id, row.parse_run_id,
  row.staged_row_id AS result_staged_row_id,
  row.source_sheet_name, row.source_row_number, row.source_columns_json,
  row.raw_values_json, row.normalized_values_json, row.parser_errors_json,
  row.row_hash, row.row_state, row.created_at
FROM stock_import_staged_row AS row
WHERE row.tenant_id = @tenant_id
  AND row.store_id = @store_id
  AND row.outlet_id = @outlet_id
  AND row.parse_run_id = @parse_run_id
  AND NULLIF(current_setting('app.actor_id', true), '') = CAST(@authorized_actor_id AS uuid)::text
  AND EXISTS (
    SELECT 1
    FROM auth_actor_capability AS capability
    WHERE capability.actor_id = @authorized_actor_id
      AND capability.tenant_id = @tenant_id
      AND capability.case_id IS NULL
      AND capability.capability = @required_capability
      AND capability.status = 'active'
      AND (capability.expires_at IS NULL OR capability.expires_at > now())
  )
  AND EXISTS (
    SELECT 1
    FROM import_parser_guard_policy AS guard
    WHERE guard.tenant_id = row.tenant_id
      AND guard.store_id = row.store_id
      AND guard.outlet_id = row.outlet_id
      AND guard.guard_key = 'import.parser.safe_raw_values.enabled'
      AND guard.enabled = true
  )
  AND (
    @after_source_sheet_name::text = ''
    OR (row.source_sheet_name, row.source_row_number, row.staged_row_id) > (
      @after_source_sheet_name::text,
      @after_source_row_number::integer,
      @after_staged_row_id::uuid
    )
  )
ORDER BY row.source_sheet_name, row.source_row_number, row.staged_row_id
LIMIT @limit_count;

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
