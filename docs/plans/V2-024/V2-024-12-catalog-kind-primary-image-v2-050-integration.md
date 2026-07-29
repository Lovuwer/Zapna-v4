# V2-024 Catalog-Kind And Primary-Image V2-050 Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`, `test-driven-development`, `golang-swagger`, and `verification-before-completion` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish the stable V2-024 compatibility fields through the existing routes, OpenAPI snapshots, compatibility classifier, and generated TypeScript client in one serialized V2-050-owned checkpoint.

**Architecture:** No route is added. Persisted V2-024 state always contains the
closed fields after Plan 11; wire-request requiredness is decided through the
bounded V2-050 migration procedure below rather than imposed on old consumers.
The existing V2-050 generator/classifier remains the sole contract authority;
any request-migration decision or required-response exception is narrow,
evidence-bound, and independently reviewed rather than hidden by refreshing
baselines.

**Tech Stack:** Huma v2, Go 1.26.4, V2-050 route records and API gates, Redocly CLI, openapi-typescript, TypeScript 5.8.3.

---

## Prerequisites And Serialization

- Hard dependency: Plan 11 implementation and both independent reviews are
  clean at the exact source head.
- Acquire exclusive edit ownership of shared API/OpenAPI/generated-client/
  runtime files. No concurrent product or integration worktree may edit them.
- Use Ponytail at `full`, `verification-before-completion`,
  `zapna-with-tenant`, `zapna-pii-scrubber-india`, and
  `zapna-idempotency-pattern`.
- This plan adds no route, table, migration, capability, upload/image service,
  feature flag, mapping behavior, or V2-066 behavior.

## Owned Shared Files

- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `services/core/internal/api/route_record.go` only if required to bind the existing operation schema/classification
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/catalog_read_route_inventory_test.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/main_test.go`
- Modify: `services/core/cmd/core/upload_runtime.go` only to reuse the existing
  V2-029 guard/readiness resolver without adding a credential or service
- Modify: `services/core/cmd/core/upload_readiness_runtime_test.go`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`
- Modify: `docs/specs/V2-050-api-contract-and-generated-client-foundation.md`
- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-contracts/openapi/core-service.v1.openapi.json`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify only through accepted V2-050 classification procedure:
  `packages/api-contracts/openapi/core.v1.compat-baseline.json`,
  `packages/api-contracts/openapi/core-service.v1.compat-baseline.json`,
  `packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json`
- Regenerate: `packages/api-client-ts/src/generated/core.ts`
- Modify: generated-client manifest/artifacts emitted by the existing
  `api:generate` command and no other client
- Create: `packages/api-contracts/fixtures/v2-024/catalog-kind-primary-image-old-client.mjs`
- Create: `packages/api-contracts/fixtures/v2-024/catalog-kind-primary-image-compatibility.json`
- Create: `packages/api-contracts/fixtures/v2-024/catalog-publish-consumer-inventory.json`
- Create: `packages/api-contracts/fixtures/v2-024/catalog-publish-request-migration.json`
- Evidence: `docs/release/production-readiness/v2-024/reviews/12-catalog-kind-primary-image-v2-050/verification-commands.json`

## Contract Surface

- Persisted publish product input resolves an explicit `catalog_kind` with
  closed enum `packaged|fresh_produce`; persisted listing input resolves an
  explicit `primary_image_state` with closed enum `pending|ready|blocked`.
  Whether either member is wire-required is decided by the compatibility rule
  below and never by silently breaking old requests.
- Existing catalog list/detail/snapshot product output requires
  `catalog_kind`; listing output requires `primary_image_state`.
- Existing `POST /v1/internal/catalog/publish` response data requires
  `listing_fanout_updated_count`, the Plan 11 backend fact counting unique
  updated non-input sibling listings. It is a nonnegative integer and is
  always emitted, including zero.
- Existing visibility response includes `primary_image_state` so operators
  observe backend state but cannot set it through the visibility route.
- Examples cover ordinary packaged/pending and fresh-produce/ready cases using
  opaque UUIDs, integer paise, and fixed-scale quantity. They contain no
  object keys, signed URLs, filenames, raw rows, prompts, or customer data.
- Generated TypeScript fields are closed unions and nonoptional wherever the
  backend always emits them after Plan 11.

## Compatibility Rule

- Run ordinary V2-050 compatibility classification before editing any
  exception registry or baseline.
- Inventory every repository, generated-client, configured staging, and known
  deployment consumer of the existing publish operation. Bind path/version,
  owner, source SHA, request shape, and cutover status in the consumer fixture.
  An unknown consumer or unverifiable deployment blocks an in-place breaking
  request change.
- The only allowed backward-compatible omission behavior is:
  - omitted `primary_image_state` resolves to `pending` only when
    `is_orderable=false`; omission with `is_orderable=true` fails before
    storage, and an explicit blank/unknown value always fails;
  - omitted `catalog_kind` resolves to `packaged` only when accepted V2-025
    approval/provenance evidence cryptographically binds that ordinary
    packaged classification. Never infer it from upload/import kind, MRP,
    name, columns, or row contents. Without that proof, reject omission;
  - the normalized resolved values are included in request/idempotency hashes
    and stored-response replay exactly as explicit values are. Plan 12 owns the
    publish route's `idempotency.MiddlewareConfig.CanonicalizeBody`: it parses
    with the same strict request model, applies only the accepted omission
    rules, emits deterministic canonical JSON, and runs before
    `CanonicalRequestHash`.
- If both omission rules are proved safe, retain optional wire members for the
  old operation while current generated clients emit them. Do not later flip
  them to required without a new migration and consumer proof.
- If either omission cannot be safe, Terra must adjudicate exactly one path:
  - a controlled V2-050 in-place request exception with key
    `v2_024_catalog_kind_primary_image_state_publish_request_migration_v1`,
    bound only to the exact existing POST operation and these two fields,
    after every inventoried consumer is updated and old instances are drained
    to zero; mutation tests must prove unrelated request changes still fail; or
  - a versioned-route plan that preserves the old operation and blocks this
    plan until separately accepted.
  The controlled exception is not an emergency bypass and does not make an old
  request semantically safe before consumer cutover.
- If required response additions are accepted by the current classifier, keep
  the ordinary result and add no exception.
- If the current classifier rejects them, reuse the existing narrow
  required-response exception mechanism with exact key
  `v2_024_catalog_compatibility_required_response_addition_v1`. Bind it only
  to the named catalog-kind/primary-image-state fields on their existing
  V2-024 operations and exactly
  `POST /v1/internal/catalog/publish`
  `response.data.listing_fanout_updated_count`; request, route, parameter,
  cursor, row, job, and unrelated response changes remain ordinary
  compatibility failures.
- Never refresh or edit frozen compatibility baselines to manufacture a pass.
  Baseline files change only if the current V2-050 procedure explicitly
  requires a reviewed additive snapshot; otherwise they remain byte-identical.
- Execute the committed old generated client against representative new JSON
  responses and prove it ignores additive response members. Current generated
  request types must exactly reflect the independently adjudicated wire
  requiredness: optional when the proved omission-normalization path is
  retained, required only when the controlled request exception path is
  selected. Response types require the backend-emitted catalog/image fields
  and publish `listing_fanout_updated_count`. No dynamic validator or parallel
  client is introduced.

## Tasks

For every RED task below, run the matching focused Go/Node command from
`Verification` through the cloud worker before changing the contract and
require a failure caused by the absent field/classification. After the minimum
source change or generated output, rerun it and require exit `0`; retain both
artifacts.

### Task 1: RED schema and generated-client tests

- [ ] Require exact enums on publish, list, detail, snapshot, and visibility
  schemas; require response fields, then set request requiredness only to the
  independently adjudicated migration outcome.
- [ ] Require both fields in safe examples and generated TypeScript unions.
- [ ] Require `listing_fanout_updated_count` in the publish response schema,
  generated response type, and ordinary/fan-out examples; prove zero is
  emitted when no non-input sibling changes and a positive value counts each
  changed non-input sibling once.
- [ ] When request members remain optional, prove the current client can omit
  them only through the server's accepted fail-closed normalization rules and
  that its generated request properties are optional. When the controlled
  request exception path is selected, prove the generated request properties
  are required instead.
- [ ] Prove unknown values cannot enter generated current-client request types
  or pass server contract validation.

### Task 2: RED compatibility and old-client tests

- [ ] Capture the pre-change V2-024 projection and byte-identical old client
  under the two fixture files above with SHA-256 stamps.
- [ ] Prove the byte-identical old client parses new
  list/detail/snapshot/visibility and publish JSON with
  `listing_fanout_updated_count` at both zero and positive values, safely
  ignores every additive member, and exposes no secret/raw field.
- [ ] Prove removal, enum widening, wrong operation, request-field omission,
  wrong-path fan-out count, or any unrelated required response addition still
  fails compatibility.
- [ ] If the named exception is needed, prove it is atomic, non-emergency,
  ID-free, and cannot classify any surface outside the exact field/operation
  allowlist.

### Task 3: Decide and prove publish-request migration

- [ ] Commit the complete consumer inventory and reproduce ordinary
  `api:compat` classification before selecting a path.
- [ ] Prove the fail-closed omission/default rules and normalized
  idempotency/request hashes, or prove every consumer cut over and old
  deployment drained before using the exact V2-050 exception.
- [ ] Have Terra record the selected path and evidence. Never refresh a
  baseline, use an emergency exception, or claim a pass while any consumer is
  unknown.
- [ ] If optional omission is selected, bind the publish operation to one
  strict normalized-body canonicalizer through the existing V2-004
  middleware. Prove omitted/defaulted and explicit-equivalent requests produce
  the same canonical request hash and stored replay; a conflicting explicit
  value, malformed/unknown member, unsafe omission, tenant, actor, path, or
  scope change produces a different hash or fails before idempotency begins.

### Task 4: Update Huma schemas and route inventory

- [ ] Add the fields and closed enums to existing V2-024 API types and examples.
- [ ] Keep route paths, operation IDs, auth classes, tenant sources,
  capabilities, idempotency scopes, rate-limit policies, problem codes, and
  audit actions unchanged.
- [ ] Assert every route still delegates to the Plan 11 deep module and no
  screen/client-local authority exists.

### Task 5: Wire the existing V2-029 readiness authority

- [ ] Supply Plan 11's deep readiness/guard interface from the existing
  V2-029 caller-transaction resolver prerequisite and guard snapshot. Invoke
  it with the catalog transaction; do not call `ReadyImage`, open a nested
  transaction, or duplicate variant/readiness evaluation. Reuse the
  configured internal service identity and datastore; do not add another
  token, capability, route, client, or readiness evaluator.
- [ ] Fail startup when any enabled catalog publish/read/snapshot/visibility
  path lacks the required readiness resolver. Disabled catalog guards remain
  safe with no dependency call.
- [ ] Prove unavailable/malformed V2-029 guard snapshots, disabled public
  variants, emergency-safe states, wrong scope, and readiness query failures
  deny visibility/orderability with bounded errors and no existence leak.
- [ ] Inject the established V2-004 stored-response completion authority used
  by `StoredResponseCompletionFromContext` and `CompleteStoredResponseTx`.
  Fail startup for an enabled publish path when it is absent, and prove the
  exact response, catalog/stock writes, ledger, audit, and idempotency record
  share one `coredb.Tx`; do not add a second completion or recovery authority.

### Task 6: Generate once from stable combined contract

- [ ] Run `api:generate` once after source schemas and classifier tests are
  stable.
- [ ] Accept only expected OpenAPI snapshots, V2-050 artifacts, and
  `packages/api-client-ts/src/generated/core.ts`.
- [ ] Prove generated output is deterministic by rerunning drift, not by hand
  editing generated files.

### Task 7: Focused verification, commit, and review

- [ ] Run the exact commands below through `zapna-cloud-worker`, record all
  evidence, and run local `git diff --check`.
- [ ] Commit as `feat(v2-024): publish catalog image compatibility contract`.
- [ ] Run `codex-auto-review` at `xhigh` for schemas/classifier/old-client/
  generated drift and Terra at `xhigh` for V2-050 exception/source authority.
  Repair proved P0-P2 findings and repeat affected verification/reviews.

## Verification

Run only through `scripts/worker.ps1 run -RemoteCommand`:

```powershell
Push-Location services/core; go test ./internal/api ./internal/httpserver ./cmd/core -run "Test.*(V2024|Catalog).*(CatalogKind|PrimaryImage|Contract|Route|Runtime)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
node --experimental-strip-types --test --test-name-pattern "V2-024.*(catalog kind|primary image|required response|old client)" scripts/repo/api-gate.test.mjs
corepack pnpm api:generate --report json --spec V2-024
corepack pnpm api:lint --report json --spec V2-024
corepack pnpm api:check-drift --report json --spec V2-024
corepack pnpm api:compat --report json --spec V2-024
corepack pnpm repo:typecheck --report json
```

Local deterministic check:

```powershell
git diff --check
```

## Acceptance Criteria

- [ ] Existing V2-024 operations publish exact closed fields through one
  generated-client authority.
- [ ] Publish-request requiredness/defaulting follows the recorded V2-050
  migration decision, with a complete consumer inventory and no silent break.
- [ ] Old-client executable proof passes; current generated request types
  exactly match the recorded optional-or-required migration decision, current
  response types require the backend-emitted catalog/image fields and
  `listing_fanout_updated_count`, and any optional omission passes only through
  the accepted normalization/default tests.
- [ ] Any compatibility exception is exact, bounded, non-emergency, mutation
  tested, independently reviewed, and cannot mask unrelated changes.
- [ ] Route/security/idempotency/runtime metadata is unchanged.
- [ ] No new route, client, foundation, image workflow, mapping behavior, or
  feature-flag dependency is introduced.
