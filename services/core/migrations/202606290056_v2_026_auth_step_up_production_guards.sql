-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_actor_identity_kratos_identity_hash_len_check'
      AND conrelid = to_regclass('auth_actor_identity')
  ) THEN
    ALTER TABLE auth_actor_identity
      ADD CONSTRAINT auth_actor_identity_kratos_identity_hash_len_check
      CHECK (octet_length(kratos_identity_id_hash) = 32) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_actor_identity_kratos_identity_hash_nonzero_check'
      AND conrelid = to_regclass('auth_actor_identity')
  ) THEN
    ALTER TABLE auth_actor_identity
      ADD CONSTRAINT auth_actor_identity_kratos_identity_hash_nonzero_check
      CHECK (kratos_identity_id_hash <> decode(repeat('00', 32), 'hex')) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_device_binding_secret_hash_len_check'
      AND conrelid = to_regclass('auth_device_binding')
  ) THEN
    ALTER TABLE auth_device_binding
      ADD CONSTRAINT auth_device_binding_secret_hash_len_check
      CHECK (binding_secret_hash IS NULL OR octet_length(binding_secret_hash) = 32) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_device_binding_last_seen_ip_hash_len_check'
      AND conrelid = to_regclass('auth_device_binding')
  ) THEN
    ALTER TABLE auth_device_binding
      ADD CONSTRAINT auth_device_binding_last_seen_ip_hash_len_check
      CHECK (last_seen_ip_hash IS NULL OR octet_length(last_seen_ip_hash) = 32) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_proof_send_decision_phone_hmac_nonzero_check'
      AND conrelid = to_regclass('auth_proof_send_decision')
  ) THEN
    ALTER TABLE auth_proof_send_decision
      ADD CONSTRAINT auth_proof_send_decision_phone_hmac_nonzero_check
      CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_phone_risk_phone_hmac_nonzero_check'
      AND conrelid = to_regclass('auth_phone_risk')
  ) THEN
    ALTER TABLE auth_phone_risk
      ADD CONSTRAINT auth_phone_risk_phone_hmac_nonzero_check
      CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_phone_risk_reason_codes_check'
      AND conrelid = to_regclass('auth_phone_risk')
  ) THEN
    ALTER TABLE auth_phone_risk
      ADD CONSTRAINT auth_phone_risk_reason_codes_check
      CHECK (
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
      ) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_phone_blocklist_phone_hmac_nonzero_check'
      AND conrelid = to_regclass('auth_phone_blocklist')
  ) THEN
    ALTER TABLE auth_phone_blocklist
      ADD CONSTRAINT auth_phone_blocklist_phone_hmac_nonzero_check
      CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')) NOT VALID;
  END IF;

  ALTER TABLE auth_actor_identity
    VALIDATE CONSTRAINT auth_actor_identity_kratos_identity_hash_len_check;
  ALTER TABLE auth_actor_identity
    VALIDATE CONSTRAINT auth_actor_identity_kratos_identity_hash_nonzero_check;
  ALTER TABLE auth_device_binding
    VALIDATE CONSTRAINT auth_device_binding_secret_hash_len_check;
  ALTER TABLE auth_device_binding
    VALIDATE CONSTRAINT auth_device_binding_last_seen_ip_hash_len_check;
  ALTER TABLE auth_proof_send_decision
    VALIDATE CONSTRAINT auth_proof_send_decision_phone_hmac_nonzero_check;
  ALTER TABLE auth_phone_risk
    VALIDATE CONSTRAINT auth_phone_risk_phone_hmac_nonzero_check;
  ALTER TABLE auth_phone_risk
    VALIDATE CONSTRAINT auth_phone_risk_reason_codes_check;
  ALTER TABLE auth_phone_blocklist
    VALIDATE CONSTRAINT auth_phone_blocklist_phone_hmac_nonzero_check;
END $$;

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

DROP TRIGGER IF EXISTS auth_device_binding_prevent_reactivation ON auth_device_binding;
CREATE TRIGGER auth_device_binding_prevent_reactivation
  BEFORE UPDATE OF status ON auth_device_binding
  FOR EACH ROW
  EXECUTE FUNCTION prevent_auth_device_binding_reactivation();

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

DROP TRIGGER IF EXISTS auth_phone_risk_prevent_locked_lowering ON auth_phone_risk;
CREATE TRIGGER auth_phone_risk_prevent_locked_lowering
  BEFORE UPDATE OF risk_state ON auth_phone_risk
  FOR EACH ROW
  EXECUTE FUNCTION prevent_auth_phone_risk_locked_lowering();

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
-- +goose StatementEnd

-- +goose Down
-- Expand-only production guard migration. Constraints, triggers, and views are intentionally preserved.
