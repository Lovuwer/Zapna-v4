package orderlifecycle

import (
	"reflect"
	"testing"
	"time"
)

func TestDecideCustomerCancellation(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)

	tests := []struct {
		name        string
		order       OrderFacts
		wantEffects []Effect
	}{
		{
			name:  "captured prepaid requests policy evaluation",
			order: capturedPaymentTestOrder(),
			wantEffects: []Effect{
				{Kind: EffectReleaseAllStock},
				{Kind: EffectReleaseWindow},
				{Kind: EffectCancelPickingTask},
				{Kind: EffectRequestRefundIntent, RefundTrigger: "customer_cancel_before_first_picked"},
			},
		},
		{
			name:  "uncaptured prepaid has no refund",
			order: paymentTestOrder(now.Add(5 * time.Minute)),
			wantEffects: []Effect{
				{Kind: EffectReleaseAllStock},
				{Kind: EffectReleaseWindow},
				{Kind: EffectCancelPickingTask},
			},
		},
		{
			name:  "COD closes current amount due",
			order: manualPaymentTestOrder(PaymentModeCOD),
			wantEffects: []Effect{
				{Kind: EffectReleaseAllStock},
				{Kind: EffectReleaseWindow},
				{Kind: EffectCancelPickingTask},
				{Kind: EffectDecreaseAmountDue, AmountPaise: 2500},
			},
		},
		{
			name:  "pay at pickup closes current amount due",
			order: manualPaymentTestOrder(PaymentModePayAtPickup),
			wantEffects: []Effect{
				{Kind: EffectReleaseAllStock},
				{Kind: EffectReleaseWindow},
				{Kind: EffectCancelPickingTask},
				{Kind: EffectDecreaseAmountDue, AmountPaise: 2500},
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := DecideCancellation(tt.order, CancellationCommand{
				Meta:   paymentTestMeta(tt.order, now, false),
				Guards: Guards{CustomerCancelEnabled: true},
			})
			if !got.Accepted || got.NextState != StateCancelled ||
				!reflect.DeepEqual(got.Effects, tt.wantEffects) ||
				len(got.Timeline) != 1 || got.Timeline[0] != (StateTransition{
				Previous: tt.order.State,
				Next:     StateCancelled,
				Reason:   "customer.cancelled",
			}) {
				t.Fatalf("DecideCancellation() = %#v", got)
			}
			next := applyPaymentTestDecision(tt.order, got)
			if next.State != StateCancelled || next.WindowBooked || next.PickerTaskExists {
				t.Fatalf("next snapshot = %#v", next)
			}
			if tt.order.PaymentMode != PaymentModeRazorpay && next.AmountDuePaise != 0 {
				t.Fatalf("amount due = %d, want 0", next.AmountDuePaise)
			}
		})
	}
}

func TestDecideCustomerCancellationRejects(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)
	valid := capturedPaymentTestOrder()
	firstPickedAt := now.Add(-time.Second)

	tests := []struct {
		name   string
		order  OrderFacts
		meta   FactMetadata
		guards Guards
		code   string
	}{
		{
			name:   "disabled guard",
			order:  valid,
			meta:   paymentTestMeta(valid, now, false),
			guards: Guards{},
			code:   ProblemActionDisabled,
		},
		{
			name: "first picked closes window",
			order: func() OrderFacts {
				order := valid
				order.State = StatePicking
				order.FirstPickedAt = &firstPickedAt
				return order
			}(),
			meta: func() FactMetadata {
				order := valid
				order.State = StatePicking
				order.FirstPickedAt = &firstPickedAt
				return paymentTestMeta(order, now, false)
			}(),
			guards: Guards{CustomerCancelEnabled: true},
			code:   ProblemCancellationWindowClosed,
		},
		{
			name: "terminal order",
			order: func() OrderFacts {
				order := valid
				order.State = StateDelivered
				return order
			}(),
			meta: func() FactMetadata {
				order := valid
				order.State = StateDelivered
				return paymentTestMeta(order, now, false)
			}(),
			guards: Guards{CustomerCancelEnabled: true},
			code:   ProblemStateInvalidTransition,
		},
		{
			name:  "stale version",
			order: valid,
			meta: func() FactMetadata {
				meta := paymentTestMeta(valid, now, false)
				meta.ExpectedOrderVersion++
				return meta
			}(),
			guards: Guards{CustomerCancelEnabled: true},
			code:   ProblemObjectVersionConflict,
		},
		{
			name: "invalid manual payment projection",
			order: func() OrderFacts {
				order := manualPaymentTestOrder(PaymentModeCOD)
				order.PaymentState = PaymentStateCaptured
				order.CapturedPaise = order.FrozenTotalPaise
				return order
			}(),
			meta: func() FactMetadata {
				order := manualPaymentTestOrder(PaymentModeCOD)
				order.PaymentState = PaymentStateCaptured
				order.CapturedPaise = order.FrozenTotalPaise
				return paymentTestMeta(order, now, false)
			}(),
			guards: Guards{CustomerCancelEnabled: true},
			code:   ProblemRequestValidationFailed,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := DecideCancellation(tt.order, CancellationCommand{Meta: tt.meta, Guards: tt.guards})
			if got.Accepted || got.RejectionCode != tt.code || len(got.Effects) != 0 {
				t.Fatalf("DecideCancellation() = %#v, want rejection %q", got, tt.code)
			}
		})
	}
}

func TestDecideCustomerCancellationOmitsNonexistentResources(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)
	order := capturedPaymentTestOrder()
	order.WindowBooked = false
	order.PickerTaskExists = false

	got := DecideCancellation(order, CancellationCommand{
		Meta:   paymentTestMeta(order, now, false),
		Guards: Guards{CustomerCancelEnabled: true},
	})

	want := []Effect{
		{Kind: EffectReleaseAllStock},
		{Kind: EffectRequestRefundIntent, RefundTrigger: "customer_cancel_before_first_picked"},
	}
	if !reflect.DeepEqual(got.Effects, want) {
		t.Fatalf("effects = %#v, want %#v", got.Effects, want)
	}
}

func manualPaymentTestOrder(mode PaymentMode) OrderFacts {
	order := capturedPaymentTestOrder()
	order.PaymentMode = mode
	order.PaymentState = PaymentStateNotRequired
	order.CapturedPaise = 0
	order.AllocatedRefundPaise = 0
	return order
}
