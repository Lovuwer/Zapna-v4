-- +goose Up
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
  'v2_029_upload_disaster_restore',
  'V2-029',
  'upload.backup',
  ARRAY['platform_member']::TEXT[],
  'staff_strong_plus_two_person',
  120,
  'resource',
  'required',
  ARRAY['CLI upload-recovery restore apply']::TEXT[],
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

CREATE TABLE upload_maintenance_epoch (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  maintenance_epoch UUID NOT NULL,
  lease_id UUID NOT NULL,
  fencing_token BIGINT NOT NULL,
  lease_expires_at TIMESTAMPTZ NOT NULL,
  acquired_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  released_at TIMESTAMPTZ,
  PRIMARY KEY (tenant_id, store_id, outlet_id, maintenance_epoch),
  CONSTRAINT upload_maintenance_epoch_outlet_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT upload_maintenance_epoch_fencing_token_check
    CHECK (fencing_token >= 1),
  CONSTRAINT upload_maintenance_epoch_lease_window_check
    CHECK (lease_expires_at > acquired_at),
  CONSTRAINT upload_maintenance_epoch_release_check
    CHECK (released_at IS NULL OR released_at >= acquired_at)
);

CREATE UNIQUE INDEX upload_maintenance_epoch_one_active_scope_idx
  ON upload_maintenance_epoch (tenant_id, store_id, outlet_id)
  WHERE released_at IS NULL;

CREATE TABLE upload_restore_lease (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  source_maintenance_epoch UUID NOT NULL,
  manifest_sha256 BYTEA NOT NULL,
  lease_id UUID NOT NULL,
  fencing_token BIGINT NOT NULL,
  lease_expires_at TIMESTAMPTZ NOT NULL,
  acquired_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp(),
  released_at TIMESTAMPTZ,
  PRIMARY KEY (tenant_id, store_id, outlet_id, manifest_sha256),
  CONSTRAINT upload_restore_lease_source_epoch_fkey
    FOREIGN KEY (tenant_id, store_id, outlet_id, source_maintenance_epoch)
    REFERENCES upload_maintenance_epoch (tenant_id, store_id, outlet_id, maintenance_epoch),
  CONSTRAINT upload_restore_lease_manifest_hash_check
    CHECK (octet_length(manifest_sha256) = 32),
  CONSTRAINT upload_restore_lease_fencing_token_check
    CHECK (fencing_token >= 1),
  CONSTRAINT upload_restore_lease_window_check
    CHECK (lease_expires_at > acquired_at),
  CONSTRAINT upload_restore_lease_release_check
    CHECK (released_at IS NULL OR released_at >= acquired_at)
);

CREATE UNIQUE INDEX upload_restore_lease_one_active_scope_idx
  ON upload_restore_lease (tenant_id, store_id, outlet_id)
  WHERE released_at IS NULL;

ALTER TABLE upload_maintenance_epoch ENABLE ROW LEVEL SECURITY;
ALTER TABLE upload_maintenance_epoch FORCE ROW LEVEL SECURITY;
ALTER TABLE upload_restore_lease ENABLE ROW LEVEL SECURITY;
ALTER TABLE upload_restore_lease FORCE ROW LEVEL SECURITY;

CREATE POLICY upload_maintenance_epoch_tenant_isolation ON upload_maintenance_epoch
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

CREATE POLICY upload_restore_lease_tenant_isolation ON upload_restore_lease
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

-- +goose Down
-- Recovery fencing and protected-action evidence are expand-only. Removing
-- either table or registry row could resume runtime against an unverified
-- maintenance epoch.
