# V2-033 Parse Summary And Staged Row Read APIs Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 13 for raw-value confidentiality, object authorization, stable pagination, and safe response shaping.

**Architecture:** Terra and Luna `xhigh` reviewers inspect the database-to-handler-to-response flow read-only, including the distinct core-runtime and raw-executor pools. Repairs are separately adjudicated and implemented by the Plan 13 owner.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), RLS/API evidence, PII scrubber and slice verdict skills.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Review Inputs And Artifacts

- Input: Plans 00/13, route/query diff, RLS/API logs, sample responses, and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/13-read-apis/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/13-read-apis/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/13-read-apis/verification-commands.json`

## Tasks

- [ ] Run read-only Terra `xhigh` review for response minimization, raw-read decision order, support fail-closed behavior pending an accepted V2-026 case-binding contract, cursor design, and audit behavior.
- [ ] Run independent Luna `xhigh` reviews split across authorization/RLS/privacy and pagination/API correctness.
- [ ] Test reviewer hypotheses for ID enumeration, cross-run cursors, cursor tampering, raw guard/capability/object permutations, support fail-closed behavior, parser-error leakage, high page sizes, unstable sort keys, non-staged row access, and row/header misalignment.
- [ ] Confirm production uses the core runtime pool only for safe projections and a separately configured raw-executor pool for raw evidence, with safe close ordering and no privilege fallback.
- [ ] Confirm the public limit is 99, the query fetches 100 for `has_more`, and route metadata changes do not regenerate OpenAPI or clients before Plan 17.
- [ ] Confirm raw values never reach default projections, logs, audit diffs, metrics, errors, examples, or support output.
- [ ] Route findings through separate Terra adjudication, Plan 13 owner TDD repair, fresh RLS/API evidence, and fresh Terra/Luna review.
- [ ] Record dual verdicts; repeat findings require a query/authorization/gate invariant rather than another conditional branch.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/api ./internal/httpserver -run "Test.*ParseRun.*(Summary|Rows|Raw|Cursor)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] No unresolved raw-value, authorization, pagination, response, audit, RLS, or test finding remains.
- [ ] `APPROVE_SLICE_SCOPE` is recorded before Plan 15; production remains blocked.
