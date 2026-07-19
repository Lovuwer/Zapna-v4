package orderlifecycle

import (
	"reflect"
	"testing"
)

func TestReorderEligibility(t *testing.T) {
	t.Parallel()
	states := []OrderState{
		StateAwaitingPayment, StateConfirmed, StateScheduled, StatePicking, StatePacked,
		StateRiderAccepted, StateOutForDelivery, StateReadyForPickup, StateDelivered,
		StateCollected, StatePaymentExpired, StateCancelled, StateDeliveryFailed, StateUnableToFulfil,
	}
	for _, state := range states {
		state := state
		t.Run(string(state), func(t *testing.T) {
			t.Parallel()
			order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, state)
			if state == StateAwaitingPayment {
				expires := fulfilmentTestTime()
				order.ExpiresAt = &expires
			}
			got := EvaluateReorder(order, Guards{ReorderEnabled: true})
			want := ReorderDecision{Allowed: true, SourceOrderID: "order-1"}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("EvaluateReorder() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestReorderEligibilityRejectsDisabledGuard(t *testing.T) {
	t.Parallel()
	order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StateDelivered)
	got := EvaluateReorder(order, Guards{})
	want := ReorderDecision{RejectionCode: ProblemActionDisabled}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("EvaluateReorder() = %#v, want %#v", got, want)
	}
}

func TestReorderDecisionPublishesSourceOnly(t *testing.T) {
	t.Parallel()
	typ := reflect.TypeOf(ReorderDecision{})
	var fields []string
	for i := 0; i < typ.NumField(); i++ {
		fields = append(fields, typ.Field(i).Name)
	}
	if want := []string{"Allowed", "RejectionCode", "SourceOrderID"}; !reflect.DeepEqual(fields, want) {
		t.Fatalf("ReorderDecision fields = %v, want %v", fields, want)
	}
}
