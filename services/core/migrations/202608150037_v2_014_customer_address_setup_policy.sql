-- +goose Up

-- Customer address confirmation must use the same pilot store/outlet lifecycle
-- accepted by policy configuration and policy reads. A newly bootstrapped
-- Phase 1 outlet is deliberately kept in setup until the first complete
-- customer/order journey, so requiring active here makes an otherwise valid
-- configured policy unusable.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.v2_014_confirm_customer_address(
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
   AND selected_store.status IN ('setup', 'active')
  JOIN public.outlet AS selected_outlet
    ON selected_outlet.tenant_id = policy.tenant_id
   AND selected_outlet.store_id = policy.store_id
   AND selected_outlet.outlet_id = policy.outlet_id
   AND selected_outlet.status IN ('setup', 'active')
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

-- +goose Down

-- The previous implementation is intentionally not restored. Requiring
-- status=active here contradicts the already-authoritative setup-or-active
-- policy read/configuration contract and would make rollback reintroduce the
-- production failure.
