# V2-050 — API Versioning Route Registry Connection

Status: active Phase 1 foundation amendment.

## Scope

V2-050 owns the database-backed projection of every compiled Core HTTP route
that participates in fail-closed startup reconciliation. Product
specifications own route behavior; V2-050 records their accepted route
metadata without changing that behavior.

For the current catalog implementation, V2-050 must register exactly:

- `GET /v1/catalog/categories`;
- `GET /v1/catalog/listings`;
- `GET /v1/catalog/listings/{listing_id}`;
- `POST /v1/operator/catalog/listings/{listing_id}/visibility`.

The registry projection must match `api.RuntimeRouteRecords` for namespace,
API major, schema version, lifecycle, auth class, idempotency requirement,
force-upgrade policy, and kill-switch policy. Missing, extra, duplicate, or
drifted rows fail startup reconciliation.

## Ownership and safety

- V2-024 remains the catalog behavior and data owner.
- V2-050 may add only forward, expand-only registry rows for these existing
  routes.
- The `/v1/catalog` rows use the existing catalog namespace. The visibility
  row uses the existing operator namespace.
- This amendment creates no route, handler, OpenAPI operation, generated
  client member, capability, product persistence, feature flag, or release
  approval.
- It does not enable V2-024 public catalog reads, operator visibility,
  ordering, legacy HTTP cutover, or production rollout.
- V2-048 is not a dependency.

## Acceptance

- One forward-only migration adds the four exact rows with unique IDs.
- A focused contract test proves registry/runtime parity.
- A database-backed integration test applies the clean chain through
  `integrationdb.OpenMigratedHead`, then reconciles the real compiled Core and
  OpenAPI inventories against that migrated registry with zero mismatches.
- Any pre-existing conflicting route key or route-version ID fails migration
  instead of being overwritten.
- The migration also applies through the existing V2-029 disposable migrator
  authority before its integrated host is relaunched.
- Core startup reconciliation passes without warning mode or bypass.
- Independent review finds no valid P0-P2 scope, security, migration, or
  reconciliation defect.
