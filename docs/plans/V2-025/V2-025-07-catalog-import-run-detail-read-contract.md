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
	Summary                  *PreviewSummary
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

State and stock mode are closed enums. The Postgres adapter scans each hash
into a nullable value and validates a present database value before
conversion; only a confirmed SQL `NULL` becomes the product detail's empty
string/absent value. The store and service preserve summary presence with
`*PreviewSummary`; a zero-value summary never stands in for SQL `NULL`. Every
present hash is the canonical prefixed lowercase SHA-256 form matching
`^sha256:[0-9a-f]{64}$`; reject a missing or wrong prefix, uppercase prefix or
hex, empty-but-present text, wrong length, non-hex, or surrounding whitespace
as corruption. Do not emit
`projection_hash`; V2-025 defines no generic projection-hash algorithm.

Exact state/presence matrix:

| State | `preview_hash` | `approved_decision_set_hash` | `summary` |
|---|---|---|---|
| `created`, `validating`, `validation_failed`, `cancelled`, `superseded` | Absent | Absent | Absent |
| `preview_ready`, `review_in_progress`, `approval_revoked` | Required canonical `sha256:` digest | Absent | Required and bounded |
| `approved`, `applying`, `applied`, `apply_failed`, `repair_required` | Required canonical `sha256:` digest | Required canonical `sha256:` digest | Required and bounded |

Any other presence combination is persisted-state corruption and maps to
`503 system.dependency_unready`; the handler never repairs, omits a required
value, or synthesizes one. Tests cover every state row and every invalid hash
form. `CatalogImportRunResponse.Summary` remains a pointer so JSON omission
matches the matrix.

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

Serialized V2-050 work alone owns the complete concrete shared-file manifest
in V2-025 Plan 05: catalogimport/commercialconfig handlers and tests,
`services/core/internal/httpserver/server.go`,
`services/core/internal/api/{route_record.go,openapi.go,problem.go}`, shared
route/security registry sources and generated metadata, focused httpserver
route inventory/security tests, `services/core/cmd/core/main.go`, both
committed core OpenAPI files and compatibility baselines, the repository-owned
compatibility baseline artifact, generated TypeScript exports/aliases and
fixtures, `packages/api-client-ts/openapi-client-manifest.json`, and the one
reserved V2-025 registry migration when required. Plan 07 product work edits
none of those shared files.

The route uses a new exact first-level namespace `/v1/catalog-import`, owned
by V2-025 for the operator import/publish surface. Before any route record
merges, the serialized V2-050 owner must obtain API-platform approval and
reserve one migration artifact as
`services/core/migrations/<allocator-reserved-version>_v2_025_catalog_import_namespace.sql`
after the required global/worktree/applied scan. That artifact adds the exact
`api_namespace_registry` row:

- `path_prefix='/v1/catalog-import'`, `api_major=1`,
  `owner_spec_id='V2-025'`, `owner_team='Catalog Import'`,
  `surface='catalog_import'`, `status='active'`;
- `allowed_callers=['tenant_owner','tenant_operator','generated_ui_client','internal_service']`;
- `allowed_template_values={}`.

The same migration extends the namespace surface/path allowlists only as
needed for exact `/v1/catalog-import` segment-boundary matching. Add
`services/core/internal/apiversioning/v2_025_catalog_import_registry_integration_test.go`
as the evidence artifact proving those exact values, one active row, no
wildcard, route-to-namespace/API-major consistency, non-owner migrated-head
execution, and clean duplicate/upsert behavior. It must not move the accepted
route under `/v1/catalog`.

No product-domain migration or SQLC generation is needed because
`GetCatalogImportRun` exists; the separately allocator-reserved V2-050
namespace/route-registry migration above is required. If the generated query
is absent at execution base, stop and amend this plan rather than add raw SQL
to a handler.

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
Run table tests for every state/presence row above, SQL `NULL` versus present
summary, and these exact rejected hash cases for both named hash fields:
missing prefix, wrong prefix, uppercase prefix, uppercase hex, short/long
length, non-hex, leading/trailing whitespace, and empty-but-present text.
Also prove an adapter-confirmed absent/empty value is rejected in every state
where the matrix requires that hash, while any present value is rejected in a
state where the matrix requires it absent.

- [ ] **Step 2: Implement the adapter**

Enter `db.WithTenant` once and invoke `GetCatalogImportRun` with all scoped
UUIDs. Validate signed versions before conversion, closed enums, hashes, and
bounded summary. Scan summary into presence-aware nullable fields and allocate
`*PreviewSummary` only when the complete bounded summary is present; reject a
partial summary. Map `pgx.ErrNoRows` to product not-found.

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
- Modify only the concrete serialized V2-050 shared-file manifest enumerated
  in V2-025 Plan 05 and repeated in this plan's Owned files section.
- Create the allocator-reserved namespace migration and exact registry
  integration-test artifact named in this plan only within that serialized
  lane.

- [ ] **Step 1: Register route and controls**

Register the route with these exact `api.RouteRecord` policy keys:

| Key | Exact value |
|---|---|
| `Method`, `Path`, `OperationID` | `GET`, `/v1/catalog-import/runs/{import_run_id}`, `getCatalogImportRun` |
| `RequestSchema`, `ResponseSchema` | `GetCatalogImportRunRequest`, `CatalogImportRunEnvelope` |
| `AuthAudience`, `AuthClass`, `AuthAdapter`, `TokenFreshness` | `tenant_member`, `bearer`, `ZapnaAuthAdapter`, `current_kratos_session` |
| `TenantSource`, `ObjectPredicate`, `Capability` | `jwt_membership`, `catalog_import_run_tenant_store_outlet_membership`, `catalog.import.run.read` |
| `IdempotencyScope`, `IdempotencyStrategy` | empty, empty |
| `RateLimitPolicyKey`, `AuditEvent` | `catalog.read.default.v1`, `catalog_import.run_read` |
| `GeneratedClientTag`, `PackageExportName` | `catalog-import`, `getCatalogImportRun` |
| `APIMajor`, `SchemaVersion`, `NamespacePathPrefix`, `LifecycleStatus` | `1`, `1.0.0`, `/v1/catalog-import`, `active` |
| `ForceUpgradeAllowed`, `KillSwitchAllowed`, `MobileImpactRequired`, `Internal`, `Hidden` | `false`, `false`, `false`, `false`, `false` |

`ErrorCodes` is exactly `auth.capability_denied`, `object.not_found`,
`request.validation_failed`, `rate.limit_exceeded`,
`audit.write_unavailable`, and `system.dependency_unready`. There is no
step-up action, mutation guard, pagination, or idempotency key.

Persist one matching `api_route_version` row with `route_pattern`, `method`,
`api_major`, `schema_version`, `status`, `auth_class`,
`idempotency_required=false`, `force_upgrade_allowed=false`,
`kill_switch_allowed=false`, `mobile_impact_matrix={}`, and
`sunset_gate_evidence={}`. Emit request audit event
`catalog_import.run_read` through the standard V2-004 envelope keys
`timestamp`, `level`, `service`, `environment`, `request_id`, `trace_id`,
`method`, `route_pattern`, `operation_id`, `tenant_id_hash`, `actor_type`,
`actor_id_hash`, `status`, `error_code`, `latency_ms`,
`idempotency_scope`, `idempotency_key_hash`, `rate_limit_policy`, and
`audit_event`; both idempotency values are empty. Add no route-specific details
other than bounded outcome/problem code. It contains no raw
tenant/store/outlet/run IDs, hashes, summary, actor ID, or row data. Registry
mutation evidence uses `api_version.namespace_created` and
`api_version.route_registered` with the exact required detail keys from
`services/core/internal/apiversioning/audit_payload.go`.

- [ ] **Step 2: Emit OpenAPI/generated client**

Emit the exact response/envelope/enums/problems and operation
`getCatalogImportRun`. Generate TypeScript and a compiled usage test; do not
hand-edit generated output.

- [ ] **Step 3: Compose the existing service once**

Inject the already composed single `catalogimport.Service`; add no second
store/service or internal HTTP client.

- [ ] **Step 4: Prove registry and audit evidence**

Run the named namespace integration test at migrated head and route-record
tests that assert every exact key above. Preserve the migration allocation
scan output, applied migration version, namespace/route row query output,
`api_version.namespace_created`/`api_version.route_registered` audit evidence
IDs, and route inventory artifact in the V2-050 verification record.

- [ ] **Step 5: Run combined gates**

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
- Dependencies: V2-004, V2-026, and V2-050.
- Downstream consumer only: V2-013; it is not a prerequisite.
- Domain persistence/RLS owner: V2-025.
- Idempotency foundation owner: V2-004.
- Auth/capability/audit owner: V2-026.
- Routes/OpenAPI/generated-client/central-runtime owner: V2-050.
- Release owner: V2-001.
- Forbidden/deferred: V2-048 and live POS/ERP.
- Existing foundations extended: catalogimport Service,
  `GetCatalogImportRun`, V2-050 route/OpenAPI/generator.
- New foundation introduced: No.
