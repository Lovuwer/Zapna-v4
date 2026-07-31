-- +goose Up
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
  created_by_actor_id text NOT NULL,
  provider_attempt_id uuid,
  provider_lease_expires_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, mapping_run_id),
  CONSTRAINT mapping_run_identity_parse_unique
    UNIQUE (
      tenant_id, store_id, outlet_id, mapping_run_id, parse_run_id
    ),
  CONSTRAINT mapping_run_identity_parse_kind_unique
    UNIQUE (
      tenant_id, store_id, outlet_id, mapping_run_id, parse_run_id,
      import_kind
    ),
  CONSTRAINT mapping_run_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES public.outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT mapping_run_parse_run_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id)
    REFERENCES public.stock_import_parse_run (
      tenant_id, store_id, outlet_id, parse_run_id
    ),
  CONSTRAINT mapping_run_import_kind_check
    CHECK (import_kind IN ('stock_sheet', 'fresh_produce_sheet')),
  CONSTRAINT mapping_run_hashes_check CHECK (
    sample_hash ~ '^sha256:[0-9a-f]{64}$'
    AND input_snapshot_hash ~ '^sha256:[0-9a-f]{64}$'
    AND (
      provider_result_hash IS NULL
      OR provider_result_hash ~ '^sha256:[0-9a-f]{64}$'
    )
  ),
  CONSTRAINT mapping_run_versions_check CHECK (
    deterministic_rules_version = 'v2-035-deterministic-v1'
    AND response_schema_version = 'v2-035-mapping-output-v1'
    AND state_version >= 1
  ),
  CONSTRAINT mapping_run_provider_check CHECK (
    provider_key IN ('none', 'fake', 'gemini')
    AND provider_outcome IN (
      'not_requested', 'suggested', 'unavailable', 'rejected', 'timed_out'
    )
    AND (
      (provider_key = 'none' AND model_id IS NULL)
      OR (
        provider_key <> 'none'
        AND length(model_id) BETWEEN 1 AND 128
        AND model_id = btrim(model_id)
        AND model_id !~ '[[:cntrl:]]'
      )
    )
  ),
  CONSTRAINT mapping_run_state_check CHECK (state IN (
    'created', 'deterministic_suggested', 'provider_pending',
    'provider_suggested', 'review_ready', 'failed_schema',
    'failed_provider', 'rejected_suspicious', 'cancelled', 'expired'
  )),
  CONSTRAINT mapping_run_created_actor_check CHECK (
    created_by_actor_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    OR created_by_actor_id ~ '^(service|worker|owner|manager|operator|tenant_member|platform_member|human):[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'
  ),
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
  ),
  CONSTRAINT mapping_run_lifecycle_check CHECK (
    (
      state IN ('created', 'deterministic_suggested')
      AND provider_outcome = 'not_requested'
      AND provider_result_hash IS NULL
      AND provider_attempt_id IS NULL
      AND provider_lease_expires_at IS NULL
    )
    OR (
      state = 'provider_pending'
      AND provider_key <> 'none'
      AND provider_outcome = 'not_requested'
      AND provider_result_hash IS NULL
    )
    OR (
      state = 'provider_suggested'
      AND provider_key <> 'none'
      AND provider_outcome = 'suggested'
      AND provider_result_hash IS NOT NULL
      AND provider_attempt_id IS NULL
      AND provider_lease_expires_at IS NULL
    )
    OR (
      state = 'review_ready'
      AND (
        (
          provider_key = 'none'
          AND provider_outcome = 'not_requested'
          AND provider_result_hash IS NULL
        )
        OR (
          provider_key <> 'none'
          AND provider_outcome IN ('unavailable', 'timed_out')
          AND provider_result_hash IS NULL
        )
        OR (
          provider_key <> 'none'
          AND provider_outcome = 'suggested'
          AND provider_result_hash IS NOT NULL
        )
      )
      AND provider_attempt_id IS NULL
      AND provider_lease_expires_at IS NULL
    )
    OR (
      state = 'failed_schema'
      AND provider_key <> 'none'
      AND provider_outcome = 'rejected'
      AND provider_result_hash IS NULL
      AND provider_attempt_id IS NULL
      AND provider_lease_expires_at IS NULL
    )
    OR (
      state = 'failed_provider'
      AND provider_key <> 'none'
      AND provider_outcome = 'unavailable'
      AND provider_result_hash IS NULL
      AND provider_attempt_id IS NULL
      AND provider_lease_expires_at IS NULL
    )
    OR (
      state = 'rejected_suspicious'
      AND provider_key <> 'none'
      AND provider_outcome = 'rejected'
      AND provider_result_hash IS NULL
      AND provider_attempt_id IS NULL
      AND provider_lease_expires_at IS NULL
    )
    OR (
      state IN ('cancelled', 'expired')
      AND provider_outcome <> 'suggested'
      AND provider_result_hash IS NULL
      AND provider_attempt_id IS NULL
      AND provider_lease_expires_at IS NULL
    )
  ),
  CONSTRAINT mapping_run_timestamps_check
    CHECK (updated_at >= created_at)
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
  reviewed_by_actor_id text,
  version bigint NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (
    tenant_id, store_id, outlet_id, mapping_run_id, suggestion_id
  ),
  CONSTRAINT mapping_suggestion_run_fkey
    FOREIGN KEY (
      tenant_id, store_id, outlet_id, mapping_run_id, parse_run_id
    )
    REFERENCES public.mapping_run (
      tenant_id, store_id, outlet_id, mapping_run_id, parse_run_id
    ),
  CONSTRAINT mapping_suggestion_parse_run_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, parse_run_id)
    REFERENCES public.stock_import_parse_run (
      tenant_id, store_id, outlet_id, parse_run_id
    ),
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
  CONSTRAINT mapping_suggestion_reason_check CHECK (reason_code IN (
    'header_dictionary_exact_v1',
    'header_dictionary_ambiguous_v1',
    'fresh_produce_mrp_optional_v1',
    'normalized_candidate_v1',
    'parser_warning_v1',
    'provider_header_match_v1',
    'provider_header_ambiguous_v1',
    'provider_row_suspicious_v1',
    'provider_normalized_value_v1'
  )),
  CONSTRAINT mapping_suggestion_review_check CHECK (
    review_state IN ('suggested', 'accepted', 'edited', 'rejected', 'expired')
    AND (
      (
        review_state IN ('suggested', 'expired')
        AND reviewed_by_actor_id IS NULL
      )
      OR (
        review_state IN ('accepted', 'edited', 'rejected')
        AND reviewed_by_actor_id IS NOT NULL
      )
    )
    AND version >= 1
  ),
  CONSTRAINT mapping_suggestion_reviewed_actor_check CHECK (
    reviewed_by_actor_id IS NULL
    OR reviewed_by_actor_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    OR reviewed_by_actor_id ~ '^(service|worker|owner|manager|operator|tenant_member|platform_member|human):[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'
  ),
  CONSTRAINT mapping_suggestion_typed_value_check CHECK (
    (
      suggestion_type = 'column_mapping'
      AND source_ref_kind = 'column'
      AND target_field IS NOT NULL
      AND suggested_value IS NULL
    )
    OR (
      suggestion_type = 'row_warning'
      AND source_ref_kind = 'staged_row'
      AND target_field IS NULL
      AND suggested_value IS NULL
    )
    OR (
      suggestion_type = 'display_name'
      AND source_ref_kind = 'staged_row'
      AND target_field = 'display_name'
      AND length(suggested_value) BETWEEN 1 AND 512
    )
    OR (
      suggestion_type = 'category'
      AND source_ref_kind = 'staged_row'
      AND target_field = 'category'
      AND length(suggested_value) BETWEEN 1 AND 512
    )
    OR (
      suggestion_type = 'pack_uom'
      AND source_ref_kind = 'staged_row'
      AND target_field IN ('pack_size', 'unit')
      AND length(suggested_value) BETWEEN 1 AND 512
    )
  ),
  CONSTRAINT mapping_suggestion_timestamps_check
    CHECK (updated_at >= created_at)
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
  approved_by_actor_id text,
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
    REFERENCES public.stock_import_parse_run (
      tenant_id, store_id, outlet_id, parse_run_id
    ),
  CONSTRAINT mapping_profile_run_fkey
    FOREIGN KEY (
      tenant_id, store_id, outlet_id, created_from_run_id, parse_run_id,
      import_kind
    )
    REFERENCES public.mapping_run (
      tenant_id, store_id, outlet_id, mapping_run_id, parse_run_id,
      import_kind
    ),
  CONSTRAINT mapping_profile_kind_check
    CHECK (import_kind IN ('stock_sheet', 'fresh_produce_sheet')),
  CONSTRAINT mapping_profile_version_check
    CHECK (profile_version >= 1 AND state_version >= 1),
  CONSTRAINT mapping_profile_field_map_check CHECK (
    jsonb_typeof(field_map_json) = 'object'
    AND field_map_json - ARRAY[
      'item_code', 'barcode', 'display_name', 'brand', 'category',
      'pack_size', 'unit', 'mrp_paise', 'selling_price_paise',
      'stock_quantity', 'tax_hints', 'active_marker', 'image_reference'
    ]::text[] = '{}'::jsonb
    AND NOT jsonb_path_exists(
      field_map_json,
      '$.* ? (@.type() != "string" || @ == "")'
    )
    AND field_map_json ?& ARRAY[
      'display_name', 'selling_price_paise', 'stock_quantity'
    ]::text[]
    AND (
      import_kind <> 'fresh_produce_sheet'
      OR field_map_json ?& ARRAY['pack_size', 'unit']::text[]
    )
  ),
  CONSTRAINT mapping_profile_state_check CHECK (
    state IN (
      'candidate', 'approved', 'active', 'superseded', 'revoked', 'expired'
    )
    AND (
      (
        state IN ('candidate', 'expired')
        AND approved_by_actor_id IS NULL
      )
      OR (
        state IN ('approved', 'active', 'superseded', 'revoked')
        AND approved_by_actor_id IS NOT NULL
      )
    )
  ),
  CONSTRAINT mapping_profile_approved_actor_check CHECK (
    approved_by_actor_id IS NULL
    OR approved_by_actor_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    OR approved_by_actor_id ~ '^(service|worker|owner|manager|operator|tenant_member|platform_member|human):[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'
  ),
  CONSTRAINT mapping_profile_timestamps_check
    CHECK (updated_at >= created_at)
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
    CHECK (
      updated_by_actor_id ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
      OR updated_by_actor_id ~ '^(service|worker|owner|manager|operator|tenant_member|platform_member|human):[A-Za-z0-9][A-Za-z0-9_-]{0,127}$'
    ),
  CONSTRAINT mapping_guard_policy_version_check CHECK (version >= 1),
  CONSTRAINT mapping_guard_policy_timestamps_check
    CHECK (updated_at >= created_at)
);

CREATE INDEX mapping_guard_policy_lookup
  ON public.mapping_guard_policy (
    tenant_id, store_id, outlet_id, guard_key, enabled
  );

-- A missing row is the compiled fail-closed default for every guard. Rows are
-- materialized only when an authorized configuration write sets a guard.

-- +goose StatementBegin
CREATE FUNCTION public.protect_mapping_run_lifecycle()
RETURNS trigger
LANGUAGE plpgsql
SECURITY INVOKER
SET search_path = pg_catalog, pg_temp
AS $function$
BEGIN
  IF TG_OP = 'INSERT' THEN
    IF NEW.state <> 'created'
      OR NEW.state_version <> 1
      OR NEW.provider_outcome <> 'not_requested'
      OR NEW.provider_result_hash IS NOT NULL
      OR NEW.provider_attempt_id IS NOT NULL
      OR NEW.provider_lease_expires_at IS NOT NULL
      OR NEW.updated_at < NEW.created_at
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
    OR NEW.updated_at <= OLD.updated_at
  THEN
    RAISE EXCEPTION 'mapping_run version and update time must advance'
      USING ERRCODE = '55000';
  END IF;

  IF NEW.state IS NOT DISTINCT FROM OLD.state
    AND NOT (
      NEW.state = 'provider_pending'
      AND (
        NEW.provider_attempt_id IS DISTINCT FROM OLD.provider_attempt_id
        OR NEW.provider_lease_expires_at IS DISTINCT FROM
          OLD.provider_lease_expires_at
      )
    )
  THEN
    RAISE EXCEPTION 'mapping_run same-state update is not a provider claim'
      USING ERRCODE = '55000';
  END IF;

  IF NEW.state IS DISTINCT FROM OLD.state AND NOT (
    (
      OLD.state = 'created'
      AND NEW.state = 'deterministic_suggested'
    )
    OR (
      OLD.state = 'deterministic_suggested'
      AND NEW.state IN (
        'provider_pending', 'review_ready', 'cancelled', 'expired'
      )
    )
    OR (
      OLD.state = 'provider_pending'
      AND NEW.state IN (
        'provider_suggested', 'review_ready', 'failed_schema',
        'failed_provider', 'rejected_suspicious', 'cancelled', 'expired'
      )
    )
    OR (
      OLD.state = 'provider_suggested'
      AND NEW.state IN ('review_ready', 'expired')
    )
  ) THEN
    RAISE EXCEPTION 'illegal mapping_run transition % -> %',
      OLD.state, NEW.state
      USING ERRCODE = '55000';
  END IF;

  IF NEW.provider_result_hash IS DISTINCT FROM OLD.provider_result_hash
    AND NOT (
      OLD.state = 'provider_pending'
      AND NEW.state = 'provider_suggested'
      AND NEW.provider_outcome = 'suggested'
    )
  THEN
    RAISE EXCEPTION 'mapping provider result assignment is not atomic'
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
    AND NULLIF(current_setting('app.request_id', true), '') IS NOT NULL
    AND current_setting('app.mapping_run_id', true) = mapping_run_id::text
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

REVOKE ALL ON TABLE public.mapping_run FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON TABLE public.mapping_suggestion FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON TABLE public.mapping_profile FROM PUBLIC, zapna_core_runtime;
REVOKE ALL ON TABLE public.mapping_guard_policy FROM PUBLIC, zapna_core_runtime;

GRANT SELECT, INSERT ON TABLE public.mapping_run TO zapna_core_runtime;
GRANT UPDATE (
  state, state_version, provider_outcome, provider_result_hash,
  provider_attempt_id, provider_lease_expires_at, updated_at
) ON TABLE public.mapping_run TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.mapping_suggestion TO zapna_core_runtime;
GRANT UPDATE (
  review_state, reviewed_by_actor_id, suggested_value, version, updated_at
) ON TABLE public.mapping_suggestion TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.mapping_profile TO zapna_core_runtime;
GRANT UPDATE (
  state, approved_by_actor_id, state_version, updated_at
) ON TABLE public.mapping_profile TO zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.mapping_guard_policy
  TO zapna_core_runtime;
GRANT UPDATE (
  enabled, updated_by_actor_id, version, updated_at
) ON TABLE public.mapping_guard_policy TO zapna_core_runtime;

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
