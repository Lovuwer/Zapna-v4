# V2-026 Rate Limits Redis Degraded Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the normative V2-026 rate-limit buckets, HMAC key derivation, Retry-After behavior, Redis degradation rules, and capacity drill evidence.
**Architecture:** Redis is the primary short-window counter store. Buckets marked Postgres fallback use persisted counters when Redis is unavailable; buckets marked fail-closed deny without leaking account or phone state.
**Tech Stack:** Go 1.26.4, Redis client seam, Postgres 16.8 fallback counters, existing `services/core/internal/ratelimit`, existing V2-004 problem envelope.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: FR-026-002, FR-026-018, FR-026-024, Rate Limits and Redis Degraded Mode, Non-Functional Requirements, Unit Tests, Concurrency Tests
- Existing files: `services/core/internal/ratelimit/policy.go`, `services/core/internal/ratelimit/middleware.go`, `services/core/config/api_rate_limit_policy.v1.json`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for replay-safe counter updates.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/internal/ratelimit/policy.go`
- Modify: `services/core/internal/ratelimit/middleware.go`
- Modify: `services/core/internal/ratelimit/ratelimit_test.go`
- Create: `services/core/internal/authstepup/rate_limit.go`
- Create: `services/core/internal/authstepup/rate_limit_test.go`
- Create: `services/core/internal/authstepup/rate_limit_integration_test.go`
- Modify: `services/core/config/api_rate_limit_policy.v1.json`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Tasks

- [ ] Add OTP send bucket `phone_hmac + purpose`, 10 minutes, limit 3, Redis plus Postgres audit counter, Postgres fallback, `auth.rate_limited`.
- [ ] Add OTP send bucket `phone_hmac + purpose`, 24 hours, limit 10, Redis plus Postgres audit counter, Postgres fallback, `auth.rate_limited`.
- [ ] Add OTP send bucket `ip_network_hash + purpose`, 10 minutes, limit 20, Redis only, fail closed, `auth.rate_limited`.
- [ ] Add OTP send bucket `device_binding_id/client_fingerprint + purpose`, 10 minutes, limit 5, Redis only, fail closed, `auth.rate_limited`.
- [ ] Add proof resend bucket `proof_send_decision_id`, 30 seconds, limit 1, Redis plus send decision row, Postgres fallback, `auth.rate_limited`.
- [ ] Add proof verify handoff bucket `kratos_flow_ref_hash`, proof flow TTL, limit 5, Kratos flow state plus Zapna audit counter, fail closed if Kratos unavailable, `auth.otp_max_attempts`.
- [ ] Add proof verify handoff bucket `phone_hmac + purpose`, 10 minutes, limit 10, Redis plus Postgres audit counter, Postgres fallback, `auth.rate_limited`.
- [ ] Add identity adapter context bucket `kratos_session_id_hash`, 60 seconds, limit 60, Redis plus Postgres audit counter, Postgres fallback, `auth.rate_limited`.
- [ ] Add step-up challenge create bucket `actor_id + action_key`, 10 minutes, limit 3, Redis plus Postgres audit counter, Postgres fallback, `auth.rate_limited`.
- [ ] Add step-up challenge create bucket `target_hash + action_key`, 30 minutes, limit 5, Redis plus Postgres audit counter, Postgres fallback, `auth.rate_limited`.
- [ ] Add step-up proof verify bucket `challenge_id`, challenge TTL, limit 5, challenge row, Postgres fallback, `auth.step_up_proof_invalid`.
- [ ] Add step-up token consume denials bucket `actor_id + action_key + target_hash`, 5 minutes, limit 10, Redis only, fail closed, `auth.rate_limited`.
- [ ] Add support recovery risk unlock bucket `case_id`, 24 hours, limit 3 approval attempts, Postgres case row, Postgres fallback, `auth.rate_limited`.
- [ ] Derive all bucket keys from HMAC hashes or opaque IDs and reject raw phone, raw token, full IP, user agent, and provider payload input.
- [ ] Compute `Retry-After` as max seconds until all exceeded buckets regain quota, capped at 3600 seconds except daily OTP buckets capped at 86400 seconds.
- [ ] Add a staging drill command/report contract for 500 OTP sends/minute, 100 step-up challenge creates/minute, and 200 adapter-context checks/minute for 15 minutes with p95 under 2x normal SLO and no missed hard limits.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/ratelimit ./internal/authstepup -run "TestRateLimit|TestRetryAfter|TestRedisUnavailable|TestBucketKey" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-026
corepack pnpm repo:observability -- --spec V2-026 --report json
```

Expected output:

- Boundary tests pass for every bucket threshold and exact `Retry-After` result.
- Redis unavailable tests prove Postgres fallback or fail-closed behavior per table row.
- Observability gate recognizes rate-limit metrics and Redis fallback/fail-closed alert inputs or reports exact missing plan-22 artifacts.

## Acceptance Criteria

- [ ] Exact V2-026 thresholds, windows, bucket keys, counters, and errors are implemented.
- [ ] Rate limiting happens before account lookup for OTP send.
- [ ] Redis degradation never permits unsafe proof dispatch or protected mutation.
- [ ] Rate-limit keys contain no raw phone, token, full IP, or user-agent values.
