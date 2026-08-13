-- +goose Up
-- Wire the already-reviewed V2-071 tables into the Phase 1 runtime and grant
-- only the two delivery-window leaves used by the owner settings screen.

REVOKE ALL ON TABLE public.fulfilment_window_template
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON TABLE public.fulfilment_window_slot
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON TABLE public.fulfilment_window_booking
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
REVOKE ALL ON TABLE public.fulfilment_window_event
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

GRANT SELECT, INSERT ON TABLE public.fulfilment_window_template TO zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE ON TABLE public.fulfilment_window_slot TO zapna_core_runtime;
GRANT SELECT ON TABLE public.fulfilment_window_booking TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.fulfilment_window_event TO zapna_core_runtime;

-- New owner bootstraps receive the leaves atomically through the existing
-- owner-owned function. Runtime authorization never infers them from
-- operator.owner.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.grant_initial_owner_operator_capabilities(
  p_actor_id UUID,
  p_tenant_id UUID
)
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  v_context_action TEXT;
  v_context_actor TEXT;
  v_context_tenant UUID;
  v_previous_tenant TEXT;
  v_capability TEXT;
BEGIN
  v_context_action := current_setting('app.platform_action', true);
  v_context_actor := current_setting('app.actor_id', true);
  v_context_tenant := NULLIF(current_setting('app.tenant_id', true), '')::uuid;

  IF p_actor_id IS NULL
     OR p_tenant_id IS NULL
     OR NOT COALESCE(
       (
         (
           v_context_tenant =
             '00000000-0000-0000-0000-000000000000'::uuid
           AND v_context_actor = 'service:owner-onboarding'
           AND v_context_action = 'owner.signup.complete'
         )
         OR (
           v_context_tenant = p_tenant_id
           AND v_context_actor = p_actor_id::text
         )
       ),
       false
     ) THEN
    RAISE EXCEPTION 'initial owner capability grant binding invalid'
      USING ERRCODE = '42501';
  END IF;

  v_previous_tenant := current_setting('app.tenant_id', true);
  PERFORM set_config('app.tenant_id', p_tenant_id::text, true);

  IF NOT EXISTS (
    SELECT 1
    FROM public.auth_actor_capability AS owner_grant
    WHERE owner_grant.actor_id = p_actor_id
      AND owner_grant.tenant_id = p_tenant_id
      AND owner_grant.capability = 'operator.owner'
      AND owner_grant.source = 'tenant_membership'
      AND owner_grant.status = 'active'
      AND owner_grant.case_id IS NULL
      AND (
        owner_grant.expires_at IS NULL
        OR owner_grant.expires_at > statement_timestamp()
      )
  ) THEN
    RAISE EXCEPTION 'initial owner capability grant authority denied'
      USING ERRCODE = '42501';
  END IF;

  FOREACH v_capability IN ARRAY ARRAY[
    'import.parser.parse.start',
    'import.parser.parse.read',
    'upload.request',
    'upload.finalize.request',
    'upload.metadata_read',
    'upload.cancel',
    'mapping.run.create',
    'mapping.run.read',
    'mapping.suggestion.review',
    'mapping.profile.create',
    'mapping.profile.activate',
    'mapping.profile.read',
    'mapping.profile.revoke',
    'catalog.import.run.create',
    'catalog.import.run.read',
    'catalog.import.validate',
    'catalog.import.decision.write',
    'catalog.import.approve',
    'catalog.import.apply',
    'catalog.import.repair',
    'commercial.configuration.read',
    'commercial.configuration.activate',
    'fulfilment_windows.owner.configure',
    'fulfilment_windows.operator.read'
  ] LOOP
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
      v_capability,
      'tenant_membership',
      'active',
      statement_timestamp()
    )
    ON CONFLICT DO NOTHING;
  END LOOP;

  PERFORM set_config(
    'app.tenant_id',
    COALESCE(v_previous_tenant, ''),
    true
  );
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.grant_initial_owner_operator_capabilities(
  UUID, UUID
) FROM PUBLIC, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.grant_initial_owner_operator_capabilities(
  UUID, UUID
) TO zapna_core_runtime;

-- Existing active initial owners receive the same exact leaves through a
-- temporary owner-controlled backfill. The helper is removed in this
-- migration so it cannot become a lasting runtime authority surface.
-- +goose StatementBegin
CREATE FUNCTION public.backfill_phase1_owner_fulfilment_window_capabilities()
RETURNS VOID
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $$
DECLARE
  v_owner RECORD;
BEGIN
  PERFORM set_config(
    'app.tenant_id',
    '00000000-0000-0000-0000-000000000000',
    true
  );
  PERFORM set_config('app.actor_id', 'service:owner-onboarding', true);
  PERFORM set_config('app.platform_action', 'owner.signup.complete', true);

  FOR v_owner IN
    SELECT bootstrap.owner_actor_id AS actor_id, bootstrap.tenant_id
    FROM public.initial_owner_bootstrap AS bootstrap
    WHERE bootstrap.state = 'bootstrapped'
    ORDER BY bootstrap.tenant_id, bootstrap.owner_actor_id
  LOOP
    PERFORM public.grant_initial_owner_operator_capabilities(
      v_owner.actor_id,
      v_owner.tenant_id
    );
  END LOOP;
END;
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.backfill_phase1_owner_fulfilment_window_capabilities()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;

-- +goose StatementBegin
DO $$
BEGIN
  IF to_regrole('zapna_core_owner') IS NOT NULL THEN
    ALTER FUNCTION public.backfill_phase1_owner_fulfilment_window_capabilities()
      OWNER TO zapna_core_owner;
    REVOKE ALL ON FUNCTION public.backfill_phase1_owner_fulfilment_window_capabilities()
      FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
    GRANT EXECUTE ON FUNCTION public.backfill_phase1_owner_fulfilment_window_capabilities()
      TO zapna_core_migrator;
  END IF;
END
$$;
-- +goose StatementEnd

SELECT public.backfill_phase1_owner_fulfilment_window_capabilities();

REVOKE ALL ON FUNCTION public.backfill_phase1_owner_fulfilment_window_capabilities()
  FROM PUBLIC, zapna_core_runtime, zapna_core_migrator;
DROP FUNCTION public.backfill_phase1_owner_fulfilment_window_capabilities();

-- +goose Down
-- Runtime grants and capability evidence are forward-only pilot authority.
-- Reverse them only through a separately reviewed forward migration.
