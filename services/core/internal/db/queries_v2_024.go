package db

import (
	"context"
	"database/sql"
	"reflect"
	"time"

	"github.com/zapna/core/internal/db/v2024sqlc"
)

// V2024Queries is the stable catalog persistence boundary. The generated
// package remains private to this adapter and receives the caller's transaction
// on every operation.
type V2024Queries struct {
	tx      Tx
	queries *v2024sqlc.Queries
}

func NewV2024Queries(tx Tx) *V2024Queries {
	if tx == nil || nilDynamicValue(tx) {
		panic("db: NewV2024Queries requires a transaction")
	}
	return &V2024Queries{tx: tx, queries: v2024sqlc.New()}
}

func nilDynamicValue(value any) bool {
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}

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
	CatalogKind   string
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
	CatalogKind   string
	Status        string
}

type LockCatalogProductsParams struct {
	TenantID   string
	StoreID    string
	OutletID   string
	ProductIDs []string
}

type CatalogProductSiblingListingID struct {
	ProductID string
	ListingID string
}

type ListCatalogProductSiblingListingIDsParams = LockCatalogProductsParams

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
	PrimaryImageState string
	Status            string
	SourceImportRunID string
	Version           int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type UpsertCatalogListingParams struct {
	TenantID                string
	StoreID                 string
	OutletID                string
	ListingID               string
	ProductID               string
	CategoryID              string
	MRPpaise                sql.NullInt32
	SellingPricePaise       sql.NullInt32
	IsOrderable             bool
	PrimaryImageState       string
	Status                  string
	SourceImportRunID       string
	Version                 int64
	ForceVisibleVersionBump bool
}

type LockCatalogListingsParams struct {
	TenantID   string
	StoreID    string
	OutletID   string
	ListingIDs []string
}

type UpdateCatalogSiblingListingsForProductCompatibilityParams struct {
	ListingIDs       []string
	ExpectedVersions []int64
	TenantID         string
	StoreID          string
	OutletID         string
	ProductID        string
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

type LockCatalogPublishScopeParams struct {
	TenantID string
	StoreID  string
	OutletID string
}

type LockCatalogCategoriesParams struct {
	TenantID    string
	StoreID     string
	OutletID    string
	CategoryIDs []string
}

type LockCatalogStockSnapshotsParams struct {
	TenantID         string
	StoreID          string
	OutletID         string
	StockSnapshotIDs []string
}

type CatalogPublishStateItem struct {
	Kind    string
	ID      string
	Payload string
}

type CatalogPublishEntityExistsParams struct {
	TenantID string
	StoreID  string
	OutletID string
	EntityID string
}

type CatalogListingLookupParams struct {
	TenantID  string
	StoreID   string
	OutletID  string
	ListingID string
}

type CatalogListingPublicationState struct {
	ListingStatus  string
	ProductStatus  sql.NullString
	CategoryStatus sql.NullString
}

type CatalogCheckoutClassificationState struct {
	ListingStatus  string
	IsOrderable    bool
	ListingVersion int64
	ProductStatus  sql.NullString
	CategoryStatus sql.NullString
}

type CatalogListingVisibilityState struct {
	Listing        CatalogListing
	ProductStatus  sql.NullString
	CategoryStatus sql.NullString
}

type CountTenantCatalogListingByIDParams struct {
	TenantID  string
	ListingID string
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

type ReplaceCatalogBootstrapStockSnapshotParams struct {
	TenantID                   string
	StoreID                    string
	OutletID                   string
	StockSnapshotID            string
	ListingID                  string
	QuantityAvailable          string
	StockState                 string
	NewSourceImportRunID       string
	NewFreshnessAt             time.Time
	BootstrapSourceImportRunID string
	BootstrapFreshnessAt       time.Time
}

type ReadCatalogStockProjectionParams struct {
	TenantID  string
	StoreID   string
	OutletID  string
	ListingID string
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
	CatalogKind              string
	CategoryID               string
	CategoryDisplayName      string
	CategorySortOrder        int32
	MRPpaise                 sql.NullInt32
	SellingPricePaise        sql.NullInt32
	IsOrderable              bool
	PrimaryImageState        string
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

// CountPublishedSourceLineageParams identifies one immutable tenant/store/
// outlet source lineage. It counts structural catalog rows only; visibility,
// image readiness, and orderability are intentionally outside this query.
type CountPublishedSourceLineageParams struct {
	TenantID          string
	StoreID           string
	OutletID          string
	SourceImportRunID string
}

type PublishedSourceLineageCounts struct {
	ListingCount int64
	StockCount   int64
}

type ReadCheckoutListingSnapshotParams struct {
	TenantID               string
	StoreID                string
	OutletID               string
	ListingID              string
	ExpectedListingVersion int64
}

type CatalogPublishLedger struct {
	TenantID                  string
	StoreID                   string
	OutletID                  string
	PublishLedgerID           string
	SourceImportRunID         string
	ActorID                   string
	ApprovedByActorID         string
	ApprovedAt                time.Time
	Classification            string
	BeforeHash                string
	AfterHash                 string
	ApprovedRowCount          int32
	CategoryRowCount          int32
	ProductRowCount           int32
	ListingRowCount           int32
	StockRowCount             int32
	CategoryCreatedCount      int32
	CategoryUpdatedCount      int32
	ProductCreatedCount       int32
	ProductUpdatedCount       int32
	ListingCreatedCount       int32
	ListingUpdatedCount       int32
	ListingFanoutUpdatedCount int32
	StockCreatedCount         int32
	StockUpdatedCount         int32
	IdempotencyKeyHash        string
	ApplyLedgerID             sql.NullString
	IdentityBindingSetHash    sql.NullString
	CatalogPublishInputHash   sql.NullString
	CreatedAt                 time.Time
}

type InsertCatalogPublishLedgerParams struct {
	TenantID                  string
	StoreID                   string
	OutletID                  string
	PublishLedgerID           string
	SourceImportRunID         string
	ActorID                   string
	ApprovedByActorID         string
	ApprovedAt                time.Time
	Classification            string
	BeforeHash                string
	AfterHash                 string
	ApprovedRowCount          int32
	CategoryRowCount          int32
	ProductRowCount           int32
	ListingRowCount           int32
	StockRowCount             int32
	CategoryCreatedCount      int32
	CategoryUpdatedCount      int32
	ProductCreatedCount       int32
	ProductUpdatedCount       int32
	ListingCreatedCount       int32
	ListingUpdatedCount       int32
	ListingFanoutUpdatedCount int32
	StockCreatedCount         int32
	StockUpdatedCount         int32
	IdempotencyKeyHash        string
	ApplyLedgerID             sql.NullString
	IdentityBindingSetHash    sql.NullString
	CatalogPublishInputHash   sql.NullString
}

type GetCatalogPublishLedgersBySourceImportRunParams struct {
	TenantID          string
	StoreID           string
	OutletID          string
	SourceImportRunID string
}

type GetCatalogPublishLedgerForRecoveryParams struct {
	TenantID        string
	StoreID         string
	OutletID        string
	PublishLedgerID string
}

type ListCatalogPublishLedgersForRecoveryParams struct {
	TenantID             string
	StoreID              string
	OutletID             string
	AfterCreatedAt       sql.NullTime
	AfterPublishLedgerID string
	LimitCount           int32
}

type CatalogPublishLedgerTransitionParams struct {
	TenantID                  string
	StoreID                   string
	OutletID                  string
	PublishLedgerID           string
	SourceImportRunID         string
	IdempotencyKeyHash        string
	BeforeHash                string
	AfterHash                 string
	ApprovedRowCount          int32
	ListingFanoutUpdatedCount int32
}

type ReclassifyCatalogPublishLedgerRepairRequiredParams = CatalogPublishLedgerTransitionParams
type RecoverCatalogPublishLedgerAppliedParams = CatalogPublishLedgerTransitionParams

func (q *V2024Queries) ListPublishedCategories(ctx context.Context, arg ListPublishedCategoriesParams) ([]CatalogCategory, error) {
	rows, err := q.queries.ListPublishedCategories(ctx, q.tx, v2024sqlc.ListPublishedCategoriesParams(arg))
	if err != nil {
		return nil, err
	}
	result := make([]CatalogCategory, len(rows))
	for index, row := range rows {
		result[index] = CatalogCategory{
			TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID,
			CategoryID: row.CategoryID, ParentCategoryID: row.ParentCategoryID,
			DisplayName: row.DisplayName, SortOrder: row.SortOrder, Status: row.Status,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
	}
	return result, nil
}

func (q *V2024Queries) UpsertCatalogCategory(ctx context.Context, arg UpsertCatalogCategoryParams) (CatalogCategory, error) {
	row, err := q.queries.UpsertCatalogCategory(ctx, q.tx, v2024sqlc.UpsertCatalogCategoryParams(arg))
	return catalogCategory(row), err
}

func (q *V2024Queries) LockCatalogCategories(ctx context.Context, arg LockCatalogCategoriesParams) ([]CatalogCategory, error) {
	rows, err := q.queries.LockCatalogCategories(ctx, q.tx, v2024sqlc.LockCatalogCategoriesParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID, CategoryIds: arg.CategoryIDs,
	})
	if err != nil {
		return nil, err
	}
	result := make([]CatalogCategory, len(rows))
	for index, row := range rows {
		result[index] = catalogCategory(row)
	}
	return result, nil
}

func (q *V2024Queries) UpsertCatalogProduct(ctx context.Context, arg UpsertCatalogProductParams) (CatalogProduct, error) {
	row, err := q.queries.UpsertCatalogProduct(ctx, q.tx, v2024sqlc.UpsertCatalogProductParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID,
		ProductID: arg.ProductID, DisplayName: arg.DisplayName, Brand: arg.Brand,
		PackSize: arg.PackSize, UnitOfMeasure: arg.UnitOfMeasure, Barcode: arg.Barcode,
		LocalSku: arg.LocalSKU, ImageUploadID: arg.ImageUploadID, CatalogKind: arg.CatalogKind,
		Status: arg.Status,
	})
	return catalogProduct(row), err
}

func (q *V2024Queries) LockCatalogProducts(ctx context.Context, arg LockCatalogProductsParams) ([]CatalogProduct, error) {
	rows, err := q.queries.LockCatalogProducts(ctx, q.tx, v2024sqlc.LockCatalogProductsParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID, ProductIds: arg.ProductIDs,
	})
	if err != nil {
		return nil, err
	}
	result := make([]CatalogProduct, len(rows))
	for index, row := range rows {
		result[index] = CatalogProduct{
			TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID,
			ProductID: row.ProductID, DisplayName: row.DisplayName, Brand: row.Brand,
			PackSize: row.PackSize, UnitOfMeasure: row.UnitOfMeasure, Barcode: row.Barcode,
			LocalSKU: row.LocalSku, ImageUploadID: row.ImageUploadID, CatalogKind: row.CatalogKind,
			Status: row.Status, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
	}
	return result, nil
}

func (q *V2024Queries) ListCatalogProductSiblingListingIDs(ctx context.Context, arg ListCatalogProductSiblingListingIDsParams) ([]CatalogProductSiblingListingID, error) {
	rows, err := q.queries.ListCatalogProductSiblingListingIDs(ctx, q.tx, v2024sqlc.ListCatalogProductSiblingListingIDsParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID, ProductIds: arg.ProductIDs,
	})
	if err != nil {
		return nil, err
	}
	result := make([]CatalogProductSiblingListingID, len(rows))
	for index, row := range rows {
		result[index] = CatalogProductSiblingListingID{ProductID: row.ProductID, ListingID: row.ListingID}
	}
	return result, nil
}

func (q *V2024Queries) UpsertCatalogListing(ctx context.Context, arg UpsertCatalogListingParams) (CatalogListing, error) {
	row, err := q.queries.UpsertCatalogListing(ctx, q.tx, v2024sqlc.UpsertCatalogListingParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID,
		ListingID: arg.ListingID, ProductID: arg.ProductID, CategoryID: arg.CategoryID,
		MrpPaise: arg.MRPpaise, SellingPricePaise: arg.SellingPricePaise,
		IsOrderable: arg.IsOrderable, PrimaryImageState: arg.PrimaryImageState,
		Status: arg.Status, SourceImportRunID: arg.SourceImportRunID,
		ForceVisibleVersionBump: arg.ForceVisibleVersionBump, ExpectedVersion: arg.Version,
	})
	return catalogListingFromUpsert(row), err
}

func (q *V2024Queries) LockCatalogListings(ctx context.Context, arg LockCatalogListingsParams) ([]CatalogListing, error) {
	rows, err := q.queries.LockCatalogListings(ctx, q.tx, v2024sqlc.LockCatalogListingsParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID, ListingIds: arg.ListingIDs,
	})
	if err != nil {
		return nil, err
	}
	result := make([]CatalogListing, len(rows))
	for index, row := range rows {
		result[index] = catalogListing(
			row.TenantID, row.StoreID, row.OutletID, row.ListingID, row.ProductID, row.CategoryID,
			row.MrpPaise, row.SellingPricePaise, row.IsOrderable, row.PrimaryImageState,
			row.Status, row.SourceImportRunID, row.Version, row.CreatedAt, row.UpdatedAt,
		)
	}
	return result, nil
}

func (q *V2024Queries) LockCatalogStockSnapshots(ctx context.Context, arg LockCatalogStockSnapshotsParams) ([]StockSnapshot, error) {
	rows, err := q.queries.LockCatalogStockSnapshots(ctx, q.tx, v2024sqlc.LockCatalogStockSnapshotsParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID, StockSnapshotIds: arg.StockSnapshotIDs,
	})
	if err != nil {
		return nil, err
	}
	result := make([]StockSnapshot, len(rows))
	for index, row := range rows {
		result[index] = stockSnapshot(row)
	}
	return result, nil
}

func (q *V2024Queries) UpdateCatalogSiblingListingsForProductCompatibility(ctx context.Context, arg UpdateCatalogSiblingListingsForProductCompatibilityParams) ([]CatalogListing, error) {
	rows, err := q.queries.UpdateCatalogSiblingListingsForProductCompatibility(ctx, q.tx, v2024sqlc.UpdateCatalogSiblingListingsForProductCompatibilityParams{
		ListingIds: arg.ListingIDs, ExpectedVersions: arg.ExpectedVersions,
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID, ProductID: arg.ProductID,
	})
	if err != nil {
		return nil, err
	}
	result := make([]CatalogListing, len(rows))
	for index, row := range rows {
		result[index] = catalogListing(
			row.TenantID, row.StoreID, row.OutletID, row.ListingID, row.ProductID, row.CategoryID,
			row.MrpPaise, row.SellingPricePaise, row.IsOrderable, row.PrimaryImageState,
			row.Status, row.SourceImportRunID, row.Version, row.CreatedAt, row.UpdatedAt,
		)
	}
	return result, nil
}

func (q *V2024Queries) UpsertStockSnapshot(ctx context.Context, arg UpsertStockSnapshotParams) (StockSnapshot, error) {
	row, err := q.queries.UpsertStockSnapshot(ctx, q.tx, v2024sqlc.UpsertStockSnapshotParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID,
		StockSnapshotID: arg.StockSnapshotID, ListingID: arg.ListingID,
		QuantityAvailable: arg.QuantityAvailable, StockState: arg.StockState,
		SourceImportRunID: arg.SourceImportRunID, FreshnessAt: arg.FreshnessAt,
	})
	return stockSnapshot(row), err
}

func (q *V2024Queries) ReplaceCatalogBootstrapStockSnapshot(ctx context.Context, arg ReplaceCatalogBootstrapStockSnapshotParams) (StockSnapshot, error) {
	row, err := q.queries.ReplaceCatalogBootstrapStockSnapshot(ctx, q.tx, v2024sqlc.ReplaceCatalogBootstrapStockSnapshotParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID,
		StockSnapshotID: arg.StockSnapshotID, ListingID: arg.ListingID,
		QuantityAvailable: arg.QuantityAvailable, StockState: arg.StockState,
		NewSourceImportRunID: arg.NewSourceImportRunID, NewFreshnessAt: arg.NewFreshnessAt,
		BootstrapSourceImportRunID: arg.BootstrapSourceImportRunID,
		BootstrapFreshnessAt:       arg.BootstrapFreshnessAt,
	})
	return stockSnapshot(row), err
}

func (q *V2024Queries) ReadCatalogStockProjection(ctx context.Context, arg ReadCatalogStockProjectionParams) (StockSnapshot, error) {
	row, err := q.queries.ReadCatalogStockProjection(ctx, q.tx, v2024sqlc.ReadCatalogStockProjectionParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID, ListingID: arg.ListingID,
	})
	return stockSnapshot(row), err
}

func (q *V2024Queries) ListPublishedListings(ctx context.Context, arg ListPublishedListingsParams) ([]PublishedCatalogListing, error) {
	rows, err := q.queries.ListPublishedListings(ctx, q.tx, v2024sqlc.ListPublishedListingsParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID,
		CategoryID: arg.CategoryID, SearchText: arg.SearchText,
		AfterCategorySortOrder:  arg.AfterCategorySortOrder,
		AfterProductDisplayName: arg.AfterProductDisplayName,
		AfterListingID:          arg.AfterListingID, LimitCount: arg.LimitCount,
	})
	if err != nil {
		return nil, err
	}
	result := make([]PublishedCatalogListing, len(rows))
	for index, row := range rows {
		result[index] = publishedListing(
			row.TenantID, row.StoreID, row.OutletID, row.ListingID, row.ProductID,
			row.ProductDisplayName, row.Brand, row.PackSize, row.UnitOfMeasure, row.Barcode,
			row.LocalSku, row.ImageUploadID, row.CatalogKind, row.CategoryID,
			row.CategoryDisplayName, row.CategorySortOrder, row.MrpPaise, row.SellingPricePaise,
			row.IsOrderable, row.PrimaryImageState, row.ListingStatus, row.ListingVersion,
			row.ListingSourceImportRunID, row.QuantityAvailable, row.StockState, row.StockVersion,
			row.StockSourceImportRunID, row.FreshnessAt,
		)
	}
	return result, nil
}

func (q *V2024Queries) GetPublishedListingDetail(ctx context.Context, arg GetPublishedListingDetailParams) (PublishedCatalogListing, error) {
	row, err := q.queries.GetPublishedListingDetail(ctx, q.tx, v2024sqlc.GetPublishedListingDetailParams(arg))
	return publishedListing(
		row.TenantID, row.StoreID, row.OutletID, row.ListingID, row.ProductID,
		row.ProductDisplayName, row.Brand, row.PackSize, row.UnitOfMeasure, row.Barcode,
		row.LocalSku, row.ImageUploadID, row.CatalogKind, row.CategoryID,
		row.CategoryDisplayName, row.CategorySortOrder, row.MrpPaise, row.SellingPricePaise,
		row.IsOrderable, row.PrimaryImageState, row.ListingStatus, row.ListingVersion,
		row.ListingSourceImportRunID, row.QuantityAvailable, row.StockState, row.StockVersion,
		row.StockSourceImportRunID, row.FreshnessAt,
	), err
}

func (q *V2024Queries) CountPublishedSourceLineage(ctx context.Context, arg CountPublishedSourceLineageParams) (PublishedSourceLineageCounts, error) {
	row, err := q.queries.CountPublishedSourceLineage(ctx, q.tx, v2024sqlc.CountPublishedSourceLineageParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID,
		SourceImportRunID: arg.SourceImportRunID,
	})
	return PublishedSourceLineageCounts{ListingCount: row.ListingCount, StockCount: row.StockCount}, err
}

func (q *V2024Queries) ReadCheckoutListingSnapshot(ctx context.Context, arg ReadCheckoutListingSnapshotParams) (CheckoutListingSnapshot, error) {
	row, err := q.queries.ReadCheckoutListingSnapshot(ctx, q.tx, v2024sqlc.ReadCheckoutListingSnapshotParams(arg))
	return publishedListing(
		row.TenantID, row.StoreID, row.OutletID, row.ListingID, row.ProductID,
		row.ProductDisplayName, row.Brand, row.PackSize, row.UnitOfMeasure, row.Barcode,
		row.LocalSku, row.ImageUploadID, row.CatalogKind, row.CategoryID,
		row.CategoryDisplayName, row.CategorySortOrder, row.MrpPaise, row.SellingPricePaise,
		row.IsOrderable, row.PrimaryImageState, row.ListingStatus, row.ListingVersion,
		row.ListingSourceImportRunID, row.QuantityAvailable, row.StockState, row.StockVersion,
		row.StockSourceImportRunID, row.FreshnessAt,
	), err
}

func (q *V2024Queries) UpdateListingVisibility(ctx context.Context, arg UpdateListingVisibilityParams) (CatalogListing, error) {
	row, err := q.queries.UpdateListingVisibility(ctx, q.tx, v2024sqlc.UpdateListingVisibilityParams{
		Status: arg.Status, IsOrderable: arg.IsOrderable, UpdatedAt: arg.UpdatedAt,
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID,
		ListingID: arg.ListingID, CurrentVersion: arg.CurrentVersion,
	})
	return catalogListing(
		row.TenantID, row.StoreID, row.OutletID, row.ListingID, row.ProductID, row.CategoryID,
		row.MrpPaise, row.SellingPricePaise, row.IsOrderable, row.PrimaryImageState,
		row.Status, row.SourceImportRunID, row.Version, row.CreatedAt, row.UpdatedAt,
	), err
}

func (q *V2024Queries) LockCatalogPublishScope(ctx context.Context, arg LockCatalogPublishScopeParams) (string, error) {
	return q.queries.LockCatalogPublishScope(ctx, q.tx, v2024sqlc.LockCatalogPublishScopeParams(arg))
}

func (q *V2024Queries) ReadCurrentTransactionTenantID(ctx context.Context) (string, error) {
	return q.queries.ReadCurrentTransactionTenantID(ctx, q.tx)
}

func (q *V2024Queries) ReadCatalogPublishStateItems(ctx context.Context, arg LockCatalogPublishScopeParams) ([]CatalogPublishStateItem, error) {
	rows, err := q.queries.ReadCatalogPublishStateItems(ctx, q.tx, v2024sqlc.ReadCatalogPublishStateItemsParams(arg))
	if err != nil {
		return nil, err
	}
	result := make([]CatalogPublishStateItem, len(rows))
	for index, row := range rows {
		result[index] = CatalogPublishStateItem{Kind: row.Kind, ID: row.ID, Payload: row.Payload}
	}
	return result, nil
}

func (q *V2024Queries) CatalogCategoryExists(ctx context.Context, arg CatalogPublishEntityExistsParams) (bool, error) {
	return q.queries.CatalogCategoryExists(ctx, q.tx, v2024sqlc.CatalogCategoryExistsParams(arg))
}

func (q *V2024Queries) CatalogProductExists(ctx context.Context, arg CatalogPublishEntityExistsParams) (bool, error) {
	return q.queries.CatalogProductExists(ctx, q.tx, v2024sqlc.CatalogProductExistsParams(arg))
}

func (q *V2024Queries) CatalogListingExists(ctx context.Context, arg CatalogPublishEntityExistsParams) (bool, error) {
	return q.queries.CatalogListingExists(ctx, q.tx, v2024sqlc.CatalogListingExistsParams(arg))
}

func (q *V2024Queries) CatalogStockSnapshotExists(ctx context.Context, arg CatalogPublishEntityExistsParams) (bool, error) {
	return q.queries.CatalogStockSnapshotExists(ctx, q.tx, v2024sqlc.CatalogStockSnapshotExistsParams(arg))
}

func (q *V2024Queries) ReadCatalogListingPublicationState(ctx context.Context, arg CatalogListingLookupParams) (CatalogListingPublicationState, error) {
	row, err := q.queries.ReadCatalogListingPublicationState(ctx, q.tx, v2024sqlc.ReadCatalogListingPublicationStateParams(arg))
	return CatalogListingPublicationState{
		ListingStatus: row.ListingStatus, ProductStatus: row.ProductStatus, CategoryStatus: row.CategoryStatus,
	}, err
}

func (q *V2024Queries) ReadCatalogCheckoutClassificationState(ctx context.Context, arg CatalogListingLookupParams) (CatalogCheckoutClassificationState, error) {
	row, err := q.queries.ReadCatalogCheckoutClassificationState(ctx, q.tx, v2024sqlc.ReadCatalogCheckoutClassificationStateParams(arg))
	return CatalogCheckoutClassificationState{
		ListingStatus: row.ListingStatus, IsOrderable: row.IsOrderable, ListingVersion: row.ListingVersion,
		ProductStatus: row.ProductStatus, CategoryStatus: row.CategoryStatus,
	}, err
}

func (q *V2024Queries) ReadCatalogListingVisibilityState(ctx context.Context, arg CatalogListingLookupParams) (CatalogListingVisibilityState, error) {
	row, err := q.queries.ReadCatalogListingVisibilityState(ctx, q.tx, v2024sqlc.ReadCatalogListingVisibilityStateParams(arg))
	return CatalogListingVisibilityState{
		Listing: catalogListing(
			row.TenantID, row.StoreID, row.OutletID, row.ListingID, row.ProductID, row.CategoryID,
			row.MrpPaise, row.SellingPricePaise, row.IsOrderable, row.PrimaryImageState,
			row.Status, row.SourceImportRunID, row.Version, row.CreatedAt, row.UpdatedAt,
		),
		ProductStatus: row.ProductStatus, CategoryStatus: row.CategoryStatus,
	}, err
}

func (q *V2024Queries) CountTenantCatalogListingByID(ctx context.Context, arg CountTenantCatalogListingByIDParams) (int64, error) {
	return q.queries.CountTenantCatalogListingByID(ctx, q.tx, v2024sqlc.CountTenantCatalogListingByIDParams(arg))
}

func (q *V2024Queries) InsertCatalogPublishLedger(ctx context.Context, arg InsertCatalogPublishLedgerParams) (CatalogPublishLedger, error) {
	row, err := q.queries.InsertCatalogPublishLedger(ctx, q.tx, v2024sqlc.InsertCatalogPublishLedgerParams(arg))
	return catalogPublishLedger(row), err
}

func (q *V2024Queries) GetCatalogPublishLedgersBySourceImportRun(ctx context.Context, arg GetCatalogPublishLedgersBySourceImportRunParams) ([]CatalogPublishLedger, error) {
	rows, err := q.queries.GetCatalogPublishLedgersBySourceImportRun(ctx, q.tx, v2024sqlc.GetCatalogPublishLedgersBySourceImportRunParams(arg))
	return catalogPublishLedgers(rows, err)
}

func (q *V2024Queries) GetCatalogPublishLedgerForRecovery(ctx context.Context, arg GetCatalogPublishLedgerForRecoveryParams) (CatalogPublishLedger, error) {
	row, err := q.queries.GetCatalogPublishLedgerForRecovery(ctx, q.tx, v2024sqlc.GetCatalogPublishLedgerForRecoveryParams(arg))
	return catalogPublishLedger(row), err
}

func (q *V2024Queries) ListCatalogPublishLedgersForRecovery(ctx context.Context, arg ListCatalogPublishLedgersForRecoveryParams) ([]CatalogPublishLedger, error) {
	rows, err := q.queries.ListCatalogPublishLedgersForRecovery(ctx, q.tx, v2024sqlc.ListCatalogPublishLedgersForRecoveryParams(arg))
	return catalogPublishLedgers(rows, err)
}

func (q *V2024Queries) ReclassifyCatalogPublishLedgerRepairRequired(ctx context.Context, arg ReclassifyCatalogPublishLedgerRepairRequiredParams) (CatalogPublishLedger, error) {
	row, err := q.queries.ReclassifyCatalogPublishLedgerRepairRequired(ctx, q.tx, v2024sqlc.ReclassifyCatalogPublishLedgerRepairRequiredParams(arg))
	return catalogPublishLedger(row), err
}

func (q *V2024Queries) RecoverCatalogPublishLedgerApplied(ctx context.Context, arg RecoverCatalogPublishLedgerAppliedParams) (CatalogPublishLedger, error) {
	row, err := q.queries.RecoverCatalogPublishLedgerApplied(ctx, q.tx, v2024sqlc.RecoverCatalogPublishLedgerAppliedParams(arg))
	return catalogPublishLedger(row), err
}

func catalogCategory(row v2024sqlc.Category) CatalogCategory {
	return CatalogCategory(row)
}

func catalogProduct(row v2024sqlc.UpsertCatalogProductRow) CatalogProduct {
	return CatalogProduct{
		TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID,
		ProductID: row.ProductID, DisplayName: row.DisplayName, Brand: row.Brand,
		PackSize: row.PackSize, UnitOfMeasure: row.UnitOfMeasure, Barcode: row.Barcode,
		LocalSKU: row.LocalSku, ImageUploadID: row.ImageUploadID, CatalogKind: row.CatalogKind,
		Status: row.Status, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func catalogListingFromUpsert(row v2024sqlc.UpsertCatalogListingRow) CatalogListing {
	return catalogListing(
		row.TenantID, row.StoreID, row.OutletID, row.ListingID, row.ProductID, row.CategoryID,
		row.MrpPaise, row.SellingPricePaise, row.IsOrderable, row.PrimaryImageState,
		row.Status, row.SourceImportRunID, row.Version, row.CreatedAt, row.UpdatedAt,
	)
}

func catalogListing(
	tenantID, storeID, outletID, listingID, productID, categoryID string,
	mrpPaise, sellingPricePaise sql.NullInt32,
	isOrderable bool,
	primaryImageState, status, sourceImportRunID string,
	version int64,
	createdAt, updatedAt time.Time,
) CatalogListing {
	return CatalogListing{
		TenantID: tenantID, StoreID: storeID, OutletID: outletID, ListingID: listingID,
		ProductID: productID, CategoryID: categoryID, MRPpaise: mrpPaise,
		SellingPricePaise: sellingPricePaise, IsOrderable: isOrderable,
		PrimaryImageState: primaryImageState, Status: status,
		SourceImportRunID: sourceImportRunID, Version: version,
		CreatedAt: createdAt, UpdatedAt: updatedAt,
	}
}

func stockSnapshot(row v2024sqlc.StockSnapshot) StockSnapshot {
	return StockSnapshot(row)
}

func publishedListing(
	tenantID, storeID, outletID, listingID, productID, productDisplayName string,
	brand sql.NullString,
	packSize, unitOfMeasure string,
	barcode, localSKU, imageUploadID sql.NullString,
	catalogKind, categoryID, categoryDisplayName string,
	categorySortOrder int32,
	mrpPaise, sellingPricePaise sql.NullInt32,
	isOrderable bool,
	primaryImageState, listingStatus string,
	listingVersion int64,
	listingSourceImportRunID string,
	quantityAvailable, stockState sql.NullString,
	stockVersion sql.NullInt64,
	stockSourceImportRunID sql.NullString,
	freshnessAt sql.NullTime,
) PublishedCatalogListing {
	return PublishedCatalogListing{
		TenantID: tenantID, StoreID: storeID, OutletID: outletID, ListingID: listingID,
		ProductID: productID, ProductDisplayName: productDisplayName, Brand: brand,
		PackSize: packSize, UnitOfMeasure: unitOfMeasure, Barcode: barcode, LocalSKU: localSKU,
		ImageUploadID: imageUploadID, CatalogKind: catalogKind, CategoryID: categoryID,
		CategoryDisplayName: categoryDisplayName, CategorySortOrder: categorySortOrder,
		MRPpaise: mrpPaise, SellingPricePaise: sellingPricePaise, IsOrderable: isOrderable,
		PrimaryImageState: primaryImageState, ListingStatus: listingStatus,
		ListingVersion: listingVersion, ListingSourceImportRunID: listingSourceImportRunID,
		QuantityAvailable: quantityAvailable, StockState: stockState, StockVersion: stockVersion,
		StockSourceImportRunID: stockSourceImportRunID, FreshnessAt: freshnessAt,
	}
}

func catalogPublishLedger(row v2024sqlc.CatalogPublishLedger) CatalogPublishLedger {
	return CatalogPublishLedger{
		TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID,
		PublishLedgerID: row.PublishLedgerID, SourceImportRunID: row.SourceImportRunID,
		ActorID: row.ActorID, ApprovedByActorID: row.ApprovedByActorID,
		ApprovedAt: row.ApprovedAt, Classification: row.Classification,
		BeforeHash: row.BeforeHash, AfterHash: row.AfterHash,
		ApprovedRowCount: row.ApprovedRowCount, CategoryRowCount: row.CategoryRowCount,
		ProductRowCount: row.ProductRowCount, ListingRowCount: row.ListingRowCount,
		StockRowCount: row.StockRowCount, CategoryCreatedCount: row.CategoryCreatedCount,
		CategoryUpdatedCount: row.CategoryUpdatedCount, ProductCreatedCount: row.ProductCreatedCount,
		ProductUpdatedCount: row.ProductUpdatedCount, ListingCreatedCount: row.ListingCreatedCount,
		ListingUpdatedCount:       row.ListingUpdatedCount,
		ListingFanoutUpdatedCount: row.ListingFanoutUpdatedCount,
		StockCreatedCount:         row.StockCreatedCount, StockUpdatedCount: row.StockUpdatedCount,
		IdempotencyKeyHash: row.IdempotencyKeyHash, ApplyLedgerID: row.ApplyLedgerID,
		IdentityBindingSetHash:  row.IdentityBindingSetHash,
		CatalogPublishInputHash: row.CatalogPublishInputHash,
		CreatedAt:               row.CreatedAt,
	}
}

func catalogPublishLedgers(rows []v2024sqlc.CatalogPublishLedger, err error) ([]CatalogPublishLedger, error) {
	if err != nil {
		return nil, err
	}
	result := make([]CatalogPublishLedger, len(rows))
	for index, row := range rows {
		result[index] = catalogPublishLedger(row)
	}
	return result, nil
}
