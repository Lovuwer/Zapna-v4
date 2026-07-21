package orderroot

import (
	"errors"
	"math"
	"time"

	"github.com/zapna/core/internal/catalog"
)

type Quantity int64

type Paise = catalog.Paise

type Cart struct {
	ID                string     `json:"cart_id"`
	Version           uint64     `json:"version"`
	CustomerID        string     `json:"customer_id"`
	StoreID           string     `json:"store_id"`
	OutletID          string     `json:"outlet_id"`
	Lines             []CartLine `json:"lines"`
	RequiresReconcile bool       `json:"requires_reconcile"`
}

type CartLine struct {
	ListingID         string `json:"listing_id"`
	DisplayName       string `json:"display_name"`
	PackDisplay       string `json:"pack_display"`
	Quantity          string `json:"quantity"`
	SellingPricePaise Paise  `json:"selling_price_paise"`
	MRPPaise          *Paise `json:"mrp_paise,omitempty"`
	LineSubtotalPaise Paise  `json:"line_subtotal_paise"`
	CatalogVersion    uint64 `json:"catalog_version"`
	StockVersion      uint64 `json:"stock_version"`
}

type QuoteBlocker struct {
	Kind            string `json:"kind"`
	RefetchRequired bool   `json:"refetch_required"`
}

type PaymentMethod struct {
	Mode           string `json:"mode"`
	Enabled        bool   `json:"enabled"`
	DisabledReason string `json:"disabled_reason,omitempty"`
}

type PaymentMethods struct {
	QuoteID      string          `json:"quote_id"`
	QuoteVersion uint64          `json:"quote_version"`
	Methods      []PaymentMethod `json:"methods"`
}

type ServiceabilitySnapshot struct {
	DecisionID  string `json:"decision_id"`
	Version     uint64 `json:"version"`
	Serviceable bool   `json:"serviceable"`
	ReasonCode  string `json:"reason_code,omitempty"`
}

type CheckoutQuote struct {
	ID                         string                  `json:"quote_id"`
	Version                    uint64                  `json:"version"`
	CartID                     string                  `json:"cart_id"`
	CartVersion                uint64                  `json:"cart_version"`
	CustomerContextVersion     uint64                  `json:"customer_context_version"`
	ServiceabilityVersion      *uint64                 `json:"serviceability_version,omitempty"`
	CommercialRevision         uint64                  `json:"commercial_revision"`
	ExpiresAt                  time.Time               `json:"expires_at"`
	Lines                      []CartLine              `json:"lines"`
	SubtotalPaise              Paise                   `json:"subtotal_paise"`
	MinimumSubtotalPaise       Paise                   `json:"minimum_subtotal_paise"`
	MinimumMet                 bool                    `json:"minimum_met"`
	DeliveryFeePaise           Paise                   `json:"delivery_fee_paise"`
	FreeDeliveryThresholdPaise Paise                   `json:"free_delivery_threshold_paise"`
	FreeDeliveryProgressPaise  Paise                   `json:"free_delivery_progress_paise"`
	TotalPaise                 Paise                   `json:"total_paise"`
	FulfilmentMode             string                  `json:"fulfilment_mode"`
	SlotID                     string                  `json:"slot_id"`
	SlotVersion                uint64                  `json:"slot_version"`
	Serviceability             *ServiceabilitySnapshot `json:"serviceability,omitempty"`
	Methods                    []PaymentMethod         `json:"payment_methods"`
	Blockers                   []QuoteBlocker          `json:"blockers"`
}

type OrderLine struct {
	LineID            string `json:"line_id"`
	ListingID         string `json:"listing_id"`
	DisplayName       string `json:"display_name"`
	PackDisplay       string `json:"pack_display"`
	Quantity          string `json:"quantity"`
	SellingPricePaise Paise  `json:"selling_price_paise"`
	MRPPaise          *Paise `json:"mrp_paise,omitempty"`
	LineSubtotalPaise Paise  `json:"line_subtotal_paise"`
	Status            string `json:"status"`
}

type CustomerActionsView struct {
	CanCancel  bool `json:"can_cancel"`
	CanReorder bool `json:"can_reorder"`
}

type CustomerTimelineView struct {
	OccurredAt time.Time `json:"occurred_at"`
	Status     string    `json:"status"`
}

type CustomerLifecycleView struct {
	Status       string                 `json:"status"`
	RefundStatus string                 `json:"refund_status"`
	Actions      CustomerActionsView    `json:"actions"`
	Timeline     []CustomerTimelineView `json:"timeline"`
}

type Order struct {
	ID               string                `json:"order_id"`
	Version          uint64                `json:"version"`
	CustomerID       string                `json:"customer_id"`
	StoreID          string                `json:"store_id"`
	OutletID         string                `json:"outlet_id"`
	Lifecycle        CustomerLifecycleView `json:"lifecycle"`
	PaymentMode      string                `json:"payment_mode"`
	FulfilmentMode   string                `json:"fulfilment_mode"`
	SlotID           string                `json:"slot_id"`
	Lines            []OrderLine           `json:"lines"`
	SubtotalPaise    Paise                 `json:"subtotal_paise"`
	DeliveryFeePaise Paise                 `json:"delivery_fee_paise"`
	TotalPaise       Paise                 `json:"total_paise"`
	PaymentExpiresAt *time.Time            `json:"payment_expires_at,omitempty"`
	CreatedAt        time.Time             `json:"created_at"`
}

func (q Quantity) Validate() error {
	if q <= 0 {
		return errors.New("quantity must be positive whole packs")
	}
	return nil
}

func checkedAddPaise(a, b Paise) (Paise, error) {
	if a < 0 || b < 0 || int64(a) > math.MaxInt64-int64(b) {
		return 0, errors.New("paise addition overflow")
	}
	return Paise(int64(a) + int64(b)), nil
}

func checkedMultiplyPaise(unit Paise, quantity Quantity) (Paise, error) {
	if unit < 0 || quantity <= 0 || (unit != 0 && int64(quantity) > math.MaxInt64/int64(unit)) {
		return 0, errors.New("paise multiplication overflow")
	}
	return Paise(int64(unit) * int64(quantity)), nil
}
