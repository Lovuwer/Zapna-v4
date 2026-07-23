# V2-039 Plan 05: Current Commercial Facts Reader

## Outcome and boundaries

Implement one read interface that returns the current immutable V2-039 facts
for an exact tenant/store/outlet scope. It must work either as a standalone
tenant transaction or bound to V2-068's already-open quote/admission
transaction. It does not calculate a fee, assess a minimum, mutate a revision,
open HTTP, or wire a runtime.

Plans 01-04 must be merged and review-clean.

Required skills: `writing-plans`, `codebase-design`, Ponytail `full`,
`domain-modeling`, `golang-database`, `golang-security`, `golang-testing`,
`zapna-paise-discipline`, `zapna-with-tenant`, and
`verification-before-completion`.

## Owned files

Create only:

- `services/core/internal/commercialconfig/reader.go`
- `services/core/internal/commercialconfig/reader_test.go`
- `services/core/internal/commercialconfig/reader_postgres.go`
- `services/core/internal/commercialconfig/reader_postgres_test.go`
- `services/core/internal/commercialconfig/reader_postgres_integration_test.go`

Do not modify Plan 01 facts, Plan 03 SQL, `orderroot`, V2-013, SQLC output, or
runtime wiring.

## Exact interface and constructors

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

- `NewPostgresReader(database db.Beginner) Reader`, which validates the query and
  calls the existing `db.WithTenant` using canonical tenant, request ID, and
  actor ID;
- `NewTransactionReader(tx db.Tx) Reader`, which runs the same private query on
  an already-open, tenant-scoped transaction.

If accepted local interfaces name the database/transaction types differently,
use those exact existing types without widening the public interface. The
transaction-bound constructor is the composition seam: V2-068 later acquires
its commercial advisory lock, then calls this reader in the same transaction.
V2-068 must not query the table directly.

`ReadCurrentQuery` requires non-empty bounded request/actor IDs for the
standalone reader. The transaction-bound reader still validates the scope but
does not reset transaction-local tenant context.

## Query and error behavior

Use one parameterized private query:

```sql
SELECT tenant_id, store_id, outlet_id, version,
       minimum_order_subtotal_paise, delivery_fee_paise,
       free_delivery_subtotal_threshold_paise, effective_at
FROM commerce_configuration_revision
WHERE tenant_id = $1 AND store_id = $2 AND outlet_id = $3
  AND effective_at <= statement_timestamp()
ORDER BY effective_at DESC, version DESC
LIMIT 1
```

Scan database `version` into `int64`, reject non-positive values, and convert to
`uint64` only after that check. Scan paise columns directly into their existing
signed `int64` alias. Call `Facts.Validate()` on the result.

Expose stable errors:

- `ErrInvalidReadCurrentQuery`;
- `ErrCommercialConfigurationNotFound`;
- `ErrInvalidStoredCommercialConfiguration`.

Wrap internal database errors for operators but never place scope IDs, paise
values, query text, or raw driver errors in a client-safe error. Missing
configuration and invalid stored facts fail closed. No outlet/tenant fallback,
cache, stale read, or default is allowed.

The reader does not retry `40001`, `40P01`, cancellation, connection failures,
or ambiguous errors. Standalone calls roll back through `db.WithTenant`.
Transaction-bound callers own rollback and same-key replay.

## Observability

Add no new metric. Existing database/RLS telemetry records bounded denial
outcomes. The reader may emit an existing structured dependency error category
without identifiers or values. V2-068 later owns quote/admission outcome
metrics and snapshots `Facts.Version`.

## RED/GREEN tasks

1. **RED — query validation.** Add table tests for invalid canonical scope,
   empty request ID, and empty actor ID. Expect typed errors before any fake
   database call. Implement one branch at a time.
2. **RED — deterministic current row.** Fake two effective revisions and one
   future revision. Assert exact SQL/arguments and that the highest version at
   the latest effective time is returned. Then implement the private query.
3. **RED — no row and corrupt row.** Assert `sql.ErrNoRows` maps to
   `ErrCommercialConfigurationNotFound`; an invalid scanned fact maps to
   `ErrInvalidStoredCommercialConfiguration`.
4. **RED — tenant transaction composition.** Prove the standalone constructor
   uses `db.WithTenant` once and transaction-local reader uses the supplied
   transaction without opening or committing another transaction.
5. **RED — real isolation.** In migrated Postgres, create two tenants/outlets
   and revisions. Under real `NOBYPASSRLS`, each reader returns only its exact
   scope. Missing tenant context, cross-tenant scope, and cross-outlet scope
   cannot return a row.
6. **RED — failure paths.** Cancel context before query and inject driver
   failure; assert no retry and exactly one rollback for standalone use.
7. **GREEN — negative architecture check.** Search this package for fee/minimum
   calculations, mutation SQL, caching, HTTP, promotion terms, and direct logs
   of values; expect none.

Use barriers only where a transaction-composition test needs synchronization;
never use sleeps.

## Verification and checkpoint

Run through `zapna-cloud-worker`:

```sh
go test ./services/core/internal/commercialconfig -run '^(TestReadCurrentQuery|TestPostgresReader|TestTransactionReader)$' -count=1
go test ./services/core/internal/commercialconfig -run '^TestPostgresReaderIntegration/' -count=1
go test ./services/core/internal/commercialconfig -count=1
go vet ./services/core/internal/commercialconfig
git diff --check
```

Expected: all exit 0, named tests pass, vet and diff are clean. Record each
command, exit code, summary, and worker artifact. Commit only owned files:

```sh
git commit -m "feat(v2-039): read current commercial facts"
```

Do not merge until Plan 06 has no valid P0-P2 finding.
