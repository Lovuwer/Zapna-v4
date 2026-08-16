# V2-025 Plan 14: Explicit Bulk Onboarding Decision

## Goal

Add one explicit, product-owned command that lets an authenticated operator
accept every currently clean held row in a large onboarding preview and bind
each accepted row to new V2-024 identities in one tenant transaction.

This plan fixes the reproduced 6,300-row milestone defect. The existing UI
loads at most 100 preview rows, the public decision route mutates one row per
request, every accepted stock row needs observation provenance, and approval
requires a complete frozen identity binding. Repeating the row route cannot
complete the accepted retained-host walkthrough safely or within its
high-risk rate limit.

## Module decision and authority

**Decision: extend `core.catalog-import`.**

- V2-025 continues to own review decisions, observation provenance, run
  transitions, binding persistence, audit, and transaction-aware
  idempotency.
- V2-024 continues to own identity resolution and UUID allocation through
  `catalog.BindCatalogIdentity`; V2-025 does not mint catalog IDs. The
  reviewed V2-024 Plan 20 sealed empty-scope proof and independent-new
  resolver entry point are mandatory prerequisites.
- V2-004 continues to own the tenant transaction, RLS, audit writer, and exact
  stored response.
- V2-026 continues to own the existing
  `catalog.import.decision.write` capability and validate/decision guard.
- Approval and apply remain separate protected actions. This command cannot
  approve or publish.
- V2-050 public transport and generated clients are reserved to V2-013 Plan
  28 after this product command is review-clean.

No V2-025 migration, automatic matching, internal HTTP, nested transaction,
provider call, or V2-048 dependency is allowed. V2-024 Plan 20 is the only
foundation extension.

The checked-in capsule uses the planning base so plan validation can run.
Before execution, replace its `base_sha` and V2-024 dependency with the exact
review-clean Plan 20 integration SHA, rerun `repo:spec-ready`, and require
`READY`. Executing the planning-base capsule unchanged is forbidden.

The command is narrowly initial-catalog-only. Under the V2-024 outlet
publication lock, the complete tenant/store/outlet scope must contain zero
categories, products, listings, and stock records. The operator explicitly
confirms that each accepted row creates four independent identities: one new
category, product, listing, and stock record. Repeated category labels are not
grouped. Existing-category/product/listing/stock semantics remain on the
row-level identity-selection path.

## Frozen product command

Add a typed command and aggregate result:

```go
type AcceptCleanRowsAsNewCommand struct {
    ImportRunID        string
    ExpectedRunVersion uint64
    ExpectedPreviewHash string
    ObservedAt         string
    Timezone           string
    Precision          ObservationPrecision
    IdempotencyKey     string
}

type AcceptCleanRowsAsNewResult struct {
    ImportRunID           string
    State                 ImportRunState
    RunVersion            uint64
    AcceptedCount         uint64
    RemainingNeedsReview  uint64
    PreviewHash           string
    IdentityBindingSetHash string
}
```

The server constant `MaxAcceptCleanRowsAsNew = 10_000` is below the accepted
50,000-row V2-033 parser ceiling and covers the approved 6,300-row fixture.
More than 10,000 otherwise eligible rows fails before any mutation.

The service authenticates and guards the command before persistence,
normalizes UUID/version/hash/idempotency inputs, and permits only
`preview_ready` or `review_in_progress`.

The operator attestation is not a client-supplied provenance object. The
server:

- fixes `kind=operator_attested`;
- fixes `source_reference=attestation:stock_count_observed_at`;
- binds `attested_by_actor_id` from trusted scope;
- uses the supplied observation text, IANA timezone, and closed precision;
- derives `evidence_hash` from a length-prefixed V2-025 domain containing
  tenant/store/outlet, import run, expected preview hash, observation text,
  timezone, precision, and actor;
- supplies the transaction-time server receipt only to
  `NormalizeObservation`.

This prevents upload/validation/apply time inference and prevents a caller
from substituting an unrelated evidence hash.

## Atomic transaction

Inside the existing `PostgresStore.withTenant` boundary:

1. Derive the canonical request hash and call the V2-004 transaction-aware
   idempotency begin before product evaluation.
2. Lock the import run; require exact expected version, exact current preview
   hash, and an allowed review state.
3. Load the complete trusted preview and stable-sort by
   `(source_sheet_name, source_row_number, staged_row_id, row_sha256)`.
4. Call the reviewed V2-024 Plan 20 seam to take the existing outlet
   publication lock and return a sealed proof that the complete catalog scope
   is empty. A non-empty scope fails with
   `catalog_import.bulk_onboarding_requires_empty_catalog`.
5. Select only rows with current decision `hold`, no blocking issues, a valid
   server-derived candidate, and no binding/allocation history in any
   lifecycle. Rows with history remain unchanged for the row-level path.
   An empty selection is a validation failure, not success.
6. Reject more than 10,000 selected rows before mutation. Normalize the one
   operator attestation. In memory, set every selected row to
   `decision=accept`, increment its row version once, and attach the normalized
   observation for `apply_stock`; for `catalog_only`, persist no stock
   observation. Recompute the complete preview exactly once after all changes.
7. Build one `catalog.CatalogRowIdentityRequest` per selected row with exact
   `BindingRowID=staged_row_id` and `create_new` for category, product,
   listing, and stock. Call the V2-024 Plan 20 independent-new resolver once
   with the sealed empty-scope proof and stable ordered set.
8. Require one distinct complete resolution per selected row. Persist
   decisions, bindings, and allocations through SQLC-owned
   `unnest ... WITH ORDINALITY` batches of at most 512 rows that call the
   accepted V2-025 security-definer functions. Preserve stable staged-row and
   entity-kind order, check `ctx.Err()` between batches, require exact returned
   cardinality per batch, and bind every record to its recomputed approved-row
   hash and current idempotency attempt. Do not issue thousands of independent
   HTTP transactions or recompute the preview inside a row loop.
9. Recompute provenance/approved-row and full identity-binding-set
   hashes. Transition the run once to `review_in_progress` with version
   `expected+1`.
10. Write one safe aggregate audit event containing only action code, selected
   count, remaining count, and new run version. Store the exact aggregate
   response and complete idempotency before commit.

Every failure rolls back all decisions, observations, binding/allocation rows,
run state, audit, and stored response. Exact replay verifies the durable run,
decision generation, binding set, and response before returning. Key reuse,
stale preview/version, wrong tenant, malformed/future observation, non-empty
catalog, over-10,000 selection, selected-row issue, any binding/allocation
history, incomplete/duplicate resolution, or partial write fails closed.

## Files

Expected product-owned footprint:

- `services/core/internal/catalogimport/service.go`
- `services/core/internal/catalogimport/bulk_decisions.go` (new)
- `services/core/internal/catalogimport/bulk_decisions_test.go` (new)
- `services/core/internal/catalogimport/postgres.go`
- `services/core/internal/catalogimport/bulk_decisions_postgres_integration_test.go` (new)
- `services/core/internal/db/queries/v2_025_catalog_import.sql`
- `services/core/internal/db/queries_v2_025.go`
- `services/core/internal/db/v2_025_bulk_decision_query_test.go` (new)
- narrowly required existing catalog-import test helpers

If extracting the current single-row binding body into a transaction-local
helper touches `identity_binding.go` or focused tests, document the minimal
same-authority expansion. Do not edit migrations, SQLC, public routes,
generated clients, central runtime wiring, or dashboard files. SQLC edits are
limited to the two declared V2-025 query/generated files and the focused
contract test.

## TDD and verification

Run all builds/tests/formatting through `zapna-cloud-worker`.

RED first:

```text
go -C services/core test -count=1 ./internal/catalogimport -run '^TestAcceptCleanRowsAsNew'
```

Required GREEN coverage:

- service capability/guard validation precedes store work;
- explicit action changes clean held rows only and never auto-accepts during
  validation;
- one attestation is normalized and actor-bound for all accepted stock rows;
- the sealed V2-024 proof rejects any non-empty scope, and stable multi-row
  resolution produces four distinct identities per row without V2-025 UUID
  generation or category-label grouping;
- run advances once, each selected decision advances once, and unaffected rows
  remain unchanged;
- exact stored-response replay creates no new IDs;
- same key/different request, concurrent duplicate, stale version/hash,
  future/malformed attestation, non-empty scope, size 10,001, empty selection,
  active/inactive/dormant/frozen/revoked binding or allocation history,
  duplicate/incomplete identity resolution, and cross-tenant scope fail
  closed;
- injected failures after decision, allocation, binding, audit, completion,
  and commit ambiguity prove no partial state and durable retry recovery;
- audit/log/problem/response projections contain no raw rows, candidates,
  original stock values beyond the committed provenance row, actor IDs,
  idempotency keys, or allocation internals.

Focused commands:

```text
go -C services/core test -count=1 ./internal/catalogimport -run '^TestAcceptCleanRowsAsNew'
go -C services/core test -tags=integration -count=1 ./internal/catalogimport -run '^TestAcceptCleanRowsAsNewPostgresIntegration$'
go -C services/core test -tags=integration -count=1 -timeout 120s ./internal/catalogimport -run '^TestAcceptCleanRowsAsNew6300RuntimeBudget$'
go -C services/core test -count=1 ./internal/catalogimport -run '^TestDecisionRejectCannotCarryPublishCandidate$'
go -C services/core test -count=1 ./internal/idempotency -run '^TestIdempotencyReplayConflictTenantSeparationAndConcurrentDuplicates$'
corepack pnpm repo:verify:changed --base 499a27993e0fdf374e68173241f0771c9a677623
```

The PostgreSQL test must exercise at least 128 clean rows plus held/blocked/
history controls and assert set cardinality, stable ordering, rollback, replay,
and tenant concealment. Before Plan 28, a separate exact 6,300-row test must
run through the real service/Postgres path with a 60-second command context and
120-second test deadline, prove no more than 13 decision/binding/allocation
batches per set-oriented stage, one preview recomputation, one run transition,
and complete rollback on cancellation. The retained Core/proxy smoke must
complete the same request inside its real request budget. If it cannot, stop
and plan the accepted non-visible generation/batching design; do not defer the
first scale proof to Chrome.

## Review and stop boundary

Commit the product implementation separately. Obtain the independent
high-risk final-diff review emitted by `repo:context`. Repair confirmed P0-P2
findings and narrowly rereview. Stop before route/OpenAPI/generated-client or
dashboard changes; V2-013 Plan 28 owns those serialized consumer surfaces.
