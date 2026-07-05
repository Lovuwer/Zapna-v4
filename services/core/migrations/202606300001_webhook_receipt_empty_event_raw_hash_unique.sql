-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
	IF to_regclass('api_webhook_receipt') IS NOT NULL THEN
		DROP INDEX IF EXISTS api_webhook_receipt_provider_raw_body_empty_event_uidx;
		CREATE UNIQUE INDEX IF NOT EXISTS api_webhook_receipt_provider_raw_body_empty_event_uidx
			ON api_webhook_receipt (provider, raw_body_hash)
			WHERE provider_event_id IS NULL
			  AND COALESCE(raw_body_hash, '') <> '';
	END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
DROP INDEX IF EXISTS api_webhook_receipt_provider_raw_body_empty_event_uidx;
