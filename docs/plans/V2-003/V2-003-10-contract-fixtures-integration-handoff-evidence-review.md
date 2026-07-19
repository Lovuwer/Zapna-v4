# V2-003 Contract Fixtures And Integration Handoff Independent Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to execute this read-only review task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently verify cross-slice composition, forbidden dependencies, and complete later-owner handoffs.

**Architecture:** A Luna `xhigh` reviewer inspects the full pure-module diff and handoff manifest. It does not treat unimplemented runtime gates as slice bugs unless the handoff hides or misattributes them.

**Tech Stack:** GPT-5.6 Luna (`xhigh`), `zapna-slice-review-verdict`, Go AST/fixture tests.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `requesting-code-review`
- `zapna-slice-review-verdict`
- `golang-security`
- `codebase-design`
- `verification-before-completion`

The reviewer must flag custom tooling that standard-library AST/JSON tests replace, duplicated manifests, speculative adapters, and any handoff field without a named consumer.

## Files

- Create: `docs/release/production-readiness/v2-003/reviews/09-handoff/review.md`
- Create: `docs/release/production-readiness/v2-003/reviews/09-handoff/finding-resolution.json`

## Tasks

- [ ] Bind review to merge-base/head SHA and read V2-003, all Plans 00-09, all paired reviews, and the full diff.
- [ ] Confirm cross-slice fixtures cover every canonical transition, race, terminal state, shortage, payment mode, fulfilment mode, refund trigger, projection, and completion fact.
- [ ] Confirm the import test forbids every runtime/persistence authority and permits only Go standard library/current package imports.
- [ ] Confirm route, capability, object-predicate, problem, internal-version, idempotency, and audit mappings are exact and nonduplicative.
- [ ] Confirm every full-production requirement has one later owner and no unfinished business is mislabeled local integration.
- [ ] Confirm no migration/global/shared/generated file changed.
- [ ] Independently run the Plan 09 verification command and inspect `git diff --name-only`.
- [ ] Record P0-P2 findings, exact repairs, and rerun after each repair.
- [ ] Emit:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

## Acceptance Criteria

- [ ] No unresolved P0-P2 slice-owned plan/interface/test defect remains.
- [ ] Full runtime/readiness blockers are correctly classified and owned.
