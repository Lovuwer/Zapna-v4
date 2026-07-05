# V2-052 Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review the V2-052 foundation implementation and keep production readiness blocked until every V2-052 production gate has approved evidence.
**Architecture:** The review packet separates can-do-now foundation safety from disabled production enforcement. Reviewers can approve local foundation quality only by returning `BLOCK_NOT_PRODUCTION_READY` for production until GATE-052-001 through GATE-052-014 close.
**Tech Stack:** Existing production-readiness packet tooling, repo gates, independent reviewer artifacts.

---

## Source Inputs

- Primary spec: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Plan index: `docs/plans/V2-052/V2-052-00-plan-index.md`
- Enabled slices: `V2-052-01` through `V2-052-07`
- Existing production readiness tooling: `scripts/repo/production-readiness-pack.ts` and `scripts/repo/production-readiness-gate.ts`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for failed gates.
- [ ] Use `zapna-slice-review-verdict` for Zapna production-readiness verdict discipline.

## Owned Files And Directories

- Create: `docs/release/production-readiness/v2-052/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-052/reviews/v2-052-security-privacy-review.md`
- Create: `docs/release/production-readiness/v2-052/reviews/v2-052-data-platform-review.md`
- Create: `docs/release/production-readiness/v2-052/reviews/v2-052-sre-release-review.md`
- Create: `docs/release/production-readiness/v2-052/reviews/v2-052-production-readiness-lead-review.md`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `scripts/repo/production-readiness.test.mjs`

## Tasks

- [ ] Add failing production-readiness tests that require V2-052 reviewer roles and reject conditional approvals.
- [ ] Add packet sections for implemented foundation scope, disabled production scope, fresh verification evidence, clean checkout evidence, and remaining GATE-052 blockers.
- [ ] Add checks that production readiness is blocked when any gate from GATE-052-001 through GATE-052-014 lacks an approved production approval record.
- [ ] Add checks that reject reviewer packets claiming physical deletion, production purge, live WORM/Object Lock, production legal-hold enforcement, sealed artifact downloads, cross-tenant exports, or approved class promotion.
- [ ] Add checks that scan V2-052 evidence and review files for raw PII, secrets, object locators, support free text, and provider payloads.
- [ ] Require independent reviewer first-line verdicts to be exactly `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Require this phase's reviewers to return `BLOCK_NOT_PRODUCTION_READY` unless all production gates have approved evidence.

## Verification Commands

```powershell
corepack pnpm repo:production-ready:test
corepack pnpm production-readiness:pack -- --spec V2-052 --out docs/release/production-readiness/v2-052/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-052 --packet docs/release/production-readiness/v2-052/reviewer-packet.md --report json
```

Expected output:

- Production-readiness tests pass for parser, blocker, privacy scan, and disabled-scope checks.
- Packet generation succeeds after enabled slices provide verification evidence.
- `repo:production-ready --spec V2-052` returns blocking status until every GATE-052 approval and production evidence requirement closes.

## Acceptance Criteria

- [ ] Independent review cannot self-approve production readiness.
- [ ] Conditional approvals are treated as blocks.
- [ ] The reviewer packet clearly distinguishes local foundation readiness from production readiness.
- [ ] Production readiness remains blocked without approved evidence for every V2-052 gate.
