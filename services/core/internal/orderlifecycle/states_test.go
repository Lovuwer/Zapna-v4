package orderlifecycle

import "testing"

func TestOrderStateTerminality(t *testing.T) {
	t.Parallel()

	tests := []struct {
		state OrderState
		want  bool
	}{
		{StateAwaitingPayment, false},
		{StateConfirmed, false},
		{StateScheduled, false},
		{StatePicking, false},
		{StatePacked, false},
		{StateRiderAccepted, false},
		{StateOutForDelivery, false},
		{StateReadyForPickup, false},
		{StateDelivered, true},
		{StateCollected, true},
		{StatePaymentExpired, true},
		{StateCancelled, true},
		{StateDeliveryFailed, true},
		{StateUnableToFulfil, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			t.Parallel()
			if got := tt.state.Terminal(); got != tt.want {
				t.Fatalf("Terminal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanonicalValueVocabularies(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  string
		want string
	}{
		{"line pending", string(LineStatePending), "pending"},
		{"line picked", string(LineStatePicked), "picked"},
		{"line unavailable", string(LineStateUnavailable), "unavailable"},
		{"payment mode razorpay", string(PaymentModeRazorpay), "razorpay"},
		{"payment mode COD", string(PaymentModeCOD), "cod"},
		{"payment mode pickup", string(PaymentModePayAtPickup), "pay_at_pickup"},
		{"fulfilment delivery", string(FulfilmentModeDelivery), "delivery"},
		{"fulfilment pickup", string(FulfilmentModePickup), "pickup"},
		{"payment not required", string(PaymentStateNotRequired), "not_required"},
		{"payment awaiting capture", string(PaymentStateAwaitingCapture), "awaiting_capture"},
		{"payment captured", string(PaymentStateCaptured), "captured"},
		{"payment failed", string(PaymentStateFailed), "failed"},
		{"refund none", string(RefundStateNone), "none"},
		{"refund pending", string(RefundStatePending), "refund_pending"},
		{"refunded", string(RefundStateRefunded), "refunded"},
		{"refund failed", string(RefundStateFailed), "refund_failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Fatalf("value = %q, want %q", tt.got, tt.want)
			}
		})
	}
}
