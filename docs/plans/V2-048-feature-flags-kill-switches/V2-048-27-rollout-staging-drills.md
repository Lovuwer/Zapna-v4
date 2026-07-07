# V2-048 Rollout Staging Drills Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement staging E2E smoke drills for rollout, emergency disable, API-only runbooks, rollback, and production enablement blocking.
**Architecture:** Launch smoke modes exercise the API and CLI flows against a staging candidate and collect artifact paths for production-readiness packets. Production rollout remains blocked unless every drill and upstream dependency gate passes.
**Tech Stack:** Node.js 22.16.0, TypeScript smoke runner, staging Storefront API, Redis, Postgres, dashboard/alert export fixtures.

---

## Source Inputs

- Primary spec sections: Rollout Plan, API-Only Admin and Support Runbooks, E2E Tests, Acceptance Criteria items 8, 12, and 13, Definition of Done
- Existing files: `scripts/launch/smoke.ts`, `scripts/launch/smoke.test.mjs`, `scripts/repo/release-dry-run.ts`, `docs/release/production-readiness`
- Prior plan: `V2-048-24-alerts-dashboards-runbooks-cli.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:systematic-debugging` before fixing failing drills.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for drill artifacts.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `scripts/launch/smoke.ts`
- Modify: `scripts/launch/smoke.test.mjs`
- Modify: `scripts/repo/release-dry-run.ts`
- Create: `docs/release/production-readiness/v2-048/evidence/.gitkeep`
- Modify: `scripts/repo/production-readiness-evidence.ts`

## Tasks

- [ ] Add staging tenant rollout drill: default off, one tenant, percentage ramp 5/25/50/100, immutable revision evidence, approval evidence, audit event, invalidation, and telemetry summary.
- [ ] Add emergency safe-off drill: disable checkout/order entry point, verify new action receives `feature.disabled`, verify existing order recovery remains visible, and prove propagation under 60 seconds.
- [ ] Add approval flow drill proving requester cannot self-approve and approver must use fresh step-up.
- [ ] Add client-safe SDK drill proving bootstrap returns only client-safe flags and never server-only predicates.
- [ ] Add consuming-app usage drill evidence for downstream V2-010, V2-013, V2-015, and V2-016 showing no direct component fetch bypasses the generated flag client.
- [ ] Add disabled experiment scaffold drill proving production logging is blocked by default and readiness gate explains missing approved experiment scope.
- [ ] Add stale audit drill that opens and resolves a finding without duplicate rows after retry.
- [ ] Add rollback drill following deterministic order: pause unsafe rollout, call kill switch if risk remains, disable admin writes only if mutation safety is in question, revert SDK manifest only for parity/salt mismatch, keep audit/evaluation/support/recovery available.
- [ ] Attach artifact paths for dashboard screenshots, alert exports, CLI transcripts, request IDs, and release dry-run output.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/launch/smoke.test.mjs
corepack pnpm launch:smoke -- --spec V2-048 --window v2-048-staging-candidate-001 --env staging --mode flag-rollout --actor-role role:sre_oncall --request-id req_v2_048_rollout_001
corepack pnpm launch:smoke -- --spec V2-048 --window v2-048-staging-candidate-001 --env staging --mode emergency-disable --actor-role role:sre_oncall --request-id req_v2_048_emergency_001
corepack pnpm launch:smoke -- --spec V2-048 --window v2-048-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_048_rollback_001
corepack pnpm repo:release-dry-run -- --spec V2-048 --candidate v2-048-staging-candidate-001 --env staging --report json
```

Expected output:

- Smoke unit tests pass locally.
- Staging commands exit `0` in a provisioned staging environment or block with exact missing staging dependency, credential, dashboard export, alert export, approval, or upstream contract.

## Acceptance Criteria

- [ ] Staging proves rollout and emergency disable behavior before production enablement.
- [ ] Existing recovery/support paths remain available during kill-switch-off state.
- [ ] Rollback evidence preserves audit, evaluation logs, support status, and emergency kill-switch operability.
