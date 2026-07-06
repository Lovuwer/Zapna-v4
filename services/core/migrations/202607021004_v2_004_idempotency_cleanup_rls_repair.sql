-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
	IF to_regclass('idempotency_record') IS NOT NULL THEN
		ALTER TABLE idempotency_record
			ADD COLUMN IF NOT EXISTS retention_hold_until TIMESTAMPTZ,
			ADD COLUMN IF NOT EXISTS reconciliation_hold_until TIMESTAMPTZ;

		CREATE INDEX IF NOT EXISTS idempotency_record_cleanup_eligible_idx
			ON idempotency_record (expires_at)
			WHERE retention_hold_until IS NULL AND reconciliation_hold_until IS NULL;

		DROP POLICY IF EXISTS idempotency_record_tenant_delete_preserve_holds ON idempotency_record;
		CREATE POLICY idempotency_record_tenant_delete_preserve_holds ON idempotency_record
			AS RESTRICTIVE
			FOR DELETE
			USING (
				(retention_hold_until IS NULL OR retention_hold_until <= now())
				AND (reconciliation_hold_until IS NULL OR reconciliation_hold_until <= now())
			);

		DROP POLICY IF EXISTS idempotency_record_platform_cleanup_select ON idempotency_record;
		CREATE POLICY idempotency_record_platform_cleanup_select ON idempotency_record
			FOR SELECT
			USING (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND current_setting('app.actor_id', true) = 'service:storefront-api-base-jobs'
				AND current_setting('app.platform_action', true) IN ('api.idempotency_cleanup', 'api.idempotency_cleanup.count', 'api.idempotency_cleanup.delete')
				AND expires_at < now()
				AND (retention_hold_until IS NULL OR retention_hold_until <= now())
				AND (reconciliation_hold_until IS NULL OR reconciliation_hold_until <= now())
			);

		DROP POLICY IF EXISTS idempotency_record_platform_cleanup_delete ON idempotency_record;
		CREATE POLICY idempotency_record_platform_cleanup_delete ON idempotency_record
			FOR DELETE
			USING (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND current_setting('app.actor_id', true) = 'service:storefront-api-base-jobs'
				AND current_setting('app.platform_action', true) IN ('api.idempotency_cleanup', 'api.idempotency_cleanup.delete')
				AND expires_at < now()
				AND (retention_hold_until IS NULL OR retention_hold_until <= now())
				AND (reconciliation_hold_until IS NULL OR reconciliation_hold_until <= now())
			);
	END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
	RAISE NOTICE 'V2-004 idempotency cleanup RLS repair rollback is intentionally non-destructive; cleanup policies and hold columns are preserved.';
END $$;
-- +goose StatementEnd
