package storepayments

import (
	"context"
	"os"
	"strings"
	"testing"
)

type deterministicRazorpayFake struct {
	createOrderResult        ProviderResult[RazorpayOrder]
	findOrdersResult         ProviderResult[[]RazorpayOrder]
	fetchOrderPaymentsResult ProviderResult[[]RazorpayPayment]
	fetchPaymentResult       ProviderResult[RazorpayPayment]
	createRefundResult       ProviderResult[RazorpayRefund]
	fetchRefundResult        ProviderResult[RazorpayRefund]
}

func (fake deterministicRazorpayFake) CreateOrder(context.Context, RazorpayCreateOrderRequest) ProviderResult[RazorpayOrder] {
	return fake.createOrderResult
}

func (fake deterministicRazorpayFake) FindOrdersByReceipt(context.Context, RazorpayFindOrdersRequest) ProviderResult[[]RazorpayOrder] {
	return fake.findOrdersResult
}

func (fake deterministicRazorpayFake) FetchOrderPayments(context.Context, RazorpayFetchOrderPaymentsRequest) ProviderResult[[]RazorpayPayment] {
	return fake.fetchOrderPaymentsResult
}

func (fake deterministicRazorpayFake) FetchPayment(context.Context, RazorpayFetchPaymentRequest) ProviderResult[RazorpayPayment] {
	return fake.fetchPaymentResult
}

func (fake deterministicRazorpayFake) CreateRefund(context.Context, RazorpayCreateRefundRequest) ProviderResult[RazorpayRefund] {
	return fake.createRefundResult
}

func (fake deterministicRazorpayFake) FetchRefund(context.Context, RazorpayFetchRefundRequest) ProviderResult[RazorpayRefund] {
	return fake.fetchRefundResult
}

func TestRazorpayFakeImplementsNarrowDeterministicPort(t *testing.T) {
	expected := ProviderResult[RazorpayOrder]{
		Kind:        VerifiedResult,
		Operation:   RazorpayOperationCreateOrder,
		RequestID:   "50000000-0000-0000-0000-000000000005",
		StatusClass: "2xx",
		Value: RazorpayOrder{
			ID:                 "order_safe",
			ProviderAccountRef: "acct_test",
			AmountPaise:        12500,
			Currency:           CurrencyINR,
			Receipt:            "zpn_0123456789abcdef0123456789abcdef",
			Status:             RazorpayOrderCreated,
		},
	}
	var client RazorpayClient = deterministicRazorpayFake{createOrderResult: expected}
	got := client.CreateOrder(context.Background(), RazorpayCreateOrderRequest{})
	if got != expected {
		t.Fatalf("fake result changed: got %+v want %+v", got, expected)
	}
}

func TestRazorpayPortHasNoDatabaseOrRuntimeDependency(t *testing.T) {
	for _, file := range []string{"razorpay.go", "razorpay_http.go", "razorpay_signature.go", "razorpay_receipt.go"} {
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(body)
		for _, forbidden := range []string{"internal/db", "pgx", "sql.Tx", "PhonePe", "featureflag"} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("%s contains forbidden adapter dependency %q", file, forbidden)
			}
		}
	}
}

var _ RazorpayClient = deterministicRazorpayFake{}
