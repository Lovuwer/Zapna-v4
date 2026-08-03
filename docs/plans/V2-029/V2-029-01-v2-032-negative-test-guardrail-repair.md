# V2-029 V2-032 Negative-Test Guardrail Repair Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Repair the aggregate V2-032 source-truth guardrail and establish the
reviewed dependency head for later V2-029 execution capsules. The historical
single-draft-PR instruction is superseded by current `AGENTS.md`: use one
isolated worktree per ready capsule and do not push or open a PR without user
authorization.

**Architecture:** The defect is limited to `safeForbiddenContext` in the aggregate TypeScript gate. Its active-claim check remains first; the safe requirement context is extended to recognize the existing negative-test grammar. After the repair is verified, this plan creates the V2-029 draft PR; later plans add their verified commits to that one PR.

**Tech Stack:** Node.js 22.16.0, TypeScript 5.8.3, Node test runner, existing V2-032 guardrail CLI.

---

## Source Inputs

- Baseline failure: `corepack pnpm repo:test:unit` with one failing aggregate-guardrail CLI test.
- Flagged V2-024 task: `docs/plans/V2-024/V2-024-02-domain-validation-and-guards.md`, lines 51–52.
- Gate implementation: `scripts/repo/source-truth-guardrail-gate.ts`.
- Existing gate test harness: `scripts/repo/source-truth-guardrail-gate.test.mjs`.
- Related negative-evidence policy: `scripts/repo/source-truth-forbidden-scope-gate.ts`.
- Delivery rule: `docs/plans/V2-029/V2-029-00-plan-index.md`, Draft PR Delivery Workflow.

## Mandatory Worker Skills

- [x] Use `using-git-worktrees`.
- [x] Use `test-driven-development`.
- [x] Use `systematic-debugging` before changing a failing gate result.
- [x] Use `zapna-pii-scrubber-india` for fixture and CLI-output inspection.
- [x] Use `verification-before-completion`.
- [x] Use `requesting-code-review` after verification.
- [x] Use `github:yeet` to push the verified repair and open the draft PR.

## Owned Files And Directories

- Modify: `scripts/repo/source-truth-guardrail-gate.ts`
- Modify: `scripts/repo/source-truth-guardrail-gate.test.mjs`

## Tasks

- [x] Create one isolated V2-029 delivery worktree from the approved planning commit and branch it as `codex/v2-029-upload`. This branch is the only implementation branch for Plans 01 through 09.
- [x] Confirm the worktree has the V2-029 plan directory, targets `main`, and has no unrelated staged or untracked files before changing the gate.
- [x] Add a failing unit test in `source-truth-guardrail-gate.test.mjs` that reads the current V2-024 domain-plan file, calls `checkForbiddenScopeText` with that exact path and content, and asserts that no `SOURCE-TRUTH-FORBIDDEN-SCOPE` failure is emitted for the existing negative-test task.
- [x] Run `node --experimental-strip-types --test --test-name-pattern "negative test" scripts/repo/source-truth-guardrail-gate.test.mjs` and confirm it fails because the aggregate scanner reports the existing V2-024 list-item combination as forbidden.
- [x] Add a second failing assertion using the existing temporary-root harness: a sentence that contains the same test grammar but also makes an active Phase 1 forbidden claim must still produce a failure. This proves safe test grammar cannot mask an active claim.
- [x] Extend only safe requirement handling in `source-truth-guardrail-gate.ts` to recognize the exact negative-test grammar used by the V2-024 task, including the optional `failing` modifier before `tests proving`, then recursively scan residual text so the exemption cannot mask a separate active claim.
- [x] Preserve the `ACTIVE_FORBIDDEN_AUTHORITY_CLAIM` check before safe requirement handling; do not alter forbidden phrase classes, active-claim patterns, scan roots, privacy scans, or V2-024 plan prose.
- [x] Run the focused test again and confirm the negative requirement passes while both active-claim assertions still fail as expected.
- [x] Run `node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs` and `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json`.
- [x] Run `corepack pnpm repo:test:unit` and record the complete fresh TAP summary. If another unrelated test fails, record its exact path and do not broaden this repair.
- [x] Stage only `scripts/repo/source-truth-guardrail-gate.ts` and `scripts/repo/source-truth-guardrail-gate.test.mjs`, commit the verified repair as `fix: allow source-truth negative test requirements`, and push `codex/v2-029-upload`.
- [x] Open a draft PR from `codex/v2-029-upload` to `main` titled `feat: implement V2-029 uploads`. Its body must state that Plan 01 is complete, Plans 02 through 08 are pending on the same branch, and production readiness remains blocked until Plan 09 records an independent verdict.

## Verification Commands

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "negative test" scripts/repo/source-truth-guardrail-gate.test.mjs }
Invoke-CheckedNative { node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs }
Invoke-CheckedNative { corepack pnpm source-truth:guardrail -- --spec V2-032 --report json }
Invoke-CheckedNative { corepack pnpm repo:test:unit }
```

## Acceptance Criteria

- [x] The current V2-024 negative test requirement no longer produces a V2-032 aggregate-gate failure.
- [x] A text that makes an active forbidden Phase 1 claim still fails even when it uses test-oriented words.
- [x] The Plan 01 implementation commit modifies only the aggregate guardrail implementation and its direct tests; the inherited scan-inventory refresh is isolated in commit `762d628`.
- [x] No privacy scanning, active-scope detection, or scan-surface coverage is reduced.

## Completion Evidence

- Verification ledger: `docs/release/production-readiness/v2-029/plan-01-verification.md`
- Draft PR: [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)
- `slice_scope_verdict: APPROVE_SLICE_SCOPE` after a clean GPT-5.6 Luna high review with no confirmed defect.
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` until Plans 02 through 09 complete.
