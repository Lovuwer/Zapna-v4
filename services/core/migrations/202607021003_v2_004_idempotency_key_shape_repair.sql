-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
	IF to_regclass('idempotency_record') IS NOT NULL THEN
		ALTER TABLE idempotency_record
			DROP CONSTRAINT IF EXISTS idempotency_record_key_shape_check;

		ALTER TABLE idempotency_record
			ADD CONSTRAINT idempotency_record_key_shape_check
			CHECK (key ~ '^[!-~]{8,128}$') NOT VALID;

		ALTER TABLE idempotency_record
			VALIDATE CONSTRAINT idempotency_record_key_shape_check;

		ALTER TABLE idempotency_record ENABLE ROW LEVEL SECURITY;
		ALTER TABLE idempotency_record FORCE ROW LEVEL SECURITY;

		DROP POLICY IF EXISTS idempotency_record_tenant_isolation ON idempotency_record;
		CREATE POLICY idempotency_record_tenant_isolation ON idempotency_record
			USING (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
			WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
	END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
	RAISE NOTICE 'V2-004 idempotency key shape repair rollback is intentionally non-destructive; validated key shape control is preserved.';
END $$;
-- +goose StatementEnd
