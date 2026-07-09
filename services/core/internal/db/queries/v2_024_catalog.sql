-- name: ListPublishedCategories :many
SELECT tenant_id, store_id, outlet_id, category_id, parent_category_id,
  display_name, sort_order, status, created_at, updated_at
FROM category
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND status = 'active'
  AND (
    sqlc.narg('after_sort_order')::integer IS NULL
    OR (sort_order, display_name, category_id::text) > (
      sqlc.narg('after_sort_order')::integer,
      @after_display_name::text,
      @after_category_id::text
    )
  )
ORDER BY sort_order, display_name, category_id::text
LIMIT @limit_count;

-- name: ListPublishedListings :many
SELECT
  l.tenant_id, l.store_id, l.outlet_id, l.listing_id, l.product_id,
  p.display_name AS product_display_name, p.brand, p.pack_size,
  p.unit_of_measure, p.barcode, p.local_sku, p.image_upload_id,
  l.category_id, c.display_name AS category_display_name,
  c.sort_order AS category_sort_order,
  l.mrp_paise, l.selling_price_paise, l.is_orderable,
  l.status AS listing_status, l.version AS listing_version,
  l.source_import_run_id AS listing_source_import_run_id,
  s.quantity_available, s.stock_state, s.version AS stock_version,
  s.source_import_run_id AS stock_source_import_run_id,
  s.freshness_at
FROM listing l
JOIN product p
  ON p.tenant_id = l.tenant_id
  AND p.store_id = l.store_id
  AND p.outlet_id = l.outlet_id
  AND p.product_id = l.product_id
JOIN category c
  ON c.tenant_id = l.tenant_id
  AND c.store_id = l.store_id
  AND c.outlet_id = l.outlet_id
  AND c.category_id = l.category_id
LEFT JOIN stock_snapshot s
  ON s.tenant_id = l.tenant_id
  AND s.store_id = l.store_id
  AND s.outlet_id = l.outlet_id
  AND s.listing_id = l.listing_id
WHERE l.tenant_id = @tenant_id
  AND l.store_id = @store_id
  AND l.outlet_id = @outlet_id
  AND l.status = 'published'
  AND p.status = 'published'
  AND c.status = 'active'
  AND (@category_id::text = '' OR l.category_id = @category_id::uuid)
  AND (
    @search_text::text = ''
    OR p.display_name ILIKE '%' || @search_text || '%'
    OR COALESCE(p.brand, '') ILIKE '%' || @search_text || '%'
    OR COALESCE(p.barcode, '') = @search_text
    OR COALESCE(p.local_sku, '') = @search_text
  )
  AND (
    sqlc.narg('after_category_sort_order')::integer IS NULL
    OR (c.sort_order, p.display_name, l.listing_id::text) > (
      sqlc.narg('after_category_sort_order')::integer,
      @after_product_display_name::text,
      @after_listing_id::text
    )
  )
ORDER BY c.sort_order, p.display_name, l.listing_id::text
LIMIT @limit_count;

-- name: GetPublishedListingDetail :one
SELECT
  l.tenant_id, l.store_id, l.outlet_id, l.listing_id, l.product_id,
  p.display_name AS product_display_name, p.brand, p.pack_size,
  p.unit_of_measure, p.barcode, p.local_sku, p.image_upload_id,
  l.category_id, c.display_name AS category_display_name,
  c.sort_order AS category_sort_order,
  l.mrp_paise, l.selling_price_paise, l.is_orderable,
  l.status AS listing_status, l.version AS listing_version,
  l.source_import_run_id AS listing_source_import_run_id,
  s.quantity_available, s.stock_state, s.version AS stock_version,
  s.source_import_run_id AS stock_source_import_run_id,
  s.freshness_at
FROM listing l
JOIN product p
  ON p.tenant_id = l.tenant_id
  AND p.store_id = l.store_id
  AND p.outlet_id = l.outlet_id
  AND p.product_id = l.product_id
JOIN category c
  ON c.tenant_id = l.tenant_id
  AND c.store_id = l.store_id
  AND c.outlet_id = l.outlet_id
  AND c.category_id = l.category_id
LEFT JOIN stock_snapshot s
  ON s.tenant_id = l.tenant_id
  AND s.store_id = l.store_id
  AND s.outlet_id = l.outlet_id
  AND s.listing_id = l.listing_id
WHERE l.tenant_id = @tenant_id
  AND l.store_id = @store_id
  AND l.outlet_id = @outlet_id
  AND l.listing_id = @listing_id
  AND l.status = 'published'
  AND p.status = 'published'
  AND c.status = 'active';

-- name: UpsertCatalogCategory :one
INSERT INTO category (
  tenant_id, store_id, outlet_id, category_id, parent_category_id,
  display_name, sort_order, status, created_at, updated_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @category_id, @parent_category_id,
  @display_name, @sort_order, @status, now(), now()
)
ON CONFLICT (tenant_id, store_id, outlet_id, category_id) DO UPDATE
SET parent_category_id = EXCLUDED.parent_category_id,
    display_name = EXCLUDED.display_name,
    sort_order = EXCLUDED.sort_order,
    status = EXCLUDED.status,
    updated_at = now()
RETURNING tenant_id, store_id, outlet_id, category_id, parent_category_id,
  display_name, sort_order, status, created_at, updated_at;

-- name: UpsertCatalogProduct :one
INSERT INTO product (
  tenant_id, store_id, outlet_id, product_id, display_name, brand,
  pack_size, unit_of_measure, barcode, local_sku, image_upload_id,
  status, created_at, updated_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @product_id, @display_name, @brand,
  @pack_size, @unit_of_measure, @barcode, @local_sku, @image_upload_id,
  @status, now(), now()
)
ON CONFLICT (tenant_id, store_id, outlet_id, product_id) DO UPDATE
SET display_name = EXCLUDED.display_name,
    brand = EXCLUDED.brand,
    pack_size = EXCLUDED.pack_size,
    unit_of_measure = EXCLUDED.unit_of_measure,
    barcode = EXCLUDED.barcode,
    local_sku = EXCLUDED.local_sku,
    image_upload_id = EXCLUDED.image_upload_id,
    status = EXCLUDED.status,
    updated_at = now()
RETURNING tenant_id, store_id, outlet_id, product_id, display_name, brand,
  pack_size, unit_of_measure, barcode, local_sku, image_upload_id, status,
  created_at, updated_at;

-- name: UpsertCatalogListing :one
INSERT INTO listing (
  tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
  mrp_paise, selling_price_paise, is_orderable, status,
  source_import_run_id, version, created_at, updated_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @listing_id, @product_id, @category_id,
  @mrp_paise, @selling_price_paise, @is_orderable, @status,
  @source_import_run_id, 1, now(), now()
)
ON CONFLICT (tenant_id, store_id, outlet_id, listing_id) DO UPDATE
SET product_id = EXCLUDED.product_id,
    category_id = EXCLUDED.category_id,
    mrp_paise = EXCLUDED.mrp_paise,
    selling_price_paise = EXCLUDED.selling_price_paise,
    is_orderable = EXCLUDED.is_orderable,
    status = EXCLUDED.status,
    source_import_run_id = EXCLUDED.source_import_run_id,
    version = CASE
      WHEN listing.product_id IS DISTINCT FROM EXCLUDED.product_id
        OR listing.category_id IS DISTINCT FROM EXCLUDED.category_id
        OR listing.mrp_paise IS DISTINCT FROM EXCLUDED.mrp_paise
        OR listing.selling_price_paise IS DISTINCT FROM EXCLUDED.selling_price_paise
        OR listing.is_orderable IS DISTINCT FROM EXCLUDED.is_orderable
        OR listing.status IS DISTINCT FROM EXCLUDED.status
      THEN listing.version + 1
      ELSE listing.version
    END,
    updated_at = now()
RETURNING tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
  mrp_paise, selling_price_paise, is_orderable, status,
  source_import_run_id, version, created_at, updated_at;

-- name: UpsertStockSnapshot :one
INSERT INTO stock_snapshot (
  tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
  quantity_available, stock_state, source_import_run_id, freshness_at,
  version, created_at, updated_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @stock_snapshot_id, @listing_id,
  @quantity_available, @stock_state, @source_import_run_id, @freshness_at,
  1, now(), now()
)
ON CONFLICT (tenant_id, store_id, outlet_id, listing_id) DO UPDATE
SET quantity_available = EXCLUDED.quantity_available,
    stock_state = EXCLUDED.stock_state,
    source_import_run_id = EXCLUDED.source_import_run_id,
    freshness_at = EXCLUDED.freshness_at,
    version = CASE
      WHEN stock_snapshot.quantity_available IS DISTINCT FROM EXCLUDED.quantity_available
        OR stock_snapshot.stock_state IS DISTINCT FROM EXCLUDED.stock_state
        OR stock_snapshot.freshness_at IS DISTINCT FROM EXCLUDED.freshness_at
      THEN stock_snapshot.version + 1
      ELSE stock_snapshot.version
    END,
    updated_at = now()
RETURNING tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
  quantity_available, stock_state, source_import_run_id, freshness_at,
  version, created_at, updated_at;

-- name: ReadCheckoutListingSnapshot :one
SELECT
  l.tenant_id, l.store_id, l.outlet_id, l.listing_id, l.product_id,
  p.display_name AS product_display_name, p.brand, p.pack_size,
  p.unit_of_measure, p.barcode, p.local_sku, p.image_upload_id,
  l.category_id, c.display_name AS category_display_name,
  c.sort_order AS category_sort_order,
  l.mrp_paise, l.selling_price_paise, l.is_orderable,
  l.status AS listing_status, l.version AS listing_version,
  l.source_import_run_id AS listing_source_import_run_id,
  s.quantity_available, s.stock_state, s.version AS stock_version,
  s.source_import_run_id AS stock_source_import_run_id,
  s.freshness_at
FROM listing l
JOIN product p
  ON p.tenant_id = l.tenant_id
  AND p.store_id = l.store_id
  AND p.outlet_id = l.outlet_id
  AND p.product_id = l.product_id
JOIN category c
  ON c.tenant_id = l.tenant_id
  AND c.store_id = l.store_id
  AND c.outlet_id = l.outlet_id
  AND c.category_id = l.category_id
LEFT JOIN stock_snapshot s
  ON s.tenant_id = l.tenant_id
  AND s.store_id = l.store_id
  AND s.outlet_id = l.outlet_id
  AND s.listing_id = l.listing_id
WHERE l.tenant_id = @tenant_id
  AND l.store_id = @store_id
  AND l.outlet_id = @outlet_id
  AND l.listing_id = @listing_id
  AND l.status = 'published'
  AND p.status = 'published'
  AND c.status = 'active'
  AND l.is_orderable = true
  AND (@expected_listing_version::bigint = 0 OR l.version = @expected_listing_version);

-- name: UpdateListingVisibility :one
UPDATE listing
SET status = @status,
    is_orderable = @is_orderable,
    version = version + 1,
    updated_at = @updated_at
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = @listing_id
  AND version = @current_version
  AND (
    (status = 'published' AND @status = 'hidden' AND @is_orderable = false)
    OR (status = 'hidden' AND @status = 'published' AND @is_orderable = true)
    OR (status = 'published' AND is_orderable = true AND @status = 'published' AND @is_orderable = false)
    OR (status = 'published' AND is_orderable = false AND @status = 'published' AND @is_orderable = true)
  )
  AND (
    @status <> 'published'
    OR (
      selling_price_paise IS NOT NULL
      AND EXISTS (
        SELECT 1
        FROM product p
        WHERE p.tenant_id = listing.tenant_id
          AND p.store_id = listing.store_id
          AND p.outlet_id = listing.outlet_id
          AND p.product_id = listing.product_id
          AND p.status = 'published'
      )
      AND EXISTS (
        SELECT 1
        FROM category c
        WHERE c.tenant_id = listing.tenant_id
          AND c.store_id = listing.store_id
          AND c.outlet_id = listing.outlet_id
          AND c.category_id = listing.category_id
          AND c.status = 'active'
      )
    )
  )
RETURNING tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
  mrp_paise, selling_price_paise, is_orderable, status,
  source_import_run_id, version, created_at, updated_at;

-- name: InsertCatalogPublishLedger :one
INSERT INTO catalog_publish_ledger (
  tenant_id, store_id, outlet_id, publish_ledger_id, source_import_run_id,
  actor_id, approved_by_actor_id, approved_at, classification,
  before_hash, after_hash, category_row_count, product_row_count,
  listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, stock_created_count,
  stock_updated_count, idempotency_key_hash, created_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @publish_ledger_id, @source_import_run_id,
  @actor_id, @approved_by_actor_id, @approved_at, @classification,
  @before_hash, @after_hash, @category_row_count, @product_row_count,
  @listing_row_count, @stock_row_count, @category_created_count,
  @category_updated_count, @product_created_count, @product_updated_count,
  @listing_created_count, @listing_updated_count, @stock_created_count,
  @stock_updated_count, @idempotency_key_hash, now()
)
RETURNING tenant_id, store_id, outlet_id, publish_ledger_id,
  source_import_run_id, actor_id, approved_by_actor_id, approved_at,
  classification, before_hash, after_hash, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, stock_created_count,
  stock_updated_count, idempotency_key_hash, created_at;

-- name: GetCatalogPublishLedgersBySourceImportRun :many
SELECT tenant_id, store_id, outlet_id, publish_ledger_id,
  source_import_run_id, actor_id, approved_by_actor_id, approved_at,
  classification, before_hash, after_hash, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, stock_created_count,
  stock_updated_count, idempotency_key_hash, created_at
FROM catalog_publish_ledger
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND source_import_run_id = @source_import_run_id
ORDER BY created_at DESC, publish_ledger_id;
