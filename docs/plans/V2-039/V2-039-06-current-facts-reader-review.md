# V2-039 Plan 06: Reader and Lock Review

## Purpose

Independently prove the Plan 05 API, query, lock, and concurrency behavior
before any V2-068 or operator adapter consumes them.

## Independent review split

After Plan 05 is committed, dispatch two read-only Luna reviewers at `xhigh`:

1. **Reader/failure reviewer:** tenant propagation, transaction ownership,
   current-version query, corrupt-row handling, safe errors, and exact contract.
2. **Concurrency reviewer:** advisory-lock namespace, parameterization,
   same-scope serialization, different-scope progress, transaction release,
   barriers, deadlines, cleanup, and the integration-only consumer seeder.

## Mandatory checks

- V2-039 is the sole reader and lock implementation owner.
- `NewPostgresReader` reuses `db.WithTenant`; no second tenant wrapper exists.
- `NewTransactionReader` neither opens nor ends a transaction and does not
  reset tenant context.
- The query has exact scope, descending version, and one-row semantics.
- No scheduled activation, cache, generic repository, or retry loop was added.
- Only V2-039 contains the advisory-lock SQL/key derivation.
- Same-scope concurrency is serialized; different-scope work is not globally
  locked; rollback releases the lock.
- The integration-tagged V2-039 test-support seeder validates facts, reuses
  `LockScope`, inserts one immutable revision, and is the only commercial SQL
  available to V2-068 consumer tests before Plan 09.
- Every Plan 05 command is runnable from its stated working directory.

Focused reproductions run through the worker only:

```sh
cd services/core
go test ./internal/commercialconfig -run '^(TestPostgresReader|TestTransactionReader|TestLockScope)$' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/commercialconfig -run '^(TestCurrentReaderIntegration|TestCommercialScopeLockIntegration)$' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/testsupport/commercialconfigtest -run '^TestSeedRevisionIntegration$' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -race -tags=integration -p=1 ./internal/commercialconfig -run '^TestCommercialScopeLockIntegration$' -count=1
```

All integration commands must fail if the dedicated cluster is absent or a
selected test skips.

## Verdict and repair loop

Each reviewer returns `APPROVE_PLAN_05` or `BLOCK_PLAN_05`. Blocks contain
reproduced P0-P2 defects and minimum remedies only. The owner confirms and
repairs valid findings, reruns affected gates, and repeats both independent
reviews. Plan 07 and Plan 09 remain blocked until both scopes approve.
