-- +goose Up
CREATE TABLE IF NOT EXISTS auth_rate_limit_counter (
  bucket_id TEXT NOT NULL,
  bucket_key_hash BYTEA NOT NULL,
  window_start TIMESTAMPTZ NOT NULL,
  window_seconds INTEGER NOT NULL,
  count INTEGER NOT NULL,
  reset_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (bucket_id, bucket_key_hash, window_start),
  CONSTRAINT auth_rate_limit_counter_bucket_check CHECK (
    bucket_id IN (
      'auth.otp_send.phone_purpose.10m.v1',
      'auth.otp_send.phone_purpose.24h.v1',
      'auth.otp_send.ip_network_purpose.10m.v1',
      'auth.otp_send.device_purpose.10m.v1',
      'auth.proof_resend.decision.30s.v1',
      'auth.proof_verify_handoff.flow_ttl.v1',
      'auth.proof_verify_handoff.phone_purpose.10m.v1',
      'auth.identity_adapter_context.session.60s.v1',
      'auth.step_up_challenge.actor_action.10m.v1',
      'auth.step_up_challenge.target_action.30m.v1',
      'auth.step_up_proof_verify.challenge_ttl.v1',
      'auth.step_up_token_consume_denial.actor_action_target.5m.v1',
      'auth.support_recovery_risk_unlock.case.24h.v1'
    )
  ),
  CONSTRAINT auth_rate_limit_counter_key_hash_len_check CHECK (octet_length(bucket_key_hash) = 32),
  CONSTRAINT auth_rate_limit_counter_key_hash_nonzero_check CHECK (bucket_key_hash <> decode(repeat('00', 32), 'hex')),
  CONSTRAINT auth_rate_limit_counter_window_seconds_check CHECK (window_seconds > 0),
  CONSTRAINT auth_rate_limit_counter_count_check CHECK (count >= 1),
  CONSTRAINT auth_rate_limit_counter_reset_check CHECK (reset_at = window_start + (window_seconds * interval '1 second'))
);

CREATE INDEX IF NOT EXISTS auth_rate_limit_counter_reset_idx
  ON auth_rate_limit_counter (reset_at);

-- +goose Down
-- V2-026 rate-limit counters are operational evidence and are intentionally preserved.
