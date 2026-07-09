# V2-032 Forbidden Scope Negative Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add explicit negative evidence that V2-032 did not reintroduce legacy BYO ERP, live POS/ERP, writeback, local-agent, or AI direct-publish scope.
**Architecture:** A focused lint and reviewer checklist supplements positive guardrail tests by proving forbidden words, routes, tables, adapters, fixtures, and release evidence do not appear as active Phase 1 implementation. It allows historical spec filenames and tombstone/deferred references only when they are clearly marked as out of scope.
**Tech Stack:** Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Markdown reviewer checklist.

---

## Source Inputs

- Primary spec sections: Status, Out Of Scope, Feature Flags, Thought Experiments, Definition Of Done.
- Related evidence path: `docs/plans/V2-052/V2-052-12-v2-029-worm-object-lock-disabled.md`
- Prior plans: `V2-032-01-guardrail-registry-and-spec-lint.md`, `V2-032-04-import-publish-checkout-authority-tests.md`, and `V2-032-05-emergency-pause-and-diagnostics.md`

## Mandatory Worker Skills

- [x] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice, then keep commits scoped to the owned files below.
- [x] Use `superpowers:test-driven-development`.
- [x] Use `superpowers:zapna-pii-scrubber-india` for fixtures and reports.
- [x] Use `superpowers:systematic-debugging` before fixing failed negative-evidence checks.
- [x] Use `superpowers:verification-before-completion`.
- [x] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `scripts/repo/source-truth-forbidden-scope-gate.ts`
- Create: `scripts/repo/source-truth-forbidden-scope-gate.test.mjs`
- Create: `scripts/repo/fixtures/v2-032/forbidden-live-pos-route.invalid.md`
- Create: `scripts/repo/fixtures/v2-032/forbidden-ai-direct-publish.invalid.md`
- Create: `scripts/repo/fixtures/v2-032/deferred-phase2-reference.valid.md`
- Create: `docs/release/production-readiness/v2-032/forbidden-scope-checklist.md`
- Modify: `scripts/repo/source-truth-guardrail-gate.ts`
- Modify: `package.json`

## Tasks

- [x] Implement `source-truth-forbidden-scope-gate.ts` so `--spec V2-032 --report json` scans V2-032 touched docs, routes, migrations, OpenAPI files, generated clients, fixtures, scripts, and release evidence.
- [x] Fail the gate for active live POS/ERP transport, live Tally, ODBC, local-agent integration, public ERP endpoint, connector marketplace, adapter registry, source certification platform, POS writeback, voucher push, ERP stock mutation, Frappe, ERPNext, POSNext, checkout dependency on POS data, and AI direct publish.
- [x] Fail the gate when V2-032 or V2-029 upload evidence claims WORM/Object Lock/KMS/sealed-download production readiness without the V2-052-disabled gate evidence being resolved.
- [x] Fail the gate when active V2-032 runtime, docs, or fixtures use `byo_erp.*` flags as the source-truth guardrail contract instead of `source_truth.*`.
- [x] Allow legacy filenames, historical references, and future Phase 2 notes only when the same paragraph marks the item as `out of scope`, `deferred`, `tombstone`, `not Phase 1`, or `future accepted spec required`.
- [x] Add a reviewer checklist covering each forbidden scope item, the exact files scanned, the allowed historical references, and the reason each active implementation path is absent.
- [x] Add valid and invalid fixtures proving active forbidden scope fails and deferred/tombstoned references pass.
- [x] Add `source-truth:forbidden-scope` to `package.json` with command `node --experimental-strip-types scripts/repo/source-truth-forbidden-scope-gate.ts`.
- [x] Extend `source-truth:guardrail -- --spec V2-032` to require forbidden-scope gate output.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/source-truth-forbidden-scope-gate.test.mjs
corepack pnpm source-truth:forbidden-scope -- --spec V2-032 --report json
corepack pnpm source-truth:guardrail -- --spec V2-032 --report json
corepack pnpm flags:contract
corepack pnpm repo:security -- --spec V2-032 --report json
corepack pnpm repo:test:unit --report json
```

Expected output:

- Invalid fixtures fail for live POS checkout routes, AI direct publish, and object-lock readiness claims under V2-032.
- Valid deferred references pass only when explicitly marked out of Phase 1.
- Security and repo unit gates include the forbidden-scope checks without leaking raw import data or PII.

## Verification Evidence

| Command | Exit | Summary | Artifacts |
| --- | ---: | --- | --- |
| `node --experimental-strip-types --test scripts/repo/source-truth-forbidden-scope-gate.test.mjs` | 0 | 11 tests passed / 0 failed; invalid fixtures fail, deferred fixture passes, same-sentence safe/active prose fails, headed and bare V2-029/V2-032 object-readiness claims fail, headed legacy claims fail, required additional invalid fixtures and their invalid semantics are enforced, invalid fixture privacy leakage fails, script-surface leakage fails, non-Markdown fixture privacy leakage fails, and label-shaped unstructured operator/support evidence fails. | `scripts/repo/fixtures/v2-032/` |
| `corepack pnpm source-truth:forbidden-scope -- --spec V2-032 --report json` | 0 | 266 checks passed / 0 failed; 68 scanned files and path-scoped invalid-fixture evidence. | `docs/release/production-readiness/v2-032/forbidden-scope-checklist.md`, `scripts/repo/fixtures/v2-032/` |
| `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json` | 0 | 421 checks passed / 0 failed; aggregate guardrail embeds forbidden-scope checks. | `scripts/repo/source-truth-guardrail-gate.ts` |
| `corepack pnpm flags:contract` | 0 | 4 checks passed / 0 failed. | `specs/_feature_flag_registry.md` |
| `corepack pnpm repo:security -- --spec V2-032 --report json` | 0 | 35 checks passed / 0 failed. | `artifacts/security/` |
| `corepack pnpm repo:test:unit --report json` | 0 | 426 tests passed / 0 failed. | TAP output |

## Acceptance Criteria

- [x] The V2-032 implementation has explicit negative evidence for every forbidden Phase 1 scope item.
- [x] Historical and future-scope references remain allowed only when marked as deferred or out of scope.
- [x] V2-029 object-lock/KMS/sealed-download readiness is not claimed by V2-032.
- [x] Reviewer checklist can block production readiness on any active forbidden-scope leakage.
