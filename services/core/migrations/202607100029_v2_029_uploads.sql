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
  CONSTRAINT upload_object_worker_state_consistency_check
    CHECK (
      (
        state = 'scan_queued'
        AND scan_state = 'queued'
        AND processing_state = 'not_started'
        AND lease_owner IS NULL
      )
      OR (
        state = 'scanning'
        AND scan_state = 'queued'
        AND processing_state = 'not_started'
        AND lease_owner IS NOT NULL
      )
      OR (
        state = 'processing'
        AND scan_state = 'clean'
        AND processing_state IN ('queued', 'in_progress', 'blocked_by_policy')
        AND (processing_state <> 'queued' OR lease_owner IS NULL)
        AND (processing_state <> 'in_progress' OR lease_owner IS NOT NULL)
        AND (processing_state <> 'blocked_by_policy' OR kind = 'product_image')
      )
      OR state NOT IN ('scan_queued', 'scanning', 'processing')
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

CREATE INDEX IF NOT EXISTS upload_object_state_scan_work_idx
  ON upload_object (state, scan_state, next_attempt_at, lease_expires_at, tenant_id, store_id, outlet_id, upload_id);
CREATE INDEX IF NOT EXISTS upload_object_processing_work_idx
  ON upload_object (state, processing_state, next_attempt_at, lease_expires_at, tenant_id, store_id, outlet_id, upload_id);
CREATE INDEX IF NOT EXISTS upload_object_checksum_lookup_idx
  ON upload_object (tenant_id, store_id, outlet_id, content_sha256)
  WHERE content_sha256 IS NOT NULL;
CREATE INDEX IF NOT EXISTS upload_object_uploader_history_idx
  ON upload_object (tenant_id, store_id, outlet_id, uploaded_by_actor_id, created_at DESC);
CREATE INDEX IF NOT EXISTS upload_support_case_scope_exact_idx
  ON upload_support_case_scope (case_id, upload_id, binder_actor_id, status, expires_at);

CREATE VIEW v2029_upload_safe_metadata
WITH (security_barrier = true, security_invoker = true)
AS
SELECT upload_id, tenant_id, store_id, outlet_id, kind, state,
  original_filename, declared_content_type, detected_content_type,
  final_size_bytes, content_sha256, scan_state, processing_state,
  uploaded_by_actor_id, created_at, updated_at
FROM upload_object
WHERE state <> 'deleted'
  AND deleted_at IS NULL;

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

-- Worker discovery and every tenant-scoped claim share one eligibility
-- predicate. Invalid state combinations are rejected by the table constraint;
-- this function prevents the global discoverer from returning work that its
-- tenant-scoped claim/takeover path cannot consume.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_upload_work_discoverable(
  row_kind TEXT,
  row_state TEXT,
  row_scan_state TEXT,
  row_processing_state TEXT,
  row_lease_owner TEXT,
  row_lease_expires_at TIMESTAMPTZ,
  row_next_attempt_at TIMESTAMPTZ,
  observed_at TIMESTAMPTZ
)
RETURNS BOOLEAN
LANGUAGE sql
IMMUTABLE
AS $$
  SELECT CASE
    WHEN row_state = 'scan_queued' THEN
      row_scan_state = 'queued'
      AND row_lease_owner IS NULL
      AND row_lease_expires_at IS NULL
      AND COALESCE(row_next_attempt_at, '-infinity'::timestamptz) <= observed_at
    WHEN row_state = 'scanning' THEN
      row_scan_state = 'queued'
      AND row_lease_owner IS NOT NULL
      AND row_lease_expires_at <= observed_at
    WHEN row_state = 'processing' AND row_processing_state = 'queued' THEN
      row_scan_state = 'clean'
      AND row_lease_owner IS NULL
      AND row_lease_expires_at IS NULL
      AND COALESCE(row_next_attempt_at, '-infinity'::timestamptz) <= observed_at
    WHEN row_state = 'processing' AND row_processing_state = 'blocked_by_policy' THEN
      row_kind = 'product_image'
      AND row_scan_state = 'clean'
      AND (
        (
          row_lease_owner IS NULL
          AND row_lease_expires_at IS NULL
          AND COALESCE(row_next_attempt_at, '-infinity'::timestamptz) <= observed_at
        )
        OR (
          row_lease_owner IS NOT NULL
          AND row_lease_expires_at <= observed_at
        )
      )
    WHEN row_state = 'processing' AND row_processing_state = 'in_progress' THEN
      row_scan_state = 'clean'
      AND row_lease_owner IS NOT NULL
      AND row_lease_expires_at <= observed_at
    ELSE false
  END;
$$;
-- +goose StatementEnd

-- Worker timestamps are supplied for deterministic audit/state records, but
-- they are not trusted as an authorization clock. Keep caller-observed time
-- close to the database statement clock before it can authorize a lease or
-- fenced transition.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_upload_observed_at_is_current(observed_at TIMESTAMPTZ)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
AS $$
  SELECT observed_at IS NOT NULL
    AND observed_at BETWEEN
      statement_timestamp() - INTERVAL '5 seconds'
      AND statement_timestamp() + INTERVAL '5 seconds';
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_upload_lease_window_valid(
  observed_at TIMESTAMPTZ,
  proposed_expiry TIMESTAMPTZ
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
AS $$
  SELECT v2029_upload_observed_at_is_current(observed_at)
    AND proposed_expiry = observed_at + INTERVAL '2 minutes';
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_upload_retry_window_valid(
  observed_at TIMESTAMPTZ,
  proposed_attempt TIMESTAMPTZ
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
AS $$
  SELECT v2029_upload_observed_at_is_current(observed_at)
    AND proposed_attempt >= observed_at + INTERVAL '5 seconds'
    AND proposed_attempt <= observed_at + INTERVAL '5 minutes';
$$;
-- +goose StatementEnd

CREATE POLICY upload_object_platform_worker_discover_select ON upload_object
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) = 'service:v2-029-upload-worker'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_worker_discover'
    AND v2029_upload_work_discoverable(
      kind, state, scan_state, processing_state, lease_owner,
      lease_expires_at, next_attempt_at, now()
    )
  );

CREATE POLICY upload_object_platform_worker_observe_select ON upload_object
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) = 'service:v2-029-upload-worker'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_worker_observe'
    AND state = 'scan_queued'
    AND scan_state = 'queued'
  );

CREATE POLICY upload_object_platform_worker_resolve_select ON upload_object
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) = 'service:v2-029-upload-worker'
    AND current_setting('app.platform_action', true) = 'v2_029_upload_worker_resolve'
    AND current_setting('app.upload_worker_upload_id', true) = upload_id::text
  );

CREATE POLICY product_image_variant_tenant_isolation ON product_image_variant
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

CREATE POLICY upload_guard_policy_tenant_isolation ON upload_guard_policy
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

-- Keep the support-case authority predicate in one place. Every V2-029
-- support RLS policy passes its row-bound case, upload, and binder values to
-- this invoker-rights function, so bind/revoke/resolve cannot drift apart.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_current_uuid_setting(setting_name TEXT)
RETURNS UUID
LANGUAGE sql
STABLE
AS $$
  SELECT CASE
    WHEN current_setting(setting_name, true) ~*
      '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
    THEN current_setting(setting_name, true)::uuid
    ELSE NULL::uuid
  END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_upload_support_case_context_visible(
  expected_action TEXT,
  row_case_id UUID,
  row_upload_id UUID,
  row_actor_id UUID
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
AS $$
  SELECT
    expected_action IN (
      'v2_029_upload_support_case_bind',
      'v2_029_upload_support_case_resolve'
    )
    AND NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = expected_action
    AND v2029_current_uuid_setting('app.support_case_id') = row_case_id
    AND v2029_current_uuid_setting('app.support_upload_id') = row_upload_id
    AND row_actor_id = v2029_current_uuid_setting('app.actor_id')
    AND EXISTS (
      SELECT 1
      FROM auth_actor_capability capability
      WHERE capability.actor_id = row_actor_id
        AND capability.tenant_id IS NULL
        AND capability.source = 'support_case'
        AND capability.case_id = row_case_id
        AND capability.capability = 'upload.metadata_read'
        AND capability.status = 'active'
        AND (capability.expires_at IS NULL OR capability.expires_at > now())
    );
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_upload_support_bind_approval_visible(
  row_request_id UUID,
  row_action_key TEXT,
  row_tenant_id UUID,
  row_case_id UUID,
  row_requester_actor_id UUID
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
AS $$
  SELECT
    row_action_key = 'v2_029_upload_support_case_bind'
    AND row_tenant_id IS NOT NULL
    AND v2029_current_uuid_setting('app.support_upload_id') IS NOT NULL
    AND current_setting('app.two_person_request_id', true) = row_request_id::text
    AND v2029_upload_support_case_context_visible(
      'v2_029_upload_support_case_bind',
      row_case_id,
      v2029_current_uuid_setting('app.support_upload_id'),
      row_requester_actor_id
    );
$$;
-- +goose StatementEnd

-- Public V2-026 request/approve operations for this exceptional combined
-- tenant-and-support-case scope remain tenant transactions. Expose only the
-- current actor's exact case capability while the structured lifecycle GUCs
-- are present; ordinary tenant and platform contexts cannot enumerate it.
CREATE POLICY auth_actor_capability_v2029_upload_lifecycle_select
  ON auth_actor_capability
  FOR SELECT
  USING (
    tenant_id IS NULL
    AND source = 'support_case'
    AND actor_id = v2029_current_uuid_setting('app.actor_id')
    AND case_id = v2029_current_uuid_setting('app.support_case_id')
    AND capability = current_setting('app.two_person_required_capability', true)
    AND status = 'active'
    AND (expires_at IS NULL OR expires_at > now())
    AND NULLIF(current_setting('app.tenant_id', true), '')::uuid <>
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.two_person_lifecycle_action_key', true) =
      'v2_029_upload_support_case_bind'
    AND (
      (
        current_setting('app.two_person_lifecycle_operation', true) = 'request'
        AND capability = 'upload.metadata_read'
      )
      OR (
        current_setting('app.two_person_lifecycle_operation', true) = 'approve'
        AND capability = 'governance.approval.approve'
      )
    )
    AND v2029_current_uuid_setting('app.two_person_request_id') IS NOT NULL
    AND NULLIF(current_setting('app.two_person_target_hash', true), '') IS NOT NULL
  );

-- One row-bound authority predicate owns both public lifecycle operations.
-- It is invoker-rights: the narrow capability policy above remains part of
-- the decision instead of being bypassed by a privileged function.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_upload_two_person_lifecycle_visible(
  row_request_id UUID,
  row_action_key TEXT,
  row_target_hash TEXT,
  row_tenant_id UUID,
  row_case_id UUID,
  row_requester_actor_id UUID
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
AS $$
  SELECT
    row_action_key = 'v2_029_upload_support_case_bind'
    AND row_tenant_id IS NOT NULL
    AND row_case_id IS NOT NULL
    AND row_tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    AND row_case_id = v2029_current_uuid_setting('app.support_case_id')
    AND row_action_key = current_setting('app.two_person_lifecycle_action_key', true)
    AND row_target_hash = current_setting('app.two_person_target_hash', true)
    AND (
      current_setting('app.two_person_lifecycle_operation', true) = 'request'
      OR row_request_id = v2029_current_uuid_setting('app.two_person_request_id')
    )
    AND (
      (
        current_setting('app.two_person_lifecycle_operation', true) = 'request'
        AND current_setting('app.two_person_required_capability', true) = 'upload.metadata_read'
        AND row_requester_actor_id = v2029_current_uuid_setting('app.actor_id')
      )
      OR (
        current_setting('app.two_person_lifecycle_operation', true) = 'approve'
        AND current_setting('app.two_person_required_capability', true) = 'governance.approval.approve'
        AND row_requester_actor_id <> v2029_current_uuid_setting('app.actor_id')
      )
    )
    AND EXISTS (
      SELECT 1
      FROM auth_actor_capability capability
      WHERE capability.actor_id = v2029_current_uuid_setting('app.actor_id')
        AND capability.tenant_id IS NULL
        AND capability.source = 'support_case'
        AND capability.case_id = row_case_id
        AND capability.capability = current_setting('app.two_person_required_capability', true)
        AND capability.status = 'active'
        AND (capability.expires_at IS NULL OR capability.expires_at > now())
    );
$$;
-- +goose StatementEnd

-- The V2-026 trigger mirrors requester and approver proof use into another
-- forced-RLS table. Resolve that proof row back to the authoritative approval
-- and reuse the same lifecycle authority predicate.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_upload_two_person_lifecycle_proof_use_visible(
  row_request_id UUID,
  row_tenant_id UUID,
  row_case_id UUID
)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
AS $$
  SELECT EXISTS (
    SELECT 1
    FROM auth_two_person_approval approval
    WHERE approval.request_id = row_request_id
      AND approval.tenant_id = row_tenant_id
      AND approval.case_id = row_case_id
      AND v2029_upload_two_person_lifecycle_visible(
        approval.request_id,
        approval.action_key,
        approval.target_hash,
        approval.tenant_id,
        approval.case_id,
        approval.requester_actor_id
      )
  );
$$;
-- +goose StatementEnd

-- Protect the authoritative approval binding independently of application
-- SQL. RLS decides who may attempt a transition; this trigger constrains what
-- a permitted V2-029 UPDATE may change.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION v2029_guard_upload_two_person_transition()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
  IF OLD.action_key <> 'v2_029_upload_support_case_bind'
     AND NEW.action_key <> 'v2_029_upload_support_case_bind' THEN
    RETURN NEW;
  END IF;

  IF OLD.action_key <> 'v2_029_upload_support_case_bind'
     OR NEW.action_key <> 'v2_029_upload_support_case_bind' THEN
    RAISE EXCEPTION 'v2029_upload_two_person_action_immutable'
      USING ERRCODE = 'check_violation';
  END IF;

  IF ROW(
       NEW.request_id,
       NEW.action_key,
       NEW.target_hash,
       NEW.tenant_id,
       NEW.case_id,
       NEW.requester_actor_id,
       NEW.requester_session_id,
       NEW.requester_device_binding_id,
       NEW.requester_step_up_token_jti_hash,
       NEW.created_at,
       NEW.expires_at
     ) IS DISTINCT FROM ROW(
       OLD.request_id,
       OLD.action_key,
       OLD.target_hash,
       OLD.tenant_id,
       OLD.case_id,
       OLD.requester_actor_id,
       OLD.requester_session_id,
       OLD.requester_device_binding_id,
       OLD.requester_step_up_token_jti_hash,
       OLD.created_at,
       OLD.expires_at
     ) THEN
    RAISE EXCEPTION 'v2029_upload_two_person_authority_immutable'
      USING ERRCODE = 'check_violation';
  END IF;

  IF NEW.status = OLD.status THEN
    IF NEW IS DISTINCT FROM OLD THEN
      RAISE EXCEPTION 'v2029_upload_two_person_same_state_mutation_denied'
        USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
  END IF;

  IF OLD.status IN ('requested', 'pending_approval') AND NEW.status = 'approved' THEN
    IF OLD.approver_actor_id IS NOT NULL
       OR OLD.approver_session_id IS NOT NULL
       OR OLD.approver_device_binding_id IS NOT NULL
       OR OLD.approver_step_up_token_jti_hash IS NOT NULL
       OR OLD.approved_at IS NOT NULL
       OR OLD.executed_at IS NOT NULL
       OR NEW.approver_actor_id IS NULL
       OR NEW.approver_session_id IS NULL
       OR NEW.approver_device_binding_id IS NULL
       OR NEW.approver_step_up_token_jti_hash IS NULL
       OR NEW.approved_at IS NULL
       OR NEW.executed_at IS NOT NULL
       OR NEW.reason_code <> 'none' THEN
      RAISE EXCEPTION 'v2029_upload_two_person_approval_transition_invalid'
        USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
  END IF;

  IF OLD.status IN ('requested', 'pending_approval', 'approved') AND NEW.status = 'expired' THEN
    IF ROW(
         NEW.approver_actor_id,
         NEW.approver_session_id,
         NEW.approver_device_binding_id,
         NEW.approver_step_up_token_jti_hash,
         NEW.approved_at,
         NEW.executed_at
       ) IS DISTINCT FROM ROW(
         OLD.approver_actor_id,
         OLD.approver_session_id,
         OLD.approver_device_binding_id,
         OLD.approver_step_up_token_jti_hash,
         OLD.approved_at,
         OLD.executed_at
       )
       OR NEW.executed_at IS NOT NULL
       OR OLD.expires_at > statement_timestamp()
       OR NEW.reason_code <> 'two_person_required' THEN
      RAISE EXCEPTION 'v2029_upload_two_person_expiry_transition_invalid'
        USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
  END IF;

  IF OLD.status = 'approved' AND NEW.status = 'executed' THEN
    IF ROW(
         NEW.approver_actor_id,
         NEW.approver_session_id,
         NEW.approver_device_binding_id,
         NEW.approver_step_up_token_jti_hash,
         NEW.approved_at
       ) IS DISTINCT FROM ROW(
         OLD.approver_actor_id,
         OLD.approver_session_id,
         OLD.approver_device_binding_id,
         OLD.approver_step_up_token_jti_hash,
         OLD.approved_at
       )
       OR NEW.executed_at IS NULL
       OR NEW.executed_at < OLD.approved_at
       OR NEW.reason_code <> 'none' THEN
      RAISE EXCEPTION 'v2029_upload_two_person_execution_transition_invalid'
        USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
  END IF;

  RAISE EXCEPTION 'v2029_upload_two_person_transition_denied'
    USING ERRCODE = 'check_violation';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER auth_two_person_approval_v2029_transition_guard
  BEFORE UPDATE ON auth_two_person_approval
  FOR EACH ROW
  EXECUTE FUNCTION v2029_guard_upload_two_person_transition();

CREATE POLICY upload_support_case_scope_platform_bind_select ON upload_support_case_scope
  FOR SELECT
  USING (
    v2029_upload_support_case_context_visible(
      'v2_029_upload_support_case_bind', case_id, upload_id, binder_actor_id
    )
    AND current_setting('app.two_person_request_id', true) = consumed_bind_request_id::text
    AND status = 'active'
    AND expires_at > now()
  );

CREATE POLICY upload_support_case_scope_platform_bind_insert ON upload_support_case_scope
  FOR INSERT
  WITH CHECK (
    v2029_upload_support_case_context_visible(
      'v2_029_upload_support_case_bind', case_id, upload_id, binder_actor_id
    )
    AND current_setting('app.two_person_request_id', true) = consumed_bind_request_id::text
    AND status = 'active'
    AND expires_at > now()
  );

CREATE POLICY upload_support_case_scope_platform_revoke_select ON upload_support_case_scope
  FOR SELECT
  USING (
    v2029_upload_support_case_context_visible(
      'v2_029_upload_support_case_bind', case_id, upload_id, binder_actor_id
    )
    AND status IN ('active', 'revoked')
    AND (status = 'revoked' OR expires_at > now())
  );

CREATE POLICY upload_support_case_scope_platform_revoke_update ON upload_support_case_scope
  FOR UPDATE
  USING (
    v2029_upload_support_case_context_visible(
      'v2_029_upload_support_case_bind', case_id, upload_id, binder_actor_id
    )
    AND status = 'active'
    AND expires_at > now()
  )
  WITH CHECK (
    v2029_upload_support_case_context_visible(
      'v2_029_upload_support_case_bind', case_id, upload_id, binder_actor_id
    )
    AND status = 'revoked'
    AND revoked_at IS NOT NULL
  );

CREATE POLICY upload_support_case_scope_platform_resolve_select ON upload_support_case_scope
  FOR SELECT
  USING (
    v2029_upload_support_case_context_visible(
      'v2_029_upload_support_case_resolve', case_id, upload_id, binder_actor_id
    )
    AND status = 'active'
    AND expires_at > now()
  );

CREATE POLICY auth_two_person_approval_v2029_upload_bind_select ON auth_two_person_approval
  FOR SELECT
  USING (
    v2029_upload_support_bind_approval_visible(
      request_id, action_key, tenant_id, case_id, requester_actor_id
    )
  );

CREATE POLICY auth_two_person_approval_v2029_upload_lifecycle_select
  ON auth_two_person_approval
  FOR SELECT
  USING (
    v2029_upload_two_person_lifecycle_visible(
      request_id, action_key, target_hash, tenant_id, case_id, requester_actor_id
    )
    AND (
      (
        current_setting('app.two_person_lifecycle_operation', true) = 'request'
        AND (
          (
            status IN ('requested', 'pending_approval', 'approved', 'expired')
            AND expires_at <= now()
          )
          OR (
            status IN ('requested', 'pending_approval', 'approved')
            AND expires_at > now()
          )
        )
      )
      OR (
        current_setting('app.two_person_lifecycle_operation', true) = 'approve'
        AND status IN ('requested', 'pending_approval', 'approved', 'expired')
      )
    )
  );

CREATE POLICY auth_two_person_approval_v2029_upload_lifecycle_insert
  ON auth_two_person_approval
  FOR INSERT
  WITH CHECK (
    current_setting('app.two_person_lifecycle_operation', true) = 'request'
    AND request_id = v2029_current_uuid_setting('app.two_person_request_id')
    AND v2029_upload_two_person_lifecycle_visible(
      request_id, action_key, target_hash, tenant_id, case_id, requester_actor_id
    )
    AND status = 'pending_approval'
    AND approver_actor_id IS NULL
    AND approved_at IS NULL
    AND executed_at IS NULL
    AND expires_at > now()
  );

CREATE POLICY auth_two_person_approval_v2029_upload_lifecycle_update
  ON auth_two_person_approval
  FOR UPDATE
  USING (
    v2029_upload_two_person_lifecycle_visible(
      request_id, action_key, target_hash, tenant_id, case_id, requester_actor_id
    )
    AND (
      (
        current_setting('app.two_person_lifecycle_operation', true) = 'approve'
        AND status IN ('requested', 'pending_approval', 'approved')
      )
      OR (
        current_setting('app.two_person_lifecycle_operation', true) = 'request'
        AND status IN ('requested', 'pending_approval', 'approved')
      )
    )
  )
  WITH CHECK (
    v2029_upload_two_person_lifecycle_visible(
      request_id, action_key, target_hash, tenant_id, case_id, requester_actor_id
    )
    AND (
      (
        current_setting('app.two_person_lifecycle_operation', true) = 'approve'
        AND status IN ('approved', 'expired')
      )
      OR (
        current_setting('app.two_person_lifecycle_operation', true) = 'request'
        AND status = 'expired'
        AND reason_code = 'two_person_required'
      )
    )
  );

CREATE POLICY auth_two_person_approval_v2029_upload_bind_update ON auth_two_person_approval
  FOR UPDATE
  USING (
    v2029_upload_support_bind_approval_visible(
      request_id, action_key, tenant_id, case_id, requester_actor_id
    )
  )
  WITH CHECK (
    v2029_upload_support_bind_approval_visible(
      request_id, action_key, tenant_id, case_id, requester_actor_id
    )
  );

CREATE POLICY auth_two_person_approval_v2029_upload_resolve_select ON auth_two_person_approval
  FOR SELECT
  USING (
    action_key = 'v2_029_upload_support_case_bind'
    AND tenant_id IS NOT NULL
    AND status = 'executed'
    AND v2029_upload_support_case_context_visible(
      'v2_029_upload_support_case_resolve',
      case_id,
      v2029_current_uuid_setting('app.support_upload_id'),
      requester_actor_id
    )
    AND EXISTS (
      SELECT 1
      FROM upload_support_case_scope binding
      WHERE binding.case_id = auth_two_person_approval.case_id
        AND binding.tenant_id = auth_two_person_approval.tenant_id
        AND binding.upload_id = v2029_current_uuid_setting('app.support_upload_id')
        AND binding.binder_actor_id = requester_actor_id
        AND binding.consumed_bind_request_id = request_id
        AND binding.consumed_target_hash = target_hash
        AND binding.status = 'active'
        AND binding.expires_at > now()
    )
  );

CREATE POLICY auth_two_person_approval_proof_use_v2029_upload_lifecycle_select
  ON auth_two_person_approval_proof_use
  FOR SELECT
  USING (
    request_id = v2029_current_uuid_setting('app.two_person_request_id')
    AND v2029_upload_two_person_lifecycle_proof_use_visible(request_id, tenant_id, case_id)
  );

CREATE POLICY auth_two_person_approval_proof_use_v2029_upload_lifecycle_insert
  ON auth_two_person_approval_proof_use
  FOR INSERT
  WITH CHECK (
    request_id = v2029_current_uuid_setting('app.two_person_request_id')
    AND v2029_upload_two_person_lifecycle_proof_use_visible(request_id, tenant_id, case_id)
  );

CREATE POLICY auth_two_person_approval_proof_use_v2029_upload_lifecycle_delete
  ON auth_two_person_approval_proof_use
  FOR DELETE
  USING (
    request_id = v2029_current_uuid_setting('app.two_person_request_id')
    AND v2029_upload_two_person_lifecycle_proof_use_visible(request_id, tenant_id, case_id)
  );

-- One post-consume relation owns support case, capability, approval, binding,
-- actor, status, and expiry authority. Exact retry and resolution queries add
-- only their request-specific lookup keys.
CREATE VIEW v2029_upload_support_authority
WITH (security_barrier = true, security_invoker = true)
AS
SELECT binding.case_id,
  binding.tenant_id,
  binding.store_id,
  binding.outlet_id,
  binding.upload_id,
  binding.status,
  binding.expires_at,
  binding.binder_actor_id,
  binding.binding_version,
  binding.consumed_bind_request_id,
  binding.consumed_target_hash,
  binding.created_at,
  binding.updated_at,
  binding.revoked_at
FROM upload_support_case_scope binding
JOIN auth_support_recovery_case support_case
  ON support_case.case_id = binding.case_id
JOIN auth_actor_capability capability
  ON capability.actor_id = binding.binder_actor_id
 AND capability.tenant_id IS NULL
 AND capability.source = 'support_case'
 AND capability.case_id = binding.case_id
 AND capability.capability = 'upload.metadata_read'
JOIN auth_two_person_approval approval
  ON approval.request_id = binding.consumed_bind_request_id
 AND approval.target_hash = binding.consumed_target_hash
 AND approval.tenant_id = binding.tenant_id
 AND approval.case_id = binding.case_id
 AND approval.requester_actor_id = binding.binder_actor_id
WHERE binding.status = 'active'
  AND binding.expires_at > statement_timestamp()
  AND support_case.status IN ('approved', 'executed')
  AND support_case.approved_at IS NOT NULL
  AND support_case.expires_at > statement_timestamp()
  AND capability.status = 'active'
  AND (capability.expires_at IS NULL OR capability.expires_at > statement_timestamp())
  AND approval.action_key = 'v2_029_upload_support_case_bind'
  AND approval.status = 'executed'
  AND approval.executed_at IS NOT NULL
  AND approval.expires_at > statement_timestamp();

-- The metadata resolver runs before tenant scope is known. Permit only its
-- bounded, request-local authorization audit in platform context; all other
-- platform audit shapes remain denied by the V2-004 foundation policy.
CREATE POLICY api_audit_log_v2029_upload_support_resolve_select ON api_audit_log
  FOR SELECT
  USING (
    tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
    AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_resolve'
    AND current_setting('app.actor_id', true) = actor_id
    AND NULLIF(current_setting('app.request_id', true), '')::uuid = request_id
    AND actor_type = 'platform_member'
    AND capability = 'upload.metadata_read'
    AND action = 'authorization.exact_upload_support_case.resolved'
    AND target_type = 'upload_support_authority'
    AND decision IN ('allow', 'deny')
    AND reason IN ('exact_binding_verified', 'hidden')
    AND safe_diff = jsonb_build_object(
      'authz_outcome', decision,
      'response_shape_code', 'object.not_found'
    )
    AND retention_class = 'security'
  );

CREATE POLICY api_audit_log_v2029_upload_support_resolve_insert ON api_audit_log
  FOR INSERT
  WITH CHECK (
    tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
    AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.platform_action', true) = 'v2_029_upload_support_case_resolve'
    AND current_setting('app.actor_id', true) = actor_id
    AND NULLIF(current_setting('app.request_id', true), '')::uuid = request_id
    AND actor_type = 'platform_member'
    AND capability = 'upload.metadata_read'
    AND action = 'authorization.exact_upload_support_case.resolved'
    AND target_type = 'upload_support_authority'
    AND decision IN ('allow', 'deny')
    AND reason IN ('exact_binding_verified', 'hidden')
    AND safe_diff = jsonb_build_object(
      'authz_outcome', decision,
      'response_shape_code', 'object.not_found'
    )
    AND retention_class = 'security'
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
