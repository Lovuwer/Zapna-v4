# V2-024 Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently decide whether the implemented V2-024 plan set is production ready for the declared Phase 1 one-store catalog/listing/price/stock authority scope.
**Architecture:** This is a review and evidence slice, not an implementation slice. An independent reviewer evaluates the spec, plans, diff, verification outputs, release packet, rollback behavior, security/privacy evidence, and forbidden-scope checks, then records exactly one verdict: `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.
**Tech Stack:** Existing Zapna production-readiness packet, repo gates, release evidence, historical independent review artifacts, and `zapna-slice-review-verdict`. Any fresh review follows the current Luna/Terra model-orchestration policy.

---

## Historical Completion Status

This review plan was executed on PR #1. It recorded
`APPROVE_SLICE_SCOPE` and `BLOCK_NOT_PRODUCTION_READY`; the blocking repository
evidence is preserved in `docs/release/production-readiness/v2-024`. The
checklist below is historical completion evidence, not an instruction to reopen
the merged PR. Any current-policy evidence refresh uses a separately scoped
branch and does not reimplement V2-024.

## Pull Request Coordination

- Coordination branch: `codex/v2-024-pr`
- Coordination pull request: [Lovuwer/Zapna-v4#1](https://github.com/Lovuwer/Zapna-v4/pull/1)
- PR #1 is merged. Do not attach new work to it or create another V2-024 implementation branch.

## Source Inputs

- Primary spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Plan index: `docs/plans/V2-024/V2-024-00-plan-index.md`
- Implementation plans: `docs/plans/V2-024/V2-024-01-catalog-schema-rls-core-queries.md` through `docs/plans/V2-024/V2-024-07-contracts-flags-observability-evidence.md`
- Reviewer packet: `docs/release/production-readiness/v2-024/reviewer-packet.md`
- Required upstream evidence: V2-004 tenant/RLS/idempotency foundation, V2-026 capability foundation, V2-050 route/generated-client foundation, V2-029 clean image reference readiness, V2-025 approved apply contract evidence, and V2-032 source-truth guardrail evidence

## Mandatory Worker Skills

- [x] Use `superpowers:verification-before-completion` before recording any readiness verdict.
- [x] Use `superpowers:requesting-code-review` to collect independent implementation review evidence before this readiness review.
- [x] Use `zapna-slice-review-verdict` for the final independent V2-024 verdict.
- [x] Use `superpowers:zapna-pii-scrubber-india` when reviewing logs, audit payloads, metrics, fixtures, and release evidence.
- [x] Use `superpowers:zapna-with-tenant` when reviewing tenant/store/outlet scope and RLS evidence.
- [x] Use `superpowers:zapna-idempotency-pattern` when reviewing publish, snapshot, visibility, and repair/replay evidence.
- [x] Use `superpowers:zapna-paise-discipline` when reviewing price/MRP and quantity evidence.

## Owned Files And Directories

- Modify: `docs/release/production-readiness/v2-024/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-024/independent-review.md`
- Create: `docs/release/production-readiness/v2-024/production-readiness-verdict.json`

## Tasks

- [x] Confirm plans 01 through 07 have implementation diffs, fresh verification commands, exit codes, pass/fail summaries, and artifact paths where commands produced reports.
- [x] Confirm independent slice reviews have no valid blocking or material bug findings; if findings remain, record `BLOCK_NOT_PRODUCTION_READY`.
- [x] Confirm schema evidence includes the required tables, tenant/store/outlet scope, forced RLS, no float money or quantity, MRP checks, and publish ledger lineage.
- [x] Confirm domain evidence includes exact problem codes, exact guard names, state machines, paise helpers, quantity helpers, duplicate barcode/local SKU warnings, and no global dedup behavior.
- [x] Confirm read API evidence proves only published visible V2-024 records are returned and pending uploads, staged rows, Gemini suggestions, POS files, search projections, client caches, and notification hints are not authority.
- [x] Confirm publish evidence proves only V2-025 approved apply can create or update product, price, and stock records, publish is idempotent and audited, and half-applied imports are rolled back or blocked with repair evidence.
- [x] Confirm checkout snapshot evidence proves stale versions, hidden listings, archived listings, wrong store/outlet, invalid price/MRP, unknown stock, out-of-stock, and quantity above available all fail closed.
- [x] Confirm operator visibility evidence proves only hide, unhide, and pause overlays are allowed and cannot create products, change price, change stock, or bypass V2-025.
- [x] Confirm OpenAPI/generated-client evidence proves route shapes, problem codes, idempotency headers, paise fields, fixed-scale quantity fields, and default-off guards match the V2-024 spec.
- [x] Confirm observability evidence uses bounded labels and safe payloads, and no logs, metrics, traces, fixtures, support output, release evidence, or reviewer packet contains raw stock rows, raw prompts, provider responses, object keys, signed URLs, phone numbers, emails, addresses, payment data, or free-form support notes.
- [x] Confirm security evidence proves RLS cannot be weakened by guards, route handlers use tenant/outlet context, publish/snapshot/visibility mutations require idempotency, and operator mutations require capability checks.
- [x] Confirm rollback evidence proves disabling catalog guards blocks new reads, publish apply, checkout snapshots, and operator visibility mutations as appropriate while preserving ledgers, audit, repair evidence, and already published records for safe recovery.
- [x] Run the final verification command set from `V2-024-00-plan-index.md` or verify exact artifact links for each command if already generated in the same review cycle.
- [x] Record exactly one final verdict in `production-readiness-verdict.json`: `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

## Verification Commands

```powershell
corepack pnpm production-readiness:pack -- --spec V2-024 --out docs/release/production-readiness/v2-024/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-024 --packet docs/release/production-readiness/v2-024/reviewer-packet.md --report json
```

Expected output:

- Production-readiness packet includes links to all V2-024 verification artifacts, slice reviews, rollback evidence, privacy/security evidence, and declared scope.
- Production-ready gate exits `0` only when independent approval exists and all required evidence is present.
- If any required evidence, upstream contract, generated artifact, Postgres integration result, dashboard/alert export, rollback drill, or independent reviewer approval is missing, the verdict is `BLOCK_NOT_PRODUCTION_READY` with exact blockers.

## Acceptance Criteria

- [x] Readiness verdict is produced by an independent reviewer, not the implementation agent.
- [x] Verdict is exactly `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; conditional approval is recorded as a block.
- [x] Review covers security, privacy, rollback, observability, release evidence, ownership, failure behavior, tenant/outlet isolation, and forbidden Phase 1 scope.
- [x] Production readiness is approved only for the declared one-store Phase 1 V2-024 scope; the recorded verdict did not approve production.
