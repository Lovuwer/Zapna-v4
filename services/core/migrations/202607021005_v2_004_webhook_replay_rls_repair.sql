-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
	IF to_regclass('api_webhook_receipt') IS NOT NULL THEN
		DROP POLICY IF EXISTS api_webhook_receipt_platform_select ON api_webhook_receipt;
		DROP POLICY IF EXISTS api_webhook_receipt_platform_update ON api_webhook_receipt;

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
	END IF;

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
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
	IF to_regclass('api_audit_log') IS NOT NULL THEN
		DROP POLICY IF EXISTS api_audit_log_platform_webhook_replay_insert ON api_audit_log;
	END IF;

	IF to_regclass('api_webhook_receipt') IS NOT NULL THEN
		DROP POLICY IF EXISTS api_webhook_receipt_platform_select ON api_webhook_receipt;
		DROP POLICY IF EXISTS api_webhook_receipt_platform_update ON api_webhook_receipt;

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
							'webhook.receipt.resolve_tenant'
						)
					)
					OR (
						current_setting('app.actor_id', true) = 'service:storefront-api-base-jobs'
						AND current_setting('app.platform_action', true) = 'api.webhook_dead_letter_alert.select'
					)
				)
			);

		CREATE POLICY api_webhook_receipt_platform_update ON api_webhook_receipt
			FOR UPDATE
			USING (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
				AND current_setting('app.platform_action', true) IN (
					'webhook.receipt.update_state',
					'webhook.receipt.resolve_tenant'
				)
			)
			WITH CHECK (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
				AND current_setting('app.platform_action', true) IN (
					'webhook.receipt.update_state',
					'webhook.receipt.resolve_tenant'
				)
			);
	END IF;
END $$;
-- +goose StatementEnd
