-- +goose Up
ALTER TABLE product ADD COLUMN catalog_kind TEXT;

UPDATE product
SET catalog_kind = 'packaged'
WHERE catalog_kind IS NULL;

ALTER TABLE product
  ADD CONSTRAINT product_catalog_kind_check
  CHECK (catalog_kind IN ('packaged', 'fresh_produce')) NOT VALID;
ALTER TABLE product VALIDATE CONSTRAINT product_catalog_kind_check;
ALTER TABLE product ALTER COLUMN catalog_kind SET NOT NULL;
ALTER TABLE product ALTER COLUMN catalog_kind DROP DEFAULT;

ALTER TABLE listing ADD COLUMN primary_image_state TEXT;

UPDATE listing
SET primary_image_state = 'pending',
    is_orderable = false,
    version = version + 1,
    updated_at = now()
WHERE primary_image_state IS DISTINCT FROM 'pending'
   OR is_orderable IS DISTINCT FROM false;

ALTER TABLE listing
  ADD CONSTRAINT listing_primary_image_state_check
  CHECK (primary_image_state IN ('pending', 'ready', 'blocked')) NOT VALID;
ALTER TABLE listing VALIDATE CONSTRAINT listing_primary_image_state_check;
ALTER TABLE listing
  ADD CONSTRAINT listing_orderable_requires_ready_image_check
  CHECK (NOT is_orderable OR primary_image_state = 'ready') NOT VALID;
ALTER TABLE listing VALIDATE CONSTRAINT listing_orderable_requires_ready_image_check;
ALTER TABLE listing ALTER COLUMN primary_image_state SET NOT NULL;
ALTER TABLE listing ALTER COLUMN primary_image_state DROP DEFAULT;

ALTER TABLE catalog_publish_ledger
  ADD COLUMN approved_row_count INTEGER,
  ADD COLUMN listing_fanout_updated_count INTEGER;

UPDATE catalog_publish_ledger
SET approved_row_count = listing_row_count,
    listing_fanout_updated_count = 0
WHERE approved_row_count IS NULL
   OR listing_fanout_updated_count IS NULL;

ALTER TABLE catalog_publish_ledger ALTER COLUMN approved_row_count SET NOT NULL;
ALTER TABLE catalog_publish_ledger ALTER COLUMN approved_row_count DROP DEFAULT;
ALTER TABLE catalog_publish_ledger ALTER COLUMN listing_fanout_updated_count SET NOT NULL;
ALTER TABLE catalog_publish_ledger ALTER COLUMN listing_fanout_updated_count DROP DEFAULT;
ALTER TABLE catalog_publish_ledger
  ADD CONSTRAINT catalog_publish_ledger_compatibility_counts_non_negative_check
  CHECK (
    approved_row_count >= 0
    AND listing_fanout_updated_count >= 0
  ) NOT VALID;
ALTER TABLE catalog_publish_ledger
  VALIDATE CONSTRAINT catalog_publish_ledger_compatibility_counts_non_negative_check;
ALTER TABLE catalog_publish_ledger
  ADD CONSTRAINT catalog_publish_ledger_repair_mutation_counts_match_check
  CHECK (
    classification <> 'repair_required'
    OR (
      category_created_count + category_updated_count = category_row_count
      AND product_created_count + product_updated_count = product_row_count
      AND listing_created_count + listing_updated_count = listing_row_count
      AND stock_created_count + stock_updated_count = stock_row_count
    )
  ) NOT VALID;
ALTER TABLE catalog_publish_ledger
  VALIDATE CONSTRAINT catalog_publish_ledger_repair_mutation_counts_match_check;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
  RAISE EXCEPTION 'v2_024_catalog_compatibility_expand_only';
END
$$;
-- +goose StatementEnd
