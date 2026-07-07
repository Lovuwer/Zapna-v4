package ratelimit

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/zapna/core/internal/api"
)

const (
	PolicyHeader        = "X-Zapna-RateLimit-Policy"
	PolicyVersionHeader = "X-Zapna-RateLimit-Policy-Version"
)

type Limiter struct {
	mu      sync.Mutex
	buckets map[string]bucket
	Now     func() time.Time
}

type bucket struct {
	remaining int
	resetAt   time.Time
}

func NewLimiter() *Limiter {
	return &Limiter{buckets: map[string]bucket{}, Now: time.Now}
}

func (l *Limiter) Allow(policy Policy, key string) (allowed bool, remaining int, resetAt time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.buckets == nil {
		l.buckets = map[string]bucket{}
	}
	now := l.Now().UTC()
	window := policy.Window()
	if policy.PolicyKey == "" || policy.PolicyVersion <= 0 || policy.Limit <= 0 || window <= 0 {
		return false, 0, now.Add(policyFailClosedRetryAfter(policy))
	}
	id := policy.PolicyKey + "\x00" + strconv.Itoa(policy.PolicyVersion) + "\x00" + key
	current := l.buckets[id]
	if current.resetAt.IsZero() || !now.Before(current.resetAt) {
		current = bucket{remaining: policy.Limit, resetAt: now.Add(window)}
	}
	if current.remaining <= 0 {
		l.buckets[id] = current
		return false, 0, current.resetAt
	}
	current.remaining--
	l.buckets[id] = current
	return true, current.remaining, current.resetAt
}

func Middleware(limiter *Limiter, policy Policy, bucketKey func(*http.Request) string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		allowed, remaining, resetAt := limiter.Allow(policy, bucketKey(r))
		ApplyHeaders(w.Header(), policy, remaining, resetAt)
		if !allowed {
			requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
			w.Header().Set(api.RequestIDHeader, requestID)
			w.Header().Set("Retry-After", strconv.Itoa(policyRetryAfterSeconds(policy, resetAt, limiter.Now().UTC())))
			problem := api.NewProblem(policy.ExceededProblemCode(), requestID, nil, ProblemMeta(policy))
			w.Header().Set("Content-Type", api.ProblemContentType)
			w.WriteHeader(problem.Status)
			_ = json.NewEncoder(w).Encode(problem)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func ApplyHeaders(header http.Header, policy Policy, remaining int, resetAt time.Time) {
	header.Set("RateLimit-Limit", strconv.Itoa(policy.Limit))
	header.Set("RateLimit-Remaining", strconv.Itoa(remaining))
	header.Set("RateLimit-Reset", strconv.FormatInt(resetAt.Unix(), 10))
	if policy.PolicyKey != "" {
		header.Set(PolicyHeader, policy.PolicyKey)
	}
	if policy.PolicyVersion > 0 {
		header.Set(PolicyVersionHeader, strconv.Itoa(policy.PolicyVersion))
	}
}

func ProblemMeta(policy Policy) map[string]any {
	meta := map[string]any{}
	if policy.PolicyKey != "" {
		meta["rate_limit_policy"] = policy.PolicyKey
	}
	if policy.PolicyVersion > 0 {
		meta["rate_limit_policy_version"] = policy.PolicyVersion
	}
	if len(meta) == 0 {
		return nil
	}
	return meta
}

func policyRetryAfterSeconds(policy Policy, resetAt time.Time, now time.Time) int {
	seconds := int(math.Ceil(resetAt.Sub(now).Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	if policy.RetryAfterCapSeconds > 0 && seconds > policy.RetryAfterCapSeconds {
		return policy.RetryAfterCapSeconds
	}
	return seconds
}

func policyFailClosedRetryAfter(policy Policy) time.Duration {
	if policy.RetryAfterCapSeconds > 0 {
		return time.Duration(policy.RetryAfterCapSeconds) * time.Second
	}
	return time.Second
}
