# V2-033 Schema RLS And Immutable Staging Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently determine whether Plan 01 safely establishes the V2-033 persistence boundary.

**Architecture:** Read-only Terra and Luna reviewers inspect the Plan 01 diff and fresh database evidence. Reviewers do not patch; validated findings become a separate Terra repair brief for the implementation owner.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), Postgres/RLS evidence, `zapna-slice-review-verdict`.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active V2-033 spec and Plan 00 control. Any discrepancy blocks slice approval and requires a plan correction before repair.

## Review Inputs And Artifacts

- Input: Plan 01 merge-base/head diff, migration, SQLC source/generated output, DB-gate reports, RLS test logs, and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/01-schema/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/01-schema/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/01-schema/verification-commands.json`

## Tasks

- [ ] Dispatch a read-only Terra `xhigh` review focused on schema fidelity, append-only semantics, same-scope foreign keys, safe/raw projection separation, rollback compatibility, and migration risk.
- [ ] Dispatch independent Luna `xhigh` reviews split between RLS/authorization and migration/query/test coverage. Supply only the active spec, Plans 00/01, diff, and evidence.
- [ ] Require findings first with severity, file/line, failure class, proof, and required invariant. Ignore formatting and speculative refactors.
- [ ] Confirm real-role tests deny no-context and cross-scope access, ordinary paths cannot mutate rows or read raw JSON, and privileged maintenance cannot become an application bypass.
- [ ] If findings exist, use a separate Terra adjudicator to validate them and produce a minimal TDD repair brief. The Plan 01 owner applies accepted repairs one at a time and records the test that fails before each fix.
- [ ] Run fresh Terra/Luna review after repairs. Promote any repeated failure class into a DB constraint, exact query surface, test, or gate before approval.
- [ ] Record both verdicts using `zapna-slice-review-verdict`; full production readiness remains blocked.

## Verification

```powershell
corepack pnpm db:migration:check --report json --spec V2-033
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParserRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] No unresolved slice-owned RLS, immutability, migration, raw-access, or verifier finding remains.
- [ ] Reviewers made no code changes; repairs and evidence are committed by the implementation owner to the same draft PR.
- [ ] `slice_scope_verdict: APPROVE_SLICE_SCOPE` and `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` are recorded before Plan 03 starts.
