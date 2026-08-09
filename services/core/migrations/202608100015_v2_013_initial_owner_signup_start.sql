-- +goose Up
-- The invite-protected owner bootstrap starts with one durable, idempotent
-- OTP attempt. Raw phone numbers, invitation secrets, and OTP provider
-- references are never persisted.
ALTER TABLE public.auth_proof_send_decision
  DROP CONSTRAINT auth_proof_send_decision_purpose_check;

ALTER TABLE public.auth_proof_send_decision
  ADD CONSTRAINT auth_proof_send_decision_purpose_check
  CHECK (
    purpose IN (
      'login',
      'step_up',
      'phone_change',
      'account_recovery',
      'initial_owner_signup'
    )
  );

ALTER TABLE public.auth_otp_verified_handoff
  DROP CONSTRAINT auth_otp_verified_handoff_purpose_check;

ALTER TABLE public.auth_otp_verified_handoff
  ADD CONSTRAINT auth_otp_verified_handoff_purpose_check
  CHECK (
    purpose IN (
      'login',
      'step_up',
      'phone_change',
      'account_recovery',
      'initial_owner_signup'
    )
  );

DROP POLICY IF EXISTS initial_owner_invitation_onboarding_select
  ON public.initial_owner_invitation;

CREATE POLICY initial_owner_invitation_onboarding_select
  ON public.initial_owner_invitation
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND (
      (
        current_setting('app.actor_id', true) =
          'service:owner-invite-provisioner'
        AND current_setting('app.platform_action', true) =
          'owner.invite.provision'
      )
      OR (
        current_setting('app.actor_id', true) =
          'service:owner-onboarding'
        AND current_setting('app.platform_action', true) IN (
          'owner.signup.start',
          'owner.invite.lookup',
          'owner.invite.consume'
        )
      )
    )
  );

CREATE TABLE public.initial_owner_signup_attempt (
  signup_attempt_id UUID PRIMARY KEY,
  invitation_id UUID NOT NULL
    REFERENCES public.initial_owner_invitation (invitation_id)
    UNIQUE,
  owner_phone_hmac BYTEA NOT NULL,
  idempotency_key_hash BYTEA NOT NULL UNIQUE,
  state TEXT NOT NULL,
  version BIGINT NOT NULL,
  created_request_id TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT initial_owner_signup_attempt_phone_hmac_check
    CHECK (
      octet_length(owner_phone_hmac) = 32
      AND owner_phone_hmac <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_signup_attempt_idempotency_hash_check
    CHECK (
      octet_length(idempotency_key_hash) = 32
      AND idempotency_key_hash <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_signup_attempt_state_check
    CHECK (state = 'prepared'),
  CONSTRAINT initial_owner_signup_attempt_version_check
    CHECK (version = 1),
  CONSTRAINT initial_owner_signup_attempt_request_check
    CHECK (
      char_length(created_request_id) BETWEEN 1 AND 128
      AND created_request_id !~ E'[\\r\\n\\t]'
    ),
  CONSTRAINT initial_owner_signup_attempt_expiry_check
    CHECK (
      expires_at > created_at
      AND expires_at <= created_at + INTERVAL '5 minutes'
    )
);

CREATE INDEX initial_owner_signup_attempt_expiry_idx
  ON public.initial_owner_signup_attempt (expires_at);

CREATE TABLE public.initial_owner_signup_otp_start (
  signup_attempt_id UUID PRIMARY KEY
    REFERENCES public.initial_owner_signup_attempt (signup_attempt_id),
  proof_flow_ref_hash BYTEA NOT NULL UNIQUE,
  recorded_request_id TEXT NOT NULL,
  recorded_at TIMESTAMPTZ NOT NULL,
  otp_expires_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT initial_owner_signup_otp_start_proof_hash_check
    CHECK (
      octet_length(proof_flow_ref_hash) = 32
      AND proof_flow_ref_hash <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_signup_otp_start_request_check
    CHECK (
      char_length(recorded_request_id) BETWEEN 1 AND 128
      AND recorded_request_id !~ E'[\\r\\n\\t]'
    ),
  CONSTRAINT initial_owner_signup_otp_start_expiry_check
    CHECK (otp_expires_at > recorded_at)
);

ALTER TABLE public.initial_owner_signup_attempt ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_signup_attempt FORCE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_signup_otp_start ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_signup_otp_start FORCE ROW LEVEL SECURITY;

CREATE POLICY initial_owner_signup_attempt_start_select
  ON public.initial_owner_signup_attempt
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
  );

CREATE POLICY initial_owner_signup_attempt_start_insert
  ON public.initial_owner_signup_attempt
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
    AND state = 'prepared'
    AND version = 1
  );

CREATE POLICY initial_owner_signup_otp_start_select
  ON public.initial_owner_signup_otp_start
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
  );

CREATE POLICY initial_owner_signup_otp_start_insert
  ON public.initial_owner_signup_otp_start
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.start'
  );

REVOKE ALL ON TABLE public.initial_owner_signup_attempt
  FROM PUBLIC, zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.initial_owner_signup_attempt
  TO zapna_core_runtime;

REVOKE ALL ON TABLE public.initial_owner_signup_otp_start
  FROM PUBLIC, zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.initial_owner_signup_otp_start
  TO zapna_core_runtime;

-- +goose Down
-- Signup attempts and proof bindings are security evidence. Reverse them only
-- through a separately reviewed forward migration.
