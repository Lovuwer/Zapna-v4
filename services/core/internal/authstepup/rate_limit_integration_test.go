package authstepup

import (
	"context"
	"testing"
	"time"
)

func TestRateLimitEvaluatorMemoryStoreEnforcesIndependentBuckets(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	evaluator := RateLimitEvaluator{
		Redis:    NewMemoryRateLimitCounterStore(),
		Fallback: NewMemoryRateLimitCounterStore(),
		Peppers:  rateLimitTestPepperProvider(),
		Now:      func() time.Time { return now },
	}
	input := RateLimitKeyInput{
		ActorID:   "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ActionKey: StepUpActionAccountDelete,
	}

	for attempt := 1; attempt <= 3; attempt++ {
		decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpChallengeActorAction10m}, input)
		if err != nil {
			t.Fatalf("attempt %d returned error: %v", attempt, err)
		}
		if !decision.Allowed {
			t.Fatalf("attempt %d was denied: %#v", attempt, decision)
		}
	}
	denied, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpChallengeActorAction10m}, input)
	if err != nil {
		t.Fatalf("denied attempt returned error: %v", err)
	}
	if denied.Allowed || denied.Code != "auth.rate_limited" || denied.RetryAfterSeconds != 600 {
		t.Fatalf("denied decision = %#v, want 600 second retry", denied)
	}

	targetDecision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpChallengeTargetAction30m}, RateLimitKeyInput{
		ActionKey:  StepUpActionAccountDelete,
		TargetHash: "v1:target-pepper:" + rateLimitTestDigestReference("target"),
	})
	if err != nil {
		t.Fatalf("target bucket returned error: %v", err)
	}
	if !targetDecision.Allowed {
		t.Fatalf("target bucket should be independent from actor bucket: %#v", targetDecision)
	}

	now = now.Add(10*time.Minute + time.Second)
	resetDecision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpChallengeActorAction10m}, input)
	if err != nil {
		t.Fatalf("reset attempt returned error: %v", err)
	}
	if !resetDecision.Allowed {
		t.Fatalf("bucket should reset after window: %#v", resetDecision)
	}
}
