-- +goose Up
-- The Phase 1 pilot has exactly one authenticated tenant, store, and outlet.
-- Persist only the minimum facts needed to operate that outlet. Phone and
-- address values are PII and must never be copied into audit safe-diffs.

CREATE TABLE public.phase1_store_settings (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  version BIGINT NOT NULL,
  legal_name TEXT NOT NULL,
  support_phone_e164 TEXT NOT NULL,
  address_line_1 TEXT NOT NULL,
  address_line_2 TEXT,
  city TEXT NOT NULL,
  state_name TEXT NOT NULL,
  postal_code TEXT NOT NULL,
  time_zone TEXT NOT NULL,
  opens_at_local TIME NOT NULL,
  closes_at_local TIME NOT NULL,
  configured_by_actor_id TEXT NOT NULL,
  configured_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (tenant_id, store_id, outlet_id),
  CONSTRAINT phase1_store_settings_outlet_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT phase1_store_settings_version_positive
    CHECK (version > 0),
  CONSTRAINT phase1_store_settings_legal_name
    CHECK (length(legal_name) BETWEEN 1 AND 160),
  CONSTRAINT phase1_store_settings_support_phone
    CHECK (support_phone_e164 ~ '^\+91[6-9][0-9]{9}$'),
  CONSTRAINT phase1_store_settings_address_line_1
    CHECK (length(address_line_1) BETWEEN 1 AND 180),
  CONSTRAINT phase1_store_settings_address_line_2
    CHECK (address_line_2 IS NULL OR length(address_line_2) BETWEEN 1 AND 180),
  CONSTRAINT phase1_store_settings_city
    CHECK (length(city) BETWEEN 1 AND 100),
  CONSTRAINT phase1_store_settings_state
    CHECK (length(state_name) BETWEEN 1 AND 100),
  CONSTRAINT phase1_store_settings_postal_code
    CHECK (postal_code ~ '^[0-9]{6}$'),
  CONSTRAINT phase1_store_settings_time_zone
    CHECK (time_zone = 'Asia/Kolkata'),
  CONSTRAINT phase1_store_settings_daily_hours
    CHECK (opens_at_local <> closes_at_local),
  CONSTRAINT phase1_store_settings_actor
    CHECK (btrim(configured_by_actor_id) <> '')
);

ALTER TABLE public.phase1_store_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.phase1_store_settings FORCE ROW LEVEL SECURITY;

CREATE POLICY phase1_store_settings_tenant_isolation
  ON public.phase1_store_settings
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID);

REVOKE ALL ON TABLE public.phase1_store_settings
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT SELECT, INSERT, UPDATE ON TABLE public.phase1_store_settings
  TO zapna_core_runtime;

-- Scope is resolved from the tenant transaction and the one-outlet invariant.
-- No store or outlet identifier is accepted from the client.
-- +goose StatementBegin
CREATE FUNCTION public.v2_013_upsert_phase1_store_settings(
  p_tenant_id UUID,
  p_actor_id UUID,
  p_expected_version BIGINT,
  p_legal_name TEXT,
  p_support_phone_e164 TEXT,
  p_address_line_1 TEXT,
  p_address_line_2 TEXT,
  p_city TEXT,
  p_state_name TEXT,
  p_postal_code TEXT,
  p_time_zone TEXT,
  p_opens_at_local TIME,
  p_closes_at_local TIME
)
RETURNS TABLE (
  store_id UUID,
  outlet_id UUID,
  version BIGINT,
  legal_name TEXT,
  support_phone_e164 TEXT,
  address_line_1 TEXT,
  address_line_2 TEXT,
  city TEXT,
  state_name TEXT,
  postal_code TEXT,
  time_zone TEXT,
  opens_at_local TEXT,
  closes_at_local TEXT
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
    OR length(btrim(p_legal_name)) NOT BETWEEN 1 AND 160
    OR btrim(p_support_phone_e164) !~ '^\+91[6-9][0-9]{9}$'
    OR length(btrim(p_address_line_1)) NOT BETWEEN 1 AND 180
    OR (NULLIF(btrim(p_address_line_2), '') IS NOT NULL
      AND length(btrim(p_address_line_2)) > 180)
    OR length(btrim(p_city)) NOT BETWEEN 1 AND 100
    OR length(btrim(p_state_name)) NOT BETWEEN 1 AND 100
    OR btrim(p_postal_code) !~ '^[0-9]{6}$'
    OR p_time_zone <> 'Asia/Kolkata'
    OR p_opens_at_local IS NULL
    OR p_closes_at_local IS NULL
    OR p_opens_at_local = p_closes_at_local
    OR p_tenant_id IS DISTINCT FROM
      NULLIF(current_setting('app.tenant_id', true), '')::UUID
    OR p_actor_id::TEXT IS DISTINCT FROM
      NULLIF(current_setting('app.actor_id', true), '')
  THEN
    RAISE EXCEPTION 'store_settings.unauthorized' USING ERRCODE = '42501';
  END IF;

  PERFORM pg_advisory_xact_lock(hashtextextended(p_tenant_id::TEXT, 13));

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
    RAISE EXCEPTION 'store_settings.scope_unready' USING ERRCODE = 'P0002';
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

  SELECT settings.version
  INTO v_current_version
  FROM public.phase1_store_settings AS settings
  WHERE settings.tenant_id = p_tenant_id
    AND settings.store_id = v_store_id
    AND settings.outlet_id = v_outlet_id
  FOR UPDATE;
  v_current_version := COALESCE(v_current_version, 0);
  IF v_current_version <> p_expected_version THEN
    RAISE EXCEPTION 'store_settings.version_conflict' USING ERRCODE = '40001';
  END IF;
  v_next_version := v_current_version + 1;

  INSERT INTO public.phase1_store_settings (
    tenant_id, store_id, outlet_id, version,
    legal_name, support_phone_e164,
    address_line_1, address_line_2, city, state_name, postal_code,
    time_zone, opens_at_local, closes_at_local,
    configured_by_actor_id, configured_at
  ) VALUES (
    p_tenant_id, v_store_id, v_outlet_id, v_next_version,
    btrim(p_legal_name), btrim(p_support_phone_e164),
    btrim(p_address_line_1), NULLIF(btrim(p_address_line_2), ''),
    btrim(p_city), btrim(p_state_name), btrim(p_postal_code),
    p_time_zone, p_opens_at_local, p_closes_at_local,
    p_actor_id::TEXT, statement_timestamp()
  )
  ON CONFLICT (tenant_id, store_id, outlet_id) DO UPDATE
  SET version = EXCLUDED.version,
      legal_name = EXCLUDED.legal_name,
      support_phone_e164 = EXCLUDED.support_phone_e164,
      address_line_1 = EXCLUDED.address_line_1,
      address_line_2 = EXCLUDED.address_line_2,
      city = EXCLUDED.city,
      state_name = EXCLUDED.state_name,
      postal_code = EXCLUDED.postal_code,
      time_zone = EXCLUDED.time_zone,
      opens_at_local = EXCLUDED.opens_at_local,
      closes_at_local = EXCLUDED.closes_at_local,
      configured_by_actor_id = EXCLUDED.configured_by_actor_id,
      configured_at = EXCLUDED.configured_at;

  RETURN QUERY
  SELECT
    v_store_id,
    v_outlet_id,
    v_next_version,
    btrim(p_legal_name),
    btrim(p_support_phone_e164),
    btrim(p_address_line_1),
    NULLIF(btrim(p_address_line_2), ''),
    btrim(p_city),
    btrim(p_state_name),
    btrim(p_postal_code),
    p_time_zone,
    to_char(p_opens_at_local, 'HH24:MI'),
    to_char(p_closes_at_local, 'HH24:MI');
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_013_upsert_phase1_store_settings(
  UUID, UUID, BIGINT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TIME, TIME
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.v2_013_upsert_phase1_store_settings(
  UUID, UUID, BIGINT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TIME, TIME
) TO zapna_core_runtime;

-- +goose Down
-- Store settings are durable pilot business facts. Reverse through a separately
-- reviewed forward migration rather than deleting customer-facing PII.
