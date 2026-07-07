# V2-026 Two-Person Approval Contract Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the durable two-person approval contract and fail-closed behavior for protected actions requiring requester/approver separation.
**Architecture:** Approval rows bind requester proof, approver proof, target hash, tenant/case context, distinct actors, distinct sessions, distinct devices, status transitions, and audit. Downstream execution is allowed only when an approved row is consumed transactionally by the route owner.
**Tech Stack:** Go 1.26.4, Postgres 16.8, pgx v5, authstepup shared guard, V2-004 idempotency, V2-004 problem envelope.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Required sections: Data Model `auth_two_person_approval`, Step-Up Action Registry policies, Two-Person Approval state machine, Permissions Matrix, FR-026-015, FR-026-025, Negative Tests, Concurrency Tests
- Depends on: plans 04, 05, 07, 14, 15, and 16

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
- Create: `services/core/internal/authstepup/two_person.go`
- Create: `services/core/internal/authstepup/two_person_test.go`
- Create: `services/core/internal/authstepup/two_person_store.go`
- Create: `services/core/internal/authstepup/two_person_store_test.go`
- Create: `services/core/internal/authstepup/two_person_integration_test.go`
- Modify: `services/core/internal/authstepup/registry.go`

## Tasks

- [ ] Add `auth_two_person_approval` table fields `request_id`, `action_key`, `target_hash`, nullable `tenant_id`, nullable `case_id`, requester actor/session/device, nullable approver actor/session/device, nullable requester token hash, nullable approver token hash, `status`, `created_at`, `expires_at`, nullable `approved_at`, nullable `executed_at`, and nullable `reason_code`.
- [ ] Add status checks for `requested`, `pending_approval`, `approved`, `rejected`, `expired`, `cancelled`, and `executed`.
- [ ] Add a constraint or store-level check that `expires_at` is at most 15 minutes after creation.
- [ ] Add unique active approval per `(action_key, target_hash, requester_actor_id)` until terminal.
- [ ] Implement policy evaluator for `not_required`, `required`, and `conditional_by_payload`.
- [ ] Implement requester approval creation requiring registry row, capability, target hash, requester step-up token, and audit.
- [ ] Implement approver approval requiring action `two_person_approve`, capability `governance.approval.approve`, staff proof, distinct actor, distinct session, distinct device, matching target hash, and audit.
- [ ] Deny same actor, same session, or same device with `auth.two_person_same_actor_denied`.
- [ ] Return `auth.two_person_required` when route policy requires approval and no approved row is available.
- [ ] Ensure approved-to-executed consume happens in one transaction with downstream route owner, or remains `approved` for retry without executing downstream mutation.
- [ ] If runtime execution for an owning route is deferred, ensure the route returns stable denial or stays disabled and never executes downstream mutation.
- [ ] Add tests for same actor, same session, same device, expired approval, cancelled approval, rejected approval, missing requester proof, missing approver proof, and audit failure.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-026
Push-Location services/core; go test ./internal/authstepup ./internal/authz ./internal/db -run "TestTwoPerson|TestApproval|TestRegistryPolicy" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/authstepup -run TestTwoPersonIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Tests prove requester and approver separation by actor, session, and device.
- Integration tests prove active approval uniqueness and safe state transitions.
- Deferred runtime tests prove routes requiring approval fail closed or remain disabled.

## Acceptance Criteria

- [ ] Two-person approval requires distinct active actors, sessions, devices, and independent fresh proofs.
- [ ] Same requester/approver attempts are denied.
- [ ] Downstream mutation cannot execute from rejected, cancelled, expired, missing, or unexecuted approval state.
- [ ] Approval audit events use safe payloads only.
