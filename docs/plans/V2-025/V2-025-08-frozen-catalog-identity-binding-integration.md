# V2-025 Frozen Catalog Identity Binding Integration Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`,
> `test-driven-development`, `verification-before-completion`, and
> `zapna-cloud-worker`. Use Ponytail at `full`.

**Goal:** Persist one explicit, immutable catalog identity binding for every
accepted import row and make approval, apply, recovery, API contracts, and
evidence consume those frozen bindings.

**Architecture:** Before approval, an authorized tenant workflow mutation calls
the reviewed V2-024 Plan 16 capability inside the caller's single V2-004
transaction. V2-024 validates/allocates identities; V2-025 persists the exact
result, hashes the complete binding set, and completes the idempotent response
atomically. Approval freezes that set, and Plan 04 apply consumes it without
matching, deriving, or regenerating identities.

**Tech Stack:** Go 1.26.4, pgx v5, sqlc v1.29.0, PostgreSQL 16.8, V2-004
idempotency/RLS, V2-024 Plan 16, V2-026 authorization, V2-050 OpenAPI and
generated TypeScript clients.

---

## Planning baseline

- Docs-only planning base:
  `322f30acfcaf2b2a248edda8cfe21adb2cc8a062`.
- Before implementation, prove this commit, reviewed V2-024 Plans 16-17, and
  the latest review-clean V2-025 Plans 01-03 checkpoint are ancestors.
- Plan 04 implementation may be rebased onto that reviewed prerequisite only
  after Plan 09 approval; do not transplant production edits from the blocked
  pre-authority worktree.

## Authority correction and supersession

This append-only plan does not rewrite accepted Plans 01-07. It augments and
supersedes only these incomplete tasks:

- Plan 03 approval must require and freeze complete identity bindings.
- Plan 04 apply must consume frozen bindings and may not invent V2-024 IDs.
- Plan 05 must expose the binding mutation/read contract and include binding
  hashes in approval/apply requests and generated clients.
- Plan 06 evidence must include identity allocation, concurrency, RLS, replay,
  rollback, and no-auto-match proof.
- Plan 07 run detail must expose `identity_binding_set_hash` using the state
  presence rules below.

Plan 08 begins only after V2-024 Plans 16-17 have merged with dual
`APPROVE_SLICE_SCOPE`. Plan 04 remains blocked until Plans 08-09 are
review-clean and merged.

## Frozen domain contract

Add the exact public product vocabulary:

```go
type CatalogIdentityBinding struct {
	BindingID       string
	ImportRunID     string
	DecisionID      string
	StagedRowID     string
	DecisionVersion uint64
	ApprovedRowHash string
	Category        CatalogEntityBinding
	Product         CatalogEntityBinding
	Listing         CatalogEntityBinding
	Stock           CatalogEntityBinding
	ResolverVersion string
	BindingHash     string
	BindingVersion  uint64
}

type CatalogEntityBinding struct {
	Disposition       catalog.CatalogIdentityDisposition
	EntityID           string
	ExpectedStateHash  string
	ExpectedVersion    uint64
	RenameIntent       catalog.CatalogRenameIntent
	ProductID          string
	CategoryID         string
	ListingID          string
}

type BindCatalogIdentityCommand struct {
	ImportRunID          string
	DecisionID           string
	ExpectedRunVersion   uint64
	ExpectedRowVersion   uint64
	IdempotencyKey       string
	CanonicalRequestHash string
	Selections           catalog.CatalogRowIdentityRequest
}
```

The implementation may avoid importing catalog types in JSON-facing structs,
but it must use one closed semantic vocabulary, not parallel string rules.

`BindingHash` is lowercase prefixed SHA-256 over
`zapna.catalog-import.identity-binding.v1` and length-prefixed canonical:

- tenant/store/outlet, import run, decision, staged row, and exact decision
  version;
- the exact canonical approved-row hash, which already binds the normalized
  approved candidate and source-observation evidence;
- all four dispositions and resolved IDs;
- category/product/listing/stock relationships;
- expected state hashes and expected listing/stock versions;
- category/product rename intent;
- resolver version.

`IdentityBindingSetHash` is SHA-256 over
`zapna.catalog-import.identity-binding-set.v1`, scope/import-run/version, and
all accepted bindings sorted by `(staged_row_id, decision_id, binding_id)`.
It includes each binding hash and binding version. Rejected/held rows cannot
have a live binding.

The following invariants are non-negotiable:

- every `accept`/`edit_accept` row has exactly one current binding before
  approval; no rejected/held binding enters the set;
- every binding carries the exact current canonical approved-row hash; a
  candidate edit, rename target change, or observation change makes the
  binding stale even if a corrupted adapter failed to advance a version;
- the binding contains explicit `existing` or `create_new` for category,
  product, listing, and stock, exact IDs/relationships, expected hashes/
  versions, explicit category/product rename intent, resolver version, and
  binding hash;
- barcode, local SKU, category hint, staged row, and Gemini output are never
  auto-match inputs;
- V2-024 allocates UUIDv4 values once inside the same binding transaction;
  V2-025 never generates catalog IDs;
- once allocated for a decision/entity, a create-new UUID is immutable.
  Pre-approval edits, disposition changes, deactivation/reactivation, replay,
  and recovery retain it as allocation evidence and reuse it if `create_new`
  becomes current again; no binding-row `DELETE` or replacement allocation is
  allowed;
- committed replay returns the stored binding bytes and never calls V2-024;
  ambiguous commit enters durable replay/recovery and never regenerates IDs;
  only durable proof of full rollback permits a fresh allocation attempt;
- binding mutation is allowed only before approval, increments binding and
  run versions, recomputes the set hash, and invalidates any stale approval
  input;
- approval evidence hash, approval stored response, apply-ledger frozen
  hashes, apply canonical request hash, V2-024 command hash, recovery fact
  digest, and final evidence all bind `IdentityBindingSetHash`;
- apply re-locks exact IDs in V2-024 order and rejects stale expected
  hashes/versions/relationships. It never falls back to matching.

## State and API presence rules

`identity_binding_set_hash` is:

- absent for `created`, `validating`, `validation_failed`, `cancelled`, and
  `superseded`;
- optional for `preview_ready`, `review_in_progress`, and
  `approval_revoked`, because bindings may be incomplete;
- required canonical SHA-256 for `approved`, `applying`, `applied`,
  `apply_failed`, and `repair_required`.

The binding mutation uses:

| Field | Exact contract |
|---|---|
| Method/path | `POST /v1/catalog-import/rows/{decision_id}/identity-binding` |
| Operation ID | `bindCatalogImportRowIdentity` |
| Capability | existing `catalog.import.decision.write` |
| Object predicate | exact tenant/store/outlet/import-run/decision membership |
| Guard | existing decision-write/validate guard; emergency pause denies mutation |
| Idempotency | required V2-004 stored-response strategy |
| Expected versions | run, decision row, and existing entity versions |
| Step-up | none; protected approval/apply remain the publication gates |

The body contains dispositions, selected existing IDs, expected listing/stock
versions, and rename intents. V2-024 computes the expected state hashes under
its transaction locks and V2-025 returns/persists them. The body contains no tenant/store/outlet scope,
allocated create-new ID, barcode/SKU/category hint, counts, or before/after
hash. The response returns the frozen safe binding plus run/binding versions
and `identity_binding_set_hash`.

Preview/decision and run-detail responses expose safe binding IDs,
dispositions, relationships, expected versions, resolver version, binding
hash, and set hash. They do not expose raw source rows, provenance values,
actors, idempotency material, or internal state payloads.

## Migration reservation and applied-state audit

Candidate only:

`services/core/migrations/202608010025_v2_025_catalog_identity_binding.sql`

Before creating that file and again before merge, the migration owner must:

1. fetch/prune refs and scan every local and remote ref for `202608010025`;
2. scan `git worktree list --porcelain`, tracked and untracked files in every
   worktree, and the coordinator migration registry;
3. query every declared development/test/staging migration ledger and record
   version, filename, applied time, and checksum without secrets;
4. verify the candidate is unused, unapplied, and not independently reserved.

If any ref/worktree owns the identifier but it is unapplied, reserve the next
coordinator-approved forward-only V2-025 identifier and update Plans 08-09
together before SQL exists. If any environment has applied the identifier
with any bytes, stop. Never edit, replace, renumber, or reuse an applied
migration.

## Exact persistence model

The forward migration creates
`public.catalog_import_identity_binding` with:

- tenant/store/outlet/import-run/decision/staged-row/binding UUIDs;
- decision and binding versions plus the canonical approved-row hash;
- four closed disposition columns;
- current category/product/listing/stock UUIDs, immutable per-entity allocated
  create-new UUIDs, explicit relationship UUIDs, and active/inactive/frozen
  binding state;
- four expected state hashes and listing/stock expected versions;
- category/product rename intents;
- resolver version, binding hash, created/updated/frozen timestamps.

It adds:

- one scoped primary key and one scoped unique decision binding;
- an exact FK to the row decision and import run;
- partial unique indexes for independent `create_new` category, product,
  listing, and stock allocation IDs;
- closed enum/hash/version/relationship checks;
- forced RLS and the existing V2-025 tenant policy/grant pattern;
- triggers that make rejected/held bindings inactive without deleting
  allocation evidence, forbid allocation-ID replacement or mutation after
  approval, and reject scope/relationship drift and unfreezing;
- `identity_binding_set_hash` on `catalog_import_run`;
- frozen identity-set hash columns on
  `catalog_publish_approval_evidence` and `catalog_apply_ledger`;
- all-or-none/state checks requiring those hashes from approval onward.

The migration does not add IDs to V2-033, alter V2-024 tables, create V2-068
objects, or rewrite the applied V2-025 migrations.

## Owned files by serialized stage

### Stage A: domain and transaction-bound product mutation

- Create `services/core/internal/catalogimport/identity_binding.go`.
- Create `services/core/internal/catalogimport/identity_binding_test.go`.
- Modify `services/core/internal/catalogimport/types.go`.
- Modify `services/core/internal/catalogimport/types_test.go`.
- Modify `services/core/internal/catalogimport/service.go`.
- Modify `services/core/internal/catalogimport/service_test.go`.
- Modify `services/core/internal/catalogimport/decisions.go` and focused tests.

### Stage B: forward persistence and generated queries

- Create the allocator-approved migration candidate named above.
- Modify `services/core/internal/db/queries/v2_025_catalog_import.sql`.
- Regenerate `services/core/internal/db/queries_v2_025.go`.
- Modify `services/core/internal/db/v2_025_catalog_import_schema_test.go`.
- Modify `services/core/internal/db/v2_025_catalog_import_integration_test.go`.
- Create
  `services/core/internal/db/v2_025_catalog_identity_binding_integration_test.go`.
- Modify `services/core/internal/catalogimport/postgres.go`.
- Modify `services/core/internal/catalogimport/postgres_integration_test.go`.

### Stage C: approval and atomic apply integration

- Modify `services/core/internal/catalogimport/approval.go` and approval tests.
- Modify `services/core/internal/catalogimport/preview.go` and preview tests
  only for binding-set canonical hashing; normalized candidates remain
  unchanged.
- Create/modify Plan 04 owned `services/core/internal/catalogimport/apply.go`,
  `apply_postgres.go`, `apply_test.go`, and
  `apply_postgres_integration_test.go`.
- Modify Plan 04 recovery files/tests only to bind the identity-set digest.
- Consume V2-024 Plan 16 through its transaction binder; do not add V2-024 SQL
  or IDs in `catalogimport`.

### Stage D: serialized V2-050 integration

Only the sole V2-050 integration owner may modify:

- `services/core/internal/catalogimport/handlers.go` and `handlers_test.go`;
- `services/core/internal/api/route_record.go`, `openapi.go`, and focused tests;
- `services/core/internal/httpserver/server.go` and focused route tests;
- `services/core/cmd/core/main.go` and composition tests;
- `packages/api-contracts/openapi/core.v1.json`;
- `packages/api-contracts/openapi/core-service.v1.openapi.json`;
- the matching compatibility baselines;
- `packages/api-client-ts/src/generated/core.ts`;
- `packages/api-client-ts/openapi-client-manifest.json`;
- generated-client fixtures/tests.

No other agent may edit these shared files concurrently.

## Task 1: RED/GREEN frozen binding values

- [ ] Add failing fixture tests for canonical binding/set hashes, map/input
  order stability, hash drift for every field, defensive copies, malformed
  dispositions/relationships, and no matching fields.
- [ ] Run RED through the cloud worker:

```powershell
Push-Location services/core
go test ./internal/catalogimport -run '^TestCatalogIdentityBinding' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw 'binding tests must fail before implementation' }
```

- [ ] Implement the minimal immutable types and canonical hash functions.
- [ ] Run GREEN and `go vet ./internal/catalogimport`.
- [ ] Commit Stage A domain files as
  `feat(v2-025): define frozen catalog identity bindings`.

## Task 2: RED/GREEN the binding service command

- [ ] Write service/store tests proving capability and guard checks occur
  before persistence, full trusted scope, exact versions, canonical request
  hash, one V2-024 delegation, replay-before-domain-work, and safe problems.
- [ ] Implement `BindCatalogIdentity` on `Service`/`WorkflowStore`. It must use
  `CapabilityDecisionWrite`; do not invent a capability or protected action.
- [ ] Add tests for key reuse, concurrent same key, concurrent different keys,
  stale run/decision, revoked/approved state, cancellation, and dependency
  failure.
- [ ] Run focused unit/race gates:

```powershell
Push-Location services/core
go test ./internal/catalogimport -run '^Test(BindCatalogIdentity|CatalogIdentityBindingService|CatalogIdentityBindingReplay)$' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go test -race ./internal/catalogimport -run '^TestBindCatalogIdentityConcurrent' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Commit as `feat(v2-025): add catalog identity binding command`.

## Task 3: Reserve and implement forward persistence

- [ ] Obtain the exclusive database lease and complete the all-ref/worktree/
  untracked/applied migration audit before creating SQL.
- [ ] Add RED schema tests for table/columns/checks/FKs/partial uniqueness,
  trigger immutability, forced RLS, grants, and forbidden upstream objects.
- [ ] Create the approved forward migration and generated queries:
  lock run then decision, insert/update pre-approval binding, list complete
  accepted binding set in stable order, freeze set, and read frozen set for
  apply. No handwritten adapter SQL.
- [ ] Generate sqlc twice and require the second run clean.
- [ ] Implement the Postgres command in one `coredb.WithTenant`: `BeginTx`,
  replay/key-reuse handling, run/decision locks, V2-024 Plan 16 call, binding
  persistence, set-hash recomputation, safe audit, exact response completion,
  commit, and prepared-completion publish.
- [ ] Supply immutable prior allocation IDs from the locked binding on every
  edit. Tests prove edit, deactivate/reactivate, replay, and recovery do not
  call the UUID factory again.
- [ ] Add rollback injection after every boundary. A committed replay cannot
  call the UUID factory; an ambiguous result cannot retry allocation.
- [ ] Run clean-head and pre-migration-head application plus two-tenant RLS,
  same-ID stale serialization, distinct create-new IDs, exact replay, key
  reuse, concurrency, cancellation, and rollback live tests.
- [ ] Run the persistence gates serially:

```powershell
corepack pnpm db:migration:check --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location services/core
sqlc generate -f sqlc.yaml
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$firstGeneratedHash=(Get-FileHash internal/db/queries_v2_025.go -Algorithm SHA256).Hash
sqlc generate -f sqlc.yaml
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$secondGeneratedHash=(Get-FileHash internal/db/queries_v2_025.go -Algorithm SHA256).Hash
if ($firstGeneratedHash -ne $secondGeneratedHash) {
  Pop-Location
  throw 'second sqlc generation changed queries_v2_025.go'
}
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -tags=integration -p=1 -count=1 -v ./internal/db ./internal/catalogimport -run '^Test.*CatalogIdentityBinding.*(Migration|RLS|Concurrent|Replay|Rollback|Integration)$'
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Record and release the DB lease. Commit as
  `feat(v2-025): persist catalog identity bindings`.

## Task 4: Freeze bindings in approval

- [ ] Add failing tests requiring exactly one current binding per accepted row,
  none for rejected/held rows, matching decision versions and approved-row
  hashes, and a canonical set hash.
- [ ] Extend approval target/request/evidence hashing and pending apply-ledger
  creation with `IdentityBindingSetHash`.
- [ ] Freeze binding rows in the same approval transaction. Any missing,
  extra, stale, mutated, wrong-scope, or resolver-version binding rolls back
  approval and ledger creation.
- [ ] Prove decision/binding mutation after approval is denied, while revoke
  preserves immutable binding evidence for repair/reapproval rules.
- [ ] Run approval unit/integration/RLS/replay/rollback gates:

```powershell
Push-Location services/core
go test ./internal/catalogimport -run '^Test.*(Approve.*IdentityBinding|IdentityBinding.*Approval|Approval.*Replay|Approval.*Rollback)$' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -tags=integration -p=1 -count=1 -v ./internal/catalogimport ./internal/db -run '^Test.*(Approve.*IdentityBinding|IdentityBinding.*Approval).*(Integration|RLS|Replay|Rollback)$'
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Commit as `feat(v2-025): freeze catalog identities at approval`.

## Task 5: Consume bindings in Plan 04 apply and recovery

- [ ] Add RED apply tests proving an approved row without a frozen binding
  cannot form a V2-024 command.
- [ ] Join frozen bindings in stable approved-row order and populate exact
  category/product/listing/stock IDs and relationships. Pass expected hashes/
  versions and rename intent to the reviewed V2-024 capability.
- [ ] Recheck `IdentityBindingSetHash` under locks and include it in apply
  canonical request hash, V2-024 input hash, apply ledger, stored response,
  recovery evidence digest, and receipt agreement.
- [ ] Preserve the Plan 04 order: V2-004 begin/replay, V2-025 locks, V2-024
  identity/catalog locks, catalog apply, ascending V2-068 stock rebase,
  V2-024 finalize, ledger/run/audit/response completion, commit/publish.
- [ ] Add hostile tests for same-ID stale state, relationship drift, rename
  drift, create-new coordinate unexpectedly occupied, binding-set drift,
  concurrent apply, rollback, ambiguous commit, and recovery without
  republish/regeneration.
- [ ] Use barriers to prove two approvals frozen against the same existing
  identity serialize at apply: the first valid apply commits and the second
  rejects its stale hash/version without catalog, stock, ledger, or response
  effects.
- [ ] Run Plan 04 focused unit/race/live gates:

```powershell
Push-Location services/core
go test -count=1 -v ./internal/catalogimport ./internal/catalog ./internal/orderroot -run '^Test.*(ApprovedImport|RepairApply|CatalogIdentity|CatalogPublish|StockRebase|Concurrent|Rollback|Ambiguous)$'
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go test -race -count=1 -v ./internal/catalogimport ./internal/orderroot -run '^Test.*(ApprovedImport|RepairApply|CatalogIdentity|Concurrent|Rollback|Ambiguous)$'
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -tags=integration -p=1 -count=1 -v ./internal/catalogimport ./internal/catalog ./internal/orderroot -run '^Test.*(ApprovedImport|RepairApply|CatalogIdentity|Concurrent|Rollback|Ambiguous).*Integration$'
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

- [ ] Commit as `feat(v2-025): apply frozen catalog identities`.

## Task 6: Add the serialized API/generated contract

- [ ] Add handler tests for the exact binding route, capability/guard/
  idempotency order, trusted scope, body bounds, expected versions, replay,
  concealment, and PII-safe problems/audit.
- [ ] Register `bindCatalogImportRowIdentity`; extend preview/decision, approve,
  apply, repair, and run-detail schemas with the binding facts/hashes and
  presence rules above.
- [ ] Compose the existing `catalogimport.Service` and V2-024 binder once.
  Add no internal HTTP client, second service/store, or provider call.
- [ ] Generate OpenAPI/client twice; require the second generation clean.
- [ ] Run route inventory, API lint/compat/drift, client typecheck/tests, and
  a compiled binding/approve/apply usage fixture.
- [ ] Run the serialized contract gates:

```powershell
Push-Location services/core
go test ./internal/catalogimport ./internal/httpserver ./internal/api ./cmd/core -run '^Test.*(CatalogIdentityBinding|CatalogImport|Route|Runtime|Composition)$' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm api:generate --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:lint --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm --filter @zapna/api-client-ts test
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm --filter @zapna/api-client-ts typecheck
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Commit the sole serialized contract checkpoint as
  `feat(v2-025): expose catalog identity bindings`.

## Task 7: Immutable evidence checkpoint

- [ ] At the exact candidate head, run focused format/vet/unit/race, migration,
  SQLC, RLS, replay, concurrency, rollback, Plan 04 integration, API,
  generated-client, security/privacy, and forbidden-dependency gates through
  the cloud worker.
- [ ] Run `git diff --check` locally and verify every changed path belongs to
  one declared serialized stage.
- [ ] Record nonzero selected test counts, zero skips, exits, durations,
  artifact paths, source SHA, migration audit, DB lease/cleanup, worker state,
  and generation-twice diff.
- [ ] Run the final bounded candidate gates once:

```powershell
Push-Location services/core
go test -count=1 ./internal/catalogimport ./internal/catalog ./internal/orderroot ./internal/db ./internal/httpserver ./internal/api ./cmd/core
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go vet ./internal/catalogimport ./internal/catalog ./internal/orderroot ./internal/db ./internal/httpserver ./internal/api ./cmd/core
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-025
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:security -- --spec V2-025 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:spec
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:docs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Stop for Plan 09. No implementation owner self-reviews or declares
  production readiness.

## Foundation Usage Evidence

- Owning slice: V2-025 import workflow identity binding.
- Catalog identity/publication owner: V2-024 Plans 16 and 14.
- Transaction/RLS/idempotency owner: V2-004.
- Capability/protected approval/apply/audit owner: V2-026.
- Route/OpenAPI/generated-client owner: V2-050.
- Source lineage only: V2-033.
- Stock locks/rebase only: V2-068 after identities are fixed.
- Release evidence owner: V2-001.
- Forbidden/deferred: V2-048, live POS/ERP, global dedup, auto matching,
  Gemini publication, internal HTTP, nested tenant transactions.
- Existing foundations extended: catalogimport Service/Postgres workflow,
  V2-004 stored responses, V2-024 transaction binder, V2-050 generators.
- New foundation introduced: No.

## Stop boundary

Stop after Plan 09 approves the complete bounded prerequisite. Do not enable
routes, deploy, migrate a shared environment without rollout authority, or
claim production readiness.
