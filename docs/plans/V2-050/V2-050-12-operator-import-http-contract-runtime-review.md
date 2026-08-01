# V2-050 Operator Import HTTP, Contract, and Runtime Integration Independent Review Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `writing-plans` and
> `verification-before-completion`. Use Ponytail at `full`.

**Goal:** Independently review the exact implementation head produced by
`V2-050-11-operator-import-http-contract-runtime-integration.md` for the
serialized operator-import HTTP, OpenAPI, generated-client, and central-runtime
scope. This is a slice review, not production-readiness approval.

**Reviewer:** Dispatch a separate `gpt-5.6-luna` agent with reasoning effort
`max`. The implementation agent may not review or approve its own work. The
reviewer is read-only and receives the implementation diff, the dependency
SHA manifest, the route-contract fixture, generated-client manifest, and fresh
verification evidence.

## Review entry gate

Review only the exact implementation SHA named in the packet. Verify that the
base, each V2-029 Plan 14, 15, and 16 review-clean checkpoint, the
V2-033/V2-035/V2-025/V2-039 review-clean checkpoints, V2-025 Plan 12's scoped
decision resolver implementation SHA, V2-025 Plan 13's independent review-clean
SHA, V2-050 Plans 01-03 checkpoint, and both V2-024 Plan 18 implementation and
Plan 19 review SHAs are ancestors. A missing V2-029 Plan 14-16 checkpoint,
V2-025 Plan 12 or 13 checkpoint, Plan 18 implementation, or Plan 19
review-clean SHA is a hard block. Require the pre-migration API-platform owner
approval artifact to match the candidate SHA and recomputed hash of exactly
the `/v1/catalog-import` namespace plus its nine public route rows.
Confirm that the implementation did not edit V2-025 product persistence,
V2-024 Plan 18's deep module, V2-013 UI, V2-048, or V2-050 Plan12B exception
artifacts.

```powershell
git show --stat --oneline <implementation-sha>
git diff --name-status <base-sha> <implementation-sha>
git merge-base --is-ancestor <v2-029-plan14-review-clean-sha> <implementation-sha>
git merge-base --is-ancestor <v2-029-plan15-review-clean-sha> <implementation-sha>
git merge-base --is-ancestor <v2-029-plan16-review-clean-sha> <implementation-sha>
git merge-base --is-ancestor <v2-035-review-clean-sha> <implementation-sha>
git merge-base --is-ancestor <v2-025-review-clean-sha> <implementation-sha>
git merge-base --is-ancestor <v2-025-plan12-scoped-decision-resolver-implementation-sha> <implementation-sha>
git merge-base --is-ancestor <v2-025-plan13-scoped-decision-resolver-review-clean-sha> <implementation-sha>
git merge-base --is-ancestor <v2-039-review-clean-sha> <implementation-sha>
git merge-base --is-ancestor <v2-024-plan18-implementation-sha> <implementation-sha>
git merge-base --is-ancestor <v2-024-plan19-review-clean-sha> <implementation-sha>
```

## Review checklist

- [ ] **Contract authority:** Compare every route record with the frozen matrix
  in Plan 11 and the cited product handoff. Paths, operation IDs, schemas,
  namespace/API major, auth audience/adapter/freshness, trusted object
  predicate, capabilities, listener/hidden flags, rate/audit keys, guard,
  and closed enum modes are exact. No aliases, speculative `/operator/*`
  paths, or unregistered namespace values exist.

- [ ] **Registry authority and reconciliation:** Verify API-platform approval
  preceded the migration reservation and exactly covers `/v1/catalog-import`,
  API major `1`, V2-025 ownership, and all nine catalog-import public routes.
  Recompute the approval hash over only that namespace row and those nine
  routes. Confirm it excludes the other ten new rows, whose authority is the
  owning reviewed V2-035 handoff for seven mapping routes, V2-039 handoff for
  two commercial-configuration routes, and V2-024 Plans 18-19 handoff for one
  published-confirmation route.
  The forward migration inserts the namespace row and exactly 19 new public
  `api_route_version` rows across mapping, catalog-import, commercial
  configuration, and published confirmation. Prove startup bidirectionally
  reconciles those rows with `api.RuntimeRouteRecords` by extending the
  existing `RegistryStore.ListRouteVersions` query in
  `services/core/internal/apiversioning/route_scan.go`, not by adding a
  parallel registry reader. Confirm it returns a row slice and its exact
  joined projection contains route `route_version_id`, `namespace_id`,
  `route_pattern`, `method`, `api_major`, `schema_version`, `status`,
  `auth_class`, `idempotency_required`, `force_upgrade_allowed`,
  `kill_switch_allowed`, and `mobile_impact_matrix`, and joined namespace
  `path_prefix`, `api_major`, `owner_spec_id`, `owner_team`, `surface`,
  `allowed_callers`, `allowed_template_values`, and `status`, using exact
  aliases `route_api_major`, `route_status`, `namespace_api_major`, and
  `namespace_status`. It must fail readiness on missing, extra, duplicate,
  namespace/lifecycle/auth/idempotency/schema drift. Reproduce the duplicate
  case from
  `services/core/internal/apiversioning/testdata/v2-050-operator-import-duplicate-route-rows.json`:
  two distinct route IDs for `POST /v1/catalog-import/runs` at major `1` must
  fail before any lookup map is built. Reject any `map[key] = row` path that
  silently overwrites a duplicate.
  Existing V2-029/V2-033 rows are not duplicated and hidden internal routes
  are not published as public route-version rows.

- [ ] **HTTP safety and tenancy:** Prove auth/capability checks happen before
  lookup, exact tenant/store/outlet scope comes from trusted context, and
  missing or cross-scope objects are concealed with the accepted safe
  not-found problem. Body/query scope cannot override route security. Internal
  routes require `X-Internal-API-Version: 1`, use service identity, and are
  absent from public OpenAPI/client output.

- [ ] **Idempotency and versions:** For every mutation, verify the exact
  `Idempotency-Key` requirement, V2-004 scope and strategy, canonical request
  hash boundary, replay headers, and body location/name of every expected
  version. Reads do not consume idempotency. Apply does not open middleware or
  nested transactions; commercial activation retains its accepted one-guard,
  one-transaction order. Assert upload create scopes are exactly
  `upload.create.stock_sheet.v1`,
  `upload.create.fresh_produce_sheet.v1`, and
  `upload.create.product_image.v1`; mapping scopes are exactly
  `v2-035.mapping.run.create.v1`,
  `v2-035.mapping.suggestion.decision.v1`,
  `v2-035.mapping.profile.create.v1`,
  `v2-035.mapping.profile.activate.v1`, and
  `v2-035.mapping.profile.revoke.v1`; and V2-025 mutation scopes are exactly
  `catalog_import.create`, `catalog_import.validate`,
  `catalog_import.decision`, `catalog_import.identity_binding`,
  `catalog_import.approve`, `catalog_import.apply`, and
  `catalog_import.repair`.

- [ ] **V2-025 command projections:** Compare every transport request with the
  exact Plan 11 projection of `CreateCommand`, `ValidateCommand` plus complete
  `PreviewInput`/rows, `PreviewQuery`, `DecisionCommand`,
  `BindCatalogIdentityCommand`, `ApprovalCommand`,
  `ApprovedImportCommand`, and `RepairApplyCommand`. Verify snake-case aliases
  preserve product meaning; trusted tenant/store/outlet/request/actor,
  idempotency header, sealed authorization, authorization hash, and canonical
  request hash never come from JSON. Check optional `MappingProfile` nil versus
  present semantics, all expected versions, all apply/repair hashes and
  agreement fields, and exact closed classifications. Prove the decision path
  uses the V2-025 Plans 12-13 reviewed
  `ScopedDecisionCoordinateResolver.ResolveScopedDecisionCoordinate(ctx,
  trustedScope, decisionID)` handoff. It must resolve trusted
  tenant/store/outlet scope plus path `decision_id` to
  `ScopedDecisionCoordinate{DecisionID, ImportRunID, StagedRowID}`, conceal
  missing and cross-scope objects identically, and expose no transaction,
  writer, or persistence handle. V2-050 must never query V2-025 product tables
  or equate `DecisionID` with `StagedRowID`.

- [ ] **Protected actions:** Confirm V2-026 sealed authorization is obtained
  once, before idempotency, with the exact action keys and route patterns for
  catalog approve/apply/repair, mapping profile activate/revoke, and commercial
  activation. Verify target scope/hash/version and actor separation are not
  reconstructed in the adapter. Step-up error codes and safe problem bodies
  match the registered allowlist.

- [ ] **Problem and response contracts:** Check `application/problem+json`,
  request correlation, required V2-050 headers, status classes, closed state
  enums, count/hash presence rules, and redaction of source rows, provenance,
  actors, idempotency keys, signed URLs, and free-form error text. Unknown
  product errors fail closed to the accepted dependency-unready code. The
  published-confirmation adapter consumes Plan 18's typed seam and Plan 10/11
  outcome handoff, reports durable mismatches safely, and never infers success
  from transport or creates a projection/writer.

- [ ] **Runtime composition and failure behavior:** Verify `server.go` and
  `cmd/core/main.go` compose one instance per reviewed product seam, register
  only the route-record source, fail startup when an enabled dependency is
  absent, preserve listener separation/lifecycle controls, and remove no
  existing accepted upload/parse behavior. Search for duplicate registrations,
  direct HTTP calls, hidden route leakage, and V2-048 dependencies.

- [ ] **OpenAPI and generated client:** Re-run generation and compare hashes;
  output must be byte-identical. Verify every public operation appears once in
  `storefront-api.v1.openapi.json`, internal operations are filtered, every
  enum has `x-zapna-enum-mode`, common headers/problems are represented, and
  the TypeScript package/manifest source hash matches. No generated file is
  hand-edited and no compatibility baseline is refreshed. The V2-033
  `import_kind` exception remains exactly the accepted Plan 09/10 exception.

- [ ] **Scope and evidence:** Confirm no UI, rollout, release, persistence,
  catalog writer, identity allocator, Plan12B, POS/ERP, or payment behavior
  entered the diff. Reproduce each material P0-P2 finding with a focused test
  or deterministic gate before requesting repair. P3 style/nit findings do not
  block the slice.

## Focused review commands

The reviewer may run only read-only checks and focused reproductions; the root
orchestrator owns the full verification run.

```powershell
git diff --check <base-sha> <implementation-sha>
Push-Location services/core
go test ./internal/api ./internal/apiversioning ./internal/httpserver ./internal/mapping ./internal/catalogimport ./internal/catalog ./internal/commercialconfig ./cmd/core -run 'Test.*(Route|OpenAPI|Mapping|CatalogImport|Commercial|Confirmation|Runtime|Composition)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }

corepack pnpm api:check-drift --report json --spec V2-050
corepack pnpm api:compat --report json --spec V2-050
corepack pnpm storefront-api:usage --report json --spec V2-050
```

Record each command, exit code, pass/fail summary, and artifact path. If a
required command cannot run, report the exact environment/tool/approval
blocker; do not substitute static confidence.

## Verdict and repair loop

The reviewer writes one verdict for the exact head:

- `APPROVE_SLICE_SCOPE` — all checklist items pass, all required evidence is
  fresh, and no material finding remains.
- `BLOCK_SLICE_SCOPE` — any missing prerequisite, contract mismatch, security/
  tenancy issue, generated drift, forbidden scope, or unreproduced evidence
  gap remains.

P0-P2 findings include priority, exact path/line, reproduction, violated
contract/invariant, and the owning Plan 11 task. A valid finding restarts only
the affected implementation task, then requires fresh focused verification and
this independent review again. Do not broaden the fix or use the review to
approve production readiness; that decision remains
`V2-050-08-production-readiness-review.md`.
