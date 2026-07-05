-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF to_regclass('auth_actor_identity') IS NULL THEN
    RETURN;
  END IF;

  CREATE TABLE IF NOT EXISTS auth_support_recovery_case (
    case_id UUID PRIMARY KEY,
    phone_hmac BYTEA NOT NULL,
    target_actor_id UUID REFERENCES auth_actor_identity(actor_id),
    risk_state_before TEXT NOT NULL,
    risk_state_after TEXT NOT NULL,
    requester_actor_id UUID REFERENCES auth_actor_identity(actor_id),
    approver_actor_id UUID REFERENCES auth_actor_identity(actor_id),
    status TEXT NOT NULL,
    evidence_refs TEXT[] NOT NULL DEFAULT '{}'::TEXT[],
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + INTERVAL '24 hours'),
    approved_at TIMESTAMPTZ,
    executed_at TIMESTAMPTZ,
    rolled_back_at TIMESTAMPTZ,
    rollback_reason TEXT,
    CONSTRAINT auth_support_recovery_case_phone_hmac_len_check CHECK (octet_length(phone_hmac) = 32),
    CONSTRAINT auth_support_recovery_case_phone_hmac_nonzero_check CHECK (phone_hmac <> decode(repeat('00', 32), 'hex')),
    CONSTRAINT auth_support_recovery_case_status_check CHECK (status IN ('opened', 'awaiting_evidence', 'pending_second_approval', 'approved', 'executed', 'denied', 'rolled_back', 'expired')),
    CONSTRAINT auth_support_recovery_case_risk_before_check CHECK (risk_state_before IN ('clear', 'manual_monitoring', 'recent_port', 'recycled_suspected', 'blocklisted', 'dpdp_phone_lock', 'provider_unknown', 'support_review', 'denied')),
    CONSTRAINT auth_support_recovery_case_risk_after_check CHECK (risk_state_after IN ('clear', 'manual_monitoring', 'recent_port', 'recycled_suspected', 'blocklisted', 'dpdp_phone_lock', 'provider_unknown', 'support_review', 'denied')),
    CONSTRAINT auth_support_recovery_case_distinct_approver_check CHECK (approver_actor_id IS NULL OR requester_actor_id IS NULL OR approver_actor_id <> requester_actor_id),
    CONSTRAINT auth_support_recovery_case_expires_after_created_check CHECK (expires_at > created_at),
    CONSTRAINT auth_support_recovery_case_expires_max_check CHECK (expires_at <= created_at + INTERVAL '24 hours'),
    CONSTRAINT auth_support_recovery_case_approved_at_check CHECK (approved_at IS NULL OR approved_at >= created_at),
    CONSTRAINT auth_support_recovery_case_executed_at_check CHECK (executed_at IS NULL OR (approved_at IS NOT NULL AND executed_at >= approved_at)),
    CONSTRAINT auth_support_recovery_case_rolled_back_check CHECK (status <> 'rolled_back' OR (rolled_back_at IS NOT NULL AND rollback_reason IS NOT NULL)),
    CONSTRAINT auth_support_recovery_case_evidence_refs_no_blank_check CHECK (array_position(evidence_refs, '') IS NULL),
    CONSTRAINT auth_support_recovery_case_evidence_refs_max_check CHECK (COALESCE(array_length(evidence_refs, 1), 0) <= 20),
    CONSTRAINT auth_support_recovery_case_approval_status_check CHECK (
      status NOT IN ('approved', 'executed', 'rolled_back')
      OR (
        requester_actor_id IS NOT NULL
        AND approver_actor_id IS NOT NULL
        AND approved_at IS NOT NULL
        AND COALESCE(array_length(evidence_refs, 1), 0) > 0
      )
    ),
    CONSTRAINT auth_support_recovery_case_execution_status_check CHECK (
      status <> 'executed'
      OR executed_at IS NOT NULL
    )
  );

  CREATE INDEX IF NOT EXISTS auth_support_recovery_case_phone_idx
    ON auth_support_recovery_case (phone_hmac);

  CREATE INDEX IF NOT EXISTS auth_support_recovery_case_target_actor_idx
    ON auth_support_recovery_case (target_actor_id)
    WHERE target_actor_id IS NOT NULL;

  CREATE INDEX IF NOT EXISTS auth_support_recovery_case_status_expires_idx
    ON auth_support_recovery_case (status, expires_at);

  ALTER TABLE auth_support_recovery_case ENABLE ROW LEVEL SECURITY;
  ALTER TABLE auth_support_recovery_case FORCE ROW LEVEL SECURITY;

  DROP POLICY IF EXISTS auth_support_recovery_case_platform_isolation ON auth_support_recovery_case;
  DROP POLICY IF EXISTS auth_support_recovery_case_platform_case_isolation ON auth_support_recovery_case;
  CREATE POLICY auth_support_recovery_case_platform_case_isolation ON auth_support_recovery_case
    USING (auth_two_person_approval_scope_visible(NULL, case_id))
    WITH CHECK (auth_two_person_approval_scope_visible(NULL, case_id));

  EXECUTE $function$
    CREATE OR REPLACE FUNCTION prevent_auth_support_recovery_case_approved_target_drift()
    RETURNS trigger
    LANGUAGE plpgsql
    AS $body$
    BEGIN
      IF OLD.status IN ('approved', 'executed', 'rolled_back') AND (
        NEW.phone_hmac IS DISTINCT FROM OLD.phone_hmac
        OR NEW.target_actor_id IS DISTINCT FROM OLD.target_actor_id
        OR NEW.risk_state_before IS DISTINCT FROM OLD.risk_state_before
        OR NEW.risk_state_after IS DISTINCT FROM OLD.risk_state_after
        OR NEW.requester_actor_id IS DISTINCT FROM OLD.requester_actor_id
        OR NEW.approver_actor_id IS DISTINCT FROM OLD.approver_actor_id
        OR NEW.evidence_refs IS DISTINCT FROM OLD.evidence_refs
      ) THEN
        RAISE EXCEPTION 'auth_support_recovery_case_approved_target_drift_denied'
          USING ERRCODE = 'check_violation';
      END IF;
      RETURN NEW;
    END;
    $body$
  $function$;

  DROP TRIGGER IF EXISTS auth_support_recovery_case_approved_target_drift ON auth_support_recovery_case;
  CREATE TRIGGER auth_support_recovery_case_approved_target_drift
    BEFORE UPDATE OF phone_hmac, target_actor_id, risk_state_before, risk_state_after, requester_actor_id, approver_actor_id, evidence_refs
    ON auth_support_recovery_case
    FOR EACH ROW
    EXECUTE FUNCTION prevent_auth_support_recovery_case_approved_target_drift();
END $$;
-- +goose StatementEnd

-- +goose Down
-- Expand-only V2-026 migration. The support recovery case projection is intentionally preserved.
