# V2-052 Active Retention Enforcement Disabled Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep active retention enforcement, physical deletion, production purge, warm-row delete, and cold migration disabled.
**Architecture:** Current implementation may record dry-run decisions only. Any destructive candidate action must be represented as safe metadata and blocked by unapproved policy, legal hold, missing binding, or disabled flag.
**Tech Stack:** V2-052 dry-run classifier, future V2-027/V2-053/V2-061/V2-029 integrations, repo gates.

---

## Status

`DISABLED`

## Blockers

- GATE-052-001, GATE-052-002, GATE-052-004, GATE-052-005, GATE-052-008, GATE-052-009, GATE-052-011, GATE-052-012, and GATE-052-013.
- V2-027 erasure integration.
- V2-053 and V2-061 export integration.
- V2-029 object storage and WORM evidence.

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before changing enforcement behavior.
- [ ] Use `superpowers:requesting-code-review` before any retention worker change.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for all decision, job, and evidence payloads.
- [ ] Use `superpowers:zapna-with-tenant` for tenant-scoped workers.
- [ ] Use `superpowers:zapna-idempotency-pattern` for replay-safe jobs.
- [ ] Use `superpowers:systematic-debugging` for failed retention job tests.

## Scope Guard

- [ ] Do not implement source-row physical deletion.
- [ ] Do not implement production purge.
- [ ] Do not implement warm-row delete after cold copy.
- [ ] Do not implement cold migration.
- [ ] Do not implement destructive cleanup jobs for production data.
- [ ] Do not turn dry-run classifier decisions into active enforcement.

## Activation Criteria

- [ ] Approved classes, complete table inventory, V2-027 erasure integration, V2-053/V2-061 export integration, V2-029 object evidence, dashboards, alerts, rollback, and recovery evidence are all present.
- [ ] Seven consecutive daily dry-run reports for the target cohort show zero binding gaps, zero unsafe audit fields, zero Object Lock failures, zero unapproved-policy skips, and no open P0/P1 incidents.
- [ ] Independent reviewers approve production readiness for the specific cohort.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/retention -run "TestRetentionEnforcementDisabled|TestNoPhysicalDelete|TestDryRunOnly" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-052
corepack pnpm repo:production-ready -- --spec V2-052 --packet docs/release/production-readiness/v2-052/reviewer-packet.md --report json
```

Expected output:

- Enforcement tests prove destructive actions are disabled.
- Production readiness blocks without full approval evidence.

## Acceptance Criteria

- [ ] Physical deletion, production purge, warm-row delete, and cold migration remain disabled.
- [ ] Dry-run decisions cannot mutate source data.
