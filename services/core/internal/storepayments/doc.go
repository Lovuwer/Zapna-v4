// Package storepayments owns supermarket-scoped Razorpay provider execution
// records and verified payment/refund fact delivery.
//
// It deliberately does not own order state, refund eligibility, refund
// obligations, or refundable-balance mutations.
package storepayments
