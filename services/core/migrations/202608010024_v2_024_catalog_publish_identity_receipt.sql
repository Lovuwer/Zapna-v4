-- +goose Up
-- +goose StatementBegin
ALTER TABLE public.catalog_publish_ledger
  ADD COLUMN IF NOT EXISTS identity_binding_set_hash text;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'catalog_publish_ledger_identity_binding_set_hash_shape_check'
      AND conrelid = 'public.catalog_publish_ledger'::regclass
  ) THEN
    ALTER TABLE public.catalog_publish_ledger
      ADD CONSTRAINT catalog_publish_ledger_identity_binding_set_hash_shape_check
      CHECK (
        identity_binding_set_hash IS NULL
        OR (
          identity_binding_set_hash IS NOT NULL
          AND identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$'
        )
      );
  END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_publish_ledger_require_identity_binding_hash()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF NEW.apply_ledger_id IS NOT NULL
     AND (
       NEW.identity_binding_set_hash IS NULL
       OR NOT (
         NEW.identity_binding_set_hash IS NOT NULL
         AND NEW.identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$'
       )
     )
  THEN
    RAISE EXCEPTION 'catalog publish identity binding hash required'
      USING ERRCODE = '23514';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS catalog_publish_ledger_identity_binding_hash_insert_trigger
  ON public.catalog_publish_ledger;
CREATE TRIGGER catalog_publish_ledger_identity_binding_hash_insert_trigger
BEFORE INSERT ON public.catalog_publish_ledger
FOR EACH ROW EXECUTE FUNCTION public.catalog_publish_ledger_require_identity_binding_hash();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.catalog_publish_ledger_forbid_identity_binding_hash_change()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $$
BEGIN
  IF OLD.identity_binding_set_hash IS DISTINCT FROM NEW.identity_binding_set_hash THEN
    RAISE EXCEPTION 'catalog publish identity binding hash immutable';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS catalog_publish_ledger_identity_binding_hash_update_trigger
  ON public.catalog_publish_ledger;
CREATE TRIGGER catalog_publish_ledger_identity_binding_hash_update_trigger
BEFORE UPDATE OF identity_binding_set_hash
ON public.catalog_publish_ledger
FOR EACH ROW EXECUTE FUNCTION public.catalog_publish_ledger_forbid_identity_binding_hash_change();

-- +goose Down
DROP TRIGGER IF EXISTS catalog_publish_ledger_identity_binding_hash_update_trigger
  ON public.catalog_publish_ledger;
DROP TRIGGER IF EXISTS catalog_publish_ledger_identity_binding_hash_insert_trigger
  ON public.catalog_publish_ledger;
DROP FUNCTION IF EXISTS public.catalog_publish_ledger_forbid_identity_binding_hash_change();
DROP FUNCTION IF EXISTS public.catalog_publish_ledger_require_identity_binding_hash();
ALTER TABLE public.catalog_publish_ledger
  DROP CONSTRAINT IF EXISTS catalog_publish_ledger_identity_binding_set_hash_shape_check;
ALTER TABLE public.catalog_publish_ledger
  DROP COLUMN IF EXISTS identity_binding_set_hash;
