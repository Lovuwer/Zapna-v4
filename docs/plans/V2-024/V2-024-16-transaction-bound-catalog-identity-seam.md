# V2-024 Catalog Identity Validation And Allocation Seam Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`,
> `test-driven-development`, `verification-before-completion`, and
> `zapna-cloud-worker`. Use Ponytail at `full`.

**Goal:** Add the missing transaction-bound V2-024 authority that validates
explicit existing catalog identities and allocates new catalog UUIDs before a
V2-025 approval is frozen.

**Architecture:** The caller owns one existing tenant transaction. V2-024
binds a narrow identity capability to that transaction, locks the catalog
scope and exact selected rows, validates explicit relationships and stale
facts, and allocates UUIDv4 identifiers for explicit `create_new` choices.
It performs no catalog publication and returns immutable facts for V2-025 to
persist in the same transaction.

**Tech Stack:** Go 1.26.4, pgx v5, sqlc v1.29.0, PostgreSQL 16.8, V2-004
`coredb.Tx`/`WithTenant`, and `github.com/google/uuid`.

---

## Planning baseline

- Docs-only planning base:
  `322f30acfcaf2b2a248edda8cfe21adb2cc8a062`.
- Before implementation, prove this commit and the review-clean Plan 14/15
  implementation checkpoint are ancestors of the selected base.
- If V2-024 catalog schema/query/seam authority changed, stop and update Plans
  16-17 before editing production files.

## Authority correction and execution order

This append-only plan augments V2-024 Plan 14 Task 4. Plan 14's reference to
"existing publication/product identity locks and scoped uniqueness" is not an
executable identity-resolution contract: the accepted publisher locks only
caller-supplied UUIDs, while barcode and local SKU are intentionally
non-unique warning facts.

Plan 16 and independent Plan 17 must be review-clean and merged before
V2-025 Plan 08 or Plan 04 starts or resumes. Do not rewrite Plans 01-15.

V2-024 owns:

- exact catalog identity validation and relationship checks;
- catalog-scope and existing-row lock order;
- UUIDv4 allocation for explicit `create_new` choices;
- canonical persisted-state hashes and resolver version.

V2-025 owns:

- the operator's explicit identity choices;
- same-transaction persistence of returned bindings;
- binding-set hashing, approval freezing, idempotency response, and apply.

V2-004 owns the transaction and idempotency primitives. V2-033 staged-row IDs
remain source lineage only. V2-068 consumes the final listing/stock IDs only
after catalog application. V2-050 owns any public route or generated contract.

## Non-negotiable contract

Every accepted V2-025 row supplies an explicit choice for category, product,
listing, and stock:

```go
type CatalogIdentityDisposition string

const (
	CatalogIdentityExisting  CatalogIdentityDisposition = "existing"
	CatalogIdentityCreateNew CatalogIdentityDisposition = "create_new"
)

type CatalogRenameIntent string

const (
	CatalogRenamePreserve          CatalogRenameIntent = "preserve"
	CatalogRenameToApprovedDisplay CatalogRenameIntent = "rename_to_approved_display"
	CatalogRenameNotApplicable     CatalogRenameIntent = "not_applicable"
)

type CatalogEntityIdentityRequest struct {
	Disposition        CatalogIdentityDisposition
	SelectedID         string
	PriorAllocatedID   string
	ExpectedVersion    uint64
	RenameIntent       CatalogRenameIntent
	ApprovedName       string
}

type CatalogRowIdentityRequest struct {
	BindingRowID string
	Category     CatalogEntityIdentityRequest
	Product      CatalogEntityIdentityRequest
	Listing      CatalogEntityIdentityRequest
	Stock        CatalogEntityIdentityRequest
}

type CatalogIdentityResolution struct {
	BindingRowID string
	CategoryID   string
	ProductID    string
	ListingID    string
	StockID      string
	Category     CatalogResolvedEntity
	Product      CatalogResolvedEntity
	Listing      CatalogResolvedEntity
	Stock        CatalogResolvedEntity
	ResolverVersion string
}

type CatalogResolvedEntity struct {
	Disposition       CatalogIdentityDisposition
	EntityID           string
	ExpectedStateHash  string
	ExpectedVersion    uint64
	RenameIntent       CatalogRenameIntent
	ProductID          string
	CategoryID         string
	ListingID          string
}
```

The implementation may use focused entity-specific internal structs, but the
observable semantics are exact:

- `existing` requires a canonical selected UUID and the current expected
  version when the entity has a version (`listing` and `stock_snapshot`).
  Category/product use version `0` because their accepted schema has no
  version column. V2-024 computes and returns every canonical expected state
  hash under the locks; callers never calculate catalog state hashes.
- `create_new` requires no selected ID, expected version `0`, and rename
  intent `not_applicable`. Its resolved expected state hash is the canonical
  domain-separated absent-state hash for the allocated coordinate.
- On the first `create_new` resolution, `PriorAllocatedID` is empty and V2-024
  allocates once. On every later pre-approval edit/replay, V2-025 supplies the
  immutable prior UUIDv4; V2-024 validates scope/absence and reuses it without
  invoking the allocator. A caller cannot supply an arbitrary prior ID unless
  V2-025 proved it came from the locked binding row.
- Category/product `existing` requires explicit `preserve` or
  `rename_to_approved_display`. A changed approved display name with
  `preserve`, or an unchanged name with rename intent, fails closed.
- Listing and stock rename intent is always `not_applicable`.
- Product/category/listing/stock relationships are explicit and validated:
  an existing listing must reference the selected existing product/category;
  an existing stock row must reference the selected listing; a new stock row
  must accompany a new listing; a new listing may reference explicitly
  selected existing or newly allocated product/category identities.
- Barcode, local SKU, category hint, display-name similarity, staged-row ID,
  Gemini output, and source order are never lookup or auto-match keys.
- Every independent `create_new` entity receives a distinct UUIDv4. IDs are
  never derived from source facts. No UUID is reused across entity kinds.
- Once a resolution is durable or returned through a committed idempotent
  response, replay and ambiguous-commit recovery reuse it and never invoke the
  allocator. A transaction proven to have rolled back exposed no durable
  identity; a fresh attempt may allocate new UUIDs.
- `ResolverVersion` is the closed value
  `zapna.catalog.identity-resolver.v1`.

V2-024 computes state hashes with length-prefixed canonical fields and
domain-separated prefixes:

- `zapna.catalog.identity.category-state.v1`;
- `zapna.catalog.identity.product-state.v1`;
- `zapna.catalog.identity.listing-state.v1`;
- `zapna.catalog.identity.stock-state.v1`.

The hashes include tenant/store/outlet, entity ID, relationships, every
publish-relevant field, and version where present. They exclude timestamps,
barcode/SKU lookup behavior, request IDs, actors, and source material.

## Exact transaction and lock order

The new capability accepts `coredb.Tx` only through the existing catalog
persistence binder and starts, commits, and rolls back no transaction:

1. validate and normalize the complete request before queries or allocation;
2. lock the V2-024 outlet publication scope;
3. lock selected existing categories by ascending UUID;
4. lock selected existing products by ascending UUID;
5. lock selected existing listings by ascending UUID;
6. lock selected existing stock snapshots by ascending listing UUID, then
   stock UUID;
7. re-read relationships, compute state hashes, and compare every expected
   hash/version/rename intent;
8. allocate distinct UUIDv4 values for valid `create_new` entities, rejecting
   invalid/non-v4/duplicate allocator output;
9. prove each allocated coordinate is absent in the same locked scope;
10. return defensive-copy resolutions to the caller.

Same-ID validation requests serialize on the same scope/entity locks. Two
read-only validations may freeze the same unchanged state; a request whose
expected version became stale behind a catalog writer fails with the stable
concurrent-change error and no partial resolution. Later apply rechecks the
frozen hashes/versions, so two approvals for the same identity cannot both
apply stale state. Different `create_new` requests receive distinct IDs. This
seam writes no category, product, listing, stock, receipt, audit, approval, or
binding row.

## Owned files

- Create `services/core/internal/catalog/identity.go`.
- Create `services/core/internal/catalog/identity_test.go`.
- Create `services/core/internal/catalog/identity_transaction.go`.
- Create `services/core/internal/catalog/identity_transaction_test.go`.
- Modify `services/core/internal/catalog/postgres_store.go`.
- Modify `services/core/internal/catalog/postgres_store_integration_test.go`.
- Modify `services/core/internal/db/queries/v2_024_catalog.sql`.
- Modify `services/core/internal/db/queries_v2_024.go`.
- Regenerate `services/core/internal/db/v2024sqlc/v2_024_catalog.sql.go`.
- Regenerate `services/core/internal/db/v2024sqlc/models.go` only if sqlc
  changes it.

No migration, V2-025 file, V2-068 file, route, OpenAPI, generated client,
central runtime, or legacy HTTP behavior is owned.

## Task 1: Freeze pure identity validation

- [ ] Add table-driven failing tests for every disposition/rename combination,
  malformed UUID/hash/version, invalid relationship, duplicate row/entity ID,
  and forbidden inference input.
- [ ] Run RED through the cloud worker:

```powershell
Push-Location services/core
go test ./internal/catalog -run '^TestCatalogIdentity(Request|Relationship|Rename|Hash)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw 'identity contract tests must fail before implementation' }
```

- [ ] Implement the closed types, normalization, relationship validation, and
  canonical state-hash helpers. The request type contains no barcode, local
  SKU, category hint, source row, or matching callback.
- [ ] Run the same selection and require all tests to pass.
- [ ] Commit only pure domain/test files as
  `feat(v2-024): define explicit catalog identity contract`.

## Task 2: Add generated lock/read queries

- [ ] Add query-shape tests proving full tenant/store/outlet predicates,
  `FOR UPDATE`, stable entity ordering, and no barcode/SKU/name predicates.
- [ ] Add focused SQLC queries for exact-ID category, product, listing, and
  stock lock/read operations. Reuse `LockCatalogPublishScope`; do not add a
  second scope lock or handwritten SQL.
- [ ] Generate twice with the repository-pinned sqlc workflow and require the
  second generation to produce no diff.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/db ./internal/catalog -run '^Test.*CatalogIdentity.*(Query|Lock|Hash)' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go vet ./internal/catalog ./internal/db
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Commit query/generated changes as
  `feat(v2-024): add exact catalog identity locks`.

## Task 3: Bind allocation to the caller transaction

- [ ] Write failing transaction tests using an injected UUID factory. Assert
  the exact lock trace, zero allocation before validation, one allocation per
  `create_new` entity, defensive-copy output, and no nested `WithTenant`.
- [ ] Implement the narrow transaction-bound resolver. Do not export
  `pgx.Tx`, query interfaces, a pool, or callbacks that can write catalog
  state.
- [ ] Add rollback injection after each lock/allocation/absence-check boundary;
  assert zero durable catalog effects and response suppression.
- [ ] Add barrier-controlled same-ID/catalog-writer and distinct-create tests
  with no sleeps. Unchanged read-only same-ID validations return the same
  state facts in lock order; a validation stale behind a catalog writer fails.
  Distinct creates return different UUIDv4 values in both arrival orders.
- [ ] Run focused unit/race gates:

```powershell
Push-Location services/core
go test ./internal/catalog -run '^TestCatalogIdentity(Transaction|Allocation|Concurrent|Rollback)' -count=1
go test -race ./internal/catalog -run '^TestCatalogIdentity(Concurrent|Allocation)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Commit as
  `feat(v2-024): expose transaction-bound identity allocation`.

## Task 4: Prove live scope, concurrency, and rollback

- [ ] Request the coordinator's exclusive database lease before creating any
  database/container resource.
- [ ] From a fresh migrated database, test canonical existing selection,
  explicit rename, stale hash/version, wrong relationship, wrong tenant/store/
  outlet concealment, distinct create IDs, same-ID barriers, cancellation,
  and rollback at every boundary.
- [ ] Verify runtime grants can execute only the generated operations and that
  RLS remains forced on every catalog table read.
- [ ] Run serially through the cloud worker:

```powershell
Push-Location services/core
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -tags=integration -p=1 -count=1 -v ./internal/catalog ./internal/db -run '^Test.*CatalogIdentity.*Integration$'
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Record source SHA, exact command, exit, selected/pass/fail/skip counts,
  duration, database identity, cleanup result, and artifact path. Release the
  lease even on failure.

## Task 5: Checkpoint and independent review

- [ ] Run Plan 16 focused unit, race, vet, SQLC drift, and integration gates
  once at the immutable candidate.
- [ ] Run `git diff --check` locally and verify the changed-path manifest
  contains only Plan 16 owned files.
- [ ] Commit the verified checkpoint as
  `feat(v2-024): add catalog identity allocation seam`.
- [ ] Stop for Plan 17. The implementation owner cannot review or approve its
  own work.

## Foundation Usage Evidence

- Owning slice: V2-024 canonical catalog identity.
- API/runtime/RLS/idempotency owner: V2-004.
- Auth/capability/audit owner: V2-026; this deep seam exposes no action.
- OpenAPI/generated-client owner: V2-050; no public contract changes here.
- Staged-row lineage: V2-033; never an identity authority.
- Stock-account owner: V2-068; not imported or called here.
- Forbidden/deferred: V2-048, live POS/ERP, global dedup, AI matching,
  barcode/SKU/category-hint inference, internal HTTP, nested transactions.
- Existing foundation extended: V2-024 transaction-bound catalog binder and
  generated catalog queries.
- New foundation introduced: No.

## Stop boundary

Stop after Plan 17 approves the bounded seam. Do not persist V2-025 bindings,
approve or apply an import, publish catalog/stock rows, add routes/contracts,
or claim production readiness.
