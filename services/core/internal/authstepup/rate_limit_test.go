package authstepup

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/observability"
)

var _ RateLimitSQLStore = (*pgxpool.Pool)(nil)

func TestRateLimitBucketsMatchNormativeSpec(t *testing.T) {
	expected := []struct {
		id                    RateLimitBucketID
		keyTemplate           string
		window                time.Duration
		windowSource          string
		limit                 int
		counterSource         string
		redisUnavailable      string
		errorCode             string
		retryAfterCapSeconds  int
		stagingDrillPerMinute int
	}{
		{BucketOTPSendPhonePurpose10m, "phone_hmac:purpose", 10 * time.Minute, "", 3, "redis_postgres_audit_counter", "postgres_fallback", "auth.rate_limited", 3600, 500},
		{BucketOTPSendPhonePurpose24h, "phone_hmac:purpose", 24 * time.Hour, "", 10, "redis_postgres_audit_counter", "postgres_fallback", "auth.rate_limited", 86400, 500},
		{BucketOTPSendPhonePurpose24hDemo, "phone_hmac:purpose", 24 * time.Hour, "", 100, "redis_postgres_audit_counter", "postgres_fallback", "auth.rate_limited", 86400, 500},
		{BucketOTPSendIPNetworkPurpose10m, "ip_network_hash:purpose", 10 * time.Minute, "", 20, "redis", "fail_closed", "auth.rate_limited", 3600, 500},
		{BucketOTPSendDevicePurpose10m, "device_binding_or_client_fingerprint:purpose", 10 * time.Minute, "", 5, "redis", "fail_closed", "auth.rate_limited", 3600, 500},
		{BucketProofResendDecision30s, "proof_send_decision_id", 30 * time.Second, "", 1, "redis_send_decision_row", "postgres_fallback", "auth.rate_limited", 3600, 0},
		{BucketProofVerifyHandoffFlowTTL, "kratos_flow_ref_hash", 0, "proof_flow_ttl", 5, "kratos_flow_state_zapna_audit_counter", "fail_closed", "auth.otp_max_attempts", 3600, 0},
		{BucketProofVerifyHandoffPhonePurpose10m, "phone_hmac:purpose", 10 * time.Minute, "", 10, "redis_postgres_audit_counter", "postgres_fallback", "auth.rate_limited", 3600, 0},
		{BucketIdentityAdapterContextSession60s, "kratos_session_id_hash", time.Minute, "", 60, "redis_postgres_audit_counter", "postgres_fallback", "auth.rate_limited", 3600, 200},
		{BucketStepUpChallengeActorAction10m, "actor_id:action_key", 10 * time.Minute, "", 3, "redis_postgres_audit_counter", "postgres_fallback", "auth.rate_limited", 3600, 100},
		{BucketStepUpChallengeTargetAction30m, "target_hash:action_key", 30 * time.Minute, "", 5, "redis_postgres_audit_counter", "postgres_fallback", "auth.rate_limited", 3600, 100},
		{BucketStepUpProofVerifyChallengeTTL, "challenge_id", 0, "challenge_ttl", 5, "challenge_row", "postgres_fallback", "auth.step_up_proof_invalid", 3600, 0},
		{BucketStepUpTokenConsumeDenialActorActionTarget5m, "actor_id:action_key:target_hash", 5 * time.Minute, "", 10, "redis", "fail_closed", "auth.rate_limited", 3600, 0},
		{BucketSupportRecoveryRiskUnlockCase24h, "case_id", 24 * time.Hour, "", 3, "postgres_case_row", "postgres_fallback", "auth.rate_limited", 3600, 0},
	}

	buckets := V2026RateLimitBuckets()
	if len(buckets) != len(expected) {
		t.Fatalf("bucket count = %d, want %d", len(buckets), len(expected))
	}
	byID := make(map[RateLimitBucketID]RateLimitBucket, len(buckets))
	for _, bucket := range buckets {
		if bucket.ID == "" {
			t.Fatalf("bucket has empty id: %#v", bucket)
		}
		if _, exists := byID[bucket.ID]; exists {
			t.Fatalf("duplicate bucket id %q", bucket.ID)
		}
		byID[bucket.ID] = bucket
	}
	for _, want := range expected {
		got, ok := byID[want.id]
		if !ok {
			t.Fatalf("missing bucket %s", want.id)
		}
		if got.KeyTemplate != want.keyTemplate ||
			got.Window != want.window ||
			got.WindowSource != want.windowSource ||
			got.Limit != want.limit ||
			got.CounterSource != want.counterSource ||
			got.RedisUnavailable != want.redisUnavailable ||
			got.ErrorCode != want.errorCode ||
			got.RetryAfterCapSeconds != want.retryAfterCapSeconds ||
			got.StagingDrillPerMinute != want.stagingDrillPerMinute {
			t.Fatalf("bucket %s = %#v", want.id, got)
		}
	}
}

func TestBucketKeyDerivationHMACsMaterialAndRejectsSensitiveInput(t *testing.T) {
	ctx := context.Background()
	provider := rateLimitTestPepperProvider()
	input := RateLimitKeyInput{
		PhoneHMAC: testDigest("phone-hmac"),
		Purpose:   ProofPurposeLogin,
	}
	computed, err := ComputeRateLimitBucketKey(ctx, provider, BucketOTPSendPhonePurpose10m, input)
	if err != nil {
		t.Fatalf("ComputeRateLimitBucketKey returned error: %v", err)
	}
	if !strings.HasPrefix(computed.Value, "v1:rate-limit-test:") {
		t.Fatalf("computed key %q does not include expected version and pepper id", computed.Value)
	}
	for _, unsafe := range []string{"login", "phone-hmac", "+919876543210"} {
		if strings.Contains(computed.Value, unsafe) {
			t.Fatalf("computed key leaked raw material %q in %q", unsafe, computed.Value)
		}
	}
	computedAgain, err := ComputeRateLimitBucketKey(ctx, provider, BucketOTPSendPhonePurpose10m, input)
	if err != nil {
		t.Fatalf("second ComputeRateLimitBucketKey returned error: %v", err)
	}
	if computedAgain.Value != computed.Value {
		t.Fatalf("same key material produced unstable keys: %q then %q", computed.Value, computedAgain.Value)
	}

	otherPurpose := input
	otherPurpose.Purpose = ProofPurposeStepUp
	otherKey, err := ComputeRateLimitBucketKey(ctx, provider, BucketOTPSendPhonePurpose10m, otherPurpose)
	if err != nil {
		t.Fatalf("other-purpose ComputeRateLimitBucketKey returned error: %v", err)
	}
	if otherKey.Value == computed.Value {
		t.Fatalf("purpose must participate in the HMAC key derivation")
	}

	_, err = ComputeRateLimitBucketKey(ctx, provider, BucketOTPSendDevicePurpose10m, RateLimitKeyInput{
		ClientFingerprintHash: "+91 98765 43210",
		Purpose:               ProofPurposeLogin,
	})
	if !errors.Is(err, ErrRateLimitUnsafeKeyMaterial) {
		t.Fatalf("raw phone key material err = %v, want ErrRateLimitUnsafeKeyMaterial", err)
	}
	_, err = ComputeRateLimitBucketKey(ctx, provider, BucketIdentityAdapterContextSession60s, RateLimitKeyInput{
		KratosSessionIDHash: "Bearer raw-session-token",
	})
	if !errors.Is(err, ErrRateLimitUnsafeKeyMaterial) {
		t.Fatalf("raw token key material err = %v, want ErrRateLimitUnsafeKeyMaterial", err)
	}
	_, err = ComputeRateLimitBucketKey(ctx, provider, BucketIdentityAdapterContextSession60s, RateLimitKeyInput{
		KratosSessionIDHash: "v1:raw:OTE5ODc2NTQzMjEw",
	})
	if !errors.Is(err, ErrRateLimitUnsafeKeyMaterial) {
		t.Fatalf("prefixed raw phone key material err = %v, want ErrRateLimitUnsafeKeyMaterial", err)
	}
	_, err = ComputeRateLimitBucketKey(ctx, provider, BucketIdentityAdapterContextSession60s, RateLimitKeyInput{
		KratosSessionIDHash: "v1:919876543210:" + rateLimitTestDigestReference("session"),
	})
	if !errors.Is(err, ErrRateLimitUnsafeKeyMaterial) {
		t.Fatalf("raw phone reference id err = %v, want ErrRateLimitUnsafeKeyMaterial", err)
	}
	_, err = ComputeRateLimitBucketKey(ctx, provider, BucketIdentityAdapterContextSession60s, RateLimitKeyInput{
		KratosSessionIDHash: "hmac-sha256:203.0.113.8",
	})
	if !errors.Is(err, ErrRateLimitUnsafeKeyMaterial) {
		t.Fatalf("prefixed raw IP key material err = %v, want ErrRateLimitUnsafeKeyMaterial", err)
	}
	_, err = ComputeRateLimitBucketKey(ctx, provider, BucketStepUpChallengeTargetAction30m, RateLimitKeyInput{
		ActionKey:  StepUpActionAccountDelete,
		TargetHash: "v1:203.0.113.8:" + rateLimitTestDigestReference("target"),
	})
	if !errors.Is(err, ErrRateLimitUnsafeKeyMaterial) {
		t.Fatalf("raw IP target hash id err = %v, want ErrRateLimitUnsafeKeyMaterial", err)
	}
	_, err = ComputeRateLimitBucketKey(ctx, provider, BucketStepUpChallengeTargetAction30m, RateLimitKeyInput{
		ActionKey:  StepUpActionAccountDelete,
		TargetHash: "v1:targetpepper:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
	})
	if !errors.Is(err, ErrRateLimitUnsafeKeyMaterial) {
		t.Fatalf("zero target hash err = %v, want ErrRateLimitUnsafeKeyMaterial", err)
	}
	_, err = ComputeRateLimitBucketKey(ctx, provider, BucketOTPSendIPNetworkPurpose10m, RateLimitKeyInput{
		IPNetworkHash: []byte("203.0.113.8"),
		Purpose:       ProofPurposeLogin,
	})
	if err == nil {
		t.Fatalf("short/raw IP hash key material must fail")
	}
}

func TestRedisUnavailableUsesPostgresFallbackOrFailClosed(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	for _, bucket := range V2026RateLimitBuckets() {
		observability.ResetAuthRuntimeTelemetryForTest()
		fallback := &rateLimitStaticStore{result: RateLimitCounterResult{
			Allowed:   true,
			Remaining: max(0, bucket.Limit-1),
			ResetAt:   now.Add(10 * time.Minute),
		}}
		evaluator := RateLimitEvaluator{
			Redis:    &rateLimitStaticStore{err: ErrRateLimitStoreUnavailable},
			Fallback: fallback,
			Peppers:  rateLimitTestPepperProvider(),
			Now:      func() time.Time { return now },
		}
		decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{bucket.ID}, validRateLimitInputForBucket(bucket.ID))
		if err != nil {
			t.Fatalf("%s Evaluate returned error: %v", bucket.ID, err)
		}
		switch bucket.RedisUnavailable {
		case "postgres_fallback":
			if !decision.Allowed || len(decision.FallbackBuckets) != 1 || decision.FallbackBuckets[0] != bucket.ID || fallback.calls != 1 {
				t.Fatalf("%s fallback decision = %#v, fallback calls=%d", bucket.ID, decision, fallback.calls)
			}
			assertAuthGaugeSample(t, "auth_rate_limit_postgres_fallback_active", map[string]string{
				"bucket":  string(bucket.ID),
				"purpose": rateLimitMetricPurpose(bucket.ID, validRateLimitInputForBucket(bucket.ID)),
			}, 1)
		case "fail_closed":
			if decision.Allowed ||
				decision.Code != bucket.ErrorCode ||
				len(decision.FailClosedBuckets) != 1 ||
				decision.FailClosedBuckets[0] != bucket.ID ||
				decision.RetryAfterSeconds != bucket.RetryAfterCapSeconds ||
				fallback.calls != 0 {
				t.Fatalf("%s fail-closed decision = %#v, fallback calls=%d", bucket.ID, decision, fallback.calls)
			}
		default:
			t.Fatalf("%s has unknown RedisUnavailable mode %q", bucket.ID, bucket.RedisUnavailable)
		}
	}
}

func TestRedisHealthyPostgresFallbackBucketsMirrorCountersForRedisOutage(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	fallback := NewMemoryRateLimitCounterStore()
	evaluator := RateLimitEvaluator{
		Redis:    NewMemoryRateLimitCounterStore(),
		Fallback: fallback,
		Peppers:  rateLimitTestPepperProvider(),
		Now:      func() time.Time { return now },
	}
	input := validRateLimitInputForBucket(BucketStepUpChallengeActorAction10m)
	for attempt := 1; attempt <= 3; attempt++ {
		decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpChallengeActorAction10m}, input)
		if err != nil {
			t.Fatalf("healthy attempt %d returned error: %v", attempt, err)
		}
		if !decision.Allowed {
			t.Fatalf("healthy attempt %d denied: %#v", attempt, decision)
		}
	}

	evaluator.Redis = &rateLimitStaticStore{err: ErrRateLimitStoreUnavailable}
	decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpChallengeActorAction10m}, input)
	if err != nil {
		t.Fatalf("degraded attempt returned error: %v", err)
	}
	if decision.Allowed || decision.Code != "auth.rate_limited" || decision.RetryAfterSeconds != 600 {
		t.Fatalf("degraded decision = %#v, want fallback denial preserving healthy Redis attempts", decision)
	}
	assertAuthGaugeSample(t, "auth_rate_limit_postgres_fallback_active", map[string]string{
		"bucket":  string(BucketStepUpChallengeActorAction10m),
		"purpose": rateLimitMetricPurpose(BucketStepUpChallengeActorAction10m, input),
	}, 1)
}

func TestSharedPrimaryAndFallbackCounterIsIncrementedOnlyOnce(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	shared := &rateLimitStaticStore{
		result: RateLimitCounterResult{
			Allowed:   true,
			Remaining: 2,
			ResetAt:   now.Add(10 * time.Minute),
		},
	}
	evaluator := RateLimitEvaluator{
		Redis:             shared,
		Fallback:          shared,
		PrimaryIsFallback: true,
		Peppers:           rateLimitTestPepperProvider(),
		Now:               func() time.Time { return now },
	}
	decision, err := evaluator.Evaluate(
		context.Background(),
		[]RateLimitBucketID{BucketOTPSendPhonePurpose10m},
		validRateLimitInputForBucket(BucketOTPSendPhonePurpose10m),
	)
	if err != nil || !decision.Allowed {
		t.Fatalf("Evaluate decision=%#v err=%v", decision, err)
	}
	if shared.calls != 1 {
		t.Fatalf("shared primary/fallback calls = %d, want 1", shared.calls)
	}
}

func TestRedisHealthyClearsPostgresFallbackGauge(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	input := validRateLimitInputForBucket(BucketOTPSendPhonePurpose10m)
	evaluator := RateLimitEvaluator{
		Redis:    &rateLimitStaticStore{err: ErrRateLimitStoreUnavailable},
		Fallback: &rateLimitStaticStore{result: RateLimitCounterResult{Allowed: true, Remaining: 2, ResetAt: now.Add(time.Minute)}},
		Peppers:  rateLimitTestPepperProvider(),
		Now:      func() time.Time { return now },
	}
	if decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketOTPSendPhonePurpose10m}, input); err != nil || !decision.Allowed {
		t.Fatalf("fallback Evaluate decision=%#v err=%v", decision, err)
	}
	assertAuthGaugeSample(t, "auth_rate_limit_postgres_fallback_active", map[string]string{
		"bucket":  string(BucketOTPSendPhonePurpose10m),
		"purpose": rateLimitMetricPurpose(BucketOTPSendPhonePurpose10m, input),
	}, 1)

	evaluator.Redis = &rateLimitStaticStore{result: RateLimitCounterResult{Allowed: true, Remaining: 1, ResetAt: now.Add(time.Minute)}}
	if decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketOTPSendPhonePurpose10m}, input); err != nil || !decision.Allowed {
		t.Fatalf("healthy Evaluate decision=%#v err=%v", decision, err)
	}
	assertAuthGaugeSample(t, "auth_rate_limit_postgres_fallback_active", map[string]string{
		"bucket":  string(BucketOTPSendPhonePurpose10m),
		"purpose": rateLimitMetricPurpose(BucketOTPSendPhonePurpose10m, input),
	}, 0)
}

func TestRedisUnavailableFallbackFailureDeniesPostgresFallbackBuckets(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	for _, bucket := range V2026RateLimitBuckets() {
		if bucket.RedisUnavailable != "postgres_fallback" {
			continue
		}
		evaluator := RateLimitEvaluator{
			Redis:    &rateLimitStaticStore{err: ErrRateLimitStoreUnavailable},
			Fallback: &rateLimitStaticStore{err: ErrRateLimitStoreUnavailable},
			Peppers:  rateLimitTestPepperProvider(),
			Now:      func() time.Time { return now },
		}
		decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{bucket.ID}, validRateLimitInputForBucket(bucket.ID))
		if err != nil {
			t.Fatalf("%s Evaluate returned error: %v", bucket.ID, err)
		}
		if decision.Allowed || decision.Code != bucket.ErrorCode || decision.RetryAfterSeconds != bucket.RetryAfterCapSeconds || len(decision.FailClosedBuckets) != 1 {
			t.Fatalf("%s fallback-failure decision = %#v", bucket.ID, decision)
		}
	}
}

func TestRetryAfterUsesMaximumExceededResetAndCapsNonDailyBuckets(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	evaluator := RateLimitEvaluator{
		Redis: &rateLimitSequenceStore{results: []RateLimitCounterResult{
			{Allowed: false, Remaining: 0, ResetAt: now.Add(2 * time.Hour)},
			{Allowed: false, Remaining: 0, ResetAt: now.Add(90 * time.Minute)},
		}},
		Fallback: &rateLimitStaticStore{result: RateLimitCounterResult{Allowed: true, Remaining: 99, ResetAt: now.Add(time.Minute)}},
		Peppers:  rateLimitTestPepperProvider(),
		Now:      func() time.Time { return now },
	}
	decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{
		BucketOTPSendPhonePurpose24h,
		BucketStepUpChallengeActorAction10m,
	}, RateLimitKeyInput{
		PhoneHMAC: testDigest("phone-hmac"),
		Purpose:   ProofPurposeLogin,
		ActorID:   "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ActionKey: StepUpActionAccountDelete,
	})
	if err != nil {
		t.Fatalf("Evaluate returned error: %v", err)
	}
	if decision.Allowed || decision.RetryAfterSeconds != 7200 {
		t.Fatalf("decision = %#v, want daily cap to allow 7200 second retry-after", decision)
	}

	evaluator.Redis = &rateLimitSequenceStore{results: []RateLimitCounterResult{
		{Allowed: false, Remaining: 0, ResetAt: now.Add(2 * time.Hour)},
	}}
	decision, err = evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpChallengeActorAction10m}, RateLimitKeyInput{
		ActorID:   "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ActionKey: StepUpActionAccountDelete,
	})
	if err != nil {
		t.Fatalf("second Evaluate returned error: %v", err)
	}
	if decision.Allowed || decision.RetryAfterSeconds != 3600 {
		t.Fatalf("decision = %#v, want non-daily cap at 3600", decision)
	}
}

func TestRateLimitDenialCodePriorityIsIndependentOfBucketOrder(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	input := validRateLimitInputForBucket(BucketProofVerifyHandoffFlowTTL)
	storeResults := []RateLimitCounterResult{
		{Allowed: false, Remaining: 0, ResetAt: now.Add(time.Minute)},
		{Allowed: false, Remaining: 0, ResetAt: now.Add(time.Minute)},
	}
	for _, order := range [][]RateLimitBucketID{
		{BucketProofVerifyHandoffPhonePurpose10m, BucketProofVerifyHandoffFlowTTL},
		{BucketProofVerifyHandoffFlowTTL, BucketProofVerifyHandoffPhonePurpose10m},
	} {
		evaluator := RateLimitEvaluator{
			Redis:    &rateLimitSequenceStore{results: append([]RateLimitCounterResult(nil), storeResults...)},
			Fallback: &rateLimitStaticStore{result: RateLimitCounterResult{Allowed: true, Remaining: 99, ResetAt: now.Add(time.Minute)}},
			Peppers:  rateLimitTestPepperProvider(),
			Now:      func() time.Time { return now },
		}
		decision, err := evaluator.Evaluate(context.Background(), order, input)
		if err != nil {
			t.Fatalf("Evaluate order %v returned error: %v", order, err)
		}
		if decision.Allowed || decision.Code != "auth.otp_max_attempts" {
			t.Fatalf("order %v decision = %#v, want auth.otp_max_attempts", order, decision)
		}
	}
}

func TestRateLimitDynamicWindowsUseProofAndChallengeTTL(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	store := &rateLimitStaticStore{result: RateLimitCounterResult{Allowed: true, Remaining: 4, ResetAt: now.Add(time.Minute)}}
	evaluator := RateLimitEvaluator{
		Redis:    store,
		Fallback: &rateLimitStaticStore{result: RateLimitCounterResult{Allowed: true, Remaining: 4, ResetAt: now.Add(time.Minute)}},
		Peppers:  rateLimitTestPepperProvider(),
		Now:      func() time.Time { return now },
	}
	if _, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketProofVerifyHandoffFlowTTL}, RateLimitKeyInput{
		KratosFlowRefHash: testDigest("kratos-flow"),
		ProofFlowTTL:      2 * time.Minute,
	}); err != nil {
		t.Fatalf("proof-flow dynamic window Evaluate returned error: %v", err)
	}
	if got := store.windows[len(store.windows)-1]; got != 2*time.Minute {
		t.Fatalf("proof-flow window = %s, want 2m", got)
	}
	if _, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpProofVerifyChallengeTTL}, RateLimitKeyInput{
		ChallengeID:  "cccccccc-dddd-4eee-8fff-111111111111",
		ChallengeTTL: 90 * time.Second,
	}); err != nil {
		t.Fatalf("challenge dynamic window Evaluate returned error: %v", err)
	}
	if got := store.windows[len(store.windows)-1]; got != 90*time.Second {
		t.Fatalf("challenge window = %s, want 90s", got)
	}
	decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpProofVerifyChallengeTTL}, RateLimitKeyInput{
		ChallengeID: "cccccccc-dddd-4eee-8fff-111111111111",
	})
	if !errors.Is(err, ErrRateLimitWindowMissing) || decision.Allowed {
		t.Fatalf("missing dynamic window decision=%#v err=%v, want denied ErrRateLimitWindowMissing", decision, err)
	}
}

func TestRateLimitMemoryStoreEnforcesLimitUnderConcurrentCalls(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	evaluator := RateLimitEvaluator{
		Redis:    NewMemoryRateLimitCounterStore(),
		Fallback: NewMemoryRateLimitCounterStore(),
		Peppers:  rateLimitTestPepperProvider(),
		Now:      func() time.Time { return now },
	}
	input := validRateLimitInputForBucket(BucketStepUpChallengeActorAction10m)
	var allowed int32
	var denied int32
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			decision, err := evaluator.Evaluate(context.Background(), []RateLimitBucketID{BucketStepUpChallengeActorAction10m}, input)
			if err != nil {
				t.Errorf("Evaluate returned error: %v", err)
				return
			}
			if decision.Allowed {
				atomic.AddInt32(&allowed, 1)
			} else {
				atomic.AddInt32(&denied, 1)
			}
		}()
	}
	wg.Wait()
	if allowed != 3 || denied != 47 {
		t.Fatalf("concurrent results allowed=%d denied=%d, want allowed=3 denied=47", allowed, denied)
	}
}

func TestRateLimitMemoryStoreUsesEpochAlignedWindowForFallbackParity(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 3, 4, 0, time.UTC)
	store := NewMemoryRateLimitCounterStore()
	result, err := store.IncrementRateLimit(context.Background(), "bucket-key", 10*time.Minute, 3, now)
	if err != nil {
		t.Fatalf("IncrementRateLimit returned error: %v", err)
	}
	wantResetAt := time.Date(2026, 6, 29, 12, 10, 0, 0, time.UTC)
	if !result.ResetAt.Equal(wantResetAt) {
		t.Fatalf("resetAt = %s, want epoch-aligned %s", result.ResetAt, wantResetAt)
	}
}

func TestRateLimitPostgresFallbackStoreUsesAtomicUpsertAndSafeKeyHash(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 3, 4, 0, time.UTC)
	resetAt := time.Date(2026, 6, 29, 12, 10, 0, 0, time.UTC)
	db := &recordingRateLimitSQLStore{count: 4, resetAt: resetAt}
	store := NewPostgresRateLimitCounterStore(db)
	rawComputedKey := "v1:rate-limit-test:" + rateLimitTestDigestReference("computed-key")
	result, err := store.IncrementRateLimitBucket(context.Background(), mustRateLimitBucket(t, BucketOTPSendPhonePurpose10m), rawComputedKey, 10*time.Minute, 3, now)
	if err != nil {
		t.Fatalf("IncrementRateLimitBucket returned error: %v", err)
	}
	if result.Allowed || result.Remaining != 0 || result.Count != 4 || !result.ResetAt.Equal(resetAt) {
		t.Fatalf("result = %#v, want denied count 4 reset %s", result, resetAt)
	}
	if !strings.Contains(db.sql, "ON CONFLICT (bucket_id, bucket_key_hash, window_start)") ||
		!strings.Contains(db.sql, "count = auth_rate_limit_counter.count + 1") {
		t.Fatalf("postgres store SQL is not atomic upsert:\n%s", db.sql)
	}
	if len(db.args) != 6 {
		t.Fatalf("postgres store args len = %d, want 6", len(db.args))
	}
	if db.args[0] != string(BucketOTPSendPhonePurpose10m) {
		t.Fatalf("bucket arg = %#v", db.args[0])
	}
	keyHash, ok := db.args[1].([]byte)
	if !ok || len(keyHash) != 32 || allZeroDigest(keyHash) {
		t.Fatalf("bucket key hash arg = %#v, want non-zero 32-byte hash", db.args[1])
	}
	for _, arg := range db.args {
		if arg == rawComputedKey {
			t.Fatalf("postgres store persisted raw computed key in args: %#v", db.args)
		}
	}
}

func TestRateLimitPostgresFallbackStoresDemoDailyCounterUnderAllowlistedBucket(t *testing.T) {
	now := time.Date(2026, 8, 15, 12, 3, 4, 0, time.UTC)
	resetAt := time.Date(2026, 8, 16, 0, 0, 0, 0, time.UTC)
	db := &recordingRateLimitSQLStore{count: 1, resetAt: resetAt}
	store := NewPostgresRateLimitCounterStore(db)
	demoBucket := mustRateLimitBucket(t, BucketOTPSendPhonePurpose24hDemo)
	result, err := store.IncrementRateLimitBucket(
		context.Background(),
		demoBucket,
		"v1:rate-limit-test:"+rateLimitTestDigestReference("demo-daily-key"),
		demoBucket.Window,
		demoBucket.Limit,
		now,
	)
	if err != nil {
		t.Fatalf("IncrementRateLimitBucket returned error: %v", err)
	}
	if !result.Allowed || result.Remaining != 99 || result.Count != 1 {
		t.Fatalf("result = %#v, want first of 100 demo attempts allowed", result)
	}
	if db.args[0] != string(BucketOTPSendPhonePurpose24h) {
		t.Fatalf("storage bucket arg = %#v, want schema-allowlisted production daily bucket", db.args[0])
	}
}

func rateLimitTestPepperProvider() StaticPepperProvider {
	return StaticPepperProvider{
		Purpose: RateLimitKeyPepperPurpose,
		Active: Pepper{
			ID:     "rate-limit-test",
			Secret: []byte("v2-026-rate-limit-hmac-secret-0001"),
		},
	}
}

func mustRateLimitBucket(t *testing.T, id RateLimitBucketID) RateLimitBucket {
	t.Helper()
	bucket, ok := RateLimitBucketByID(id)
	if !ok {
		t.Fatalf("missing bucket %s", id)
	}
	return bucket
}

func rateLimitTestDigestReference(value string) string {
	return base64.RawURLEncoding.EncodeToString(testDigest(value))
}

func validRateLimitInputForBucket(bucketID RateLimitBucketID) RateLimitKeyInput {
	input := RateLimitKeyInput{
		PhoneHMAC:             testDigest("phone-hmac"),
		Purpose:               ProofPurposeLogin,
		IPNetworkHash:         testDigest("ip-network"),
		DeviceBindingID:       "bbbbbbbb-cccc-4ddd-8eee-ffffffffffff",
		ClientFingerprintHash: "hmac-sha256:" + strings.Repeat("1", 64),
		ProofSendDecisionID:   "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		KratosFlowRefHash:     testDigest("kratos-flow"),
		KratosSessionIDHash:   "hmac-sha256:" + strings.Repeat("2", 64),
		ActorID:               "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ActionKey:             StepUpActionAccountDelete,
		TargetHash:            "v1:targetpepper:" + rateLimitTestDigestReference("target"),
		ChallengeID:           "cccccccc-dddd-4eee-8fff-111111111111",
		CaseID:                "dddddddd-eeee-4fff-8111-222222222222",
		ProofFlowTTL:          2 * time.Minute,
		ChallengeTTL:          90 * time.Second,
	}
	if bucketID == BucketOTPSendDevicePurpose10m {
		input.ClientFingerprintHash = ""
	}
	return input
}

func assertAuthGaugeSample(t *testing.T, name string, labels map[string]string, value float64) {
	t.Helper()
	for _, sample := range observability.AuthMetricSamples() {
		if sample.Name != name || sample.Type != "gauge" {
			continue
		}
		matches := true
		for key, expected := range labels {
			if sample.Labels[key] != expected {
				matches = false
				break
			}
		}
		if matches {
			if sample.Sum != value {
				t.Fatalf("%s gauge value = %v, want %v for labels %#v", name, sample.Sum, value, labels)
			}
			return
		}
	}
	t.Fatalf("%s gauge sample not found for labels %#v; samples=%#v", name, labels, observability.AuthMetricSamples())
}

type rateLimitStaticStore struct {
	result  RateLimitCounterResult
	err     error
	calls   int
	keys    []string
	windows []time.Duration
}

func (s *rateLimitStaticStore) IncrementRateLimit(_ context.Context, key string, window time.Duration, _ int, _ time.Time) (RateLimitCounterResult, error) {
	s.calls++
	s.keys = append(s.keys, key)
	s.windows = append(s.windows, window)
	return s.result, s.err
}

type rateLimitSequenceStore struct {
	results []RateLimitCounterResult
	calls   int
}

func (s *rateLimitSequenceStore) IncrementRateLimit(_ context.Context, _ string, _ time.Duration, _ int, _ time.Time) (RateLimitCounterResult, error) {
	if s.calls >= len(s.results) {
		return RateLimitCounterResult{}, ErrRateLimitStoreUnavailable
	}
	result := s.results[s.calls]
	s.calls++
	return result, nil
}

type recordingRateLimitSQLStore struct {
	sql     string
	args    []any
	count   int
	resetAt time.Time
	err     error
}

func (s *recordingRateLimitSQLStore) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	s.sql = sql
	s.args = append([]any(nil), args...)
	return recordingRateLimitSQLRow{count: s.count, resetAt: s.resetAt, err: s.err}
}

type recordingRateLimitSQLRow struct {
	count   int
	resetAt time.Time
	err     error
}

func (r recordingRateLimitSQLRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*dest[0].(*int) = r.count
	*dest[1].(*time.Time) = r.resetAt
	return nil
}
