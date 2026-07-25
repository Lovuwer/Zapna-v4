# V2-039 Plan 05: Current-Facts Reader and Commercial Scope Lock

## Purpose

Add the smallest V2-039-owned PostgreSQL read and serialization seam needed by
quote, admission, and activation consumers. V2-039 owns both the current-facts
query and the commercial scope lock; consumers only choose where to acquire
that lock inside their own transaction.

## Prerequisites

- Plans 01-04 are complete and review-clean.
- The Plan 03 migration is applied through the accepted V2-004 authority.

## Owned files

- `services/core/internal/commercialconfig/reader.go`
- `services/core/internal/commercialconfig/reader_test.go`
- `services/core/internal/commercialconfig/reader_postgres.go`
- `services/core/internal/commercialconfig/reader_postgres_test.go`
- `services/core/internal/commercialconfig/reader_postgres_integration_test.go`
- `services/core/internal/commercialconfig/lock.go`
- `services/core/internal/commercialconfig/lock_test.go`
- `services/core/internal/commercialconfig/lock_postgres_integration_test.go`
- `services/core/internal/testsupport/commercialconfigtest/seed_integration.go`
- `services/core/internal/testsupport/commercialconfigtest/seed_integration_test.go`

Do not add a factory, generic repository, cache, scheduler, metrics framework,
HTTP surface, generated contract, or direct V2-068 dependency.

The two `commercialconfigtest` files carry `//go:build integration`. They are
the sole pre-activation consumer seeding seam and never compile into normal
unit-test or production builds.

## Contract

Define:

```go
type ReadCurrentQuery struct {
    Scope     tenantscope.Scope
    RequestID string
    ActorID   string
}

type Reader interface {
    ReadCurrent(context.Context, ReadCurrentQuery) (Facts, error)
}
```

Provide:

- `NewPostgresReader(database db.Beginner) Reader` for standalone reads. It
  validates the query and executes inside `db.WithTenant`.
- `NewTransactionReader(tx db.Tx) Reader` for an existing tenant-scoped
  transaction. It validates and queries on that transaction without beginning,
  committing, rolling back, or changing tenant context.
- `LockScope(ctx context.Context, tx db.Tx, scope tenantscope.Scope) error`.
  It validates the canonical scope and acquires one transaction-scoped
  PostgreSQL advisory lock.

The lock key implementation stays private to V2-039. Use a single
parameterized SQL expression over the three canonical UUID strings and one
fixed V2-039 namespace seed, then call `pg_advisory_xact_lock`. Callers must
not compute a key, copy SQL, or acquire a second commercial lock. A theoretical
hash collision may serialize unrelated scopes but must never allow concurrent
work for the same scope.

## Integration-only consumer seed

Expose only:

```go
func SeedRevision(
    context.Context,
    db.Beginner,
    commercialconfig.Facts,
) error
```

from the integration-tagged `internal/testsupport/commercialconfigtest`
package. It validates the exact Plan 01 facts, enters `db.WithTenant`, calls
V2-039 `LockScope`, and inserts that immutable revision with one fixed bounded
test actor. It fails on duplicates and never updates, retries, allocates a
version, reads environment credentials, or exposes SQL to the caller.

This direct insert exists only to prepare real consumer integration tests
before Plan 09's authorized writer exists. V2-068 tests may call this helper;
they may not contain commercial-table SQL or a second seeder.

## Reader behavior

Query the V2-039 table by the full canonical scope, ordered by `version DESC`,
with `LIMIT 1`. There is no `effective_at` predicate or scheduled-future row.

- Return the exact stored `Facts`, including its `int64` version.
- Map no row to one stable domain error.
- Treat invalid scope, nonpositive version, negative amounts, or
  `free_delivery_threshold_paise < minimum_order_subtotal_paise` as corruption
  and fail closed.
- Wrap errors with operation and request correlation only; do not log fact
  values or raw SQL parameters.

## Tests

Write focused tests before implementation:

1. standalone reader sets tenant context through `db.WithTenant`;
2. transaction reader uses the supplied transaction and never owns it;
3. exact scope and descending-version query return the latest row;
4. missing, invalid, and corrupt rows fail with stable safe errors;
5. same-scope locks on two real connections block until the first transaction
   ends;
6. different scopes can progress independently;
7. commit and rollback both release the lock.
8. the integration-only seeder rejects invalid facts, uses the V2-039 lock,
   inserts exactly one scoped revision, and fails on duplicate/cross-tenant
   attempts.

Concurrency tests use explicit barriers, bounded contexts, and cleanup. They
must not use sleeps as proof of ordering.

## Implementation order

1. Add failing contract and validation tests.
2. Add the minimum reader contract and stable errors.
3. Add failing PostgreSQL query tests, then the standalone and transaction
   constructors.
4. Add failing real-connection lock tests.
5. Add the single private lock-key SQL expression and `LockScope`.
6. Add the integration-tagged V2-039-owned seeder and its focused tests.
7. Run focused verification and commit only the owned files.

## Focused verification

Run Go and pnpm commands only through `zapna-cloud-worker`:

```sh
cd services/core
go test ./internal/commercialconfig -run '^(TestPostgresReader|TestTransactionReader|TestLockScope)' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/commercialconfig -run '^(TestCurrentReaderIntegration|TestCommercialScopeLockIntegration)$' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/testsupport/commercialconfigtest -run '^TestSeedRevisionIntegration$' -count=1
go vet ./internal/commercialconfig
cd ../..
corepack pnpm repo:spec
corepack pnpm repo:docs
```

Run locally:

```sh
git diff --check
```

Record every command, exit code, and relevant summary. Stop if the migration,
database fixture, or worker is unavailable. The integration command must fail
if the dedicated cluster is absent or either selected test skips.
