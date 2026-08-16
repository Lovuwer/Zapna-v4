package catalog

import "github.com/zapna/core/internal/api"

const (
	StoreIDHeader  = "X-Zapna-Store-ID"
	OutletIDHeader = "X-Zapna-Outlet-ID"
	ActorIDHeader  = "X-Zapna-Actor-ID"
)

type PublishedReadScope struct {
	TenantID           string
	StoreID            string
	OutletID           string
	RequestID          string
	ActorID            string
	CandidateTenantIDs []string
}

type CatalogCategoryResponse struct {
	CategoryID       string  `json:"category_id"`
	ParentCategoryID *string `json:"parent_category_id,omitempty"`
	DisplayName      string  `json:"display_name"`
	SortOrder        int32   `json:"sort_order"`
}

type CatalogCategoryListResponse struct {
	Categories []CatalogCategoryResponse `json:"categories"`
	Page       CatalogPageMetadata       `json:"page"`
}

type CatalogCategoryListEnvelope struct {
	Data CatalogCategoryListResponse `json:"data"`
	Meta api.ResponseMeta            `json:"meta"`
}

type CatalogListingProductResponse struct {
	ProductID       string  `json:"product_id"`
	DisplayName     string  `json:"display_name"`
	Brand           *string `json:"brand,omitempty"`
	PackSize        string  `json:"pack_size"`
	UnitOfMeasure   string  `json:"unit_of_measure"`
	ImageUploadID   *string `json:"image_upload_id,omitempty"`
	PrimaryImageRef string  `json:"primary_image_ref"`
}

type CatalogListingCategoryResponse struct {
	CategoryID  string `json:"category_id"`
	DisplayName string `json:"display_name"`
}

type CatalogListingPriceResponse struct {
	MRPPaise            *int32 `json:"mrp_paise"`
	SellingPricePaise   *int32 `json:"selling_price_paise"`
	DisplayMRP          string `json:"display_mrp"`
	DisplaySellingPrice string `json:"display_selling_price"`
}

type CatalogListingStockResponse struct {
	QuantityAvailable *string `json:"quantity_available"`
	State             string  `json:"state"`
	Version           *int64  `json:"version"`
	FreshnessAt       *string `json:"freshness_at"`
}

type CatalogSourceRef struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type CatalogListingSummary struct {
	ListingID      string                         `json:"listing_id"`
	Product        CatalogListingProductResponse  `json:"product"`
	Category       CatalogListingCategoryResponse `json:"category"`
	Price          CatalogListingPriceResponse    `json:"price"`
	Stock          CatalogListingStockResponse    `json:"stock"`
	IsOrderable    bool                           `json:"is_orderable"`
	ListingVersion int64                          `json:"listing_version"`
}

type CatalogListingDetail struct {
	CatalogListingSummary
	SourceRefs []CatalogSourceRef `json:"source_refs"`
}

type CatalogPageMetadata struct {
	Limit      int    `json:"limit"`
	NextCursor string `json:"next_cursor"`
	HasMore    bool   `json:"has_more"`
	Sort       string `json:"sort"`
}

type CatalogListingListResponse struct {
	Listings []CatalogListingSummary `json:"listings"`
	Page     CatalogPageMetadata     `json:"page"`
}

type CatalogListingListEnvelope struct {
	Data CatalogListingListResponse `json:"data"`
	Meta api.ResponseMeta           `json:"meta"`
}

type CatalogListingDetailResponse struct {
	Listing CatalogListingDetail `json:"listing"`
}

type CatalogListingDetailEnvelope struct {
	Data CatalogListingDetailResponse `json:"data"`
	Meta api.ResponseMeta             `json:"meta"`
}

type ListingReadMissReason string

const (
	ListingReadMissNotFound           ListingReadMissReason = "not_found"
	ListingReadMissNotPublished       ListingReadMissReason = "not_published"
	ListingReadMissWrongStoreOrOutlet ListingReadMissReason = "wrong_store_or_outlet"
)
