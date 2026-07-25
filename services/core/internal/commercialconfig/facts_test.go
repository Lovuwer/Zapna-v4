package commercialconfig

import (
	"errors"
	"testing"

	"github.com/zapna/core/internal/tenantscope"
)

func TestFactsValidate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Facts)
		want   error
	}{
		{
			name:   "threshold_equals_minimum",
			mutate: func(*Facts) {},
		},
		{
			name: "invalid_canonical_scope",
			mutate: func(facts *Facts) {
				facts.Scope.TenantID = "not-a-uuid"
			},
			want: ErrInvalidScope,
		},
		{
			name: "version_zero",
			mutate: func(facts *Facts) {
				facts.Version = 0
			},
			want: ErrInvalidVersion,
		},
		{
			name: "minimum_zero",
			mutate: func(facts *Facts) {
				facts.MinimumOrderSubtotalPaise = 0
			},
			want: ErrInvalidMinimumOrderSubtotal,
		},
		{
			name: "negative_delivery_fee",
			mutate: func(facts *Facts) {
				facts.DeliveryFeePaise = -1
			},
			want: ErrInvalidDeliveryFee,
		},
		{
			name: "threshold_below_minimum",
			mutate: func(facts *Facts) {
				facts.FreeDeliverySubtotalThresholdPaise = facts.MinimumOrderSubtotalPaise - 1
			},
			want: ErrInvalidFreeDeliveryThreshold,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			facts := validFacts()
			tt.mutate(&facts)

			if err := facts.Validate(); !errors.Is(err, tt.want) {
				t.Errorf("Validate() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func validFacts() Facts {
	return Facts{
		Scope: tenantscope.Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		Version:                            1,
		MinimumOrderSubtotalPaise:          10_000,
		DeliveryFeePaise:                   500,
		FreeDeliverySubtotalThresholdPaise: 10_000,
	}
}
