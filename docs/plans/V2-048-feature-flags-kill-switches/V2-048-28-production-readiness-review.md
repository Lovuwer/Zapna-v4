# V2-048 Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Produce the V2-048 reviewer packet and obtain an independent production-readiness verdict for the declared scope.
**Architecture:** This slice does not implement runtime behavior. It assembles evidence from every prior slice, checks acceptance criteria and blockers, and requires an independent reviewer to return exactly `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
**Tech Stack:** Node.js 22.16.0, production-readiness gates, markdown reviewer packet, JSON reports.

---

## Source Inputs

- Primary spec sections: Status, Dependencies, Acceptance Criteria, Rollout Plan, Definition of Done, Open Questions
- Prior plans: all V2-048 implementation plans 01 through 27
- Existing files: `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`, `docs/release/production-readiness`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` with an independent reviewer.
- [ ] Use `zapna-slice-review-verdict` for final Zapna production-readiness verdict formatting.

## Owned Files And Directories

- Create: `docs/release/production-readiness/v2-048/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-048/reviews/v2-048-production-readiness-review.md`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `scripts/repo/production-readiness.test.mjs`

## Tasks

- [ ] Collect verification evidence from every V2-048 implementation slice with exact command, exit code, pass/fail summary, and artifact/report path.
- [ ] Record upstream dependency verification status for V2-001, V2-004, V2-026, V2-050, V2-051, V2-052, and V2-030 UI split; any missing upstream verification is a production blocker.
- [ ] Confirm OpenAPI schemas, event schemas, seed inventory lint, salt/SDK manifest tests, SDK parity vectors, experiment metric-integrity tests, API-only runbook drills, dashboards, alerts, and release gate lint are present.
- [ ] Confirm experiment analytics remains production-disabled by default and no acceptance evidence treats GrowthBook-style analytics as MVP-ready.
- [ ] Confirm no ordinary flag can weaken tenant isolation, audit, two-person approval, DPDP obligations, or legally required compliance enforcement.
- [ ] Generate `docs/release/production-readiness/v2-048/reviewer-packet.md` with evidence links and declared scope.
- [ ] Run production-readiness gate and require independent reviewer verdict exactly `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Treat conditional approval as `BLOCK_NOT_PRODUCTION_READY`.

## Verification Commands

```powershell
corepack pnpm production-readiness:pack -- --spec V2-048 --out docs/release/production-readiness/v2-048/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-048 --packet docs/release/production-readiness/v2-048/reviewer-packet.md --report json
node --experimental-strip-types --test scripts/repo/production-readiness.test.mjs
```

Expected output:

- Reviewer packet command exits `0` and writes `docs/release/production-readiness/v2-048/reviewer-packet.md` when all evidence is available.
- Production-readiness gate exits `0` only when independent review returns `APPROVE_PRODUCTION_READY`; otherwise it reports `BLOCK_NOT_PRODUCTION_READY` with exact blockers.
- Tests prove conditional approval is treated as a block.

## Acceptance Criteria

- [ ] Every V2-048 acceptance criterion is backed by fresh evidence or recorded as a blocker.
- [ ] Independent reviewer, not the implementation agent, decides production readiness.
- [ ] Production enablement remains blocked until the verdict is `APPROVE_PRODUCTION_READY`.
