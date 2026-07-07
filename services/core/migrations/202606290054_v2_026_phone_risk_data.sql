-- +goose Up
CREATE TABLE IF NOT EXISTS auth_proof_send_decision (
  id UUID PRIMARY KEY,
  kratos_flow_ref_hash BYTEA,
  tenant_id UUID,
  actor_id UUID REFERENCES auth_actor_identity(actor_id),
  phone_hmac BYTEA NOT NULL,
  purpose TEXT NOT NULL,
  channel TEXT NOT NULL,
  status TEXT NOT NULL,
  provider_message_ref_hash BYTEA,
  risk_decision_id UUID NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT auth_proof_send_decision_kratos_flow_hash_len_check CHECK (kratos_flow_ref_hash IS NULL OR octet_length(kratos_flow_ref_hash) = 32),
  CONSTRAINT auth_proof_send_decision_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),
  CONSTRAINT auth_proof_send_decision_provider_ref_hash_len_check CHECK (provider_message_ref_hash IS NULL OR octet_length(provider_message_ref_hash) = 32),
  CONSTRAINT auth_proof_send_decision_phone_hmac_nonzero_check CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_proof_send_decision_purpose_check CHECK (purpose IN ('login', 'step_up', 'phone_change', 'account_recovery')),
  CONSTRAINT auth_proof_send_decision_channel_check CHECK (channel IN ('sms', 'whatsapp', 'none_suppressed', 'none_denied')),
  CONSTRAINT auth_proof_send_decision_status_check CHECK (status IN ('created', 'queued', 'sent', 'suppressed', 'risk_denied', 'provider_unavailable', 'flow_completed', 'expired')),
  CONSTRAINT auth_proof_send_decision_expires_after_created_check CHECK (expires_at > created_at)
);

CREATE INDEX IF NOT EXISTS auth_proof_send_decision_phone_purpose_created_idx
  ON auth_proof_send_decision (phone_hmac, purpose, created_at DESC);

CREATE INDEX IF NOT EXISTS auth_proof_send_decision_active_idx
  ON auth_proof_send_decision (phone_hmac, purpose)
  WHERE status IN ('created', 'queued', 'sent');

ALTER TABLE auth_proof_send_decision ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_proof_send_decision FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_proof_send_decision_tenant_isolation ON auth_proof_send_decision;
CREATE POLICY auth_proof_send_decision_tenant_isolation ON auth_proof_send_decision
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    OR
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  )
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
    OR
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
  );

CREATE TABLE IF NOT EXISTS auth_otp_verified_handoff (
  proof_flow_ref_hash BYTEA PRIMARY KEY,
  proof_send_decision_id UUID NOT NULL REFERENCES auth_proof_send_decision(id),
  tenant_id UUID NULL,
  purpose TEXT NOT NULL,
  actor_id UUID NOT NULL REFERENCES auth_actor_identity(actor_id),
  actor_type TEXT NOT NULL,
  session_id TEXT NOT NULL,
  device_binding_id UUID NOT NULL REFERENCES auth_device_binding(id),
  assurance_level TEXT NOT NULL,
  risk_level TEXT NOT NULL,
  verified_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT auth_otp_verified_handoff_flow_hash_len_check CHECK (octet_length(proof_flow_ref_hash) = 32),
  CONSTRAINT auth_otp_verified_handoff_flow_hash_nonzero_check CHECK (proof_flow_ref_hash <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_otp_verified_handoff_purpose_check CHECK (purpose IN ('login', 'step_up', 'phone_change', 'account_recovery')),
  CONSTRAINT auth_otp_verified_handoff_actor_type_check CHECK (actor_type IN ('customer', 'tenant_member', 'platform_member', 'service')),
  CONSTRAINT auth_otp_verified_handoff_session_id_check CHECK (session_id ~ '^zs_[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}$'),
  CONSTRAINT auth_otp_verified_handoff_assurance_check CHECK (assurance_level IN ('aal1', 'aal2')),
  CONSTRAINT auth_otp_verified_handoff_risk_level_check CHECK (risk_level IN ('none', 'low', 'medium', 'high', 'critical')),
  CONSTRAINT auth_otp_verified_handoff_expires_after_verified_check CHECK (expires_at > verified_at)
);

CREATE INDEX IF NOT EXISTS auth_otp_verified_handoff_actor_idx
  ON auth_otp_verified_handoff (actor_id, verified_at DESC);

CREATE INDEX IF NOT EXISTS auth_otp_verified_handoff_tenant_actor_idx
  ON auth_otp_verified_handoff (tenant_id, actor_id, verified_at DESC)
  WHERE tenant_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS auth_otp_verified_handoff_session_idx
  ON auth_otp_verified_handoff (session_id, expires_at DESC);

ALTER TABLE auth_otp_verified_handoff ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_otp_verified_handoff FORCE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS auth_otp_verified_handoff_platform_global ON auth_otp_verified_handoff;
CREATE POLICY auth_otp_verified_handoff_platform_global ON auth_otp_verified_handoff
  USING (NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid)
  WITH CHECK (NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid);

CREATE TABLE IF NOT EXISTS auth_phone_risk (
  phone_hmac BYTEA PRIMARY KEY,
  risk_state TEXT NOT NULL,
  risk_reasons TEXT[] NOT NULL DEFAULT '{}'::TEXT[],
  source TEXT NOT NULL,
  effective_until TIMESTAMPTZ,
  last_checked_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT auth_phone_risk_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),
  CONSTRAINT auth_phone_risk_phone_hmac_nonzero_check CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_phone_risk_state_check CHECK (risk_state IN ('clear', 'manual_monitoring', 'recent_port', 'recycled_suspected', 'blocklisted', 'dpdp_phone_lock', 'provider_unknown', 'support_review', 'denied')),
  CONSTRAINT auth_phone_risk_source_check CHECK (source IN ('msg91_hlr', 'manual', 'support_recovery', 'dpdp_erasure_pipeline', 'fraud_signal', 'phone_change', 'provider_outage')),
  CONSTRAINT auth_phone_risk_reason_codes_check CHECK (
    risk_reasons <@ ARRAY[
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
    ]::TEXT[]
  ),
  CONSTRAINT auth_phone_risk_temporary_until_check CHECK (
    risk_state NOT IN ('manual_monitoring', 'recent_port', 'recycled_suspected', 'provider_unknown', 'support_review')
    OR effective_until IS NOT NULL
  )
);

CREATE INDEX IF NOT EXISTS auth_phone_risk_state_until_idx
  ON auth_phone_risk (risk_state, effective_until);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_auth_phone_risk_locked_lowering()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  IF OLD.risk_state IN ('blocklisted', 'dpdp_phone_lock', 'denied')
     AND NEW.risk_state <> OLD.risk_state THEN
    RAISE EXCEPTION 'auth_phone_risk_locked_transition_denied'
      USING ERRCODE = 'check_violation';
  END IF;
  RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS auth_phone_risk_prevent_locked_lowering ON auth_phone_risk;
CREATE TRIGGER auth_phone_risk_prevent_locked_lowering
  BEFORE UPDATE OF risk_state ON auth_phone_risk
  FOR EACH ROW
  EXECUTE FUNCTION prevent_auth_phone_risk_locked_lowering();

CREATE TABLE IF NOT EXISTS auth_phone_blocklist (
  phone_hmac BYTEA PRIMARY KEY,
  reason TEXT NOT NULL,
  blocked_by_actor_id UUID,
  case_id UUID,
  blocked_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ,
  CONSTRAINT auth_phone_blocklist_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),
  CONSTRAINT auth_phone_blocklist_phone_hmac_nonzero_check CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_phone_blocklist_reason_check CHECK (reason IN ('fraud', 'abuse', 'chargeback', 'dpdp_erasure', 'manual_security', 'recycled_number')),
  CONSTRAINT auth_phone_blocklist_manual_case_check CHECK (reason <> 'manual_security' OR (blocked_by_actor_id IS NOT NULL AND case_id IS NOT NULL)),
  CONSTRAINT auth_phone_blocklist_expires_after_blocked_check CHECK (expires_at IS NULL OR expires_at > blocked_at)
);

CREATE INDEX IF NOT EXISTS auth_phone_blocklist_expires_idx
  ON auth_phone_blocklist (expires_at)
  WHERE expires_at IS NOT NULL;

-- +goose Down
-- Expand-only phone risk migration. Tables are intentionally preserved.
