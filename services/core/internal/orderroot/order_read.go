package orderroot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/db"
)

var (
	ErrOrderReadUnauthorized = errors.New("order.read_unauthorized")
	ErrOrderReadInvalid      = errors.New("order.read_invalid_request")
	ErrOrderReadUnavailable  = errors.New("order.read_unavailable")
)

var orderReadCapabilities = map[string]string{
	"customer": "customer.order.read",
	"operator": "operator.order.read",
	"picker":   "picker.task.read",
	"rider":    "rider.delivery.read",
}

type OrderReadAuthorization struct {
	TenantID   string
	ActorID    string
	ActorType  string
	Capability string
}

type OrderLineProjection struct {
	OrderLineID      string          `json:"order_line_id"`
	ListingID        string          `json:"listing_id"`
	ProductID        string          `json:"product_id"`
	ApprovedName     string          `json:"approved_name"`
	PackSnapshot     json.RawMessage `json:"pack_snapshot"`
	Quantity         int             `json:"quantity"`
	UnitPricePaise   int64           `json:"unit_price_paise"`
	DisplayUnitPrice string          `json:"display_unit_price"`
	LineTotalPaise   int64           `json:"line_total_paise"`
	DisplayLineTotal string          `json:"display_line_total"`
	State            string          `json:"state"`
}

type OrderProjection struct {
	OrderID             string                `json:"order_id"`
	OrderNumber         string                `json:"order_number"`
	StoreName           string                `json:"store_name"`
	Status              string                `json:"status"`
	PaymentMethod       string                `json:"payment_method"`
	SubtotalPaise       int64                 `json:"subtotal_paise"`
	DisplaySubtotal     string                `json:"display_subtotal"`
	DeliveryFeePaise    int64                 `json:"delivery_fee_paise"`
	DisplayDeliveryFee  string                `json:"display_delivery_fee"`
	TotalPaise          int64                 `json:"total_paise"`
	DisplayTotal        string                `json:"display_total"`
	CODDuePaise         int64                 `json:"cod_due_paise"`
	DisplayCODDue       string                `json:"display_cod_due"`
	AddressSnapshot     json.RawMessage       `json:"address_snapshot,omitempty"`
	WindowSnapshot      json.RawMessage       `json:"window_snapshot"`
	Lines               []OrderLineProjection `json:"lines"`
	PickerTaskID        string                `json:"picker_task_id,omitempty"`
	PickerTaskState     string                `json:"picker_task_state,omitempty"`
	DeliveryTaskID      string                `json:"delivery_task_id,omitempty"`
	DeliveryTaskState   string                `json:"delivery_task_state,omitempty"`
	CODCollectedPaise   int64                 `json:"cod_collected_paise"`
	DisplayCODCollected string                `json:"display_cod_collected"`
	Version             int64                 `json:"version"`
	AdmittedAt          string                `json:"admitted_at"`
	UpdatedAt           string                `json:"updated_at"`
}

// DisplayOrderINR is the single order-read presentation boundary for integer
// paise. Persistence and lifecycle code continue to use paise exclusively.
func DisplayOrderINR(value int64) string {
	if value < 0 {
		return ""
	}
	return fmt.Sprintf("₹%d.%02d", value/100, value%100)
}

type orderReadRepository interface {
	List(context.Context, db.Tx, OrderReadAuthorization) ([]OrderProjection, error)
}

type OrderReadService struct {
	database   db.Beginner
	repository orderReadRepository
}

func NewOrderReadService(
	database db.Beginner,
	repository orderReadRepository,
) *OrderReadService {
	return &OrderReadService{database: database, repository: repository}
}

func (service *OrderReadService) List(
	ctx context.Context,
	authorization OrderReadAuthorization,
	requestID string,
) ([]OrderProjection, error) {
	if err := validateOrderRead(authorization, requestID); err != nil {
		return nil, err
	}
	if service == nil || service.database == nil || service.repository == nil {
		return nil, ErrOrderReadUnavailable
	}
	var results []OrderProjection
	err := db.WithTenant(ctx, service.database, db.TenantContext{
		TenantID:  authorization.TenantID,
		RequestID: requestID,
		ActorID:   authorization.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var err error
		results, err = service.repository.List(ctx, tx, authorization)
		return err
	})
	if err != nil {
		return nil, ErrOrderReadUnavailable
	}
	if results == nil {
		results = []OrderProjection{}
	}
	return results, nil
}

func validateOrderRead(
	authorization OrderReadAuthorization,
	requestID string,
) error {
	tenantID, tenantErr := uuid.Parse(strings.TrimSpace(authorization.TenantID))
	actorID, actorErr := uuid.Parse(strings.TrimSpace(authorization.ActorID))
	parsedRequestID, requestErr := uuid.Parse(strings.TrimSpace(requestID))
	if tenantErr != nil || actorErr != nil || requestErr != nil ||
		tenantID == uuid.Nil || actorID == uuid.Nil || parsedRequestID == uuid.Nil ||
		tenantID.String() != authorization.TenantID ||
		actorID.String() != authorization.ActorID ||
		parsedRequestID.String() != requestID {
		return ErrOrderReadInvalid
	}
	required, ok := orderReadCapabilities[authorization.ActorType]
	if !ok || authorization.Capability != required {
		return ErrOrderReadUnauthorized
	}
	return nil
}
