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
  CONSTRAINT listing_stock_account_available_exact_check CHECK (
    available_to_sell = GREATEST(
      imported_on_hand::NUMERIC
        - active_unfulfilled_commitments::NUMERIC
        - fulfilled_consumption_after_source_observed_at::NUMERIC,
      0::NUMERIC
    )
  ),
  CONSTRAINT listing_stock_account_source_complete_check CHECK (
    (
      source_observed_at IS NULL
      AND source_provenance_kind IS NULL
      AND source_provenance_hash IS NULL
      AND source_fact_id IS NULL
      AND source_version IS NULL
      AND imported_on_hand = 0
    )
    OR
    (
      source_observed_at IS NOT NULL
      AND source_provenance_kind IS NOT NULL
      AND source_provenance_kind IN (
        'source_field',
        'source_export_metadata',
        'operator_attested'
      )
      AND source_provenance_hash IS NOT NULL
      AND source_provenance_hash ~ '^sha256:[0-9a-f]{64}$'
      AND source_fact_id IS NOT NULL
      AND source_fact_id ~ '^[A-Za-z0-9][A-Za-z0-9:._-]{0,255}$'
      AND source_version IS NOT NULL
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
      AND online_suppression_reason IS NOT NULL
      AND online_suppression_reason = 'picker_unavailable'
      AND online_suppression_source_producer IS NOT NULL
      AND online_suppression_source_producer ~ '^[A-Za-z0-9][A-Za-z0-9:._-]{0,127}$'
      AND online_suppression_source_fact_id IS NOT NULL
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
    active_unfulfilled_commitments::NUMERIC
      + fulfilled_consumption_after_source_observed_at::NUMERIC
      > imported_on_hand::NUMERIC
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
  source_security_fingerprint TEXT;
BEGIN
  IF session_user <> 'zapna_core_migrator'
     OR current_user <> 'zapna_core_owner'
     OR current_setting('transaction_isolation') <> 'read committed'
     OR current_setting('row_security') <> 'on'
     OR current_setting('search_path') <> 'pg_catalog, public, pg_temp'
     OR NOT EXISTS (
       SELECT 1
       FROM pg_catalog.pg_class AS source_relation
       JOIN pg_catalog.pg_namespace AS source_namespace
         ON source_namespace.oid = source_relation.relnamespace
       JOIN pg_catalog.pg_roles AS owner_role
         ON owner_role.oid = source_relation.relowner
       WHERE source_namespace.nspname = 'public'
         AND source_relation.relname = 'stock_snapshot'
         AND source_relation.relkind = 'r'
         AND owner_role.rolname = 'zapna_core_owner'
         AND source_relation.relrowsecurity
         AND source_relation.relforcerowsecurity
     )
  THEN
    RAISE EXCEPTION 'V2-068 bounded bootstrap requires the accepted V2-004 migration authority'
      USING ERRCODE = '42501';
  END IF;

  SELECT concat_ws(
      '|',
      owner_role.rolname,
      source_relation.relrowsecurity::TEXT,
      source_relation.relforcerowsecurity::TEXT,
      COALESCE(source_relation.relacl::TEXT, '<null>'),
      COALESCE(
        (
          SELECT string_agg(
            concat_ws(
              ':',
              policy.polname,
              policy.polpermissive::TEXT,
              policy.polcmd,
              policy.polroles::TEXT,
              pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
              pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
            ),
            ','
            ORDER BY policy.polname
          )
          FROM pg_catalog.pg_policy AS policy
          WHERE policy.polrelid = source_relation.oid
        ),
        '<none>'
      )
    )
    INTO source_security_fingerprint
    FROM pg_catalog.pg_class AS source_relation
    JOIN pg_catalog.pg_namespace AS source_namespace
      ON source_namespace.oid = source_relation.relnamespace
    JOIN pg_catalog.pg_roles AS owner_role
      ON owner_role.oid = source_relation.relowner
    WHERE source_namespace.nspname = 'public'
      AND source_relation.relname = 'stock_snapshot'
      AND source_relation.relkind = 'r';

  PERFORM pg_catalog.set_config(
    'zapna.v2_068_source_security_fingerprint',
    source_security_fingerprint,
    true
  );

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
  exact_temporary_grant_count INTEGER;
  unexpected_temporary_grant_count INTEGER;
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
     OR current_setting('row_security') <> 'on'
     OR current_setting('search_path') <> 'pg_catalog, public, pg_temp'
  THEN
    RAISE EXCEPTION 'V2-068 bounded bootstrap did not enter the migrator boundary'
      USING ERRCODE = '42501';
  END IF;

  SELECT
    count(*) FILTER (
      WHERE (
        relation.oid = 'public.stock_snapshot'::regclass
        AND privilege.privilege_type = 'SELECT'
      ) OR (
        relation.oid = 'public.listing_stock_account'::regclass
        AND privilege.privilege_type IN ('SELECT', 'INSERT')
      )
    ),
    count(*) FILTER (
      WHERE NOT (
        (
          relation.oid = 'public.stock_snapshot'::regclass
          AND privilege.privilege_type = 'SELECT'
        ) OR (
          relation.oid = 'public.listing_stock_account'::regclass
          AND privilege.privilege_type IN ('SELECT', 'INSERT')
        )
      )
      OR privilege.is_grantable
    )
    INTO exact_temporary_grant_count, unexpected_temporary_grant_count
    FROM pg_catalog.pg_class AS relation
    CROSS JOIN LATERAL pg_catalog.aclexplode(relation.relacl) AS privilege
    JOIN pg_catalog.pg_roles AS grantee
      ON grantee.oid = privilege.grantee
    WHERE relation.oid IN (
      'public.stock_snapshot'::regclass,
      'public.listing_stock_account'::regclass
    )
      AND grantee.rolname = 'zapna_core_migrator';

  IF exact_temporary_grant_count <> 3
     OR unexpected_temporary_grant_count <> 0
  THEN
    RAISE EXCEPTION 'V2-068 bounded bootstrap temporary grants are not exact'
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
  relation_security_count INTEGER;
  policy_count INTEGER;
  forbidden_direct_grant_count INTEGER;
  grant_option_count INTEGER;
  column_grant_count INTEGER;
  source_security_fingerprint TEXT;
BEGIN
  IF session_user <> 'zapna_core_migrator'
     OR current_user <> 'zapna_core_owner'
     OR current_setting('transaction_isolation') <> 'read committed'
     OR current_setting('row_security') <> 'on'
     OR current_setting('search_path') <> 'pg_catalog, public, pg_temp'
  THEN
    RAISE EXCEPTION 'V2-068 bounded bootstrap did not restore owner authority'
      USING ERRCODE = '42501';
  END IF;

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

  SELECT concat_ws(
      '|',
      owner_role.rolname,
      source_relation.relrowsecurity::TEXT,
      source_relation.relforcerowsecurity::TEXT,
      COALESCE(source_relation.relacl::TEXT, '<null>'),
      COALESCE(
        (
          SELECT string_agg(
            concat_ws(
              ':',
              policy.polname,
              policy.polpermissive::TEXT,
              policy.polcmd,
              policy.polroles::TEXT,
              pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
              pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
            ),
            ','
            ORDER BY policy.polname
          )
          FROM pg_catalog.pg_policy AS policy
          WHERE policy.polrelid = source_relation.oid
        ),
        '<none>'
      )
    )
    INTO source_security_fingerprint
    FROM pg_catalog.pg_class AS source_relation
    JOIN pg_catalog.pg_namespace AS source_namespace
      ON source_namespace.oid = source_relation.relnamespace
    JOIN pg_catalog.pg_roles AS owner_role
      ON owner_role.oid = source_relation.relowner
    WHERE source_namespace.nspname = 'public'
      AND source_relation.relname = 'stock_snapshot'
      AND source_relation.relkind = 'r';

  IF source_security_fingerprint IS DISTINCT FROM current_setting(
    'zapna.v2_068_source_security_fingerprint',
    true
  ) THEN
    RAISE EXCEPTION 'V2-068 stock_snapshot source security changed'
      USING ERRCODE = '42501';
  END IF;

  SELECT count(*)
    INTO relation_security_count
    FROM pg_catalog.pg_class AS relation
    JOIN pg_catalog.pg_namespace AS namespace
      ON namespace.oid = relation.relnamespace
    JOIN pg_catalog.pg_roles AS owner_role
      ON owner_role.oid = relation.relowner
    WHERE namespace.nspname = 'public'
      AND relation.relname IN (
        'listing_stock_account',
        'stock_overcommitment_exception'
      )
      AND relation.relkind = 'r'
      AND owner_role.rolname = 'zapna_core_owner'
      AND relation.relrowsecurity
      AND relation.relforcerowsecurity;

  SELECT count(*)
    INTO policy_count
    FROM pg_catalog.pg_policy AS policy
    WHERE (
      (
        policy.polrelid = 'public.listing_stock_account'::regclass
        AND policy.polname = 'listing_stock_account_tenant_isolation'
      ) OR (
        policy.polrelid = 'public.stock_overcommitment_exception'::regclass
        AND policy.polname = 'stock_overcommitment_exception_tenant_isolation'
      )
    )
      AND policy.polpermissive
      AND policy.polcmd = '*'
      AND policy.polroles = ARRAY[0::OID]
      AND policy.polqual IS NOT NULL
      AND policy.polwithcheck IS NOT NULL;

  SELECT count(*)
    INTO forbidden_direct_grant_count
    FROM pg_catalog.pg_class AS relation
    CROSS JOIN LATERAL pg_catalog.aclexplode(relation.relacl) AS privilege
    LEFT JOIN pg_catalog.pg_roles AS grantee
      ON grantee.oid = privilege.grantee
    WHERE relation.oid IN (
      'public.listing_stock_account'::regclass,
      'public.stock_overcommitment_exception'::regclass
    )
      AND (
        privilege.grantee = 0
        OR grantee.rolname = 'zapna_core_migrator'
      );

  SELECT count(*)
    INTO grant_option_count
    FROM pg_catalog.pg_class AS relation
    CROSS JOIN LATERAL pg_catalog.aclexplode(relation.relacl) AS privilege
    WHERE relation.oid IN (
      'public.listing_stock_account'::regclass,
      'public.stock_overcommitment_exception'::regclass
    )
      AND privilege.is_grantable;

  SELECT count(*)
    INTO column_grant_count
    FROM pg_catalog.pg_attribute AS attribute
    WHERE attribute.attrelid IN (
      'public.listing_stock_account'::regclass,
      'public.stock_overcommitment_exception'::regclass
    )
      AND attribute.attacl IS NOT NULL;

  IF relation_security_count <> 2
     OR policy_count <> 2
     OR forbidden_direct_grant_count <> 0
     OR grant_option_count <> 0
     OR column_grant_count <> 0
     OR NOT has_table_privilege(
       'zapna_core_runtime',
       'public.listing_stock_account',
       'SELECT'
     )
     OR NOT has_table_privilege(
       'zapna_core_runtime',
       'public.listing_stock_account',
       'INSERT'
     )
     OR NOT has_table_privilege(
       'zapna_core_runtime',
       'public.listing_stock_account',
       'UPDATE'
     )
     OR has_table_privilege(
       'zapna_core_runtime',
       'public.listing_stock_account',
       'DELETE'
     )
     OR has_table_privilege(
       'zapna_core_runtime',
       'public.listing_stock_account',
       'TRUNCATE'
     )
     OR has_table_privilege(
       'zapna_core_runtime',
       'public.listing_stock_account',
       'REFERENCES'
     )
     OR has_table_privilege(
       'zapna_core_runtime',
       'public.listing_stock_account',
       'TRIGGER'
     )
     OR NOT has_table_privilege(
       'zapna_core_runtime',
       'public.stock_overcommitment_exception',
       'SELECT'
     )
     OR NOT has_table_privilege(
       'zapna_core_runtime',
       'public.stock_overcommitment_exception',
       'INSERT'
     )
     OR has_table_privilege(
       'zapna_core_runtime',
       'public.stock_overcommitment_exception',
       'UPDATE'
     )
     OR has_table_privilege(
       'zapna_core_runtime',
       'public.stock_overcommitment_exception',
       'DELETE'
     )
     OR has_table_privilege(
       'zapna_core_runtime',
       'public.stock_overcommitment_exception',
       'TRUNCATE'
     )
     OR has_table_privilege(
       'zapna_core_runtime',
       'public.stock_overcommitment_exception',
       'REFERENCES'
     )
     OR has_table_privilege(
       'zapna_core_runtime',
       'public.stock_overcommitment_exception',
       'TRIGGER'
     )
  THEN
    RAISE EXCEPTION 'V2-068 target owner, RLS, policy, or ACL invariant failed'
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

-- +goose StatementBegin
DO $v2_068_final_invariants$
DECLARE
  trigger_count INTEGER;
  function_count INTEGER;
  forbidden_function_grant_count INTEGER;
BEGIN
  SELECT count(*)
    INTO trigger_count
    FROM pg_catalog.pg_trigger AS trigger
    WHERE (
      (
        trigger.tgrelid = 'public.stock_overcommitment_exception'::regclass
        AND trigger.tgname = 'stock_overcommitment_exception_immutable'
      ) OR (
        trigger.tgrelid = 'public.stock_snapshot'::regclass
        AND trigger.tgname = 'stock_snapshot_v2_068_account_coverage'
      )
    )
      AND NOT trigger.tgisinternal
      AND trigger.tgenabled = 'O';

  SELECT count(*)
    INTO function_count
    FROM pg_catalog.pg_proc AS function
    JOIN pg_catalog.pg_namespace AS namespace
      ON namespace.oid = function.pronamespace
    JOIN pg_catalog.pg_roles AS owner_role
      ON owner_role.oid = function.proowner
    WHERE namespace.nspname = 'public'
      AND function.proname IN (
        'v2_068_reject_overcommitment_exception_mutation',
        'v2_068_cover_stock_snapshot_insert'
      )
      AND function.pronargs = 0
      AND owner_role.rolname = 'zapna_core_owner'
      AND NOT function.prosecdef
      AND function.proconfig = ARRAY['search_path=pg_catalog, public']::TEXT[];

  SELECT count(*)
    INTO forbidden_function_grant_count
    FROM pg_catalog.pg_proc AS function
    CROSS JOIN LATERAL pg_catalog.aclexplode(function.proacl) AS privilege
    LEFT JOIN pg_catalog.pg_roles AS grantee
      ON grantee.oid = privilege.grantee
    WHERE function.oid IN (
      'public.v2_068_reject_overcommitment_exception_mutation()'::regprocedure,
      'public.v2_068_cover_stock_snapshot_insert()'::regprocedure
    )
      AND (
        privilege.grantee = 0
        OR grantee.rolname IN ('zapna_core_runtime', 'zapna_core_migrator')
      );

  IF trigger_count <> 2
     OR function_count <> 2
     OR forbidden_function_grant_count <> 0
  THEN
    RAISE EXCEPTION 'V2-068 trigger or function security invariant failed'
      USING ERRCODE = '42501';
  END IF;
END
$v2_068_final_invariants$;
-- +goose StatementEnd

-- +goose Down
-- Expand-only V2-068 stock-account history is preserved. Any rollback or
-- repair requires a new reviewed forward migration.
