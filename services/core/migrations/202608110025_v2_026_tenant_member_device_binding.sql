-- +goose Up
-- Picker, rider, and non-owner operator clients use the same tenant-member
-- identity/device authority. Enrollment remains bound to the exact leaf
-- capability for the requested surface; a display role is never sufficient.

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.tenant_member_device_bind(
  p_actor_id UUID,
  p_tenant_id UUID,
  p_device_binding_id UUID,
  p_binding_secret_hash BYTEA,
  p_client_surface TEXT,
  p_app_version TEXT,
  p_runtime_version TEXT
)
RETURNS UUID
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_context_tenant UUID;
  v_context_actor TEXT;
  v_required_capability TEXT;
  v_is_owner BOOLEAN;
BEGIN
  v_context_tenant := NULLIF(current_setting('app.tenant_id', true), '')::uuid;
  v_context_actor := NULLIF(current_setting('app.actor_id', true), '');

  IF p_actor_id IS NULL
     OR p_tenant_id IS NULL
     OR p_device_binding_id IS NULL
     OR octet_length(p_binding_secret_hash) <> 32
     OR length(btrim(p_app_version)) NOT BETWEEN 1 AND 64
     OR length(btrim(p_runtime_version)) NOT BETWEEN 1 AND 64
     OR p_client_surface NOT IN ('operator_web', 'picker_app', 'rider_app')
     OR v_context_tenant IS DISTINCT FROM p_tenant_id
     OR v_context_actor IS DISTINCT FROM p_actor_id::text THEN
    RAISE EXCEPTION 'tenant member device binding context denied'
      USING ERRCODE = '42501';
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM public.auth_actor_identity AS identity
    WHERE identity.actor_id = p_actor_id
      AND identity.actor_type = 'tenant_member'
      AND identity.status = 'active'
  ) THEN
    RAISE EXCEPTION 'tenant member device binding identity denied'
      USING ERRCODE = '42501';
  END IF;

  SELECT EXISTS (
    SELECT 1
    FROM public.auth_actor_capability AS capability
    WHERE capability.actor_id = p_actor_id
      AND capability.tenant_id = p_tenant_id
      AND capability.capability = 'operator.owner'
      AND capability.source = 'tenant_membership'
      AND capability.status = 'active'
      AND capability.case_id IS NULL
      AND (
        capability.expires_at IS NULL
        OR capability.expires_at > statement_timestamp()
      )
  ) INTO v_is_owner;

  IF p_client_surface = 'operator_web' AND v_is_owner THEN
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
      'operator.order.read',
      'tenant_membership',
      'active',
      statement_timestamp()
    )
    ON CONFLICT DO NOTHING;
  END IF;

  v_required_capability := CASE p_client_surface
    WHEN 'operator_web' THEN 'operator.order.read'
    WHEN 'picker_app' THEN 'picker.task.read'
    WHEN 'rider_app' THEN 'rider.delivery.read'
    ELSE NULL
  END;

  IF NOT EXISTS (
    SELECT 1
    FROM public.auth_actor_capability AS capability
    WHERE capability.actor_id = p_actor_id
      AND capability.tenant_id = p_tenant_id
      AND capability.capability = v_required_capability
      AND capability.source = 'tenant_membership'
      AND capability.status = 'active'
      AND capability.case_id IS NULL
      AND (
        capability.expires_at IS NULL
        OR capability.expires_at > statement_timestamp()
      )
  ) THEN
    RAISE EXCEPTION 'tenant member device binding capability denied'
      USING ERRCODE = '42501';
  END IF;

  IF EXISTS (
    SELECT 1
    FROM public.auth_device_binding AS binding
    WHERE binding.id = p_device_binding_id
      AND binding.actor_id = p_actor_id
      AND binding.client_surface = p_client_surface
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
    RAISE EXCEPTION 'tenant member device binding conflict'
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
    p_client_surface,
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

REVOKE ALL ON FUNCTION public.tenant_member_device_bind(
  UUID, UUID, UUID, BYTEA, TEXT, TEXT, TEXT
) FROM PUBLIC, zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.tenant_member_device_bind(
  UUID, UUID, UUID, BYTEA, TEXT, TEXT, TEXT
) TO zapna_core_runtime;

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    ALTER FUNCTION public.tenant_member_device_bind(
      UUID, UUID, UUID, BYTEA, TEXT, TEXT, TEXT
    ) OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.tenant_member_device_bind(
      UUID, UUID, UUID, BYTEA, TEXT, TEXT, TEXT
    ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.tenant_member_device_bind(
      UUID, UUID, UUID, BYTEA, TEXT, TEXT, TEXT
    ) TO zapna_core_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Device bindings are authentication evidence. Reverse only through a
-- separately reviewed forward migration.
