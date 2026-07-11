# V2-033 Scrubbed Sample And Staged Handoff Contracts Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 15 for privacy minimization, service authorization, deterministic handoff, and authority containment.

**Architecture:** Terra and Luna `xhigh` reviewers inspect internal response construction and negative authority tests without editing. Repairs follow separate adjudication and owner-applied TDD.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), PII scrubber, internal API contract tests, source-truth evidence.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Review Inputs And Artifacts

- Input: active V2-033/V2-035/V2-025 specs, Plans 00/15, diff, response fixtures, privacy tests, and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/15-handoffs/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/15-handoffs/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/15-handoffs/verification-commands.json`

## Tasks

- [ ] Run read-only Terra `xhigh` review for data minimization, sample determinism, handoff hash/lineage, service-purpose boundaries, and downstream ownership.
- [ ] Run independent Luna `xhigh` reviews split across privacy/scrubbing and internal auth/authority/test coverage.
- [ ] Adversarially test PII in headers and values, formula-like text, secrets/URLs, row selection bias, same sample across retries, wrong service/purpose/version/scope, non-staged state, and hidden raw fields.
- [ ] Confirm no endpoint or DTO contains approval/apply instructions, canonical IDs, object handles, signed URLs, raw full rows, or a callable AI/provider tool surface.
- [ ] Route valid findings through separate Terra adjudication, Plan 15 owner TDD repair, fresh verification, and fresh Terra/Luna review.
- [ ] Record dual verdicts; repeated privacy/authority findings must become response allowlists and executable gates.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/api ./internal/httpserver -run "Test.*ParseRun.*(Sample|Handoff|Scrub|Authority)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] No unresolved privacy, service-auth, determinism, handoff, source-authority, or verifier finding remains.
- [ ] `APPROVE_SLICE_SCOPE` is recorded before Plan 17; full production remains blocked.
