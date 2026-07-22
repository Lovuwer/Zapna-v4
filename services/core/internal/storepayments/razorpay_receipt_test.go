package storepayments

import (
	"regexp"
	"testing"
)

func TestRazorpayReceiptIsOpaqueDeterministicAndSeparated(t *testing.T) {
	tenantID := "10000000-0000-0000-0000-000000000001"
	storeID := "20000000-0000-0000-0000-000000000002"
	orderID := "30000000-0000-0000-0000-000000000003"

	first, err := GenerateRazorpayReceipt(tenantID, storeID, orderID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateRazorpayReceipt(tenantID, storeID, orderID)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("receipt is not deterministic: %q != %q", first, second)
	}
	if !regexp.MustCompile(`^zpn_[0-9a-f]{32}$`).MatchString(first) || len(first) != 36 {
		t.Fatalf("receipt has unsafe shape %q", first)
	}
	changed, err := GenerateRazorpayReceipt(tenantID, storeID, "30000000-0000-0000-0000-000000000004")
	if err != nil {
		t.Fatal(err)
	}
	if changed == first {
		t.Fatal("different order produced the same receipt")
	}
	if first == "zpn_"+tenantID || first == "zpn_"+storeID || first == "zpn_"+orderID {
		t.Fatal("receipt exposed a raw scope identifier")
	}
}

func TestRazorpayReceiptRejectsInvalidComponents(t *testing.T) {
	validTenant := "10000000-0000-0000-0000-000000000001"
	validStore := "20000000-0000-0000-0000-000000000002"
	validOrder := "30000000-0000-0000-0000-000000000003"
	tests := []struct {
		name     string
		tenantID string
		storeID  string
		orderID  string
	}{
		{name: "empty tenant", tenantID: "", storeID: validStore, orderID: validOrder},
		{name: "invalid store", tenantID: validTenant, storeID: "raw-store", orderID: validOrder},
		{name: "nul order", tenantID: validTenant, storeID: validStore, orderID: validOrder + "\x00suffix"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := GenerateRazorpayReceipt(tt.tenantID, tt.storeID, tt.orderID); err == nil {
				t.Fatal("invalid receipt components accepted")
			}
		})
	}
}

func TestRazorpayOrderNotesContainOnlyOpaqueReceipt(t *testing.T) {
	receipt := "zpn_0123456789abcdef0123456789abcdef"
	notes, err := RazorpayOrderNotes(receipt)
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes["zapna_ref"] != receipt {
		t.Fatalf("unsafe or incomplete notes: %#v", notes)
	}
	if _, err := RazorpayOrderNotes("raw-order-id"); err == nil {
		t.Fatal("non-opaque note accepted")
	}
}

func TestRazorpayRefundIdempotencyIsOpaqueAndStable(t *testing.T) {
	obligationID := "40000000-0000-0000-0000-000000000004"
	first, err := GenerateRazorpayRefundIdempotency(obligationID, 1)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := GenerateRazorpayRefundIdempotency(obligationID, 1)
	if err != nil {
		t.Fatal(err)
	}
	next, err := GenerateRazorpayRefundIdempotency(obligationID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if first != replay || first == next {
		t.Fatalf("unexpected idempotency behavior: first=%q replay=%q next=%q", first, replay, next)
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_-]{10,}$`).MatchString(first) {
		t.Fatalf("idempotency key violates provider shape: %q", first)
	}
	if regexp.MustCompile(`[0-9a-f]{8}-`).MatchString(first) {
		t.Fatalf("idempotency key exposed obligation identity: %q", first)
	}
	for _, attempt := range []int{-1, 0} {
		if _, err := GenerateRazorpayRefundIdempotency(obligationID, attempt); err == nil {
			t.Fatalf("attempt %d accepted", attempt)
		}
	}
}
