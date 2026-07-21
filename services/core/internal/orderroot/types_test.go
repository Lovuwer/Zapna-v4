package orderroot

import (
	"math"
	"reflect"
	"testing"

	"github.com/zapna/core/internal/catalog"
)

func TestCheckedPaiseAddOverflow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		a       Paise
		b       Paise
		want    Paise
		wantErr bool
	}{
		{"zero", 0, 0, 0, false},
		{"ordinary", 2500, 500, 3000, false},
		{"negative left", -1, 1, 0, true},
		{"negative right", 1, -1, 0, true},
		{"overflow", Paise(math.MaxInt64), 1, 0, true},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := checkedAddPaise(tt.a, tt.b)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("checkedAddPaise(%d, %d) = (%d, %v), want (%d, error=%t)", tt.a, tt.b, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestCheckedPaiseMultiplyOverflow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		unit     Paise
		quantity Quantity
		want     Paise
		wantErr  bool
	}{
		{"ordinary", 2500, 2, 5000, false},
		{"free", 0, 4, 0, false},
		{"negative unit", -1, 1, 0, true},
		{"zero quantity", 1, 0, 0, true},
		{"negative quantity", 1, -1, 0, true},
		{"overflow", Paise(math.MaxInt64/2 + 1), 2, 0, true},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := checkedMultiplyPaise(tt.unit, tt.quantity)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("checkedMultiplyPaise(%d, %d) = (%d, %v), want (%d, error=%t)", tt.unit, tt.quantity, got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestQuantityMustBePositiveWholePacks(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name    string
		value   Quantity
		wantErr bool
	}{
		{"one pack", 1, false},
		{"maximum", Quantity(math.MaxInt64), false},
		{"zero", 0, true},
		{"negative", -1, true},
	} {
		if err := tt.value.Validate(); (err != nil) != tt.wantErr {
			t.Errorf("%s: Quantity(%d).Validate() error = %v, want error=%t", tt.name, tt.value, err, tt.wantErr)
		}
	}
}

func TestContractValueObjectsHaveExactJSONFields(t *testing.T) {
	t.Parallel()

	if reflect.TypeOf(Paise(0)) != reflect.TypeOf(catalog.Paise(0)) {
		t.Fatal("Paise must remain the catalog.Paise alias")
	}
	tests := []struct {
		value any
		want  []string
	}{
		{Cart{}, []string{"cart_id", "version", "customer_id", "store_id", "outlet_id", "lines", "requires_reconcile"}},
		{CartLine{}, []string{"listing_id", "display_name", "pack_display", "quantity", "selling_price_paise", "mrp_paise,omitempty", "line_subtotal_paise", "catalog_version", "stock_version"}},
		{QuoteBlocker{}, []string{"kind", "refetch_required"}},
		{PaymentMethod{}, []string{"mode", "enabled", "disabled_reason,omitempty"}},
		{PaymentMethods{}, []string{"quote_id", "quote_version", "methods"}},
		{ServiceabilitySnapshot{}, []string{"decision_id", "version", "serviceable", "reason_code,omitempty"}},
		{CheckoutQuote{}, []string{"quote_id", "version", "cart_id", "cart_version", "customer_context_version", "serviceability_version,omitempty", "commercial_revision", "expires_at", "lines", "subtotal_paise", "minimum_subtotal_paise", "minimum_met", "delivery_fee_paise", "free_delivery_threshold_paise", "free_delivery_progress_paise", "total_paise", "fulfilment_mode", "slot_id", "slot_version", "serviceability,omitempty", "payment_methods", "blockers"}},
		{OrderLine{}, []string{"line_id", "listing_id", "display_name", "pack_display", "quantity", "selling_price_paise", "mrp_paise,omitempty", "line_subtotal_paise", "status"}},
		{CustomerActionsView{}, []string{"can_cancel", "can_reorder"}},
		{CustomerTimelineView{}, []string{"occurred_at", "status"}},
		{CustomerLifecycleView{}, []string{"status", "refund_status", "actions", "timeline"}},
		{Order{}, []string{"order_id", "version", "customer_id", "store_id", "outlet_id", "lifecycle", "payment_mode", "fulfilment_mode", "slot_id", "lines", "subtotal_paise", "delivery_fee_paise", "total_paise", "payment_expires_at,omitempty", "created_at"}},
	}
	for _, tt := range tests {
		typ := reflect.TypeOf(tt.value)
		if typ.NumField() != len(tt.want) {
			t.Errorf("%s has %d fields, want %d", typ.Name(), typ.NumField(), len(tt.want))
			continue
		}
		for i, want := range tt.want {
			if got := typ.Field(i).Tag.Get("json"); got != want {
				t.Errorf("%s field %s JSON tag = %q, want %q", typ.Name(), typ.Field(i).Name, got, want)
			}
		}
	}
}
