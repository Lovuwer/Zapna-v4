-- +goose Up
CREATE UNIQUE INDEX IF NOT EXISTS auth_two_person_approval_request_target_v2029_idx
  ON auth_two_person_approval (request_id, target_hash, tenant_id, case_id, requester_actor_id);

CREATE TABLE IF NOT EXISTS upload_object (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  upload_id UUID NOT NULL,
  kind TEXT NOT NULL,
  state TEXT NOT NULL,
  original_filename TEXT NOT NULL,
  declared_content_type TEXT NOT NULL,
  detected_content_type TEXT,
  final_size_bytes BIGINT,
  content_sha256 BYTEA,
  storage_reference_envelope BYTEA NOT NULL,
  scan_state TEXT NOT NULL DEFAULT 'not_required',
  processing_state TEXT NOT NULL DEFAULT 'not_started',
  uploaded_by_actor_id UUID NOT NULL,
  work_version BIGINT NOT NULL DEFAULT 0,
  attempt_count INTEGER NOT NULL DEFAULT 0,
  lease_owner TEXT,
  lease_expires_at TIMESTAMPTZ,
  next_attempt_at TIMESTAMPTZ,
  failure_code TEXT,
  uploaded_at TIMESTAMPTZ,
  finalized_at TIMESTAMPTZ,
  ready_at TIMESTAMPTZ,
  cancelled_at TIMESTAMPTZ,
  deleted_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, upload_id),
  CONSTRAINT upload_object_scope_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT upload_object_uploaded_by_actor_fkey
    FOREIGN KEY (uploaded_by_actor_id)
    REFERENCES auth_actor_identity (actor_id),
  CONSTRAINT upload_object_kind_check
    CHECK (kind IN ('stock_sheet', 'product_image')),
  CONSTRAINT upload_object_state_check
    CHECK (state IN ('requested', 'uploaded', 'finalize_pending', 'scan_queued', 'scanning', 'processing', 'ready', 'cancelled', 'failed_validation', 'failed_processing', 'quarantined', 'deleted')),
  CONSTRAINT upload_object_scan_state_check
    CHECK (scan_state IN ('not_required', 'queued', 'clean', 'infected', 'failed')),
  CONSTRAINT upload_object_processing_state_check
    CHECK (processing_state IN ('not_started', 'queued', 'in_progress', 'blocked_by_policy', 'complete', 'failed')),
  CONSTRAINT upload_object_size_check
    CHECK (final_size_bytes IS NULL OR final_size_bytes >= 0),
  CONSTRAINT upload_object_checksum_check
    CHECK (content_sha256 IS NULL OR octet_length(content_sha256) = 32),
  CONSTRAINT upload_object_work_version_check
    CHECK (work_version >= 0),
  CONSTRAINT upload_object_attempt_count_check
    CHECK (attempt_count >= 0),
  CONSTRAINT upload_object_failure_code_check
    CHECK (failure_code IS NULL OR failure_code ~ '^[a-z0-9_]{1,64}$'),
  CONSTRAINT upload_object_storage_envelope_check
    CHECK (octet_length(storage_reference_envelope) > 0),
  CONSTRAINT upload_object_finalized_metadata_group_check
    CHECK (num_nonnulls(detected_content_type, final_size_bytes, content_sha256, finalized_at) IN (0, 4)),
  CONSTRAINT upload_object_prefinalize_metadata_check
    CHECK (state NOT IN ('requested', 'uploaded') OR num_nonnulls(detected_content_type, final_size_bytes, content_sha256, finalized_at) = 0),
  CONSTRAINT upload_object_finalized_state_metadata_check
    CHECK (
      state NOT IN ('finalize_pending', 'scan_queued', 'scanning', 'processing', 'ready', 'failed_validation', 'failed_processing', 'quarantined')
      OR (detected_content_type IS NOT NULL AND final_size_bytes IS NOT NULL AND content_sha256 IS NOT NULL AND finalized_at IS NOT NULL)
    ),
  CONSTRAINT upload_object_lease_pair_check
    CHECK (
      (lease_owner IS NULL AND lease_expires_at IS NULL)
      OR (lease_owner IS NOT NULL AND lease_expires_at IS NOT NULL)
    ),
  CONSTRAINT upload_object_upload_id_unique UNIQUE (upload_id),
  CONSTRAINT upload_object_scope_kind_unique UNIQUE (tenant_id, store_id, outlet_id, upload_id, kind)
);

CREATE TABLE IF NOT EXISTS product_image_variant (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  variant_id UUID NOT NULL,
  parent_upload_id UUID NOT NULL,
  parent_kind TEXT NOT NULL DEFAULT 'product_image',
  variant_name TEXT NOT NULL,
  content_sha256 BYTEA NOT NULL,
  width_pixels INTEGER NOT NULL,
  height_pixels INTEGER NOT NULL,
  public_reference TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, variant_id),
  CONSTRAINT product_image_variant_parent_kind_check
    CHECK (parent_kind = 'product_image'),
  CONSTRAINT product_image_variant_name_check
    CHECK (variant_name IN ('thumbnail', 'listing', 'detail')),
  CONSTRAINT product_image_variant_hash_check
    CHECK (octet_length(content_sha256) = 32),
  CONSTRAINT product_image_variant_dimensions_check
    CHECK (width_pixels > 0 AND height_pixels > 0),
  CONSTRAINT product_image_variant_parent_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, parent_upload_id, parent_kind)
    REFERENCES upload_object (tenant_id, store_id, outlet_id, upload_id, kind),
  CONSTRAINT product_image_variant_name_unique
    UNIQUE (tenant_id, store_id, outlet_id, parent_upload_id, variant_name)
);

CREATE TABLE IF NOT EXISTS upload_guard_policy (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  guard_key TEXT NOT NULL,
  enabled BOOLEAN NOT NULL,
  updated_by_actor_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, guard_key),
  CONSTRAINT upload_guard_policy_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT upload_guard_policy_updater_actor_fkey
    FOREIGN KEY (updated_by_actor_id)
    REFERENCES auth_actor_identity (actor_id),
  CONSTRAINT upload_guard_policy_guard_key_check
    CHECK (guard_key IN ('uploads.stock_sheet.enabled', 'uploads.product_image.enabled', 'uploads.scan.enforce', 'uploads.product_image.public_variants.enabled', 'uploads.emergency_pause'))
);

CREATE TABLE IF NOT EXISTS upload_support_case_scope (
  case_id UUID NOT NULL,
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  upload_id UUID NOT NULL,
  status TEXT NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  binder_actor_id UUID NOT NULL,
  binding_version BIGINT NOT NULL DEFAULT 1,
  consumed_bind_request_id UUID NOT NULL,
  consumed_target_hash TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  revoked_at TIMESTAMPTZ,
  PRIMARY KEY (case_id, tenant_id, store_id, outlet_id, upload_id),
  CONSTRAINT upload_support_case_scope_case_fkey
    FOREIGN KEY (case_id)
    REFERENCES auth_support_recovery_case (case_id),
  CONSTRAINT upload_support_case_scope_upload_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, upload_id)
    REFERENCES upload_object (tenant_id, store_id, outlet_id, upload_id),
  CONSTRAINT upload_support_case_scope_binder_actor_fkey
    FOREIGN KEY (binder_actor_id)
    REFERENCES auth_actor_identity (actor_id),
  CONSTRAINT upload_support_case_scope_consumed_request_fkey
    FOREIGN KEY (consumed_bind_request_id, consumed_target_hash, tenant_id, case_id, binder_actor_id)
    REFERENCES auth_two_person_approval (request_id, target_hash, tenant_id, case_id, requester_actor_id),
  CONSTRAINT upload_support_case_scope_consumed_request_unique
    UNIQUE (consumed_bind_request_id),
  CONSTRAINT upload_support_case_scope_status_check
    CHECK (status IN ('active', 'revoked', 'expired')),
  CONSTRAINT upload_support_case_scope_binding_version_check
    CHECK (binding_version >= 1),
  CONSTRAINT upload_support_case_scope_target_hash_check
    CHECK (consumed_target_hash ~ '^v1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'),
  CONSTRAINT upload_support_case_scope_expiry_check
    CHECK (expires_at > created_at),
  CONSTRAINT upload_support_case_scope_revocation_check
    CHECK ((status = 'revoked') = (revoked_at IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS upload_object_scope_lookup_idx
  ON upload_object (tenant_id, store_id, outlet_id, upload_id);
CREATE INDEX IF NOT EXISTS upload_object_state_scan_work_idx
  ON upload_object (state, scan_state, next_attempt_at, lease_expires_at, tenant_id, store_id, outlet_id, upload_id);
CREATE INDEX IF NOT EXISTS upload_object_processing_work_idx
  ON upload_object (state, processing_state, next_attempt_at, lease_expires_at, tenant_id, store_id, outlet_id, upload_id);
CREATE INDEX IF NOT EXISTS upload_object_checksum_lookup_idx
  ON upload_object (tenant_id, store_id, outlet_id, content_sha256)
  WHERE content_sha256 IS NOT NULL;
CREATE INDEX IF NOT EXISTS upload_object_uploader_history_idx
  ON upload_object (tenant_id, store_id, outlet_id, uploaded_by_actor_id, created_at DESC);
CREATE INDEX IF NOT EXISTS product_image_variant_parent_idx
  ON product_image_variant (tenant_id, store_id, outlet_id, parent_upload_id, variant_name);
CREATE INDEX IF NOT EXISTS upload_guard_policy_scope_guard_idx
  ON upload_guard_policy (tenant_id, store_id, outlet_id, guard_key);
CREATE INDEX IF NOT EXISTS upload_support_case_scope_exact_idx
  ON upload_support_case_scope (case_id, upload_id, binder_actor_id, status, expires_at);

ALTER TABLE upload_object ENABLE ROW LEVEL SECURITY;
ALTER TABLE upload_object FORCE ROW LEVEL SECURITY;
ALTER TABLE product_image_variant ENABLE ROW LEVEL SECURITY;
ALTER TABLE product_image_variant FORCE ROW LEVEL SECURITY;
ALTER TABLE upload_guard_policy ENABLE ROW LEVEL SECURITY;
ALTER TABLE upload_guard_policy FORCE ROW LEVEL SECURITY;
ALTER TABLE upload_support_case_scope ENABLE ROW LEVEL SECURITY;
ALTER TABLE upload_support_case_scope FORCE ROW LEVEL SECURITY;

CREATE POLICY upload_object_tenant_isolation ON upload_object
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

CREATE POLICY upload_object_platform_worker_discover_select ON upload_object
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) = 'service:v2-029-upload-worker'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_worker_discover'
    AND (
      (state = 'scan_queued' AND scan_state = 'queued' AND lease_owner IS NULL AND lease_expires_at IS NULL AND COALESCE(next_attempt_at, '-infinity'::timestamptz) <= now())
      OR (state = 'scanning' AND lease_expires_at <= now())
      OR (
        state = 'processing'
        AND (
          (processing_state IN ('queued', 'blocked_by_policy') AND lease_owner IS NULL AND lease_expires_at IS NULL AND COALESCE(next_attempt_at, '-infinity'::timestamptz) <= now())
          OR (processing_state = 'in_progress' AND lease_expires_at <= now())
        )
      )
    )
  );

CREATE POLICY upload_object_platform_worker_resolve_select ON upload_object
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) = 'service:v2-029-upload-worker'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_worker_resolve'
    AND current_setting('app.upload_worker_upload_id', true) = upload_id::text
  );

CREATE POLICY upload_object_platform_support_resolve_select ON upload_object
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_resolve'
    AND current_setting('app.support_case_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_upload_id', true) = upload_id::text
    AND EXISTS (
      SELECT 1
      FROM upload_support_case_scope scope
      WHERE scope.case_id = current_setting('app.support_case_id', true)::uuid
        AND scope.tenant_id = upload_object.tenant_id
        AND scope.store_id = upload_object.store_id
        AND scope.outlet_id = upload_object.outlet_id
        AND scope.upload_id = upload_object.upload_id
        AND scope.status = 'active'
        AND scope.expires_at > now()
    )
  );

CREATE POLICY product_image_variant_tenant_isolation ON product_image_variant
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

CREATE POLICY upload_guard_policy_tenant_isolation ON upload_guard_policy
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

CREATE POLICY upload_support_case_scope_platform_bind_select ON upload_support_case_scope
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_bind'
    AND current_setting('app.support_case_id', true) = case_id::text
    AND current_setting('app.support_upload_id', true) = upload_id::text
    AND current_setting('app.two_person_request_id', true) = consumed_bind_request_id::text
    AND current_setting('app.actor_id', true) = binder_actor_id::text
    AND status = 'active'
    AND expires_at > now()
  );

CREATE POLICY upload_support_case_scope_platform_bind_insert ON upload_support_case_scope
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_bind'
    AND current_setting('app.support_case_id', true) = case_id::text
    AND current_setting('app.support_upload_id', true) = upload_id::text
    AND current_setting('app.two_person_request_id', true) = consumed_bind_request_id::text
    AND current_setting('app.actor_id', true) = binder_actor_id::text
    AND status = 'active'
    AND expires_at > now()
  );

CREATE POLICY upload_support_case_scope_platform_revoke_update ON upload_support_case_scope
  FOR UPDATE
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_bind'
    AND current_setting('app.support_case_id', true) = case_id::text
    AND current_setting('app.support_upload_id', true) = upload_id::text
    AND status = 'active'
    AND expires_at > now()
  )
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_bind'
    AND current_setting('app.support_case_id', true) = case_id::text
    AND current_setting('app.support_upload_id', true) = upload_id::text
    AND status = 'revoked'
    AND revoked_at IS NOT NULL
  );

CREATE POLICY upload_support_case_scope_platform_resolve_select ON upload_support_case_scope
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_resolve'
    AND current_setting('app.support_case_id', true) = case_id::text
    AND current_setting('app.support_upload_id', true) = upload_id::text
    AND status = 'active'
    AND expires_at > now()
  );

CREATE POLICY auth_two_person_approval_v2029_upload_bind_select ON auth_two_person_approval
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_bind'
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_id', true) = case_id::text
    AND current_setting('app.two_person_request_id', true) = request_id::text
    AND current_setting('app.support_upload_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND action_key = 'v2_029_upload_support_case_bind'
    AND tenant_id IS NOT NULL
    AND requester_actor_id = current_setting('app.actor_id', true)::uuid
    AND EXISTS (
      SELECT 1
      FROM auth_actor_capability capability
      WHERE capability.actor_id = requester_actor_id
        AND capability.source = 'support_case'
        AND capability.case_id = auth_two_person_approval.case_id
        AND capability.capability = 'upload.metadata_read'
        AND capability.status = 'active'
        AND (capability.expires_at IS NULL OR capability.expires_at > now())
    )
  );

CREATE POLICY auth_two_person_approval_v2029_upload_bind_insert ON auth_two_person_approval
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_bind'
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_id', true) = case_id::text
    AND current_setting('app.two_person_request_id', true) = request_id::text
    AND current_setting('app.support_upload_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND action_key = 'v2_029_upload_support_case_bind'
    AND tenant_id IS NOT NULL
    AND requester_actor_id = current_setting('app.actor_id', true)::uuid
    AND EXISTS (
      SELECT 1
      FROM auth_actor_capability capability
      WHERE capability.actor_id = requester_actor_id
        AND capability.source = 'support_case'
        AND capability.case_id = auth_two_person_approval.case_id
        AND capability.capability = 'upload.metadata_read'
        AND capability.status = 'active'
        AND (capability.expires_at IS NULL OR capability.expires_at > now())
    )
  );

CREATE POLICY auth_two_person_approval_v2029_upload_bind_update ON auth_two_person_approval
  FOR UPDATE
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_bind'
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_id', true) = case_id::text
    AND current_setting('app.two_person_request_id', true) = request_id::text
    AND current_setting('app.support_upload_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND action_key = 'v2_029_upload_support_case_bind'
    AND tenant_id IS NOT NULL
    AND requester_actor_id = current_setting('app.actor_id', true)::uuid
    AND EXISTS (
      SELECT 1
      FROM auth_actor_capability capability
      WHERE capability.actor_id = requester_actor_id
        AND capability.source = 'support_case'
        AND capability.case_id = auth_two_person_approval.case_id
        AND capability.capability = 'upload.metadata_read'
        AND capability.status = 'active'
        AND (capability.expires_at IS NULL OR capability.expires_at > now())
    )
  )
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_bind'
    AND current_setting('app.actor_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND current_setting('app.support_case_id', true) = case_id::text
    AND current_setting('app.two_person_request_id', true) = request_id::text
    AND current_setting('app.support_upload_id', true) ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
    AND action_key = 'v2_029_upload_support_case_bind'
    AND tenant_id IS NOT NULL
    AND requester_actor_id = current_setting('app.actor_id', true)::uuid
    AND EXISTS (
      SELECT 1
      FROM auth_actor_capability capability
      WHERE capability.actor_id = requester_actor_id
        AND capability.source = 'support_case'
        AND capability.case_id = auth_two_person_approval.case_id
        AND capability.capability = 'upload.metadata_read'
        AND capability.status = 'active'
        AND (capability.expires_at IS NULL OR capability.expires_at > now())
    )
  );

INSERT INTO auth_step_up_action (
  action_key,
  owner_spec_id,
  capability,
  allowed_actor_types,
  proof_policy,
  ttl_seconds,
  target_binding,
  two_person_policy,
  route_patterns,
  audit_event,
  enabled,
  enforcement_mode,
  registry_version
)
VALUES (
  'v2_029_upload_support_case_bind',
  'V2-029',
  'upload.metadata_read',
  ARRAY['platform_member']::TEXT[],
  'staff_strong_plus_two_person',
  120,
  'resource',
  'required',
  ARRAY['CLI upload-access-provision bind']::TEXT[],
  'auth.step_up.consumed',
  false,
  'shadow',
  1
)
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
