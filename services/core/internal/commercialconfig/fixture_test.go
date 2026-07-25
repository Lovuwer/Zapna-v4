package commercialconfig

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/zapna/core/internal/tenantscope"
)

type commercialConfigurationCase struct {
	Name                                    string `json:"name"`
	MinimumOrderSubtotalPaise               Paise  `json:"minimum_order_subtotal_paise"`
	DeliveryFeePaise                        Paise  `json:"delivery_fee_paise"`
	FreeDeliverySubtotalThresholdPaise      Paise  `json:"free_delivery_subtotal_threshold_paise"`
	SubtotalPaise                           Paise  `json:"subtotal_paise"`
	FulfilmentMode                          string `json:"fulfilment_mode"`
	ExpectedAppliedDeliveryFeePaise         *Paise `json:"expected_applied_delivery_fee_paise,omitempty"`
	Valid                                   bool   `json:"valid"`
}

func TestCommercialConfigurationFixture(t *testing.T) {
	file, err := os.Open("testdata/v2_039_commercial_configuration_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	var cases []commercialConfigurationCase
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cases); err != nil {
		t.Fatal(err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		t.Fatalf("fixture has trailing JSON: %v", err)
	}

	names := make(map[string]bool, len(cases))
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Name == "" {
				t.Fatal("fixture case name is empty")
			}
			if names[tc.Name] {
				t.Fatalf("fixture case name %q is duplicated", tc.Name)
			}
			names[tc.Name] = true
			if tc.FulfilmentMode != "delivery" && tc.FulfilmentMode != "pickup" {
				t.Fatalf("fulfilment_mode = %q, want delivery or pickup", tc.FulfilmentMode)
			}
			if tc.SubtotalPaise < 0 {
				t.Fatalf("subtotal_paise = %d, want non-negative", tc.SubtotalPaise)
			}

			err := (Facts{
				Scope: tenantscope.Scope{
					TenantID: "11111111-1111-4111-8111-111111111111",
					StoreID:  "22222222-2222-4222-8222-222222222222",
					OutletID: "33333333-3333-4333-8333-333333333333",
				},
				Version:                            1,
				MinimumOrderSubtotalPaise:          tc.MinimumOrderSubtotalPaise,
				DeliveryFeePaise:                   tc.DeliveryFeePaise,
				FreeDeliverySubtotalThresholdPaise: tc.FreeDeliverySubtotalThresholdPaise,
			}).Validate()
			if (err == nil) != tc.Valid {
				t.Fatalf("Validate() error = %v, valid = %t", err, tc.Valid)
			}
			if tc.Valid && tc.ExpectedAppliedDeliveryFeePaise == nil {
				t.Fatal("valid case has no expected_applied_delivery_fee_paise")
			}
			if !tc.Valid && tc.ExpectedAppliedDeliveryFeePaise != nil {
				t.Fatal("invalid case has expected_applied_delivery_fee_paise")
			}
		})
	}
}

func TestCommercialConfigurationArchitecture(t *testing.T) {
	packages, err := parser.ParseDir(token.NewFileSet(), ".", func(info os.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}

	for filename, file := range packages["commercialconfig"].Files {
		ast.Inspect(file, func(node ast.Node) bool {
			identifier, ok := node.(*ast.Ident)
			if !ok {
				return true
			}
			for _, forbidden := range []string{
				"Calculate",
				"Quote",
				"Discount",
				"Promotion",
				"Coupon",
				"Currency",
				"float32",
				"float64",
			} {
				if strings.Contains(identifier.Name, forbidden) {
					t.Errorf("%s contains forbidden identifier %q", filename, identifier.Name)
				}
			}
			return true
		})
	}
}
