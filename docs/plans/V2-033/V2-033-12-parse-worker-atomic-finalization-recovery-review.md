# V2-033 Parse Worker Atomic Finalization And Recovery Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 11 for tenant isolation, atomic visibility, retry safety, and crash recovery.

**Architecture:** Terra and Luna `xhigh` reviewers analyze worker interleavings and database evidence without patching. Repairs require a separate root-cause brief and adversarial regression tests.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), River worker tests, Postgres transaction evidence.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Review Inputs And Artifacts

- Input: Plans 00/11, worker/DB diff, integration logs, failure-injection evidence, and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/11-worker/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/11-worker/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/11-worker/verification-commands.json`

## Tasks

- [ ] Run read-only Terra `xhigh` review for transaction boundaries, state/row visibility, retry identity, checkpoint semantics, guard flips, and recovery invariants.
- [ ] Run independent Luna `xhigh` reviews split across tenant/idempotency authority and concurrency/crash/partial-write behavior.
- [ ] Inspect dangerous interleavings: lease loss during parse, emergency stop between batches, audit/idempotency completion failure, commit failure after count calculation, duplicate worker delivery, checksum change, and supersede during retry.
- [ ] Confirm no queue-supplied scope is trusted, no final row appears before `staged`, no failure hands off partial data, and ordinary disable/emergency stop differ exactly as planned.
- [ ] Route findings through separate Terra root-cause adjudication, Plan 11 owner regression-first repair, fresh integration evidence, and fresh Terra/Luna review.
- [ ] If any transaction/race class repeats, revise the plan and add a concurrency invariant before another patch.
- [ ] Record dual verdicts; local unit success without real Postgres atomicity evidence blocks slice approval.

## Verification

```powershell
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test -tags=integration ./internal/importparser ./internal/jobs -run "Test.*ImportParse.*(Atomic|Retry|Tenant|Crash|Cancel)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] No unresolved tenant, transaction, retry, race, checkpoint, state, or integration-evidence finding remains.
- [ ] `APPROVE_SLICE_SCOPE` is recorded before Plan 13; production remains blocked.
