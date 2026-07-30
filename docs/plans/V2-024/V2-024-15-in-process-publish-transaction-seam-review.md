# V2-024 Plan 15: In-Process Publish Seam Independent Review

## Purpose

Independently prove that Plan 14 exposes the accepted catalog publisher for
caller-owned transaction composition without creating a second catalog
authority or changing the legacy publisher’s behavior.

## Reviews

Run read-only reviews concurrently after the implementation and focused
evidence exist:

- `codex-auto-review` at `xhigh`: transaction ownership, nested-transaction
  absence, rollback/failure paths, tenant isolation, idempotency preservation,
  concurrency, tests, and evidence.
- Terra at `xhigh`: V2-024/V2-025/V2-068/V2-004 authority boundaries,
  compatibility, deferred Plan 12B separation, and bounded-slice readiness.

Reviewers cannot edit or approve their own work.

## Mandatory checks

- The extracted operation starts and commits no transaction.
- The legacy HTTP publisher delegates to it inside its existing single tenant
  transaction.
- No raw database transaction escapes the persistence boundary.
- V2-024 still owns every catalog invariant and no consumer can bypass
  validation, readiness, hash, version, or audit behavior.
- The seam owns no stock, import approval, apply ledger, or idempotency
  authority.
- Existing response/replay/ambiguous-commit behavior is unchanged.
- Cross-tenant scope is impossible and failures roll back atomically.
- No shared OpenAPI/client/runtime or Plan 12B cutover file changed.
- Exact Plan 14 verification ran through the cloud worker.

## Repair loop and verdict

Reproduce each proposed P0-P2 before repair. Repair every confirmed P0-P2 in a
minimum scoped commit, rerun affected worker gates, and repeat both affected
reviews. Record P3 without blocking.

The slice verdict is exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`.
Terra separately returns `APPROVE_PRODUCTION_READY` or
`BLOCK_NOT_PRODUCTION_READY`. Missing V2-024 external cutover attestations may
block the latter but do not block approval or merge of this bounded seam.
