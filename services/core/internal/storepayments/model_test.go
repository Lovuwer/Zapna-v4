package storepayments

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestPaymentStatesAndTransitions(t *testing.T) {
	states := []PaymentState{
		PaymentProviderOrderSubmitted,
		PaymentProviderOrderCreated,
		PaymentCheckoutPending,
		PaymentProviderOrderUnknown,
		PaymentVerifiedPaid,
		PaymentVerifiedFailed,
		PaymentExpired,
		PaymentManualReview,
	}
	for _, state := range states {
		if !state.Valid() {
			t.Fatalf("state %q must be valid", state)
		}
	}
	if PaymentState("captured").Valid() {
		t.Fatal("non-canonical state must be rejected")
	}

	allowed := [][2]PaymentState{
		{PaymentProviderOrderSubmitted, PaymentProviderOrderCreated},
		{PaymentProviderOrderSubmitted, PaymentProviderOrderUnknown},
		{PaymentProviderOrderUnknown, PaymentProviderOrderCreated},
		{PaymentProviderOrderUnknown, PaymentVerifiedFailed},
		{PaymentProviderOrderUnknown, PaymentManualReview},
		{PaymentProviderOrderCreated, PaymentCheckoutPending},
		{PaymentCheckoutPending, PaymentVerifiedPaid},
		{PaymentCheckoutPending, PaymentExpired},
		{PaymentCheckoutPending, PaymentManualReview},
	}
	for _, transition := range allowed {
		if !CanTransitionPayment(transition[0], transition[1]) {
			t.Fatalf("expected transition %s -> %s", transition[0], transition[1])
		}
	}
	if CanTransitionPayment(PaymentVerifiedPaid, PaymentCheckoutPending) {
		t.Fatal("terminal paid state must not regress")
	}
	if !CanTransitionPayment(PaymentVerifiedPaid, PaymentVerifiedPaid) {
		t.Fatal("same-state replay must be accepted")
	}
}

func TestPaymentAttemptValidation(t *testing.T) {
	base := PaymentAttempt{
		AttemptID:          "00000000-0000-0000-0000-000000012001",
		TenantID:           "00000000-0000-0000-0000-000000012002",
		StoreID:            "00000000-0000-0000-0000-000000012003",
		OrderID:            "00000000-0000-0000-0000-000000012004",
		ConfigID:           "00000000-0000-0000-0000-000000012005",
		Provider:           ProviderRazorpay,
		ProviderAccountRef: "acct_test_store_01",
		AmountPaise:        12500,
		CapturedPaise:      0,
		Currency:           CurrencyINR,
		Receipt:            "zpn_0123456789abcdef0123456789abcdef",
		State:              PaymentProviderOrderSubmitted,
		ExpiresAt:          time.Now().UTC().Add(10 * time.Minute),
		Version:            1,
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("valid attempt rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*PaymentAttempt)
	}{
		{"negative amount", func(v *PaymentAttempt) { v.AmountPaise = -1 }},
		{"zero amount", func(v *PaymentAttempt) { v.AmountPaise = 0 }},
		{"captured above amount", func(v *PaymentAttempt) { v.CapturedPaise = v.AmountPaise + 1 }},
		{"wrong currency", func(v *PaymentAttempt) { v.Currency = "USD" }},
		{"missing account", func(v *PaymentAttempt) { v.ProviderAccountRef = "" }},
		{"bad receipt", func(v *PaymentAttempt) { v.Receipt = "order-raw-id" }},
		{"unknown state", func(v *PaymentAttempt) { v.State = "captured" }},
		{"nonpositive version", func(v *PaymentAttempt) { v.Version = 0 }},
		{"max captured overflow guard", func(v *PaymentAttempt) {
			v.AmountPaise = math.MaxInt64
			v.CapturedPaise = math.MaxInt64
			v.State = PaymentVerifiedPaid
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := base
			tt.mutate(&got)
			err := got.Validate()
			if tt.name == "max captured overflow guard" {
				if err != nil {
					t.Fatalf("max int64 paise should remain valid without arithmetic overflow: %v", err)
				}
				return
			}
			if !errors.Is(err, ErrInvariantViolation) {
				t.Fatalf("expected invariant violation, got %v", err)
			}
		})
	}
}

func TestProblemCodes(t *testing.T) {
	codes := []string{
		ProblemPaymentNotRequired,
		ProblemRazorpayDisabled,
		ProblemOrderIneligible,
		ProblemSignatureInvalid,
		ProblemProviderOutcomeUnknown,
		ProblemProviderFactMismatch,
		ProblemManualReview,
		ProblemRefundObligationNotOutstanding,
		ProblemRefundAttemptBlocked,
		ProblemRefundProviderOutcomeUnknown,
		ProblemRefundAmountExceedsCaptured,
	}
	seen := map[string]struct{}{}
	for _, code := range codes {
		if code == "" {
			t.Fatal("problem code must not be empty")
		}
		if _, ok := seen[code]; ok {
			t.Fatalf("duplicate problem code %q", code)
		}
		seen[code] = struct{}{}
	}
	if ProblemPaymentNotRequired != "payment_not_required" {
		t.Fatalf("canonical bypass code changed: %q", ProblemPaymentNotRequired)
	}
}

func TestPaymentSafeMetadataAllowlist(t *testing.T) {
	for _, code := range []SafeErrorCode{
		"",
		SafeErrorCode(ProblemProviderOutcomeUnknown),
		SafeErrorCode(ProblemProviderFactMismatch),
		SafeErrorProviderTimeout,
		SafeErrorProviderTransport,
		SafeErrorProviderRateLimited,
		SafeErrorProviderHTTP5xx,
		SafeErrorProviderMalformedResponse,
		SafeErrorFactDispatchRetry,
	} {
		if !code.Valid() {
			t.Fatalf("safe error code %q rejected", code)
		}
	}
	for _, code := range []SafeErrorCode{
		"connection reset by peer",
		"rzp_account_identifier",
		"provider.raw_description",
	} {
		if code.Valid() {
			t.Fatalf("non-allowlisted error code %q accepted", code)
		}
	}
	for _, source := range []VerificationSource{
		"", VerificationSourceCallback, VerificationSourceWebhook, VerificationSourceReconciliation,
	} {
		if !source.Valid() {
			t.Fatalf("verification source %q rejected", source)
		}
	}
	if VerificationSource("provider_callback_body").Valid() {
		t.Fatal("unrecognized verification source accepted")
	}
}
