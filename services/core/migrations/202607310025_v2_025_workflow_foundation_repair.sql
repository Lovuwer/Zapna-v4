-- +goose Up
-- V2-025 additive repair: make exact parse-generation ownership and
-- unapproved decision replacement enforceable by the runtime transaction.

CREATE UNIQUE INDEX catalog_import_run_v2_025_active_parse_generation_unique
  ON public.catalog_import_run (
    tenant_id, store_id, outlet_id, parse_run_id
  )
  WHERE state NOT IN ('applied', 'cancelled', 'superseded');

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.enforce_catalog_import_row_decision_write_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  parent_state text;
  target_tenant_id uuid;
  target_store_id uuid;
  target_outlet_id uuid;
  target_import_run_id uuid;
BEGIN
  target_tenant_id := CASE WHEN TG_OP = 'DELETE' THEN OLD.tenant_id ELSE NEW.tenant_id END;
  target_store_id := CASE WHEN TG_OP = 'DELETE' THEN OLD.store_id ELSE NEW.store_id END;
  target_outlet_id := CASE WHEN TG_OP = 'DELETE' THEN OLD.outlet_id ELSE NEW.outlet_id END;
  target_import_run_id := CASE WHEN TG_OP = 'DELETE' THEN OLD.import_run_id ELSE NEW.import_run_id END;

  SELECT run.state INTO parent_state
    FROM public.catalog_import_run run
   WHERE run.tenant_id=target_tenant_id AND run.store_id=target_store_id
     AND run.outlet_id=target_outlet_id AND run.import_run_id=target_import_run_id
   FOR UPDATE;
  IF parent_state IS NULL OR parent_state NOT IN ('preview_ready','review_in_progress') THEN
    RAISE EXCEPTION 'catalog_import_decision_run_not_reviewable';
  END IF;
  IF EXISTS (
    SELECT 1
      FROM public.catalog_publish_approval_evidence evidence
     WHERE evidence.tenant_id=target_tenant_id
       AND evidence.store_id=target_store_id
       AND evidence.outlet_id=target_outlet_id
       AND evidence.source_import_run_id=target_import_run_id
       AND evidence.state='approved'
  ) THEN
    RAISE EXCEPTION 'catalog_import_decision_approval_active';
  END IF;
  IF TG_OP = 'DELETE' THEN
    RETURN OLD;
  END IF;
  IF TG_OP = 'INSERT' THEN
    IF NEW.row_version <> 1 THEN
      RAISE EXCEPTION 'catalog_import_decision_initial_version_invalid';
    END IF;
  ELSIF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
     OR NEW.store_id IS DISTINCT FROM OLD.store_id
     OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
     OR NEW.import_run_id IS DISTINCT FROM OLD.import_run_id
     OR NEW.parse_run_id IS DISTINCT FROM OLD.parse_run_id
     OR NEW.decision_id IS DISTINCT FROM OLD.decision_id
     OR NEW.staged_row_id IS DISTINCT FROM OLD.staged_row_id
     OR NEW.created_at IS DISTINCT FROM OLD.created_at
     OR NEW.row_version <> OLD.row_version + 1 THEN
    RAISE EXCEPTION 'catalog_import_decision_immutable_or_stale';
  END IF;
  NEW.updated_at := statement_timestamp();
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER catalog_import_row_decision_write_guard
  ON public.catalog_import_row_decision;
CREATE TRIGGER catalog_import_row_decision_write_guard
BEFORE INSERT OR UPDATE OR DELETE ON public.catalog_import_row_decision
FOR EACH ROW EXECUTE FUNCTION public.enforce_catalog_import_row_decision_write_v1();

GRANT DELETE ON public.catalog_import_row_decision TO zapna_core_runtime;
REVOKE ALL ON FUNCTION public.enforce_catalog_import_row_decision_write_v1()
  FROM PUBLIC, zapna_core_runtime;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  RAISE EXCEPTION 'v2_025_workflow_foundation_repair_expand_only';
END;
$$;
-- +goose StatementEnd
