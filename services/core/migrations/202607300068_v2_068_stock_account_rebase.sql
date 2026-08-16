-- +goose Up
CREATE TABLE public.listing_stock_account (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  listing_id UUID NOT NULL,
  imported_on_hand BIGINT NOT NULL DEFAULT 0,
  active_unfulfilled_commitments BIGINT NOT NULL DEFAULT 0,
  fulfilled_consumption_after_source_observed_at BIGINT NOT NULL DEFAULT 0,
  available_to_sell BIGINT NOT NULL DEFAULT 0,
  source_observed_at TIMESTAMPTZ,
  source_provenance_kind TEXT,
  source_provenance_hash TEXT,
  source_fact_id TEXT,
  source_version BIGINT,
  online_suppressed_at TIMESTAMPTZ,
  online_suppression_reason TEXT,
  online_suppression_source_producer TEXT,
  online_suppression_source_fact_id TEXT,
  version BIGINT NOT NULL DEFAULT 1,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, listing_id),
  CONSTRAINT listing_stock_account_listing_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, listing_id)
    REFERENCES public.listing (tenant_id, store_id, outlet_id, listing_id),
  CONSTRAINT listing_stock_account_counts_nonnegative_check CHECK (
    imported_on_hand >= 0
    AND active_unfulfilled_commitments >= 0
    AND fulfilled_consumption_after_source_observed_at >= 0
    AND available_to_sell >= 0
  ),
  CONSTRAINT listing_stock_account_available_bounded_check CHECK (
    available_to_sell <= imported_on_hand
  ),
  CONSTRAINT listing_stock_account_source_complete_check CHECK (
    (
      source_observed_at IS NULL
      AND source_provenance_kind IS NULL
      AND source_provenance_hash IS NULL
      AND source_fact_id IS NULL
      AND source_version IS NULL
    )
    OR
    (
      source_observed_at IS NOT NULL
      AND source_provenance_kind IN (
        'source_field',
        'source_export_metadata',
        'operator_attested'
      )
      AND source_provenance_hash ~ '^sha256:[0-9a-f]{64}$'
      AND source_fact_id ~ '^[A-Za-z0-9][A-Za-z0-9:._-]{0,255}$'
      AND source_version > 0
    )
  ),
  CONSTRAINT listing_stock_account_suppression_complete_check CHECK (
    (
      online_suppressed_at IS NULL
      AND online_suppression_reason IS NULL
      AND online_suppression_source_producer IS NULL
      AND online_suppression_source_fact_id IS NULL
    )
    OR
    (
      online_suppressed_at IS NOT NULL
      AND online_suppression_reason = 'picker_unavailable'
      AND online_suppression_source_producer ~ '^[A-Za-z0-9][A-Za-z0-9:._-]{0,127}$'
      AND online_suppression_source_fact_id ~ '^[A-Za-z0-9][A-Za-z0-9:._-]{0,255}$'
    )
  ),
  CONSTRAINT listing_stock_account_version_positive_check CHECK (version > 0)
);

CREATE TABLE public.stock_overcommitment_exception (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  exception_id UUID NOT NULL,
  listing_id UUID NOT NULL,
  source_fact_id TEXT NOT NULL,
  source_provenance_hash TEXT NOT NULL,
  imported_on_hand BIGINT NOT NULL,
  active_unfulfilled_commitments BIGINT NOT NULL,
  fulfilled_consumption_after_source_observed_at BIGINT NOT NULL,
  detected_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, exception_id),
  CONSTRAINT stock_overcommitment_exception_account_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, listing_id)
    REFERENCES public.listing_stock_account (tenant_id, store_id, outlet_id, listing_id),
  CONSTRAINT stock_overcommitment_exception_source_unique
    UNIQUE (tenant_id, store_id, outlet_id, listing_id, source_fact_id),
  CONSTRAINT stock_overcommitment_exception_source_fact_check
    CHECK (source_fact_id ~ '^[A-Za-z0-9][A-Za-z0-9:._-]{0,255}$'),
  CONSTRAINT stock_overcommitment_exception_provenance_hash_check
    CHECK (source_provenance_hash ~ '^sha256:[0-9a-f]{64}$'),
  CONSTRAINT stock_overcommitment_exception_counts_nonnegative_check CHECK (
    imported_on_hand >= 0
    AND active_unfulfilled_commitments >= 0
    AND fulfilled_consumption_after_source_observed_at >= 0
  ),
  CONSTRAINT stock_overcommitment_exception_is_overcommitted_check CHECK (
    active_unfulfilled_commitments
      + fulfilled_consumption_after_source_observed_at
      > imported_on_hand
  )
);

CREATE INDEX listing_stock_account_source_fact_idx
  ON public.listing_stock_account (
    tenant_id,
    store_id,
    outlet_id,
    source_fact_id
  )
  WHERE source_fact_id IS NOT NULL;

CREATE INDEX stock_overcommitment_exception_listing_detected_idx
  ON public.stock_overcommitment_exception (
    tenant_id,
    store_id,
    outlet_id,
    listing_id,
    detected_at DESC
  );

ALTER TABLE public.listing_stock_account ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.listing_stock_account FORCE ROW LEVEL SECURITY;
ALTER TABLE public.stock_overcommitment_exception ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.stock_overcommitment_exception FORCE ROW LEVEL SECURITY;

CREATE POLICY listing_stock_account_tenant_isolation
  ON public.listing_stock_account
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
  );

CREATE POLICY stock_overcommitment_exception_tenant_isolation
  ON public.stock_overcommitment_exception
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::UUID
  );

REVOKE ALL ON TABLE public.listing_stock_account
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON TABLE public.stock_overcommitment_exception
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT SELECT, INSERT, UPDATE ON TABLE public.listing_stock_account
  TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.stock_overcommitment_exception
  TO zapna_core_runtime;

-- +goose StatementBegin
CREATE FUNCTION public.v2_068_reject_overcommitment_exception_mutation()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
BEGIN
  RAISE EXCEPTION 'stock_overcommitment_exception is immutable'
    USING
      ERRCODE = '23514',
      CONSTRAINT = 'stock_overcommitment_exception_immutable';
END
$$;
-- +goose StatementEnd

CREATE TRIGGER stock_overcommitment_exception_immutable
BEFORE UPDATE OR DELETE ON public.stock_overcommitment_exception
FOR EACH ROW
EXECUTE FUNCTION public.v2_068_reject_overcommitment_exception_mutation();

-- The ordinary Goose transaction must already be executing as the V2-004
-- non-bypass object owner on the dedicated owner-switching connection.
-- +goose StatementBegin
DO $v2_068_bounded_preflight$
DECLARE
  source_owner TEXT;
BEGIN
  IF session_user <> 'zapna_core_migrator'
     OR current_user <> 'zapna_core_owner'
     OR current_setting('transaction_isolation') <> 'read committed'
     OR current_setting('row_security') <> 'on'
     OR current_setting('search_path') <> 'pg_catalog, public, pg_temp'
  THEN
    RAISE EXCEPTION 'V2-068 bounded bootstrap requires the accepted V2-004 migration authority'
      USING ERRCODE = '42501';
  END IF;

  SELECT owner_role.rolname
    INTO source_owner
    FROM pg_catalog.pg_class AS source_relation
    JOIN pg_catalog.pg_namespace AS source_namespace
      ON source_namespace.oid = source_relation.relnamespace
    JOIN pg_catalog.pg_roles AS owner_role
      ON owner_role.oid = source_relation.relowner
   WHERE source_namespace.nspname = 'public'
     AND source_relation.relname = 'stock_snapshot'
     AND source_relation.relkind = 'r'
     AND source_relation.relrowsecurity
     AND source_relation.relforcerowsecurity;

  IF source_owner IS DISTINCT FROM 'zapna_core_owner' THEN
    RAISE EXCEPTION 'V2-068 stock_snapshot source authority drifted'
      USING ERRCODE = '42501';
  END IF;

  LOCK TABLE public.stock_snapshot IN SHARE ROW EXCLUSIVE MODE;

  IF current_setting('transaction_isolation') <> 'read committed' THEN
    RAISE EXCEPTION 'V2-068 bounded bootstrap requires READ COMMITTED'
      USING ERRCODE = '25001';
  END IF;
END
$v2_068_bounded_preflight$;
-- +goose StatementEnd

GRANT SELECT ON TABLE public.stock_snapshot TO zapna_core_migrator;
GRANT SELECT, INSERT ON TABLE public.listing_stock_account TO zapna_core_migrator;

SET LOCAL ROLE NONE;

-- +goose StatementBegin
DO $v2_068_bounded_scan$
DECLARE
  source_count BIGINT;
  inserted_count BIGINT;
  final_count BIGINT;
  missing_count BIGINT;
  unexpected_count BIGINT;
BEGIN
  IF session_user <> 'zapna_core_migrator'
     OR current_user <> 'zapna_core_migrator'
     OR NOT COALESCE(
       (
         SELECT role_state.rolbypassrls
         FROM pg_catalog.pg_roles AS role_state
         WHERE role_state.rolname = current_user
       ),
       false
     )
     OR current_setting('transaction_isolation') <> 'read committed'
  THEN
    RAISE EXCEPTION 'V2-068 bounded bootstrap did not enter the migrator boundary'
      USING ERRCODE = '42501';
  END IF;

  SELECT count(*) INTO source_count
    FROM public.stock_snapshot;

  WITH inserted AS (
    INSERT INTO public.listing_stock_account (
      tenant_id,
      store_id,
      outlet_id,
      listing_id,
      imported_on_hand,
      active_unfulfilled_commitments,
      fulfilled_consumption_after_source_observed_at,
      available_to_sell,
      version
    )
    SELECT
      snapshot.tenant_id,
      snapshot.store_id,
      snapshot.outlet_id,
      snapshot.listing_id,
      0,
      0,
      0,
      0,
      1
    FROM public.stock_snapshot AS snapshot
    ORDER BY
      snapshot.tenant_id,
      snapshot.store_id,
      snapshot.outlet_id,
      snapshot.listing_id
    RETURNING 1
  )
  SELECT count(*) INTO inserted_count FROM inserted;

  SELECT count(*) INTO final_count
    FROM public.listing_stock_account;

  SELECT count(*) INTO missing_count
    FROM public.stock_snapshot AS snapshot
    LEFT JOIN public.listing_stock_account AS account
      USING (tenant_id, store_id, outlet_id, listing_id)
   WHERE account.listing_id IS NULL;

  SELECT count(*) INTO unexpected_count
    FROM public.listing_stock_account AS account
    LEFT JOIN public.stock_snapshot AS snapshot
      USING (tenant_id, store_id, outlet_id, listing_id)
   WHERE snapshot.listing_id IS NULL;

  IF inserted_count <> source_count
     OR final_count <> source_count
     OR missing_count <> 0
     OR unexpected_count <> 0
  THEN
    RAISE EXCEPTION 'V2-068 stock-account bootstrap parity failed'
      USING ERRCODE = '23514';
  END IF;
END
$v2_068_bounded_scan$;
-- +goose StatementEnd

SET LOCAL ROLE zapna_core_owner;

REVOKE SELECT ON TABLE public.stock_snapshot FROM zapna_core_migrator;
REVOKE SELECT, INSERT ON TABLE public.listing_stock_account
  FROM zapna_core_migrator;

-- +goose StatementBegin
DO $v2_068_bounded_postflight$
DECLARE
  temporary_grant_count INTEGER;
BEGIN
  SELECT count(*)
    INTO temporary_grant_count
    FROM pg_catalog.pg_class AS relation
    CROSS JOIN LATERAL pg_catalog.aclexplode(
      COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))
    ) AS privilege
    JOIN pg_catalog.pg_roles AS grantee
      ON grantee.oid = privilege.grantee
   WHERE relation.oid IN (
      'public.stock_snapshot'::regclass,
      'public.listing_stock_account'::regclass
    )
     AND grantee.rolname = 'zapna_core_migrator';

  IF temporary_grant_count <> 0 THEN
    RAISE EXCEPTION 'V2-068 bounded bootstrap temporary grants remain'
      USING ERRCODE = '42501';
  END IF;
END
$v2_068_bounded_postflight$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION public.v2_068_cover_stock_snapshot_insert()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, public
AS $$
BEGIN
  INSERT INTO public.listing_stock_account (
    tenant_id,
    store_id,
    outlet_id,
    listing_id,
    imported_on_hand,
    active_unfulfilled_commitments,
    fulfilled_consumption_after_source_observed_at,
    available_to_sell,
    version
  )
  VALUES (
    NEW.tenant_id,
    NEW.store_id,
    NEW.outlet_id,
    NEW.listing_id,
    0,
    0,
    0,
    0,
    1
  )
  ON CONFLICT (tenant_id, store_id, outlet_id, listing_id) DO NOTHING;

  RETURN NEW;
END
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_068_reject_overcommitment_exception_mutation()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON FUNCTION public.v2_068_cover_stock_snapshot_insert()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

CREATE TRIGGER stock_snapshot_v2_068_account_coverage
AFTER INSERT ON public.stock_snapshot
FOR EACH ROW
EXECUTE FUNCTION public.v2_068_cover_stock_snapshot_insert();

-- +goose Down
-- Expand-only V2-068 stock-account history is preserved. Any rollback or
-- repair requires a new reviewed forward migration.
