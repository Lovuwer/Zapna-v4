package catalog

import (
	"github.com/zapna/core/internal/api"
	coredb "github.com/zapna/core/internal/db"
)

const VisibilityMaxBodyBytes int64 = 64 * 1024

type VisibilityReasonCode string

const (
	VisibilityReasonInventoryReview   VisibilityReasonCode = "inventory_review"
	VisibilityReasonIncidentResponse  VisibilityReasonCode = "incident_response"
	VisibilityReasonStockUnavailable  VisibilityReasonCode = "stock_unavailable"
	VisibilityReasonQualityHold       VisibilityReasonCode = "quality_hold"
	VisibilityReasonComplianceHold    VisibilityReasonCode = "compliance_hold"
	VisibilityReasonCatalogCorrection VisibilityReasonCode = "catalog_correction"
	VisibilityReasonSeasonalPause     VisibilityReasonCode = "seasonal_pause"
	VisibilityReasonOperatorReview    VisibilityReasonCode = "operator_review"
)

func IsVisibilityReasonCode(value string) bool {
	switch VisibilityReasonCode(value) {
	case VisibilityReasonInventoryReview,
		VisibilityReasonIncidentResponse,
		VisibilityReasonStockUnavailable,
		VisibilityReasonQualityHold,
		VisibilityReasonComplianceHold,
		VisibilityReasonCatalogCorrection,
		VisibilityReasonSeasonalPause,
		VisibilityReasonOperatorReview:
		return true
	default:
		return false
	}
}

type VisibilityScope struct {
	TenantID           string
	StoreID            string
	OutletID           string
	RequestID          string
	ActorID            string
	ActorCapabilities  []string
	CandidateTenantIDs []string
}

type VisibilityRequest struct {
	StoreID                string `json:"store_id"`
	OutletID               string `json:"outlet_id"`
	ListingID              string `json:"listing_id"`
	Action                 string `json:"action"`
	ReasonCode             string `json:"reason_code"`
	ExpectedListingVersion int64  `json:"expected_listing_version"`
	IdempotencyKeyHash     string `json:"idempotency_key_hash,omitempty"`

	idempotencyKeyHash      string
	idempotencyHashMismatch bool
	pathListingID           string
}

type VisibilityEnvelope struct {
	Data VisibilityResponse `json:"data"`
	Meta api.ResponseMeta   `json:"meta"`
}

type VisibilityResponse struct {
	Listing       VisibilityListingResponse `json:"listing"`
	AuditEventRef string                    `json:"audit_event_ref"`
}

type VisibilityListingResponse struct {
	ListingID         string `json:"listing_id"`
	PreviousStatus    string `json:"previous_status"`
	Status            string `json:"status"`
	IsOrderable       bool   `json:"is_orderable"`
	Version           int64  `json:"version"`
	SourceImportRunID string `json:"source_import_run_id"`
}

type VisibilityLookupParams struct {
	TenantID  string
	StoreID   string
	OutletID  string
	ListingID string
}

type VisibilityMissInput struct {
	Lookup                 VisibilityLookupParams
	ExpectedListingVersion int64
	Action                 VisibilityAction
}

type VisibilityListingState struct {
	Listing                coredb.CatalogListing
	ProductStatus          ProductStatus
	CategoryStatus         CategoryStatus
	ProductCatalogKind     CatalogKind
	ProductImageUploadID   string
	StockQuantity          string
	StockSourceImportRunID string
}

type VisibilityMissReason string

const (
	VisibilityMissNotFound           VisibilityMissReason = "not_found"
	VisibilityMissNotPublished       VisibilityMissReason = "not_published"
	VisibilityMissWrongStoreOrOutlet VisibilityMissReason = "wrong_store_or_outlet"
	VisibilityMissStaleVersion       VisibilityMissReason = "stale_version"
	VisibilityMissPriceAboveMRP      VisibilityMissReason = "price_above_mrp"
)
