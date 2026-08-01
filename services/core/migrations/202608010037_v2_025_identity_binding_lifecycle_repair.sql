-- +goose Up

-- Revoked attempts remain immutable history, while a reopened run needs one
-- new current apply attempt.
ALTER TABLE public.catalog_apply_ledger
  DROP CONSTRAINT IF EXISTS catalog_apply_ledger_tenant_id_store_id_outlet_id_import_ru_key;
CREATE UNIQUE INDEX catalog_apply_ledger_current_import_run_idx
  ON public.catalog_apply_ledger (tenant_id, store_id, outlet_id, import_run_id)
  WHERE apply_state <> 'approval_revoked';

-- +goose StatementBegin
DO $$
DECLARE lifecycle_constraint text;
BEGIN
  SELECT c.conname INTO lifecycle_constraint
  FROM pg_constraint c
  WHERE c.conrelid='public.catalog_identity_allocation_registry'::regclass
    AND c.contype='c' AND pg_get_constraintdef(c.oid) LIKE '%lifecycle%';
  IF lifecycle_constraint IS NOT NULL THEN
    EXECUTE format('ALTER TABLE public.catalog_identity_allocation_registry DROP CONSTRAINT %I', lifecycle_constraint);
  END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE public.catalog_identity_allocation_registry
  ADD CONSTRAINT catalog_identity_allocation_lifecycle_check
  CHECK (lifecycle IN ('reserved','dormant','frozen','consumed','retired'));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_identity_command_authorized_v1(p_scope text)
RETURNS boolean
LANGUAGE sql STABLE SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
  SELECT EXISTS (
    SELECT 1 FROM public.idempotency_record i
    WHERE i.tenant_id=NULLIF(current_setting('app.tenant_id', true), '')::uuid
      AND i.scope=p_scope AND i.state='in_progress'
      AND i.actor_id=current_setting('app.actor_id', true)
      AND i.request_id=NULLIF(current_setting('app.v2_025_command_attempt', true), '')::uuid
  )
$$;
-- +goose StatementEnd
GRANT EXECUTE ON FUNCTION public.catalog_identity_command_authorized_v1(text)
  TO zapna_core_runtime;

-- Keep stable workflow coordinates immutable, while allowing the resolved
-- V2-024 entity tuple to be corrected during pre-approval review.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_import_identity_binding_write_guard()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  run_state text;
  decision_state text;
  decision_row_version bigint;
  expected_marker text;
BEGIN
  IF current_user = 'zapna_core_runtime'
     AND NOT public.catalog_identity_command_authorized_v1(
       CASE WHEN TG_OP='UPDATE' AND NEW.binding_state='inactive'
         THEN 'catalog_import.decision'
       WHEN TG_OP='UPDATE' AND NEW.binding_state='frozen'
         THEN 'catalog_import.approve'
       ELSE 'catalog_import.identity_binding' END) THEN
    RAISE EXCEPTION 'catalog identity command authority required' USING ERRCODE='42501';
  END IF;
  IF NEW.binding_hash IS NULL OR NEW.binding_hash !~ '^sha256:[0-9a-f]{64}$' THEN
    RAISE EXCEPTION 'catalog identity binding hash required' USING ERRCODE = '23514';
  END IF;
  SELECT r.state, d.decision, d.row_version
    INTO run_state, decision_state, decision_row_version
    FROM public.catalog_import_run r
    JOIN public.catalog_import_row_decision d
      ON d.tenant_id=r.tenant_id AND d.store_id=r.store_id
     AND d.outlet_id=r.outlet_id AND d.import_run_id=r.import_run_id
     AND d.decision_id=NEW.decision_id
   WHERE r.tenant_id=NEW.tenant_id AND r.store_id=NEW.store_id
     AND r.outlet_id=NEW.outlet_id AND r.import_run_id=NEW.import_run_id;
  IF run_state IS NULL THEN
    RAISE EXCEPTION 'catalog identity binding decision boundary' USING ERRCODE = '42501';
  END IF;
  IF TG_OP = 'INSERT' THEN
    IF run_state NOT IN ('preview_ready','review_in_progress')
       OR decision_state NOT IN ('accept','edit_accept')
       OR decision_row_version IS DISTINCT FROM NEW.decision_version
       OR NEW.binding_state <> 'active' THEN
      RAISE EXCEPTION 'catalog identity binding decision boundary' USING ERRCODE = '42501';
    END IF;
    RETURN NEW;
  END IF;
  IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
     OR NEW.store_id IS DISTINCT FROM OLD.store_id
     OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
     OR NEW.import_run_id IS DISTINCT FROM OLD.import_run_id
     OR NEW.decision_id IS DISTINCT FROM OLD.decision_id
     OR NEW.staged_row_id IS DISTINCT FROM OLD.staged_row_id
     OR NEW.binding_id IS DISTINCT FROM OLD.binding_id THEN
    RAISE EXCEPTION 'catalog identity binding immutable coordinate';
  END IF;
  IF OLD.binding_state = 'frozen' THEN
    BEGIN
      expected_marker := public.catalog_identity_rebind_marker_v1(
        OLD.tenant_id, OLD.store_id, OLD.outlet_id, OLD.import_run_id,
        (SELECT r.version - 1 FROM public.catalog_import_run r
          WHERE r.tenant_id=OLD.tenant_id AND r.store_id=OLD.store_id
            AND r.outlet_id=OLD.outlet_id AND r.import_run_id=OLD.import_run_id),
        NULLIF(current_setting('app.request_id', true), '')::uuid);
    EXCEPTION WHEN invalid_text_representation OR null_value_not_allowed THEN
      expected_marker := NULL;
    END;
    IF NEW.binding_state <> 'active'
       OR NEW.binding_version <> OLD.binding_version + 1
       OR NEW.frozen_at IS NOT NULL
       OR decision_state NOT IN ('accept','edit_accept')
       OR decision_row_version IS DISTINCT FROM NEW.decision_version
       OR (to_jsonb(NEW) - ARRAY['binding_state','binding_version','frozen_at','updated_at'])
          IS DISTINCT FROM
          (to_jsonb(OLD) - ARRAY['binding_state','binding_version','frozen_at','updated_at'])
       OR current_user IS DISTINCT FROM 'zapna_core_owner'
       OR current_setting('app.v2_025_rebind_context', true) IS DISTINCT FROM expected_marker THEN
      RAISE EXCEPTION 'catalog identity binding frozen' USING ERRCODE = '42501';
    END IF;
  ELSIF NEW.binding_state = 'inactive' THEN
    IF OLD.binding_state <> 'active'
       OR run_state NOT IN ('preview_ready','review_in_progress')
       OR (decision_state IN ('accept','edit_accept')
         AND decision_row_version IS NOT DISTINCT FROM OLD.decision_version)
       OR NEW.binding_version <> OLD.binding_version + 1
       OR NEW.frozen_at IS NOT NULL
       OR (to_jsonb(NEW) - ARRAY['binding_state','binding_version','frozen_at','updated_at'])
          IS DISTINCT FROM
          (to_jsonb(OLD) - ARRAY['binding_state','binding_version','frozen_at','updated_at']) THEN
      RAISE EXCEPTION 'catalog identity binding decision boundary' USING ERRCODE = '42501';
    END IF;
  ELSIF NEW.binding_state = 'frozen' THEN
    IF OLD.binding_state <> 'active' OR run_state <> 'approved'
       OR decision_state NOT IN ('accept','edit_accept')
       OR decision_row_version IS DISTINCT FROM NEW.decision_version
       OR NEW.binding_version <> OLD.binding_version OR NEW.frozen_at IS NULL
       OR (to_jsonb(NEW) - ARRAY['binding_state','frozen_at','updated_at'])
          IS DISTINCT FROM
          (to_jsonb(OLD) - ARRAY['binding_state','frozen_at','updated_at']) THEN
      RAISE EXCEPTION 'catalog identity binding decision boundary' USING ERRCODE = '42501';
    END IF;
  ELSIF NEW.binding_state = 'active' THEN
    IF run_state NOT IN ('preview_ready','review_in_progress')
       OR decision_state NOT IN ('accept','edit_accept')
       OR decision_row_version IS DISTINCT FROM NEW.decision_version
       OR NEW.binding_version <> OLD.binding_version + 1
       OR NEW.frozen_at IS NOT NULL THEN
      RAISE EXCEPTION 'catalog identity binding decision boundary' USING ERRCODE = '42501';
    END IF;
  ELSE
    RAISE EXCEPTION 'catalog identity binding decision boundary' USING ERRCODE = '42501';
  END IF;
  NEW.updated_at := statement_timestamp();
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- Allocation coordinates are single-winner evidence.  They may be refreshed
-- only for their original parent, retired before an active binding changes,
-- or thawed by the reviewed reopen function.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_identity_allocation_registry_write_guard()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  parent_state text;
  parent_hash text;
  parent_version bigint;
  parent_references_allocation boolean;
  expected_marker text;
BEGIN
  IF current_user = 'zapna_core_runtime'
     AND NOT public.catalog_identity_command_authorized_v1(
       CASE WHEN TG_OP='UPDATE' AND NEW.lifecycle='dormant'
         THEN 'catalog_import.decision'
       WHEN TG_OP='UPDATE' AND NEW.lifecycle='frozen'
         THEN 'catalog_import.approve'
       ELSE 'catalog_import.identity_binding' END) THEN
    RAISE EXCEPTION 'catalog identity command authority required' USING ERRCODE='42501';
  END IF;
  IF TG_OP = 'UPDATE' THEN
    IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
       OR NEW.store_id IS DISTINCT FROM OLD.store_id
       OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
       OR NEW.allocation_id IS DISTINCT FROM OLD.allocation_id
       OR NEW.entity_kind IS DISTINCT FROM OLD.entity_kind
       OR NEW.import_run_id IS DISTINCT FROM OLD.import_run_id
       OR NEW.decision_id IS DISTINCT FROM OLD.decision_id
       OR NEW.binding_id IS DISTINCT FROM OLD.binding_id THEN
      RAISE EXCEPTION 'catalog identity allocation immutable coordinate';
    END IF;
    IF OLD.lifecycle IN ('consumed','retired') THEN
      IF to_jsonb(NEW) IS DISTINCT FROM to_jsonb(OLD) THEN
        RAISE EXCEPTION 'catalog identity allocation immutable' USING ERRCODE = '42501';
      END IF;
      RETURN NEW;
    END IF;
    IF OLD.lifecycle = 'reserved' AND NEW.lifecycle = 'dormant' THEN
      SELECT b.binding_state, b.binding_hash, b.binding_version
        INTO parent_state, parent_hash, parent_version
        FROM public.catalog_import_identity_binding b
       WHERE b.tenant_id=OLD.tenant_id AND b.store_id=OLD.store_id
         AND b.outlet_id=OLD.outlet_id AND b.binding_id=OLD.binding_id;
      IF NEW.binding_hash IS DISTINCT FROM OLD.binding_hash
         OR NEW.binding_version IS DISTINCT FROM OLD.binding_version
         OR parent_state <> 'active' OR parent_hash IS DISTINCT FROM OLD.binding_hash
         OR parent_version IS DISTINCT FROM OLD.binding_version THEN
        RAISE EXCEPTION 'catalog identity allocation binding mismatch' USING ERRCODE = '42501';
      END IF;
      NEW.updated_at := statement_timestamp();
      RETURN NEW;
    END IF;
    IF OLD.lifecycle = 'dormant' THEN
      IF NEW.lifecycle <> 'reserved'
         OR NEW.binding_version <= OLD.binding_version THEN
        RAISE EXCEPTION 'catalog identity allocation immutable' USING ERRCODE = '42501';
      END IF;
      NEW.updated_at := statement_timestamp();
    ELSIF OLD.lifecycle = 'frozen' THEN
      BEGIN
        expected_marker := public.catalog_identity_rebind_marker_v1(
          OLD.tenant_id, OLD.store_id, OLD.outlet_id, OLD.import_run_id,
          (SELECT r.version - 1 FROM public.catalog_import_run r
            WHERE r.tenant_id=OLD.tenant_id AND r.store_id=OLD.store_id
              AND r.outlet_id=OLD.outlet_id AND r.import_run_id=OLD.import_run_id),
          NULLIF(current_setting('app.request_id', true), '')::uuid);
      EXCEPTION WHEN invalid_text_representation OR null_value_not_allowed THEN
        expected_marker := NULL;
      END;
      IF NEW.lifecycle <> 'reserved'
         OR NEW.binding_hash IS DISTINCT FROM OLD.binding_hash
         OR NEW.binding_version <> OLD.binding_version + 1
         OR current_user IS DISTINCT FROM 'zapna_core_owner'
         OR current_setting('app.v2_025_rebind_context', true) IS DISTINCT FROM expected_marker THEN
        RAISE EXCEPTION 'catalog identity allocation frozen' USING ERRCODE = '42501';
      END IF;
    ELSIF NEW.lifecycle = 'frozen' THEN
      IF NEW.binding_hash IS DISTINCT FROM OLD.binding_hash
         OR NEW.binding_version <> OLD.binding_version THEN
        RAISE EXCEPTION 'catalog identity allocation freeze mismatch' USING ERRCODE = '42501';
      END IF;
    ELSIF NEW.lifecycle <> 'reserved' OR NEW.binding_version <> OLD.binding_version + 1 THEN
      RAISE EXCEPTION 'catalog identity allocation transition' USING ERRCODE = '40001';
    END IF;
    NEW.updated_at := statement_timestamp();
  END IF;
  SELECT b.binding_state, b.binding_hash, b.binding_version,
         ((NEW.entity_kind='category' AND b.category_disposition='create_new' AND NEW.allocation_id=b.category_id)
       OR (NEW.entity_kind='product' AND b.product_disposition='create_new' AND NEW.allocation_id=b.product_id)
       OR (NEW.entity_kind='listing' AND b.listing_disposition='create_new' AND NEW.allocation_id=b.listing_id)
       OR (NEW.entity_kind='stock' AND b.stock_disposition='create_new' AND NEW.allocation_id=b.stock_id))
    INTO parent_state, parent_hash, parent_version, parent_references_allocation
    FROM public.catalog_import_identity_binding b
   WHERE b.tenant_id=NEW.tenant_id AND b.store_id=NEW.store_id
     AND b.outlet_id=NEW.outlet_id AND b.import_run_id=NEW.import_run_id
     AND b.decision_id=NEW.decision_id AND b.binding_id=NEW.binding_id;
  IF parent_state IS NULL OR parent_hash IS DISTINCT FROM NEW.binding_hash
     OR parent_version IS DISTINCT FROM NEW.binding_version
     OR NOT parent_references_allocation
     OR (NEW.lifecycle='reserved' AND parent_state <> 'active')
     OR (NEW.lifecycle='frozen' AND parent_state <> 'frozen') THEN
    RAISE EXCEPTION 'catalog identity allocation binding mismatch' USING ERRCODE = '42501';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- Reopen is all-or-nothing: prove the complete frozen accepted set and its
-- exact referenced allocations before setting the marker, then thaw every
-- binding and allocation with post-update count agreement.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.reopen_revoked_catalog_identity_bindings_for_review_v1(
  p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid, p_import_run_id uuid,
  p_expected_run_version bigint, p_decision_id uuid,
  p_expected_decision_version bigint, p_expected_binding_set_hash text,
  p_request_id uuid
) RETURNS TABLE (run_version bigint, reopened_binding_count integer,
  reopened_allocation_count integer)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  configured_tenant_id uuid;
  configured_request_id uuid;
  locked_run record;
  locked_evidence record;
  locked_ledger record;
  decision_version bigint;
  marker text;
  accepted_count integer;
  frozen_binding_count integer;
  expected_allocation_count integer;
  frozen_allocation_count integer;
  updated_bindings integer;
  updated_allocations integer;
  post_binding_count integer;
  post_allocation_count integer;
BEGIN
  PERFORM pg_catalog.set_config('row_security', 'on', true);
  BEGIN
    configured_tenant_id := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
    configured_request_id := NULLIF(current_setting('app.request_id', true), '')::uuid;
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'invalid catalog identity reopen context' USING ERRCODE = '42501';
  END;
  IF NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
     OR current_user IS DISTINCT FROM 'zapna_core_owner'
     OR configured_tenant_id IS DISTINCT FROM p_tenant_id
     OR configured_request_id IS DISTINCT FROM p_request_id
     OR p_expected_binding_set_hash IS NULL
     OR p_expected_binding_set_hash !~ '^sha256:[0-9a-f]{64}$' THEN
    RAISE EXCEPTION 'catalog identity reopen authority required' USING ERRCODE = '42501';
  END IF;
  SELECT * INTO STRICT locked_run FROM public.catalog_import_run
   WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
     AND import_run_id=p_import_run_id FOR UPDATE;
  SELECT e.* INTO STRICT locked_evidence FROM public.catalog_publish_approval_evidence e
   WHERE e.tenant_id=p_tenant_id AND e.store_id=p_store_id AND e.outlet_id=p_outlet_id
     AND e.source_import_run_id=p_import_run_id AND e.state='revoked'
   ORDER BY e.created_at DESC LIMIT 1 FOR UPDATE;
  SELECT l.* INTO STRICT locked_ledger FROM public.catalog_apply_ledger l
   WHERE l.tenant_id=p_tenant_id AND l.store_id=p_store_id AND l.outlet_id=p_outlet_id
     AND l.import_run_id=p_import_run_id AND l.apply_ledger_id=locked_evidence.v2_025_apply_ledger_id
   FOR UPDATE;
  SELECT d.row_version INTO STRICT decision_version FROM public.catalog_import_row_decision d
   WHERE d.tenant_id=p_tenant_id AND d.store_id=p_store_id AND d.outlet_id=p_outlet_id
     AND d.import_run_id=p_import_run_id AND d.decision_id=p_decision_id FOR UPDATE;
  PERFORM 1 FROM public.catalog_import_identity_binding b
   WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id AND b.outlet_id=p_outlet_id
     AND b.import_run_id=p_import_run_id ORDER BY b.binding_id FOR UPDATE;
  PERFORM 1 FROM public.catalog_identity_allocation_registry a
   WHERE a.tenant_id=p_tenant_id AND a.store_id=p_store_id AND a.outlet_id=p_outlet_id
     AND a.import_run_id=p_import_run_id ORDER BY a.entity_kind,a.allocation_id FOR UPDATE;
  SELECT count(*) INTO accepted_count FROM public.catalog_import_row_decision d
   WHERE d.tenant_id=p_tenant_id AND d.store_id=p_store_id AND d.outlet_id=p_outlet_id
     AND d.import_run_id=p_import_run_id AND d.decision IN ('accept','edit_accept');
  SELECT count(*) INTO frozen_binding_count
    FROM public.catalog_import_identity_binding b
    JOIN public.catalog_import_row_decision d ON d.tenant_id=b.tenant_id
     AND d.store_id=b.store_id AND d.outlet_id=b.outlet_id
     AND d.import_run_id=b.import_run_id AND d.decision_id=b.decision_id
   WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id AND b.outlet_id=p_outlet_id
     AND b.import_run_id=p_import_run_id AND b.binding_state='frozen'
     AND d.decision IN ('accept','edit_accept') AND d.row_version=b.decision_version;
  SELECT coalesce(sum(
    (b.category_disposition='create_new')::int +
    (b.product_disposition='create_new')::int +
    (b.listing_disposition='create_new')::int +
    (b.stock_disposition='create_new')::int),0)::int
    INTO expected_allocation_count
    FROM public.catalog_import_identity_binding b
    JOIN public.catalog_import_row_decision d ON d.tenant_id=b.tenant_id
     AND d.store_id=b.store_id AND d.outlet_id=b.outlet_id
     AND d.import_run_id=b.import_run_id AND d.decision_id=b.decision_id
   WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id AND b.outlet_id=p_outlet_id
     AND b.import_run_id=p_import_run_id AND b.binding_state='frozen'
     AND d.decision IN ('accept','edit_accept') AND d.row_version=b.decision_version;
  SELECT count(*) INTO frozen_allocation_count
    FROM public.catalog_identity_allocation_registry a
    JOIN public.catalog_import_identity_binding b ON b.tenant_id=a.tenant_id
     AND b.store_id=a.store_id AND b.outlet_id=a.outlet_id
     AND b.import_run_id=a.import_run_id AND b.binding_id=a.binding_id
    JOIN public.catalog_import_row_decision d ON d.tenant_id=b.tenant_id
     AND d.store_id=b.store_id AND d.outlet_id=b.outlet_id
     AND d.import_run_id=b.import_run_id AND d.decision_id=b.decision_id
   WHERE a.tenant_id=p_tenant_id AND a.store_id=p_store_id AND a.outlet_id=p_outlet_id
     AND a.import_run_id=p_import_run_id AND a.lifecycle='frozen'
     AND a.decision_id=b.decision_id AND a.binding_hash=b.binding_hash
     AND a.binding_version=b.binding_version
     AND b.binding_state='frozen'
     AND d.decision IN ('accept','edit_accept') AND d.row_version=b.decision_version
     AND ((a.entity_kind='category' AND b.category_disposition='create_new' AND a.allocation_id=b.category_id)
       OR (a.entity_kind='product' AND b.product_disposition='create_new' AND a.allocation_id=b.product_id)
       OR (a.entity_kind='listing' AND b.listing_disposition='create_new' AND a.allocation_id=b.listing_id)
       OR (a.entity_kind='stock' AND b.stock_disposition='create_new' AND a.allocation_id=b.stock_id));
  IF locked_run.state IS DISTINCT FROM 'approval_revoked'
     OR locked_run.version IS DISTINCT FROM p_expected_run_version
     OR decision_version IS DISTINCT FROM p_expected_decision_version
     OR locked_run.identity_binding_set_hash IS DISTINCT FROM p_expected_binding_set_hash
     OR locked_evidence.v2_025_identity_binding_set_hash IS DISTINCT FROM p_expected_binding_set_hash
     OR locked_ledger.apply_state IS DISTINCT FROM 'approval_revoked'
     OR locked_ledger.approved_identity_binding_set_hash IS DISTINCT FROM p_expected_binding_set_hash
     OR accepted_count <> frozen_binding_count
     OR expected_allocation_count <> frozen_allocation_count
     OR EXISTS (SELECT 1 FROM public.catalog_publish_ledger r
       WHERE r.tenant_id=p_tenant_id AND r.store_id=p_store_id AND r.outlet_id=p_outlet_id
         AND r.apply_ledger_id=locked_evidence.v2_025_apply_ledger_id) THEN
    RAISE EXCEPTION 'stale catalog identity reopen' USING ERRCODE = '40001';
  END IF;
  marker := public.catalog_identity_rebind_marker_v1(
    p_tenant_id,p_store_id,p_outlet_id,p_import_run_id,p_expected_run_version,p_request_id);
  PERFORM set_config('app.v2_025_rebind_context', marker, true);
  UPDATE public.catalog_import_run SET state='review_in_progress',
    identity_binding_set_hash=NULL, version=version+1
   WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
     AND import_run_id=p_import_run_id AND version=p_expected_run_version;
  UPDATE public.catalog_import_identity_binding SET binding_state='active',
    frozen_at=NULL, binding_version=binding_version+1
   WHERE catalog_import_identity_binding.tenant_id=p_tenant_id
     AND catalog_import_identity_binding.store_id=p_store_id
     AND catalog_import_identity_binding.outlet_id=p_outlet_id
     AND catalog_import_identity_binding.import_run_id=p_import_run_id
     AND catalog_import_identity_binding.binding_state='frozen'
     AND EXISTS (
       SELECT 1 FROM public.catalog_import_row_decision d
       WHERE d.tenant_id=catalog_import_identity_binding.tenant_id
         AND d.store_id=catalog_import_identity_binding.store_id
         AND d.outlet_id=catalog_import_identity_binding.outlet_id
         AND d.import_run_id=catalog_import_identity_binding.import_run_id
         AND d.decision_id=catalog_import_identity_binding.decision_id
         AND d.decision IN ('accept','edit_accept')
         AND d.row_version=catalog_import_identity_binding.decision_version);
  GET DIAGNOSTICS updated_bindings = ROW_COUNT;
  UPDATE public.catalog_identity_allocation_registry a SET lifecycle='reserved',
    binding_version=a.binding_version+1
   WHERE a.tenant_id=p_tenant_id AND a.store_id=p_store_id AND a.outlet_id=p_outlet_id
     AND a.import_run_id=p_import_run_id AND a.lifecycle='frozen'
     AND EXISTS (
       SELECT 1
       FROM public.catalog_import_identity_binding b
       JOIN public.catalog_import_row_decision d ON d.tenant_id=b.tenant_id
        AND d.store_id=b.store_id AND d.outlet_id=b.outlet_id
        AND d.import_run_id=b.import_run_id AND d.decision_id=b.decision_id
       WHERE b.tenant_id=a.tenant_id AND b.store_id=a.store_id
         AND b.outlet_id=a.outlet_id AND b.import_run_id=a.import_run_id
         AND b.binding_id=a.binding_id AND b.binding_state='active'
         AND d.decision IN ('accept','edit_accept') AND d.row_version=b.decision_version
         AND a.decision_id=b.decision_id AND a.binding_hash=b.binding_hash
         AND a.binding_version+1=b.binding_version
         AND ((a.entity_kind='category' AND b.category_disposition='create_new' AND a.allocation_id=b.category_id)
           OR (a.entity_kind='product' AND b.product_disposition='create_new' AND a.allocation_id=b.product_id)
           OR (a.entity_kind='listing' AND b.listing_disposition='create_new' AND a.allocation_id=b.listing_id)
           OR (a.entity_kind='stock' AND b.stock_disposition='create_new' AND a.allocation_id=b.stock_id)));
  GET DIAGNOSTICS updated_allocations = ROW_COUNT;
  SELECT count(*) INTO post_binding_count
    FROM public.catalog_import_identity_binding b
    JOIN public.catalog_import_row_decision d ON d.tenant_id=b.tenant_id
     AND d.store_id=b.store_id AND d.outlet_id=b.outlet_id
     AND d.import_run_id=b.import_run_id AND d.decision_id=b.decision_id
   WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id AND b.outlet_id=p_outlet_id
     AND b.import_run_id=p_import_run_id AND b.binding_state='active'
     AND d.decision IN ('accept','edit_accept') AND d.row_version=b.decision_version;
  SELECT count(*) INTO post_allocation_count
    FROM public.catalog_identity_allocation_registry a
    JOIN public.catalog_import_identity_binding b ON b.tenant_id=a.tenant_id
     AND b.store_id=a.store_id AND b.outlet_id=a.outlet_id
     AND b.import_run_id=a.import_run_id AND b.binding_id=a.binding_id
    JOIN public.catalog_import_row_decision d ON d.tenant_id=b.tenant_id
     AND d.store_id=b.store_id AND d.outlet_id=b.outlet_id
     AND d.import_run_id=b.import_run_id AND d.decision_id=b.decision_id
   WHERE a.tenant_id=p_tenant_id AND a.store_id=p_store_id AND a.outlet_id=p_outlet_id
     AND a.import_run_id=p_import_run_id AND a.lifecycle='reserved'
     AND b.binding_state='active'
     AND d.decision IN ('accept','edit_accept') AND d.row_version=b.decision_version
     AND a.decision_id=b.decision_id AND a.binding_hash=b.binding_hash
     AND a.binding_version=b.binding_version
     AND ((a.entity_kind='category' AND b.category_disposition='create_new' AND a.allocation_id=b.category_id)
       OR (a.entity_kind='product' AND b.product_disposition='create_new' AND a.allocation_id=b.product_id)
       OR (a.entity_kind='listing' AND b.listing_disposition='create_new' AND a.allocation_id=b.listing_id)
       OR (a.entity_kind='stock' AND b.stock_disposition='create_new' AND a.allocation_id=b.stock_id));
  IF updated_bindings <> accepted_count OR post_binding_count <> accepted_count
     OR updated_allocations <> expected_allocation_count
     OR post_allocation_count <> expected_allocation_count THEN
    RAISE EXCEPTION 'catalog identity reopen count mismatch' USING ERRCODE = '40001';
  END IF;
  PERFORM set_config('app.v2_025_rebind_context', '', true);
  RETURN QUERY SELECT p_expected_run_version + 1, updated_bindings, updated_allocations;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- Forward-only lifecycle/security repair.
