package storepayments

const (
	ProblemPaymentNotRequired             = "payment_not_required"
	ProblemRazorpayDisabled               = "payment.razorpay_disabled"
	ProblemOrderIneligible                = "payment.order_ineligible"
	ProblemSignatureInvalid               = "payment.signature_invalid"
	ProblemProviderOutcomeUnknown         = "payment.provider_outcome_unknown"
	ProblemProviderFactMismatch           = "payment.provider_fact_mismatch"
	ProblemManualReview                   = "payment.manual_review"
	ProblemRefundObligationNotOutstanding = "refund.obligation_not_outstanding"
	ProblemRefundAttemptBlocked           = "refund.attempt_blocked"
	ProblemRefundProviderOutcomeUnknown   = "refund.provider_outcome_unknown"
	ProblemRefundAmountExceedsCaptured    = "refund.amount_exceeds_captured"

	SafeErrorProviderTimeout           SafeErrorCode = "provider.timeout"
	SafeErrorProviderTransport         SafeErrorCode = "provider.transport"
	SafeErrorProviderRateLimited       SafeErrorCode = "provider.rate_limited"
	SafeErrorProviderHTTP5xx           SafeErrorCode = "provider.http_5xx"
	SafeErrorProviderMalformedResponse SafeErrorCode = "provider.malformed_response"
	SafeErrorFactDispatchRetry         SafeErrorCode = "fact.dispatch_retry"
)

type SafeErrorCode string

func (code SafeErrorCode) Valid() bool {
	switch code {
	case "",
		SafeErrorCode(ProblemProviderOutcomeUnknown),
		SafeErrorCode(ProblemProviderFactMismatch),
		SafeErrorCode(ProblemManualReview),
		SafeErrorProviderTimeout,
		SafeErrorProviderTransport,
		SafeErrorProviderRateLimited,
		SafeErrorProviderHTTP5xx,
		SafeErrorProviderMalformedResponse,
		SafeErrorFactDispatchRetry:
		return true
	default:
		return false
	}
}
