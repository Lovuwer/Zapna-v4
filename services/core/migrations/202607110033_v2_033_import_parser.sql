-- +goose Up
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
CREATE OR REPLACE FUNCTION protect_stock_import_parse_run_immutable_fields()
RETURNS trigger
LANGUAGE plpgsql
AS $$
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
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS stock_import_parse_run_immutable_fields ON stock_import_parse_run;
CREATE TRIGGER stock_import_parse_run_immutable_fields
BEFORE UPDATE ON stock_import_parse_run
FOR EACH ROW EXECUTE FUNCTION protect_stock_import_parse_run_immutable_fields();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION reject_stock_import_staged_row_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'stock_import_staged_row is immutable'
    USING ERRCODE = '55000';
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS stock_import_staged_row_immutable ON stock_import_staged_row;
CREATE TRIGGER stock_import_staged_row_immutable
BEFORE UPDATE OR DELETE ON stock_import_staged_row
FOR EACH ROW EXECUTE FUNCTION reject_stock_import_staged_row_mutation();

REVOKE UPDATE, DELETE ON stock_import_staged_row FROM PUBLIC;
COMMENT ON TABLE stock_import_staged_row IS
  'Immutable parser evidence. Retention cleanup requires a separately administered database-maintenance path; tenant application roles have no mutation bypass.';

CREATE INDEX IF NOT EXISTS stock_import_parse_run_scope_idx
  ON stock_import_parse_run (tenant_id, store_id, outlet_id, created_at DESC, parse_run_id);
CREATE INDEX IF NOT EXISTS stock_import_parse_run_upload_lineage_idx
  ON stock_import_parse_run (tenant_id, store_id, outlet_id, upload_id, upload_sha256, created_at DESC);
CREATE INDEX IF NOT EXISTS stock_import_parse_run_worker_pickup_idx
  ON stock_import_parse_run (tenant_id, store_id, outlet_id, state, created_at, parse_run_id)
  WHERE state = 'upload_verified';
CREATE INDEX IF NOT EXISTS stock_import_staged_row_page_idx
  ON stock_import_staged_row (tenant_id, store_id, outlet_id, parse_run_id, source_sheet_name, source_row_number, staged_row_id);
CREATE INDEX IF NOT EXISTS stock_import_staged_row_hash_idx
  ON stock_import_staged_row (tenant_id, store_id, outlet_id, parse_run_id, row_hash);
CREATE INDEX IF NOT EXISTS import_parser_guard_policy_lookup_idx
  ON import_parser_guard_policy (tenant_id, store_id, outlet_id, guard_key, enabled);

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

-- +goose Down
-- Expand-only parser staging migration. Parse lineage and immutable staged evidence are preserved.
