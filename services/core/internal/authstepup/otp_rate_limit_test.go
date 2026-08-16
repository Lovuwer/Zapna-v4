package authstepup

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestOTPRateLimitEvaluatorUsesSeparateFiniteDemoDailyBucket(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	store := NewMemoryRateLimitCounterStore()
	peppers := rateLimitTestPepperProvider()
	input := OTPRateLimitInput{
		PhoneHMAC:             testDigest("demo-phone"),
		Purpose:               ProofPurposeLogin,
		IPHash:                testDigest("demo-ip"),
		ClientFingerprintHash: "hmac-sha256:" + strings.Repeat("1", 64),
	}
	keyInput := RateLimitKeyInput{
		PhoneHMAC:             input.PhoneHMAC,
		Purpose:               input.Purpose,
		IPNetworkHash:         input.IPHash,
		ClientFingerprintHash: input.ClientFingerprintHash,
	}
	computed, err := ComputeRateLimitBucketKey(context.Background(), peppers, BucketOTPSendPhonePurpose24h, keyInput)
	if err != nil {
		t.Fatalf("compute production daily key: %v", err)
	}
	productionBucket, ok := RateLimitBucketByID(BucketOTPSendPhonePurpose24h)
	if !ok {
		t.Fatal("production daily bucket missing")
	}
	for attempt := 0; attempt < productionBucket.Limit; attempt++ {
		if _, err := store.IncrementRateLimit(context.Background(), computed.Value, productionBucket.Window, productionBucket.Limit, now); err != nil {
			t.Fatalf("prime production daily bucket: %v", err)
		}
	}

	evaluator := RateLimitEvaluator{
		Redis:             store,
		Fallback:          store,
		PrimaryIsFallback: true,
		Peppers:           peppers,
		Now:               func() time.Time { return now },
	}
	productionDecision, err := (OTPRateLimitEvaluator{Evaluator: evaluator}).EvaluateOTPSend(context.Background(), input)
	if err != nil {
		t.Fatalf("production evaluation: %v", err)
	}
	if productionDecision.Allowed || len(productionDecision.ExceededBuckets) != 1 ||
		productionDecision.ExceededBuckets[0] != BucketOTPSendPhonePurpose24h {
		t.Fatalf("production decision = %#v", productionDecision)
	}

	demoDecision, err := (OTPRateLimitEvaluator{
		Evaluator:        evaluator,
		DemoDailyProfile: true,
	}).EvaluateOTPSend(context.Background(), input)
	if err != nil {
		t.Fatalf("demo evaluation: %v", err)
	}
	if !demoDecision.Allowed || len(demoDecision.ExceededBuckets) != 0 {
		t.Fatalf("demo decision = %#v", demoDecision)
	}
}
