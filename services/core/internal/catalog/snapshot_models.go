package catalog

import "github.com/zapna/core/internal/api"

const SnapshotMaxBodyBytes int64 = 64 * 1024

type SnapshotScope struct {
	TenantID           string
	StoreID            string
	OutletID           string
	RequestID          string
	ActorID            string
	CandidateTenantIDs []string
}

type SnapshotRequest struct {
	StoreID                string `json:"store_id"`
	OutletID               string `json:"outlet_id"`
	ListingID              string `json:"listing_id"`
	ExpectedListingVersion int64  `json:"expected_listing_version,omitempty"`
	ExpectedStockVersion   int64  `json:"expected_stock_version,omitempty"`
	RequestedQuantity      string `json:"requested_quantity"`
	SourceAuthority        string `json:"source_authority,omitempty"`
	SourceRef              string `json:"source_ref,omitempty"`
	IdempotencyKeyHash     string `json:"idempotency_key_hash,omitempty"`

	idempotencyHashMismatch bool
}

type SnapshotEnvelope struct {
	Data SnapshotResponse `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type SnapshotResponse struct {
	Snapshot CatalogSnapshot `json:"snapshot"`
}

type CatalogSnapshot struct {
	ListingID      string                         `json:"listing_id"`
	Product        SnapshotProductResponse        `json:"product"`
	Category       CatalogListingCategoryResponse `json:"category"`
	Price          CatalogListingPriceResponse    `json:"price"`
	Stock          CatalogListingStockResponse    `json:"stock"`
	IsOrderable    bool                           `json:"is_orderable"`
	ListingVersion int64                          `json:"listing_version"`
	SourceRefs     []CatalogSourceRef             `json:"source_refs"`
	SnapshotHash   string                         `json:"snapshot_hash"`
}

type SnapshotProductResponse struct {
	ProductID     string  `json:"product_id"`
	DisplayName   string  `json:"display_name"`
	Brand         *string `json:"brand,omitempty"`
	PackSize      string  `json:"pack_size"`
	UnitOfMeasure string  `json:"unit_of_measure"`
	Barcode       *string `json:"barcode,omitempty"`
	LocalSKU      *string `json:"local_sku,omitempty"`
	ImageUploadID *string `json:"image_upload_id,omitempty"`
}

type SnapshotMissReason string

const (
	SnapshotMissNotFound           SnapshotMissReason = "not_found"
	SnapshotMissNotPublished       SnapshotMissReason = "not_published"
	SnapshotMissWrongStoreOrOutlet SnapshotMissReason = "wrong_store_or_outlet"
	SnapshotMissStaleVersion       SnapshotMissReason = "stale_version"
)
