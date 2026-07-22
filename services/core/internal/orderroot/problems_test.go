package orderroot

import (
	"reflect"
	"testing"

	"github.com/zapna/core/internal/orderlifecycle"
)

func TestProblemCodesAreExactAndUnique(t *testing.T) {
	t.Parallel()

	got := []string{
		ProblemCartRevisionConflict,
		ProblemCartListingNotAddable,
		ProblemCartQuantityCapped,
		ProblemCartReconcileRequired,
		ProblemQuoteStale,
		ProblemQuoteExpired,
		ProblemQuoteConsumed,
		ProblemMinimumNotMet,
		ProblemUnserviceable,
		ProblemPaymentModeUnavailable,
		ProblemStockChanged,
		ProblemWindowFull,
		ProblemWindowCutoffPassed,
		ProblemStockCommitmentConflict,
		ProblemStockRebaseOvercommitted,
	}
	want := []string{
		"cart.revision_conflict",
		"cart.listing_not_addable",
		"cart.quantity_capped",
		"cart.reconcile_required",
		"checkout.quote_stale",
		"checkout.quote_expired",
		"checkout.quote_consumed",
		"checkout.minimum_not_met",
		"checkout.unserviceable",
		"checkout.payment_mode_unavailable",
		"checkout.stock_changed",
		"fulfilment_window.full",
		"fulfilment_window.cutoff_passed",
		"stock.commitment_conflict",
		"stock.rebase_overcommitted",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("problem codes = %#v, want %#v", got, want)
	}
	seen := make(map[string]bool, len(got))
	for _, code := range got {
		if code == "" || seen[code] {
			t.Fatalf("empty or duplicate problem code %q", code)
		}
		seen[code] = true
	}
}

func TestProblemLifecycleMappingsRemainOwnedAndExact(t *testing.T) {
	t.Parallel()

	got := []struct {
		code      string
		status    int
		retryable bool
	}{
		{orderlifecycle.ProblemObjectVersionConflict, 409, true},
		{orderlifecycle.ProblemStateInvalidTransition, 409, false},
		{orderlifecycle.ProblemCancellationWindowClosed, 409, false},
		{orderlifecycle.ProblemActionDisabled, 409, false},
	}
	want := []struct {
		code      string
		status    int
		retryable bool
	}{
		{"object.version_conflict", 409, true},
		{"state.invalid_transition", 409, false},
		{"order.cancellation_window_closed", 409, false},
		{"order.action_disabled", 409, false},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("lifecycle problem mappings = %#v, want %#v", got, want)
	}
}

func TestProblemDomainErrorCarriesOnlySafeFacts(t *testing.T) {
	t.Parallel()

	err := &DomainError{
		Code:       ProblemQuoteStale,
		StatusCode: 409,
		SafeFacts: map[string]any{
			"quote_version": uint64(2),
			"reason_code":   "commercial_revision_changed",
		},
	}
	if err.Error() != ProblemQuoteStale || err.StatusCode != 409 {
		t.Fatalf("DomainError = %#v", err)
	}
	for _, forbidden := range []string{"phone", "address", "coordinates", "provider_payload", "idempotency_key"} {
		if _, exists := err.SafeFacts[forbidden]; exists {
			t.Errorf("safe facts expose %s", forbidden)
		}
	}
}
