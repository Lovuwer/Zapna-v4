-- +goose Up
CREATE TABLE IF NOT EXISTS auth_actor_identity (
  actor_id UUID PRIMARY KEY,
  kratos_identity_id_hash BYTEA NOT NULL,
  actor_type TEXT NOT NULL,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT auth_actor_identity_kratos_identity_hash_len_check CHECK (octet_length(kratos_identity_id_hash) = 32),
  CONSTRAINT auth_actor_identity_kratos_identity_hash_nonzero_check CHECK (kratos_identity_id_hash <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_actor_identity_actor_type_check CHECK (actor_type IN ('customer', 'tenant_member', 'platform_member', 'service')),
  CONSTRAINT auth_actor_identity_status_check CHECK (status IN ('active', 'disabled', 'risk_locked', 'pending_review'))
);

CREATE UNIQUE INDEX IF NOT EXISTS auth_actor_identity_kratos_identity_hash_idx
  ON auth_actor_identity (kratos_identity_id_hash);

CREATE TABLE IF NOT EXISTS auth_actor_capability (
  actor_id UUID NOT NULL REFERENCES auth_actor_identity(actor_id),
  tenant_id UUID,
  capability TEXT NOT NULL,
  source TEXT NOT NULL,
  status TEXT NOT NULL,
  case_id UUID,
  granted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ,
  revoked_at TIMESTAMPTZ,
  CONSTRAINT auth_actor_capability_capability_check CHECK (length(capability) BETWEEN 3 AND 160),
  CONSTRAINT auth_actor_capability_source_check CHECK (source IN ('tenant_membership', 'platform_membership', 'support_case', 'system_seed')),
  CONSTRAINT auth_actor_capability_status_check CHECK (status IN ('active', 'revoked', 'expired')),
  CONSTRAINT auth_actor_capability_support_case_check CHECK (source <> 'support_case' OR case_id IS NOT NULL),
  CONSTRAINT auth_actor_capability_revoked_at_check CHECK (status <> 'revoked' OR revoked_at IS NOT NULL),
  CONSTRAINT auth_actor_capability_expires_after_grant_check CHECK (expires_at IS NULL OR expires_at > granted_at)
);

ALTER TABLE auth_actor_capability
  DROP CONSTRAINT IF EXISTS auth_actor_capability_case_source_check;
ALTER TABLE auth_actor_capability
  ADD CONSTRAINT auth_actor_capability_case_source_check CHECK (case_id IS NULL OR source = 'support_case');

ALTER TABLE auth_actor_capability
  DROP CONSTRAINT IF EXISTS auth_actor_capability_source_scope_check;
ALTER TABLE auth_actor_capability
  ADD CONSTRAINT auth_actor_capability_source_scope_check CHECK (
    (
      source = 'tenant_membership'
      AND tenant_id IS NOT NULL
      AND case_id IS NULL
    )
    OR (
      source = 'platform_membership'
      AND tenant_id IS NULL
      AND case_id IS NULL
    )
    OR (
      source = 'support_case'
      AND tenant_id IS NULL
      AND case_id IS NOT NULL
    )
    OR (
      source = 'system_seed'
      AND tenant_id IS NULL
      AND case_id IS NULL
    )
  );

CREATE UNIQUE INDEX IF NOT EXISTS auth_actor_capability_active_grant_idx
  ON auth_actor_capability (
    actor_id,
    (COALESCE(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid)),
    capability,
    (COALESCE(case_id, '00000000-0000-0000-0000-000000000000'::uuid))
  )
  WHERE status = 'active';

CREATE INDEX IF NOT EXISTS auth_actor_capability_actor_tenant_idx
  ON auth_actor_capability (actor_id, tenant_id, status, capability);

ALTER TABLE auth_actor_capability ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_actor_capability FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_actor_capability_tenant_isolation ON auth_actor_capability;
CREATE POLICY auth_actor_capability_tenant_isolation ON auth_actor_capability
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  );

CREATE TABLE IF NOT EXISTS auth_device_binding (
  id UUID PRIMARY KEY,
  actor_id UUID NOT NULL REFERENCES auth_actor_identity(actor_id),
  client_surface TEXT NOT NULL,
  binding_secret_hash BYTEA,
  public_key_thumbprint TEXT,
  attestation_status TEXT NOT NULL,
  app_version TEXT NOT NULL,
  runtime_version TEXT NOT NULL,
  status TEXT NOT NULL,
  last_seen_ip_hash BYTEA,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_seen_at TIMESTAMPTZ,
  CONSTRAINT auth_device_binding_client_surface_check CHECK (client_surface IN ('customer_app', 'customer_web', 'operator_web', 'admin_web', 'picker_app', 'rider_app')),
  CONSTRAINT auth_device_binding_attestation_status_check CHECK (attestation_status IN ('verified', 'failed', 'unsupported', 'expired')),
  CONSTRAINT auth_device_binding_status_check CHECK (status IN ('active', 'rotated', 'lost', 'revoked', 'risk_locked')),
  CONSTRAINT auth_device_binding_secret_hash_len_check CHECK (binding_secret_hash IS NULL OR octet_length(binding_secret_hash) = 32),
  CONSTRAINT auth_device_binding_last_seen_ip_hash_len_check CHECK (last_seen_ip_hash IS NULL OR octet_length(last_seen_ip_hash) = 32),
  CONSTRAINT auth_device_binding_binding_material_check CHECK (binding_secret_hash IS NOT NULL OR public_key_thumbprint IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS auth_device_binding_actor_status_seen_idx
  ON auth_device_binding (actor_id, status, last_seen_at DESC);

CREATE INDEX IF NOT EXISTS auth_device_binding_actor_status_created_idx
  ON auth_device_binding (actor_id, status, created_at);

ALTER TABLE auth_device_binding
  ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT now();

ALTER TABLE auth_device_binding ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_device_binding FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_device_binding_tenant_isolation ON auth_device_binding;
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
        AND (capability.expires_at IS NULL OR capability.expires_at > now())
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
        AND (capability.expires_at IS NULL OR capability.expires_at > now())
    )
  );

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_auth_device_binding_reactivation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF OLD.status <> 'active' AND NEW.status = 'active' THEN
    RAISE EXCEPTION 'auth_device_binding_reactivation_denied'
      USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS auth_device_binding_prevent_reactivation ON auth_device_binding;
CREATE TRIGGER auth_device_binding_prevent_reactivation
  BEFORE UPDATE OF status ON auth_device_binding
  FOR EACH ROW
  EXECUTE FUNCTION prevent_auth_device_binding_reactivation();

CREATE OR REPLACE VIEW auth_device_binding_tenant_access
WITH (security_barrier = true)
AS
SELECT
  device.id,
  capability.tenant_id,
  device.actor_id,
  device.client_surface,
  device.attestation_status,
  device.app_version,
  device.runtime_version,
  device.status,
  device.created_at,
  device.last_seen_at
FROM auth_device_binding device
JOIN auth_actor_capability capability
  ON capability.actor_id = device.actor_id
WHERE capability.tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  AND capability.case_id IS NULL
  AND capability.status = 'active'
  AND (capability.expires_at IS NULL OR capability.expires_at > now());

CREATE TABLE IF NOT EXISTS auth_step_up_resource_authority (
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  tenant_id UUID,
  owner_actor_id UUID REFERENCES auth_actor_identity(actor_id),
  status TEXT NOT NULL,
  soft_deleted_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (target_type, target_id),
  CONSTRAINT auth_step_up_resource_authority_target_type_check CHECK (length(target_type) BETWEEN 2 AND 80),
  CONSTRAINT auth_step_up_resource_authority_target_id_check CHECK (length(target_id) BETWEEN 2 AND 160),
  CONSTRAINT auth_step_up_resource_authority_status_check CHECK (status IN ('active', 'soft_deleted')),
  CONSTRAINT auth_step_up_resource_authority_scope_check CHECK (tenant_id IS NOT NULL OR owner_actor_id IS NOT NULL),
  CONSTRAINT auth_step_up_resource_authority_soft_delete_check CHECK ((status = 'soft_deleted') = (soft_deleted_at IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS auth_step_up_resource_authority_tenant_idx
  ON auth_step_up_resource_authority (tenant_id, target_type, target_id)
  WHERE tenant_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_step_up_resource_authority_owner_idx
  ON auth_step_up_resource_authority (owner_actor_id, target_type, target_id)
  WHERE owner_actor_id IS NOT NULL;

ALTER TABLE auth_step_up_resource_authority ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_step_up_resource_authority FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_step_up_resource_authority_tenant_isolation ON auth_step_up_resource_authority;
CREATE POLICY auth_step_up_resource_authority_tenant_isolation ON auth_step_up_resource_authority
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND owner_actor_id = CASE
        WHEN NULLIF(current_setting('app.actor_id', true), '') ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        THEN NULLIF(current_setting('app.actor_id', true), '')::uuid
        ELSE NULL
      END
    )
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND owner_actor_id = CASE
        WHEN NULLIF(current_setting('app.actor_id', true), '') ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
        THEN NULLIF(current_setting('app.actor_id', true), '')::uuid
        ELSE NULL
      END
    )
  );

CREATE TABLE IF NOT EXISTS auth_step_up_action (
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
  disabled_at TIMESTAMPTZ,
  disabled_reason TEXT,
  disabled_by_actor_id UUID REFERENCES auth_actor_identity(actor_id),
  CONSTRAINT auth_step_up_action_key_check CHECK (action_key ~ '^[a-z][a-z0-9_]*$'),
  CONSTRAINT auth_step_up_action_owner_spec_check CHECK (length(owner_spec_id) BETWEEN 3 AND 40),
  CONSTRAINT auth_step_up_action_capability_check CHECK (length(capability) BETWEEN 3 AND 160),
  CONSTRAINT auth_step_up_action_allowed_actor_types_check CHECK (
    COALESCE(array_length(allowed_actor_types, 1), 0) > 0
    AND allowed_actor_types <@ ARRAY['customer', 'tenant_member', 'platform_member']::TEXT[]
  ),
  CONSTRAINT auth_step_up_action_proof_policy_check CHECK (proof_policy IN (
    'customer_otp_device',
    'customer_old_and_new_phone_device',
    'staff_totp_or_webauthn',
    'staff_strong_plus_two_person',
    'customer_or_staff_strong'
  )),
  CONSTRAINT auth_step_up_action_ttl_seconds_check CHECK (ttl_seconds BETWEEN 60 AND 300),
  CONSTRAINT auth_step_up_action_target_binding_check CHECK (target_binding IN (
    'none',
    'actor',
    'tenant',
    'resource',
    'case'
  )),
  CONSTRAINT auth_step_up_action_two_person_policy_check CHECK (two_person_policy IN (
    'not_required',
    'required',
    'conditional_by_payload'
  )),
  CONSTRAINT auth_step_up_action_route_patterns_check CHECK (
    COALESCE(array_length(route_patterns, 1), 0) > 0
    OR enabled = false
  ),
  CONSTRAINT auth_step_up_action_route_patterns_no_blank_check CHECK (
    array_position(route_patterns, '') IS NULL
  ),
  CONSTRAINT auth_step_up_action_audit_event_check CHECK (audit_event IN (
    'auth.step_up.challenge_created',
    'auth.step_up.proof_verified',
    'auth.step_up.denied',
    'auth.step_up.consumed'
  )),
  CONSTRAINT auth_step_up_action_enforcement_mode_check CHECK (enforcement_mode IN (
    'shadow',
    'enforce',
    'disabled'
  )),
  CONSTRAINT auth_step_up_action_registry_version_check CHECK (registry_version >= 1),
  CONSTRAINT auth_step_up_action_disabled_metadata_check CHECK (
    (
      enforcement_mode = 'disabled'
      AND disabled_at IS NOT NULL
      AND disabled_reason IS NOT NULL
      AND disabled_by_actor_id IS NOT NULL
    )
    OR (
      enforcement_mode <> 'disabled'
      AND disabled_at IS NULL
      AND disabled_reason IS NULL
      AND disabled_by_actor_id IS NULL
    )
  )
);

CREATE INDEX IF NOT EXISTS auth_step_up_action_route_patterns_idx
  ON auth_step_up_action USING GIN (route_patterns);

CREATE INDEX IF NOT EXISTS auth_step_up_action_registry_version_idx
  ON auth_step_up_action (registry_version);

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
  ('session_logout_all', 'V2-026', 'auth.session.logout_all_own', ARRAY['customer', 'tenant_member', 'platform_member']::TEXT[], 'customer_or_staff_strong', 120, 'actor', 'not_required', ARRAY['POST /v1/auth/logout-all', 'DELETE /v1/auth/sessions/{session_id}']::TEXT[], 'auth.step_up.denied', false, 'shadow', 1),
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

CREATE TABLE IF NOT EXISTS auth_step_up_challenge (
  id UUID PRIMARY KEY,
  action_key TEXT NOT NULL REFERENCES auth_step_up_action(action_key),
  capability TEXT NOT NULL,
  registry_version INTEGER NOT NULL,
  tenant_id UUID,
  actor_id UUID NOT NULL REFERENCES auth_actor_identity(actor_id),
  session_id TEXT NOT NULL,
  device_binding_id UUID REFERENCES auth_device_binding(id),
  target_type TEXT NOT NULL,
  target_id TEXT NOT NULL,
  target_hash TEXT NOT NULL,
  case_id UUID,
  risk_decision_id UUID NOT NULL,
  challenge_nonce_hash TEXT NOT NULL,
  nonce_version TEXT NOT NULL,
  proof_method TEXT,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  proof_verified_at TIMESTAMPTZ,
  proof_attempt_count INTEGER NOT NULL DEFAULT 0,
  CONSTRAINT auth_step_up_challenge_capability_check CHECK (length(capability) BETWEEN 3 AND 160),
  CONSTRAINT auth_step_up_challenge_registry_version_check CHECK (registry_version >= 1),
  CONSTRAINT auth_step_up_challenge_session_id_check CHECK (session_id ~ '^zs_[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}$'),
  CONSTRAINT auth_step_up_challenge_target_type_check CHECK (length(target_type) BETWEEN 2 AND 80),
  CONSTRAINT auth_step_up_challenge_target_id_check CHECK (length(target_id) BETWEEN 2 AND 160),
  CONSTRAINT auth_step_up_challenge_target_hash_check CHECK (target_hash ~ '^v1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'),
  CONSTRAINT auth_step_up_challenge_nonce_hash_check CHECK (challenge_nonce_hash ~ '^v1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'),
  CONSTRAINT auth_step_up_challenge_nonce_version_check CHECK (nonce_version = 'step-up-nonce-v1'),
  CONSTRAINT auth_step_up_challenge_proof_method_check CHECK (
    proof_method IS NULL OR proof_method IN ('otp', 'totp', 'webauthn', 'passkey', 'two_person')
  ),
  CONSTRAINT auth_step_up_challenge_status_check CHECK (status IN (
    'created',
    'proof_pending',
    'proof_verified',
    'token_issued',
    'consumed',
    'expired',
    'denied',
    'cancelled'
  )),
  CONSTRAINT auth_step_up_challenge_expires_after_created_check CHECK (expires_at > created_at),
  CONSTRAINT auth_step_up_challenge_verified_after_created_check CHECK (proof_verified_at IS NULL OR proof_verified_at >= created_at),
  CONSTRAINT auth_step_up_challenge_attempts_check CHECK (proof_attempt_count BETWEEN 0 AND 5)
);

CREATE INDEX IF NOT EXISTS auth_step_up_challenge_actor_action_created_idx
  ON auth_step_up_challenge (actor_id, action_key, created_at DESC);

CREATE INDEX IF NOT EXISTS auth_step_up_challenge_active_lookup_idx
  ON auth_step_up_challenge (session_id, action_key, target_hash, expires_at)
  WHERE status IN ('created', 'proof_pending', 'proof_verified', 'token_issued');

CREATE UNIQUE INDEX IF NOT EXISTS auth_step_up_challenge_active_unique_idx
  ON auth_step_up_challenge (session_id, action_key, target_hash)
  WHERE status IN ('created', 'proof_pending', 'proof_verified', 'token_issued');

CREATE INDEX IF NOT EXISTS auth_step_up_challenge_target_hash_idx
  ON auth_step_up_challenge (target_hash);

CREATE INDEX IF NOT EXISTS auth_step_up_challenge_case_idx
  ON auth_step_up_challenge (case_id)
  WHERE case_id IS NOT NULL;

ALTER TABLE auth_step_up_challenge ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_step_up_challenge FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_step_up_challenge_tenant_isolation ON auth_step_up_challenge;
CREATE POLICY auth_step_up_challenge_tenant_isolation ON auth_step_up_challenge
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  );

CREATE TABLE IF NOT EXISTS auth_step_up_token (
  jti_hash BYTEA PRIMARY KEY,
  challenge_id UUID NOT NULL REFERENCES auth_step_up_challenge(id),
  action_key TEXT NOT NULL REFERENCES auth_step_up_action(action_key),
  capability TEXT NOT NULL,
  registry_version INTEGER NOT NULL,
  session_id TEXT,
  device_binding_id UUID REFERENCES auth_device_binding(id),
  tenant_id UUID,
  target_hash TEXT NOT NULL,
  challenge_nonce_hash TEXT NOT NULL,
  status TEXT NOT NULL,
  issued_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  consumed_at TIMESTAMPTZ,
  consuming_request_id UUID,
  CONSTRAINT auth_step_up_token_jti_hash_check CHECK (length(jti_hash) = 32),
  CONSTRAINT auth_step_up_token_capability_check CHECK (length(capability) BETWEEN 3 AND 160),
  CONSTRAINT auth_step_up_token_registry_version_check CHECK (registry_version >= 1),
  CONSTRAINT auth_step_up_token_session_id_check CHECK (session_id IS NULL OR session_id ~ '^zs_[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}$'),
  CONSTRAINT auth_step_up_token_target_hash_check CHECK (target_hash ~ '^v1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'),
  CONSTRAINT auth_step_up_token_nonce_hash_check CHECK (challenge_nonce_hash ~ '^v1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'),
  CONSTRAINT auth_step_up_token_status_check CHECK (status IN ('issued', 'consumed', 'expired', 'revoked')),
  CONSTRAINT auth_step_up_token_expires_after_issued_check CHECK (expires_at > issued_at),
  CONSTRAINT auth_step_up_token_consumed_status_check CHECK (
    (status = 'consumed' AND consumed_at IS NOT NULL AND consuming_request_id IS NOT NULL)
    OR (status <> 'consumed' AND consumed_at IS NULL AND consuming_request_id IS NULL)
  )
);

CREATE INDEX IF NOT EXISTS auth_step_up_token_challenge_idx
  ON auth_step_up_token (challenge_id);

CREATE INDEX IF NOT EXISTS auth_step_up_token_issued_expiry_idx
  ON auth_step_up_token (expires_at)
  WHERE status = 'issued';

CREATE INDEX IF NOT EXISTS auth_step_up_token_session_action_idx
  ON auth_step_up_token (session_id, action_key, expires_at DESC)
  WHERE session_id IS NOT NULL;

ALTER TABLE auth_step_up_token ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_step_up_token FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_step_up_token_tenant_isolation ON auth_step_up_token;
CREATE POLICY auth_step_up_token_tenant_isolation ON auth_step_up_token
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  );

CREATE TABLE IF NOT EXISTS auth_two_person_approval (
  request_id UUID PRIMARY KEY,
  action_key TEXT NOT NULL REFERENCES auth_step_up_action(action_key),
  target_hash TEXT NOT NULL,
  tenant_id UUID,
  case_id UUID,
  requester_actor_id UUID NOT NULL REFERENCES auth_actor_identity(actor_id),
  requester_session_id TEXT NOT NULL,
  requester_device_binding_id UUID NOT NULL REFERENCES auth_device_binding(id),
  approver_actor_id UUID REFERENCES auth_actor_identity(actor_id),
  approver_session_id TEXT,
  approver_device_binding_id UUID REFERENCES auth_device_binding(id),
  requester_step_up_token_jti_hash BYTEA NOT NULL REFERENCES auth_step_up_token(jti_hash),
  approver_step_up_token_jti_hash BYTEA REFERENCES auth_step_up_token(jti_hash),
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  approved_at TIMESTAMPTZ,
  executed_at TIMESTAMPTZ,
  reason_code TEXT NOT NULL DEFAULT 'none',
  CONSTRAINT auth_two_person_approval_target_hash_check CHECK (target_hash ~ '^v1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'),
  CONSTRAINT auth_two_person_requester_session_id_check CHECK (requester_session_id ~ '^zs_[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}$'),
  CONSTRAINT auth_two_person_approver_session_id_check CHECK (
    approver_session_id IS NULL OR approver_session_id ~ '^zs_[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}$'
  ),
  CONSTRAINT auth_two_person_requester_token_hash_check CHECK (
    octet_length(requester_step_up_token_jti_hash) = 32
    AND requester_step_up_token_jti_hash <> decode(repeat('00', 32), 'hex')
  ),
  CONSTRAINT auth_two_person_approver_token_hash_check CHECK (
    approver_step_up_token_jti_hash IS NULL
    OR (
      octet_length(approver_step_up_token_jti_hash) = 32
      AND approver_step_up_token_jti_hash <> decode(repeat('00', 32), 'hex')
    )
  ),
  CONSTRAINT auth_two_person_requester_approver_token_distinct_check CHECK (
    approver_step_up_token_jti_hash IS NULL
    OR requester_step_up_token_jti_hash <> approver_step_up_token_jti_hash
  ),
  CONSTRAINT auth_two_person_status_check CHECK (status IN (
    'requested',
    'pending_approval',
    'approved',
    'rejected',
    'expired',
    'cancelled',
    'executed'
  )),
  CONSTRAINT auth_two_person_expires_after_created_check CHECK (expires_at > created_at),
  CONSTRAINT auth_two_person_expires_max_check CHECK (expires_at <= created_at + INTERVAL '15 minutes'),
  CONSTRAINT auth_two_person_approved_after_created_check CHECK (approved_at IS NULL OR approved_at >= created_at),
  CONSTRAINT auth_two_person_executed_after_approved_check CHECK (
    executed_at IS NULL OR (approved_at IS NOT NULL AND executed_at >= approved_at)
  ),
  CONSTRAINT auth_two_person_approver_distinct_check CHECK (
    approver_actor_id IS NULL OR requester_actor_id <> approver_actor_id
  ),
  CONSTRAINT auth_two_person_approver_session_distinct_check CHECK (
    approver_session_id IS NULL OR requester_session_id <> approver_session_id
  ),
  CONSTRAINT auth_two_person_approver_device_distinct_check CHECK (
    approver_device_binding_id IS NULL OR requester_device_binding_id <> approver_device_binding_id
  ),
  CONSTRAINT auth_two_person_approved_fields_check CHECK (
    (
      status IN ('approved', 'executed')
      AND approver_actor_id IS NOT NULL
      AND approver_session_id IS NOT NULL
      AND approver_device_binding_id IS NOT NULL
      AND approver_step_up_token_jti_hash IS NOT NULL
      AND approved_at IS NOT NULL
    )
    OR status NOT IN ('approved', 'executed')
  ),
  CONSTRAINT auth_two_person_executed_status_check CHECK (
    (status = 'executed' AND executed_at IS NOT NULL)
    OR (status <> 'executed' AND executed_at IS NULL)
  ),
  CONSTRAINT auth_two_person_reason_code_check CHECK (reason_code IN (
    'none',
    'audit_write_failed',
    'capability_denied',
    'case_required',
    'registry_missing',
    'registry_disabled',
    'same_actor_denied',
    'target_mismatch',
    'token_consumed',
    'token_expired',
    'two_person_required'
  ))
);

CREATE UNIQUE INDEX IF NOT EXISTS auth_two_person_approval_active_unique_idx
  ON auth_two_person_approval (action_key, target_hash, requester_actor_id)
  WHERE status IN ('requested', 'pending_approval', 'approved');

CREATE UNIQUE INDEX IF NOT EXISTS auth_two_person_requester_token_unique_idx
  ON auth_two_person_approval (requester_step_up_token_jti_hash);

CREATE UNIQUE INDEX IF NOT EXISTS auth_two_person_approver_token_unique_idx
  ON auth_two_person_approval (approver_step_up_token_jti_hash)
  WHERE approver_step_up_token_jti_hash IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_two_person_approval_target_idx
  ON auth_two_person_approval (action_key, target_hash, status, expires_at);

CREATE INDEX IF NOT EXISTS auth_two_person_approval_requester_idx
  ON auth_two_person_approval (requester_actor_id, created_at DESC);

CREATE INDEX IF NOT EXISTS auth_two_person_approval_approver_idx
  ON auth_two_person_approval (approver_actor_id, approved_at DESC)
  WHERE approver_actor_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_two_person_approval_case_idx
  ON auth_two_person_approval (case_id)
  WHERE case_id IS NOT NULL;

ALTER TABLE auth_two_person_approval ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_two_person_approval FORCE ROW LEVEL SECURITY;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth_two_person_approval_scope_visible(row_tenant_id UUID, row_case_id UUID)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
AS $$
  SELECT
    (
      row_tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
      OR (
        row_tenant_id IS NULL
        AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
      )
    )
    AND (
      row_case_id IS NULL
      OR EXISTS (
        SELECT 1
        FROM auth_actor_capability capability
        WHERE capability.actor_id = CASE
            WHEN NULLIF(current_setting('app.actor_id', true), '') ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$'
            THEN NULLIF(current_setting('app.actor_id', true), '')::uuid
            ELSE NULL
          END
          AND capability.source = 'support_case'
          AND capability.case_id = row_case_id
          AND (
            row_tenant_id IS NULL
            OR capability.tenant_id = row_tenant_id
          )
          AND capability.status = 'active'
          AND (capability.expires_at IS NULL OR capability.expires_at > now())
      )
    );
$$;
-- +goose StatementEnd

DROP POLICY IF EXISTS auth_two_person_approval_tenant_isolation ON auth_two_person_approval;
CREATE POLICY auth_two_person_approval_tenant_isolation ON auth_two_person_approval
  USING (auth_two_person_approval_scope_visible(tenant_id, case_id))
  WITH CHECK (auth_two_person_approval_scope_visible(tenant_id, case_id));

CREATE TABLE IF NOT EXISTS auth_two_person_approval_proof_use (
  proof_jti_hash BYTEA PRIMARY KEY REFERENCES auth_step_up_token(jti_hash),
  request_id UUID NOT NULL REFERENCES auth_two_person_approval(request_id) ON DELETE CASCADE,
  tenant_id UUID,
  case_id UUID,
  proof_role TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT auth_two_person_approval_proof_use_hash_check CHECK (
    octet_length(proof_jti_hash) = 32
    AND proof_jti_hash <> decode(repeat('00', 32), 'hex')
  ),
  CONSTRAINT auth_two_person_approval_proof_use_role_check CHECK (proof_role IN ('requester', 'approver'))
);

CREATE INDEX IF NOT EXISTS auth_two_person_approval_proof_use_request_idx
  ON auth_two_person_approval_proof_use (request_id);

CREATE INDEX IF NOT EXISTS auth_two_person_approval_proof_use_case_idx
  ON auth_two_person_approval_proof_use (case_id)
  WHERE case_id IS NOT NULL;

ALTER TABLE auth_two_person_approval_proof_use ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_two_person_approval_proof_use FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_two_person_approval_proof_use_tenant_isolation ON auth_two_person_approval_proof_use;
CREATE POLICY auth_two_person_approval_proof_use_tenant_isolation ON auth_two_person_approval_proof_use
  USING (auth_two_person_approval_scope_visible(tenant_id, case_id))
  WITH CHECK (auth_two_person_approval_scope_visible(tenant_id, case_id));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION auth_two_person_approval_scope_guard()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
  binding TEXT;
BEGIN
  SELECT target_binding
  INTO binding
  FROM auth_step_up_action
  WHERE action_key = NEW.action_key;

  IF binding IS NULL THEN
    RAISE EXCEPTION 'auth_two_person_approval action_key is not registered';
  END IF;

  IF binding = 'tenant' AND NEW.tenant_id IS NULL THEN
    RAISE EXCEPTION 'tenant-scoped two-person approval requires tenant_id';
  END IF;

  IF binding = 'case' AND NEW.case_id IS NULL THEN
    RAISE EXCEPTION 'case-scoped two-person approval requires case_id';
  END IF;

  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS auth_two_person_approval_scope_guard_trigger ON auth_two_person_approval;
CREATE TRIGGER auth_two_person_approval_scope_guard_trigger
  BEFORE INSERT OR UPDATE OF action_key, tenant_id, case_id ON auth_two_person_approval
  FOR EACH ROW
  EXECUTE FUNCTION auth_two_person_approval_scope_guard();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION sync_auth_two_person_approval_proof_use()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
  DELETE FROM auth_two_person_approval_proof_use
  WHERE request_id = NEW.request_id;

  INSERT INTO auth_two_person_approval_proof_use (
    proof_jti_hash,
    request_id,
    tenant_id,
    case_id,
    proof_role
  )
  VALUES (
    NEW.requester_step_up_token_jti_hash,
    NEW.request_id,
    NEW.tenant_id,
    NEW.case_id,
    'requester'
  );

  IF NEW.approver_step_up_token_jti_hash IS NOT NULL THEN
    INSERT INTO auth_two_person_approval_proof_use (
      proof_jti_hash,
      request_id,
      tenant_id,
      case_id,
      proof_role
    )
    VALUES (
      NEW.approver_step_up_token_jti_hash,
      NEW.request_id,
      NEW.tenant_id,
      NEW.case_id,
      'approver'
    );
  END IF;

  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS auth_two_person_approval_proof_use_sync_trigger ON auth_two_person_approval;
CREATE TRIGGER auth_two_person_approval_proof_use_sync_trigger
  AFTER INSERT OR UPDATE OF requester_step_up_token_jti_hash, approver_step_up_token_jti_hash, tenant_id, case_id ON auth_two_person_approval
  FOR EACH ROW
  EXECUTE FUNCTION sync_auth_two_person_approval_proof_use();

CREATE TABLE IF NOT EXISTS auth_support_recovery_case (
  case_id UUID PRIMARY KEY,
  phone_hmac BYTEA NOT NULL,
  target_actor_id UUID REFERENCES auth_actor_identity(actor_id),
  risk_state_before TEXT NOT NULL,
  risk_state_after TEXT NOT NULL,
  requester_actor_id UUID REFERENCES auth_actor_identity(actor_id),
  approver_actor_id UUID REFERENCES auth_actor_identity(actor_id),
  status TEXT NOT NULL,
  evidence_refs TEXT[] NOT NULL DEFAULT '{}'::TEXT[],
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + INTERVAL '24 hours'),
  approved_at TIMESTAMPTZ,
  executed_at TIMESTAMPTZ,
  rolled_back_at TIMESTAMPTZ,
  rollback_reason TEXT,
  CONSTRAINT auth_support_recovery_case_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),
  CONSTRAINT auth_support_recovery_case_phone_hmac_nonzero_check CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_support_recovery_case_status_check CHECK (status IN ('opened', 'awaiting_evidence', 'pending_second_approval', 'approved', 'executed', 'denied', 'rolled_back', 'expired')),
  CONSTRAINT auth_support_recovery_case_risk_before_check CHECK (risk_state_before IN ('clear', 'manual_monitoring', 'recent_port', 'recycled_suspected', 'blocklisted', 'dpdp_phone_lock', 'provider_unknown', 'support_review', 'denied')),
  CONSTRAINT auth_support_recovery_case_risk_after_check CHECK (risk_state_after IN ('clear', 'manual_monitoring', 'recent_port', 'recycled_suspected', 'blocklisted', 'dpdp_phone_lock', 'provider_unknown', 'support_review', 'denied')),
  CONSTRAINT auth_support_recovery_case_distinct_approver_check CHECK (approver_actor_id IS NULL OR requester_actor_id IS NULL OR approver_actor_id <> requester_actor_id),
  CONSTRAINT auth_support_recovery_case_expires_after_created_check CHECK (expires_at > created_at),
  CONSTRAINT auth_support_recovery_case_expires_max_check CHECK (expires_at <= created_at + INTERVAL '24 hours'),
  CONSTRAINT auth_support_recovery_case_approved_at_check CHECK (approved_at IS NULL OR approved_at >= created_at),
  CONSTRAINT auth_support_recovery_case_executed_at_check CHECK (executed_at IS NULL OR (approved_at IS NOT NULL AND executed_at >= approved_at)),
  CONSTRAINT auth_support_recovery_case_rolled_back_check CHECK (status <> 'rolled_back' OR (rolled_back_at IS NOT NULL AND rollback_reason IS NOT NULL)),
  CONSTRAINT auth_support_recovery_case_evidence_refs_no_blank_check CHECK (array_position(evidence_refs, '') IS NULL),
  CONSTRAINT auth_support_recovery_case_evidence_refs_max_check CHECK (COALESCE(array_length(evidence_refs, 1), 0) <= 20),
  CONSTRAINT auth_support_recovery_case_approval_status_check CHECK (
    status NOT IN ('approved', 'executed', 'rolled_back')
    OR (
      requester_actor_id IS NOT NULL
      AND approver_actor_id IS NOT NULL
      AND approved_at IS NOT NULL
      AND COALESCE(array_length(evidence_refs, 1), 0) > 0
    )
  ),
  CONSTRAINT auth_support_recovery_case_execution_status_check CHECK (
    status <> 'executed'
    OR executed_at IS NOT NULL
  )
);

CREATE INDEX IF NOT EXISTS auth_support_recovery_case_phone_idx
  ON auth_support_recovery_case (phone_hmac);

CREATE INDEX IF NOT EXISTS auth_support_recovery_case_target_actor_idx
  ON auth_support_recovery_case (target_actor_id)
  WHERE target_actor_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_support_recovery_case_status_expires_idx
  ON auth_support_recovery_case (status, expires_at);

ALTER TABLE auth_support_recovery_case ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_support_recovery_case FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_support_recovery_case_platform_case_isolation ON auth_support_recovery_case;
CREATE POLICY auth_support_recovery_case_platform_case_isolation ON auth_support_recovery_case
  USING (auth_two_person_approval_scope_visible(NULL, case_id))
  WITH CHECK (auth_two_person_approval_scope_visible(NULL, case_id));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_auth_support_recovery_case_approved_target_drift()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF OLD.status IN ('approved', 'executed', 'rolled_back') AND (
    NEW.phone_hmac IS DISTINCT FROM OLD.phone_hmac
    OR NEW.target_actor_id IS DISTINCT FROM OLD.target_actor_id
    OR NEW.risk_state_before IS DISTINCT FROM OLD.risk_state_before
    OR NEW.risk_state_after IS DISTINCT FROM OLD.risk_state_after
    OR NEW.requester_actor_id IS DISTINCT FROM OLD.requester_actor_id
    OR NEW.approver_actor_id IS DISTINCT FROM OLD.approver_actor_id
    OR NEW.evidence_refs IS DISTINCT FROM OLD.evidence_refs
  ) THEN
    RAISE EXCEPTION 'auth_support_recovery_case_approved_target_drift_denied'
      USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS auth_support_recovery_case_approved_target_drift ON auth_support_recovery_case;
CREATE TRIGGER auth_support_recovery_case_approved_target_drift
  BEFORE UPDATE OF phone_hmac, target_actor_id, risk_state_before, risk_state_after, requester_actor_id, approver_actor_id, evidence_refs
  ON auth_support_recovery_case
  FOR EACH ROW
  EXECUTE FUNCTION prevent_auth_support_recovery_case_approved_target_drift();

CREATE TABLE IF NOT EXISTS auth_security_event (
  event_id UUID PRIMARY KEY,
  schema_version TEXT NOT NULL,
  event_name TEXT NOT NULL,
  tenant_id UUID,
  actor_id UUID,
  session_id TEXT,
  device_binding_id UUID,
  phone_hmac BYTEA,
  ip_hash BYTEA,
  action_key TEXT,
  target_hash TEXT,
  case_id UUID,
  request_id UUID NOT NULL,
  idempotency_record_ref_hash BYTEA,
  result TEXT NOT NULL,
  reason_code TEXT NOT NULL,
  risk_level TEXT NOT NULL,
  safe_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT auth_security_event_schema_version_check CHECK (schema_version = 'auth-security-event-v1'),
  CONSTRAINT auth_security_event_name_check CHECK (event_name IN (
    'auth.otp.requested',
    'auth.otp.verified',
    'auth.otp.failed',
    'auth.identity_adapter.accepted',
    'auth.identity_adapter.denied',
    'auth.identity_adapter.reconciled',
    'auth.step_up.challenge_created',
    'auth.step_up.proof_verified',
    'auth.step_up.denied',
    'auth.step_up.consumed',
    'auth.two_person.requested',
    'auth.two_person.approved',
    'auth.support_recovery.opened',
    'auth.support_recovery.executed',
    'auth.support_recovery.rolled_back',
    'auth.raw_phone_accessed',
    'auth.registry.changed'
  )),
  CONSTRAINT auth_security_event_phone_hmac_len_check CHECK (phone_hmac IS NULL OR octet_length(phone_hmac) = 32),
  CONSTRAINT auth_security_event_phone_hmac_nonzero_check CHECK (phone_hmac IS NULL OR phone_hmac <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_security_event_ip_hash_len_check CHECK (ip_hash IS NULL OR octet_length(ip_hash) = 32),
  CONSTRAINT auth_security_event_ip_hash_nonzero_check CHECK (ip_hash IS NULL OR ip_hash <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_security_event_idempotency_ref_len_check CHECK (idempotency_record_ref_hash IS NULL OR octet_length(idempotency_record_ref_hash) = 32),
  CONSTRAINT auth_security_event_idempotency_ref_nonzero_check CHECK (idempotency_record_ref_hash IS NULL OR idempotency_record_ref_hash <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_security_event_reason_code_check CHECK (reason_code IN (
    'none',
    'rate_limit_phone',
    'rate_limit_ip',
    'rate_limit_device',
    'rate_limit_actor_action',
    'invalid_phone',
    'unsupported_client',
    'provider_timeout',
    'provider_5xx',
    'audit_write_failed',
    'otp_wrong',
    'otp_expired',
    'otp_max_attempts',
    'phone_blocklisted',
    'dpdp_phone_lock',
    'sim_swap_risk',
    'recycled_number_risk',
    'provider_unknown',
    'manual_monitoring',
    'device_binding_failed',
    'session_missing',
    'session_expired',
    'session_revoked',
    'kratos_unavailable',
    'identity_ambiguous',
    'assurance_downgraded',
    'reauth_required',
    'registry_missing',
    'registry_disabled',
    'capability_denied',
    'case_required',
    'target_not_owned',
    'target_mismatch',
    'nonce_mismatch',
    'token_consumed',
    'token_expired',
    'same_actor_denied',
    'two_person_required',
    'support_recovery_not_approved',
    'redis_unavailable',
    'kms_unavailable'
  )),
  CONSTRAINT auth_security_event_result_check CHECK (result IN (
    'requested',
    'accepted',
    'denied',
    'reconciled',
    'created',
    'verified',
    'failed',
    'consumed',
    'approved',
    'opened',
    'executed',
    'rolled_back',
    'changed',
    'suppressed',
    'queued',
    'sent'
  )),
  CONSTRAINT auth_security_event_risk_level_check CHECK (risk_level IN ('none', 'low', 'medium', 'high', 'critical')),
  CONSTRAINT auth_security_event_safe_payload_object_check CHECK (jsonb_typeof(safe_payload) = 'object')
);

CREATE INDEX IF NOT EXISTS auth_security_event_created_at_idx
  ON auth_security_event (created_at DESC);

CREATE INDEX IF NOT EXISTS auth_security_event_event_name_idx
  ON auth_security_event (event_name);

CREATE INDEX IF NOT EXISTS auth_security_event_actor_id_idx
  ON auth_security_event (actor_id)
  WHERE actor_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_security_event_tenant_id_idx
  ON auth_security_event (tenant_id)
  WHERE tenant_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_security_event_action_key_idx
  ON auth_security_event (action_key)
  WHERE action_key IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_security_event_case_id_idx
  ON auth_security_event (case_id)
  WHERE case_id IS NOT NULL;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_auth_security_event_mutation()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    RAISE EXCEPTION 'auth_security_event_append_only'
      USING ERRCODE = 'check_violation';
  END IF;
  IF TG_OP = 'DELETE' THEN
    RAISE EXCEPTION 'auth_security_event_append_only'
      USING ERRCODE = 'check_violation';
  END IF;
  RAISE EXCEPTION 'auth_security_event_append_only'
    USING ERRCODE = 'check_violation';
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS auth_security_event_append_only ON auth_security_event;
CREATE TRIGGER auth_security_event_append_only
  BEFORE UPDATE OR DELETE ON auth_security_event
  FOR EACH ROW
  EXECUTE FUNCTION prevent_auth_security_event_mutation();

ALTER TABLE auth_security_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_security_event FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_security_event_tenant_isolation ON auth_security_event;
CREATE POLICY auth_security_event_tenant_isolation ON auth_security_event
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    OR (
      tenant_id IS NULL
      AND NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    )
  );

-- +goose Down
-- Expand-only auth hardening migration. Tables are intentionally preserved.
