-- +goose Up
-- V2-026 owns these protected-action rows. They remain disabled and in shadow
-- mode until their owning product routes complete independent review.
INSERT INTO auth_step_up_action (
  action_key,
  owner_spec_id,
  capability,
  allowed_actor_types,
  proof_policy,
  ttl_seconds,
  target_binding,
  two_person_policy,
  route_patterns,
  audit_event,
  enabled,
  enforcement_mode,
  registry_version
)
VALUES
(
  'catalog_import_apply',
  'V2-025',
  'catalog.import.apply',
  ARRAY['tenant_member']::TEXT[],
  'staff_totp_or_webauthn',
  120,
  'resource',
  'not_required',
  ARRAY['POST /v1/catalog-import/runs/{import_run_id}/apply']::TEXT[],
  'auth.step_up.denied',
  false,
  'shadow',
  1
),
(
  'catalog_import_approve',
  'V2-025',
  'catalog.import.approve',
  ARRAY['tenant_member']::TEXT[],
  'staff_totp_or_webauthn',
  120,
  'resource',
  'not_required',
  ARRAY['POST /v1/catalog-import/runs/{import_run_id}/approve']::TEXT[],
  'auth.step_up.denied',
  false,
  'shadow',
  1
),
(
  'catalog_import_repair',
  'V2-025',
  'catalog.import.repair',
  ARRAY['tenant_member']::TEXT[],
  'staff_totp_or_webauthn',
  120,
  'resource',
  'not_required',
  ARRAY['POST /v1/catalog-import/runs/{import_run_id}/repair']::TEXT[],
  'auth.step_up.denied',
  false,
  'shadow',
  1
),
(
  'commercial_configuration_activate',
  'V2-039',
  'commercial.configuration.activate',
  ARRAY['tenant_member']::TEXT[],
  'staff_totp_or_webauthn',
  120,
  'resource',
  'not_required',
  ARRAY['POST /v1/operator/commercial-configuration/activations']::TEXT[],
  'auth.step_up.denied',
  false,
  'shadow',
  1
),
(
  'mapping_profile_activate',
  'V2-035',
  'mapping.profile.activate',
  ARRAY['tenant_member']::TEXT[],
  'staff_totp_or_webauthn',
  120,
  'resource',
  'not_required',
  ARRAY['POST /v1/mapping/profiles/{mapping_profile_id}/activate']::TEXT[],
  'auth.step_up.denied',
  false,
  'shadow',
  1
),
(
  'mapping_profile_revoke',
  'V2-035',
  'mapping.profile.revoke',
  ARRAY['tenant_member']::TEXT[],
  'staff_totp_or_webauthn',
  120,
  'resource',
  'not_required',
  ARRAY['POST /v1/mapping/profiles/{mapping_profile_id}/revoke']::TEXT[],
  'auth.step_up.denied',
  false,
  'shadow',
  1
)
ON CONFLICT (action_key) DO UPDATE
SET owner_spec_id = EXCLUDED.owner_spec_id,
    capability = EXCLUDED.capability,
    allowed_actor_types = EXCLUDED.allowed_actor_types,
    proof_policy = EXCLUDED.proof_policy,
    ttl_seconds = EXCLUDED.ttl_seconds,
    target_binding = EXCLUDED.target_binding,
    two_person_policy = EXCLUDED.two_person_policy,
    route_patterns = EXCLUDED.route_patterns,
    audit_event = EXCLUDED.audit_event,
    enabled = EXCLUDED.enabled,
    enforcement_mode = EXCLUDED.enforcement_mode,
    registry_version = EXCLUDED.registry_version,
    disabled_at = NULL,
    disabled_reason = NULL,
    disabled_by_actor_id = NULL;

-- +goose Down
-- Authorization registry history is expand-only. Removing protected-action
-- rows could leave a route without its fail-closed V2-026 contract.
