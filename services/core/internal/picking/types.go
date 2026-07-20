package picking

import "time"

type TaskStatus string

const (
	TaskStatusAvailable      TaskStatus = "available"
	TaskStatusClaimed        TaskStatus = "claimed"
	TaskStatusPicking        TaskStatus = "picking"
	TaskStatusPacked         TaskStatus = "packed"
	TaskStatusReadyForPickup TaskStatus = "ready_for_pickup"
	TaskStatusCollected      TaskStatus = "collected"
	TaskStatusCancelled      TaskStatus = "cancelled"
)

func (status TaskStatus) Valid() bool {
	switch status {
	case TaskStatusAvailable, TaskStatusClaimed, TaskStatusPicking, TaskStatusPacked,
		TaskStatusReadyForPickup, TaskStatusCollected, TaskStatusCancelled:
		return true
	default:
		return false
	}
}

type FulfilmentMode string

const (
	FulfilmentDelivery FulfilmentMode = "delivery"
	FulfilmentPickup   FulfilmentMode = "pickup"
)

func (mode FulfilmentMode) Valid() bool {
	return mode == FulfilmentDelivery || mode == FulfilmentPickup
}

type TaskCommandKind string

const (
	TaskCommandClaim  TaskCommandKind = "claim"
	TaskCommandCancel TaskCommandKind = "cancel"
)

func (kind TaskCommandKind) Valid() bool {
	return kind == TaskCommandClaim || kind == TaskCommandCancel
}

type ActionKind string

const (
	ActionPicked          ActionKind = "picked"
	ActionUnavailable     ActionKind = "unavailable"
	ActionPacked          ActionKind = "packed"
	ActionPaymentReceived ActionKind = "payment_received"
	ActionCollected       ActionKind = "collected"
)

func (kind ActionKind) Valid() bool {
	switch kind {
	case ActionPicked, ActionUnavailable, ActionPacked, ActionPaymentReceived, ActionCollected:
		return true
	default:
		return false
	}
}

type TaskEventType string

const (
	TaskEventClaimed   TaskEventType = "picking.task.claimed"
	TaskEventStarted   TaskEventType = "picking.task.started"
	TaskEventCancelled TaskEventType = "picking.task.cancelled"
)

func (eventType TaskEventType) Valid() bool {
	switch eventType {
	case TaskEventClaimed, TaskEventStarted, TaskEventCancelled:
		return true
	default:
		return false
	}
}

type FactType string

const (
	FactTaskClaimed          FactType = "picker.task.claimed"
	FactTaskCancelled        FactType = "picker.task.cancelled"
	FactLinePicked           FactType = "picker.line.picked"
	FactLineUnavailable      FactType = "picker.line.unavailable"
	FactOrderPacked          FactType = "picker.order.packed"
	FactDeliveryHandoffReady FactType = "picker.delivery.handoff_ready"
	FactPickupReady          FactType = "picker.pickup.ready"
	FactPickupPayment        FactType = "picker.pickup.payment_received"
	FactPickupCollected      FactType = "picker.pickup.collected"
)

func (factType FactType) Valid() bool {
	switch factType {
	case FactTaskClaimed, FactTaskCancelled, FactLinePicked, FactLineUnavailable,
		FactOrderPacked, FactDeliveryHandoffReady, FactPickupReady,
		FactPickupPayment, FactPickupCollected:
		return true
	default:
		return false
	}
}

type TaskState struct {
	TenantID         string         `json:"tenant_id"`
	OutletID         string         `json:"outlet_id"`
	OrderID          string         `json:"order_id"`
	TaskID           string         `json:"task_id"`
	AssignedPickerID string         `json:"assigned_picker_id,omitempty"`
	Status           TaskStatus     `json:"status"`
	FulfilmentMode   FulfilmentMode `json:"fulfilment_mode"`
	PickingReleaseAt time.Time      `json:"picking_release_at"`
	Version          int64          `json:"version"`
}

type Task = TaskState

type TaskCommand struct {
	Kind            TaskCommandKind `json:"kind"`
	PickerID        string          `json:"picker_id,omitempty"`
	ExpectedVersion int64           `json:"expected_version"`
	OccurredAt      time.Time       `json:"occurred_at"`
	// IsReplay is set only by the transaction owner's matching idempotency record.
	IsReplay bool `json:"-"`
}

type Action struct {
	Kind            ActionKind `json:"kind"`
	PickerID        string     `json:"picker_id"`
	LineID          string     `json:"line_id,omitempty"`
	ExpectedVersion int64      `json:"expected_version"`
	OccurredAt      time.Time  `json:"occurred_at"`
}

type TaskEvent struct {
	Type            TaskEventType  `json:"type"`
	Sequence        int            `json:"sequence"`
	TenantID        string         `json:"tenant_id"`
	OutletID        string         `json:"outlet_id"`
	OrderID         string         `json:"order_id"`
	TaskID          string         `json:"task_id"`
	LineID          string         `json:"line_id,omitempty"`
	PickerID        string         `json:"picker_id,omitempty"`
	ExpectedVersion int64          `json:"expected_version"`
	ResultVersion   int64          `json:"result_version"`
	OccurredAt      time.Time      `json:"occurred_at"`
	FulfilmentMode  FulfilmentMode `json:"fulfilment_mode"`
}

type Fact struct {
	Type            FactType       `json:"type"`
	TenantID        string         `json:"tenant_id"`
	OutletID        string         `json:"outlet_id"`
	OrderID         string         `json:"order_id"`
	TaskID          string         `json:"task_id"`
	LineID          string         `json:"line_id,omitempty"`
	PickerID        string         `json:"picker_id,omitempty"`
	ExpectedVersion int64          `json:"expected_version"`
	ResultVersion   int64          `json:"result_version"`
	OccurredAt      time.Time      `json:"occurred_at"`
	FulfilmentMode  FulfilmentMode `json:"fulfilment_mode"`
}

type TaskDecision struct {
	NextState TaskState   `json:"next_state"`
	Events    []TaskEvent `json:"events,omitempty"`
	Facts     []Fact      `json:"facts,omitempty"`
	Replay    bool        `json:"replay,omitempty"`
}

type PickingInput struct {
	Kind            ActionKind     `json:"kind"`
	TenantID        string         `json:"tenant_id"`
	OutletID        string         `json:"outlet_id"`
	OrderID         string         `json:"order_id"`
	TaskID          string         `json:"task_id"`
	LineID          string         `json:"line_id,omitempty"`
	PickerID        string         `json:"picker_id"`
	ExpectedVersion int64          `json:"expected_version"`
	OccurredAt      time.Time      `json:"occurred_at"`
	FulfilmentMode  FulfilmentMode `json:"fulfilment_mode"`
}

type QueueItem struct {
	TenantID         string         `json:"tenant_id"`
	OutletID         string         `json:"outlet_id"`
	OrderID          string         `json:"order_id"`
	TaskID           string         `json:"task_id"`
	FulfilmentMode   FulfilmentMode `json:"fulfilment_mode"`
	PickingReleaseAt time.Time      `json:"picking_release_at"`
	Version          int64          `json:"version"`
	Cursor           string         `json:"cursor"`
}
