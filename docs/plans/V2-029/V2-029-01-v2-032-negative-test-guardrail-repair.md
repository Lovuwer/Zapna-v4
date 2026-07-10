# V2-029 V2-032 Negative-Test Guardrail Repair Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Repair the aggregate V2-032 source-truth guardrail so an existing V2-024 negative test requirement is accepted while genuinely active forbidden-scope claims still fail.

**Architecture:** The defect is limited to `safeForbiddenContext` in the aggregate TypeScript gate. Its active-claim check remains first; the safe requirement context is extended to recognize the existing negative-test grammar. The existing V2-024 plan text is not weakened or rewritten.

**Tech Stack:** Node.js 22.16.0, TypeScript 5.8.3, Node test runner, existing V2-032 guardrail CLI.

---

## Source Inputs

- Baseline failure: `corepack pnpm repo:test:unit` with one failing aggregate-guardrail CLI test.
- Flagged V2-024 task: `docs/plans/V2-024/V2-024-02-domain-validation-and-guards.md`, lines 51â€“52.
- Gate implementation: `scripts/repo/source-truth-guardrail-gate.ts`.
- Existing gate test harness: `scripts/repo/source-truth-guardrail-gate.test.mjs`.
- Related negative-evidence policy: `scripts/repo/source-truth-forbidden-scope-gate.ts`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`.
- [ ] Use `test-driven-development`.
- [ ] Use `systematic-debugging` before changing a failing gate result.
- [ ] Use `zapna-pii-scrubber-india` for fixture and CLI-output inspection.
- [ ] Use `verification-before-completion`.
- [ ] Use `requesting-code-review` after verification.

## Owned Files And Directories

- Modify: `scripts/repo/source-truth-guardrail-gate.ts`
- Modify: `scripts/repo/source-truth-guardrail-gate.test.mjs`

## Tasks

- [ ] Add a failing unit test in `source-truth-guardrail-gate.test.mjs` that reads the current V2-024 domain-plan file, calls `checkForbiddenScopeText` with that exact path and content, and asserts that no `SOURCE-TRUTH-FORBIDDEN-SCOPE` failure is emitted for the existing negative-test task.
- [ ] Run `node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs --test-name-pattern "negative test"` and confirm it fails because the aggregate scanner reports the existing V2-024 list-item combination as forbidden.
- [ ] Add a second failing assertion using the existing temporary-root harness: a sentence that contains the same test grammar but also makes an active Phase 1 forbidden claim must still produce a failure. This proves safe test grammar cannot mask an active claim.
- [ ] Extend only `SAFE_REQUIREMENT_CONTEXT` in `source-truth-guardrail-gate.ts` to recognize the negative-test grammar used by the V2-024 task, including the optional `failing` modifier before `tests proving`.
- [ ] Preserve the `ACTIVE_FORBIDDEN_AUTHORITY_CLAIM` check before `SAFE_REQUIREMENT_CONTEXT`; do not alter forbidden phrase classes, active-claim patterns, scan roots, privacy scans, or V2-024 plan prose.
- [ ] Run the focused test again and confirm the negative requirement passes while the active-claim assertion still fails as expected.
- [ ] Run `node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs` and `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json`.
- [ ] Run `corepack pnpm repo:test:unit` and record the complete fresh TAP summary. If another unrelated test fails, record its exact path and do not broaden this repair.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs --test-name-pattern "negative test"
node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs
corepack pnpm source-truth:guardrail -- --spec V2-032 --report json
corepack pnpm repo:test:unit
```

## Acceptance Criteria

- [ ] The current V2-024 negative test requirement no longer produces a V2-032 aggregate-gate failure.
- [ ] A text that makes an active forbidden Phase 1 claim still fails even when it uses test-oriented words.
- [ ] The repair modifies only the aggregate guardrail implementation and its direct tests.
- [ ] No privacy scanning, active-scope detection, or scan-surface coverage is reduced.
