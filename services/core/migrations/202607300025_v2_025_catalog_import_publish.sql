-- +goose Up

-- V2-025 is additive. Existing V2-024 evidence and receipts remain valid.
-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_runtime') IS NULL THEN
    RAISE EXCEPTION 'zapna_core_runtime role is required';
  END IF;
END;
$$;
-- +goose StatementEnd

CREATE TABLE public.catalog_import_run (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  import_run_id uuid NOT NULL,
  parse_run_id uuid NOT NULL,
  parse_run_version bigint NOT NULL,
  mapping_profile_id uuid,
  mapping_profile_version bigint,
  stock_mutation_mode text NOT NULL,
  state text NOT NULL,
  version bigint NOT NULL DEFAULT 1,
  preview_hash text,
  approved_decision_set_hash text,
  provenance_hash text,
  preview_summary_json jsonb,
  accepted_row_count integer NOT NULL DEFAULT 0,
  needs_review_row_count integer NOT NULL DEFAULT 0,
  rejected_row_count integer NOT NULL DEFAULT 0,
  duplicate_candidate_count integer NOT NULL DEFAULT 0,
  missing_price_count integer NOT NULL DEFAULT 0,
  missing_stock_count integer NOT NULL DEFAULT 0,
  suspicious_unit_count integer NOT NULL DEFAULT 0,
  price_above_mrp_count integer NOT NULL DEFAULT 0,
  unsafe_image_count integer NOT NULL DEFAULT 0,
  inactive_row_count integer NOT NULL DEFAULT 0,
  created_by_actor_id text NOT NULL,
  approved_by_actor_id text,
  approved_at timestamptz,
  applied_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  updated_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, import_run_id),
  UNIQUE (tenant_id, store_id, outlet_id, import_run_id, parse_run_id),
  FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id)
    REFERENCES public.stock_import_parse_run (tenant_id, store_id, outlet_id, parse_run_id),
  CHECK ((mapping_profile_id IS NULL) = (mapping_profile_version IS NULL)),
  CHECK (mapping_profile_version IS NULL OR mapping_profile_version >= 1),
  CHECK (parse_run_version >= 1 AND version >= 1),
  CHECK (stock_mutation_mode IN ('apply_stock', 'catalog_only')),
  CHECK (state IN (
    'created','validating','preview_ready','review_in_progress','approved',
    'applying','applied','validation_failed','approval_revoked','apply_failed',
    'repair_required','cancelled','superseded'
  )),
  CHECK (preview_hash IS NULL OR preview_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (approved_decision_set_hash IS NULL OR approved_decision_set_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (provenance_hash IS NULL OR provenance_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (preview_summary_json IS NULL OR (
    jsonb_typeof(preview_summary_json) = 'object'
    AND pg_column_size(preview_summary_json) <= 32768
  )),
  CHECK (
    accepted_row_count >= 0 AND needs_review_row_count >= 0
    AND rejected_row_count >= 0 AND duplicate_candidate_count >= 0
    AND missing_price_count >= 0 AND missing_stock_count >= 0
    AND suspicious_unit_count >= 0 AND price_above_mrp_count >= 0
    AND unsafe_image_count >= 0 AND inactive_row_count >= 0
  ),
  CHECK (length(btrim(created_by_actor_id)) BETWEEN 3 AND 160),
  CHECK ((approved_by_actor_id IS NULL) = (approved_at IS NULL)),
  CHECK (approved_by_actor_id IS NULL OR length(btrim(approved_by_actor_id)) BETWEEN 3 AND 160),
  CHECK (
    state NOT IN ('preview_ready','review_in_progress','approved','applying','applied','approval_revoked','apply_failed','repair_required')
    OR (preview_hash IS NOT NULL AND preview_summary_json IS NOT NULL)
  ),
  CHECK (
    state NOT IN ('approved','applying','applied','apply_failed','repair_required')
    OR (
      approved_by_actor_id IS NOT NULL AND approved_at IS NOT NULL
      AND approved_decision_set_hash IS NOT NULL AND provenance_hash IS NOT NULL
    )
  ),
  CHECK ((state = 'applied') = (applied_at IS NOT NULL))
);

CREATE TABLE public.catalog_import_row_decision (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  import_run_id uuid NOT NULL,
  parse_run_id uuid NOT NULL,
  decision_id uuid NOT NULL,
  staged_row_id uuid NOT NULL,
  decision text NOT NULL,
  normalized_approved_json jsonb NOT NULL,
  validation_errors_json jsonb NOT NULL,
  warnings_json jsonb NOT NULL,
  observation_provenance_json jsonb NOT NULL,
  observation_provenance_hash text NOT NULL,
  reviewed_by_actor_id text,
  row_version bigint NOT NULL DEFAULT 1,
  row_hash text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  updated_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, import_run_id, decision_id),
  UNIQUE (tenant_id, store_id, outlet_id, import_run_id, staged_row_id),
  FOREIGN KEY (tenant_id, store_id, outlet_id, import_run_id, parse_run_id)
    REFERENCES public.catalog_import_run (tenant_id, store_id, outlet_id, import_run_id, parse_run_id),
  FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id, staged_row_id)
    REFERENCES public.stock_import_staged_row (tenant_id, store_id, outlet_id, parse_run_id, staged_row_id),
  CHECK (decision IN ('accept','edit_accept','reject','hold')),
  CHECK (jsonb_typeof(normalized_approved_json) = 'object' AND pg_column_size(normalized_approved_json) <= 65536),
  CHECK (jsonb_typeof(validation_errors_json) = 'array' AND pg_column_size(validation_errors_json) <= 32768),
  CHECK (jsonb_typeof(warnings_json) = 'array' AND pg_column_size(warnings_json) <= 32768),
  CHECK (jsonb_typeof(observation_provenance_json) = 'object' AND pg_column_size(observation_provenance_json) <= 32768),
  CHECK (observation_provenance_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (row_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (row_version >= 1),
  CHECK (reviewed_by_actor_id IS NULL OR length(btrim(reviewed_by_actor_id)) BETWEEN 3 AND 160),
  CHECK (decision = 'accept' OR reviewed_by_actor_id IS NOT NULL)
);

CREATE TABLE public.catalog_apply_ledger (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  apply_ledger_id uuid NOT NULL,
  import_run_id uuid NOT NULL,
  import_run_version bigint NOT NULL,
  apply_state text NOT NULL,
  approved_preview_hash text NOT NULL,
  approved_decision_set_hash text NOT NULL,
  approved_provenance_hash text NOT NULL,
  approved_row_count integer NOT NULL,
  source_observed_at timestamptz,
  source_observed_at_provenance jsonb NOT NULL,
  source_observation_digest text NOT NULL,
  created_product_count integer,
  updated_listing_count integer,
  updated_stock_count integer,
  stock_rebase_exception_count integer,
  before_hash text,
  after_hash text,
  applied_by_actor_id text NOT NULL,
  approved_by_actor_id text NOT NULL,
  attempt_fence_digest text NOT NULL,
  protected_action_audit_ref text,
  transition_recovery_evidence_id uuid,
  version bigint NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  updated_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  applied_at timestamptz,
  PRIMARY KEY (tenant_id, store_id, outlet_id, apply_ledger_id),
  UNIQUE (tenant_id, store_id, outlet_id, import_run_id),
  UNIQUE (tenant_id, store_id, outlet_id, apply_ledger_id, import_run_id),
  FOREIGN KEY (tenant_id, store_id, outlet_id, import_run_id)
    REFERENCES public.catalog_import_run (tenant_id, store_id, outlet_id, import_run_id),
  CHECK (apply_state IN ('pending','applied','failed','repair_required','rolled_forward')),
  CHECK (import_run_version >= 1 AND version >= 1 AND approved_row_count >= 0),
  CHECK (approved_preview_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (approved_decision_set_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (approved_provenance_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (source_observation_digest ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (attempt_fence_digest ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (jsonb_typeof(source_observed_at_provenance) = 'object' AND pg_column_size(source_observed_at_provenance) <= 32768),
  CHECK (length(btrim(applied_by_actor_id)) BETWEEN 3 AND 160),
  CHECK (length(btrim(approved_by_actor_id)) BETWEEN 3 AND 160),
  CHECK (btrim(applied_by_actor_id) <> btrim(approved_by_actor_id)),
  CHECK (created_product_count IS NULL OR created_product_count >= 0),
  CHECK (updated_listing_count IS NULL OR updated_listing_count >= 0),
  CHECK (updated_stock_count IS NULL OR updated_stock_count >= 0),
  CHECK (stock_rebase_exception_count IS NULL OR stock_rebase_exception_count >= 0),
  CHECK (before_hash IS NULL OR before_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (after_hash IS NULL OR after_hash ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (
    apply_state <> 'pending'
    OR (
      created_product_count IS NULL AND updated_listing_count IS NULL
      AND updated_stock_count IS NULL AND stock_rebase_exception_count IS NULL
      AND before_hash IS NULL AND after_hash IS NULL AND applied_at IS NULL
    )
  ),
  CHECK (
    apply_state NOT IN ('applied','rolled_forward')
    OR (
      created_product_count IS NOT NULL AND updated_listing_count IS NOT NULL
      AND updated_stock_count IS NOT NULL AND stock_rebase_exception_count IS NOT NULL
      AND before_hash IS NOT NULL AND after_hash IS NOT NULL AND applied_at IS NOT NULL
    )
  )
);

CREATE TABLE public.catalog_apply_recovery_evidence (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  recovery_evidence_id uuid NOT NULL,
  apply_ledger_id uuid NOT NULL,
  import_run_id uuid NOT NULL,
  prior_ledger_version bigint NOT NULL,
  prior_import_run_version bigint NOT NULL,
  prior_apply_state text NOT NULL,
  classification text NOT NULL,
  protected_action_audit_ref text NOT NULL,
  protected_action_audit_digest text NOT NULL,
  asserted_by_actor_id text NOT NULL,
  attempt_fence_digest text NOT NULL,
  linked_publish_ledger_id uuid,
  result_fact_digest text,
  target_apply_state text NOT NULL,
  statement_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, recovery_evidence_id),
  UNIQUE (tenant_id, store_id, outlet_id, apply_ledger_id, prior_ledger_version, target_apply_state),
  UNIQUE (tenant_id, store_id, outlet_id, apply_ledger_id, attempt_fence_digest),
  FOREIGN KEY (tenant_id, store_id, outlet_id, apply_ledger_id, import_run_id)
    REFERENCES public.catalog_apply_ledger (tenant_id, store_id, outlet_id, apply_ledger_id, import_run_id),
  CHECK (prior_ledger_version >= 1 AND prior_import_run_version >= 1),
  CHECK (prior_apply_state IN ('pending','failed','repair_required')),
  CHECK (classification IN ('confirmed_rollback','ambiguous_or_mismatch','confirmed_committed')),
  CHECK (target_apply_state IN ('pending','failed','repair_required','rolled_forward')),
  CHECK (length(btrim(protected_action_audit_ref)) BETWEEN 3 AND 256),
  CHECK (length(btrim(asserted_by_actor_id)) BETWEEN 3 AND 160),
  CHECK (protected_action_audit_digest ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (attempt_fence_digest ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (result_fact_digest IS NULL OR result_fact_digest ~ '^sha256:[0-9a-f]{64}$'),
  CHECK (
    (classification = 'confirmed_committed' AND linked_publish_ledger_id IS NOT NULL AND result_fact_digest IS NOT NULL)
    OR (classification <> 'confirmed_committed' AND linked_publish_ledger_id IS NULL AND result_fact_digest IS NULL)
  )
);

ALTER TABLE public.catalog_publish_approval_evidence
  ADD COLUMN v2_025_import_run_version bigint,
  ADD COLUMN v2_025_preview_hash text,
  ADD COLUMN v2_025_approved_decision_set_hash text,
  ADD COLUMN v2_025_provenance_hash text,
  ADD COLUMN v2_025_apply_ledger_id uuid;

ALTER TABLE public.catalog_publish_approval_evidence
  ADD CONSTRAINT catalog_publish_approval_evidence_v2_025_all_or_none_check CHECK (
    (v2_025_import_run_version IS NULL AND v2_025_preview_hash IS NULL
      AND v2_025_approved_decision_set_hash IS NULL AND v2_025_provenance_hash IS NULL
      AND v2_025_apply_ledger_id IS NULL)
    OR
    (v2_025_import_run_version IS NOT NULL
      AND v2_025_preview_hash IS NOT NULL
      AND v2_025_approved_decision_set_hash IS NOT NULL
      AND v2_025_provenance_hash IS NOT NULL
      AND v2_025_apply_ledger_id IS NOT NULL
      AND v2_025_import_run_version >= 1
      AND v2_025_preview_hash ~ '^sha256:[0-9a-f]{64}$'
      AND v2_025_approved_decision_set_hash ~ '^sha256:[0-9a-f]{64}$'
      AND v2_025_provenance_hash ~ '^sha256:[0-9a-f]{64}$'
    )
  ),
  ADD CONSTRAINT catalog_publish_approval_evidence_v2_025_apply_fkey
    FOREIGN KEY (
      tenant_id, store_id, outlet_id, v2_025_apply_ledger_id,
      source_import_run_id
    )
    REFERENCES public.catalog_apply_ledger (
      tenant_id, store_id, outlet_id, apply_ledger_id, import_run_id
    );

ALTER TABLE public.catalog_publish_ledger ADD COLUMN apply_ledger_id uuid;
ALTER TABLE public.catalog_publish_ledger
  ADD CONSTRAINT catalog_publish_ledger_v2_025_apply_fkey
    FOREIGN KEY (
      tenant_id, store_id, outlet_id, apply_ledger_id, source_import_run_id
    )
    REFERENCES public.catalog_apply_ledger (
      tenant_id, store_id, outlet_id, apply_ledger_id, import_run_id
    );

CREATE UNIQUE INDEX catalog_publish_ledger_v2_025_apply_unique
  ON public.catalog_publish_ledger (tenant_id, store_id, outlet_id, apply_ledger_id)
  WHERE apply_ledger_id IS NOT NULL;
CREATE UNIQUE INDEX catalog_publish_approval_evidence_v2_025_active_unique
  ON public.catalog_publish_approval_evidence (
    tenant_id, store_id, outlet_id, source_import_run_id
  )
  WHERE v2_025_apply_ledger_id IS NOT NULL AND state = 'approved';
CREATE INDEX catalog_import_run_state_idx
  ON public.catalog_import_run (tenant_id, store_id, outlet_id, state, created_at, import_run_id);
CREATE INDEX catalog_import_row_decision_page_idx
  ON public.catalog_import_row_decision (tenant_id, store_id, outlet_id, import_run_id, staged_row_id, decision_id);
CREATE INDEX catalog_apply_ledger_state_idx
  ON public.catalog_apply_ledger (tenant_id, store_id, outlet_id, apply_state, created_at, apply_ledger_id);
CREATE INDEX catalog_apply_recovery_evidence_lookup_idx
  ON public.catalog_apply_recovery_evidence (tenant_id, store_id, outlet_id, apply_ledger_id, prior_ledger_version);

ALTER TABLE public.catalog_import_run ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_import_run FORCE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_import_row_decision ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_import_row_decision FORCE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_apply_ledger ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_apply_ledger FORCE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_apply_recovery_evidence ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.catalog_apply_recovery_evidence FORCE ROW LEVEL SECURITY;

CREATE POLICY catalog_import_run_tenant_isolation ON public.catalog_import_run
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY catalog_import_row_decision_tenant_isolation ON public.catalog_import_row_decision
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY catalog_apply_ledger_tenant_isolation ON public.catalog_apply_ledger
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
CREATE POLICY catalog_apply_recovery_evidence_tenant_isolation ON public.catalog_apply_recovery_evidence
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

-- +goose StatementBegin
CREATE FUNCTION public.enforce_catalog_import_run_state_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    IF NEW.state <> 'created' OR NEW.version <> 1
       OR NEW.preview_hash IS NOT NULL
       OR NEW.approved_decision_set_hash IS NOT NULL
       OR NEW.provenance_hash IS NOT NULL
       OR NEW.preview_summary_json IS NOT NULL
       OR NEW.accepted_row_count <> 0
       OR NEW.needs_review_row_count <> 0
       OR NEW.rejected_row_count <> 0
       OR NEW.duplicate_candidate_count <> 0
       OR NEW.missing_price_count <> 0
       OR NEW.missing_stock_count <> 0
       OR NEW.suspicious_unit_count <> 0
       OR NEW.price_above_mrp_count <> 0
       OR NEW.unsafe_image_count <> 0
       OR NEW.inactive_row_count <> 0
       OR NEW.approved_by_actor_id IS NOT NULL OR NEW.approved_at IS NOT NULL
       OR NEW.applied_at IS NOT NULL THEN
      RAISE EXCEPTION 'catalog_import_run_initial_state_invalid';
    END IF;
    RETURN NEW;
  END IF;
  IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
     OR NEW.store_id IS DISTINCT FROM OLD.store_id
     OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
     OR NEW.import_run_id IS DISTINCT FROM OLD.import_run_id
     OR NEW.parse_run_id IS DISTINCT FROM OLD.parse_run_id
     OR NEW.parse_run_version IS DISTINCT FROM OLD.parse_run_version
     OR NEW.mapping_profile_id IS DISTINCT FROM OLD.mapping_profile_id
     OR NEW.mapping_profile_version IS DISTINCT FROM OLD.mapping_profile_version
     OR NEW.stock_mutation_mode IS DISTINCT FROM OLD.stock_mutation_mode
     OR NEW.created_by_actor_id IS DISTINCT FROM OLD.created_by_actor_id
     OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
    RAISE EXCEPTION 'catalog_import_run_immutable_lineage';
  END IF;
  IF NEW.version <> OLD.version + 1 THEN
    RAISE EXCEPTION 'catalog_import_run_stale_version';
  END IF;
  IF NOT (
    (OLD.state = 'created' AND NEW.state IN ('validating','cancelled','superseded'))
    OR (OLD.state = 'validating' AND NEW.state IN ('preview_ready','validation_failed','cancelled'))
    OR (OLD.state = 'validation_failed' AND NEW.state IN ('validating','cancelled','superseded'))
    OR (OLD.state = 'preview_ready' AND NEW.state IN ('review_in_progress','approved','cancelled','superseded'))
    OR (OLD.state = 'review_in_progress' AND NEW.state IN ('review_in_progress','approved','cancelled','superseded'))
    OR (OLD.state = 'approved' AND NEW.state IN ('applying','approval_revoked','superseded'))
    OR (OLD.state = 'approval_revoked' AND NEW.state IN ('review_in_progress','cancelled','superseded'))
    OR (OLD.state = 'applying' AND NEW.state IN ('applied','apply_failed','repair_required'))
    OR (OLD.state = 'apply_failed' AND NEW.state IN ('applying','repair_required'))
    OR (OLD.state = 'repair_required' AND NEW.state IN ('applying','applied'))
  ) THEN
    RAISE EXCEPTION 'catalog_import_run_illegal_transition';
  END IF;
  NEW.updated_at := statement_timestamp();
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER catalog_import_run_state_guard
BEFORE INSERT OR UPDATE ON public.catalog_import_run
FOR EACH ROW EXECUTE FUNCTION public.enforce_catalog_import_run_state_v1();

-- +goose StatementBegin
CREATE FUNCTION public.enforce_catalog_import_row_decision_write_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  parent_state text;
BEGIN
  SELECT run.state INTO parent_state
    FROM public.catalog_import_run run
   WHERE run.tenant_id=NEW.tenant_id AND run.store_id=NEW.store_id
     AND run.outlet_id=NEW.outlet_id AND run.import_run_id=NEW.import_run_id
   FOR UPDATE;
  IF parent_state IS NULL OR parent_state NOT IN ('preview_ready','review_in_progress') THEN
    RAISE EXCEPTION 'catalog_import_decision_run_not_reviewable';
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

CREATE TRIGGER catalog_import_row_decision_write_guard
BEFORE INSERT OR UPDATE ON public.catalog_import_row_decision
FOR EACH ROW EXECUTE FUNCTION public.enforce_catalog_import_row_decision_write_v1();

-- +goose StatementBegin
CREATE FUNCTION public.reject_catalog_apply_recovery_evidence_mutation_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  RAISE EXCEPTION 'catalog_apply_recovery_evidence_immutable';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER catalog_apply_recovery_evidence_immutable
BEFORE UPDATE OR DELETE ON public.catalog_apply_recovery_evidence
FOR EACH ROW EXECUTE FUNCTION public.reject_catalog_apply_recovery_evidence_mutation_v1();

-- +goose StatementBegin
CREATE FUNCTION public.enforce_catalog_apply_ledger_initial_state_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NEW.apply_state <> 'pending' OR NEW.version <> 1
     OR NEW.transition_recovery_evidence_id IS NOT NULL THEN
    RAISE EXCEPTION 'catalog_apply_ledger_initial_state_invalid';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER catalog_apply_ledger_initial_state_guard
BEFORE INSERT ON public.catalog_apply_ledger
FOR EACH ROW EXECUTE FUNCTION public.enforce_catalog_apply_ledger_initial_state_v1();

-- +goose StatementBegin
CREATE FUNCTION public.enforce_catalog_apply_ledger_transition_v1()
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
    (OLD.apply_state = 'pending' AND NEW.apply_state IN ('applied', 'failed', 'repair_required'))
    OR (OLD.apply_state = 'failed' AND NEW.apply_state IN ('pending', 'repair_required'))
    OR (OLD.apply_state = 'repair_required' AND NEW.apply_state IN ('pending', 'rolled_forward'))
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

  SELECT count(*)
    INTO receipt_count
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

CREATE TRIGGER catalog_apply_ledger_transition_guard
BEFORE UPDATE ON public.catalog_apply_ledger
FOR EACH ROW EXECUTE FUNCTION public.enforce_catalog_apply_ledger_transition_v1();

-- +goose StatementBegin
CREATE FUNCTION public.enforce_catalog_publish_receipt_apply_state_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  linked_state text;
BEGIN
  IF NEW.apply_ledger_id IS NULL THEN
    RETURN NEW;
  END IF;
  SELECT apply.apply_state INTO linked_state
    FROM public.catalog_apply_ledger apply
   WHERE apply.tenant_id=NEW.tenant_id AND apply.store_id=NEW.store_id
     AND apply.outlet_id=NEW.outlet_id AND apply.apply_ledger_id=NEW.apply_ledger_id;
  IF linked_state IS NULL OR linked_state NOT IN ('applied','rolled_forward') THEN
    RAISE EXCEPTION 'catalog_publish_receipt_requires_final_apply_state';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE CONSTRAINT TRIGGER catalog_publish_receipt_apply_state_guard
AFTER INSERT OR UPDATE OF apply_ledger_id ON public.catalog_publish_ledger
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION public.enforce_catalog_publish_receipt_apply_state_v1();

-- +goose StatementBegin
CREATE FUNCTION public.reject_catalog_apply_publish_receipt_mutation_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    IF OLD.apply_ledger_id IS NOT NULL THEN
      RAISE EXCEPTION 'catalog_apply_publish_receipt_immutable';
    END IF;
    RETURN OLD;
  END IF;
  IF OLD.apply_ledger_id IS NOT NULL OR NEW.apply_ledger_id IS NOT NULL THEN
    RAISE EXCEPTION 'catalog_apply_publish_receipt_immutable';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER catalog_apply_publish_receipt_immutable
BEFORE UPDATE OR DELETE ON public.catalog_publish_ledger
FOR EACH ROW EXECUTE FUNCTION public.reject_catalog_apply_publish_receipt_mutation_v1();

REVOKE ALL ON public.catalog_import_run, public.catalog_import_row_decision,
  public.catalog_apply_ledger, public.catalog_apply_recovery_evidence FROM PUBLIC;
GRANT SELECT, INSERT, UPDATE ON public.catalog_import_run, public.catalog_import_row_decision,
  public.catalog_apply_ledger TO zapna_core_runtime;
GRANT SELECT, INSERT ON public.catalog_apply_recovery_evidence TO zapna_core_runtime;
REVOKE UPDATE, DELETE ON public.catalog_apply_recovery_evidence FROM zapna_core_runtime;
REVOKE ALL ON FUNCTION public.reject_catalog_apply_recovery_evidence_mutation_v1() FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON FUNCTION public.enforce_catalog_import_run_state_v1() FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON FUNCTION public.enforce_catalog_import_row_decision_write_v1() FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON FUNCTION public.enforce_catalog_apply_ledger_initial_state_v1() FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON FUNCTION public.enforce_catalog_apply_ledger_transition_v1() FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON FUNCTION public.enforce_catalog_publish_receipt_apply_state_v1() FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON FUNCTION public.reject_catalog_apply_publish_receipt_mutation_v1() FROM PUBLIC, zapna_core_runtime;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  RAISE EXCEPTION 'v2_025_catalog_import_publish_expand_only';
END;
$$;
-- +goose StatementEnd
