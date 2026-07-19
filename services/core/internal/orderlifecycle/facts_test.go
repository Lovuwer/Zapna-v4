package orderlifecycle

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func validOrderFacts() OrderFacts {
	expiresAt := time.Date(2026, 7, 19, 10, 10, 0, 0, time.UTC)
	return OrderFacts{
		OrderID:                "order-1",
		Version:                1,
		State:                  StateAwaitingPayment,
		PaymentMode:            PaymentModeRazorpay,
		PaymentState:           PaymentStateAwaitingCapture,
		RefundState:            RefundStateNone,
		FulfilmentMode:         FulfilmentModeDelivery,
		ExpiresAt:              &expiresAt,
		PickingReleaseAt:       time.Date(2026, 7, 19, 10, 30, 0, 0, time.UTC),
		WindowBooked:           true,
		FrozenTotalPaise:       15_000,
		FrozenDeliveryFeePaise: 500,
		AmountDuePaise:         15_000,
		Lines: []LineFacts{{
			LineID:               "line-1",
			ProductName:          "Rice",
			Revision:             1,
			State:                LineStatePending,
			Quantity:             2,
			FrozenUnitPricePaise: 7_250,
			FrozenLineTotalPaise: 14_500,
		}},
	}
}

func TestOrderFactsValidateAcceptsValidFacts(t *testing.T) {
	t.Parallel()

	if err := validOrderFacts().Validate(); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
}

func TestOrderFactsValidateRejectsInvalidMoney(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*OrderFacts)
		want   string
	}{
		{"negative frozen total", func(f *OrderFacts) { f.FrozenTotalPaise = -1 }, "frozen total"},
		{"negative delivery fee", func(f *OrderFacts) { f.FrozenDeliveryFeePaise = -1 }, "delivery fee"},
		{"negative amount due", func(f *OrderFacts) { f.AmountDuePaise = -1 }, "amount due"},
		{"negative captured", func(f *OrderFacts) { f.CapturedPaise = -1 }, "captured"},
		{"negative allocated refund", func(f *OrderFacts) { f.AllocatedRefundPaise = -1 }, "allocated refund"},
		{"negative refunded", func(f *OrderFacts) { f.RefundedPaise = -1 }, "refunded"},
		{"negative unit price", func(f *OrderFacts) { f.Lines[0].FrozenUnitPricePaise = -1 }, "unit price"},
		{"negative line total", func(f *OrderFacts) { f.Lines[0].FrozenLineTotalPaise = -1 }, "line total"},
		{"overallocated refund", func(f *OrderFacts) {
			f.CapturedPaise = 10_000
			f.AllocatedRefundPaise = 10_001
		}, "exceeds captured"},
		{"refunded above allocation", func(f *OrderFacts) {
			f.CapturedPaise = 10_000
			f.AllocatedRefundPaise = 5_000
			f.RefundedPaise = 5_001
		}, "refunded"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			facts := validOrderFacts()
			tt.mutate(&facts)
			err := facts.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() error = %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestOrderFactsValidateRejectsInvalidLines(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*OrderFacts)
		want   string
	}{
		{"empty line ID", func(f *OrderFacts) { f.Lines[0].LineID = "" }, "line ID"},
		{"duplicate line ID", func(f *OrderFacts) { f.Lines = append(f.Lines, f.Lines[0]) }, "duplicate"},
		{"zero quantity", func(f *OrderFacts) { f.Lines[0].Quantity = 0 }, "quantity"},
		{"negative quantity", func(f *OrderFacts) { f.Lines[0].Quantity = -1 }, "quantity"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			facts := validOrderFacts()
			tt.mutate(&facts)
			err := facts.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() error = %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestOrderFactsValidateRequiresAwaitingPaymentExpiry(t *testing.T) {
	t.Parallel()

	facts := validOrderFacts()
	facts.ExpiresAt = nil
	if err := facts.Validate(); err == nil || !strings.Contains(err.Error(), "expiry") {
		t.Fatalf("Validate() error = %v, want expiry error", err)
	}
}

func TestOrderFactsValidateRejectsInvalidShapes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*OrderFacts)
		want   string
	}{
		{"unknown order state", func(f *OrderFacts) { f.State = "unknown" }, "order state"},
		{"unknown payment mode", func(f *OrderFacts) { f.PaymentMode = "unknown" }, "payment mode"},
		{"unknown payment state", func(f *OrderFacts) { f.PaymentState = "unknown" }, "payment state"},
		{"unknown refund state", func(f *OrderFacts) { f.RefundState = "unknown" }, "refund state"},
		{"unknown fulfilment mode", func(f *OrderFacts) { f.FulfilmentMode = "unknown" }, "fulfilment mode"},
		{"no lines", func(f *OrderFacts) { f.Lines = nil }, "line is required"},
		{"zero line revision", func(f *OrderFacts) { f.Lines[0].Revision = 0 }, "revision"},
		{"unknown line state", func(f *OrderFacts) { f.Lines[0].State = "unknown" }, "line state"},
		{"zero awaiting payment expiry", func(f *OrderFacts) {
			zero := time.Time{}
			f.ExpiresAt = &zero
		}, "expiry"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			facts := validOrderFacts()
			tt.mutate(&facts)
			err := facts.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() error = %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestOrderFactsExposeNoRawPIIFields(t *testing.T) {
	t.Parallel()

	disallowed := []string{"phone", "address", "email", "otp", "token", "provider"}
	for _, typ := range []reflect.Type{reflect.TypeOf(OrderFacts{}), reflect.TypeOf(LineFacts{}), reflect.TypeOf(StatusEventFacts{})} {
		for i := 0; i < typ.NumField(); i++ {
			name := strings.ToLower(typ.Field(i).Name)
			for _, fragment := range disallowed {
				if strings.Contains(name, fragment) {
					t.Errorf("%s exposes disallowed field %s", typ.Name(), typ.Field(i).Name)
				}
			}
		}
	}
}
