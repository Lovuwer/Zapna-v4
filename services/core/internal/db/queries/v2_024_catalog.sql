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
  p.unit_of_measure, p.barcode, p.local_sku, p.image_upload_id, p.catalog_kind,
  l.category_id, c.display_name AS category_display_name,
  c.sort_order AS category_sort_order,
  l.mrp_paise, l.selling_price_paise, l.is_orderable, l.primary_image_state,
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
  AND l.primary_image_state = 'ready'
  AND p.image_upload_id IS NOT NULL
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
  p.unit_of_measure, p.barcode, p.local_sku, p.image_upload_id, p.catalog_kind,
  l.category_id, c.display_name AS category_display_name,
  c.sort_order AS category_sort_order,
  l.mrp_paise, l.selling_price_paise, l.is_orderable, l.primary_image_state,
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
  AND l.primary_image_state = 'ready'
  AND p.image_upload_id IS NOT NULL;

-- name: CountPublishedSourceLineage :one
-- Structural lineage intentionally does not reuse ListPublishedListings: image
-- readiness, product/category visibility, and orderability are not lineage.
SELECT
  (
    SELECT COUNT(*)::bigint
    FROM listing AS l
    WHERE l.tenant_id = sqlc.arg(tenant_id)::uuid
      AND l.store_id = sqlc.arg(store_id)::uuid
      AND l.outlet_id = sqlc.arg(outlet_id)::uuid
      AND l.source_import_run_id = sqlc.arg(source_import_run_id)::uuid
      AND l.status = 'published'
  ) AS listing_count,
  (
    SELECT COUNT(*)::bigint
    FROM stock_snapshot AS s
    WHERE s.tenant_id = sqlc.arg(tenant_id)::uuid
      AND s.store_id = sqlc.arg(store_id)::uuid
      AND s.outlet_id = sqlc.arg(outlet_id)::uuid
      AND s.source_import_run_id = sqlc.arg(source_import_run_id)::uuid
  ) AS stock_count;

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

-- name: LockCatalogPublishScope :one
SELECT outlet_id::text AS outlet_id
FROM outlet
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
FOR UPDATE;

-- name: ReadCurrentTransactionTenantID :one
SELECT COALESCE(current_setting('app.tenant_id', true), '')::text AS tenant_id;

-- name: LockCatalogCategories :many
SELECT tenant_id, store_id, outlet_id, category_id, parent_category_id,
  display_name, sort_order, status, created_at, updated_at
FROM category
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND category_id = ANY(@category_ids::uuid[])
ORDER BY category_id::text
FOR UPDATE;

-- name: ReadCatalogPublishStateItems :many
SELECT kind, id, payload
FROM (
  SELECT 'category' AS kind, category_id::text AS id,
    jsonb_build_object(
      'category_id', category_id::text,
      'parent_category_id', parent_category_id::text,
      'display_name', display_name,
      'sort_order', sort_order,
      'status', status
    )::text AS payload
  FROM category
  WHERE category.tenant_id = @tenant_id
    AND category.store_id = @store_id
    AND category.outlet_id = @outlet_id
  UNION ALL
  SELECT 'product' AS kind, product_id::text AS id,
    jsonb_build_object(
      'product_id', product_id::text,
      'display_name', display_name,
      'brand', brand,
      'pack_size', pack_size,
      'unit_of_measure', unit_of_measure,
      'barcode', barcode,
      'local_sku', local_sku,
      'image_upload_id', image_upload_id::text,
      'catalog_kind', catalog_kind,
      'status', status
    )::text AS payload
  FROM product
  WHERE product.tenant_id = @tenant_id
    AND product.store_id = @store_id
    AND product.outlet_id = @outlet_id
  UNION ALL
  SELECT 'listing' AS kind, listing_id::text AS id,
    jsonb_build_object(
      'listing_id', listing_id::text,
      'product_id', product_id::text,
      'category_id', category_id::text,
      'mrp_paise', mrp_paise,
      'selling_price_paise', selling_price_paise,
      'is_orderable', is_orderable,
      'primary_image_state', primary_image_state,
      'status', status,
      'source_import_run_id', source_import_run_id::text,
      'version', version
    )::text AS payload
  FROM listing
  WHERE listing.tenant_id = @tenant_id
    AND listing.store_id = @store_id
    AND listing.outlet_id = @outlet_id
  UNION ALL
  SELECT 'stock' AS kind, listing_id::text AS id,
    jsonb_build_object(
      'stock_snapshot_id', stock_snapshot_id::text,
      'listing_id', listing_id::text,
      'quantity_available', quantity_available,
      'stock_state', stock_state,
      'source_import_run_id', source_import_run_id::text,
      'freshness_at', to_char(freshness_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
      'version', version
    )::text AS payload
  FROM stock_snapshot
  WHERE stock_snapshot.tenant_id = @tenant_id
    AND stock_snapshot.store_id = @store_id
    AND stock_snapshot.outlet_id = @outlet_id
) state
ORDER BY kind, id, payload;

-- name: CatalogCategoryExists :one
SELECT EXISTS (
  SELECT 1
  FROM category
  WHERE tenant_id = @tenant_id
    AND store_id = @store_id
    AND outlet_id = @outlet_id
    AND category_id = @entity_id
);

-- name: CatalogProductExists :one
SELECT EXISTS (
  SELECT 1
  FROM product
  WHERE tenant_id = @tenant_id
    AND store_id = @store_id
    AND outlet_id = @outlet_id
    AND product_id = @entity_id
);

-- name: CatalogListingExists :one
SELECT EXISTS (
  SELECT 1
  FROM listing
  WHERE tenant_id = @tenant_id
    AND store_id = @store_id
    AND outlet_id = @outlet_id
    AND listing_id = @entity_id
);

-- name: CatalogStockSnapshotExists :one
SELECT EXISTS (
  SELECT 1
  FROM stock_snapshot
  WHERE tenant_id = @tenant_id
    AND store_id = @store_id
    AND outlet_id = @outlet_id
    AND listing_id = @entity_id
);

-- name: ReadCatalogListingPublicationState :one
SELECT l.status AS listing_status, p.status AS product_status, c.status AS category_status
FROM listing l
LEFT JOIN product p
  ON p.tenant_id = l.tenant_id
  AND p.store_id = l.store_id
  AND p.outlet_id = l.outlet_id
  AND p.product_id = l.product_id
LEFT JOIN category c
  ON c.tenant_id = l.tenant_id
  AND c.store_id = l.store_id
  AND c.outlet_id = l.outlet_id
  AND c.category_id = l.category_id
WHERE l.tenant_id = @tenant_id
  AND l.store_id = @store_id
  AND l.outlet_id = @outlet_id
  AND l.listing_id = @listing_id
LIMIT 1;

-- name: ReadCatalogCheckoutClassificationState :one
SELECT l.status AS listing_status, l.is_orderable, l.version AS listing_version,
  p.status AS product_status, c.status AS category_status
FROM listing l
LEFT JOIN product p
  ON p.tenant_id = l.tenant_id
  AND p.store_id = l.store_id
  AND p.outlet_id = l.outlet_id
  AND p.product_id = l.product_id
LEFT JOIN category c
  ON c.tenant_id = l.tenant_id
  AND c.store_id = l.store_id
  AND c.outlet_id = l.outlet_id
  AND c.category_id = l.category_id
WHERE l.tenant_id = @tenant_id
  AND l.store_id = @store_id
  AND l.outlet_id = @outlet_id
  AND l.listing_id = @listing_id
LIMIT 1;

-- name: ReadCatalogListingVisibilityState :one
SELECT l.tenant_id, l.store_id, l.outlet_id, l.listing_id,
  l.product_id, l.category_id, l.mrp_paise, l.selling_price_paise,
  l.is_orderable, l.primary_image_state, l.status, l.source_import_run_id,
  l.version, l.created_at, l.updated_at,
  p.status AS product_status, c.status AS category_status
FROM listing l
LEFT JOIN product p
  ON p.tenant_id = l.tenant_id
  AND p.store_id = l.store_id
  AND p.outlet_id = l.outlet_id
  AND p.product_id = l.product_id
LEFT JOIN category c
  ON c.tenant_id = l.tenant_id
  AND c.store_id = l.store_id
  AND c.outlet_id = l.outlet_id
  AND c.category_id = l.category_id
WHERE l.tenant_id = @tenant_id
  AND l.store_id = @store_id
  AND l.outlet_id = @outlet_id
  AND l.listing_id = @listing_id;

-- name: CountTenantCatalogListingByID :one
SELECT count(*)
FROM listing
WHERE tenant_id = @tenant_id
  AND listing_id = @listing_id;

-- name: LockCatalogProducts :many
SELECT tenant_id, store_id, outlet_id, product_id, display_name, brand,
  pack_size, unit_of_measure, barcode, local_sku, image_upload_id,
  catalog_kind, status, created_at, updated_at
FROM product
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND product_id = ANY(@product_ids::uuid[])
ORDER BY product_id::text
FOR UPDATE;

-- name: ListCatalogProductSiblingListingIDs :many
SELECT product_id::text AS product_id, listing_id::text AS listing_id
FROM listing
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND product_id = ANY(@product_ids::uuid[])
ORDER BY product_id::text, listing_id::text;

-- name: LockCatalogListings :many
SELECT tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
  mrp_paise, selling_price_paise, is_orderable, primary_image_state, status,
  source_import_run_id, version, created_at, updated_at
FROM listing
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND listing_id = ANY(@listing_ids::uuid[])
ORDER BY listing_id::text
FOR UPDATE;

-- name: LockCatalogStockSnapshots :many
SELECT tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
  quantity_available, stock_state, source_import_run_id, freshness_at,
  version, created_at, updated_at
FROM stock_snapshot
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND stock_snapshot_id = ANY(@stock_snapshot_ids::uuid[])
ORDER BY listing_id::text, stock_snapshot_id::text
FOR UPDATE;

-- name: UpsertCatalogProduct :one
INSERT INTO product (
  tenant_id, store_id, outlet_id, product_id, display_name, brand,
  pack_size, unit_of_measure, barcode, local_sku, image_upload_id,
  catalog_kind, status, created_at, updated_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @product_id, @display_name, @brand,
  @pack_size, @unit_of_measure, @barcode, @local_sku, @image_upload_id,
  @catalog_kind, @status, now(), now()
)
ON CONFLICT (tenant_id, store_id, outlet_id, product_id) DO UPDATE
SET display_name = EXCLUDED.display_name,
    brand = EXCLUDED.brand,
    pack_size = EXCLUDED.pack_size,
    unit_of_measure = EXCLUDED.unit_of_measure,
    barcode = EXCLUDED.barcode,
    local_sku = EXCLUDED.local_sku,
    image_upload_id = EXCLUDED.image_upload_id,
    catalog_kind = EXCLUDED.catalog_kind,
    status = EXCLUDED.status,
    updated_at = now()
RETURNING tenant_id, store_id, outlet_id, product_id, display_name, brand,
  pack_size, unit_of_measure, barcode, local_sku, image_upload_id,
  catalog_kind, status, created_at, updated_at;

-- name: UpsertCatalogListing :one
INSERT INTO listing (
  tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
  mrp_paise, selling_price_paise, is_orderable, primary_image_state, status,
  source_import_run_id, version, created_at, updated_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @listing_id, @product_id, @category_id,
  @mrp_paise, @selling_price_paise, @is_orderable, @primary_image_state, @status,
  @source_import_run_id, 1, now(), now()
)
ON CONFLICT (tenant_id, store_id, outlet_id, listing_id) DO UPDATE
SET product_id = EXCLUDED.product_id,
    category_id = EXCLUDED.category_id,
    mrp_paise = EXCLUDED.mrp_paise,
    selling_price_paise = EXCLUDED.selling_price_paise,
    is_orderable = EXCLUDED.is_orderable,
    primary_image_state = EXCLUDED.primary_image_state,
    status = EXCLUDED.status,
    source_import_run_id = EXCLUDED.source_import_run_id,
    version = CASE
      WHEN listing.product_id IS DISTINCT FROM EXCLUDED.product_id
        OR listing.category_id IS DISTINCT FROM EXCLUDED.category_id
        OR listing.mrp_paise IS DISTINCT FROM EXCLUDED.mrp_paise
        OR listing.selling_price_paise IS DISTINCT FROM EXCLUDED.selling_price_paise
        OR listing.is_orderable IS DISTINCT FROM EXCLUDED.is_orderable
        OR listing.primary_image_state IS DISTINCT FROM EXCLUDED.primary_image_state
        OR listing.status IS DISTINCT FROM EXCLUDED.status
        OR @force_visible_version_bump::boolean
      THEN listing.version + 1
      ELSE listing.version
    END,
    updated_at = now()
WHERE listing.version = @expected_version::bigint
RETURNING tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
  mrp_paise, selling_price_paise, is_orderable, primary_image_state, status,
  source_import_run_id, version, created_at, updated_at;

-- name: UpdateCatalogSiblingListingsForProductCompatibility :many
WITH expected AS (
  SELECT ids.listing_id, versions.expected_version
  FROM unnest(@listing_ids::uuid[]) WITH ORDINALITY
    AS ids(listing_id, ordinal)
  JOIN unnest(@expected_versions::bigint[]) WITH ORDINALITY
    AS versions(expected_version, ordinal)
    USING (ordinal)
),
eligible AS (
  SELECT listing.listing_id
  FROM listing
  JOIN expected
    ON expected.listing_id = listing.listing_id
    AND expected.expected_version = listing.version
  WHERE listing.tenant_id = @tenant_id
    AND listing.store_id = @store_id
    AND listing.outlet_id = @outlet_id
    AND listing.product_id = @product_id
),
updated AS (
  UPDATE listing
  SET version = listing.version + 1,
      updated_at = now()
  WHERE listing.tenant_id = @tenant_id
    AND listing.store_id = @store_id
    AND listing.outlet_id = @outlet_id
    AND listing.product_id = @product_id
    AND listing.listing_id IN (SELECT listing_id FROM eligible)
    AND cardinality(@listing_ids::uuid[]) = cardinality(@expected_versions::bigint[])
    AND cardinality(@listing_ids::uuid[]) = (SELECT count(*) FROM eligible)
  RETURNING tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
    mrp_paise, selling_price_paise, is_orderable, primary_image_state, status,
    source_import_run_id, version, created_at, updated_at
)
SELECT tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
  mrp_paise, selling_price_paise, is_orderable, primary_image_state, status,
  source_import_run_id, version, created_at, updated_at
FROM updated
ORDER BY listing_id::text;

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

-- name: ReplaceCatalogBootstrapStockSnapshot :one
UPDATE stock_snapshot
SET quantity_available = @quantity_available,
    stock_state = @stock_state,
    source_import_run_id = @new_source_import_run_id::uuid,
    freshness_at = @new_freshness_at
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND stock_snapshot_id = @stock_snapshot_id::uuid
  AND listing_id = @listing_id::uuid
  AND quantity_available = '0.000'
  AND stock_state = 'unknown'
  AND source_import_run_id = @bootstrap_source_import_run_id::uuid
  AND freshness_at = @bootstrap_freshness_at
  AND version = 1
RETURNING tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
  quantity_available, stock_state, source_import_run_id, freshness_at,
  version, created_at, updated_at;

-- name: ReadCatalogStockProjection :one
SELECT tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
  quantity_available, stock_state, source_import_run_id, freshness_at,
  version, created_at, updated_at
FROM stock_snapshot
WHERE tenant_id = @tenant_id::uuid
  AND store_id = @store_id::uuid
  AND outlet_id = @outlet_id::uuid
  AND listing_id = @listing_id::uuid;

-- name: ReadCheckoutListingSnapshot :one
SELECT
  l.tenant_id, l.store_id, l.outlet_id, l.listing_id, l.product_id,
  p.display_name AS product_display_name, p.brand, p.pack_size,
  p.unit_of_measure, p.barcode, p.local_sku, p.image_upload_id, p.catalog_kind,
  l.category_id, c.display_name AS category_display_name,
  c.sort_order AS category_sort_order,
  l.mrp_paise, l.selling_price_paise, l.is_orderable, l.primary_image_state,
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
  AND l.primary_image_state = 'ready'
  AND p.image_upload_id IS NOT NULL
  AND (@expected_listing_version::bigint = 0 OR l.version = @expected_listing_version);

-- name: UpdateListingVisibility :one
UPDATE listing
SET status = @status,
    is_orderable = @is_orderable,
    version = version + 1,
    updated_at = @updated_at
WHERE listing.tenant_id = @tenant_id
  AND listing.store_id = @store_id
  AND listing.outlet_id = @outlet_id
  AND listing.listing_id = @listing_id
  AND listing.version = @current_version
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
      AND primary_image_state = 'ready'
      AND EXISTS (
        SELECT 1
        FROM product p
        WHERE p.tenant_id = listing.tenant_id
          AND p.store_id = listing.store_id
          AND p.outlet_id = listing.outlet_id
          AND p.product_id = listing.product_id
          AND p.status = 'published'
          AND p.image_upload_id IS NOT NULL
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
  mrp_paise, selling_price_paise, is_orderable, primary_image_state, status,
  source_import_run_id, version, created_at, updated_at;

-- name: InsertCatalogPublishLedger :one
INSERT INTO catalog_publish_ledger (
  tenant_id, store_id, outlet_id, publish_ledger_id, source_import_run_id,
  actor_id, approved_by_actor_id, approved_at, classification,
  before_hash, after_hash, approved_row_count, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, listing_fanout_updated_count,
  stock_created_count, stock_updated_count, idempotency_key_hash,
  apply_ledger_id, identity_binding_set_hash, catalog_publish_input_hash, created_at
)
VALUES (
  @tenant_id, @store_id, @outlet_id, @publish_ledger_id, @source_import_run_id,
  @actor_id, @approved_by_actor_id, @approved_at, @classification,
  @before_hash, @after_hash, @approved_row_count, @category_row_count,
  @product_row_count, @listing_row_count, @stock_row_count, @category_created_count,
  @category_updated_count, @product_created_count, @product_updated_count,
  @listing_created_count, @listing_updated_count, @listing_fanout_updated_count,
  @stock_created_count, @stock_updated_count, @idempotency_key_hash,
  sqlc.narg('apply_ledger_id')::uuid, sqlc.narg('identity_binding_set_hash')::text,
  sqlc.narg('catalog_publish_input_hash')::text, now()
)
RETURNING tenant_id, store_id, outlet_id, publish_ledger_id,
  source_import_run_id, actor_id, approved_by_actor_id, approved_at,
  classification, before_hash, after_hash, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, stock_created_count,
  stock_updated_count, idempotency_key_hash, created_at, approved_row_count,
  listing_fanout_updated_count, apply_ledger_id, identity_binding_set_hash,
  catalog_publish_input_hash;

-- name: GetCatalogPublishLedgersBySourceImportRun :many
SELECT tenant_id, store_id, outlet_id, publish_ledger_id,
  source_import_run_id, actor_id, approved_by_actor_id, approved_at,
  classification, before_hash, after_hash, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, stock_created_count,
  stock_updated_count, idempotency_key_hash, created_at, approved_row_count,
  listing_fanout_updated_count, apply_ledger_id, identity_binding_set_hash,
  catalog_publish_input_hash
FROM catalog_publish_ledger
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND source_import_run_id = @source_import_run_id
ORDER BY created_at DESC, publish_ledger_id;

-- name: GetCatalogPublishLedgerForRecovery :one
SELECT tenant_id, store_id, outlet_id, publish_ledger_id,
  source_import_run_id, actor_id, approved_by_actor_id, approved_at,
  classification, before_hash, after_hash, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, stock_created_count,
  stock_updated_count, idempotency_key_hash, created_at, approved_row_count,
  listing_fanout_updated_count, apply_ledger_id, identity_binding_set_hash,
  catalog_publish_input_hash
FROM catalog_publish_ledger
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND publish_ledger_id = @publish_ledger_id
FOR UPDATE;

-- name: ListCatalogPublishLedgersForRecovery :many
SELECT tenant_id, store_id, outlet_id, publish_ledger_id,
  source_import_run_id, actor_id, approved_by_actor_id, approved_at,
  classification, before_hash, after_hash, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, stock_created_count,
  stock_updated_count, idempotency_key_hash, created_at, approved_row_count,
  listing_fanout_updated_count, apply_ledger_id, identity_binding_set_hash,
  catalog_publish_input_hash
FROM catalog_publish_ledger
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND classification = 'repair_required'
  AND (
    sqlc.narg('after_created_at')::timestamptz IS NULL
    OR (created_at, publish_ledger_id::text) > (
      sqlc.narg('after_created_at')::timestamptz,
      @after_publish_ledger_id::text
    )
  )
ORDER BY created_at, publish_ledger_id::text
LIMIT @limit_count;

-- name: ReclassifyCatalogPublishLedgerRepairRequired :one
UPDATE catalog_publish_ledger
SET classification = 'repair_required'
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND publish_ledger_id = @publish_ledger_id
  AND source_import_run_id = @source_import_run_id
  AND idempotency_key_hash = @idempotency_key_hash
  AND before_hash = @before_hash
  AND after_hash = @after_hash
  AND approved_row_count = @approved_row_count
  AND listing_fanout_updated_count = @listing_fanout_updated_count
  AND classification = 'applied'
RETURNING tenant_id, store_id, outlet_id, publish_ledger_id,
  source_import_run_id, actor_id, approved_by_actor_id, approved_at,
  classification, before_hash, after_hash, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, stock_created_count,
  stock_updated_count, idempotency_key_hash, created_at, approved_row_count,
  listing_fanout_updated_count, apply_ledger_id, identity_binding_set_hash,
  catalog_publish_input_hash;

-- name: RecoverCatalogPublishLedgerApplied :one
UPDATE catalog_publish_ledger
SET classification = 'applied'
WHERE tenant_id = @tenant_id
  AND store_id = @store_id
  AND outlet_id = @outlet_id
  AND publish_ledger_id = @publish_ledger_id
  AND source_import_run_id = @source_import_run_id
  AND idempotency_key_hash = @idempotency_key_hash
  AND before_hash = @before_hash
  AND after_hash = @after_hash
  AND approved_row_count = @approved_row_count
  AND listing_fanout_updated_count = @listing_fanout_updated_count
  AND classification = 'repair_required'
RETURNING tenant_id, store_id, outlet_id, publish_ledger_id,
  source_import_run_id, actor_id, approved_by_actor_id, approved_at,
  classification, before_hash, after_hash, category_row_count,
  product_row_count, listing_row_count, stock_row_count, category_created_count,
  category_updated_count, product_created_count, product_updated_count,
  listing_created_count, listing_updated_count, stock_created_count,
  stock_updated_count, idempotency_key_hash, created_at, approved_row_count,
  listing_fanout_updated_count, apply_ledger_id, identity_binding_set_hash,
  catalog_publish_input_hash;
