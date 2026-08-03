-- +goose Up
-- V2-026 enables the reviewed import-control-room actions only after their
-- exact route, capability, and disabled-shadow registry facts are present.
-- This is a fail-closed, forward-only authorization checkpoint.
-- +goose StatementBegin
DO $v2_026_import_control_room_action_enforcement$
DECLARE
  expected_action_keys CONSTANT TEXT[] := ARRAY[
    'catalog_import_apply',
    'catalog_import_approve',
    'catalog_import_repair',
    'commercial_configuration_activate',
    'mapping_profile_activate',
    'mapping_profile_revoke'
  ]::TEXT[];
  expected_row_count INTEGER;
  matching_row_count INTEGER;
  updated_row_count INTEGER;
BEGIN
  SELECT COUNT(*)::INTEGER
    INTO expected_row_count
  FROM public.auth_step_up_action
  WHERE action_key = ANY (expected_action_keys);

  IF expected_row_count <> cardinality(expected_action_keys) THEN
    RAISE EXCEPTION
      'v2_026_import_control_room_action_enforcement cardinality drift: expected %, found %',
      cardinality(expected_action_keys),
      expected_row_count
      USING ERRCODE = 'check_violation';
  END IF;

  SELECT COUNT(*)::INTEGER
    INTO matching_row_count
  FROM public.auth_step_up_action
  WHERE action_key = ANY (expected_action_keys)
    AND owner_spec_id = CASE action_key
      WHEN 'catalog_import_apply' THEN 'V2-025'
      WHEN 'catalog_import_approve' THEN 'V2-025'
      WHEN 'catalog_import_repair' THEN 'V2-025'
      WHEN 'commercial_configuration_activate' THEN 'V2-039'
      WHEN 'mapping_profile_activate' THEN 'V2-035'
      WHEN 'mapping_profile_revoke' THEN 'V2-035'
    END
    AND capability = CASE action_key
      WHEN 'catalog_import_apply' THEN 'catalog.import.apply'
      WHEN 'catalog_import_approve' THEN 'catalog.import.approve'
      WHEN 'catalog_import_repair' THEN 'catalog.import.repair'
      WHEN 'commercial_configuration_activate' THEN 'commercial.configuration.activate'
      WHEN 'mapping_profile_activate' THEN 'mapping.profile.activate'
      WHEN 'mapping_profile_revoke' THEN 'mapping.profile.revoke'
    END
    AND allowed_actor_types = ARRAY['tenant_member']::TEXT[]
    AND proof_policy = 'staff_totp_or_webauthn'
    AND ttl_seconds = 120
    AND target_binding = 'resource'
    AND two_person_policy = 'not_required'
    AND route_patterns = CASE action_key
      WHEN 'catalog_import_apply' THEN ARRAY['POST /v1/catalog-import/runs/{import_run_id}/apply']::TEXT[]
      WHEN 'catalog_import_approve' THEN ARRAY['POST /v1/catalog-import/runs/{import_run_id}/approve']::TEXT[]
      WHEN 'catalog_import_repair' THEN ARRAY['POST /v1/catalog-import/runs/{import_run_id}/repair']::TEXT[]
      WHEN 'commercial_configuration_activate' THEN ARRAY['POST /v1/operator/commercial-configuration/activations']::TEXT[]
      WHEN 'mapping_profile_activate' THEN ARRAY['POST /v1/mapping/profiles/{mapping_profile_id}/activate']::TEXT[]
      WHEN 'mapping_profile_revoke' THEN ARRAY['POST /v1/mapping/profiles/{mapping_profile_id}/revoke']::TEXT[]
    END
    AND audit_event = 'auth.step_up.denied'
    AND enabled = false
    AND enforcement_mode = 'shadow'
    AND registry_version = 1
    AND EXISTS (
      SELECT 1
      FROM pg_catalog.pg_constraint AS constraint_entry
      WHERE constraint_entry.conrelid = 'public.auth_step_up_action'::pg_catalog.regclass
        AND constraint_entry.conname = 'auth_step_up_action_disabled_metadata_check'
        AND constraint_entry.contype = 'c'
        AND constraint_entry.convalidated
        AND pg_catalog.strpos(
          pg_catalog.upper(pg_catalog.pg_get_constraintdef(constraint_entry.oid)),
          'DISABLED_AT IS NULL'
        ) > 0
        AND pg_catalog.strpos(
          pg_catalog.upper(pg_catalog.pg_get_constraintdef(constraint_entry.oid)),
          'DISABLED_REASON IS NULL'
        ) > 0
        AND pg_catalog.strpos(
          pg_catalog.upper(pg_catalog.pg_get_constraintdef(constraint_entry.oid)),
          'DISABLED_BY_ACTOR_ID IS NULL'
        ) > 0
    );

  IF matching_row_count <> cardinality(expected_action_keys) THEN
    RAISE EXCEPTION
      'v2_026_import_control_room_action_enforcement precondition drift: expected %, found %',
      cardinality(expected_action_keys),
      matching_row_count
      USING ERRCODE = 'check_violation';
  END IF;

  UPDATE public.auth_step_up_action
  SET enabled = true,
      enforcement_mode = 'enforce',
      registry_version = 1,
      disabled_at = NULL,
      disabled_reason = NULL,
      disabled_by_actor_id = NULL
  WHERE action_key = ANY (expected_action_keys);

  GET DIAGNOSTICS updated_row_count = ROW_COUNT;
  IF updated_row_count <> cardinality(expected_action_keys) THEN
    RAISE EXCEPTION
      'v2_026_import_control_room_action_enforcement mutation cardinality drift: expected %, updated %',
      cardinality(expected_action_keys),
      updated_row_count
      USING ERRCODE = 'check_violation';
  END IF;
END;
$v2_026_import_control_room_action_enforcement$;
-- +goose StatementEnd

-- +goose Down
-- Authorization enablement is irreversible history. A rollback must not
-- weaken or remove the protected-action registry; use a reviewed forward
-- migration to change future authorization state.
