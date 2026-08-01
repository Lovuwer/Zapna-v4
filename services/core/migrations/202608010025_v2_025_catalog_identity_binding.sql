-- +goose Up

-- V2-025 identity bindings are a forward-only persistence boundary.  The
-- binding table stores the fully resolved V2-024 facts; it never stores source
-- values or performs matching in SQL.
CREATE TABLE public.catalog_import_identity_binding (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  import_run_id uuid NOT NULL,
  parse_run_id uuid NOT NULL,
  decision_id uuid NOT NULL,
  staged_row_id uuid NOT NULL,
  binding_id uuid NOT NULL,
  decision_version bigint NOT NULL,
  approved_row_hash text NOT NULL,
  category_disposition text NOT NULL,
  product_disposition text NOT NULL,
  listing_disposition text NOT NULL,
  stock_disposition text NOT NULL,
  category_id uuid NOT NULL,
  product_id uuid NOT NULL,
  listing_id uuid NOT NULL,
  stock_id uuid NOT NULL,
  category_expected_state_hash text NOT NULL,
  product_expected_state_hash text NOT NULL,
  listing_expected_state_hash text NOT NULL,
  stock_expected_state_hash text NOT NULL,
  category_expected_version bigint NOT NULL DEFAULT 0,
  product_expected_version bigint NOT NULL DEFAULT 0,
  listing_expected_version bigint NOT NULL DEFAULT 0,
  stock_expected_version bigint NOT NULL DEFAULT 0,
  category_rename_intent text NOT NULL,
  product_rename_intent text NOT NULL,
  category_approved_name text,
  product_approved_name text,
  listing_product_id uuid NOT NULL,
  listing_category_id uuid NOT NULL,
  stock_listing_id uuid NOT NULL,
  resolver_version text NOT NULL,
  binding_hash text NOT NULL,
  binding_version bigint NOT NULL DEFAULT 1,
  binding_state text NOT NULL DEFAULT 'active',
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  updated_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  frozen_at timestamptz,
  PRIMARY KEY (tenant_id, store_id, outlet_id, binding_id),
  UNIQUE (tenant_id, store_id, outlet_id, import_run_id, decision_id),
  FOREIGN KEY (tenant_id, store_id, outlet_id, import_run_id, decision_id)
    REFERENCES public.catalog_import_row_decision
      (tenant_id, store_id, outlet_id, import_run_id, decision_id),
  FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id, staged_row_id)
    REFERENCES public.stock_import_staged_row
      (tenant_id, store_id, outlet_id, parse_run_id, staged_row_id),
  CHECK (decision_version >= 1 AND binding_version >= 1),
  CHECK (approved_row_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (binding_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (resolver_version = 'zapna.catalog.identity-resolver.v1'),
  CHECK (category_disposition IN ('existing','create_new')),
  CHECK (product_disposition IN ('existing','create_new')),
  CHECK (listing_disposition IN ('existing','create_new')),
  CHECK (stock_disposition IN ('existing','create_new')),
  CHECK (binding_state IN ('active','inactive','frozen')),
  CHECK (category_rename_intent IN ('preserve','rename_to_approved_display','not_applicable')),
  CHECK (product_rename_intent IN ('preserve','rename_to_approved_display','not_applicable')),
  CHECK (category_expected_state_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (product_expected_state_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (listing_expected_state_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (stock_expected_state_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (category_expected_version >= 0 AND product_expected_version >= 0
    AND listing_expected_version >= 0 AND stock_expected_version >= 0),
  CHECK (listing_product_id = product_id AND listing_category_id = category_id
    AND stock_listing_id = listing_id),
  CHECK (category_disposition = 'create_new'
    OR (category_expected_version = 0 AND category_approved_name IS NOT NULL
      AND category_rename_intent IN ('preserve','rename_to_approved_display'))),
  CHECK (product_disposition = 'create_new'
    OR (product_expected_version = 0 AND product_approved_name IS NOT NULL
      AND product_rename_intent IN ('preserve','rename_to_approved_display'))),
  CHECK (listing_disposition = 'create_new'
    OR listing_expected_version > 0),
  CHECK (stock_disposition = 'create_new'
    OR stock_expected_version > 0),
  CHECK ((category_disposition = 'create_new' AND category_expected_version = 0
      AND category_rename_intent = 'not_applicable' AND category_approved_name IS NULL)
    OR category_disposition = 'existing'),
  CHECK ((product_disposition = 'create_new' AND product_expected_version = 0
      AND product_rename_intent = 'not_applicable' AND product_approved_name IS NULL)
    OR product_disposition = 'existing'),
  CHECK ((binding_state = 'frozen') = (frozen_at IS NOT NULL))
);

CREATE TABLE public.catalog_identity_allocation_registry (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  allocation_id uuid NOT NULL,
  entity_kind text NOT NULL,
  import_run_id uuid NOT NULL,
  decision_id uuid NOT NULL,
  binding_id uuid NOT NULL,
  binding_hash text NOT NULL,
  binding_version bigint NOT NULL,
  lifecycle text NOT NULL DEFAULT 'reserved',
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  updated_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, allocation_id),
  UNIQUE (tenant_id, store_id, outlet_id, entity_kind, allocation_id),
  FOREIGN KEY (tenant_id, store_id, outlet_id, binding_id)
    REFERENCES public.catalog_import_identity_binding
      (tenant_id, store_id, outlet_id, binding_id)
      DEFERRABLE INITIALLY DEFERRED,
  CHECK (entity_kind IN ('category','product','listing','stock')),
  CHECK (binding_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (binding_version >= 1),
  CHECK (lifecycle IN ('reserved','frozen','consumed','retired'))
);

ALTER TABLE public.catalog_import_run
  ADD COLUMN identity_binding_set_hash text;
ALTER TABLE public.catalog_import_run
  ADD CONSTRAINT catalog_import_run_identity_binding_set_hash_state_check
  CHECK (
    (state IN ('created','validating','validation_failed','cancelled','superseded')
      AND identity_binding_set_hash IS NULL)
    OR (state IN ('preview_ready','review_in_progress','approval_revoked')
      AND (identity_binding_set_hash IS NULL OR identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$'))
    OR (state IN ('approved','applying','applied','apply_failed','repair_required')
      AND identity_binding_set_hash IS NOT NULL
      AND identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$')
  );

ALTER TABLE public.catalog_publish_approval_evidence
  ADD COLUMN v2_025_identity_contract_version smallint,
  ADD COLUMN v2_025_identity_binding_set_hash text;
ALTER TABLE public.catalog_publish_approval_evidence
  ADD CONSTRAINT catalog_publish_approval_v2_025_identity_tuple_check CHECK (
    (v2_025_identity_contract_version IS NULL AND v2_025_identity_binding_set_hash IS NULL)
    OR (v2_025_identity_contract_version = 1
      AND v2_025_identity_binding_set_hash IS NOT NULL
      AND v2_025_identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$')
  );

ALTER TABLE public.catalog_apply_ledger
  ADD COLUMN identity_contract_version smallint,
  ADD COLUMN approved_identity_binding_set_hash text;
ALTER TABLE public.catalog_apply_ledger
  DROP CONSTRAINT IF EXISTS catalog_apply_ledger_tenant_id_store_id_outlet_id_import_run_id_key;
ALTER TABLE public.catalog_apply_ledger
  DROP CONSTRAINT IF EXISTS catalog_apply_ledger_apply_state_check;
ALTER TABLE public.catalog_apply_ledger
  ADD CONSTRAINT catalog_apply_ledger_apply_state_check CHECK (apply_state IN (
    'pending','approval_revoked','applied','failed','repair_required','rolled_forward'));
ALTER TABLE public.catalog_apply_ledger
  ADD CONSTRAINT catalog_apply_ledger_identity_tuple_check CHECK (
    (identity_contract_version IS NULL AND approved_identity_binding_set_hash IS NULL)
    OR (identity_contract_version = 1
      AND approved_identity_binding_set_hash IS NOT NULL
      AND approved_identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$')
  );
CREATE UNIQUE INDEX catalog_apply_ledger_one_pending_run_uidx
  ON public.catalog_apply_ledger (tenant_id, store_id, outlet_id, import_run_id)
  WHERE apply_state = 'pending';

CREATE INDEX catalog_import_identity_binding_run_idx
  ON public.catalog_import_identity_binding
    (tenant_id, store_id, outlet_id, import_run_id, staged_row_id, binding_id);
CREATE INDEX catalog_identity_allocation_registry_binding_idx
  ON public.catalog_identity_allocation_registry
    (tenant_id, store_id, outlet_id, import_run_id, binding_id, allocation_id);

ALTER TABLE public.catalog_import_identity_binding ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_import_identity_binding FORCE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_identity_allocation_registry ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_identity_allocation_registry FORCE ROW LEVEL SECURITY;
CREATE POLICY catalog_import_identity_binding_tenant_isolation
  ON public.catalog_import_identity_binding
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY catalog_identity_allocation_registry_tenant_isolation
  ON public.catalog_identity_allocation_registry
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

-- The existing apply transition guard predates identity bindings.  Replace it
-- only to add the historical approval_revoked terminal generation; all other
-- transition and receipt checks remain unchanged.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.enforce_catalog_apply_ledger_transition_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  evidence public.catalog_apply_recovery_evidence%ROWTYPE;
  receipt_count integer;
  linked_receipt public.catalog_publish_ledger%ROWTYPE;
BEGIN
  IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
     OR NEW.store_id IS DISTINCT FROM OLD.store_id
     OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
     OR NEW.apply_ledger_id IS DISTINCT FROM OLD.apply_ledger_id
     OR NEW.import_run_id IS DISTINCT FROM OLD.import_run_id
     OR NEW.import_run_version IS DISTINCT FROM OLD.import_run_version
     OR NEW.approved_preview_hash IS DISTINCT FROM OLD.approved_preview_hash
     OR NEW.approved_decision_set_hash IS DISTINCT FROM OLD.approved_decision_set_hash
     OR NEW.approved_provenance_hash IS DISTINCT FROM OLD.approved_provenance_hash
     OR NEW.approved_row_count IS DISTINCT FROM OLD.approved_row_count
     OR NEW.source_observed_at IS DISTINCT FROM OLD.source_observed_at
     OR NEW.source_observed_at_provenance IS DISTINCT FROM OLD.source_observed_at_provenance
     OR NEW.source_observation_digest IS DISTINCT FROM OLD.source_observation_digest
     OR NEW.applied_by_actor_id IS DISTINCT FROM OLD.applied_by_actor_id
     OR NEW.approved_by_actor_id IS DISTINCT FROM OLD.approved_by_actor_id
     OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
    RAISE EXCEPTION 'catalog_apply_ledger_immutable_lineage';
  END IF;
  IF NEW.version <> OLD.version + 1 THEN
    RAISE EXCEPTION 'catalog_apply_ledger_stale_version';
  END IF;
  IF NOT (
    (OLD.apply_state = 'pending' AND NEW.apply_state IN ('approval_revoked','applied','failed','repair_required'))
    OR (OLD.apply_state = 'failed' AND NEW.apply_state IN ('pending','repair_required'))
    OR (OLD.apply_state = 'repair_required' AND NEW.apply_state IN ('pending','rolled_forward'))
  ) THEN
    RAISE EXCEPTION 'catalog_apply_ledger_illegal_transition';
  END IF;
  IF NEW.apply_state IN ('failed','repair_required','pending','rolled_forward') THEN
    IF NEW.transition_recovery_evidence_id IS NULL THEN
      RAISE EXCEPTION 'catalog_apply_recovery_evidence_required';
    END IF;
    SELECT * INTO evidence
      FROM public.catalog_apply_recovery_evidence e
     WHERE e.tenant_id = OLD.tenant_id AND e.store_id = OLD.store_id
       AND e.outlet_id = OLD.outlet_id AND e.apply_ledger_id = OLD.apply_ledger_id
       AND e.import_run_id = OLD.import_run_id
       AND e.recovery_evidence_id = NEW.transition_recovery_evidence_id
       AND e.prior_ledger_version = OLD.version
       AND e.prior_import_run_version = OLD.import_run_version
       AND e.prior_apply_state = OLD.apply_state
       AND e.target_apply_state = NEW.apply_state
       AND e.protected_action_audit_ref = NEW.protected_action_audit_ref
       AND e.attempt_fence_digest = NEW.attempt_fence_digest;
    IF NOT FOUND THEN
      RAISE EXCEPTION 'catalog_apply_recovery_evidence_mismatch';
    END IF;
    IF NEW.apply_state IN ('failed','pending') AND evidence.classification <> 'confirmed_rollback' THEN
      RAISE EXCEPTION 'catalog_apply_confirmed_rollback_required';
    ELSIF NEW.apply_state = 'repair_required' AND evidence.classification <> 'ambiguous_or_mismatch' THEN
      RAISE EXCEPTION 'catalog_apply_ambiguity_evidence_required';
    ELSIF NEW.apply_state = 'rolled_forward' AND evidence.classification <> 'confirmed_committed' THEN
      RAISE EXCEPTION 'catalog_apply_committed_evidence_required';
    END IF;
  END IF;

  SELECT count(*) INTO receipt_count
    FROM public.catalog_publish_ledger receipt
   WHERE receipt.tenant_id = OLD.tenant_id AND receipt.store_id = OLD.store_id
     AND receipt.outlet_id = OLD.outlet_id AND receipt.apply_ledger_id = OLD.apply_ledger_id
     AND receipt.classification = 'applied';
  IF NEW.apply_state IN ('failed','pending','repair_required') AND receipt_count <> 0 THEN
    RAISE EXCEPTION 'catalog_apply_outcome_already_exists';
  END IF;
  IF NEW.apply_state IN ('applied','rolled_forward') THEN
    IF receipt_count <> 1 THEN
      RAISE EXCEPTION 'catalog_apply_receipt_count_mismatch';
    END IF;
    SELECT * INTO linked_receipt
      FROM public.catalog_publish_ledger r
     WHERE r.tenant_id = OLD.tenant_id AND r.store_id = OLD.store_id
       AND r.outlet_id = OLD.outlet_id AND r.apply_ledger_id = OLD.apply_ledger_id
       AND r.classification = 'applied';
    IF linked_receipt.source_import_run_id IS DISTINCT FROM OLD.import_run_id
       OR linked_receipt.actor_id IS DISTINCT FROM OLD.applied_by_actor_id
       OR linked_receipt.approved_by_actor_id IS DISTINCT FROM OLD.approved_by_actor_id
       OR linked_receipt.approved_row_count IS DISTINCT FROM OLD.approved_row_count
       OR linked_receipt.before_hash IS DISTINCT FROM NEW.before_hash
       OR linked_receipt.after_hash IS DISTINCT FROM NEW.after_hash
       OR linked_receipt.product_created_count IS DISTINCT FROM NEW.created_product_count
       OR linked_receipt.listing_updated_count + linked_receipt.listing_fanout_updated_count IS DISTINCT FROM NEW.updated_listing_count
       OR linked_receipt.stock_created_count + linked_receipt.stock_updated_count IS DISTINCT FROM NEW.updated_stock_count THEN
      RAISE EXCEPTION 'catalog_apply_receipt_fact_mismatch';
    END IF;
    IF NEW.apply_state = 'rolled_forward'
       AND evidence.linked_publish_ledger_id IS DISTINCT FROM linked_receipt.publish_ledger_id THEN
      RAISE EXCEPTION 'catalog_apply_committed_receipt_mismatch';
    END IF;
  END IF;
  NEW.updated_at := statement_timestamp();
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- Identity tuples become mandatory at the approval/apply boundary and are
-- immutable afterwards.  Legacy null tuples remain readable but cannot be
-- advanced by direct DML.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_publish_approval_identity_binding_guard()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NEW.v2_025_apply_ledger_id IS NOT NULL
     AND (NEW.v2_025_identity_contract_version IS DISTINCT FROM 1
       OR NEW.v2_025_identity_binding_set_hash IS NULL
       OR NEW.v2_025_identity_binding_set_hash !~ '^sha256:[0-9a-f]{64}$') THEN
    RAISE EXCEPTION 'catalog publish approval identity tuple required' USING ERRCODE = '23514';
  END IF;
  IF TG_OP = 'UPDATE'
     AND (OLD.v2_025_identity_contract_version IS DISTINCT FROM NEW.v2_025_identity_contract_version
       OR OLD.v2_025_identity_binding_set_hash IS DISTINCT FROM NEW.v2_025_identity_binding_set_hash)
     AND OLD.v2_025_identity_contract_version IS NOT NULL THEN
    RAISE EXCEPTION 'catalog publish approval identity tuple immutable';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd
DROP TRIGGER IF EXISTS catalog_publish_approval_identity_binding_guard_trigger
  ON public.catalog_publish_approval_evidence;
CREATE TRIGGER catalog_publish_approval_identity_binding_guard_trigger
BEFORE INSERT OR UPDATE OF state, v2_025_apply_ledger_id,
  v2_025_identity_contract_version, v2_025_identity_binding_set_hash
ON public.catalog_publish_approval_evidence
FOR EACH ROW EXECUTE FUNCTION public.catalog_publish_approval_identity_binding_guard();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_apply_ledger_identity_binding_guard()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NEW.identity_contract_version IS NOT NULL
     AND (NEW.identity_contract_version IS DISTINCT FROM 1
       OR NEW.approved_identity_binding_set_hash IS NULL
       OR NEW.approved_identity_binding_set_hash !~ '^sha256:[0-9a-f]{64}$') THEN
    RAISE EXCEPTION 'catalog apply identity tuple invalid' USING ERRCODE = '23514';
  END IF;
  IF TG_OP = 'INSERT' AND NEW.apply_state <> 'pending'
     AND (NEW.identity_contract_version IS NULL OR NEW.approved_identity_binding_set_hash IS NULL) THEN
    RAISE EXCEPTION 'catalog apply identity tuple required' USING ERRCODE = '23514';
  END IF;
  IF TG_OP = 'UPDATE'
     AND (OLD.identity_contract_version IS DISTINCT FROM NEW.identity_contract_version
       OR OLD.approved_identity_binding_set_hash IS DISTINCT FROM NEW.approved_identity_binding_set_hash)
     AND OLD.identity_contract_version IS NOT NULL THEN
    RAISE EXCEPTION 'catalog apply identity tuple immutable';
  END IF;
  IF TG_OP = 'UPDATE' AND OLD.apply_state = 'pending'
     AND NEW.apply_state IN ('approval_revoked','applied','failed','repair_required','rolled_forward')
     AND (NEW.identity_contract_version IS NULL OR NEW.approved_identity_binding_set_hash IS NULL) THEN
    RAISE EXCEPTION 'catalog apply identity tuple required' USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd
DROP TRIGGER IF EXISTS catalog_apply_ledger_identity_binding_guard_trigger
  ON public.catalog_apply_ledger;
CREATE TRIGGER catalog_apply_ledger_identity_binding_guard_trigger
BEFORE INSERT OR UPDATE OF apply_state, identity_contract_version,
  approved_identity_binding_set_hash
ON public.catalog_apply_ledger
FOR EACH ROW EXECUTE FUNCTION public.catalog_apply_ledger_identity_binding_guard();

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
  decision_row_hash text;
  expected_marker text;
BEGIN
  IF NEW.binding_hash IS NULL OR NEW.binding_hash !~ '^sha256:[0-9a-f]{64}$' THEN
    RAISE EXCEPTION 'catalog identity binding hash required' USING ERRCODE = '23514';
  END IF;
  IF TG_OP = 'UPDATE' THEN
    IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
       OR NEW.store_id IS DISTINCT FROM OLD.store_id
       OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
       OR NEW.import_run_id IS DISTINCT FROM OLD.import_run_id
       OR NEW.decision_id IS DISTINCT FROM OLD.decision_id
       OR NEW.staged_row_id IS DISTINCT FROM OLD.staged_row_id
       OR NEW.binding_id IS DISTINCT FROM OLD.binding_id
       OR NEW.category_id IS DISTINCT FROM OLD.category_id
       OR NEW.product_id IS DISTINCT FROM OLD.product_id
       OR NEW.listing_id IS DISTINCT FROM OLD.listing_id
       OR NEW.stock_id IS DISTINCT FROM OLD.stock_id THEN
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
      IF NEW.binding_state <> 'inactive'
         OR NEW.binding_hash IS DISTINCT FROM OLD.binding_hash
         OR NEW.binding_version <> OLD.binding_version + 1
         OR NEW.frozen_at IS NOT NULL
         OR current_user IS DISTINCT FROM 'zapna_core_owner'
         OR current_setting('app.v2_025_rebind_context', true) IS DISTINCT FROM expected_marker THEN
        RAISE EXCEPTION 'catalog identity binding frozen' USING ERRCODE = '42501';
      END IF;
    ELSE
      SELECT r.state, d.decision, d.row_version, d.row_hash
        INTO run_state, decision_state, decision_row_version, decision_row_hash
        FROM public.catalog_import_run r
        JOIN public.catalog_import_row_decision d
          ON d.tenant_id=r.tenant_id AND d.store_id=r.store_id
         AND d.outlet_id=r.outlet_id AND d.import_run_id=r.import_run_id
         AND d.decision_id=NEW.decision_id
       WHERE r.tenant_id=NEW.tenant_id AND r.store_id=NEW.store_id
         AND r.outlet_id=NEW.outlet_id AND r.import_run_id=NEW.import_run_id;
      IF run_state IS NULL
         OR decision_state NOT IN ('accept','edit_accept')
         OR decision_row_version IS DISTINCT FROM NEW.decision_version
         OR decision_row_hash IS DISTINCT FROM NEW.approved_row_hash
         OR (NEW.binding_state = 'frozen' AND
             (run_state <> 'approved' OR OLD.binding_state <> 'active'
              OR NEW.binding_version <> OLD.binding_version))
         OR (NEW.binding_state <> 'frozen' AND
             (run_state NOT IN ('preview_ready','review_in_progress')
              OR NEW.binding_version <> OLD.binding_version + 1)) THEN
        RAISE EXCEPTION 'catalog identity binding decision boundary' USING ERRCODE = '42501';
      END IF;
    END IF;
    IF NEW.binding_state = 'frozen' AND NEW.frozen_at IS NULL THEN
      RAISE EXCEPTION 'catalog identity binding frozen timestamp required';
    END IF;
    NEW.updated_at := statement_timestamp();
  ELSE
    SELECT r.state, d.decision, d.row_version, d.row_hash
      INTO run_state, decision_state, decision_row_version, decision_row_hash
      FROM public.catalog_import_run r
      JOIN public.catalog_import_row_decision d
        ON d.tenant_id=r.tenant_id AND d.store_id=r.store_id
       AND d.outlet_id=r.outlet_id AND d.import_run_id=r.import_run_id
       AND d.decision_id=NEW.decision_id
     WHERE r.tenant_id=NEW.tenant_id AND r.store_id=NEW.store_id
       AND r.outlet_id=NEW.outlet_id AND r.import_run_id=NEW.import_run_id;
    IF run_state IS NULL OR run_state NOT IN ('preview_ready','review_in_progress')
       OR decision_state NOT IN ('accept','edit_accept')
       OR decision_row_version IS DISTINCT FROM NEW.decision_version
       OR decision_row_hash IS DISTINCT FROM NEW.approved_row_hash THEN
      RAISE EXCEPTION 'catalog identity binding decision boundary' USING ERRCODE = '42501';
    END IF;
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER catalog_import_identity_binding_write_guard
BEFORE INSERT OR UPDATE ON public.catalog_import_identity_binding
FOR EACH ROW EXECUTE FUNCTION public.catalog_import_identity_binding_write_guard();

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
  expected_marker text;
BEGIN
  IF TG_OP = 'UPDATE' THEN
    IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
       OR NEW.store_id IS DISTINCT FROM OLD.store_id
       OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
       OR NEW.allocation_id IS DISTINCT FROM OLD.allocation_id
       OR NEW.entity_kind IS DISTINCT FROM OLD.entity_kind THEN
      RAISE EXCEPTION 'catalog identity allocation immutable coordinate';
    END IF;
    IF OLD.lifecycle IN ('consumed','retired')
       AND (NEW.binding_id IS DISTINCT FROM OLD.binding_id
         OR NEW.binding_hash IS DISTINCT FROM OLD.binding_hash
         OR NEW.binding_version <> OLD.binding_version
         OR NEW.lifecycle IS DISTINCT FROM OLD.lifecycle) THEN
      RAISE EXCEPTION 'catalog identity allocation immutable' USING ERRCODE = '42501';
    END IF;
    IF OLD.lifecycle = 'frozen' THEN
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
         OR NEW.binding_id IS DISTINCT FROM OLD.binding_id
         OR NEW.binding_hash IS DISTINCT FROM OLD.binding_hash
         OR NEW.binding_version <> OLD.binding_version + 1
         OR current_user IS DISTINCT FROM 'zapna_core_owner'
         OR current_setting('app.v2_025_rebind_context', true) IS DISTINCT FROM expected_marker THEN
        RAISE EXCEPTION 'catalog identity allocation frozen' USING ERRCODE = '42501';
      END IF;
    ELSIF NEW.lifecycle = 'frozen' THEN
      IF NEW.binding_id IS DISTINCT FROM OLD.binding_id
         OR NEW.binding_hash IS DISTINCT FROM OLD.binding_hash
         OR NEW.binding_version <> OLD.binding_version THEN
        RAISE EXCEPTION 'catalog identity allocation freeze mismatch' USING ERRCODE = '42501';
      END IF;
    ELSIF NEW.lifecycle <> 'reserved' OR NEW.binding_version <> OLD.binding_version + 1 THEN
      RAISE EXCEPTION 'catalog identity allocation transition' USING ERRCODE = '40001';
    END IF;
    NEW.updated_at := statement_timestamp();
  END IF;
  SELECT b.binding_state, b.binding_hash, b.binding_version
    INTO parent_state, parent_hash, parent_version
    FROM public.catalog_import_identity_binding b
   WHERE b.tenant_id=NEW.tenant_id AND b.store_id=NEW.store_id
     AND b.outlet_id=NEW.outlet_id AND b.binding_id=NEW.binding_id;
  IF parent_state IS NULL
     OR parent_hash IS DISTINCT FROM NEW.binding_hash
     OR parent_version IS DISTINCT FROM NEW.binding_version
     OR (NEW.lifecycle='reserved' AND parent_state <> 'active')
     OR (NEW.lifecycle='frozen' AND parent_state <> 'frozen') THEN
    RAISE EXCEPTION 'catalog identity allocation binding mismatch' USING ERRCODE = '42501';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER catalog_identity_allocation_registry_write_guard
BEFORE INSERT OR UPDATE ON public.catalog_identity_allocation_registry
FOR EACH ROW EXECUTE FUNCTION public.catalog_identity_allocation_registry_write_guard();

-- Run state is the parent authority for identity bindings.  This guard keeps
-- hashes absent before review, immutable after apply starts, and freezes the
-- accepted set at the approval boundary.  The cryptographic equality is
-- recomputed by the generated approval query; the trigger enforces the SQL
-- state/row-presence boundary so a direct DML shortcut cannot bypass it.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_import_run_identity_binding_state_guard()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  accepted_count integer;
  binding_count integer;
  approval_count integer;
  apply_count integer;
  approval_contract smallint;
  apply_contract smallint;
  approval_hash text;
  apply_hash text;
  rebind_marker text;
BEGIN
  IF TG_OP = 'UPDATE' THEN
    IF NEW.state IN ('created','validating','validation_failed','cancelled','superseded')
       AND NEW.identity_binding_set_hash IS NOT NULL THEN
      RAISE EXCEPTION 'catalog import identity hash forbidden for state' USING ERRCODE = '23514';
    END IF;
    IF OLD.state IN ('applying','applied','apply_failed','repair_required')
       AND NEW.identity_binding_set_hash IS DISTINCT FROM OLD.identity_binding_set_hash THEN
      RAISE EXCEPTION 'catalog import identity hash immutable after apply' USING ERRCODE = '23514';
    END IF;
    IF NEW.state = 'approved' THEN
      SELECT count(*) INTO accepted_count
        FROM public.catalog_import_row_decision d
       WHERE d.tenant_id=NEW.tenant_id AND d.store_id=NEW.store_id
         AND d.outlet_id=NEW.outlet_id AND d.import_run_id=NEW.import_run_id
         AND d.decision IN ('accept','edit_accept');
      SELECT count(*) INTO binding_count
        FROM public.catalog_import_identity_binding b
       WHERE b.tenant_id=NEW.tenant_id AND b.store_id=NEW.store_id
         AND b.outlet_id=NEW.outlet_id AND b.import_run_id=NEW.import_run_id
         AND b.binding_state IN ('active','frozen');
      IF accepted_count <> binding_count THEN
        RAISE EXCEPTION 'catalog import identity binding set incomplete' USING ERRCODE = '23514';
      END IF;
      SELECT count(*), max(e.v2_025_identity_contract_version), max(e.v2_025_identity_binding_set_hash)
        INTO approval_count, approval_contract, approval_hash
        FROM public.catalog_publish_approval_evidence e
       WHERE e.tenant_id=NEW.tenant_id AND e.store_id=NEW.store_id
         AND e.outlet_id=NEW.outlet_id AND e.source_import_run_id=NEW.import_run_id
         AND e.state='approved' AND e.v2_025_apply_ledger_id IS NOT NULL;
      SELECT count(*), max(l.identity_contract_version), max(l.approved_identity_binding_set_hash)
        INTO apply_count, apply_contract, apply_hash
        FROM public.catalog_apply_ledger l
       WHERE l.tenant_id=NEW.tenant_id AND l.store_id=NEW.store_id
         AND l.outlet_id=NEW.outlet_id AND l.import_run_id=NEW.import_run_id
         AND l.apply_state='pending';
      IF approval_count <> 1 OR apply_count <> 1
         OR approval_contract IS DISTINCT FROM 1
         OR apply_contract IS DISTINCT FROM 1
         OR approval_hash IS DISTINCT FROM NEW.identity_binding_set_hash
         OR apply_hash IS DISTINCT FROM NEW.identity_binding_set_hash THEN
        RAISE EXCEPTION 'catalog import identity approval tuple mismatch' USING ERRCODE = '23514';
      END IF;
      UPDATE public.catalog_import_identity_binding
         SET binding_state='frozen', frozen_at=COALESCE(frozen_at, statement_timestamp()),
             updated_at=statement_timestamp()
       WHERE tenant_id=NEW.tenant_id AND store_id=NEW.store_id
         AND outlet_id=NEW.outlet_id AND import_run_id=NEW.import_run_id
         AND binding_state='active';
      UPDATE public.catalog_identity_allocation_registry
         SET lifecycle='frozen', updated_at=statement_timestamp()
       WHERE tenant_id=NEW.tenant_id AND store_id=NEW.store_id
         AND outlet_id=NEW.outlet_id AND import_run_id=NEW.import_run_id
         AND lifecycle='reserved';
    END IF;
    IF OLD.state = 'approval_revoked' AND NEW.state = 'review_in_progress' THEN
      BEGIN
        rebind_marker := public.catalog_identity_rebind_marker_v1(
          OLD.tenant_id, OLD.store_id, OLD.outlet_id, OLD.import_run_id,
          OLD.version, NULLIF(current_setting('app.request_id', true), '')::uuid);
      EXCEPTION WHEN invalid_text_representation OR null_value_not_allowed THEN
        rebind_marker := NULL;
      END;
      IF current_user IS DISTINCT FROM 'zapna_core_owner'
         OR current_setting('app.v2_025_rebind_context', true) IS DISTINCT FROM rebind_marker THEN
        RAISE EXCEPTION 'catalog identity reopen authority required' USING ERRCODE = '42501';
      END IF;
    END IF;
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd
DROP TRIGGER IF EXISTS catalog_import_run_identity_binding_state_guard_trigger
  ON public.catalog_import_run;
CREATE TRIGGER catalog_import_run_identity_binding_state_guard_trigger
BEFORE UPDATE OF state, identity_binding_set_hash
ON public.catalog_import_run
FOR EACH ROW EXECUTE FUNCTION public.catalog_import_run_identity_binding_state_guard();

-- Reopen is deliberately the sole security-definer operation.  Its marker is
-- a scoped, length-prefixed value and is transaction-local.
-- +goose StatementBegin
CREATE FUNCTION public.catalog_identity_rebind_marker_v1(
  p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid,
  p_import_run_id uuid, p_old_run_version bigint, p_request_id uuid
) RETURNS text
LANGUAGE sql IMMUTABLE STRICT SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
  SELECT concat(
    length(p_tenant_id::text), ':', p_tenant_id::text,
    length(p_store_id::text), ':', p_store_id::text,
    length(p_outlet_id::text), ':', p_outlet_id::text,
    length(p_import_run_id::text), ':', p_import_run_id::text,
    length(p_old_run_version::text), ':', p_old_run_version::text,
    length(p_request_id::text), ':', p_request_id::text
  )
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.reopen_revoked_catalog_identity_bindings_for_review_v1(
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
  updated_bindings integer;
  updated_allocations integer;
BEGIN
  -- SET row_security = on: apply the policy transaction-locally without
  -- adding a second function-level configuration that would weaken the
  -- migration authority's exact SECURITY DEFINER search-path contract.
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
  SELECT e.* INTO STRICT locked_evidence
    FROM public.catalog_publish_approval_evidence e
   WHERE e.tenant_id=p_tenant_id AND e.store_id=p_store_id AND e.outlet_id=p_outlet_id
     AND e.source_import_run_id=p_import_run_id AND e.state='revoked'
   ORDER BY e.created_at DESC LIMIT 1 FOR UPDATE;
  SELECT l.* INTO STRICT locked_ledger
    FROM public.catalog_apply_ledger l
   WHERE l.tenant_id=p_tenant_id AND l.store_id=p_store_id AND l.outlet_id=p_outlet_id
     AND l.import_run_id=p_import_run_id AND l.apply_ledger_id=locked_evidence.v2_025_apply_ledger_id
   FOR UPDATE;
  SELECT d.row_version INTO STRICT decision_version
    FROM public.catalog_import_row_decision d
   WHERE d.tenant_id=p_tenant_id AND d.store_id=p_store_id AND d.outlet_id=p_outlet_id
     AND d.import_run_id=p_import_run_id AND d.decision_id=p_decision_id FOR UPDATE;
  IF locked_run.state IS DISTINCT FROM 'approval_revoked'
     OR locked_run.version IS DISTINCT FROM p_expected_run_version
     OR decision_version IS DISTINCT FROM p_expected_decision_version
     OR locked_run.identity_binding_set_hash IS DISTINCT FROM p_expected_binding_set_hash
     OR locked_evidence.v2_025_identity_binding_set_hash IS DISTINCT FROM p_expected_binding_set_hash
     OR locked_ledger.apply_state IS DISTINCT FROM 'approval_revoked'
     OR locked_ledger.approved_identity_binding_set_hash IS DISTINCT FROM p_expected_binding_set_hash
     OR EXISTS (SELECT 1 FROM public.catalog_publish_ledger r
       WHERE r.tenant_id=p_tenant_id AND r.store_id=p_store_id AND r.outlet_id=p_outlet_id
         AND r.apply_ledger_id=locked_evidence.v2_025_apply_ledger_id) THEN
    RAISE EXCEPTION 'stale catalog identity reopen' USING ERRCODE = '40001';
  END IF;
  marker := public.catalog_identity_rebind_marker_v1(p_tenant_id,p_store_id,p_outlet_id,
    p_import_run_id,p_expected_run_version,p_request_id);
  PERFORM set_config('app.v2_025_rebind_context', marker, true);
  UPDATE public.catalog_import_run SET state='review_in_progress',
    identity_binding_set_hash=NULL, version=version+1
   WHERE tenant_id=p_tenant_id AND store_id=p_store_id AND outlet_id=p_outlet_id
     AND import_run_id=p_import_run_id AND version=p_expected_run_version;
  UPDATE public.catalog_import_identity_binding b SET binding_state='inactive',
    frozen_at=NULL, binding_version=b.binding_version+1
   FROM public.catalog_import_row_decision d
   WHERE b.tenant_id=p_tenant_id AND b.store_id=p_store_id AND b.outlet_id=p_outlet_id
     AND b.import_run_id=p_import_run_id AND d.tenant_id=b.tenant_id AND d.store_id=b.store_id
     AND d.outlet_id=b.outlet_id AND d.import_run_id=b.import_run_id AND d.decision_id=b.decision_id
     AND d.decision IN ('accept','edit_accept') AND b.binding_state='frozen';
  GET DIAGNOSTICS updated_bindings = ROW_COUNT;
  UPDATE public.catalog_identity_allocation_registry a SET lifecycle='reserved',
    binding_version=a.binding_version+1
   FROM public.catalog_import_identity_binding b, public.catalog_import_row_decision d
   WHERE a.tenant_id=p_tenant_id AND a.store_id=p_store_id AND a.outlet_id=p_outlet_id
     AND a.import_run_id=p_import_run_id AND b.tenant_id=a.tenant_id AND b.store_id=a.store_id
     AND b.outlet_id=a.outlet_id AND b.import_run_id=a.import_run_id AND d.tenant_id=b.tenant_id
     AND d.store_id=b.store_id AND d.outlet_id=b.outlet_id AND d.import_run_id=b.import_run_id
     AND d.decision_id=b.decision_id AND d.decision IN ('accept','edit_accept')
     AND a.lifecycle='frozen' AND ((a.entity_kind='category' AND b.category_disposition='create_new' AND a.allocation_id=b.category_id)
       OR (a.entity_kind='product' AND b.product_disposition='create_new' AND a.allocation_id=b.product_id)
       OR (a.entity_kind='listing' AND b.listing_disposition='create_new' AND a.allocation_id=b.listing_id)
       OR (a.entity_kind='stock' AND b.stock_disposition='create_new' AND a.allocation_id=b.stock_id));
  GET DIAGNOSTICS updated_allocations = ROW_COUNT;
  PERFORM set_config('app.v2_025_rebind_context', '', true);
  RETURN QUERY SELECT p_expected_run_version + 1, updated_bindings, updated_allocations;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    ALTER FUNCTION public.catalog_identity_rebind_marker_v1(uuid,uuid,uuid,uuid,bigint,uuid) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.reopen_revoked_catalog_identity_bindings_for_review_v1(uuid,uuid,uuid,uuid,bigint,uuid,bigint,text,uuid) OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.catalog_identity_rebind_marker_v1(uuid,uuid,uuid,uuid,bigint,uuid) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.reopen_revoked_catalog_identity_bindings_for_review_v1(uuid,uuid,uuid,uuid,bigint,uuid,bigint,text,uuid) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.reopen_revoked_catalog_identity_bindings_for_review_v1(uuid,uuid,uuid,uuid,bigint,uuid,bigint,text,uuid) TO zapna_core_runtime;
  END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_runtime') IS NOT NULL THEN
    REVOKE ALL ON public.catalog_import_identity_binding, public.catalog_identity_allocation_registry FROM PUBLIC;
    GRANT SELECT, INSERT, UPDATE ON public.catalog_import_identity_binding, public.catalog_identity_allocation_registry TO zapna_core_runtime;
    REVOKE DELETE ON public.catalog_import_identity_binding, public.catalog_identity_allocation_registry FROM zapna_core_runtime;
    REVOKE ALL ON FUNCTION public.catalog_import_identity_binding_write_guard() FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.catalog_identity_allocation_registry_write_guard() FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.catalog_publish_approval_identity_binding_guard() FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.catalog_apply_ledger_identity_binding_guard() FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.enforce_catalog_apply_ledger_transition_v1() FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
  END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- This migration is intentionally irreversible once any binding has been
-- observed.  A future release may add a reviewed archival migration, but it
-- must not silently drop identity authority.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'v2_025_catalog_identity_binding_expand_only'; END $$;
-- +goose StatementEnd
