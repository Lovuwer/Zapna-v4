# V2-024 Plan 20: Empty-Catalog Independent Identity Proof

## Goal

Extend the accepted V2-024 transaction-bound identity authority with one
sealed proof that a tenant/store/outlet catalog scope is empty and one resolver
entry point for an explicitly confirmed initial-catalog import.

This is a narrow foundation prerequisite for V2-025 Plan 14. It does not add a
public route, migration, catalog writer, matching rule, grouping rule, or
publish authority.

## Module decision and authority

**Decision: extend `core.catalog`.**

- V2-024 owns the publication-scope lock, catalog identity facts, UUID
  allocation, and the sealed proof.
- V2-025 owns the operator decision, binding/allocation persistence,
  idempotency, approval, and later apply.
- V2-004 owns the caller transaction and RLS boundary.
- The proof is usable only by the exact `CatalogIdentityTransaction` that
  created it and only while that transaction remains open.

No V2-025 package may construct, copy, deserialize, or weaken the proof.

## Frozen seam

Add an opaque `EmptyCatalogScopeProof` whose owner, trusted scope digest,
transaction binding, and completion state are private to `core.catalog`.

Expose only:

```go
func (tx *CatalogIdentityTransaction) ProveEmptyScope(
    context.Context,
) (*EmptyCatalogScopeProof, error)

func (tx *CatalogIdentityTransaction) ResolveIndependentNew(
    context.Context,
    []CatalogRowIdentityRequest,
    *EmptyCatalogScopeProof,
) ([]CatalogIdentityResolution, error)
```

`ProveEmptyScope`:

1. requires a valid trusted `CatalogIdentityTransaction`;
2. acquires the existing V2-024 `LockCatalogPublishScope` lock in the caller
   transaction;
3. counts every category, product, listing, and stock record for the exact
   tenant/store/outlet scope under that lock;
4. returns the sealed proof only when all four counts are zero; and
5. keeps the publication lock held until the caller transaction commits or
   rolls back.

`ResolveIndependentNew`:

1. rejects a nil, forged, wrong-transaction, wrong-scope, expired, or
   already-consumed proof; aliases share the same one-use state;
2. requires every category, product, listing, and stock disposition in every
   row to be exactly `create_new`, with no existing ID, expected version,
   rename intent, or client-supplied generated ID;
3. preserves the input's stable binding-row order;
4. delegates UUIDv4 allocation and relationship validation to the accepted
   V2-024 resolver authority;
5. returns one distinct category, product, listing, and stock identity per
   row; and
6. consumes the proof exactly once.

Repeated labels and source values are deliberately not grouped, matched, or
deduplicated. The consuming operator action must explicitly confirm the
four-independent-identities-per-row consequence. Existing-identity and
category-grouping workflows remain on the row-level V2-024/V2-025 path.

## Queries and files

Expected owned footprint:

- `services/core/internal/catalog/identity.go`
- `services/core/internal/catalog/identity_transaction.go`
- `services/core/internal/catalog/identity_transaction_test.go`
- `services/core/internal/catalog/identity_transaction_postgres_integration_test.go`
  (new)
- `services/core/internal/db/queries/v2_024_catalog.sql`
- `services/core/internal/db/queries_v2_024.go`
- `services/core/internal/db/v2_024_catalog_queries_test.go`

The empty-scope query must use exact tenant/store/outlet predicates, execute
after the publication-scope lock, and return only aggregate counts. It must not
read source rows, import data, or unscoped catalog records.

## TDD and verification

Run all build, formatting, generation, and database work through
`zapna-cloud-worker`.

RED first:

```text
go -C services/core test -count=1 ./internal/catalog -run '^TestEmptyCatalogScopeProof'
```

Required coverage:

- empty scope returns a proof only after the publication lock;
- one category, product, listing, or stock record independently prevents
  proof creation;
- wrong tenant/store/outlet, wrong transaction, forged/copy-equivalent proof,
  repeated use, cancellation, commit, and rollback fail closed;
- mixed/existing identity requests and any client ID/version/rename input fail
  before allocation;
- 6,300 requests return 25,200 unique UUIDv4 identities in stable order with
  valid category-product-listing-stock relationships;
- cancellation during the large resolution returns no partial result; and
- concurrent publication cannot interleave between the empty check and the
  caller transaction boundary.

Focused commands:

```text
go -C services/core test -count=1 ./internal/catalog -run '^TestEmptyCatalogScopeProof'
go -C services/core test -tags=integration -count=1 ./internal/catalog -run '^TestEmptyCatalogScopeProofPostgresIntegration$'
go -C services/core test -count=1 ./internal/db -run '^TestV2024EmptyCatalogScopeQuery$'
corepack pnpm repo:verify:changed --base 499a27993e0fdf374e68173241f0771c9a677623
```

## Review and stop boundary

Commit this foundation separately and obtain the independent high-risk
final-diff review emitted by `repo:context`. Repair confirmed P0-P2 findings
and narrowly rereview. V2-025 Plan 14 may begin only from the review-clean
Plan 20 SHA. Stop before any V2-025 decision, route, generated-client, or
dashboard edit.
