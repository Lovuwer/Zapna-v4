-- +goose Up
-- The initial owner is a tenant_member. Runtime authorization never infers
-- leaf permissions from operator.owner, so provisioning must persist the exact
-- operator/import leaves and device enrollment must remain a narrow function.

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.grant_initial_owner_operator_capabilities()
RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  v_capability TEXT;
BEGIN
  IF NEW.capability <> 'operator.owner'
     OR NEW.source <> 'tenant_membership'
     OR NEW.status <> 'active'
     OR NEW.tenant_id IS NULL
     OR NEW.case_id IS NOT NULL THEN
    RETURN NEW;
  END IF;

  FOREACH v_capability IN ARRAY ARRAY[
    'import.parser.parse.start',
    'import.parser.parse.read',
    'upload.request',
    'upload.finalize.request',
    'upload.metadata_read',
    'upload.cancel',
    'mapping.run.create',
    'mapping.run.read',
    'mapping.suggestion.review',
    'mapping.profile.create',
    'mapping.profile.activate',
    'mapping.profile.read',
    'mapping.profile.revoke',
    'catalog.import.run.create',
    'catalog.import.run.read',
    'catalog.import.validate',
    'catalog.import.decision.write',
    'catalog.import.approve',
    'catalog.import.apply',
    'catalog.import.repair',
    'commercial.configuration.read',
    'commercial.configuration.activate'
  ] LOOP
    INSERT INTO public.auth_actor_capability (
      actor_id,
      tenant_id,
      capability,
      source,
      status,
      granted_at
    ) VALUES (
      NEW.actor_id,
      NEW.tenant_id,
      v_capability,
      'tenant_membership',
      'active',
      statement_timestamp()
    )
    ON CONFLICT DO NOTHING;
  END LOOP;

  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS auth_actor_capability_initial_owner_leaves
  ON public.auth_actor_capability;
CREATE TRIGGER auth_actor_capability_initial_owner_leaves
  AFTER INSERT ON public.auth_actor_capability
  FOR EACH ROW
  WHEN (
    NEW.capability = 'operator.owner'
    AND NEW.source = 'tenant_membership'
    AND NEW.status = 'active'
  )
  EXECUTE FUNCTION public.grant_initial_owner_operator_capabilities();

-- Backfill owners committed before this forward migration.
INSERT INTO public.auth_actor_capability (
  actor_id,
  tenant_id,
  capability,
  source,
  status,
  granted_at
)
SELECT
  owner_grant.actor_id,
  owner_grant.tenant_id,
  leaf.capability,
  'tenant_membership',
  'active',
  statement_timestamp()
FROM public.auth_actor_capability AS owner_grant
CROSS JOIN unnest(ARRAY[
  'import.parser.parse.start',
  'import.parser.parse.read',
  'upload.request',
  'upload.finalize.request',
  'upload.metadata_read',
  'upload.cancel',
  'mapping.run.create',
  'mapping.run.read',
  'mapping.suggestion.review',
  'mapping.profile.create',
  'mapping.profile.activate',
  'mapping.profile.read',
  'mapping.profile.revoke',
  'catalog.import.run.create',
  'catalog.import.run.read',
  'catalog.import.validate',
  'catalog.import.decision.write',
  'catalog.import.approve',
  'catalog.import.apply',
  'catalog.import.repair',
  'commercial.configuration.read',
  'commercial.configuration.activate'
]) AS leaf(capability)
WHERE owner_grant.capability = 'operator.owner'
  AND owner_grant.source = 'tenant_membership'
  AND owner_grant.status = 'active'
  AND owner_grant.tenant_id IS NOT NULL
  AND owner_grant.case_id IS NULL
ON CONFLICT DO NOTHING;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.owner_operator_device_bind(
  p_actor_id UUID,
  p_tenant_id UUID,
  p_device_binding_id UUID,
  p_binding_secret_hash BYTEA,
  p_app_version TEXT,
  p_runtime_version TEXT
)
RETURNS UUID
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  v_context_tenant UUID;
  v_context_actor TEXT;
BEGIN
  v_context_tenant := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
  v_context_actor := NULLIF(current_setting('app.actor_id', true), '');

  IF p_actor_id IS NULL
     OR p_tenant_id IS NULL
     OR p_device_binding_id IS NULL
     OR octet_length(p_binding_secret_hash) <> 32
     OR length(btrim(p_app_version)) NOT BETWEEN 1 AND 64
     OR length(btrim(p_runtime_version)) NOT BETWEEN 1 AND 64
     OR v_context_tenant IS DISTINCT FROM p_tenant_id
     OR v_context_actor IS DISTINCT FROM p_actor_id::text THEN
    RAISE EXCEPTION 'owner operator device binding context denied'
      USING ERRCODE = '42501';
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM public.auth_actor_identity AS identity
    JOIN public.auth_actor_capability AS capability
      ON capability.actor_id = identity.actor_id
    WHERE identity.actor_id = p_actor_id
      AND identity.actor_type = 'tenant_member'
      AND identity.status = 'active'
      AND capability.tenant_id = p_tenant_id
      AND capability.capability = 'operator.owner'
      AND capability.source = 'tenant_membership'
      AND capability.status = 'active'
      AND capability.case_id IS NULL
      AND (capability.expires_at IS NULL OR capability.expires_at > statement_timestamp())
  ) THEN
    RAISE EXCEPTION 'owner operator device binding authority denied'
      USING ERRCODE = '42501';
  END IF;

  IF EXISTS (
    SELECT 1
    FROM public.auth_device_binding AS binding
    WHERE binding.id = p_device_binding_id
      AND binding.actor_id = p_actor_id
      AND binding.client_surface = 'operator_web'
      AND binding.binding_secret_hash = p_binding_secret_hash
      AND binding.app_version = btrim(p_app_version)
      AND binding.runtime_version = btrim(p_runtime_version)
      AND binding.status = 'active'
  ) THEN
    RETURN p_device_binding_id;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM public.auth_device_binding AS binding
    WHERE binding.id = p_device_binding_id
  ) THEN
    RAISE EXCEPTION 'owner operator device binding conflict'
      USING ERRCODE = '23505';
  END IF;

  INSERT INTO public.auth_device_binding (
    id,
    actor_id,
    client_surface,
    binding_secret_hash,
    public_key_thumbprint,
    attestation_status,
    app_version,
    runtime_version,
    status,
    created_at,
    last_seen_at
  ) VALUES (
    p_device_binding_id,
    p_actor_id,
    'operator_web',
    p_binding_secret_hash,
    NULL,
    'unsupported',
    btrim(p_app_version),
    btrim(p_runtime_version),
    'active',
    statement_timestamp(),
    statement_timestamp()
  );

  RETURN p_device_binding_id;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.owner_operator_device_bind(
  UUID, UUID, UUID, BYTEA, TEXT, TEXT
) FROM PUBLIC, zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.owner_operator_device_bind(
  UUID, UUID, UUID, BYTEA, TEXT, TEXT
) TO zapna_core_runtime;

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    ALTER FUNCTION public.grant_initial_owner_operator_capabilities()
      OWNER TO zapna_core_owner;
    ALTER FUNCTION public.owner_operator_device_bind(
      UUID, UUID, UUID, BYTEA, TEXT, TEXT
    ) OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.grant_initial_owner_operator_capabilities()
      FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.owner_operator_device_bind(
      UUID, UUID, UUID, BYTEA, TEXT, TEXT
    ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.owner_operator_device_bind(
      UUID, UUID, UUID, BYTEA, TEXT, TEXT
    ) TO zapna_core_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Owner grants and device bindings are security evidence. Reverse only through
-- a separately reviewed forward migration.
