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
- Modify: `services/core/internal/catalog/publish_postgres.go`
- Modify: `services/core/internal/catalog/publish_postgres_test.go`
- Modify: `services/core/internal/catalog/publish_postgres_integration_test.go`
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

### Task 2: Extract the transaction-bound operation

- [ ] Add a narrow catalog-owned interface containing only the catalog
  operations required by publish.
- [ ] Add a typed command/result that contains trusted tenant scope and
  approved catalog input but no caller-controlled authorization, SQL handle,
  stock mutation, idempotency ownership, or transport concerns.
- [ ] Move the accepted publish body into a function that consumes the narrow
  transaction-bound interface and never starts, commits, or rolls back a
  transaction.
- [ ] Preserve error classes, hashes, versions, audit payloads, ordering, and
  privacy behavior byte-for-byte where externally observable.

### Task 3: Delegate the legacy HTTP path

- [ ] Keep the existing HTTP handler’s authorization, canonical request,
  idempotency, and `WithTenant` transaction wrapper.
- [ ] Inside that transaction, call the extracted catalog operation and retain
  the accepted same-transaction stored-response behavior.
- [ ] Prove the handler begins exactly one transaction and the extracted
  operation begins none.

### Task 4: Prove composition safety

- [ ] Add a transaction-scoped test double proving a caller can invoke catalog
  publish between other operations and a later error rolls back all work.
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
