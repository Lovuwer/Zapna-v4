# V2-048 Emergency Disable API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement emergency safe-off disablement for platform kill switches with propagation evidence, post-action review, and recovery visibility.
**Architecture:** Emergency disable is a specialized admin mutation that creates an emergency revision, approval record, audit event, idempotency response, and invalidation intent in one transaction. It never weakens compliance, tenant isolation, audit, or two-person controls.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, V2-004 idempotency, V2-026 step-up, Redis propagation evidence.

---

## Source Inputs

- Primary spec sections: Emergency Disable Runbook, State Machines Emergency Disable, Functional Requirements FR-012, Permissions Matrix, Failure Modes, UI/UX Requirements
- Prior plans: `V2-048-07-cache-invalidation-propagation.md`, `V2-048-10-approval-activation-pause-archive-api.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/emergency_handlers.go`
- Create: `services/core/internal/featureflags/emergency_handlers_test.go`
- Create: `services/core/internal/featureflags/emergency_policy.go`
- Create: `services/core/internal/featureflags/emergency_policy_test.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Create: `packages/api-contracts/fixtures/v2-048-emergency-disable.valid.json`

## Tasks

- [ ] Register `POST /v1/admin/feature-flags/{key}/emergency-disable` requiring `feature_flags.emergency_disable`, `Idempotency-Key`, expected revision, incident ID, reason, target safe value, and fresh step-up.
- [ ] Validate the target value is safer than current behavior for boolean emergency kill-switch flags and reject non-kill-switch or unsafe target values.
- [ ] Require `verify_existing_recovery_visible = true` so disabling new actions does not hide existing records, audit trails, refunds, support actions, recovery actions, or manual repair tooling.
- [ ] Create emergency revision, approval record with `post_emergency_review_required` when no pre-approval exists, audit event, idempotency response, and invalidation intent in one transaction.
- [ ] Set propagation deadline to 60 seconds and return observed/target pod counts in mutation response.
- [ ] Block compliance weakening, tenant isolation weakening, audit weakening, DPDP weakening, and two-person-rule weakening through this API with `flag.compliance_disable_forbidden`.
- [ ] Page Security/SRE and block non-emergency production flag changes by requester when post-action review is not completed within 15 minutes.
- [ ] Emit `feature_flag.emergency_disabled.v1` with incident ID, target/previous value digests, post-action review flag, config etag, and propagation deadline.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run "TestEmergency" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-048
corepack pnpm repo:observability -- --spec V2-048 --report json
```

Expected output:

- Tests prove non-on-call denial, missing incident denial, unsafe target denial, compliance invariant denial, idempotent replay, post-action review lifecycle, and propagation deadline response.
- Observability gate reports emergency disable metric and slow-propagation alert fixture exist.

## Acceptance Criteria

- [ ] Emergency safe-off propagates to server decisions in less than 60 seconds in staging drill.
- [ ] Existing data and recovery/support paths remain visible when a kill switch disables a new action.
- [ ] Ordinary flags cannot weaken compliance or security invariants.
