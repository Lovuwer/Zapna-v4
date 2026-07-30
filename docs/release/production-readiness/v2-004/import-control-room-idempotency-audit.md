# V2-004 Import Control Room Idempotency Consumer Audit

Audit baseline: `6eac30ac49ec7c68dea63cb1e5779e6ba51bfa11`

## Ancestor inventory

The following accepted V2-004 retry/restart chain is present on the baseline:

| Commit | Purpose | Ancestor |
| --- | --- | --- |
| `19172173529335f757e8e665d4da5fbb56859540` | Plans 16-18 | yes |
| `0e5914802e22784afb988800033da2ac776e5f69` | Explicit retry/restart | yes |
| `3e9c15ccd52b8287245ed747d7b7689ffa385663` | Attempt fencing | yes |
| `d190bb0a5935cf6f1f3a74643cfab047a1784c1d` | Fenced legacy completion preservation | yes |
| `dc08ad27b8e0082734c80a9a25bf02dd788af540` | Dedicated migration authority review | yes |

The separate historical plan commit
`a2409e224d42e3782a3cea5263917d4af9edc147` is not required as an ancestor
because the same reviewed plan content landed through `1917217`.

## Consumer contract

V2-025 and V2-039 may reuse:

- `BeginTx` to claim or return exact stored replay inside the caller-owned
  tenant transaction;
- attempt fencing and explicit retry/restart classification;
- `CompleteStoredResponseTx` to store exact response bytes in the same
  transaction as domain writes and audit;
- prepared/committed completion publication after transaction outcome;
- stable conflicting-key and in-progress outcomes.

They must not use the generic pre-handler middleware claim for the V2-025
atomic apply transaction, start a second idempotency transaction, create a
domain-local replay ledger, or infer success after an ambiguous outcome.

## Fresh evidence required for this milestone

Before V2-039 Plan 09 or V2-025 apply is treated as runnable:

1. Run focused V2-004 unit and PostgreSQL integration tests through
   `zapna-cloud-worker`, including retry, restart, fencing, exact replay,
   rollback, and ambiguous completion.
2. Independently review the exact merged four-commit chain with
   `codex-auto-review` at `xhigh` for concurrency/failure/idempotency and Terra
   at `xhigh` for consumer authority.
3. Record exact commands, exits, summaries, candidate SHA, findings,
   resolutions, and verdicts in this artifact.

A missing external V2-004 staging smoke may retain
`BLOCK_NOT_PRODUCTION_READY`; it does not invalidate a review-clean repository
consumer contract.

Current audit state: `PENDING_FRESH_CONSUMER_EVIDENCE`.
