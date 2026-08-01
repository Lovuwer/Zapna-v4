-- +goose Up

ALTER TABLE public.catalog_import_row_decision
  ADD COLUMN IF NOT EXISTS approved_row_hash text;
ALTER TABLE public.catalog_import_row_decision
  DROP CONSTRAINT IF EXISTS catalog_import_row_decision_approved_row_hash_check;
ALTER TABLE public.catalog_import_row_decision
  ADD CONSTRAINT catalog_import_row_decision_approved_row_hash_check
  CHECK (
    approved_row_hash IS NULL
    OR approved_row_hash ~ '^sha256:[0-9a-f]{64}$'
  );

-- Legacy accepted decisions predate the durable approved-row hash. The typed
-- bind command may seal NULL exactly once without manufacturing a new decision
-- version; the invoker trigger requires an owner-only, coordinate-bound marker.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_identity_approved_hash_seal_marker_v1(
  p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,p_import_run_id uuid,
  p_decision_id uuid,p_row_version bigint,p_approved_row_hash text
) RETURNS text
LANGUAGE sql IMMUTABLE STRICT SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
  SELECT concat(
    length(p_tenant_id::text),':',p_tenant_id::text,
    length(p_store_id::text),':',p_store_id::text,
    length(p_outlet_id::text),':',p_outlet_id::text,
    length(p_import_run_id::text),':',p_import_run_id::text,
    length(p_decision_id::text),':',p_decision_id::text,
    length(p_row_version::text),':',p_row_version::text,
    length(p_approved_row_hash),':',p_approved_row_hash)
$$;
-- +goose StatementEnd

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
  expected_seal_marker text;
BEGIN
  target_tenant_id:=CASE WHEN TG_OP='DELETE' THEN OLD.tenant_id ELSE NEW.tenant_id END;
  target_store_id:=CASE WHEN TG_OP='DELETE' THEN OLD.store_id ELSE NEW.store_id END;
  target_outlet_id:=CASE WHEN TG_OP='DELETE' THEN OLD.outlet_id ELSE NEW.outlet_id END;
  target_import_run_id:=CASE WHEN TG_OP='DELETE' THEN OLD.import_run_id ELSE NEW.import_run_id END;
  SELECT run.state INTO parent_state FROM public.catalog_import_run run
  WHERE run.tenant_id=target_tenant_id AND run.store_id=target_store_id
    AND run.outlet_id=target_outlet_id AND run.import_run_id=target_import_run_id
  FOR UPDATE;
  IF parent_state IS NULL OR parent_state NOT IN ('preview_ready','review_in_progress') THEN
    RAISE EXCEPTION 'catalog_import_decision_run_not_reviewable';
  END IF;
  IF EXISTS (
    SELECT 1 FROM public.catalog_publish_approval_evidence evidence
    WHERE evidence.tenant_id=target_tenant_id AND evidence.store_id=target_store_id
      AND evidence.outlet_id=target_outlet_id
      AND evidence.source_import_run_id=target_import_run_id
      AND evidence.state='approved'
  ) THEN
    RAISE EXCEPTION 'catalog_import_decision_approval_active';
  END IF;
  IF TG_OP='DELETE' THEN
    RETURN OLD;
  END IF;
  IF TG_OP='INSERT' THEN
    IF NEW.row_version<>1 THEN
      RAISE EXCEPTION 'catalog_import_decision_initial_version_invalid';
    END IF;
  ELSE
    IF OLD.approved_row_hash IS NULL
       AND NEW.approved_row_hash ~ '^sha256:[0-9a-f]{64}$'
       AND NEW.row_version=OLD.row_version
       AND (to_jsonb(NEW)-ARRAY['approved_row_hash','updated_at'])
           IS NOT DISTINCT FROM
           (to_jsonb(OLD)-ARRAY['approved_row_hash','updated_at']) THEN
      expected_seal_marker:=public.catalog_identity_approved_hash_seal_marker_v1(
        OLD.tenant_id,OLD.store_id,OLD.outlet_id,OLD.import_run_id,
        OLD.decision_id,OLD.row_version,NEW.approved_row_hash);
      IF current_user IS DISTINCT FROM 'zapna_core_owner'
         OR current_setting('app.v2_025_approved_hash_seal',true)
            IS DISTINCT FROM expected_seal_marker THEN
        RAISE EXCEPTION 'catalog_import_decision_approved_hash_seal_forbidden'
          USING ERRCODE='42501';
      END IF;
      NEW.updated_at:=statement_timestamp();
      RETURN NEW;
    END IF;
    IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
       OR NEW.store_id IS DISTINCT FROM OLD.store_id
       OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
       OR NEW.import_run_id IS DISTINCT FROM OLD.import_run_id
       OR NEW.parse_run_id IS DISTINCT FROM OLD.parse_run_id
       OR NEW.decision_id IS DISTINCT FROM OLD.decision_id
       OR NEW.staged_row_id IS DISTINCT FROM OLD.staged_row_id
       OR NEW.created_at IS DISTINCT FROM OLD.created_at
       OR NEW.row_version<>OLD.row_version+1 THEN
      RAISE EXCEPTION 'catalog_import_decision_immutable_or_stale';
    END IF;
  END IF;
  NEW.updated_at:=statement_timestamp();
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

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
  parent_decision_version bigint;
  decision_state text;
  decision_version bigint;
  parent_references_allocation boolean;
  expected_marker text;
BEGIN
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
      SELECT b.binding_state,b.binding_hash,b.binding_version,b.decision_version,
             d.decision,d.row_version,
             ((OLD.entity_kind='category' AND b.category_disposition='create_new' AND OLD.allocation_id=b.category_id)
           OR (OLD.entity_kind='product' AND b.product_disposition='create_new' AND OLD.allocation_id=b.product_id)
           OR (OLD.entity_kind='listing' AND b.listing_disposition='create_new' AND OLD.allocation_id=b.listing_id)
           OR (OLD.entity_kind='stock' AND b.stock_disposition='create_new' AND OLD.allocation_id=b.stock_id))
        INTO parent_state,parent_hash,parent_version,parent_decision_version,
             decision_state,decision_version,parent_references_allocation
        FROM public.catalog_import_identity_binding b
        JOIN public.catalog_import_row_decision d
          ON d.tenant_id=b.tenant_id AND d.store_id=b.store_id
         AND d.outlet_id=b.outlet_id AND d.import_run_id=b.import_run_id
         AND d.decision_id=b.decision_id
       WHERE b.tenant_id=OLD.tenant_id AND b.store_id=OLD.store_id
         AND b.outlet_id=OLD.outlet_id AND b.import_run_id=OLD.import_run_id
         AND b.decision_id=OLD.decision_id AND b.binding_id=OLD.binding_id
       FOR UPDATE OF b,d;
      IF NEW.binding_hash IS DISTINCT FROM OLD.binding_hash
         OR NEW.binding_version IS DISTINCT FROM OLD.binding_version
         OR parent_state <> 'active'
         OR (
           decision_state IN ('accept','edit_accept')
           AND decision_version IS NOT DISTINCT FROM parent_decision_version
           AND parent_references_allocation
         ) THEN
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

-- Runtime identity mutations cross an owner-controlled function boundary.
-- The attempt UUID is supplied from V2-004 Begin and is checked together with
-- the tenant, actor, and exact mutation scope. Runtime never receives direct
-- INSERT or UPDATE privileges on either identity table.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_identity_attempt_authorized_v1(
  p_scope text, p_tenant_id uuid, p_attempt_id uuid
) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
  SELECT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
    AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = p_tenant_id
    AND p_scope IN ('catalog_import.decision','catalog_import.identity_binding')
    AND p_attempt_id IS NOT NULL
    AND NULLIF(current_setting('app.actor_id', true), '') IS NOT NULL
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.lock_catalog_identity_binding_for_decision_v1(
  p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,p_import_run_id uuid,p_decision_id uuid
) RETURNS SETOF public.catalog_import_identity_binding
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NOT pg_has_role(session_user,'zapna_core_runtime','MEMBER')
     OR NULLIF(current_setting('app.tenant_id',true),'')::uuid IS DISTINCT FROM p_tenant_id THEN
    RAISE EXCEPTION 'catalog identity read authority required' USING ERRCODE='42501';
  END IF;
  RETURN QUERY SELECT b.* FROM public.catalog_import_identity_binding b
  WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id AND b.outlet_id=p_outlet_id
    AND b.import_run_id=p_import_run_id AND b.decision_id=p_decision_id
  FOR UPDATE;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.lock_catalog_identity_allocations_v1(
  p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,p_binding_id uuid
) RETURNS SETOF public.catalog_identity_allocation_registry
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NOT pg_has_role(session_user,'zapna_core_runtime','MEMBER')
     OR NULLIF(current_setting('app.tenant_id',true),'')::uuid IS DISTINCT FROM p_tenant_id THEN
    RAISE EXCEPTION 'catalog identity read authority required' USING ERRCODE='42501';
  END IF;
  RETURN QUERY SELECT a.* FROM public.catalog_identity_allocation_registry a
  WHERE a.tenant_id=p_tenant_id AND a.store_id=p_store_id AND a.outlet_id=p_outlet_id
    AND a.binding_id=p_binding_id
  ORDER BY a.entity_kind,a.allocation_id
  FOR UPDATE;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.lock_catalog_identity_binding_set_v1(
  p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,p_import_run_id uuid,p_states text[]
) RETURNS SETOF public.catalog_import_identity_binding
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NOT pg_has_role(session_user,'zapna_core_runtime','MEMBER')
     OR NULLIF(current_setting('app.tenant_id',true),'')::uuid IS DISTINCT FROM p_tenant_id
     OR p_states IS NULL OR p_states <@ ARRAY['active','frozen']::text[] IS NOT TRUE THEN
    RAISE EXCEPTION 'catalog identity read authority required' USING ERRCODE='42501';
  END IF;
  RETURN QUERY SELECT b.* FROM public.catalog_import_identity_binding b
  WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id AND b.outlet_id=p_outlet_id
    AND b.import_run_id=p_import_run_id AND b.binding_state=ANY(p_states)
  ORDER BY b.staged_row_id,b.decision_id,b.binding_id
  FOR UPDATE;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.lock_catalog_identity_binding_set_for_approval_v1(
  p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,p_import_run_id uuid
) RETURNS SETOF public.catalog_import_identity_binding
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NOT pg_has_role(session_user,'zapna_core_runtime','MEMBER')
     OR NULLIF(current_setting('app.tenant_id',true),'')::uuid IS DISTINCT FROM p_tenant_id THEN
    RAISE EXCEPTION 'catalog identity read authority required' USING ERRCODE='42501';
  END IF;
  RETURN QUERY SELECT b.* FROM public.catalog_import_identity_binding b
  WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id AND b.outlet_id=p_outlet_id
    AND b.import_run_id=p_import_run_id AND b.binding_state='active'
  ORDER BY b.binding_id
  FOR UPDATE;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.mutate_catalog_identity_binding_v1(
  p_attempt_id uuid, p_binding jsonb
) RETURNS SETOF public.catalog_import_identity_binding
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  v public.catalog_import_identity_binding;
BEGIN
  v := jsonb_populate_record(NULL::public.catalog_import_identity_binding, p_binding);
  IF NOT public.catalog_identity_attempt_authorized_v1(
       'catalog_import.identity_binding', v.tenant_id, p_attempt_id) THEN
    RAISE EXCEPTION 'catalog identity mutation authority required' USING ERRCODE='42501';
  END IF;
  PERFORM 1
  FROM public.catalog_import_run r
  JOIN public.catalog_import_row_decision d
    ON d.tenant_id=r.tenant_id AND d.store_id=r.store_id
   AND d.outlet_id=r.outlet_id AND d.import_run_id=r.import_run_id
  WHERE r.tenant_id=v.tenant_id AND r.store_id=v.store_id
    AND r.outlet_id=v.outlet_id AND r.import_run_id=v.import_run_id
    AND d.decision_id=v.decision_id
  FOR UPDATE OF r,d;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'catalog identity binding decision boundary' USING ERRCODE='42501';
  END IF;
  RETURN QUERY
  INSERT INTO public.catalog_import_identity_binding (
    tenant_id,store_id,outlet_id,import_run_id,parse_run_id,decision_id,
    staged_row_id,binding_id,decision_version,approved_row_hash,
    category_disposition,product_disposition,listing_disposition,stock_disposition,
    category_id,product_id,listing_id,stock_id,
    category_expected_state_hash,product_expected_state_hash,
    listing_expected_state_hash,stock_expected_state_hash,
    category_expected_version,product_expected_version,
    listing_expected_version,stock_expected_version,
    category_rename_intent,product_rename_intent,
    category_approved_name,product_approved_name,
    listing_product_id,listing_category_id,stock_listing_id,
    resolver_version,binding_hash,binding_version,binding_state,frozen_at
  ) VALUES (
    v.tenant_id,v.store_id,v.outlet_id,v.import_run_id,v.parse_run_id,v.decision_id,
    v.staged_row_id,v.binding_id,v.decision_version,v.approved_row_hash,
    v.category_disposition,v.product_disposition,v.listing_disposition,v.stock_disposition,
    v.category_id,v.product_id,v.listing_id,v.stock_id,
    v.category_expected_state_hash,v.product_expected_state_hash,
    v.listing_expected_state_hash,v.stock_expected_state_hash,
    v.category_expected_version,v.product_expected_version,
    v.listing_expected_version,v.stock_expected_version,
    v.category_rename_intent,v.product_rename_intent,
    v.category_approved_name,v.product_approved_name,
    v.listing_product_id,v.listing_category_id,v.stock_listing_id,
    v.resolver_version,v.binding_hash,v.binding_version,v.binding_state,v.frozen_at
  )
  ON CONFLICT (tenant_id,store_id,outlet_id,import_run_id,decision_id) DO UPDATE
  SET parse_run_id=EXCLUDED.parse_run_id,
      staged_row_id=EXCLUDED.staged_row_id,
      decision_version=EXCLUDED.decision_version,
      approved_row_hash=EXCLUDED.approved_row_hash,
      category_disposition=EXCLUDED.category_disposition,
      product_disposition=EXCLUDED.product_disposition,
      listing_disposition=EXCLUDED.listing_disposition,
      stock_disposition=EXCLUDED.stock_disposition,
      category_id=EXCLUDED.category_id, product_id=EXCLUDED.product_id,
      listing_id=EXCLUDED.listing_id, stock_id=EXCLUDED.stock_id,
      category_expected_state_hash=EXCLUDED.category_expected_state_hash,
      product_expected_state_hash=EXCLUDED.product_expected_state_hash,
      listing_expected_state_hash=EXCLUDED.listing_expected_state_hash,
      stock_expected_state_hash=EXCLUDED.stock_expected_state_hash,
      category_expected_version=EXCLUDED.category_expected_version,
      product_expected_version=EXCLUDED.product_expected_version,
      listing_expected_version=EXCLUDED.listing_expected_version,
      stock_expected_version=EXCLUDED.stock_expected_version,
      category_rename_intent=EXCLUDED.category_rename_intent,
      product_rename_intent=EXCLUDED.product_rename_intent,
      category_approved_name=EXCLUDED.category_approved_name,
      product_approved_name=EXCLUDED.product_approved_name,
      listing_product_id=EXCLUDED.listing_product_id,
      listing_category_id=EXCLUDED.listing_category_id,
      stock_listing_id=EXCLUDED.stock_listing_id,
      resolver_version=EXCLUDED.resolver_version,
      binding_hash=EXCLUDED.binding_hash,
      binding_version=public.catalog_import_identity_binding.binding_version+1,
      binding_state='active',frozen_at=NULL,updated_at=statement_timestamp()
  RETURNING public.catalog_import_identity_binding.*;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.reserve_catalog_identity_allocation_v1(
  p_attempt_id uuid,p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,
  p_allocation_id uuid,p_entity_kind text,p_import_run_id uuid,p_decision_id uuid,
  p_binding_id uuid,p_binding_hash text,p_binding_version bigint
) RETURNS SETOF uuid
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NOT public.catalog_identity_attempt_authorized_v1(
       'catalog_import.identity_binding',p_tenant_id,p_attempt_id) THEN
    RAISE EXCEPTION 'catalog identity mutation authority required' USING ERRCODE='42501';
  END IF;
  PERFORM 1 FROM public.catalog_import_identity_binding b
   WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id
     AND b.outlet_id=p_outlet_id AND b.import_run_id=p_import_run_id
     AND b.decision_id=p_decision_id AND b.binding_id=p_binding_id
     AND b.binding_hash=p_binding_hash AND b.binding_version=p_binding_version
     AND b.binding_state='active'
     AND p_entity_kind IN ('category','product','listing','stock')
     AND CASE p_entity_kind
       WHEN 'category' THEN b.category_disposition='create_new' AND b.category_id=p_allocation_id
       WHEN 'product' THEN b.product_disposition='create_new' AND b.product_id=p_allocation_id
       WHEN 'listing' THEN b.listing_disposition='create_new' AND b.listing_id=p_allocation_id
       WHEN 'stock' THEN b.stock_disposition='create_new' AND b.stock_id=p_allocation_id
       ELSE false
     END
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'catalog identity allocation binding mismatch' USING ERRCODE='42501';
  END IF;
  RETURN QUERY INSERT INTO public.catalog_identity_allocation_registry (
    tenant_id,store_id,outlet_id,allocation_id,entity_kind,import_run_id,
    decision_id,binding_id,binding_hash,binding_version,lifecycle
  ) VALUES (
    p_tenant_id,p_store_id,p_outlet_id,p_allocation_id,p_entity_kind,p_import_run_id,
    p_decision_id,p_binding_id,p_binding_hash,p_binding_version,'reserved'
  ) ON CONFLICT (tenant_id,store_id,outlet_id,allocation_id) DO NOTHING
  RETURNING allocation_id;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.dormant_catalog_identity_allocation_v1(
  p_attempt_id uuid,p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,
  p_allocation_id uuid,p_entity_kind text,p_import_run_id uuid,p_decision_id uuid,
  p_binding_id uuid,p_binding_hash text,p_binding_version bigint
) RETURNS bigint
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE n bigint;
DECLARE decision_state text;
DECLARE decision_version bigint;
DECLARE binding_decision_version bigint;
DECLARE binding_state text;
DECLARE binding_references_allocation boolean;
BEGIN
  IF NOT public.catalog_identity_attempt_authorized_v1(
       'catalog_import.decision',p_tenant_id,p_attempt_id) THEN
    RAISE EXCEPTION 'catalog identity mutation authority required' USING ERRCODE='42501';
  END IF;
  SELECT d.decision,d.row_version,b.decision_version,b.binding_state,
         ((p_entity_kind='category' AND b.category_disposition='create_new' AND p_allocation_id=b.category_id)
       OR (p_entity_kind='product' AND b.product_disposition='create_new' AND p_allocation_id=b.product_id)
       OR (p_entity_kind='listing' AND b.listing_disposition='create_new' AND p_allocation_id=b.listing_id)
       OR (p_entity_kind='stock' AND b.stock_disposition='create_new' AND p_allocation_id=b.stock_id))
    INTO decision_state,decision_version,binding_decision_version,binding_state,
         binding_references_allocation
  FROM public.catalog_import_identity_binding b
  JOIN public.catalog_import_row_decision d
    ON d.tenant_id=b.tenant_id AND d.store_id=b.store_id
   AND d.outlet_id=b.outlet_id AND d.import_run_id=b.import_run_id
   AND d.decision_id=b.decision_id
  WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id
    AND b.outlet_id=p_outlet_id AND b.import_run_id=p_import_run_id
    AND b.decision_id=p_decision_id AND b.binding_id=p_binding_id
  FOR UPDATE OF b,d;
  IF NOT FOUND OR binding_state<>'active' OR (
    decision_state IN ('accept','edit_accept')
    AND decision_version IS NOT DISTINCT FROM binding_decision_version
    AND binding_references_allocation
  ) THEN
    RAISE EXCEPTION 'catalog identity allocation remains accepted' USING ERRCODE='42501';
  END IF;
  UPDATE public.catalog_identity_allocation_registry SET
    lifecycle='dormant',updated_at=statement_timestamp()
  WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
    AND allocation_id=p_allocation_id AND entity_kind=p_entity_kind
    AND import_run_id=p_import_run_id AND decision_id=p_decision_id
    AND binding_id=p_binding_id AND binding_hash=p_binding_hash
    AND binding_version=p_binding_version AND lifecycle='reserved';
  GET DIAGNOSTICS n=ROW_COUNT;
  RETURN n;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.reactivate_catalog_identity_allocation_v1(
  p_attempt_id uuid,p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,
  p_allocation_id uuid,p_entity_kind text,p_import_run_id uuid,p_decision_id uuid,
  p_binding_id uuid,p_binding_hash text,p_binding_version bigint,
  p_previous_binding_version bigint
) RETURNS bigint
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE n bigint;
BEGIN
  IF NOT public.catalog_identity_attempt_authorized_v1(
       'catalog_import.identity_binding',p_tenant_id,p_attempt_id) THEN
    RAISE EXCEPTION 'catalog identity mutation authority required' USING ERRCODE='42501';
  END IF;
  PERFORM 1 FROM public.catalog_import_identity_binding b
   WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id
     AND b.outlet_id=p_outlet_id AND b.import_run_id=p_import_run_id
     AND b.decision_id=p_decision_id AND b.binding_id=p_binding_id
     AND b.binding_hash=p_binding_hash AND b.binding_version=p_binding_version
     AND b.binding_state='active'
     AND CASE p_entity_kind
       WHEN 'category' THEN b.category_disposition='create_new' AND b.category_id=p_allocation_id
       WHEN 'product' THEN b.product_disposition='create_new' AND b.product_id=p_allocation_id
       WHEN 'listing' THEN b.listing_disposition='create_new' AND b.listing_id=p_allocation_id
       WHEN 'stock' THEN b.stock_disposition='create_new' AND b.stock_id=p_allocation_id
       ELSE false
     END
   FOR UPDATE;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'catalog identity allocation binding mismatch' USING ERRCODE='42501';
  END IF;
  UPDATE public.catalog_identity_allocation_registry SET
    lifecycle='reserved',binding_hash=p_binding_hash,
    binding_version=p_binding_version,updated_at=statement_timestamp()
  WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
    AND allocation_id=p_allocation_id AND entity_kind=p_entity_kind
    AND import_run_id=p_import_run_id AND decision_id=p_decision_id
    AND binding_id=p_binding_id AND binding_version=p_previous_binding_version
    AND lifecycle='dormant';
  GET DIAGNOSTICS n=ROW_COUNT;
  RETURN n;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.deactivate_catalog_identity_binding_v1(
  p_attempt_id uuid,p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,
  p_import_run_id uuid,p_decision_id uuid,p_binding_version bigint
) RETURNS bigint
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE n bigint;
BEGIN
  IF NOT public.catalog_identity_attempt_authorized_v1(
       'catalog_import.decision',p_tenant_id,p_attempt_id) THEN
    RAISE EXCEPTION 'catalog identity mutation authority required' USING ERRCODE='42501';
  END IF;
  UPDATE public.catalog_import_identity_binding SET
    binding_state='inactive',frozen_at=NULL,binding_version=binding_version+1,
    updated_at=statement_timestamp()
  WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
    AND import_run_id=p_import_run_id AND decision_id=p_decision_id
    AND binding_state='active' AND binding_version=p_binding_version;
  GET DIAGNOSTICS n=ROW_COUNT;
  RETURN n;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.refresh_catalog_identity_allocations_v1(
  p_attempt_id uuid,p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,
  p_binding_id uuid,p_binding_hash text,p_binding_version bigint
) RETURNS bigint
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE n bigint;
DECLARE run_id uuid;
BEGIN
  SELECT b.import_run_id INTO run_id
  FROM public.catalog_import_identity_binding b
  WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id
    AND b.outlet_id=p_outlet_id AND b.binding_id=p_binding_id
    AND b.binding_hash=p_binding_hash AND b.binding_version=p_binding_version
    AND b.binding_state='active'
  FOR UPDATE;
  IF run_id IS NULL OR NOT public.catalog_identity_attempt_authorized_v1(
       'catalog_import.identity_binding',p_tenant_id,p_attempt_id) THEN
    RAISE EXCEPTION 'catalog identity mutation authority required' USING ERRCODE='42501';
  END IF;
  UPDATE public.catalog_identity_allocation_registry SET
    binding_hash=p_binding_hash,binding_version=p_binding_version,
    updated_at=statement_timestamp()
  WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
    AND binding_id=p_binding_id AND lifecycle='reserved'
    AND binding_version=p_binding_version-1;
  GET DIAGNOSTICS n=ROW_COUNT;
  RETURN n;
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

-- Exact byte-length-prefixed hash primitive shared by the typed bind command.
-- Its input array begins with the domain and then follows Go's canonical field
-- order. Runtime cannot execute this private parity primitive.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_identity_binding_hash_v1(p_fields text[])
RETURNS text
LANGUAGE sql IMMUTABLE STRICT SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
  SELECT 'sha256:' || encode(
    sha256(convert_to(string_agg(octet_length(value)::text || ':' || value, '' ORDER BY ordinal), 'UTF8')),
    'hex')
  FROM unnest(p_fields) WITH ORDINALITY AS input(value,ordinal)
$$;
-- +goose StatementEnd

-- Typed public bind command. It locks and proves the exact accepted decision,
-- canonical field vocabulary and expected prior binding before the private
-- JSON row constructor can execute.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.bind_catalog_identity_v1(
  p_attempt_id uuid,p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,
  p_import_run_id uuid,p_parse_run_id uuid,p_decision_id uuid,p_staged_row_id uuid,
  p_binding_id uuid,p_decision_version bigint,p_approved_row_hash text,
  p_category_disposition text,p_product_disposition text,p_listing_disposition text,p_stock_disposition text,
  p_category_id uuid,p_product_id uuid,p_listing_id uuid,p_stock_id uuid,
  p_category_expected_state_hash text,p_product_expected_state_hash text,
  p_listing_expected_state_hash text,p_stock_expected_state_hash text,
  p_category_expected_version bigint,p_product_expected_version bigint,
  p_listing_expected_version bigint,p_stock_expected_version bigint,
  p_category_rename_intent text,p_product_rename_intent text,
  p_category_approved_name text,p_product_approved_name text,
  p_listing_product_id uuid,p_listing_category_id uuid,p_stock_listing_id uuid,
  p_resolver_version text,p_binding_hash text,p_binding_version bigint,
  p_binding_state text,p_frozen_at timestamptz
) RETURNS SETOF public.catalog_import_identity_binding
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  locked record;
  prior public.catalog_import_identity_binding;
  canonical_hash text;
  seal_marker text;
  sealed_count bigint;
BEGIN
  IF NOT public.catalog_identity_attempt_authorized_v1(
       'catalog_import.identity_binding',p_tenant_id,p_attempt_id) THEN
    RAISE EXCEPTION 'catalog identity mutation authority required' USING ERRCODE='42501';
  END IF;
  SELECT r.state AS run_state,r.parse_run_id,d.decision,d.staged_row_id,
         d.row_version,d.approved_row_hash AS row_hash
    INTO locked
  FROM public.catalog_import_run r
  JOIN public.catalog_import_row_decision d
    ON d.tenant_id=r.tenant_id AND d.store_id=r.store_id
   AND d.outlet_id=r.outlet_id AND d.import_run_id=r.import_run_id
  WHERE r.tenant_id=p_tenant_id AND r.store_id=p_store_id
    AND r.outlet_id=p_outlet_id AND r.import_run_id=p_import_run_id
    AND d.decision_id=p_decision_id
  FOR UPDATE OF r,d;
  IF NOT FOUND THEN
    RAISE EXCEPTION 'catalog identity decision target missing' USING ERRCODE='42501';
  END IF;
  IF locked.run_state NOT IN ('preview_ready','review_in_progress')
     OR locked.parse_run_id IS DISTINCT FROM p_parse_run_id THEN
    RAISE EXCEPTION 'catalog identity run boundary mismatch' USING ERRCODE='42501';
  END IF;
  IF locked.decision NOT IN ('accept','edit_accept') THEN
    RAISE EXCEPTION 'catalog identity decision state mismatch' USING ERRCODE='42501';
  END IF;
  IF locked.staged_row_id IS DISTINCT FROM p_staged_row_id THEN
    RAISE EXCEPTION 'catalog identity staged row mismatch' USING ERRCODE='42501';
  END IF;
  IF locked.row_version IS DISTINCT FROM p_decision_version THEN
    RAISE EXCEPTION 'catalog identity decision version mismatch' USING ERRCODE='42501';
  END IF;
  IF locked.row_hash IS NOT NULL
     AND locked.row_hash IS DISTINCT FROM p_approved_row_hash THEN
    RAISE EXCEPTION 'catalog identity approved row hash mismatch' USING ERRCODE='42501';
  END IF;
  IF p_binding_state IS DISTINCT FROM 'active' OR p_frozen_at IS NOT NULL
     OR p_binding_id IS NULL OR p_decision_version < 1 OR p_binding_version < 1
     OR p_approved_row_hash !~ '^sha256:[0-9a-f]{64}$'
     OR p_resolver_version IS NULL OR p_resolver_version='' OR p_resolver_version<>btrim(p_resolver_version)
     OR p_binding_hash !~ '^sha256:[0-9a-f]{64}$'
     OR p_category_expected_state_hash !~ '^sha256:[0-9a-f]{64}$'
     OR p_product_expected_state_hash !~ '^sha256:[0-9a-f]{64}$'
     OR p_listing_expected_state_hash !~ '^sha256:[0-9a-f]{64}$'
     OR p_stock_expected_state_hash !~ '^sha256:[0-9a-f]{64}$'
     OR p_category_id IS NULL OR p_product_id IS NULL
     OR p_listing_id IS NULL OR p_stock_id IS NULL
     OR p_listing_product_id IS DISTINCT FROM p_product_id
     OR p_listing_category_id IS DISTINCT FROM p_category_id
     OR p_stock_listing_id IS DISTINCT FROM p_listing_id
     OR p_category_id IN (p_product_id,p_listing_id,p_stock_id)
     OR p_product_id IN (p_listing_id,p_stock_id)
     OR p_listing_id=p_stock_id THEN
    RAISE EXCEPTION 'catalog identity canonical shape mismatch' USING ERRCODE='23514';
  END IF;
  IF NOT (
    (p_category_disposition='create_new'
      AND substring(p_category_id::text,15,1)='4'
      AND p_category_expected_version=0
      AND p_category_rename_intent='not_applicable'
      AND p_category_approved_name IS NULL)
    OR
    (p_category_disposition='existing'
      AND p_category_expected_version=0
      AND p_category_rename_intent IN ('preserve','rename_to_approved_display')
      AND p_category_approved_name IS NOT NULL
      AND p_category_approved_name=btrim(p_category_approved_name)
      AND p_category_approved_name<>'')
  ) OR NOT (
    (p_product_disposition='create_new'
      AND substring(p_product_id::text,15,1)='4'
      AND p_product_expected_version=0
      AND p_product_rename_intent='not_applicable'
      AND p_product_approved_name IS NULL)
    OR
    (p_product_disposition='existing'
      AND p_product_expected_version=0
      AND p_product_rename_intent IN ('preserve','rename_to_approved_display')
      AND p_product_approved_name IS NOT NULL
      AND p_product_approved_name=btrim(p_product_approved_name)
      AND p_product_approved_name<>'')
  ) OR NOT (
    (p_listing_disposition='create_new'
      AND substring(p_listing_id::text,15,1)='4'
      AND p_listing_expected_version=0)
    OR (p_listing_disposition='existing' AND p_listing_expected_version>0)
  ) OR NOT (
    (p_stock_disposition='create_new'
      AND substring(p_stock_id::text,15,1)='4'
      AND p_stock_expected_version=0)
    OR (p_stock_disposition='existing' AND p_stock_expected_version>0)
  ) THEN
    RAISE EXCEPTION 'catalog identity disposition shape mismatch' USING ERRCODE='23514';
  END IF;
  canonical_hash := public.catalog_identity_binding_hash_v1(ARRAY[
    'zapna.catalog-import.identity-binding.v1',
    p_tenant_id::text,p_store_id::text,p_outlet_id::text,
    p_import_run_id::text,p_decision_id::text,p_staged_row_id::text,
    p_decision_version::text,p_approved_row_hash,
    p_category_disposition,p_category_id::text,p_category_expected_state_hash,
    p_category_expected_version::text,p_category_rename_intent,
    coalesce(p_category_approved_name,''),'','','',
    p_product_disposition,p_product_id::text,p_product_expected_state_hash,
    p_product_expected_version::text,p_product_rename_intent,
    coalesce(p_product_approved_name,''),'','','',
    p_listing_disposition,p_listing_id::text,p_listing_expected_state_hash,
    p_listing_expected_version::text,'not_applicable','',
    p_listing_product_id::text,p_listing_category_id::text,'',
    p_stock_disposition,p_stock_id::text,p_stock_expected_state_hash,
    p_stock_expected_version::text,'not_applicable','','','',
    p_stock_listing_id::text,p_resolver_version
  ]);
  IF canonical_hash IS DISTINCT FROM p_binding_hash THEN
    RAISE EXCEPTION 'catalog identity binding hash mismatch' USING ERRCODE='23514';
  END IF;
  SELECT b.* INTO prior FROM public.catalog_import_identity_binding b
  WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id
    AND b.outlet_id=p_outlet_id AND b.import_run_id=p_import_run_id
    AND b.decision_id=p_decision_id
  FOR UPDATE;
  IF FOUND THEN
    IF prior.binding_id IS DISTINCT FROM p_binding_id
       OR prior.parse_run_id IS DISTINCT FROM p_parse_run_id
       OR prior.staged_row_id IS DISTINCT FROM p_staged_row_id
       OR prior.binding_state NOT IN ('active','inactive')
       OR prior.binding_version IS DISTINCT FROM p_binding_version THEN
      RAISE EXCEPTION 'catalog identity stale binding target' USING ERRCODE='40001';
    END IF;
  ELSIF p_binding_version IS DISTINCT FROM 1 THEN
    RAISE EXCEPTION 'catalog identity initial binding version' USING ERRCODE='40001';
  END IF;
  IF locked.row_hash IS NULL THEN
    seal_marker:=public.catalog_identity_approved_hash_seal_marker_v1(
      p_tenant_id,p_store_id,p_outlet_id,p_import_run_id,p_decision_id,
      p_decision_version,p_approved_row_hash);
    PERFORM set_config('app.v2_025_approved_hash_seal',seal_marker,true);
    UPDATE public.catalog_import_row_decision SET approved_row_hash=p_approved_row_hash
    WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
      AND import_run_id=p_import_run_id AND decision_id=p_decision_id
      AND staged_row_id=p_staged_row_id AND row_version=p_decision_version
      AND decision IN ('accept','edit_accept') AND approved_row_hash IS NULL;
    GET DIAGNOSTICS sealed_count=ROW_COUNT;
    PERFORM set_config('app.v2_025_approved_hash_seal','',true);
    IF sealed_count<>1 THEN
      RAISE EXCEPTION 'catalog identity approved row hash seal race' USING ERRCODE='40001';
    END IF;
  END IF;
  RETURN QUERY SELECT * FROM public.mutate_catalog_identity_binding_v1(
    p_attempt_id,jsonb_build_object(
      'tenant_id',p_tenant_id,'store_id',p_store_id,'outlet_id',p_outlet_id,
      'import_run_id',p_import_run_id,'parse_run_id',p_parse_run_id,
      'decision_id',p_decision_id,'staged_row_id',p_staged_row_id,'binding_id',p_binding_id,
      'decision_version',p_decision_version,'approved_row_hash',p_approved_row_hash,
      'category_disposition',p_category_disposition,'product_disposition',p_product_disposition,
      'listing_disposition',p_listing_disposition,'stock_disposition',p_stock_disposition,
      'category_id',p_category_id,'product_id',p_product_id,'listing_id',p_listing_id,'stock_id',p_stock_id,
      'category_expected_state_hash',p_category_expected_state_hash,
      'product_expected_state_hash',p_product_expected_state_hash,
      'listing_expected_state_hash',p_listing_expected_state_hash,
      'stock_expected_state_hash',p_stock_expected_state_hash,
      'category_expected_version',p_category_expected_version,
      'product_expected_version',p_product_expected_version,
      'listing_expected_version',p_listing_expected_version,
      'stock_expected_version',p_stock_expected_version,
      'category_rename_intent',p_category_rename_intent,
      'product_rename_intent',p_product_rename_intent,
      'category_approved_name',p_category_approved_name,'product_approved_name',p_product_approved_name,
      'listing_product_id',p_listing_product_id,'listing_category_id',p_listing_category_id,
      'stock_listing_id',p_stock_listing_id,'resolver_version',p_resolver_version,
      'binding_hash',p_binding_hash,'binding_version',p_binding_version,
      'binding_state',p_binding_state,'frozen_at',p_frozen_at));
END;
$$;
-- +goose StatementEnd

-- Approval remains an invoker-checked run transition; only the two identity
-- table writes cross this narrow owner boundary.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.freeze_catalog_identity_set_v1(
  p_tenant_id uuid,p_store_id uuid,p_outlet_id uuid,p_import_run_id uuid
) RETURNS void
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE run_state text;
BEGIN
  SELECT r.state INTO run_state FROM public.catalog_import_run r
  WHERE r.tenant_id=p_tenant_id AND r.store_id=p_store_id
    AND r.outlet_id=p_outlet_id AND r.import_run_id=p_import_run_id
  FOR UPDATE;
  IF run_state IS DISTINCT FROM 'approved' THEN
    RAISE EXCEPTION 'catalog identity freeze authority required' USING ERRCODE='42501';
  END IF;
  UPDATE public.catalog_import_identity_binding SET
    binding_state='frozen',frozen_at=COALESCE(frozen_at,statement_timestamp()),
    updated_at=statement_timestamp()
  WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
    AND import_run_id=p_import_run_id AND binding_state='active';
  UPDATE public.catalog_identity_allocation_registry SET
    lifecycle='frozen',updated_at=statement_timestamp()
  WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
    AND import_run_id=p_import_run_id AND lifecycle='reserved';
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_import_run_identity_binding_state_guard()
RETURNS trigger
LANGUAGE plpgsql SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  accepted_count integer; binding_count integer; approval_count integer; apply_count integer;
  approval_contract smallint; apply_contract smallint; approval_hash text; apply_hash text;
  rebind_marker text;
BEGIN
  IF TG_OP='UPDATE' THEN
    IF NEW.state IN ('created','validating','validation_failed','cancelled','superseded')
       AND NEW.identity_binding_set_hash IS NOT NULL THEN
      RAISE EXCEPTION 'catalog import identity hash forbidden for state' USING ERRCODE='23514';
    END IF;
    IF OLD.state IN ('applying','applied','apply_failed','repair_required')
       AND NEW.identity_binding_set_hash IS DISTINCT FROM OLD.identity_binding_set_hash THEN
      RAISE EXCEPTION 'catalog import identity hash immutable after apply' USING ERRCODE='23514';
    END IF;
    IF NEW.state='approved' THEN
      SELECT count(*) INTO accepted_count FROM public.catalog_import_row_decision d
       WHERE d.tenant_id=NEW.tenant_id AND d.store_id=NEW.store_id
         AND d.outlet_id=NEW.outlet_id AND d.import_run_id=NEW.import_run_id
         AND d.decision IN ('accept','edit_accept');
      SELECT count(*) INTO binding_count FROM public.catalog_import_identity_binding b
       WHERE b.tenant_id=NEW.tenant_id AND b.store_id=NEW.store_id
         AND b.outlet_id=NEW.outlet_id AND b.import_run_id=NEW.import_run_id
         AND b.binding_state IN ('active','frozen');
      IF accepted_count<>binding_count THEN
        RAISE EXCEPTION 'catalog import identity binding set incomplete' USING ERRCODE='23514';
      END IF;
      SELECT count(*),max(e.v2_025_identity_contract_version),max(e.v2_025_identity_binding_set_hash)
        INTO approval_count,approval_contract,approval_hash
        FROM public.catalog_publish_approval_evidence e
       WHERE e.tenant_id=NEW.tenant_id AND e.store_id=NEW.store_id
         AND e.outlet_id=NEW.outlet_id AND e.source_import_run_id=NEW.import_run_id
         AND e.state='approved' AND e.v2_025_apply_ledger_id IS NOT NULL;
      SELECT count(*),max(l.identity_contract_version),max(l.approved_identity_binding_set_hash)
        INTO apply_count,apply_contract,apply_hash FROM public.catalog_apply_ledger l
       WHERE l.tenant_id=NEW.tenant_id AND l.store_id=NEW.store_id
         AND l.outlet_id=NEW.outlet_id AND l.import_run_id=NEW.import_run_id
         AND l.apply_state='pending';
      IF approval_count<>1 OR apply_count<>1 OR approval_contract IS DISTINCT FROM 1
         OR apply_contract IS DISTINCT FROM 1
         OR approval_hash IS DISTINCT FROM NEW.identity_binding_set_hash
         OR apply_hash IS DISTINCT FROM NEW.identity_binding_set_hash THEN
        RAISE EXCEPTION 'catalog import identity approval tuple mismatch' USING ERRCODE='23514';
      END IF;
      PERFORM public.freeze_catalog_identity_set_v1(
        NEW.tenant_id,NEW.store_id,NEW.outlet_id,NEW.import_run_id);
    END IF;
    IF OLD.state='approval_revoked' AND NEW.state='review_in_progress' THEN
      BEGIN
        rebind_marker:=public.catalog_identity_rebind_marker_v1(
          OLD.tenant_id,OLD.store_id,OLD.outlet_id,OLD.import_run_id,
          OLD.version,NULLIF(current_setting('app.request_id',true),'')::uuid);
      EXCEPTION WHEN invalid_text_representation OR null_value_not_allowed THEN
        rebind_marker:=NULL;
      END;
      IF current_user IS DISTINCT FROM 'zapna_core_owner'
         OR current_setting('app.v2_025_rebind_context',true) IS DISTINCT FROM rebind_marker THEN
        RAISE EXCEPTION 'catalog identity reopen authority required' USING ERRCODE='42501';
      END IF;
    END IF;
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    ALTER FUNCTION public.catalog_identity_attempt_authorized_v1(text,uuid,uuid) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.catalog_import_run_identity_binding_state_guard() OWNER TO zapna_core_owner;
    ALTER FUNCTION public.enforce_catalog_import_row_decision_write_v1() OWNER TO zapna_core_owner;
    ALTER FUNCTION public.catalog_identity_approved_hash_seal_marker_v1(uuid,uuid,uuid,uuid,uuid,bigint,text) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.freeze_catalog_identity_set_v1(uuid,uuid,uuid,uuid) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.catalog_identity_binding_hash_v1(text[]) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.bind_catalog_identity_v1(
      uuid,uuid,uuid,uuid,uuid,uuid,uuid,uuid,uuid,bigint,text,
      text,text,text,text,uuid,uuid,uuid,uuid,text,text,text,text,
      bigint,bigint,bigint,bigint,text,text,text,text,uuid,uuid,uuid,
      text,text,bigint,text,timestamptz
    ) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.lock_catalog_identity_binding_for_decision_v1(uuid,uuid,uuid,uuid,uuid) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.lock_catalog_identity_allocations_v1(uuid,uuid,uuid,uuid) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.lock_catalog_identity_binding_set_v1(uuid,uuid,uuid,uuid,text[]) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.lock_catalog_identity_binding_set_for_approval_v1(uuid,uuid,uuid,uuid) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.mutate_catalog_identity_binding_v1(uuid,jsonb) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.reserve_catalog_identity_allocation_v1(uuid,uuid,uuid,uuid,uuid,text,uuid,uuid,uuid,text,bigint) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.dormant_catalog_identity_allocation_v1(uuid,uuid,uuid,uuid,uuid,text,uuid,uuid,uuid,text,bigint) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.reactivate_catalog_identity_allocation_v1(uuid,uuid,uuid,uuid,uuid,text,uuid,uuid,uuid,text,bigint,bigint) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.deactivate_catalog_identity_binding_v1(uuid,uuid,uuid,uuid,uuid,uuid,bigint) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.refresh_catalog_identity_allocations_v1(uuid,uuid,uuid,uuid,uuid,text,bigint) OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.catalog_identity_attempt_authorized_v1(text,uuid,uuid)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.catalog_import_run_identity_binding_state_guard()
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.catalog_identity_approved_hash_seal_marker_v1(uuid,uuid,uuid,uuid,uuid,bigint,text)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.freeze_catalog_identity_set_v1(uuid,uuid,uuid,uuid)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.catalog_identity_binding_hash_v1(text[])
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.bind_catalog_identity_v1(
      uuid,uuid,uuid,uuid,uuid,uuid,uuid,uuid,uuid,bigint,text,
      text,text,text,text,uuid,uuid,uuid,uuid,text,text,text,text,
      bigint,bigint,bigint,bigint,text,text,text,text,uuid,uuid,uuid,
      text,text,bigint,text,timestamptz
    ) FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.catalog_identity_attempt_authorized_v1(text,uuid,uuid)
      TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.lock_catalog_identity_binding_for_decision_v1(uuid,uuid,uuid,uuid,uuid)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.lock_catalog_identity_allocations_v1(uuid,uuid,uuid,uuid)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.lock_catalog_identity_binding_set_v1(uuid,uuid,uuid,uuid,text[])
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.lock_catalog_identity_binding_set_for_approval_v1(uuid,uuid,uuid,uuid)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.mutate_catalog_identity_binding_v1(uuid,jsonb)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.reserve_catalog_identity_allocation_v1(uuid,uuid,uuid,uuid,uuid,text,uuid,uuid,uuid,text,bigint)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.dormant_catalog_identity_allocation_v1(uuid,uuid,uuid,uuid,uuid,text,uuid,uuid,uuid,text,bigint)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.reactivate_catalog_identity_allocation_v1(uuid,uuid,uuid,uuid,uuid,text,uuid,uuid,uuid,text,bigint,bigint)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.deactivate_catalog_identity_binding_v1(uuid,uuid,uuid,uuid,uuid,uuid,bigint)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.refresh_catalog_identity_allocations_v1(uuid,uuid,uuid,uuid,uuid,text,bigint)
      FROM PUBLIC,zapna_core_runtime,zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.bind_catalog_identity_v1(
      uuid,uuid,uuid,uuid,uuid,uuid,uuid,uuid,uuid,bigint,text,
      text,text,text,text,uuid,uuid,uuid,uuid,text,text,text,text,
      bigint,bigint,bigint,bigint,text,text,text,text,uuid,uuid,uuid,
      text,text,bigint,text,timestamptz
    ) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.freeze_catalog_identity_set_v1(uuid,uuid,uuid,uuid) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.lock_catalog_identity_binding_for_decision_v1(uuid,uuid,uuid,uuid,uuid) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.lock_catalog_identity_allocations_v1(uuid,uuid,uuid,uuid) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.lock_catalog_identity_binding_set_v1(uuid,uuid,uuid,uuid,text[]) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.lock_catalog_identity_binding_set_for_approval_v1(uuid,uuid,uuid,uuid) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.reserve_catalog_identity_allocation_v1(uuid,uuid,uuid,uuid,uuid,text,uuid,uuid,uuid,text,bigint) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.dormant_catalog_identity_allocation_v1(uuid,uuid,uuid,uuid,uuid,text,uuid,uuid,uuid,text,bigint) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.reactivate_catalog_identity_allocation_v1(uuid,uuid,uuid,uuid,uuid,text,uuid,uuid,uuid,text,bigint,bigint) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.deactivate_catalog_identity_binding_v1(uuid,uuid,uuid,uuid,uuid,uuid,bigint) TO zapna_core_runtime;
    GRANT EXECUTE ON FUNCTION public.refresh_catalog_identity_allocations_v1(uuid,uuid,uuid,uuid,uuid,text,bigint) TO zapna_core_runtime;
    REVOKE INSERT,UPDATE ON public.catalog_import_identity_binding,
      public.catalog_identity_allocation_registry FROM zapna_core_runtime;
  END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Forward-only lifecycle/security repair.
