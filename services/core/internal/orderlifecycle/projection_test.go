package orderlifecycle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestCustomerProjectionStatusLabels(t *testing.T) {
	t.Parallel()
	tests := []struct {
		state OrderState
		label string
	}{
		{StateAwaitingPayment, "Awaiting payment"},
		{StateConfirmed, "Confirmed"},
		{StateScheduled, "Scheduled"},
		{StatePicking, "Picking"},
		{StatePacked, "Packed"},
		{StateRiderAccepted, "Rider accepted"},
		{StateOutForDelivery, "Out for delivery"},
		{StateReadyForPickup, "Ready for pickup"},
		{StateDelivered, "Delivered"},
		{StateCollected, "Collected"},
		{StatePaymentExpired, "Payment expired"},
		{StateCancelled, "Cancelled"},
		{StateDeliveryFailed, "Delivery failed"},
		{StateUnableToFulfil, "Unable to fulfil"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(string(tt.state), func(t *testing.T) {
			t.Parallel()
			order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, tt.state)
			if tt.state == StateAwaitingPayment {
				expires := fulfilmentTestTime().Add(time.Minute)
				order.ExpiresAt = &expires
			}
			got := ProjectCustomer(order, Guards{})
			if got.Status != tt.label {
				t.Fatalf("status = %q, want %q", got.Status, tt.label)
			}
		})
	}
}

func TestCustomerProjection(t *testing.T) {
	t.Parallel()
	now := fulfilmentTestTime()
	firstPicked := now.Add(-3 * time.Minute)
	order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StatePicking)
	order.FirstPickedAt = &firstPicked
	order.RefundState = RefundStatePending
	order.AllocatedRefundPaise = 1000
	order.Timeline = []StatusEventFacts{
		{OccurredAt: now.Add(-time.Minute), Previous: StateScheduled, Next: StatePicking, Reason: "internal picker 7"},
		{OccurredAt: now.Add(-5 * time.Minute), Previous: StateConfirmed, Next: StateScheduled, Reason: "internal payment attempt"},
	}

	got := ProjectCustomer(order, Guards{CustomerCancelEnabled: true, ReorderEnabled: true})
	want := CustomerProjection{
		OrderID:      "order-1",
		Version:      7,
		Status:       "Picking",
		RefundStatus: "Refund pending",
		Actions:      CustomerActions{CanReorder: true},
		Lines: []CustomerLine{{
			ProductName:    "Whole milk",
			Quantity:       2,
			UnitPricePaise: 1000,
			LineTotalPaise: 2000,
			Status:         "Picked",
		}},
		Timeline: []CustomerStatusEvent{
			{OccurredAt: now.Add(-5 * time.Minute), Status: "Scheduled"},
			{OccurredAt: now.Add(-time.Minute), Status: "Picking"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ProjectCustomer() = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(order.Timeline[0].Reason, "internal picker 7") {
		t.Fatal("ProjectCustomer mutated input timeline")
	}
}

func TestCustomerProjectionActionsAndRefunds(t *testing.T) {
	t.Parallel()
	order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StateScheduled)
	if got := ProjectCustomer(order, Guards{CustomerCancelEnabled: true}); !got.Actions.CanCancel {
		t.Fatalf("CanCancel = false for enabled pre-pick order")
	}
	if got := ProjectCustomer(order, Guards{}); got.Actions.CanCancel || got.Actions.CanReorder {
		t.Fatalf("disabled actions = %#v", got.Actions)
	}
	order.State = StateDelivered
	if got := ProjectCustomer(order, Guards{CustomerCancelEnabled: true}); got.Actions.CanCancel {
		t.Fatalf("terminal CanCancel = true")
	}
	order.RefundState = RefundStateRefunded
	order.CapturedPaise = order.FrozenTotalPaise
	order.AllocatedRefundPaise = 1000
	order.RefundedPaise = 1000
	if got := ProjectCustomer(order, Guards{}); got.RefundStatus != "Refunded" || got.Status != "Delivered" {
		t.Fatalf("orthogonal statuses = %#v", got)
	}
	order.AllocatedRefundPaise = 2000
	if got := ProjectCustomer(order, Guards{}); got.RefundStatus != "Refund pending" {
		t.Fatalf("new allocation after prior success refund label = %q", got.RefundStatus)
	}
	order.AllocatedRefundPaise = 0
	order.RefundedPaise = 0
	for _, stale := range []RefundState{RefundStatePending, RefundStateRefunded, RefundStateFailed} {
		order.RefundState = stale
		if got := ProjectCustomer(order, Guards{}); got.RefundStatus != "" {
			t.Fatalf("zero allocation with stale %s label = %q", stale, got.RefundStatus)
		}
	}
}

func TestCustomerProjectionFailedRefundRemainsPending(t *testing.T) {
	t.Parallel()
	order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StateDelivered)
	order.RefundState = RefundStateFailed
	order.AllocatedRefundPaise = 2000
	order.RefundedPaise = 1000

	if got := ProjectCustomer(order, Guards{}); got.RefundStatus != "Refund pending" {
		t.Fatalf("failed incomplete refund label = %q, want Refund pending", got.RefundStatus)
	}
}

func TestCustomerProjectionCancellationParity(t *testing.T) {
	t.Parallel()
	states := []OrderState{
		StateAwaitingPayment,
		StateConfirmed,
		StateScheduled,
		StatePicking,
		StatePacked,
		StateRiderAccepted,
		StateOutForDelivery,
		StateReadyForPickup,
		StateDelivered,
		StateCollected,
		StatePaymentExpired,
		StateCancelled,
		StateDeliveryFailed,
		StateUnableToFulfil,
	}
	allowed := map[OrderState]bool{
		StateAwaitingPayment: true,
		StateConfirmed:       true,
		StateScheduled:       true,
		StatePicking:         true,
	}
	now := fulfilmentTestTime()

	for _, state := range states {
		state := state
		t.Run(string(state), func(t *testing.T) {
			t.Parallel()
			order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, state)
			if state == StateAwaitingPayment {
				expires := now.Add(time.Minute)
				order.ExpiresAt = &expires
				order.PaymentState = PaymentStateAwaitingCapture
				order.CapturedPaise = 0
			}
			got := ProjectCustomer(order, Guards{CustomerCancelEnabled: true})
			decision := DecideCancellation(order, CancellationCommand{
				Meta:   fulfilmentMeta(order, "customer", now),
				Guards: Guards{CustomerCancelEnabled: true},
			})
			if got.Actions.CanCancel != decision.Accepted || got.Actions.CanCancel != allowed[state] {
				t.Fatalf("CanCancel(%s) = %t, cancellation accepted = %t, want %t",
					state, got.Actions.CanCancel, decision.Accepted, allowed[state])
			}
			if disabled := ProjectCustomer(order, Guards{}); disabled.Actions.CanCancel {
				t.Fatalf("disabled CanCancel(%s) = true", state)
			}
		})
	}

	firstPicked := now.Add(-time.Second)
	order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StatePicking)
	order.FirstPickedAt = &firstPicked
	if got := ProjectCustomer(order, Guards{CustomerCancelEnabled: true}); got.Actions.CanCancel {
		t.Fatal("CanCancel = true after first Picked")
	}
}

func TestCustomerProjectionHasOnlySafeFields(t *testing.T) {
	t.Parallel()
	assertFields := func(value any, want []string) {
		t.Helper()
		typ := reflect.TypeOf(value)
		var got []string
		for i := 0; i < typ.NumField(); i++ {
			got = append(got, typ.Field(i).Name)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s fields = %v, want %v", typ.Name(), got, want)
		}
	}
	assertFields(CustomerProjection{}, []string{"OrderID", "Version", "Status", "RefundStatus", "Actions", "Lines", "Timeline"})
	assertFields(CustomerLine{}, []string{"ProductName", "Quantity", "UnitPricePaise", "LineTotalPaise", "Status"})
	assertFields(CustomerStatusEvent{}, []string{"OccurredAt", "Status"})
}

func TestCustomerProjectionFixture(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join("testdata", "fulfilment", "customer_projection.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		State                OrderState  `json:"state"`
		Refund               RefundState `json:"refund_state"`
		AllocatedRefundPaise int64       `json:"allocated_refund_paise"`
		RefundedPaise        int64       `json:"refunded_paise"`
		Status               string      `json:"status"`
		RefundStatus         string      `json:"refund_status"`
		CanCancel            bool        `json:"can_cancel"`
		CanReorder           bool        `json:"can_reorder"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, fixture.State)
	order.RefundState = fixture.Refund
	order.AllocatedRefundPaise = fixture.AllocatedRefundPaise
	order.RefundedPaise = fixture.RefundedPaise
	got := ProjectCustomer(order, Guards{CustomerCancelEnabled: true, ReorderEnabled: true})
	if got.Status != fixture.Status || got.RefundStatus != fixture.RefundStatus ||
		got.Actions.CanCancel != fixture.CanCancel || got.Actions.CanReorder != fixture.CanReorder {
		t.Fatalf("ProjectCustomer() = %#v", got)
	}
}
