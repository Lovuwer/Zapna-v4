package catalog

import (
	"context"
	"time"

	"github.com/zapna/core/internal/api"
)

const (
	PublishClassificationApplied        = "applied"
	PublishClassificationRepairRequired = "repair_required"
)

type PublishApplyScope struct {
	TenantID           string
	StoreID            string
	OutletID           string
	RequestID          string
	ActorID            string
	CandidateTenantIDs []string
}

type PublishApplyRequest struct {
	StoreID              string            `json:"store_id"`
	OutletID             string            `json:"outlet_id"`
	SourceImportRunID    string            `json:"source_import_run_id"`
	Approved             bool              `json:"approved"`
	ApprovedEvidenceRef  string            `json:"approved_evidence_ref"`
	ApprovedEvidenceHash string            `json:"approved_evidence_hash"`
	ApprovedByActorID    string            `json:"approved_by_actor_id"`
	ApprovedAt           time.Time         `json:"approved_at"`
	IdempotencyKeyHash   string            `json:"idempotency_key_hash,omitempty"`
	Rows                 []PublishApplyRow `json:"rows"`

	idempotencyHashMismatch bool
}

type PublishApplyRow struct {
	BindingID string `json:"-"`
	// ApprovedRowHash is the V2-025 provenance commitment. It is deliberately
	// not a wire field; V2-024 verifies the commitment supplied by the trusted
	// in-process caller against the frozen identity row before publishing.
	ApprovedRowHash string                         `json:"-"`
	Category        PublishCategoryInput           `json:"category"`
	Product         PublishProductInput            `json:"product"`
	Listing         PublishListingInput            `json:"listing"`
	Stock           PublishStockInput              `json:"stock"`
	Compatibility   PublishApplyCompatibilityFacts `json:"-"`
}

// PublishApplyCompatibilityFacts are resolved by the deep catalog command
// seam. Plan 12 owns making these facts part of the versioned HTTP contract.
type PublishApplyCompatibilityFacts struct {
	CatalogKind       CatalogKind
	PrimaryImageState PrimaryImageState
}

// PublishApplyCommand is the deep, non-wire input consumed by catalog apply.
// Plan 12 supplies a resolver only after its versioned contract cutover.
type PublishApplyCommand struct {
	Compatibility []PublishApplyCompatibilityFacts
}

type PublishApplyCommandResolver interface {
	ResolvePublishApplyCommand(context.Context, PublishApplyRequest) (PublishApplyCommand, error)
}

type PublishApplyCommandResolverFunc func(context.Context, PublishApplyRequest) (PublishApplyCommand, error)

func (f PublishApplyCommandResolverFunc) ResolvePublishApplyCommand(
	ctx context.Context,
	request PublishApplyRequest,
) (PublishApplyCommand, error) {
	return f(ctx, request)
}

type PublishCategoryInput struct {
	CategoryID       string `json:"category_id"`
	ParentCategoryID string `json:"parent_category_id,omitempty"`
	DisplayName      string `json:"display_name"`
	SortOrder        int32  `json:"sort_order"`
	Status           string `json:"status"`
}

type PublishProductInput struct {
	ProductID     string `json:"product_id"`
	DisplayName   string `json:"display_name"`
	Brand         string `json:"brand,omitempty"`
	PackSize      string `json:"pack_size"`
	UnitOfMeasure string `json:"unit_of_measure"`
	Barcode       string `json:"barcode,omitempty"`
	LocalSKU      string `json:"local_sku,omitempty"`
	ImageUploadID string `json:"image_upload_id,omitempty"`
	Status        string `json:"status"`
}

type PublishListingInput struct {
	ListingID         string `json:"listing_id"`
	ProductID         string `json:"product_id"`
	CategoryID        string `json:"category_id"`
	MRPPaise          *int64 `json:"mrp_paise,omitempty"`
	SellingPricePaise *int64 `json:"selling_price_paise,omitempty"`
	IsOrderable       bool   `json:"is_orderable"`
	Status            string `json:"status"`
	Version           int64  `json:"version"`
}

type PublishStockInput struct {
	StockSnapshotID   string    `json:"stock_snapshot_id"`
	ListingID         string    `json:"listing_id"`
	QuantityAvailable string    `json:"quantity_available"`
	StockState        string    `json:"stock_state"`
	FreshnessAt       time.Time `json:"freshness_at"`
	Version           int64     `json:"version"`
}

type PublishApplyEnvelope struct {
	Data PublishApplyResponse `json:"data"`
	Meta api.ResponseMeta     `json:"meta"`
}

type PublishApplyResponse struct {
	PublishLedgerID        string                `json:"publish_ledger_id"`
	SourceImportRunID      string                `json:"source_import_run_id"`
	Classification         string                `json:"classification"`
	IdentityBindingSetHash string                `json:"identity_binding_set_hash,omitempty"`
	BeforeHash             string                `json:"before_hash"`
	AfterHash              string                `json:"after_hash"`
	RowCounts              PublishApplyRowCounts `json:"row_counts"`
	MutationCounts         PublishMutationCounts `json:"mutation_counts"`
	Warnings               []PublishApplyWarning `json:"warnings"`
	AppliedAt              string                `json:"applied_at"`
}

type PublishMutationCounts struct {
	Created              PublishApplyRowCounts `json:"created"`
	Updated              PublishApplyRowCounts `json:"updated"`
	listingFanoutUpdated int32
}

func (c PublishMutationCounts) ListingFanoutUpdatedCount() int32 {
	return c.listingFanoutUpdated
}

type PublishApplyRowCounts struct {
	Category int32 `json:"category"`
	Product  int32 `json:"product"`
	Listing  int32 `json:"listing"`
	Stock    int32 `json:"stock"`
}

type PublishApplyWarning struct {
	Code   string `json:"code"`
	Count  int    `json:"count"`
	Detail string `json:"detail"`
}
