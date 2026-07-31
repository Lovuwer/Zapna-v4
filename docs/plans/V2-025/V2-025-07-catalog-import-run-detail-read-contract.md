# V2-025 Catalog Import Run Detail Read Contract Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the missing tenant-scoped catalog-import run detail service and exact V2-050 read operation required by V2-013.

**Architecture:** Reuse the existing generated `GetCatalogImportRun` query through the sole `catalogimport.Service`; add no table, query authority, transaction, or projection-hash algorithm. V2-050 owns route/OpenAPI/generated-client/runtime registration while V2-025 owns the safe product projection.

**Tech Stack:** Go 1.26.4, pgx v5, SQLC, V2-004 tenant/RLS context, V2-026 capabilities, Huma v2/OpenAPI 3.1.

---

## Authority and dependencies

- Owning product/spec:
  `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`.
- Accepted Plans 01-06 remain unchanged history.
- Required ancestors: reviewed V2-025 Plans 01-04, V2-026 Plans 24-25,
  and accepted V2-004/V2-050 foundations.
- This appended correction must merge before Plan 05 starts or resumes.
- Existing `catalog.import.run.read` is authoritative; no new capability or
  protected action is required.

## Exact service and route contracts

```go
type ReadRunQuery struct {
	ImportRunID string
}

type ImportRunDetail struct {
	ImportRunID             string
	ParseRunID              string
	ParseRunVersion         uint64
	MappingProfile          *MappingProfileBinding
	StockMutationMode       StockMutationMode
	State                   ImportRunState
	Version                 uint64
	PreviewHash             string
	ApprovedDecisionSetHash string
	Summary                  PreviewSummary
}
```

Extend `WorkflowStore` and the sole public `Service` with:

```go
ReadRun(context.Context, Scope, ReadRunQuery) (ImportRunDetail, error)
```

The service normalizes full tenant/store/outlet/request/actor scope and run
UUID, requires `catalog.import.run.read`, and delegates once. It applies no
mutation guard/emergency-pause denial and performs no idempotency begin, lock,
update, mutation audit, or HTTP call.

| Field | Contract |
|---|---|
| Method/path | `GET /v1/catalog-import/runs/{import_run_id}` |
| Operation ID | `getCatalogImportRun` |
| Capability | `catalog.import.run.read` |
| Listener/auth | Public listener; bearer-authenticated tenant member |
| Scope | Tenant from auth; store/outlet from trusted route-security context; no body/query scope |
| Object predicate | Exact tenant/store/outlet/import-run membership |
| Idempotency | None |
| Expected-version input | None |
| Version output | Required `version>=1`; later mutations consume it as `expected_version` |
| Success envelope | `CatalogImportRunEnvelope` |

Exact response:

```go
type CatalogImportRunResponse struct {
	ImportRunID             string                 `json:"import_run_id"`
	ParseRunID              string                 `json:"parse_run_id"`
	ParseRunVersion         uint64                 `json:"parse_run_version"`
	MappingProfile          *MappingProfileBinding `json:"mapping_profile,omitempty"`
	StockMutationMode       StockMutationMode      `json:"stock_mutation_mode"`
	State                   ImportRunState         `json:"state"`
	Version                 uint64                 `json:"version"`
	PreviewHash             string                 `json:"preview_hash,omitempty"`
	ApprovedDecisionSetHash string                 `json:"approved_decision_set_hash,omitempty"`
	Summary                  *PreviewSummary        `json:"summary,omitempty"`
}
```

State and stock mode are closed enums. Hashes are optional until their owning
phase creates them. Do not emit `projection_hash`; V2-025 defines no generic
projection-hash algorithm.

Problems:

- `403 auth.capability_denied` before store lookup;
- concealed `404 object.not_found` for missing/wrong-scope run;
- `422 request.validation_failed` for malformed run ID/trusted scope;
- `503 system.dependency_unready` for database, scan, corruption,
  cancellation, or timeout.

No response exposes actor IDs, provenance, normalized/staged row bodies,
idempotency material, SQL, or DSNs.

## Owned files

Product work:

- create `services/core/internal/catalogimport/read.go` and `read_test.go`;
- modify `service.go`, `service_test.go`, `postgres.go`, and
  `postgres_integration_test.go`.

Serialized V2-050 work alone owns route records, OpenAPI/problem composition,
httpserver, cmd/core, route registry/migration, committed OpenAPI/baselines,
generated TypeScript/aliases/tests/manifest, and
`services/core/internal/catalogimport/handlers.go` plus `handlers_test.go`.

The route uses a new exact first-level namespace `/v1/catalog-import`, owned
by V2-025 for the operator import/publish surface. Before any route record
merges, the serialized V2-050 owner must obtain API-platform approval and add
one active namespace-registry row with tenant operator/owner and the required
internal service caller classes. It must not move the accepted route under
`/v1/catalog` or create a wildcard namespace.

No migration or SQLC generation is needed because `GetCatalogImportRun`
exists. If absent at execution base, stop and amend this plan rather than add
raw SQL to a handler.

## Task 1: Add the product read port

**Files:**
- Create: `services/core/internal/catalogimport/read.go`
- Create: `services/core/internal/catalogimport/read_test.go`
- Modify: `services/core/internal/catalogimport/service.go`
- Modify: `services/core/internal/catalogimport/service_test.go`

- [ ] **Step 1: Write failing service tests**

Cover canonical read, malformed ID, absent capability, dependency failure,
emergency pause preserving reads, and exact single delegation. Assert zero
mutation-guard/idempotency/lock/audit-mutation calls.

- [ ] **Step 2: Run RED**

```powershell
Push-Location services/core
go test ./internal/catalogimport -run '^TestReadRun' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw 'read-run tests must fail before implementation' }
```

- [ ] **Step 3: Implement the typed service**

Add the query/detail types and `ReadRun` method using existing scope
normalization and tenant-capability authorization.

- [ ] **Step 4: Run GREEN**

```powershell
Push-Location services/core
go test ./internal/catalogimport -run 'Test(ReadRun|Service|Authorization)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 2: Adapt the generated query

**Files:**
- Modify: `services/core/internal/catalogimport/postgres.go`
- Modify: `services/core/internal/catalogimport/postgres_integration_test.go`

- [ ] **Step 1: Write failing adapter/hostile-scope tests**

Prove field mapping, nullable profile/hashes, enum/version/hash corruption,
cross-tenant/store/outlet concealment, cancellation, timeout, and DB failure.

- [ ] **Step 2: Implement the adapter**

Enter `db.WithTenant` once and invoke `GetCatalogImportRun` with all scoped
UUIDs. Validate signed versions before conversion, closed enums, hashes, and
bounded summary. Map `pgx.ErrNoRows` to product not-found.

- [ ] **Step 3: Run unit and integration gates**

```powershell
Push-Location services/core
go test ./internal/catalogimport -run 'Test.*ReadRun' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -v -tags=integration -p=1 ./internal/catalogimport -run 'Test.*ReadRun.*Integration' -count=1
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 3: Add the thin handler

**Files:**
- Create/modify: `services/core/internal/catalogimport/handlers.go`
- Create/modify: `services/core/internal/catalogimport/handlers_test.go`

This task executes only in the serialized V2-050 integration worktree after
the reviewed V2-025 service checkpoint merges.

- [ ] **Step 1: Write failing handler tests**

Cover response mapping, no mutation controls, capability-before-lookup,
full-scope concealment, safe dependency mapping, and privacy omissions.

- [ ] **Step 2: Implement one delegation**

Resolve trusted scope, parse the Chi path parameter, call `Service.ReadRun`
once, and map the exact response. Add no SQL, state inference, or hash
synthesis.

- [ ] **Step 3: Run handler tests**

```powershell
Push-Location services/core
go test ./internal/catalogimport -run 'TestCatalogImportRunDetailHTTP' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 4: Execute the explicit V2-050 handoff amendment

**Files:**
- Modify only the serialized V2-050 ownership manifest.

- [ ] **Step 1: Register route and controls**

Add exact metadata, tenant/object controls, bounded read rate limit, audit
event `catalog_import.run_read`, the approved `/v1/catalog-import` namespace
row, and route-version registration. Reserve any migration only after a fresh
global/worktree/applied scan.

- [ ] **Step 2: Emit OpenAPI/generated client**

Emit the exact response/envelope/enums/problems and operation
`getCatalogImportRun`. Generate TypeScript and a compiled usage test; do not
hand-edit generated output.

- [ ] **Step 3: Compose the existing service once**

Inject the already composed single `catalogimport.Service`; add no second
store/service or internal HTTP client.

- [ ] **Step 4: Run combined gates**

```powershell
Push-Location services/core
go test ./internal/catalogimport ./internal/httpserver ./cmd/core -run 'Test.*(CatalogImportRunDetail|CatalogImport|Route|Runtime|Composition)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm api:generate --report json --spec V2-025
corepack pnpm api:lint --report json --spec V2-025
corepack pnpm api:check-drift --report json --spec V2-025
corepack pnpm api:compat --report json --spec V2-025
corepack pnpm --filter @zapna/api-client-ts test
corepack pnpm --filter @zapna/api-client-ts typecheck
```

Run generation twice and require the second run clean.

## Verification, review, and stop boundary

- Run Go/pnpm/DB gates through `zapna-cloud-worker`; run
  `git diff --check` locally.
- Record commands, cwd, exits, selected/pass/fail/skip counts, duration,
  artifacts, source SHA, and worker lifecycle state. The root serialized queue
  owns termination and may retain the worker across adjacent queued gates.
- Require independent `gpt-5.6-luna` review at `high` (`xhigh` for confirmed
  RLS/auth risks) covering concealment, projection safety, validation, route
  controls, OpenAPI, generated client, and single-service composition.
- Stop after the reviewed combined checkpoint. Do not implement UI, invent
  projection hashes, expose rows/provenance, add migrations, or mutate state.

## Foundation Usage Evidence

- Owning slice: V2-025 import-run detail read.
- Dependencies: V2-004, V2-026, V2-050, V2-013.
- Domain persistence/RLS owner: V2-025.
- Idempotency foundation owner: V2-004.
- Auth/capability/audit owner: V2-026.
- Routes/OpenAPI/generated-client/central-runtime owner: V2-050.
- Release owner: V2-001.
- Forbidden/deferred: V2-048 and live POS/ERP.
- Existing foundations extended: catalogimport Service,
  `GetCatalogImportRun`, V2-050 route/OpenAPI/generator.
- New foundation introduced: No.
