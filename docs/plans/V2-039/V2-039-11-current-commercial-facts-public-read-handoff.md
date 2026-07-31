# V2-039 Current Commercial Facts Public Read Handoff Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the exact V2-039 product read contract and V2-050 handoff required for an operator to read the current outlet commercial configuration, including the valid unconfigured version-zero state.

**Architecture:** V2-039 remains the sole owner of commercial facts and the outlet/current-revision query. A new snapshot reader provides one shared query/scan seam for the existing quote reader, V2-026 target-facts source, and future thin HTTP handler; V2-050 alone registers the route, emits OpenAPI, generates clients, and composes runtime dependencies.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8, pgx v5, Huma v2, V2-026 authorization, V2-050 OpenAPI 3.1 and generated TypeScript clients.

---

## Authority and dependencies

- Owning product/spec: `docs/specs/V2-039-store-promotions-and-coupons.md`.
- Accepted V2-039 Plans 01-10 remain unchanged history.
- Required ancestors: reviewed V2-039 Plans 09-10, reviewed V2-026 Plans
  26-28, and the accepted V2-004/V2-050 foundations.
- This plan must merge before serialized V2-050 import-control-room
  integration registers or generates the commercial read.
- V2-048 and all promotion/coupon scope remain forbidden.

## Exact public contract

| Field | Contract |
|---|---|
| Method/path | `GET /v1/operator/commercial-configuration` |
| Operation ID | `getCurrentCommercialConfiguration` |
| Capability | `commercial.configuration.read` |
| Listener/auth | Public listener; bearer-authenticated tenant member |
| Scope | Tenant from authenticated context and store/outlet from trusted V2-026/V2-004 route-security context; no body or query scope |
| Object predicate | Exact tenant/store/outlet commercial-configuration scope; capability checked before lookup |
| Idempotency | None; do not require or consume `Idempotency-Key` |
| Expected-version input | None |
| Version output | Mandatory server-owned integer: `0` only for an existing outlet without a revision; otherwise `>=1` |
| Success envelope | `CommercialConfigurationCurrentEnvelope` |

The exact response data is:

```go
type CommercialConfigurationCurrentResponse struct {
	Configured                         bool   `json:"configured"`
	Version                            uint64 `json:"version"`
	MinimumOrderSubtotalPaise          *Paise `json:"minimum_order_subtotal_paise,omitempty"`
	DeliveryFeePaise                   *Paise `json:"delivery_fee_paise,omitempty"`
	FreeDeliverySubtotalThresholdPaise *Paise `json:"free_delivery_subtotal_threshold_paise,omitempty"`
}
```

Cross-field invariants:

- `configured=false` requires `version=0` and all three paise fields absent;
- `configured=true` requires `version>=1`, all paise fields present, and valid
  V2-039 facts;
- absent or wrong-scope outlet returns concealed `404 object.not_found`;
- missing capability returns `403 auth.capability_denied` before lookup;
- malformed trusted scope returns `422 request.validation_failed`;
- database, scan, corruption, cancellation, and timeout failures return
  `503 system.dependency_unready`;
- responses/problems omit scope IDs, actor IDs, SQL, DSNs, revision history,
  and unnecessary paise values.

The response version is the UI-visible precondition for the existing protected
activation. This read does not change activation's exact path, operation,
`Idempotency-Key`, request `expected_version`, or V2-026 step-up proof.

## File ownership

V2-039 product implementation may:

- create `services/core/internal/commercialconfig/current_snapshot.go`;
- create `services/core/internal/commercialconfig/current_snapshot_test.go`;
- create `services/core/internal/commercialconfig/current_snapshot_integration_test.go`;
- make bounded amendments to `reader.go`, `reader_postgres.go`,
  `step_up_target_source.go`, and their tests so all consumers reuse the same
  snapshot query/scan.

Only serialized V2-050 integration may modify the complete concrete
shared-file manifest in V2-025 Plan 05: catalogimport/commercialconfig handlers
and tests, `services/core/internal/httpserver/server.go`,
`services/core/internal/api/{route_record.go,openapi.go,problem.go}`, shared
route/security registry sources and generated metadata, focused httpserver
route inventory/security tests, `services/core/cmd/core/main.go`, both
committed core OpenAPI files and compatibility baselines, the repository-owned
compatibility baseline artifact, generated TypeScript exports/aliases and
fixtures, and `packages/api-client-ts/openapi-client-manifest.json`. Plan 11
product work edits none of those shared files. `/v1/operator` is an existing
V2-050 namespace; Plan 11 creates no parallel namespace or migration.

## Task 1: Add one current-snapshot authority

**Files:**
- Create: `services/core/internal/commercialconfig/current_snapshot.go`
- Create: `services/core/internal/commercialconfig/current_snapshot_test.go`
- Modify: `services/core/internal/commercialconfig/reader_postgres.go`
- Modify: `services/core/internal/commercialconfig/step_up_target_source.go`

- [ ] **Step 1: Write failing snapshot tests**

Cover configured facts, existing outlet without revision, absent outlet,
wrong returned scope, negative/corrupt version, partial nullable facts,
cancellation, timeout, and query failure. Assert errors contain no coordinates,
SQL, or row values.

- [ ] **Step 2: Run RED**

```powershell
Push-Location services/core
go test ./internal/commercialconfig -run '^TestCurrentSnapshot' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw 'snapshot tests must fail before implementation' }
```

- [ ] **Step 3: Implement the shared snapshot**

```go
type CurrentSnapshot struct {
	OutletExists bool
	Configured   bool
	Facts        Facts
}

type CurrentSnapshotReader interface {
	ReadCurrentSnapshot(context.Context, ReadCurrentQuery) (CurrentSnapshot, error)
}
```

Use one parameterized outlet plus latest-revision query. Scan nullable revision
fields into signed database types, reject partial/null-inconsistent facts, and
convert version only after validation. Preserve `Reader.ReadCurrent` semantics
for quote consumers by mapping an unconfigured snapshot to
`ErrCurrentNotFound`. Reuse the same internal query/scan from the V2-026
target-facts source.

- [ ] **Step 4: Run GREEN**

```powershell
Push-Location services/core
go test ./internal/commercialconfig -run 'Test(CurrentSnapshot|Reader|PostgresStepUpTargetFactsSource)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 2: Prove tenant/RLS behavior

**Files:**
- Create: `services/core/internal/commercialconfig/current_snapshot_integration_test.go`
- Modify: `services/core/internal/commercialconfig/reader_postgres_integration_test.go`
- Modify: `services/core/internal/commercialconfig/step_up_target_source_integration_test.go`

- [ ] **Step 1: Add migrated-head hostile-scope tests**

Use the established non-owner runtime identity. Prove configured,
unconfigured, absent, same UUID under another tenant, wrong store/outlet,
concurrent activation/read, cancellation, and database failure. Record
session/current users, non-superuser/NOBYPASSRLS state, owners, privileges,
RLS/FORCE-RLS, and exact tenant-policy shape.

- [ ] **Step 2: Run the database gate through `zapna-cloud-worker`**

```powershell
Push-Location services/core
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -v -tags=integration -p=1 ./internal/commercialconfig -run 'Test(CurrentSnapshot|CurrentReader|PostgresStepUpTargetFactsSource)Integration' -count=1
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

Zero selected tests, a skip, owner/migrator/admin execution, or missing
authority evidence blocks completion.

## Task 3: Supply the thin handler

**Files:**
- Create or modify: `services/core/internal/commercialconfig/handlers.go`
- Create or modify: `services/core/internal/commercialconfig/handlers_test.go`

This task executes only in the serialized V2-050 integration worktree after
the reviewed V2-039 snapshot checkpoint merges.

- [ ] **Step 1: Write failing handler tests**

Cover both success shapes, capability-before-lookup, wrong-scope concealment,
safe dependency failures, and absence of idempotency/expected-version input.

- [ ] **Step 2: Implement the minimum handler**

Inject `CurrentSnapshotReader` and the trusted request resolver. Map only the
contract above; add no SQL, auth middleware, role inference, version
allocation, or activation behavior.

- [ ] **Step 3: Run handler tests**

```powershell
Push-Location services/core
go test ./internal/commercialconfig -run 'TestCurrentCommercialConfigurationHTTP' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 4: Execute the V2-050 handoff

**Files:**
- Modify only the concrete serialized V2-050 shared-file manifest enumerated
  in V2-025 Plan 05 and repeated in this plan's File ownership section.

- [ ] **Step 1: Register exact route metadata**

Register the route with these exact `api.RouteRecord` policy keys:

| Key | Exact value |
|---|---|
| `Method`, `Path`, `OperationID` | `GET`, `/v1/operator/commercial-configuration`, `getCurrentCommercialConfiguration` |
| `RequestSchema`, `ResponseSchema` | `GetCurrentCommercialConfigurationRequest`, `CommercialConfigurationCurrentEnvelope` |
| `AuthAudience`, `AuthClass`, `AuthAdapter`, `TokenFreshness` | `tenant_member`, `bearer`, `ZapnaAuthAdapter`, `current_kratos_session` |
| `TenantSource`, `ObjectPredicate`, `Capability` | `jwt_membership`, `commercial_configuration_tenant_store_outlet_membership`, `commercial.configuration.read` |
| `IdempotencyScope`, `IdempotencyStrategy` | empty, empty |
| `RateLimitPolicyKey`, `AuditEvent` | `catalog.read.default.v1`, `commercial_configuration.current_read` |
| `GeneratedClientTag`, `PackageExportName` | `operator`, `getCurrentCommercialConfiguration` |
| `APIMajor`, `SchemaVersion`, `NamespacePathPrefix`, `LifecycleStatus` | `1`, `1.0.0`, `/v1/operator`, `active` |
| `ForceUpgradeAllowed`, `KillSwitchAllowed`, `MobileImpactRequired`, `Internal`, `Hidden` | `false`, `false`, `false`, `false`, `false` |

`ErrorCodes` is exactly `auth.capability_denied`, `object.not_found`,
`request.validation_failed`, `rate.limit_exceeded`,
`audit.write_unavailable`, and `system.dependency_unready`. There is no
step-up action, mutation guard, pagination, or idempotency key.

Persist one matching `api_route_version` row with `route_pattern`, `method`,
`api_major`, `schema_version`, `status`, `auth_class`,
`idempotency_required=false`, `force_upgrade_allowed=false`,
`kill_switch_allowed=false`, `mobile_impact_matrix={}`, and
`sunset_gate_evidence={}`. Reuse the active
`api_namespace_registry.path_prefix='/v1/operator'` row and prove its
segment-boundary/API-major match; do not update its owner or caller classes.
Emit request audit event `commercial_configuration.current_read` through the
standard V2-004 envelope keys `timestamp`, `level`, `service`, `environment`,
`request_id`, `trace_id`, `method`, `route_pattern`, `operation_id`,
`tenant_id_hash`, `actor_type`, `actor_id_hash`, `status`, `error_code`,
`latency_ms`, `idempotency_scope`, `idempotency_key_hash`,
`rate_limit_policy`, and `audit_event`; both idempotency values are empty. Add
no route-specific details other than bounded outcome/problem code. It contains
no raw tenant/store/outlet IDs, paise facts, actor ID, or revision. Registry
mutation evidence uses `api_version.route_registered` with the exact required
detail keys from
`services/core/internal/apiversioning/audit_payload.go`.

- [ ] **Step 2: Emit schemas and generated client**

Emit the exact response/envelope and cross-field invariants. Generate
`getCurrentCommercialConfiguration`; never hand-edit generated output.

- [ ] **Step 3: Compose one runtime dependency**

Construct the snapshot reader once from the production pool. Startup fails
closed if the route is enabled without its durable dependency.

- [ ] **Step 4: Prove registry and audit evidence**

Add focused route-record/startup reconciliation tests that assert every exact
key above and the reused `/v1/operator` namespace row in the exact evidence
artifact
`services/core/internal/apiversioning/v2_039_commercial_route_registry_integration_test.go`.
Preserve the namespace row query, route-version row query,
`api_version.route_registered` audit evidence ID, and route inventory artifact
in the V2-050 verification record.

- [ ] **Step 5: Run combined gates**

```powershell
Push-Location services/core
go test ./internal/commercialconfig ./internal/httpserver ./cmd/core -run 'Test.*(CommercialConfiguration|Commercial|Route|Runtime|Composition)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm api:generate --report json --spec V2-039
corepack pnpm api:lint --report json --spec V2-039
corepack pnpm api:check-drift --report json --spec V2-039
corepack pnpm api:compat --report json --spec V2-039
corepack pnpm --filter @zapna/api-client-ts test
corepack pnpm --filter @zapna/api-client-ts typecheck
```

Run generation a second time and require no diff.

## Verification, review, and stop boundary

- Run Go/pnpm/database gates through `zapna-cloud-worker`; run only Git and
  `git diff --check` locally.
- Record exact commands, cwd, exits, selected/pass/fail/skip counts, duration,
  artifacts, source SHA, and worker lifecycle state. The root serialized queue
  owns worker termination; an intermediate checkpoint must not stop a worker
  the root has explicitly retained for the next queued gate.
- Require a fresh independent `gpt-5.6-luna` review at `max` covering auth
  order, concealment, RLS, nullable scanning, version zero, OpenAPI, generated
  client, and runtime composition.
- Stop after the review-clean V2-050 checkpoint. Do not implement V2-013 UI,
  promotions, quote logic, a second commercial table, or rollout.

## Foundation Usage Evidence

- Owning product/spec slice: V2-039 commercial configuration.
- Foundation dependencies read: V2-004, V2-026, and V2-050.
- Downstream consumer only: V2-013; it is not a prerequisite.
- Domain persistence/RLS owner: V2-039.
- Foundation owner for idempotency: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for routes/OpenAPI/generated clients/central runtime:
  V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden/deferred: V2-048 and promotion scope.
- Existing foundations extended: commercial reader/target source and V2-050
  route/OpenAPI/generated client.
- New foundation introduced: No.
