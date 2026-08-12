-- +goose Up
CREATE TABLE public.initial_owner_signup_otp_recovery (
  recovery_id UUID PRIMARY KEY,
  signup_attempt_id UUID NOT NULL
    REFERENCES public.initial_owner_signup_attempt (signup_attempt_id),
  prior_idempotency_key_hash BYTEA NOT NULL,
  new_idempotency_key_hash BYTEA NOT NULL,
  request_id TEXT NOT NULL,
  reason TEXT NOT NULL,
  recovered_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT initial_owner_signup_otp_recovery_prior_hash_check
    CHECK (
      octet_length(prior_idempotency_key_hash) = 32
      AND prior_idempotency_key_hash
        <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_signup_otp_recovery_new_hash_check
    CHECK (
      octet_length(new_idempotency_key_hash) = 32
      AND new_idempotency_key_hash
        <> decode(repeat('00', 32), 'hex')
      AND new_idempotency_key_hash <> prior_idempotency_key_hash
    ),
  CONSTRAINT initial_owner_signup_otp_recovery_request_check
    CHECK (
      char_length(request_id) BETWEEN 1 AND 128
      AND request_id !~ E'[\\r\\n\\t]'
    ),
  CONSTRAINT initial_owner_signup_otp_recovery_reason_check
    CHECK (reason = 'expired_unstarted_dispatch')
);

ALTER TABLE public.initial_owner_signup_otp_recovery
  ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_signup_otp_recovery
  FORCE ROW LEVEL SECURITY;

CREATE POLICY initial_owner_signup_attempt_recovery_update
  ON public.initial_owner_signup_attempt
  FOR UPDATE
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
    AND state = 'prepared'
    AND version = 1
    AND expires_at <= statement_timestamp()
  )
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
    AND state = 'prepared'
    AND version = 1
    AND created_at <= statement_timestamp()
    AND expires_at > statement_timestamp()
    AND expires_at <= statement_timestamp() + INTERVAL '5 minutes'
  );

CREATE POLICY initial_owner_signup_otp_recovery_insert
  ON public.initial_owner_signup_otp_recovery
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
  );

CREATE POLICY initial_owner_signup_otp_recovery_select
  ON public.initial_owner_signup_otp_recovery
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
  idempotency_key_hash,
  created_request_id,
  created_at,
  expires_at
) ON TABLE public.initial_owner_signup_attempt
  TO zapna_core_runtime;

REVOKE ALL ON TABLE public.initial_owner_signup_otp_recovery
  FROM PUBLIC, zapna_core_runtime;
GRANT SELECT, INSERT
  ON TABLE public.initial_owner_signup_otp_recovery
  TO zapna_core_runtime;

-- +goose Down
-- Recovery receipts are security evidence. Reverse only through a separately
-- reviewed forward migration.
