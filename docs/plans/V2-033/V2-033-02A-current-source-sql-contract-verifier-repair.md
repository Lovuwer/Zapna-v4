# V2-033 Current-Source SQL Contract Verifier Repair Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` and `test-driven-development` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the stale historical exhaustive check with a bounded current-source verifier that proves every generated V2-033 SQL mutation is reparsed from real changed source and rejected by its owning stable code.

**Architecture:** Keep the existing seven shared SQL-contract exports unchanged. A private parent runner loads the current migration, SQLC queries, and manifest, validates their exact inventory, and starts exactly four worker threads. Every worker derives the same mutation list from current source and processes entries whose zero-based index satisfies `index % 4 === shard_index`. The parent validates fixed shard totals, aggregates structured results, enforces a 235-second watchdog, and terminates and joins every worker on success, failure, or timeout.

**Tech Stack:** Node.js 22 ESM, `node:test`, `node:worker_threads`, and the existing SQL-contract parser, manifest verifier, and mutation generator.

---

> **Spec precedence:** The active V2-033 spec and Plan 00 control. This repair changes verifier execution only; it does not authorize production SQL changes.

## Locked Scope

Production/tooling edits are limited to:

- Modify `tools/gate-runner/src/sql-contract/sql-contract.test.mjs`.
- Create private `tools/gate-runner/src/sql-contract/exhaustive-runner.mjs`.
- Create private `tools/gate-runner/src/sql-contract/exhaustive-worker.mjs`.

Evidence-only JSON may be recorded under `docs/release/production-readiness/v2-033/reviews/02a-current-source-verifier/`. Do not edit the production migration, SQLC query source, generated Go, manifest, DB-gate adapter or tests, lexer, parser, canonicalizer, or mutation generator. Preserve the historical Plan 01G/01H evidence unchanged. The external SQL-contract interface remains exactly `tokenizePostgres`, `parseSqlContractDocument`, `canonicalizeContractUnit`, `snapshotSqlContractManifest`, `verifySqlContractManifest`, `generateExecutableTokenMutations`, and `mutateContractUnit`.

## Current-Source Contract

The runner must fail closed unless current checked-in source and manifest produce:

- 89 manifest units and 6,939 executable tokens.
- 11 Goose statement blocks derived from the manifest and 24 ordered Goose annotations.
- 28,254 source-changing mutations.
- Four modulo shards containing exactly `7,064`, `7,064`, `7,063`, and `7,063` mutations.
- 28,254 real changed-source parse attempts and 28,254 failures containing the owning stable code.
- Zero synthetic-document parse attempts and total wall time below 240 seconds.

## Evidence Artifacts

- Create `docs/release/production-readiness/v2-033/reviews/02a-current-source-verifier/verification-commands.json` with command, exit code, duration, and summary for every command below.
- Create `docs/release/production-readiness/v2-033/reviews/02a-current-source-verifier/exhaustive-coverage.json` with inventory, per-shard totals, aggregate parse/code counts, synthetic count, elapsed milliseconds, and cleanup outcome.
- Create `docs/release/production-readiness/v2-033/reviews/02a-current-source-verifier/source-integrity.json` with SHA-256 values for every forbidden source before and after repair and exact base/head SHAs.

## Task 1: Add The Failing Contract Test

- [ ] In `sql-contract.test.mjs`, import the private parent runner and replace the historical single-process exhaustive test with `current V2-033 manifest inventory and exhaustive reparsing` using `{ timeout: 240_000 }`.
- [ ] Assert every locked inventory, shard, real-parse, owning-code, synthetic, elapsed-time, and cleanup value from the structured result. Do not duplicate worker orchestration or mutation logic in the test.
- [ ] Before creating either private module, run the focused command and record the expected `ERR_MODULE_NOT_FOUND` as TDD RED:

```powershell
node --test --test-name-pattern="current V2-033 manifest inventory and exhaustive reparsing" tools/gate-runner/src/sql-contract/sql-contract.test.mjs
```

## Task 2: Implement The Private Worker

- [ ] Create `exhaustive-worker.mjs`. Accept only repository root, shard index, shard count, and expected inventory through `workerData`.
- [ ] Load and parse the real current migration and SQLC source, load the manifest, verify the unmodified document, generate the full current mutation list, and select entries by `index % 4 === shard_index`.
- [ ] For each assigned entry, call `mutateContractUnit`, reject any result containing a synthetic `document`, reparse its changed source with `parseSqlContractDocument`, and require `verifySqlContractManifest` to fail with `entry.expectedCode`.
- [ ] Send one structured success result containing shard count, real parses, owning-code failures, synthetic attempts, and manifest-derived Goose coverage. On error, send a serializable failure with shard index, mutation context, stable code, and stack, then exit nonzero.

## Task 3: Implement The Private Parent Runner

- [ ] Create `exhaustive-runner.mjs`. Load current source and manifest once in the parent and validate the locked inventory before starting workers.
- [ ] Start exactly four workers with indices `0..3`, set one 235,000 ms watchdog, and fail on worker error, nonzero exit, malformed/duplicate result, inventory mismatch, or timeout.
- [ ] On first failure or timeout, terminate all unfinished workers and await every worker exit before rejecting. On success, await every natural exit. Clear the watchdog in `finally` and report `workers_started: 4`, `workers_joined: 4`, and `active_workers_after_cleanup: 0`.
- [ ] Aggregate only after four valid results arrive. Require shard totals `7064/7064/7063/7063`, 28,254 real parses, 28,254 owning-code failures, zero synthetic attempts, and elapsed time below 240,000 ms.
- [ ] Keep both modules private and reuse existing SQL-contract logic; do not create a second parser, lexer, canonicalizer, or mutation generator.

## Task 4: Reach GREEN And Record Evidence

- [ ] Run the focused current-source check and record its structured diagnostic in `exhaustive-coverage.json`:

```powershell
node --test --test-name-pattern="current V2-033 manifest inventory and exhaustive reparsing" tools/gate-runner/src/sql-contract/sql-contract.test.mjs
```

- [ ] Run the complete shared SQL-contract module serially:

```powershell
node --test --test-concurrency=1 tools/gate-runner/src/sql-contract/sql-contract.test.mjs
```

- [ ] Run the unchanged V2-033 DB-gate adapter suite:

```powershell
node --experimental-strip-types --test --test-name-pattern="V2-033" scripts/repo/db-gate.test.mjs
```

- [ ] Prove forbidden sources remain unchanged from planning base `82f1778af583d7f24551f9c2dca297b18fec8aa2`:

```powershell
git diff --exit-code 82f1778af583d7f24551f9c2dca297b18fec8aa2 -- services/core/migrations/202607110033_v2_033_import_parser.sql services/core/internal/db/queries/v2_033_import_parser.sql services/core/internal/db/v2_033_import_parser.sql.go scripts/repo/contracts/v2-033-db-contract.v2.json scripts/repo/db-gate.ts scripts/repo/db-gate.test.mjs tools/gate-runner/src/sql-contract/lexer.mjs tools/gate-runner/src/sql-contract/document.mjs tools/gate-runner/src/sql-contract/contracts.mjs tools/gate-runner/src/sql-contract/mutations.mjs
git diff --check
```

- [ ] Record every command, exit code, duration, summary, and artifact path. A timeout, incomplete worker join, count mismatch, or unexplained DB-gate failure is `BLOCK_SLICE_SCOPE`.

## Acceptance Criteria

- [ ] TDD RED and GREEN runs are both recorded.
- [ ] The exact current inventory and four fixed shards are proven from checked-in source and manifest.
- [ ] Every one of 28,254 mutations performs a real changed-source parse and fails its owning stable code; synthetic parses remain zero.
- [ ] The parent finishes below 240 seconds with a reliable 235-second watchdog and no live worker after cleanup.
- [ ] Only the three allowed verifier files and evidence artifacts changed; historical evidence and every forbidden source remain unchanged.
- [ ] Plan 02A remains `BLOCK_NOT_PRODUCTION_READY` until Plan 02B independently approves the slice.
