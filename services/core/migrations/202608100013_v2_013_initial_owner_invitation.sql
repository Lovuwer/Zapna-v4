-- +goose Up
-- V2-013 permits exactly one deployment-provisioned, phone-bound invitation
-- to bootstrap the pilot supermarket's initial owner. The raw phone and
-- one-time invite secret must never reach PostgreSQL.
CREATE TABLE public.initial_owner_invitation (
  invitation_id UUID PRIMARY KEY,
  supermarket_ref TEXT NOT NULL UNIQUE,
  store_name TEXT NOT NULL,
  owner_phone_hmac BYTEA NOT NULL,
  invitation_digest BYTEA NOT NULL UNIQUE,
  state TEXT NOT NULL,
  version BIGINT NOT NULL,
  created_by_actor_id TEXT NOT NULL,
  created_request_id TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  consumed_at TIMESTAMPTZ,
  revoked_at TIMESTAMPTZ,
  CONSTRAINT initial_owner_invitation_supermarket_ref_check
    CHECK (supermarket_ref ~ '^[a-z0-9][a-z0-9-]{2,63}$'),
  CONSTRAINT initial_owner_invitation_store_name_check
    CHECK (
      char_length(store_name) BETWEEN 2 AND 120
      AND store_name !~ E'[\\r\\n\\t]'
    ),
  CONSTRAINT initial_owner_invitation_owner_phone_hmac_check
    CHECK (
      octet_length(owner_phone_hmac) = 32
      AND owner_phone_hmac <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_invitation_digest_check
    CHECK (
      octet_length(invitation_digest) = 32
      AND invitation_digest <> decode(repeat('00', 32), 'hex')
    ),
  CONSTRAINT initial_owner_invitation_state_check
    CHECK (state IN ('pending', 'consumed', 'revoked')),
  CONSTRAINT initial_owner_invitation_version_check
    CHECK (version >= 1),
  CONSTRAINT initial_owner_invitation_creator_check
    CHECK (created_by_actor_id = 'service:owner-invite-provisioner'),
  CONSTRAINT initial_owner_invitation_request_check
    CHECK (
      char_length(created_request_id) BETWEEN 1 AND 128
      AND created_request_id !~ E'[\\r\\n\\t]'
    ),
  CONSTRAINT initial_owner_invitation_expiry_check
    CHECK (
      expires_at >= created_at + INTERVAL '15 minutes'
      AND expires_at <= created_at + INTERVAL '72 hours'
    ),
  CONSTRAINT initial_owner_invitation_lifecycle_check
    CHECK (
      (state = 'pending' AND consumed_at IS NULL AND revoked_at IS NULL)
      OR (state = 'consumed' AND consumed_at IS NOT NULL AND revoked_at IS NULL)
      OR (state = 'revoked' AND consumed_at IS NULL AND revoked_at IS NOT NULL)
    )
);

CREATE INDEX initial_owner_invitation_pending_expiry_idx
  ON public.initial_owner_invitation (expires_at)
  WHERE state = 'pending';

ALTER TABLE public.initial_owner_invitation ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.initial_owner_invitation FORCE ROW LEVEL SECURITY;

CREATE POLICY initial_owner_invitation_provision_insert
  ON public.initial_owner_invitation
  FOR INSERT
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-invite-provisioner'
    AND current_setting('app.platform_action', true) =
      'owner.invite.provision'
    AND created_by_actor_id = current_setting('app.actor_id', true)
  );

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
          'owner.invite.lookup',
          'owner.invite.consume'
        )
      )
    )
  );

CREATE POLICY initial_owner_invitation_onboarding_update
  ON public.initial_owner_invitation
  FOR UPDATE
  USING (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.invite.consume'
  )
  WITH CHECK (
    NULLIF(current_setting('app.tenant_id', true), '')::uuid =
      '00000000-0000-0000-0000-000000000000'::uuid
    AND current_setting('app.actor_id', true) =
      'service:owner-onboarding'
    AND current_setting('app.platform_action', true) =
      'owner.invite.consume'
  );

REVOKE ALL ON TABLE public.initial_owner_invitation
  FROM PUBLIC, zapna_core_runtime;
GRANT SELECT, INSERT, UPDATE ON TABLE public.initial_owner_invitation
  TO zapna_core_runtime;

-- +goose Down
-- Invitation and bootstrap history is security evidence. Reverse it only with
-- a separately reviewed forward migration.
