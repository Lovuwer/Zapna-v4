-- +goose Up
-- +goose StatementBegin
DO $migration$
DECLARE
  runtime_role record;
  runtime_oid oid;
BEGIN
  BEGIN
    runtime_oid := to_regrole('zapna_core_runtime');
  EXCEPTION WHEN undefined_object THEN
    RAISE EXCEPTION 'V2-035 requires V2-004-provisioned zapna_core_runtime';
  END;
  SELECT rolcanlogin, rolsuper, rolbypassrls, rolcreaterole, rolreplication
  INTO runtime_role
  FROM pg_catalog.pg_roles
  WHERE oid = runtime_oid;
  IF NOT FOUND OR runtime_role.rolcanlogin OR runtime_role.rolsuper
    OR runtime_role.rolbypassrls OR runtime_role.rolcreaterole
    OR runtime_role.rolreplication
  THEN
    RAISE EXCEPTION 'zapna_core_runtime must remain NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEROLE NOREPLICATION';
  END IF;
END
$migration$;
-- +goose StatementEnd

CREATE TABLE public.mapping_run (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  mapping_run_id uuid NOT NULL,
  parse_run_id uuid NOT NULL,
  import_kind text NOT NULL,
  sample_hash text NOT NULL,
  input_snapshot_hash text NOT NULL,
  deterministic_rules_version text NOT NULL,
  provider_key text NOT NULL,
  model_id text,
  response_schema_version text NOT NULL,
  provider_outcome text NOT NULL DEFAULT 'not_requested',
  provider_result_hash text,
  state text NOT NULL DEFAULT 'created',
  state_version bigint NOT NULL DEFAULT 1,
  created_by_actor_id uuid NOT NULL,
  provider_attempt_id uuid,
  provider_lease_expires_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, mapping_run_id),
  CONSTRAINT mapping_run_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT mapping_run_parse_run_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id)
    REFERENCES public.stock_import_parse_run (tenant_id, store_id, outlet_id, parse_run_id),
  CONSTRAINT mapping_run_import_kind_check
    CHECK (import_kind IN ('stock_sheet', 'fresh_produce_sheet')),
  CONSTRAINT mapping_run_hashes_check CHECK (
    sample_hash ~ '^sha256:[0-9a-f]{64}$'
    AND input_snapshot_hash ~ '^sha256:[0-9a-f]{64}$'
    AND (provider_result_hash IS NULL OR provider_result_hash ~ '^sha256:[0-9a-f]{64}$')
  ),
  CONSTRAINT mapping_run_versions_check CHECK (
    deterministic_rules_version = 'v2-035-deterministic-v1'
    AND response_schema_version = 'v2-035-mapping-output-v1'
    AND state_version >= 1
  ),
  CONSTRAINT mapping_run_provider_check CHECK (
    provider_key IN ('none', 'fake', 'gemini')
    AND provider_outcome IN ('not_requested', 'suggested', 'unavailable', 'rejected', 'timed_out')
    AND (
      (provider_key = 'none' AND model_id IS NULL)
      OR (provider_key <> 'none' AND length(btrim(model_id)) BETWEEN 1 AND 128)
    )
  ),
  CONSTRAINT mapping_run_state_check CHECK (state IN (
    'created', 'deterministic_suggested', 'provider_pending',
    'provider_suggested', 'review_ready', 'failed_schema',
    'failed_provider', 'rejected_suspicious', 'cancelled', 'expired'
  )),
  CONSTRAINT mapping_run_provider_result_check CHECK (
    (provider_outcome = 'suggested' AND provider_result_hash IS NOT NULL)
    OR (provider_outcome <> 'suggested' AND provider_result_hash IS NULL)
  ),
  CONSTRAINT mapping_run_provider_lease_check CHECK (
    (provider_attempt_id IS NULL AND provider_lease_expires_at IS NULL)
    OR (
      provider_attempt_id IS NOT NULL
      AND provider_lease_expires_at IS NOT NULL
      AND state = 'provider_pending'
    )
  )
);

CREATE UNIQUE INDEX mapping_run_id_unique
  ON public.mapping_run (mapping_run_id);
CREATE INDEX mapping_run_parse_lookup
  ON public.mapping_run (
    tenant_id, store_id, outlet_id, parse_run_id, created_at, mapping_run_id
  );
CREATE INDEX mapping_run_provider_recovery
  ON public.mapping_run (
    tenant_id, state, provider_lease_expires_at, created_at, mapping_run_id
  )
  WHERE state = 'provider_pending';

CREATE TABLE public.mapping_suggestion (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  mapping_run_id uuid NOT NULL,
  parse_run_id uuid NOT NULL,
  suggestion_id uuid NOT NULL,
  suggestion_key text NOT NULL,
  provider_key text NOT NULL,
  provider_result_hash text,
  suggestion_type text NOT NULL,
  source_ref_kind text NOT NULL,
  source_column_index integer,
  staged_row_id uuid,
  target_field text,
  suggested_value text,
  confidence integer NOT NULL,
  reason_code text NOT NULL,
  review_state text NOT NULL DEFAULT 'suggested',
  reviewed_by_actor_id uuid,
  version bigint NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (
    tenant_id, store_id, outlet_id, mapping_run_id, suggestion_id
  ),
  CONSTRAINT mapping_suggestion_run_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, mapping_run_id)
    REFERENCES public.mapping_run (tenant_id, store_id, outlet_id, mapping_run_id),
  CONSTRAINT mapping_suggestion_parse_run_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id)
    REFERENCES public.stock_import_parse_run (tenant_id, store_id, outlet_id, parse_run_id),
  CONSTRAINT mapping_suggestion_staged_row_fkey
    FOREIGN KEY (
      tenant_id, store_id, outlet_id, parse_run_id, staged_row_id
    )
    REFERENCES public.stock_import_staged_row (
      tenant_id, store_id, outlet_id, parse_run_id, staged_row_id
    ),
  CONSTRAINT mapping_suggestion_key_check
    CHECK (suggestion_key ~ '^sha256:[0-9a-f]{64}$'),
  CONSTRAINT mapping_suggestion_provider_check CHECK (
    provider_key IN ('none', 'fake', 'gemini')
    AND (
      (provider_key = 'none' AND provider_result_hash IS NULL)
      OR (
        provider_key <> 'none'
        AND provider_result_hash ~ '^sha256:[0-9a-f]{64}$'
      )
    )
  ),
  CONSTRAINT mapping_suggestion_type_check CHECK (suggestion_type IN (
    'column_mapping', 'row_warning', 'display_name', 'category', 'pack_uom'
  )),
  CONSTRAINT mapping_suggestion_source_ref_check CHECK (
    (
      source_ref_kind = 'column'
      AND source_column_index >= 1
      AND staged_row_id IS NULL
    )
    OR (
      source_ref_kind = 'staged_row'
      AND source_column_index IS NULL
      AND staged_row_id IS NOT NULL
    )
  ),
  CONSTRAINT mapping_suggestion_target_check CHECK (
    target_field IS NULL OR target_field IN (
      'item_code', 'barcode', 'display_name', 'brand', 'category',
      'pack_size', 'unit', 'mrp_paise', 'selling_price_paise',
      'stock_quantity', 'tax_hints', 'active_marker', 'image_reference'
    )
  ),
  CONSTRAINT mapping_suggestion_confidence_check
    CHECK (confidence BETWEEN 0 AND 100),
  CONSTRAINT mapping_suggestion_reason_check
    CHECK (reason_code ~ '^[a-z][a-z0-9_.-]{2,127}$'),
  CONSTRAINT mapping_suggestion_review_check CHECK (
    review_state IN ('suggested', 'accepted', 'edited', 'rejected', 'expired')
    AND (
      (review_state IN ('suggested', 'expired') AND reviewed_by_actor_id IS NULL)
      OR (
        review_state IN ('accepted', 'edited', 'rejected')
        AND reviewed_by_actor_id IS NOT NULL
      )
    )
    AND version >= 1
  ),
  CONSTRAINT mapping_suggestion_value_check
    CHECK (suggested_value IS NULL OR length(suggested_value) BETWEEN 1 AND 256)
);

CREATE UNIQUE INDEX mapping_suggestion_key_unique
  ON public.mapping_suggestion (
    tenant_id, store_id, outlet_id, mapping_run_id, suggestion_key
  );
CREATE INDEX mapping_suggestion_review_page
  ON public.mapping_suggestion (
    tenant_id, store_id, outlet_id, mapping_run_id,
    review_state, created_at, suggestion_id
  );

CREATE TABLE public.mapping_profile (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  mapping_profile_id uuid NOT NULL,
  parse_run_id uuid NOT NULL,
  import_kind text NOT NULL,
  profile_version bigint NOT NULL,
  field_map_json jsonb NOT NULL,
  created_from_run_id uuid NOT NULL,
  approved_by_actor_id uuid,
  state text NOT NULL DEFAULT 'candidate',
  state_version bigint NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (
    tenant_id, store_id, outlet_id, mapping_profile_id
  ),
  CONSTRAINT mapping_profile_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT mapping_profile_parse_run_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id)
    REFERENCES public.stock_import_parse_run (tenant_id, store_id, outlet_id, parse_run_id),
  CONSTRAINT mapping_profile_run_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, created_from_run_id)
    REFERENCES public.mapping_run (tenant_id, store_id, outlet_id, mapping_run_id),
  CONSTRAINT mapping_profile_kind_check
    CHECK (import_kind IN ('stock_sheet', 'fresh_produce_sheet')),
  CONSTRAINT mapping_profile_version_check
    CHECK (profile_version >= 1 AND state_version >= 1),
  CONSTRAINT mapping_profile_field_map_check
    CHECK (jsonb_typeof(field_map_json) = 'object'),
  CONSTRAINT mapping_profile_state_check CHECK (
    state IN ('candidate', 'approved', 'active', 'superseded', 'revoked', 'expired')
    AND (
      (state = 'candidate' AND approved_by_actor_id IS NULL)
      OR (state <> 'candidate' AND approved_by_actor_id IS NOT NULL)
    )
  )
);

CREATE UNIQUE INDEX mapping_profile_kind_version_unique
  ON public.mapping_profile (
    tenant_id, store_id, outlet_id, import_kind, profile_version
  );
CREATE UNIQUE INDEX mapping_profile_one_active_per_kind
  ON public.mapping_profile (tenant_id, store_id, outlet_id, import_kind)
  WHERE state = 'active';

CREATE TABLE public.mapping_guard_policy (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  guard_key text NOT NULL,
  enabled boolean NOT NULL DEFAULT false,
  updated_by_actor_id text NOT NULL DEFAULT 'service:mapping-bootstrap',
  version bigint NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, guard_key),
  CONSTRAINT mapping_guard_policy_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT mapping_guard_policy_key_check CHECK (guard_key IN (
    'mapping.suggestions.enabled',
    'mapping.gemini.enabled',
    'mapping.profile.activation.enabled',
    'mapping.emergency_stop'
  )),
  CONSTRAINT mapping_guard_policy_actor_check
    CHECK (length(btrim(updated_by_actor_id)) BETWEEN 3 AND 160),
  CONSTRAINT mapping_guard_policy_version_check CHECK (version >= 1)
);

CREATE INDEX mapping_guard_policy_lookup
  ON public.mapping_guard_policy (
    tenant_id, store_id, outlet_id, guard_key, enabled
  );

-- Existing outlets deliberately have no implicit enabled rows. The left-join
-- guard query treats absence as disabled. New outlets receive the same exact
-- fail-closed defaults in their tenant-scoped creation transaction.
-- +goose StatementBegin
CREATE FUNCTION public.seed_mapping_guards_for_outlet()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $function$
BEGIN
  INSERT INTO public.mapping_guard_policy (
    tenant_id, store_id, outlet_id, guard_key, enabled
  )
  SELECT NEW.tenant_id, NEW.store_id, NEW.outlet_id, guard.guard_key, false
  FROM (VALUES
    ('mapping.suggestions.enabled'),
    ('mapping.gemini.enabled'),
    ('mapping.profile.activation.enabled'),
    ('mapping.emergency_stop')
  ) AS guard(guard_key)
  ON CONFLICT (tenant_id, store_id, outlet_id, guard_key) DO NOTHING;
  RETURN NEW;
END
$function$;
-- +goose StatementEnd

CREATE TRIGGER outlet_seed_mapping_guards
AFTER INSERT ON public.outlet
FOR EACH ROW EXECUTE FUNCTION public.seed_mapping_guards_for_outlet();

-- +goose StatementBegin
CREATE FUNCTION public.protect_mapping_run_lifecycle()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $function$
BEGIN
  IF TG_OP = 'INSERT' THEN
    IF NEW.state <> 'created' OR NEW.state_version <> 1
      OR NEW.provider_result_hash IS NOT NULL
      OR NEW.provider_attempt_id IS NOT NULL
      OR NEW.provider_lease_expires_at IS NOT NULL
    THEN
      RAISE EXCEPTION 'mapping_run must start in created version one'
        USING ERRCODE = '55000';
    END IF;
    RETURN NEW;
  END IF;

  IF NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
    OR NEW.store_id IS DISTINCT FROM OLD.store_id
    OR NEW.outlet_id IS DISTINCT FROM OLD.outlet_id
    OR NEW.mapping_run_id IS DISTINCT FROM OLD.mapping_run_id
    OR NEW.parse_run_id IS DISTINCT FROM OLD.parse_run_id
    OR NEW.import_kind IS DISTINCT FROM OLD.import_kind
    OR NEW.sample_hash IS DISTINCT FROM OLD.sample_hash
    OR NEW.input_snapshot_hash IS DISTINCT FROM OLD.input_snapshot_hash
    OR NEW.deterministic_rules_version IS DISTINCT FROM OLD.deterministic_rules_version
    OR NEW.provider_key IS DISTINCT FROM OLD.provider_key
    OR NEW.model_id IS DISTINCT FROM OLD.model_id
    OR NEW.response_schema_version IS DISTINCT FROM OLD.response_schema_version
    OR NEW.created_by_actor_id IS DISTINCT FROM OLD.created_by_actor_id
    OR NEW.created_at IS DISTINCT FROM OLD.created_at
  THEN
    RAISE EXCEPTION 'mapping_run immutable identity or lineage changed'
      USING ERRCODE = '55000';
  END IF;
  IF NEW.state_version <> OLD.state_version + 1
    OR NEW.updated_at IS NOT DISTINCT FROM OLD.updated_at
  THEN
    RAISE EXCEPTION 'mapping_run state version must increment exactly once'
      USING ERRCODE = '55000';
  END IF;
  IF NEW.state IS DISTINCT FROM OLD.state AND NOT (
    (OLD.state = 'created' AND NEW.state = 'deterministic_suggested')
    OR (
      OLD.state = 'deterministic_suggested'
      AND NEW.state IN ('provider_pending', 'review_ready', 'cancelled', 'expired')
    )
    OR (
      OLD.state = 'provider_pending'
      AND NEW.state IN (
        'provider_suggested', 'review_ready', 'failed_schema',
        'failed_provider', 'rejected_suspicious', 'cancelled', 'expired'
      )
    )
    OR (OLD.state = 'provider_suggested' AND NEW.state IN ('review_ready', 'expired'))
  ) THEN
    RAISE EXCEPTION 'illegal mapping_run transition % -> %', OLD.state, NEW.state
      USING ERRCODE = '55000';
  END IF;
  IF NEW.provider_result_hash IS DISTINCT FROM OLD.provider_result_hash
    AND NOT (
      OLD.state = 'provider_pending'
      AND NEW.state = 'provider_suggested'
      AND NEW.provider_outcome = 'suggested'
    )
  THEN
    RAISE EXCEPTION 'mapping provider result can only be assigned atomically'
      USING ERRCODE = '55000';
  END IF;
  RETURN NEW;
END
$function$;
-- +goose StatementEnd

CREATE TRIGGER mapping_run_lifecycle_guard
BEFORE INSERT OR UPDATE ON public.mapping_run
FOR EACH ROW EXECUTE FUNCTION public.protect_mapping_run_lifecycle();

CREATE POLICY mapping_run_tenant_isolation ON public.mapping_run
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );
CREATE POLICY mapping_run_platform_worker_resolve_select ON public.mapping_run
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:v2-035-mapping-worker'
    AND current_setting('app.platform_action', true) =
      'v2_035_mapping_run_resolve'
    AND current_setting('app.mapping_run_id', true) = mapping_run_id::text
  );
CREATE POLICY mapping_suggestion_tenant_isolation ON public.mapping_suggestion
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
CREATE POLICY mapping_guard_policy_tenant_isolation ON public.mapping_guard_policy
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
BEGIN
  BEGIN
    configured_tenant_id :=
      NULLIF(current_setting('app.tenant_id', true), '')::uuid;
    configured_mapping_run_id :=
      NULLIF(current_setting('app.mapping_run_id', true), '')::uuid;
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
    OR configured_mapping_run_id IS DISTINCT FROM p_mapping_run_id
  THEN
    RAISE EXCEPTION 'exact runtime platform authority required for mapping worker resolution'
      USING ERRCODE = '42501';
  END IF;

  RETURN QUERY
  SELECT run.tenant_id, run.store_id, run.outlet_id, run.mapping_run_id
  FROM public.mapping_run AS run
  WHERE run.mapping_run_id = p_mapping_run_id;
END
$function$;
-- +goose StatementEnd

REVOKE ALL ON public.mapping_run FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON public.mapping_suggestion FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON public.mapping_profile FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON public.mapping_guard_policy FROM PUBLIC, zapna_core_runtime;

GRANT SELECT, INSERT ON public.mapping_run TO zapna_core_runtime;
GRANT UPDATE (
  state, state_version, provider_outcome, provider_result_hash,
  provider_attempt_id, provider_lease_expires_at, updated_at
) ON public.mapping_run TO zapna_core_runtime;
GRANT SELECT, INSERT ON public.mapping_suggestion TO zapna_core_runtime;
GRANT UPDATE (
  review_state, reviewed_by_actor_id, suggested_value, version, updated_at
) ON public.mapping_suggestion TO zapna_core_runtime;
GRANT SELECT, INSERT ON public.mapping_profile TO zapna_core_runtime;
GRANT UPDATE (
  state, approved_by_actor_id, state_version, updated_at
) ON public.mapping_profile TO zapna_core_runtime;
GRANT SELECT, INSERT ON public.mapping_guard_policy TO zapna_core_runtime;
GRANT UPDATE (
  enabled, updated_by_actor_id, version, updated_at
) ON public.mapping_guard_policy TO zapna_core_runtime;

REVOKE ALL ON FUNCTION public.seed_mapping_guards_for_outlet()
  FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON FUNCTION public.protect_mapping_run_lifecycle()
  FROM PUBLIC, zapna_core_runtime;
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
