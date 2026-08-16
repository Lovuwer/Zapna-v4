-- +goose Up
-- Bind a verified native Kratos customer session to the one active Phase 1
-- pilot tenant. The client supplies only a fresh device identifier and secret;
-- actor and tenant authority are derived by the server before this function is
-- called. Only digests cross this database boundary.

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.customer_app_device_bind(
  p_actor_id UUID,
  p_tenant_id UUID,
  p_kratos_identity_id_hash BYTEA,
  p_device_binding_id UUID,
  p_binding_secret_hash BYTEA,
  p_app_version TEXT,
  p_runtime_version TEXT
)
RETURNS TABLE (
  actor_id UUID,
  device_binding_id UUID
)
LANGUAGE plpgsql
VOLATILE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_context_actor TEXT;
  v_context_action TEXT;
  v_context_tenant UUID;
  v_existing_actor_id UUID;
  v_existing_actor_type TEXT;
  v_existing_actor_status TEXT;
  v_pilot_outlet_count BIGINT;
  v_pilot_store_id UUID;
  v_pilot_tenant_count BIGINT;
BEGIN
  v_context_actor := NULLIF(current_setting('app.actor_id', true), '');
  v_context_action := NULLIF(current_setting('app.platform_action', true), '');
  v_context_tenant := NULLIF(current_setting('app.tenant_id', true), '')::uuid;

  IF p_actor_id IS NULL
     OR p_tenant_id IS NULL
     OR p_device_binding_id IS NULL
     OR octet_length(p_kratos_identity_id_hash) <> 32
     OR p_kratos_identity_id_hash = decode(repeat('00', 32), 'hex')
     OR octet_length(p_binding_secret_hash) <> 32
     OR p_binding_secret_hash = decode(repeat('00', 32), 'hex')
     OR length(btrim(p_app_version)) NOT BETWEEN 1 AND 64
     OR length(btrim(p_runtime_version)) NOT BETWEEN 1 AND 64
     OR v_context_tenant IS DISTINCT FROM p_tenant_id
     OR v_context_actor IS DISTINCT FROM p_actor_id::text THEN
    RAISE EXCEPTION 'customer device binding context denied'
      USING ERRCODE = '42501';
  END IF;

  -- The store table deliberately does not grant SELECT to the dedicated
  -- migration owner. Prove the configured pilot scope through the completed
  -- owner-bootstrap record and its single outlet instead. Temporarily assume
  -- the exact bootstrap RLS context, then restore the customer mutation
  -- context before writing any customer-owned rows.
  PERFORM set_config(
    'app.tenant_id',
    '00000000-0000-0000-0000-000000000000',
    true
  );
  PERFORM set_config('app.actor_id', 'service:owner-onboarding', true);
  PERFORM set_config('app.platform_action', 'owner.signup.complete', true);

  SELECT count(*)
  INTO v_pilot_tenant_count
  FROM public.initial_owner_bootstrap AS bootstrap
  WHERE bootstrap.state = 'bootstrapped';

  IF v_pilot_tenant_count = 1 THEN
    SELECT bootstrap.store_id
    INTO v_pilot_store_id
    FROM public.initial_owner_bootstrap AS bootstrap
    WHERE bootstrap.tenant_id = p_tenant_id
      AND bootstrap.state = 'bootstrapped';
  END IF;

  PERFORM set_config('app.tenant_id', p_tenant_id::text, true);
  PERFORM set_config('app.actor_id', p_actor_id::text, true);
  PERFORM set_config('app.platform_action', COALESCE(v_context_action, ''), true);

  IF v_pilot_tenant_count = 1 AND v_pilot_store_id IS NOT NULL THEN
    SELECT count(*)
    INTO v_pilot_outlet_count
    FROM public.outlet AS pilot_outlet
    WHERE pilot_outlet.tenant_id = p_tenant_id
      AND pilot_outlet.store_id = v_pilot_store_id
      AND pilot_outlet.status IN ('setup', 'active');
  END IF;

  IF v_pilot_tenant_count <> 1
     OR v_pilot_store_id IS NULL
     OR v_pilot_outlet_count <> 1 THEN
    RAISE EXCEPTION 'customer pilot tenant unavailable'
      USING ERRCODE = '42501';
  END IF;

  -- Serialize retries and concurrent first sessions for the same Kratos
  -- identity without retaining the raw identity value.
  PERFORM pg_advisory_xact_lock(
    hashtextextended(encode(p_kratos_identity_id_hash, 'hex'), 0)
  );

  INSERT INTO public.auth_actor_identity (
    actor_id,
    kratos_identity_id_hash,
    actor_type,
    status,
    created_at,
    updated_at
  ) VALUES (
    p_actor_id,
    p_kratos_identity_id_hash,
    'customer',
    'active',
    statement_timestamp(),
    statement_timestamp()
  )
  ON CONFLICT (kratos_identity_id_hash) DO NOTHING;

  SELECT identity.actor_id, identity.actor_type, identity.status
  INTO v_existing_actor_id, v_existing_actor_type, v_existing_actor_status
  FROM public.auth_actor_identity AS identity
  WHERE identity.kratos_identity_id_hash = p_kratos_identity_id_hash;

  IF v_existing_actor_id IS DISTINCT FROM p_actor_id
     OR v_existing_actor_type <> 'customer'
     OR v_existing_actor_status <> 'active' THEN
    RAISE EXCEPTION 'customer identity binding conflict'
      USING ERRCODE = '42501';
  END IF;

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
    'auth.session.context',
    'tenant_membership',
    'active',
    statement_timestamp()
  )
  ON CONFLICT DO NOTHING;

  IF EXISTS (
    SELECT 1
    FROM public.auth_device_binding AS binding
    WHERE binding.id = p_device_binding_id
      AND binding.actor_id = p_actor_id
      AND binding.client_surface = 'customer_app'
      AND binding.binding_secret_hash = p_binding_secret_hash
      AND binding.app_version = btrim(p_app_version)
      AND binding.runtime_version = btrim(p_runtime_version)
      AND binding.status = 'active'
  ) THEN
    RETURN QUERY SELECT p_actor_id, p_device_binding_id;
    RETURN;
  END IF;

  IF EXISTS (
    SELECT 1
    FROM public.auth_device_binding AS binding
    WHERE binding.id = p_device_binding_id
  ) THEN
    RAISE EXCEPTION 'customer device binding conflict'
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
    'customer_app',
    p_binding_secret_hash,
    NULL,
    'unsupported',
    btrim(p_app_version),
    btrim(p_runtime_version),
    'active',
    statement_timestamp(),
    statement_timestamp()
  );

  RETURN QUERY SELECT p_actor_id, p_device_binding_id;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.customer_app_device_bind(
  UUID, UUID, BYTEA, UUID, BYTEA, TEXT, TEXT
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.customer_app_device_bind(
  UUID, UUID, BYTEA, UUID, BYTEA, TEXT, TEXT
) TO zapna_core_runtime;

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    ALTER FUNCTION public.customer_app_device_bind(
      UUID, UUID, BYTEA, UUID, BYTEA, TEXT, TEXT
    ) OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.customer_app_device_bind(
      UUID, UUID, BYTEA, UUID, BYTEA, TEXT, TEXT
    ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.customer_app_device_bind(
      UUID, UUID, BYTEA, UUID, BYTEA, TEXT, TEXT
    ) TO zapna_core_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Customer actor and device rows are security evidence. Reverse only through a
-- separately reviewed forward migration.
