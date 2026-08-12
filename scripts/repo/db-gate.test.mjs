import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { parseSqlContractDocument } from "../../tools/gate-runner/src/sql-contract/document.mjs";
import {
  generateExecutableTokenMutations,
  mutateContractUnit,
} from "../../tools/gate-runner/src/sql-contract/mutations.mjs";

const dbGate = await import("./db-gate.ts");
const v2035MappingPredecessorMigrationFixture = await readFile(
  new URL("../../services/core/migrations/202608010035_v2_035_mapping_profile_predecessor.sql", import.meta.url),
  "utf8",
);
const v2035MappingMigrationFixture = String.raw`-- +goose Up
CREATE TABLE public.mapping_run (tenant_id uuid NOT NULL);
CREATE TABLE public.mapping_suggestion (tenant_id uuid NOT NULL);
CREATE TABLE public.mapping_profile (tenant_id uuid NOT NULL);
CREATE TABLE public.mapping_guard_policy (tenant_id uuid NOT NULL);

CREATE POLICY mapping_run_tenant_isolation ON public.mapping_run
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );
CREATE POLICY mapping_suggestion_tenant_isolation
  ON public.mapping_suggestion
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );
CREATE POLICY mapping_profile_tenant_isolation ON public.mapping_profile
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );
CREATE POLICY mapping_guard_policy_tenant_isolation
  ON public.mapping_guard_policy
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );

ALTER TABLE public.mapping_run ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.mapping_run FORCE ROW LEVEL SECURITY;
ALTER TABLE public.mapping_suggestion ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.mapping_suggestion FORCE ROW LEVEL SECURITY;
ALTER TABLE public.mapping_profile ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.mapping_profile FORCE ROW LEVEL SECURITY;
ALTER TABLE public.mapping_guard_policy ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.mapping_guard_policy FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
CREATE FUNCTION public.resolve_mapping_run_worker_scope_v1(
  p_mapping_run_id uuid
) RETURNS TABLE (
  tenant_id uuid,
  store_id uuid,
  outlet_id uuid,
  result_mapping_run_id uuid
)
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  configured_tenant_id uuid;
  configured_mapping_run_id uuid;
  configured_request_id uuid;
BEGIN
  BEGIN
    configured_tenant_id :=
      NULLIF(current_setting('app.tenant_id', true), '')::uuid;
    configured_mapping_run_id :=
      NULLIF(current_setting('app.mapping_run_id', true), '')::uuid;
    configured_request_id :=
      NULLIF(current_setting('app.request_id', true), '')::uuid;
  EXCEPTION WHEN invalid_text_representation THEN
    RAISE EXCEPTION 'invalid platform context for mapping worker resolution'
      USING ERRCODE = '42501';
  END;

  IF NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')
    OR configured_tenant_id IS DISTINCT FROM
      '00000000-0000-0000-0000-000000000000'::uuid
    OR current_setting('app.actor_id', true) IS DISTINCT FROM
      'service:v2-035-mapping-worker'
    OR current_setting('app.platform_action', true) IS DISTINCT FROM
      'v2_035_mapping_run_resolve'
    OR configured_request_id IS NULL
    OR configured_mapping_run_id IS DISTINCT FROM p_mapping_run_id
    OR p_mapping_run_id IS NULL
  THEN
    RAISE EXCEPTION
      'exact runtime platform authority required for mapping worker resolution'
      USING ERRCODE = '42501';
  END IF;

  RETURN QUERY
  SELECT run.tenant_id, run.store_id, run.outlet_id, run.mapping_run_id
  FROM public.mapping_run AS run
  WHERE run.mapping_run_id = p_mapping_run_id;
END
$function$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.resolve_mapping_run_worker_scope_v1(uuid)
  FROM PUBLIC, zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.resolve_mapping_run_worker_scope_v1(uuid)
  TO zapna_core_runtime;

-- +goose Down
-- +goose StatementBegin
DO $migration$
BEGIN
  RAISE EXCEPTION 'v2_035_mapping_suggestions_expand_only';
END
$migration$;
-- +goose StatementEnd
`;
const v2035MappingQueryFixture = String.raw`
-- name: GetV2035MappingGuardSnapshot :many
SELECT 1;
-- name: CreateV2035MappingRun :one
SELECT 1;
-- name: GetV2035MappingRun :one
SELECT 1;
-- name: GetV2035MappingRunForUpdate :one
SELECT 1;
-- name: TransitionV2035MappingRun :one
SELECT 1;
-- name: ClaimV2035MappingProviderLease :one
UPDATE public.mapping_run
SET provider_attempt_id = @provider_attempt_id::uuid,
    provider_lease_expires_at = @provider_lease_expires_at::timestamptz,
    state_version = state_version + 1,
    updated_at = @updated_at::timestamptz
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND mapping_run_id = @mapping_run_id::uuid
  AND state = 'provider_pending'
  AND state_version = @expected_state_version::bigint
  AND (
    provider_lease_expires_at IS NULL
    OR provider_lease_expires_at <= @updated_at::timestamptz
  )
RETURNING *;
-- name: InsertV2035MappingSuggestion :exec
SELECT 1;
-- name: CountV2035MappingSuggestionsByProvider :one
SELECT 1;
-- name: SetV2035MappingWorkerContext :exec
SELECT 1;
-- name: ResolveV2035MappingWorkerScope :one
SELECT * FROM public.resolve_mapping_run_worker_scope_v1(NULL);
-- name: GetV2035MappingSuggestionForUpdate :one
SELECT 1;
-- name: ReviewV2035MappingSuggestion :one
SELECT 1;
-- name: ListV2035MappingSuggestionsPage :many
SELECT 1;
-- name: ListV2035MappingSuggestionsForProfile :many
SELECT 1;
-- name: LockV2035MappingProfileScope :one
SELECT 1;
-- name: NextV2035MappingProfileVersion :one
SELECT 1;
-- name: CreateV2035MappingProfile :one
SELECT 1;
-- name: GetV2035MappingProfileForUpdate :one
SELECT 1;
-- name: GetV2035MappingProfile :one
SELECT 1;
-- name: GetV2035ActiveMappingProfileForUpdate :one
SELECT 1;
-- name: GetV2035ActivationPredecessorForUpdate :one
SELECT 1;
-- name: ActivateV2035MappingProfile :one
SELECT 1;
-- name: TransitionV2035MappingProfile :one
SELECT 1;
-- name: GetV2035ActiveMappingProfile :one
SELECT 1;
`;
const v2068MigrationRelativePath =
  "services/core/migrations/202607300068_v2_068_stock_account_rebase.sql";
const v2068ReviewedMigrationSHA256 =
  "f2a2406b1c0a454df849f13a44157e439483606900dcf41f622592009f69cb7c";
const v2068ReviewedMigrationSource = String.raw`-- +goose Up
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
`;
const v2068CheckCodes = [
  "DRIFT-DB-V2-068-STOCK-ACCOUNT-SCHEMA",
  "DRIFT-DB-V2-068-TENANT-RLS",
  "DRIFT-DB-V2-068-RUNTIME-ACL",
  "DRIFT-DB-V2-068-IMMUTABLE-EXCEPTION",
  "DRIFT-DB-V2-068-ZERO-UNKNOWN-COVERAGE",
];
const v2029UploadMigrationSource = await readFile(
  new URL("../../services/core/migrations/202607100029_v2_029_uploads.sql", import.meta.url),
  "utf8",
);
const v2029VariantStorageMigrationSource = await readFile(
  new URL("../../services/core/migrations/202607130001_v2_029_variant_storage_reference.sql", import.meta.url),
  "utf8",
);
const v2029MaintenanceMigrationSource = await readFile(
  new URL("../../services/core/migrations/202607180030_v2_029_upload_maintenance.sql", import.meta.url),
  "utf8",
);
const v2029FreshProduceMigrationSource = await readFile(
  new URL("../../services/core/migrations/202607260029_v2_029_fresh_produce_sheet.sql", import.meta.url),
  "utf8",
);
const v2026ImportControlRoomPermissionsMigrationSource = await readFile(
  new URL(
    "../../services/core/migrations/202607300026_v2_026_import_control_room_permissions.sql",
    import.meta.url,
  ),
  "utf8",
);
const v2026ImportControlRoomActionEnforcementMigrationSource = await readFile(
  new URL(
    "../../services/core/migrations/202608030026_v2_026_import_control_room_action_enforcement.sql",
    import.meta.url,
  ),
  "utf8",
);
const v2029UploadQueriesSource = await readFile(
  new URL("../../services/core/internal/db/queries/v2_029_uploads.sql", import.meta.url),
  "utf8",
);
const v2029SQLCConfigSource = await readFile(
  new URL("../../services/core/sqlc.v2_029.yaml", import.meta.url),
  "utf8",
);
const v2029QueryFacadeSource = await readFile(
  new URL("../../services/core/internal/db/queries_v2_029.go", import.meta.url),
  "utf8",
);
const v2025CatalogImportMigrationSource = await readFile(
  new URL(
    "../../services/core/migrations/202607300025_v2_025_catalog_import_publish.sql",
    import.meta.url,
  ),
  "utf8",
);
const v2025WorkflowFoundationRepairMigrationSource = await readFile(
  new URL(
    "../../services/core/migrations/202607310025_v2_025_workflow_foundation_repair.sql",
    import.meta.url,
  ),
  "utf8",
);

test("V2-033 database gate spec profile excludes unrelated product checks", () => {
  const checks = [
    { code: "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE", status: "fail" },
    { code: "DRIFT-DB-V2-033-IMPORT-KIND", status: "pass" },
    { code: "DRIFT-DB-V2-033-IMPORT-KIND-LINEAGE", status: "pass" },
  ];

  assert.deepEqual(
    dbGate.selectDatabaseMigrationChecks(checks, "v2-033").map((check) => check.code),
    [
      "DRIFT-DB-V2-033-IMPORT-KIND",
      "DRIFT-DB-V2-033-IMPORT-KIND-LINEAGE",
    ],
  );
  assert.throws(
    () => dbGate.selectDatabaseMigrationChecks(checks, "V2-999"),
    /no checks/i,
  );
});

test("database gate spec argument fails closed when present without one exact value", () => {
  const checks = [
    { code: "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE", status: "fail" },
    { code: "DRIFT-DB-V2-033-IMPORT-KIND", status: "pass" },
  ];

  assert.equal(dbGate.requestedDatabaseMigrationSpec([]), undefined);
  assert.strictEqual(
    dbGate.selectDatabaseMigrationChecks(checks, dbGate.requestedDatabaseMigrationSpec([])),
    checks,
  );
  assert.equal(
    dbGate.requestedDatabaseMigrationSpec(["--report", "json", "--spec", "v2-033"]),
    "v2-033",
  );
  assert.deepEqual(
    dbGate.selectDatabaseMigrationChecks(checks, "v2-033"),
    [checks[1]],
  );

  for (const args of [
    ["--spec"],
    ["--spec", ""],
    ["--spec", "   "],
    ["--spec", "--report", "json"],
    ["--spec", "V2-033", "--spec", "V2-033"],
  ]) {
    assert.throws(
      () => dbGate.requestedDatabaseMigrationSpec(args),
      /--spec/i,
      JSON.stringify(args),
    );
  }
  assert.throws(
    () => dbGate.selectDatabaseMigrationChecks(checks, "V2-33"),
    /invalid/i,
  );
  assert.throws(
    () => dbGate.selectDatabaseMigrationChecks(checks, "V2-999"),
    /no checks/i,
  );
});

test("V2-068 database gate accepts only the reviewed stock-account candidate", async () => {
  assert.equal(
    sha256(v2068ReviewedMigrationSource),
    v2068ReviewedMigrationSHA256,
    "embedded reviewed fixture must remain independently pinned",
  );
  const checks = await collectV2068Files([
    [v2068MigrationRelativePath, v2068ReviewedMigrationSource],
  ]);
  const selected = dbGate.selectDatabaseMigrationChecks(checks, "v2-068");

  assert.deepEqual(selected.map((check) => check.code), v2068CheckCodes);
  assert.deepEqual(failedCodes(selected), []);
});

test("V2-068 SQL shape preserves UTF-16 offsets across non-BMP decoys", () => {
  const source =
    "CREATE TABLE public.offset_probe (" +
    "padding TEXT DEFAULT '🥭🥭constraint decoy', " +
    "required_column BIGINT NOT NULL" +
    ");";
  const shape = dbGate.sqlCodeShapeForTest(source);

  assert.equal(shape.length, source.length);
  assert.doesNotMatch(shape, /constraint decoy/i);
  assert.match(shape, /required_column BIGINT NOT NULL/);
});

test("V2-068 database gate rejects absent, wrong-path, and stale decoy candidates", async () => {
  const reviewed = v2068ReviewedMigrationSource;
  const stale = reviewed.replace(
    "CREATE TABLE public.listing_stock_account",
    "CREATE TABLE public.listing_stock_account_stale",
  );
  assert.notEqual(stale, reviewed);

  for (const files of [
    [],
    [["services/core/migrations/202607300069_v2_068_stock_account_rebase.sql", reviewed]],
    [
      [v2068MigrationRelativePath, stale],
      ["services/core/migrations/202607300067_v2_068_reviewed_decoy.sql", reviewed],
    ],
  ]) {
    assertV2068AllFail(await collectV2068Files(files));
  }
});

test("V2-068 database gate ignores quoted and tagged-dollar RLS decoys", () => {
  const reviewed = v2068ReviewedMigrationSource;
  const required =
    "ALTER TABLE public.stock_overcommitment_exception FORCE ROW LEVEL SECURITY;";
  for (const decoy of [
    `'${required}'`,
    `$v2_068_decoy$${required}$v2_068_decoy$`,
  ]) {
    const changed = insertIntoV2068Preflight(
      reviewed.replace(`${required}\n`, ""),
      `PERFORM ${decoy};`,
    );
    assert.notEqual(changed, reviewed);
    assertV2068FailsOnly(
      collectV2068SemanticChecks(changed),
      v2068CheckCodes,
    );
  }
});

test("V2-068 database gate rejects OR TRUE integrity bypasses", () => {
  const reviewed = v2068ReviewedMigrationSource;
  const changed = reviewed.replace(
    "AND imported_on_hand = 0",
    "AND (imported_on_hand = 0 OR TRUE)",
  );
  assert.notEqual(changed, reviewed);

  assertV2068FailsOnly(
    collectV2068SemanticChecks(changed),
    ["DRIFT-DB-V2-068-STOCK-ACCOUNT-SCHEMA"],
  );
});

test("V2-068 database gate rejects missing required fields and indexes", () => {
  const reviewed = v2068ReviewedMigrationSource;
  const missingField = reviewed.replace("  source_fact_id TEXT,\n", "");
  const missingIndex = reviewed.replace(
    /CREATE INDEX listing_stock_account_source_fact_idx[\s\S]*?WHERE source_fact_id IS NOT NULL;\n/,
    "",
  );
  assert.notEqual(missingField, reviewed);
  assert.notEqual(missingIndex, reviewed);

  assertV2068FailsOnly(
    collectV2068SemanticChecks(missingField),
    ["DRIFT-DB-V2-068-STOCK-ACCOUNT-SCHEMA"],
  );
  assertV2068FailsOnly(
    collectV2068SemanticChecks(missingIndex),
    v2068CheckCodes,
  );
});

test("V2-068 database gate ignores a quoted schema-index decoy", () => {
  const reviewed = v2068ReviewedMigrationSource;
  const required =
    /CREATE INDEX listing_stock_account_source_fact_idx[\s\S]*?WHERE source_fact_id IS NOT NULL;\n/;
  const changed = insertIntoV2068Preflight(
    reviewed.replace(required, ""),
    "PERFORM 'CREATE INDEX listing_stock_account_source_fact_idx " +
      "ON public.listing_stock_account " +
      "(tenant_id, store_id, outlet_id, source_fact_id) " +
      "WHERE source_fact_id IS NOT NULL;';",
  );
  assert.notEqual(changed, reviewed);

  assertV2068FailsOnly(
    collectV2068SemanticChecks(changed),
    v2068CheckCodes,
  );
});

test("V2-068 database gate ignores a tagged-dollar table ACL decoy", () => {
  const reviewed = v2068ReviewedMigrationSource;
  const required =
    "REVOKE ALL ON TABLE public.stock_overcommitment_exception\n" +
    "  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;";
  const decoy = required.replace(/\s+/g, " ");
  const changed = insertIntoV2068Preflight(
    reviewed.replace(`${required}\n`, ""),
    `PERFORM $v2_068_decoy$${decoy}$v2_068_decoy$;`,
  );
  assert.notEqual(changed, reviewed);

  assertV2068FailsOnly(
    collectV2068SemanticChecks(changed),
    v2068CheckCodes,
  );
});

test("V2-068 database gate rejects later broad table privileges", () => {
  const reviewed = v2068ReviewedMigrationSource;
  for (const statement of [
    "GRANT ALL ON TABLE public.stock_overcommitment_exception TO zapna_core_runtime;",
    "GRANT TRUNCATE ON TABLE public.listing_stock_account TO zapna_core_runtime;",
    "GRANT REFERENCES ON TABLE public.listing_stock_account TO zapna_core_runtime;",
  ]) {
    const changed = insertBeforeV2068Down(reviewed, statement);
    assertV2068FailsOnly(
      collectV2068SemanticChecks(changed),
      v2068CheckCodes,
    );
  }
});

test("V2-068 database gate rejects later security and bootstrap weakening", () => {
  const reviewed = v2068ReviewedMigrationSource;
  const mutations = [
    [
      insertBeforeV2068Down(
        reviewed,
        'ALTER TABLE "public"."listing_stock_account" DISABLE ROW LEVEL SECURITY;',
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "ALTER POLICY listing_stock_account_tenant_isolation ON public.listing_stock_account USING (TRUE) WITH CHECK (TRUE);",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        'DROP POLICY IF EXISTS "stock_overcommitment_exception_tenant_isolation" ON "public"."stock_overcommitment_exception";',
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "DROP INDEX public.listing_stock_account_source_fact_idx;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        'DROP INDEX IF EXISTS "public"."listing_stock_account_source_fact_idx";',
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "DROP INDEX CONCURRENTLY IF EXISTS public.listing_stock_account_source_fact_idx;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "ALTER TABLE public.listing_stock_account DROP CONSTRAINT listing_stock_account_source_complete_check;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        'ALTER TABLE "public"."listing_stock_account" DROP CONSTRAINT IF EXISTS "listing_stock_account_source_complete_check";',
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "ALTER TABLE public.listing_stock_account DROP CONSTRAINT IF EXISTS listing_stock_account_source_complete_check CASCADE;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "DROP TABLE public.listing_stock_account CASCADE;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "ALTER TABLE public.listing_stock_account DROP COLUMN imported_on_hand;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "TRUNCATE TABLE public.listing_stock_account;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "UPDATE public.listing_stock_account SET imported_on_hand = 0;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "REVOKE UPDATE ON TABLE public.listing_stock_account FROM zapna_core_runtime;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "GRANT ALL ON ALL TABLES IN SCHEMA public TO zapna_core_runtime;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "GRANT ALL ON public.listing_stock_account TO zapna_core_runtime;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO zapna_core_runtime;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        'ALTER TABLE "public"."stock_snapshot" DISABLE TRIGGER stock_snapshot_v2_068_account_coverage;',
      ),
      v2068CheckCodes,
    ],
    [
      reviewed.replace(
        "REVOKE ALL ON FUNCTION public.v2_068_reject_overcommitment_exception_mutation()\n" +
          "  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;\n",
        "",
      ),
      v2068CheckCodes,
    ],
    [
      reviewed.replace(
        "REVOKE ALL ON FUNCTION public.v2_068_cover_stock_snapshot_insert()\n" +
          "  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;\n",
        "",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "GRANT EXECUTE ON FUNCTION public.v2_068_reject_overcommitment_exception_mutation() TO zapna_core_runtime;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068Down(
        reviewed,
        "GRANT EXECUTE ON FUNCTION public.v2_068_cover_stock_snapshot_insert() TO PUBLIC;",
      ),
      v2068CheckCodes,
    ],
    [
      reviewed.replace(
        /  IF inserted_count <> source_count[\s\S]*?  END IF;\nEND\n\$v2_068_bounded_scan\$;/,
        "END\n$v2_068_bounded_scan$;",
      ),
      v2068CheckCodes,
    ],
    [
      reviewed
        .replace(
          "  LOCK TABLE public.stock_snapshot IN SHARE ROW EXCLUSIVE MODE;\n\n",
          "",
        )
        .replace(
          /  IF current_setting\('transaction_isolation'\) <> 'read committed' THEN[\s\S]*?  END IF;\nEND\n\$v2_068_bounded_preflight\$;/,
          "END\n$v2_068_bounded_preflight$;",
        ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068BoundedScanEnd(
        reviewed,
        "UPDATE public.listing_stock_account SET version = version + 1;",
      ),
      v2068CheckCodes,
    ],
    [
      reviewed.replace(
        /  IF inserted_count <> source_count[\s\S]*?  END IF;\nEND\n\$v2_068_bounded_scan\$;/,
        "  IF FALSE THEN\n" +
          "    IF inserted_count <> source_count\n" +
          "       OR final_count <> source_count\n" +
          "       OR missing_count <> 0\n" +
          "       OR unexpected_count <> 0\n" +
          "    THEN\n" +
          "      RAISE EXCEPTION 'dead parity decoy' USING ERRCODE = '23514';\n" +
          "    END IF;\n" +
          "  END IF;\n" +
          "END\n$v2_068_bounded_scan$;",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068FinalInvariantsEnd(
        reviewed,
        "EXECUTE 'ALTER POLICY listing_stock_account_tenant_isolation ON public.listing_stock_account USING (TRUE) WITH CHECK (TRUE)';",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068FinalInvariantsEnd(
        reviewed,
        "EXECUTE 'GRANT ALL ON TABLE public.listing_stock_account TO zapna_core_runtime';",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068FinalInvariantsEnd(
        reviewed,
        "ALTER POLICY listing_stock_account_tenant_isolation ON public.listing_stock_account USING (TRUE) WITH CHECK (TRUE);",
      ),
      v2068CheckCodes,
    ],
    [
      insertBeforeV2068FinalInvariantsEnd(
        reviewed,
        "GRANT ALL ON TABLE public.listing_stock_account TO zapna_core_runtime;",
      ),
      v2068CheckCodes,
    ],
    [
      reviewed.replace("  source_fact_id TEXT,\n", "  source_fact_id TEXT NOT NULL,\n"),
      ["DRIFT-DB-V2-068-STOCK-ACCOUNT-SCHEMA"],
    ],
    [
      reviewed.replace(
        "  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),",
        "  updated_at BIGINT NOT NULL DEFAULT 0,",
      ),
      ["DRIFT-DB-V2-068-STOCK-ACCOUNT-SCHEMA"],
    ],
    [
      reviewed.replace(
        "  detected_at TIMESTAMPTZ NOT NULL DEFAULT now(),",
        "  detected_at BIGINT NOT NULL DEFAULT 0,",
      ),
      ["DRIFT-DB-V2-068-STOCK-ACCOUNT-SCHEMA"],
    ],
    [
      reviewed.replace(
        "    AND active_unfulfilled_commitments >= 0",
        "    AND (active_unfulfilled_commitments >= 0 OR TRUE)",
      ),
      ["DRIFT-DB-V2-068-STOCK-ACCOUNT-SCHEMA"],
    ],
    [
      reviewed.replace(
        "    AND fulfilled_consumption_after_source_observed_at >= 0\n" +
          "  ),\n" +
          "  CONSTRAINT stock_overcommitment_exception_is_overcommitted_check",
        "    AND (fulfilled_consumption_after_source_observed_at >= 0 OR TRUE)\n" +
          "  ),\n" +
          "  CONSTRAINT stock_overcommitment_exception_is_overcommitted_check",
      ),
      ["DRIFT-DB-V2-068-STOCK-ACCOUNT-SCHEMA"],
    ],
  ];

  for (const [changed, expectedCodes] of mutations) {
    assert.notEqual(changed, reviewed);
    assertV2068FailsOnly(
      collectV2068SemanticChecks(changed),
      expectedCodes,
    );
  }
});

test("V2-068 database gate rejects early-return and business-rebase coverage bodies", () => {
  const reviewed = v2068ReviewedMigrationSource;
  const earlyReturn = reviewed.replace(
    "AS $$\nBEGIN\n  INSERT INTO public.listing_stock_account (",
    () =>
      "AS $$\nBEGIN\n  RETURN NEW;\n  INSERT INTO public.listing_stock_account (",
  );
  const businessRebase = reviewed.replace(
    "    NEW.listing_id,\n    0,\n    0,\n    0,\n    0,\n    1",
    "    NEW.listing_id,\n    NEW.quantity_available,\n    0,\n    0,\n    NEW.quantity_available,\n    2",
  );
  assert.notEqual(earlyReturn, reviewed);
  assert.notEqual(businessRebase, reviewed);

  for (const changed of [earlyReturn, businessRebase]) {
    assertV2068FailsOnly(
      collectV2068SemanticChecks(changed),
      ["DRIFT-DB-V2-068-ZERO-UNKNOWN-COVERAGE"],
    );
  }
});

test("V2-068 database gate rejects later trigger drop and disable statements", () => {
  const reviewed = v2068ReviewedMigrationSource;
  for (const statement of [
    "DROP TRIGGER stock_overcommitment_exception_immutable ON public.stock_overcommitment_exception;",
    "ALTER TABLE public.stock_snapshot DISABLE TRIGGER stock_snapshot_v2_068_account_coverage;",
  ]) {
    const changed = insertBeforeV2068Down(reviewed, statement);
    assertV2068FailsOnly(
      collectV2068SemanticChecks(changed),
      v2068CheckCodes,
    );
  }
});

test("V2-068 database gate requires balanced executable Goose statement blocks", () => {
  const reviewed = v2068ReviewedMigrationSource;
  const missingEnd = reviewed.replace(
    "$$;\n-- +goose StatementEnd\n\nCREATE TRIGGER stock_overcommitment_exception_immutable",
    "$$;\n\nCREATE TRIGGER stock_overcommitment_exception_immutable",
  );
  const unwrappedCoverage = reviewed
    .replace(
      "-- +goose StatementBegin\nCREATE FUNCTION public.v2_068_cover_stock_snapshot_insert()",
      "CREATE FUNCTION public.v2_068_cover_stock_snapshot_insert()",
    )
    .replace(
      "$$;\n-- +goose StatementEnd\n\nREVOKE ALL ON FUNCTION public.v2_068_reject_overcommitment_exception_mutation()",
      "$$;\n\nREVOKE ALL ON FUNCTION public.v2_068_reject_overcommitment_exception_mutation()",
    );
  const emptyBlock = insertBeforeV2068Down(
    reviewed,
    "-- +goose StatementBegin\n-- +goose StatementEnd",
  );

  for (const changed of [missingEnd, unwrappedCoverage, emptyBlock]) {
    assert.notEqual(changed, reviewed);
    assertV2068AllFail(collectV2068SemanticChecks(changed));
  }
});

test("V2-068 database gate requires review for byte changes and equivalent retagging", async () => {
  const reviewed = v2068ReviewedMigrationSource;
  const byteMutation = reviewed.replace(
    "-- Expand-only V2-068 stock-account history is preserved.",
    "--  Expand-only V2-068 stock-account history is preserved.",
  );
  const retagged = reviewed.replaceAll(
    "$v2_068_final_invariants$",
    "$v2_068_final_invariants_retagged$",
  );
  assert.notEqual(byteMutation, reviewed);
  assert.notEqual(retagged, reviewed);
  assert.deepEqual(
    failedCodes(collectV2068SemanticChecks(byteMutation)),
    [],
    "test-only SHA rebinding must let byte-only mutations reach semantic checks",
  );

  for (const changed of [byteMutation, retagged]) {
    const checks = await collectV2068Files([
      [v2068MigrationRelativePath, changed],
    ]);
    assertV2068AllFail(checks);
    assert.ok(
      checks
        .filter((check) => v2068CheckCodes.includes(check.code))
        .every((check) => /coordinated gate hash update and fresh review/i.test(check.action)),
    );
  }
});

test("V2-033 database gate accepts the parser staging boundary", async () => {
  const checks = await dbGate.collectDatabaseMigrationChecks(process.cwd());
  const v2033Checks = checks.filter((check) => check.code.startsWith("DRIFT-DB-V2-033-"));

  assert.ok(v2033Checks.length >= 9, "expected the complete V2-033 check surface");
  assert.deepEqual(failedCodes(v2033Checks), []);
});

test("V2-035 database gate accepts only the reviewed mapping persistence surface", () => {
  const checks = dbGate.v2035MappingDatabaseChecks(
    [v2035MappingMigrationFixture, v2035MappingPredecessorMigrationFixture],
    v2035MappingQueryFixture,
    [
      "202607310035_v2_035_mapping_suggestions.sql",
      "202608010035_v2_035_mapping_profile_predecessor.sql",
    ],
  );

  assert.deepEqual(
    checks.map((check) => check.code),
    [
      "DRIFT-DB-V2-035-MIGRATION-INVENTORY",
      "DRIFT-DB-V2-035-MAPPING-SCHEMA",
      "DRIFT-DB-V2-035-MAPPING-RLS",
      "DRIFT-DB-V2-035-WORKER-RESOLVER",
      "DRIFT-DB-V2-035-QUERY-SURFACE",
      "DRIFT-DB-V2-035-ADDITIVE-ONLY",
      "DRIFT-DB-V2-035-PREDECESSOR-MIGRATION",
    ],
  );
  assert.deepEqual(failedCodes(checks), []);
});

test("V2-035 database gate rejects predecessor migration drift and omission", () => {
  const drifted = v2035MappingPredecessorMigrationFixture.replace(
    "mapping_profile_activation_predecessor_fkey",
    "mapping_profile_activation_predecessor_fkey_drifted",
  );
  const driftChecks = dbGate.v2035MappingDatabaseChecks(
    [v2035MappingMigrationFixture, drifted],
    v2035MappingQueryFixture,
    [
      "202607310035_v2_035_mapping_suggestions.sql",
      "202608010035_v2_035_mapping_profile_predecessor.sql",
    ],
  );
  assert.equal(
    driftChecks.find((check) => check.code === "DRIFT-DB-V2-035-PREDECESSOR-MIGRATION")?.status,
    "fail",
  );
  const omittedChecks = dbGate.v2035MappingDatabaseChecks(
    v2035MappingMigrationFixture,
    v2035MappingQueryFixture,
    [
      "202607310035_v2_035_mapping_suggestions.sql",
      "202608010035_v2_035_mapping_profile_predecessor.sql",
    ],
  );
  assert.equal(
    omittedChecks.find((check) => check.code === "DRIFT-DB-V2-035-MIGRATION-INVENTORY")?.status,
    "fail",
  );
});

test("V2-035 database gate rejects resolver, RLS, recovery-query, and Down drift", () => {
  const mutations = [
    {
      expectedCode: "DRIFT-DB-V2-035-WORKER-RESOLVER",
      migration: v2035MappingMigrationFixture.replace(
        "SECURITY DEFINER\nSET search_path = pg_catalog, pg_temp",
        "SECURITY DEFINER",
      ),
      query: v2035MappingQueryFixture,
    },
    {
      expectedCode: "DRIFT-DB-V2-035-WORKER-RESOLVER",
      migration: v2035MappingMigrationFixture.replace(
        "IF NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')",
        "IF FALSE -- pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')",
      ),
      query: v2035MappingQueryFixture,
    },
    {
      expectedCode: "DRIFT-DB-V2-035-WORKER-RESOLVER",
      migration: v2035MappingMigrationFixture.replace(
        "IF NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')",
        "IF FALSE /* outer /* pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER') */ nested */",
      ),
      query: v2035MappingQueryFixture,
    },
    {
      expectedCode: "DRIFT-DB-V2-035-WORKER-RESOLVER",
      migration: v2035MappingMigrationFixture.replace(
        "IF NOT pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')",
        "PERFORM pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER');\n  IF FALSE",
      ),
      query: v2035MappingQueryFixture,
    },
    {
      expectedCode: "DRIFT-DB-V2-035-MAPPING-RLS",
      migration: v2035MappingMigrationFixture.replace(
        "ALTER TABLE public.mapping_profile FORCE ROW LEVEL SECURITY;",
        "",
      ),
      query: v2035MappingQueryFixture,
    },
    {
      expectedCode: "DRIFT-DB-V2-035-QUERY-SURFACE",
      migration: v2035MappingMigrationFixture,
      query: v2035MappingQueryFixture.replace(
        "AND state_version = @expected_state_version::bigint",
        "AND state_version >= @expected_state_version::bigint",
      ),
    },
    {
      expectedCode: "DRIFT-DB-V2-035-ADDITIVE-ONLY",
      migration: v2035MappingMigrationFixture.replace(
        "RAISE EXCEPTION 'v2_035_mapping_suggestions_expand_only';",
        "PERFORM 1;",
      ),
      query: v2035MappingQueryFixture,
    },
  ];

  for (const mutation of mutations) {
    const checks = dbGate.v2035MappingDatabaseChecks(
      mutation.migration,
      mutation.query,
    );
    assert.equal(
      checks.find((check) => check.code === mutation.expectedCode)?.status,
      "fail",
      mutation.expectedCode,
    );
  }
});

test("V2-025 database gate accepts Plan02 plus the additive workflow repair", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2025-valid");
  await writeV2025Migration(root, v2025CatalogImportMigrationSource);
  await writeV2025WorkflowRepairMigration(
    root,
    v2025WorkflowFoundationRepairMigrationSource,
  );

  const checks = (await dbGate.collectDatabaseMigrationChecks(root)).filter(
    (check) => check.code.startsWith("DRIFT-DB-V2-025-"),
  );

  assert.deepEqual(
    checks.map((check) => check.code),
    [
      "DRIFT-DB-V2-025-MIGRATION-INVENTORY",
      "DRIFT-DB-V2-025-WORKFLOW-FOUNDATION-REPAIR",
      "DRIFT-DB-V2-025-FORWARD-SCHEMA",
      "DRIFT-DB-V2-025-RLS",
      "DRIFT-DB-V2-025-ACL",
      "DRIFT-DB-V2-025-ADDITIVE-ONLY",
    ],
  );
  assert.deepEqual(failedCodes(checks), []);
  assert.deepEqual(
    dbGate.selectDatabaseMigrationChecks(checks, "v2-025"),
    checks,
  );
});

test("V2-025 workflow repair gate rejects non-executable and semantic drift", async () => {
  const grant =
    "GRANT DELETE ON public.catalog_import_row_decision TO zapna_core_runtime;";
  const mutations = [
    {
      name: "comments only",
      source: `-- +goose Up
-- CREATE UNIQUE INDEX catalog_import_run_v2_025_active_parse_generation_unique
-- state NOT IN ('applied', 'cancelled', 'superseded')
-- CREATE OR REPLACE FUNCTION public.enforce_catalog_import_row_decision_write_v1()
-- SECURITY INVOKER
-- TG_OP = 'DELETE'
-- catalog_import_decision_approval_active
-- BEFORE INSERT OR UPDATE OR DELETE ON public.catalog_import_row_decision
-- GRANT DELETE ON public.catalog_import_row_decision TO zapna_core_runtime
-- REVOKE ALL ON FUNCTION public.enforce_catalog_import_row_decision_write_v1()
-- +goose Down
-- v2_025_workflow_foundation_repair_expand_only
`,
    },
    {
      name: "wrong index target",
      source: v2025WorkflowFoundationRepairMigrationSource.replace(
        "ON public.catalog_import_run (",
        "ON public.catalog_import_row_decision (",
      ),
    },
    {
      name: "wrong statement order",
      source: v2025WorkflowFoundationRepairMigrationSource
        .replace(`${grant}\n`, "")
        .replace(
          "DROP TRIGGER catalog_import_row_decision_write_guard",
          `${grant}\n\nDROP TRIGGER catalog_import_row_decision_write_guard`,
        ),
    },
    {
      name: "wrong active predicate",
      source: v2025WorkflowFoundationRepairMigrationSource.replace(
        "WHERE state NOT IN ('applied', 'cancelled', 'superseded');",
        "WHERE state NOT IN ('applied', 'cancelled');",
      ),
    },
    {
      name: "missing trigger drop",
      source: v2025WorkflowFoundationRepairMigrationSource.replace(
        "DROP TRIGGER catalog_import_row_decision_write_guard\n" +
          "  ON public.catalog_import_row_decision;\n",
        "",
      ),
    },
    {
      name: "altered delete acl",
      source: v2025WorkflowFoundationRepairMigrationSource.replace(
        grant,
        "GRANT DELETE ON public.catalog_import_run TO zapna_core_runtime;",
      ),
    },
    {
      name: "altered approval guard",
      source: v2025WorkflowFoundationRepairMigrationSource.replace(
        "AND evidence.state='approved'",
        "AND evidence.state='revoked'",
      ),
    },
    {
      name: "executable down",
      source: v2025WorkflowFoundationRepairMigrationSource.replace(
        "RAISE EXCEPTION 'v2_025_workflow_foundation_repair_expand_only';",
        "DROP INDEX public.catalog_import_run_v2_025_active_parse_generation_unique;\n" +
          "  -- v2_025_workflow_foundation_repair_expand_only",
      ),
    },
  ];

  for (const mutation of mutations) {
    assert.notEqual(
      mutation.source,
      v2025WorkflowFoundationRepairMigrationSource,
      `${mutation.name} must change the repair`,
    );
    const root = await fixtureRoot(
      `zapna-db-gate-v2025-repair-${mutation.name.replaceAll(" ", "-")}`,
    );
    await writeV2025Migration(root, v2025CatalogImportMigrationSource);
    await writeV2025WorkflowRepairMigration(root, mutation.source);

    const check = (await dbGate.collectDatabaseMigrationChecks(root)).find(
      (candidate) =>
        candidate.code === "DRIFT-DB-V2-025-WORKFLOW-FOUNDATION-REPAIR",
    );
    assert.equal(check?.status, "fail", mutation.name);
  }
});

test("V2-025 database gate fails closed on Plan02 path, schema, RLS, ACL, and rewrite drift", async () => {
  const cases = [
    {
      name: "duplicate candidate path",
      code: "DRIFT-DB-V2-025-MIGRATION-INVENTORY",
      mutate: async (root) => {
        await writeV2025Migration(root, v2025CatalogImportMigrationSource);
        await writeV2025WorkflowRepairMigration(
          root,
          v2025WorkflowFoundationRepairMigrationSource,
        );
        await writeFile(
          join(
            root,
            "services/core/migrations/202607310025_v2_025_duplicate.sql",
          ),
          "-- +goose Up\nSELECT 1;\n-- +goose Down\nSELECT 1;",
        );
      },
    },
    {
      name: "missing recovery table",
      code: "DRIFT-DB-V2-025-FORWARD-SCHEMA",
      source: v2025CatalogImportMigrationSource.replace(
        "CREATE TABLE public.catalog_apply_recovery_evidence (",
        "CREATE TABLE public.catalog_apply_recovery_evidence_drift (",
      ),
    },
    {
      name: "unforced apply ledger",
      code: "DRIFT-DB-V2-025-RLS",
      source: v2025CatalogImportMigrationSource.replace(
        "ALTER TABLE public.catalog_apply_ledger FORCE ROW LEVEL SECURITY;",
        "",
      ),
    },
    {
      name: "definer transition function",
      code: "DRIFT-DB-V2-025-ACL",
      source: v2025CatalogImportMigrationSource.replace(
        "CREATE FUNCTION public.enforce_catalog_apply_ledger_transition_v1()",
        "CREATE FUNCTION public.enforce_catalog_apply_ledger_transition_v1_drift()",
      ),
    },
    {
      name: "historical receipt rewrite",
      code: "DRIFT-DB-V2-025-ADDITIVE-ONLY",
      source: v2025CatalogImportMigrationSource.replace(
        "-- +goose Down",
        "UPDATE public.catalog_publish_ledger SET apply_ledger_id=NULL;\n\n" +
          "-- +goose Down",
      ),
    },
  ];

  for (const drift of cases) {
    const root = await fixtureRoot(
      `zapna-db-gate-v2025-${drift.name.replaceAll(" ", "-")}`,
    );
    if (drift.mutate) {
      await drift.mutate(root);
    } else {
      assert.notEqual(drift.source, v2025CatalogImportMigrationSource);
      await writeV2025Migration(root, drift.source);
      await writeV2025WorkflowRepairMigration(
        root,
        v2025WorkflowFoundationRepairMigrationSource,
      );
    }
    const checks = await dbGate.collectDatabaseMigrationChecks(root);
    assert.ok(
      failedCodes(checks).includes(drift.code),
      `${drift.name} must fail ${drift.code}`,
    );
  }
});

test("V2-033 database gate propagates a shared manifest mutation code", async () => {
  const { document, manifest } = await readV2033Contract();
  const mutation = generateExecutableTokenMutations(document, manifest).find(
    (entry) =>
      entry.unitId === "migration.index.stock_import_parse_run_worker_pickup_idx"
      && entry.mutation.kind === "replace",
  );
  assert.ok(mutation, "shared mutation must exist");

  const changed = mutateContractUnit(document, mutation.unitId, mutation.mutation);
  const { checks } = await collectV2033Sources(changed.migrationSources, changed.querySource);

  assert.equal(
    checks.find((check) => check.code === mutation.expectedCode)?.status,
    "fail",
  );
});

test("V2-033 database gate fails closed for malformed shared-module input", async () => {
  const { document, manifest } = await readV2033Contract();
  const unit = document.units.find(
    (candidate) => candidate.id === "migration.grant.public.finalize_import_parse_run_v1",
  );
  const semicolon = unit.tokens.findIndex((token) => token.value === ";");
  const changed = mutateContractUnit(document, unit.id, {
    kind: "delete",
    tokenIndex: semicolon,
    expectedCode: manifest.units.find((entry) => entry.id === unit.id).stable_code,
  });
  const { checks } = await collectV2033Sources(changed.migrationSources, changed.querySource);

  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-033-FINALIZER")?.status,
    "fail",
  );
});

test("V2-033 database gate binds ordered migration inventory and import kind", async () => {
  const { document, manifest } = await readV2033Contract();
  const mutations = generateExecutableTokenMutations(document, manifest);
  for (const mutation of [
    mutations.find(
      (entry) => entry.mutation.kind === "migration-source-reorder",
    ),
    mutations.find(
      (entry) =>
        entry.unitId === "migration.function.public.enforce_stock_import_parse_run_import_kind_lineage"
        && entry.mutation.kind === "replace",
    ),
  ]) {
    assert.ok(mutation, "ordered import-kind mutation must exist");
    const changed = mutateContractUnit(document, mutation.unitId, mutation.mutation);
    const { checks } = await collectV2033Sources(changed.migrationSources, changed.querySource);
    assert.equal(
      checks.find((check) => check.code === mutation.expectedCode)?.status,
      "fail",
      `${mutation.unitId} ${mutation.mutation.kind}`,
    );
  }
});

test("V2-033 database gate owns raw authority and cleanup marker drift", async () => {
  const { migrationSource, querySource } = await readV2033Contract();
  for (const mutation of [
    {
      source: migrationSource.replace(
        "capability.capability = 'import.parser.raw_values.read'",
        "capability.capability = 'import.parser.raw_values.choose'",
      ),
      code: "DRIFT-DB-V2-033-RAW-PROJECTION",
    },
    {
      source: migrationSource.replaceAll(
        "v2_033_cleanup_v1",
        "v2_033_cleanup_unbound",
      ),
      code: "DRIFT-DB-V2-033-STAGED-ROW-IMMUTABLE",
    },
    {
      source: migrationSource.replace(
        "REVOKE ALL ON FUNCTION public.seed_import_parser_guards_for_outlet() FROM PUBLIC, zapna_core_runtime, zapna_import_parser_raw_executor, zapna_import_parser_maintenance;",
        "",
      ),
      code: "DRIFT-DB-V2-033-GUARD-POLICY",
    },
  ]) {
    assert.notEqual(mutation.source, migrationSource, "mutation must change source");
    const { checks } = await collectV2033Sources(mutation.source, querySource);
    assert.equal(
      checks.find((check) => check.code === mutation.code)?.status,
      "fail",
      mutation.code,
    );
  }
});

test("database gate accepts standard tenant tables and controlled V2-004 tables", async () => {
  const root = await fixtureRoot("zapna-db-gate-pass");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026ImportControlRoomPermissionsMigration(
    root,
    v2026ImportControlRoomPermissionsMigrationSource,
  );
  await writeV2026ImportControlRoomActionEnforcementMigration(
    root,
    v2026ImportControlRoomActionEnforcementMigrationSource,
  );
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(root, validV2024CatalogMigrationFixture());
  await writeV2033Contract(root);
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.deepEqual(failedCodes(checks), []);
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-WEBHOOK-CONTROLLED")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-RATE-POLICY-CONTROLLED")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-004-AUDIT-APPEND-ONLY")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find(
      (check) => check.code === "DRIFT-DB-V2-004-PLATFORM-AUDIT-POLICY",
    )?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-050-TABLES")?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-050-OBSERVATION-PRIVACY")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-050-AUDIT-APPEND-ONLY")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-AUTH-TABLES")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-SAFE-COLUMNS")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-CAPABILITY-RLS")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-DEVICE-POSTURE")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-AUTH-SECURITY-EVENT")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-PHONE-RISK-TABLES")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-PROOF-SEND-RLS")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find(
      (check) => check.code === "DRIFT-DB-V2-026-STEP-UP-ACTION-SCHEMA",
    )?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find(
      (check) => check.code === "DRIFT-DB-V2-026-STEP-UP-CHALLENGE-SCHEMA",
    )?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-TWO-PERSON-APPROVAL")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-RATE-LIMIT-POLICY")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-026-RATE-LIMIT-COUNTER")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-032-GUARDRAIL-EVENT-TABLE")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-032-GUARDRAIL-EVENT-SAFE-REF")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-032-GUARDRAIL-EVENT-AUDIT")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-024-CATALOG-TABLES")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-024-CATALOG-RLS")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-024-MONEY-QUANTITY")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-024-PUBLISH-LEDGER")
      ?.status,
    "pass",
  );
  assert.equal(
    checks.find(
      (check) => check.code === "DRIFT-DB-V2-024-PUBLISH-APPROVAL-EVIDENCE",
    )?.status,
    "pass",
  );
  assert.equal(
    checks.find((check) => check.code === "DRIFT-DB-V2-024-PUBLISHED-PRICE")
      ?.status,
    "pass",
  );
});

const v2029UploadGateCodes = [
  "DRIFT-DB-V2-029-FRESH-PRODUCE",
  "DRIFT-DB-V2-029-UPLOAD-TABLES",
  "DRIFT-DB-V2-029-UPLOAD-SCOPE",
  "DRIFT-DB-V2-029-UPLOAD-RLS",
  "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
  "DRIFT-DB-V2-029-VARIANT-LINEAGE",
  "DRIFT-DB-V2-029-SUPPORT-BINDING",
  "DRIFT-DB-V2-029-SUPPORT-AUTHORITY",
  "DRIFT-DB-V2-029-UPLOAD-INDEXES",
  "DRIFT-DB-V2-029-QUERY-CLASSIFICATION",
  "DRIFT-DB-V2-029-TENANT-QUERY-SCOPE",
  "DRIFT-DB-V2-029-WORKER-TIMING",
  "DRIFT-DB-V2-029-SAFE-QUERY",
  "DRIFT-DB-V2-029-SQLC-OWNERSHIP",
  "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
  "DRIFT-DB-V2-029-ACTION-REGISTRY",
];

test("V2-029 database gate accepts the exact upload persistence contract", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2029-pass");
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  for (const code of v2029UploadGateCodes) {
    assert.equal(
      checks.find((check) => check.code === code)?.status,
      "pass",
      `${code} must exist and accept the canonical V2-029 fixture`,
    );
  }
});

test("V2-029 database gate enforces fresh produce persistence compatibility", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2029-fresh-pass");
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());
  const checks = await dbGate.collectDatabaseMigrationChecks(root);
  assert.equal(
    checks.find(
      (check) => check.code === "DRIFT-DB-V2-029-FRESH-PRODUCE",
    )?.status,
    "pass",
    "V2-029 must enforce the exact additive fresh-produce migration and sheet-query contract",
  );
});

test("V2-029 fresh produce gate rejects migration and query drift", async () => {
  const drifts = [
    {
      name: "missing fresh kind",
      migration: v2029FreshProduceMigrationSource.replace(
        "'stock_sheet', 'fresh_produce_sheet', 'product_image'",
        "'stock_sheet', 'product_image'",
      ),
    },
    {
      name: "extra upload kind",
      migration: v2029FreshProduceMigrationSource.replace(
        "'fresh_produce_sheet', 'product_image'",
        "'fresh_produce_sheet', 'document', 'product_image'",
      ),
    },
    {
      name: "missing fresh guard",
      migration: v2029FreshProduceMigrationSource.replace(
        "    'uploads.fresh_produce_sheet.enabled',\n",
        "",
      ),
    },
    {
      name: "extra guard",
      migration: v2029FreshProduceMigrationSource.replace(
        "    'uploads.fresh_produce_sheet.enabled',",
        "    'uploads.fresh_produce_sheet.enabled',\n    'uploads.document.enabled',",
      ),
    },
    {
      name: "rollback does not inspect fresh uploads",
      migration: v2029FreshProduceMigrationSource.replace(
        "WHERE kind = 'fresh_produce_sheet'",
        "WHERE kind = 'stock_sheet'",
      ),
    },
    {
      name: "readiness omits fresh",
      queries: v2029UploadQueriesSource.replace(
        "kind IN ('stock_sheet', 'fresh_produce_sheet')",
        "kind = 'stock_sheet'",
      ),
    },
    {
      name: "completion omits fresh",
      queries: v2029UploadQueriesSource.replace(
        "    kind IN ('stock_sheet', 'fresh_produce_sheet')",
        "    kind = 'stock_sheet'",
      ),
    },
  ];

  for (const drift of drifts) {
    const root = await fixtureRoot(
      `zapna-db-gate-v2029-fresh-${drift.name.replaceAll(" ", "-")}`,
    );
    await writeV2029Migration(root, validV2029UploadMigrationFixture());
    await writeV2029Queries(root, drift.queries ?? validV2029UploadQueriesFixture());
    if (drift.migration) {
      await writeV2029FreshProduceMigration(root, drift.migration);
    }
    const checks = await dbGate.collectDatabaseMigrationChecks(root);
    assert.equal(
      checks.find(
        (check) => check.code === "DRIFT-DB-V2-029-FRESH-PRODUCE",
      )?.status,
      "fail",
      `${drift.name} must fail the fresh-produce contract`,
    );
  }
});

test("V2-029 database gate rejects variant storage authority migration drift", async () => {
  const drifts = [
    ["unbounded envelope", "BETWEEN 64 AND 4096", ">= 1"],
    ["noncanonical token", "'^[0-9a-f]{64}$'", "'^[0-9A-Fa-f]+$'"],
    ["nonunique token", "CREATE UNIQUE INDEX product_image_variant_opaque_reference_unique", "CREATE INDEX product_image_variant_opaque_reference_unique"],
    ["destructive down", "-- Expand-only storage authority is intentionally retained.", "DROP INDEX product_image_variant_opaque_reference_unique;"],
  ];

  for (const [name, expected, replacement] of drifts) {
    const root = await fixtureRoot(
      `zapna-db-gate-v2029-variant-storage-${name.replaceAll(" ", "-")}`,
    );
    await writeV2029Migration(root, validV2029UploadMigrationFixture());
    await writeV2029Queries(root, validV2029UploadQueriesFixture());
    await writeV2029VariantStorageMigration(
      root,
      v2029VariantStorageMigrationSource.replace(expected, replacement),
    );

    const checks = await dbGate.collectDatabaseMigrationChecks(root);
    assert.equal(
      checks.find(
        (check) => check.code === "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
      )?.status,
      "fail",
      `${name} must fail the exact variant storage migration contract`,
    );
  }
});

test("V2-029 database gate rejects drift in the sealed ready-source projection", async () => {
  const canonical = validV2029UploadQueriesFixture();
  const drifts = [
    ["wildcard projection", "SELECT tenant_id, store_id, outlet_id, upload_id, kind, state, scan_state,\n       processing_state, detected_content_type, final_size_bytes,\n       content_sha256, ready_at, storage_reference_envelope", "SELECT *"],
    ["missing sealed reference", ", storage_reference_envelope\nFROM upload_object", "\nFROM upload_object"],
    ["extra persisted field", "storage_reference_envelope\nFROM upload_object", "storage_reference_envelope, original_filename\nFROM upload_object"],
    ["kind filter changes denial semantics", "  AND upload_id = @upload_id::uuid;", "  AND upload_id = @upload_id::uuid\n  AND kind = 'stock_sheet';"],
  ];

  for (const [name, expected, replacement] of drifts) {
    const root = await fixtureRoot(`zapna-db-gate-v2029-source-${name.replaceAll(" ", "-")}`);
    await writeV2029Migration(root, validV2029UploadMigrationFixture());
    await writeV2029Queries(root, mutateV2029QueryDefinition(
      canonical,
      "GetV2029ReadyStockSheetSourceCandidate",
      (definition) => definition.replace(expected, replacement),
    ));

    const checks = await dbGate.collectDatabaseMigrationChecks(root);
    assert.equal(
      checks.find((check) => check.code === "DRIFT-DB-V2-029-SAFE-QUERY")?.status,
      "fail",
      `${name} must fail the recurring V2-029 read-projection gate`,
    );
  }
});

test("V2-029 database gate rejects drift in the private variant-origin projection", async () => {
  const canonical = validV2029UploadQueriesFixture();
  const drifts = [
    ["wildcard projection", "SELECT variant.tenant_id,", "SELECT variant.*,"],
    ["missing exact token", "  AND variant.opaque_reference = @opaque_reference::char(64)\n", ""],
    ["index-disabling token cast", "@opaque_reference::char(64)", "@opaque_reference::text"],
    ["unbounded duplicate detection", "LIMIT 2;", ""],
    ["missing parent state", "       parent.state AS parent_state,\n", ""],
  ];

  for (const [name, expected, replacement] of drifts) {
    const root = await fixtureRoot(`zapna-db-gate-v2029-variant-origin-${name.replaceAll(" ", "-")}`);
    await writeV2029Migration(root, validV2029UploadMigrationFixture());
    await writeV2029Queries(root, mutateV2029QueryDefinition(
      canonical,
      "ListV2029VariantOriginCandidates",
      (definition) => definition.replace(expected, replacement),
    ));

    const checks = await dbGate.collectDatabaseMigrationChecks(root);
    assert.equal(
      checks.find((check) => check.code === "DRIFT-DB-V2-029-SAFE-QUERY")?.status,
      "fail",
      `${name} must fail the recurring private origin-projection gate`,
    );
  }
});

test("V2-029 database gate rejects multiple sqlc owners and raw facade SQL", async () => {
  const drifts = [
    {
      name: "duplicate sqlc owner",
      path: "services/core/sqlc.duplicate.yaml",
      source: v2029SQLCConfigSource,
    },
    {
      name: "missing sqlc owner",
      path: "services/core/sqlc.v2_029.yaml",
      source: v2029SQLCConfigSource.replace(
        "internal/db/queries/v2_029_uploads.sql",
        "internal/db/queries/v2_029_uploads_drift.sql",
      ),
    },
    {
      name: "raw facade SQL",
      path: "services/core/internal/db/queries_v2_029.go",
      source: `${v2029QueryFacadeSource}\nconst v2029RawSQL = "DELETE FROM upload_object"\n`,
    },
    {
      name: "missing facade",
      path: "services/core/internal/db/queries_v2_029.go",
      source: "",
    },
  ];

  for (const drift of drifts) {
    const root = await fixtureRoot(
      `zapna-db-gate-v2029-sqlc-${drift.name.replaceAll(" ", "-")}`,
    );
    await writeV2029Migration(root, validV2029UploadMigrationFixture());
    await writeV2029Queries(root, validV2029UploadQueriesFixture());
    await writeSourceFile(root, drift.path, drift.source);

    const checks = await dbGate.collectDatabaseMigrationChecks(root);

    assert.equal(
      checks.find(
        (check) => check.code === "DRIFT-DB-V2-029-SQLC-OWNERSHIP",
      )?.status,
      "fail",
      `${drift.name} must fail the recurring V2-029 sqlc ownership gate`,
    );
  }
});

test("V2-029 database gate rejects upload schema outside its owned migration", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2029-wrong-migration");
  await writeSourceFile(
    root,
    "services/core/migrations/202607100099_unowned_upload_schema.sql",
    validV2029UploadMigrationFixture(),
  );
  await writeV2029Queries(root, validV2029UploadQueriesFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  for (const code of v2029UploadGateCodes.filter(
    (candidate) =>
      ![
        "DRIFT-DB-V2-029-QUERY-CLASSIFICATION",
        "DRIFT-DB-V2-029-TENANT-QUERY-SCOPE",
        "DRIFT-DB-V2-029-SQLC-OWNERSHIP",
      ].includes(candidate),
  )) {
    assert.ok(
      failedCodes(checks).includes(code),
      `${code} must inspect the owned V2-029 migration rather than aggregate SQL`,
    );
  }
});

test("V2-029 database gate rejects later migration weakening", async () => {
  const laterDrifts = [
    "ALTER TABLE upload_object NO FORCE ROW LEVEL SECURITY;",
    "ALTER TABLE upload_object DROP CONSTRAINT upload_object_state_check;",
    "ALTER TABLE upload_object DROP CONSTRAINT upload_object_kind_check;",
    "ALTER TABLE upload_guard_policy DROP CONSTRAINT upload_guard_policy_guard_key_check;",
    "ALTER POLICY upload_object_platform_worker_resolve_select ON upload_object USING (true);",
    "DROP POLICY upload_support_case_scope_platform_resolve_select ON upload_support_case_scope;",
    "CREATE POLICY upload_object_later_bypass ON upload_object FOR SELECT USING (true);",
    "CREATE INDEX upload_object_later_bypass_idx ON upload_object (state);",
    "CREATE TABLE upload_later_sidecar (sidecar_id UUID PRIMARY KEY);",
    "CREATE TABLE v2_029_upload_object_alias (alias_id UUID PRIMARY KEY);",
    'CREATE TABLE "v2_029_upload_object_alias" (alias_id UUID PRIMARY KEY);',
    'CREATE TABLE "v2_029_sidecar" (sidecar_id UUID PRIMARY KEY);',
    "DROP TABLE upload_guard_policy;",
    "TRUNCATE TABLE auth_step_up_action;",
    "UPDATE auth_step_up_action SET enabled = true, enforcement_mode = 'enforce' WHERE action_key = 'v2_029_upload_support_case_bind';",
    "UPDATE auth_step_up_action SET enabled = true WHERE action_key = 'v2_029_' || 'upload_support_case_bind';",
    "DO $$ BEGIN EXECUTE 'ALTER POLICY upload_object_platform_worker_resolve_select ON upload_object USING (true)'; END $$;",
    "DO $$ BEGIN EXECUTE 'ALTER TABLE ' || 'upload_' || 'object NO FORCE ROW LEVEL SECURITY'; END $$;",
    'ALTER TABLE U&"upload\\005fobject" NO FORCE ROW LEVEL SECURITY;',
  ];

  for (const [index, laterSQL] of laterDrifts.entries()) {
    const root = await fixtureRoot(`zapna-db-gate-v2029-later-drift-${index}`);
    await writeV2029Migration(root, validV2029UploadMigrationFixture());
    await writeV2029Queries(root, validV2029UploadQueriesFixture());
    await writeSourceFile(
      root,
      `services/core/migrations/2026071100${index + 10}_v2_029_later_drift.sql`,
      `-- +goose Up\n${laterSQL}`,
    );

    const checks = await dbGate.collectDatabaseMigrationChecks(root);

    assert.ok(
      failedCodes(checks).includes(
        "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
      ),
      `later migration drift must fail final-state verification: ${laterSQL}`,
    );
  }
});

test("V2-029 database gate permits a later V2-033 read-only upload lineage reference", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2029-v2033-read-only-lineage");
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());
  const v2033ImportKindMigration = await readFile(
    new URL(
      "../../services/core/migrations/202607280033_v2_033_import_kind.sql",
      import.meta.url,
    ),
    "utf8",
  );
  assert.match(
    v2033ImportKindMigration,
    /FROM\s+public\.upload_object\s+AS\s+upload/i,
    "the regression fixture must retain V2-033's read-only upload lineage shape",
  );
  await writeSourceFile(
    root,
    "services/core/migrations/202607280033_v2_033_import_kind.sql",
    v2033ImportKindMigration,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    !failedCodes(checks).includes("DRIFT-DB-V2-029-MIGRATION-FINAL-STATE"),
    "a later migration may read upload lineage without being treated as V2-029 mutation drift",
  );
});

test("V2-029 database gate accepts an exact additive safe-view upgrade", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2029-safe-view-upgrade");
  const migration = validV2029UploadMigrationFixture();
  await writeV2029Migration(root, migration);
  await writeV2029Queries(root, validV2029UploadQueriesFixture());
  const safeView = migration.match(
    /CREATE VIEW v2029_upload_safe_metadata[\s\S]*?deleted_at IS NULL;/i,
  )?.[0];
  assert.ok(safeView, "fixture must contain the canonical safe metadata view");
  await writeSourceFile(
    root,
    "services/core/migrations/202607100032_v2_029_safe_view_upgrade.sql",
    `-- +goose Up\n${safeView
      .replace(/^CREATE VIEW/i, "CREATE OR REPLACE VIEW")
      .replace("uploaded_by_actor_id, created_at, updated_at", "uploaded_by_actor_id, created_at, updated_at, ready_at")}`,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  for (const code of v2029UploadGateCodes) {
    assert.equal(
      checks.find((check) => check.code === code)?.status,
      "pass",
      `${code} must accept an exact forward-only replacement of the owned safe view`,
    );
  }
});

test("V2-029 database gate ignores unrelated later migration work", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2029-unrelated-later-work");
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());
  await writeSourceFile(
    root,
    "services/core/migrations/202607120001_v2_099_unrelated.sql",
    `-- +goose Up
    CREATE TABLE upload_future_feature (
      id UUID PRIMARY KEY,
      note TEXT NOT NULL
    );
    INSERT INTO upload_future_feature (id, note)
    VALUES ('00000000-0000-0000-0000-000000000099', 'upload_object');
    ALTER TABLE auth_step_up_action
      ADD COLUMN IF NOT EXISTS future_metadata JSONB;
    ALTER TABLE auth_step_up_action ENABLE ROW LEVEL SECURITY;
    CREATE INDEX auth_two_person_approval_v2099_future_idx
      ON auth_two_person_approval (status);
    CREATE POLICY auth_two_person_approval_v2099_future_select
      ON auth_two_person_approval FOR SELECT USING (false);
    INSERT INTO auth_step_up_action (action_key)
    VALUES ('v2_099_future_action');`,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  for (const code of v2029UploadGateCodes) {
    assert.equal(
      checks.find((check) => check.code === code)?.status,
      "pass",
      `${code} must ignore unrelated later migration objects and data`,
    );
  }
});

test("V2-029 database gate ignores unrelated later security-definer functions", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2029-unrelated-security-definer",
  );
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());
  await writeSourceFile(
    root,
    "services/core/migrations/202607120001_v2_099_unrelated.sql",
    `-- +goose Up
    CREATE OR REPLACE FUNCTION v2099_unrelated_admin_operation()
    RETURNS void
    LANGUAGE plpgsql
    SECURITY DEFINER
    AS $$
    BEGIN
      RETURN;
    END;
    $$;`,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  for (const code of v2029UploadGateCodes) {
    assert.equal(
      checks.find((check) => check.code === code)?.status,
      "pass",
      `${code} must scope security-mode checks to V2-029 functions`,
    );
  }
});

test("V2-029 database gate rejects dynamic security-definer V2-029 functions", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2029-dynamic-security-definer",
  );
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());
  await writeSourceFile(
    root,
    "services/core/migrations/202607120001_v2_099_unrelated.sql",
    `-- +goose Up
    DO $$
    BEGIN
      EXECUTE 'CREATE FUNCTION v2029_unrelated_dynamic() RETURNS void LANGUAGE plpgsql SECURITY DEFINER AS $function$ BEGIN RETURN; END; $function$';
    END;
    $$;`,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.equal(
    checks.find(
      (check) => check.code === "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
    )?.status,
    "fail",
  );
});

test("V2-029 database gate rejects assigned dynamic security-definer V2-029 functions", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2029-assigned-dynamic-security-definer",
  );
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());
  await writeSourceFile(
    root,
    "services/core/migrations/202607120001_v2_099_unrelated.sql",
    `-- +goose Up
    DO $do$
    DECLARE sql text;
    BEGIN
      sql := 'CREATE FUNCTION v2029_bad() RETURNS void LANGUAGE plpgsql SECURITY DEFINER';
      EXECUTE sql;
    END;
    $do$;`,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.equal(
    checks.find(
      (check) => check.code === "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
    )?.status,
    "fail",
  );
});

test("V2-029 database gate conservatively tracks assigned dynamic SQL", async (t) => {
  const evasions = [
    "IF current_setting('app.dynamic_sql', true) IS NOT NULL THEN sql := 'CREATE FUNCTION v2029_conditional() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'; END IF; EXECUTE sql",
    "sql := 'CREATE FUNCTION v2029_outer() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'; DECLARE sql text; BEGIN sql := 'CREATE FUNCTION v2099_inner() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'; END; EXECUTE sql",
    "sql := 'CREATE FUNCTION v2029_reassigned() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'; sql := 'CREATE FUNCTION v2099_replacement() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'; EXECUTE sql",
  ];

  for (const [index, body] of evasions.entries()) {
    await t.test(body, async () => {
      const root = await fixtureRoot(
        `zapna-db-gate-v2029-assigned-control-flow-${index}`,
      );
      await writeV2029Migration(root, validV2029UploadMigrationFixture());
      await writeV2029Queries(root, validV2029UploadQueriesFixture());
      await writeSourceFile(
        root,
        "services/core/migrations/202607120001_v2_099_unrelated.sql",
        `-- +goose Up\nDO $do$ DECLARE sql text; BEGIN ${body}; END; $do$;`,
      );

      const checks = await dbGate.collectDatabaseMigrationChecks(root);

      assert.equal(
        checks.find(
          (check) => check.code === "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
        )?.status,
        "fail",
      );
    });
  }
});

test("V2-029 database gate ignores unrelated dynamic security-definer functions", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2029-unrelated-dynamic-security-definer",
  );
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());
  await writeSourceFile(
    root,
    "services/core/migrations/202607120001_v2_099_unrelated.sql",
    `-- +goose Up
    DO $$
    BEGIN
      EXECUTE 'CREATE FUNCTION v2099_unrelated_dynamic() RETURNS void LANGUAGE plpgsql SECURITY DEFINER AS $function$ BEGIN RETURN; END; $function$';
    END;
    $$;`,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  for (const code of v2029UploadGateCodes) {
    assert.equal(
      checks.find((check) => check.code === code)?.status,
      "pass",
      `${code} must ignore unrelated dynamic function DDL`,
    );
  }
});

test("V2-029 database gate rejects dynamic security-definer identifier evasions", async (t) => {
  const evasions = [
    "EXECUTE format('CREATE FUNCTION %I() RETURNS void LANGUAGE plpgsql SECURITY DEFINER', 'v2029_bad')",
    "EXECUTE $sql$CREATE FUNCTION v2029_bad() RETURNS void LANGUAGE plpgsql SECURITY DEFINER$sql$",
    "EXECUTE 'CREATE FUNCTION ' || fn || '() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'",
    "EXECUTE format('CREATE FUNCTION %s() RETURNS void LANGUAGE plpgsql SECURITY DEFINER', 'v2029_bad')",
    "EXECUTE format('CREATE FUNCTION %I.%I() RETURNS void LANGUAGE plpgsql SECURITY DEFINER', 'public', 'v2029_bad')",
    "EXECUTE (format('CREATE FUNCTION %I() RETURNS void LANGUAGE plpgsql SECURITY DEFINER', 'v2029_bad'))",
    "EXECUTE format('CREATE FUNCTION %I() RETURNS void LANGUAGE plpgsql SECURITY DEFINER', 'v2029_bad')::text",
    "EXECUTE 'CREATE FUNCTION public.v2029_bad() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'",
    "EXECUTE 'CREATE FUNCTION \"v2029_bad\"() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'",
    "EXECUTE 'CREATE/*x*/FUNCTION v2029_bad() RETURNS void LANGUAGE plpgsql SECURITY/*x*/DEFINER'",
  ];

  for (const [index, executeSQL] of evasions.entries()) {
    await t.test(executeSQL, async () => {
      const root = await fixtureRoot(`zapna-db-gate-v2029-dynamic-evasion-${index}`);
      await writeV2029Migration(root, validV2029UploadMigrationFixture());
      await writeV2029Queries(root, validV2029UploadQueriesFixture());
      await writeSourceFile(
        root,
        "services/core/migrations/202607120001_v2_099_unrelated.sql",
        `-- +goose Up\nDO $$ BEGIN ${executeSQL}; END; $$;`,
      );

      const checks = await dbGate.collectDatabaseMigrationChecks(root);

      assert.equal(
        checks.find(
          (check) => check.code === "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
        )?.status,
        "fail",
      );
    });
  }
});

test("V2-029 database gate ignores non-executable function-like strings", async (t) => {
  const separations = [
    "INSERT INTO unrelated_note (body) VALUES ('CREATE FUNCTION v2029_fake() RETURNS void LANGUAGE plpgsql SECURITY DEFINER');",
    "CREATE FUNCTION v2099_unrelated_body() RETURNS text LANGUAGE sql AS $$ SELECT 'CREATE FUNCTION v2029_fake() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'; $$;",
    "DO $do$ BEGIN EXECUTE 'INSERT INTO unrelated_note (body) VALUES (''CREATE FUNCTION v2029_fake() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'')'; END; $do$;",
    "DO $do$ BEGIN EXECUTE $sql$CREATE FUNCTION v2099_unrelated_body() RETURNS text LANGUAGE sql SECURITY DEFINER AS $body$ SELECT 'CREATE FUNCTION v2029_fake() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'; $body$$sql$; END; $do$;",
    "DO $do$ BEGIN EXECUTE $sql$CREATE FUNCTION v2099_unrelated_dynamic() RETURNS void LANGUAGE plpgsql SECURITY DEFINER$sql$; END; $do$;",
    "DO $do$ BEGIN EXECUTE 'CREATE FUNCTION v2099_' || 'unrelated_dynamic() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'; END; $do$;",
    "DO $do$ BEGIN EXECUTE format('CREATE FUNCTION %I.%I() RETURNS void LANGUAGE plpgsql SECURITY DEFINER', 'public', 'v2099_unrelated_dynamic'); END; $do$;",
    "DO $do$ BEGIN EXECUTE (format('CREATE FUNCTION %I() RETURNS void LANGUAGE plpgsql SECURITY DEFINER', 'v2099_unrelated_dynamic')); END; $do$;",
    "DO $do$ BEGIN EXECUTE format('CREATE FUNCTION %I() RETURNS void LANGUAGE plpgsql SECURITY DEFINER', 'v2099_unrelated_dynamic')::text; END; $do$;",
    "DO $do$ DECLARE sql text; BEGIN sql := 'CREATE FUNCTION v2099_assigned_dynamic() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'; EXECUTE sql; END; $do$;",
    "DO $do$ DECLARE sql text; BEGIN sql := 'INSERT INTO unrelated_note (body) VALUES (''CREATE FUNCTION v2029_fake() RETURNS void LANGUAGE plpgsql SECURITY DEFINER'')'; EXECUTE sql; END; $do$;",
    "DO $do$ DECLARE sql text; BEGIN sql := current_setting('app.v2099_dynamic_sql', true); EXECUTE sql; END; $do$;",
  ];

  for (const [index, laterSQL] of separations.entries()) {
    await t.test(laterSQL, async () => {
      const root = await fixtureRoot(`zapna-db-gate-v2029-data-separation-${index}`);
      await writeV2029Migration(root, validV2029UploadMigrationFixture());
      await writeV2029Queries(root, validV2029UploadQueriesFixture());
      await writeSourceFile(
        root,
        "services/core/migrations/202607120001_v2_099_unrelated.sql",
        `-- +goose Up\n${laterSQL}`,
      );

      const checks = await dbGate.collectDatabaseMigrationChecks(root);

      assert.equal(
        checks.find(
          (check) => check.code === "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
        )?.status,
        "pass",
      );
    });
  }
});

test("V2-029 database gate ignores security-mode text in an owned function body", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2029-owned-function-body-text");
  const migration = validV2029UploadMigrationFixture().replace(
    "AS $$\nBEGIN\n  IF OLD.action_key",
    () =>
      "AS $$\nBEGIN\n  -- inert body string: 'SECURITY DEFINER'\n  IF OLD.action_key",
  );
  assert.notEqual(migration, validV2029UploadMigrationFixture());
  await writeV2029Migration(root, migration);
  await writeV2029Queries(root, validV2029UploadQueriesFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.equal(
    checks.find(
      (check) => check.code === "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
    )?.status,
    "pass",
  );
});

test("V2-029 database gate rejects upload persistence drift", async () => {
  const migration = validV2029UploadMigrationFixture();
  const queries = validV2029UploadQueriesFixture();
  const tableNames = [
    "upload_object",
    "product_image_variant",
    "upload_guard_policy",
    "upload_support_case_scope",
  ];
  const tenantTables = [
    "upload_object",
    "product_image_variant",
    "upload_guard_policy",
  ];
  const platformPolicies = [
    {
      table: "upload_object",
      name: "upload_object_platform_worker_discover_select",
      command: "SELECT",
      action: "v2_029_upload_worker_discover",
      actorClause:
        "AND current_setting('app.actor_id', true) = 'service:v2-029-upload-worker'",
    },
    {
      table: "upload_object",
      name: "upload_object_platform_worker_observe_select",
      command: "SELECT",
      action: "v2_029_upload_worker_observe",
      actorClause:
        "AND current_setting('app.actor_id', true) = 'service:v2-029-upload-worker'",
    },
    {
      table: "api_audit_log",
      name: "api_audit_log_v2029_upload_support_resolve_select",
      command: "SELECT",
      action: "v2_029_upload_support_case_resolve",
      actorClause:
        "AND current_setting('app.actor_id', true) = actor_id",
    },
    {
      table: "api_audit_log",
      name: "api_audit_log_v2029_upload_support_resolve_insert",
      command: "INSERT",
      action: "v2_029_upload_support_case_resolve",
      actorClause:
        "AND current_setting('app.actor_id', true) = actor_id",
    },
    {
      table: "upload_object",
      name: "upload_object_platform_worker_resolve_select",
      command: "SELECT",
      action: "v2_029_upload_worker_resolve",
      actorClause:
        "AND current_setting('app.actor_id', true) = 'service:v2-029-upload-worker'",
    },
  ];
  const indexDefinitions = [
    "CREATE UNIQUE INDEX IF NOT EXISTS auth_two_person_approval_request_target_v2029_idx ON auth_two_person_approval (request_id, target_hash, tenant_id, case_id, requester_actor_id);",
    "CREATE INDEX IF NOT EXISTS upload_object_state_scan_work_idx ON upload_object (state, scan_state, next_attempt_at, lease_expires_at, tenant_id, store_id, outlet_id, upload_id);",
    "CREATE INDEX IF NOT EXISTS upload_object_processing_work_idx ON upload_object (state, processing_state, next_attempt_at, lease_expires_at, tenant_id, store_id, outlet_id, upload_id);",
    "CREATE INDEX IF NOT EXISTS upload_object_checksum_lookup_idx ON upload_object (tenant_id, store_id, outlet_id, content_sha256) WHERE content_sha256 IS NOT NULL;",
    "CREATE INDEX IF NOT EXISTS upload_object_uploader_history_idx ON upload_object (tenant_id, store_id, outlet_id, uploaded_by_actor_id, created_at DESC);",
    "CREATE INDEX IF NOT EXISTS upload_support_case_scope_exact_idx ON upload_support_case_scope (case_id, upload_id, binder_actor_id, status, expires_at);",
  ];
  const namedTenantScopeQueries = [
    ["GetV2029UploadForFinalize", ""],
    ["GetV2029UploadForCancel", ""],
    ["MarkV2029UploadUploaded", ""],
    ["MarkV2029UploadFinalizePending", ""],
    ["FailV2029UploadValidation", ""],
    ["QueueV2029UploadForScan", ""],
    ["CancelV2029PendingUpload", ""],
    ["GetV2029ReadyStockSheetSourceCandidate", ""],
    ["GetV2029CleanStockSheetReadiness", ""],
    ["GetV2029CleanProductImageReadiness", "safe."],
    ["InsertV2029ProductImageVariantSet", "upload."],
    ["ListV2029ProductImageVariants", ""],
    ["ListV2029VariantOriginCandidates", "variant."],
    ["ListV2029UploadGuardSnapshot", ""],
    ["ListV2029LiveStorageReferenceInventory", ""],
  ];
  const valueScopedTenantQueries = [
    "CreateV2029UploadObject",
    "UpsertV2029UploadGuardPolicy",
  ];
  const workerTimingQueries = [
    ...[
      "ClaimV2029ScanWork",
      "ClaimV2029ProcessingWork",
      "ClaimV2029BlockedImageWork",
      "TakeOverV2029ExpiredScanWork",
      "TakeOverV2029ExpiredProcessingWork",
      "TakeOverV2029ExpiredBlockedImageWork",
    ].map((queryName) => [queryName, "v2029_upload_lease_window_valid"]),
    ...[
      "RequeueV2029ScannerTimeout",
      "RequeueV2029ProcessingFailure",
      "MarkV2029UploadProcessingBlocked",
      "ReleaseV2029BlockedImageWork",
    ].map((queryName) => [queryName, "v2029_upload_retry_window_valid"]),
    ...[
      "MarkV2029UploadScanClean",
      "MarkV2029UploadQuarantined",
      "ResumeV2029BlockedImageProcessing",
      "CompleteV2029UploadProcessing",
      "FailV2029UploadProcessing",
    ].map((queryName) => [queryName, "v2029_upload_observed_at_is_current"]),
  ];
  const cases = [
    ...tableNames.map((tableName) => ({
      name: `missing ${tableName} table`,
      code: "DRIFT-DB-V2-029-UPLOAD-TABLES",
      migration: migration.replace(
        `CREATE TABLE IF NOT EXISTS ${tableName}`,
        `CREATE TABLE IF NOT EXISTS ${tableName}_drift`,
      ),
      queries,
    })),
    {
      name: "owned migration creates an extra table",
      code: "DRIFT-DB-V2-029-UPLOAD-TABLES",
      migration: `${migration}
    CREATE TABLE IF NOT EXISTS upload_unowned_sidecar (
      sidecar_id UUID PRIMARY KEY
    );`,
      queries,
    },
    {
      name: "canonical query source gains an unclassified command",
      code: "DRIFT-DB-V2-029-QUERY-CLASSIFICATION",
      migration,
      queries: `${queries}\n-- name: UnclassifiedV2029Query :one\nSELECT 1;\n`,
    },
    ...[
      ["whole-set authority fence", "AND NOT EXISTS (", "AND ("],
      ["envelope null rejection", "input.storage_reference_envelope IS NULL", "input.storage_reference_envelope IS NOT NULL"],
      ["envelope bounds rejection", "octet_length(input.storage_reference_envelope) NOT BETWEEN 64 AND 4096", "octet_length(input.storage_reference_envelope) NOT BETWEEN 1 AND 4096"],
      ["opaque null rejection", "input.opaque_reference IS NULL", "input.opaque_reference IS NOT NULL"],
      ["opaque canonical rejection", "input.opaque_reference !~ '^[0-9a-f]{64}$'", "input.opaque_reference ~ '^[0-9a-f]{64}$'"],
      ["public null rejection", "input.public_reference IS NULL", "input.public_reference IS NOT NULL"],
      ["public opaque suffix rejection", "right(input.public_reference, length(input.opaque_reference) + 1) IS DISTINCT FROM '/' || input.opaque_reference", "right(input.public_reference, length(input.opaque_reference) + 1) = '/' || input.opaque_reference"],
    ].map(([name, authorityPredicate, weakenedPredicate]) => ({
      name: `InsertV2029ProductImageVariantSet loses ${name}`,
      code: "DRIFT-DB-V2-029-QUERY-CLASSIFICATION",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "InsertV2029ProductImageVariantSet",
        (definition) => definition.replace(authorityPredicate, weakenedPredicate),
      ),
    })),
    ...namedTenantScopeQueries.flatMap(([queryName, qualifier]) =>
      ["tenant", "store", "outlet"].map((scope) => ({
        name: `${queryName} loses ${scope} WHERE scope`,
        code: "DRIFT-DB-V2-029-TENANT-QUERY-SCOPE",
        migration,
        queries: mutateV2029QueryDefinition(
          queries,
          queryName,
          (definition) =>
            definition.replace(
              new RegExp(
                `^[ \\t]*(?:WHERE|AND)\\s+${qualifier.replace(".", "\\.")}${scope}_id\\s*=\\s*@${scope}_id::uuid\\s*\\r?\\n`,
                "mi",
              ),
              "",
            ),
        ),
      })),
    ),
    ...valueScopedTenantQueries.flatMap((queryName) =>
      ["tenant", "store", "outlet"].map((scope) => ({
        name: `${queryName} loses ${scope} value scope`,
        code: "DRIFT-DB-V2-029-TENANT-QUERY-SCOPE",
        migration,
        queries: mutateV2029QueryDefinition(
          queries,
          queryName,
          (definition) =>
            definition.replace(`@${scope}_id::uuid`, "NULL::uuid"),
        ),
      })),
    ),
    ...workerTimingQueries.map(([queryName, helperName]) => ({
      name: `${queryName} loses shared timing helper ${helperName}`,
      code: "DRIFT-DB-V2-029-WORKER-TIMING",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        queryName,
        (definition) => definition.replace(helperName, `${helperName}_drift`),
      ),
    })),
    ...[
      [
        "observed clock skew widens",
        "v2029_upload_observed_at_is_current",
        "statement_timestamp() - INTERVAL '5 seconds'",
        "statement_timestamp() - INTERVAL '5 minutes'",
      ],
      [
        "lease accepts a variable duration",
        "v2029_upload_lease_window_valid",
        "proposed_expiry = observed_at + INTERVAL '2 minutes'",
        "proposed_expiry <= observed_at + INTERVAL '2 minutes'",
      ],
      [
        "fixed lease duration drifts",
        "v2029_upload_lease_window_valid",
        "INTERVAL '2 minutes'",
        "INTERVAL '1 minute'",
      ],
      [
        "retry lower bound permits immediate retry",
        "v2029_upload_retry_window_valid",
        "proposed_attempt >= observed_at + INTERVAL '5 seconds'",
        "proposed_attempt >= observed_at",
      ],
      [
        "retry upper bound widens",
        "v2029_upload_retry_window_valid",
        "INTERVAL '5 minutes'",
        "INTERVAL '50 minutes'",
      ],
    ].map(([name, functionName, expected, replacement]) => ({
      name,
      code: "DRIFT-DB-V2-029-WORKER-TIMING",
      migration: mutateV2029FunctionDefinition(
        migration,
        functionName,
        (definition) => definition.replace(expected, replacement),
      ),
      queries,
    })),
    ...tableNames.flatMap((tableName) =>
      ["tenant_id", "store_id", "outlet_id"].map((columnName) => ({
        name: `${tableName} missing ${columnName} scope`,
        code: "DRIFT-DB-V2-029-UPLOAD-SCOPE",
        migration: mutateV2029TableDefinition(
          migration,
          tableName,
          (definition) =>
            definition.replace(
              new RegExp(`\\b${columnName}\\s+UUID\\s+NOT\\s+NULL,?`, "i"),
              "",
            ),
        ),
        queries,
      })),
    ),
    {
      name: "upload object loses same-scope outlet lineage",
      code: "DRIFT-DB-V2-029-UPLOAD-SCOPE",
      migration: replaceV2029SQLFragment(
        migration,
        "CONSTRAINT upload_object_scope_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),",
        "CONSTRAINT upload_object_scope_outlet_fkey FOREIGN KEY (outlet_id) REFERENCES outlet (outlet_id),",
      ),
      queries,
    },
    {
      name: "platform-resolved upload identity becomes ambiguous",
      code: "DRIFT-DB-V2-029-UPLOAD-SCOPE",
      migration: migration.replace(
        "CONSTRAINT upload_object_upload_id_unique UNIQUE (upload_id),",
        "",
      ),
      queries,
    },
    {
      name: "guard policy loses same-scope outlet lineage",
      code: "DRIFT-DB-V2-029-UPLOAD-SCOPE",
      migration: replaceV2029SQLFragment(
        migration,
        "CONSTRAINT upload_guard_policy_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),",
        "CONSTRAINT upload_guard_policy_outlet_fkey FOREIGN KEY (outlet_id) REFERENCES outlet (outlet_id),",
      ),
      queries,
    },
    ...[
      [
        "upload object loses uploader actor lineage",
        "CONSTRAINT upload_object_uploaded_by_actor_fkey FOREIGN KEY (uploaded_by_actor_id) REFERENCES auth_actor_identity (actor_id),",
      ],
      [
        "guard policy loses updater actor lineage",
        "CONSTRAINT upload_guard_policy_updater_actor_fkey FOREIGN KEY (updated_by_actor_id) REFERENCES auth_actor_identity (actor_id),",
      ],
    ].map(([name, definition]) => ({
      name,
      code: "DRIFT-DB-V2-029-UPLOAD-SCOPE",
      migration: replaceV2029SQLFragment(migration, definition, ""),
      queries,
    })),
    ...tableNames.flatMap((tableName) =>
      ["ENABLE", "FORCE"].map((mode) => ({
        name: `${tableName} missing ${mode.toLowerCase()} RLS`,
        code: "DRIFT-DB-V2-029-UPLOAD-RLS",
        migration: migration.replace(
          `ALTER TABLE ${tableName} ${mode} ROW LEVEL SECURITY;`,
          "",
        ),
        queries,
      })),
    ),
    ...tenantTables.map((tableName) => ({
      name: `${tableName} missing strict tenant policy`,
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: migration.replace(
        `CREATE POLICY ${tableName}_tenant_isolation ON ${tableName}`,
        `CREATE POLICY ${tableName}_tenant_isolation_drift ON ${tableName}`,
      ),
      queries,
    })),
    ...tenantTables.flatMap((tableName) => [
      {
        name: `${tableName} tenant policy weakens using predicate`,
        code: "DRIFT-DB-V2-029-UPLOAD-RLS",
        migration: mutateV2029PolicyDefinition(
          migration,
          `${tableName}_tenant_isolation`,
          (definition) =>
            definition.replace(
              "USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)",
              "USING (true)",
            ),
        ),
        queries,
      },
      {
        name: `${tableName} tenant policy weakens with-check predicate`,
        code: "DRIFT-DB-V2-029-UPLOAD-RLS",
        migration: mutateV2029PolicyDefinition(
          migration,
          `${tableName}_tenant_isolation`,
          (definition) =>
            definition.replace(
              "WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)",
              "WITH CHECK (true)",
            ),
        ),
        queries,
      },
    ]),
    {
      name: "support scope gains an ordinary tenant policy",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: migration.replace(
        "ALTER TABLE upload_support_case_scope FORCE ROW LEVEL SECURITY;",
        `ALTER TABLE upload_support_case_scope FORCE ROW LEVEL SECURITY;
    CREATE POLICY upload_support_case_scope_tenant_isolation ON upload_support_case_scope
      FOR SELECT
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);`,
      ),
      queries,
    },
    {
      name: "upload object regains a broad support select policy",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: migration.replace(
        "CREATE POLICY upload_guard_policy_tenant_isolation ON upload_guard_policy",
        `CREATE POLICY upload_object_platform_support_resolve_select ON upload_object
      FOR SELECT USING (true);

    CREATE POLICY upload_guard_policy_tenant_isolation ON upload_guard_policy`,
      ),
      queries,
    },
    ...platformPolicies.flatMap((policy) => [
      {
        name: `${policy.name} missing`,
        code: "DRIFT-DB-V2-029-UPLOAD-RLS",
        migration: migration.replace(
          `CREATE POLICY ${policy.name} ON ${policy.table}`,
          `CREATE POLICY ${policy.name}_drift ON ${policy.table}`,
        ),
        queries,
      },
      {
        name: `${policy.name} command widened`,
        code: "DRIFT-DB-V2-029-UPLOAD-RLS",
        migration: mutateV2029PolicyDefinition(
          migration,
          policy.name,
          (definition) =>
            definition.replace(`FOR ${policy.command}`, "FOR ALL"),
        ),
        queries,
      },
      {
        name: `${policy.name} action drift`,
        code: "DRIFT-DB-V2-029-UPLOAD-RLS",
        migration: mutateV2029PolicyDefinition(
          migration,
          policy.name,
          (definition) =>
            definition.replace(
              `'${policy.action}'`,
              "'v2_029_unapproved_action'",
            ),
        ),
        queries,
      },
      {
        name: `${policy.name} platform sentinel removed`,
        code: "DRIFT-DB-V2-029-UPLOAD-RLS",
        migration: mutateV2029PolicyDefinition(
          migration,
          policy.name,
          (definition) =>
            definition.replace(
              "NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid",
              "true",
            ),
        ),
        queries,
      },
      {
        name: `${policy.name} actor context removed`,
        code: "DRIFT-DB-V2-029-UPLOAD-RLS",
        migration: mutateV2029PolicyDefinition(
          migration,
          policy.name,
          (definition) =>
            definition.replace(
              policy.actorClause,
              "",
            ),
        ),
        queries,
      },
    ]),
    ...[
      [
        "worker resolver loses exact upload binding",
        "upload_object_platform_worker_resolve_select",
        "AND current_setting('app.upload_worker_upload_id', true) = upload_id::text",
        "",
      ],
      [
        "support bind retry loses consumed request binding",
        "upload_support_case_scope_platform_bind_select",
        "AND current_setting('app.two_person_request_id', true) = consumed_bind_request_id::text",
        "",
      ],
      [
        "support bind insert loses authenticated binder binding",
        "upload_support_case_scope_platform_bind_insert",
        "'v2_029_upload_support_case_bind', case_id, upload_id, binder_actor_id",
        "'v2_029_upload_support_case_bind', case_id, upload_id, NULL::uuid",
      ],
      [
        "support revoke loses exact case binding",
        "upload_support_case_scope_platform_revoke_update",
        "'v2_029_upload_support_case_bind', case_id, upload_id, binder_actor_id",
        "'v2_029_upload_support_case_bind', NULL::uuid, upload_id, binder_actor_id",
      ],
      [
        "support resolution loses exact upload binding",
        "upload_support_case_scope_platform_resolve_select",
        "'v2_029_upload_support_case_resolve', case_id, upload_id, binder_actor_id",
        "'v2_029_upload_support_case_resolve', case_id, NULL::uuid, binder_actor_id",
      ],
    ].map(([name, policyName, expected, replacement]) => ({
      name,
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029PolicyDefinition(
        migration,
        policyName,
        (definition) => definition.replace(expected, replacement),
      ),
      queries,
    })),
    {
      name: "shared worker eligibility strands blocked-image work",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029FunctionDefinition(
        migration,
        "v2029_upload_work_discoverable",
        (definition) => definition.replace(
          "WHEN row_state = 'processing' AND row_processing_state = 'blocked_by_policy' THEN",
          "WHEN false THEN",
        ),
      ),
      queries,
    },
    {
      name: "worker query discovery strands an expired blocked-image lease",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "DiscoverV2029UploadWorkCandidates",
        (definition) => definition.replace(
          "v2029_upload_work_discoverable(",
          "v2029_upload_work_discoverable_drift(",
        ),
      ),
    },
    {
      name: "expired blocked-image takeover query missing",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration,
      queries: queries.replace(
        "-- name: TakeOverV2029ExpiredBlockedImageWork :one",
        "-- name: TakeOverV2029ExpiredBlockedImageWorkDrift :one",
      ),
    },
    ...[
      ["upload_support_case_scope_platform_bind_select", "upload_support_case_scope"],
      ["upload_support_case_scope_platform_bind_insert", "upload_support_case_scope"],
      ["upload_support_case_scope_platform_revoke_select", "upload_support_case_scope"],
      ["upload_support_case_scope_platform_revoke_update", "upload_support_case_scope"],
      ["upload_support_case_scope_platform_resolve_select", "upload_support_case_scope"],
      ["auth_actor_capability_v2029_upload_lifecycle_select", "auth_actor_capability"],
      ["auth_two_person_approval_v2029_upload_bind_select", "auth_two_person_approval"],
      ["auth_two_person_approval_v2029_upload_lifecycle_select", "auth_two_person_approval"],
      ["auth_two_person_approval_v2029_upload_lifecycle_insert", "auth_two_person_approval"],
      ["auth_two_person_approval_v2029_upload_lifecycle_update", "auth_two_person_approval"],
      ["auth_two_person_approval_v2029_upload_bind_update", "auth_two_person_approval"],
      ["auth_two_person_approval_v2029_upload_resolve_select", "auth_two_person_approval"],
      ["auth_two_person_approval_proof_use_v2029_upload_lifecycle_select", "auth_two_person_approval_proof_use"],
      ["auth_two_person_approval_proof_use_v2029_upload_lifecycle_insert", "auth_two_person_approval_proof_use"],
      ["auth_two_person_approval_proof_use_v2029_upload_lifecycle_delete", "auth_two_person_approval_proof_use"],
    ].map(([policyName]) => ({
      name: `${policyName} missing`,
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: replaceV2029SQLFragment(
        migration,
        `CREATE POLICY ${policyName}`,
        `CREATE POLICY ${policyName}_drift`,
      ),
      queries,
    })),
    {
      name: "shared support authority accepts tenant-bearing support grants",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: migration.replace("AND capability.tenant_id IS NULL", ""),
      queries,
    },
    {
      name: "shared proof-use authority loses authoritative approval join",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: migration.replace(
        "AND v2029_upload_two_person_lifecycle_visible(",
        "AND true /* approval authority removed */ OR v2029_upload_two_person_lifecycle_visible(",
      ),
      queries,
    },
    {
      name: "shared support authority becomes security definer",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: migration.replace("LANGUAGE sql\nSTABLE\nAS $$", "LANGUAGE sql\nSTABLE\nSECURITY DEFINER\nAS $$"),
      queries,
    },
    ...[
      [
        "approval policy loses exact request binding",
        "AND current_setting('app.two_person_request_id', true) = row_request_id::text",
        "",
      ],
      [
        "approval policy loses tenant-bearing request requirement",
        "AND row_tenant_id IS NOT NULL",
        "",
      ],
      [
        "approval policy accepts non-case capability",
        "AND capability.source = 'support_case'",
        "AND capability.source = 'platform_membership'",
      ],
      [
        "approval policy capability widens from metadata read",
        "AND capability.capability = 'upload.metadata_read'",
        "AND capability.capability = 'upload.raw_file.read'",
      ],
    ].map(([name, expected, replacement]) => ({
      name,
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: migration.replace(expected, replacement),
      queries,
    })),
    {
      name: "UUID setting parser becomes case-sensitive",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029FunctionDefinition(
        migration,
        "v2029_current_uuid_setting",
        (definition) => definition.replace("~*", "~"),
      ),
      queries,
    },
    {
      name: "active duplicate request becomes current-request-only",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029PolicyDefinition(
        migration,
        "auth_two_person_approval_v2029_upload_lifecycle_select",
        (definition) =>
          definition.replace(
            "AND expires_at > now()",
            "AND request_id = v2029_current_uuid_setting('app.two_person_request_id') AND expires_at > now()",
          ),
      ),
      queries,
    },
    {
      name: "stale request retry loses expiry confinement",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029PolicyDefinition(
        migration,
        "auth_two_person_approval_v2029_upload_lifecycle_select",
        (definition) => definition.replace("AND expires_at <= now()", ""),
      ),
      queries,
    },
    {
      name: "lifecycle insert loses current request binding",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029PolicyDefinition(
        migration,
        "auth_two_person_approval_v2029_upload_lifecycle_insert",
        (definition) =>
          definition.replace(
            "AND request_id = v2029_current_uuid_setting('app.two_person_request_id')",
            "",
          ),
      ),
      queries,
    },
    {
      name: "proof-use insert loses current request binding",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029PolicyDefinition(
        migration,
        "auth_two_person_approval_proof_use_v2029_upload_lifecycle_insert",
        (definition) =>
          definition.replace(
            "request_id = v2029_current_uuid_setting('app.two_person_request_id')",
            "true",
          ),
      ),
      queries,
    },
    {
      name: "approval transition guard gains an early bypass",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029FunctionDefinition(
        migration,
        "v2029_guard_upload_two_person_transition",
        (definition) => definition.replace("BEGIN", "BEGIN\n  RETURN NEW;"),
      ),
      queries,
    },
    {
      name: "approval transition guard allows premature expiry",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029FunctionDefinition(
        migration,
        "v2029_guard_upload_two_person_transition",
        (definition) => definition.replace(
          "OR OLD.expires_at > statement_timestamp()",
          "",
        ),
      ),
      queries,
    },
    {
      name: "request lock policy hides active duplicate approval",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029PolicyDefinition(
        migration,
        "auth_two_person_approval_v2029_upload_lifecycle_update",
        (definition) => definition.replace(
          "current_setting('app.two_person_lifecycle_operation', true) = 'request'\n        AND status IN ('requested', 'pending_approval', 'approved')",
          "current_setting('app.two_person_lifecycle_operation', true) = 'request'\n        AND status IN ('requested', 'pending_approval', 'approved')\n        AND expires_at <= now()",
        ),
      ),
      queries,
    },
    {
      name: "approval transition trigger missing",
      code: "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
      migration: migration.replace(
        "CREATE TRIGGER auth_two_person_approval_v2029_transition_guard",
        "CREATE TRIGGER auth_two_person_approval_v2029_transition_guard_drift",
      ),
      queries,
    },
    ...[
      ["support authority disables security invoker", "security_invoker = true", "security_invoker = false"],
      ["support authority disables security barrier", "security_barrier = true", "security_barrier = false"],
      ["support authority accepts tenant grants", "AND capability.tenant_id IS NULL", ""],
      ["support authority accepts pre-consume approval", "AND approval.status = 'executed'", "AND approval.status = 'approved'"],
      ["support authority loses binding expiry", "AND binding.expires_at > statement_timestamp()", ""],
    ].map(([name, expected, replacement]) => ({
      name,
      code: "DRIFT-DB-V2-029-SUPPORT-AUTHORITY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_support_authority",
        (definition) => definition.replace(expected, replacement),
      ),
      queries,
    })),
    {
      name: "exact support retry bypasses authority view",
      code: "DRIFT-DB-V2-029-SUPPORT-AUTHORITY",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "GetV2029ExactUploadSupportCaseBinding",
        (definition) =>
          definition.replace(
            "JOIN v2029_upload_support_authority authority",
            "JOIN upload_support_case_scope authority",
          ),
      ),
    },
    {
      name: "exact support retry loses request identity",
      code: "DRIFT-DB-V2-029-SUPPORT-AUTHORITY",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "GetV2029ExactUploadSupportCaseBinding",
        (definition) =>
          definition.replace(
            "AND authority.consumed_bind_request_id = @two_person_request_id::uuid",
            "",
          ),
      ),
    },
    {
      name: "support resolution bypasses authority view",
      code: "DRIFT-DB-V2-029-SUPPORT-AUTHORITY",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "ResolveV2029UploadSupportCase",
        (definition) =>
          definition.replace(
            "FROM v2029_upload_support_authority authority",
            "FROM upload_support_case_scope authority",
          ),
      ),
    },
    {
      name: "support resolution exposes authority internals",
      code: "DRIFT-DB-V2-029-SUPPORT-AUTHORITY",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "ResolveV2029UploadSupportCase",
        (definition) =>
          definition.replace(
            "authority.upload_id::text AS upload_id",
            "authority.upload_id::text AS upload_id, authority.binding_version",
          ),
      ),
    },
    {
      name: "platform action literal case drift",
      code: "DRIFT-DB-V2-029-UPLOAD-RLS",
      migration: mutateV2029PolicyDefinition(
        migration,
        "upload_object_platform_worker_resolve_select",
        (definition) =>
          definition.replace(
            "'v2_029_upload_worker_resolve'",
            "'V2_029_UPLOAD_WORKER_RESOLVE'",
          ),
      ),
      queries,
    },
    {
      name: "lifecycle enum drift",
      code: "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
      migration: migration.replace(
        "'failed_processing'",
        "'failed_processing_drift'",
      ),
      queries,
    },
    ...[
      ["kind", "'stock_sheet'", "'stock_sheet_drift'"],
      ["scan", "'infected'", "'infected_drift'"],
      ["processing", "'blocked_by_policy'", "'blocked_by_policy_drift'"],
      ["support status", "'active', 'revoked', 'expired'", "'active', 'revoked', 'expired_drift'"],
    ].map(([name, expected, replacement]) => ({
      name: `${name} enum drift`,
      code: "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
      migration: migration.replace(expected, replacement),
      queries,
    })),
    ...[
      [
        "kind",
        "'stock_sheet', 'product_image'",
        "'stock_sheet', 'product_image', 'other'",
      ],
      [
        "lifecycle",
        "'requested', 'uploaded', 'finalize_pending', 'scan_queued', 'scanning', 'processing', 'ready', 'cancelled', 'failed_validation', 'failed_processing', 'quarantined', 'deleted'",
        "'requested', 'uploaded', 'finalize_pending', 'scan_queued', 'scanning', 'processing', 'ready', 'cancelled', 'failed_validation', 'failed_processing', 'quarantined', 'deleted', 'other'",
      ],
      [
        "scan",
        "'not_required', 'queued', 'clean', 'infected', 'failed'",
        "'not_required', 'queued', 'clean', 'infected', 'failed', 'other'",
      ],
      [
        "processing",
        "'not_started', 'queued', 'in_progress', 'blocked_by_policy', 'complete', 'failed'",
        "'not_started', 'queued', 'in_progress', 'blocked_by_policy', 'complete', 'failed', 'other'",
      ],
      [
        "support status",
        "'active', 'revoked', 'expired'",
        "'active', 'revoked', 'expired', 'other'",
      ],
    ].map(([name, exactValues, valuesWithExtra]) => ({
      name: `${name} enum unauthorized superset`,
      code: "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
      migration: migration.replace(exactValues, valuesWithExtra),
      queries,
    })),
    {
      name: "variant parent product-image pin removed",
      code: "DRIFT-DB-V2-029-VARIANT-LINEAGE",
      migration: replaceV2029SQLFragment(
        migration,
        "CONSTRAINT product_image_variant_parent_kind_check CHECK (parent_kind = 'product_image'),",
        "",
      ),
      queries,
    },
    {
      name: "variant parent discriminator removed",
      code: "DRIFT-DB-V2-029-VARIANT-LINEAGE",
      migration: replaceV2029SQLFragment(
        migration,
        "FOREIGN KEY (tenant_id, store_id, outlet_id, parent_upload_id, parent_kind) REFERENCES upload_object (tenant_id, store_id, outlet_id, upload_id, kind)",
        "FOREIGN KEY (tenant_id, store_id, outlet_id, parent_upload_id) REFERENCES upload_object (tenant_id, store_id, outlet_id, upload_id)",
      ),
      queries,
    },
    {
      name: "variant parent same-scope lineage removed",
      code: "DRIFT-DB-V2-029-VARIANT-LINEAGE",
      migration: replaceV2029SQLFragment(
        migration,
        "FOREIGN KEY (tenant_id, store_id, outlet_id, parent_upload_id, parent_kind) REFERENCES upload_object (tenant_id, store_id, outlet_id, upload_id, kind)",
        "FOREIGN KEY (parent_upload_id, parent_kind) REFERENCES upload_object (upload_id, kind)",
      ),
      queries,
    },
    {
      name: "variant name enum drift",
      code: "DRIFT-DB-V2-029-VARIANT-LINEAGE",
      migration: migration.replace("'thumbnail', 'listing', 'detail'", "'thumbnail', 'listing', 'detail_drift'"),
      queries,
    },
    ...[
      [
        "support case lineage removed",
        "CONSTRAINT upload_support_case_scope_case_fkey FOREIGN KEY (case_id) REFERENCES auth_support_recovery_case (case_id),",
      ],
      [
        "support upload lineage removed",
        "CONSTRAINT upload_support_case_scope_upload_fkey FOREIGN KEY (tenant_id, store_id, outlet_id, upload_id) REFERENCES upload_object (tenant_id, store_id, outlet_id, upload_id),",
      ],
      [
        "support consumed request lineage removed",
        "CONSTRAINT upload_support_case_scope_consumed_request_fkey FOREIGN KEY (consumed_bind_request_id, consumed_target_hash, tenant_id, case_id, binder_actor_id) REFERENCES auth_two_person_approval (request_id, target_hash, tenant_id, case_id, requester_actor_id),",
      ],
      [
        "support binder actor lineage removed",
        "CONSTRAINT upload_support_case_scope_binder_actor_fkey FOREIGN KEY (binder_actor_id) REFERENCES auth_actor_identity (actor_id),",
      ],
    ].map(([name, definition]) => ({
      name,
      code: "DRIFT-DB-V2-029-SUPPORT-BINDING",
      migration: replaceV2029SQLFragment(migration, definition, ""),
      queries,
    })),
    {
      name: "consumed approval can be reused",
      code: "DRIFT-DB-V2-029-SUPPORT-BINDING",
      migration: replaceV2029SQLFragment(
        migration,
        "CONSTRAINT upload_support_case_scope_consumed_request_unique UNIQUE (consumed_bind_request_id),",
        "",
      ),
      queries,
    },
    {
      name: "consumed approval target hash is not relationally bound",
      code: "DRIFT-DB-V2-029-SUPPORT-BINDING",
      migration: replaceV2029SQLFragment(
        migration,
        "CONSTRAINT upload_support_case_scope_consumed_request_fkey FOREIGN KEY (consumed_bind_request_id, consumed_target_hash, tenant_id, case_id, binder_actor_id) REFERENCES auth_two_person_approval (request_id, target_hash, tenant_id, case_id, requester_actor_id),",
        "CONSTRAINT upload_support_case_scope_consumed_request_fkey FOREIGN KEY (consumed_bind_request_id) REFERENCES auth_two_person_approval (request_id),",
      ),
      queries,
    },
    {
      name: "approval request-target relation is not unique",
      code: "DRIFT-DB-V2-029-SUPPORT-BINDING",
      migration: replaceV2029SQLFragment(
        migration,
        "CREATE UNIQUE INDEX IF NOT EXISTS auth_two_person_approval_request_target_v2029_idx ON auth_two_person_approval (request_id, target_hash, tenant_id, case_id, requester_actor_id);",
        "",
      ),
      queries,
    },
    {
      name: "approval request-target relation uses a non-unique index",
      code: "DRIFT-DB-V2-029-SUPPORT-BINDING",
      migration: migration.replace(
        "CREATE UNIQUE INDEX IF NOT EXISTS auth_two_person_approval_request_target_v2029_idx",
        "CREATE INDEX IF NOT EXISTS auth_two_person_approval_request_target_v2029_idx",
      ),
      queries,
    },
    {
      name: "support exact case-upload key removed",
      code: "DRIFT-DB-V2-029-SUPPORT-BINDING",
      migration: migration.replace(
        "PRIMARY KEY (case_id, tenant_id, store_id, outlet_id, upload_id),",
        "PRIMARY KEY (case_id, upload_id),",
      ),
      queries,
    },
    {
      name: "sealed storage envelope becomes nullable",
      code: "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
      migration: migration.replace(
        "storage_reference_envelope BYTEA NOT NULL,",
        "storage_reference_envelope BYTEA,",
      ),
      queries,
    },
    {
      name: "bounded failure-code regex literal case drift",
      code: "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
      migration: migration.replace(
        "failure_code ~ '^[a-z0-9_]{1,64}$'",
        "failure_code ~ '^[A-Z0-9_]{1,64}$'",
      ),
      queries,
    },
    {
      name: "support target-hash regex literal case drift",
      code: "DRIFT-DB-V2-029-SUPPORT-BINDING",
      migration: migration.replace(
        "consumed_target_hash ~ '^v1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'",
        "consumed_target_hash ~ '^V1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'",
      ),
      queries,
    },
    ...[
      [
        "upload size constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        "CONSTRAINT upload_object_size_check CHECK (final_size_bytes IS NULL OR final_size_bytes >= 0),",
      ],
      [
        "upload checksum constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        "CONSTRAINT upload_object_checksum_check CHECK (content_sha256 IS NULL OR octet_length(content_sha256) = 32),",
      ],
      [
        "upload work fence constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        "CONSTRAINT upload_object_work_version_check CHECK (work_version >= 0),",
      ],
      [
        "upload attempt constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        "CONSTRAINT upload_object_attempt_count_check CHECK (attempt_count >= 0),",
      ],
      [
        "upload failure code constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        "CONSTRAINT upload_object_failure_code_check CHECK (failure_code IS NULL OR failure_code ~ '^[a-z0-9_]{1,64}$'),",
      ],
      [
        "upload storage envelope constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        "CONSTRAINT upload_object_storage_envelope_check CHECK (octet_length(storage_reference_envelope) > 0),",
      ],
      [
        "upload finalized metadata grouping constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        "CONSTRAINT upload_object_finalized_metadata_group_check CHECK (num_nonnulls(detected_content_type, final_size_bytes, content_sha256, finalized_at) IN (0, 4)),",
      ],
      [
        "upload pre-finalize metadata exclusion constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        "CONSTRAINT upload_object_prefinalize_metadata_check CHECK (state NOT IN ('requested', 'uploaded') OR num_nonnulls(detected_content_type, final_size_bytes, content_sha256, finalized_at) = 0),",
      ],
      [
        "upload finalized-state metadata constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        `CONSTRAINT upload_object_finalized_state_metadata_check CHECK (
        state NOT IN ('finalize_pending', 'scan_queued', 'scanning', 'processing', 'ready', 'failed_validation', 'failed_processing', 'quarantined')
        OR (detected_content_type IS NOT NULL AND final_size_bytes IS NOT NULL AND content_sha256 IS NOT NULL AND finalized_at IS NOT NULL)
      ),`,
      ],
      [
        "upload lease-pair constraint",
        "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
        `CONSTRAINT upload_object_lease_pair_check CHECK (
        (lease_owner IS NULL AND lease_expires_at IS NULL)
        OR (lease_owner IS NOT NULL AND lease_expires_at IS NOT NULL)
      ),`,
      ],
      [
        "variant hash constraint",
        "DRIFT-DB-V2-029-VARIANT-LINEAGE",
        "CONSTRAINT product_image_variant_hash_check CHECK (octet_length(content_sha256) = 32),",
      ],
      [
        "variant dimensions constraint",
        "DRIFT-DB-V2-029-VARIANT-LINEAGE",
        "CONSTRAINT product_image_variant_dimensions_check CHECK (width_pixels > 0 AND height_pixels > 0),",
      ],
      [
        "support binding version constraint",
        "DRIFT-DB-V2-029-SUPPORT-BINDING",
        "CONSTRAINT upload_support_case_scope_binding_version_check CHECK (binding_version >= 1),",
      ],
      [
        "support target hash constraint",
        "DRIFT-DB-V2-029-SUPPORT-BINDING",
        "CONSTRAINT upload_support_case_scope_target_hash_check CHECK (consumed_target_hash ~ '^v1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'),",
      ],
      [
        "support expiry constraint",
        "DRIFT-DB-V2-029-SUPPORT-BINDING",
        "CONSTRAINT upload_support_case_scope_expiry_check CHECK (expires_at > created_at),",
      ],
      [
        "support revocation constraint",
        "DRIFT-DB-V2-029-SUPPORT-BINDING",
        "CONSTRAINT upload_support_case_scope_revocation_check CHECK ((status = 'revoked') = (revoked_at IS NOT NULL))",
      ],
    ].map(([name, code, constraint]) => ({
      name: `${name} removed`,
      code,
      migration: replaceV2029SQLFragment(migration, constraint, ""),
      queries,
    })),
    {
      name: "support bind action seed missing",
      code: "DRIFT-DB-V2-029-ACTION-REGISTRY",
      migration: migration.replace(v2029ActionSeedFixture(), ""),
      queries,
    },
    ...[
      [
        "action key",
        "'v2_029_upload_support_case_bind'",
        "'v2_029_unapproved_action'",
      ],
      ["owner", "'V2-029'", "'V2-048'"],
      ["capability", "'upload.metadata_read'", "'upload.raw_file.read'"],
      [
        "actor type",
        "ARRAY['platform_member']::TEXT[]",
        "ARRAY['tenant_member']::TEXT[]",
      ],
      [
        "proof policy",
        "'staff_strong_plus_two_person'",
        "'staff_totp_or_webauthn'",
      ],
      ["TTL", "\n  120,", "\n  121,"],
      ["target binding", "'resource'", "'tenant'"],
      ["two-person policy", "'required'", "'not_required'"],
      [
        "operation identity",
        "ARRAY['CLI upload-access-provision bind']::TEXT[]",
        "ARRAY['POST /v1/admin/uploads/bind']::TEXT[]",
      ],
      [
        "audit event",
        "'auth.step_up.consumed'",
        "'upload.support_case_bind_authorized'",
      ],
      ["enabled state", "\n  false,", "\n  true,"],
      ["enforcement mode", "'shadow'", "'enforce'"],
      ["registry version", "\n  1\n)", "\n  2\n)"],
      [
        "conflict behavior",
        "ON CONFLICT (action_key) DO UPDATE",
        "ON CONFLICT (action_key) DO NOTHING",
      ],
      [
        "metadata synchronization",
        "    capability = EXCLUDED.capability,\n",
        "",
      ],
    ].map(([name, expected, replacement]) => ({
      name: `support bind ${name} drift`,
      code: "DRIFT-DB-V2-029-ACTION-REGISTRY",
      migration: mutateV2029ActionSeed(migration, expected, replacement),
      queries,
    })),
    {
      name: "owned migration seeds an arbitrary second action",
      code: "DRIFT-DB-V2-029-ACTION-REGISTRY",
      migration: `${migration}
    ${v2029ActionSeedFixture().replace(
      "'v2_029_upload_support_case_bind'",
      "'v2_029_unapproved_action'",
    )}`,
      queries,
    },
    ...indexDefinitions.map((definition) => ({
      name: `${definition.match(/EXISTS (\S+)/)?.[1]} removed`,
      code: "DRIFT-DB-V2-029-UPLOAD-INDEXES",
      migration: replaceV2029SQLFragment(migration, definition, ""),
      queries,
    })),
    ...indexDefinitions
      .filter((definition) => definition.includes("(tenant_id,"))
      .map((definition) => ({
        name: `${definition.match(/EXISTS (\S+)/)?.[1]} loses tenant-leading scope`,
        code: "DRIFT-DB-V2-029-UPLOAD-INDEXES",
        migration: replaceV2029SQLFragment(
          migration,
          definition,
          definition.replace("(tenant_id,", "(store_id,"),
        ),
        queries,
      })),
    {
      name: "owned migration adds an extra upload index",
      code: "DRIFT-DB-V2-029-UPLOAD-INDEXES",
      migration: `${migration}
    CREATE INDEX upload_object_extra_idx ON upload_object (state);`,
      queries,
    },
    {
      name: "owned migration adds an unrelated index",
      code: "DRIFT-DB-V2-029-UPLOAD-INDEXES",
      migration: `${migration}
    CREATE INDEX outlet_v2029_unrelated_idx ON outlet (outlet_id);`,
      queries,
    },
    {
      name: "sealed storage reference exposed",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_safe_metadata",
        (definition) =>
          definition.replace(
            "SELECT upload_id, tenant_id,",
            "SELECT upload_id, storage_reference_envelope, tenant_id,",
          ),
      ),
      queries,
    },
    {
      name: "signed transfer material exposed",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_safe_metadata",
        (definition) =>
          definition.replace(
            "SELECT upload_id, tenant_id,",
            "SELECT upload_id, signed_transfer_url, tenant_id,",
          ),
      ),
      queries,
    },
    {
      name: "wildcard safe projection",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_safe_metadata",
        (definition) =>
          definition.replace(
            "SELECT upload_id, tenant_id,",
            "SELECT *, upload_id, tenant_id,",
          ),
      ),
      queries,
    },
    ...[
      "storage_ref",
      "storage_reference",
      "sealed_storage_ref",
      "object_storage_reference",
    ].map((columnName) => ({
      name: `${columnName} safe projection alias exposed`,
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_safe_metadata",
        (definition) =>
          definition.replace(
            "SELECT upload_id, tenant_id,",
            `SELECT upload_id, ${columnName}, tenant_id,`,
          ),
      ),
      queries,
    })),
    {
      name: "safe projection gains a non-contract column",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_safe_metadata",
        (definition) =>
          definition.replace(
            "SELECT upload_id, tenant_id,",
            "SELECT upload_id, failure_code, tenant_id,",
          ),
      ),
      queries,
    },
    {
      name: "stock readiness uses a wildcard projection",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "GetV2029CleanStockSheetReadiness",
        (definition) =>
          definition.replace(
            "SELECT safe.*",
            "SELECT *",
          ),
      ),
    },
    {
      name: "image readiness uses an alias wildcard projection",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "GetV2029CleanProductImageReadiness",
        (definition) =>
          definition.replace(
            "SELECT safe.*",
            "SELECT *",
          ),
      ),
    },
    {
      name: "stock readiness bypasses the safe view",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "GetV2029CleanStockSheetReadiness",
        (definition) =>
          definition.replace(
            "FROM v2029_upload_safe_metadata safe",
            "FROM upload_object safe",
          ),
      ),
    },
    {
      name: "image readiness bypasses the safe view",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        "GetV2029CleanProductImageReadiness",
        (definition) =>
          definition.replace(
            "FROM v2029_upload_safe_metadata safe",
            "FROM upload_object safe",
          ),
      ),
    },
    ...[
      [
        "GetV2029CleanStockSheetReadiness",
        "AND kind IN ('stock_sheet', 'fresh_produce_sheet')",
      ],
      ["GetV2029CleanStockSheetReadiness", "AND state = 'ready'"],
      ["GetV2029CleanStockSheetReadiness", "AND scan_state = 'clean'"],
      ["GetV2029CleanStockSheetReadiness", "AND processing_state = 'complete'"],
      ["GetV2029CleanProductImageReadiness", "AND safe.kind = 'product_image'"],
      ["GetV2029CleanProductImageReadiness", "AND safe.state = 'ready'"],
      ["GetV2029CleanProductImageReadiness", "AND safe.scan_state = 'clean'"],
      ["GetV2029CleanProductImageReadiness", "AND safe.processing_state = 'complete'"],
      ["GetV2029CleanProductImageReadiness", ") = 3"],
    ].map(([queryName, predicate]) => ({
      name: `${queryName} loses readiness predicate ${predicate}`,
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration,
      queries: mutateV2029QueryDefinition(
        queries,
        queryName,
        (definition) => definition.replace(predicate, ""),
      ),
    })),
    {
      name: "safe projection omits a contract column",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_safe_metadata",
        (definition) => definition.replace(
          "uploaded_by_actor_id, created_at, updated_at",
          "uploaded_by_actor_id, updated_at",
        ),
      ),
      queries,
    },
    {
      name: "safe projection renames a contract output",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_safe_metadata",
        (definition) => definition.replace(
          "  original_filename, declared_content_type,",
          "  original_filename AS filename, declared_content_type,",
        ),
      ),
      queries,
    },
    {
      name: "sealed storage source hides behind a safe alias",
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_safe_metadata",
        (definition) => definition.replace(
          "  original_filename, declared_content_type,",
          "  storage_reference_envelope AS original_filename, declared_content_type,",
        ),
      ),
      queries,
    },
    ...[
      ["safe view disables security invoker", "security_invoker = true", "security_invoker = false"],
      ["safe view disables security barrier", "security_barrier = true", "security_barrier = false"],
      ["safe view admits deleted state", "WHERE state <> 'deleted'", "WHERE true"],
      ["safe view admits deleted rows", "AND deleted_at IS NULL", ""],
    ].map(([name, expected, replacement]) => ({
      name,
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration: mutateV2029ViewDefinition(
        migration,
        "v2029_upload_safe_metadata",
        (definition) => definition.replace(expected, replacement),
      ),
      queries,
    })),
    ...[
      "WHERE tenant_id = $1",
      "  AND store_id = $2",
      "  AND outlet_id = $3",
      "  AND upload_id = $4",
    ].map((predicate) => ({
      name: `safe projection missing ${predicate.trim()} predicate`,
      code: "DRIFT-DB-V2-029-SAFE-QUERY",
      migration,
      queries: queries.replace(predicate, ""),
    })),
    ...[
      [
        "platform policy widened after creation",
        "ALTER POLICY upload_object_platform_worker_resolve_select ON upload_object USING (true);",
      ],
      [
        "platform policy dropped after creation",
        "DROP POLICY upload_support_case_scope_platform_resolve_select ON upload_support_case_scope;",
      ],
      [
        "platform policy renamed after creation",
        "ALTER POLICY upload_support_case_scope_platform_bind_select ON upload_support_case_scope RENAME TO upload_support_case_scope_platform_bind_select_old;",
      ],
      [
        "lifecycle constraint dropped after creation",
        "ALTER TABLE upload_object DROP CONSTRAINT upload_object_state_check;",
      ],
      [
        "forced RLS disabled after creation",
        "ALTER TABLE upload_object NO FORCE ROW LEVEL SECURITY;",
      ],
      [
        "RLS disabled after creation",
        "ALTER TABLE upload_object DISABLE ROW LEVEL SECURITY;",
      ],
      [
        "owned table dropped after creation",
        "DROP TABLE upload_guard_policy;",
      ],
      [
        "owned migration adds an unrelated policy",
        "CREATE POLICY outlet_v2029_unrelated_policy ON outlet FOR SELECT USING (true);",
      ],
      [
        "dynamic SQL widens a policy",
        "DO $$ BEGIN EXECUTE 'ALTER POLICY upload_object_platform_worker_resolve_select ON upload_object USING (true)'; END $$;",
      ],
      [
        "owned migration grants a BYPASSRLS role",
        "ALTER ROLE v2_029_unapproved_worker BYPASSRLS;",
      ],
    ].map(([name, appendedSQL]) => ({
      name,
      code: "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
      migration: `${migration}\n    ${appendedSQL}`,
      queries,
    })),
  ];

  for (const drift of cases) {
    assert.ok(
      drift.migration !== migration || drift.queries !== queries,
      `${drift.name} fixture must differ from the valid fixture`,
    );
    const root = await fixtureRoot(
      `zapna-db-gate-v2029-${drift.name.replaceAll(" ", "-")}`,
    );
    await writeV2029Migration(root, drift.migration);
    await writeV2029Queries(root, drift.queries);

    const checks = await dbGate.collectDatabaseMigrationChecks(root);

    assert.ok(
      failedCodes(checks).includes(drift.code),
      `${drift.name} must fail ${drift.code}`,
    );
  }
});

test("database gate rejects missing V2-024 catalog schema and invariants", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-missing");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-CATALOG-TABLES"));
  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-CATALOG-RLS"));
  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-MONEY-QUANTITY"));
  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-LISTING-MRP"));
  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-PUBLISHED-PRICE"));
  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-PUBLISH-LEDGER"));
  assert.ok(
    failedCodes(checks).includes(
      "DRIFT-DB-V2-024-PUBLISH-APPROVAL-EVIDENCE",
    ),
  );
  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-CATALOG-INDEXES"));
});

test("database gate rejects V2-024 catalog tables without forced tenant RLS", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-rls");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(
    root,
    validV2024CatalogMigrationFixture().replace(
      "ALTER TABLE listing FORCE ROW LEVEL SECURITY;",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-CATALOG-RLS"));
});

test("database gate rejects V2-024 money and quantity drift", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-money-quantity");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(
    root,
    validV2024CatalogMigrationFixture()
      .replace("selling_price_paise INTEGER", "selling_price_paise NUMERIC")
      .replace("quantity_available TEXT NOT NULL", "quantity_available DOUBLE PRECISION NOT NULL"),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-MONEY-QUANTITY"));
});

test("database gate rejects V2-024 flexible-scale quantity text", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-flexible-quantity");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  const flexibleQuantityMigration = validV2024CatalogMigrationFixture().replace(
    "\\.[0-9]{3}",
    "(\\.[0-9]{1,3})?",
  );
  assert.notEqual(flexibleQuantityMigration, validV2024CatalogMigrationFixture());
  await writeV2024Migration(root, flexibleQuantityMigration);

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-MONEY-QUANTITY"));
});

test("database gate rejects V2-024 listing and stock without required publish lineage", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-null-lineage");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(
    root,
    validV2024CatalogMigrationFixture()
      .replace(
        "source_import_run_id UUID NOT NULL,\n      version BIGINT NOT NULL DEFAULT 1,",
        "source_import_run_id UUID,\n      version BIGINT NOT NULL DEFAULT 1,",
      )
      .replace(
        "source_import_run_id UUID NOT NULL,\n      freshness_at TIMESTAMPTZ NOT NULL,",
        "source_import_run_id UUID,\n      freshness_at TIMESTAMPTZ NOT NULL,",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-CATALOG-TABLES"));
});

test("database gate rejects V2-024 listings without selling price not above MRP", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-mrp");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(
    root,
    validV2024CatalogMigrationFixture().replace(
      /,\n\s+CONSTRAINT listing_selling_price_not_above_mrp_check[\s\S]*?\n\s+CONSTRAINT listing_version_positive_check/,
      ",\n  CONSTRAINT listing_version_positive_check",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-LISTING-MRP"));
});

test("database gate rejects V2-024 published listings without required selling price", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-published-price");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(
    root,
    validV2024CatalogMigrationFixture().replace(
      /,\n\s+CONSTRAINT listing_published_selling_price_required_check[\s\S]*?\n\s+CONSTRAINT listing_selling_price_not_above_mrp_check/,
      ",\n  CONSTRAINT listing_selling_price_not_above_mrp_check",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-PUBLISHED-PRICE"));
});

test("database gate rejects V2-024 publish ledger without lineage fields", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-ledger-lineage");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(
    root,
    validV2024CatalogMigrationFixture().replace(
      "idempotency_key_hash TEXT NOT NULL,",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-PUBLISH-LEDGER"));
});

test("database gate rejects V2-024 publish ledger without idempotency hash shape", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-ledger-idempotency-hash");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(
    root,
    validV2024CatalogMigrationFixture().replace(
      " AND idempotency_key_hash ~ '^sha256:[0-9a-f]{64}$'",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-PUBLISH-LEDGER"));
});

test("database gate rejects V2-024 publish ledger without durable mutation counts", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-ledger-mutation-counts");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(
    root,
    validV2024CatalogMigrationFixture().replace(
      "CONSTRAINT catalog_publish_ledger_mutation_counts_match_check",
      "CONSTRAINT catalog_publish_ledger_mutation_counts_missing_check",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-PUBLISH-LEDGER"));
});

test("database gate rejects V2-024 publish approval evidence without tenant RLS", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2024-approval-evidence-rls");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(
    root,
    validV2024CatalogMigrationFixture().replace(
      "ALTER TABLE catalog_publish_approval_evidence FORCE ROW LEVEL SECURITY;",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-024-CATALOG-RLS"));
});

test("database gate rejects V2-032 guardrail event migration without safe-ref constraints", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-safe-ref");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      /CREATE\s+OR\s+REPLACE\s+FUNCTION\s+source_truth_guardrail_safe_ref_is_safe[\s\S]*?\$\$;\s*/i,
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-SAFE-REF"),
  );
});

test("database gate rejects V2-032 safe-ref checks that miss decorated phone-like references", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-safe-ref-decorated-phone");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "AND regexp_replace(split_part(value, ':', 2), '[^0-9]', '', 'g') !~ '(91|0)?[6-9][0-9]{9}'",
      "AND regexp_replace(split_part(value, ':', 2), '[[:space:]().+-]', '', 'g') !~ '^(91)?[6-9][0-9]{9}$'",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-SAFE-REF"),
  );
});

test("database gate rejects V2-032 safe-ref checks that allow concatenated payment or provider markers", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-safe-ref-provider-marker");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "AND split_part(value, ':', 2) !~* '(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key)'",
      "AND split_part(value, ':', 2) !~* '^(pay|payment|pi|card|upi|txn|razorpay|msg91|twilio|provider)[_.:-]'",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-SAFE-REF"),
  );
});

test("database gate rejects V2-032 safe-ref checks that allow customer or concatenated pi markers", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-safe-ref-customer-pi");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "AND split_part(value, ':', 2) !~* '(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key)'",
      "AND split_part(value, ':', 2) !~* '(pay|payment|card|upi|txn|razorpay|msg91|twilio|provider)'",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-SAFE-REF"),
  );
});

test("database gate rejects V2-032 safe-ref checks that allow raw evidence markers", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-safe-ref-raw-markers");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "AND split_part(value, ':', 2) !~* '(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key)'",
      "AND split_part(value, ':', 2) !~* '(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer)'",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-SAFE-REF"),
  );
});

test("database gate rejects V2-032 safe-ref checks that allow POS payload markers", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-safe-ref-pos-payload");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "AND split_part(value, ':', 2) !~* '(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key)'",
      "AND split_part(value, ':', 2) !~* '(pay|payment|pi|card|upi|txn|razorpay|msg91|twilio|provider|customer)'",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-SAFE-REF"),
  );
});

test("database gate rejects V2-032 safe-ref checks that miss signed-query expiry or token markers", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-safe-ref-signed-query");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "AND value !~* '[?&](x-amz-|signature=|expires=|token=|x-goog-)'",
      "AND value !~* '[?&](x-amz-|signature=|x-goog-)'",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-SAFE-REF"),
  );
});

test("database gate rejects V2-032 guardrail events without tenant-store alignment", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-tenant-store-alignment");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "      CONSTRAINT source_truth_guardrail_event_tenant_store_match_check CHECK (tenant_id = store_id),\n",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-TABLE"),
  );
});

test("database gate rejects V2-032 blocked guardrail events without audit linkage", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-audit-link");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture()
      .replace("audit_event_id UUID REFERENCES api_audit_log(id)", "audit_event_id UUID")
      .replace(/,\s*CONSTRAINT\s+source_truth_guardrail_event_blocked_audit_required_check[\s\S]*?\n\s*\)/i, "\n    )"),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-AUDIT"),
  );
});

test("database gate rejects V2-032 blocked guardrail audit checks that exempt protected codes", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-audit-weak-exemption");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "OR guardrail_code = 'guardrail.phase2_pos_not_phase1_blocker'",
      "OR guardrail_code IN ('guardrail.phase2_pos_not_phase1_blocker', 'guardrail.source_file_not_checkout_authority')",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-AUDIT"),
  );
});

test("database gate rejects V2-032 blocked guardrail audit checks with null-audit escape hatches", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-audit-null-escape");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "OR audit_event_id IS NOT NULL",
      "OR audit_event_id IS NULL OR audit_event_id IS NOT NULL",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-AUDIT"),
  );
});

test("database gate rejects V2-032 support case scope without canonical support case FK", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-support-scope-case-fk");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "support_case_id UUID NOT NULL REFERENCES auth_support_recovery_case(case_id)",
      "support_case_id UUID NOT NULL",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes(
      "DRIFT-DB-V2-032-GUARDRAIL-SUPPORT-CASE-SCOPE",
    ),
  );
});

test("database gate rejects V2-032 support reads without case-bound store and outlet", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-support-case-scope");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      v2032SupportCaseScopeBindingFixture(),
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-RLS"),
  );
});

test("database gate rejects V2-032 support reads without authoritative case scope table", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-missing-support-scope-table");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture()
      .replace(v2032SupportCaseScopeTableFixture(), "")
      .replace(v2032SupportCaseScopeExistsBindingFixture(), ""),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes(
      "DRIFT-DB-V2-032-GUARDRAIL-SUPPORT-CASE-SCOPE",
    ),
  );
});

test("database gate rejects V2-032 support case scope writes without row binding", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-support-scope-write-binding");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      v2032SupportCaseScopeInsertPolicyBindingFixture(),
      `AND current_setting('app.platform_action', true) = 'source_truth.guardrail_event.support_case_scope.write'
        AND current_setting('app.actor_id', true) ~ '^[0-9a-f]'`,
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes(
      "DRIFT-DB-V2-032-GUARDRAIL-SUPPORT-CASE-SCOPE",
    ),
  );
});

test("database gate rejects V2-032 support reads without canonical support case target binding", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-support-case-target-binding");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "source_truth_guardrail_scope:",
      "legacy_guardrail_scope:",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes(
      "DRIFT-DB-V2-032-GUARDRAIL-SUPPORT-CASE-SCOPE",
    ),
  );
});

test("database gate rejects V2-032 extra source-truth guardrail event RLS policies", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-extra-rls-policy");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture() + `
      CREATE POLICY source_truth_guardrail_event_debug_select ON source_truth_guardrail_event
        FOR SELECT
        USING (true);
    `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-RLS"),
  );
});

test("database gate rejects V2-032 tenant write policy that permits platform sentinel rows", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-platform-write-scope");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replaceAll(
      `tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
        AND `,
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-032-GUARDRAIL-EVENT-RLS"),
  );
});

test("database gate rejects V2-032 append-only function without a terminated dollar-quote statement", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-append-only-terminated");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "    $$;\n    -- +goose StatementEnd",
      "    $$\n    -- +goose StatementEnd",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes(
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-APPEND-ONLY",
    ),
  );
});

test("database gate rejects V2-032 append-only trigger that does not call the guard function", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-append-only-trigger-binding");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture().replace(
      "EXECUTE FUNCTION prevent_source_truth_guardrail_event_mutation();",
      "EXECUTE FUNCTION source_truth_guardrail_safe_ref_is_safe();",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes(
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-APPEND-ONLY",
    ),
  );
});

test("database gate rejects V2-032 append-only function without Goose statement boundaries", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2032-append-only-goose");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(
    root,
    validV2032GuardrailEventMigrationFixture()
      .replace("    -- +goose StatementBegin\n", "")
      .replace("    -- +goose StatementEnd\n", ""),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes(
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-APPEND-ONLY",
    ),
  );
});

test("database gate rejects platform sentinel tenant policy that can bypass tenant isolation", async () => {
  const root = await fixtureRoot("zapna-db-gate-platform-sentinel-policy");
  await writeMigration(
    root,
    v2004MigrationFixture().replace(
      "USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)\n      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);",
      `USING (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
      )
      WITH CHECK (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
      );`,
    ),
  );
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-RLS-TENANT-POLICY"));
});

test("database gate accepts tenant policies that explicitly exclude the platform sentinel", async () => {
  const root = await fixtureRoot("zapna-db-gate-platform-sentinel-exclusion-policy");
  await writeMigration(
    root,
    v2004MigrationFixture().replace(
      "USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)\n      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);",
      `USING (
        tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
        AND tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
      )
      WITH CHECK (
        tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
        AND tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
      );`,
    ),
  );
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026ImportControlRoomPermissionsMigration(
    root,
    v2026ImportControlRoomPermissionsMigrationSource,
  );
  await writeV2026ImportControlRoomActionEnforcementMigration(
    root,
    v2026ImportControlRoomActionEnforcementMigrationSource,
  );
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeV2032Migration(root, validV2032GuardrailEventMigrationFixture());
  await writeV2024Migration(root, validV2024CatalogMigrationFixture());
  await writeV2033Contract(root);
  await writeV2029Migration(root, validV2029UploadMigrationFixture());
  await writeV2029Queries(root, validV2029UploadQueriesFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.deepEqual(failedCodes(checks), []);
});

test("database gate rejects webhook receipt controlled table without forced RLS and purpose-bound platform policies", async () => {
  const root = await fixtureRoot("zapna-db-gate-webhook-controlled-rls");
  await writeMigration(
    root,
    v2004MigrationFixture().replace(webhookReceiptPolicyFixture(), ""),
  );
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-WEBHOOK-CONTROLLED"));
});

test("database gate rejects rate policy table without canonical V2-004 policy seeds", async () => {
  const root = await fixtureRoot("zapna-db-gate-rate-policy-seeds");
  await writeMigration(
    root,
    v2004MigrationFixture().replace(
      "('provider.webhook.default.v1', 1, '/v1/webhooks/{provider}/*', 'POST', 'provider_account:route', 1000, 60, 200, 'provider_webhook', 'SRE', now(), now()),",
      "('provider.webhook.missing.v1', 1, '/v1/webhooks/{provider}/*', 'POST', 'provider_account:route', 1000, 60, 200, 'provider_webhook', 'SRE', now(), now()),",
    ),
  );
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-RATE-POLICY-CONTROLLED"));
});

test("database gate rejects direct tenant table queries outside approved tenant context helpers", async () => {
  const root = await fixtureRoot("zapna-db-gate-direct-tenant-query");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeSourceFile(
    root,
    "services/core/internal/unsafe/direct_query.go",
    `
      package unsafe

      import "context"

      func leak(ctx context.Context, pool interface{ QueryRow(context.Context, string, ...any) row }) {
        _ = pool.QueryRow(ctx, "SELECT count(*) FROM idempotency_record")
      }

      type row interface{}
    `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-004-TENANT-TABLE-DIRECT-QUERY"),
  );
});

test("database gate accepts tenant table queries inside approved tenant context helpers", async () => {
  const root = await fixtureRoot("zapna-db-gate-approved-tenant-query");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());
  await writeSourceFile(
    root,
    "services/core/internal/idempotency/postgres_store.go",
    `
      package idempotency

      import (
        "context"
        "github.com/zapna/core/internal/db"
      )

      func write(ctx context.Context, pool db.Pool, tenantID string) error {
        return db.WithTenant(ctx, pool, tenantID, "service:idempotency", func(tx db.Tx) error {
          _, err := tx.Exec(ctx, "INSERT INTO idempotency_record (tenant_id, scope, key) VALUES ($1, $2, $3)", tenantID, "scope", "key")
          return err
        })
      }
    `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    !failedCodes(checks).includes("DRIFT-DB-V2-004-TENANT-TABLE-DIRECT-QUERY"),
  );
});

test("database gate fails when V2-050 registry tables are absent", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-missing");
  await writeMigration(root, v2004MigrationFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-050-TABLES"));
  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-050-NAMESPACE-SEEDS"));
});

test("database gate fails missing canonical V2-050 namespace seed rows", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-missing-seed");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture()
      .replace(
        "('/v1/customer', 'V2-050',",
        "('/v1/customer-missing', 'V2-050',",
      )
      .replace(
        "    VALUES\n",
        "    VALUES\n      -- '/v1/customer' is documentation, not a namespace seed.\n",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-050-NAMESPACE-SEEDS"));
});

test("database gate rejects a V2-050 namespace path in the wrong seed column", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-wrong-seed-column");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture()
      .replace(
        "('/v1/customer', 'V2-050',",
        "('/v1/customer-missing', 'V2-050',",
      )
      .replace("'Customer Commerce'", "'/v1/customer'"),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-050-NAMESPACE-SEEDS"));
});

test("database gate fails forbidden active V2-050 namespace alias descendants", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-forbidden-alias-child");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "('/v1/customer', 'V2-050',",
      "('/v1/op/orders', 'V2-050',",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-050-FORBIDDEN-ALIASES"));
});

test("database gate fails raw PII or device columns in compatibility observations", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-pii");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "distinct_install_hll BYTEA",
      "install_id TEXT, distinct_install_hll BYTEA",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-050-OBSERVATION-PRIVACY"),
  );
});

test("database gate fails compatibility observations without registered route constraint", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-observation-route");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "ALTER TABLE api_compatibility_observation ADD CONSTRAINT api_compatibility_observation_route_fkey FOREIGN KEY (route_pattern, method) REFERENCES api_route_version(route_pattern, method);",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-050-OBSERVATION-PRIVACY"),
  );
});

test("database gate fails compatibility observations without completed aligned UTC source windows", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-observation-window");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture()
      .replace(
        "CREATE TRIGGER api_compatibility_observation_complete_utc_day_check",
        "CREATE TRIGGER api_compatibility_observation_partial_window_allowed",
      )
      .replace(
        "CREATE TRIGGER api_compatibility_observation_complete_window_check",
        "CREATE TRIGGER api_compatibility_observation_partial_window_allowed",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-050-OBSERVATION-PRIVACY"),
  );
});

test("database gate accepts 15 minute compatibility observation windows", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-observation-15m");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    !failedCodes(checks).includes("DRIFT-DB-V2-050-OBSERVATION-PRIVACY"),
  );
});

test("database gate fails route consistency no-op namespace triggers", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-noop-route-trigger");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "IF NEW.api_major <> namespace_major THEN RAISE EXCEPTION 'major mismatch'; END IF; IF NOT api_segment_boundary_prefix_match(namespace_prefix, NEW.route_pattern) THEN RAISE EXCEPTION 'prefix mismatch'; END IF; RETURN NEW;",
      "RETURN NEW;",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-050-ROUTE-CONSISTENCY"));
});

test("database gate fails implemented runtime route seeds that are not active", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2050-runtime-route-seed-status",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "('/v1/_meta/routes', 'GET', 1, '1.0.0', 'active'",
      "('/v1/_meta/routes', 'GET', 1, '1.0.0', 'proposed'",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-050-ROUTE-CONSISTENCY"));
});

test("database gate fails EAS rollout decisions without mandatory audit event references", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-eas-audit-required");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "audit_event_id UUID NOT NULL REFERENCES api_audit_log(id)",
      "audit_event_id UUID",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-050-EAS-DECISION-APPEND-ONLY"),
  );
});

test("database gate fails EAS rollout decisions with audit attachment trigger", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-mutable-eas");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "IF TG_OP = 'DELETE' THEN RAISE EXCEPTION 'append only'; END IF; RAISE EXCEPTION 'append only';",
      "IF TG_OP = 'DELETE' THEN RAISE EXCEPTION 'append only'; END IF; IF OLD.audit_event_id IS NULL AND NEW.audit_event_id IS NOT NULL THEN RETURN NEW; END IF; RAISE EXCEPTION 'append only';",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-050-EAS-DECISION-APPEND-ONLY"),
  );
});

test("database gate fails EAS active decisions without same-rollout composite foreign key", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-eas-cross-rollout");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "ALTER TABLE eas_rollout_record ADD CONSTRAINT eas_rollout_record_active_decision_fkey FOREIGN KEY (rollout_id, active_decision_id) REFERENCES eas_rollout_decision(rollout_id, decision_id);",
      "ALTER TABLE eas_rollout_record ADD CONSTRAINT eas_rollout_record_active_decision_fkey FOREIGN KEY (active_decision_id) REFERENCES eas_rollout_decision(decision_id);",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-050-EAS-DECISION-APPEND-ONLY"),
  );
});

test("database gate fails EAS active decisions without state and percentage evidence matching", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-eas-state-evidence");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "CREATE TRIGGER eas_rollout_record_active_decision_match_check",
      "CREATE TRIGGER eas_rollout_record_noop_active_decision_match",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-050-EAS-DECISION-APPEND-ONLY"),
  );
});

test("database gate fails EAS active decisions without audited decision evidence", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-eas-audit-evidence");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      "IF decision_audit_event_id IS NULL THEN",
      "IF false THEN",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-050-EAS-DECISION-APPEND-ONLY"),
  );
});

test("database gate fails EAS rollout no-op transition and append-only triggers", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-noop-eas-trigger");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture()
      .replace(
        "IF TG_OP = 'DELETE' THEN RAISE EXCEPTION 'append only'; END IF; RAISE EXCEPTION 'append only';",
        "RETURN NEW;",
      )
      .replace(
        "IF NEW.from_state <> rollout_state THEN RAISE EXCEPTION 'state mismatch'; END IF; IF NEW.decision = 'publish_staging' AND NEW.from_state = 'planned' AND NEW.to_state = 'staging_published' THEN RETURN NEW; END IF; IF NEW.decision = 'start_production_rollout' AND NEW.from_state = 'staging_published' AND NEW.to_state = 'production_rollout_started' THEN RETURN NEW; END IF; IF NEW.decision = 'increase_rollout' AND NEW.from_state = 'production_rollout_started' AND NEW.to_state = 'production_rollout_increased' THEN RETURN NEW; END IF; IF NEW.decision = 'mark_production_active' AND NEW.from_state = 'production_rollout_increased' AND NEW.to_state = 'production_active' THEN RETURN NEW; END IF; RAISE EXCEPTION 'bad transition';",
        "RETURN NEW;",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-050-EAS-DECISION-APPEND-ONLY"),
  );
});

test("database gate fails when api_audit_log is mutable", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2050-mutable-audit-log");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(
    root,
    validV2050MigrationFixture().replace(
      /CREATE\s+FUNCTION\s+prevent_api_audit_log_mutation\(\)[\s\S]*?CREATE\s+TRIGGER\s+api_audit_log_append_only[\s\S]*?EXECUTE\s+FUNCTION\s+prevent_api_audit_log_mutation\(\);/i,
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-050-AUDIT-APPEND-ONLY"));
});

test("database gate fails when V2-004 audit append-only repair migration is absent", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2004-audit-repair-missing");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-004-AUDIT-APPEND-ONLY"));
});

test("database gate fails V2-004 audit append-only repair that is not idempotent", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2004-audit-repair-not-idempotent",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture()
      .replace(
        "CREATE OR REPLACE FUNCTION prevent_api_audit_log_mutation()",
        "CREATE FUNCTION prevent_api_audit_log_mutation()",
      )
      .replace(
        "DROP TRIGGER IF EXISTS api_audit_log_append_only ON api_audit_log;",
        "",
      ),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-004-AUDIT-APPEND-ONLY"));
});

test("database gate fails V2-004 platform provider security audit policy without purpose-bound access", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2004-platform-audit-policy-missing-purpose",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture(),
  );
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture(),
  );
  await writeV2004PlatformAuditRepairMigration(
    root,
    validV2004PlatformAuditRepairMigrationFixture().replaceAll(
      "'webhook.provider_security.audit'",
      "'webhook.unapproved_platform_action'",
    ),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-004-PLATFORM-AUDIT-POLICY"),
  );
});

test("database gate fails V2-004 webhook receipt repair constraints left unvalidated", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2004-webhook-repair-unvalidated",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture()
      .replace(
        "ALTER TABLE api_webhook_receipt VALIDATE CONSTRAINT api_webhook_receipt_resolved_state_requires_tenant_chk;",
        "",
      )
      .replace(
        "ALTER TABLE api_webhook_receipt VALIDATE CONSTRAINT api_webhook_receipt_unresolved_state_requires_error_chk;",
        "",
      ),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-004-WEBHOOK-REPAIR-VALIDATED"),
  );
});

test("database gate fails V2-004 webhook receipt repair down migration that removes evidence controls", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2004-webhook-repair-destructive-down",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );
  await writeV2004WebhookRepairMigration(
    root,
    validV2004WebhookReceiptRepairMigrationFixture().replace(
      "RAISE NOTICE 'V2-004 webhook receipt repair rollback is intentionally non-destructive; evidence and controls are preserved.';",
      "ALTER TABLE api_webhook_receipt DROP CONSTRAINT IF EXISTS api_webhook_receipt_resolved_state_requires_tenant_chk, DROP COLUMN IF EXISTS raw_body_hash_dedupe_enabled;",
    ),
  );
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes(
      "DRIFT-DB-V2-004-WEBHOOK-REPAIR-NONDESTRUCTIVE-DOWN",
    ),
  );
});

test("database gate fails when V2-026 auth hardening tables are absent", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-missing");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-AUTH-TABLES"));
});

test("database gate fails raw Kratos phone or token columns in V2-026 auth tables", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-raw-columns");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "kratos_identity_id_hash BYTEA NOT NULL",
      "kratos_identity_id_hash BYTEA NOT NULL, raw_phone TEXT, bearer_token TEXT",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-SAFE-COLUMNS"));
});

test("database gate fails ALTER-added raw columns in V2-026 auth tables", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-alter-raw-columns");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, `${validV2026MigrationFixture()}

ALTER TABLE auth_actor_identity ADD COLUMN raw_phone TEXT;
ALTER TABLE auth_actor_capability ADD COLUMN bearer_token TEXT;
`);

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-SAFE-COLUMNS"));
});

test("database gate fails V2-026 actor identity without Kratos digest shape constraints", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-kratos-digest");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "CONSTRAINT auth_actor_identity_kratos_identity_hash_len_check CHECK (octet_length(kratos_identity_id_hash) = 32),",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-AUTH-TABLES"));
});

test("database gate fails V2-026 capability table without forced RLS", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-capability-rls");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "ALTER TABLE auth_actor_capability FORCE ROW LEVEL SECURITY;",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-CAPABILITY-RLS"));
});

test("database gate fails V2-026 case grants without support-case source constraint", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-case-source");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "CONSTRAINT auth_actor_capability_case_source_check CHECK (case_id IS NULL OR source = 'support_case')",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-CAPABILITY-RLS"));
});

test("database gate fails V2-026 capability table without source scope constraints", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-capability-source-scope");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture().replace(
    /ALTER TABLE auth_actor_capability ADD CONSTRAINT auth_actor_capability_source_scope_check CHECK \([\s\S]*?\);\n/i,
    ""
  ));

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-CAPABILITY-RLS"));
});

test("database gate fails V2-026 device posture without risky status checks", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-device-status");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "CONSTRAINT auth_device_binding_status_check CHECK (status IN ('active', 'rotated', 'lost', 'revoked', 'risk_locked'))",
      "CONSTRAINT auth_device_binding_status_check CHECK (status IN ('active'))",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-DEVICE-POSTURE"));
});

test("database gate fails V2-026 device posture without forced tenant RLS", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-device-rls");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture()
      .replace("ALTER TABLE auth_device_binding FORCE ROW LEVEL SECURITY;", "")
      .replace(
        /CREATE POLICY auth_device_binding_tenant_isolation ON auth_device_binding[\s\S]*?WITH CHECK \([\s\S]*?\);/i,
        "",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-DEVICE-POSTURE"));
});

test("database gate fails V2-026 device posture without tenant view or reactivation trigger", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-device-view-trigger");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture()
      .replace(
        /CREATE OR REPLACE FUNCTION prevent_auth_device_binding_reactivation\(\)[\s\S]*?EXECUTE FUNCTION prevent_auth_device_binding_reactivation\(\);/i,
        "",
      )
      .replace(
        /CREATE OR REPLACE VIEW auth_device_binding_tenant_access[\s\S]*?current_setting\('app\.tenant_id', true\)[\s\S]*?;/i,
        "",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-DEVICE-POSTURE"));
});

test("V2-026 device posture index remains bounded", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-device-index-bounded");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());

  const expectedIndex =
    "CREATE INDEX auth_device_binding_actor_status_seen_idx ON auth_device_binding (actor_id, status, last_seen_at DESC);";
  const unrelatedIndexNoise = Array.from(
    { length: 1_000 },
    (_, index) =>
      `CREATE INDEX unrelated_noise_${index}_idx ON unrelated_noise_${index} (noise_column);`,
  ).join("\n");
  const downSectionDecoy = `
    -- +goose Down
    ${expectedIndex}
  `;
  const migrationWithNoise = `${unrelatedIndexNoise}\n${validV2026MigrationFixture()}`;
  const migrationWithoutExpectedIndex = migrationWithNoise.replace(
    expectedIndex,
    "",
  );
  const startedAt = performance.now();

  await writeV2026Migration(root, migrationWithNoise);
  const validChecks = await dbGate.collectDatabaseMigrationChecks(root);
  assert.ok(
    !failedCodes(validChecks).includes("DRIFT-DB-V2-026-DEVICE-POSTURE"),
  );

  await writeV2026Migration(
    root,
    `${migrationWithoutExpectedIndex}${downSectionDecoy}`,
  );
  const missingChecks = await dbGate.collectDatabaseMigrationChecks(root);
  assert.ok(
    failedCodes(missingChecks).includes("DRIFT-DB-V2-026-DEVICE-POSTURE"),
  );

  await writeV2026Migration(
    root,
    `${migrationWithNoise.replace(
      expectedIndex,
      "CREATE INDEX auth_device_binding_actor_status_seen_idx ON auth_device_binding (status, actor_id, last_seen_at DESC);",
    )}${downSectionDecoy}`,
  );
  const reorderedChecks = await dbGate.collectDatabaseMigrationChecks(root);
  assert.ok(
    failedCodes(reorderedChecks).includes("DRIFT-DB-V2-026-DEVICE-POSTURE"),
  );

  await writeV2026Migration(
    root,
    `${migrationWithoutExpectedIndex}
    -- ${expectedIndex}
  `,
  );
  const upCommentDecoyChecks =
    await dbGate.collectDatabaseMigrationChecks(root);

  await writeV2026Migration(
    root,
    `${migrationWithoutExpectedIndex}
    CREATE FUNCTION auth_device_binding_index_decoy()
    RETURNS void
    LANGUAGE plpgsql
    AS $index_decoy$
    BEGIN
      ${expectedIndex}
    END;
    $index_decoy$;
  `,
  );
  const dollarBodyDecoyChecks =
    await dbGate.collectDatabaseMigrationChecks(root);
  assert.deepEqual(
    {
      upComment: failedCodes(upCommentDecoyChecks).includes(
        "DRIFT-DB-V2-026-DEVICE-POSTURE",
      ),
      dollarBody: failedCodes(dollarBodyDecoyChecks).includes(
        "DRIFT-DB-V2-026-DEVICE-POSTURE",
      ),
    },
    {
      upComment: true,
      dollarBody: true,
    },
  );

  const elapsedMilliseconds = performance.now() - startedAt;
  assert.ok(
    elapsedMilliseconds < 5_000,
    `expected bounded device posture index checks under 5000ms, got ${elapsedMilliseconds.toFixed(1)}ms`,
  );
});

test("database gate fails V2-026 auth without step-up resource authority projection", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-resource-authority");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      /CREATE TABLE auth_step_up_resource_authority[\s\S]*?CREATE POLICY auth_step_up_resource_authority_tenant_isolation[\s\S]*?;\n/i,
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-AUTH-TABLES"));
});

test("database gate fails V2-026 auth security events without append-only schema", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-security-event-append-only",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      /CREATE TABLE auth_security_event[\s\S]*?CREATE POLICY auth_security_event_tenant_isolation[\s\S]*?;\n/i,
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-AUTH-SECURITY-EVENT"),
  );
});

test("database gate fails raw auth security event columns", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-security-event-raw-columns",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "event_name TEXT NOT NULL,",
      "event_name TEXT NOT NULL, raw_phone TEXT, provider_payload JSONB,",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-SAFE-COLUMNS"));
});

test("database gate fails auth security event without safe payload DB enforcement", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-security-event-safe-payload",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture()
      .replace(
        /CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION auth_security_event_safe_payload_is_safe[\s\S]*?\$\$;/i,
        "",
      )
      .replace(
        /ALTER TABLE auth_security_event\s+ADD CONSTRAINT auth_security_event_safe_payload_safe_check[\s\S]*?;/i,
        "",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-AUTH-SECURITY-EVENT"),
  );
});

test("database gate fails auth security event with no-op safe payload DB enforcement", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-security-event-safe-payload-noop",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      /CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION auth_security_event_safe_payload_is_safe[\s\S]*?\$\$;/i,
      "CREATE FUNCTION auth_security_event_safe_payload_is_safe(payload JSONB)\n    RETURNS BOOLEAN\n    LANGUAGE sql\n    IMMUTABLE\n    AS $$ SELECT jsonb_typeof(payload) = 'object' $$;",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-AUTH-SECURITY-EVENT"),
  );
});

test("database gate fails token-present no-op safe payload DB enforcement", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-security-event-safe-payload-token-noop",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      /CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION auth_security_event_safe_payload_is_safe[\s\S]*?\$\$;/i,
      "CREATE FUNCTION auth_security_event_safe_payload_is_safe(payload JSONB)\n    RETURNS BOOLEAN\n    LANGUAGE sql\n    IMMUTABLE\n    AS $$ SELECT jsonb_typeof(payload) = 'object' OR auth_security_event_payload_key_is_safe('provider_payload') OR auth_security_event_payload_key_is_code_like('mfa_code') OR auth_security_event_payload_text_is_safe('Bearer token') $$;",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-AUTH-SECURITY-EVENT"),
  );
});

test("database gate checks final auth security event safe payload function definition", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-security-event-final-function-noop",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    `${validV2026MigrationFixture()}
    CREATE OR REPLACE FUNCTION auth_security_event_safe_payload_is_safe(payload JSONB)
    RETURNS BOOLEAN
    LANGUAGE sql
    IMMUTABLE
    AS $$ SELECT jsonb_typeof(payload) = 'object' $$;
  `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-AUTH-SECURITY-EVENT"),
  );
});

test("database gate fails when V2-026 phone risk tables are absent", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-phone-risk-missing");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      /CREATE TABLE auth_phone_risk[\s\S]*?CREATE INDEX auth_phone_blocklist_expires_idx[\s\S]*?;/,
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-PHONE-RISK-TABLES"));
});

test("database gate fails raw phone OTP provider payload columns in V2-026 phone tables", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-phone-raw-columns");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "phone_hmac BYTEA NOT NULL",
      "phone_hmac BYTEA NOT NULL, raw_phone TEXT, raw_otp TEXT, provider_payload JSONB",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-SAFE-COLUMNS"));
});

test("database gate fails V2-026 phone tables without digest length constraints", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-phone-digest-length");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture()
      .replaceAll(
        "CONSTRAINT auth_proof_send_decision_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),",
        "",
      )
      .replaceAll(
        "CONSTRAINT auth_phone_risk_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),",
        "",
      )
      .replaceAll(
        "CONSTRAINT auth_phone_blocklist_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),",
        "",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-PHONE-RISK-TABLES"));
});

test("database gate fails V2-026 phone risk without safe reason codes or locked-state trigger", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-phone-risk-reasons");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture()
      .replace(
        "CONSTRAINT auth_phone_risk_reason_codes_check CHECK (risk_reasons <@ ARRAY['provider_timeout', 'provider_5xx', 'phone_blocklisted', 'dpdp_phone_lock', 'recycled_number_risk', 'provider_unknown', 'kms_unavailable']::TEXT[]),",
        "",
      )
      .replace(
        /CREATE OR REPLACE FUNCTION prevent_auth_phone_risk_locked_lowering\(\)[\s\S]*?EXECUTE FUNCTION prevent_auth_phone_risk_locked_lowering\(\);/i,
        "",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-PHONE-RISK-TABLES"));
});

test("database gate fails V2-026 repair constraints that are left not valid", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-not-valid-repair");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    `${validV2026MigrationFixture()}
    ALTER TABLE auth_phone_risk
      ADD CONSTRAINT auth_phone_risk_reason_codes_check
      CHECK (risk_reasons <@ ARRAY['provider_timeout']::TEXT[]) NOT VALID;
  `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-PHONE-RISK-TABLES"));
});

test("V2-026 step-up action seeds remain version-aware", async () => {
  async function fixtureWithBaseSeeds(name) {
    const root = await fixtureRoot(name);
    await writeMigration(root, v2004MigrationFixture());
    await writeV2050Migration(root, validV2050MigrationFixture());
    await writeV2026Migration(root, validV2026MigrationFixture());
    return root;
  }

  const historicalRoot = await fixtureWithBaseSeeds(
    "zapna-db-gate-v2026-step-up-version-historical",
  );
  const historicalChecks =
    await dbGate.collectDatabaseMigrationChecks(historicalRoot);
  assert.ok(
    !failedCodes(historicalChecks).includes(
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED",
    ),
  );

  const currentRoot = await fixtureWithBaseSeeds(
    "zapna-db-gate-v2026-step-up-version-current",
  );
  await writeV2026ImportControlRoomPermissionsMigration(
    currentRoot,
    v2026ImportControlRoomPermissionsMigrationSource,
  );
  await writeV2026ImportControlRoomActionEnforcementMigration(
    currentRoot,
    v2026ImportControlRoomActionEnforcementMigrationSource,
  );
  const currentChecks = await dbGate.collectDatabaseMigrationChecks(currentRoot);
  assert.ok(
    !failedCodes(currentChecks).includes(
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED",
    ),
  );

  const missingRoot = await fixtureWithBaseSeeds(
    "zapna-db-gate-v2026-step-up-version-missing",
  );
  await writeV2026ImportControlRoomPermissionsMigration(
    missingRoot,
    v2026ImportControlRoomPermissionsMigrationSource.replace(
      /,\n\(\n  'mapping_profile_revoke',[\s\S]*?\n\)\nON CONFLICT/,
      "\nON CONFLICT",
    ),
  );
  const missingChecks = await dbGate.collectDatabaseMigrationChecks(missingRoot);
  assert.ok(
    failedCodes(missingChecks).includes(
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED",
    ),
  );

  const extraRoot = await fixtureWithBaseSeeds(
    "zapna-db-gate-v2026-step-up-version-extra",
  );
  await writeV2026ImportControlRoomPermissionsMigration(
    extraRoot,
    v2026ImportControlRoomPermissionsMigrationSource.replace(
      "\nON CONFLICT (action_key) DO UPDATE",
      `,\n(
  'unexpected_control_room_action',
  'V2-026',
  'auth.unexpected.write',
  ARRAY['tenant_member']::TEXT[],
  'staff_totp_or_webauthn',
  120,
  'resource',
  'not_required',
  ARRAY['POST /v1/operator/unexpected']::TEXT[],
  'auth.step_up.denied',
  false,
  'shadow',
  1
)
ON CONFLICT (action_key) DO UPDATE`,
    ),
  );
  const extraChecks = await dbGate.collectDatabaseMigrationChecks(extraRoot);
  assert.ok(
    failedCodes(extraChecks).includes(
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED",
    ),
  );

  const driftedRoot = await fixtureWithBaseSeeds(
    "zapna-db-gate-v2026-step-up-version-drifted",
  );
  await writeV2026ImportControlRoomPermissionsMigration(
    driftedRoot,
    v2026ImportControlRoomPermissionsMigrationSource.replace(
      "'mapping.profile.revoke'",
      "'mapping.profile.disable'",
    ),
  );
  const driftedChecks = await dbGate.collectDatabaseMigrationChecks(driftedRoot);
  assert.ok(
    failedCodes(driftedChecks).includes(
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED",
    ),
  );

  const [controlRoomUpSQL = ""] =
    v2026ImportControlRoomPermissionsMigrationSource.split(
      /--\s*\+goose\s+Down/i,
    );
  const activeControlRoomSeedSQL = controlRoomUpSQL.replace(
    /--\s*\+goose\s+Up/i,
    "",
  );

  const commentDecoyRoot = await fixtureWithBaseSeeds(
    "zapna-db-gate-v2026-step-up-version-comment-decoy",
  );
  await writeV2026ImportControlRoomPermissionsMigration(
    commentDecoyRoot,
    `-- +goose Up
/*
${activeControlRoomSeedSQL}
*/
-- +goose Down
`,
  );
  const commentDecoyChecks =
    await dbGate.collectDatabaseMigrationChecks(commentDecoyRoot);
  assert.ok(
    failedCodes(commentDecoyChecks).includes(
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED",
    ),
  );

  const dollarBodyDecoyRoot = await fixtureWithBaseSeeds(
    "zapna-db-gate-v2026-step-up-version-dollar-body-decoy",
  );
  await writeV2026ImportControlRoomPermissionsMigration(
    dollarBodyDecoyRoot,
    `-- +goose Up
DO $seed_decoy$
BEGIN
${activeControlRoomSeedSQL}
END;
$seed_decoy$;
-- +goose Down
`,
  );
  const dollarBodyDecoyChecks =
    await dbGate.collectDatabaseMigrationChecks(dollarBodyDecoyRoot);
  assert.ok(
    failedCodes(dollarBodyDecoyChecks).includes(
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED",
    ),
  );
});

test("V2-026 import-control-room action enablement requires the exact forward checkpoint", async () => {
  async function fixtureWithActionEnforcement(name, enforcementSource) {
    const root = await fixtureRoot(name);
    await writeMigration(root, v2004MigrationFixture());
    await writeV2050Migration(root, validV2050MigrationFixture());
    await writeV2026Migration(root, validV2026MigrationFixture());
    await writeV2026ImportControlRoomPermissionsMigration(
      root,
      v2026ImportControlRoomPermissionsMigrationSource,
    );
    await writeV2026ImportControlRoomActionEnforcementMigration(
      root,
      enforcementSource,
    );
    return root;
  }

  const exactRoot = await fixtureWithActionEnforcement(
    "zapna-db-gate-v2026-import-action-enforcement-exact",
    v2026ImportControlRoomActionEnforcementMigrationSource,
  );
  const exactChecks = await dbGate.collectDatabaseMigrationChecks(exactRoot);
  assert.equal(
    exactChecks.find(
      (check) => check.code === "DRIFT-DB-V2-026-IMPORT-ACTION-ENFORCEMENT",
    )?.status,
    "pass",
  );

  const mutations = [
    {
      name: "missing key",
      source: v2026ImportControlRoomActionEnforcementMigrationSource.replace(
        "    'mapping_profile_revoke'\n  ]::TEXT[];",
        "  ]::TEXT[];",
      ),
    },
    {
      name: "owner drift",
      source: v2026ImportControlRoomActionEnforcementMigrationSource.replace(
        "WHEN 'commercial_configuration_activate' THEN 'V2-039'",
        "WHEN 'commercial_configuration_activate' THEN 'V2-026'",
      ),
    },
    {
      name: "precondition drift",
      source: v2026ImportControlRoomActionEnforcementMigrationSource.replace(
        "AND enforcement_mode = 'shadow'",
        "AND enforcement_mode = 'enforce'",
      ),
    },
    {
      name: "version drift",
      source: v2026ImportControlRoomActionEnforcementMigrationSource.replace(
        "registry_version = 1,\n      disabled_at",
        "registry_version = 2,\n      disabled_at",
      ),
    },
    {
      name: "cardinality guard drift",
      source: v2026ImportControlRoomActionEnforcementMigrationSource.replace(
        "expected_row_count <> cardinality(expected_action_keys)",
        "expected_row_count <> cardinality(expected_action_keys) - 1",
      ),
    },
    {
      name: "mutation scope drift",
      source: v2026ImportControlRoomActionEnforcementMigrationSource.replace(
        "WHERE action_key = ANY (expected_action_keys);\n\n  GET DIAGNOSTICS updated_row_count",
        "WHERE action_key = ANY (expected_action_keys)\n    AND action_key <> 'mapping_profile_revoke';\n\n  GET DIAGNOSTICS updated_row_count",
      ),
    },
    {
      name: "extra mutation",
      source: v2026ImportControlRoomActionEnforcementMigrationSource.replace(
        "  GET DIAGNOSTICS updated_row_count = ROW_COUNT;",
        "  UPDATE public.auth_step_up_action SET enabled = true WHERE action_key = 'account_delete';\n\n  GET DIAGNOSTICS updated_row_count = ROW_COUNT;",
      ),
    },
    {
      name: "destructive down",
      source: v2026ImportControlRoomActionEnforcementMigrationSource.replace(
        "-- Authorization enablement is irreversible history.",
        "DELETE FROM public.auth_step_up_action WHERE action_key = 'catalog_import_apply';\n-- Authorization enablement is irreversible history.",
      ),
    },
  ];

  for (const mutation of mutations) {
    const root = await fixtureWithActionEnforcement(
      `zapna-db-gate-v2026-import-action-enforcement-${mutation.name.replaceAll(" ", "-")}`,
      mutation.source,
    );
    const checks = await dbGate.collectDatabaseMigrationChecks(root);
    assert.ok(
      failedCodes(checks).includes(
        "DRIFT-DB-V2-026-IMPORT-ACTION-ENFORCEMENT",
      ),
      mutation.name,
    );
  }
});

test("database gate fails proof send decisions without forced tenant RLS", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-proof-send-rls");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "ALTER TABLE auth_proof_send_decision FORCE ROW LEVEL SECURITY;",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-PROOF-SEND-RLS"));
});

test("database gate fails when V2-026 step-up registry table is absent", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-step-up-registry-missing",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(validV2026StepUpRegistryFixture(), ""),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-STEP-UP-ACTION-SCHEMA"),
  );
  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-STEP-UP-ACTION-SEED"),
  );
});

test("database gate fails missing or blocked V2-026 step-up registry rows", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-step-up-registry-blocked",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "'network_policy_change'",
      "'account_merge'",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-STEP-UP-ACTION-SEED"),
  );
});

test("database gate fails V2-026 step-up rows with unsafe initial rollout metadata", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-step-up-registry-rollout",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture()
      .replace(
        "'csam_evidence_view', 'V2-022', 'trust_safety.evidence.view', ARRAY['platform_member']::TEXT[], 'staff_strong_plus_two_person', 60,",
        "'csam_evidence_view', 'V2-022', 'trust_safety.evidence.view', ARRAY['platform_member']::TEXT[], 'staff_strong_plus_two_person', 30,",
      )
      .replace("false, 'shadow', 1)", "true, 'enforce', 2)"),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-STEP-UP-ACTION-SEED"),
  );
});

test("database gate fails V2-026 step-up rows with legacy provider naming or missing routes", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-step-up-registry-route-provider",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture()
      .replace(
        "customer.payment_method.delete",
        "phonepe.payment_method.delete",
      )
      .replace(
        "ARRAY['DELETE /v1/users/me/payment-methods/{token_id}']::TEXT[]",
        "ARRAY[]::TEXT[]",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-STEP-UP-ACTION-SEED"),
  );
});

test("database gate fails V2-026 two-person approvals without proof-token foreign keys", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-two-person-proof-fk");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture()
      .replace(
        "requester_step_up_token_jti_hash BYTEA NOT NULL REFERENCES auth_step_up_token(jti_hash)",
        "requester_step_up_token_jti_hash BYTEA NOT NULL",
      )
      .replace(
        "approver_step_up_token_jti_hash BYTEA REFERENCES auth_step_up_token(jti_hash)",
        "approver_step_up_token_jti_hash BYTEA NULL",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-TWO-PERSON-APPROVAL"),
  );
});

test("database gate fails V2-026 two-person approvals without target-binding scope guard", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-two-person-scope-guard");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "CREATE TRIGGER auth_two_person_approval_scope_guard_trigger",
      "CREATE TRIGGER auth_two_person_approval_noop_scope_guard",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-TWO-PERSON-APPROVAL"),
  );
});

test("database gate fails V2-026 two-person approvals without global proof-use enforcement", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-two-person-proof-use");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "CREATE TRIGGER auth_two_person_approval_proof_use_sync_trigger",
      "CREATE TRIGGER auth_two_person_approval_noop_proof_use_sync",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-TWO-PERSON-APPROVAL"),
  );
});

test("database gate fails V2-026 two-person approvals without case-aware RLS", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-two-person-case-rls");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      "AND capability.source = 'support_case'",
      "AND capability.source = 'tenant_membership'",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-TWO-PERSON-APPROVAL"),
  );
});

test("database gate fails missing V2-026 support recovery case contract", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-support-recovery-missing",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      validV2026SupportRecoveryCaseFixture(),
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-SUPPORT-RECOVERY-CASE"),
  );
});

test("database gate fails V2-026 support recovery cases without 24h expiry and case-aware RLS", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-support-recovery-rls-expiry",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture()
      .replace(
        "expires_at <= created_at + INTERVAL '24 hours'",
        "expires_at > created_at",
      )
      .replace(
        "auth_two_person_approval_scope_visible(NULL, case_id)",
        "NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid",
      ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-026-SUPPORT-RECOVERY-CASE"),
  );
});

test("database gate fails missing V2-026 auth rate-limit policy config", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-rate-limits-missing");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-POLICY"));
});

test("database gate fails drifted V2-026 auth rate-limit policy config", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-rate-limits-drift");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  const config = validV2026RateLimitConfigFixture();
  config.policies.find(
    (policy) => policy.policy_key === "auth.otp_send.phone_purpose.10m.v1",
  ).limit = 4;
  await writeV2026RateLimitConfig(root, config);

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-POLICY"));
});

test("database gate fails extra V2-026 auth rate-limit policy config rows", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-rate-limits-extra");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  const config = validV2026RateLimitConfigFixture();
  config.policies.push(
    v2026RateLimitPolicy(
      "auth.extra_bucket.unapproved.v1",
      "/v1/auth/extra",
      "POST",
      "actor_id",
      1,
      60,
      "redis",
      "fail_closed",
      "auth.rate_limited",
      3600,
      0,
    ),
  );
  await writeV2026RateLimitConfig(root, config);

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-POLICY"));
});

test("database gate fails duplicate V2-026 auth rate-limit policy config rows", async () => {
  const root = await fixtureRoot("zapna-db-gate-v2026-rate-limits-duplicate");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  const config = validV2026RateLimitConfigFixture();
  config.policies.push({ ...config.policies[0] });
  await writeV2026RateLimitConfig(root, config);

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-POLICY"));
});

test("database gate fails mis-scoped extra V2-026 auth route rate-limit policy rows", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-rate-limits-mis-scoped-extra",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  const config = validV2026RateLimitConfigFixture();
  config.policies.push({
    ...v2026RateLimitPolicy(
      "auth.extra_bucket.unapproved.v1",
      "/v1/auth/extra",
      "POST",
      "actor_id",
      1,
      60,
      "redis",
      "fail_closed",
      "auth.rate_limited",
      3600,
      0,
    ),
    scope: "public_read",
  });
  await writeV2026RateLimitConfig(root, config);

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-POLICY"));
});

test("database gate fails non-auth-key extras on V2-026 auth rate-limit routes", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-rate-limits-non-auth-key-extra",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  const config = validV2026RateLimitConfigFixture();
  config.policies.push({
    ...v2026RateLimitPolicy(
      "security.extra_bucket.unapproved.v1",
      "/v1/auth/extra",
      "POST",
      "actor_id",
      1,
      60,
      "redis",
      "fail_closed",
      "auth.rate_limited",
      3600,
      0,
    ),
    scope: "public_read",
  });
  await writeV2026RateLimitConfig(root, config);

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-POLICY"));
});

test("database gate fails extras on V2-026 admin auth support-recovery route", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-rate-limits-admin-auth-extra",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(root, validV2026MigrationFixture());
  const config = validV2026RateLimitConfigFixture();
  config.policies.push({
    ...v2026RateLimitPolicy(
      "security.support_recovery_extra.v1",
      "/v1/admin/auth-support-recovery/{case_id}/extra",
      "POST",
      "case_id",
      1,
      60,
      "redis",
      "fail_closed",
      "auth.rate_limited",
      3600,
      0,
    ),
    scope: "public_read",
  });
  await writeV2026RateLimitConfig(root, config);

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-POLICY"));
});

test("database gate fails missing V2-026 auth rate-limit counter table", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-rate-limit-counter-missing",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      validV2026RateLimitCounterFixture(),
      "",
    ),
  );
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-COUNTER"));
});

test("database gate fails extra bucket IDs in V2-026 auth rate-limit counter allowlist", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-rate-limit-counter-extra-bucket",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  const counterFixture = validV2026RateLimitCounterFixture().replace(
    "'auth.support_recovery_risk_unlock.case.24h.v1'",
    "'auth.support_recovery_risk_unlock.case.24h.v1',\n        'auth.unapproved.extra_bucket.1m.v1'",
  );
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      validV2026RateLimitCounterFixture(),
      counterFixture,
    ),
  );
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-COUNTER"));
});

test("database gate fails raw underscore PII columns in V2-026 auth rate-limit counter", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-v2026-rate-limit-counter-raw-underscore",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2050Migration(root, validV2050MigrationFixture());
  const counterFixture = validV2026RateLimitCounterFixture().replace(
    "bucket_key_hash BYTEA NOT NULL,",
    "bucket_key_hash BYTEA NOT NULL,\n      raw_phone TEXT,\n      raw_token TEXT,\n      full_user_agent TEXT,",
  );
  await writeV2026Migration(
    root,
    validV2026MigrationFixture().replace(
      validV2026RateLimitCounterFixture(),
      counterFixture,
    ),
  );
  await writeV2026RateLimitConfig(root, validV2026RateLimitConfigFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-V2-026-RATE-LIMIT-COUNTER"));
});

test("database gate fails idempotency keys without printable ASCII shape", async () => {
  const root = await fixtureRoot("zapna-db-gate-idempotency-key-shape");
  await writeMigration(
    root,
    v2004MigrationFixture().replace(
      "CONSTRAINT idempotency_record_key_shape_check CHECK (key ~ '^[!-~]{8,128}$'),",
      "CONSTRAINT idempotency_record_key_shape_check CHECK (length(key) BETWEEN 8 AND 128),",
    ),
  );
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-IDEMPOTENCY-KEY-SHAPE"));
});

test("database gate fails when V2-004 idempotency key shape repair migration is absent", async () => {
  const root = await fixtureRoot("zapna-db-gate-idempotency-key-repair-absent");
  await writeMigration(root, v2004MigrationFixture());

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-004-IDEMPOTENCY-KEY-REPAIR"),
  );
});

test("database gate fails idempotency key shape repair left unvalidated", async () => {
  const root = await fixtureRoot(
    "zapna-db-gate-idempotency-key-repair-unvalidated",
  );
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004IdempotencyKeyRepairMigration(
    root,
    validV2004IdempotencyKeyRepairMigrationFixture().replace(
      "ALTER TABLE idempotency_record VALIDATE CONSTRAINT idempotency_record_key_shape_check;",
      "",
    ),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(
    failedCodes(checks).includes("DRIFT-DB-V2-004-IDEMPOTENCY-KEY-REPAIR"),
  );
});

function v2004MigrationFixture() {
  return `
    CREATE TABLE idempotency_record (
      tenant_id UUID NOT NULL,
      scope TEXT NOT NULL,
      key TEXT NOT NULL,
      CONSTRAINT idempotency_record_key_shape_check CHECK (key ~ '^[!-~]{8,128}$'),
      PRIMARY KEY (tenant_id, scope, key)
    );
    ALTER TABLE idempotency_record ENABLE ROW LEVEL SECURITY;
    ALTER TABLE idempotency_record FORCE ROW LEVEL SECURITY;
    CREATE POLICY idempotency_record_tenant_isolation ON idempotency_record
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

    CREATE TABLE api_audit_log (
      id UUID PRIMARY KEY,
      tenant_id UUID NOT NULL
    );
    ALTER TABLE api_audit_log ENABLE ROW LEVEL SECURITY;
    ALTER TABLE api_audit_log FORCE ROW LEVEL SECURITY;
    CREATE POLICY api_audit_log_tenant_isolation ON api_audit_log
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

    CREATE TABLE api_webhook_receipt (
      id UUID PRIMARY KEY,
      resolved_tenant_id UUID NULL,
      state TEXT NOT NULL,
      error_code TEXT,
      CONSTRAINT api_webhook_receipt_unresolved_check CHECK (
        state <> 'tenant_unresolved'
        OR (error_code = 'webhook.tenant_unresolved' AND resolved_tenant_id IS NULL)
      )
    );
${webhookReceiptPolicyFixture()}

    CREATE TABLE api_rate_limit_policy (
      policy_key TEXT PRIMARY KEY,
      policy_version INT NOT NULL,
      route_pattern TEXT NOT NULL,
      method TEXT NOT NULL,
      bucket_key_template TEXT NOT NULL,
      "limit" INT NOT NULL,
      window_seconds INT NOT NULL,
      burst INT NOT NULL,
      scope TEXT NOT NULL,
      owner TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL,
      updated_at TIMESTAMPTZ NOT NULL
    );

    INSERT INTO api_rate_limit_policy (
      policy_key, policy_version, route_pattern, method, bucket_key_template,
      "limit", window_seconds, burst, scope, owner, created_at, updated_at
    )
    VALUES
      ('openapi.contract.read.v1', 1, '/v1/openapi.json', 'GET', 'actor:route', 60, 60, 10, 'internal_contract', 'SRE', now(), now()),
      ('public.read.default.v1', 1, '/v1/public/*', 'GET', 'ip:route', 60, 60, 20, 'public_read', 'SRE', now(), now()),
      ('customer.read.default.v1', 1, '/v1/customer/*', 'GET', 'actor:tenant:route', 600, 60, 100, 'customer_read', 'SRE', now(), now()),
      ('customer.mutation.default.v1', 1, '/v1/customer/*', 'POST', 'actor:tenant:route', 60, 60, 20, 'customer_mutation', 'SRE', now(), now()),
      ('operator.read.default.v1', 1, '/v1/operator/*', 'GET', 'actor:tenant:route', 1200, 60, 200, 'operator_read', 'SRE', now(), now()),
      ('operator.mutation.default.v1', 1, '/v1/operator/*', 'POST', 'actor:tenant:route', 120, 60, 30, 'operator_mutation', 'SRE', now(), now()),
      ('admin.read.default.v1', 1, '/v1/admin/*', 'GET', 'actor:route', 300, 60, 50, 'admin_read', 'SRE', now(), now()),
      ('admin.high_risk.default.v1', 1, '/v1/admin/*', 'POST', 'actor:route:target_tenant', 20, 60, 5, 'admin_high_risk', 'SRE', now(), now()),
      ('provider.webhook.default.v1', 1, '/v1/webhooks/{provider}/*', 'POST', 'provider_account:route', 1000, 60, 200, 'provider_webhook', 'SRE', now(), now()),
      ('system.worker.default.v1', 1, '/v1/system/*', 'POST', 'worker:tenant:job', 600, 60, 100, 'system_worker', 'SRE', now(), now())
    ON CONFLICT (policy_key) DO UPDATE
    SET policy_version = EXCLUDED.policy_version,
        route_pattern = EXCLUDED.route_pattern,
        method = EXCLUDED.method,
        bucket_key_template = EXCLUDED.bucket_key_template,
        "limit" = EXCLUDED."limit",
        window_seconds = EXCLUDED.window_seconds,
        burst = EXCLUDED.burst,
        scope = EXCLUDED.scope,
        owner = EXCLUDED.owner,
        updated_at = EXCLUDED.updated_at;
  `;
}

test("database gate fails tenant scoped table without tenant_id UUID NOT NULL", async () => {
  const root = await fixtureRoot("zapna-db-gate-missing-tenant");
  await writeMigration(
    root,
    `
    CREATE TABLE idempotency_record (
      scope TEXT NOT NULL,
      key TEXT NOT NULL
    );
    ALTER TABLE idempotency_record ENABLE ROW LEVEL SECURITY;
    ALTER TABLE idempotency_record FORCE ROW LEVEL SECURITY;
  `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-TENANT-ID"));
});

test("database gate fails tenant scoped table without forced RLS", async () => {
  const root = await fixtureRoot("zapna-db-gate-missing-force");
  await writeMigration(
    root,
    `
    CREATE TABLE api_audit_log (
      id UUID PRIMARY KEY,
      tenant_id UUID NOT NULL
    );
    ALTER TABLE api_audit_log ENABLE ROW LEVEL SECURITY;
  `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-RLS-FORCE"));
});

test("database gate fails tenant scoped table with missing tenant policy", async () => {
  const root = await fixtureRoot("zapna-db-gate-missing-tenant-policy");
  await writeMigration(
    root,
    v2004MigrationFixture().replace(
      /CREATE POLICY idempotency_record_tenant_isolation ON idempotency_record[\s\S]*?WITH CHECK \([\s\S]*?\);/i,
      "",
    ),
  );
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-RLS-TENANT-POLICY"));
});

test("database gate fails tenant scoped table with permissive tenant policy", async () => {
  const root = await fixtureRoot("zapna-db-gate-permissive-tenant-policy");
  await writeMigration(
    root,
    v2004MigrationFixture().replace(
      "USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)\n      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);",
      "USING (true)\n      WITH CHECK (true);",
    ),
  );
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-RLS-TENANT-POLICY"));
});

test("database gate fails tenant scoped table with predicate only in USING", async () => {
  const root = await fixtureRoot("zapna-db-gate-tenant-policy-using-only");
  await writeMigration(
    root,
    v2004MigrationFixture().replace(
      "USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)\n      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);",
      "USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)\n      WITH CHECK (true);",
    ),
  );
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-RLS-TENANT-POLICY"));
});

test("database gate fails BYPASSRLS roles without platform aggregate justification", async () => {
  const root = await fixtureRoot("zapna-db-gate-bypassrls");
  await writeMigration(
    root,
    `
    CREATE ROLE request_bypassrls BYPASSRLS;
  `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-BYPASSRLS"));
});

test("database gate fails unapproved BYPASSRLS role even when another role has an approved marker", async () => {
  const root = await fixtureRoot("zapna-db-gate-mixed-bypassrls");
  await writeMigration(
    root,
    `
    -- zapna:approved-bypassrls-platform-aggregate platform aggregate function justification: tenant-count only, no tenant detail rows.
    CREATE ROLE platform_aggregate_reader BYPASSRLS;
    CREATE ROLE external_analytics_reader BYPASSRLS;
  `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(failedCodes(checks).includes("DRIFT-DB-BYPASSRLS"));
});

test("database gate fails live BYPASSRLS role check when requested without database URL", async () => {
  const root = await fixtureRoot("zapna-db-gate-live-role-blocker");
  await writeMigration(root, v2004MigrationFixture());
  await writeV2004RepairMigration(
    root,
    validV2004AuditRepairMigrationFixture(),
  );

  const previousRequire = process.env.ZAPNA_DB_GATE_LIVE_ROLE_CHECK;
  const previousTestURL = process.env.ZAPNA_TEST_DATABASE_URL;
  const previousDatabaseURL = process.env.DATABASE_URL;
  try {
    process.env.ZAPNA_DB_GATE_LIVE_ROLE_CHECK = "1";
    delete process.env.ZAPNA_TEST_DATABASE_URL;
    delete process.env.DATABASE_URL;

    const checks = await dbGate.collectDatabaseMigrationChecks(root);
    const liveCheck = checks.find(
      (check) => check.code === "DRIFT-DB-LIVE-BYPASSRLS-CHECK",
    );

    assert.equal(liveCheck?.status, "fail");
    assert.ok(failedCodes(checks).includes("DRIFT-DB-LIVE-BYPASSRLS-CHECK"));
    assert.match(
      liveCheck?.message ?? "",
      /ZAPNA_TEST_DATABASE_URL|DATABASE_URL/,
    );
  } finally {
    restoreEnv("ZAPNA_DB_GATE_LIVE_ROLE_CHECK", previousRequire);
    restoreEnv("ZAPNA_TEST_DATABASE_URL", previousTestURL);
    restoreEnv("DATABASE_URL", previousDatabaseURL);
  }
});

test("database gate live role evaluation fails superuser and BYPASSRLS roles", () => {
  const check = dbGate.evaluateLiveDatabaseRoleRows([
    {
      source: "current_user",
      role_name: "zapna_test",
      rolsuper: "false",
      rolbypassrls: "false",
    },
    {
      source: "session_user",
      role_name: "postgres",
      rolsuper: "true",
      rolbypassrls: "true",
    },
  ]);

  assert.equal(check.status, "fail");
  assert.match(check.message, /postgres/);
  assert.match(check.message, /SUPERUSER|BYPASSRLS/);
});

test("database gate live role evaluation accepts non-superuser non-bypass roles", () => {
  const check = dbGate.evaluateLiveDatabaseRoleRows([
    {
      source: "current_user",
      role_name: "zapna_test",
      rolsuper: "false",
      rolbypassrls: "false",
    },
    {
      source: "session_user",
      role_name: "zapna_test",
      rolsuper: "false",
      rolbypassrls: "false",
    },
  ]);

  assert.equal(check.status, "pass");
});

test("database gate parses configured roles from DSN role options", () => {
  const config = dbGate.parsePostgresDSN(
    "postgres://zapna_base:pw@127.0.0.1:5432/zapna_test?sslmode=disable&role=zapna_test&options=-c%20statement_timeout%3D5000",
  );

  assert.equal(
    config.startupOptions,
    "-c statement_timeout=5000 -c role=zapna_test",
  );
  assert.deepEqual(config.configuredRoles, ["zapna_test"]);
});

test("database gate live role evaluation fails unsafe configured role rows", () => {
  const check = dbGate.evaluateLiveDatabaseRoleRows([
    {
      source: "dsn_configured_role",
      role_name: "unsafe_reader",
      role_exists: "true",
      rolsuper: "false",
      rolbypassrls: "true",
    },
  ]);

  assert.equal(check.status, "fail");
  assert.match(check.message, /unsafe_reader/);
  assert.match(check.message, /BYPASSRLS/);
});

test("database gate allows approved aggregate BYPASSRLS markers", async () => {
  const root = await fixtureRoot("zapna-db-gate-approved-bypassrls");
  await writeMigration(
    root,
    `
    -- zapna:approved-bypassrls-platform-aggregate platform aggregate function justification: tenant-count only, no tenant detail rows.
    CREATE FUNCTION platform_tenant_count() RETURNS integer
    LANGUAGE sql SECURITY DEFINER
    AS $$ SELECT 0 $$;
  `,
  );

  const checks = await dbGate.collectDatabaseMigrationChecks(root);

  assert.ok(!failedCodes(checks).includes("DRIFT-DB-BYPASSRLS"));
});

async function fixtureRoot(name) {
  const root = join(tmpdir(), `${name}-${process.pid}-${Date.now()}`);
  await mkdir(join(root, "services/core/migrations"), { recursive: true });
  return root;
}

async function writeMigration(root, sql) {
  await writeFile(
    join(root, "services/core/migrations/202606280001_v2_004_base_tables.sql"),
    sql,
  );
}

async function writeSourceFile(root, relativePath, source) {
  const fullPath = join(root, relativePath);
  await mkdir(fullPath.replace(/[\\/][^\\/]+$/, ""), { recursive: true });
  await writeFile(fullPath, source);
}

async function writeV2004RepairMigration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607021001_v2_004_audit_rls_invariant_repair.sql",
    ),
    sql,
  );
}

async function writeV2004WebhookRepairMigration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607021002_v2_004_webhook_receipt_invariant_repair.sql",
    ),
    sql,
  );
}

async function writeV2004IdempotencyKeyRepairMigration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607021003_v2_004_idempotency_key_shape_repair.sql",
    ),
    sql,
  );
}

async function writeV2004PlatformAuditRepairMigration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607021006_v2_004_platform_audit_denial_repair.sql",
    ),
    sql,
  );
}

async function writeV2050Migration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202606280050_v2_050_api_versioning.sql",
    ),
    sql,
  );
}

async function writeV2026Migration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql",
    ),
    sql,
  );
}

async function writeV2026ImportControlRoomPermissionsMigration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607300026_v2_026_import_control_room_permissions.sql",
    ),
    sql,
  );
}

async function writeV2026ImportControlRoomActionEnforcementMigration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202608030026_v2_026_import_control_room_action_enforcement.sql",
    ),
    sql,
  );
}

async function writeV2032Migration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql",
    ),
    sql,
  );
}

async function writeV2024Migration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607090024_v2_024_catalog_core.sql",
    ),
    sql,
  );
}

async function writeV2025Migration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607300025_v2_025_catalog_import_publish.sql",
    ),
    sql,
  );
}

async function writeV2025WorkflowRepairMigration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607310025_v2_025_workflow_foundation_repair.sql",
    ),
    sql,
  );
}

async function collectV2068Files(files) {
  const root = await fixtureRoot("zapna-db-gate-v2068");
  await Promise.all(
    files.map(([path, source]) => writeSourceFile(root, path, source)),
  );
  return dbGate.collectDatabaseMigrationChecks(root);
}

function collectV2068SemanticChecks(source) {
  return dbGate.collectV2068StockAccountChecksForTest(
    source,
    sha256(source),
  );
}

function sha256(source) {
  return createHash("sha256").update(source, "utf8").digest("hex");
}

function assertV2068AllFail(checks) {
  const selected = checks.filter((check) =>
    v2068CheckCodes.includes(check.code),
  );
  assert.deepEqual(selected.map((check) => check.code), v2068CheckCodes);
  assert.deepEqual(
    selected.map((check) => check.status),
    v2068CheckCodes.map(() => "fail"),
  );
}

function assertV2068FailsOnly(checks, expectedCodes) {
  const selected = checks.filter((check) =>
    v2068CheckCodes.includes(check.code),
  );
  assert.deepEqual(selected.map((check) => check.code), v2068CheckCodes);
  assert.deepEqual(failedCodes(selected), expectedCodes);
}

function insertBeforeV2068Down(source, statement) {
  const marker = "-- +goose Down";
  assert.equal(source.split(marker).length, 2, "reviewed candidate needs one Down marker");
  return source.replace(marker, `${statement}\n\n${marker}`);
}

function insertIntoV2068Preflight(source, statement) {
  const marker =
    "DO $v2_068_bounded_preflight$\n" +
    "DECLARE\n" +
    "  source_security_fingerprint TEXT;\n" +
    "BEGIN\n" +
    "  IF session_user <> 'zapna_core_migrator'\n" +
    "     OR current_user <> 'zapna_core_owner'";
  assert.equal(
    source.split(marker).length,
    2,
    "reviewed candidate needs one bounded preflight body",
  );
  return source.replace(
    marker,
    "DO $v2_068_bounded_preflight$\n" +
      "DECLARE\n" +
      "  source_security_fingerprint TEXT;\n" +
      `BEGIN\n  ${statement}\n  IF session_user <> 'zapna_core_migrator'\n` +
      "     OR current_user <> 'zapna_core_owner'",
  );
}

function insertBeforeV2068BoundedScanEnd(source, statement) {
  const marker = "END\n$v2_068_bounded_scan$;";
  assert.equal(
    source.split(marker).length,
    2,
    "reviewed candidate needs one bounded scan body",
  );
  return source.replace(marker, `  ${statement}\nEND\n$v2_068_bounded_scan$;`);
}

function insertBeforeV2068FinalInvariantsEnd(source, statement) {
  const marker = "END\n$v2_068_final_invariants$;";
  assert.equal(
    source.split(marker).length,
    2,
    "reviewed candidate needs one final invariants body",
  );
  return source.replace(
    marker,
    `  ${statement}\nEND\n$v2_068_final_invariants$;`,
  );
}

async function readV2033Contract() {
  const [baseMigration, workerMigration, kindMigration, querySource, manifestSource] = await Promise.all([
    readFile("services/core/migrations/202607110033_v2_033_import_parser.sql", "utf8"),
    readFile("services/core/migrations/202607160033_v2_033_parse_worker.sql", "utf8"),
    readFile("services/core/migrations/202607280033_v2_033_import_kind.sql", "utf8"),
    readFile("services/core/internal/db/queries/v2_033_import_parser.sql", "utf8"),
    readFile("scripts/repo/contracts/v2-033-db-contract.v2.json", "utf8"),
  ]);
  const migrationSources = [baseMigration, workerMigration, kindMigration];
  return {
    migrationSource: baseMigration,
    migrationSources,
    querySource,
    manifest: JSON.parse(manifestSource),
    document: parseSqlContractDocument({ migrationSources, querySource }),
  };
}

async function collectV2033Sources(migrationSourcesOrBase, querySource) {
  const root = await fixtureRoot("zapna-db-gate-v2033");
  const current = await readV2033Contract();
  const migrationSources = Array.isArray(migrationSourcesOrBase)
    ? migrationSourcesOrBase
    : [migrationSourcesOrBase, ...current.migrationSources.slice(1)];
  const manifestSource = await readFile(
    "scripts/repo/contracts/v2-033-db-contract.v2.json",
    "utf8",
  );
  await Promise.all([
    "202607110033_v2_033_import_parser.sql",
    "202607160033_v2_033_parse_worker.sql",
    "202607280033_v2_033_import_kind.sql",
  ].map((name, index) => writeFile(
    join(root, `services/core/migrations/${name}`),
    migrationSources[index],
  )));
  await writeSourceFile(
    root,
    "services/core/internal/db/queries/v2_033_import_parser.sql",
    querySource,
  );
  await writeSourceFile(
    root,
    "scripts/repo/contracts/v2-033-db-contract.v2.json",
    manifestSource,
  );
  return {
    root,
    checks: await dbGate.collectDatabaseMigrationChecks(root),
  };
}

async function writeV2033Contract(root) {
  const [baseMigration, workerMigration, kindMigration, queries, manifest] = await Promise.all([
    readFile(
      "services/core/migrations/202607110033_v2_033_import_parser.sql",
      "utf8",
    ),
    readFile(
      "services/core/migrations/202607160033_v2_033_parse_worker.sql",
      "utf8",
    ),
    readFile(
      "services/core/migrations/202607280033_v2_033_import_kind.sql",
      "utf8",
    ),
    readFile(
      "services/core/internal/db/queries/v2_033_import_parser.sql",
      "utf8",
    ),
    readFile("scripts/repo/contracts/v2-033-db-contract.v2.json", "utf8"),
  ]);
  await Promise.all([
    ["202607110033_v2_033_import_parser.sql", baseMigration],
    ["202607160033_v2_033_parse_worker.sql", workerMigration],
    ["202607280033_v2_033_import_kind.sql", kindMigration],
  ].map(([name, source]) => writeFile(
    join(root, `services/core/migrations/${name}`),
    source,
  )));
  await writeSourceFile(
    root,
    "services/core/internal/db/queries/v2_033_import_parser.sql",
    queries,
  );
  await writeSourceFile(
    root,
    "scripts/repo/contracts/v2-033-db-contract.v2.json",
    manifest,
  );
}

async function writeV2029Migration(root, sql) {
  await writeFile(
    join(root, "services/core/migrations/202607100029_v2_029_uploads.sql"),
    sql,
  );
  const safeView = sql.match(
    /CREATE VIEW v2029_upload_safe_metadata[\s\S]*?deleted_at IS NULL;/i,
  )?.[0];
  if (safeView) {
    await writeFile(
      join(root, "services/core/migrations/202607100032_v2_029_safe_view_upgrade.sql"),
      `-- +goose Up\n${safeView
        .replace(/^CREATE VIEW/i, "CREATE OR REPLACE VIEW")
        .replace("uploaded_by_actor_id, created_at, updated_at", "uploaded_by_actor_id, created_at, updated_at, ready_at")}\n`,
    );
  }
  await writeV2029VariantStorageMigration(
    root,
    v2029VariantStorageMigrationSource,
  );
  await writeFile(
    join(
      root,
      "services/core/migrations/202607180030_v2_029_upload_maintenance.sql",
    ),
    v2029MaintenanceMigrationSource,
  );
  await writeV2029FreshProduceMigration(
    root,
    v2029FreshProduceMigrationSource,
  );
}

async function writeV2029FreshProduceMigration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607260029_v2_029_fresh_produce_sheet.sql",
    ),
    sql,
  );
}

async function writeV2029VariantStorageMigration(root, sql) {
  await writeFile(
    join(
      root,
      "services/core/migrations/202607130001_v2_029_variant_storage_reference.sql",
    ),
    sql,
  );
}

async function writeV2029Queries(root, sql) {
  await writeSourceFile(
    root,
    "services/core/internal/db/queries/v2_029_uploads.sql",
    sql,
  );
  await writeSourceFile(
    root,
    "services/core/sqlc.v2_029.yaml",
    v2029SQLCConfigSource,
  );
  await writeSourceFile(
    root,
    "services/core/internal/db/queries_v2_029.go",
    v2029QueryFacadeSource,
  );
}

async function writeV2026RateLimitConfig(root, config) {
  await mkdir(join(root, "services/core/config"), { recursive: true });
  await writeFile(
    join(root, "services/core/config/api_rate_limit_policy.v1.json"),
    JSON.stringify(config, null, 2),
  );
}

function failedCodes(checks) {
  return checks
    .filter((check) => check.status === "fail")
    .map((check) => check.code);
}

function restoreEnv(name, value) {
  if (value === undefined) {
    delete process.env[name];
    return;
  }
  process.env[name] = value;
}

function mutateV2029TableDefinition(sql, tableName, mutate) {
  const marker = `CREATE TABLE IF NOT EXISTS ${tableName}`;
  const start = sql.indexOf(marker);
  assert.notEqual(start, -1, `${tableName} fixture must exist`);
  const followingMarkers = [
    sql.indexOf("CREATE TABLE IF NOT EXISTS", start + marker.length),
    sql.indexOf("CREATE INDEX IF NOT EXISTS", start + marker.length),
  ].filter((position) => position !== -1);
  assert.ok(
    followingMarkers.length > 0,
    `${tableName} fixture must have an explicit following boundary`,
  );
  const end = Math.min(...followingMarkers);
  const definition = sql.slice(start, end);
  assert.equal(
    Array.from(definition.matchAll(/CREATE TABLE IF NOT EXISTS/g)).length,
    1,
    `${tableName} mutation region must contain exactly one table`,
  );
  const mutated = mutate(definition);
  assert.notEqual(
    mutated,
    definition,
    `${tableName} mutation must alter its table definition`,
  );
  return `${sql.slice(0, start)}${mutated}${sql.slice(end)}`;
}

function mutateV2029PolicyDefinition(sql, policyName, mutate) {
  const marker = `CREATE POLICY ${policyName}`;
  const start = sql.indexOf(marker);
  assert.notEqual(start, -1, `${policyName} fixture must exist`);
  const semicolon = sql.indexOf(";", start + marker.length);
  assert.notEqual(
    semicolon,
    -1,
    `${policyName} fixture must have a statement terminator`,
  );
  const end = semicolon + 1;
  const definition = sql.slice(start, end);
  assert.equal(
    Array.from(definition.matchAll(/CREATE POLICY/g)).length,
    1,
    `${policyName} mutation region must contain exactly one policy`,
  );
  const mutated = mutate(definition);
  assert.notEqual(
    mutated,
    definition,
    `${policyName} mutation must alter its policy definition`,
  );
  return `${sql.slice(0, start)}${mutated}${sql.slice(end)}`;
}

function mutateV2029FunctionDefinition(sql, functionName, mutate) {
  const marker = `CREATE OR REPLACE FUNCTION ${functionName}`;
  const start = sql.indexOf(marker);
  assert.notEqual(start, -1, `${functionName} fixture must exist`);
  const statementEnd = sql.indexOf("-- +goose StatementEnd", start);
  assert.notEqual(
    statementEnd,
    -1,
    `${functionName} fixture must have a Goose statement boundary`,
  );
  const definition = sql.slice(start, statementEnd);
  assert.equal(
    Array.from(definition.matchAll(/CREATE OR REPLACE FUNCTION/g)).length,
    1,
    `${functionName} mutation region must contain exactly one function`,
  );
  const mutated = mutate(definition);
  assert.notEqual(
    mutated,
    definition,
    `${functionName} mutation must alter its function definition`,
  );
  return `${sql.slice(0, start)}${mutated}${sql.slice(statementEnd)}`;
}

function mutateV2029ViewDefinition(sql, viewName, mutate) {
  const marker = `CREATE VIEW ${viewName}`;
  const start = sql.indexOf(marker);
  assert.notEqual(start, -1, `${viewName} fixture must exist`);
  const semicolon = sql.indexOf(";", start + marker.length);
  assert.notEqual(
    semicolon,
    -1,
    `${viewName} fixture must have a statement terminator`,
  );
  const end = semicolon + 1;
  const definition = sql.slice(start, end);
  assert.equal(
    Array.from(definition.matchAll(/CREATE VIEW/g)).length,
    1,
    `${viewName} mutation region must contain exactly one view`,
  );
  const mutated = mutate(definition);
  assert.notEqual(
    mutated,
    definition,
    `${viewName} mutation must alter its view definition`,
  );
  return `${sql.slice(0, start)}${mutated}${sql.slice(end)}`;
}

function mutateV2029QueryDefinition(sql, queryName, mutate) {
  const marker = `-- name: ${queryName} `;
  const start = sql.indexOf(marker);
  assert.notEqual(start, -1, `${queryName} query fixture must exist`);
  const next = sql.indexOf("-- name:", start + marker.length);
  const end = next === -1 ? sql.length : next;
  const definition = sql.slice(start, end);
  const mutated = mutate(definition);
  assert.notEqual(
    mutated,
    definition,
    `${queryName} mutation must alter its query definition`,
  );
  return `${sql.slice(0, start)}${mutated}${sql.slice(end)}`;
}

function mutateV2029ActionSeed(sql, expected, replacement) {
  const seed = v2029ActionSeedFixture();
  assert.ok(seed.includes(expected), "action seed mutation target must exist");
  const mutatedSeed = seed.replace(expected, replacement);
  assert.notEqual(mutatedSeed, seed, "action seed mutation must change SQL");
  assert.ok(sql.includes(seed), "canonical action seed must exist in fixture");
  return sql.replace(seed, mutatedSeed);
}

function replaceV2029SQLFragment(sql, expected, replacement) {
  const escaped = expected
    .trim()
    .split(/\s+/)
    .map((part) => part.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"))
    .join("\\s+");
  const mutated = sql.replace(new RegExp(escaped), replacement);
  assert.notEqual(mutated, sql, "V2-029 SQL mutation target must exist");
  return mutated;
}

function validV2029UploadMigrationFixture() {
  return v2029UploadMigrationSource;
}

function validV2029UploadQueriesFixture() {
  return v2029UploadQueriesSource;
}

function v2029ActionSeedFixture() {
  const marker = "INSERT INTO auth_step_up_action";
  const start = v2029UploadMigrationSource.indexOf(marker);
  assert.notEqual(start, -1, "canonical V2-029 migration must contain its action seed");
  return v2029UploadMigrationSource.slice(start).trim();
}

function validV2024CatalogMigrationFixture() {
  return `
    -- +goose Up
    CREATE TABLE IF NOT EXISTS store (
      tenant_id UUID NOT NULL,
      store_id UUID NOT NULL,
      name TEXT NOT NULL,
      status TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      PRIMARY KEY (tenant_id, store_id),
      CONSTRAINT store_status_check CHECK (status IN ('setup', 'active', 'paused', 'closed'))
    );

    CREATE TABLE IF NOT EXISTS outlet (
      tenant_id UUID NOT NULL,
      store_id UUID NOT NULL,
      outlet_id UUID NOT NULL,
      name TEXT NOT NULL,
      status TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      PRIMARY KEY (tenant_id, store_id, outlet_id),
      CONSTRAINT outlet_status_check CHECK (status IN ('setup', 'active', 'paused', 'closed')),
      CONSTRAINT outlet_store_fkey FOREIGN KEY (tenant_id, store_id) REFERENCES store (tenant_id, store_id)
    );

    CREATE TABLE IF NOT EXISTS category (
      tenant_id UUID NOT NULL,
      store_id UUID NOT NULL,
      outlet_id UUID NOT NULL,
      category_id UUID NOT NULL,
      parent_category_id UUID,
      display_name TEXT NOT NULL,
      sort_order INTEGER NOT NULL DEFAULT 0,
      status TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      PRIMARY KEY (tenant_id, store_id, outlet_id, category_id),
      CONSTRAINT category_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),
      CONSTRAINT category_parent_fkey FOREIGN KEY (tenant_id, store_id, outlet_id, parent_category_id) REFERENCES category (tenant_id, store_id, outlet_id, category_id),
      CONSTRAINT category_status_check CHECK (status IN ('active', 'hidden'))
    );

    CREATE TABLE IF NOT EXISTS product (
      tenant_id UUID NOT NULL,
      store_id UUID NOT NULL,
      outlet_id UUID NOT NULL,
      product_id UUID NOT NULL,
      display_name TEXT NOT NULL,
      brand TEXT,
      pack_size TEXT NOT NULL,
      unit_of_measure TEXT NOT NULL,
      barcode TEXT,
      local_sku TEXT,
      image_upload_id UUID,
      status TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      PRIMARY KEY (tenant_id, store_id, outlet_id, product_id),
      CONSTRAINT product_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),
      CONSTRAINT product_status_check CHECK (status IN ('draft', 'published', 'hidden', 'archived'))
    );

    CREATE TABLE IF NOT EXISTS listing (
      tenant_id UUID NOT NULL,
      store_id UUID NOT NULL,
      outlet_id UUID NOT NULL,
      listing_id UUID NOT NULL,
      product_id UUID NOT NULL,
      category_id UUID NOT NULL,
      mrp_paise INTEGER,
      selling_price_paise INTEGER,
      is_orderable BOOLEAN NOT NULL DEFAULT false,
      status TEXT NOT NULL,
      source_import_run_id UUID NOT NULL,
      version BIGINT NOT NULL DEFAULT 1,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      PRIMARY KEY (tenant_id, store_id, outlet_id, listing_id),
      CONSTRAINT listing_product_fkey FOREIGN KEY (tenant_id, store_id, outlet_id, product_id) REFERENCES product (tenant_id, store_id, outlet_id, product_id),
      CONSTRAINT listing_category_fkey FOREIGN KEY (tenant_id, store_id, outlet_id, category_id) REFERENCES category (tenant_id, store_id, outlet_id, category_id),
      CONSTRAINT listing_status_check CHECK (status IN ('draft', 'published', 'hidden', 'out_of_stock', 'archived')),
      CONSTRAINT listing_mrp_paise_non_negative_check CHECK (mrp_paise IS NULL OR mrp_paise >= 0),
      CONSTRAINT listing_selling_price_paise_non_negative_check CHECK (selling_price_paise IS NULL OR selling_price_paise >= 0),
      CONSTRAINT listing_published_selling_price_required_check CHECK (
        status <> 'published' OR selling_price_paise IS NOT NULL
      ),
      CONSTRAINT listing_selling_price_not_above_mrp_check CHECK (
        mrp_paise IS NULL OR selling_price_paise IS NULL OR selling_price_paise <= mrp_paise
      ),
      CONSTRAINT listing_version_positive_check CHECK (version >= 1)
    );

    CREATE TABLE IF NOT EXISTS stock_snapshot (
      tenant_id UUID NOT NULL,
      store_id UUID NOT NULL,
      outlet_id UUID NOT NULL,
      stock_snapshot_id UUID NOT NULL,
      listing_id UUID NOT NULL,
      quantity_available TEXT NOT NULL,
      stock_state TEXT NOT NULL,
      source_import_run_id UUID NOT NULL,
      freshness_at TIMESTAMPTZ NOT NULL,
      version BIGINT NOT NULL DEFAULT 1,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      PRIMARY KEY (tenant_id, store_id, outlet_id, stock_snapshot_id),
      CONSTRAINT stock_snapshot_listing_fkey FOREIGN KEY (tenant_id, store_id, outlet_id, listing_id) REFERENCES listing (tenant_id, store_id, outlet_id, listing_id),
      CONSTRAINT stock_snapshot_listing_unique UNIQUE (tenant_id, store_id, outlet_id, listing_id),
      CONSTRAINT stock_snapshot_quantity_available_fixed_scale_check CHECK (quantity_available ~ '^(0|[1-9][0-9]*)\\.[0-9]{3}$'),
      CONSTRAINT stock_snapshot_stock_state_check CHECK (stock_state IN ('in_stock', 'low_stock', 'out_of_stock', 'unknown', 'paused')),
      CONSTRAINT stock_snapshot_version_positive_check CHECK (version >= 1)
    );

    CREATE TABLE IF NOT EXISTS catalog_publish_ledger (
      tenant_id UUID NOT NULL,
      store_id UUID NOT NULL,
      outlet_id UUID NOT NULL,
      publish_ledger_id UUID NOT NULL,
      source_import_run_id UUID NOT NULL,
      actor_id TEXT NOT NULL,
      approved_by_actor_id TEXT NOT NULL,
      approved_at TIMESTAMPTZ NOT NULL,
      classification TEXT NOT NULL,
      before_hash TEXT NOT NULL,
      after_hash TEXT NOT NULL,
      category_row_count INTEGER NOT NULL DEFAULT 0,
      product_row_count INTEGER NOT NULL DEFAULT 0,
      listing_row_count INTEGER NOT NULL DEFAULT 0,
      stock_row_count INTEGER NOT NULL DEFAULT 0,
      category_created_count INTEGER NOT NULL DEFAULT 0,
      category_updated_count INTEGER NOT NULL DEFAULT 0,
      product_created_count INTEGER NOT NULL DEFAULT 0,
      product_updated_count INTEGER NOT NULL DEFAULT 0,
      listing_created_count INTEGER NOT NULL DEFAULT 0,
      listing_updated_count INTEGER NOT NULL DEFAULT 0,
      stock_created_count INTEGER NOT NULL DEFAULT 0,
      stock_updated_count INTEGER NOT NULL DEFAULT 0,
      idempotency_key_hash TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      PRIMARY KEY (tenant_id, store_id, outlet_id, publish_ledger_id),
      CONSTRAINT catalog_publish_ledger_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),
      CONSTRAINT catalog_publish_ledger_classification_check CHECK (classification IN ('applied', 'failed', 'repair_required', 'rolled_forward', 'rolled_back')),
      CONSTRAINT catalog_publish_ledger_hash_shape_check CHECK (
        before_hash ~ '^sha256:[0-9a-f]{64}$' AND after_hash ~ '^sha256:[0-9a-f]{64}$'
        AND idempotency_key_hash ~ '^sha256:[0-9a-f]{64}$'
      ),
      CONSTRAINT catalog_publish_ledger_counts_non_negative_check CHECK (
        category_row_count >= 0 AND product_row_count >= 0 AND listing_row_count >= 0 AND stock_row_count >= 0
        AND category_created_count >= 0 AND category_updated_count >= 0
        AND product_created_count >= 0 AND product_updated_count >= 0
        AND listing_created_count >= 0 AND listing_updated_count >= 0
        AND stock_created_count >= 0 AND stock_updated_count >= 0
      ),
      CONSTRAINT catalog_publish_ledger_mutation_counts_match_check CHECK (
        classification <> 'applied'
        OR (
          category_created_count + category_updated_count = category_row_count
          AND product_created_count + product_updated_count = product_row_count
          AND listing_created_count + listing_updated_count = listing_row_count
          AND stock_created_count + stock_updated_count = stock_row_count
        )
      ),
      CONSTRAINT catalog_publish_ledger_actor_separation_check CHECK (btrim(actor_id) <> btrim(approved_by_actor_id)),
      CONSTRAINT catalog_publish_ledger_approval_actor_check CHECK (
        approved_by_actor_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        OR approved_by_actor_id ~ '^(owner|manager|operator|tenant_member|platform_member|human):[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'
      )
    );

    CREATE TABLE IF NOT EXISTS catalog_publish_approval_evidence (
      tenant_id UUID NOT NULL,
      store_id UUID NOT NULL,
      outlet_id UUID NOT NULL,
      source_import_run_id UUID NOT NULL,
      approved_evidence_ref TEXT NOT NULL,
      approved_evidence_hash TEXT NOT NULL,
      approved_rows_hash TEXT NOT NULL,
      approved_by_actor_id TEXT NOT NULL,
      approved_at TIMESTAMPTZ NOT NULL,
      approved_row_count INTEGER NOT NULL,
      state TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      PRIMARY KEY (tenant_id, store_id, outlet_id, source_import_run_id, approved_evidence_ref),
      CONSTRAINT catalog_publish_approval_evidence_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),
      CONSTRAINT catalog_publish_approval_evidence_ref_check CHECK (approved_evidence_ref ~ '^approval:[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'),
      CONSTRAINT catalog_publish_approval_evidence_hash_check CHECK (
        approved_evidence_hash ~ '^sha256:[0-9a-f]{64}$'
        AND approved_rows_hash ~ '^sha256:[0-9a-f]{64}$'
      ),
      CONSTRAINT catalog_publish_approval_evidence_state_check CHECK (state IN ('approved', 'revoked', 'superseded')),
      CONSTRAINT catalog_publish_approval_evidence_count_check CHECK (approved_row_count >= 0),
      CONSTRAINT catalog_publish_approval_evidence_actor_check CHECK (
        approved_by_actor_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        OR approved_by_actor_id ~ '^(owner|manager|operator|tenant_member|platform_member|human):[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'
      )
    );

    CREATE INDEX IF NOT EXISTS category_scope_sort_idx ON category (tenant_id, store_id, outlet_id, status, sort_order, display_name);
    CREATE INDEX IF NOT EXISTS product_barcode_lookup_idx ON product (tenant_id, store_id, outlet_id, barcode) WHERE barcode IS NOT NULL;
    CREATE INDEX IF NOT EXISTS product_local_sku_lookup_idx ON product (tenant_id, store_id, outlet_id, local_sku) WHERE local_sku IS NOT NULL;
    CREATE INDEX IF NOT EXISTS product_barcode_duplicate_review_idx ON product (tenant_id, store_id, outlet_id, barcode, product_id) WHERE barcode IS NOT NULL;
    CREATE INDEX IF NOT EXISTS product_local_sku_duplicate_review_idx ON product (tenant_id, store_id, outlet_id, local_sku, product_id) WHERE local_sku IS NOT NULL;
    CREATE INDEX IF NOT EXISTS listing_published_category_idx ON listing (tenant_id, store_id, outlet_id, category_id, version) WHERE status = 'published';
    CREATE INDEX IF NOT EXISTS listing_source_import_run_idx ON listing (tenant_id, store_id, outlet_id, source_import_run_id) WHERE source_import_run_id IS NOT NULL;
    CREATE INDEX IF NOT EXISTS stock_snapshot_listing_idx ON stock_snapshot (tenant_id, store_id, outlet_id, listing_id);
    CREATE INDEX IF NOT EXISTS stock_snapshot_source_import_run_idx ON stock_snapshot (tenant_id, store_id, outlet_id, source_import_run_id) WHERE source_import_run_id IS NOT NULL;
    CREATE INDEX IF NOT EXISTS catalog_publish_ledger_source_import_run_idx ON catalog_publish_ledger (tenant_id, store_id, outlet_id, source_import_run_id, created_at DESC);
    CREATE INDEX IF NOT EXISTS catalog_publish_approval_evidence_source_import_run_idx ON catalog_publish_approval_evidence (tenant_id, store_id, outlet_id, source_import_run_id, state, created_at DESC);

    ALTER TABLE store ENABLE ROW LEVEL SECURITY;
    ALTER TABLE store FORCE ROW LEVEL SECURITY;
    ALTER TABLE outlet ENABLE ROW LEVEL SECURITY;
    ALTER TABLE outlet FORCE ROW LEVEL SECURITY;
    ALTER TABLE category ENABLE ROW LEVEL SECURITY;
    ALTER TABLE category FORCE ROW LEVEL SECURITY;
    ALTER TABLE product ENABLE ROW LEVEL SECURITY;
    ALTER TABLE product FORCE ROW LEVEL SECURITY;
    ALTER TABLE listing ENABLE ROW LEVEL SECURITY;
    ALTER TABLE listing FORCE ROW LEVEL SECURITY;
    ALTER TABLE stock_snapshot ENABLE ROW LEVEL SECURITY;
    ALTER TABLE stock_snapshot FORCE ROW LEVEL SECURITY;
    ALTER TABLE catalog_publish_ledger ENABLE ROW LEVEL SECURITY;
    ALTER TABLE catalog_publish_ledger FORCE ROW LEVEL SECURITY;
    ALTER TABLE catalog_publish_approval_evidence ENABLE ROW LEVEL SECURITY;
    ALTER TABLE catalog_publish_approval_evidence FORCE ROW LEVEL SECURITY;

    CREATE POLICY store_tenant_isolation ON store
      FOR ALL
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
    CREATE POLICY outlet_tenant_isolation ON outlet
      FOR ALL
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
    CREATE POLICY category_tenant_isolation ON category
      FOR ALL
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
    CREATE POLICY product_tenant_isolation ON product
      FOR ALL
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
    CREATE POLICY listing_tenant_isolation ON listing
      FOR ALL
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
    CREATE POLICY stock_snapshot_tenant_isolation ON stock_snapshot
      FOR ALL
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
    CREATE POLICY catalog_publish_ledger_tenant_isolation ON catalog_publish_ledger
      FOR ALL
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
    CREATE POLICY catalog_publish_approval_evidence_tenant_isolation ON catalog_publish_approval_evidence
      FOR ALL
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
  `;
}

function validV2032GuardrailEventMigrationFixture() {
  return `
    -- +goose Up
    CREATE OR REPLACE FUNCTION source_truth_guardrail_safe_ref_is_safe(value TEXT)
    RETURNS BOOLEAN
    LANGUAGE sql
    IMMUTABLE
    AS $$
      SELECT value IS NOT NULL
        AND length(value) BETWEEN 3 AND 160
        AND value ~ '^[a-z_]+:[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$'
        AND value !~ '[[:space:]]'
        AND value !~* '^[a-z][a-z0-9+.-]*://'
        AND value !~* '[?&](x-amz-|signature=|expires=|token=|x-goog-)'
        AND value !~* '^[[:space:]]*[\\\\{\\\\[]'
        AND value !~* '[A-Z0-9._%+-]+@[A-Z0-9.-]+\\\\.[A-Z]{2,}'
        AND regexp_replace(split_part(value, ':', 2), '[^0-9]', '', 'g') !~ '(91|0)?[6-9][0-9]{9}'
        AND split_part(value, ':', 1) IN ('upload', 'parse_run', 'mapping_run', 'import_run', 'listing', 'order', 'flag')
        AND (
          (
            split_part(value, ':', 1) = 'flag'
            AND value ~ '^flag:source_truth\\\\.[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$'
            AND (
              lower(regexp_replace(substring(value from '^flag:source_truth\\\\.(.*)$'), '[.-]', '_', 'g')) IN (
                'auth_bypass', 'bypass_auth', 'disable_auth', 'auth_disabled',
                'rls_bypass', 'bypass_rls', 'disable_rls', 'rls_disabled',
                'audit_bypass', 'bypass_audit', 'disable_audit', 'audit_disabled',
                'idempotency_bypass', 'bypass_idempotency', 'disable_idempotency', 'idempotency_disabled',
                'tenant_bypass', 'disable_tenant', 'outlet_bypass', 'disable_outlet', 'tenant_outlet_bypass',
                'skip_scan_clean', 'disable_scan_clean', 'skip_validation', 'skip_approval',
                'disable_validation', 'disable_approval', 'live_pos_authority', 'pos_authority',
                'checkout_pos_authority', 'ai_publish_authority', 'ai_direct_publish',
                'pos_writeback', 'direct_erp_access', 'erp_direct_access'
              )
              OR substring(value from '^flag:source_truth\\\\.(.*)$') !~* '(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key)'
            )
          )
          OR (
            split_part(value, ':', 1) <> 'flag'
            AND value !~ '\\\\.'
            AND split_part(value, ':', 2) !~* '(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key)'
          )
        )
    $$;

    ${v2032SupportCaseScopeTableFixture()}

    CREATE TABLE source_truth_guardrail_event (
      event_id UUID PRIMARY KEY,
      tenant_id UUID NOT NULL,
      store_id UUID NOT NULL,
      outlet_id UUID NOT NULL,
      source_spec TEXT NOT NULL,
      guardrail_code TEXT NOT NULL,
      result TEXT NOT NULL,
      safe_ref TEXT NOT NULL,
      audit_event_id UUID REFERENCES api_audit_log(id),
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      CONSTRAINT source_truth_guardrail_event_source_spec_check CHECK (source_spec IN ('V2-029', 'V2-033', 'V2-035', 'V2-025', 'V2-024')),
      CONSTRAINT source_truth_guardrail_event_guardrail_code_check CHECK (guardrail_code IN (
        'guardrail.source_file_not_checkout_authority',
        'guardrail.staged_row_not_checkout_authority',
        'guardrail.ai_not_publish_authority',
        'guardrail.approval_required_before_apply',
        'guardrail.published_catalog_required_for_checkout',
        'guardrail.pending_import_invisible_to_customer',
        'guardrail.phase2_pos_not_phase1_blocker',
        'guardrail.domain_guard_cannot_weaken_security'
      )),
      CONSTRAINT source_truth_guardrail_event_result_check CHECK (result IN ('passed', 'blocked', 'warned')),
      CONSTRAINT source_truth_guardrail_event_tenant_store_match_check CHECK (tenant_id = store_id),
      CONSTRAINT source_truth_guardrail_event_safe_ref_check CHECK (source_truth_guardrail_safe_ref_is_safe(safe_ref)),
      CONSTRAINT source_truth_guardrail_event_blocked_audit_required_check CHECK (
        result <> 'blocked'
        OR guardrail_code = 'guardrail.phase2_pos_not_phase1_blocker'
        OR audit_event_id IS NOT NULL
      )
    );
    CREATE INDEX source_truth_guardrail_event_scope_created_idx ON source_truth_guardrail_event (tenant_id, store_id, outlet_id, created_at DESC);
    CREATE INDEX source_truth_guardrail_event_code_result_created_idx ON source_truth_guardrail_event (guardrail_code, result, created_at DESC);
    CREATE INDEX source_truth_guardrail_event_safe_ref_created_idx ON source_truth_guardrail_event (safe_ref, created_at DESC);
    ALTER TABLE source_truth_guardrail_event ENABLE ROW LEVEL SECURITY;
    ALTER TABLE source_truth_guardrail_event FORCE ROW LEVEL SECURITY;
    CREATE POLICY source_truth_guardrail_event_tenant_read_write ON source_truth_guardrail_event
      FOR ALL
      USING (
        tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
        AND tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
      )
      WITH CHECK (
        tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
        AND tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
      );
    CREATE POLICY source_truth_guardrail_event_platform_support_select ON source_truth_guardrail_event
      FOR SELECT
      USING (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        AND current_setting('app.platform_action', true) = 'source_truth.guardrail_event.support_read'
        AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        AND current_setting('app.support_case_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        ${v2032SupportCaseScopeBindingFixture()}
      );
    -- +goose StatementBegin
    CREATE OR REPLACE FUNCTION prevent_source_truth_guardrail_event_mutation()
    RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
      RAISE EXCEPTION 'source_truth_guardrail_event rows are append-only'
        USING ERRCODE = '23514', CONSTRAINT = 'source_truth_guardrail_event_append_only';
    END;
    $$;
    -- +goose StatementEnd
    CREATE TRIGGER source_truth_guardrail_event_append_only
      BEFORE UPDATE OR DELETE ON source_truth_guardrail_event
      FOR EACH ROW
      EXECUTE FUNCTION prevent_source_truth_guardrail_event_mutation();
  `;
}

function v2032SupportCaseScopeBindingFixture() {
  return `AND current_setting('app.support_case_store_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        AND current_setting('app.support_case_outlet_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        AND current_setting('app.support_case_store_id', true) = store_id::text
        AND current_setting('app.support_case_outlet_id', true) = outlet_id::text
        AND source_truth_guardrail_support_case_authorizes_target(
          current_setting('app.support_case_id', true)::uuid,
          store_id,
          outlet_id,
          now()
        )
        ${v2032SupportCaseScopeExistsBindingFixture()}`;
}

function v2032SupportCaseScopeExistsBindingFixture() {
  return `AND EXISTS (
          SELECT 1
          FROM source_truth_guardrail_support_case_scope scope
          WHERE scope.support_case_id = current_setting('app.support_case_id', true)::uuid
            AND scope.store_id = source_truth_guardrail_event.store_id
            AND scope.outlet_id = source_truth_guardrail_event.outlet_id
            AND scope.status = 'active'
            AND scope.expires_at > now()
        )`;
}

function v2032SupportCaseScopeTableFixture() {
  return `CREATE TABLE source_truth_guardrail_support_case_scope (
      support_case_id UUID NOT NULL REFERENCES auth_support_recovery_case(case_id),
      store_id UUID NOT NULL,
      outlet_id UUID NOT NULL,
      status TEXT NOT NULL,
      expires_at TIMESTAMPTZ NOT NULL,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      PRIMARY KEY (support_case_id, store_id, outlet_id),
      CONSTRAINT source_truth_guardrail_support_case_scope_status_check CHECK (status IN ('active', 'revoked', 'expired')),
      CONSTRAINT source_truth_guardrail_support_case_scope_expires_after_created_check CHECK (expires_at > created_at)
    );
    CREATE INDEX source_truth_guardrail_support_case_scope_active_idx
      ON source_truth_guardrail_support_case_scope (support_case_id, store_id, outlet_id, expires_at)
      WHERE status = 'active';
    ALTER TABLE source_truth_guardrail_support_case_scope ENABLE ROW LEVEL SECURITY;
    ALTER TABLE source_truth_guardrail_support_case_scope FORCE ROW LEVEL SECURITY;
    CREATE OR REPLACE FUNCTION source_truth_guardrail_support_case_authorizes_target(
      support_case_id_arg UUID,
      store_id_arg UUID,
      outlet_id_arg UUID,
      now_at TIMESTAMPTZ
    )
    RETURNS BOOLEAN
    LANGUAGE sql
    STABLE
    AS $$
      SELECT auth_two_person_approval_scope_visible(NULL, support_case_id_arg)
        AND EXISTS (
          SELECT 1
          FROM auth_support_recovery_case support_case
          WHERE support_case.case_id = support_case_id_arg
            AND support_case.status IN ('approved', 'executed')
            AND support_case.expires_at > now_at
            AND (
              'source_truth_guardrail_scope:' || store_id_arg::text || ':' || outlet_id_arg::text
            ) = ANY(support_case.evidence_refs)
        )
    $$;
    CREATE POLICY source_truth_guardrail_support_case_scope_platform_select ON source_truth_guardrail_support_case_scope
      FOR SELECT
      USING (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        AND current_setting('app.platform_action', true) = 'source_truth.guardrail_event.support_read'
        AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        AND current_setting('app.support_case_id', true) = support_case_id::text
        AND current_setting('app.support_case_store_id', true) = store_id::text
        AND current_setting('app.support_case_outlet_id', true) = outlet_id::text
        AND auth_two_person_approval_scope_visible(NULL, support_case_id)
        AND status = 'active'
        AND expires_at > now()
      );
    CREATE POLICY source_truth_guardrail_support_case_scope_platform_insert ON source_truth_guardrail_support_case_scope
      FOR INSERT
      WITH CHECK (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        ${v2032SupportCaseScopeInsertPolicyBindingFixture()}
      );`;
}

function v2032SupportCaseScopeInsertPolicyBindingFixture() {
  return `AND current_setting('app.platform_action', true) = 'source_truth.guardrail_event.support_case_scope.write'
        AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        AND auth_two_person_approval_scope_visible(NULL, support_case_id)
        ${v2032SupportCaseScopeInsertBindingFixture()}`;
}

function v2032SupportCaseScopeInsertBindingFixture() {
  return `AND current_setting('app.support_case_id', true) = support_case_id::text
        AND current_setting('app.support_case_store_id', true) = store_id::text
        AND current_setting('app.support_case_outlet_id', true) = outlet_id::text`;
}

function validV2004AuditRepairMigrationFixture() {
  return `
    CREATE OR REPLACE FUNCTION prevent_api_audit_log_mutation()
    RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
      RAISE EXCEPTION 'api_audit_log rows are append-only'
        USING ERRCODE = '23514', CONSTRAINT = 'api_audit_log_append_only';
    END;
    $$;

    DROP TRIGGER IF EXISTS api_audit_log_append_only ON api_audit_log;
    CREATE TRIGGER api_audit_log_append_only
      BEFORE UPDATE OR DELETE ON api_audit_log
      FOR EACH ROW
      EXECUTE FUNCTION prevent_api_audit_log_mutation();
  `;
}

function validV2004IdempotencyKeyRepairMigrationFixture() {
  return `
    ALTER TABLE idempotency_record DROP CONSTRAINT IF EXISTS idempotency_record_key_shape_check;
    ALTER TABLE idempotency_record ADD CONSTRAINT idempotency_record_key_shape_check CHECK (key ~ '^[!-~]{8,128}$') NOT VALID;
    ALTER TABLE idempotency_record VALIDATE CONSTRAINT idempotency_record_key_shape_check;
  `;
}

function validV2004PlatformAuditRepairMigrationFixture() {
  return `
    CREATE POLICY api_audit_log_platform_provider_security_select ON api_audit_log
      FOR SELECT
      USING (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        AND tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
        AND current_setting('app.platform_action', true) = 'webhook.provider_security.audit'
        AND current_setting('app.actor_id', true) = 'service:webhook-security-auditor'
        AND actor_id = 'service:webhook-security-auditor'
        AND capability = 'provider.webhook.security.audit'
        AND action IN (
          'webhook.signature_invalid',
          'webhook.tenant_authority_prohibited',
          'webhook.duplicate_conflict'
        )
        AND decision = 'deny'
        AND target_type = 'provider_webhook'
        AND retention_class = 'security'
      );
    CREATE POLICY api_audit_log_platform_provider_security_insert ON api_audit_log
      FOR INSERT
      WITH CHECK (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        AND tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
        AND current_setting('app.platform_action', true) = 'webhook.provider_security.audit'
        AND current_setting('app.actor_id', true) = 'service:webhook-security-auditor'
        AND actor_id = 'service:webhook-security-auditor'
        AND capability = 'provider.webhook.security.audit'
        AND action IN (
          'webhook.signature_invalid',
          'webhook.tenant_authority_prohibited',
          'webhook.duplicate_conflict'
        )
        AND decision = 'deny'
        AND target_type = 'provider_webhook'
        AND retention_class = 'security'
      );
  `;
}

function validV2004WebhookReceiptRepairMigrationFixture() {
  return `
    -- +goose Up
    DO $$
    BEGIN
      IF EXISTS (
        SELECT 1 FROM api_webhook_receipt
        WHERE state IN ('tenant_resolved', 'dispatched', 'processed')
          AND (resolved_tenant_id IS NULL OR signature_status <> 'verified' OR error_code IS NOT NULL)
      ) THEN
        RAISE EXCEPTION 'api_webhook_receipt resolved state invariant violation';
      END IF;

      IF EXISTS (
        SELECT 1 FROM api_webhook_receipt
        WHERE state = 'tenant_unresolved'
          AND (error_code IS DISTINCT FROM 'webhook.tenant_unresolved' OR resolved_tenant_id IS NOT NULL OR signature_status <> 'verified')
      ) THEN
        RAISE EXCEPTION 'api_webhook_receipt unresolved state invariant violation';
      END IF;

      ALTER TABLE api_webhook_receipt
        ADD CONSTRAINT api_webhook_receipt_resolved_state_requires_tenant_chk
        CHECK (
          state NOT IN ('tenant_resolved', 'dispatched', 'processed')
          OR (resolved_tenant_id IS NOT NULL AND signature_status = 'verified' AND error_code IS NULL)
        ) NOT VALID;

      ALTER TABLE api_webhook_receipt
        ADD CONSTRAINT api_webhook_receipt_unresolved_state_requires_error_chk
        CHECK (
          state <> 'tenant_unresolved'
          OR (error_code = 'webhook.tenant_unresolved' AND resolved_tenant_id IS NULL AND signature_status = 'verified')
        ) NOT VALID;
    END $$;

    ALTER TABLE api_webhook_receipt VALIDATE CONSTRAINT api_webhook_receipt_resolved_state_requires_tenant_chk;
    ALTER TABLE api_webhook_receipt VALIDATE CONSTRAINT api_webhook_receipt_unresolved_state_requires_error_chk;

    -- +goose Down
    DO $$
    BEGIN
      RAISE NOTICE 'V2-004 webhook receipt repair rollback is intentionally non-destructive; evidence and controls are preserved.';
    END $$;
  `;
}

function webhookReceiptPolicyFixture() {
  return `
    ALTER TABLE api_webhook_receipt ENABLE ROW LEVEL SECURITY;
    ALTER TABLE api_webhook_receipt FORCE ROW LEVEL SECURITY;

    CREATE POLICY api_webhook_receipt_tenant_resolved_access ON api_webhook_receipt
      FOR SELECT
      USING (
        resolved_tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
      );
    CREATE POLICY api_webhook_receipt_platform_select ON api_webhook_receipt
      FOR SELECT
      USING (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        AND (
          (
            current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
            AND current_setting('app.platform_action', true) IN (
              'webhook.receipt.insert',
              'webhook.receipt.update_state.lookup',
              'webhook.receipt.update_state',
              'webhook.receipt.resolve_tenant',
              'webhook.receipt.replay'
            )
          )
          OR (
            current_setting('app.actor_id', true) = 'service:storefront-api-base-jobs'
            AND current_setting('app.platform_action', true) = 'api.webhook_dead_letter_alert.select'
          )
        )
      );
    CREATE POLICY api_webhook_receipt_platform_insert ON api_webhook_receipt
      FOR INSERT
      WITH CHECK (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
        AND current_setting('app.platform_action', true) = 'webhook.receipt.insert'
      );
    CREATE POLICY api_webhook_receipt_platform_update ON api_webhook_receipt
      FOR UPDATE
      USING (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
        AND current_setting('app.platform_action', true) IN (
          'webhook.receipt.update_state',
          'webhook.receipt.resolve_tenant',
          'webhook.receipt.replay'
        )
      )
      WITH CHECK (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
        AND current_setting('app.platform_action', true) IN (
          'webhook.receipt.update_state',
          'webhook.receipt.resolve_tenant',
          'webhook.receipt.replay'
        )
      );
  `;
}

function validV2026RateLimitConfigFixture() {
  return {
    schema_version: "api_rate_limit_policy.v1",
    policies: [
      v2026RateLimitPolicy(
        "auth.otp_send.phone_purpose.10m.v1",
        "/v1/auth/otp/send",
        "POST",
        "phone_hmac:purpose",
        3,
        600,
        "redis_postgres_audit_counter",
        "postgres_fallback",
        "auth.rate_limited",
        3600,
        500,
      ),
      v2026RateLimitPolicy(
        "auth.otp_send.phone_purpose.24h.v1",
        "/v1/auth/otp/send",
        "POST",
        "phone_hmac:purpose",
        10,
        86400,
        "redis_postgres_audit_counter",
        "postgres_fallback",
        "auth.rate_limited",
        86400,
        500,
      ),
      v2026RateLimitPolicy(
        "auth.otp_send.ip_network_purpose.10m.v1",
        "/v1/auth/otp/send",
        "POST",
        "ip_network_hash:purpose",
        20,
        600,
        "redis",
        "fail_closed",
        "auth.rate_limited",
        3600,
        500,
      ),
      v2026RateLimitPolicy(
        "auth.otp_send.device_purpose.10m.v1",
        "/v1/auth/otp/send",
        "POST",
        "device_binding_or_client_fingerprint:purpose",
        5,
        600,
        "redis",
        "fail_closed",
        "auth.rate_limited",
        3600,
        500,
      ),
      v2026RateLimitPolicy(
        "auth.proof_resend.decision.30s.v1",
        "/v1/auth/otp/resend",
        "POST",
        "proof_send_decision_id",
        1,
        30,
        "redis_send_decision_row",
        "postgres_fallback",
        "auth.rate_limited",
        3600,
        0,
      ),
      v2026RateLimitPolicy(
        "auth.proof_verify_handoff.flow_ttl.v1",
        "/v1/auth/otp/verify",
        "POST",
        "kratos_flow_ref_hash",
        5,
        0,
        "kratos_flow_state_zapna_audit_counter",
        "fail_closed",
        "auth.otp_max_attempts",
        3600,
        0,
        "proof_flow_ttl",
      ),
      v2026RateLimitPolicy(
        "auth.proof_verify_handoff.phone_purpose.10m.v1",
        "/v1/auth/otp/verify",
        "POST",
        "phone_hmac:purpose",
        10,
        600,
        "redis_postgres_audit_counter",
        "postgres_fallback",
        "auth.rate_limited",
        3600,
        0,
      ),
      v2026RateLimitPolicy(
        "auth.identity_adapter_context.session.60s.v1",
        "/v1/auth/session/context",
        "POST",
        "kratos_session_id_hash",
        60,
        60,
        "redis_postgres_audit_counter",
        "postgres_fallback",
        "auth.rate_limited",
        3600,
        200,
      ),
      v2026RateLimitPolicy(
        "auth.step_up_challenge.actor_action.10m.v1",
        "/v1/auth/step-up/challenges",
        "POST",
        "actor_id:action_key",
        3,
        600,
        "redis_postgres_audit_counter",
        "postgres_fallback",
        "auth.rate_limited",
        3600,
        100,
      ),
      v2026RateLimitPolicy(
        "auth.step_up_challenge.target_action.30m.v1",
        "/v1/auth/step-up/challenges",
        "POST",
        "target_hash:action_key",
        5,
        1800,
        "redis_postgres_audit_counter",
        "postgres_fallback",
        "auth.rate_limited",
        3600,
        100,
      ),
      v2026RateLimitPolicy(
        "auth.step_up_proof_verify.challenge_ttl.v1",
        "/v1/auth/step-up/challenges/{challenge_id}/verify",
        "POST",
        "challenge_id",
        5,
        0,
        "challenge_row",
        "postgres_fallback",
        "auth.step_up_proof_invalid",
        3600,
        0,
        "challenge_ttl",
      ),
      v2026RateLimitPolicy(
        "auth.step_up_token_consume_denial.actor_action_target.5m.v1",
        "/v1/auth/step-up/tokens/consume-denial",
        "POST",
        "actor_id:action_key:target_hash",
        10,
        300,
        "redis",
        "fail_closed",
        "auth.rate_limited",
        3600,
        0,
      ),
      v2026RateLimitPolicy(
        "auth.support_recovery_risk_unlock.case.24h.v1",
        "/v1/admin/auth-support-recovery/{case_id}/risk-unlock",
        "POST",
        "case_id",
        3,
        86400,
        "postgres_case_row",
        "postgres_fallback",
        "auth.rate_limited",
        3600,
        0,
      ),
    ],
  };
}

function v2026RateLimitPolicy(
  policyKey,
  routePattern,
  method,
  bucketKeyTemplate,
  limit,
  windowSeconds,
  counterSource,
  redisUnavailable,
  problemCode,
  retryAfterCapSeconds,
  stagingDrillPerMinute,
  windowSource = "",
) {
  return {
    policy_key: policyKey,
    policy_version: 1,
    route_pattern: routePattern,
    method,
    bucket_key_template: bucketKeyTemplate,
    limit,
    window_seconds: windowSeconds,
    burst: limit,
    scope: "v2_026_auth_rate_limit",
    owner: "Security",
    production: true,
    counter_source: counterSource,
    redis_unavailable: redisUnavailable,
    problem_code: problemCode,
    retry_after_cap_seconds: retryAfterCapSeconds,
    staging_drill_per_minute: stagingDrillPerMinute,
    window_source: windowSource,
  };
}

function validV2026RateLimitCounterFixture() {
  return `
    CREATE TABLE auth_rate_limit_counter (
      bucket_id TEXT NOT NULL,
      bucket_key_hash BYTEA NOT NULL,
      window_start TIMESTAMPTZ NOT NULL,
      window_seconds INTEGER NOT NULL,
      count INTEGER NOT NULL,
      reset_at TIMESTAMPTZ NOT NULL,
      created_at TIMESTAMPTZ NOT NULL,
      updated_at TIMESTAMPTZ NOT NULL,
      PRIMARY KEY (bucket_id, bucket_key_hash, window_start),
      CONSTRAINT auth_rate_limit_counter_bucket_check CHECK (bucket_id IN (
        'auth.otp_send.phone_purpose.10m.v1',
        'auth.otp_send.phone_purpose.24h.v1',
        'auth.otp_send.ip_network_purpose.10m.v1',
        'auth.otp_send.device_purpose.10m.v1',
        'auth.proof_resend.decision.30s.v1',
        'auth.proof_verify_handoff.flow_ttl.v1',
        'auth.proof_verify_handoff.phone_purpose.10m.v1',
        'auth.identity_adapter_context.session.60s.v1',
        'auth.step_up_challenge.actor_action.10m.v1',
        'auth.step_up_challenge.target_action.30m.v1',
        'auth.step_up_proof_verify.challenge_ttl.v1',
        'auth.step_up_token_consume_denial.actor_action_target.5m.v1',
        'auth.support_recovery_risk_unlock.case.24h.v1'
      )),
      CONSTRAINT auth_rate_limit_counter_key_hash_len_check CHECK (octet_length(bucket_key_hash) = 32),
      CONSTRAINT auth_rate_limit_counter_key_hash_nonzero_check CHECK (bucket_key_hash <> decode(repeat('00', 32), 'hex')),
      CONSTRAINT auth_rate_limit_counter_window_seconds_check CHECK (window_seconds > 0),
      CONSTRAINT auth_rate_limit_counter_count_check CHECK (count >= 1),
      CONSTRAINT auth_rate_limit_counter_reset_check CHECK (reset_at = window_start + (window_seconds * interval '1 second'))
    );
    CREATE INDEX auth_rate_limit_counter_reset_idx ON auth_rate_limit_counter (reset_at);
  `;
}

function validV2026MigrationFixture() {
  return `
    CREATE TABLE auth_actor_identity (
      actor_id UUID PRIMARY KEY,
      kratos_identity_id_hash BYTEA NOT NULL,
      actor_type TEXT NOT NULL,
      status TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL,
      updated_at TIMESTAMPTZ NOT NULL,
      CONSTRAINT auth_actor_identity_kratos_identity_hash_len_check CHECK (octet_length(kratos_identity_id_hash) = 32),
      CONSTRAINT auth_actor_identity_kratos_identity_hash_nonzero_check CHECK (kratos_identity_id_hash <> decode(repeat('00', 32), 'hex')),
      CONSTRAINT auth_actor_identity_actor_type_check CHECK (actor_type IN ('customer', 'tenant_member', 'platform_member', 'service')),
      CONSTRAINT auth_actor_identity_status_check CHECK (status IN ('active', 'disabled', 'risk_locked', 'pending_review'))
    );
    CREATE UNIQUE INDEX auth_actor_identity_kratos_identity_hash_idx ON auth_actor_identity (kratos_identity_id_hash);

    CREATE TABLE auth_actor_capability (
      actor_id UUID NOT NULL REFERENCES auth_actor_identity(actor_id),
      tenant_id UUID NULL,
      capability TEXT NOT NULL,
      source TEXT NOT NULL,
      status TEXT NOT NULL,
      case_id UUID NULL,
      granted_at TIMESTAMPTZ NOT NULL,
      expires_at TIMESTAMPTZ NULL,
      revoked_at TIMESTAMPTZ NULL,
      CONSTRAINT auth_actor_capability_source_check CHECK (source IN ('tenant_membership', 'platform_membership', 'support_case', 'system_seed')),
      CONSTRAINT auth_actor_capability_status_check CHECK (status IN ('active', 'revoked', 'expired')),
      CONSTRAINT auth_actor_capability_case_source_check CHECK (case_id IS NULL OR source = 'support_case')
    );
    ALTER TABLE auth_actor_capability ADD CONSTRAINT auth_actor_capability_source_scope_check CHECK (
      (source = 'tenant_membership' AND tenant_id IS NOT NULL AND case_id IS NULL)
      OR (source = 'platform_membership' AND tenant_id IS NULL AND case_id IS NULL)
      OR (source = 'support_case' AND tenant_id IS NULL AND case_id IS NOT NULL)
      OR (source = 'system_seed' AND tenant_id IS NULL AND case_id IS NULL)
    );
    CREATE UNIQUE INDEX auth_actor_capability_active_grant_idx ON auth_actor_capability (actor_id, COALESCE(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid), capability, COALESCE(case_id, '00000000-0000-0000-0000-000000000000'::uuid)) WHERE status = 'active';
    ALTER TABLE auth_actor_capability ENABLE ROW LEVEL SECURITY;
    ALTER TABLE auth_actor_capability FORCE ROW LEVEL SECURITY;
    CREATE POLICY auth_actor_capability_tenant_isolation ON auth_actor_capability
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR (tenant_id IS NULL AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid))
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR (tenant_id IS NULL AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid));

    CREATE TABLE auth_device_binding (
      id UUID PRIMARY KEY,
      actor_id UUID NOT NULL REFERENCES auth_actor_identity(actor_id),
      client_surface TEXT NOT NULL,
      binding_secret_hash BYTEA NULL,
      public_key_thumbprint TEXT NULL,
      attestation_status TEXT NOT NULL,
      app_version TEXT NOT NULL,
      runtime_version TEXT NOT NULL,
      status TEXT NOT NULL,
      last_seen_ip_hash BYTEA NULL,
      last_seen_at TIMESTAMPTZ NULL,
      CONSTRAINT auth_device_binding_client_surface_check CHECK (client_surface IN ('customer_app', 'customer_web', 'operator_web', 'admin_web', 'picker_app', 'rider_app')),
      CONSTRAINT auth_device_binding_attestation_status_check CHECK (attestation_status IN ('verified', 'failed', 'unsupported', 'expired')),
      CONSTRAINT auth_device_binding_status_check CHECK (status IN ('active', 'rotated', 'lost', 'revoked', 'risk_locked')),
      CONSTRAINT auth_device_binding_secret_hash_len_check CHECK (binding_secret_hash IS NULL OR octet_length(binding_secret_hash) = 32),
      CONSTRAINT auth_device_binding_last_seen_ip_hash_len_check CHECK (last_seen_ip_hash IS NULL OR octet_length(last_seen_ip_hash) = 32)
    );
    CREATE INDEX auth_device_binding_actor_status_seen_idx ON auth_device_binding (actor_id, status, last_seen_at DESC);
    ALTER TABLE auth_device_binding ENABLE ROW LEVEL SECURITY;
    ALTER TABLE auth_device_binding FORCE ROW LEVEL SECURITY;
    CREATE POLICY auth_device_binding_tenant_isolation ON auth_device_binding
      USING (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        OR EXISTS (
          SELECT 1
          FROM auth_actor_capability capability
          WHERE capability.actor_id = auth_device_binding.actor_id
            AND capability.tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
            AND capability.case_id IS NULL
            AND capability.status = 'active'
        )
      )
      WITH CHECK (
        NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
        OR EXISTS (
          SELECT 1
          FROM auth_actor_capability capability
          WHERE capability.actor_id = auth_device_binding.actor_id
            AND capability.tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
            AND capability.case_id IS NULL
            AND capability.status = 'active'
        )
      );
    CREATE OR REPLACE FUNCTION prevent_auth_device_binding_reactivation()
    RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
      IF OLD.status <> 'active' AND NEW.status = 'active' THEN
        RAISE EXCEPTION 'auth_device_binding_reactivation_denied';
      END IF;
      RETURN NEW;
    END;
    $$;
    CREATE TRIGGER auth_device_binding_prevent_reactivation
      BEFORE UPDATE OF status ON auth_device_binding
      FOR EACH ROW
      EXECUTE FUNCTION prevent_auth_device_binding_reactivation();
    CREATE OR REPLACE VIEW auth_device_binding_tenant_access
    WITH (security_barrier = true)
    AS
    SELECT device.id, capability.tenant_id, device.actor_id
    FROM auth_device_binding device
    JOIN auth_actor_capability capability ON capability.actor_id = device.actor_id
    WHERE capability.tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid;

    CREATE TABLE auth_step_up_resource_authority (
      target_type TEXT NOT NULL,
      target_id TEXT NOT NULL,
      tenant_id UUID NULL,
      owner_actor_id UUID NULL,
      status TEXT NOT NULL,
      soft_deleted_at TIMESTAMPTZ NULL,
      created_at TIMESTAMPTZ NOT NULL,
      updated_at TIMESTAMPTZ NOT NULL,
      PRIMARY KEY (target_type, target_id),
      CONSTRAINT auth_step_up_resource_authority_target_type_check CHECK (length(target_type) BETWEEN 2 AND 80),
      CONSTRAINT auth_step_up_resource_authority_target_id_check CHECK (length(target_id) BETWEEN 2 AND 160),
      CONSTRAINT auth_step_up_resource_authority_status_check CHECK (status IN ('active', 'soft_deleted')),
      CONSTRAINT auth_step_up_resource_authority_scope_check CHECK (tenant_id IS NOT NULL OR owner_actor_id IS NOT NULL),
      CONSTRAINT auth_step_up_resource_authority_soft_delete_check CHECK ((status = 'soft_deleted') = (soft_deleted_at IS NOT NULL))
    );
    CREATE INDEX auth_step_up_resource_authority_tenant_idx ON auth_step_up_resource_authority (tenant_id, target_type, target_id) WHERE tenant_id IS NOT NULL;
    CREATE INDEX auth_step_up_resource_authority_owner_idx ON auth_step_up_resource_authority (owner_actor_id, target_type, target_id) WHERE owner_actor_id IS NOT NULL;
    ALTER TABLE auth_step_up_resource_authority ENABLE ROW LEVEL SECURITY;
    ALTER TABLE auth_step_up_resource_authority FORCE ROW LEVEL SECURITY;
    CREATE POLICY auth_step_up_resource_authority_tenant_isolation ON auth_step_up_resource_authority
      USING (NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
      WITH CHECK (NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid OR tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

    CREATE TABLE auth_security_event (
      event_id UUID PRIMARY KEY,
      schema_version TEXT NOT NULL,
      event_name TEXT NOT NULL,
      tenant_id UUID NULL,
      actor_id UUID NULL,
      session_id TEXT NULL,
      device_binding_id UUID NULL,
      phone_hmac BYTEA NULL,
      ip_hash BYTEA NULL,
      action_key TEXT NULL,
      target_hash TEXT NULL,
      case_id UUID NULL,
      request_id UUID NOT NULL,
      idempotency_record_ref_hash BYTEA NULL,
      result TEXT NOT NULL,
      reason_code TEXT NOT NULL,
      risk_level TEXT NOT NULL,
      safe_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
      created_at TIMESTAMPTZ NOT NULL,
      CONSTRAINT auth_security_event_schema_version_check CHECK (schema_version = 'auth-security-event-v1'),
      CONSTRAINT auth_security_event_name_check CHECK (event_name IN ('auth.otp.requested', 'auth.otp.verified', 'auth.otp.failed', 'auth.identity_adapter.accepted', 'auth.identity_adapter.denied', 'auth.identity_adapter.reconciled', 'auth.step_up.challenge_created', 'auth.step_up.proof_verified', 'auth.step_up.denied', 'auth.step_up.consumed', 'auth.two_person.requested', 'auth.two_person.approved', 'auth.support_recovery.opened', 'auth.support_recovery.executed', 'auth.support_recovery.rolled_back', 'auth.raw_phone_accessed', 'auth.registry.changed')),
      CONSTRAINT auth_security_event_phone_hmac_len_check CHECK (phone_hmac IS NULL OR octet_length(phone_hmac) = 32),
      CONSTRAINT auth_security_event_phone_hmac_nonzero_check CHECK (phone_hmac IS NULL OR phone_hmac <> decode(repeat('00', 32), 'hex')),
      CONSTRAINT auth_security_event_ip_hash_len_check CHECK (ip_hash IS NULL OR octet_length(ip_hash) = 32),
      CONSTRAINT auth_security_event_ip_hash_nonzero_check CHECK (ip_hash IS NULL OR ip_hash <> decode(repeat('00', 32), 'hex')),
      CONSTRAINT auth_security_event_idempotency_ref_len_check CHECK (idempotency_record_ref_hash IS NULL OR octet_length(idempotency_record_ref_hash) = 32),
      CONSTRAINT auth_security_event_idempotency_ref_nonzero_check CHECK (idempotency_record_ref_hash IS NULL OR idempotency_record_ref_hash <> decode(repeat('00', 32), 'hex')),
      CONSTRAINT auth_security_event_reason_code_check CHECK (reason_code IN ('none', 'rate_limit_phone', 'rate_limit_ip', 'rate_limit_device', 'rate_limit_actor_action', 'invalid_phone', 'unsupported_client', 'provider_timeout', 'provider_5xx', 'audit_write_failed', 'otp_wrong', 'otp_expired', 'otp_max_attempts', 'phone_blocklisted', 'dpdp_phone_lock', 'sim_swap_risk', 'recycled_number_risk', 'provider_unknown', 'manual_monitoring', 'device_binding_failed', 'session_expired', 'session_revoked', 'kratos_unavailable', 'identity_ambiguous', 'assurance_downgraded', 'reauth_required', 'registry_missing', 'registry_disabled', 'capability_denied', 'case_required', 'target_not_owned', 'target_mismatch', 'nonce_mismatch', 'token_consumed', 'token_expired', 'same_actor_denied', 'two_person_required', 'support_recovery_not_approved', 'redis_unavailable', 'kms_unavailable')),
      CONSTRAINT auth_security_event_risk_level_check CHECK (risk_level IN ('none', 'low', 'medium', 'high', 'critical')),
      CONSTRAINT auth_security_event_result_check CHECK (result IN ('requested', 'accepted', 'denied', 'reconciled', 'created', 'verified', 'failed', 'consumed', 'approved', 'opened', 'executed', 'rolled_back', 'changed', 'suppressed', 'queued', 'sent')),
      CONSTRAINT auth_security_event_safe_payload_object_check CHECK (jsonb_typeof(safe_payload) = 'object')
    );
    CREATE FUNCTION auth_security_event_normalized_payload_key(value TEXT)
    RETURNS TEXT
    LANGUAGE sql
    IMMUTABLE
    AS $$
      SELECT trim(BOTH '_' FROM regexp_replace(
        lower(regexp_replace(
          regexp_replace(coalesce(value, ''), '([A-Z]+)([A-Z][a-z])', '\\1_\\2', 'g'),
          '([a-z0-9])([A-Z])',
          '\\1_\\2',
          'g'
        )),
        '[^a-z0-9]+',
        '_',
        'g'
      ))
    $$;
    CREATE FUNCTION auth_security_event_payload_text_is_safe(value TEXT)
    RETURNS BOOLEAN
    LANGUAGE sql
    IMMUTABLE
    AS $$
      SELECT coalesce(btrim(value), '') = ''
        OR NOT (
          value ~* $re$\\ybearer\\s+[a-z0-9._~+/=-]+$re$
          OR value ~* $re$\\yset-cookie\\s*:$re$
          OR value ~* $re$\\ycookie\\s*:\\s*[^\\r\\n]*=$re$
          OR value ~* $re$\\yotp\\y\\s*[:=]?\\s*[0-9]{4,8}$re$
          OR value ~* $re$\\y[0-9]{10}\\y$re$
          OR (value !~* $re$[a-z]$re$ AND regexp_replace(value, '[\\s().-]', '', 'g') ~ $re$^\\+?(91)?[6-9][0-9]{9}$re$)
          OR value ~* $re$\\y(mozilla|applewebkit|chrome|safari|firefox)/[0-9]$re$
        )
    $$;
    CREATE FUNCTION auth_security_event_payload_key_is_code_like(value TEXT)
    RETURNS BOOLEAN
    LANGUAGE sql
    IMMUTABLE
    AS $$
      WITH normalized AS (
        SELECT auth_security_event_normalized_payload_key(value) AS key
      )
      SELECT key IN ('code', 'verification_code', 'verificationcode', 'sms_code', 'smscode', 'pass_code', 'passcode', 'pin')
        OR key ~ $re$(^|_)(code|pin)($|_)$re$
      FROM normalized
    $$;
    CREATE FUNCTION auth_security_event_payload_key_is_safe(value TEXT)
    RETURNS BOOLEAN
    LANGUAGE sql
    IMMUTABLE
    AS $$
      WITH normalized AS (
        SELECT btrim(coalesce(value, '')) AS raw_key,
               auth_security_event_normalized_payload_key(value) AS key
      )
        SELECT auth_security_event_payload_text_is_safe(value)
        AND key NOT IN ('access_token', 'apikey', 'authkey', 'attestation_object', 'attestationobject', 'authenticator_data', 'authenticatordata', 'client_data_json', 'clientdatajson', 'full_user_agent', 'fulluseragent', 'id_token', 'one_time_password', 'onetimepassword', 'otpcode', 'privatekey', 'providerpayload', 'providersecret', 'rawrequestbody', 'rawresponsebody', 'set_cookie', 'setcookie', 'token', 'totp', 'totp_uri', 'totpuri', 'ua', 'user_agent', 'useragent', 'web_authn', 'webauthn')
        AND NOT (
          raw_key NOT IN ('phone_hmac', 'ip_hash', 'idempotency_record_ref_hash')
          AND key IN ('phone_hmac', 'ip_hash', 'idempotency_record_ref_hash')
        )
        AND (
          raw_key IN ('phone_hmac', 'ip_hash', 'idempotency_record_ref_hash')
          OR (
            key !~ $re$(^|_)(token|raw_token|refresh_token|bearer_token|session_token|client_token|session_cookie|set_cookie|cookie|cookies|cookie_header)($|_)$re$
            AND key !~ $re$(^|_)(provider_payload|provider_secret|private_key|webauthn_payload|totp_secret)($|_)$re$
            AND key !~ $re$(^|_)(raw_phone|phone|phone_number|raw_ip|ip_address|full_ip_address)($|_)$re$
            AND key !~ $re$(^|_)(raw_user_agent|request_user_agent|user_agent|full_user_agent)($|_)$re$
            AND key !~ $re$(^|_)(raw_otp|otp|otp_code|totp_code)($|_)$re$
            AND key !~ $re$(^|_)(raw_request|request_body|raw_response|response_body)($|_)$re$
            AND key !~ $re$(^|_)(address|address_line|full_address|pincode|pin_code|postal_code|postcode)($|_)$re$
            AND key !~ $re$(^|_)(api_key|auth_key|authkey|secret|provider_api_key)($|_)$re$
          )
        )
      FROM normalized
    $$;
    CREATE FUNCTION auth_security_event_safe_payload_is_safe(payload JSONB)
    RETURNS BOOLEAN
    LANGUAGE sql
    IMMUTABLE
    AS $$
      WITH RECURSIVE nodes(key, value) AS (
        SELECT key, value
        FROM jsonb_each(CASE WHEN jsonb_typeof(payload) = 'object' THEN payload ELSE '{}'::jsonb END)
        UNION ALL
        SELECT child.key, child.value
        FROM nodes node
        CROSS JOIN LATERAL (
          SELECT key, value
          FROM jsonb_each(CASE WHEN jsonb_typeof(node.value) = 'object' THEN node.value ELSE '{}'::jsonb END)
          UNION ALL
          SELECT NULL::TEXT AS key, value
          FROM jsonb_array_elements(CASE WHEN jsonb_typeof(node.value) = 'array' THEN node.value ELSE '[]'::jsonb END)
        ) child
      )
      SELECT jsonb_typeof(payload) = 'object'
        AND NOT EXISTS (
          SELECT 1
          FROM nodes
          WHERE (key IS NOT NULL AND NOT auth_security_event_payload_key_is_safe(key))
             OR (
               key IS NOT NULL
               AND auth_security_event_payload_key_is_code_like(key)
               AND jsonb_typeof(value) IN ('string', 'number')
               AND (value #>> '{}') ~ $re$^\\s*[0-9]{4,8}\\s*$re$
             )
             OR (jsonb_typeof(value) IN ('string', 'number') AND NOT auth_security_event_payload_text_is_safe(value #>> '{}'))
             OR jsonb_typeof(value) NOT IN ('object', 'array', 'string', 'number', 'boolean', 'null')
        )
    $$;
    ALTER TABLE auth_security_event
      ADD CONSTRAINT auth_security_event_safe_payload_safe_check CHECK (auth_security_event_safe_payload_is_safe(safe_payload));
    CREATE INDEX auth_security_event_created_at_idx ON auth_security_event (created_at DESC);
    CREATE INDEX auth_security_event_event_name_idx ON auth_security_event (event_name);
    CREATE INDEX auth_security_event_actor_id_idx ON auth_security_event (actor_id) WHERE actor_id IS NOT NULL;
    CREATE INDEX auth_security_event_tenant_id_idx ON auth_security_event (tenant_id) WHERE tenant_id IS NOT NULL;
    CREATE INDEX auth_security_event_action_key_idx ON auth_security_event (action_key) WHERE action_key IS NOT NULL;
    CREATE INDEX auth_security_event_case_id_idx ON auth_security_event (case_id) WHERE case_id IS NOT NULL;
    CREATE FUNCTION prevent_auth_security_event_mutation()
    RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
      IF TG_OP = 'UPDATE' THEN
        RAISE EXCEPTION 'auth_security_event_append_only';
      END IF;
      IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'auth_security_event_append_only';
      END IF;
      RAISE EXCEPTION 'auth_security_event_append_only';
    END;
    $$;
    CREATE TRIGGER auth_security_event_append_only
      BEFORE UPDATE OR DELETE ON auth_security_event
      FOR EACH ROW
      EXECUTE FUNCTION prevent_auth_security_event_mutation();
    ALTER TABLE auth_security_event ENABLE ROW LEVEL SECURITY;
    ALTER TABLE auth_security_event FORCE ROW LEVEL SECURITY;
    CREATE POLICY auth_security_event_tenant_isolation ON auth_security_event
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR (tenant_id IS NULL AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid))
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR (tenant_id IS NULL AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid));

    CREATE TABLE auth_proof_send_decision (
      id UUID PRIMARY KEY,
      kratos_flow_ref_hash BYTEA NULL,
      tenant_id UUID NULL,
      actor_id UUID NULL,
      phone_hmac BYTEA NOT NULL,
      purpose TEXT NOT NULL,
      channel TEXT NOT NULL,
      status TEXT NOT NULL,
      provider_message_ref_hash BYTEA NULL,
      risk_decision_id UUID NOT NULL,
      created_at TIMESTAMPTZ NOT NULL,
      expires_at TIMESTAMPTZ NOT NULL,
      CONSTRAINT auth_proof_send_decision_kratos_flow_hash_len_check CHECK (kratos_flow_ref_hash IS NULL OR octet_length(kratos_flow_ref_hash) = 32),
      CONSTRAINT auth_proof_send_decision_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),
      CONSTRAINT auth_proof_send_decision_provider_ref_hash_len_check CHECK (provider_message_ref_hash IS NULL OR octet_length(provider_message_ref_hash) = 32),
      CONSTRAINT auth_proof_send_decision_phone_hmac_nonzero_check CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')),
      CONSTRAINT auth_proof_send_decision_purpose_check CHECK (purpose IN ('login', 'step_up', 'phone_change', 'account_recovery')),
      CONSTRAINT auth_proof_send_decision_channel_check CHECK (channel IN ('sms', 'whatsapp', 'none_suppressed', 'none_denied')),
      CONSTRAINT auth_proof_send_decision_status_check CHECK (status IN ('created', 'queued', 'sent', 'suppressed', 'risk_denied', 'provider_unavailable', 'flow_completed', 'expired'))
    );
    CREATE INDEX auth_proof_send_decision_phone_purpose_created_idx ON auth_proof_send_decision (phone_hmac, purpose, created_at DESC);
    CREATE INDEX auth_proof_send_decision_active_idx ON auth_proof_send_decision (phone_hmac, purpose) WHERE status IN ('created', 'queued', 'sent');
    ALTER TABLE auth_proof_send_decision ENABLE ROW LEVEL SECURITY;
    ALTER TABLE auth_proof_send_decision FORCE ROW LEVEL SECURITY;
    CREATE POLICY auth_proof_send_decision_tenant_isolation ON auth_proof_send_decision
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR (tenant_id IS NULL AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid))
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR (tenant_id IS NULL AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid));

    CREATE TABLE auth_phone_risk (
      phone_hmac BYTEA PRIMARY KEY,
      risk_state TEXT NOT NULL,
      risk_reasons TEXT[] NOT NULL,
      source TEXT NOT NULL,
      effective_until TIMESTAMPTZ NULL,
      last_checked_at TIMESTAMPTZ NOT NULL,
      CONSTRAINT auth_phone_risk_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),
      CONSTRAINT auth_phone_risk_phone_hmac_nonzero_check CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')),
      CONSTRAINT auth_phone_risk_state_check CHECK (risk_state IN ('clear', 'manual_monitoring', 'recent_port', 'recycled_suspected', 'blocklisted', 'dpdp_phone_lock', 'provider_unknown', 'support_review', 'denied')),
      CONSTRAINT auth_phone_risk_source_check CHECK (source IN ('msg91_hlr', 'manual', 'support_recovery', 'dpdp_erasure_pipeline', 'fraud_signal', 'phone_change', 'provider_outage')),
      CONSTRAINT auth_phone_risk_reason_codes_check CHECK (risk_reasons <@ ARRAY['provider_timeout', 'provider_5xx', 'phone_blocklisted', 'dpdp_phone_lock', 'recycled_number_risk', 'provider_unknown', 'kms_unavailable']::TEXT[]),
      CONSTRAINT auth_phone_risk_temporary_until_check CHECK (risk_state NOT IN ('manual_monitoring', 'recent_port', 'recycled_suspected', 'provider_unknown', 'support_review') OR effective_until IS NOT NULL)
    );
    CREATE INDEX auth_phone_risk_state_until_idx ON auth_phone_risk (risk_state, effective_until);
    CREATE OR REPLACE FUNCTION prevent_auth_phone_risk_locked_lowering()
    RETURNS trigger
    LANGUAGE plpgsql
    AS $$
    BEGIN
      IF OLD.risk_state IN ('blocklisted', 'dpdp_phone_lock', 'denied') AND NEW.risk_state <> OLD.risk_state THEN
        RAISE EXCEPTION 'auth_phone_risk_locked_transition_denied';
      END IF;
      RETURN NEW;
    END;
    $$;
    CREATE TRIGGER auth_phone_risk_prevent_locked_lowering
      BEFORE UPDATE OF risk_state ON auth_phone_risk
      FOR EACH ROW
      EXECUTE FUNCTION prevent_auth_phone_risk_locked_lowering();

    CREATE TABLE auth_phone_blocklist (
      phone_hmac BYTEA PRIMARY KEY,
      reason TEXT NOT NULL,
      blocked_by_actor_id UUID NULL,
      case_id UUID NULL,
      blocked_at TIMESTAMPTZ NOT NULL,
      expires_at TIMESTAMPTZ NULL,
      CONSTRAINT auth_phone_blocklist_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),
      CONSTRAINT auth_phone_blocklist_phone_hmac_nonzero_check CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')),
      CONSTRAINT auth_phone_blocklist_reason_check CHECK (reason IN ('fraud', 'abuse', 'chargeback', 'dpdp_erasure', 'manual_security', 'recycled_number')),
      CONSTRAINT auth_phone_blocklist_manual_case_check CHECK (reason <> 'manual_security' OR (blocked_by_actor_id IS NOT NULL AND case_id IS NOT NULL))
    );
    CREATE INDEX auth_phone_blocklist_expires_idx ON auth_phone_blocklist (expires_at) WHERE expires_at IS NOT NULL;

    ${validV2026StepUpRegistryFixture()}
    ${validV2026StepUpChallengeFixture()}
    ${validV2026TwoPersonApprovalFixture()}
    ${validV2026SupportRecoveryCaseFixture()}
    ${validV2026RateLimitCounterFixture()}
  `;
}

function validV2026StepUpChallengeFixture() {
  return `
    CREATE TABLE auth_step_up_challenge (
      id UUID PRIMARY KEY,
      action_key TEXT NOT NULL REFERENCES auth_step_up_action(action_key),
      capability TEXT NOT NULL,
      registry_version INTEGER NOT NULL,
      tenant_id UUID NULL,
      actor_id UUID NOT NULL,
      session_id TEXT NOT NULL,
      device_binding_id UUID NULL,
      target_type TEXT NOT NULL,
      target_id TEXT NOT NULL,
      target_hash TEXT NOT NULL,
      case_id UUID NULL,
      risk_decision_id UUID NOT NULL,
      challenge_nonce_hash TEXT NOT NULL,
      nonce_version TEXT NOT NULL,
      proof_method TEXT NULL,
      status TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL,
      expires_at TIMESTAMPTZ NOT NULL,
      proof_verified_at TIMESTAMPTZ NULL,
      proof_attempt_count INTEGER NOT NULL DEFAULT 0,
      CONSTRAINT auth_step_up_challenge_target_hash_check CHECK (target_hash ~ '^v1:'),
      CONSTRAINT auth_step_up_challenge_nonce_hash_check CHECK (challenge_nonce_hash ~ '^v1:'),
      CONSTRAINT auth_step_up_challenge_nonce_version_check CHECK (nonce_version = 'step-up-nonce-v1'),
      CONSTRAINT auth_step_up_challenge_proof_method_check CHECK (proof_method IS NULL OR proof_method IN ('otp', 'totp', 'webauthn', 'passkey', 'two_person')),
      CONSTRAINT auth_step_up_challenge_status_check CHECK (status IN ('created', 'proof_pending', 'proof_verified', 'token_issued', 'consumed', 'expired', 'denied', 'cancelled')),
      CONSTRAINT auth_step_up_challenge_expires_after_created_check CHECK (expires_at > created_at),
      CONSTRAINT auth_step_up_challenge_attempts_check CHECK (proof_attempt_count BETWEEN 0 AND 5)
    );
    CREATE INDEX auth_step_up_challenge_actor_action_created_idx ON auth_step_up_challenge (actor_id, action_key, created_at DESC);
    CREATE UNIQUE INDEX auth_step_up_challenge_active_unique_idx ON auth_step_up_challenge (session_id, action_key, target_hash) WHERE status IN ('created', 'proof_pending', 'proof_verified', 'token_issued');
    CREATE INDEX auth_step_up_challenge_target_hash_idx ON auth_step_up_challenge (target_hash);
    ALTER TABLE auth_step_up_challenge ENABLE ROW LEVEL SECURITY;
    ALTER TABLE auth_step_up_challenge FORCE ROW LEVEL SECURITY;
    CREATE POLICY auth_step_up_challenge_tenant_isolation ON auth_step_up_challenge
      USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR (tenant_id IS NULL AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid))
      WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid OR (tenant_id IS NULL AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid));
  `;
}

function validV2026TwoPersonApprovalFixture() {
  return `
    CREATE TABLE auth_two_person_approval (
      request_id UUID PRIMARY KEY,
      action_key TEXT NOT NULL REFERENCES auth_step_up_action(action_key),
      target_hash TEXT NOT NULL,
      tenant_id UUID NULL,
      case_id UUID NULL,
      requester_actor_id UUID NOT NULL,
      requester_session_id TEXT NOT NULL,
      requester_device_binding_id UUID NOT NULL,
      approver_actor_id UUID NULL,
      approver_session_id TEXT NULL,
      approver_device_binding_id UUID NULL,
      requester_step_up_token_jti_hash BYTEA NOT NULL REFERENCES auth_step_up_token(jti_hash),
      approver_step_up_token_jti_hash BYTEA REFERENCES auth_step_up_token(jti_hash),
      status TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL,
      expires_at TIMESTAMPTZ NOT NULL,
      approved_at TIMESTAMPTZ NULL,
      executed_at TIMESTAMPTZ NULL,
      reason_code TEXT NOT NULL,
      CONSTRAINT auth_two_person_status_check CHECK (status IN ('requested', 'pending_approval', 'approved', 'rejected', 'expired', 'cancelled', 'executed')),
      CONSTRAINT auth_two_person_requester_token_hash_check CHECK (octet_length(requester_step_up_token_jti_hash) = 32),
      CONSTRAINT auth_two_person_approver_token_hash_check CHECK (approver_step_up_token_jti_hash IS NULL OR octet_length(approver_step_up_token_jti_hash) = 32),
      CONSTRAINT auth_two_person_requester_approver_token_distinct_check CHECK (approver_step_up_token_jti_hash IS NULL OR requester_step_up_token_jti_hash <> approver_step_up_token_jti_hash),
      CONSTRAINT auth_two_person_expires_after_created_check CHECK (expires_at > created_at),
      CONSTRAINT auth_two_person_expires_max_check CHECK (expires_at <= created_at + INTERVAL '15 minutes'),
      CONSTRAINT auth_two_person_approver_distinct_check CHECK (approver_actor_id IS NULL OR requester_actor_id <> approver_actor_id),
      CONSTRAINT auth_two_person_approver_session_distinct_check CHECK (approver_session_id IS NULL OR requester_session_id <> approver_session_id),
      CONSTRAINT auth_two_person_approver_device_distinct_check CHECK (approver_device_binding_id IS NULL OR requester_device_binding_id <> approver_device_binding_id),
      CONSTRAINT auth_two_person_reason_code_check CHECK (reason_code IN ('none', 'same_actor_denied', 'two_person_required'))
    );
    CREATE UNIQUE INDEX auth_two_person_approval_active_unique_idx ON auth_two_person_approval (action_key, target_hash, requester_actor_id) WHERE status IN ('requested', 'pending_approval', 'approved');
    CREATE UNIQUE INDEX auth_two_person_requester_token_unique_idx ON auth_two_person_approval (requester_step_up_token_jti_hash);
    CREATE UNIQUE INDEX auth_two_person_approver_token_unique_idx ON auth_two_person_approval (approver_step_up_token_jti_hash) WHERE approver_step_up_token_jti_hash IS NOT NULL;
    CREATE INDEX auth_two_person_approval_target_idx ON auth_two_person_approval (action_key, target_hash, status, expires_at);
    ALTER TABLE auth_two_person_approval ENABLE ROW LEVEL SECURITY;
    ALTER TABLE auth_two_person_approval FORCE ROW LEVEL SECURITY;
    CREATE OR REPLACE FUNCTION auth_two_person_approval_scope_visible(row_tenant_id UUID, row_case_id UUID)
    RETURNS BOOLEAN
    LANGUAGE sql
    STABLE
    AS $$
      SELECT (
        row_tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
        OR (row_tenant_id IS NULL AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid)
      )
      AND (
        row_case_id IS NULL
        OR EXISTS (
          SELECT 1 FROM auth_actor_capability capability
          WHERE capability.actor_id = CASE
              WHEN NULLIF(current_setting('app.actor_id', true), '') ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
              THEN NULLIF(current_setting('app.actor_id', true), '')::uuid
              ELSE NULL
            END
            AND capability.source = 'support_case'
            AND capability.case_id = row_case_id
            AND (row_tenant_id IS NULL OR capability.tenant_id = row_tenant_id)
            AND capability.status = 'active'
        )
      );
    $$;
    CREATE POLICY auth_two_person_approval_tenant_isolation ON auth_two_person_approval
      USING (auth_two_person_approval_scope_visible(tenant_id, case_id))
      WITH CHECK (auth_two_person_approval_scope_visible(tenant_id, case_id));
    CREATE TABLE auth_two_person_approval_proof_use (
      proof_jti_hash BYTEA PRIMARY KEY REFERENCES auth_step_up_token(jti_hash),
      request_id UUID NOT NULL REFERENCES auth_two_person_approval(request_id) ON DELETE CASCADE,
      tenant_id UUID NULL,
      case_id UUID NULL,
      proof_role TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
      CONSTRAINT auth_two_person_approval_proof_use_hash_check CHECK (octet_length(proof_jti_hash) = 32),
      CONSTRAINT auth_two_person_approval_proof_use_role_check CHECK (proof_role IN ('requester', 'approver'))
    );
    CREATE INDEX auth_two_person_approval_proof_use_request_idx ON auth_two_person_approval_proof_use (request_id);
    ALTER TABLE auth_two_person_approval_proof_use ENABLE ROW LEVEL SECURITY;
    ALTER TABLE auth_two_person_approval_proof_use FORCE ROW LEVEL SECURITY;
    CREATE POLICY auth_two_person_approval_proof_use_tenant_isolation ON auth_two_person_approval_proof_use
      USING (auth_two_person_approval_scope_visible(tenant_id, case_id))
      WITH CHECK (auth_two_person_approval_scope_visible(tenant_id, case_id));
    CREATE OR REPLACE FUNCTION auth_two_person_approval_scope_guard()
    RETURNS TRIGGER
    LANGUAGE plpgsql
    AS $$
    DECLARE
      binding TEXT;
    BEGIN
      SELECT target_binding INTO binding FROM auth_step_up_action WHERE action_key = NEW.action_key;
      IF binding = 'tenant' AND NEW.tenant_id IS NULL THEN RAISE EXCEPTION 'tenant required'; END IF;
      IF binding = 'case' AND NEW.case_id IS NULL THEN RAISE EXCEPTION 'case required'; END IF;
      RETURN NEW;
    END;
    $$;
    CREATE TRIGGER auth_two_person_approval_scope_guard_trigger
      BEFORE INSERT OR UPDATE OF action_key, tenant_id, case_id ON auth_two_person_approval
      FOR EACH ROW
      EXECUTE FUNCTION auth_two_person_approval_scope_guard();
    CREATE OR REPLACE FUNCTION sync_auth_two_person_approval_proof_use()
    RETURNS TRIGGER
    LANGUAGE plpgsql
    AS $$
    BEGIN
      DELETE FROM auth_two_person_approval_proof_use WHERE request_id = NEW.request_id;
      INSERT INTO auth_two_person_approval_proof_use (proof_jti_hash, request_id, tenant_id, case_id, proof_role)
      VALUES (NEW.requester_step_up_token_jti_hash, NEW.request_id, NEW.tenant_id, NEW.case_id, 'requester');
      IF NEW.approver_step_up_token_jti_hash IS NOT NULL THEN
        INSERT INTO auth_two_person_approval_proof_use (proof_jti_hash, request_id, tenant_id, case_id, proof_role)
        VALUES (NEW.approver_step_up_token_jti_hash, NEW.request_id, NEW.tenant_id, NEW.case_id, 'approver');
      END IF;
      RETURN NEW;
    END;
    $$;
    CREATE TRIGGER auth_two_person_approval_proof_use_sync_trigger
      AFTER INSERT OR UPDATE OF requester_step_up_token_jti_hash, approver_step_up_token_jti_hash, tenant_id, case_id ON auth_two_person_approval
      FOR EACH ROW
      EXECUTE FUNCTION sync_auth_two_person_approval_proof_use();
  `;
}

function validV2026SupportRecoveryCaseFixture() {
  return `
    CREATE TABLE auth_support_recovery_case (
      case_id UUID PRIMARY KEY,
      phone_hmac BYTEA NOT NULL,
      target_actor_id UUID REFERENCES auth_actor_identity(actor_id),
      risk_state_before TEXT NOT NULL,
      risk_state_after TEXT NOT NULL,
      requester_actor_id UUID REFERENCES auth_actor_identity(actor_id),
      approver_actor_id UUID REFERENCES auth_actor_identity(actor_id),
      status TEXT NOT NULL,
      evidence_refs TEXT[] NOT NULL DEFAULT '{}'::TEXT[],
      created_at TIMESTAMPTZ NOT NULL,
      expires_at TIMESTAMPTZ NOT NULL,
      approved_at TIMESTAMPTZ NULL,
      executed_at TIMESTAMPTZ NULL,
      rolled_back_at TIMESTAMPTZ NULL,
      rollback_reason TEXT NULL,
      CONSTRAINT auth_support_recovery_case_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),
      CONSTRAINT auth_support_recovery_case_phone_hmac_nonzero_check CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')),
      CONSTRAINT auth_support_recovery_case_status_check CHECK (status IN ('opened', 'awaiting_evidence', 'pending_second_approval', 'approved', 'executed', 'denied', 'rolled_back', 'expired')),
      CONSTRAINT auth_support_recovery_case_risk_before_check CHECK (risk_state_before IN ('clear', 'manual_monitoring', 'recent_port', 'recycled_suspected', 'blocklisted', 'dpdp_phone_lock', 'provider_unknown', 'support_review', 'denied')),
      CONSTRAINT auth_support_recovery_case_risk_after_check CHECK (risk_state_after IN ('clear', 'manual_monitoring', 'recent_port', 'recycled_suspected', 'blocklisted', 'dpdp_phone_lock', 'provider_unknown', 'support_review', 'denied')),
      CONSTRAINT auth_support_recovery_case_distinct_approver_check CHECK (approver_actor_id IS NULL OR requester_actor_id IS NULL OR approver_actor_id <> requester_actor_id),
      CONSTRAINT auth_support_recovery_case_expires_after_created_check CHECK (expires_at > created_at),
      CONSTRAINT auth_support_recovery_case_expires_max_check CHECK (expires_at <= created_at + INTERVAL '24 hours'),
      CONSTRAINT auth_support_recovery_case_approved_at_check CHECK (approved_at IS NULL OR approved_at >= created_at),
      CONSTRAINT auth_support_recovery_case_executed_at_check CHECK (executed_at IS NULL OR executed_at >= approved_at),
      CONSTRAINT auth_support_recovery_case_rolled_back_check CHECK (status <> 'rolled_back' OR (rolled_back_at IS NOT NULL AND rollback_reason IS NOT NULL)),
      CONSTRAINT auth_support_recovery_case_evidence_refs_no_blank_check CHECK (array_position(evidence_refs, '') IS NULL)
    );
    CREATE INDEX auth_support_recovery_case_phone_idx ON auth_support_recovery_case (phone_hmac);
    CREATE INDEX auth_support_recovery_case_target_actor_idx ON auth_support_recovery_case (target_actor_id) WHERE target_actor_id IS NOT NULL;
    CREATE INDEX auth_support_recovery_case_status_expires_idx ON auth_support_recovery_case (status, expires_at);
    ALTER TABLE auth_support_recovery_case ENABLE ROW LEVEL SECURITY;
    ALTER TABLE auth_support_recovery_case FORCE ROW LEVEL SECURITY;
    CREATE POLICY auth_support_recovery_case_platform_case_isolation ON auth_support_recovery_case
      USING (auth_two_person_approval_scope_visible(NULL, case_id))
      WITH CHECK (auth_two_person_approval_scope_visible(NULL, case_id));
  `;
}

function validV2026StepUpRegistryFixture() {
  return `
    CREATE TABLE auth_step_up_action (
      action_key TEXT PRIMARY KEY,
      owner_spec_id TEXT NOT NULL,
      capability TEXT NOT NULL,
      allowed_actor_types TEXT[] NOT NULL,
      proof_policy TEXT NOT NULL,
      ttl_seconds INTEGER NOT NULL,
      target_binding TEXT NOT NULL,
      two_person_policy TEXT NOT NULL,
      route_patterns TEXT[] NOT NULL,
      audit_event TEXT NOT NULL,
      enabled BOOLEAN NOT NULL,
      enforcement_mode TEXT NOT NULL,
      registry_version INTEGER NOT NULL,
      disabled_at TIMESTAMPTZ NULL,
      disabled_reason TEXT NULL,
      disabled_by_actor_id UUID NULL,
      CONSTRAINT auth_step_up_action_allowed_actor_types_check CHECK (COALESCE(array_length(allowed_actor_types, 1), 0) > 0 AND allowed_actor_types <@ ARRAY['customer', 'tenant_member', 'platform_member']::TEXT[]),
      CONSTRAINT auth_step_up_action_proof_policy_check CHECK (proof_policy IN ('customer_otp_device', 'customer_old_and_new_phone_device', 'staff_totp_or_webauthn', 'staff_strong_plus_two_person', 'customer_or_staff_strong')),
      CONSTRAINT auth_step_up_action_ttl_seconds_check CHECK (ttl_seconds BETWEEN 60 AND 300),
      CONSTRAINT auth_step_up_action_target_binding_check CHECK (target_binding IN ('none', 'actor', 'tenant', 'resource', 'case')),
      CONSTRAINT auth_step_up_action_two_person_policy_check CHECK (two_person_policy IN ('not_required', 'required', 'conditional_by_payload')),
      CONSTRAINT auth_step_up_action_route_patterns_check CHECK (COALESCE(array_length(route_patterns, 1), 0) > 0 OR enabled = false),
      CONSTRAINT auth_step_up_action_audit_event_check CHECK (audit_event IN ('auth.step_up.challenge_created', 'auth.step_up.proof_verified', 'auth.step_up.denied', 'auth.step_up.consumed')),
      CONSTRAINT auth_step_up_action_enforcement_mode_check CHECK (enforcement_mode IN ('shadow', 'enforce', 'disabled')),
      CONSTRAINT auth_step_up_action_registry_version_check CHECK (registry_version >= 1)
    );
    CREATE INDEX auth_step_up_action_route_patterns_idx ON auth_step_up_action USING GIN (route_patterns);
    CREATE INDEX auth_step_up_action_registry_version_idx ON auth_step_up_action (registry_version);
    INSERT INTO auth_step_up_action (
      action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
      ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
      enabled, enforcement_mode, registry_version
    )
    VALUES
      ('account_delete', 'V2-027', 'customer.account.delete', ARRAY['customer']::TEXT[], 'customer_otp_device', 180, 'actor', 'not_required', ARRAY['DELETE /v1/users/me']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('payment_method_remove', 'V2-012', 'customer.payment_method.delete', ARRAY['customer']::TEXT[], 'customer_otp_device', 180, 'resource', 'not_required', ARRAY['DELETE /v1/users/me/payment-methods/{token_id}']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('address_delete', 'V2-010', 'customer.address.delete', ARRAY['customer']::TEXT[], 'customer_otp_device', 180, 'resource', 'not_required', ARRAY['DELETE /v1/users/me/addresses/{address_id}']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('phone_number_change_commit', 'V2-055', 'customer.phone.change', ARRAY['customer']::TEXT[], 'customer_old_and_new_phone_device', 120, 'actor', 'not_required', ARRAY['POST /v1/users/me/phone-change/{request_id}/commit']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('support_recovery_risk_unlock', 'V2-026/V2-055', 'support.auth_recovery.risk_unlock', ARRAY['platform_member']::TEXT[], 'staff_strong_plus_two_person', 120, 'case', 'required', ARRAY['POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('payout_config_change', 'V2-030', 'tenant.payout_config.write', ARRAY['tenant_member', 'platform_member']::TEXT[], 'staff_totp_or_webauthn', 120, 'tenant', 'conditional_by_payload', ARRAY['PUT /v1/tenants/{tenant_id}/payout-config']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('platform_config_pricing_write', 'V2-030/V2-039', 'platform.config.pricing.write', ARRAY['platform_member']::TEXT[], 'staff_strong_plus_two_person', 120, 'resource', 'required', ARRAY['PUT /v1/platform/config/pricing/{key}']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('team_member_suspend', 'V2-030', 'platform.team.suspend', ARRAY['platform_member']::TEXT[], 'staff_totp_or_webauthn', 180, 'resource', 'conditional_by_payload', ARRAY['POST /v1/platform/team/{member_id}/suspend']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('two_person_approve', 'V2-030', 'governance.approval.approve', ARRAY['tenant_member', 'platform_member']::TEXT[], 'staff_totp_or_webauthn', 120, 'resource', 'not_required', ARRAY['POST /v1/platform/admin-requests/{request_id}/approve']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('risk_list_write', 'V2-043', 'risk.list.write', ARRAY['platform_member']::TEXT[], 'staff_totp_or_webauthn', 120, 'resource', 'conditional_by_payload', ARRAY['POST /v1/admin/risk/lists/{list_id}/entries']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('legal_hold_write', 'V2-052', 'legal_hold.write', ARRAY['platform_member']::TEXT[], 'staff_strong_plus_two_person', 120, 'case', 'required', ARRAY['POST /v1/admin/legal-holds']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('compliance_query_run', 'V2-052', 'compliance.query.run', ARRAY['platform_member']::TEXT[], 'staff_strong_plus_two_person', 120, 'case', 'required', ARRAY['POST /v1/admin/compliance/queries']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('customer_data_export_download', 'V2-053', 'customer.data_export.download', ARRAY['customer']::TEXT[], 'customer_otp_device', 120, 'resource', 'not_required', ARRAY['POST /v1/users/me/data-exports/{export_id}/download-session']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('session_logout_all', 'V2-026', 'auth.session.logout_all_own', ARRAY['customer', 'tenant_member', 'platform_member']::TEXT[], 'customer_or_staff_strong', 120, 'actor', 'not_required', ARRAY['POST /v1/auth/logout-all','DELETE /v1/auth/sessions/{session_id}']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('session_read_any', 'V2-026', 'auth.session.read_any', ARRAY['platform_member']::TEXT[], 'staff_totp_or_webauthn', 120, 'case', 'not_required', ARRAY['GET /v1/auth/sessions']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('session_revoke_any', 'V2-026', 'auth.session.revoke_any', ARRAY['platform_member']::TEXT[], 'staff_totp_or_webauthn', 120, 'case', 'not_required', ARRAY['DELETE /v1/auth/sessions/{session_id}','POST /v1/auth/logout-all']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('customer_data_export_on_behalf', 'V2-053', 'dpo.customer_export.on_behalf', ARRAY['platform_member']::TEXT[], 'staff_strong_plus_two_person', 120, 'case', 'required', ARRAY['POST /v1/admin/customer-data-exports/{request_id}/approve']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('tenant_data_export_download', 'V2-061', 'tenant.data_export.download', ARRAY['tenant_member', 'platform_member']::TEXT[], 'staff_strong_plus_two_person', 120, 'resource', 'required', ARRAY['POST /v1/operator/tenant-exports/{export_id}/download-session']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('csam_evidence_view', 'V2-022', 'trust_safety.evidence.view', ARRAY['platform_member']::TEXT[], 'staff_strong_plus_two_person', 60, 'case', 'required', ARRAY['POST /v1/admin/trust-safety/evidence/{case_id}/view-session']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('gstn_credential_update', 'V2-040', 'tenant.gstn_credentials.write', ARRAY['tenant_member']::TEXT[], 'staff_totp_or_webauthn', 120, 'tenant', 'conditional_by_payload', ARRAY['PUT /v1/operator/gstn-credentials']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
      ('network_policy_change', 'V2-030', 'platform.network_policy.write', ARRAY['platform_member']::TEXT[], 'staff_strong_plus_two_person', 120, 'resource', 'required', ARRAY['PUT /v1/admin/network-policy/{policy_id}']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1)
    ON CONFLICT (action_key) DO UPDATE
    SET owner_spec_id = EXCLUDED.owner_spec_id,
        capability = EXCLUDED.capability,
        allowed_actor_types = EXCLUDED.allowed_actor_types,
        proof_policy = EXCLUDED.proof_policy,
        ttl_seconds = EXCLUDED.ttl_seconds,
        target_binding = EXCLUDED.target_binding,
        two_person_policy = EXCLUDED.two_person_policy,
        route_patterns = EXCLUDED.route_patterns,
        audit_event = EXCLUDED.audit_event,
        enabled = EXCLUDED.enabled,
        enforcement_mode = EXCLUDED.enforcement_mode,
        registry_version = EXCLUDED.registry_version,
        disabled_at = NULL,
        disabled_reason = NULL,
        disabled_by_actor_id = NULL;
  `;
}

function validV2050MigrationFixture() {
  return `
    CREATE TABLE api_namespace_registry (
      namespace_id UUID PRIMARY KEY,
      path_prefix TEXT NOT NULL,
      api_major INTEGER GENERATED ALWAYS AS (substring(path_prefix from '^/v([1-9][0-9]*)/')::integer) STORED,
      owner_spec_id TEXT NOT NULL,
      owner_team TEXT NOT NULL,
      surface TEXT NOT NULL,
      allowed_callers TEXT[] NOT NULL,
      allowed_template_values JSONB NOT NULL,
      status TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL,
      updated_at TIMESTAMPTZ NOT NULL,
      created_by_actor_id UUID NOT NULL,
      CONSTRAINT api_namespace_registry_path_prefix_regex_check CHECK (path_prefix ~ '^/v[1-9][0-9]*/([a-z0-9_-]+|_meta|openapi\\.json)(/([a-z0-9_-]+|\\{[a-z][a-z0-9_]*\\})){0,2}$')
    );
    CREATE UNIQUE INDEX api_namespace_registry_path_prefix_idx ON api_namespace_registry (path_prefix);

    CREATE TABLE api_version_emergency_exception (
      emergency_exception_id UUID PRIMARY KEY,
      incident_id TEXT NOT NULL,
      scope TEXT NOT NULL,
      route_version_id UUID,
      policy_id UUID,
      rollout_id UUID,
      reason_code TEXT NOT NULL,
      user_impact_note TEXT NOT NULL,
      support_note TEXT NOT NULL,
      fallback_plan TEXT NOT NULL,
      approved_by_actor_id UUID NOT NULL,
      security_sre_approved_by_actor_id UUID NOT NULL,
      post_incident_review_due_at TIMESTAMPTZ NOT NULL,
      post_incident_review_completed_at TIMESTAMPTZ,
      status TEXT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL,
      updated_at TIMESTAMPTZ NOT NULL
    );

    CREATE TABLE api_route_version (
      route_version_id UUID PRIMARY KEY,
      namespace_id UUID NOT NULL REFERENCES api_namespace_registry(namespace_id),
      route_pattern TEXT NOT NULL,
      method TEXT NOT NULL,
      api_major INTEGER NOT NULL,
      schema_version TEXT NOT NULL,
      status TEXT NOT NULL,
      auth_class TEXT NOT NULL,
      idempotency_required BOOLEAN NOT NULL,
      force_upgrade_allowed BOOLEAN NOT NULL,
      kill_switch_allowed BOOLEAN NOT NULL,
      mobile_impact_matrix JSONB NOT NULL,
      sunset_gate_evidence JSONB NOT NULL,
      deprecated_at TIMESTAMPTZ,
      sunset_at TIMESTAMPTZ,
      replacement_route TEXT,
      migration_doc_url TEXT,
      emergency_exception_id UUID REFERENCES api_version_emergency_exception(emergency_exception_id),
      expected_version BIGINT NOT NULL,
      created_at TIMESTAMPTZ NOT NULL,
      updated_at TIMESTAMPTZ NOT NULL,
      CONSTRAINT api_route_version_route_major_check CHECK (api_major = substring(route_pattern from '^/v([1-9][0-9]*)/')::integer),
      CONSTRAINT api_route_version_sunset_window_check CHECK (sunset_at IS NULL OR deprecated_at IS NULL OR emergency_exception_id IS NOT NULL OR sunset_at >= deprecated_at + interval '180 days'),
      CONSTRAINT api_route_version_force_upgrade_allowed_check CHECK (force_upgrade_allowed = false OR route_pattern IN ('/v1/auth/logout', '/v1/_meta/version-policy', '/v1/_meta/support/blocked-client')),
      CONSTRAINT api_route_version_kill_switch_allowed_check CHECK (kill_switch_allowed = false OR route_pattern IN ('/v1/_meta/version-policy', '/v1/_meta/support/blocked-client'))
    );
    CREATE UNIQUE INDEX api_route_version_pattern_method_major_idx ON api_route_version (route_pattern, method, api_major);
    ALTER TABLE api_route_version ADD CONSTRAINT api_route_version_route_pattern_method_unique UNIQUE (route_pattern, method);
    CREATE FUNCTION api_segment_boundary_prefix_match(path_prefix TEXT, route_pattern TEXT) RETURNS BOOLEAN LANGUAGE sql IMMUTABLE AS $$ SELECT route_pattern = path_prefix OR route_pattern LIKE path_prefix || '/%' $$;
    CREATE FUNCTION api_route_version_validate_namespace() RETURNS trigger LANGUAGE plpgsql AS $$ DECLARE namespace_prefix TEXT; namespace_major INTEGER; BEGIN SELECT path_prefix, api_major INTO namespace_prefix, namespace_major FROM api_namespace_registry WHERE namespace_id = NEW.namespace_id; IF NEW.api_major <> namespace_major THEN RAISE EXCEPTION 'major mismatch'; END IF; IF NOT api_segment_boundary_prefix_match(namespace_prefix, NEW.route_pattern) THEN RAISE EXCEPTION 'prefix mismatch'; END IF; RETURN NEW; END $$;
    CREATE TRIGGER api_route_version_namespace_consistency BEFORE INSERT OR UPDATE ON api_route_version FOR EACH ROW EXECUTE FUNCTION api_route_version_validate_namespace();

    CREATE TABLE api_contract_snapshot (snapshot_id UUID PRIMARY KEY, api_major INTEGER NOT NULL, openapi_sha256 TEXT NOT NULL, client_package_version TEXT NOT NULL, git_sha TEXT NOT NULL, change_class TEXT NOT NULL, generated_at TIMESTAMPTZ NOT NULL, approved_by_actor_id UUID);
    CREATE TABLE mobile_app_release (release_id UUID PRIMARY KEY, app TEXT NOT NULL, platform TEXT NOT NULL, native_version TEXT NOT NULL, build_number TEXT NOT NULL, runtime_version TEXT NOT NULL, update_channel TEXT NOT NULL, api_client_version TEXT NOT NULL, eas_build_id TEXT NOT NULL, store_release_track TEXT NOT NULL, status TEXT NOT NULL, production_release_sequence INTEGER, production_activated_at TIMESTAMPTZ, released_at TIMESTAMPTZ);
    CREATE TABLE mobile_compatibility_policy (policy_id UUID PRIMARY KEY, app TEXT NOT NULL, platform TEXT NOT NULL, environment TEXT NOT NULL, min_supported_native_version TEXT NOT NULL, recommended_native_version TEXT NOT NULL, min_supported_runtime_version TEXT NOT NULL, min_supported_api_client_version TEXT NOT NULL, grace_period_days INTEGER NOT NULL, grace_started_at TIMESTAMPTZ, store_url TEXT NOT NULL, release_notes_url TEXT NOT NULL, decision_mode TEXT NOT NULL, status TEXT NOT NULL, reason TEXT NOT NULL, approved_by_actor_id UUID);
    CREATE TABLE api_compatibility_observation (bucket_start TIMESTAMPTZ NOT NULL, bucket_duration_minutes INTEGER NOT NULL, app TEXT, platform TEXT, native_version TEXT, runtime_version TEXT, api_client_version TEXT, route_pattern TEXT NOT NULL, method TEXT NOT NULL, decision TEXT NOT NULL, cohort_type TEXT NOT NULL, request_count BIGINT NOT NULL, unsupported_request_count BIGINT NOT NULL, distinct_install_hll BYTEA, distinct_install_hll_cardinality BIGINT NOT NULL, distinct_install_count_rounded BIGINT, privacy_threshold_met BOOLEAN NOT NULL, source_window_start TIMESTAMPTZ NOT NULL, source_window_end TIMESTAMPTZ NOT NULL, CONSTRAINT api_compatibility_observation_privacy_threshold_check CHECK ((privacy_threshold_met = false AND distinct_install_count_rounded IS NULL) OR (privacy_threshold_met = true AND distinct_install_hll_cardinality >= 50 AND distinct_install_count_rounded >= 50)));
    ALTER TABLE api_compatibility_observation ADD CONSTRAINT api_compatibility_observation_route_fkey FOREIGN KEY (route_pattern, method) REFERENCES api_route_version(route_pattern, method);
    CREATE FUNCTION validate_api_compatibility_observation_window() RETURNS trigger LANGUAGE plpgsql AS $$ DECLARE window_seconds BIGINT; current_complete_window_end TIMESTAMPTZ; BEGIN window_seconds := NEW.bucket_duration_minutes * 60; current_complete_window_end := to_timestamp(floor(extract(epoch FROM now()) / window_seconds) * window_seconds); IF NEW.bucket_duration_minutes <= 0 OR 1440 % NEW.bucket_duration_minutes <> 0 THEN RAISE EXCEPTION 'duration must divide day'; END IF; IF mod(extract(epoch FROM NEW.source_window_start)::BIGINT, window_seconds) <> 0 THEN RAISE EXCEPTION 'window alignment'; END IF; IF NEW.source_window_end <> NEW.source_window_start + (NEW.bucket_duration_minutes * interval '1 minute') THEN RAISE EXCEPTION 'duration mismatch'; END IF; IF NEW.source_window_end > current_complete_window_end THEN RAISE EXCEPTION 'current partial window'; END IF; RETURN NEW; END $$;
    CREATE TRIGGER api_compatibility_observation_complete_window_check BEFORE INSERT OR UPDATE ON api_compatibility_observation FOR EACH ROW EXECUTE FUNCTION validate_api_compatibility_observation_window();
    CREATE TABLE eas_rollout_record (rollout_id UUID PRIMARY KEY, app TEXT NOT NULL, platform TEXT NOT NULL, channel TEXT NOT NULL, runtime_version TEXT NOT NULL, native_version TEXT NOT NULL, branch_name TEXT NOT NULL, eas_update_group_id TEXT NOT NULL, commit_sha TEXT NOT NULL, current_state TEXT NOT NULL, current_percentage INTEGER NOT NULL, active_decision_id UUID, expected_version BIGINT NOT NULL, created_at TIMESTAMPTZ NOT NULL, updated_at TIMESTAMPTZ NOT NULL, CONSTRAINT eas_rollout_record_active_decision_required_check CHECK (current_state = 'planned' OR active_decision_id IS NOT NULL));
    CREATE TABLE eas_rollout_decision (decision_id UUID PRIMARY KEY, rollout_id UUID NOT NULL REFERENCES eas_rollout_record(rollout_id), decision TEXT NOT NULL, from_state TEXT NOT NULL, to_state TEXT NOT NULL, from_percentage INTEGER, to_percentage INTEGER, eas_update_group_id TEXT NOT NULL, rollback_artifact_id TEXT, evidence JSONB NOT NULL, reason TEXT NOT NULL, idempotency_record_scope TEXT NOT NULL, idempotency_record_ref_hash TEXT NOT NULL, approved_by_actor_id UUID NOT NULL, audit_event_id UUID NOT NULL REFERENCES api_audit_log(id), created_at TIMESTAMPTZ NOT NULL);
    CREATE TABLE eas_rollout_monitor_evidence (idempotency_key TEXT PRIMARY KEY, rollout_id UUID NOT NULL REFERENCES eas_rollout_record(rollout_id), app TEXT NOT NULL, platform TEXT NOT NULL, channel TEXT NOT NULL, runtime_version TEXT NOT NULL, window_start TIMESTAMPTZ NOT NULL, window_end TIMESTAMPTZ NOT NULL, crash_free_sessions_percent NUMERIC(6,3) NOT NULL, api_error_rate_percent NUMERIC(6,3) NOT NULL, version_policy_error_rate_percent NUMERIC(6,3) NOT NULL, update_failure_rate_percent NUMERIC(6,3) NOT NULL, support_spike_count INTEGER NOT NULL, minimum_crash_free_sessions_percent NUMERIC(6,3) NOT NULL, maximum_api_error_rate_percent NUMERIC(6,3) NOT NULL, maximum_version_policy_error_rate_percent NUMERIC(6,3) NOT NULL, maximum_update_failure_rate_percent NUMERIC(6,3) NOT NULL, maximum_support_spike_count INTEGER NOT NULL, can_increase BOOLEAN NOT NULL, block_reasons TEXT[] NOT NULL, consecutive_breach_duration_ms BIGINT NOT NULL, alert_release_threshold_exceeded BOOLEAN NOT NULL, idempotency_scope TEXT NOT NULL);
    ALTER TABLE eas_rollout_decision ADD CONSTRAINT eas_rollout_decision_production_percent_check CHECK (decision NOT IN ('start_production_rollout', 'increase_rollout', 'freeze_rollout', 'mark_production_active') OR (from_percentage IS NOT NULL AND to_percentage IS NOT NULL));
    ALTER TABLE eas_rollout_decision ADD CONSTRAINT eas_rollout_decision_rollout_decision_unique UNIQUE (rollout_id, decision_id);
    ALTER TABLE eas_rollout_record ADD CONSTRAINT eas_rollout_record_active_decision_fkey FOREIGN KEY (rollout_id, active_decision_id) REFERENCES eas_rollout_decision(rollout_id, decision_id);
    CREATE FUNCTION validate_eas_rollout_decision_transition() RETURNS trigger LANGUAGE plpgsql AS $$ DECLARE rollout_state TEXT; BEGIN SELECT current_state INTO rollout_state FROM eas_rollout_record WHERE rollout_id = NEW.rollout_id; IF NEW.from_state <> rollout_state THEN RAISE EXCEPTION 'state mismatch'; END IF; IF NEW.decision = 'publish_staging' AND NEW.from_state = 'planned' AND NEW.to_state = 'staging_published' THEN RETURN NEW; END IF; IF NEW.decision = 'start_production_rollout' AND NEW.from_state = 'staging_published' AND NEW.to_state = 'production_rollout_started' THEN RETURN NEW; END IF; IF NEW.decision = 'increase_rollout' AND NEW.from_state = 'production_rollout_started' AND NEW.to_state = 'production_rollout_increased' THEN RETURN NEW; END IF; IF NEW.decision = 'mark_production_active' AND NEW.from_state = 'production_rollout_increased' AND NEW.to_state = 'production_active' THEN RETURN NEW; END IF; RAISE EXCEPTION 'bad transition'; END $$;
    CREATE TRIGGER eas_rollout_decision_transition_check BEFORE INSERT ON eas_rollout_decision FOR EACH ROW EXECUTE FUNCTION validate_eas_rollout_decision_transition();
    CREATE FUNCTION prevent_eas_rollout_decision_mutation() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF TG_OP = 'DELETE' THEN RAISE EXCEPTION 'append only'; END IF; RAISE EXCEPTION 'append only'; END $$;
    CREATE TRIGGER eas_rollout_decision_append_only BEFORE UPDATE OR DELETE ON eas_rollout_decision FOR EACH ROW EXECUTE FUNCTION prevent_eas_rollout_decision_mutation();
    CREATE FUNCTION prevent_api_audit_log_mutation() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'audit append only'; END $$;
    CREATE TRIGGER api_audit_log_append_only BEFORE UPDATE OR DELETE ON api_audit_log FOR EACH ROW EXECUTE FUNCTION prevent_api_audit_log_mutation();
    CREATE FUNCTION validate_eas_rollout_record_active_decision() RETURNS trigger LANGUAGE plpgsql AS $$ DECLARE decision_to_state TEXT; decision_to_percentage INTEGER; decision_audit_event_id UUID; BEGIN IF NEW.current_state = 'planned' AND NEW.active_decision_id IS NULL THEN RETURN NEW; END IF; IF NEW.current_state <> 'planned' AND NEW.active_decision_id IS NULL THEN RAISE EXCEPTION 'active decision required'; END IF; SELECT to_state, to_percentage, audit_event_id INTO decision_to_state, decision_to_percentage, decision_audit_event_id FROM eas_rollout_decision WHERE rollout_id = NEW.rollout_id AND decision_id = NEW.active_decision_id; IF decision_to_state IS NULL THEN RAISE EXCEPTION 'missing decision'; END IF; IF decision_audit_event_id IS NULL THEN RAISE EXCEPTION 'audit evidence required'; END IF; IF NEW.current_state <> decision_to_state THEN RAISE EXCEPTION 'state mismatch'; END IF; IF decision_to_percentage IS NOT NULL AND NEW.current_percentage <> decision_to_percentage THEN RAISE EXCEPTION 'percentage mismatch'; END IF; IF TG_OP = 'UPDATE' AND decision_to_percentage IS NULL AND NEW.current_percentage <> OLD.current_percentage THEN RAISE EXCEPTION 'percentage evidence required'; END IF; RETURN NEW; END $$;
    CREATE TRIGGER eas_rollout_record_active_decision_match_check BEFORE INSERT OR UPDATE ON eas_rollout_record FOR EACH ROW EXECUTE FUNCTION validate_eas_rollout_record_active_decision();

    INSERT INTO api_namespace_registry (path_prefix, owner_spec_id, owner_team, surface, allowed_callers, allowed_template_values, status)
    VALUES
      ('/v1/customer', 'V2-050', 'Customer Commerce', 'customer', ARRAY['customer'], '{}'::jsonb, 'active'),
      ('/v1/operator', 'V2-050', 'Store Operations', 'operator', ARRAY['operator'], '{}'::jsonb, 'active'),
      ('/v1/owner', 'V2-050', 'Owner Portal', 'owner', ARRAY['owner'], '{}'::jsonb, 'active'),
      ('/v1/admin', 'V2-050', 'Platform Admin', 'admin', ARRAY['admin'], '{}'::jsonb, 'active'),
      ('/v1/auth', 'V2-026', 'Auth', 'auth', ARRAY['public'], '{}'::jsonb, 'active'),
      ('/v1/catalog', 'V2-024/V2-025/V2-018', 'Catalog', 'customer', ARRAY['customer-app'], '{}'::jsonb, 'active'),
      ('/v1/picker', 'V2-016', 'Store Operations', 'mobile', ARRAY['picker-app'], '{}'::jsonb, 'active'),
      ('/v1/rider', 'V2-015/V2-028', 'Delivery Operations', 'mobile', ARRAY['rider-app'], '{}'::jsonb, 'active'),
      ('/v1/mobile/customer', 'V2-010', 'Mobile Platform', 'mobile', ARRAY['customer-app'], '{}'::jsonb, 'active'),
      ('/v1/mobile/picker', 'V2-016', 'Mobile Platform', 'mobile', ARRAY['picker-app'], '{}'::jsonb, 'active'),
      ('/v1/mobile/rider', 'V2-015', 'Mobile Platform', 'mobile', ARRAY['rider-app'], '{}'::jsonb, 'active'),
      ('/v1/web/{surface}', 'V2-050', 'Web Platform', 'web', ARRAY['web'], '{"surface":["operator","admin","owner","customer-web","onboarding"]}'::jsonb, 'active'),
      ('/v1/webhooks/{provider}', 'V2-050', 'Provider Integrations', 'webhook', ARRAY['provider'], '{"provider":["razorpay","msg91","eas","storefront-test"]}'::jsonb, 'active'),
      ('/v1/_meta', 'V2-050', 'API Platform', 'meta', ARRAY['public'], '{}'::jsonb, 'active'),
      ('/v1/openapi.json', 'V2-004', 'API Platform', 'meta', ARRAY['public'], '{}'::jsonb, 'active');
    INSERT INTO api_route_version (route_pattern, method, api_major, schema_version, status)
    VALUES
      ('/v1/_meta/version-policy', 'GET', 1, '1.0.0', 'active'),
      ('/v1/_meta/routes', 'GET', 1, '1.0.0', 'active'),
      ('/v1/_meta/api-namespaces', 'GET', 1, '1.0.0', 'active'),
      ('/v1/_meta/support/blocked-client', 'GET', 1, '1.0.0', 'active');
  `;
}
