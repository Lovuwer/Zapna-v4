-- +goose Up
ALTER TABLE public.mapping_profile
  ADD COLUMN activation_predecessor_profile_id uuid,
  ADD COLUMN activation_predecessor_profile_version bigint;

ALTER TABLE public.mapping_profile
  ADD CONSTRAINT mapping_profile_activation_predecessor_pair_check CHECK (
    (activation_predecessor_profile_id IS NULL) =
      (activation_predecessor_profile_version IS NULL)
  ),
  ADD CONSTRAINT mapping_profile_activation_predecessor_state_check CHECK (
    activation_predecessor_profile_id IS NULL
    OR state IN ('active', 'superseded', 'revoked')
  ),
  ADD CONSTRAINT mapping_profile_activation_predecessor_identity_check CHECK (
    activation_predecessor_profile_id IS NULL
    OR (
      activation_predecessor_profile_id <> mapping_profile_id
      AND activation_predecessor_profile_version >= 1
    )
  ),
  ADD CONSTRAINT mapping_profile_activation_identity_unique UNIQUE (
    tenant_id, store_id, outlet_id, import_kind,
    mapping_profile_id, profile_version
  ),
  ADD CONSTRAINT mapping_profile_activation_predecessor_fkey
    FOREIGN KEY (
      tenant_id, store_id, outlet_id, import_kind,
      activation_predecessor_profile_id,
      activation_predecessor_profile_version
    )
    REFERENCES public.mapping_profile (
      tenant_id, store_id, outlet_id, import_kind,
      mapping_profile_id, profile_version
    );

COMMENT ON COLUMN public.mapping_profile.activation_predecessor_profile_id IS
  'Exact active profile superseded by this profile activation; legacy NULL fails closed without guessed restore.';
COMMENT ON COLUMN public.mapping_profile.activation_predecessor_profile_version IS
  'Immutable profile version paired with activation_predecessor_profile_id.';

-- +goose StatementBegin
CREATE FUNCTION public.protect_mapping_profile_activation_predecessor()
RETURNS trigger
LANGUAGE plpgsql
SET search_path = pg_catalog, pg_temp
AS $function$
BEGIN
  IF OLD.activation_predecessor_profile_id
       IS NOT DISTINCT FROM NEW.activation_predecessor_profile_id
     AND OLD.activation_predecessor_profile_version
       IS NOT DISTINCT FROM NEW.activation_predecessor_profile_version THEN
    RETURN NEW;
  END IF;

  IF OLD.activation_predecessor_profile_id IS NOT NULL
     OR OLD.activation_predecessor_profile_version IS NOT NULL
     OR OLD.state <> 'approved'
     OR NEW.state <> 'active'
     OR NEW.activation_predecessor_profile_id IS NULL
     OR NEW.activation_predecessor_profile_version IS NULL THEN
    RAISE EXCEPTION
      'mapping profile activation predecessor is immutable outside first activation'
      USING ERRCODE = '23514';
  END IF;

  RETURN NEW;
END
$function$;
-- +goose StatementEnd

CREATE TRIGGER mapping_profile_activation_predecessor_guard
BEFORE UPDATE OF
  activation_predecessor_profile_id,
  activation_predecessor_profile_version
ON public.mapping_profile
FOR EACH ROW
EXECUTE FUNCTION public.protect_mapping_profile_activation_predecessor();

GRANT UPDATE (
  activation_predecessor_profile_id, activation_predecessor_profile_version
) ON TABLE public.mapping_profile TO zapna_core_runtime;

REVOKE ALL ON FUNCTION public.protect_mapping_profile_activation_predecessor()
  FROM PUBLIC, zapna_core_runtime;

-- +goose Down
-- +goose StatementBegin
DO $migration$
BEGIN
  RAISE EXCEPTION
    'v2_035_mapping_profile_predecessor_expand_only: rollback requires an explicit forward repair';
END
$migration$;
-- +goose StatementEnd
