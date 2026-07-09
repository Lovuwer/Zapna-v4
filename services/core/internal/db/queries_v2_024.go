package db

import (
	"context"
	"database/sql"
	"time"
)

type CatalogCategory struct {
	TenantID         string
	StoreID          string
	OutletID         string
	CategoryID       string
	ParentCategoryID sql.NullString
	DisplayName      string
	SortOrder        int32
	Status           string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type UpsertCatalogCategoryParams struct {
	TenantID         string
	StoreID          string
	OutletID         string
	CategoryID       string
	ParentCategoryID sql.NullString
	DisplayName      string
	SortOrder        int32
	Status           string
}

type ListPublishedCategoriesParams struct {
	TenantID         string
	StoreID          string
	OutletID         string
	AfterSortOrder   sql.NullInt32
	AfterDisplayName string
	AfterCategoryID  string
	LimitCount       int32
}

type CatalogProduct struct {
	TenantID      string
	StoreID       string
	OutletID      string
	ProductID     string
	DisplayName   string
	Brand         sql.NullString
	PackSize      string
	UnitOfMeasure string
	Barcode       sql.NullString
	LocalSKU      sql.NullString
	ImageUploadID sql.NullString
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type UpsertCatalogProductParams struct {
	TenantID      string
	StoreID       string
	OutletID      string
	ProductID     string
	DisplayName   string
	Brand         sql.NullString
	PackSize      string
	UnitOfMeasure string
	Barcode       sql.NullString
	LocalSKU      sql.NullString
	ImageUploadID sql.NullString
	Status        string
}

type CatalogListing struct {
	TenantID          string
	StoreID           string
	OutletID          string
	ListingID         string
	ProductID         string
	CategoryID        string
	MRPpaise          sql.NullInt32
	SellingPricePaise sql.NullInt32
	IsOrderable       bool
	Status            string
	SourceImportRunID string
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type UpsertCatalogListingParams struct {
	TenantID          string
	StoreID           string
	OutletID          string
	ListingID         string
	ProductID         string
	CategoryID        string
	MRPpaise          sql.NullInt32
	SellingPricePaise sql.NullInt32
	IsOrderable       bool
	Status            string
	SourceImportRunID string
	Version           int64
}

type UpdateListingVisibilityParams struct {
	TenantID       string
	StoreID        string
	OutletID       string
	ListingID      string
	CurrentVersion int64
	Status         string
	IsOrderable    bool
	UpdatedAt      time.Time
}

type StockSnapshot struct {
	TenantID          string
	StoreID           string
	OutletID          string
	StockSnapshotID   string
	ListingID         string
	QuantityAvailable string
	StockState        string
	SourceImportRunID string
	FreshnessAt       time.Time
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type UpsertStockSnapshotParams struct {
	TenantID          string
	StoreID           string
	OutletID          string
	StockSnapshotID   string
	ListingID         string
	QuantityAvailable string
	StockState        string
	SourceImportRunID string
	FreshnessAt       time.Time
	Version           int64
}

type PublishedCatalogListing struct {
	TenantID                 string
	StoreID                  string
	OutletID                 string
	ListingID                string
	ProductID                string
	ProductDisplayName       string
	Brand                    sql.NullString
	PackSize                 string
	UnitOfMeasure            string
	Barcode                  sql.NullString
	LocalSKU                 sql.NullString
	ImageUploadID            sql.NullString
	CategoryID               string
	CategoryDisplayName      string
	CategorySortOrder        int32
	MRPpaise                 sql.NullInt32
	SellingPricePaise        sql.NullInt32
	IsOrderable              bool
	ListingStatus            string
	ListingVersion           int64
	ListingSourceImportRunID string
	QuantityAvailable        sql.NullString
	StockState               sql.NullString
	StockVersion             sql.NullInt64
	StockSourceImportRunID   sql.NullString
	FreshnessAt              sql.NullTime
}

type CheckoutListingSnapshot = PublishedCatalogListing

type ListPublishedListingsParams struct {
	TenantID                string
	StoreID                 string
	OutletID                string
	CategoryID              string
	SearchText              string
	LimitCount              int32
	AfterCategorySortOrder  sql.NullInt32
	AfterProductDisplayName string
	AfterListingID          string
}

type GetPublishedListingDetailParams struct {
	TenantID  string
	StoreID   string
	OutletID  string
	ListingID string
}

type ReadCheckoutListingSnapshotParams struct {
	TenantID               string
	StoreID                string
	OutletID               string
	ListingID              string
	ExpectedListingVersion int64
}

type CatalogPublishLedger struct {
	TenantID             string
	StoreID              string
	OutletID             string
	PublishLedgerID      string
	SourceImportRunID    string
	ActorID              string
	ApprovedByActorID    string
	ApprovedAt           time.Time
	Classification       string
	BeforeHash           string
	AfterHash            string
	CategoryRowCount     int32
	ProductRowCount      int32
	ListingRowCount      int32
	StockRowCount        int32
	CategoryCreatedCount int32
	CategoryUpdatedCount int32
	ProductCreatedCount  int32
	ProductUpdatedCount  int32
	ListingCreatedCount  int32
	ListingUpdatedCount  int32
	StockCreatedCount    int32
	StockUpdatedCount    int32
	IdempotencyKeyHash   string
	CreatedAt            time.Time
}

type InsertCatalogPublishLedgerParams struct {
	TenantID             string
	StoreID              string
	OutletID             string
	PublishLedgerID      string
	SourceImportRunID    string
	ActorID              string
	ApprovedByActorID    string
	ApprovedAt           time.Time
	Classification       string
	BeforeHash           string
	AfterHash            string
	CategoryRowCount     int32
	ProductRowCount      int32
	ListingRowCount      int32
	StockRowCount        int32
	CategoryCreatedCount int32
	CategoryUpdatedCount int32
	ProductCreatedCount  int32
	ProductUpdatedCount  int32
	ListingCreatedCount  int32
	ListingUpdatedCount  int32
	StockCreatedCount    int32
	StockUpdatedCount    int32
	IdempotencyKeyHash   string
}

type GetCatalogPublishLedgersBySourceImportRunParams struct {
	TenantID          string
	StoreID           string
	OutletID          string
	SourceImportRunID string
}

func (q *Queries) ListPublishedCategories(ctx context.Context, arg ListPublishedCategoriesParams) ([]CatalogCategory, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT tenant_id::text, store_id::text, outlet_id::text, category_id::text,
		       parent_category_id::text, display_name, sort_order, status, created_at, updated_at
		FROM category
		WHERE tenant_id = $1::uuid
		  AND store_id = $2::uuid
		  AND outlet_id = $3::uuid
		  AND status = 'active'
		  AND (
		    $4::integer IS NULL
		    OR (sort_order, display_name, category_id::text) > (
		      $4::integer,
		      $5::text,
		      $6::text
		    )
		  )
		ORDER BY sort_order, display_name, category_id::text
		LIMIT $7
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.AfterSortOrder, arg.AfterDisplayName, arg.AfterCategoryID, arg.LimitCount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []CatalogCategory{}
	for rows.Next() {
		row, err := scanCatalogCategory(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (q *Queries) UpsertCatalogCategory(ctx context.Context, arg UpsertCatalogCategoryParams) (CatalogCategory, error) {
	return scanCatalogCategory(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO category (
		  tenant_id, store_id, outlet_id, category_id, parent_category_id,
		  display_name, sort_order, status, created_at, updated_at
		)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6, $7, $8, now(), now())
		ON CONFLICT (tenant_id, store_id, outlet_id, category_id) DO UPDATE
		SET parent_category_id = EXCLUDED.parent_category_id,
		    display_name = EXCLUDED.display_name,
		    sort_order = EXCLUDED.sort_order,
		    status = EXCLUDED.status,
		    updated_at = now()
		RETURNING tenant_id::text, store_id::text, outlet_id::text, category_id::text,
		          parent_category_id::text, display_name, sort_order, status, created_at, updated_at
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.CategoryID, nullStringArg(arg.ParentCategoryID),
		arg.DisplayName, arg.SortOrder, arg.Status))
}

func (q *Queries) UpsertCatalogProduct(ctx context.Context, arg UpsertCatalogProductParams) (CatalogProduct, error) {
	return scanCatalogProduct(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO product (
		  tenant_id, store_id, outlet_id, product_id, display_name, brand,
		  pack_size, unit_of_measure, barcode, local_sku, image_upload_id,
		  status, created_at, updated_at
		)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, $6, $7, $8, $9, $10, $11::uuid, $12, now(), now())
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
		RETURNING tenant_id::text, store_id::text, outlet_id::text, product_id::text,
		          display_name, brand, pack_size, unit_of_measure, barcode, local_sku,
		          image_upload_id::text, status, created_at, updated_at
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.ProductID, arg.DisplayName,
		nullStringArg(arg.Brand), arg.PackSize, arg.UnitOfMeasure, nullStringArg(arg.Barcode),
		nullStringArg(arg.LocalSKU), nullStringArg(arg.ImageUploadID), arg.Status))
}

func (q *Queries) UpsertCatalogListing(ctx context.Context, arg UpsertCatalogListingParams) (CatalogListing, error) {
	return scanCatalogListing(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO listing (
		  tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
		  mrp_paise, selling_price_paise, is_orderable, status,
		  source_import_run_id, version, created_at, updated_at
		)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6::uuid, $7, $8, $9, $10, $11::uuid, 1, now(), now())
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
		RETURNING tenant_id::text, store_id::text, outlet_id::text, listing_id::text,
		          product_id::text, category_id::text, mrp_paise, selling_price_paise,
		          is_orderable, status, source_import_run_id::text, version, created_at, updated_at
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.ListingID, arg.ProductID,
		arg.CategoryID, nullInt32Arg(arg.MRPpaise), nullInt32Arg(arg.SellingPricePaise),
		arg.IsOrderable, arg.Status, arg.SourceImportRunID))
}

func (q *Queries) UpsertStockSnapshot(ctx context.Context, arg UpsertStockSnapshotParams) (StockSnapshot, error) {
	return scanStockSnapshot(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO stock_snapshot (
		  tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
		  quantity_available, stock_state, source_import_run_id, freshness_at,
		  version, created_at, updated_at
		)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6, $7, $8::uuid, $9, 1, now(), now())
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
		RETURNING tenant_id::text, store_id::text, outlet_id::text, stock_snapshot_id::text,
		          listing_id::text, quantity_available, stock_state, source_import_run_id::text,
		          freshness_at, version, created_at, updated_at
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.StockSnapshotID, arg.ListingID,
		arg.QuantityAvailable, arg.StockState, arg.SourceImportRunID,
		arg.FreshnessAt))
}

func (q *Queries) ListPublishedListings(ctx context.Context, arg ListPublishedListingsParams) ([]PublishedCatalogListing, error) {
	rows, err := queryer(q.db).Query(ctx, publishedCatalogListingSelectSQL()+`
		WHERE l.tenant_id = $1::uuid
		  AND l.store_id = $2::uuid
		  AND l.outlet_id = $3::uuid
		  AND l.status = 'published'
		  AND p.status = 'published'
		  AND c.status = 'active'
		  AND ($4::text = '' OR l.category_id = $4::uuid)
		  AND (
		    $5::text = ''
		    OR p.display_name ILIKE '%' || $5 || '%'
		    OR COALESCE(p.brand, '') ILIKE '%' || $5 || '%'
		    OR COALESCE(p.barcode, '') = $5
		    OR COALESCE(p.local_sku, '') = $5
		  )
		  AND (
		    $7::integer IS NULL
		    OR (c.sort_order, p.display_name, l.listing_id::text) > ($7::integer, $8::text, $9::text)
		  )
		ORDER BY c.sort_order, p.display_name, l.listing_id::text
		LIMIT $6
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.CategoryID, arg.SearchText, arg.LimitCount,
		nullInt32Arg(arg.AfterCategorySortOrder), arg.AfterProductDisplayName, arg.AfterListingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []PublishedCatalogListing{}
	for rows.Next() {
		row, err := scanPublishedCatalogListing(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (q *Queries) GetPublishedListingDetail(ctx context.Context, arg GetPublishedListingDetailParams) (PublishedCatalogListing, error) {
	return scanPublishedCatalogListing(queryRower(q.db).QueryRow(ctx, publishedCatalogListingSelectSQL()+`
		WHERE l.tenant_id = $1::uuid
		  AND l.store_id = $2::uuid
		  AND l.outlet_id = $3::uuid
		  AND l.listing_id = $4::uuid
		  AND l.status = 'published'
		  AND p.status = 'published'
		  AND c.status = 'active'
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.ListingID))
}

func (q *Queries) ReadCheckoutListingSnapshot(ctx context.Context, arg ReadCheckoutListingSnapshotParams) (CheckoutListingSnapshot, error) {
	return scanPublishedCatalogListing(queryRower(q.db).QueryRow(ctx, checkoutListingSnapshotSelectSQL()+`
		WHERE l.tenant_id = $1::uuid
		  AND l.store_id = $2::uuid
		  AND l.outlet_id = $3::uuid
		  AND l.listing_id = $4::uuid
		  AND l.status = 'published'
		  AND p.status = 'published'
		  AND c.status = 'active'
		  AND l.is_orderable = true
		  AND ($5::bigint = 0 OR l.version = $5)
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.ListingID, arg.ExpectedListingVersion))
}

func (q *Queries) UpdateListingVisibility(ctx context.Context, arg UpdateListingVisibilityParams) (CatalogListing, error) {
	return scanCatalogListing(queryRower(q.db).QueryRow(ctx, `
		UPDATE listing
		SET status = $6,
		    is_orderable = $7,
		    version = version + 1,
		    updated_at = $8
		WHERE tenant_id = $1::uuid
		  AND store_id = $2::uuid
		  AND outlet_id = $3::uuid
		  AND listing_id = $4::uuid
		  AND version = $5
		  AND (
		    (status = 'published' AND $6 = 'hidden' AND $7 = false)
		    OR (status = 'hidden' AND $6 = 'published' AND $7 = true)
		    OR (status = 'published' AND is_orderable = true AND $6 = 'published' AND $7 = false)
		    OR (status = 'published' AND is_orderable = false AND $6 = 'published' AND $7 = true)
		  )
		  AND (
		    $6 <> 'published'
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
		RETURNING tenant_id::text, store_id::text, outlet_id::text, listing_id::text,
		          product_id::text, category_id::text, mrp_paise, selling_price_paise,
		          is_orderable, status, source_import_run_id::text, version, created_at, updated_at
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.ListingID, arg.CurrentVersion,
		arg.Status, arg.IsOrderable, arg.UpdatedAt))
}

func (q *Queries) InsertCatalogPublishLedger(ctx context.Context, arg InsertCatalogPublishLedgerParams) (CatalogPublishLedger, error) {
	return scanCatalogPublishLedger(queryRower(q.db).QueryRow(ctx, `
		INSERT INTO catalog_publish_ledger (
		  tenant_id, store_id, outlet_id, publish_ledger_id, source_import_run_id,
		  actor_id, approved_by_actor_id, approved_at, classification,
		  before_hash, after_hash, category_row_count, product_row_count,
		  listing_row_count, stock_row_count, category_created_count,
		  category_updated_count, product_created_count, product_updated_count,
		  listing_created_count, listing_updated_count, stock_created_count,
		  stock_updated_count, idempotency_key_hash, created_at
		)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, now())
		RETURNING tenant_id::text, store_id::text, outlet_id::text, publish_ledger_id::text,
		          source_import_run_id::text, actor_id, approved_by_actor_id, approved_at,
		          classification, before_hash, after_hash, category_row_count,
		          product_row_count, listing_row_count, stock_row_count, category_created_count,
		          category_updated_count, product_created_count, product_updated_count,
		          listing_created_count, listing_updated_count, stock_created_count,
		          stock_updated_count, idempotency_key_hash, created_at
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.PublishLedgerID, arg.SourceImportRunID,
		arg.ActorID, arg.ApprovedByActorID, arg.ApprovedAt, arg.Classification,
		arg.BeforeHash, arg.AfterHash, arg.CategoryRowCount, arg.ProductRowCount,
		arg.ListingRowCount, arg.StockRowCount, arg.CategoryCreatedCount, arg.CategoryUpdatedCount,
		arg.ProductCreatedCount, arg.ProductUpdatedCount, arg.ListingCreatedCount, arg.ListingUpdatedCount,
		arg.StockCreatedCount, arg.StockUpdatedCount, arg.IdempotencyKeyHash))
}

func (q *Queries) GetCatalogPublishLedgersBySourceImportRun(ctx context.Context, arg GetCatalogPublishLedgersBySourceImportRunParams) ([]CatalogPublishLedger, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT tenant_id::text, store_id::text, outlet_id::text, publish_ledger_id::text,
		       source_import_run_id::text, actor_id, approved_by_actor_id, approved_at,
		       classification, before_hash, after_hash, category_row_count,
		       product_row_count, listing_row_count, stock_row_count, category_created_count,
		       category_updated_count, product_created_count, product_updated_count,
		       listing_created_count, listing_updated_count, stock_created_count,
		       stock_updated_count, idempotency_key_hash, created_at
		FROM catalog_publish_ledger
		WHERE tenant_id = $1::uuid
		  AND store_id = $2::uuid
		  AND outlet_id = $3::uuid
		  AND source_import_run_id = $4::uuid
		ORDER BY created_at DESC, publish_ledger_id
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.SourceImportRunID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []CatalogPublishLedger{}
	for rows.Next() {
		row, err := scanCatalogPublishLedger(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func publishedCatalogListingSelectSQL() string {
	return `
		SELECT l.tenant_id::text, l.store_id::text, l.outlet_id::text,
		       l.listing_id::text, l.product_id::text, p.display_name,
		       p.brand, p.pack_size, p.unit_of_measure, p.barcode, p.local_sku,
		       p.image_upload_id::text, l.category_id::text, c.display_name, c.sort_order,
		       l.mrp_paise, l.selling_price_paise, l.is_orderable,
		       l.status, l.version, l.source_import_run_id::text,
		       s.quantity_available, s.stock_state, s.version, s.source_import_run_id::text,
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
	`
}

func checkoutListingSnapshotSelectSQL() string {
	return `
		SELECT l.tenant_id::text, l.store_id::text, l.outlet_id::text,
		       l.listing_id::text, l.product_id::text, p.display_name,
		       p.brand, p.pack_size, p.unit_of_measure, p.barcode, p.local_sku,
		       p.image_upload_id::text, l.category_id::text, c.display_name, c.sort_order,
		       l.mrp_paise, l.selling_price_paise, l.is_orderable,
		       l.status, l.version, l.source_import_run_id::text,
		       s.quantity_available, s.stock_state, s.version, s.source_import_run_id::text,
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
	`
}

func scanCatalogCategory(row scanner) (CatalogCategory, error) {
	var category CatalogCategory
	err := row.Scan(
		&category.TenantID,
		&category.StoreID,
		&category.OutletID,
		&category.CategoryID,
		&category.ParentCategoryID,
		&category.DisplayName,
		&category.SortOrder,
		&category.Status,
		&category.CreatedAt,
		&category.UpdatedAt,
	)
	return category, err
}

func scanCatalogProduct(row scanner) (CatalogProduct, error) {
	var product CatalogProduct
	err := row.Scan(
		&product.TenantID,
		&product.StoreID,
		&product.OutletID,
		&product.ProductID,
		&product.DisplayName,
		&product.Brand,
		&product.PackSize,
		&product.UnitOfMeasure,
		&product.Barcode,
		&product.LocalSKU,
		&product.ImageUploadID,
		&product.Status,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	return product, err
}

func scanCatalogListing(row scanner) (CatalogListing, error) {
	var listing CatalogListing
	err := row.Scan(
		&listing.TenantID,
		&listing.StoreID,
		&listing.OutletID,
		&listing.ListingID,
		&listing.ProductID,
		&listing.CategoryID,
		&listing.MRPpaise,
		&listing.SellingPricePaise,
		&listing.IsOrderable,
		&listing.Status,
		&listing.SourceImportRunID,
		&listing.Version,
		&listing.CreatedAt,
		&listing.UpdatedAt,
	)
	return listing, err
}

func scanStockSnapshot(row scanner) (StockSnapshot, error) {
	var stock StockSnapshot
	err := row.Scan(
		&stock.TenantID,
		&stock.StoreID,
		&stock.OutletID,
		&stock.StockSnapshotID,
		&stock.ListingID,
		&stock.QuantityAvailable,
		&stock.StockState,
		&stock.SourceImportRunID,
		&stock.FreshnessAt,
		&stock.Version,
		&stock.CreatedAt,
		&stock.UpdatedAt,
	)
	return stock, err
}

func scanPublishedCatalogListing(row scanner) (PublishedCatalogListing, error) {
	var listing PublishedCatalogListing
	err := row.Scan(
		&listing.TenantID,
		&listing.StoreID,
		&listing.OutletID,
		&listing.ListingID,
		&listing.ProductID,
		&listing.ProductDisplayName,
		&listing.Brand,
		&listing.PackSize,
		&listing.UnitOfMeasure,
		&listing.Barcode,
		&listing.LocalSKU,
		&listing.ImageUploadID,
		&listing.CategoryID,
		&listing.CategoryDisplayName,
		&listing.CategorySortOrder,
		&listing.MRPpaise,
		&listing.SellingPricePaise,
		&listing.IsOrderable,
		&listing.ListingStatus,
		&listing.ListingVersion,
		&listing.ListingSourceImportRunID,
		&listing.QuantityAvailable,
		&listing.StockState,
		&listing.StockVersion,
		&listing.StockSourceImportRunID,
		&listing.FreshnessAt,
	)
	return listing, err
}

func scanCatalogPublishLedger(row scanner) (CatalogPublishLedger, error) {
	var ledger CatalogPublishLedger
	err := row.Scan(
		&ledger.TenantID,
		&ledger.StoreID,
		&ledger.OutletID,
		&ledger.PublishLedgerID,
		&ledger.SourceImportRunID,
		&ledger.ActorID,
		&ledger.ApprovedByActorID,
		&ledger.ApprovedAt,
		&ledger.Classification,
		&ledger.BeforeHash,
		&ledger.AfterHash,
		&ledger.CategoryRowCount,
		&ledger.ProductRowCount,
		&ledger.ListingRowCount,
		&ledger.StockRowCount,
		&ledger.CategoryCreatedCount,
		&ledger.CategoryUpdatedCount,
		&ledger.ProductCreatedCount,
		&ledger.ProductUpdatedCount,
		&ledger.ListingCreatedCount,
		&ledger.ListingUpdatedCount,
		&ledger.StockCreatedCount,
		&ledger.StockUpdatedCount,
		&ledger.IdempotencyKeyHash,
		&ledger.CreatedAt,
	)
	return ledger, err
}
