-- +goose Up
-- V2-074 requires one server-issued outlet shell for every bootstrapped
-- supermarket. Keep creation inside the existing owner-signup transaction and
-- make old completed bootstraps safe to resume after this forward migration.

ALTER TABLE public.outlet
  ADD CONSTRAINT outlet_one_per_store_unique
  UNIQUE (tenant_id, store_id);

-- The dedicated migrator deliberately cannot read tenant catalog tables.
-- Execute this one-time upgrade through a locked owner function so FORCE RLS
-- remains active and the migration never broadens the migrator's table ACLs.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.backfill_initial_owner_outlets_v2_074()
RETURNS VOID
LANGUAGE plpgsql
VOLATILE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_bootstrap RECORD;
BEGIN
  PERFORM set_config(
    'app.tenant_id',
    '00000000-0000-0000-0000-000000000000',
    true
  );
  PERFORM set_config(
    'app.actor_id',
    'service:owner-onboarding',
    true
  );
  PERFORM set_config(
    'app.platform_action',
    'owner.signup.complete',
    true
  );

  FOR v_bootstrap IN
    SELECT
      bootstrap.tenant_id,
      bootstrap.store_id,
      invitation.store_name
    FROM public.initial_owner_bootstrap AS bootstrap
    JOIN public.initial_owner_invitation AS invitation
      ON invitation.invitation_id = bootstrap.invitation_id
    ORDER BY bootstrap.tenant_id, bootstrap.store_id
  LOOP
    PERFORM set_config(
      'app.tenant_id',
      v_bootstrap.tenant_id::text,
      true
    );

    INSERT INTO public.outlet (
      tenant_id,
      store_id,
      outlet_id,
      name,
      status,
      created_at,
      updated_at
    )
    VALUES (
      v_bootstrap.tenant_id,
      v_bootstrap.store_id,
      gen_random_uuid(),
      v_bootstrap.store_name,
      'setup',
      statement_timestamp(),
      statement_timestamp()
    )
    ON CONFLICT ON CONSTRAINT outlet_one_per_store_unique DO NOTHING;

    IF NOT FOUND AND NOT EXISTS (
      SELECT 1
      FROM public.outlet AS outlet
      WHERE outlet.tenant_id = v_bootstrap.tenant_id
        AND outlet.store_id = v_bootstrap.store_id
    ) THEN
      RAISE EXCEPTION 'initial owner outlet backfill unavailable'
        USING ERRCODE = 'P0001';
    END IF;

    PERFORM set_config(
      'app.tenant_id',
      '00000000-0000-0000-0000-000000000000',
      true
    );
  END LOOP;
END
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.backfill_initial_owner_outlets_v2_074()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    ALTER FUNCTION public.backfill_initial_owner_outlets_v2_074()
      OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.backfill_initial_owner_outlets_v2_074()
      FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.backfill_initial_owner_outlets_v2_074()
      TO zapna_core_migrator;
  END IF;
END
$$;
-- +goose StatementEnd

SELECT public.backfill_initial_owner_outlets_v2_074();

REVOKE ALL ON FUNCTION public.backfill_initial_owner_outlets_v2_074()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.owner_signup_commit_with_operator_access(
  p_signup_attempt_id UUID,
  p_kratos_identity_id_hash BYTEA,
  p_request_id TEXT
)
RETURNS TABLE (
  signup_attempt_id UUID,
  owner_actor_id UUID,
  tenant_id UUID,
  store_id UUID,
  state TEXT
)
LANGUAGE plpgsql
VOLATILE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_signup_attempt_id UUID;
  v_owner_actor_id UUID;
  v_tenant_id UUID;
  v_store_id UUID;
  v_store_name TEXT;
  v_state TEXT;
  v_outlet_count INTEGER;
BEGIN
  SELECT
    committed.signup_attempt_id,
    committed.owner_actor_id,
    committed.tenant_id,
    committed.store_id,
    committed.state
  INTO
    v_signup_attempt_id,
    v_owner_actor_id,
    v_tenant_id,
    v_store_id,
    v_state
  FROM public.owner_signup_commit(
    p_signup_attempt_id,
    p_kratos_identity_id_hash,
    p_request_id
  ) AS committed;

  IF NOT FOUND OR v_state <> 'bootstrapped' THEN
    RAISE EXCEPTION 'owner signup operator access unavailable'
      USING ERRCODE = 'P0001';
  END IF;

  SELECT invitation.store_name
  INTO v_store_name
  FROM public.initial_owner_bootstrap AS bootstrap
  JOIN public.initial_owner_invitation AS invitation
    ON invitation.invitation_id = bootstrap.invitation_id
  WHERE bootstrap.signup_attempt_id = v_signup_attempt_id;

  IF NOT FOUND OR btrim(v_store_name) = '' THEN
    RAISE EXCEPTION 'owner signup outlet name unavailable'
      USING ERRCODE = 'P0001';
  END IF;

  PERFORM set_config('app.tenant_id', v_tenant_id::text, true);

  INSERT INTO public.outlet (
    tenant_id,
    store_id,
    outlet_id,
    name,
    status,
    created_at,
    updated_at
  )
  VALUES (
    v_tenant_id,
    v_store_id,
    gen_random_uuid(),
    v_store_name,
    'setup',
    statement_timestamp(),
    statement_timestamp()
  )
  ON CONFLICT ON CONSTRAINT outlet_one_per_store_unique DO NOTHING;

  SELECT count(*)
  INTO v_outlet_count
  FROM public.outlet AS outlet
  WHERE outlet.tenant_id = v_tenant_id
    AND outlet.store_id = v_store_id;

  IF v_outlet_count <> 1 THEN
    RAISE EXCEPTION 'owner signup outlet shell unavailable'
      USING ERRCODE = 'P0001';
  END IF;

  PERFORM set_config(
    'app.tenant_id',
    '00000000-0000-0000-0000-000000000000',
    true
  );

  PERFORM public.grant_initial_owner_operator_capabilities(
    v_owner_actor_id,
    v_tenant_id
  );

  RETURN QUERY
  SELECT
    v_signup_attempt_id,
    v_owner_actor_id,
    v_tenant_id,
    v_store_id,
    v_state;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.owner_signup_commit_with_operator_access(
  UUID, BYTEA, TEXT
) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.owner_signup_commit_with_operator_access(
  UUID, BYTEA, TEXT
) TO zapna_core_runtime;

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    ALTER FUNCTION public.owner_signup_commit_with_operator_access(
      UUID, BYTEA, TEXT
    ) OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.owner_signup_commit_with_operator_access(
      UUID, BYTEA, TEXT
    ) FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.owner_signup_commit_with_operator_access(
      UUID, BYTEA, TEXT
    ) TO zapna_core_runtime;
  END IF;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- Outlet identity and the one-outlet invariant are durable bootstrap
-- authorities. Reverse only through a separately reviewed forward migration.
