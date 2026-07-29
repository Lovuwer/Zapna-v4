# V2-033 Plan 25 Independent Persistence Review

## Verdict

- Reviewed implementation head: `d450175c810bd2637e90f032868b143a1740856f`
- Plan 24 implementation: `c951b866fd4f0f0f48a345151d4495675b7e3c5e`
- Foundation extension: `cfc17362035f0895f8c32d512c6b364f5fdce35c`
- `plan_spec_alignment_verdict: APPROVE_PLAN_SPEC_ALIGNMENT`
- `slice_scope_verdict: APPROVE_SLICE_SCOPE`
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

Two independent read-only GPT-5.6 fallback reviewers inspected the exact clean
head. A fresh `codex-auto-review` task could not be created because the
internal agent tree was at its hard thread limit; the fallback reviewers did
not implement Plan 24 and made no repository or worker changes.

## Findings And Repairs

The first review found three slice-owned issues:

- P1: a temporary DSN-missing skip weakened the historical full-return live
  contract selected by the required focused Go gate;
- P2: a trailing or otherwise value-less `--spec` selector was treated as if
  the flag were absent;
- P2: the exact test-only migration allowlist ownership expansion was not
  documented.

Repair commit `d450175c810bd2637e90f032868b143a1740856f`
removed the skip, restored a byte-identical RLS test file, made `--spec` fail
closed for malformed selectors, documented the exact test-only expansion, and
regenerated the evidence ledger. Fresh review found no P0, P1, P2, or P3.

## Reviewed Invariants

- exact scoped kind/checksum lineage, cardinality failure, immutable stored
  kind, tenant isolation, idempotency, concurrency, and failure atomicity;
- forced RLS and exact function owner, ACL, security-definer, and search-path
  contracts;
- unchanged v1 functions and SQLC shapes plus exact additive v2 scan order;
- expand-only Down failure and repository-head reapply;
- ordered three-migration SQL-contract attribution and 51,664/51,664 mutation
  failures at the owning code;
- exact V2-033 DB-gate filtering with preserved no-flag behavior;
- collision, predecessor, SQLC provenance, evidence privacy, and disposable
  resource cleanup.

Production remains blocked on Plans 26-32 and external pilot/staging evidence,
not on a Plan 24 or Plan 25 defect.
