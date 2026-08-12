-- +goose Up
ALTER TABLE public.auth_proof_send_decision
  ADD COLUMN provider_message_ref TEXT;

ALTER TABLE public.auth_proof_send_decision
  ADD CONSTRAINT auth_proof_send_decision_provider_ref_check
  CHECK (
    provider_message_ref IS NULL
    OR (
      char_length(provider_message_ref) BETWEEN 1 AND 256
      AND provider_message_ref ~ '^[A-Za-z0-9._:-]+$'
    )
  );

COMMENT ON COLUMN public.auth_proof_send_decision.provider_message_ref IS
  'Opaque MSG91 Widget reqId required for provider-side OTP verification; never log or expose.';

-- +goose Down
ALTER TABLE public.auth_proof_send_decision
  DROP CONSTRAINT IF EXISTS auth_proof_send_decision_provider_ref_check;
ALTER TABLE public.auth_proof_send_decision
  DROP COLUMN IF EXISTS provider_message_ref;
