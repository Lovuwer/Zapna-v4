# V2-024 Plan 14: In-Process Catalog Publish Transaction Seam

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`,
> `verification-before-completion`, `zapna-cloud-worker`, and Ponytail at
> `full`.

## Goal

Expose the already accepted V2-024 catalog-publish behavior as an in-process
operation that can participate in a caller-owned tenant transaction. Preserve
the legacy HTTP publisher by making it delegate to the same operation.

This is a development prerequisite for V2-025 atomic apply. It is independent
of the deferred V2-024 Plan 12B legacy HTTP cutover and does not claim V2-024
production readiness.

## Authority and boundaries

- V2-024 continues to own catalog validation, catalog row writes, image
  readiness, publication version/hash construction, and catalog audit facts.
- V2-025 will own import approval, apply intent, idempotency response, and
  apply ledger.
- V2-068 will own stock locks, stock rebase, and commitment preservation.
- The composition owner opens exactly one `coredb.WithTenant` transaction and
  supplies transaction-bound capabilities to each owner.
- No internal HTTP call, nested transaction, exported `pgx.Tx`, duplicate
  catalog SQL, alternate publisher, or V2-024 Plan 12B cutover work is allowed.

## Owned files

- Modify: `services/core/internal/catalog/publish.go`
- Modify: `services/core/internal/catalog/publish_test.go`
- Modify: `services/core/internal/catalog/postgres_store.go`
- Modify the existing focused PostgreSQL/catalog integration tests that cover
  `postgres_store.go`
- Create: `services/core/internal/catalog/publish_transaction.go`
- Create: `services/core/internal/catalog/publish_transaction_test.go`

Minimal same-authority test fixture edits may be documented and included.
Shared routes, OpenAPI, generated clients, central runtime composition,
V2-025, and V2-068 files are forbidden.

## Executable tasks

### Task 1: Characterize the accepted publisher

- [ ] Freeze focused tests for validation ordering, request hashing, expected
  version, current-readiness resolution, publication fan-out, audit facts,
  rollback, ambiguous commit classification, and exact legacy HTTP response.
- [ ] Record the current catalog query surface and prove it is transaction
  bound by the existing `WithTenant` adapter.

### Task 2: Bind and stage the transaction-bound operation

- [ ] In `postgres_store.go`, add a catalog-owned binder that accepts the
  caller's existing `coredb.Tx` and returns an opaque narrow
  transaction-bound catalog capability. It may not accept a pool or call
  `WithTenant`; no `pgx.Tx` is exported.
- [ ] Add a typed command/result that contains trusted tenant scope and
  approved catalog input but no caller-controlled authorization, SQL handle,
  stock mutation, idempotency ownership, or transport concerns.
- [ ] Split the accepted body into a staged catalog operation:
  `Prepare` locks/rechecks approval/readiness and computes the protected
  before-state; `ApplyCatalog` validates and writes V2-024-owned catalog rows
  and ensures each newly created listing has a zero/unknown V2-024
  `stock_snapshot` but does not publish imported availability; `Finalize`
  verifies persisted transaction-local stock projection results through a
  catalog-owned narrow verification input, computes the protected after-state,
  and writes the V2-024 receipt and catalog audit facts. The verifier accepts
  the existing legacy V2-024 projection result or, later, a V2-068 rebase
  result only by checking the same persisted scoped listing/version/quantity
  facts; it does not import, invoke, or require V2-068.
- [ ] The opaque prepared value is single-use, bound to the same transaction,
  scope, expected version, and input hash. Callers cannot skip validation,
  substitute counts/hashes, finalize twice, or finalize before all expected
  stock projection results exist.
- [ ] The staged functions never start, commit, or roll back a transaction,
  write V2-025 idempotency/apply ledgers, or invoke V2-068 themselves.
- [ ] Define the transaction-bound projection verification value inside
  V2-024. It contains only scoped listing IDs, expected persisted snapshot
  versions/quantities, and source fact digests. It cannot write projection
  state or identify the producing implementation.
- [ ] Preserve error classes, hashes, versions, audit payloads, ordering, and
  privacy behavior byte-for-byte where externally observable.

### Task 3: Delegate the legacy HTTP path

- [ ] Keep the existing HTTP handler’s authorization, canonical request,
  idempotency, and `WithTenant` transaction wrapper.
- [ ] Inside that transaction, bind the capability and call
  Prepare/ApplyCatalog/the legacy V2-024 stock projection/catalog-owned
  verification/Finalize, retaining
  the accepted receipt/audit/same-transaction stored-response behavior.
- [ ] Prove the handler begins exactly one transaction and the extracted
  operation begins none.

### Task 4: Prove composition safety

- [ ] Add a transaction-scoped test double proving a caller can invoke catalog
  Prepare/ApplyCatalog, then a transaction-bound V2-068 fake, then Finalize,
  and that a later error rolls back all work.
- [ ] Prove V2-025 can bind the actual capability to its existing transaction,
  V2-068 projection occurs before Finalize, and no nested `WithTenant` occurs.
- [ ] For a new listing, prove `ApplyCatalog` creates the listing then inserts
  the zero/unknown snapshot in the same transaction; the reviewed V2-068
  coverage mechanism creates its zero/unknown account. Only afterward may the
  coordinator lock every existing/new snapshot-account pair in global
  ascending `listing_id` order and invoke rebase.
- [ ] Serialize concurrent creation through the existing publication/product
  identity locks and scoped uniqueness. A losing concurrent create re-reads
  the exact rows/versions or returns the stable concurrent-change result; it
  never creates an orphan, duplicate, or unlocked rebase.
- [ ] Prove direct legacy stock upsert cannot be reached from the composed
  V2-025 seam and a missing/mismatched persisted projection result blocks
  Finalize regardless of whether the producer is the legacy V2-024 path or the
  later V2-068 rebase.
- [ ] Prove Plan 14 compiles and its legacy route tests pass before V2-068
  exists, while a narrow fake can later supply an equivalent verified
  persisted result without adding a V2-068 dependency.
- [ ] Add new-listing and concurrent-create barrier tests, expected
  snapshot/account version assertions, and rollback after each bootstrap,
  lock, rebase, and finalize boundary.
- [ ] Prove catalog validation failure performs no writes.
- [ ] Prove audit failure rolls back catalog rows and publication state.
- [ ] Prove identical legacy replay and ambiguous-commit recovery remain
  unchanged.
- [ ] Prove cross-tenant scope cannot be overridden through the new command.

### Task 5: Commit and review

- [ ] Run the exact focused verification below through `zapna-cloud-worker`.
- [ ] Commit as `refactor(v2-024): expose transactional catalog publish`.
- [ ] Obtain independent forensic and Terra reviews under Plan 15; repair and
  freshly review every confirmed P0-P2.

## Focused verification

Run through `scripts/worker.ps1 run -RemoteCommand` only:

```powershell
Push-Location services/core; go test ./internal/catalog -run "Test.*(Publish|Transaction|Rollback|Replay|Ambiguous|Tenant)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go vet ./internal/catalog; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:spec
corepack pnpm repo:docs
```

Run locally:

```powershell
git diff --check
```

Required verification that does not run is a blocker, never a pass.

## Stop boundary

Stop after the review-clean in-process seam. Do not implement V2-025 apply,
V2-068 stock behavior, shared routes/contracts, Plan 12B cutover, deployment,
or production attestations.
