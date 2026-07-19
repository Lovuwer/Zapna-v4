package orderlifecycle

import (
	"sort"
	"time"
)

type CustomerActions struct {
	CanCancel  bool
	CanReorder bool
}

type CustomerProjection struct {
	OrderID      string
	Version      uint64
	Status       string
	RefundStatus string
	Actions      CustomerActions
	Lines        []CustomerLine
	Timeline     []CustomerStatusEvent
}

type CustomerLine struct {
	ProductName    string
	Quantity       int64
	UnitPricePaise int64
	LineTotalPaise int64
	Status         string
}

type CustomerStatusEvent struct {
	OccurredAt time.Time
	Status     string
}

func ProjectCustomer(order OrderFacts, guards Guards) CustomerProjection {
	if order.Validate() != nil {
		return CustomerProjection{}
	}
	projection := CustomerProjection{
		OrderID:      order.OrderID,
		Version:      order.Version,
		Status:       customerOrderStatus(order.State),
		RefundStatus: customerRefundStatus(order),
		Actions: CustomerActions{
			CanCancel:  guards.CustomerCancelEnabled && cancellationStateEligible(order.State) && order.FirstPickedAt == nil,
			CanReorder: guards.ReorderEnabled,
		},
		Lines:    make([]CustomerLine, 0, len(order.Lines)),
		Timeline: make([]CustomerStatusEvent, 0, len(order.Timeline)),
	}
	for _, line := range order.Lines {
		projection.Lines = append(projection.Lines, CustomerLine{
			ProductName:    line.ProductName,
			Quantity:       line.Quantity,
			UnitPricePaise: line.FrozenUnitPricePaise,
			LineTotalPaise: line.FrozenLineTotalPaise,
			Status:         customerLineStatus(line.State),
		})
	}
	for _, event := range order.Timeline {
		projection.Timeline = append(projection.Timeline, CustomerStatusEvent{
			OccurredAt: event.OccurredAt,
			Status:     customerOrderStatus(event.Next),
		})
	}
	sort.SliceStable(projection.Timeline, func(i, j int) bool {
		return projection.Timeline[i].OccurredAt.Before(projection.Timeline[j].OccurredAt)
	})
	return projection
}

func customerOrderStatus(state OrderState) string {
	switch state {
	case StateAwaitingPayment:
		return "Awaiting payment"
	case StateConfirmed:
		return "Confirmed"
	case StateScheduled:
		return "Scheduled"
	case StatePicking:
		return "Picking"
	case StatePacked:
		return "Packed"
	case StateRiderAccepted:
		return "Rider accepted"
	case StateOutForDelivery:
		return "Out for delivery"
	case StateReadyForPickup:
		return "Ready for pickup"
	case StateDelivered:
		return "Delivered"
	case StateCollected:
		return "Collected"
	case StatePaymentExpired:
		return "Payment expired"
	case StateCancelled:
		return "Cancelled"
	case StateDeliveryFailed:
		return "Delivery failed"
	case StateUnableToFulfil:
		return "Unable to fulfil"
	default:
		return ""
	}
}

func customerRefundStatus(order OrderFacts) string {
	if order.AllocatedRefundPaise > 0 {
		if order.RefundedPaise == order.AllocatedRefundPaise {
			return "Refunded"
		}
		return "Refund pending"
	}
	switch order.RefundState {
	case RefundStatePending, RefundStateFailed:
		return "Refund pending"
	case RefundStateRefunded:
		return "Refunded"
	default:
		return ""
	}
}

func customerLineStatus(state LineState) string {
	switch state {
	case LineStatePending:
		return "Pending"
	case LineStatePicked:
		return "Picked"
	case LineStateUnavailable:
		return "Unavailable"
	default:
		return ""
	}
}
