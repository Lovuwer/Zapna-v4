# V2-052 Protected Actions Fail-Closed Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Align V2-052 protected actions with V2-026 and fail closed when registry rows, target-bound proofs, two-person approval, idempotency, or audit evidence is missing.
**Architecture:** V2-052 consumes V2-026 protected-route guard seams instead of inventing a parallel authorization system. Routes and workflow commands remain disabled or shadow-only unless V2-026 registry/proof evidence is present.
**Tech Stack:** Go 1.26.4, existing `services/core/internal/authstepup`, existing audit and idempotency packages.

---

## Source Inputs

- Primary spec: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- V2-026 action registry: `specs/_step_up_action_registry.md`
- Capability registry: `specs/_capability_registry.md`
- Existing generated actions: `services/core/internal/authstepup/generated_actions.go`
- Existing guard: `services/core/internal/authstepup/protected_route_guard.go`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for any failed test.

## Owned Files And Directories

- Create: `services/core/internal/retention/protected_actions.go`
- Create: `services/core/internal/retention/protected_actions_test.go`
- Create: `services/core/internal/retention/protected_actions_registry_test.go`
- Modify: `services/core/internal/authstepup/generated_actions_test.go` only to assert V2-052 fails closed for missing generated V2-026 actions.

## Tasks

- [ ] Write failing tests for existing registry actions `legal_hold_write` and `compliance_query_run`.
- [ ] Write failing tests for V2-052-required protected operations: retention class proposal, retention class approval attempt, legal-hold write, compliance query request, compliance query approval attempt, artifact download attempt, platform audit read, and retention job replay.
- [ ] Implement `ProtectedActionRequirement` definitions with action key, capability, target type, two-person requirement, idempotency requirement, and default disabled/fail-closed state.
- [ ] Integrate with V2-026 guard interfaces so missing registry row returns `retention.protected_action_missing`.
- [ ] Keep `specs/_step_up_action_registry.md`, `specs/_capability_registry.md`, and `services/core/internal/authstepup/generated_actions.go` unchanged in this slice; missing V2-026 rows must fail closed until a V2-026-owned registry update is accepted.
- [ ] Add denial tests for missing proof, expired proof, reused proof, target mismatch, self-approval, missing capability, missing idempotency key, missing audit writer, and unsupported actor type.
- [ ] Ensure all route/workflow examples return blocked or denied states only; no production mutation becomes enabled by this plan.
- [ ] Add route-diff or registry-drift checks that fail if V2-052 protected routes are exposed without matching V2-026 action metadata.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/retention ./internal/authstepup -run "TestV2052ProtectedAction|TestGeneratedStepUpActions|TestProtectedRouteGuard" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-052
```

Expected output:

- Protected-action tests pass for allowed registry metadata and fail-closed denial paths.
- API lint rejects exposed V2-052 protected routes without V2-026 action metadata.

## Acceptance Criteria

- [ ] V2-052 protected actions consume V2-026 guard and registry patterns.
- [ ] Missing or invalid protected-action evidence fails closed with safe problem codes.
- [ ] No protected admin route, artifact download, compliance query, or retention job replay becomes production-enabled in this phase.
