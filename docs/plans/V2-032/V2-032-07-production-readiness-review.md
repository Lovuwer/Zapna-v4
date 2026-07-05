# V2-032 Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Produce independent production-readiness evidence for the V2-032 source-of-truth guardrail scope.
**Architecture:** The reviewer packet gathers implementation evidence from guardrail constants, gates, route contracts, event storage, authority tests, pause behavior, diagnostics, forbidden-scope negative evidence, security checks, and rollback notes. An independent reviewer returns only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
**Tech Stack:** Node.js 22.16.0, pnpm 10.12.1, Go 1.26.4, production-readiness gates, Markdown reviewer packet.

---

## Source Inputs

- Completed V2-032 plans: `V2-032-01` through `V2-032-06`
- Primary spec: `docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md`
- Existing readiness tooling: `scripts/repo/production-readiness-pack.ts` and `scripts/repo/production-readiness-gate.ts`
- Existing launch smoke tooling: `scripts/launch/smoke.ts`

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before review work; create one isolated worktree and branch for this readiness slice, then keep commits scoped to the owned evidence files below.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for reviewer packets and evidence artifacts.
- [ ] Use `codex-security:security-diff-scan` for the final security-sensitive diff review.
- [ ] Use `zapna-slice-review-verdict` for the independent Zapna production-readiness verdict.

## Owned Files And Directories

- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `scripts/repo/production-readiness.test.mjs`
- Create: `docs/release/production-readiness/v2-032/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-032/rollback-drill.md`
- Create: `docs/release/production-readiness/v2-032/reviewer-verdict.md`

## Tasks

- [ ] Extend production-readiness packet generation for `--spec V2-032` with source inputs, changed files, verification commands, gate reports, route inventory, DB gate output, observability output, security output, forbidden-scope checklist, and rollout/rollback evidence.
- [ ] Extend production-readiness gate for `--spec V2-032` to require guardrail registry tests, assertion runtime tests, DB gate, source-truth guardrail gate, flow gate, forbidden-scope gate, API gates, observability gate, security gate, generated-client drift check, and reviewer verdict.
- [ ] Require flag-contract evidence that `source_truth.*` flags are the active V2-032 names and legacy `byo_erp.*` names are not active runtime guardrails.
- [ ] Require packet evidence that checkout/order creation uses V2-024 published records only.
- [ ] Require packet evidence that V2-029 uploads, V2-033 staged rows, and V2-035 suggestions cannot publish without V2-025 approval.
- [ ] Require packet evidence that emergency pause blocks new unsafe actions while preserving reads, audit, support, and repair paths.
- [ ] Require packet evidence that no forbidden live ERP/POS, local-agent, Frappe/ERPNext/POSNext, connector-marketplace, POS writeback, object-lock readiness claim, or AI direct-publish scope appears in V2-032 implementation.
- [ ] Add a rollback drill showing how to disable `source_truth.guardrail_checks.enabled` and `source_truth.diagnostics.enabled` safely while preserving existing guardrail events and not enabling unsafe import/publish/order actions.
- [ ] Add production-readiness tests proving missing reviewer verdict, conditional approval, missing guardrail gate output, missing DB evidence, missing route evidence, missing pause evidence, missing privacy scan, missing forbidden-scope evidence, or forbidden scope blocks readiness.
- [ ] Create `reviewer-verdict.md` only after an independent reviewer records exactly one allowed verdict.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm source-truth:guardrail -- --spec V2-032 --report json
corepack pnpm source-truth:flow -- --spec V2-032 --report json
corepack pnpm source-truth:forbidden-scope -- --spec V2-032 --report json
corepack pnpm db:migration:check --report json --spec V2-032
corepack pnpm repo:spec
corepack pnpm flags:contract
corepack pnpm api:lint --report json --spec V2-032
corepack pnpm api:check-drift --report json --spec V2-032
corepack pnpm api:compat --report json --spec V2-032
corepack pnpm repo:observability -- --spec V2-032 --report json
corepack pnpm repo:security -- --spec V2-032 --report json
corepack pnpm repo:production-ready:test
corepack pnpm production-readiness:pack -- --spec V2-032 --out docs/release/production-readiness/v2-032/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-032 --packet docs/release/production-readiness/v2-032/reviewer-packet.md --report json
```

Expected output:

- Readiness tests prove incomplete, conditional, or self-approved evidence blocks production readiness.
- Reviewer packet is generated without secrets, raw import data, raw prompts, provider payloads, object keys, signed URLs, or PII.
- Final readiness gate exits `0` only when the independent reviewer verdict is `APPROVE_PRODUCTION_READY`.

## Acceptance Criteria

- [ ] V2-032 has a complete reviewer packet with fresh verification evidence.
- [ ] Rollback evidence preserves published reads and blocks unsafe new actions.
- [ ] The independent reviewer verdict is exactly `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Conditional approval counts as `BLOCK_NOT_PRODUCTION_READY`.
