-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_proof_send_decision_kratos_flow_hash_len_check'
      AND conrelid = to_regclass('auth_proof_send_decision')
  ) THEN
    ALTER TABLE auth_proof_send_decision
      ADD CONSTRAINT auth_proof_send_decision_kratos_flow_hash_len_check
      CHECK (kratos_flow_ref_hash IS NULL OR octet_length(kratos_flow_ref_hash) = 32) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_proof_send_decision_phone_hmac_len_check'
      AND conrelid = to_regclass('auth_proof_send_decision')
  ) THEN
    ALTER TABLE auth_proof_send_decision
      ADD CONSTRAINT auth_proof_send_decision_phone_hmac_len_check
      CHECK (octet_length(phone_hmac) = 32) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_proof_send_decision_provider_ref_hash_len_check'
      AND conrelid = to_regclass('auth_proof_send_decision')
  ) THEN
    ALTER TABLE auth_proof_send_decision
      ADD CONSTRAINT auth_proof_send_decision_provider_ref_hash_len_check
      CHECK (provider_message_ref_hash IS NULL OR octet_length(provider_message_ref_hash) = 32) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_phone_risk_phone_hmac_len_check'
      AND conrelid = to_regclass('auth_phone_risk')
  ) THEN
    ALTER TABLE auth_phone_risk
      ADD CONSTRAINT auth_phone_risk_phone_hmac_len_check
      CHECK (octet_length(phone_hmac) = 32) NOT VALID;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'auth_phone_blocklist_phone_hmac_len_check'
      AND conrelid = to_regclass('auth_phone_blocklist')
  ) THEN
    ALTER TABLE auth_phone_blocklist
      ADD CONSTRAINT auth_phone_blocklist_phone_hmac_len_check
      CHECK (octet_length(phone_hmac) = 32) NOT VALID;
  END IF;

  ALTER TABLE auth_proof_send_decision
    VALIDATE CONSTRAINT auth_proof_send_decision_kratos_flow_hash_len_check;
  ALTER TABLE auth_proof_send_decision
    VALIDATE CONSTRAINT auth_proof_send_decision_phone_hmac_len_check;
  ALTER TABLE auth_proof_send_decision
    VALIDATE CONSTRAINT auth_proof_send_decision_provider_ref_hash_len_check;
  ALTER TABLE auth_phone_risk
    VALIDATE CONSTRAINT auth_phone_risk_phone_hmac_len_check;
  ALTER TABLE auth_phone_blocklist
    VALIDATE CONSTRAINT auth_phone_blocklist_phone_hmac_len_check;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Expand-only phone digest constraints migration. Constraints are intentionally preserved.
