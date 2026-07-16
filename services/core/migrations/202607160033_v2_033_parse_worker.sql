-- +goose Up

ALTER TABLE public.stock_import_parse_run
  DROP CONSTRAINT stock_import_parse_run_parser_version_check;
ALTER TABLE public.stock_import_parse_run
  ADD CONSTRAINT stock_import_parse_run_parser_version_check
  CHECK (parser_version ~ '^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$');

CREATE UNIQUE INDEX IF NOT EXISTS stock_import_parse_run_worker_id_uidx
  ON public.stock_import_parse_run (parse_run_id);

DROP POLICY IF EXISTS stock_import_parse_run_platform_worker_resolve_select
  ON public.stock_import_parse_run;
CREATE POLICY stock_import_parse_run_platform_worker_resolve_select
  ON public.stock_import_parse_run
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:v2-033-import-parser-worker'
    AND current_setting('app.platform_action', true) =
      'v2_033_import_parse_run_resolve'
    AND current_setting('app.import_parse_run_id', true) = parse_run_id::text
  );

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.resolve_import_parse_run_worker_scope_v1(
  p_parse_run_id uuid
) RETURNS TABLE (
  tenant_id uuid, store_id uuid, outlet_id uuid, result_parse_run_id uuid,
  upload_id uuid, upload_sha256 text, parser_version text, state text,
  source_format text, version bigint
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
    run.source_format, run.version
  FROM public.stock_import_parse_run AS run
  WHERE run.parse_run_id = p_parse_run_id;
END
$function$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.resolve_import_parse_run_worker_scope_v1(uuid)
  FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor,
  zapna_import_parser_maintenance;
GRANT EXECUTE ON FUNCTION public.resolve_import_parse_run_worker_scope_v1(uuid)
  TO zapna_core_runtime;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.finalize_import_parse_run_v1(
  p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid, p_parse_run_id uuid,
  p_expected_version bigint, p_row_count_total integer
) RETURNS TABLE (
  tenant_id uuid, store_id uuid, outlet_id uuid, result_parse_run_id uuid,
  upload_id uuid, upload_sha256 text, parser_version text, state text,
  source_format text, row_count_total integer, row_count_staged integer,
  row_count_error integer, started_by_actor_id text, started_at timestamptz,
  completed_at timestamptz, version bigint, created_at timestamptz,
  updated_at timestamptz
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
    RAISE EXCEPTION 'invalid tenant context for import parser finalization'
      USING ERRCODE = '42501';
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
    run.source_format, run.row_count_total, run.row_count_staged,
    run.row_count_error, run.started_by_actor_id, run.started_at,
    run.completed_at, run.version, run.created_at, run.updated_at
  FROM public.stock_import_parse_run AS run
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = p_parse_run_id;
END
$function$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.finalize_import_parse_run_v1(
  uuid, uuid, uuid, uuid, bigint, integer
) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor,
  zapna_import_parser_maintenance;
GRANT EXECUTE ON FUNCTION public.finalize_import_parse_run_v1(
  uuid, uuid, uuid, uuid, bigint, integer
) TO zapna_core_runtime;

GRANT SELECT, INSERT, UPDATE, DELETE ON public.idempotency_record
  TO zapna_core_runtime;
GRANT INSERT ON public.api_audit_log TO zapna_core_runtime;

-- +goose Down
-- Expand-only worker authority and finalization migration. Parse evidence is preserved.
