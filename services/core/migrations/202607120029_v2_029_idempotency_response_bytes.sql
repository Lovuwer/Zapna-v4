-- +goose Up
ALTER TABLE idempotency_record
  ADD COLUMN IF NOT EXISTS response_body_bytes BYTEA;

COMMENT ON COLUMN idempotency_record.response_body_bytes IS
  'Exact response bytes for byte-preserving idempotency replay; response_body remains a rollback-compatible JSONB projection.';

-- +goose Down
-- Expand-only response-byte storage is intentionally retained so rollback
-- readers can continue using response_body without destroying exact evidence.
