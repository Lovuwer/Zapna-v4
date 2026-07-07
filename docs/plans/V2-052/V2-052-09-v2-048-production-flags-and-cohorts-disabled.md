# V2-052 V2-048 Production Flags And Cohorts Disabled Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep V2-052 production flags and cohort enablement disabled until V2-048 and V2-052 rollout evidence exist.
**Architecture:** This is a disabled guardrail plan. It documents the required future integration points and the exact conditions that must be true before implementation may begin.
**Tech Stack:** V2-048 feature flags, repo rollout gates, V2-052 production approval records.

---

## Status

`DISABLED`

## Blockers

- V2-048 feature flags and kill switches must be completed and independently reviewed.
- GATE-052-011 staging smoke evidence must exist for audit writer, legal holds, compliance queries, retention jobs, and Object Lock fake or approved test config.
- GATE-052-012 dashboard and alert evidence must exist.
- GATE-052-013 rollback, degraded-mode, and recovery drill evidence must exist.

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before changing this status.
- [ ] Use `superpowers:requesting-code-review` before enabling any production cohort path.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for rollout telemetry, flag audit payloads, and cohort evidence.
- [ ] Use `superpowers:systematic-debugging` for failed rollout gates.

## Scope Guard

- [ ] Do not add active production cohort enablement under V2-052 while this plan is disabled.
- [ ] Do not set `retention_policy_admin_enabled`, `legal_hold_admin_enabled`, `compliance_query_enabled`, `compliance_query_exports_enabled`, `audit_worm_sealing_enabled`, `retention_cold_storage_migrate_enabled`, or `retention_physical_delete_enabled` to enabled defaults.
- [ ] Do not create production rollout evidence from fixtures or local-only output.

## Activation Criteria

- [ ] V2-048 implementation and production-quality review are complete.
- [ ] Every V2-052 production flag has an owner, default-off definition, kill-switch behavior, audit event, metric, dashboard panel, alert, runbook, rollback step, and staging smoke artifact.
- [ ] The V2-052 plan index is updated by a new reviewed plan that replaces this disabled guardrail.

## Verification Commands

```powershell
corepack pnpm flags:contract -- --spec V2-052 --report json
corepack pnpm repo:observability -- --spec V2-052 --report json
corepack pnpm launch:smoke -- --spec V2-052 --window v2-052-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_052_rollback_001
```

Expected output:

- These commands remain blocked or fail closed until V2-048 and V2-052 evidence exist.

## Acceptance Criteria

- [ ] The plan remains disabled until blockers close.
- [ ] No production flag or cohort can be enabled by the can-do-now foundation.
