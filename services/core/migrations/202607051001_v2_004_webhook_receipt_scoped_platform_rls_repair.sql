-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
	IF to_regclass('api_webhook_receipt') IS NOT NULL THEN
		DROP POLICY IF EXISTS api_webhook_receipt_platform_select ON api_webhook_receipt;
		DROP POLICY IF EXISTS api_webhook_receipt_platform_insert ON api_webhook_receipt;
		DROP POLICY IF EXISTS api_webhook_receipt_platform_update ON api_webhook_receipt;

		CREATE POLICY api_webhook_receipt_platform_select ON api_webhook_receipt
			FOR SELECT
			USING (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND (
					(
						current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
						AND current_setting('app.platform_action', true) = 'webhook.receipt.insert'
						AND (
							request_id = NULLIF(current_setting('app.request_id', true), '')::uuid
							OR id = NULLIF(current_setting('app.webhook_receipt_id', true), '')::uuid
							OR (
								provider = current_setting('app.webhook_provider', true)
								AND provider_event_id IS NOT NULL
								AND provider_event_id = NULLIF(current_setting('app.webhook_provider_event_id', true), '')
							)
							OR (
								provider = current_setting('app.webhook_provider', true)
								AND raw_body_hash = current_setting('app.webhook_raw_body_hash', true)
								AND raw_body_hash_dedupe_enabled
							)
						)
					)
					OR (
						current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
						AND current_setting('app.platform_action', true) IN (
							'webhook.receipt.update_state.lookup',
							'webhook.receipt.update_state',
							'webhook.receipt.resolve_tenant',
							'webhook.receipt.replay'
						)
						AND id = NULLIF(current_setting('app.webhook_receipt_id', true), '')::uuid
					)
					OR (
						current_setting('app.actor_id', true) = 'service:storefront-api-base-jobs'
						AND current_setting('app.platform_action', true) = 'api.webhook_dead_letter_alert.select'
						AND received_at < now() - interval '15 minutes'
						AND (
							(
								state = 'tenant_unresolved'
								AND error_code = 'webhook.tenant_unresolved'
								AND resolved_tenant_id IS NULL
							)
							OR state = 'dead_lettered'
						)
					)
				)
			);

		CREATE POLICY api_webhook_receipt_platform_insert ON api_webhook_receipt
			FOR INSERT
			WITH CHECK (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
				AND current_setting('app.platform_action', true) = 'webhook.receipt.insert'
				AND request_id = NULLIF(current_setting('app.request_id', true), '')::uuid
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
				AND id = NULLIF(current_setting('app.webhook_receipt_id', true), '')::uuid
			)
			WITH CHECK (
				NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid
				AND current_setting('app.actor_id', true) = 'service:webhook-receipt-store'
				AND current_setting('app.platform_action', true) IN (
					'webhook.receipt.update_state',
					'webhook.receipt.resolve_tenant',
					'webhook.receipt.replay'
				)
				AND id = NULLIF(current_setting('app.webhook_receipt_id', true), '')::uuid
			);
	END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
	RAISE NOTICE 'V2-004 webhook receipt scoped platform RLS repair rollback is intentionally non-destructive; scoped platform access policies are preserved.';
END $$;
-- +goose StatementEnd
