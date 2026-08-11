-- +goose Up
CREATE TABLE public.phase1_staff_assignment (
  tenant_id UUID NOT NULL,
  staff_actor_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  role TEXT NOT NULL,
  kratos_identity_id_hash BYTEA NOT NULL,
  phone_hmac BYTEA NOT NULL,
  status TEXT NOT NULL,
  created_by_actor_id TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, staff_actor_id),
  CONSTRAINT phase1_staff_assignment_role_check
    CHECK (role IN ('operator', 'picker', 'rider')),
  CONSTRAINT phase1_staff_assignment_status_check
    CHECK (status IN ('active', 'disabled')),
  CONSTRAINT phase1_staff_assignment_identity_hash_check
    CHECK (octet_length(kratos_identity_id_hash) = 32),
  CONSTRAINT phase1_staff_assignment_phone_hmac_check
    CHECK (octet_length(phone_hmac) = 32),
  CONSTRAINT phase1_staff_assignment_creator_check
    CHECK (created_by_actor_id = 'service:pilot-staff-provisioning')
);

CREATE UNIQUE INDEX phase1_staff_assignment_identity_unique
  ON public.phase1_staff_assignment (kratos_identity_id_hash);
CREATE UNIQUE INDEX phase1_staff_assignment_phone_unique
  ON public.phase1_staff_assignment (tenant_id, phone_hmac);
CREATE INDEX phase1_staff_assignment_outlet_role
  ON public.phase1_staff_assignment (tenant_id, store_id, outlet_id, role, status);

CREATE TABLE public.phase1_staff_provision_request (
  tenant_id UUID NOT NULL,
  idempotency_key_hash BYTEA NOT NULL,
  request_hash BYTEA NOT NULL,
  staff_actor_id UUID NOT NULL,
  completed_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, idempotency_key_hash),
  CONSTRAINT phase1_staff_provision_key_hash_check
    CHECK (octet_length(idempotency_key_hash) = 32),
  CONSTRAINT phase1_staff_provision_request_hash_check
    CHECK (octet_length(request_hash) = 32)
);

ALTER TABLE public.phase1_staff_assignment ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.phase1_staff_assignment FORCE ROW LEVEL SECURITY;
ALTER TABLE public.phase1_staff_provision_request ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.phase1_staff_provision_request FORCE ROW LEVEL SECURITY;

CREATE POLICY phase1_staff_assignment_scope
  ON public.phase1_staff_assignment
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR NULLIF(current_setting('app.tenant_id', true), '')::UUID =
      '00000000-0000-0000-0000-000000000000'::UUID
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR NULLIF(current_setting('app.tenant_id', true), '')::UUID =
      '00000000-0000-0000-0000-000000000000'::UUID
  );

CREATE POLICY phase1_staff_provision_request_scope
  ON public.phase1_staff_provision_request
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR NULLIF(current_setting('app.tenant_id', true), '')::UUID =
      '00000000-0000-0000-0000-000000000000'::UUID
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR NULLIF(current_setting('app.tenant_id', true), '')::UUID =
      '00000000-0000-0000-0000-000000000000'::UUID
  );

REVOKE ALL ON TABLE public.phase1_staff_assignment
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON TABLE public.phase1_staff_provision_request
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

-- Store and outlet can have distinct migration owners during the staged
-- ownership cutover. Each boolean helper is therefore bound to exactly one
-- relation owner and exposes no row data or mutation.
CREATE FUNCTION public.v2_013_phase1_staff_store_available(
  p_tenant_id UUID,
  p_store_id UUID
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
  SELECT EXISTS (
    SELECT 1
    FROM public.store AS supermarket
    WHERE supermarket.tenant_id = p_tenant_id
      AND supermarket.store_id = p_store_id
      AND supermarket.status IN ('setup', 'active')
  )
$$;

REVOKE ALL ON FUNCTION public.v2_013_phase1_staff_store_available(
  UUID, UUID
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

CREATE FUNCTION public.v2_013_phase1_staff_outlet_available(
  p_tenant_id UUID,
  p_store_id UUID,
  p_outlet_id UUID
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
  SELECT EXISTS (
    SELECT 1
    FROM public.outlet AS outlet
    WHERE outlet.tenant_id = p_tenant_id
      AND outlet.store_id = p_store_id
      AND outlet.outlet_id = p_outlet_id
      AND outlet.status IN ('setup', 'active')
  )
$$;

REVOKE ALL ON FUNCTION public.v2_013_phase1_staff_outlet_available(
  UUID, UUID, UUID
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

-- +goose StatementBegin
CREATE FUNCTION public.v2_013_provision_phase1_staff(
  p_tenant_id UUID,
  p_store_id UUID,
  p_outlet_id UUID,
  p_staff_actor_id UUID,
  p_kratos_identity_id_hash BYTEA,
  p_phone_hmac BYTEA,
  p_role TEXT,
  p_idempotency_key_hash BYTEA,
  p_request_hash BYTEA
)
RETURNS TABLE (
  staff_actor_id UUID,
  replayed BOOLEAN
)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_context_tenant UUID;
  v_context_actor TEXT;
  v_context_action TEXT;
  v_previous_tenant TEXT;
  v_existing_request public.phase1_staff_provision_request%ROWTYPE;
  v_existing_assignment public.phase1_staff_assignment%ROWTYPE;
  v_capability TEXT;
BEGIN
  v_context_tenant := NULLIF(current_setting('app.tenant_id', true), '')::UUID;
  v_context_actor := NULLIF(current_setting('app.actor_id', true), '');
  v_context_action := NULLIF(current_setting('app.platform_action', true), '');
  IF p_tenant_id IS NULL
     OR p_store_id IS NULL
     OR p_outlet_id IS NULL
     OR p_staff_actor_id IS NULL
     OR octet_length(p_kratos_identity_id_hash) <> 32
     OR octet_length(p_phone_hmac) <> 32
     OR octet_length(p_idempotency_key_hash) <> 32
     OR octet_length(p_request_hash) <> 32
     OR p_role NOT IN ('operator', 'picker', 'rider')
     OR v_context_tenant IS DISTINCT FROM
       '00000000-0000-0000-0000-000000000000'::UUID
     OR v_context_actor <> 'service:pilot-staff-provisioning'
     OR v_context_action <> 'staff.provision.phase1' THEN
    RAISE EXCEPTION 'phase1 staff provisioning authority denied'
      USING ERRCODE = '42501';
  END IF;

  SELECT request.*
  INTO v_existing_request
  FROM public.phase1_staff_provision_request AS request
  WHERE request.tenant_id = p_tenant_id
    AND request.idempotency_key_hash = p_idempotency_key_hash
  FOR UPDATE;
  IF FOUND THEN
    IF v_existing_request.request_hash <> p_request_hash THEN
      RAISE EXCEPTION 'phase1 staff provisioning idempotency conflict'
        USING ERRCODE = '23505';
    END IF;
    RETURN QUERY SELECT v_existing_request.staff_actor_id, TRUE;
    RETURN;
  END IF;

  SELECT assignment.*
  INTO v_existing_assignment
  FROM public.phase1_staff_assignment AS assignment
  WHERE assignment.tenant_id = p_tenant_id
    AND assignment.phone_hmac = p_phone_hmac
  FOR UPDATE;
  IF FOUND THEN
    IF v_existing_assignment.staff_actor_id <> p_staff_actor_id
       OR v_existing_assignment.store_id <> p_store_id
       OR v_existing_assignment.outlet_id <> p_outlet_id
       OR v_existing_assignment.role <> p_role
       OR v_existing_assignment.kratos_identity_id_hash <>
          p_kratos_identity_id_hash
       OR v_existing_assignment.status <> 'active' THEN
      RAISE EXCEPTION 'phase1 staff phone assignment conflict'
        USING ERRCODE = '23505';
    END IF;
    INSERT INTO public.phase1_staff_provision_request (
      tenant_id, idempotency_key_hash, request_hash, staff_actor_id, completed_at
    ) VALUES (
      p_tenant_id, p_idempotency_key_hash, p_request_hash,
      p_staff_actor_id, statement_timestamp()
    );
    RETURN QUERY SELECT p_staff_actor_id, TRUE;
    RETURN;
  END IF;

  v_previous_tenant := current_setting('app.tenant_id', true);
  PERFORM set_config('app.tenant_id', p_tenant_id::TEXT, true);

  IF NOT public.v2_013_phase1_staff_store_available(p_tenant_id, p_store_id)
     OR NOT public.v2_013_phase1_staff_outlet_available(
       p_tenant_id,
       p_store_id,
       p_outlet_id
     ) THEN
    RAISE EXCEPTION 'phase1 staff outlet unavailable'
      USING ERRCODE = 'P0002';
  END IF;

  INSERT INTO public.auth_actor_identity (
    actor_id,
    kratos_identity_id_hash,
    actor_type,
    status,
    created_at,
    updated_at
  ) VALUES (
    p_staff_actor_id,
    p_kratos_identity_id_hash,
    'tenant_member',
    'active',
    statement_timestamp(),
    statement_timestamp()
  );

  INSERT INTO public.phase1_staff_assignment (
    tenant_id,
    staff_actor_id,
    store_id,
    outlet_id,
    role,
    kratos_identity_id_hash,
    phone_hmac,
    status,
    created_by_actor_id,
    created_at,
    updated_at
  ) VALUES (
    p_tenant_id,
    p_staff_actor_id,
    p_store_id,
    p_outlet_id,
    p_role,
    p_kratos_identity_id_hash,
    p_phone_hmac,
    'active',
    'service:pilot-staff-provisioning',
    statement_timestamp(),
    statement_timestamp()
  );

  FOREACH v_capability IN ARRAY (CASE p_role
    WHEN 'operator' THEN ARRAY[
      'import.parser.parse.start',
      'import.parser.parse.read',
      'upload.request',
      'upload.finalize.request',
      'upload.metadata_read',
      'mapping.run.create',
      'mapping.run.read',
      'mapping.suggestion.review',
      'mapping.profile.create',
      'mapping.profile.read',
      'catalog.import.run.create',
      'catalog.import.run.read',
      'catalog.import.validate',
      'catalog.import.decision.write',
      'catalog.import.approve',
      'catalog.import.apply',
      'catalog.import.repair',
      'commercial.configuration.read',
      'commercial.configuration.activate',
      'operator.order.read'
    ]
    WHEN 'picker' THEN ARRAY[
      'picker.task.read',
      'picker.task.claim',
      'picker.task.update',
      'picker.task.pack'
    ]
    WHEN 'rider' THEN ARRAY[
      'rider.delivery.read',
      'rider.delivery.claim',
      'rider.delivery.update',
      'rider.delivery.pickup',
      'rider.delivery.cod.collect',
      'rider.delivery.deliver',
      'rider.delivery.fail'
    ]
    ELSE ARRAY[]::TEXT[]
  END) LOOP
    INSERT INTO public.auth_actor_capability (
      actor_id,
      tenant_id,
      capability,
      source,
      status,
      granted_at
    ) VALUES (
      p_staff_actor_id,
      p_tenant_id,
      v_capability,
      'tenant_membership',
      'active',
      statement_timestamp()
    )
    ON CONFLICT DO NOTHING;
  END LOOP;

  INSERT INTO public.phase1_staff_provision_request (
    tenant_id, idempotency_key_hash, request_hash, staff_actor_id, completed_at
  ) VALUES (
    p_tenant_id, p_idempotency_key_hash, p_request_hash,
    p_staff_actor_id, statement_timestamp()
  );

  PERFORM set_config('app.tenant_id', COALESCE(v_previous_tenant, ''), true);
  RETURN QUERY SELECT p_staff_actor_id, FALSE;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_013_provision_phase1_staff(
  UUID, UUID, UUID, UUID, BYTEA, BYTEA, TEXT, BYTEA, BYTEA
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.v2_013_provision_phase1_staff(
  UUID, UUID, UUID, UUID, BYTEA, BYTEA, TEXT, BYTEA, BYTEA
) TO zapna_core_runtime;

-- +goose StatementBegin
DO $$
DECLARE
  v_store_owner TEXT;
  v_outlet_owner TEXT;
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    SELECT pg_catalog.pg_get_userbyid(relation.relowner)
    INTO v_store_owner
    FROM pg_catalog.pg_class AS relation
    WHERE relation.oid = 'public.store'::pg_catalog.regclass;
    SELECT pg_catalog.pg_get_userbyid(relation.relowner)
    INTO v_outlet_owner
    FROM pg_catalog.pg_class AS relation
    WHERE relation.oid = 'public.outlet'::pg_catalog.regclass;
    IF v_store_owner IS NULL OR v_outlet_owner IS NULL THEN
      RAISE EXCEPTION 'phase1 staff catalog authority mismatch';
    END IF;
    EXECUTE pg_catalog.format(
      'ALTER FUNCTION public.v2_013_phase1_staff_store_available(UUID, UUID) OWNER TO %I',
      v_store_owner
    );
    REVOKE ALL ON FUNCTION public.v2_013_phase1_staff_store_available(
      UUID, UUID
    ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.v2_013_phase1_staff_store_available(
      UUID, UUID
    ) TO zapna_core_owner;
    EXECUTE pg_catalog.format(
      'ALTER FUNCTION public.v2_013_phase1_staff_outlet_available(UUID, UUID, UUID) OWNER TO %I',
      v_outlet_owner
    );
    REVOKE ALL ON FUNCTION public.v2_013_phase1_staff_outlet_available(
      UUID, UUID, UUID
    ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.v2_013_phase1_staff_outlet_available(
      UUID, UUID, UUID
    ) TO zapna_core_owner;
    ALTER FUNCTION public.v2_013_provision_phase1_staff(
      UUID, UUID, UUID, UUID, BYTEA, BYTEA, TEXT, BYTEA, BYTEA
    ) OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.v2_013_provision_phase1_staff(
      UUID, UUID, UUID, UUID, BYTEA, BYTEA, TEXT, BYTEA, BYTEA
    ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.v2_013_provision_phase1_staff(
      UUID, UUID, UUID, UUID, BYTEA, BYTEA, TEXT, BYTEA, BYTEA
    ) TO zapna_core_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Staff identity and capability evidence is retained. Reverse through a
-- separately reviewed forward migration.
