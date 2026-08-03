# V2-026 Step-Up Challenge Create API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement `POST /v1/auth/step-up/challenges` for registered protected actions.
**Architecture:** Challenge creation validates current adapter context, registry row, capability, target ownership, tenant or case binding, device posture, phone risk, nonce generation, rate limits, audit, and idempotency before any proof challenge is sent.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, Postgres transactions, V2-004 idempotency, authstepup registry/target/nonce helpers.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: FR-026-009, FR-026-010, FR-026-019, `POST /v1/auth/step-up/challenges`, Proof policy semantics, Permissions Matrix, Edge Cases, Testing Plan
- Depends on: plans 03, 04, 05, 07, 09, and 10

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql`
- Modify: `services/core/internal/db/queries/v2_026_auth_step_up.sql`
- Create: `services/core/internal/authstepup/challenge.go`
- Create: `services/core/internal/authstepup/challenge_test.go`
- Create: `services/core/internal/authstepup/challenge_store.go`
- Create: `services/core/internal/authstepup/challenge_store_test.go`
- Create: `services/core/internal/authstepup/challenge_handlers.go`
- Create: `services/core/internal/authstepup/challenge_handlers_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`

## Tasks

- [ ] Add `auth_step_up_challenge` table fields from the spec, including `id`, `action_key`, `capability`, `registry_version`, nullable `tenant_id`, `actor_id`, Zapna-local `session_id`, nullable `device_binding_id`, `target_type`, `target_id`, `target_hash`, nullable `case_id`, `risk_decision_id`, `challenge_nonce_hash`, `nonce_version`, nullable `proof_method`, `status`, `created_at`, `expires_at`, nullable `proof_verified_at`, and `proof_attempt_count`.
- [ ] Add status checks for `created`, `proof_pending`, `proof_verified`, `token_issued`, `consumed`, `expired`, `denied`, and `cancelled`.
- [ ] Add unique active challenge constraint per `(session_id, action_key, target_hash)` until expiry.
- [ ] Register `POST /v1/auth/step-up/challenges`.
- [ ] Implement request fields `action_key`, `target_type`, `target_id`, nullable `case_id`, and optional `expected_version`.
- [ ] Require `expected_version` for registry actions with authoritative resource-version binding (including `0` for an explicitly unconfigured resource), omit it for unversioned actor/tenant/case actions, and reject unexpected, stale, or mismatched values.
- [ ] Reject WebSocket-only credentials and base-session-only protected route attempts.
- [ ] Load registry row and deny `auth.step_up_action_not_registered` or `auth.step_up_action_disabled` as specified.
- [ ] Check exact capability at challenge creation.
- [ ] Load server-side target object, derive tenant or case source of truth, and compute target hash.
- [ ] Check device posture and phone risk before proof challenge dispatch.
- [ ] Generate and persist challenge nonce hash, returning raw nonce once.
- [ ] Persist challenge row, audit event, and idempotency response in one transaction.
- [ ] Return `challenge_id`, `action_key`, `required_proof_methods`, `expires_in_seconds`, and `nonce`.
- [ ] Add tests for missing registry row, disabled row, missing capability, target not owned, SIM swap risk, recycled-number risk, device risk locked, provider unavailable, and audit unavailable.
- [ ] Add latency instrumentation and tests for step-up challenge creation p95 `<= 300 ms` excluding proof delivery provider latency.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-026
Push-Location services/core; go test ./internal/authstepup ./internal/authz ./internal/httpserver ./internal/api -run "TestChallenge|TestStepUpChallenge|TestTarget|TestNonce|TestIdempotency|TestOpenAPI" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestChallengeStoreIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-026
```

Expected output:

- Challenge tests pass for happy path and every stable denial code listed in the endpoint contract.
- DB integration proves active challenge uniqueness and transaction rollback on audit failure.
- API lint reports route metadata and stable problem codes.

## Acceptance Criteria

- [ ] Step-up challenge creation validates registry, capability, target, tenant/case, session, device, risk, nonce, rate limit, idempotency, and audit.
- [ ] Base-session-only protected route attempts receive `auth.step_up_required`.
- [ ] Token issuance cannot happen from a challenge without fresh proof after challenge creation.
