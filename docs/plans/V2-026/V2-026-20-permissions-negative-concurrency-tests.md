# V2-026 Permissions Negative Concurrency Tests Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the cross-slice permission, negative, concurrency, contract, and E2E/security test matrix required before V2-026 can be considered ready for independent review.
**Architecture:** Tests reuse shared fixtures for RLS, route inventory, action registry, target loading, tenant binding, capability assertions, and audit assertions. Copy-pasted per-route authorization setup is rejected by review.
**Tech Stack:** Go 1.26.4 test suite, Node.js repo gates, Postgres integration tests, generated client contract tests, existing launch smoke harness.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: Permissions Matrix, Testing Plan, Acceptance Criteria, Failure Modes, Edge Cases
- Depends on: plans 01 through 19

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:systematic-debugging` before fixing any failed test.
- [ ] Use `superpowers:review-failure-invariants` if the same failure class appears twice.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/testfixtures/fixtures.go`
- Create: `services/core/internal/authstepup/permissions_matrix_test.go`
- Create: `services/core/internal/authstepup/negative_test.go`
- Create: `services/core/internal/authstepup/concurrency_test.go`
- Create: `services/core/internal/authstepup/e2e_contract_test.go`
- Create: `packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json`
- Create: `packages/api-contracts/fixtures/v2-026-client-analytics.invalid.json`
- Modify: `scripts/launch/smoke.ts`
- Modify: `scripts/repo/api-gate.test.mjs`

## Tasks

- [ ] Add shared fixtures for actor identity, capabilities, device bindings, proof send decisions, phone risk, registry rows, challenges, tokens, target objects, platform cases, two-person approvals, support recovery cases, and audit events.
- [ ] Add permission tests for every matrix row: login proof, identity context, challenge create, proof verify, token consume, two-person approve, support recovery unlock, phone blocklist write, read another actor sessions, revoke another actor session, and registry migration ownership.
- [ ] Add negative tests for base-session-only challenge verify, stolen session without proof, expired Kratos proof evidence, staff SMS OTP for staff proof, same approver, same session, same device, unsupported support recovery risk states, platform member without case, role string without capability, cross-tenant target ID, token replay, nonce mismatch, target mismatch, route mismatch, action mismatch, capability mismatch, device mismatch, stale session, revoked session, disabled registry row, and expired token.
- [ ] Add concurrency tests for parallel adapter-context mutation, concurrent Kratos revocation during challenge creation, concurrent assurance downgrade during challenge creation, exactly-one token consume success, OTP resend race across all buckets, and registry disable during challenge/token consume.
- [ ] Add contract tests for every auth endpoint success response, stable error response, idempotency replay, idempotency mismatch, own-actor case, and cross-actor case.
- [ ] Add generated-client tests proving TypeScript clients expose auth problem codes as typed discriminated unions.
- [ ] Add E2E smoke definitions for customer login, unknown/registered phone timing parity, account deletion fresh proof, payment method target mismatch, payout config second approver, staff compliance query, recycled-number support review, and support recovery rollback.
- [ ] Add mobile/web security tests for secure storage, local cache raw value rejection, old runtime typed upgrade error, same-device continuation after restart, and offline high-risk queue denial.
- [ ] Add API gate tests that reject copy-pasted per-route authorization setup when shared helpers exist.

## Verification Commands

```powershell
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup ./internal/db -run "Test.*Integration|Test.*Concurrency|Test.*RLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-026
corepack pnpm api:compat --report json --spec V2-026
corepack pnpm repo:test:unit --report json
corepack pnpm repo:typecheck --report json
corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-e2e --actor-role role:sre_oncall --request-id req_v2_026_e2e_001
```

Expected output:

- Unit and integration tests pass in a provisioned environment.
- If staging smoke, Postgres, Redis, Kratos, provider fakes, mobile harness, or device-lab proof is unavailable, command output records the exact blocker and this slice remains blocked.
- Contract gates reject unregistered auth codes and unknown client error variants.

## Acceptance Criteria

- [ ] The V2-026 negative matrix is executable and passes.
- [ ] Concurrency tests prove no duplicate device mutation, no double token consume, and exact rate-limit thresholds.
- [ ] E2E smoke either passes or records exact missing staging harness prerequisites.
- [ ] Shared fixtures prevent divergent protected-route authorization tests.
