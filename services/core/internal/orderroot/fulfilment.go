package orderroot

import (
	"errors"
	"strings"
)

var (
	ErrLifecycleTransition    = errors.New("order.lifecycle_invalid_transition")
	ErrLifecycleActorMismatch = errors.New("order.lifecycle_actor_mismatch")
	ErrLifecycleLineMissing   = errors.New("order.lifecycle_line_missing")
	ErrLifecycleCODMismatch   = errors.New("order.lifecycle_cod_mismatch")
	ErrLifecycleCODRequired   = errors.New("order.lifecycle_cod_required")
)

type OrderStatus string

const (
	OrderStatusConfirmed      OrderStatus = "confirmed"
	OrderStatusScheduled      OrderStatus = "scheduled"
	OrderStatusPicking        OrderStatus = "picking"
	OrderStatusPacked         OrderStatus = "packed"
	OrderStatusRiderClaimed   OrderStatus = "rider_claimed"
	OrderStatusOutForDelivery OrderStatus = "out_for_delivery"
	OrderStatusDelivered      OrderStatus = "delivered"
	OrderStatusCancelled      OrderStatus = "cancelled"
	OrderStatusDeliveryFailed OrderStatus = "delivery_failed"
)

type LineState string

const (
	LineStateReserved    LineState = "reserved"
	LineStatePicked      LineState = "picked"
	LineStateUnavailable LineState = "unavailable"
	LineStateReleased    LineState = "released"
	LineStateFulfilled   LineState = "fulfilled"
)

type PickerTaskState string

const (
	PickerTaskAvailable PickerTaskState = "available"
	PickerTaskClaimed   PickerTaskState = "claimed"
	PickerTaskPacked    PickerTaskState = "packed"
	PickerTaskCancelled PickerTaskState = "cancelled"
)

type DeliveryTaskState string

const (
	DeliveryTaskAvailable      DeliveryTaskState = "available"
	DeliveryTaskClaimed        DeliveryTaskState = "claimed"
	DeliveryTaskPickedUp       DeliveryTaskState = "picked_up"
	DeliveryTaskOutForDelivery DeliveryTaskState = "out_for_delivery"
	DeliveryTaskDelivered      DeliveryTaskState = "delivered"
	DeliveryTaskFailed         DeliveryTaskState = "failed"
)

type LifecycleActionKind string

const (
	ActionPickerClaim     LifecycleActionKind = "picker_claim"
	ActionLinePicked      LifecycleActionKind = "line_picked"
	ActionLineUnavailable LifecycleActionKind = "line_unavailable"
	ActionPack            LifecycleActionKind = "pack"
	ActionRiderClaim      LifecycleActionKind = "rider_claim"
	ActionRiderPickup     LifecycleActionKind = "rider_pickup"
	ActionOutForDelivery  LifecycleActionKind = "out_for_delivery"
	ActionCODCollected    LifecycleActionKind = "cod_collected"
	ActionDelivered       LifecycleActionKind = "delivered"
	ActionDeliveryFailed  LifecycleActionKind = "delivery_failed"
)

type LifecycleLine struct {
	State      LineState
	TotalPaise int64
}

type LifecycleSnapshot struct {
	Status          OrderStatus
	Total           int64
	CODDue          int64
	CODCollected    int64
	Lines           map[string]LifecycleLine
	PickerState     PickerTaskState
	PickerActorID   string
	DeliveryState   DeliveryTaskState
	RiderActorID    string
	DeliveryFailure string
}

type LifecycleAction struct {
	Kind          LifecycleActionKind
	ActorID       string
	LineID        string
	CODPaise      int64
	FailureReason string
}

func ApplyLifecycleAction(
	current LifecycleSnapshot,
	action LifecycleAction,
) (LifecycleSnapshot, error) {
	next := cloneLifecycleSnapshot(current)
	actorID := strings.TrimSpace(action.ActorID)
	if actorID == "" {
		return current, ErrLifecycleActorMismatch
	}

	switch action.Kind {
	case ActionPickerClaim:
		if (next.Status != OrderStatusConfirmed && next.Status != OrderStatusScheduled) ||
			next.PickerState != PickerTaskAvailable {
			return current, ErrLifecycleTransition
		}
		next.Status = OrderStatusPicking
		next.PickerState = PickerTaskClaimed
		next.PickerActorID = actorID
	case ActionLinePicked, ActionLineUnavailable:
		if next.Status != OrderStatusPicking ||
			next.PickerState != PickerTaskClaimed ||
			next.PickerActorID != actorID {
			return current, ErrLifecycleActorMismatch
		}
		line, ok := next.Lines[action.LineID]
		if !ok {
			return current, ErrLifecycleLineMissing
		}
		if line.State != LineStateReserved {
			return current, ErrLifecycleTransition
		}
		if action.Kind == ActionLinePicked {
			line.State = LineStatePicked
		} else {
			line.State = LineStateUnavailable
			next.CODDue -= line.TotalPaise
			if next.CODDue < 0 {
				return current, ErrLifecycleTransition
			}
		}
		next.Lines[action.LineID] = line
		if allLinesUnavailable(next.Lines) {
			next.Status = OrderStatusCancelled
			next.PickerState = PickerTaskCancelled
		}
	case ActionPack:
		if next.Status != OrderStatusPicking ||
			next.PickerState != PickerTaskClaimed ||
			next.PickerActorID != actorID ||
			hasLineState(next.Lines, LineStateReserved) ||
			!hasLineState(next.Lines, LineStatePicked) {
			return current, ErrLifecycleTransition
		}
		next.Status = OrderStatusPacked
		next.PickerState = PickerTaskPacked
		next.DeliveryState = DeliveryTaskAvailable
	case ActionRiderClaim:
		if next.Status != OrderStatusPacked ||
			next.DeliveryState != DeliveryTaskAvailable {
			return current, ErrLifecycleTransition
		}
		next.Status = OrderStatusRiderClaimed
		next.DeliveryState = DeliveryTaskClaimed
		next.RiderActorID = actorID
	case ActionRiderPickup:
		if next.Status != OrderStatusRiderClaimed ||
			next.DeliveryState != DeliveryTaskClaimed ||
			next.RiderActorID != actorID {
			return current, ErrLifecycleActorMismatch
		}
		next.DeliveryState = DeliveryTaskPickedUp
	case ActionOutForDelivery:
		if next.Status != OrderStatusRiderClaimed ||
			next.DeliveryState != DeliveryTaskPickedUp ||
			next.RiderActorID != actorID {
			return current, ErrLifecycleActorMismatch
		}
		next.Status = OrderStatusOutForDelivery
		next.DeliveryState = DeliveryTaskOutForDelivery
	case ActionCODCollected:
		if next.Status != OrderStatusOutForDelivery ||
			next.DeliveryState != DeliveryTaskOutForDelivery ||
			next.RiderActorID != actorID {
			return current, ErrLifecycleActorMismatch
		}
		if action.CODPaise != next.CODDue {
			return current, ErrLifecycleCODMismatch
		}
		next.CODCollected = action.CODPaise
	case ActionDelivered:
		if next.Status != OrderStatusOutForDelivery ||
			next.DeliveryState != DeliveryTaskOutForDelivery ||
			next.RiderActorID != actorID {
			return current, ErrLifecycleActorMismatch
		}
		if next.CODDue > 0 && next.CODCollected != next.CODDue {
			return current, ErrLifecycleCODRequired
		}
		next.Status = OrderStatusDelivered
		next.DeliveryState = DeliveryTaskDelivered
		for lineID, line := range next.Lines {
			if line.State == LineStatePicked {
				line.State = LineStateFulfilled
				next.Lines[lineID] = line
			}
		}
	case ActionDeliveryFailed:
		if next.Status != OrderStatusOutForDelivery ||
			next.DeliveryState != DeliveryTaskOutForDelivery ||
			next.RiderActorID != actorID ||
			!allowedDeliveryFailure(action.FailureReason) {
			return current, ErrLifecycleTransition
		}
		next.Status = OrderStatusDeliveryFailed
		next.DeliveryState = DeliveryTaskFailed
		next.DeliveryFailure = action.FailureReason
	default:
		return current, ErrLifecycleTransition
	}
	return next, nil
}

func cloneLifecycleSnapshot(current LifecycleSnapshot) LifecycleSnapshot {
	next := current
	next.Lines = make(map[string]LifecycleLine, len(current.Lines))
	for lineID, line := range current.Lines {
		next.Lines[lineID] = line
	}
	return next
}

func hasLineState(lines map[string]LifecycleLine, wanted LineState) bool {
	for _, line := range lines {
		if line.State == wanted {
			return true
		}
	}
	return false
}

func allLinesUnavailable(lines map[string]LifecycleLine) bool {
	return len(lines) > 0 && !hasLineState(lines, LineStateReserved) &&
		!hasLineState(lines, LineStatePicked)
}

func allowedDeliveryFailure(reason string) bool {
	switch strings.TrimSpace(reason) {
	case "customer_unavailable", "address_unreachable", "customer_refused":
		return true
	default:
		return false
	}
}
