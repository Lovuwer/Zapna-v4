-- +goose Up
ALTER TABLE public.initial_owner_signup_otp_recovery
  DROP CONSTRAINT initial_owner_signup_otp_recovery_attempt_reason_unique;

CREATE UNIQUE INDEX initial_owner_signup_otp_recovery_unstarted_attempt_unique
  ON public.initial_owner_signup_otp_recovery (signup_attempt_id)
  WHERE reason = 'expired_unstarted_dispatch';

CREATE UNIQUE INDEX initial_owner_signup_otp_recovery_expired_proof_unique
  ON public.initial_owner_signup_otp_recovery (
    signup_attempt_id,
    prior_proof_flow_ref_hash
  )
  WHERE reason = 'expired_sent_challenge';

-- +goose Down
-- Owner OTP recovery rows are security evidence. Reverse only through a
-- separately reviewed forward migration.
