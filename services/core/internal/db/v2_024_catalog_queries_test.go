package db

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"
)

type v2024CatalogQuerySurface interface {
	ListPublishedCategories(context.Context, ListPublishedCategoriesParams) ([]CatalogCategory, error)
	ListPublishedListings(context.Context, ListPublishedListingsParams) ([]PublishedCatalogListing, error)
	GetPublishedListingDetail(context.Context, GetPublishedListingDetailParams) (PublishedCatalogListing, error)
	UpsertCatalogCategory(context.Context, UpsertCatalogCategoryParams) (CatalogCategory, error)
	UpsertCatalogProduct(context.Context, UpsertCatalogProductParams) (CatalogProduct, error)
	UpsertCatalogListing(context.Context, UpsertCatalogListingParams) (CatalogListing, error)
	UpsertStockSnapshot(context.Context, UpsertStockSnapshotParams) (StockSnapshot, error)
	ReadCheckoutListingSnapshot(context.Context, ReadCheckoutListingSnapshotParams) (CheckoutListingSnapshot, error)
	UpdateListingVisibility(context.Context, UpdateListingVisibilityParams) (CatalogListing, error)
	LockCatalogPublishScope(context.Context, LockCatalogPublishScopeParams) (string, error)
	ReadCatalogPublishStateItems(context.Context, LockCatalogPublishScopeParams) ([]CatalogPublishStateItem, error)
	CatalogCategoryExists(context.Context, CatalogPublishEntityExistsParams) (bool, error)
	CatalogProductExists(context.Context, CatalogPublishEntityExistsParams) (bool, error)
	CatalogListingExists(context.Context, CatalogPublishEntityExistsParams) (bool, error)
	CatalogStockSnapshotExists(context.Context, CatalogPublishEntityExistsParams) (bool, error)
	ReadCatalogListingPublicationState(context.Context, CatalogListingLookupParams) (CatalogListingPublicationState, error)
	ReadCatalogCheckoutClassificationState(context.Context, CatalogListingLookupParams) (CatalogCheckoutClassificationState, error)
	ReadCatalogListingVisibilityState(context.Context, CatalogListingLookupParams) (CatalogListingVisibilityState, error)
	CountTenantCatalogListingByID(context.Context, CountTenantCatalogListingByIDParams) (int64, error)
	LockCatalogProducts(context.Context, LockCatalogProductsParams) ([]CatalogProduct, error)
	ListCatalogProductSiblingListingIDs(context.Context, ListCatalogProductSiblingListingIDsParams) ([]CatalogProductSiblingListingID, error)
	LockCatalogListings(context.Context, LockCatalogListingsParams) ([]CatalogListing, error)
	UpdateCatalogSiblingListingsForProductCompatibility(context.Context, UpdateCatalogSiblingListingsForProductCompatibilityParams) ([]CatalogListing, error)
	InsertCatalogPublishLedger(context.Context, InsertCatalogPublishLedgerParams) (CatalogPublishLedger, error)
	GetCatalogPublishLedgersBySourceImportRun(context.Context, GetCatalogPublishLedgersBySourceImportRunParams) ([]CatalogPublishLedger, error)
	GetCatalogPublishLedgerForRecovery(context.Context, GetCatalogPublishLedgerForRecoveryParams) (CatalogPublishLedger, error)
	ListCatalogPublishLedgersForRecovery(context.Context, ListCatalogPublishLedgersForRecoveryParams) ([]CatalogPublishLedger, error)
	ReclassifyCatalogPublishLedgerRepairRequired(context.Context, ReclassifyCatalogPublishLedgerRepairRequiredParams) (CatalogPublishLedger, error)
	RecoverCatalogPublishLedgerApplied(context.Context, RecoverCatalogPublishLedgerAppliedParams) (CatalogPublishLedger, error)
}

var _ v2024CatalogQuerySurface = (*V2024Queries)(nil)

func TestV2024CatalogSQLCConfigSolelyOwnsQueries(t *testing.T) {
	content, err := os.ReadFile("../../sqlc.v2_024.yaml")
	if err != nil {
		t.Fatalf("read sqlc config: %v", err)
	}
	if !strings.Contains(string(content), "internal/db/queries/v2_024_catalog.sql") {
		t.Fatalf("services/core/sqlc.v2_024.yaml must include internal/db/queries/v2_024_catalog.sql")
	}
}

func TestNewV2024QueriesRejectsNilTransaction(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewV2024Queries(nil) must fail fast")
		}
	}()
	NewV2024Queries(nil)
}

func TestV2024CatalogSQLCSourceMatchesPublishedReadContract(t *testing.T) {
	content, err := os.ReadFile("queries/v2_024_catalog.sql")
	if err != nil {
		t.Fatalf("read v2_024_catalog.sql: %v", err)
	}
	sql := string(content)
	for _, required := range []string{
		"c.sort_order AS category_sort_order",
		"l.source_import_run_id AS listing_source_import_run_id",
		"s.source_import_run_id AS stock_source_import_run_id",
		"sqlc.narg('after_sort_order')",
		"(sort_order, display_name, category_id::text)",
		"@after_display_name::text",
		"@after_category_id::text",
		"ORDER BY sort_order, display_name, category_id::text",
		"LIMIT @limit_count",
		"sqlc.narg('after_category_sort_order')",
		"(c.sort_order, p.display_name, l.listing_id::text)",
		"@after_product_display_name::text",
		"@after_listing_id::text",
		"ORDER BY c.sort_order, p.display_name, l.listing_id::text",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("v2_024_catalog.sql missing published-read contract fragment %q", required)
		}
	}
}

func TestCatalogIdentityLockQueriesHaveFullScopeAndStableOrder(t *testing.T) {
	content, err := os.ReadFile("queries/v2_024_catalog.sql")
	if err != nil {
		t.Fatalf("read identity query source: %v", err)
	}
	sqlText := string(content)
	queryBlock := func(name string) string {
		start := strings.Index(sqlText, "-- name: "+name)
		if start < 0 {
			return ""
		}
		block := sqlText[start:]
		if end := strings.Index(block[len("-- name: "):], "\n-- name:"); end >= 0 {
			block = block[:len("-- name: ")+end]
		}
		return block
	}
	lockText := strings.Join([]string{
		queryBlock("LockCatalogCategories :many"),
		queryBlock("LockCatalogProducts :many"),
		queryBlock("LockCatalogListings :many"),
		queryBlock("LockCatalogStockSnapshots :many"),
	}, "\n")
	for _, fragment := range []string{
		"-- name: LockCatalogCategories :many",
		"-- name: LockCatalogProducts :many",
		"-- name: LockCatalogListings :many",
		"-- name: LockCatalogStockSnapshots :many",
		"tenant_id = @tenant_id",
		"AND store_id = @store_id",
		"AND outlet_id = @outlet_id",
		"ORDER BY category_id::text",
		"ORDER BY product_id::text",
		"ORDER BY listing_id::text",
		"ORDER BY listing_id::text, stock_snapshot_id::text",
		"FOR UPDATE",
	} {
		if !strings.Contains(lockText, fragment) {
			t.Fatalf("identity query source missing %q", fragment)
		}
	}
	for _, forbidden := range []string{"barcode =", "local_sku =", "display_name =", "ILIKE"} {
		if strings.Contains(lockText, forbidden) {
			t.Fatalf("identity lock query contains forbidden inference predicate %q", forbidden)
		}
	}
}

func TestCatalogIdentityReceiptMigrationUsesExplicitNullBranchesAndImmutableHash(t *testing.T) {
	content, err := os.ReadFile("../../migrations/202608010024_v2_024_catalog_publish_identity_receipt.sql")
	if err != nil {
		t.Fatalf("read receipt migration: %v", err)
	}
	sqlText := string(content)
	for _, fragment := range []string{
		"identity_binding_set_hash",
		"catalog_publish_ledger_identity_binding_set_hash_shape_check",
		"identity_binding_set_hash IS NULL",
		"identity_binding_set_hash IS NOT NULL",
		"catalog_publish_ledger_require_identity_binding_hash",
		"catalog_publish_ledger_forbid_identity_binding_hash_change",
		"BEFORE INSERT",
		"BEFORE UPDATE OF identity_binding_set_hash",
	} {
		if !strings.Contains(sqlText, fragment) {
			t.Fatalf("receipt migration missing %q", fragment)
		}
	}
}

func TestV2024IdentityLockAdapterSurface(t *testing.T) {
	var _ interface {
		LockCatalogCategories(context.Context, LockCatalogCategoriesParams) ([]CatalogCategory, error)
		LockCatalogProducts(context.Context, LockCatalogProductsParams) ([]CatalogProduct, error)
		LockCatalogListings(context.Context, LockCatalogListingsParams) ([]CatalogListing, error)
		LockCatalogStockSnapshots(context.Context, LockCatalogStockSnapshotsParams) ([]StockSnapshot, error)
	} = (*V2024Queries)(nil)
}

func TestV2024IdentityTenantReadUsesGeneratedQuery(t *testing.T) {
	content, err := os.ReadFile("queries/v2_024_catalog.sql")
	if err != nil {
		t.Fatalf("read identity query source: %v", err)
	}
	sqlText := string(content)
	if !strings.Contains(sqlText, "-- name: ReadCurrentTransactionTenantID :one") || !strings.Contains(sqlText, "COALESCE(current_setting('app.tenant_id', true), '')") {
		t.Fatal("transaction tenant identity must be a named generated query")
	}
}

func TestV2024CatalogVisibleVersionsIgnoreLineageOnlyChanges(t *testing.T) {
	content, err := os.ReadFile("queries/v2_024_catalog.sql")
	if err != nil {
		t.Fatalf("read v2_024_catalog.sql: %v", err)
	}
	sql := string(content)
	for _, forbidden := range []string{
		"OR listing.source_import_run_id IS DISTINCT FROM EXCLUDED.source_import_run_id",
		"OR stock_snapshot.source_import_run_id IS DISTINCT FROM EXCLUDED.source_import_run_id",
	} {
		if strings.Contains(sql, forbidden) {
			t.Fatalf("visible version CASE must not advance on lineage-only changes; found %q", forbidden)
		}
	}
}

var _ = UpsertCatalogCategoryParams{
	TenantID:         "22222222-2222-4222-8222-222222222222",
	StoreID:          "22222222-2222-4222-8222-222222222222",
	OutletID:         "33333333-3333-4333-8333-333333333333",
	CategoryID:       "44444444-4444-4444-8444-444444444444",
	ParentCategoryID: sql.NullString{},
	DisplayName:      "Staples",
	SortOrder:        10,
	Status:           "active",
}

var _ = UpsertCatalogProductParams{
	TenantID:      "22222222-2222-4222-8222-222222222222",
	StoreID:       "22222222-2222-4222-8222-222222222222",
	OutletID:      "33333333-3333-4333-8333-333333333333",
	ProductID:     "55555555-5555-4555-8555-555555555555",
	DisplayName:   "Test Rice 1 kg",
	Brand:         sql.NullString{String: "Zapna Test", Valid: true},
	PackSize:      "1 kg",
	UnitOfMeasure: "kg",
	Barcode:       sql.NullString{String: "8900000000000", Valid: true},
	LocalSKU:      sql.NullString{String: "SKU-001", Valid: true},
	ImageUploadID: sql.NullString{},
	CatalogKind:   "packaged",
	Status:        "published",
}

var _ = UpsertCatalogListingParams{
	TenantID:          "22222222-2222-4222-8222-222222222222",
	StoreID:           "22222222-2222-4222-8222-222222222222",
	OutletID:          "33333333-3333-4333-8333-333333333333",
	ListingID:         "66666666-6666-4666-8666-666666666666",
	ProductID:         "55555555-5555-4555-8555-555555555555",
	CategoryID:        "44444444-4444-4444-8444-444444444444",
	MRPpaise:          sql.NullInt32{Int32: 12000, Valid: true},
	SellingPricePaise: sql.NullInt32{Int32: 9900, Valid: true},
	IsOrderable:       true,
	PrimaryImageState: "ready",
	Status:            "published",
	SourceImportRunID: "77777777-7777-4777-8777-777777777777",
	Version:           1,
}

var _ = UpsertStockSnapshotParams{
	TenantID:          "22222222-2222-4222-8222-222222222222",
	StoreID:           "22222222-2222-4222-8222-222222222222",
	OutletID:          "33333333-3333-4333-8333-333333333333",
	StockSnapshotID:   "88888888-8888-4888-8888-888888888888",
	ListingID:         "66666666-6666-4666-8666-666666666666",
	QuantityAvailable: "4.000",
	StockState:        "in_stock",
	SourceImportRunID: "77777777-7777-4777-8777-777777777777",
	FreshnessAt:       time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC),
	Version:           1,
}

var _ = UpdateListingVisibilityParams{
	TenantID:       "22222222-2222-4222-8222-222222222222",
	StoreID:        "22222222-2222-4222-8222-222222222222",
	OutletID:       "33333333-3333-4333-8333-333333333333",
	ListingID:      "66666666-6666-4666-8666-666666666666",
	CurrentVersion: 1,
	Status:         "hidden",
	IsOrderable:    false,
	UpdatedAt:      time.Date(2026, 7, 9, 12, 1, 0, 0, time.UTC),
}

var _ = InsertCatalogPublishLedgerParams{
	TenantID:                  "22222222-2222-4222-8222-222222222222",
	StoreID:                   "22222222-2222-4222-8222-222222222222",
	OutletID:                  "33333333-3333-4333-8333-333333333333",
	PublishLedgerID:           "99999999-9999-4999-8999-999999999999",
	SourceImportRunID:         "77777777-7777-4777-8777-777777777777",
	ActorID:                   "operator:aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
	ApprovedByActorID:         "owner:bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
	ApprovedAt:                time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC),
	Classification:            "applied",
	BeforeHash:                "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	AfterHash:                 "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	ApprovedRowCount:          1,
	CategoryRowCount:          1,
	ProductRowCount:           1,
	ListingRowCount:           1,
	ListingFanoutUpdatedCount: 0,
	StockRowCount:             1,
	IdempotencyKeyHash:        "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
}
