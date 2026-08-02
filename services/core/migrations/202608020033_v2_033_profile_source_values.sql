-- +goose Up

-- V2-033 profile validation reads source cells through a fixed, runtime-only
-- authority. The function is deliberately separate from the support/raw
-- evidence reader: profile validation is an in-process catalog-import action,
-- while the raw reader remains capability/guard-gated support evidence.
-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_runtime') IS NULL THEN
    RAISE EXCEPTION 'required V2-033 profile-source role zapna_core_runtime is missing';
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.list_import_profile_source_values_v1(
  p_tenant_id uuid,
  p_store_id uuid,
  p_outlet_id uuid,
  p_parse_run_id uuid,
  p_source_refs text[]
) RETURNS TABLE (
  tenant_id uuid,
  store_id uuid,
  outlet_id uuid,
  parse_run_id uuid,
  staged_row_id uuid,
  source_values_json jsonb,
  source_layout_digest text,
  row_state text
)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  v_context_tenant uuid;
  v_context_actor uuid;
  v_context_request text;
  v_candidate record;
  v_header text;
  v_ordinal bigint;
  v_key text;
  v_base text;
  v_suffix integer;
  v_ref text;
  v_index integer;
  v_keys text[];
  v_values jsonb;
  -- Match Go strings.TrimSpace exactly: ASCII whitespace plus the Unicode
  -- White_Space code points recognized by unicode.IsSpace.
  v_trim_chars text := ' '
    || pg_catalog.chr(9) || pg_catalog.chr(10) || pg_catalog.chr(11)
    || pg_catalog.chr(12) || pg_catalog.chr(13)
    || pg_catalog.chr(133) || pg_catalog.chr(160)
    || pg_catalog.chr(5760)
    || pg_catalog.chr(8192) || pg_catalog.chr(8193)
    || pg_catalog.chr(8194) || pg_catalog.chr(8195)
    || pg_catalog.chr(8196) || pg_catalog.chr(8197)
    || pg_catalog.chr(8198) || pg_catalog.chr(8199)
    || pg_catalog.chr(8200) || pg_catalog.chr(8201)
    || pg_catalog.chr(8202)
    || pg_catalog.chr(8232) || pg_catalog.chr(8233)
    || pg_catalog.chr(8239) || pg_catalog.chr(8287)
    || pg_catalog.chr(12288);
BEGIN
  IF NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER') THEN
    RAISE EXCEPTION 'import profile source-value runtime role required' USING ERRCODE = '42501';
  END IF;

  BEGIN
    v_context_tenant := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
    v_context_actor := NULLIF(current_setting('app.actor_id', true), '')::uuid;
    v_context_request := NULLIF(current_setting('app.request_id', true), '');
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'invalid import profile source-value context' USING ERRCODE = '42501';
  END;

  IF v_context_request IS NULL
    OR v_context_request !~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    OR v_context_tenant IS DISTINCT FROM p_tenant_id
    OR v_context_actor IS NULL
  THEN
    RAISE EXCEPTION 'import profile source-value context mismatch' USING ERRCODE = '42501';
  END IF;

  IF p_source_refs IS NULL OR cardinality(p_source_refs) < 1 OR cardinality(p_source_refs) > 256
    OR EXISTS (
      SELECT 1
      FROM unnest(p_source_refs) AS requested(ref)
      WHERE requested.ref IS NULL OR requested.ref !~ '^column:[1-9][0-9]*$'
    )
    OR cardinality(p_source_refs) <> (
      SELECT count(DISTINCT requested.ref)::integer
      FROM unnest(p_source_refs) AS requested(ref)
    )
  THEN
    RAISE EXCEPTION 'import profile source-value references must be canonical and unique' USING ERRCODE = '22023';
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM public.auth_actor_capability AS capability
    WHERE capability.actor_id = v_context_actor
      AND capability.tenant_id = p_tenant_id
      AND capability.capability = 'catalog.import.validate'
      AND capability.case_id IS NULL
      AND capability.status = 'active'
      AND (capability.expires_at IS NULL OR capability.expires_at > pg_catalog.now())
  )
  THEN
    RAISE EXCEPTION 'catalog import validation capability is required' USING ERRCODE = '42501';
  END IF;

  FOR v_candidate IN
    SELECT staged.tenant_id, staged.store_id, staged.outlet_id,
      staged.parse_run_id, staged.staged_row_id,
      staged.source_columns_json, staged.raw_values_json, staged.row_state
    FROM public.stock_import_staged_row AS staged
    JOIN public.stock_import_parse_run AS parent
      ON parent.tenant_id = staged.tenant_id
      AND parent.store_id = staged.store_id
      AND parent.outlet_id = staged.outlet_id
      AND parent.parse_run_id = staged.parse_run_id
      AND parent.state = 'staged'
    WHERE staged.tenant_id = p_tenant_id
      AND staged.store_id = p_store_id
      AND staged.outlet_id = p_outlet_id
      AND staged.parse_run_id = p_parse_run_id
      AND staged.row_state IN ('staged', 'parser_error')
    ORDER BY staged.source_sheet_name, staged.source_row_number, staged.staged_row_id
  LOOP
    v_keys := ARRAY[]::text[];
    FOR v_header, v_ordinal IN
      SELECT value, ordinality
      FROM jsonb_array_elements_text(v_candidate.source_columns_json)
        WITH ORDINALITY AS headers(value, ordinality)
      ORDER BY ordinality
    LOOP
      v_key := pg_catalog.btrim(v_header, v_trim_chars);
      IF v_key = '' OR v_key = ANY(v_keys) THEN
        v_base := 'column_' || v_ordinal::text;
        v_key := v_base;
        v_suffix := 2;
        WHILE v_key = ANY(v_keys) LOOP
          v_key := v_base || '_' || v_suffix::text;
          v_suffix := v_suffix + 1;
        END LOOP;
      END IF;
      v_keys := pg_catalog.array_append(v_keys, v_key);
    END LOOP;
    IF cardinality(v_keys) < 1 THEN
      RAISE EXCEPTION 'import profile source-value source columns are unavailable' USING ERRCODE = '22023';
    END IF;

    v_values := '{}'::jsonb;
    FOREACH v_ref IN ARRAY p_source_refs LOOP
      v_index := pg_catalog.substring(v_ref, '^column:([0-9]+)$')::integer;
      IF v_index < 1 OR v_index > cardinality(v_keys) THEN
        RAISE EXCEPTION 'import profile source-value reference is out of bounds' USING ERRCODE = '22023';
      END IF;
      v_key := v_keys[v_index];
      IF NOT (v_candidate.raw_values_json ? v_key) THEN
        RAISE EXCEPTION 'import profile source-value persistence key is missing' USING ERRCODE = '22023';
      END IF;
      v_values := v_values || pg_catalog.jsonb_build_object(v_ref, v_candidate.raw_values_json -> v_key);
    END LOOP;

    tenant_id := v_candidate.tenant_id;
    store_id := v_candidate.store_id;
    outlet_id := v_candidate.outlet_id;
    parse_run_id := v_candidate.parse_run_id;
    staged_row_id := v_candidate.staged_row_id;
    source_values_json := v_values;
    source_layout_digest := pg_catalog.encode(
      pg_catalog.sha256(
        pg_catalog.convert_to(pg_catalog.array_to_string(v_keys, pg_catalog.chr(31)), 'UTF8')
      ),
      'hex'
    );
    row_state := v_candidate.row_state;
    RETURN NEXT;
  END LOOP;
END
$function$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.list_import_profile_source_values_v1(uuid, uuid, uuid, uuid, text[])
  FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
GRANT EXECUTE ON FUNCTION public.list_import_profile_source_values_v1(uuid, uuid, uuid, uuid, text[])
  TO zapna_core_runtime;

-- +goose Down
-- +goose StatementBegin
DO $migration$
BEGIN
  RAISE EXCEPTION 'v2_033_profile_source_values_expand_only'
    USING ERRCODE = '55000';
END
$migration$;
-- +goose StatementEnd
