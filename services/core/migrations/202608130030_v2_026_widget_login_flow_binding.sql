-- +goose Up
ALTER TABLE public.auth_proof_send_decision
  ADD COLUMN client_surface TEXT,
  ADD COLUMN register_if_missing BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE public.auth_otp_verified_handoff
  ADD COLUMN verify_idempotency_key_hash TEXT;

ALTER TABLE public.auth_otp_verified_handoff
  ADD CONSTRAINT auth_otp_verified_handoff_verify_idempotency_key_hash_check
  CHECK (
    verify_idempotency_key_hash IS NULL
    OR verify_idempotency_key_hash ~ '^sha256:[0-9a-f]{64}$'
  );

ALTER TABLE public.auth_proof_send_decision
  ADD CONSTRAINT auth_proof_send_decision_client_surface_check
  CHECK (
    client_surface IS NULL
    OR client_surface IN (
      'customer_app',
      'customer_web',
      'picker_app',
      'rider_app',
      'owner_portal',
      'operator_web',
      'operator_dashboard',
      'admin_dashboard'
    )
  );

CREATE UNIQUE INDEX auth_proof_send_decision_flow_unique
  ON public.auth_proof_send_decision (kratos_flow_ref_hash)
  WHERE kratos_flow_ref_hash IS NOT NULL;

COMMENT ON COLUMN public.auth_proof_send_decision.client_surface IS
  'Client surface bound at Widget OTP send; verification cannot switch surfaces.';
COMMENT ON COLUMN public.auth_proof_send_decision.register_if_missing IS
  'Whether the original send authorized customer identity registration.';

CREATE POLICY initial_owner_signup_attempt_otp_account_lookup
  ON public.initial_owner_signup_attempt
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::UUID =
      '00000000-0000-0000-0000-000000000000'::UUID
    AND current_setting('app.actor_id', true) =
      'service:auth-otp-account-resolver'
    AND current_setting('app.platform_action', true) =
      'auth.otp.account.lookup'
  );

CREATE POLICY initial_owner_bootstrap_otp_account_lookup
  ON public.initial_owner_bootstrap
  FOR SELECT
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::UUID =
      '00000000-0000-0000-0000-000000000000'::UUID
    AND current_setting('app.actor_id', true) =
      'service:auth-otp-account-resolver'
    AND current_setting('app.platform_action', true) =
      'auth.otp.account.lookup'
  );

-- +goose StatementBegin
CREATE FUNCTION public.v2_026_resolve_widget_login_actor(
  p_phone_hmac BYTEA,
  p_client_surface TEXT
)
RETURNS TABLE (
  actor_id UUID,
  actor_type TEXT,
  tenant_id UUID
)
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path = pg_catalog, public
AS $$
BEGIN
  IF NULLIF(current_setting('app.tenant_id', true), '')::UUID
       IS DISTINCT FROM '00000000-0000-0000-0000-000000000000'::UUID
    OR current_setting('app.actor_id', true)
       IS DISTINCT FROM 'service:auth-otp-account-resolver'
    OR current_setting('app.platform_action', true)
       IS DISTINCT FROM 'auth.otp.account.lookup'
    OR p_phone_hmac IS NULL
    OR octet_length(p_phone_hmac) <> 32
    OR p_client_surface NOT IN (
      'owner_portal',
      'operator_web',
      'operator_dashboard',
      'picker_app',
      'rider_app'
    )
  THEN
    RAISE EXCEPTION 'Widget login account lookup authority invalid'
      USING ERRCODE = 'P0001';
  END IF;

  RETURN QUERY
  SELECT candidate.actor_id, 'tenant_member'::TEXT, candidate.tenant_id
  FROM (
    SELECT
      bootstrap.owner_actor_id AS actor_id,
      bootstrap.tenant_id,
      'owner'::TEXT AS role
    FROM public.initial_owner_bootstrap AS bootstrap
    JOIN public.initial_owner_signup_attempt AS attempt
      ON attempt.signup_attempt_id = bootstrap.signup_attempt_id
    WHERE bootstrap.state = 'bootstrapped'
      AND attempt.owner_phone_hmac = p_phone_hmac

    UNION ALL

    SELECT
      assignment.staff_actor_id AS actor_id,
      assignment.tenant_id,
      assignment.role
    FROM public.phase1_staff_assignment AS assignment
    WHERE assignment.phone_hmac = p_phone_hmac
      AND assignment.status = 'active'
  ) AS candidate
  WHERE (p_client_surface = 'owner_portal' AND candidate.role = 'owner')
     OR (
       p_client_surface IN ('operator_web', 'operator_dashboard')
       AND candidate.role IN ('owner', 'operator')
     )
     OR (p_client_surface = 'picker_app' AND candidate.role = 'picker')
     OR (p_client_surface = 'rider_app' AND candidate.role = 'rider');
END
$$;
-- +goose StatementEnd

REVOKE ALL ON FUNCTION public.v2_026_resolve_widget_login_actor(
  BYTEA, TEXT
) FROM PUBLIC, zapna_core_migrator;
GRANT EXECUTE ON FUNCTION public.v2_026_resolve_widget_login_actor(
  BYTEA, TEXT
) TO zapna_core_runtime;

-- +goose Down
REVOKE ALL ON FUNCTION public.v2_026_resolve_widget_login_actor(
  BYTEA, TEXT
) FROM zapna_core_runtime;
DROP FUNCTION IF EXISTS public.v2_026_resolve_widget_login_actor(
  BYTEA, TEXT
);
DROP POLICY IF EXISTS initial_owner_bootstrap_otp_account_lookup
  ON public.initial_owner_bootstrap;
DROP POLICY IF EXISTS initial_owner_signup_attempt_otp_account_lookup
  ON public.initial_owner_signup_attempt;
DROP INDEX IF EXISTS public.auth_proof_send_decision_flow_unique;
ALTER TABLE public.auth_proof_send_decision
  DROP CONSTRAINT IF EXISTS auth_proof_send_decision_client_surface_check;
ALTER TABLE public.auth_otp_verified_handoff
  DROP CONSTRAINT IF EXISTS auth_otp_verified_handoff_verify_idempotency_key_hash_check;
ALTER TABLE public.auth_otp_verified_handoff
  DROP COLUMN IF EXISTS verify_idempotency_key_hash;
ALTER TABLE public.auth_proof_send_decision
  DROP COLUMN IF EXISTS register_if_missing,
  DROP COLUMN IF EXISTS client_surface;
