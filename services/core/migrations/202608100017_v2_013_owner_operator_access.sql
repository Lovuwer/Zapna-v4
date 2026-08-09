-- +goose Up
-- The initial owner is a tenant_member. Runtime authorization never infers
-- leaf permissions from operator.owner, so bootstrap completion must persist
-- the exact operator/import leaves and device enrollment must remain narrow.
--
-- auth_actor_capability deliberately remains owned by the legacy application
-- role. zapna_core_owner has only SELECT/INSERT on it, so this migration must
-- not install a trigger on that table. Owner-owned functions keep the grant
-- atomic without widening the dedicated migration authority.

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.grant_initial_owner_operator_capabilities(
  p_actor_id UUID,
  p_tenant_id UUID
)
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  v_previous_tenant TEXT;
  v_capability TEXT;
BEGIN
  IF p_actor_id IS NULL OR p_tenant_id IS NULL THEN
    RAISE EXCEPTION 'initial owner capability grant binding invalid'
      USING ERRCODE = '42501';
  END IF;

  v_previous_tenant := current_setting('app.tenant_id', true);
  PERFORM set_config('app.tenant_id', p_tenant_id::text, true);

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
      p_actor_id,
      p_tenant_id,
      v_capability,
      'tenant_membership',
      'active',
      statement_timestamp()
    )
    ON CONFLICT DO NOTHING;
  END LOOP;

  PERFORM set_config(
    'app.tenant_id',
    COALESCE(v_previous_tenant, ''),
    true
  );
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.owner_signup_commit_with_operator_access(
  p_signup_attempt_id UUID,
  p_kratos_identity_id_hash BYTEA,
  p_request_id TEXT
)
RETURNS TABLE (
  signup_attempt_id UUID,
  owner_actor_id UUID,
  tenant_id UUID,
  store_id UUID,
  state TEXT
)
LANGUAGE plpgsql
VOLATILE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_signup_attempt_id UUID;
  v_owner_actor_id UUID;
  v_tenant_id UUID;
  v_store_id UUID;
  v_state TEXT;
BEGIN
  SELECT
    committed.signup_attempt_id,
    committed.owner_actor_id,
    committed.tenant_id,
    committed.store_id,
    committed.state
  INTO
    v_signup_attempt_id,
    v_owner_actor_id,
    v_tenant_id,
    v_store_id,
    v_state
  FROM public.owner_signup_commit(
    p_signup_attempt_id,
    p_kratos_identity_id_hash,
    p_request_id
  ) AS committed;

  IF NOT FOUND OR v_state <> 'bootstrapped' THEN
    RAISE EXCEPTION 'owner signup operator access unavailable'
      USING ERRCODE = 'P0001';
  END IF;

  PERFORM public.grant_initial_owner_operator_capabilities(
    v_owner_actor_id,
    v_tenant_id
  );

  RETURN QUERY
  SELECT
    v_signup_attempt_id,
    v_owner_actor_id,
    v_tenant_id,
    v_store_id,
    v_state;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.grant_initial_owner_operator_capabilities(
  UUID, UUID
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON FUNCTION public.owner_signup_commit(UUID, BYTEA, TEXT)
  FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON FUNCTION public.owner_signup_commit_with_operator_access(
  UUID, BYTEA, TEXT
) FROM PUBLIC, zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.owner_signup_commit_with_operator_access(
  UUID, BYTEA, TEXT
) TO zapna_core_runtime;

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

  -- Owners committed before this migration receive the same exact capability
  -- set on their first device enrollment. New commits already receive these
  -- grants atomically through owner_signup_commit_with_operator_access.
  PERFORM public.grant_initial_owner_operator_capabilities(
    p_actor_id,
    p_tenant_id
  );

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
    ALTER FUNCTION public.grant_initial_owner_operator_capabilities(UUID, UUID)
      OWNER TO zapna_core_owner;
    ALTER FUNCTION public.owner_signup_commit_with_operator_access(
      UUID, BYTEA, TEXT
    ) OWNER TO zapna_core_owner;
    ALTER FUNCTION public.owner_operator_device_bind(
      UUID, UUID, UUID, BYTEA, TEXT, TEXT
    ) OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.grant_initial_owner_operator_capabilities(
      UUID, UUID
    )
      FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.owner_signup_commit(UUID, BYTEA, TEXT)
      FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.owner_signup_commit_with_operator_access(
      UUID, BYTEA, TEXT
    )
      FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    REVOKE ALL ON FUNCTION public.owner_operator_device_bind(
      UUID, UUID, UUID, BYTEA, TEXT, TEXT
    ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.owner_signup_commit_with_operator_access(
      UUID, BYTEA, TEXT
    ) TO zapna_core_runtime;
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
