-- +goose Up
ALTER TABLE product_image_variant
  ADD COLUMN storage_reference_envelope bytea,
  ADD COLUMN opaque_reference char(64);

ALTER TABLE product_image_variant
  ADD CONSTRAINT product_image_variant_storage_ref_bounded
  CHECK (
    storage_reference_envelope IS NULL OR
    octet_length(storage_reference_envelope) BETWEEN 64 AND 4096
  ),
  ADD CONSTRAINT product_image_variant_opaque_reference_check
  CHECK (opaque_reference IS NULL OR opaque_reference ~ '^[0-9a-f]{64}$');

CREATE UNIQUE INDEX product_image_variant_opaque_reference_unique
  ON product_image_variant (opaque_reference)
  WHERE opaque_reference IS NOT NULL;

COMMENT ON COLUMN product_image_variant.storage_reference_envelope IS
  'Internal authenticated exact-version provider authority; forbidden from safe/public projections.';
COMMENT ON COLUMN product_image_variant.opaque_reference IS
  'Canonical lowercase lookup token authenticated with the full unchanged public reference.';

-- +goose Down
-- Expand-only storage authority is intentionally retained. Dropping either
-- column would destroy the immutable version binding needed by later readers.
