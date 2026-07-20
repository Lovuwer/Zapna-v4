package storepayments

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func TestRazorpayCheckoutSignatureUsesServerStoredOrder(t *testing.T) {
	secret := []byte("test-secret-not-a-live-credential")
	orderID := "order_safe_test_123"
	paymentID := "pay_safe_test_456"
	signature := testHMAC(secret, []byte(orderID+"|"+paymentID))

	if err := VerifyRazorpayCheckoutSignature(orderID, paymentID, signature, secret); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := VerifyRazorpayCheckoutSignature("order_callback_untrusted", paymentID, signature, secret); !errors.Is(err, ErrRazorpaySignatureInvalid) {
		t.Fatalf("callback order substitution must fail generically: %v", err)
	}
}

func TestRazorpayCheckoutSignatureRejectsMalformedInputGenerically(t *testing.T) {
	secret := []byte("test-secret-not-a-live-credential")
	tests := []struct {
		name      string
		orderID   string
		paymentID string
		signature string
		secret    []byte
	}{
		{name: "missing", orderID: "order_safe", paymentID: "pay_safe", secret: secret},
		{name: "short", orderID: "order_safe", paymentID: "pay_safe", signature: "abcd", secret: secret},
		{name: "non hex", orderID: "order_safe", paymentID: "pay_safe", signature: strings.Repeat("z", 64), secret: secret},
		{name: "oversized", orderID: "order_safe", paymentID: "pay_safe", signature: strings.Repeat("a", 66), secret: secret},
		{name: "unsafe order", orderID: "order|injected", paymentID: "pay_safe", signature: strings.Repeat("a", 64), secret: secret},
		{name: "missing secret", orderID: "order_safe", paymentID: "pay_safe", signature: strings.Repeat("a", 64)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := VerifyRazorpayCheckoutSignature(tt.orderID, tt.paymentID, tt.signature, tt.secret)
			if !errors.Is(err, ErrRazorpaySignatureInvalid) || err.Error() != ErrRazorpaySignatureInvalid.Error() {
				t.Fatalf("expected one generic error, got %v", err)
			}
		})
	}
}

func TestRazorpayWebhookSignatureUsesExactBoundedBody(t *testing.T) {
	secret := []byte("test-webhook-secret-not-live")
	raw := []byte(`{"event":"payment.captured","contains":["payment"]}`)
	signature := testHMAC(secret, raw)

	if err := VerifyRazorpayWebhookSignature(raw, signature, secret, 1024); err != nil {
		t.Fatalf("valid webhook signature rejected: %v", err)
	}
	mutated := append(append([]byte(nil), raw...), '\n')
	if err := VerifyRazorpayWebhookSignature(mutated, signature, secret, 1024); !errors.Is(err, ErrRazorpaySignatureInvalid) {
		t.Fatalf("mutated raw body accepted: %v", err)
	}
	if err := VerifyRazorpayWebhookSignature(raw, signature, secret, int64(len(raw)-1)); !errors.Is(err, ErrRazorpaySignatureInvalid) {
		t.Fatalf("oversized body accepted: %v", err)
	}
}

func testHMAC(secret, message []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(message)
	return hex.EncodeToString(mac.Sum(nil))
}
