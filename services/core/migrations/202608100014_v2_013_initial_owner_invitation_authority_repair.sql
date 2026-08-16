-- +goose Up
-- Forward-only repair for databases that already applied 202608100013.
-- There is exactly one approved pilot bootstrap authority, and runtime code
-- must not receive a forgeable table-wide UPDATE capability.
ALTER TABLE public.initial_owner_invitation
  ADD COLUMN bootstrap_slot TEXT NOT NULL
  DEFAULT 'pilot-initial-owner';

ALTER TABLE public.initial_owner_invitation
  ADD CONSTRAINT initial_owner_invitation_bootstrap_slot_check
  CHECK (bootstrap_slot = 'pilot-initial-owner');

ALTER TABLE public.initial_owner_invitation
  ADD CONSTRAINT initial_owner_invitation_bootstrap_slot_unique
  UNIQUE (bootstrap_slot);

DROP POLICY IF EXISTS initial_owner_invitation_onboarding_update
  ON public.initial_owner_invitation;

REVOKE UPDATE ON TABLE public.initial_owner_invitation
  FROM PUBLIC, zapna_core_runtime;

-- +goose Down
-- Invitation authority and singleton repairs are security evidence. Reverse
-- them only through a separately reviewed forward migration.
