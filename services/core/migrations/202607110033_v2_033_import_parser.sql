-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
  required_role record;
  required_role_name text;
  required_role_oid oid;
BEGIN
  FOREACH required_role_name IN ARRAY ARRAY[
    'zapna_core_runtime',
    'zapna_import_parser_raw_executor',
    'zapna_import_parser_maintenance'
  ] LOOP
    BEGIN
      required_role_oid := to_regrole(required_role_name);
    EXCEPTION WHEN undefined_object THEN
      RAISE EXCEPTION 'V2-033 requires V2-004-provisioned role % before migration', required_role_name;
    END;
    IF required_role_oid IS NULL THEN
      RAISE EXCEPTION 'V2-033 requires V2-004-provisioned role % before migration', required_role_name;
    END IF;

    SELECT rolcanlogin, rolsuper, rolbypassrls, rolcreaterole, rolreplication
    INTO required_role
    FROM pg_catalog.pg_roles
    WHERE oid = required_role_oid;
    IF NOT FOUND OR NOT (
      NOT required_role.rolcanlogin
      AND NOT required_role.rolsuper
      AND NOT required_role.rolbypassrls
      AND NOT required_role.rolcreaterole
      AND NOT required_role.rolreplication
    ) THEN
      RAISE EXCEPTION '% must be NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEROLE NOREPLICATION', required_role_name;
    END IF;
  END LOOP;
END;
$$;
-- +goose StatementEnd

CREATE OR REPLACE FUNCTION import_parser_jsonb_string_array(value JSONB)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  SELECT jsonb_typeof(value) = 'array'
    AND NOT EXISTS (
      SELECT 1
      FROM jsonb_array_elements(value) AS element
      WHERE jsonb_typeof(element) <> 'string'
    )
$$;

CREATE OR REPLACE FUNCTION import_parser_jsonb_string_object(value JSONB)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  SELECT jsonb_typeof(value) = 'object'
    AND NOT EXISTS (
      SELECT 1
      FROM jsonb_each(value) AS entry
      WHERE jsonb_typeof(entry.value) <> 'string'
    )
$$;

CREATE OR REPLACE FUNCTION import_parser_errors_are_safe(value JSONB)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  SELECT jsonb_typeof(value) = 'array'
    AND NOT EXISTS (
      SELECT 1
      FROM jsonb_array_elements(value) AS parser_error
      WHERE jsonb_typeof(parser_error) <> 'object'
        OR NOT (parser_error ? 'code' AND parser_error ? 'field_path')
        OR parser_error - ARRAY['code', 'field_path']::text[] <> '{}'::jsonb
        OR jsonb_typeof(parser_error -> 'code') <> 'string'
        OR jsonb_typeof(parser_error -> 'field_path') <> 'string'
        OR (parser_error ->> 'code') !~ '^[a-z][a-z0-9_.]{2,127}$'
        OR (parser_error ->> 'field_path') !~ '^[A-Za-z0-9_.\[\]-]{1,160}$'
    )
$$;

CREATE TABLE IF NOT EXISTS stock_import_parse_run (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  parse_run_id UUID NOT NULL,
  upload_id UUID NOT NULL,
  upload_sha256 TEXT NOT NULL,
  parser_version TEXT NOT NULL,
  state TEXT NOT NULL,
  source_format TEXT NOT NULL,
  row_count_total INTEGER NOT NULL DEFAULT 0,
  row_count_staged INTEGER NOT NULL DEFAULT 0,
  row_count_error INTEGER NOT NULL DEFAULT 0,
  started_by_actor_id TEXT NOT NULL,
  started_at TIMESTAMPTZ,
  completed_at TIMESTAMPTZ,
  version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, parse_run_id),
  CONSTRAINT stock_import_parse_run_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT stock_import_parse_run_upload_sha256_check
    CHECK (upload_sha256 ~ '^sha256:[0-9a-f]{64}$'),
  CONSTRAINT stock_import_parse_run_parser_version_check
    CHECK (parser_version ~ '^[A-Za-z0-9][A-Za-z0-9._+-]{0,127}$'),
  CONSTRAINT stock_import_parse_run_state_check CHECK (state IN (
    'created',
    'upload_verified',
    'parsing',
    'staged',
    'failed_upload_not_ready',
    'failed_unsafe_file',
    'failed_parser_error',
    'cancelled',
    'superseded'
  )),
  CONSTRAINT stock_import_parse_run_source_format_check
    CHECK (source_format IN ('csv', 'xlsx')),
  CONSTRAINT stock_import_parse_run_counts_check CHECK (
    row_count_total >= 0
    AND row_count_staged >= 0
    AND row_count_error >= 0
    AND row_count_staged + row_count_error <= row_count_total
  ),
  CONSTRAINT stock_import_parse_run_actor_check
    CHECK (length(btrim(started_by_actor_id)) BETWEEN 3 AND 160),
  CONSTRAINT stock_import_parse_run_version_check CHECK (version >= 1),
  CONSTRAINT stock_import_parse_run_completion_check CHECK (
    (state IN ('staged', 'failed_upload_not_ready', 'failed_unsafe_file', 'failed_parser_error', 'cancelled', 'superseded') AND completed_at IS NOT NULL)
    OR (state IN ('created', 'upload_verified', 'parsing') AND completed_at IS NULL)
  )
);

CREATE TABLE IF NOT EXISTS stock_import_staged_row (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  parse_run_id UUID NOT NULL,
  staged_row_id UUID NOT NULL,
  source_sheet_name TEXT NOT NULL,
  source_row_number INTEGER NOT NULL,
  source_columns_json JSONB NOT NULL,
  raw_values_json JSONB NOT NULL,
  normalized_values_json JSONB NOT NULL,
  parser_errors_json JSONB NOT NULL DEFAULT '[]'::jsonb,
  row_hash TEXT NOT NULL,
  row_state TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, parse_run_id, staged_row_id),
  CONSTRAINT stock_import_staged_row_parse_run_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id)
    REFERENCES stock_import_parse_run (tenant_id, store_id, outlet_id, parse_run_id),
  CONSTRAINT stock_import_staged_row_source_sheet_check
    CHECK (length(btrim(source_sheet_name)) BETWEEN 1 AND 128),
  CONSTRAINT stock_import_staged_row_source_row_check CHECK (source_row_number >= 1),
  CONSTRAINT stock_import_staged_row_source_columns_check
    CHECK (import_parser_jsonb_string_array(source_columns_json)),
  CONSTRAINT stock_import_staged_row_raw_values_check
    CHECK (import_parser_jsonb_string_object(raw_values_json)),
  CONSTRAINT stock_import_staged_row_normalized_values_check
    CHECK (jsonb_typeof(normalized_values_json) = 'object'),
  CONSTRAINT stock_import_staged_row_parser_errors_check
    CHECK (import_parser_errors_are_safe(parser_errors_json)),
  CONSTRAINT stock_import_staged_row_hash_check
    CHECK (row_hash ~ '^sha256:[0-9a-f]{64}$'),
  CONSTRAINT stock_import_staged_row_state_check
    CHECK (row_state IN ('staged', 'parser_error', 'ignored_blank'))
);

CREATE TABLE IF NOT EXISTS import_parser_guard_policy (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  guard_key TEXT NOT NULL,
  enabled BOOLEAN NOT NULL DEFAULT false,
  updated_by_actor_id TEXT NOT NULL DEFAULT 'service:import-parser-bootstrap',
  version BIGINT NOT NULL DEFAULT 1,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, guard_key),
  CONSTRAINT import_parser_guard_policy_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT import_parser_guard_policy_key_check CHECK (guard_key IN (
    'import.parser.enabled',
    'import.parser.xlsx.enabled',
    'import.parser.safe_raw_values.enabled',
    'import.parser.emergency_stop'
  )),
  CONSTRAINT import_parser_guard_policy_actor_check
    CHECK (length(btrim(updated_by_actor_id)) BETWEEN 3 AND 160),
  CONSTRAINT import_parser_guard_policy_version_check CHECK (version >= 1)
);

INSERT INTO import_parser_guard_policy (
  tenant_id, store_id, outlet_id, guard_key, enabled
)
SELECT outlet.tenant_id, outlet.store_id, outlet.outlet_id, guard.guard_key, false
FROM outlet
CROSS JOIN (VALUES
  ('import.parser.enabled'),
  ('import.parser.xlsx.enabled'),
  ('import.parser.safe_raw_values.enabled'),
  ('import.parser.emergency_stop')
) AS guard(guard_key)
ON CONFLICT (tenant_id, store_id, outlet_id, guard_key) DO NOTHING;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION seed_import_parser_guards_for_outlet()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  INSERT INTO import_parser_guard_policy (
    tenant_id, store_id, outlet_id, guard_key, enabled
  )
  SELECT NEW.tenant_id, NEW.store_id, NEW.outlet_id, guard.guard_key, false
  FROM (VALUES
    ('import.parser.enabled'),
    ('import.parser.xlsx.enabled'),
    ('import.parser.safe_raw_values.enabled'),
    ('import.parser.emergency_stop')
  ) AS guard(guard_key)
  ON CONFLICT (tenant_id, store_id, outlet_id, guard_key) DO NOTHING;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS outlet_seed_import_parser_guards ON outlet;
CREATE TRIGGER outlet_seed_import_parser_guards
AFTER INSERT ON outlet
FOR EACH ROW EXECUTE FUNCTION seed_import_parser_guards_for_outlet();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION enforce_stock_import_parse_run_initial_state()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF NEW.state <> 'created'
    OR NEW.row_count_total <> 0
    OR NEW.row_count_staged <> 0
    OR NEW.row_count_error <> 0
    OR NEW.version <> 1
    OR NEW.started_at IS NOT NULL
    OR NEW.completed_at IS NOT NULL
  THEN
    RAISE EXCEPTION 'stock_import_parse_run must start created with zero counts, version one, and null lifecycle timestamps'
      USING ERRCODE = '55000';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS stock_import_parse_run_initial_state ON stock_import_parse_run;
CREATE TRIGGER stock_import_parse_run_initial_state
BEFORE INSERT ON stock_import_parse_run
FOR EACH ROW EXECUTE FUNCTION enforce_stock_import_parse_run_initial_state();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION protect_stock_import_parse_run_immutable_fields()
RETURNS trigger
LANGUAGE plpgsql
AS $$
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
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS stock_import_parse_run_immutable_fields ON stock_import_parse_run;
CREATE TRIGGER stock_import_parse_run_immutable_fields
BEFORE UPDATE ON stock_import_parse_run
FOR EACH ROW EXECUTE FUNCTION protect_stock_import_parse_run_immutable_fields();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION lock_stock_import_staged_row_parent()
RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  parent_state text;
BEGIN
  SELECT run.state
  INTO parent_state
  FROM public.stock_import_parse_run AS run
  WHERE run.tenant_id = NEW.tenant_id AND run.store_id = NEW.store_id
    AND run.outlet_id = NEW.outlet_id AND run.parse_run_id = NEW.parse_run_id
  FOR SHARE;
  IF NOT FOUND OR parent_state <> 'parsing' THEN
    RAISE EXCEPTION 'stock_import_staged_row parent must be parsing'
      USING ERRCODE = '55000';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS stock_import_staged_row_parent_lock ON stock_import_staged_row;
CREATE TRIGGER stock_import_staged_row_parent_lock
BEFORE INSERT ON stock_import_staged_row
FOR EACH ROW EXECUTE FUNCTION lock_stock_import_staged_row_parent();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.transition_import_parse_run_v1(
  p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid, p_parse_run_id uuid,
  p_from_state text, p_to_state text, p_expected_version bigint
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
    run.source_format, run.row_count_total, run.row_count_staged,
    run.row_count_error, run.started_by_actor_id, run.started_at,
    run.completed_at, run.version, run.created_at, run.updated_at;
END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.claim_import_parse_run_for_parsing_v1(
  p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid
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
    run.source_format, run.row_count_total, run.row_count_staged,
    run.row_count_error, run.started_by_actor_id, run.started_at,
    run.completed_at, run.version, run.created_at, run.updated_at;
END
$function$;
-- +goose StatementEnd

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
  v_locked_parse_run_id uuid;
  v_actual_total integer;
  v_staged_count integer;
  v_error_count integer;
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

  SELECT run.parse_run_id
  INTO v_locked_parse_run_id
  FROM public.stock_import_parse_run AS run
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = p_parse_run_id
    AND run.state = 'parsing' AND run.version = p_expected_version
  FOR UPDATE;
  IF NOT FOUND THEN RETURN; END IF;

  SELECT count(*)::integer,
    count(*) FILTER (WHERE row.row_state = 'staged')::integer,
    count(*) FILTER (WHERE row.row_state = 'parser_error')::integer
  INTO v_actual_total, v_staged_count, v_error_count
  FROM public.stock_import_staged_row AS row
  WHERE row.tenant_id = p_tenant_id AND row.store_id = p_store_id
    AND row.outlet_id = p_outlet_id AND row.parse_run_id = p_parse_run_id;
  IF p_row_count_total <> v_actual_total THEN RETURN; END IF;

  RETURN QUERY
  UPDATE public.stock_import_parse_run AS run
  SET state = 'staged', row_count_total = p_row_count_total,
    row_count_staged = v_staged_count, row_count_error = v_error_count,
    completed_at = clock_timestamp(), version = run.version + 1,
    updated_at = clock_timestamp()
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = v_locked_parse_run_id
    AND run.state = 'parsing' AND run.version = p_expected_version
  RETURNING run.tenant_id, run.store_id, run.outlet_id, run.parse_run_id,
    run.upload_id, run.upload_sha256, run.parser_version, run.state,
    run.source_format, run.row_count_total, run.row_count_staged,
    run.row_count_error, run.started_by_actor_id, run.started_at,
    run.completed_at, run.version, run.created_at, run.updated_at;
END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.list_import_parser_raw_values_v1(
  p_tenant_id uuid,
  p_store_id uuid,
  p_outlet_id uuid,
  p_parse_run_id uuid,
  p_actor_id uuid,
  p_request_id text,
  p_after_source_sheet_name text,
  p_after_source_row_number integer,
  p_after_staged_row_id uuid,
  p_limit integer
) RETURNS TABLE (
  tenant_id uuid,
  store_id uuid,
  outlet_id uuid,
  result_parse_run_id uuid,
  result_staged_row_id uuid,
  source_sheet_name text,
  source_row_number integer,
  source_columns_json jsonb,
  raw_values_json jsonb,
  normalized_values_json jsonb,
  parser_errors_json jsonb,
  row_hash text,
  row_state text,
  created_at timestamptz
)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  v_context_tenant uuid;
  v_context_actor uuid;
  v_context_request text;
BEGIN
  BEGIN
    v_context_tenant := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
    v_context_actor := NULLIF(current_setting('app.actor_id', true), '')::uuid;
    v_context_request := NULLIF(current_setting('app.request_id', true), '');
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'invalid import parser raw-read context' USING ERRCODE = '42501';
  END;

  IF v_context_request IS NULL OR p_request_id IS NULL OR p_request_id = ''
    OR v_context_tenant IS DISTINCT FROM p_tenant_id
    OR v_context_actor IS DISTINCT FROM p_actor_id
    OR v_context_request IS DISTINCT FROM p_request_id
  THEN
    RAISE EXCEPTION 'import parser raw-read context mismatch' USING ERRCODE = '42501';
  END IF;
  IF p_limit IS NULL OR p_limit NOT BETWEEN 1 AND 100 THEN
    RAISE EXCEPTION 'import parser raw-read limit must be between 1 and 100' USING ERRCODE = '22023';
  END IF;

  RETURN QUERY
  SELECT row.tenant_id, row.store_id, row.outlet_id, row.parse_run_id,
    row.staged_row_id, row.source_sheet_name, row.source_row_number,
    row.source_columns_json, row.raw_values_json, row.normalized_values_json,
    row.parser_errors_json, row.row_hash, row.row_state, row.created_at
  FROM public.stock_import_staged_row AS row
  JOIN public.stock_import_parse_run AS parent
    ON parent.tenant_id = row.tenant_id
    AND parent.store_id = row.store_id
    AND parent.outlet_id = row.outlet_id
    AND parent.parse_run_id = row.parse_run_id
    AND parent.state = 'staged'
  WHERE row.tenant_id = p_tenant_id
    AND row.store_id = p_store_id
    AND row.outlet_id = p_outlet_id
    AND row.parse_run_id = p_parse_run_id
    AND EXISTS (
      SELECT 1
      FROM public.auth_actor_capability AS capability
      WHERE capability.actor_id = p_actor_id
        AND capability.tenant_id = p_tenant_id
        AND capability.capability = 'import.parser.raw_values.read'
        AND capability.case_id IS NULL
        AND capability.status = 'active'
        AND (capability.expires_at IS NULL OR capability.expires_at > pg_catalog.now())
    )
    AND EXISTS (
      SELECT 1
      FROM public.import_parser_guard_policy AS guard
      WHERE guard.tenant_id = row.tenant_id
        AND guard.store_id = row.store_id
        AND guard.outlet_id = row.outlet_id
        AND guard.guard_key = 'import.parser.safe_raw_values.enabled'
        AND guard.enabled = true
    )
    AND (
      p_after_source_sheet_name = ''
      OR (row.source_sheet_name, row.source_row_number, row.staged_row_id) > (
        p_after_source_sheet_name, p_after_source_row_number, p_after_staged_row_id
      )
    )
  ORDER BY row.source_sheet_name, row.source_row_number, row.staged_row_id
  LIMIT p_limit;
END
$function$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION reject_stock_import_staged_row_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF TG_OP = 'DELETE'
    AND current_setting('app.import_parser_maintenance_marker', true) = 'v2_033_cleanup_v1'
    AND pg_has_role(session_user, 'zapna_import_parser_maintenance', 'MEMBER')
  THEN
    RETURN OLD;
  END IF;
  RAISE EXCEPTION 'stock_import_staged_row is immutable'
    USING ERRCODE = '55000';
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS stock_import_staged_row_immutable ON stock_import_staged_row;
CREATE TRIGGER stock_import_staged_row_immutable
BEFORE UPDATE OR DELETE ON stock_import_staged_row
FOR EACH ROW EXECUTE FUNCTION reject_stock_import_staged_row_mutation();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.cleanup_import_parser_staged_rows_v1(
  p_tenant_id uuid,
  p_store_id uuid,
  p_outlet_id uuid,
  p_parse_run_id uuid,
  p_action text
) RETURNS TABLE (
  result_parse_run_id uuid,
  deleted_row_count integer
)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  v_locked_parse_run_id uuid;
  v_deleted_row_count integer;
BEGIN
  IF NOT pg_has_role(session_user, 'zapna_import_parser_maintenance', 'MEMBER') THEN
    RAISE EXCEPTION 'import parser maintenance role required' USING ERRCODE = '42501';
  END IF;
  IF p_action IS NULL OR p_action NOT IN ('retention_cleanup', 'test_fixture_cleanup') THEN
    RAISE EXCEPTION 'unsupported import parser cleanup action' USING ERRCODE = '22023';
  END IF;

  PERFORM set_config('app.tenant_id', p_tenant_id::text, true);
  SELECT run.parse_run_id
  INTO v_locked_parse_run_id
  FROM public.stock_import_parse_run AS run
  WHERE run.tenant_id = p_tenant_id
    AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id
    AND run.parse_run_id = p_parse_run_id
    AND run.state IN (
      'failed_upload_not_ready', 'failed_unsafe_file', 'failed_parser_error',
      'cancelled', 'superseded'
    )
  FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'terminal import parser run not found for cleanup' USING ERRCODE = '55000';
  END IF;

  PERFORM set_config('app.import_parser_maintenance_marker', 'v2_033_cleanup_v1', true);
  DELETE FROM public.stock_import_staged_row AS row
  WHERE row.tenant_id = p_tenant_id
    AND row.store_id = p_store_id
    AND row.outlet_id = p_outlet_id
    AND row.parse_run_id = v_locked_parse_run_id;
  GET DIAGNOSTICS v_deleted_row_count = ROW_COUNT;

  RETURN QUERY SELECT v_locked_parse_run_id, v_deleted_row_count;
END
$function$;
-- +goose StatementEnd

REVOKE UPDATE, DELETE ON stock_import_staged_row FROM PUBLIC;
COMMENT ON TABLE stock_import_staged_row IS
  'Immutable parser evidence. Retention cleanup requires a separately administered database-maintenance path; tenant application roles have no mutation bypass.';

CREATE INDEX IF NOT EXISTS stock_import_parse_run_scope_idx
  ON stock_import_parse_run (tenant_id ASC, store_id ASC, outlet_id ASC, created_at DESC, parse_run_id ASC);
CREATE INDEX IF NOT EXISTS stock_import_parse_run_upload_lineage_idx
  ON stock_import_parse_run (tenant_id ASC, store_id ASC, outlet_id ASC, upload_id ASC, upload_sha256 ASC, created_at DESC);
CREATE INDEX IF NOT EXISTS stock_import_parse_run_worker_pickup_idx
  ON stock_import_parse_run (tenant_id ASC, store_id ASC, outlet_id ASC, state ASC, created_at ASC, parse_run_id ASC)
  WHERE state = 'upload_verified';
CREATE INDEX IF NOT EXISTS stock_import_staged_row_page_idx
  ON stock_import_staged_row (tenant_id ASC, store_id ASC, outlet_id ASC, parse_run_id ASC, source_sheet_name ASC, source_row_number ASC, staged_row_id ASC);
CREATE INDEX IF NOT EXISTS stock_import_staged_row_hash_idx
  ON stock_import_staged_row (tenant_id ASC, store_id ASC, outlet_id ASC, parse_run_id ASC, row_hash ASC);
CREATE INDEX IF NOT EXISTS import_parser_guard_policy_lookup_idx
  ON import_parser_guard_policy (tenant_id ASC, store_id ASC, outlet_id ASC, guard_key ASC, enabled ASC);

ALTER TABLE stock_import_parse_run ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_import_parse_run FORCE ROW LEVEL SECURITY;
ALTER TABLE stock_import_staged_row ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_import_staged_row FORCE ROW LEVEL SECURITY;
ALTER TABLE import_parser_guard_policy ENABLE ROW LEVEL SECURITY;
ALTER TABLE import_parser_guard_policy FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS stock_import_parse_run_tenant_isolation ON stock_import_parse_run;
CREATE POLICY stock_import_parse_run_tenant_isolation ON stock_import_parse_run
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

DROP POLICY IF EXISTS stock_import_staged_row_tenant_isolation ON stock_import_staged_row;
CREATE POLICY stock_import_staged_row_tenant_isolation ON stock_import_staged_row
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

DROP POLICY IF EXISTS import_parser_guard_policy_tenant_isolation ON import_parser_guard_policy;
CREATE POLICY import_parser_guard_policy_tenant_isolation ON import_parser_guard_policy
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

REVOKE ALL ON public.stock_import_parse_run FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON public.stock_import_staged_row FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON public.import_parser_guard_policy FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
GRANT SELECT, INSERT ON public.stock_import_parse_run TO zapna_core_runtime;
GRANT SELECT (
  tenant_id, store_id, outlet_id, parse_run_id, staged_row_id,
  source_sheet_name, source_row_number, source_columns_json,
  normalized_values_json, parser_errors_json, row_hash, row_state, created_at
) ON public.stock_import_staged_row TO zapna_core_runtime;
GRANT INSERT (
  tenant_id, store_id, outlet_id, parse_run_id, staged_row_id,
  source_sheet_name, source_row_number, source_columns_json, raw_values_json,
  normalized_values_json, parser_errors_json, row_hash, row_state
) ON public.stock_import_staged_row TO zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE ON public.import_parser_guard_policy TO zapna_core_runtime;
REVOKE UPDATE ON public.stock_import_parse_run FROM PUBLIC, zapna_core_runtime;

REVOKE ALL ON FUNCTION public.import_parser_jsonb_string_array(jsonb) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.import_parser_jsonb_string_object(jsonb) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.import_parser_errors_are_safe(jsonb) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.seed_import_parser_guards_for_outlet() FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.enforce_stock_import_parse_run_initial_state() FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.protect_stock_import_parse_run_immutable_fields() FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.lock_stock_import_staged_row_parent() FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.reject_stock_import_staged_row_mutation() FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.transition_import_parse_run_v1(uuid, uuid, uuid, uuid, text, text, bigint) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.claim_import_parse_run_for_parsing_v1(uuid, uuid, uuid) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.finalize_import_parse_run_v1(uuid, uuid, uuid, uuid, bigint, integer) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.list_import_parser_raw_values_v1(uuid, uuid, uuid, uuid, uuid, text, text, integer, uuid, integer) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
REVOKE ALL ON FUNCTION public.cleanup_import_parser_staged_rows_v1(uuid, uuid, uuid, uuid, text) FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;
GRANT EXECUTE ON FUNCTION public.import_parser_jsonb_string_array(jsonb) TO zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.import_parser_jsonb_string_object(jsonb) TO zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.import_parser_errors_are_safe(jsonb) TO zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.transition_import_parse_run_v1(uuid, uuid, uuid, uuid, text, text, bigint) TO zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.claim_import_parse_run_for_parsing_v1(uuid, uuid, uuid) TO zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.finalize_import_parse_run_v1(uuid, uuid, uuid, uuid, bigint, integer) TO zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.list_import_parser_raw_values_v1(uuid, uuid, uuid, uuid, uuid, text, text, integer, uuid, integer) TO zapna_import_parser_raw_executor;
GRANT EXECUTE ON FUNCTION public.cleanup_import_parser_staged_rows_v1(uuid, uuid, uuid, uuid, text) TO zapna_import_parser_maintenance;

-- +goose Down
-- Expand-only parser staging migration. Parse lineage and immutable staged evidence are preserved.
