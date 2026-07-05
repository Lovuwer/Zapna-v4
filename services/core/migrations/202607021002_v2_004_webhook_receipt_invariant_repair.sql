-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
	IF to_regclass('api_webhook_receipt') IS NOT NULL THEN
		ALTER TABLE api_webhook_receipt
			ADD COLUMN IF NOT EXISTS raw_body_hash_dedupe_enabled BOOLEAN NOT NULL DEFAULT FALSE;

		DROP INDEX IF EXISTS api_webhook_receipt_provider_raw_body_empty_event_uidx;

		CREATE UNIQUE INDEX IF NOT EXISTS api_webhook_receipt_provider_raw_body_opt_in_uidx
			ON api_webhook_receipt (provider, raw_body_hash)
			WHERE raw_body_hash_dedupe_enabled;

		IF EXISTS (
			SELECT 1
			FROM api_webhook_receipt
			WHERE state IN ('tenant_resolved', 'dispatched', 'processed')
			  AND (
				resolved_tenant_id IS NULL
				OR signature_status <> 'verified'
				OR error_code IS NOT NULL
			  )
		) THEN
			RAISE EXCEPTION 'api_webhook_receipt resolved state invariant violation before repair'
				USING ERRCODE = '23514',
					CONSTRAINT = 'api_webhook_receipt_resolved_state_requires_tenant_chk';
		END IF;

		IF EXISTS (
			SELECT 1
			FROM api_webhook_receipt
			WHERE state = 'tenant_unresolved'
			  AND (
				error_code IS DISTINCT FROM 'webhook.tenant_unresolved'
				OR resolved_tenant_id IS NOT NULL
				OR signature_status <> 'verified'
			  )
		) THEN
			RAISE EXCEPTION 'api_webhook_receipt unresolved state invariant violation before repair'
				USING ERRCODE = '23514',
					CONSTRAINT = 'api_webhook_receipt_unresolved_state_requires_error_chk';
		END IF;

		IF NOT EXISTS (
			SELECT 1
			FROM pg_constraint
			WHERE conname = 'api_webhook_receipt_resolved_state_requires_tenant_chk'
			  AND conrelid = 'api_webhook_receipt'::regclass
		) THEN
			ALTER TABLE api_webhook_receipt
				ADD CONSTRAINT api_webhook_receipt_resolved_state_requires_tenant_chk
				CHECK (
					state NOT IN ('tenant_resolved', 'dispatched', 'processed')
					OR (
						resolved_tenant_id IS NOT NULL
						AND signature_status = 'verified'
						AND error_code IS NULL
					)
				) NOT VALID;
		END IF;

		ALTER TABLE api_webhook_receipt
			VALIDATE CONSTRAINT api_webhook_receipt_resolved_state_requires_tenant_chk;

		IF NOT EXISTS (
			SELECT 1
			FROM pg_constraint
			WHERE conname = 'api_webhook_receipt_unresolved_state_requires_error_chk'
			  AND conrelid = 'api_webhook_receipt'::regclass
		) THEN
			ALTER TABLE api_webhook_receipt
				ADD CONSTRAINT api_webhook_receipt_unresolved_state_requires_error_chk
				CHECK (
					state <> 'tenant_unresolved'
					OR (
						error_code = 'webhook.tenant_unresolved'
						AND resolved_tenant_id IS NULL
						AND signature_status = 'verified'
					)
				) NOT VALID;
		END IF;

		ALTER TABLE api_webhook_receipt
			VALIDATE CONSTRAINT api_webhook_receipt_unresolved_state_requires_error_chk;

		ALTER TABLE api_webhook_receipt ENABLE ROW LEVEL SECURITY;
		ALTER TABLE api_webhook_receipt FORCE ROW LEVEL SECURITY;

		DROP POLICY IF EXISTS api_webhook_receipt_controlled_access ON api_webhook_receipt;
		DROP POLICY IF EXISTS api_webhook_receipt_tenant_resolved_access ON api_webhook_receipt;
		DROP POLICY IF EXISTS api_webhook_receipt_platform_select ON api_webhook_receipt;
		DROP POLICY IF EXISTS api_webhook_receipt_platform_insert ON api_webhook_receipt;
		DROP POLICY IF EXISTS api_webhook_receipt_platform_update ON api_webhook_receipt;
		CREATE POLICY api_webhook_receipt_tenant_resolved_access ON api_webhook_receipt
			FOR SELECT
			USING (
				resolved_tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
			);
		CREATE POLICY api_webhook_receipt_platform_select ON api_webhook_receipt
			FOR SELECT
			USING (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND (
					(
						current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
						AND current_setting('app.platform_action', true) IN (
							'webhook.receipt.insert',
							'webhook.receipt.update_state.lookup',
							'webhook.receipt.update_state',
							'webhook.receipt.resolve_tenant',
							'webhook.receipt.replay'
						)
					)
					OR (
						current_setting('app.actor_id', true) = 'service:storefront-api-base-jobs'
						AND current_setting('app.platform_action', true) = 'api.webhook_dead_letter_alert.select'
					)
				)
			);
		CREATE POLICY api_webhook_receipt_platform_insert ON api_webhook_receipt
			FOR INSERT
			WITH CHECK (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
				AND current_setting('app.platform_action', true) = 'webhook.receipt.insert'
			);
		CREATE POLICY api_webhook_receipt_platform_update ON api_webhook_receipt
			FOR UPDATE
			USING (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
				AND current_setting('app.platform_action', true) IN (
					'webhook.receipt.update_state',
					'webhook.receipt.resolve_tenant',
					'webhook.receipt.replay'
				)
			)
			WITH CHECK (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
				AND current_setting('app.platform_action', true) IN (
					'webhook.receipt.update_state',
					'webhook.receipt.resolve_tenant',
					'webhook.receipt.replay'
				)
			);

		IF to_regclass('api_audit_log') IS NOT NULL THEN
			DROP POLICY IF EXISTS api_audit_log_platform_webhook_replay_insert ON api_audit_log;
			CREATE POLICY api_audit_log_platform_webhook_replay_insert ON api_audit_log
				FOR INSERT
				WITH CHECK (
					NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
					AND tenant_id <> '00000000-0000-0000-0000-000000000000'::uuid
					AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
					AND current_setting('app.platform_action', true) = 'webhook.receipt.replay'
					AND action = 'webhook.receipt.replay'
					AND decision = 'replay'
				);
		END IF;
	END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
	RAISE NOTICE 'V2-004 webhook receipt repair rollback is intentionally non-destructive; evidence and controls are preserved.';
END $$;
-- +goose StatementEnd
