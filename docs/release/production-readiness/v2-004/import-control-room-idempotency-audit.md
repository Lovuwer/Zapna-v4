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

## Fresh consumer evidence

Candidate: `6eac30ac49ec7c68dea63cb1e5779e6ba51bfa11`.

The cloud worker ran the focused unit selector for retry, restart, fencing,
exact replay, rollback, and ambiguous completion. Exit `0`; 19 selected tests
passed, zero failed, zero skipped; package result
`ok .../internal/idempotency 0.014s`.

Exact Windows invocation (repository root):

```powershell
& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand 'cd /home/jtkongogle25_gmail_com/zapna-snapshots/operator-import-v2004-consumer/services/core && go test -count=1 -v ./internal/idempotency -run "^Test(.*Retry.*|.*Restart.*|.*Fence.*|.*Replay.*|.*Rollback.*|.*Ambiguous.*|.*StoredResponse.*)$"'
```

Working directory on the worker was the exact candidate's
`services/core`. The captured SSH stdout/stderr transcript is the evidence
report; the package emitted no separate report file.

The first PostgreSQL attempt was rejected because the default cluster HBA did
not provide V2-004's dedicated migration-authority boundary. It was not
reported as a pass. The task then recreated only a uniquely named,
task-labeled disposable PostgreSQL container from the repository-pinned
`postgres:16.8-alpine` digest, using the exact database-name allowlist from
`scripts/v2-004/migration-authority-integration.mjs`:
`^zapna_it_[0-9a-f]{32}$` for `zapna_core_migrator`, with all other databases
rejected.

The focused PostgreSQL selector then exited `0`; the selected integration
package passed in `36.529s` with zero skips. Exact disposable resource
`opint-v2004-idempotency-pg-20260730b` was classified by task-only labels and
removed; cleanup evidence was `V2004_TEST_RESOURCE_CLEANUP=PASS`.

Exact integration invocation after the runner injected the dedicated
test-only cluster URL without printing it:

```powershell
& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand 'cd /home/jtkongogle25_gmail_com/zapna-snapshots/operator-import-v2004-consumer/services/core && test -n "$ZAPNA_AUTHORITY_TEST_CLUSTER_URL" && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -count=1 -v -tags=integration -p=1 ./internal/idempotency -run "^TestPostgres(StoreMarkFailedRetryableCASAndRollback|StoreRestartFailedRetryableSingleWinner|StoreTerminalRowsAreProtectedAndReplayExactBytes|StoreBeginReturnsTerminalReplayOutcome|StoreAmbiguousCommitFailsClosed|LegacyStoredResponseCompletionBindsDigestAndReplaysExactBytes)$"'
```

Working directory was the same `services/core`; the selected test transcript
and cleanup marker in SSH stdout/stderr are the report paths.

## Independent verdicts

- `codex-auto-review` `xhigh`, exact plan candidate `04ce94fa4e9da5c24fa42f6af0dfeb8d27e27c39`:
  `APPROVE_CONSUMER_CONTRACT`; no V2-004 P0-P2 defect.
- Terra `xhigh`, same exact candidate:
  `APPROVE_CONSUMER_AUTHORITY_SCOPE` for merged `BeginTx`, attempt fencing,
  and `CompleteStoredResponseTx`; no V2-004 source-authority defect.

A missing external V2-004 staging smoke may retain
`BLOCK_NOT_PRODUCTION_READY`; it does not invalidate a review-clean repository
consumer contract.

Current audit state: `ACCEPTED_REPOSITORY_CONSUMER_CONTRACT`.
