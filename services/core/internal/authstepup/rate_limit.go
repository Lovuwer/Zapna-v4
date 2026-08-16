package authstepup

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

const RateLimitKeyPepperPurpose = "auth_rate_limit_key"

const (
	rateLimitDefaultRetryAfterCapSeconds = 3600
	rateLimitDailyRetryAfterCapSeconds   = 86400
)

var (
	ErrRateLimitBucketUnknown      = errors.New("authstepup rate limit bucket unknown")
	ErrRateLimitKeyMaterialMissing = errors.New("authstepup rate limit key material missing")
	ErrRateLimitUnsafeKeyMaterial  = errors.New("authstepup rate limit unsafe key material")
	ErrRateLimitStoreUnavailable   = errors.New("authstepup rate limit store unavailable")
	ErrRateLimitWindowMissing      = errors.New("authstepup rate limit dynamic window missing")
)

type RateLimitBucketID string

const (
	BucketOTPSendPhonePurpose10m                      RateLimitBucketID = "auth.otp_send.phone_purpose.10m.v1"
	BucketOTPSendPhonePurpose24h                      RateLimitBucketID = "auth.otp_send.phone_purpose.24h.v1"
	BucketOTPSendPhonePurpose24hDemo                  RateLimitBucketID = "auth.otp_send.phone_purpose.24h.demo.v1"
	BucketOTPSendIPNetworkPurpose10m                  RateLimitBucketID = "auth.otp_send.ip_network_purpose.10m.v1"
	BucketOTPSendDevicePurpose10m                     RateLimitBucketID = "auth.otp_send.device_purpose.10m.v1"
	BucketProofResendDecision30s                      RateLimitBucketID = "auth.proof_resend.decision.30s.v1"
	BucketProofVerifyHandoffFlowTTL                   RateLimitBucketID = "auth.proof_verify_handoff.flow_ttl.v1"
	BucketProofVerifyHandoffPhonePurpose10m           RateLimitBucketID = "auth.proof_verify_handoff.phone_purpose.10m.v1"
	BucketIdentityAdapterContextSession60s            RateLimitBucketID = "auth.identity_adapter_context.session.60s.v1"
	BucketStepUpChallengeActorAction10m               RateLimitBucketID = "auth.step_up_challenge.actor_action.10m.v1"
	BucketStepUpChallengeTargetAction30m              RateLimitBucketID = "auth.step_up_challenge.target_action.30m.v1"
	BucketStepUpProofVerifyChallengeTTL               RateLimitBucketID = "auth.step_up_proof_verify.challenge_ttl.v1"
	BucketStepUpTokenConsumeDenialActorActionTarget5m RateLimitBucketID = "auth.step_up_token_consume_denial.actor_action_target.5m.v1" // #nosec G101 -- bucket identifier string, not token material.
	BucketSupportRecoveryRiskUnlockCase24h            RateLimitBucketID = "auth.support_recovery_risk_unlock.case.24h.v1"
)

const (
	rateLimitRedisPostgresFallback = "postgres_fallback"
	rateLimitRedisFailClosed       = "fail_closed"
)

type RateLimitBucket struct {
	ID                    RateLimitBucketID
	StorageID             RateLimitBucketID
	Flow                  string
	KeyTemplate           string
	Window                time.Duration
	WindowSource          string
	Limit                 int
	CounterSource         string
	RedisUnavailable      string
	ErrorCode             string
	RetryAfterCapSeconds  int
	StagingDrillPerMinute int
}

type RateLimitKeyInput struct {
	PhoneHMAC             []byte
	Purpose               ProofPurpose
	IPNetworkHash         []byte
	DeviceBindingID       string
	ClientFingerprintHash string
	ProofSendDecisionID   string
	KratosFlowRefHash     []byte
	KratosSessionIDHash   string
	ActorID               string
	ActionKey             string
	TargetHash            string
	ChallengeID           string
	CaseID                string
	ProofFlowTTL          time.Duration
	ChallengeTTL          time.Duration
}

type ComputedRateLimitBucketKey struct {
	Value    string
	PepperID string
	BucketID RateLimitBucketID
}

type RateLimitCounterResult struct {
	Allowed   bool
	Remaining int
	ResetAt   time.Time
	Count     int
}

type RateLimitCounterStore interface {
	IncrementRateLimit(ctx context.Context, key string, window time.Duration, limit int, now time.Time) (RateLimitCounterResult, error)
}

type RateLimitBucketCounterStore interface {
	IncrementRateLimitBucket(ctx context.Context, bucket RateLimitBucket, key string, window time.Duration, limit int, now time.Time) (RateLimitCounterResult, error)
}

type RateLimitSQLStore interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type RateLimitEvaluator struct {
	Redis             RateLimitCounterStore
	Fallback          RateLimitCounterStore
	PrimaryIsFallback bool
	Peppers           PepperProvider
	Now               func() time.Time
}

type RateLimitDecision struct {
	Allowed             bool
	Code                string
	RetryAfterSeconds   int
	ExceededBuckets     []RateLimitBucketID
	FailClosedBuckets   []RateLimitBucketID
	FallbackBuckets     []RateLimitBucketID
	RemainingByBucket   map[RateLimitBucketID]int
	ResetAtByBucket     map[RateLimitBucketID]time.Time
	ComputedKeyPrefixes map[RateLimitBucketID]string
}

type MemoryRateLimitCounterStore struct {
	mu      sync.Mutex
	buckets map[string]memoryRateLimitBucket
}

type PostgresRateLimitCounterStore struct {
	DB RateLimitSQLStore
}

type memoryRateLimitBucket struct {
	count   int
	resetAt time.Time
}

var safeRateLimitMaterialPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]+$`)
var rawIndiaPhonePattern = regexp.MustCompile(`^\+?(91)?[6-9][0-9]{9}$`)
var rawIPv4Pattern = regexp.MustCompile(`^[0-9]{1,3}(\.[0-9]{1,3}){3}(/\d{1,2})?$`)

var v2026RateLimitBuckets = []RateLimitBucket{
	{ID: BucketOTPSendPhonePurpose10m, Flow: "OTP send", KeyTemplate: "phone_hmac:purpose", Window: 10 * time.Minute, Limit: 3, CounterSource: "redis_postgres_audit_counter", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds, StagingDrillPerMinute: 500},
	{ID: BucketOTPSendPhonePurpose24h, Flow: "OTP send", KeyTemplate: "phone_hmac:purpose", Window: 24 * time.Hour, Limit: 10, CounterSource: "redis_postgres_audit_counter", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDailyRetryAfterCapSeconds, StagingDrillPerMinute: 500},
	{ID: BucketOTPSendPhonePurpose24hDemo, StorageID: BucketOTPSendPhonePurpose24h, Flow: "OTP send demo", KeyTemplate: "phone_hmac:purpose", Window: 24 * time.Hour, Limit: 100, CounterSource: "redis_postgres_audit_counter", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDailyRetryAfterCapSeconds, StagingDrillPerMinute: 500},
	{ID: BucketOTPSendIPNetworkPurpose10m, Flow: "OTP send", KeyTemplate: "ip_network_hash:purpose", Window: 10 * time.Minute, Limit: 20, CounterSource: "redis", RedisUnavailable: rateLimitRedisFailClosed, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds, StagingDrillPerMinute: 500},
	{ID: BucketOTPSendDevicePurpose10m, Flow: "OTP send", KeyTemplate: "device_binding_or_client_fingerprint:purpose", Window: 10 * time.Minute, Limit: 5, CounterSource: "redis", RedisUnavailable: rateLimitRedisFailClosed, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds, StagingDrillPerMinute: 500},
	{ID: BucketProofResendDecision30s, Flow: "Proof resend", KeyTemplate: "proof_send_decision_id", Window: 30 * time.Second, Limit: 1, CounterSource: "redis_send_decision_row", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds},
	{ID: BucketProofVerifyHandoffFlowTTL, Flow: "Proof verify handoff", KeyTemplate: "kratos_flow_ref_hash", WindowSource: "proof_flow_ttl", Limit: 5, CounterSource: "kratos_flow_state_zapna_audit_counter", RedisUnavailable: rateLimitRedisFailClosed, ErrorCode: "auth.otp_max_attempts", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds},
	{ID: BucketProofVerifyHandoffPhonePurpose10m, Flow: "Proof verify handoff", KeyTemplate: "phone_hmac:purpose", Window: 10 * time.Minute, Limit: 10, CounterSource: "redis_postgres_audit_counter", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds},
	{ID: BucketIdentityAdapterContextSession60s, Flow: "Identity adapter context", KeyTemplate: "kratos_session_id_hash", Window: time.Minute, Limit: 60, CounterSource: "redis_postgres_audit_counter", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds, StagingDrillPerMinute: 200},
	{ID: BucketStepUpChallengeActorAction10m, Flow: "Step-up challenge create", KeyTemplate: "actor_id:action_key", Window: 10 * time.Minute, Limit: 3, CounterSource: "redis_postgres_audit_counter", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds, StagingDrillPerMinute: 100},
	{ID: BucketStepUpChallengeTargetAction30m, Flow: "Step-up challenge create", KeyTemplate: "target_hash:action_key", Window: 30 * time.Minute, Limit: 5, CounterSource: "redis_postgres_audit_counter", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds, StagingDrillPerMinute: 100},
	{ID: BucketStepUpProofVerifyChallengeTTL, Flow: "Step-up proof verify", KeyTemplate: "challenge_id", WindowSource: "challenge_ttl", Limit: 5, CounterSource: "challenge_row", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.step_up_proof_invalid", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds},
	{ID: BucketStepUpTokenConsumeDenialActorActionTarget5m, Flow: "Step-up token consume denials", KeyTemplate: "actor_id:action_key:target_hash", Window: 5 * time.Minute, Limit: 10, CounterSource: "redis", RedisUnavailable: rateLimitRedisFailClosed, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds},
	{ID: BucketSupportRecoveryRiskUnlockCase24h, Flow: "Support recovery risk unlock", KeyTemplate: "case_id", Window: 24 * time.Hour, Limit: 3, CounterSource: "postgres_case_row", RedisUnavailable: rateLimitRedisPostgresFallback, ErrorCode: "auth.rate_limited", RetryAfterCapSeconds: rateLimitDefaultRetryAfterCapSeconds},
}

func V2026RateLimitBuckets() []RateLimitBucket {
	buckets := make([]RateLimitBucket, len(v2026RateLimitBuckets))
	copy(buckets, v2026RateLimitBuckets)
	return buckets
}

func RateLimitBucketByID(id RateLimitBucketID) (RateLimitBucket, bool) {
	for _, bucket := range v2026RateLimitBuckets {
		if bucket.ID == id {
			return bucket, true
		}
	}
	return RateLimitBucket{}, false
}

func ComputeRateLimitBucketKey(ctx context.Context, provider PepperProvider, bucketID RateLimitBucketID, input RateLimitKeyInput) (ComputedRateLimitBucketKey, error) {
	bucket, ok := RateLimitBucketByID(bucketID)
	if !ok {
		return ComputedRateLimitBucketKey{}, fmt.Errorf("%w: %s", ErrRateLimitBucketUnknown, bucketID)
	}
	materials, err := rateLimitKeyMaterials(bucket, input)
	if err != nil {
		return ComputedRateLimitBucketKey{}, err
	}
	if provider == nil {
		return ComputedRateLimitBucketKey{}, ErrPepperUnavailable
	}
	pepper, err := provider.ActivePepper(ctx, RateLimitKeyPepperPurpose)
	if err != nil {
		return ComputedRateLimitBucketKey{}, err
	}
	pepper, err = validatePepperMaterial(pepper)
	if err != nil {
		return ComputedRateLimitBucketKey{}, err
	}
	mac := hmac.New(sha256.New, pepper.Secret)
	mac.Write([]byte("auth-rate-limit-key-v1"))
	mac.Write([]byte{0})
	mac.Write([]byte(bucket.ID))
	for _, material := range materials {
		mac.Write([]byte{0})
		mac.Write([]byte(material))
	}
	digest := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return ComputedRateLimitBucketKey{
		Value:    fmt.Sprintf("v1:%s:%s", pepper.ID, digest),
		PepperID: pepper.ID,
		BucketID: bucket.ID,
	}, nil
}

func (e RateLimitEvaluator) Evaluate(ctx context.Context, bucketIDs []RateLimitBucketID, input RateLimitKeyInput) (RateLimitDecision, error) {
	now := time.Now().UTC()
	if e.Now != nil {
		now = e.Now().UTC()
	}
	decision := RateLimitDecision{
		Allowed:             true,
		RemainingByBucket:   map[RateLimitBucketID]int{},
		ResetAtByBucket:     map[RateLimitBucketID]time.Time{},
		ComputedKeyPrefixes: map[RateLimitBucketID]string{},
	}
	for _, bucketID := range bucketIDs {
		bucket, ok := RateLimitBucketByID(bucketID)
		if !ok {
			decision.Allowed = false
			decision.Code = "auth.rate_limited"
			return decision, fmt.Errorf("%w: %s", ErrRateLimitBucketUnknown, bucketID)
		}
		computed, err := ComputeRateLimitBucketKey(ctx, e.Peppers, bucket.ID, input)
		if err != nil {
			decision = denyRateLimitDecision(decision, bucket, now, time.Time{}, true)
			return decision, err
		}
		window, err := bucket.WindowFor(input)
		if err != nil {
			decision = denyRateLimitDecision(decision, bucket, now, time.Time{}, true)
			return decision, err
		}
		decision.ComputedKeyPrefixes[bucket.ID] = safeRateLimitKeyPrefix(computed.Value)
		result, storeErr := incrementRateLimitStore(ctx, e.Redis, computed.Value, bucket, window, now)
		if storeErr != nil {
			if bucket.RedisUnavailable == rateLimitRedisPostgresFallback {
				recordRateLimitPostgresFallbackState(bucket.ID, input, true)
				fallbackResult, fallbackErr := incrementRateLimitStore(ctx, e.Fallback, computed.Value, bucket, window, now)
				if fallbackErr != nil {
					decision = denyRateLimitDecision(decision, bucket, now, time.Time{}, true)
					continue
				}
				decision.FallbackBuckets = append(decision.FallbackBuckets, bucket.ID)
				result = fallbackResult
			} else {
				decision = denyRateLimitDecision(decision, bucket, now, time.Time{}, true)
				continue
			}
		} else if bucket.RedisUnavailable == rateLimitRedisPostgresFallback {
			recordRateLimitPostgresFallbackState(bucket.ID, input, false)
			if result.Allowed && !e.PrimaryIsFallback {
				auditResult, auditErr := incrementRateLimitStore(ctx, e.Fallback, computed.Value, bucket, window, now)
				if auditErr != nil {
					decision = denyRateLimitDecision(decision, bucket, now, time.Time{}, true)
					continue
				}
				result = stricterRateLimitResult(result, auditResult)
			}
		}
		decision.RemainingByBucket[bucket.ID] = result.Remaining
		decision.ResetAtByBucket[bucket.ID] = result.ResetAt
		if !result.Allowed {
			decision = denyRateLimitDecision(decision, bucket, now, result.ResetAt, false)
		}
	}
	return decision, nil
}

func (b RateLimitBucket) WindowFor(input RateLimitKeyInput) (time.Duration, error) {
	switch b.WindowSource {
	case "":
		if b.Window <= 0 {
			return 0, ErrRateLimitWindowMissing
		}
		return b.Window, nil
	case "proof_flow_ttl":
		return validatedDynamicRateLimitWindow(input.ProofFlowTTL, b.WindowSource)
	case "challenge_ttl":
		return validatedDynamicRateLimitWindow(input.ChallengeTTL, b.WindowSource)
	default:
		return 0, fmt.Errorf("%w: %s", ErrRateLimitWindowMissing, b.WindowSource)
	}
}

func validatedDynamicRateLimitWindow(window time.Duration, source string) (time.Duration, error) {
	if window <= 0 {
		return 0, fmt.Errorf("%w: %s", ErrRateLimitWindowMissing, source)
	}
	return window, nil
}

func NewMemoryRateLimitCounterStore() *MemoryRateLimitCounterStore {
	return &MemoryRateLimitCounterStore{buckets: map[string]memoryRateLimitBucket{}}
}

func NewPostgresRateLimitCounterStore(db RateLimitSQLStore) *PostgresRateLimitCounterStore {
	return &PostgresRateLimitCounterStore{DB: db}
}

func (s *MemoryRateLimitCounterStore) IncrementRateLimit(_ context.Context, key string, window time.Duration, limit int, now time.Time) (RateLimitCounterResult, error) {
	if s == nil || strings.TrimSpace(key) == "" || window <= 0 || limit <= 0 {
		return RateLimitCounterResult{}, ErrRateLimitStoreUnavailable
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.buckets == nil {
		s.buckets = map[string]memoryRateLimitBucket{}
	}
	current := s.buckets[key]
	if current.resetAt.IsZero() || !now.Before(current.resetAt) {
		_, resetAt := rateLimitWindowBounds(now, window)
		current = memoryRateLimitBucket{resetAt: resetAt}
	}
	if current.count >= limit {
		s.buckets[key] = current
		return RateLimitCounterResult{Allowed: false, Remaining: 0, ResetAt: current.resetAt, Count: current.count}, nil
	}
	current.count++
	s.buckets[key] = current
	return RateLimitCounterResult{Allowed: true, Remaining: limit - current.count, ResetAt: current.resetAt, Count: current.count}, nil
}

func (s *PostgresRateLimitCounterStore) IncrementRateLimit(ctx context.Context, key string, window time.Duration, limit int, now time.Time) (RateLimitCounterResult, error) {
	return RateLimitCounterResult{}, ErrRateLimitBucketUnknown
}

func (s *PostgresRateLimitCounterStore) IncrementRateLimitBucket(ctx context.Context, bucket RateLimitBucket, key string, window time.Duration, limit int, now time.Time) (RateLimitCounterResult, error) {
	storageID := bucket.ID
	if bucket.StorageID != "" {
		storageID = bucket.StorageID
	}
	return s.increment(ctx, string(storageID), key, window, limit, now)
}

func (s *PostgresRateLimitCounterStore) increment(ctx context.Context, bucketID string, key string, window time.Duration, limit int, now time.Time) (RateLimitCounterResult, error) {
	if s == nil || s.DB == nil || strings.TrimSpace(bucketID) == "" || strings.TrimSpace(key) == "" || window <= 0 || limit <= 0 {
		return RateLimitCounterResult{}, ErrRateLimitStoreUnavailable
	}
	windowStart, resetAt, windowSeconds := rateLimitWindowBoundsSeconds(now, window)
	if windowSeconds <= 0 {
		return RateLimitCounterResult{}, ErrRateLimitStoreUnavailable
	}
	now = now.UTC()
	var count int
	var storedResetAt time.Time
	err := s.DB.QueryRow(ctx, `
		INSERT INTO auth_rate_limit_counter (
		  bucket_id, bucket_key_hash, window_start, window_seconds,
		  count, reset_at, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, 1, $5, $6, $6)
		ON CONFLICT (bucket_id, bucket_key_hash, window_start)
		DO UPDATE SET
		  count = auth_rate_limit_counter.count + 1,
		  updated_at = EXCLUDED.updated_at
		RETURNING count, reset_at
	`, bucketID, rateLimitStoreKeyHash(key), windowStart, windowSeconds, resetAt, now).Scan(&count, &storedResetAt)
	if err != nil {
		return RateLimitCounterResult{}, err
	}
	remaining := limit - count
	if remaining < 0 {
		remaining = 0
	}
	return RateLimitCounterResult{
		Allowed:   count <= limit,
		Remaining: remaining,
		ResetAt:   storedResetAt.UTC(),
		Count:     count,
	}, nil
}

func rateLimitWindowBounds(now time.Time, window time.Duration) (time.Time, time.Time) {
	start, resetAt, _ := rateLimitWindowBoundsSeconds(now, window)
	return start, resetAt
}

func rateLimitWindowBoundsSeconds(now time.Time, window time.Duration) (time.Time, time.Time, int) {
	windowSeconds := int(window.Seconds())
	if windowSeconds <= 0 {
		now = now.UTC()
		return now, now, 0
	}
	now = now.UTC()
	start := time.Unix((now.Unix()/int64(windowSeconds))*int64(windowSeconds), 0).UTC()
	return start, start.Add(time.Duration(windowSeconds) * time.Second), windowSeconds
}

func incrementRateLimitStore(ctx context.Context, store RateLimitCounterStore, key string, bucket RateLimitBucket, window time.Duration, now time.Time) (RateLimitCounterResult, error) {
	if store == nil {
		return RateLimitCounterResult{}, ErrRateLimitStoreUnavailable
	}
	if bucketAware, ok := store.(RateLimitBucketCounterStore); ok {
		result, err := bucketAware.IncrementRateLimitBucket(ctx, bucket, key, window, bucket.Limit, now)
		if err != nil {
			return RateLimitCounterResult{}, err
		}
		return result, nil
	}
	result, err := store.IncrementRateLimit(ctx, key, window, bucket.Limit, now)
	if err != nil {
		return RateLimitCounterResult{}, err
	}
	return result, nil
}

func stricterRateLimitResult(primary RateLimitCounterResult, audit RateLimitCounterResult) RateLimitCounterResult {
	if !primary.Allowed {
		if audit.ResetAt.After(primary.ResetAt) {
			primary.ResetAt = audit.ResetAt
		}
		if audit.Remaining < primary.Remaining {
			primary.Remaining = audit.Remaining
		}
		if audit.Count > primary.Count {
			primary.Count = audit.Count
		}
		return primary
	}
	if !audit.Allowed {
		return audit
	}
	if audit.Remaining < primary.Remaining {
		primary.Remaining = audit.Remaining
	}
	if audit.ResetAt.After(primary.ResetAt) {
		primary.ResetAt = audit.ResetAt
	}
	if audit.Count > primary.Count {
		primary.Count = audit.Count
	}
	return primary
}

func denyRateLimitDecision(decision RateLimitDecision, bucket RateLimitBucket, now time.Time, resetAt time.Time, failClosed bool) RateLimitDecision {
	decision.Allowed = false
	if decision.Code == "" || rateLimitErrorPriority(bucket.ErrorCode) > rateLimitErrorPriority(decision.Code) {
		decision.Code = bucket.ErrorCode
	}
	if failClosed {
		decision.FailClosedBuckets = append(decision.FailClosedBuckets, bucket.ID)
	} else {
		decision.ExceededBuckets = append(decision.ExceededBuckets, bucket.ID)
	}
	retryAfter := retryAfterSecondsForBucket(bucket, now, resetAt)
	if retryAfter > decision.RetryAfterSeconds {
		decision.RetryAfterSeconds = retryAfter
	}
	return decision
}

func recordRateLimitPostgresFallbackState(bucketID RateLimitBucketID, input RateLimitKeyInput, active bool) {
	value := 0.0
	if active {
		value = 1
	}
	recordAuthGauge("auth_rate_limit_postgres_fallback_active", map[string]string{
		"bucket":  string(bucketID),
		"purpose": rateLimitMetricPurpose(bucketID, input),
	}, value)
}

func rateLimitMetricPurpose(bucketID RateLimitBucketID, input RateLimitKeyInput) string {
	if strings.TrimSpace(string(input.Purpose)) != "" {
		return string(input.Purpose)
	}
	value := string(bucketID)
	switch {
	case strings.Contains(value, "otp"):
		return "otp"
	case strings.Contains(value, "support_recovery"):
		return "support_recovery"
	case strings.Contains(value, "step_up"):
		return "step_up"
	default:
		return "auth"
	}
}

func rateLimitErrorPriority(code string) int {
	switch code {
	case "auth.otp_max_attempts":
		return 30
	case "auth.step_up_proof_invalid":
		return 20
	case "auth.rate_limited":
		return 10
	default:
		return 0
	}
}

func retryAfterSecondsForBucket(bucket RateLimitBucket, now time.Time, resetAt time.Time) int {
	capSeconds := bucket.RetryAfterCapSeconds
	if capSeconds <= 0 {
		capSeconds = rateLimitDefaultRetryAfterCapSeconds
	}
	if resetAt.IsZero() {
		return capSeconds
	}
	seconds := int(math.Ceil(resetAt.Sub(now).Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	if seconds > capSeconds {
		return capSeconds
	}
	return seconds
}

func rateLimitKeyMaterials(bucket RateLimitBucket, input RateLimitKeyInput) ([]string, error) {
	switch bucket.ID {
	case BucketOTPSendPhonePurpose10m, BucketOTPSendPhonePurpose24h, BucketOTPSendPhonePurpose24hDemo, BucketProofVerifyHandoffPhonePurpose10m:
		return []string{
				digestRateLimitMaterial("phone_hmac", input.PhoneHMAC),
				proofPurposeRateLimitMaterial(input.Purpose),
			}, firstRateLimitMaterialError(
				validateRequiredDigest("phone_hmac", input.PhoneHMAC),
				validateProofPurpose(input.Purpose),
			)
	case BucketOTPSendIPNetworkPurpose10m:
		return []string{
				digestRateLimitMaterial("ip_network_hash", input.IPNetworkHash),
				proofPurposeRateLimitMaterial(input.Purpose),
			}, firstRateLimitMaterialError(
				validateRequiredDigest("ip_network_hash", input.IPNetworkHash),
				validateProofPurpose(input.Purpose),
			)
	case BucketOTPSendDevicePurpose10m:
		deviceMaterial, err := deviceOrFingerprintRateLimitMaterial(input)
		if err != nil {
			return nil, err
		}
		if err := validateProofPurpose(input.Purpose); err != nil {
			return nil, err
		}
		return []string{deviceMaterial, proofPurposeRateLimitMaterial(input.Purpose)}, nil
	case BucketProofResendDecision30s:
		return singleStringRateLimitMaterial("proof_send_decision_id", input.ProofSendDecisionID, requireUUIDRateLimitMaterial)
	case BucketProofVerifyHandoffFlowTTL:
		if err := validateRequiredDigest("kratos_flow_ref_hash", input.KratosFlowRefHash); err != nil {
			return nil, err
		}
		return []string{digestRateLimitMaterial("kratos_flow_ref_hash", input.KratosFlowRefHash)}, nil
	case BucketIdentityAdapterContextSession60s:
		return singleStringRateLimitMaterial("kratos_session_id_hash", input.KratosSessionIDHash, requireHMACReferenceRateLimitMaterial)
	case BucketStepUpChallengeActorAction10m:
		actor, err := requireUUIDRateLimitMaterial("actor_id", input.ActorID)
		if err != nil {
			return nil, err
		}
		action, err := requireActionKeyRateLimitMaterial(input.ActionKey)
		if err != nil {
			return nil, err
		}
		return []string{actor, action}, nil
	case BucketStepUpChallengeTargetAction30m:
		target, err := requireTargetHashRateLimitMaterial(input.TargetHash)
		if err != nil {
			return nil, err
		}
		action, err := requireActionKeyRateLimitMaterial(input.ActionKey)
		if err != nil {
			return nil, err
		}
		return []string{target, action}, nil
	case BucketStepUpProofVerifyChallengeTTL:
		return singleStringRateLimitMaterial("challenge_id", input.ChallengeID, requireUUIDRateLimitMaterial)
	case BucketStepUpTokenConsumeDenialActorActionTarget5m:
		actor, err := requireUUIDRateLimitMaterial("actor_id", input.ActorID)
		if err != nil {
			return nil, err
		}
		action, err := requireActionKeyRateLimitMaterial(input.ActionKey)
		if err != nil {
			return nil, err
		}
		target, err := requireTargetHashRateLimitMaterial(input.TargetHash)
		if err != nil {
			return nil, err
		}
		return []string{actor, action, target}, nil
	case BucketSupportRecoveryRiskUnlockCase24h:
		return singleStringRateLimitMaterial("case_id", input.CaseID, requireUUIDRateLimitMaterial)
	default:
		return nil, fmt.Errorf("%w: %s", ErrRateLimitBucketUnknown, bucket.ID)
	}
}

func firstRateLimitMaterialError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			if strings.Contains(err.Error(), "digest") {
				return fmt.Errorf("%w: %v", ErrRateLimitKeyMaterialMissing, err)
			}
			return err
		}
	}
	return nil
}

func digestRateLimitMaterial(field string, value []byte) string {
	return field + ":" + hex.EncodeToString(value)
}

func proofPurposeRateLimitMaterial(purpose ProofPurpose) string {
	return "purpose:" + string(purpose)
}

func validateProofPurpose(purpose ProofPurpose) error {
	switch purpose {
	case ProofPurposeLogin, ProofPurposeStepUp, ProofPurposePhoneChange, ProofPurposeAccountRecovery, ProofPurposeInitialOwnerSignup:
		return nil
	default:
		return fmt.Errorf("%w: purpose", ErrRateLimitKeyMaterialMissing)
	}
}

func deviceOrFingerprintRateLimitMaterial(input RateLimitKeyInput) (string, error) {
	if strings.TrimSpace(input.DeviceBindingID) != "" {
		return requireUUIDRateLimitMaterial("device_binding_id", input.DeviceBindingID)
	}
	if strings.TrimSpace(input.ClientFingerprintHash) != "" {
		material, err := requireHMACReferenceRateLimitMaterial("client_fingerprint_hash", input.ClientFingerprintHash)
		if err != nil {
			return "", err
		}
		return material, nil
	}
	return "", fmt.Errorf("%w: device_binding_id/client_fingerprint", ErrRateLimitKeyMaterialMissing)
}

func singleStringRateLimitMaterial(field string, value string, require func(string, string) (string, error)) ([]string, error) {
	material, err := require(field, value)
	if err != nil {
		return nil, err
	}
	return []string{material}, nil
}

func requireUUIDRateLimitMaterial(field string, value string) (string, error) {
	value, err := requireSafeRateLimitMaterial(field, value)
	if err != nil {
		return "", err
	}
	if !uuidStringPattern.MatchString(value) {
		return "", fmt.Errorf("%w: %s", ErrRateLimitUnsafeKeyMaterial, field)
	}
	return field + ":" + strings.ToLower(value), nil
}

func requireHMACReferenceRateLimitMaterial(field string, value string) (string, error) {
	value, err := requireSafeRateLimitMaterial(field, value)
	if err != nil {
		return "", err
	}
	if err := validateRateLimitHashReference(value); err != nil {
		return "", fmt.Errorf("%w: %s", ErrRateLimitUnsafeKeyMaterial, field)
	}
	return field + ":" + value, nil
}

func validateRateLimitHashReference(value string) error {
	if strings.HasPrefix(value, "hmac-sha256:") {
		digest, err := hex.DecodeString(strings.TrimPrefix(value, "hmac-sha256:"))
		if err != nil || len(digest) != sha256.Size || allZeroDigest(digest) {
			return ErrRateLimitUnsafeKeyMaterial
		}
		return nil
	}
	if strings.HasPrefix(value, "v1:") {
		parts := strings.Split(value, ":")
		if len(parts) != 3 || parts[1] == "" || parts[2] == "" {
			return ErrRateLimitUnsafeKeyMaterial
		}
		if _, err := requireSafeRateLimitMaterial("hash_reference_id", parts[1]); err != nil {
			return ErrRateLimitUnsafeKeyMaterial
		}
		digest, err := base64.RawURLEncoding.DecodeString(parts[2])
		if err != nil || len(digest) != sha256.Size || allZeroDigest(digest) {
			return ErrRateLimitUnsafeKeyMaterial
		}
		return nil
	}
	return ErrRateLimitUnsafeKeyMaterial
}

func requireActionKeyRateLimitMaterial(value string) (string, error) {
	value, err := requireSafeRateLimitMaterial("action_key", value)
	if err != nil {
		return "", err
	}
	if !regexp.MustCompile(`^[a-z][a-z0-9_]{1,127}$`).MatchString(value) {
		return "", fmt.Errorf("%w: action_key", ErrRateLimitUnsafeKeyMaterial)
	}
	return "action_key:" + value, nil
}

func requireTargetHashRateLimitMaterial(value string) (string, error) {
	value, err := requireSafeRateLimitMaterial("target_hash", value)
	if err != nil {
		return "", err
	}
	parsed, err := ParseTargetHash(value)
	if err != nil {
		return "", fmt.Errorf("%w: target_hash", ErrRateLimitUnsafeKeyMaterial)
	}
	if _, err := requireSafeRateLimitMaterial("target_hash_pepper_id", parsed.PepperID); err != nil {
		return "", fmt.Errorf("%w: target_hash", ErrRateLimitUnsafeKeyMaterial)
	}
	return "target_hash:" + value, nil
}

func requireSafeRateLimitMaterial(field string, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", fmt.Errorf("%w: %s", ErrRateLimitKeyMaterialMissing, field)
	}
	if containsUnsafeRateLimitMaterial(trimmed) || !safeRateLimitMaterialPattern.MatchString(trimmed) {
		return "", fmt.Errorf("%w: %s", ErrRateLimitUnsafeKeyMaterial, field)
	}
	return trimmed, nil
}

func containsUnsafeRateLimitMaterial(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	if lower == "" {
		return true
	}
	if net.ParseIP(lower) != nil || rawIPv4Pattern.MatchString(lower) {
		return true
	}
	phoneCompact := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", ".", "").Replace(lower)
	if rawIndiaPhonePattern.MatchString(phoneCompact) {
		return true
	}
	for _, token := range []string{
		"bearer",
		"cookie",
		"set-cookie",
		"token",
		"otp",
		"private_key",
		"provider_payload",
		"provider_secret",
		"raw_phone",
		"phone_number",
		"raw_ip",
		"ip_address",
		"user-agent",
		"mozilla",
		"webauthn",
		"totp",
		"secret",
	} {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

func safeRateLimitKeyPrefix(value string) string {
	parts := strings.Split(value, ":")
	if len(parts) < 3 {
		return ""
	}
	digest := parts[len(parts)-1]
	if len(digest) > 12 {
		digest = digest[:12]
	}
	return parts[0] + ":" + parts[1] + ":" + digest
}

func rateLimitStoreKeyHash(key string) []byte {
	sum := sha256.Sum256([]byte("auth-rate-limit-counter-key-v1\x00" + key))
	return sum[:]
}
