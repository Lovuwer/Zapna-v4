# V2-039 Plan 08: Later V2-068 Integration Review

> Deferred handoff with Plan 07. This file supplies review amendments to the
> existing V2-068 Plans 06 and 10; it creates no separate V2-039 review
> checkpoint.

## Independent review amendments

Run three distinct, read-only reviewers:

- Luna `xhigh`: advisory-lock ordering, activation/quote/admission concurrency,
  stale-version behavior, idempotent replay, and partial-write rollback.
- Luna `high`: paise boundaries, pickup zero fee, threshold/minimum cases,
  overflow, safe errors, and fixture consumption.
- Terra `high`: source ownership, duplicate-migration reconciliation,
  transaction-bound reader use, and dependency boundaries.

Route the quote portion into V2-068 Plan 06 in Wave 3 and the admission portion
into V2-068 Plan 10 in Wave 4. Preserve every prerequisite and checkpoint in the
phase dependency router.

Required skills: Ponytail `full`, `codebase-design`, `domain-modeling`,
`golang-database`, `golang-security`, `golang-testing`,
`zapna-paise-discipline`, `zapna-with-tenant`,
`review-failure-invariants`, and `verification-before-completion`.

## Mandatory review evidence

- Applied-state audit for the duplicate V2-068 DDL.
- V2-039 remains sole fact/table/query owner.
- V2-068 remains sole calculation, quote, admission, snapshot, and lock owner.
- Both quote and admission acquire the same commercial lock before the same
  transaction-bound read.
- Quote snapshots exactly one applied version; admission never creates an order
  under a changed version.
- Pickup always has zero delivery fee, threshold equality is free, and minimum
  equality is admissible.
- Concurrency tests use barriers, two real connections, deadlines, and cleanup,
  not sleeps.
- Same-key replay traverses real V2-004 middleware.
- No HTTP, generated, runtime, promotion, or direct-table-query scope creep.

Focused reproductions run only through the worker. A reviewer returns
the verdict already required by the owning V2-068 Plan 06 or Plan 10; Plan 08
does not invent a second verdict. Conditional approval is a block. Every P0-P2
finding requires exact evidence and minimum correction, confirmation by the
V2-068 owner, fresh affected gates, and a fresh independent review.
