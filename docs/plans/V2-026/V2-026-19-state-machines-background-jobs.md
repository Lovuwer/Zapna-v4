# V2-026 State Machines Background Jobs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Encode V2-026 state machines and background job contracts as executable validators, fixtures, and job handlers.
**Architecture:** State transitions are table-driven Go validators used by handlers, stores, and jobs. Background jobs operate on safe hashes and opaque IDs only, preserve tenant context, and fail closed for provider and audit dependencies.
**Tech Stack:** Go 1.26.4, Postgres 16.8, existing `services/core/internal/jobs`, V2-004 job idempotency helpers, OpenTelemetry spans and metrics.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: State Machines, Background Jobs and Async Work, Failure Modes, Testing Plan unit/integration/concurrency tests
- Depends on: plans 02 through 18

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging` before fixing transition or job failures.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authstepup/state_machine.go`
- Create: `services/core/internal/authstepup/state_machine_test.go`
- Create: `services/core/internal/jobs/auth_proof_dispatcher.go`
- Create: `services/core/internal/jobs/auth_phone_risk_refresh.go`
- Create: `services/core/internal/jobs/auth_identity_adapter_reconcile.go`
- Create: `services/core/internal/jobs/auth_action_registry_drift_check.go`
- Create: `services/core/internal/jobs/auth_security_event_export.go`
- Create: `services/core/internal/jobs/auth_rate_limit_rollup.go`
- Create: `services/core/internal/jobs/auth_two_person_expiry.go`
- Create: `services/core/internal/jobs/auth_support_recovery_expiry.go`
- Create: `services/core/internal/jobs/auth_jobs_test.go`

## Tasks

- [ ] Implement Proof Send Decision transitions exactly: `created -> queued/suppressed/risk_denied/provider_unavailable`, `queued -> sent/provider_unavailable`, `sent -> flow_completed/expired`, `suppressed -> expired`, and terminal states.
- [ ] Implement Kratos Adapter Context transitions exactly: `unverified -> active/denied`, `active -> reauth_required/risk_locked/revoked/expired`, `reauth_required -> active/denied`, `risk_locked -> active/revoked`, and terminal states.
- [ ] Implement Step-Up Challenge and Token transitions exactly: `created -> proof_pending/denied/expired`, `proof_pending -> proof_verified/denied/expired`, `proof_verified -> token_issued/expired`, `token_issued -> consumed/expired/revoked`, and terminal states.
- [ ] Implement Two-Person Approval transitions exactly: `requested -> pending_approval/cancelled/expired`, `pending_approval -> approved/rejected/expired`, `approved -> executed/cancelled/expired`, and terminal states.
- [ ] Implement Support Recovery Case transitions exactly: `opened -> awaiting_evidence/denied/expired`, `awaiting_evidence -> pending_second_approval/denied/expired`, `pending_second_approval -> approved/denied/expired`, `approved -> executed/rolled_back/expired`, `executed -> rolled_back`, and terminal states.
- [ ] Add validators for transition guard data such as proof freshness, distinct approver, approved case, nonce match, audit write, and provider availability.
- [ ] Add `auth_proof_dispatcher` job handler with retries 30 seconds, 2 minutes, 5 minutes, max 5, idempotency key `proof_send_decision_id`, and provider unavailable fail behavior.
- [ ] Add `auth_phone_risk_refresh` job handler with retries 5 minutes and 30 minutes, max 6, idempotency `phone_hmac + provider timestamp`, and provider_unknown fail behavior.
- [ ] Add `auth_identity_adapter_reconcile` job handler with 3 retries, idempotency `Kratos event id hash`, and ambiguous mapping denial behavior.
- [ ] Add `auth_action_registry_drift_check` job and gate handler with route inventory hash and no CI retry.
- [ ] Add `auth_security_event_export` job handler with cursor-window idempotency and no source deletion on export failure.
- [ ] Add `auth_rate_limit_rollup` best-effort metrics job handler.
- [ ] Add `auth_two_person_expiry` every-minute expiry job and `auth_support_recovery_expiry` every-5-minute expiry job.
- [ ] Add tests proving invalid transitions are rejected and terminal states cannot transition.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authstepup ./internal/jobs -run "TestStateMachine|TestAuth.*Job|TestExpiry|TestRegistryDrift" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-026 --report json
```

Expected output:

- State machine tests cover all allowed and forbidden transitions.
- Job tests prove idempotency keys, retries, and fail behavior exactly match the V2-026 table.
- Observability gate recognizes job metrics/spans or reports exact missing artifacts assigned to plan 22.

## Acceptance Criteria

- [ ] Runtime workflow transitions are owned by Go code plus Postgres transactions.
- [ ] TypeScript/XState is not introduced as production auth runtime dependency.
- [ ] Background jobs use safe identifiers and preserve RLS/tenant context where tenant-scoped data is touched.
- [ ] Registry drift blocks new protected route enablement.
