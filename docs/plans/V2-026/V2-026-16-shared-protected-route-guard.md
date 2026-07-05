# V2-026 Shared Protected Route Guard Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the shared protected route guard that consumes step-up tokens before downstream business logic can run.
**Architecture:** Protected routes use an internal guard, not a public consume endpoint. The guard verifies JOSE profile, registry route pattern, current capability, server-loaded target hash, challenge/token rows, nonce, session, device, tenant, and single-use consume before allowing downstream execution.
**Tech Stack:** Go 1.26.4, Huma/chi middleware patterns, pgx v5, Postgres conditional update, JOSE verifier, authz object predicates, V2-004 route metadata.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: FR-026-012, FR-026-027, Shared Protected Route Guard, Domain Invariants, Failure Modes, Edge Cases, Permission and Negative Tests, Concurrency Tests
- Depends on: plans 05, 06, 07, 08, 10, 14, and 15

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/protected_route_guard.go`
- Create: `services/core/internal/authstepup/protected_route_guard_test.go`
- Create: `services/core/internal/authstepup/token_consume.go`
- Create: `services/core/internal/authstepup/token_consume_test.go`
- Create: `services/core/internal/authstepup/token_consume_integration_test.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/apiversioning/protected_route_guard.go`
- Modify: `services/core/internal/apiversioning/protected_route_guard_test.go`

## Tasks

- [ ] Read `X-Step-Up-Token` and return `auth.step_up_required` for missing token on registered protected routes.
- [ ] Verify compact JWS/JWT signature, `alg`, `kid`, audience, expiry, issuer, `sid`, `did`, nullable `tenant_id`, `action_key`, `capability`, `target_hash`, `nonce_hash`, `challenge_id`, `registry_version`, and `jti`.
- [ ] Load the registry row by `action_key` and route pattern.
- [ ] Deny unregistered routes with `auth.step_up_action_not_registered`.
- [ ] Deny disabled or non-enforce rows with `auth.step_up_action_disabled`.
- [ ] Recheck current actor holds the exact registry capability.
- [ ] Recompute target hash from the server-loaded target object using the pepper id embedded in the stored `target_hash`.
- [ ] Load challenge/token rows and compare nonce hash, capability, target hash, tenant ID, session ID, device binding ID, challenge ID, registry version, and token status.
- [ ] Consume `auth_step_up_token` with one conditional SQL update where `status = 'issued' and expires_at > now()`.
- [ ] Emit `auth.step_up.consumed` or `auth.step_up.denied` before returning.
- [ ] Ensure downstream route execution occurs only after successful consume.
- [ ] Add negative tests for replay, expired token, revoked token, target mismatch, route mismatch, action mismatch, capability mismatch, device mismatch, session mismatch, tenant mismatch, stale session, revoked session, disabled registry row, and nonce mismatch.
- [ ] Add concurrency test where two concurrent consumes of one token produce exactly one success.
- [ ] Add test proving token is consumed even when downstream business validation later fails.
- [ ] Add latency instrumentation and tests for step-up token consumption p95 `<= 80 ms` for guard decision excluding downstream business logic.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authstepup ./internal/authz ./internal/api ./internal/apiversioning -run "TestProtectedRouteGuard|TestTokenConsume|TestRouteRecord|TestStepUp" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestTokenConsumeIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:check-drift --report json --spec V2-026
```

Expected output:

- Guard tests deny every mismatch case without downstream execution.
- Integration test proves durable single-use consume under concurrency.
- API drift gate fails any sample protected route without registry metadata.

## Acceptance Criteria

- [ ] Protected endpoints consume step-up tokens through the shared guard before business logic.
- [ ] Base session, valid signature alone, decoded claims alone, and Kratos assurance alone cannot authorize protected actions.
- [ ] Token replay and concurrent consume are safe.
- [ ] Denials are audited and non-disclosing.
