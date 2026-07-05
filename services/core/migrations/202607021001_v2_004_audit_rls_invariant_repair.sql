-- +goose Up
-- Repair V2-004 audit immutability idempotently; V2-050 may also define this trigger.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_api_audit_log_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  RAISE EXCEPTION 'api_audit_log rows are append-only'
    USING ERRCODE = '23514', CONSTRAINT = 'api_audit_log_append_only';
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS api_audit_log_append_only ON api_audit_log;
CREATE TRIGGER api_audit_log_append_only
  BEFORE UPDATE OR DELETE ON api_audit_log
  FOR EACH ROW
  EXECUTE FUNCTION prevent_api_audit_log_mutation();

-- +goose Down
-- Expand-only invariant repair. api_audit_log immutability is intentionally preserved.
