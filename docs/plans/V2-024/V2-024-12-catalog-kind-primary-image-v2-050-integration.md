# V2-024 Catalog-Kind And Primary-Image V2-050 Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`, `test-driven-development`, `golang-swagger`, and `verification-before-completion` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish the stable V2-024 compatibility fields through the existing routes, OpenAPI snapshots, compatibility classifier, and generated TypeScript client in one serialized V2-050-owned checkpoint.

**Architecture:** No route is added. Persisted V2-024 state always contains the
closed fields after Plan 11; the two wire-request members become required only
through the bounded V2-050 controlled-cutover procedure below, after every old
consumer and deployment is proved drained.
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
- Modify: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Modify: `docs/plans/V2-050/V2-050-00-plan-index.md`
- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-contracts/openapi/core-service.v1.openapi.json`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify only through accepted V2-050 classification procedure:
  `packages/api-contracts/openapi/core.v1.compat-baseline.json`,
  `packages/api-contracts/openapi/core-service.v1.compat-baseline.json`,
  `packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json`
- Regenerate: `packages/api-client-ts/src/generated/core.ts`
- Modify: `packages/api-client-ts/package.json`
- Modify: generated-client manifest/artifacts emitted by the existing
  `api:generate` command and no other client
- Create: `packages/api-contracts/fixtures/v2-024/catalog-kind-primary-image-old-client.mjs`
- Create: `packages/api-contracts/fixtures/v2-024/catalog-kind-primary-image-compatibility.json`
- Create schema:
  `packages/api-contracts/fixtures/v2-024/catalog-publish-header-consumer-inventory.schema.json`
- Create schema:
  `packages/api-contracts/fixtures/v2-024/catalog-publish-header-migration.schema.json`
- Create schema:
  `packages/api-contracts/fixtures/v2-024/catalog-publish-body-consumer-inventory.schema.json`
- Create schema:
  `packages/api-contracts/fixtures/v2-024/catalog-publish-body-migration.schema.json`
- External input:
  `packages/api-contracts/fixtures/v2-024/catalog-publish-header-consumer-inventory.json`
- External input:
  `packages/api-contracts/fixtures/v2-024/catalog-publish-header-migration.json`
- External input:
  `packages/api-contracts/fixtures/v2-024/catalog-publish-body-consumer-inventory.json`
- External input:
  `packages/api-contracts/fixtures/v2-024/catalog-publish-body-migration.json`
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
- The storefront generated client covers only these five public response
  records: list `product.catalog_kind`, list `primary_image_state`, detail
  `product.catalog_kind`, detail `primary_image_state`, and visibility
  `primary_image_state`. The service OpenAPI covers those five plus snapshot
  `product.catalog_kind`, snapshot `primary_image_state`, and publish
  `listing_fanout_updated_count`. Internal publish and snapshot operation IDs
  remain absent from `core.ts`; no internal TypeScript client is introduced.
- Bump `@zapna/api-client-ts` by one minor from the serialized pre-change
  version (currently `1.0.0` to `1.1.0` only if no intervening release exists)
  and bind the package and generated-manifest hashes in evidence.

## Binding Terra Adjudication

- Select the one-time controlled, non-emergency internal publish cutover
  exception. Do not add a `/v2` route: the legacy operation has no safe
  semantics for an orderable listing that omits `primary_image_state`, and
  accepted V2-025 evidence does not bind `catalog_kind`.
- Amend FR-050-003 with exactly three literal, non-reusable exceptions:
  `v2_024_catalog_compatibility_required_response_addition_v1` and
  `v2_024_catalog_publish_internal_api_version_header_migration_v1` and
  `v2_024_catalog_kind_primary_image_state_publish_request_migration_v1`.
- The response exception is the atomic 13-record cross-artifact inventory:
  the five storefront records and the eight service records named above.
  It covers only those response members and their closed enum schemas; it
  covers no request, parameter, cursor, job, row, route, or unrelated response.
- The header exception covers only the semantic addition of required closed
  `X-Internal-API-Version: 1` to `POST /v1/internal/catalog/publish`. It covers
  no body, response, route, auth, idempotency, client, generated artifact, or
  baseline mutation and remains unusable until its own caller, telemetry, and
  zero-headerless-drain evidence passes.
- The body request exception covers only
  `POST /v1/internal/catalog/publish`,
  `CatalogPublishProductInput.catalog_kind`, and
  `CatalogPublishListingInput.primary_image_state`. It is executable only
  against the separately accepted header-only baseline/evidence and is
  unusable until
  authoritative staging and production deployment/service-identity inventory
  proves every caller known and cut over, route telemetry spans the longest
  retry/queue-retention window, and a pre-Plan-12B cutover checkpoint proves
  zero old instances,
  connections, and queued/in-flight publish work.
- Repository search is not consumer inventory. Missing, unverifiable, or
  unknown deployed callers block the request-wire cutover and route
  re-enablement, but do not block the review-clean Plan 12A V2-050 source and
  classifier foundation described below.

## Compatibility Rule

- Run ordinary V2-050 compatibility classification before editing any
  exception registry or baseline.
- Inventory repository consumers for diagnostic completeness, but authorize
  the in-place required request change only from the external deployment,
  service-identity, telemetry, and drain evidence specified above.
- Omitted, blank, or unknown `catalog_kind` or `primary_image_state` fails
  before storage and before idempotency begins. Do not infer either field,
  normalize an omission, or add a canonicalizer that makes an old request
  appear equivalent to the new required shape.
- Exercise the exact response exception through a Git-bound synthetic
  pre-change projection. Its live subset remains `not_applicable` before the
  fields are published and becomes applicable only for the exact 13 records
  after Plan 12B.
- Exercise the exact header and body exceptions through separate synthetic
  projections in Plan 12A. The header projection excludes both body members;
  the body projection excludes the header. Neither classifier may accept a
  combined mutation under one exception. Each live subset remains
  `not_applicable` until its own wire member(s) exist and remains `blocked`
  with empty IDs until its own external cutover preflight passes.
- Never refresh or edit frozen compatibility baselines to manufacture a pass.
  They remain byte-identical throughout this checkpoint.
- Execute the committed old generated client against representative new JSON
  responses for the three public operations and prove it ignores additive
  response members. Current public response types require the backend-emitted
  catalog/image fields. Internal publish/snapshot schemas are proved in the
  service contract and remain absent from the public client. No dynamic
  validator or parallel client is introduced.

## Tasks

For every RED task below, run the matching focused Go/Node command from
`Verification` through the cloud worker before changing the contract and
require a failure caused by the absent field/classification. After the minimum
source change or generated output, rerun it and require exit `0`; retain both
artifacts.

### Required execution order

1. Commit and independently review Plan 12A's classifier, schema, and evidence
   authority while all live subsets remain `not_applicable`.
2. Add the required closed `X-Internal-API-Version: 1` header in a separate
   header-only Huma/runtime commit that adds neither body member.
3. Accept canonical external header inventory, telemetry, and `cutover_drain`
   evidence against that exact header-only Git ancestor and service OpenAPI
   blob. Caller and queue-producer arrays may be empty when both staging and
   production attestations are complete and explicitly prove unregistered
   callers impossible; zero unknown callers remains mandatory.
4. Accept canonical external body preflight evidence, then execute Plan 12B
   for only the two required body members against the accepted header
   ancestor. Body caller and queue-producer arrays have the same attested-zero
   semantics.
5. Execute Plan 13 after the combined candidate exists. Plan 13 re-verifies
   the accepted header and body cutover checkpoints; it never first supplies a
   prerequisite needed to create Plan 12B.

### Task 1: Plan 12A — authorize and test the bounded V2-050 rules

- [ ] Amend the active V2-050 spec and Plan 00 index with the three exact named
  exceptions above; do not create a generic exception registry or emergency
  bypass.
- [ ] Add Git-derived synthetic pre-change projections and mutation tests for
  the exact 13 response records, one header parameter, and two request-body
  members. Add hostile combined-live proof that no single exception masks the
  other. Frozen compatibility baselines remain byte-identical.
- [ ] Keep all three live exception subsets `not_applicable`, with empty IDs and
  changes, until the corresponding wire members exist. Independently review
  this foundation commit before consuming it.

### Task 2: RED schema and generated-client tests

- [ ] Require exact enums on publish, list, detail, snapshot, and visibility
  schemas; require response fields, then set request requiredness only to the
  independently adjudicated migration outcome.
- [ ] Require both fields in safe examples and generated TypeScript unions.
- [ ] Require `listing_fanout_updated_count` in the service publish response
  schema and ordinary/fan-out examples; prove zero is
  emitted when no non-input sibling changes and a positive value counts each
  changed non-input sibling once.
- [ ] Prove internal publish and snapshot operation IDs and their internal
  response types remain absent from the storefront `core.ts`.
- [ ] After the controlled-cutover preflight passes, prove both publish request
  members are required in the service schema and omission fails before storage
  and idempotency. They are internal and do not enter the storefront client.
- [ ] Prove unknown values cannot pass the full-service OpenAPI/Huma request
  enums. Generated public-client proof is limited to the closed response
  unions; internal publish request enums and operation types remain absent
  from the storefront client.

### Task 3: RED compatibility and old-client tests

- [ ] Capture the pre-change V2-024 projection and byte-identical old client
  under the two fixture files above with SHA-256 stamps.
- [ ] Prove the byte-identical old public client parses new
  list/detail/visibility JSON, safely ignores every additive member, and
  exposes no secret/raw field. Prove snapshot and publish response additions,
  including zero and positive `listing_fanout_updated_count`, through the
  full-service OpenAPI/Huma compatibility fixtures rather than an invented
  public client surface.
- [ ] Prove removal, enum widening, wrong operation, request-field omission,
  wrong-path fan-out count, or any unrelated required response addition still
  fails compatibility.
- [ ] If the named exception is needed, prove it is atomic, non-emergency,
  ID-free, and cannot classify any surface outside the exact field/operation
  allowlist.

### Task 4: Collect external publish-cutover evidence

- [ ] Treat the separate header/body consumer inventories and migration files
  listed under Owned Shared Files as external-evidence inputs. Record
  inventory source, environment, owner, deployed SHA, collection time,
  telemetry window, request shape, queue/worker producer, and cutover status.
- [ ] Require platform/deployment-owner attestation that unregistered callers
  are impossible or are listed. Header evidence must prove the longest
  retry/queue telemetry window and zero headerless instances, connections,
  in-flight work, and queued work before the header baseline is accepted.
  Body evidence must independently prove no legacy-body caller/work remains.
  Empty caller or queue-producer arrays are valid only when both staging and
  production are present, their attestations are complete, unregistered
  callers are explicitly impossible, Git bindings match, and unknown callers
  remain zero.
  An unknown or unverifiable caller blocks Plan 12B.
- [ ] Reproduce ordinary `api:compat` classification. Never refresh a baseline,
  use an emergency exception, substitute repository search for deployment
  evidence, or claim a pass while any consumer is unknown.

### Task 5: Plan 12B — update the two body schemas and route inventory

- [ ] Starting from the independently accepted header-only ancestor, add only
  the two body fields and closed enums to existing V2-024 API types and
  examples. Do not combine or recreate the header migration in this commit.
- [ ] Keep route paths, operation IDs, auth classes, tenant sources,
  capabilities, idempotency scopes, rate-limit policies, problem codes, and
  audit actions unchanged.
- [ ] Assert every route still delegates to the Plan 11 deep module and no
  screen/client-local authority exists.

### Task 6: Wire the existing V2-029 readiness authority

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

### Task 7: Generate once from stable combined contract

- [ ] Run `api:generate` once after source schemas and classifier tests are
  stable.
- [ ] Accept only expected OpenAPI snapshots, V2-050 artifacts, and
  `packages/api-client-ts/src/generated/core.ts`.
- [ ] Bump and verify the public client package minor version and generated
  manifest; prove internal operation IDs remain absent.
- [ ] Prove generated output is deterministic by rerunning drift, not by hand
  editing generated files.

### Task 8: Focused verification, commit, and review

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
- [ ] Publish-request requiredness follows the recorded V2-050 controlled
  cutover, with complete external consumer/deployment/telemetry/drain evidence
  and no silent break or omission default.
- [ ] Old public-client executable proof passes; current public response types
  require the storefront catalog/image fields, internal publish/snapshot facts
  are proved by the service contract while remaining absent from `core.ts`,
  and omission of either new internal publish request member fails closed.
- [ ] Any compatibility exception is exact, bounded, non-emergency, mutation
  tested, independently reviewed, and cannot mask unrelated changes.
- [ ] Route/security/idempotency/runtime metadata is unchanged.
- [ ] No new route, client, foundation, image workflow, mapping behavior, or
  feature-flag dependency is introduced.
