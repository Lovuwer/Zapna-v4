-- +goose Up
-- OTP verification is append-only. A claim is written before the provider
-- call; a bounded failure or one verified receipt is written afterwards.
-- Raw phones, OTPs, invitation secrets, and provider payloads are absent.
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
          'owner.signup.complete',
          'owner.invite.lookup',
          'owner.invite.consume'
        )
      )
    )
  );

CREATE POLICY initial_owner_signup_attempt_complete_select
  ON public.initial_owner_signup_attempt
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.complete'
  );

CREATE POLICY initial_owner_signup_otp_start_complete_select
  ON public.initial_owner_signup_otp_start
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.complete'
  );

CREATE TABLE public.initial_owner_signup_otp_verification_claim (
  verification_claim_id UUID PRIMARY KEY,
  signup_attempt_id UUID NOT NULL
    REFERENCES public.initial_owner_signup_attempt (signup_attempt_id),
  idempotency_key_hash BYTEA NOT NULL UNIQUE,
  proof_flow_ref_hash BYTEA NOT NULL,
  owner_phone_hmac BYTEA NOT NULL,
  created_request_id TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT initial_owner_signup_otp_claim_idempotency_hash_check
    CHECK (
      octet_length(idempotency_key_hash) = 32
      AND idempotency_key_hash <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_signup_otp_claim_proof_hash_check
    CHECK (
      octet_length(proof_flow_ref_hash) = 32
      AND proof_flow_ref_hash <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_signup_otp_claim_phone_hmac_check
    CHECK (
      octet_length(owner_phone_hmac) = 32
      AND owner_phone_hmac <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_signup_otp_claim_request_check
    CHECK (
      char_length(created_request_id) BETWEEN 1 AND 128
      AND created_request_id !~ E'[\\r\\n\\t]'
    ),
  CONSTRAINT initial_owner_signup_otp_claim_expiry_check
    CHECK (expires_at > created_at)
);

CREATE INDEX initial_owner_signup_otp_claim_attempt_idx
  ON public.initial_owner_signup_otp_verification_claim
  (signup_attempt_id, created_at);

CREATE TABLE public.initial_owner_signup_otp_failure (
  verification_claim_id UUID PRIMARY KEY
    REFERENCES public.initial_owner_signup_otp_verification_claim
      (verification_claim_id),
  signup_attempt_id UUID NOT NULL
    REFERENCES public.initial_owner_signup_attempt (signup_attempt_id),
  reason_code TEXT NOT NULL,
  recorded_request_id TEXT NOT NULL,
  recorded_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT initial_owner_signup_otp_failure_reason_check
    CHECK (reason_code IN ('otp_wrong', 'otp_expired')),
  CONSTRAINT initial_owner_signup_otp_failure_request_check
    CHECK (
      char_length(recorded_request_id) BETWEEN 1 AND 128
      AND recorded_request_id !~ E'[\\r\\n\\t]'
    )
);

CREATE TABLE public.initial_owner_signup_otp_verified (
  signup_attempt_id UUID PRIMARY KEY
    REFERENCES public.initial_owner_signup_attempt (signup_attempt_id),
  verification_claim_id UUID NOT NULL UNIQUE
    REFERENCES public.initial_owner_signup_otp_verification_claim
      (verification_claim_id),
  proof_flow_ref_hash BYTEA NOT NULL UNIQUE,
  owner_phone_hmac BYTEA NOT NULL,
  recorded_request_id TEXT NOT NULL,
  verified_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT initial_owner_signup_otp_verified_proof_hash_check
    CHECK (
      octet_length(proof_flow_ref_hash) = 32
      AND proof_flow_ref_hash <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_signup_otp_verified_phone_hmac_check
    CHECK (
      octet_length(owner_phone_hmac) = 32
      AND owner_phone_hmac <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_signup_otp_verified_request_check
    CHECK (
      char_length(recorded_request_id) BETWEEN 1 AND 128
      AND recorded_request_id !~ E'[\\r\\n\\t]'
    )
);

ALTER TABLE public.initial_owner_signup_otp_verification_claim
  ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_signup_otp_verification_claim
  FORCE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_signup_otp_failure ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_signup_otp_failure FORCE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_signup_otp_verified ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_signup_otp_verified FORCE ROW LEVEL SECURITY;

CREATE POLICY initial_owner_signup_otp_claim_complete_select
  ON public.initial_owner_signup_otp_verification_claim
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.complete'
  );

CREATE POLICY initial_owner_signup_otp_claim_complete_insert
  ON public.initial_owner_signup_otp_verification_claim
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.complete'
  );

CREATE POLICY initial_owner_signup_otp_failure_complete_select
  ON public.initial_owner_signup_otp_failure
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.complete'
  );

CREATE POLICY initial_owner_signup_otp_failure_complete_insert
  ON public.initial_owner_signup_otp_failure
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.complete'
  );

CREATE POLICY initial_owner_signup_otp_verified_complete_select
  ON public.initial_owner_signup_otp_verified
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.complete'
  );

CREATE POLICY initial_owner_signup_otp_verified_complete_insert
  ON public.initial_owner_signup_otp_verified
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.complete'
  );

REVOKE ALL ON TABLE public.initial_owner_signup_otp_verification_claim
  FROM PUBLIC, zapna_core_runtime;
GRANT SELECT, INSERT
  ON TABLE public.initial_owner_signup_otp_verification_claim
  TO zapna_core_runtime;

REVOKE ALL ON TABLE public.initial_owner_signup_otp_failure
  FROM PUBLIC, zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.initial_owner_signup_otp_failure
  TO zapna_core_runtime;

REVOKE ALL ON TABLE public.initial_owner_signup_otp_verified
  FROM PUBLIC, zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.initial_owner_signup_otp_verified
  TO zapna_core_runtime;

CREATE TABLE public.initial_owner_bootstrap (
  signup_attempt_id UUID PRIMARY KEY
    REFERENCES public.initial_owner_signup_attempt (signup_attempt_id),
  invitation_id UUID NOT NULL UNIQUE
    REFERENCES public.initial_owner_invitation (invitation_id),
  owner_actor_id UUID NOT NULL UNIQUE,
  tenant_id UUID NOT NULL UNIQUE,
  store_id UUID NOT NULL UNIQUE,
  kratos_identity_id_hash BYTEA NOT NULL UNIQUE,
  committed_request_id TEXT NOT NULL,
  state TEXT NOT NULL,
  committed_at TIMESTAMPTZ NOT NULL,
  CONSTRAINT initial_owner_bootstrap_identity_hash_check
    CHECK (
      octet_length(kratos_identity_id_hash) = 32
      AND kratos_identity_id_hash <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_bootstrap_request_check
    CHECK (
      char_length(committed_request_id) BETWEEN 1 AND 128
      AND committed_request_id !~ E'[\\r\\n\\t]'
    ),
  CONSTRAINT initial_owner_bootstrap_state_check
    CHECK (state = 'bootstrapped')
);

ALTER TABLE public.initial_owner_bootstrap ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_bootstrap FORCE ROW LEVEL SECURITY;

CREATE POLICY initial_owner_bootstrap_complete_select
  ON public.initial_owner_bootstrap
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      CASE current_setting('app.platform_action', true)
        WHEN 'owner.signup.complete' THEN 'service:owner-onboarding'
        WHEN 'owner.invite.provision' THEN 'service:owner-invite-provisioner'
        ELSE ''
      END
  );

CREATE POLICY initial_owner_bootstrap_complete_insert
  ON public.initial_owner_bootstrap
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.signup.complete'
    AND state = 'bootstrapped'
  );

REVOKE ALL ON TABLE public.initial_owner_bootstrap
  FROM PUBLIC, zapna_core_runtime;
GRANT SELECT, INSERT ON TABLE public.initial_owner_bootstrap
  TO zapna_core_runtime;

CREATE OR REPLACE FUNCTION public.owner_signup_commit(
  p_signup_attempt_id UUID,
  p_owner_actor_id UUID,
  p_tenant_id UUID,
  p_store_id UUID,
  p_kratos_identity_id_hash BYTEA,
  p_request_id TEXT,
  p_committed_at TIMESTAMPTZ
)
RETURNS TABLE (
  signup_attempt_id UUID,
  owner_actor_id UUID,
  tenant_id UUID,
  store_id UUID,
  state TEXT
)
LANGUAGE plpgsql
VOLATILE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
DECLARE
  v_invitation_id UUID;
  v_store_name TEXT;
  v_existing public.initial_owner_bootstrap%ROWTYPE;
BEGIN
  IF NULLIF(current_setting('app.tenant_id', true), '')::uuid
       IS DISTINCT FROM '00000000-0000-0000-0000-000000000000'::uuid
    OR current_setting('app.actor_id', true)
       IS DISTINCT FROM 'service:owner-onboarding'
    OR current_setting('app.platform_action', true)
       IS DISTINCT FROM 'owner.signup.complete'
    OR p_signup_attempt_id IS NULL
    OR p_owner_actor_id IS NULL
    OR p_tenant_id IS NULL
    OR p_store_id IS NULL
    OR p_tenant_id = '00000000-0000-0000-0000-000000000000'::uuid
    OR p_kratos_identity_id_hash IS NULL
    OR octet_length(p_kratos_identity_id_hash) <> 32
    OR p_kratos_identity_id_hash = decode(repeat('00', 32), 'hex')
    OR p_request_id IS NULL
    OR char_length(p_request_id) NOT BETWEEN 1 AND 128
    OR p_request_id ~ E'[\\r\\n\\t]'
    OR p_committed_at IS NULL
  THEN
    RAISE EXCEPTION 'owner signup commit authority invalid'
      USING ERRCODE = 'P0001';
  END IF;

  PERFORM pg_advisory_xact_lock(
    hashtextextended(p_signup_attempt_id::text, 130013)
  );

  SELECT bootstrap.*
  INTO v_existing
  FROM public.initial_owner_bootstrap AS bootstrap
  WHERE bootstrap.signup_attempt_id = p_signup_attempt_id;

  IF FOUND THEN
    IF v_existing.owner_actor_id <> p_owner_actor_id
      OR v_existing.tenant_id <> p_tenant_id
      OR v_existing.store_id <> p_store_id
      OR v_existing.kratos_identity_id_hash <> p_kratos_identity_id_hash
    THEN
      RAISE EXCEPTION 'owner signup replay binding mismatch'
        USING ERRCODE = 'P0001';
    END IF;
    RETURN QUERY
    SELECT
      v_existing.signup_attempt_id,
      v_existing.owner_actor_id,
      v_existing.tenant_id,
      v_existing.store_id,
      v_existing.state;
    RETURN;
  END IF;

  SELECT invitation.invitation_id, invitation.store_name
  INTO v_invitation_id, v_store_name
  FROM public.initial_owner_signup_attempt AS attempt
  JOIN public.initial_owner_invitation AS invitation
    ON invitation.invitation_id = attempt.invitation_id
  JOIN public.initial_owner_signup_otp_verified AS verified
    ON verified.signup_attempt_id = attempt.signup_attempt_id
   AND verified.owner_phone_hmac = attempt.owner_phone_hmac
  WHERE attempt.signup_attempt_id = p_signup_attempt_id
    AND invitation.state = 'pending'
    AND invitation.expires_at > p_committed_at
    AND attempt.expires_at >= verified.verified_at
    AND NOT EXISTS (
      SELECT 1
      FROM public.initial_owner_bootstrap AS prior
      WHERE prior.invitation_id = invitation.invitation_id
    );
  IF NOT FOUND THEN
    RAISE EXCEPTION 'owner signup authority unavailable'
      USING ERRCODE = 'P0001';
  END IF;

  INSERT INTO public.auth_actor_identity (
    actor_id,
    kratos_identity_id_hash,
    actor_type,
    status,
    created_at,
    updated_at
  ) VALUES (
    p_owner_actor_id,
    p_kratos_identity_id_hash,
    'tenant_member',
    'active',
    p_committed_at,
    p_committed_at
  );

  PERFORM set_config('app.tenant_id', p_tenant_id::text, true);

  INSERT INTO public.auth_actor_capability (
    actor_id,
    tenant_id,
    capability,
    source,
    status,
    granted_at
  ) VALUES (
    p_owner_actor_id,
    p_tenant_id,
    'operator.owner',
    'tenant_membership',
    'active',
    p_committed_at
  );

  INSERT INTO public.store (
    tenant_id,
    store_id,
    name,
    status,
    created_at,
    updated_at
  ) VALUES (
    p_tenant_id,
    p_store_id,
    v_store_name,
    'setup',
    p_committed_at,
    p_committed_at
  );

  PERFORM set_config(
    'app.tenant_id',
    '00000000-0000-0000-0000-000000000000',
    true
  );

  INSERT INTO public.initial_owner_bootstrap (
    signup_attempt_id,
    invitation_id,
    owner_actor_id,
    tenant_id,
    store_id,
    kratos_identity_id_hash,
    committed_request_id,
    state,
    committed_at
  ) VALUES (
    p_signup_attempt_id,
    v_invitation_id,
    p_owner_actor_id,
    p_tenant_id,
    p_store_id,
    p_kratos_identity_id_hash,
    p_request_id,
    'bootstrapped',
    p_committed_at
  );

  RETURN QUERY
  SELECT
    bootstrap.signup_attempt_id,
    bootstrap.owner_actor_id,
    bootstrap.tenant_id,
    bootstrap.store_id,
    bootstrap.state
  FROM public.initial_owner_bootstrap AS bootstrap
  WHERE bootstrap.signup_attempt_id = p_signup_attempt_id;
END;
$$;

REVOKE ALL ON FUNCTION public.owner_signup_commit(
  UUID, UUID, UUID, UUID, BYTEA, TEXT, TIMESTAMPTZ
) FROM PUBLIC, zapna_core_runtime;
GRANT EXECUTE ON FUNCTION public.owner_signup_commit(
  UUID, UUID, UUID, UUID, BYTEA, TEXT, TIMESTAMPTZ
) TO zapna_core_runtime;

-- +goose Down
-- Verification claims and receipts are security evidence. Reverse them only
-- through a separately reviewed forward migration.
