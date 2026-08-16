package authstepup

import (
	"context"
)

// OTPRateLimitEvaluator adapts the shared V2-026 bucket evaluator to the
// public OTP contract without introducing a second rate-limit policy.
type OTPRateLimitEvaluator struct {
	Evaluator        RateLimitEvaluator
	DemoDailyProfile bool
}

func (e OTPRateLimitEvaluator) EvaluateOTPSend(
	ctx context.Context,
	input OTPRateLimitInput,
) (ProofSendGateDecision, error) {
	dailyBucket := BucketOTPSendPhonePurpose24h
	if e.DemoDailyProfile {
		dailyBucket = BucketOTPSendPhonePurpose24hDemo
	}
	decision, err := e.Evaluator.Evaluate(ctx, []RateLimitBucketID{
		BucketOTPSendPhonePurpose10m,
		dailyBucket,
		BucketOTPSendIPNetworkPurpose10m,
		BucketOTPSendDevicePurpose10m,
	}, RateLimitKeyInput{
		PhoneHMAC:             input.PhoneHMAC,
		Purpose:               input.Purpose,
		IPNetworkHash:         input.IPHash,
		ClientFingerprintHash: input.ClientFingerprintHash,
	})
	return ProofSendGateDecision{
		Allowed:           decision.Allowed,
		ReasonCode:        otpRateLimitReason(decision),
		RetryAfterSeconds: decision.RetryAfterSeconds,
		ExceededBuckets:   append([]RateLimitBucketID(nil), decision.ExceededBuckets...),
		FailClosedBuckets: append([]RateLimitBucketID(nil), decision.FailClosedBuckets...),
	}, err
}

func (e OTPRateLimitEvaluator) EvaluateOTPVerify(
	ctx context.Context,
	input OTPVerifyRateLimitInput,
) (OTPVerifyRateLimitDecision, error) {
	decision, err := e.Evaluator.Evaluate(ctx, []RateLimitBucketID{
		BucketProofVerifyHandoffFlowTTL,
		BucketProofVerifyHandoffPhonePurpose10m,
	}, RateLimitKeyInput{
		KratosFlowRefHash: input.ProofFlowRefHash,
		PhoneHMAC:         input.PhoneHMAC,
		Purpose:           input.Purpose,
		ProofFlowTTL:      input.ProofFlowTTL,
	})
	code := decision.Code
	if code == "" && !decision.Allowed {
		code = "auth.otp_max_attempts"
	}
	return OTPVerifyRateLimitDecision{
		Allowed:           decision.Allowed,
		Code:              code,
		ReasonCode:        otpRateLimitReason(decision),
		RetryAfterSeconds: decision.RetryAfterSeconds,
		ExceededBuckets:   append([]RateLimitBucketID(nil), decision.ExceededBuckets...),
		FailClosedBuckets: append([]RateLimitBucketID(nil), decision.FailClosedBuckets...),
	}, err
}

func otpRateLimitReason(decision RateLimitDecision) string {
	if len(decision.FailClosedBuckets) > 0 {
		return "rate_limit_store_unavailable"
	}
	if len(decision.ExceededBuckets) > 0 {
		return string(decision.ExceededBuckets[0])
	}
	if !decision.Allowed {
		return "rate_limit_phone"
	}
	return "none"
}

var _ OTPRateLimiter = OTPRateLimitEvaluator{}
