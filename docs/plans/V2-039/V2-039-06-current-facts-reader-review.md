# V2-039 Plan 06: Current Reader Review

## Reviewer split

Run two independent read-only reviewers after Plan 05 verification:

- Luna `high`: paise conversion, RLS, failure paths, cancellation, no retry,
  data leakage, and real-role test quality.
- Terra `high`: interface minimality, transaction composition, source
  ownership, dependency direction, and V2-068/V2-013 seams.

Required skills: Ponytail `full`, `codebase-design`, `domain-modeling`,
`golang-database`, `golang-security`, `golang-testing`,
`zapna-paise-discipline`, `zapna-with-tenant`, and
`verification-before-completion`.

## Review checklist

- One `Reader` method and no generic repository/configuration abstraction.
- Reuse of `catalog.Paise`, `tenantscope.Scope`, and `db.WithTenant`.
- Exact-scope parameterized query with deterministic effective/version order.
- Standalone and transaction-bound modes share one query implementation.
- V2-068 can lock then read in one transaction without direct table access.
- Missing/corrupt/cross-scope data fails closed; no defaults or stale fallback.
- No in-process retry, cache, mutation, quote calculation, HTTP, generated
  client, runtime wiring, value log, or high-cardinality metric.
- Integration evidence uses the real runtime role and forced RLS.
- The plan is executable as written: exact existing interface types, disjoint
  files, ordered RED/GREEN tasks, runnable commands, and checkpoint ownership.

Focused reproductions run through the worker:

```sh
go test ./services/core/internal/commercialconfig -run '^TestPostgresReaderIntegration/(tenant_isolation|missing_context|cross_outlet)$' -count=1
go test ./services/core/internal/commercialconfig -run '^(TestPostgresReader/context_cancelled|TestTransactionReader/uses_existing_transaction)$' -count=1
```

## Verdict

Each reviewer returns `APPROVE_PLAN_05` or `BLOCK_PLAN_05`. Conditional approval
is a block. Report only evidenced P0-P2 findings with exact file/line,
counterexample or reproduction, and minimum correction. Confirm findings before
repair, rerun affected gates, and repeat fresh independent review.
