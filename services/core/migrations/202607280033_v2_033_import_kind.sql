-- +goose Up

ALTER TABLE public.stock_import_parse_run
  ADD COLUMN import_kind text;

-- +goose StatementBegin
CREATE FUNCTION public.enforce_stock_import_parse_run_import_kind_lineage()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  configured_tenant_id uuid;
  matched_count bigint;
  matched_import_kind text;
  matched_upload_sha256 text;
BEGIN
  BEGIN
    configured_tenant_id := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'v2_033_import_kind_lineage_rejected'
      USING ERRCODE = '55000';
  END;

  IF configured_tenant_id IS NULL
    OR configured_tenant_id <> NEW.tenant_id
    OR NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
  THEN
    RAISE EXCEPTION 'v2_033_import_kind_lineage_rejected'
      USING ERRCODE = '55000';
  END IF;

  SELECT count(*),
    min(upload.kind),
    min('sha256:' || encode(upload.content_sha256, 'hex'))
  INTO matched_count, matched_import_kind, matched_upload_sha256
  FROM public.upload_object AS upload
  WHERE upload.tenant_id = NEW.tenant_id
    AND upload.store_id = NEW.store_id
    AND upload.outlet_id = NEW.outlet_id
    AND upload.upload_id = NEW.upload_id;

  IF matched_count <> 1
    OR matched_import_kind NOT IN ('stock_sheet', 'fresh_produce_sheet')
    OR NEW.upload_sha256 IS DISTINCT FROM matched_upload_sha256
    OR (
      NEW.import_kind IS NOT NULL
      AND NEW.import_kind IS DISTINCT FROM matched_import_kind
    )
  THEN
    RAISE EXCEPTION 'v2_033_import_kind_lineage_rejected'
      USING ERRCODE = '55000';
  END IF;

  NEW.import_kind := matched_import_kind;
  RETURN NEW;
END
$function$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.enforce_stock_import_parse_run_import_kind_lineage()
  FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor,
  zapna_import_parser_maintenance;

CREATE TRIGGER stock_import_parse_run_import_kind_lineage
BEFORE INSERT ON public.stock_import_parse_run
FOR EACH ROW
EXECUTE FUNCTION public.enforce_stock_import_parse_run_import_kind_lineage();

-- +goose StatementBegin
DO $migration$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM public.stock_import_parse_run AS run
    CROSS JOIN LATERAL (
      SELECT count(*) AS matched_count,
        min(upload.kind) AS import_kind,
        min('sha256:' || encode(upload.content_sha256, 'hex')) AS upload_sha256
      FROM public.upload_object AS upload
      WHERE upload.tenant_id = run.tenant_id
        AND upload.store_id = run.store_id
        AND upload.outlet_id = run.outlet_id
        AND upload.upload_id = run.upload_id
    ) AS lineage
    WHERE lineage.matched_count <> 1
      OR lineage.import_kind NOT IN ('stock_sheet', 'fresh_produce_sheet')
      OR run.upload_sha256 IS DISTINCT FROM lineage.upload_sha256
  ) THEN
    RAISE EXCEPTION 'v2_033_import_kind_backfill_rejected'
      USING ERRCODE = '55000';
  END IF;
END
$migration$;
-- +goose StatementEnd

ALTER TABLE public.stock_import_parse_run
  DISABLE TRIGGER stock_import_parse_run_immutable_fields;

UPDATE public.stock_import_parse_run AS run
SET import_kind = upload.kind
FROM public.upload_object AS upload
WHERE upload.tenant_id = run.tenant_id
  AND upload.store_id = run.store_id
  AND upload.outlet_id = run.outlet_id
  AND upload.upload_id = run.upload_id
  AND upload.kind IN ('stock_sheet', 'fresh_produce_sheet')
  AND run.upload_sha256 = 'sha256:' || encode(upload.content_sha256, 'hex');

ALTER TABLE public.stock_import_parse_run
  ENABLE TRIGGER stock_import_parse_run_immutable_fields;

-- +goose StatementBegin
DO $migration$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM public.stock_import_parse_run AS run
    WHERE run.import_kind IS NULL
  ) THEN
    RAISE EXCEPTION 'v2_033_import_kind_backfill_rejected'
      USING ERRCODE = '55000';
  END IF;
END
$migration$;
-- +goose StatementEnd

ALTER TABLE public.stock_import_parse_run
  ALTER COLUMN import_kind SET NOT NULL;
ALTER TABLE public.stock_import_parse_run
  ADD CONSTRAINT stock_import_parse_run_import_kind_check
  CHECK (import_kind IN ('stock_sheet', 'fresh_produce_sheet'));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.protect_stock_import_parse_run_immutable_fields()
RETURNS trigger
LANGUAGE plpgsql
AS $function$
DECLARE
  actual_total integer;
  actual_staged integer;
  actual_error integer;
BEGIN
  IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
    OR NEW.store_id IS DISTINCT FROM OLD.store_id
    OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
    OR NEW.parse_run_id IS DISTINCT FROM OLD.parse_run_id
    OR NEW.upload_id IS DISTINCT FROM OLD.upload_id
    OR NEW.upload_sha256 IS DISTINCT FROM OLD.upload_sha256
    OR NEW.parser_version IS DISTINCT FROM OLD.parser_version
    OR NEW.source_format IS DISTINCT FROM OLD.source_format
    OR NEW.import_kind IS DISTINCT FROM OLD.import_kind
    OR NEW.started_by_actor_id IS DISTINCT FROM OLD.started_by_actor_id
    OR NEW.created_at IS DISTINCT FROM OLD.created_at
  THEN
    RAISE EXCEPTION 'stock_import_parse_run immutable identity or lineage fields cannot change'
      USING ERRCODE = '55000';
  END IF;

  IF NOT (
    (OLD.state = 'created' AND NEW.state IN ('upload_verified', 'failed_upload_not_ready', 'cancelled'))
    OR (OLD.state = 'upload_verified' AND NEW.state IN ('parsing', 'failed_unsafe_file', 'failed_parser_error', 'cancelled'))
    OR (OLD.state = 'parsing' AND NEW.state IN ('staged', 'failed_unsafe_file', 'failed_parser_error', 'cancelled'))
    OR (OLD.state = 'staged' AND NEW.state = 'superseded')
  ) THEN
    RAISE EXCEPTION 'illegal stock_import_parse_run transition % -> %', OLD.state, NEW.state
      USING ERRCODE = '55000';
  END IF;

  IF NEW.version <> OLD.version + 1 THEN
    RAISE EXCEPTION 'stock_import_parse_run version must increment exactly once'
      USING ERRCODE = '55000';
  END IF;
  IF NEW.updated_at IS NOT DISTINCT FROM OLD.updated_at THEN
    RAISE EXCEPTION 'stock_import_parse_run updated_at must change'
      USING ERRCODE = '55000';
  END IF;

  IF NEW.state = 'parsing' THEN
    IF OLD.started_at IS NOT NULL OR NEW.started_at IS NULL THEN
      RAISE EXCEPTION 'stock_import_parse_run parsing start timestamp is single-assignment'
        USING ERRCODE = '55000';
    END IF;
  ELSIF NEW.started_at IS DISTINCT FROM OLD.started_at THEN
    RAISE EXCEPTION 'stock_import_parse_run started_at cannot change outside parsing entry'
      USING ERRCODE = '55000';
  END IF;

  IF NEW.state IN ('staged', 'failed_upload_not_ready', 'failed_unsafe_file', 'failed_parser_error', 'cancelled') THEN
    IF OLD.completed_at IS NOT NULL OR NEW.completed_at IS NULL THEN
      RAISE EXCEPTION 'stock_import_parse_run completion timestamp is single-assignment'
        USING ERRCODE = '55000';
    END IF;
  ELSIF NEW.completed_at IS DISTINCT FROM OLD.completed_at THEN
    RAISE EXCEPTION 'stock_import_parse_run completed_at cannot change after completion'
      USING ERRCODE = '55000';
  END IF;

  IF NEW.state IN ('failed_upload_not_ready', 'failed_unsafe_file', 'failed_parser_error', 'cancelled')
    AND EXISTS (
      SELECT 1 FROM public.stock_import_staged_row AS child
      WHERE child.tenant_id = OLD.tenant_id AND child.store_id = OLD.store_id
        AND child.outlet_id = OLD.outlet_id AND child.parse_run_id = OLD.parse_run_id
    )
  THEN
    RAISE EXCEPTION 'failed or cancelled parse run cannot retain staged rows'
      USING ERRCODE = '55000';
  END IF;

  IF OLD.state = 'parsing' AND NEW.state = 'staged' THEN
    SELECT count(*)::integer,
      count(*) FILTER (WHERE child.row_state = 'staged')::integer,
      count(*) FILTER (WHERE child.row_state = 'parser_error')::integer
    INTO actual_total, actual_staged, actual_error
    FROM public.stock_import_staged_row AS child
    WHERE child.tenant_id = OLD.tenant_id AND child.store_id = OLD.store_id
      AND child.outlet_id = OLD.outlet_id AND child.parse_run_id = OLD.parse_run_id;
    IF NEW.row_count_total <> actual_total
      OR NEW.row_count_staged <> actual_staged
      OR NEW.row_count_error <> actual_error
    THEN
      RAISE EXCEPTION 'stock_import_parse_run final counts do not match staged evidence'
        USING ERRCODE = '55000';
    END IF;
  ELSIF NEW.row_count_total IS DISTINCT FROM OLD.row_count_total
    OR NEW.row_count_staged IS DISTINCT FROM OLD.row_count_staged
    OR NEW.row_count_error IS DISTINCT FROM OLD.row_count_error
  THEN
    RAISE EXCEPTION 'stock_import_parse_run counts change only during finalization'
      USING ERRCODE = '55000';
  END IF;
  RETURN NEW;
END;
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.resolve_import_parse_run_worker_scope_v2(
  p_parse_run_id uuid
) RETURNS TABLE (
  tenant_id uuid, store_id uuid, outlet_id uuid, result_parse_run_id uuid,
  upload_id uuid, upload_sha256 text, parser_version text, state text,
  source_format text, import_kind text, version bigint
)
LANGUAGE plpgsql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  configured_tenant_id uuid;
  configured_parse_run_id uuid;
BEGIN
  BEGIN
    configured_tenant_id := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
    configured_parse_run_id := NULLIF(current_setting('app.import_parse_run_id', true), '')::uuid;
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'invalid platform context for import parser worker resolution'
      USING ERRCODE = '42501';
  END;
  IF NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
    OR configured_tenant_id IS DISTINCT FROM
      '00000000-0000-0000-0000-000000000000'::uuid
    OR current_setting('app.actor_id', true) IS DISTINCT FROM
      'service:v2-033-import-parser-worker'
    OR current_setting('app.platform_action', true) IS DISTINCT FROM
      'v2_033_import_parse_run_resolve'
    OR configured_parse_run_id IS DISTINCT FROM p_parse_run_id
  THEN
    RAISE EXCEPTION 'exact runtime platform authority required for import parser worker resolution'
      USING ERRCODE = '42501';
  END IF;

  RETURN QUERY
  SELECT run.tenant_id, run.store_id, run.outlet_id, run.parse_run_id,
    run.upload_id, run.upload_sha256, run.parser_version, run.state,
    run.source_format, run.import_kind, run.version
  FROM public.stock_import_parse_run AS run
  WHERE run.parse_run_id = p_parse_run_id;
END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.transition_import_parse_run_v2(
  p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid, p_parse_run_id uuid,
  p_from_state text, p_to_state text, p_expected_version bigint
) RETURNS TABLE (
  tenant_id uuid, store_id uuid, outlet_id uuid, result_parse_run_id uuid,
  upload_id uuid, upload_sha256 text, parser_version text, state text,
  source_format text, import_kind text, row_count_total integer,
  row_count_staged integer, row_count_error integer,
  started_by_actor_id text, started_at timestamptz, completed_at timestamptz,
  version bigint, created_at timestamptz, updated_at timestamptz
)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  configured_tenant_id uuid;
  locked_parse_run_id uuid;
BEGIN
  BEGIN
    configured_tenant_id := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'invalid tenant context for import parser transition' USING ERRCODE = '42501';
  END;
  IF configured_tenant_id IS NULL
    OR configured_tenant_id <> p_tenant_id
    OR NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
  THEN
    RAISE EXCEPTION 'runtime role and exact tenant context required for import parser transition'
      USING ERRCODE = '42501';
  END IF;

  SELECT run.parse_run_id
  INTO locked_parse_run_id
  FROM public.stock_import_parse_run AS run
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = p_parse_run_id
    AND run.state = p_from_state AND run.version = p_expected_version
    AND (
      (p_from_state = 'created' AND p_to_state IN ('upload_verified', 'failed_upload_not_ready', 'cancelled'))
      OR (p_from_state = 'upload_verified' AND p_to_state IN ('parsing', 'failed_unsafe_file', 'failed_parser_error', 'cancelled'))
      OR (p_from_state = 'parsing' AND p_to_state IN ('failed_unsafe_file', 'failed_parser_error', 'cancelled'))
      OR (p_from_state = 'staged' AND p_to_state = 'superseded')
    )
  FOR UPDATE;
  IF NOT FOUND THEN RETURN; END IF;

  IF p_to_state IN ('failed_upload_not_ready', 'failed_unsafe_file', 'failed_parser_error', 'cancelled') THEN
    PERFORM 1
    FROM public.stock_import_staged_row AS child
    WHERE child.tenant_id = p_tenant_id AND child.store_id = p_store_id
      AND child.outlet_id = p_outlet_id AND child.parse_run_id = locked_parse_run_id
    LIMIT 1;
    IF FOUND THEN RETURN; END IF;
  END IF;

  RETURN QUERY
  UPDATE public.stock_import_parse_run AS run
  SET state = p_to_state,
    started_at = CASE WHEN p_to_state = 'parsing' THEN COALESCE(run.started_at, clock_timestamp()) ELSE run.started_at END,
    completed_at = CASE
      WHEN p_to_state IN ('failed_upload_not_ready', 'failed_unsafe_file', 'failed_parser_error', 'cancelled')
      THEN COALESCE(run.completed_at, clock_timestamp()) ELSE run.completed_at END,
    version = run.version + 1, updated_at = clock_timestamp()
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = locked_parse_run_id
    AND run.state = p_from_state AND run.version = p_expected_version
  RETURNING run.tenant_id, run.store_id, run.outlet_id, run.parse_run_id,
    run.upload_id, run.upload_sha256, run.parser_version, run.state,
    run.source_format, run.import_kind, run.row_count_total,
    run.row_count_staged, run.row_count_error, run.started_by_actor_id,
    run.started_at, run.completed_at, run.version, run.created_at,
    run.updated_at;
END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.claim_import_parse_run_for_parsing_v2(
  p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid
) RETURNS TABLE (
  tenant_id uuid, store_id uuid, outlet_id uuid, result_parse_run_id uuid,
  upload_id uuid, upload_sha256 text, parser_version text, state text,
  source_format text, import_kind text, row_count_total integer,
  row_count_staged integer, row_count_error integer,
  started_by_actor_id text, started_at timestamptz, completed_at timestamptz,
  version bigint, created_at timestamptz, updated_at timestamptz
)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  configured_tenant_id uuid;
  locked_parse_run_id uuid;
  locked_version bigint;
BEGIN
  BEGIN
    configured_tenant_id := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'invalid tenant context for import parser claim' USING ERRCODE = '42501';
  END;
  IF configured_tenant_id IS NULL
    OR configured_tenant_id <> p_tenant_id
    OR NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
  THEN
    RAISE EXCEPTION 'runtime role and exact tenant context required for import parser claim'
      USING ERRCODE = '42501';
  END IF;

  SELECT run.parse_run_id, run.version
  INTO locked_parse_run_id, locked_version
  FROM public.stock_import_parse_run AS run
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.state = 'upload_verified'
  ORDER BY run.created_at ASC, run.parse_run_id ASC
  FOR UPDATE SKIP LOCKED
  LIMIT 1;
  IF NOT FOUND THEN RETURN; END IF;

  RETURN QUERY
  UPDATE public.stock_import_parse_run AS run
  SET state = 'parsing', started_at = COALESCE(run.started_at, clock_timestamp()),
    version = run.version + 1, updated_at = clock_timestamp()
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = locked_parse_run_id
    AND run.state = 'upload_verified' AND run.version = locked_version
  RETURNING run.tenant_id, run.store_id, run.outlet_id, run.parse_run_id,
    run.upload_id, run.upload_sha256, run.parser_version, run.state,
    run.source_format, run.import_kind, run.row_count_total,
    run.row_count_staged, run.row_count_error, run.started_by_actor_id,
    run.started_at, run.completed_at, run.version, run.created_at,
    run.updated_at;
END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.finalize_import_parse_run_v2(
  p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid, p_parse_run_id uuid,
  p_expected_version bigint, p_row_count_total integer
) RETURNS TABLE (
  tenant_id uuid, store_id uuid, outlet_id uuid, result_parse_run_id uuid,
  upload_id uuid, upload_sha256 text, parser_version text, state text,
  source_format text, import_kind text, row_count_total integer,
  row_count_staged integer, row_count_error integer,
  started_by_actor_id text, started_at timestamptz, completed_at timestamptz,
  version bigint, created_at timestamptz, updated_at timestamptz
)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  configured_tenant_id uuid;
  v_upload_id uuid;
  v_actual_total integer;
  v_staged_count integer;
  v_error_count integer;
  v_winner_parse_run_id uuid;
BEGIN
  BEGIN
    configured_tenant_id := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'invalid tenant context for import parser finalization' USING ERRCODE = '42501';
  END;
  IF configured_tenant_id IS NULL
    OR configured_tenant_id <> p_tenant_id
    OR NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
  THEN
    RAISE EXCEPTION 'runtime role and exact tenant context required for import parser finalization'
      USING ERRCODE = '42501';
  END IF;

  SELECT run.upload_id
  INTO v_upload_id
  FROM public.stock_import_parse_run AS run
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = p_parse_run_id
    AND run.state = 'parsing' AND run.version = p_expected_version;
  IF NOT FOUND THEN RETURN; END IF;

  PERFORM pg_advisory_xact_lock(hashtextextended(
    p_tenant_id::text || ':' || p_store_id::text || ':' ||
    p_outlet_id::text || ':' || v_upload_id::text,
    0
  ));

  PERFORM candidate.parse_run_id
  FROM public.stock_import_parse_run AS candidate
  WHERE candidate.tenant_id = p_tenant_id
    AND candidate.store_id = p_store_id
    AND candidate.outlet_id = p_outlet_id
    AND candidate.upload_id = v_upload_id
  ORDER BY candidate.created_at, candidate.parse_run_id
  FOR UPDATE;

  PERFORM 1
  FROM public.stock_import_parse_run AS target
  WHERE target.tenant_id = p_tenant_id AND target.store_id = p_store_id
    AND target.outlet_id = p_outlet_id AND target.parse_run_id = p_parse_run_id
    AND target.state = 'parsing' AND target.version = p_expected_version;
  IF NOT FOUND THEN RETURN; END IF;

  SELECT count(*)::integer,
    count(*) FILTER (WHERE row.row_state = 'staged')::integer,
    count(*) FILTER (WHERE row.row_state = 'parser_error')::integer
  INTO v_actual_total, v_staged_count, v_error_count
  FROM public.stock_import_staged_row AS row
  WHERE row.tenant_id = p_tenant_id AND row.store_id = p_store_id
    AND row.outlet_id = p_outlet_id AND row.parse_run_id = p_parse_run_id;
  IF p_row_count_total <> v_actual_total THEN RETURN; END IF;

  UPDATE public.stock_import_parse_run AS run
  SET state = 'staged', row_count_total = p_row_count_total,
    row_count_staged = v_staged_count, row_count_error = v_error_count,
    completed_at = clock_timestamp(), version = run.version + 1,
    updated_at = clock_timestamp()
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = p_parse_run_id
    AND run.state = 'parsing' AND run.version = p_expected_version;
  IF NOT FOUND THEN RETURN; END IF;

  SELECT candidate.parse_run_id
  INTO v_winner_parse_run_id
  FROM public.stock_import_parse_run AS candidate
  WHERE candidate.tenant_id = p_tenant_id
    AND candidate.store_id = p_store_id
    AND candidate.outlet_id = p_outlet_id
    AND candidate.upload_id = v_upload_id
    AND candidate.state = 'staged'
  ORDER BY candidate.created_at DESC, candidate.parse_run_id DESC
  LIMIT 1;

  UPDATE public.stock_import_parse_run AS superseded
  SET state = 'superseded', version = superseded.version + 1,
    updated_at = clock_timestamp()
  WHERE superseded.tenant_id = p_tenant_id
    AND superseded.store_id = p_store_id
    AND superseded.outlet_id = p_outlet_id
    AND superseded.upload_id = v_upload_id
    AND superseded.state = 'staged'
    AND superseded.parse_run_id <> v_winner_parse_run_id;

  RETURN QUERY
  SELECT run.tenant_id, run.store_id, run.outlet_id, run.parse_run_id,
    run.upload_id, run.upload_sha256, run.parser_version, run.state,
    run.source_format, run.import_kind, run.row_count_total,
    run.row_count_staged, run.row_count_error, run.started_by_actor_id,
    run.started_at, run.completed_at, run.version, run.created_at,
    run.updated_at
  FROM public.stock_import_parse_run AS run
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = p_parse_run_id;
END
$function$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.resolve_import_parse_run_worker_scope_v2(uuid)
  FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor,
  zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.transition_import_parse_run_v2(
  uuid, uuid, uuid, uuid, text, text, bigint
) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor,
  zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.claim_import_parse_run_for_parsing_v2(
  uuid, uuid, uuid
) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor,
  zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.finalize_import_parse_run_v2(
  uuid, uuid, uuid, uuid, bigint, integer
) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor,
  zapna_import_parser_maintenance;

GRANT EXECUTE ON FUNCTION public.resolve_import_parse_run_worker_scope_v2(uuid)
  TO zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.transition_import_parse_run_v2(
  uuid, uuid, uuid, uuid, text, text, bigint
) TO zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.claim_import_parse_run_for_parsing_v2(
  uuid, uuid, uuid
) TO zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.finalize_import_parse_run_v2(
  uuid, uuid, uuid, uuid, bigint, integer
) TO zapna_core_runtime;

-- +goose Down
-- +goose StatementBegin
DO $migration$
BEGIN
  RAISE EXCEPTION 'v2_033_import_kind_expand_only'
    USING ERRCODE = '55000';
END
$migration$;
-- +goose StatementEnd
