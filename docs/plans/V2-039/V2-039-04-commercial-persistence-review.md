# V2-039 Plan 04: Persistence and RLS Review

## Purpose

Independently prove that Plan 03 is executable through the accepted V2-004
migration authority and that its database boundary is safe. This is a
read-only checkpoint; it creates no implementation.

## Prerequisites

- Plan 03 is implemented, committed, and accompanied by fresh focused evidence.
- The owning V2-039 specification and the accepted V2-004 migration-authority
  amendment are available to the reviewers.

## Independent review split

Dispatch these reviewers in parallel at `xhigh`:

1. **PostgreSQL/RLS reviewer**
   - constraints for all three paise facts and positive versions;
   - composite tenant/supermarket/outlet integrity;
   - forced RLS and the canonical tenant policy;
   - runtime `SELECT`/`INSERT` grants only;
   - owner/migrator immutability enforcement;
   - missing-context and cross-tenant failure behavior.
2. **Authority/executability reviewer**
   - unique migration reservation;
   - use of the accepted V2-004 allocator, cutover, and runner without
     authority changes;
   - `OpenMigratedHead` is test-only, reuses `databasemigrate.Up`, and leaves
     `OpenMigrated` unchanged;
   - clean-checkout RED/GREEN ordering, exact commands, rollback, and evidence.
3. **Terra source-authority reviewer**
   - merged V2-004 authority and source hashes;
   - sole V2-039 table/migration ownership and no V2-068 duplicate;
   - the test-only fixture extension remains inside the accepted authority
     boundary and introduces no parallel runner, role, or foundation.

Neither reviewer edits files or approves work it implemented. Conditional
approval is a block.

## Required evidence

Review the Plan 03 commit, migration, integration fixture change, and fresh
worker output. Confirm all of the following:

- one V2-039 table and no current-pointer table, JSON configuration, schedule,
  redundant current-read index, or V2-068 DDL;
- immediate activation represented by append-only versions and database
  statement time;
- no runtime `UPDATE` or `DELETE`, with trigger defense under the owner path;
- a non-destructive failing `Down`;
- runtime integration tests use the `NOBYPASSRLS` pool;
- test cleanup, diagnostics, and errors do not expose connection strings,
  tokens, or fact values unnecessarily;
- all exact Plan 03 commands are runnable from their stated working directory.

Focused reproductions must use `zapna-cloud-worker`; do not run full suites:

```sh
cd services/core
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/testsupport/integrationdb ./internal/commercialconfig -run '^(TestOpenMigrated.*|TestV2039SchemaIntegration)$' -count=1
go test ./internal/databasemigrate -run '^TestGooseEntrypointsUseMigrationAuthority$' -count=1
```

The selected integration command must fail if the dedicated authority-test
cluster is absent or any selected test skips.

## Verdict and repair loop

Each reviewer returns `APPROVE_PLAN_03` or `BLOCK_PLAN_03`. A block lists only
reproduced P0-P2 findings with exact evidence and the minimum repair. The Plan
03 owner reproduces each finding, repairs valid findings, reruns affected
focused gates, and obtains fresh approval from all three review scopes. Plan 05
may not begin until all verdicts approve.
