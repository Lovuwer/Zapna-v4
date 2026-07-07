# V2-026 Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Produce the V2-026 reviewer packet and obtain an independent production-readiness verdict for the declared scope.
**Architecture:** Implementation agents gather evidence but cannot self-approve. The reviewer receives only the spec, plans, diffs, verification artifacts, rollout/rollback evidence, provider drill evidence, observability artifacts, support readiness, and declared residual blockers.
**Tech Stack:** Node.js 22.16.0, pnpm 10.12.1, existing production-readiness pack/gate tooling, Go test evidence, API/DB/observability/security gates, staging smoke artifacts.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- All implementation plans: `docs/plans/V2-026/*.md`
- Required sections: Acceptance Criteria, Rollout Plan, Disabled registry row behavior, Rollback drill pass/fail criteria, Support readiness, Definition of Done
- Existing production readiness tooling: `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`
- Evidence directory: `docs/release/production-readiness/v2-026`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review`.
- [ ] Use `superpowers:review-failure-invariants` if the reviewer finds repeated failure classes.
- [ ] Use `superpowers:receiving-code-review` before acting on reviewer findings.
- [ ] Use `superpowers:finishing-a-development-branch` only after verification passes and the user chooses integration.

## Owned Files And Directories

- Create: `docs/release/production-readiness/v2-026/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-026/evidence/verification-commands.json`
- Create: `docs/release/production-readiness/v2-026/evidence/db-gate.json`
- Create: `docs/release/production-readiness/v2-026/evidence/api-gate.json`
- Create: `docs/release/production-readiness/v2-026/evidence/observability-gate.json`
- Create: `docs/release/production-readiness/v2-026/evidence/security-gate.json`
- Create: `docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json`
- Create: `docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json`
- Create: `docs/release/production-readiness/v2-026/reviews/v2-026-independent-production-readiness-review.md`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `scripts/repo/production-readiness.test.mjs`

## Tasks

- [ ] Gather exact verification command evidence for every V2-026 implementation slice.
- [ ] Include command, exit code, pass/fail summary, timestamp, actor/tool, and artifact path for each evidence row.
- [ ] Include DB migration evidence for all V2-026 tables, RLS, append-only audit, registry seeds, safe columns, and no raw secret columns.
- [ ] Include API evidence for all `/v1/auth/*` and admin auth support recovery contracts, stable problem codes, idempotency, generated clients, and drift checks.
- [ ] Include security evidence for no raw OTP, raw token, raw phone, full IP, raw Kratos session ID, refresh token, bearer token, cookies, WebAuthn payload, TOTP secret, provider secret, private key, full address, full provider payload, or request/response body in forbidden surfaces.
- [ ] Include observability evidence for metrics, logs, traces, dashboards, alerts, runbooks, and audit source-of-truth behavior.
- [ ] Include provider drill evidence for OTP provider outage, number-intelligence outage, Twilio WhatsApp fallback unavailable, Kratos outage, audit writer outage, Redis unavailable, KMS unavailable, and rollback disabled-action behavior.
- [ ] Include support readiness evidence for runbooks, support-safe views, false-positive phone risk handling, support recovery rollback, two-person approval expiry, and emergency action disable.
- [ ] Include rollout flag evidence with flag value, approving actor, timestamp, environment, dashboards checked, rollback command, and drill result.
- [ ] Include evidence that all active registry rows are present in migration seed data, generated Go metadata, generated TypeScript constants, and route-diff tests.
- [ ] Include evidence that deferred actions such as `account_merge` are absent and blocked by gates.
- [ ] Generate reviewer packet at `docs/release/production-readiness/v2-026/reviewer-packet.md`.
- [ ] Run an independent reviewer and record only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Treat conditional approval as `BLOCK_NOT_PRODUCTION_READY`.
- [ ] If blocked, classify findings by failure mode and update the responsible implementation plan before fixes.

## Verification Commands

```powershell
corepack pnpm production-readiness:pack -- --spec V2-026 --out docs/release/production-readiness/v2-026/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-026 --packet docs/release/production-readiness/v2-026/reviewer-packet.md --report json
node --experimental-strip-types --test scripts/repo/production-readiness.test.mjs
```

Expected output:

- Reviewer packet generation exits `0` only when required evidence files exist and parse.
- Production-readiness gate returns `APPROVE_PRODUCTION_READY` only when independent reviewer approval and all V2-026 acceptance evidence are present.
- Missing provider credentials, staging drills, dashboards, alerts, runbooks, support staffing, KMS proof, Kratos proof, Redis proof, generated client proof, or reviewer approval returns `BLOCK_NOT_PRODUCTION_READY` with exact blockers.

## Acceptance Criteria

- [ ] Independent review uses only the allowed verdicts.
- [ ] Conditional approval blocks production readiness.
- [ ] V2-026 is safe to merge and operate for its declared scope only after security, privacy, rollback, observability, support, ownership, and failure behavior evidence is complete.
- [ ] Production rollout remains gated until the independent verdict is `APPROVE_PRODUCTION_READY`.
