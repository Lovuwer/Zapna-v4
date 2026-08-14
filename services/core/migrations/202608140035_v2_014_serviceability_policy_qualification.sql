-- +goose Up
-- Qualify the active-policy update against the PL/pgSQL output-column names.
-- The original V2-014 function used unqualified store_id/outlet_id predicates;
-- PostgreSQL therefore rejected the first owner configuration as ambiguous.

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.v2_014_configure_outlet_delivery_policy(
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

  UPDATE public.outlet_delivery_policy AS existing_policy
  SET state = 'superseded'
  WHERE existing_policy.tenant_id = p_tenant_id
    AND existing_policy.store_id = v_store_id
    AND existing_policy.outlet_id = v_outlet_id
    AND existing_policy.state = 'active';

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

-- +goose Down
-- The prior function is not restored because its unqualified predicates make
-- the owner configuration path non-executable. Reverse through a separately
-- reviewed forward migration.
