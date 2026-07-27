-- +goose Up
ALTER TABLE upload_object
  DROP CONSTRAINT upload_object_kind_check;
ALTER TABLE upload_object
  ADD CONSTRAINT upload_object_kind_check
  CHECK (kind IN ('stock_sheet', 'fresh_produce_sheet', 'product_image'))
  NOT VALID;
ALTER TABLE upload_object
  VALIDATE CONSTRAINT upload_object_kind_check;

ALTER TABLE upload_guard_policy
  DROP CONSTRAINT upload_guard_policy_guard_key_check;
ALTER TABLE upload_guard_policy
  ADD CONSTRAINT upload_guard_policy_guard_key_check
  CHECK (guard_key IN (
    'uploads.stock_sheet.enabled',
    'uploads.fresh_produce_sheet.enabled',
    'uploads.product_image.enabled',
    'uploads.scan.enforce',
    'uploads.product_image.public_variants.enabled',
    'uploads.emergency_pause'
  ))
  NOT VALID;
ALTER TABLE upload_guard_policy
  VALIDATE CONSTRAINT upload_guard_policy_guard_key_check;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM upload_object
    WHERE kind = 'fresh_produce_sheet'
  ) OR EXISTS (
    SELECT 1
    FROM upload_guard_policy
    WHERE guard_key = 'uploads.fresh_produce_sheet.enabled'
  ) THEN
    RAISE EXCEPTION USING
      ERRCODE = '23514',
      MESSAGE = 'fresh_produce_sheet rows exist; cannot restore the prior upload constraints';
  END IF;
END
$$;
-- +goose StatementEnd

ALTER TABLE upload_object
  DROP CONSTRAINT upload_object_kind_check;
ALTER TABLE upload_object
  ADD CONSTRAINT upload_object_kind_check
  CHECK (kind IN ('stock_sheet', 'product_image'))
  NOT VALID;
ALTER TABLE upload_object
  VALIDATE CONSTRAINT upload_object_kind_check;

ALTER TABLE upload_guard_policy
  DROP CONSTRAINT upload_guard_policy_guard_key_check;
ALTER TABLE upload_guard_policy
  ADD CONSTRAINT upload_guard_policy_guard_key_check
  CHECK (guard_key IN (
    'uploads.stock_sheet.enabled',
    'uploads.product_image.enabled',
    'uploads.scan.enforce',
    'uploads.product_image.public_variants.enabled',
    'uploads.emergency_pause'
  ))
  NOT VALID;
ALTER TABLE upload_guard_policy
  VALIDATE CONSTRAINT upload_guard_policy_guard_key_check;
