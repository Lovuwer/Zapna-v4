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
	ApprovedName       string
	ProductID          string
	CategoryID         string
	ListingID          string
}

// TrustedCatalogScope seals the existing CatalogScope at the transaction
// binder boundary. Its payload is immutable and request JSON cannot construct
// or replace it.
type TrustedCatalogScope struct {
	scope CatalogScope
}

type CatalogEntityKind string

const (
	CatalogEntityCategory CatalogEntityKind = "category"
	CatalogEntityProduct  CatalogEntityKind = "product"
	CatalogEntityListing  CatalogEntityKind = "listing"
	CatalogEntityStock    CatalogEntityKind = "stock"
)

// LockedAllocationFact is loaded by the V2-025 Postgres adapter only after
// locking both the binding and its allocation-registry row. The fields are
// copied into an opaque proof whose payload is not exported.
type LockedAllocationFact struct {
	BindingID      string
	BindingHash    string
	BindingVersion uint64
	EntityKind     CatalogEntityKind
	EntityID       string
}

type LockedAllocationProof struct {
	scopeDigest string
	factsDigest string
	facts       []LockedAllocationFact
}

type FrozenCatalogIdentitySet struct {
	IdentityBindingSetHash string
	Rows                   []FrozenCatalogIdentityRow
}

type FrozenCatalogIdentityRow struct {
	BindingID       string
	BindingHash     string
	BindingVersion  uint64
	ApprovedRowHash string
	Category        CatalogResolvedEntity
	Product         CatalogResolvedEntity
	Listing         CatalogResolvedEntity
	Stock           CatalogResolvedEntity
}

// ApplyIdentityVerification is opaque, transaction-owned, prepared-command
// bound, and single-use. Only RecheckFrozenIdentities can construct it.
type ApplyIdentityVerification struct {
	owner       *CatalogPublishTransaction
	inputHash   string
	scopeDigest string
	setHash     string
	rowsDigest  string
	consumed    bool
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
- On the first `create_new` resolution there is no allocation proof and V2-024
  allocates once. On every later pre-approval edit/replay, the trusted V2-025
  Postgres adapter locks the binding and the single allocation-registry row,
  then passes those facts to `SealLockedAllocations`. That constructor copies
  and canonicalizes the facts into `LockedAllocationProof`; its payload is
  unexported and cannot arrive in request JSON. V2-024 accepts a prior ID only
  when the proof scope, binding ID/hash/version, entity kind, and ID all match
  the current command. A missing, forged, stale, cross-binding, cross-kind, or
  cross-scope proof fails before allocation or catalog reads.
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

The trusted boundary is exact:

```go
func (store *PostgresStore) BindCatalogIdentity(
	ctx context.Context,
	tx coredb.Tx,
	scope CatalogScope,
) (*CatalogIdentityTransaction, error)

func (tx *CatalogIdentityTransaction) SealLockedAllocations(
	facts []LockedAllocationFact,
) (LockedAllocationProof, error)

func (tx *CatalogIdentityTransaction) Resolve(
	ctx context.Context,
	rows []CatalogRowIdentityRequest,
	prior LockedAllocationProof,
) ([]CatalogIdentityResolution, error)
```

The binder compares `CatalogScope` obtained from the already authorized,
locked run with the V2-004 transaction tenant and locks that outlet before
returning a transaction object containing `TrustedCatalogScope`. There is no
exported trusted-scope constructor, no scope field in
`CatalogRowIdentityRequest` or `CatalogPublishCommand`, and no method that
accepts a second scope after binding. Tests compile hostile JSON-facing
commands that try to inject tenant/store/outlet, allocation UUID, proof bytes,
binding hash, or binding version and prove none can reach this contract.

`BindCatalogIdentity` first checks `ctx.Err()`, then validates the complete
scope, verifies that the
transaction's tenant equals `scope.TenantID`, executes
`LockCatalogPublishScope` for the exact tenant/store/outlet, and verifies the
returned outlet coordinate before it constructs or returns the transaction
capability. Malformed scope returns `ErrCatalogIdentityInvalidScope`;
transaction-tenant mismatch, absent/wrong-store/wrong-outlet scope, and a
lock result that does not equal the requested outlet return the concealed
`ErrCatalogIdentityScopeNotFound`; lock/query/cancellation failures propagate
without translation. Every error returns a nil capability and occurs before
existing-identity reads, proof sealing, absence checks, or UUID allocation.
Hostile tests assert exact call traces and zero allocator calls for each
tenant/store/outlet mismatch and malicious lock result.

An already-cancelled/deadline-exceeded context returns `(nil, ctx.Err())`
before scope validation, scope locking, transaction identity allocation, or
capability construction. Cancellation while `LockCatalogPublishScope` is
blocked returns `(nil, ctx.Err())` after that query unwinds and before any
identity read, proof sealer, UUID factory, or capability allocation. Tests use
channels/barriers, never sleeps, and assert the exact zero-work traces.

### Plan 14 executable apply-time interface augmentation

Plan 16 owns this narrow, typed amendment to accepted Plan 14 Task 4; Plan 14
is not edited. The existing `CatalogPublishTransaction` must expose:

```go
type CatalogPublishCommand struct {
	SourceImportRunID      string
	ApprovedEvidenceRef    string
	ApprovedEvidenceHash   string
	ApprovedByActorID      string
	ApprovedAt             time.Time
	ReceiptKeyHash         string
	ApplyLedgerID          string
	IdentityBindingSetHash string
	FrozenIdentities       FrozenCatalogIdentitySet
	Rows                   []PublishApplyRow
}

func (store *PostgresStore) BindCatalogPublish(
	ctx context.Context,
	tx coredb.Tx,
	scope CatalogScope,
) (*CatalogPublishTransaction, error)

func (tx *CatalogPublishTransaction) RecheckFrozenIdentities(
	ctx context.Context,
	prepared *PreparedCatalogPublish,
) (*ApplyIdentityVerification, error)

func (tx *CatalogPublishTransaction) ApplyCatalog(
	ctx context.Context,
	prepared *PreparedCatalogPublish,
	verified *ApplyIdentityVerification,
) error
```

`Prepare` rejects a V2-025 command unless the set hash is canonical, equals
`FrozenIdentities.IdentityBindingSetHash`, and the sorted frozen rows map
one-for-one to publish rows. `RecheckFrozenIdentities` runs inside the same
transaction after `Prepare`, locks the scope and exact category, product,
listing, and stock coordinates in the order below, then re-reads and compares:

- binding ID/hash/version and approved-row hash;
- every disposition, resolved ID, relationship ID, expected state hash,
  expected version, and rename intent;
- the complete canonical `IdentityBindingSetHash`;
- `existing` presence and `create_new` absence;
- category/product current display name: `preserve` requires exact equality,
  while `rename_to_approved_display` requires the frozen approved name to
  differ and authorizes only that rename.

The returned token binds the transaction instance, prepared input hash,
trusted scope digest, set hash, and frozen-row digest. `ApplyCatalog` rejects
nil, foreign-transaction, foreign-command, stale, or already consumed tokens,
marks the valid token consumed before the first upsert, and performs no
identity inference. This guarantees lock/recheck before category, product,
listing, or stock upsert.

Plan 16 removes `Scope PublishApplyScope` from `CatalogPublishCommand`.
`Prepare` reads only the binder's immutable `TrustedCatalogScope`; the caller
cannot swap scope between bind, prepare, recheck, and finalize. The Plan 14
legacy adapter is changed to bind its already authorized scope before building
the scope-free command.

`BindCatalogPublish` has the same context contract as the identity binder:
already-cancelled/deadline-exceeded contexts fail before the scope lock or
transaction/capability identity exists; cancellation during the scope query
returns `(nil, ctx.Err())` before `Prepare` can be called. Barrier tests assert
no prepared command, ledger ID allocation, catalog identity read, or upsert
capability escapes either cancellation point.

The legacy non-import publisher remains compatible: `ApplyLedgerID == ""`
requires both identity fields empty and uses a catalog-owned
`RecheckLegacyPublishIdentities` token built from the already validated Plan
14 request. `ApplyLedgerID != ""` requires the complete V2-025 frozen set.
There is no partially populated mode.

`SealLockedAllocations` is callable only on the bound transaction after the
adapter's generated `LockCatalogIdentityAllocationsForProof` query returns.
The implementation records the transaction identity in the MAC/domain digest,
copies the normalized facts, and exposes no decoder or public payload fields.
A static call-site test permits the method only in
`catalogimport/postgres.go`; service, handler, fixture, and JSON packages
cannot construct it.

### Receipt and canonical hash agreement

`IdentityBindingSetHash` is a first-class field in
`CatalogPublishCommand`, `PreparedCatalogPublish`, `PublishApplyResponse`,
`InsertCatalogPublishLedgerParams`, and the recovered/final receipt model.
For V2-025 commands, `catalogPublishInputHash` includes the canonical set hash
and frozen-row digest after scope, source run, approval evidence, and apply
ledger ID. Legacy commands with an empty apply ledger and empty identity
fields retain their prior canonical input bytes.

`Finalize` rechecks the prepared command/set hash, writes
`catalog_publish_ledger.identity_binding_set_hash`, returns it in the receipt,
and refuses a recovered or existing receipt whose apply-ledger ID, publish
ledger ID, input hash, or identity-set hash differs. The V2-025 apply ledger/
stored response/recovery agreement is therefore typed, not prose: all four
values must be exactly equal or recovery returns the stable repair-required
classification without republishing.

### Forward-only V2-024 receipt migration prerequisite

Plan 16, not Plan 08, owns the additive receipt column required by its SQLC
and runtime contract. The tracked-ref planning scan at
`7603d50ca60825fbb8ddc9abaf523550d5a768f2` found only
`202607090024_v2_024_catalog_core.sql` and
`202607290024_v2_024_catalog_kind_primary_image_state.sql` across available
local/remote refs; the worktree inventory was captured separately. Therefore
the provisional next candidate is:

`services/core/migrations/202608010024_v2_024_catalog_publish_identity_receipt.sql`

This planning scan does not reserve the filename. Before creating SQL and
again before merge, the V2-024 migration owner must fetch/prune refs; scan all
refs, worktrees, tracked/untracked files, and the coordinator registry; query
every declared environment migration ledger/checksum; and select the next
coordinator-approved V2-024 identifier if any collision exists. An applied
identifier is immutable and blocks reuse.

The migration adds nullable legacy-safe
`catalog_publish_ledger.identity_binding_set_hash` and the named check
`catalog_publish_ledger_identity_binding_set_hash_shape_check`:

```sql
CONSTRAINT catalog_publish_ledger_identity_binding_set_hash_shape_check CHECK (
  identity_binding_set_hash IS NULL
  OR (
    identity_binding_set_hash IS NOT NULL
    AND identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$'
  )
)
```

It also installs
`catalog_publish_ledger_require_identity_binding_hash()` as a `BEFORE INSERT`
trigger: `apply_ledger_id IS NOT NULL` requires a canonical identity hash;
legacy linked rows already present at migration time may remain `NULL` and
are classified repair-required by recovery. The existing receipt immutability
trigger is extended so the hash cannot be cleared or changed. Tests cover
legacy unlinked/linked rows, new unlinked empty receipts, new linked missing/
empty/malformed/canonical values, update clear/change attempts, recovery
classification, rollback, RLS, and both clean-head and pre-migration-head
application.

The insert trigger uses an explicit `IS NULL` rejection before the regex; SQL
three-valued logic must not allow a linked receipt with a null hash. Schema
tests insert `apply_ledger_id IS NOT NULL` with hash `NULL` and require a
constraint/trigger error, then repeat empty, malformed, and canonical cases.

```sql
IF NEW.apply_ledger_id IS NOT NULL
   AND (
     NEW.identity_binding_set_hash IS NULL
     OR NOT (
       NEW.identity_binding_set_hash IS NOT NULL
       AND NEW.identity_binding_set_hash ~ '^sha256:[0-9a-f]{64}$'
     )
   )
THEN
  RAISE EXCEPTION 'catalog publish identity binding hash required'
    USING ERRCODE = '23514';
END IF;
```

```sql
CREATE TRIGGER catalog_publish_ledger_identity_binding_hash_insert_trigger
BEFORE INSERT ON public.catalog_publish_ledger
FOR EACH ROW
EXECUTE FUNCTION
  public.catalog_publish_ledger_require_identity_binding_hash();

CREATE TRIGGER catalog_publish_ledger_identity_binding_hash_update_trigger
BEFORE UPDATE OF identity_binding_set_hash
ON public.catalog_publish_ledger
FOR EACH ROW
EXECUTE FUNCTION
  public.catalog_publish_ledger_forbid_identity_binding_hash_change();
```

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
3. validate the sealed prior-allocation proof against the bound scope and
   command binding ID/hash/version; the V2-025 caller already holds its
   binding/registry locks in their declared order;
4. lock selected existing categories by ascending UUID;
5. lock selected existing products by ascending UUID;
6. lock selected existing listings by ascending UUID;
7. lock selected existing stock snapshots by ascending listing UUID, then
   stock UUID;
8. re-read relationships, compute state hashes, and compare every expected
   hash/version/rename intent;
9. allocate distinct UUIDv4 values for valid `create_new` entities, rejecting
   invalid/non-v4/duplicate allocator output;
10. prove each allocated coordinate is absent in the same locked scope;
11. return defensive-copy resolutions to the caller.

Apply-time order is the same catalog lock order. It additionally verifies the
frozen set and creates `ApplyIdentityVerification` before the first upsert.
The token is required by `ApplyCatalog`; calling `ApplyCatalog` before the
recheck is impossible through the typed interface and fails closed in tests.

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
- Modify `services/core/internal/catalog/publish_transaction.go`.
- Modify `services/core/internal/catalog/publish_transaction_test.go`.
- Modify `services/core/internal/catalog/publish_models.go`.
- Modify `services/core/internal/catalog/publish.go`.
- Modify `services/core/internal/catalog/publish_test.go`.
- Create the coordinator-approved successor to provisional
  `services/core/migrations/202608010024_v2_024_catalog_publish_identity_receipt.sql`.
- Modify `services/core/internal/db/queries/v2_024_catalog.sql`.
- Modify `services/core/internal/db/queries_v2_024.go`.
- Modify `services/core/internal/db/v2_024_catalog_queries_test.go`.
- Regenerate `services/core/internal/db/v2024sqlc/v2_024_catalog.sql.go`.
- Regenerate `services/core/internal/db/v2024sqlc/models.go` only if sqlc
  changes it.
- Modify
  `docs/release/production-readiness/v2-024/reviews/11-catalog-kind-primary-image-persistence-runtime/sqlc-module-verification.json`.

Plan 16 exclusively owns the V2-024 receipt migration, column, check, trigger,
Go/query semantics, generated code, and SQLC evidence update for
`catalog_publish_ledger.identity_binding_set_hash`. Plan 08 consumes that
reviewed prerequisite and must not add or alter the receipt column. No applied
migration, V2-068 file, route, OpenAPI, generated client, central runtime, or
legacy HTTP behavior is owned.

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

- [ ] Complete and record the V2-024 all-ref/worktree/untracked/coordinator/
  environment migration audit, then create only the approved forward
  successor to the provisional receipt migration. Add RED schema/trigger
  tests for every legacy/new insert and immutable-update case specified above.
- [ ] Add query-shape tests proving full tenant/store/outlet predicates,
  `FOR UPDATE`, stable entity ordering, and no barcode/SKU/name predicates.
- [ ] Add focused SQLC queries for exact-ID category, product, listing, and
  stock lock/read operations. Reuse `LockCatalogPublishScope`; do not add a
  second scope lock or handwritten SQL.
- [ ] Run the exact repository-pinned generation/drift command
  `corepack pnpm db:v2-024:sqlc:verify`. Then set `V2024_SOURCE_HEAD` to the
  exact immutable candidate SHA, refresh the
  source-hash claims in
  `docs/release/production-readiness/v2-024/reviews/11-catalog-kind-primary-image-persistence-runtime/sqlc-module-verification.json`,
  and run the evidence form
  `corepack pnpm db:v2-024:sqlc:verify -- --evidence`.
- [ ] The reviewed source inventory is exactly
  `services/core/sqlc.v2_024.yaml`,
  `services/core/internal/db/queries/v2_024_catalog.sql`, the migration
  directory consumed by that config, and the evidence manifest inputs. The
  generated inventory is exactly
  `services/core/internal/db/v2024sqlc/db.go`,
  `services/core/internal/db/v2024sqlc/models.go`, and
  `services/core/internal/db/v2024sqlc/v2_024_catalog.sql.go`; the only
  handwritten adapter allowed to import that package is
  `services/core/internal/db/queries_v2_024.go`.
- [ ] Run the same pinned command twice at the same source head and require
  `git diff --exit-code --` over the generated inventory, adapter, config,
  query, and evidence manifest after the second run. Record the exact source
  head, command, pinned sqlc image digest printed by the verifier, inventory,
  exit code, and zero-diff result.
- [ ] The Task 2 changed-path gate must include the approved V2-024 migration
  and
  `docs/release/production-readiness/v2-024/reviews/11-catalog-kind-primary-image-persistence-runtime/sqlc-module-verification.json`;
  omission of either path fails the checkpoint.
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
- [ ] Add malicious-boundary tests for request-injected scope/proof/allocation
  fields, cross-tenant/store/outlet proof, wrong binding ID/hash/version,
  cross-kind allocation reuse, stale proof, and a proof copied between
  transactions. Every case fails before allocator or catalog mutation.
- [ ] Add binder tests for malformed scope, transaction-tenant mismatch,
  missing/wrong store or outlet, forged lock result, query failure, and
  cancellation. Require `(nil, error)`, the stable error mapping above, one
  scope-lock attempt where applicable, zero identity reads, and zero UUID
  allocations.
- [ ] For both `BindCatalogIdentity` and `BindCatalogPublish`, add exact
  already-cancelled, already-deadline-exceeded, and barrier-controlled
  mid-scope-query cancellation tests. Assert `(nil, ctx.Err())` and prove no
  capability/transaction identity, proof sealer, prepared command, ledger ID,
  identity read, allocator call, or mutation becomes reachable.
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

## Task 4: Recheck frozen identities before Plan 14 upserts

- [ ] Add RED tests around `publish_transaction.go` proving V2-025 commands
  require `IdentityBindingSetHash` and exact frozen rows, the canonical input
  hash changes when any identity fact changes, and the prepared/final/recovered
  receipt carries the same hash.
- [ ] Implement `RecheckFrozenIdentities` and the opaque single-use
  `ApplyIdentityVerification`; change `ApplyCatalog` to require it. Test
  lock-before-upsert traces and nil/foreign/stale/reused-token rejection.
- [ ] Cover missing/extra/reordered rows, binding ID/hash/version mismatch,
  relationship drift, expected-state hash/version drift, rename preserve/
  execute drift, occupied create-new coordinates, set-hash mismatch, receipt
  mismatch, and legacy empty/empty compatibility.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/catalog -run '^TestCatalogPublish.*(FrozenIdentity|BindingSetHash|Recheck|Receipt|Legacy)' -count=1
go test -race ./internal/catalog -run '^TestCatalogPublish.*(FrozenIdentity|Recheck|Concurrent)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Commit as
  `feat(v2-024): recheck frozen identities before publish`.

## Task 5: Prove live scope, concurrency, and rollback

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

## Task 6: Checkpoint and independent review

- [ ] Run Plan 16 focused unit, race, vet, SQLC drift, and integration gates
  once at the immutable candidate.
- [ ] Run `git diff --check` locally and verify the changed-path manifest
  contains only Plan 16 owned files and includes the approved V2-024 migration
  plus the SQLC evidence JSON.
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
