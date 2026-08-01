-- +goose Up
-- V2-025 retains the import-domain decision/provenance commitments while
-- recording the opaque V2-024 receipt coordinates produced by the same
-- tenant transaction.  This is additive and does not alter applied rows.
ALTER TABLE public.catalog_apply_ledger
  ADD COLUMN catalog_publish_ledger_id uuid,
  ADD COLUMN catalog_publish_input_hash text;

ALTER TABLE public.catalog_publish_ledger
  ADD COLUMN catalog_publish_input_hash text;

-- Receipt coordinates may be written only by the pending -> applied/rolled
-- forward transition and are immutable thereafter.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.protect_catalog_apply_receipt_agreement_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  receipt_count integer;
BEGIN
  IF OLD.apply_state <> 'pending'
     AND (
       NEW.catalog_publish_ledger_id IS DISTINCT FROM OLD.catalog_publish_ledger_id
       OR NEW.catalog_publish_input_hash IS DISTINCT FROM OLD.catalog_publish_input_hash
     ) THEN
    RAISE EXCEPTION 'catalog_apply_receipt_agreement_immutable';
  END IF;
  IF NEW.apply_state IN ('applied', 'rolled_forward')
     AND (NEW.catalog_publish_ledger_id IS NULL OR NEW.catalog_publish_input_hash IS NULL) THEN
    RAISE EXCEPTION 'catalog_apply_receipt_agreement_required';
  END IF;
  IF NEW.apply_state IN ('applied', 'rolled_forward') THEN
    SELECT count(*) INTO receipt_count
    FROM public.catalog_publish_ledger receipt
    WHERE receipt.tenant_id = NEW.tenant_id
      AND receipt.store_id = NEW.store_id
      AND receipt.outlet_id = NEW.outlet_id
      AND receipt.apply_ledger_id = NEW.apply_ledger_id
      AND receipt.publish_ledger_id = NEW.catalog_publish_ledger_id
      AND receipt.catalog_publish_input_hash = NEW.catalog_publish_input_hash;
    IF receipt_count <> 1 THEN
      RAISE EXCEPTION 'catalog_apply_receipt_agreement_mismatch';
    END IF;
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS catalog_apply_receipt_agreement_trigger
  ON public.catalog_apply_ledger;
CREATE TRIGGER catalog_apply_receipt_agreement_trigger
BEFORE UPDATE OF catalog_publish_ledger_id, catalog_publish_input_hash, apply_state
ON public.catalog_apply_ledger
FOR EACH ROW EXECUTE FUNCTION public.protect_catalog_apply_receipt_agreement_v1();
REVOKE ALL ON FUNCTION public.protect_catalog_apply_receipt_agreement_v1()
  FROM PUBLIC, zapna_core_runtime;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.protect_catalog_publish_input_hash_v1()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NEW.apply_ledger_id IS NOT NULL
     AND (NEW.catalog_publish_input_hash IS NULL
       OR NEW.catalog_publish_input_hash !~ '^sha256:[0-9a-f]{64}$') THEN
    RAISE EXCEPTION 'catalog_publish_input_hash_required';
  END IF;
  IF TG_OP = 'UPDATE'
     AND OLD.catalog_publish_input_hash IS DISTINCT FROM NEW.catalog_publish_input_hash THEN
    RAISE EXCEPTION 'catalog_publish_input_hash_immutable';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS catalog_publish_input_hash_guard_trigger
  ON public.catalog_publish_ledger;
CREATE TRIGGER catalog_publish_input_hash_guard_trigger
BEFORE INSERT OR UPDATE OF catalog_publish_input_hash, apply_ledger_id
ON public.catalog_publish_ledger
FOR EACH ROW EXECUTE FUNCTION public.protect_catalog_publish_input_hash_v1();
REVOKE ALL ON FUNCTION public.protect_catalog_publish_input_hash_v1()
  FROM PUBLIC, zapna_core_runtime;

-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'catalog_apply_ledger_publish_input_hash_shape_check'
      AND conrelid = 'public.catalog_apply_ledger'::regclass
  ) THEN
    ALTER TABLE public.catalog_apply_ledger
      ADD CONSTRAINT catalog_apply_ledger_publish_input_hash_shape_check
      CHECK (
        catalog_publish_input_hash IS NULL
        OR catalog_publish_input_hash ~ '^sha256:[0-9a-f]{64}$'
      ) NOT VALID;
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'catalog_apply_ledger_publish_receipt_required_check'
      AND conrelid = 'public.catalog_apply_ledger'::regclass
  ) THEN
    ALTER TABLE public.catalog_apply_ledger
      ADD CONSTRAINT catalog_apply_ledger_publish_receipt_required_check
      CHECK (
        apply_state NOT IN ('applied', 'rolled_forward')
        OR (
          catalog_publish_ledger_id IS NOT NULL
          AND catalog_publish_input_hash IS NOT NULL
        )
      ) NOT VALID;
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'catalog_publish_ledger_input_hash_shape_check'
      AND conrelid = 'public.catalog_publish_ledger'::regclass
  ) THEN
    ALTER TABLE public.catalog_publish_ledger
      ADD CONSTRAINT catalog_publish_ledger_input_hash_shape_check
      CHECK (
        (apply_ledger_id IS NULL AND catalog_publish_input_hash IS NULL)
        OR (apply_ledger_id IS NOT NULL
          AND catalog_publish_input_hash ~ '^sha256:[0-9a-f]{64}$')
      ) NOT VALID;
  END IF;
END $$;
-- +goose StatementEnd

-- The generic V2-024 approved_rows_hash column is the catalog authority's
-- transformed publish-row commitment.  V2-025's immutable import decision
-- hash remains in v2_025_approved_decision_set_hash.

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  RAISE EXCEPTION 'v2_025_catalog_apply_receipt_agreement_expand_only';
END;
$$;
-- +goose StatementEnd
