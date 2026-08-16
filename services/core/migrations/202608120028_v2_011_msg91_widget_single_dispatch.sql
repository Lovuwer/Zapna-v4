-- +goose Up
ALTER TABLE public.auth_proof_send_decision
  ADD COLUMN provider_dispatch_claim_ref_hash BYTEA,
  ADD COLUMN provider_dispatch_claimed_at TIMESTAMPTZ;

ALTER TABLE public.auth_proof_send_decision
  ADD CONSTRAINT auth_proof_send_decision_dispatch_claim_check
  CHECK (
    (
      provider_dispatch_claim_ref_hash IS NULL
      AND provider_dispatch_claimed_at IS NULL
    )
    OR (
      octet_length(provider_dispatch_claim_ref_hash) = 32
      AND provider_dispatch_claim_ref_hash
        <> decode(repeat('00', 32), 'hex')
      AND provider_dispatch_claimed_at IS NOT NULL
      AND provider_dispatch_claimed_at >= created_at
      AND provider_dispatch_claimed_at < expires_at
    )
  );

CREATE UNIQUE INDEX auth_proof_send_decision_initial_owner_flow_uniq
  ON public.auth_proof_send_decision (kratos_flow_ref_hash)
  WHERE purpose = 'initial_owner_signup'
    AND kratos_flow_ref_hash IS NOT NULL;

COMMENT ON COLUMN public.auth_proof_send_decision.provider_dispatch_claim_ref_hash IS
  'Opaque single-dispatch claim digest. Once present, the challenge must never issue another provider send.';

COMMENT ON COLUMN public.auth_proof_send_decision.provider_dispatch_claimed_at IS
  'Durable instant at which one worker obtained the right to attempt the provider send.';

-- +goose Down
DO $msg91_dispatch_claim_rollback_guard$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM public.auth_proof_send_decision
    WHERE provider_dispatch_claim_ref_hash IS NOT NULL
       OR provider_dispatch_claimed_at IS NOT NULL
  ) THEN
    RAISE EXCEPTION
      'cannot roll back MSG91 single-dispatch guard while durable claims exist';
  END IF;
END
$msg91_dispatch_claim_rollback_guard$;

DROP INDEX IF EXISTS public.auth_proof_send_decision_initial_owner_flow_uniq;
ALTER TABLE public.auth_proof_send_decision
  DROP CONSTRAINT IF EXISTS auth_proof_send_decision_dispatch_claim_check;
ALTER TABLE public.auth_proof_send_decision
  DROP COLUMN IF EXISTS provider_dispatch_claimed_at,
  DROP COLUMN IF EXISTS provider_dispatch_claim_ref_hash;
