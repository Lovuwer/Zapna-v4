package orderroot

type DomainError struct {
	Code       string
	StatusCode int
	SafeFacts  map[string]any
}

func (e *DomainError) Error() string {
	return e.Code
}

const (
	ProblemCartRevisionConflict     = "cart.revision_conflict"
	ProblemCartListingNotAddable    = "cart.listing_not_addable"
	ProblemCartQuantityCapped       = "cart.quantity_capped"
	ProblemCartReconcileRequired    = "cart.reconcile_required"
	ProblemQuoteStale               = "checkout.quote_stale"
	ProblemQuoteExpired             = "checkout.quote_expired"
	ProblemQuoteConsumed            = "checkout.quote_consumed"
	ProblemMinimumNotMet            = "checkout.minimum_not_met"
	ProblemUnserviceable            = "checkout.unserviceable"
	ProblemPaymentModeUnavailable   = "checkout.payment_mode_unavailable"
	ProblemStockChanged             = "checkout.stock_changed"
	ProblemWindowFull               = "fulfilment_window.full"
	ProblemWindowCutoffPassed       = "fulfilment_window.cutoff_passed"
	ProblemStockCommitmentConflict  = "stock.commitment_conflict"
	ProblemStockRebaseOvercommitted = "stock.rebase_overcommitted"
)
