# V2-050 Operator Import HTTP, Contract, and Runtime Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `writing-plans`,
> `verification-before-completion`, `golang-swagger`, and
> `golang-documentation`. Use Ponytail at `full`.

**Goal:** Serialize the one shared V2-050 integration lane for the operator
import control room. Register the accepted V2-029 upload, V2-033 parse, V2-035
mapping, V2-025 catalog-import, V2-039 commercial-configuration, and forthcoming
V2-024 published-confirmation seams in the Go/Huma runtime, the committed
OpenAPI contract, and the generated TypeScript client. The result is a single
tenant-scoped `/v1` surface consumed later by V2-013; this plan stops before
the V2-013 UI.

**Architecture:** Product plans own domain services, persistence, transactions,
RLS, and sealed authorization. V2-050 owns only route records, thin HTTP
adapters, listener/security/lifecycle composition, OpenAPI, generated clients,
and contract gates. Every handler derives tenant/store/outlet from the trusted
V2-004/V2-026 request context, calls one reviewed product seam, and maps its
typed result through the shared `api.NewProblem` boundary. There is one runtime
composition per service; no product writer, HTTP-to-HTTP hop, parallel client,
or second transaction is introduced.

**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, V2-004 idempotency and
tenant/RLS context, V2-026 capability/step-up/audit controls, V2-050 route
registry/lifecycle/OpenAPI policy, OpenAPI 3.1, Redocly, Node.js 22.16.0,
pnpm 10.12.1, TypeScript 5.8.3, and `@zapna/api-client-ts`.

## Source authority and dependency gate

The worker must attach the exact reviewed implementation and review-clean SHAs
before writing code. The candidate base currently has the product code and
planning documents, but not the V2-024 Plan 18 implementation. Run the
following checks at the start and again immediately before generation and
runtime composition:

```powershell
git merge-base --is-ancestor d4acb76d475cc51079ffb9719983cc6bac7ddc3e HEAD
git merge-base --is-ancestor <v2-029-plan14-review-clean-sha> HEAD
git merge-base --is-ancestor <v2-029-plan15-review-clean-sha> HEAD
git merge-base --is-ancestor <v2-029-plan16-review-clean-sha> HEAD
git merge-base --is-ancestor <v2-033-review-clean-sha> HEAD
git merge-base --is-ancestor <v2-035-review-clean-sha> HEAD
git merge-base --is-ancestor <v2-025-review-clean-sha> HEAD
git merge-base --is-ancestor <v2-025-plan12-scoped-decision-resolver-implementation-sha> HEAD
git merge-base --is-ancestor <v2-025-plan13-scoped-decision-resolver-review-clean-sha> HEAD
git merge-base --is-ancestor <v2-039-review-clean-sha> HEAD
git merge-base --is-ancestor <v2-024-plan18-implementation-sha> HEAD
git merge-base --is-ancestor <v2-024-plan19-review-clean-sha> HEAD
git merge-base --is-ancestor <v2-050-01-02-03-review-clean-sha> HEAD
```

The angle-bracket values are execution inputs, not values to guess. A missing
or non-ancestor value blocks the lane. In particular, V2-024 Plan 18's
product-only typed read and Plan 19's independent review must be merged before
the published-confirmation handler is written. Plan 18 is the only authority
for the exported Go seam name and response type; this plan must consume that
accepted seam and must not invent a replacement interface.

V2-025 Plan 12's typed scoped-decision-resolver implementation SHA and Plan
13's independent review-clean SHA are separate hard prerequisites for Task 2.
Both ancestry checks must pass immediately before Task 2 begins. Their reviewed
handoff contract is named `ScopedDecisionCoordinateResolver`, with
`ResolveScopedDecisionCoordinate(ctx, trustedScope, decisionID)` returning
`ScopedDecisionCoordinate{DecisionID, ImportRunID, StagedRowID}`. The
`trustedScope` contains the authenticated tenant/store/outlet coordinate;
`decisionID` is the untrusted path value. Missing and cross-scope decisions
must return the same concealed not-found result. The contract exposes no
transaction, writer, or persistence handle.

Required source checkpoints are:

- V2-004 API/idempotency/tenant transaction and route-security foundations;
  V2-026 capability, step-up, audit, and auth adapter foundations; and the
  accepted V2-050 Plans 01-03 route registry/runtime/client gates.
- V2-029 Plans 01-07 plus the review-clean Plans 14-16 fresh-produce product,
  persistence, and contract/runtime integration checkpoints for the exact
  upload routes and artifacts. All three Plan 14-16 review-clean SHAs are
  mandatory ancestors. V2-033 Plans 13, 15, 27-29 own parse routes and the
  already accepted V2-050 `import_kind` response exception. Do not refresh a
  compatibility baseline.
- V2-035 reviewed handoff and `MappingProductHandoff()`; its runtime contract
  is the source of mapping paths, operation IDs, capabilities, idempotency
  scopes, pagination, guards, and problem codes.
- V2-025 Plans 01-13, including Plan 07 run-detail, Plan 08 identity binding,
  the Plan 10/11 read-only apply-outcome seam, Plan 12's
  `ScopedDecisionCoordinateResolver` implementation, and Plan 13's independent
  review. V2-025 Plan 05 is historical prose only; this V2-050 plan supersedes
  its shared transport, route-record, client, and runtime-composition work.
- V2-039 Plans 09-11 for current commercial facts and protected activation.
- V2-024 Plans 14-19 for the published confirmation response and exact
  `GET /v1/operator/imports/{import_run_id}/published-confirmation` seam.
- V2-013 Plans 01 and 04 for the downstream operation aliases and response
  compatibility. V2-013 Plan 02 and all UI work are downstream and excluded.

Before reserving `/v1/catalog-import`, the serialized lane must obtain written
API-platform owner approval for exactly the `/v1/catalog-import` namespace row
and the nine `/v1/catalog-import` public route rows below: API major `1`,
lifecycle `active`, and V2-025 ownership metadata included. Its projection hash
must exclude the other ten new public route rows. Those ten rows -- seven
V2-035 mapping, two V2-039 commercial-configuration, and one V2-024
published-confirmation row -- are authorized only by their owning reviewed
handoff SHAs named in this plan. The evidence must contain the approver
identity, decision time, candidate source SHA, and hash of exactly that
namespace-plus-nine-route projection. Missing, stale, conditional, differently
scoped, or post-migration approval blocks Task 1. Repository ownership or an
accepted V2-025 product plan does not substitute for this API-platform
decision, and the API-platform artifact must not be represented as approval of
the other ten rows.

The lane may not depend on V2-048 flags, kill switches, rollout APIs, or SDKs;
the product guards listed below are existing V2-025/V2-035/V2-024/V2-039
contracts. Do not add Plan 12B legacy body cutover, release rollout, catalog or
stock persistence, POS/ERP adapters, or a new foundation.

## Frozen contract matrix

The route records below are the only public operations this slice may add or
change. Existing upload and parse records are consumed without changing their
paths, operation IDs, schemas, or idempotency behavior. For new V2-025 routes,
the request/response envelope names are the serialized V2-050 names; their
fields are direct projections of the cited product commands/results, not new
domain DTOs. Contract tests must fail if a product handoff supplies a different
name or field set rather than silently aliasing it.

### Existing upload and parse operations consumed by the control room

| Method/path | Operation | Product schema source | Capability / idempotency |
|---|---|---|---|
| `POST /v1/uploads/stock-sheets` | `createStockSheetUpload` | V2-029 upload envelope | `upload.request`; `upload.create.stock_sheet.v1` |
| `POST /v1/uploads/fresh-produce-sheets` | `createFreshProduceSheetUpload` | V2-029 upload envelope | `upload.request`; `upload.create.fresh_produce_sheet.v1` |
| `POST /v1/uploads/product-images` | `createProductImageUpload` | V2-029 upload envelope | `upload.request`; `upload.create.product_image.v1` |
| `POST /v1/uploads/{upload_id}/finalize` | `finalizeUpload` | V2-029 upload metadata envelope | `upload.finalize.request`; `upload.finalize.v1` |
| `GET /v1/uploads/{upload_id}` | `getUploadMetadata` | `UploadMetadataEnvelope` | `upload.metadata_read`; none |
| `POST /v1/uploads/{upload_id}/cancel` | `cancelUpload` | `UploadMetadataEnvelope` | `upload.cancel`; `upload.cancel.v1` |
| `POST /v1/imports/parse-runs` | `createImportParseRun` | V2-033 parse envelope | `import.parser.parse.start`; `import_parser.parse_run.create` |
| `GET /v1/imports/parse-runs/{parse_run_id}` | `getImportParseRun` | V2-033 parse envelope | `import.parser.parse.read`; none |
| `GET /v1/imports/parse-runs/{parse_run_id}/rows` | `listImportParseRunRows` | V2-033 cursor page | `import.parser.parse.read`; none; cursor max 99 |

The hidden service routes
`GET /v1/internal/uploads/{upload_id}/ready-for-parse`,
`GET /v1/internal/uploads/{upload_id}/ready-image`,
`GET /v1/internal/imports/parse-runs/{parse_run_id}/sample`, and
`GET /v1/internal/imports/parse-runs/{parse_run_id}/handoff` remain internal,
use `X-Internal-API-Version: 1`, and never enter the storefront client.

### V2-035 mapping operations

These values come verbatim from `services/core/internal/mapping/runtime_contract.go`.

| Method/path | Operation / schema | Capability | Idempotency / version | Listener and guard |
|---|---|---|---|---|
| `POST /v1/mapping/runs` | `createMappingRun` / mapping run envelope | `mapping.run.create` | `v2-035.mapping.run.create.v1`; none | public; `mapping.suggestions.enabled`, emergency stop |
| `GET /v1/mapping/runs/{mapping_run_id}` | `getMappingRun` / mapping run envelope | `mapping.run.read` | none | public |
| `GET /v1/mapping/runs/{mapping_run_id}/suggestions` | `listMappingSuggestions` / cursor page | `mapping.run.read` | none; cursor fields and max/default from handoff | public; run-version bound |
| `POST /v1/mapping/suggestions/{suggestion_id}/decision` | `reviewMappingSuggestion` / suggestion envelope | `mapping.suggestion.review` | `v2-035.mapping.suggestion.decision.v1`; body `expected_version` | public; suggestions enabled, emergency stop |
| `POST /v1/mapping/runs/{mapping_run_id}/profiles` | `createMappingProfile` / profile envelope | `mapping.profile.create` | `v2-035.mapping.profile.create.v1`; none | public |
| `POST /v1/mapping/profiles/{mapping_profile_id}/activate` | `activateMappingProfile` / profile envelope | `mapping.profile.activate` | `v2-035.mapping.profile.activate.v1`; body `expected_version` | public; V2-026 `mapping_profile_activate`, profile activation, emergency stop |
| `POST /v1/mapping/profiles/{mapping_profile_id}/revoke` | `revokeMappingProfile` / profile envelope | `mapping.profile.revoke` | `v2-035.mapping.profile.revoke.v1`; body `expected_version` | public; V2-026 `mapping_profile_revoke` |
| `GET /v1/internal/mapping/runs/{mapping_run_id}` | `internalGetMappingRun` / internal run envelope | `mapping.run.read` | none | internal service listener; `X-Internal-API-Version: 1` |
| `GET /v1/internal/mapping/profiles/{mapping_profile_id}` | `internalGetMappingProfile` / internal profile envelope | `mapping.profile.read` | none | internal service listener; `X-Internal-API-Version: 1` |

`GET /v1/mapping/profiles/active` is a product-service method used by the
mapping workflow, not a route in `MappingProductHandoff`; do not publish it
without a reviewed contract amendment.

### V2-025 catalog-import operations

The product contract fixes the paths, commands, capability strings, and stable
problem codes. The operation/schema names below are the single V2-050 route
record names; generated artifacts and V2-013 must use these names exactly.

| Method/path | Operation / schema | Capability | Idempotency and expected version | Protected/guard |
|---|---|---|---|---|
| `POST /v1/catalog-import/runs` | `createCatalogImportRun` / `CatalogImportRunEnvelope` | `catalog.import.run.create` | transaction-owned stored response, scope `catalog_import.create`; no expected version | `catalog_import.create.enabled`; emergency pause denies |
| `GET /v1/catalog-import/runs/{import_run_id}` | `getCatalogImportRun` / `CatalogImportRunEnvelope` | `catalog.import.run.read` | none; response `version >= 1` | none |
| `POST /v1/catalog-import/runs/{import_run_id}/validate` | `validateCatalogImportRun` / `CatalogImportRunEnvelope` | `catalog.import.validate` | transaction-owned stored response, scope `catalog_import.validate`; body `expected_run_version` | `catalog_import.validate.enabled`; emergency pause denies |
| `GET /v1/catalog-import/runs/{import_run_id}/preview` | `getCatalogImportPreview` / `CatalogImportPreviewEnvelope` | `catalog.import.run.read` | none; bounded cursor/limit from product preview contract | none |
| `POST /v1/catalog-import/rows/{decision_id}` | `recordCatalogImportDecision` / `CatalogImportDecisionEnvelope` | `catalog.import.decision.write` | transaction-owned stored response, scope `catalog_import.decision`; body run/row versions and exact decision projection | validate/decision guard; emergency pause denies |
| `POST /v1/catalog-import/rows/{decision_id}/identity-binding` | `bindCatalogImportRowIdentity` / `CatalogIdentityBindingEnvelope` | `catalog.import.decision.write` | transaction-owned stored response, scope `catalog_import.identity_binding`; body run/row versions and exact selections | validate/decision guard; no step-up |
| `POST /v1/catalog-import/runs/{import_run_id}/approve` | `approveCatalogImportRun` / `CatalogImportApprovalEnvelope` | `catalog.import.approve` | transaction-owned stored response, scope `catalog_import.approve`; exact approval projection | V2-026 `catalog_import_approve`; `catalog_import.approve.enabled`; emergency pause denies |
| `POST /v1/catalog-import/runs/{import_run_id}/apply` | `applyCatalogImportRun` / `CatalogImportApplyEnvelope` | `catalog.import.apply` | transaction-owned stored response, scope `catalog_import.apply`; exact apply projection | V2-026 `catalog_import_apply`; `catalog_import.apply.enabled`; emergency pause denies |
| `POST /v1/catalog-import/runs/{import_run_id}/repair` | `repairCatalogImportRun` / `CatalogImportRepairEnvelope` | `catalog.import.repair` | transaction-owned stored response, scope `catalog_import.repair`; exact repair projection | V2-026 `catalog_import_repair`; repair is preserved during emergency pause |

The seven mutation scopes above are source constants, including their
underscore spelling and lack of an added `.v1` suffix. V2-050 route records,
OpenAPI extensions, idempotency tests, and audit assertions must use exactly:
`catalog_import.create`, `catalog_import.validate`,
`catalog_import.decision`, `catalog_import.identity_binding`,
`catalog_import.approve`, `catalog_import.apply`, and
`catalog_import.repair`. Generic middleware must not own their transactions.
The same source file also defines `catalog_import.revoke` and
`catalog_import.supersede`; neither has an approved public route in this
matrix, so Plan 11 must not register or generate either operation.

### Exact V2-025 transport-to-command projections

Transport JSON uses the snake-case aliases below and constructs the named
product command without adding, dropping, deriving from unrelated fields, or
renaming semantic values. `IdempotencyKey` comes only from the
`Idempotency-Key` header. `Authorization`, `authorizationHash`, and
`CanonicalRequestHash` are server-owned. `Scope.TenantID`, `Scope.StoreID`,
`Scope.OutletID`, `Scope.RequestID`, and `Scope.ActorID` come only from the
trusted V2-004/V2-026 request context and are never accepted from JSON or
query parameters.

- `CreateCommand`: JSON is `import_run_id`, `parse_run_id`,
  `parse_run_version`, optional `mapping_profile`, and
  `stock_mutation_mode`. `mapping_profile` is absent for `nil`; when present
  it is exactly `{profile_id, version}` with a canonical UUID and
  `version >= 1`. Do not collapse absence into an empty object or infer the
  parse generation. `stock_mutation_mode` is the closed
  `apply_stock|catalog_only` enum.
- `ValidateCommand`: `{import_run_id}` supplies `ImportRunID`; JSON supplies
  `expected_run_version` plus the non-scope members of `PreviewInput`:
  `parse_run_id`, `parse_run_version`, optional `mapping_profile`,
  `stock_mutation_mode`, and the complete `rows` array. The adapter injects
  trusted tenant/store/outlet into `PreviewInput` and rejects any body aliases
  for them. Each row is exactly `PreviewRow`: `coordinate`, `candidate`,
  `issues`, optional `duplicate_candidates`, `decision`,
  `decision_version`, optional `observation`, and optional
  `approved_row_hash`; internal `DecisionID` is never accepted or emitted.
  `coordinate` is exactly `source_sheet_name`, `source_row_number`,
  `staged_row_id`, and `row_sha256`. `candidate` is exactly a `fields` map
  keyed only by the product `CandidateField` enum. `issues` uses only the
  product `IssueCode` enum; every `duplicate_candidates` item is another exact
  `RowCoordinate`; `decision` is
  `accept|edit_accept|reject|hold`. A present validation-row `observation` is
  exactly `kind`, `source_reference`, `original_value`, `timezone`,
  `precision`, `evidence_hash`, `normalized_at`, `server_received_at`, and
  optional `attested_by_actor_id` from the product `ObservationProvenance`
  value. No handler-generated row, issue, hash, observation, parse version, or
  mapping profile may stand in for this input. Product `BuildPreview` and the transaction's
  `deriveTrustedPreview` remain the two accepted normalization/recheck layers.
- `PreviewQuery`: `{import_run_id}` supplies `ImportRunID`; the decoded cursor
  projects to optional `After` with the exact `RowCoordinate` fields and
  `limit` projects to `Limit`, constrained to `1..200`. No expected version or
  idempotency key is accepted.
- `DecisionCommand`: the scoped `{decision_id}` object predicate must resolve
  and verify the immutable decision coordinate before the call; it may not be
  treated as a staged-row alias. JSON supplies `import_run_id`,
  `staged_row_id`, `expected_run_version`, `expected_row_version`, `decision`,
  optional `approved_candidate`, optional `observation`, and
  `reopen_revoked_approval`. The resolved decision must match the supplied run
  and staged row or return concealed not-found. `approved_candidate` is the
  complete `NormalizedCandidate.fields` map. `observation` projects
  `Kind`, `SourceReference`, `OriginalValue`, `Timezone`, `Precision`, and
  `EvidenceHash`; for `operator_attested`, `AttestedByActorID` is injected
  from trusted actor context, and for other kinds it is empty. A body actor ID
  is rejected. The flagged reopen path retains its additional approve
  capability/guard and is not a new route.
- `BindCatalogIdentityCommand`: `{decision_id}` supplies `DecisionID`; JSON
  supplies `import_run_id`, `expected_run_version`, `expected_row_version`,
  and `selections`. `selections` is the exact
  `CatalogRowIdentityRequest`: `binding_row_id` plus `category`, `product`,
  `listing`, and `stock`; each entity is exactly `disposition`,
  `selected_id`, `expected_version`, `rename_intent`, and `approved_name`.
  The scoped decision predicate verifies that `binding_row_id`, run, and
  decision belong to the same tenant/store/outlet coordinate. The transport
  cannot supply allocated IDs, state hashes, binding hashes/versions, or
  product scope.
- `ApprovalCommand`: `{import_run_id}` supplies `ImportRunID`; JSON is exactly
  `expected_run_version`, `expected_preview_hash`, and
  `approval_evidence_ref`. The adapter passes the sealed
  `catalog_import_approve` authorization; it does not expose authorization
  hashes or actor/scope aliases.
- `ApprovedImportCommand`: `{import_run_id}` supplies `ImportRunID`; JSON is
  exactly `apply_ledger_id`, `expected_run_version`,
  `expected_apply_version`, optional `expected_attempt_fence_digest`,
  `preview_hash`, `approved_rows_hash`, `approved_decision_set_hash`,
  `catalog_publish_rows_hash`, `approval_evidence_hash`, `provenance_hash`,
  and `identity_binding_set_hash`. The adapter passes the sealed
  `catalog_import_apply` authorization. It does not accept mutation counts,
  catalog results, before/after hashes, canonical hashes, or scope.
- `RepairApplyCommand`: `{import_run_id}` supplies `ImportRunID`; JSON is
  exactly `apply_ledger_id`, `expected_run_version`,
  `expected_apply_version`, `recovery_evidence_id`,
  `recovery_fact_digest`, `classification`, `agreement`,
  `catalog_publish_rows_hash`, `before_hash`, and `after_hash`.
  `agreement` is exactly `apply_ledger_id`,
  `identity_binding_set_hash`, `catalog_publish_input_hash`,
  `catalog_publish_ledger_id`, and `stored_response_hash`.
  `classification` is closed to
  `confirmed_rollback|confirmed_committed|ambiguous_or_mismatch`; committed
  fields obey the product presence rules. The adapter passes sealed
  `catalog_import_repair` authorization and accepts no canonical hash, actor,
  scope, or idempotency field in JSON.

V2-025 Plan 12 must implement, and Plan 13 must independently review,
`ScopedDecisionCoordinateResolver.ResolveScopedDecisionCoordinate(ctx,
trustedScope, decisionID)`. It resolves a path `decision_id` inside trusted
tenant/store/outlet scope to
`ScopedDecisionCoordinate{DecisionID, ImportRunID, StagedRowID}` and conceals
missing and cross-scope objects identically. Task 2 must consume that reviewed
product-owned seam for both decision and identity-binding predicates. V2-050
must not read V2-025 product tables, expose a product persistence handle,
reinterpret `DecisionID` as `StagedRowID`, or manufacture a coordinate.

All catalog-import paths use the `/v1/catalog-import` namespace owned by
V2-025. After the API-platform approval gate, the route-registry migration
must reserve one allocator-approved identifier after the
global/ref/worktree/applied-state scan required by Plan 07; do not write a
guessed migration number. Approval/apply/repair must pass the sealed V2-026
authorization directly to the product service. Apply enters the product's one
deep transaction; middleware must not begin a second transaction.

Stable product problem codes are the exact V2-025 set:
`catalog_import.parse_run_not_staged`,
`catalog_import.mapping_profile_required`,
`catalog_import.validation_failed`, `catalog_import.price_above_mrp`,
`catalog_import.missing_required_field`, `catalog_import.duplicate_identity`,
`catalog_import.unsafe_image`, `catalog_import.preview_stale`,
`catalog_import.approval_required`, `catalog_import.apply_failed`,
`catalog_import.stock_observation_time_required`,
`catalog_import.stock_rebase_conflict`, and
`catalog_import.feature_disabled`. The shared allowlist additionally contains
only the applicable auth, not-found, validation, idempotency, rate-limit,
audit-unavailable, version-conflict, and dependency-unready codes already
registered by V2-004/V2-026. Unknown product errors fail closed as
`system.dependency_unready`; no free-form error text crosses the boundary.

### V2-039 and forthcoming V2-024 operations

| Method/path | Operation / schema | Capability | Idempotency/version | Protected/guard |
|---|---|---|---|---|
| `GET /v1/operator/commercial-configuration` | `getCurrentCommercialConfiguration` / `CommercialConfigurationCurrentEnvelope` | `commercial.configuration.read` | none; response version `0` or `>=1` | public; exact tenant/store/outlet scope |
| `POST /v1/operator/commercial-configuration/activations` | `activateCommercialConfiguration` / product activation response | `commercial.configuration.activate` | `commercial.configuration.activate.v1`; body expected version and three paise facts | V2-026 `commercial_configuration_activate`; protected resource target |
| `GET /v1/operator/imports/{import_run_id}/published-confirmation` | `getOperatorImportPublishedConfirmation` / `CatalogPublishedImportConfirmationEnvelope` | `catalog.import.run.read` | none; response durable run `version >= 1` | public; `catalog.published_reads.enabled`; exact trusted scope |

The V2-039 activation adapter must call the accepted protected route guard once
and pass the sealed authorization to `commercialconfig.ActivationService`; it
must preserve `commercial.configuration.activate.v1`, the exact target hash,
and the one transaction/idempotency order. The V2-024 confirmation adapter is a
read-only call to Plan 18's accepted typed seam and the V2-025 Plan 10/11
transaction-bound outcome read. It never requires `Idempotency-Key`, expected
version, mutation lock, audit mutation, or an HTTP client.

The confirmation response is exactly the Plan 18 state matrix: import-run
states `created|validating|preview_ready|review_in_progress|approved|applying|applied|validation_failed|approval_revoked|apply_failed|repair_required|cancelled|superseded`; apply states `pending|approval_revoked|applied|failed|repair_required|rolled_forward|null`; confirmation states `not_applied|pending|confirmed|failed|repair_required`; projection states `not_observed|current|partially_superseded|superseded`; durable run `version`; optional apply/receipt IDs, exact counts, and safe `problems`. Missing or mismatched durable facts map to `system.dependency_unready`, never inferred success. The adapter must not resurrect the deleted ownerless confirmation type or add a projection hash.

Every external response uses V2-050 required headers
`X-Request-Id`, `X-Zapna-Api-Version: v1`, `X-Zapna-Schema-Version`, and the
correct `Content-Type`; errors use `application/problem+json` and a stable
request ID. Internal listeners require `X-Internal-API-Version: 1` and are
hidden from public route discovery and the storefront generated client.

## Owned files and task order

Each checkbox is one executable action. A worker must stop at a failed
prerequisite rather than create a parallel adapter or speculative contract.

- [ ] **Task 1 — record the dependency and contract freeze.**
  - Verify the API-platform owner approval artifact before any migration,
    route-record, handler, or OpenAPI edit. Recompute the route/namespace
    projection hash over only the `/v1/catalog-import` namespace row and its
    nine public route rows, and require exact equality with the approved
    artifact. Record the owning reviewed V2-035, V2-039, and V2-024 handoff
    SHAs as the authority for the other ten new public rows; do not include
    those rows in the API-platform approval hash.
  - Add a route-contract fixture and focused tests beside
    `services/core/internal/api/route_record.go` that assert every row in the
    matrices above, the `/v1/catalog-import` namespace ownership, exact
    operation IDs, schema names, capability/object-predicate/auth values,
    idempotency scope/strategy, expected-version location, guard, listener,
    internal/hidden flags, rate/audit keys, and closed enum modes.
  - Perform the required migration allocator/ref/worktree/applied-state scan
    before reserving the route-registry migration. That one forward migration
    inserts the approved `/v1/catalog-import` `api_namespace_registry` row and
    one `api_route_version` row for each of the 19 new public routes: seven
    V2-035 mapping routes, nine V2-025 catalog-import routes, two V2-039
    commercial-configuration routes, and the V2-024 published-confirmation
    route. Each row freezes the exact method/path pattern, operation/schema
    identity, API major `1`, schema version, lifecycle `active`, auth class,
    idempotency requirement, expected-version metadata, owner, and
    force/kill/mobile/internal/hidden booleans from the matrices. Existing
    V2-029/V2-033 routes are reconciled but not duplicated. Hidden internal
    mapping routes stay out of the public route-version rows.
  - Extend the startup route-registry reconciliation so the active database
    projection and `api.RuntimeRouteRecords` are bidirectionally exact before
    listeners become ready. Extend the existing
    `RegistryStore.ListRouteVersions` startup query in
    `services/core/internal/apiversioning/route_scan.go`; do not add a parallel
    registry reader. Change its result from a keyed map to a row slice. The
    joined query must return the exact route fields
    `route_version_id`, `namespace_id`, `route_pattern`, `method`, `api_major`,
    `schema_version`, `status`, `auth_class`, `idempotency_required`,
    `force_upgrade_allowed`, `kill_switch_allowed`, and
    `mobile_impact_matrix`, plus joined namespace fields `path_prefix`,
    `api_major`, `owner_spec_id`, `owner_team`, `surface`, `allowed_callers`,
    `allowed_template_values`, and `status`. Use the exact aliases
    `route_api_major`, `route_status`, `namespace_api_major`, and
    `namespace_status`. Compare every field against the corresponding
    route-record/namespace projection. Startup fails closed for a missing,
    extra, duplicate, namespace-mismatched,
    lifecycle-mismatched, or idempotency/auth/schema-divergent row.
    Reconciliation must count/group rows by normalized
    `(method, route_pattern, api_major)` before constructing any lookup; a
    second row is an error and must never silently replace the first with
    `map[key] = row`. Add
    `services/core/internal/apiversioning/testdata/v2-050-operator-import-duplicate-route-rows.json`
    with two distinct `route_version_id` values for
    `POST /v1/catalog-import/runs` at API major `1`, and prove readiness fails
    on that fixture. Focused tests start from migrated head, prove all 19
    public rows reconcile, mutate each protected field in turn, and require
    readiness failure before handler invocation. Record
    `api_version.namespace_created` and `api_version.route_registered`
    evidence without bodies, IDs beyond route patterns, or caller data.
  - Read the Plan 18 handoff manifest and record its exported type/function
    names in the fixture; if the reviewed seam is missing, stop with a
    dependency-unready report.
  - Files: `services/core/internal/api/route_record.go`,
    `services/core/internal/api/route_record_test.go`,
    `services/core/internal/apiversioning/v2_025_catalog_import_registry_integration_test.go`,
    the existing startup reconciliation implementation/tests under
    `services/core/internal/apiversioning/` and
    `services/core/internal/httpserver/`, and the one allocator-approved
    route-registry migration path. Do not edit product migrations.

- [ ] **Task 2 — implement thin public product adapters.**
  - Immediately before editing an adapter, rerun and record both
    `git merge-base --is-ancestor
    <v2-025-plan12-scoped-decision-resolver-implementation-sha> HEAD` and
    `git merge-base --is-ancestor
    <v2-025-plan13-scoped-decision-resolver-review-clean-sha> HEAD`. Any
    non-zero result blocks Task 2.
  - Add the smallest HTTP adapter files/tests in the owning packages:
    `services/core/internal/mapping/http_runtime.go`,
    `services/core/internal/catalogimport/http_runtime.go`, and
    `services/core/internal/commercialconfig/http_runtime.go`. Reuse existing
    product handler methods and typed services; do not add persistence or a
    second service.
  - Inject and use only the reviewed V2-025
    `ScopedDecisionCoordinateResolver` for decision and identity-binding path
    predicates. Pass trusted tenant/store/outlet scope and the path
    `decision_id`, require the returned `DecisionID`, `ImportRunID`, and
    `StagedRowID` to match the request projection, and conceal missing or
    cross-scope results. Do not query V2-025 product tables and never equate
    `DecisionID` with `StagedRowID`.
  - Decode only the frozen body/query fields, validate UUIDs, closed enums,
    limits, and expected versions before the service call, read the trusted
    scope/actor once, and map errors through the package's existing safe
    problem mapper. Mutations require the exact idempotency header. Protected
    routes perform V2-026 authorization before idempotency and pass its sealed
    value directly. Replayed responses carry the established replay headers.
  - Add tests for auth-before-lookup, cross-tenant concealment, missing/reused
    idempotency keys, stale versions, step-up target/action mismatch, guard
    denial, replay, malformed request, safe unknown-error mapping, and no
    raw source/actor/idempotency material in JSON.

- [ ] **Task 3 — wire the Plan 18 confirmation seam.**
  - After the Plan 18 implementation and Plan 19 review are ancestors, add the
    read-only adapter in
    `services/core/internal/catalog/published_confirmation_http.go` with its
    focused `published_confirmation_http_test.go`. The adapter must not modify
    Plan 18's product module (`published_confirmation.go`).
  - Consume the exported Plan 18 typed operation and the V2-025
    `ApplyOutcomeReadSession` without nested transactions, HTTP, or writers.
    Normalize only the frozen envelope/state/count presence matrix and map
    missing/wrong-scope to the existing safe not-found shape and durable
    mismatches to `system.dependency_unready`.

- [ ] **Task 4 — compose one production runtime.**
  - Extend `services/core/internal/httpserver/server.go` options and route
    registration, `services/core/cmd/core/main.go` production option assembly,
    and their focused tests to construct one handler/service instance per
    product seam and register the route records through the existing V2-050
    lifecycle/security/listener wrappers.
  - Fail startup closed when an enabled route lacks its typed dependency.
    Keep internal listeners separate, enforce the internal API-version header,
    and prove no old duplicate route or legacy Plan12B route is registered.
    Keep V2-048 out of the dependency graph. The operator dashboard is not
    changed in this task.

- [ ] **Task 5 — publish the combined OpenAPI and generated client.**
  - Extend `services/core/internal/api/openapi.go` and route metadata so Huma
    emits the frozen public schemas, closed enums with
    `x-zapna-enum-mode`, required headers, problem responses, and operation
    IDs. Internal routes remain hidden and are not generated into the
    storefront client.
  - Run the repository generator to update only the committed
    `packages/api-contracts/openapi/storefront-api.v1.openapi.json`,
    `packages/api-client-ts/src/generated/*`, package exports, and the client
    manifest. Never hand-edit generated output, refresh a compatibility
    baseline, or add direct `fetch`/handwritten DTOs.
  - Record source/spec/output hashes and the exact generator version in the
    manifest. Regeneration must be byte-stable on a second invocation.

- [ ] **Task 6 — execute focused compatibility gates.**
  - Run route-registry/namespace checks, OpenAPI lint and drift, API
    compatibility, generated-client typecheck, storefront-usage scan,
    internal-listener header tests, and focused Go adapter/runtime tests.
  - Exercise old-client fixtures against optional response members and all
    route-specific problem responses. Prove the V2-033 required-response
    exception remains the only accepted exception and that no V2-024 Plan12B
    body migration or baseline refresh is present.
  - Record each command, exit code, pass/fail summary, and artifact path in
    the worker evidence. The implementation worker may run only focused gates;
    the root orchestrator owns the final full verification run.

- [ ] **Task 7 — hand off and stop at the UI boundary.**
  - Produce a reviewer packet containing the V2-029 Plans 14-16 and all other
    dependency SHAs, API-platform approval artifact and recomputed projection
    hash, namespace/route-version migration scan, 19-row startup reconciliation
    evidence, route matrix projection, generated manifest,
    drift/compatibility output, focused test output, and forbidden-scope
    search.
  - Stop after the shared HTTP/OpenAPI/client/runtime evidence. V2-013 Plan 02
    may consume the generated client later; this plan does not edit any app,
    dashboard, release, rollout, persistence, or product writer path.

## Verification commands for the implementation worker

The following commands are required when the prerequisites are available. If a
command cannot run, record the exact blocker and mark the slice blocked; do not
claim completion from static inspection.

```powershell
Push-Location services/core
go test ./internal/api ./internal/apiversioning ./internal/httpserver ./internal/mapping ./internal/catalogimport ./internal/catalog ./internal/commercialconfig ./cmd/core -run 'Test.*(Route|OpenAPI|Mapping|CatalogImport|Commercial|Confirmation|Runtime|Composition)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }

corepack pnpm api:lint --report json --spec V2-050
corepack pnpm api:generate --report json --spec V2-050
corepack pnpm api:generate --report json --spec V2-050
corepack pnpm api:check-drift --report json --spec V2-050
corepack pnpm api:compat --report json --spec V2-050
corepack pnpm storefront-api:usage --report json --spec V2-050
corepack pnpm --filter @zapna/api-client-ts typecheck
node --experimental-strip-types --test scripts/repo/api-gate.test.mjs
```

Expected result is exit `0`, a byte-identical second generation, no unregistered
routes or namespace aliases, no public internal operations, no direct client
usage, and a manifest bound to the exact source SHA. Database-backed RLS,
idempotency, step-up, and Plan 18 evidence must come from the accepted product
worker artifacts; this plan does not substitute mocks for those proofs.

## Forbidden scope and completion boundary

This plan does not add tables, migrations outside the route namespace registry,
catalog/stock writers, apply/recovery logic, identity allocation, POS/ERP
adapters, Frappe/ERPNext/POSNext, V2-048 feature infrastructure, payment or
delivery behavior, Plan12B legacy cutover, release/rollout evidence, or any UI.
It is complete only when Tasks 1-7 have fresh evidence and the independent
review in `V2-050-12-operator-import-http-contract-runtime-review.md` returns
`APPROVE_SLICE_SCOPE` for the exact implementation head. This is not a
production-readiness approval; that remains the V2-050 production review's
responsibility.
