# V2-050 Plan 13: Catalog Route Registry Connection

## Goal and authority

Connect four already-implemented V2-024 catalog HTTP route records to the
existing V2-050 database registry so fail-closed startup reconciliation sees
the same route set as `api.RuntimeRouteRecords`.

This is a V2-050 route-registry projection only. It adds no handler, OpenAPI
operation, generated client member, catalog behavior, permission, feature
flag, or cutover authority. V2-024 public catalog reads, operator visibility,
and ordering stay disabled in the bounded V2-013 operator host. Its dashboard
uses the already registered published-confirmation route. V2-024 Plan 12B
staging telemetry and attestations remain a later release gate.

Owning foundation: V2-050. Product contract source: the accepted V2-024 route
records already present in `services/core/internal/api/route_record.go`.
V2-048 is forbidden.

## Audited migration reservation

The merged migration history ends at
`202608030026_v2_026_import_control_room_action_enforcement.sql`.
`202608030050` is unused on all local refs and is reserved as:

`services/core/migrations/202608030050_v2_050_catalog_route_registry.sql`

The migration is forward-only and expand-only. Its down section retains route
registry evidence.

## Owned files

- `docs/specs/V2-050-api-versioning-route-registry-connection.md`
- `services/core/migrations/202608030050_v2_050_catalog_route_registry.sql`
- `services/core/internal/api/route_record_test.go`
- `services/core/cmd/core/v2_050_catalog_route_registry_integration_test.go`
- this plan, the V2-050 plan index, and its execution capsule

No other production path is owned.

## Task 1: RED the missing projection

- Add `TestV2050CatalogRouteRegistrySeedMatchesRuntimeContract`.
- Select exactly:
  - `GET /v1/catalog/categories`;
  - `GET /v1/catalog/listings`;
  - `GET /v1/catalog/listings/{listing_id}`;
  - `POST /v1/operator/catalog/listings/{listing_id}/visibility`.
- Parse the planned migration rows and compare method, route pattern,
  namespace, API major, schema version, lifecycle status, auth class,
  idempotency requirement, force-upgrade flag, and kill-switch flag with the
  existing runtime records.
- Require the three `/v1/catalog` rows to use namespace
  `00000000-0000-0000-0000-000000050113`, and the operator visibility row to
  use the existing operator namespace
  `00000000-0000-0000-0000-000000050102`.
- Require four unique, previously unused route-version IDs.
- On `zapna-cloud-worker`, run:

```powershell
Push-Location services/core
go test -count=1 -v ./internal/api -run '^TestV2050CatalogRouteRegistrySeedMatchesRuntimeContract$'
$code=$LASTEXITCODE
Pop-Location
exit $code
```

The first run must fail on the absent migration, not setup or zero selection.

Add
`TestV2050RuntimeRouteRegistryReconcileUsesCompiledCatalogRoutes` under the
integration build tag. It must:

- allocate a cryptographically unique disposable database through
  `integrationdb.OpenMigratedHead`;
- prove the migration ledger records `202608030050`;
- call `runtimeRoutesForReconcile` and `api.OpenAPIRouteKeys` from the real
  compiled Core inventory;
- call `apiversioning.ReconcileStartupRouteRegistry` in fail-closed `ci`
  mode;
- require zero mismatches; and
- query the four exact rows and require each route key and route-version ID
  exactly once with the planned metadata.

On `zapna-cloud-worker`, run:

```powershell
Push-Location services/core
go test -tags=integration -count=1 -v ./cmd/core -run '^TestV2050RuntimeRouteRegistryReconcileUsesCompiledCatalogRoutes$'
$code=$LASTEXITCODE
Pop-Location
exit $code
```

The first run must fail because the compiled catalog routes are absent from the
migrated registry, not because the integration environment is missing or the
selector ran zero tests.

## Task 2: Add the guarded forward-only V2-050 seed

- Insert exactly the four rows, with IDs
  `00000000-0000-0000-0000-000000050322` through
  `00000000-0000-0000-0000-000000050325`.
- Treat V2-050 as the canonical route-registry projection while retaining
  strict expand-only behavior: insert on a free route key and otherwise accept
  only an already-identical row. A conflicting route key, route-version ID,
  namespace, or contract field must raise and fail the migration; it must not
  silently overwrite foreign metadata.
- Do not delete, rewrite, or renumber an applied migration.
- Preserve V2-050 fail-closed reconciliation. Do not add a warning mode or
  bypass.
- Do not enable V2-024 public cutover flags as part of this task.

## Task 3: Focused verification and disposable fixture apply

Run through `zapna-cloud-worker`:

```powershell
Push-Location services/core
go test -count=1 -v ./internal/api -run '^TestV2050CatalogRouteRegistrySeedMatchesRuntimeContract$'
$testCode=$LASTEXITCODE
if ($testCode -eq 0) {
  go test -tags=integration -count=1 -v ./cmd/core -run '^TestV2050RuntimeRouteRegistryReconcileUsesCompiledCatalogRoutes$'
  $testCode=$LASTEXITCODE
}
Pop-Location
if ($testCode -ne 0) { exit $testCode }

corepack pnpm db:migration:check --report json --spec V2-050
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

The integration gate applies the committed migration chain only through
`integrationdb.OpenMigratedHead`, which delegates to the repository migrator
authority and creates an isolated disposable database. Do not run handwritten
SQL against shared state. Separately apply the committed chain through the
existing V2-029 disposable migrator authority before relaunching its integrated
host. Verify the migration ledger records `202608030050`, all four rows exist
once, and the integrated Core starts with V2-050 reconciliation passing.

## Independent review

A separate Luna-max reviewer is read-only and checks:

- exact V2-050 ownership and no V2-024 behavior/cutover expansion;
- migration ID uniqueness and forward-only safety;
- exact namespace, auth, lifecycle, and idempotency parity with runtime;
- no route/OpenAPI/generated-client duplication;
- current and fresh-database migration behavior;
- focused test selection and nonzero execution.

Confirmed P0-P2 findings are reproduced, repaired, reverified, and freshly
reviewed. P3 findings are recorded without blocking.

Acceptance is `APPROVE_SLICE_SCOPE` with no valid P0-P2 findings. This plan
does not approve V2-024 production cutover or overall V2-050 production
readiness.
