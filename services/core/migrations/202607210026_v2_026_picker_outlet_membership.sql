-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
  required_version BIGINT;
BEGIN
  FOREACH required_version IN ARRAY ARRAY[202606280001, 202606290053, 202607090024]::BIGINT[] LOOP
    IF NOT EXISTS (
      SELECT 1 FROM goose_db_version
      WHERE version_id = required_version AND is_applied
    ) THEN
      RAISE EXCEPTION 'v2_026_picker_membership_missing_prerequisite_%', required_version;
    END IF;
  END LOOP;
END;
$$;
-- +goose StatementEnd

SELECT set_config('app.tenant_id', '00000000-0000-0000-0000-000000000000', true);
SELECT set_config('app.platform_action', 'v2_026_picker_outlet_membership_migration_up', true);

CREATE TABLE auth_picker_outlet_membership (
  tenant_id UUID NOT NULL,
  store_id UUID NOT NULL,
  outlet_id UUID NOT NULL,
  actor_id UUID NOT NULL REFERENCES auth_actor_identity(actor_id),
  status TEXT NOT NULL DEFAULT 'active',
  version BIGINT NOT NULL DEFAULT 1,
  granted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  revoked_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, store_id, outlet_id, actor_id),
  CONSTRAINT auth_picker_outlet_membership_outlet_fkey FOREIGN KEY (tenant_id, store_id, outlet_id) REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT auth_picker_outlet_membership_status_check
    CHECK (status IN ('active', 'revoked')),
  CONSTRAINT auth_picker_outlet_membership_status_timestamp_check
    CHECK (
      (status = 'active' AND revoked_at IS NULL)
      OR (status = 'revoked' AND revoked_at IS NOT NULL)
    ),
  CONSTRAINT auth_picker_outlet_membership_version_check CHECK (version > 0)
);

ALTER TABLE auth_picker_outlet_membership ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_picker_outlet_membership FORCE ROW LEVEL SECURITY;

CREATE POLICY auth_picker_outlet_membership_tenant_isolation
  ON auth_picker_outlet_membership
  FOR ALL
  USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
  WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);

INSERT INTO auth_actor_identity (
  actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at
)
VALUES (
  'a0260000-0016-4026-8026-000000000001',
  decode('2bc93fb9413ff09b4ad7d33d79b44a9c6c8cff25044b734a818ba049299b285e', 'hex'),
  'service',
  'active',
  now(),
  now()
)
ON CONFLICT (actor_id) DO NOTHING;

-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM auth_actor_identity
    WHERE actor_id = 'a0260000-0016-4026-8026-000000000001'
      AND kratos_identity_id_hash = decode('2bc93fb9413ff09b4ad7d33d79b44a9c6c8cff25044b734a818ba049299b285e', 'hex')
      AND actor_type = 'service'
      AND status = 'active'
  ) THEN
    RAISE EXCEPTION 'v2_026_picker_provision_service_identity_drift';
  END IF;

  IF EXISTS (
    SELECT 1 FROM auth_actor_capability
    WHERE actor_id = 'a0260000-0016-4026-8026-000000000001'
      AND capability = 'picker.outlet_membership.provision'
  ) THEN
    IF (SELECT count(*) FROM auth_actor_capability
        WHERE actor_id = 'a0260000-0016-4026-8026-000000000001'
          AND capability = 'picker.outlet_membership.provision'
          AND tenant_id IS NULL
          AND case_id IS NULL
          AND source = 'system_seed'
          AND status = 'active'
          AND expires_at IS NULL
          AND revoked_at IS NULL) <> 1
    THEN
      RAISE EXCEPTION 'v2_026_picker_provision_capability_drift';
    END IF;
  ELSE
    INSERT INTO auth_actor_capability (
      actor_id, tenant_id, capability, source, status, case_id,
      granted_at, expires_at, revoked_at
    ) VALUES (
      'a0260000-0016-4026-8026-000000000001', NULL,
      'picker.outlet_membership.provision', 'system_seed', 'active', NULL,
      now(), NULL, NULL
    );
  END IF;
END;
$$;
-- +goose StatementEnd

-- +goose Down
SELECT set_config('app.tenant_id', '00000000-0000-0000-0000-000000000000', true);
SELECT set_config('app.platform_action', 'v2_026_picker_outlet_membership_migration_down', true);

DROP POLICY auth_picker_outlet_membership_tenant_isolation ON auth_picker_outlet_membership;
DROP TABLE auth_picker_outlet_membership;

-- +goose StatementBegin
DO $$
BEGIN
  IF (SELECT count(*) FROM auth_actor_capability
      WHERE actor_id = 'a0260000-0016-4026-8026-000000000001'
        AND capability = 'picker.outlet_membership.provision'
        AND tenant_id IS NULL
        AND case_id IS NULL
        AND source = 'system_seed'
        AND status = 'active'
        AND expires_at IS NULL
        AND revoked_at IS NULL) <> 1
  THEN
    RAISE EXCEPTION 'v2_026_picker_provision_capability_drift';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM auth_actor_identity
    WHERE actor_id = 'a0260000-0016-4026-8026-000000000001'
      AND kratos_identity_id_hash = decode('2bc93fb9413ff09b4ad7d33d79b44a9c6c8cff25044b734a818ba049299b285e', 'hex')
      AND actor_type = 'service'
      AND status = 'active'
  ) THEN
    RAISE EXCEPTION 'v2_026_picker_provision_service_identity_drift';
  END IF;

  DELETE FROM auth_actor_capability
  WHERE actor_id = 'a0260000-0016-4026-8026-000000000001'
    AND capability = 'picker.outlet_membership.provision'
    AND tenant_id IS NULL
    AND case_id IS NULL
    AND source = 'system_seed'
    AND status = 'active'
    AND expires_at IS NULL
    AND revoked_at IS NULL;

  DELETE FROM auth_actor_identity
  WHERE actor_id = 'a0260000-0016-4026-8026-000000000001'
    AND kratos_identity_id_hash = decode('2bc93fb9413ff09b4ad7d33d79b44a9c6c8cff25044b734a818ba049299b285e', 'hex')
    AND actor_type = 'service'
    AND status = 'active';
END;
$$;
-- +goose StatementEnd
