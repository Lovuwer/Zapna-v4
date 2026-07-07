# V2-026 Kratos Adapter Context Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement Zapna adapter-context validation and mutation behavior for Kratos browser/native session evidence.
**Architecture:** Kratos owns identity, login, recovery, verification, MFA/passkeys, sessions, and session continuation. Zapna validates Kratos evidence, maps it to local actor/device/capability state, writes safe audit events, and fails closed without creating a second refresh-token authority.
**Tech Stack:** Go 1.26.4, pgx v5, Postgres 16.8, V2-004 idempotency, existing audit and tenant context helpers, Ory Kratos adapter seam.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: External Identity Boundary, User Journeys Kratos session continuation, FR-026-004, FR-026-007, FR-026-008, FR-026-019, FR-026-023, Kratos Adapter Context state machine, Failure Modes, Concurrency Tests
- Depends on: plans 01, 02, 04, and 09

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging` before fixing adapter failures.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/kratos_adapter.go`
- Create: `services/core/internal/authstepup/kratos_adapter_test.go`
- Create: `services/core/internal/authstepup/adapter_context_store.go`
- Create: `services/core/internal/authstepup/adapter_context_store_test.go`
- Create: `services/core/internal/authstepup/adapter_context_integration_test.go`
- Modify: `services/core/internal/idempotency/hash.go`
- Modify: `services/core/internal/idempotency/idempotency_test.go`

## Tasks

- [ ] Implement adapter-context validation for Kratos evidence states `active`, `recovery_pending`, `verification_required`, `disabled`, and `unknown`.
- [ ] Map safe Kratos assurance levels and active method names to Zapna proof method classes.
- [ ] Deny missing, expired, revoked, reused, downgraded, unavailable, and ambiguous Kratos evidence with stable problem codes.
- [ ] Hash Kratos identity IDs and session IDs before persistence or audit.
- [ ] Generate or derive Zapna-local opaque `session_id` values and ensure JWT-facing `sid` never contains raw Kratos session ID.
- [ ] Update device posture only through idempotent V2-004 replay keyed by `(tenant_id, scope, key)` and canonical request hash.
- [ ] Exclude `X-Request-ID`, `X-Correlation-ID`, and client operation identifiers from idempotency scope, hash, replay, and conflict authority.
- [ ] Add exact replay tests for matching idempotency key and canonical request hash.
- [ ] Add same-key/non-matching-hash tests returning `409 idempotency.key_reuse`.
- [ ] Add concurrency tests proving parallel adapter-context checks do not create duplicate device posture mutations.
- [ ] Emit `auth.identity_adapter.accepted`, `auth.identity_adapter.denied`, and `auth.identity_adapter.reconciled` without raw tokens, cookies, raw Kratos identifiers, or response bodies.
- [ ] Add latency instrumentation and tests for adapter context validation p95 evidence with target `<= 250 ms` excluding Kratos network latency.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authstepup ./internal/idempotency ./internal/authz ./internal/audit -run "TestKratos|TestAdapterContext|TestIdempotency|TestIdentityAdapter" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestAdapterContextIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-026 --report json
```

Expected output:

- Adapter tests pass for accepted, revoked, expired, reused, downgraded, ambiguous, and unavailable Kratos evidence.
- Idempotency tests pass for exact replay, conflicting replay, tenant separation, and concurrent duplicate requests.
- Security gate reports no local refresh-token authority and no raw session storage.

## Acceptance Criteria

- [ ] Kratos remains the only session continuation and refresh/session lifecycle authority.
- [ ] Zapna denies protected actions when Kratos evidence is unsafe or unavailable.
- [ ] Adapter-context mutation is replay-safe only through V2-004 idempotency records.
- [ ] Device posture is revoked or risk-locked when Kratos evidence indicates session compromise.
