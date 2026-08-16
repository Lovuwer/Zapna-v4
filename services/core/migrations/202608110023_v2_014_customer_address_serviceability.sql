-- +goose Up
CREATE TABLE public.outlet_delivery_policy (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  version BIGINT NOT NULL,
  center_latitude_e7 INTEGER NOT NULL,
  center_longitude_e7 INTEGER NOT NULL,
  delivery_radius_meters BIGINT NOT NULL,
  state TEXT NOT NULL,
  configured_by_actor_id TEXT NOT NULL,
  configured_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, store_id, outlet_id, version),
  CONSTRAINT outlet_delivery_policy_outlet_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT outlet_delivery_policy_version_positive CHECK (version > 0),
  CONSTRAINT outlet_delivery_policy_latitude CHECK (
    center_latitude_e7 BETWEEN -900000000 AND 900000000
  ),
  CONSTRAINT outlet_delivery_policy_longitude CHECK (
    center_longitude_e7 BETWEEN -1800000000 AND 1800000000
  ),
  CONSTRAINT outlet_delivery_policy_radius CHECK (
    delivery_radius_meters BETWEEN 100 AND 100000
  ),
  CONSTRAINT outlet_delivery_policy_state CHECK (state IN ('active', 'superseded')),
  CONSTRAINT outlet_delivery_policy_actor_not_blank CHECK (
    btrim(configured_by_actor_id) <> ''
  )
);

CREATE UNIQUE INDEX outlet_delivery_policy_one_active
  ON public.outlet_delivery_policy (tenant_id, store_id, outlet_id)
  WHERE state = 'active';

CREATE TABLE public.customer_address (
  tenant_id UUID NOT NULL,
  address_id UUID NOT NULL,
  customer_actor_id UUID NOT NULL,
  version BIGINT NOT NULL,
  label TEXT NOT NULL,
  address_line_1 TEXT NOT NULL,
  address_line_2 TEXT,
  city TEXT NOT NULL,
  state_name TEXT NOT NULL,
  postal_code TEXT NOT NULL,
  latitude_e7 INTEGER NOT NULL,
  longitude_e7 INTEGER NOT NULL,
  selected BOOLEAN NOT NULL,
  confirmed_at TIMESTAMPTZ NOT NULL,
  deleted_at TIMESTAMPTZ,
  PRIMARY KEY (tenant_id, address_id, version),
  -- V2-026 owns auth_actor_identity under a separate database authority.
  -- The authenticated session supplies this actor and the RLS policy binds
  -- every read/write to it; a cross-owner FK would require widening the
  -- dedicated migrator's authority over the identity table.
  CONSTRAINT customer_address_version_positive CHECK (version > 0),
  CONSTRAINT customer_address_label CHECK (length(label) BETWEEN 1 AND 40),
  CONSTRAINT customer_address_line_1 CHECK (length(address_line_1) BETWEEN 1 AND 180),
  CONSTRAINT customer_address_line_2 CHECK (
    address_line_2 IS NULL OR length(address_line_2) BETWEEN 1 AND 180
  ),
  CONSTRAINT customer_address_city CHECK (length(city) BETWEEN 1 AND 100),
  CONSTRAINT customer_address_state CHECK (length(state_name) BETWEEN 1 AND 100),
  CONSTRAINT customer_address_postal_code CHECK (postal_code ~ '^[0-9]{6}$'),
  CONSTRAINT customer_address_latitude CHECK (
    latitude_e7 BETWEEN -900000000 AND 900000000
  ),
  CONSTRAINT customer_address_longitude CHECK (
    longitude_e7 BETWEEN -1800000000 AND 1800000000
  )
);

CREATE UNIQUE INDEX customer_address_one_selected
  ON public.customer_address (tenant_id, customer_actor_id)
  WHERE selected AND deleted_at IS NULL;

CREATE TABLE public.customer_serviceability_decision (
  tenant_id UUID NOT NULL,
  decision_id UUID NOT NULL,
  customer_actor_id UUID NOT NULL,
  address_id UUID NOT NULL,
  address_version BIGINT NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  serviceability_version BIGINT NOT NULL,
  serviceable BOOLEAN NOT NULL,
  reason TEXT NOT NULL,
  distance_meters BIGINT NOT NULL,
  decided_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, decision_id),
  CONSTRAINT customer_serviceability_address_fk
    FOREIGN KEY (tenant_id, address_id, address_version)
    REFERENCES public.customer_address (tenant_id, address_id, version),
  CONSTRAINT customer_serviceability_policy_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id, serviceability_version)
    REFERENCES public.outlet_delivery_policy (tenant_id, store_id, outlet_id, version),
  CONSTRAINT customer_serviceability_reason CHECK (
    reason IN ('within_radius', 'outside_radius')
  ),
  CONSTRAINT customer_serviceability_distance CHECK (distance_meters >= 0),
  CONSTRAINT customer_serviceability_consistent CHECK (
    serviceable = (reason = 'within_radius')
  )
);

ALTER TABLE public.outlet_delivery_policy ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.outlet_delivery_policy FORCE ROW LEVEL SECURITY;
ALTER TABLE public.customer_address ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.customer_address FORCE ROW LEVEL SECURITY;
ALTER TABLE public.customer_serviceability_decision ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.customer_serviceability_decision FORCE ROW LEVEL SECURITY;

CREATE POLICY outlet_delivery_policy_tenant_isolation
  ON public.outlet_delivery_policy
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);

CREATE POLICY customer_address_actor_isolation
  ON public.customer_address
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
    AND customer_actor_id::TEXT = NULLIF(current_setting('app.actor_id', true), '')
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
    AND customer_actor_id::TEXT = NULLIF(current_setting('app.actor_id', true), '')
  );

CREATE POLICY customer_serviceability_actor_isolation
  ON public.customer_serviceability_decision
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
    AND customer_actor_id::TEXT = NULLIF(current_setting('app.actor_id', true), '')
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
    AND customer_actor_id::TEXT = NULLIF(current_setting('app.actor_id', true), '')
  );

REVOKE ALL ON TABLE public.outlet_delivery_policy,
  public.customer_address,
  public.customer_serviceability_decision
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

GRANT SELECT, INSERT, UPDATE ON TABLE public.outlet_delivery_policy TO zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE ON TABLE public.customer_address TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.customer_serviceability_decision TO zapna_core_runtime;
GRANT SELECT ON TABLE public.store, public.outlet TO zapna_core_runtime;

-- The authenticated owner can configure only the sole pilot store/outlet.
-- Scope comes from the transaction context and database state, never payload IDs.
-- +goose StatementBegin
CREATE FUNCTION public.v2_014_configure_outlet_delivery_policy(
  p_tenant_id UUID,
  p_actor_id UUID,
  p_expected_version BIGINT,
  p_center_latitude_e7 INTEGER,
  p_center_longitude_e7 INTEGER,
  p_delivery_radius_meters BIGINT
)
RETURNS TABLE (
  store_id UUID,
  outlet_id UUID,
  version BIGINT,
  center_latitude_e7 INTEGER,
  center_longitude_e7 INTEGER,
  delivery_radius_meters BIGINT
)
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_scope_count BIGINT;
  v_store_id UUID;
  v_outlet_id UUID;
  v_current_version BIGINT := 0;
  v_next_version BIGINT;
BEGIN
  IF p_tenant_id IS NULL
    OR p_actor_id IS NULL
    OR p_expected_version < 0
    OR p_center_latitude_e7 NOT BETWEEN -900000000 AND 900000000
    OR p_center_longitude_e7 NOT BETWEEN -1800000000 AND 1800000000
    OR p_delivery_radius_meters NOT BETWEEN 100 AND 100000
    OR p_tenant_id IS DISTINCT FROM
      NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR p_actor_id::TEXT IS DISTINCT FROM
      NULLIF(current_setting('app.actor_id', true), '')
  THEN
    RAISE EXCEPTION 'serviceability.policy_unauthorized' USING ERRCODE = '42501';
  END IF;

  PERFORM pg_advisory_xact_lock(hashtextextended(p_tenant_id::TEXT, 14));

  SELECT count(*)
  INTO v_scope_count
  FROM public.store AS selected_store
  JOIN public.outlet AS selected_outlet
    ON selected_outlet.tenant_id = selected_store.tenant_id
   AND selected_outlet.store_id = selected_store.store_id
  WHERE selected_store.tenant_id = p_tenant_id
    AND selected_store.status IN ('setup', 'active')
    AND selected_outlet.status IN ('setup', 'active');
  IF v_scope_count <> 1 THEN
    RAISE EXCEPTION 'serviceability.policy_unready' USING ERRCODE = 'P0002';
  END IF;

  SELECT selected_store.store_id, selected_outlet.outlet_id
  INTO v_store_id, v_outlet_id
  FROM public.store AS selected_store
  JOIN public.outlet AS selected_outlet
    ON selected_outlet.tenant_id = selected_store.tenant_id
   AND selected_outlet.store_id = selected_store.store_id
  WHERE selected_store.tenant_id = p_tenant_id
    AND selected_store.status IN ('setup', 'active')
    AND selected_outlet.status IN ('setup', 'active');

  SELECT policy.version
  INTO v_current_version
  FROM public.outlet_delivery_policy AS policy
  WHERE policy.tenant_id = p_tenant_id
    AND policy.store_id = v_store_id
    AND policy.outlet_id = v_outlet_id
    AND policy.state = 'active'
  FOR UPDATE;
  v_current_version := COALESCE(v_current_version, 0);
  IF v_current_version <> p_expected_version THEN
    RAISE EXCEPTION 'serviceability.policy_version_conflict' USING ERRCODE = '40001';
  END IF;
  v_next_version := v_current_version + 1;

  UPDATE public.outlet_delivery_policy
  SET state = 'superseded'
  WHERE tenant_id = p_tenant_id
    AND store_id = v_store_id
    AND outlet_id = v_outlet_id
    AND state = 'active';

  INSERT INTO public.outlet_delivery_policy (
    tenant_id, store_id, outlet_id, version,
    center_latitude_e7, center_longitude_e7,
    delivery_radius_meters, state,
    configured_by_actor_id, configured_at
  ) VALUES (
    p_tenant_id, v_store_id, v_outlet_id, v_next_version,
    p_center_latitude_e7, p_center_longitude_e7,
    p_delivery_radius_meters, 'active',
    p_actor_id::TEXT, statement_timestamp()
  );

  RETURN QUERY SELECT
    v_store_id, v_outlet_id, v_next_version,
    p_center_latitude_e7, p_center_longitude_e7,
    p_delivery_radius_meters;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_014_configure_outlet_delivery_policy(
  UUID, UUID, BIGINT, INTEGER, INTEGER, BIGINT
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.v2_014_configure_outlet_delivery_policy(
  UUID, UUID, BIGINT, INTEGER, INTEGER, BIGINT
) TO zapna_core_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.v2_014_confirm_customer_address(
  p_tenant_id UUID,
  p_customer_actor_id UUID,
  p_address_id UUID,
  p_decision_id UUID,
  p_label TEXT,
  p_address_line_1 TEXT,
  p_address_line_2 TEXT,
  p_city TEXT,
  p_state_name TEXT,
  p_postal_code TEXT,
  p_latitude_e7 INTEGER,
  p_longitude_e7 INTEGER,
  p_store_id UUID,
  p_outlet_id UUID,
  p_serviceability_version BIGINT,
  p_distance_meters BIGINT,
  p_serviceable BOOLEAN,
  p_confirmed_at TIMESTAMPTZ
)
RETURNS TABLE (
  address_id UUID,
  address_version BIGINT,
  decision_id UUID,
  serviceability_version BIGINT,
  store_id UUID,
  outlet_id UUID,
  serviceable BOOLEAN,
  reason TEXT,
  distance_meters BIGINT
)
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_reason TEXT;
BEGIN
  IF p_tenant_id IS NULL
    OR p_customer_actor_id IS NULL
    OR p_address_id IS NULL
    OR p_decision_id IS NULL
    OR p_store_id IS NULL
    OR p_outlet_id IS NULL
    OR p_serviceability_version < 1
    OR p_distance_meters < 0
    OR p_confirmed_at IS NULL
    OR p_confirmed_at > statement_timestamp()
    OR p_tenant_id IS DISTINCT FROM
      NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR p_customer_actor_id::TEXT IS DISTINCT FROM
      NULLIF(current_setting('app.actor_id', true), '')
  THEN
    RAISE EXCEPTION 'serviceability.confirm_unauthorized' USING ERRCODE = '42501';
  END IF;

  PERFORM 1
  FROM public.outlet_delivery_policy AS policy
  JOIN public.store AS selected_store
    ON selected_store.tenant_id = policy.tenant_id
   AND selected_store.store_id = policy.store_id
   AND selected_store.status = 'active'
  JOIN public.outlet AS selected_outlet
    ON selected_outlet.tenant_id = policy.tenant_id
   AND selected_outlet.store_id = policy.store_id
   AND selected_outlet.outlet_id = policy.outlet_id
   AND selected_outlet.status = 'active'
  WHERE policy.tenant_id = p_tenant_id
    AND policy.store_id = p_store_id
    AND policy.outlet_id = p_outlet_id
    AND policy.version = p_serviceability_version
    AND policy.state = 'active';
  IF NOT FOUND THEN
    RAISE EXCEPTION 'serviceability.policy_unready' USING ERRCODE = 'P0002';
  END IF;

  UPDATE public.customer_address
  SET selected = FALSE
  WHERE tenant_id = p_tenant_id
    AND customer_actor_id = p_customer_actor_id
    AND selected
    AND deleted_at IS NULL;

  INSERT INTO public.customer_address (
    tenant_id, address_id, customer_actor_id, version,
    label, address_line_1, address_line_2, city, state_name, postal_code,
    latitude_e7, longitude_e7, selected, confirmed_at
  ) VALUES (
    p_tenant_id, p_address_id, p_customer_actor_id, 1,
    btrim(p_label), btrim(p_address_line_1), NULLIF(btrim(p_address_line_2), ''),
    btrim(p_city), btrim(p_state_name), btrim(p_postal_code),
    p_latitude_e7, p_longitude_e7, TRUE, p_confirmed_at
  );

  v_reason := CASE WHEN p_serviceable THEN 'within_radius' ELSE 'outside_radius' END;
  INSERT INTO public.customer_serviceability_decision (
    tenant_id, decision_id, customer_actor_id, address_id, address_version,
    store_id, outlet_id, serviceability_version, serviceable, reason,
    distance_meters, decided_at
  ) VALUES (
    p_tenant_id, p_decision_id, p_customer_actor_id, p_address_id, 1,
    p_store_id, p_outlet_id, p_serviceability_version, p_serviceable,
    v_reason, p_distance_meters, p_confirmed_at
  );

  RETURN QUERY SELECT
    p_address_id, 1::BIGINT, p_decision_id, p_serviceability_version,
    p_store_id, p_outlet_id, p_serviceable, v_reason, p_distance_meters;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_014_confirm_customer_address(
  UUID, UUID, UUID, UUID, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT,
  INTEGER, INTEGER, UUID, UUID, BIGINT, BIGINT, BOOLEAN, TIMESTAMPTZ
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.v2_014_confirm_customer_address(
  UUID, UUID, UUID, UUID, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT,
  INTEGER, INTEGER, UUID, UUID, BIGINT, BIGINT, BOOLEAN, TIMESTAMPTZ
) TO zapna_core_runtime;

-- Every newly enrolled customer gets only the exact Phase 1 customer leaves.
-- This is called explicitly in the same transaction as customer_app_device_bind.
-- A trigger on the separately owned auth table would violate the dedicated
-- migration-authority boundary and make clean deployments unreproducible.
-- +goose StatementBegin
CREATE FUNCTION public.v2_014_grant_customer_phase1_capabilities(
  p_actor_id UUID,
  p_tenant_id UUID
)
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_context_tenant UUID;
  v_context_actor TEXT;
  v_capability TEXT;
BEGIN
  v_context_tenant := NULLIF(current_setting('app.tenant_id', true), '')::UUID;
  v_context_actor := NULLIF(current_setting('app.actor_id', true), '');
  IF p_actor_id IS NULL
     OR p_tenant_id IS NULL
     OR v_context_tenant IS DISTINCT FROM p_tenant_id
     OR v_context_actor IS DISTINCT FROM p_actor_id::text THEN
    RAISE EXCEPTION 'customer capability context denied' USING ERRCODE = '42501';
  END IF;
  FOREACH v_capability IN ARRAY ARRAY[
    'catalog.read',
    'customer.address.read',
    'customer.address.write',
    'customer.serviceability.read',
    'customer.cart.read',
    'customer.cart.replace',
    'customer.checkout.preview',
    'customer.order.admit',
    'customer.order.read'
  ] LOOP
    INSERT INTO public.auth_actor_capability (
      actor_id, tenant_id, capability, source, status, granted_at
    ) VALUES (
      p_actor_id, p_tenant_id, v_capability,
      'tenant_membership', 'active', statement_timestamp()
    )
    ON CONFLICT DO NOTHING;
  END LOOP;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_014_grant_customer_phase1_capabilities(
  UUID, UUID
)
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.v2_014_grant_customer_phase1_capabilities(
  UUID, UUID
) TO zapna_core_runtime;

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    ALTER FUNCTION public.v2_014_grant_customer_phase1_capabilities(
      UUID, UUID
    ) OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.v2_014_grant_customer_phase1_capabilities(
      UUID, UUID
    ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.v2_014_grant_customer_phase1_capabilities(
      UUID, UUID
    ) TO zapna_core_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS public.v2_014_grant_customer_phase1_capabilities(
  UUID, UUID
);
DROP FUNCTION IF EXISTS public.v2_014_configure_outlet_delivery_policy(
  UUID, UUID, BIGINT, INTEGER, INTEGER, BIGINT
);
DROP FUNCTION IF EXISTS public.v2_014_confirm_customer_address(
  UUID, UUID, UUID, UUID, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT,
  INTEGER, INTEGER, UUID, UUID, BIGINT, BIGINT, BOOLEAN, TIMESTAMPTZ
);
DROP TABLE IF EXISTS public.customer_serviceability_decision;
DROP TABLE IF EXISTS public.customer_address;
DROP TABLE IF EXISTS public.outlet_delivery_policy;
