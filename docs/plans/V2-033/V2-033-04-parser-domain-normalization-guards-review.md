# V2-033 Parser Domain Normalization And Guards Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 03 for active-spec fidelity, determinism, candidate-only behavior, and numeric safety.

**Architecture:** Terra reviews domain semantics and Luna reviews code/tests. Findings are read-only and repairs are owned by the original implementation agent after separate adjudication.

**Tech Stack:** GPT-5.6 Terra/Luna (`high`), Go unit tests, paise/privacy review skills.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active spec wins. Supplemental aliases or limits are acceptable only when they do not change active routes, codes, states, guards, or ownership.

## Review Inputs And Artifacts

- Input: Plan 03 diff and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/03-domain/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/03-domain/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/03-domain/verification-commands.json`

## Tasks

- [ ] Run a read-only Terra `high` pass for spec precedence, advisory candidate semantics, hash definitions, money/quantity representation, guard failure behavior, and ownership boundaries.
- [ ] Run independent Luna `high` passes for implementation correctness and adversarial test gaps; use `xhigh` for any raw-value or capability issue discovered.
- [ ] Prove `Rate`, `Bal`, and `ItemDesc` are candidates rather than approvals; unknown headers remain evidence; duplicate headers fail deterministically; missing stock never becomes zero.
- [ ] Prove no float, lossy Unicode conversion, parser-version-dependent source hash, raw-value error, or guard bypass exists.
- [ ] Route material findings through separate Terra adjudication, TDD repair by the Plan 03 owner, fresh verification, and fresh Terra/Luna review.
- [ ] Record both slice and production verdicts; promote repeated numeric, hash, or scope failures into executable invariants.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/authz -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] No material spec, normalization, determinism, privacy, capability, or test finding remains.
- [ ] `APPROVE_SLICE_SCOPE` is recorded before Plan 05; full production remains blocked.
