-- +goose Up
ALTER TABLE public.initial_owner_signup_otp_recovery
  ADD COLUMN prior_proof_flow_ref_hash BYTEA,
  ADD COLUMN prior_otp_expires_at TIMESTAMPTZ;

ALTER TABLE public.initial_owner_signup_otp_recovery
  DROP CONSTRAINT initial_owner_signup_otp_recovery_reason_check;

ALTER TABLE public.initial_owner_signup_otp_recovery
  ADD CONSTRAINT initial_owner_signup_otp_recovery_reason_check
    CHECK (
      reason IN (
        'expired_unstarted_dispatch',
        'expired_sent_challenge'
      )
    ),
  ADD CONSTRAINT initial_owner_signup_otp_recovery_prior_challenge_check
    CHECK (
      (
        reason = 'expired_unstarted_dispatch'
        AND prior_proof_flow_ref_hash IS NULL
        AND prior_otp_expires_at IS NULL
      )
      OR (
        reason = 'expired_sent_challenge'
        AND octet_length(prior_proof_flow_ref_hash) = 32
        AND prior_proof_flow_ref_hash
          <> decode(repeat('00', 32), 'hex')
        AND prior_otp_expires_at IS NOT NULL
        AND prior_otp_expires_at <= recovered_at
      )
    ),
  ADD CONSTRAINT initial_owner_signup_otp_recovery_attempt_reason_unique
    UNIQUE (signup_attempt_id, reason);

CREATE POLICY initial_owner_signup_otp_start_recovery_update
  ON public.initial_owner_signup_otp_start
  FOR UPDATE
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
    AND otp_expires_at <= statement_timestamp()
  )
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
    AND recorded_at <= statement_timestamp()
    AND otp_expires_at > statement_timestamp()
  );

CREATE POLICY initial_owner_signup_otp_verified_reissue_select
  ON public.initial_owner_signup_otp_verified
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
  );

GRANT UPDATE (
  proof_flow_ref_hash,
  recorded_request_id,
  recorded_at,
  otp_expires_at
) ON TABLE public.initial_owner_signup_otp_start
  TO zapna_core_runtime;

-- +goose Down
-- Owner OTP recovery rows are security evidence. Reverse only through a
-- separately reviewed forward migration.
