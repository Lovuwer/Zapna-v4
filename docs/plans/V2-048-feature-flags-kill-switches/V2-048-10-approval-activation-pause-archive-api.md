# V2-048 Approval Activation Pause Archive API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement approval request/decision, revision activation, pause, and archive APIs with optimistic concurrency, two-person controls, audit, and cache invalidation.
**Architecture:** State transitions are centralized in a service layer that enforces V2-048 flag/revision state machines and V2-026 step-up. Activation atomically supersedes the previous active revision and creates invalidation evidence.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, V2-004 idempotency, V2-026 step-up.

---

## Source Inputs

- Primary spec sections: Admin APIs activate/pause/archive/approvals, State Machines, Permissions Matrix, Failure Modes two-admin race and audit failure, Functional Requirements FR-010 and FR-011
- Prior plans: `V2-048-09-admin-create-revision-api.md`, `V2-048-07-cache-invalidation-propagation.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/admin_state_handlers.go`
- Create: `services/core/internal/featureflags/admin_state_handlers_test.go`
- Create: `services/core/internal/featureflags/state_machine.go`
- Create: `services/core/internal/featureflags/state_machine_test.go`
- Modify: `services/core/internal/featureflags/admin_store.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Create: `packages/api-contracts/fixtures/v2-048-admin-activate.valid.json`
- Create: `packages/api-contracts/fixtures/v2-048-admin-approval.valid.json`
- Create: `packages/api-contracts/fixtures/v2-048-admin-pause.valid.json`
- Create: `packages/api-contracts/fixtures/v2-048-admin-archive.valid.json`
- Create: `packages/api-contracts/fixtures/v2-048-admin-state-errors.valid.json`

## Tasks

- [ ] Register `POST /v1/admin/feature-flags/{key}/approvals` with `feature_flags.write`, `Idempotency-Key`, `If-Match` or `expected_revision_no`, and approval request body fields from the spec.
- [ ] Register `POST /v1/admin/feature-flags/{key}/approvals/{approval_id}/decisions` with `feature_flags.approve`, `Idempotency-Key`, `If-Match` or `expected_revision_no`, and approval decision body fields from the spec.
- [ ] Enforce approver differs from requester, approval is not expired, fresh step-up is present for prod/high-risk actions, and self-approval returns stable denial.
- [ ] Register `POST /v1/admin/feature-flags/{key}/revisions/{revision_no}/activate` requiring `Idempotency-Key`, `expected_revision_no`, `If-Match` or etag, reason, rollout note, ticket ID, and approval ID where prod/risk policy requires it.
- [ ] Atomically promote one revision to active, supersede the previous active revision, update flag status, write audit event, store idempotency response, and enqueue invalidation.
- [ ] Register `POST /v1/admin/feature-flags/{key}/pause` requiring `Idempotency-Key`, `expected_revision_no` or `If-Match`, reason, ticket ID, target state, and approval for money/auth/privacy/compliance flags.
- [ ] Register `POST /v1/admin/feature-flags/{key}/archive` requiring `Idempotency-Key`, `expected_revision_no` or `If-Match`, inactive flag, no downstream release-gate dependency, reason, and compliance-critical approval when applicable.
- [ ] Reject stale expected revisions and concurrent activations with `409`.
- [ ] Apply V2-004 idempotency replay semantics to approval request, approval decision, activate, pause, and archive: same key plus same canonical request hash replays stored status/body; same key plus different canonical request hash returns `409 idempotency.key_reuse`.
- [ ] Emit `feature_flag.approval_requested.v1`, `feature_flag.approval_decided.v1`, `feature_flag.activated.v1`, `feature_flag.paused.v1`, and `feature_flag.archived.v1` payloads.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run "TestApproval|TestActivation|TestPause|TestArchive|TestStateMachine" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-048
corepack pnpm repo:security -- --spec V2-048 --report json
```

Expected output:

- Tests prove self-approval denial, fresh step-up enforcement, idempotency replay, idempotency key reuse conflict, stale revision 409, one active revision winner, pause/archive CAS behavior, audit failure aborts mutation, and invalidation queued after successful transaction.
- API and security gates report approval/activation/pause/archive fixtures and high-risk controls are present.

## Acceptance Criteria

- [ ] Production activation, production default changes, platform-scoped changes, experiment launch, and high-risk changes require the approval matrix.
- [ ] Concurrent activations produce one winner and one 409.
- [ ] Audit and invalidation are transactional with state changes.
