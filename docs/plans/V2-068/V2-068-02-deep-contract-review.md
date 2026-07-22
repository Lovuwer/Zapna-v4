# V2-068 Deep Contract Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `ponytail:ponytail` at `full` intensity to reject unnecessary abstractions and follow Plan 00's exact review schema/verdict contract. This plan is read-only.

**Goal:** Decide whether Plan 01 is a complete, minimal, safe contract for all later slices.

**Architecture:** Read-only independent boundary review of the Plan 01 deep-module contract and fixtures; it owns evidence only and changes no product or shared source.

**Tech Stack:** Go contract/fixture tests, repository documentation gates, Git diff inspection.

**Scope:** Review Plan 01 commit/diff, active spec, Plan 00, fixture coverage, V2-003/V2-024 reuse, and exported API. Do not edit files.

**Required skills:** `codebase-design`, `golang-testing`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, and `requesting-code-review`; Plan 00's explicit review schema/verdict contract; GPT-5.6 Luna `high` (`xhigh` if money/privacy defects appear).

**Owned artifacts:** `docs/release/production-readiness/v2-068/reviews/01-contract/review.md`, `finding-resolution.json`, and `verification-commands.json`.

`finding-resolution.json` must use the exact paired-review schema in Plan 00, bind implementation Plan 01 as `plan_path`, bind this file as `review_plan_path`, and record the reviewed slice SHA; Plan 16 later requires the independent final-candidate refresh defined in Plan 00.

## Review Tasks

- [ ] Verify every exported method is justified by a named route/job and no storage/transaction/provider/upstream-owned decision leaks through it.
- [ ] Verify exact guards, problems, idempotency scopes, facts, quantity/money constraints, snapshot fields, and fixture cases against every V2-068 requirement.
- [ ] Verify the repeated `fixture_executability` class is closed by the Plan 01 execution correction: subtotal is derived from unit paise times quantity; lifecycle outcomes come only from the exported V2-003 decisions/effects and `EvaluateReorder`; no test-local lifecycle transition authority remains; every named adversarial corruption fails.
- [ ] Search `services/core/internal/orderroot` for duplicate lifecycle/catalog/idempotency/auth/address/serviceability/window/payment authority and forbidden Phase 1 scope.
- [ ] Run Plan 01 verification fresh and record command, exit code, summary, commit SHA, and artifact paths in the review output.
- [ ] Return findings first as P0–P3 with file/line, evidence, failure class, and required invariant, followed by `slice_scope_verdict: APPROVE_SLICE_SCOPE|BLOCK_SLICE_SCOPE` and `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`.
- [ ] Persist the signed verdict, finding disposition, reviewed SHAs/hashes, and fresh command evidence to the three owned artifacts; console-only review is incomplete.
- [ ] For any valid P0–P2, send the implementation worker the exact failing case; after repair, rerun this entire review. If the same class recurs, require `review-failure-invariants` before another patch.

**Acceptance:** no material finding remains, Plan 01 tests are fresh green, the interface is deep and transaction-free, and the only permitted production verdict is blocked.
