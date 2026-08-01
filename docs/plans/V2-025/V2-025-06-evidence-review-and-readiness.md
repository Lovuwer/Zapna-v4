# V2-025 Evidence, Independent Review, And Readiness Plan

**Goal:** Produce immutable evidence for the complete declared V2-025 scope,
repair all valid material findings, and obtain an independent binary
production-readiness verdict.

**Architecture:** Implementation owners verify but do not self-approve. Two
separate `gpt-5.6-luna` reviewers at reasoning effort `max` independently cover
forensic correctness and source authority/foundation ownership. A separate
Luna-max reviewer owns the production-readiness verdict. Reviewers reuse
recorded evidence and run only focused reproductions for material findings.

## Immutable candidate

The coordinator records:

- exact implementation base and candidate head;
- ancestor proof and complete changed-path manifest;
- current spec/plan/foundation hashes;
- migration identifiers and environment applied-state audit;
- generated OpenAPI/client manifest hashes;
- focused V2-068 reviewed head used by the publisher.

Any source change after candidate capture creates a new candidate and invalidates
old review evidence.

## Final verification matrix

Record exact command, exit code, duration, pass/fail summary, selected test
count, zero skips, and artifact/report path for:

1. formatting, vet/lint, focused unit tests for `catalogimport`, `catalog`,
   `idempotency`, `db`, `httpserver`, and generated client;
2. clean-head and pre-migration-head migration application, rollback
   injection/retry, schema/RLS/ACL/owner checks, and SQLC drift;
3. two-tenant RLS, wrong store/outlet concealment, actor/capability separation,
   audit/telemetry PII scrub, and body/page bounds;
4. deterministic preview/hash/provenance fixtures and approval drift;
5. exact replay/key reuse/concurrent duplicates/retryable proof/ambiguous
   commit and response suppression;
6. barrier-controlled import/admission, lock order, commitment/consumption
   preservation, lower import, suppression, overcommit exception, and rollback;
7. one-to-one ledger/receipt agreement and repair-state evidence;
8. OpenAPI compatibility, route inventory including protected repair,
   combined V2-035/V2-025/V2-039 generation twice/no drift, client
   typecheck/tests, and forbidden dependency scans;
9. deletion proof for internal HTTP/provider/nested transaction absence;
10. observability, runbook, rollback/forward-fix, ownership, and release
    readiness.

After every prerequisite exists, the root coordinator runs the one final
plan-required full verification command from the repository and records its
fresh result. Review agents do not repeat that full suite.

## Independent review lanes

- `gpt-5.6-luna` reviewer A at `max`: workflow state, approval, idempotency,
  replay, and failure paths.
- `gpt-5.6-luna` reviewer B at `max`: RLS/privacy, migration/schema, stock
  concurrency, lock order, commitments, consumption, exact source authority,
  foundation ownership, stale-branch exclusion, migration applied-state, and
  reproduced-finding adjudication.

Reviewers are read-only. Each finding includes priority, exact path/line,
reproduction, invariant violated, and repair requirement. Only reproduced
P0-P2 findings restart implementation. Repair is limited to the owning plan,
followed by fresh focused verification and all affected independent reviews.

## Required evidence

Store secret-safe evidence under a candidate-addressed V2-025 production
readiness directory following existing repository conventions. Include
commands, migrations, RLS, generated drift, concurrency, rollback, ledger
agreement, review, and finding-resolution artifacts. Exclude URLs, secrets,
tenant/source values, raw rows, actor IDs, raw keys, and provider payloads.

## Verdict

Both reviewers first record exactly `APPROVE_SLICE_SCOPE` or
`BLOCK_SLICE_SCOPE` for the repository-owned milestone slice. A clean bounded
slice may merge when both approve.

A separate `gpt-5.6-luna` production-readiness reviewer at `max` records exactly
one:

- `APPROVE_PRODUCTION_READY`
- `BLOCK_NOT_PRODUCTION_READY`

Conditional production approval is `BLOCK_NOT_PRODUCTION_READY`. If any
required Luna-max reviewer is unavailable, record a blocker and do not
substitute another model. Missing
repository prerequisites, a required command, zero-skip proof, or
rollback/concurrency evidence blocks the slice. Legacy V2-024 HTTP
cutover/staging attestations remain release-only and may retain
`BLOCK_NOT_PRODUCTION_READY` without invalidating completed, review-clean
development evidence.
