spec_id: V2-050
title: V2-050: API Versioning Policy, Deprecation Lifecycle, and Mobile-App Long-Tail Support
contract_status: implementation-gated
production_enablement_status: Gated
source_v2_spec: specs_v2/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-050: API Versioning Policy, Deprecation Lifecycle, and Mobile-App Long-Tail Support

## Status

Contract repaired but engineering-start gated; production enablement remains gated until the acceptance criteria, telemetry gates, rollback drills, and release-owner approvals in this spec pass. This status is not a production-ready label.

MVP classification: Wave 1 foundation. This spec is required before feature teams add or change external HTTP routes, Go-emitted OpenAPI, generated TypeScript UI clients, Expo update channels, or mobile force-upgrade policy.

## Owner

API platform owner, with required approvals from the mobile platform owner and release owner for mobile compatibility policy changes.

## Summary

This spec defines the production contract for public API versioning in `services/core`, route namespace registration, route deprecation and sunset, generated TypeScript UI client compatibility, Expo EAS runtime/update-channel rules, old-client support, and force-upgrade decisions for the customer, picker, and rider Expo apps.

The old Spec 50 is evidence only. The current V2 scaffold is also evidence only. This document is the implementation authority for V2-050.

## Problem

Zapna has several client surfaces that will not update at the same speed: Expo mobile binaries, EAS updates, web SPAs, admin/operator dashboards, webhook senders, store-edge integrations, and background workers. Without one versioning and deprecation contract, teams can add required fields, remove routes, change response shapes, or ship incompatible OTA updates while old apps still run in the field.

The production failure to prevent is silent breakage: an old rider, picker, or customer app calls a route that changed underneath it, receives a shape it cannot parse, or loads an EAS update that depends on native code not present in its binary.

## Goals

- Make every external route live under a registered `/v{major}/` namespace, with exceptions listed in this spec.
- Define canonical route namespace ownership so UI specs stop diverging between `/op`, `/operator`, `/platform`, `/admin`, and unversioned routes.
- Classify API changes as patch, additive, or breaking, and block undeclared breaking changes in CI.
- Provide a database-backed route version/deprecation registry and a machine-readable route inventory.
- Guarantee stable `problem+json` error envelopes, version headers, deprecation headers, and route-sunset behavior.
- Generate and publish TypeScript API clients from OpenAPI 3.1 and require Expo/web consumers to use them.
- Define Expo EAS runtimeVersion, channel, staging, rollout, rollback, and native-build rules.
- Define the mobile compatibility policy endpoint and force-upgrade behavior for old customer, picker, and rider apps.
- Preserve old-client support for the mobile long tail with explicit telemetry gates before route sunset.

## Non-Goals

- Defining business-specific order, payment, inventory, tax, catalog, support, or delivery semantics.
- Defining outbox event schema compatibility; V2-051 owns event schema versioning.
- Defining feature flag evaluator internals; V2-048 owns flag evaluation.
- Defining localized string storage; V2-041 owns translation keys and copy lifecycle.
- Versioning ONDC Beckn protocol fields. ONDC remains channel-specific and out of scope for this storefront API policy.
- Defining generated client packages beyond the required TypeScript UI clients for Zapna-owned web, Expo, Next.js dashboard, owner, operator, admin, onboarding, and customer-web surfaces.
- Defining or enabling native ERPNext, Frappe, or POSNext runtime behavior. Current BYO ERP route registration remains Storefront API policy only.

## Source References

Access date for all Expo/EAS references: 2026-06-13.

| Source | URL | Requirement supported |
|---|---|---|
| EAS Update runtime versions | https://docs.expo.dev/eas-update/runtime-versions/ | `runtimeVersion` guarantees compatibility between a build's native code and an update; native-code changes require a new build before an update is published. |
| EAS Update deployment | https://docs.expo.dev/eas-update/deployment/ | Channels, branches, and runtime versions target updates to specific app versions; each binary points to one channel; staging builds should share runtime with production for update verification. |
| EAS Update rollouts | https://docs.expo.dev/eas-update/rollouts/ | Rollouts can be reverted/republished; only one branch rollout per channel is allowed at a time. |
| EAS Build `eas.json` | https://docs.expo.dev/build/eas-json/ | EAS build profiles, channels, environment, and common build profile schema. |
| EAS app version management | https://docs.expo.dev/build-reference/app-versions/ | `cli.appVersionSource = "remote"` is recommended; production `autoIncrement: true` manages Android `versionCode` and iOS `buildNumber`. |
| EAS environment variables | https://docs.expo.dev/eas/environment-variables/ | EAS environment variables are separated by `development`, `preview`, and `production` and have visibility controls. |

## Definitions

| Term | Definition |
|---|---|
| API major version | The path prefix `/v1`, `/v2`, etc. A breaking external HTTP change requires a new major path. |
| Schema version | SemVer value inside every JSON response `_meta.schema_version`. Additive response changes increment this without changing the path major. |
| API client version | SemVer package version of `@zapna/api-client-ts`; its major version equals the API major it targets. |
| Native app version | User-facing Expo app version, exposed to stores as Android `versionName` or iOS `CFBundleShortVersionString`. |
| Build number | Developer-facing Android `versionCode` or iOS `CFBundleVersion`. |
| Runtime version | Expo `runtimeVersion`, used by EAS Update to decide which JS/assets update is compatible with a binary. |
| Update channel | EAS Update channel embedded in a binary. A binary does not switch channels dynamically. |
| Force upgrade | Server decision requiring the app to stop protected API calls and direct the user to a compatible EAS update or store binary. |
| Route sunset | A previously available route returns `410 Gone` with a successor route or migration document. |
| Production native release cycle | One `mobile_app_release` row for a single app/platform/update channel `production` that reaches `production_active` with a greater `production_release_sequence` than the previous production-active row. |
| Active install | A server-issued `X-Zapna-Install-Id` that emitted version-policy or protected-route telemetry for the same app/platform within the trailing 14 complete UTC days. |
| Affected mobile sunset cohort | Active installs for an app/platform listed in a route's `mobile_impact_matrix`, plus any app/platform that sent mobile headers for that route in the trailing 90 complete UTC days. |
| Compatibility decision service | Server-side evaluator that consumes mobile policy, route lifecycle, release, API-client, runtime, and V2-048 kill-switch inputs and returns the first matching decision from the ordered precedence table in FR-050-010. |
| EAS rollout decision record | Append-only database record for every staging publish, production rollout start/increase/freeze, revert, republish, activation, or binary rollback decision. EAS dashboard state is evidence only, not the source of truth. |

## Assumptions

- V2-004 owns base authentication, tenant isolation, idempotency, request IDs, RLS, and `problem+json` envelope middleware.
- The Storefront API runtime is the `services/core` Go modular backend; its Go/Huma v2 route definitions emit OpenAPI 3.1 and its Go backend artifacts must compile before API release.
- V2-050 owns external route path/header conventions, namespace registration, route lifecycle, client compatibility, and mobile version policy.
- All client-facing OpenAPI contracts are generated from the Go/Huma v2 route source of truth and exposed as the committed and served OpenAPI 3.1 contract.
- Mobile apps are Expo Router, React Native, TypeScript, EAS Build, and EAS Update apps.
- EAS Update is used only for compatible JS/assets updates. Native dependency, native config, permission, entitlements, or custom native module changes require a new EAS build and store/internal distribution release.
- Old specs and ADRs are historical evidence only.

## Dependencies

| Type | Dependency | Why |
|---|---|---|
| Upstream | V2-004 Storefront API Base Scaffold | Provides base API app, auth, tenant/RLS, request IDs, idempotency, and OpenAPI hosting. |
| Upstream | V2-026 Auth Step-Up Hardening | Provides fresh-factor step-up and capability registry consumed by admin writes in this spec. |
| Peer | V2-048 Feature Flags | Provides evaluator and propagation for `api_versioning.*` flags listed below. |
| Peer | V2-051 Outbox Event Schema Registry | Owns event schemas consumed by audit/release systems; V2-050 owns HTTP schemas. |
| Peer | V2-052 Audit Retention | Owns retention classes for compatibility logs, admin decisions, and deprecation evidence. |
| Downstream | V2-010 Customer Expo App Foundation | Must consume version-policy and generated TypeScript UI client. |
| Downstream | V2-015 Rider Expo App | Must consume version-policy, runtimeVersion, and force-upgrade behavior. |
| Downstream | V2-016 Picker Expo App | Must consume version-policy, runtimeVersion, and force-upgrade behavior. |
| Downstream | V2-013, V2-030 | Must align route namespaces and use generated TypeScript UI clients for web, Next.js dashboard, owner, operator, admin, onboarding, and customer-web surfaces. |

### Release-Cut Build-Start Patch - 2026-06-16

Build-start scope for the first usable MVP release slice is default off for QR and active BYO import/mapping/catalog routes until V2-050 route namespace, route version, lifecycle, OpenAPI, and generated-client rules are registered and enforced in CI. V2-064 QR routes and active BYO specs V2-017, V2-032, V2-033, V2-035, and V2-037 may begin implementation only after their namespace rows, route-version rows, OpenAPI operation IDs, generated-client targets, lifecycle state, compatibility metadata, and route guard expectations are present as proposed/default-off records. V2-036 report-only reconciliation evidence is consumed through the active BYO lane only.

No external, customer, operator, admin, webhook, or integration route from V2-064, V2-017, V2-032, V2-033, V2-035, or V2-037 may merge until the Go-emitted OpenAPI contract is current, the generated TypeScript UI client is regenerated and committed, generated-client imports typecheck, and compatibility tests cover old supported clients plus the intended QR/BYO client surface. Default-off route registration is allowed for build-start planning, CI fixtures, and internal staging probes only; production enablement remains gated by V2-004, V2-026, V2-050, and the downstream QR/BYO rollout criteria.

## OSS/vendor research and build-vs-fork decision

Research source: `specs/_oss_repository_research_addendum_2026-06-27.md`, `specs/_oss_repository_integration_report_2026-06-27.md`, `specs/_parallel_agent_delivery_playbook_2026-06-27.md`, and `specs/_spec_creation_governance.md`.

| Field | Decision |
|---|---|
| Problem area | API versioning, OpenAPI compatibility detection, generated TypeScript clients, route lifecycle/deprecation gates, and mobile long-tail compatibility tests. |
| Searched repositories/packages/vendors | Huma, openapi-typescript, Redocly CLI, Spectral, oasdiff, Schemathesis, Orval, and oapi-codegen from the 2026-06-27 reports. |
| Fork/adapt/build decision | Keep Huma -> OpenAPI 3.1 -> openapi-typescript as the primary contract path. Use Redocly/Spectral/oasdiff as CI gates. Use Schemathesis for read-only/fake-backed contract smoke. Treat Orval as a non-blocking spike only if generated query hooks are desired; keep oapi-codegen test-only/deferred so OpenAPI does not invert the Go/Huma source of truth. |
| License/legal/security approval | Required before blocking mode: license-policy pass, dependency/SBOM scan, generated-output provenance, Security review for custom lint rules, and API platform plus Release owner approval. |
| Abstraction boundary/wrapper requirement | Generated client output is owned by the contract/codegen steward and consumed through Zapna client wrappers/query factories. Feature workers must edit Huma source routes and metadata, not hand-edit generated clients or snapshots. |
| Rollback/replace plan | Breaking or drift gates can hold generated-client publication and route registration. Deprecated/sunset route state can roll back through the route lifecycle registry without deleting audit or compatibility telemetry. |
| Test fixture/adaptation plan | Fixtures must cover removed fields, requiredness changes, enum-mode changes, deprecated/sunset headers, old generated client parsing, generated TS compile, and Schemathesis read-only/fake-backed smoke. |

## Source of Truth and Ownership

| Object or decision | Source of truth | Owner | Producers | Consumers | Privacy and failure rule |
|---|---|---|---|---|---|
| External HTTP contract | Go/Huma v2 OpenAPI 3.1 emitted by `services/core`, the committed generated copy at `packages/api-contracts/openapi/storefront-api.v1.openapi.json`, plus the generated `/v1/openapi.json` diff gate | API platform owner | `services/core` CI | Go API runtime, generated TypeScript UI clients, web/Expo/Next.js surfaces | Mismatch or Go backend compile failure blocks CI and production startup for changed routes. |
| Namespace ownership | `api_namespace_registry` | API platform owner | Admin API, route registry CI backfill | Route scanner, `_meta/api-namespaces`, admin UI | Public meta output is sanitized and excludes owner actor IDs. |
| Route lifecycle and deprecation | `api_route_version` | API platform owner | Admin API, CI service account | Route guard, deprecation interceptor, support/admin UI | Missing registry data fails closed for external routes. |
| Mobile native/runtime/API-client release facts | `mobile_app_release` | Mobile platform owner | Mobile release pipeline, EAS build metadata importer | Version-policy, old-client fixture selection, release dashboards | Store/EAS IDs are allowed; install/user identifiers are not stored here. |
| Mobile compatibility policy | `mobile_compatibility_policy` | Mobile platform owner with release-owner activation | Admin API | Compatibility decision service, mobile apps, support tooling | Public decisions use coarse reason codes only. |
| Ordered compatibility decision | Compatibility decision service using FR-050-010 precedence | API platform owner | API route guard, version-policy endpoint | Mobile apps, route guard, support tooling | Service unavailable behavior follows NFR fail-open/fail-closed rule. |
| EAS rollout state and approvals | `eas_rollout_record` and append-only `eas_rollout_decision` | Release owner | Admin API and EAS rollout monitor | Release gates, rollback runbook, support/admin UI | EAS dashboard/CLI output is attached as evidence, not authoritative state. |
| Emergency exceptions | `api_version_emergency_exception` | API platform owner plus Security/SRE for incident cases | Admin API | Route guard, mobile policy activation, audit, support | State-changing endpoints fail closed if emergency evidence cannot be persisted. |
| Compatibility telemetry aggregates | `api_compatibility_observation` | API platform owner with V2-052 retention controls | `mobile_compatibility_aggregate` job | Sunset gate evaluator, dashboards, support | Raw install-level telemetry is transient only; dashboard cells require k-anonymity. |
| Audit events | V2-052 immutable audit store with payloads defined in this spec | API platform owner | Admin API, CI service account, background jobs | Audit viewer, release gates, support/admin UI | State changes fail closed when audit write fails. |

## Functional Requirements

### FR-050-001: External route path convention

Every external HTTP route exposed to web, Expo mobile, operator/admin/owner surfaces, provider callbacks, or public discovery must use:

```text
/v{major}/{namespace}/{resource}[/{id|action}]
```

`major` starts at `1` and increments only for breaking public HTTP changes.

Allowed unversioned routes:

- `/health`
- `/readiness`
- `/metrics`
- static assets served by web hosting layers

Required stable meta routes:

- `/v1/_meta/version-policy`
- `/v1/_meta/routes`
- `/v1/_meta/api-namespaces`
- `/v1/openapi.json`
- `/v1/_meta/support/blocked-client`

Inbound provider webhooks must live under the `/v1/webhooks/{provider}` namespace unless a provider requires an immutable callback URL already approved by the API platform owner. V2-050 owns the namespace policy and compatibility metadata only; provider-owning specs own each concrete receiver route such as `/v1/webhooks/3pl/{provider}` or `/v1/webhooks/mailgun/events`. V2-050 must not register an active catch-all `/v1/webhooks/{provider}/{event_family}` route because it overlaps provider-specific ownership.

Internal service-to-service APIs that are not exposed to client apps use:

```text
X-Internal-API-Version: 1
```

Internal version mismatch returns `426 Upgrade Required` with `problem+json`. Internal routes still require contract tests, but they are not listed in public route discovery.

### FR-050-002: Canonical namespace registry

All external route namespaces must be registered before routes are merged. Registry `path_prefix` values are exact template prefixes without trailing globs; route matching uses segment-boundary prefix matching. For example, `/v1/mobile/customer` matches `/v1/mobile/customer/bootstrap` but not `/v1/mobile/customerx`.

Required seed namespace rows:

| Registered `path_prefix` | Owner spec or owner team | Intended callers |
|---|---|---|
| `/v1/customer` | Customer commerce owning specs | Authenticated customers and generated UI client code. |
| `/v1/operator` | Store operations owning specs | Tenant operators, managers, pick leads, support through scoped actions. |
| `/v1/owner` | Owner portal owning specs | Tenant owners and owner delegates. |
| `/v1/admin` | Platform admin owning specs | Platform operators with explicit capabilities and step-up where required. |
| `/v1/auth` | V2-026 | Auth/session routes, including `/v1/auth/logout` while a mobile client is force-upgraded. |
| `/v1/mobile/customer` | V2-010 | Customer Expo app bootstrap/device/sync endpoints. |
| `/v1/mobile/picker` | V2-016 | Picker Expo app bootstrap/device/sync endpoints. |
| `/v1/mobile/rider` | V2-015 | Rider Expo app bootstrap/device/sync endpoints. |
| `/v1/picker` | V2-016 | Picker task, order-line, pack, and pickup actions. |
| `/v1/rider` | V2-015 and V2-028 | Rider pool, claim, delivery, and failure actions. |
| `/v1/catalog` | V2-024, V2-025, and V2-018 | Canonical catalog read and publication routes. |
| `/v1/web/{surface}` | Web surface owning spec | Web-only bootstrap/build-skew/config endpoints. |
| `/v1/webhooks/{provider}` | Provider integration owning spec | External provider callbacks after signature verification. |
| `/v1/_meta` | V2-050 and V2-004 | Discovery, compatibility policy, route inventory, blocked-client support route. |
| `/v1/openapi.json` | V2-004 and V2-050 | Current OpenAPI 3.1 contract, exposed according to the V2-004 environment matrix. |

`api_namespace_registry.path_prefix` must accept all required seed rows through the regex defined in the data model. New first-level namespaces require API platform owner approval; new second-level templated namespaces require the owning spec to define allowed template values.

### Parallel Worktree Contract

- App feature worktrees may consume committed generated clients and stable
  fixtures but must not edit OpenAPI snapshots, generated client files, or
  namespace/route registry sources.
- A shared-runtime worktree owns non-generated `packages/api-client-ts`
  session/request behavior and cross-app runtime fixtures.
- One designated contract-integration worktree owns registry rows, OpenAPI
  source/snapshots, compatibility baselines, and generated client output.
- Contract fixtures land before dependent app work fans out. No worktree may
  import code, fixtures, or generated output from an unmerged donor/feature
  worktree.

Forbidden aliases after this spec is adopted:

- `/v1/op/*`
- `/v1/platform/*` for admin/config APIs
- unversioned `/operator/*`
- unregistered module names as first path segment

Compatibility aliases may exist only as deprecated routes in `api_route_version` with a sunset date and tests.

### FR-050-003: API change classification

| Change class | Examples | Required action |
|---|---|---|
| Patch | Bug fix that preserves request/response shape, status code class, auth semantics, and side-effect order. | Keep path major. Increment `_meta.schema_version` patch when response metadata changes. |
| Additive | Add optional response field; add optional request field with server default; add endpoint; add open enum value documented as open; add nullable field. | Keep path major. Increment `_meta.schema_version` minor. Regenerate TypeScript client minor. |
| Breaking | Remove/rename field; change field type/unit/requiredness; add required request field; remove endpoint; change auth/tenant/idempotency requirement; change status code for existing input; change closed enum values; change externally visible side-effect order. | New `/v{major+1}` route or approved emergency exception. Old route enters deprecated state. Regenerate TypeScript client major. |

Every OpenAPI enum must declare `x-zapna-enum-mode: open|closed`. Missing mode fails CI. Adding a value to a closed enum is breaking.

Required response additions remain breaking by default.

#### V2-033 required-response addition v1

```text
exception_id: v2_033_import_kind_required_response_addition_v1
exception_kind: named_non_emergency_additive_response
owning_specs: V2-050,V2-033
allowed_member: import_kind
allowed_type: string
allowed_enum: stock_sheet|fresh_produce_sheet
enum_mode: closed
application: atomic_full_applicable_set
emergency_exception_allowed: false
```

This exception applies only to the atomic full applicable set below:

| Contract | Operation ID | Required response member |
|---|---|---|
| Full service | `createImportParseRun` | `ImportParseRunCreated.import_kind` |
| Full service | `getImportParseRun` | `ImportParseRunSummary.import_kind` |
| Full service | `listImportParseRunRows` | `ImportParseRunRowsData.import_kind` |
| Full service | `getImportParseRunSample` | `ImportParseRunSample.import_kind` |
| Full service | `getImportParseRunHandoff` | `ImportParseRunHandoff.import_kind` |
| Storefront | `createImportParseRun` | `ImportParseRunCreated.import_kind` |
| Storefront | `getImportParseRun` | `ImportParseRunSummary.import_kind` |
| Storefront | `listImportParseRunRows` | `ImportParseRunRowsData.import_kind` |

Every member is a required JSON string with enum
`stock_sheet | fresh_produce_sheet` and `x-zapna-enum-mode: closed`. The
exception is valid only when executable proof shows the byte-identical
`@zapna/api-client-ts` 1.0.0 fixture still parses all three storefront
responses. It does not change the general required-response or closed-enum
policies.

Missing, partial, extra, optional, non-string, open-enum, missing-mode, or
unknown-enum application fails `api:compat`. So does any application to a
request, path/query/header parameter, cursor, job/River payload, row object, or
unrelated response; absent old-client proof; metadata or reachable-schema
drift; a generic exception; or any emergency authorization. The synthetic
pre-change projection is test authority bound to the exact approved V2-033
Plan 27 Git head. It cannot become or refresh a released compatibility
baseline.

This rule adds no route, request control, upload authority, catalog or stock
authority, ERP/POS transport, V2-048 dependency, emergency action, or
production-readiness claim.

#### V2-024 catalog compatibility required-response addition v1

```text
exception_id: v2_024_catalog_compatibility_required_response_addition_v1
exception_kind: named_non_emergency_additive_response
owning_specs: V2-050,V2-024
application: atomic_full_applicable_set
emergency_exception_allowed: false
```

This exception applies only to the following atomic 13-record cross-artifact
set:

| Contract | Operation ID | Required response member |
|---|---|---|
| Storefront | `listCatalogListings` | `CatalogListingProductResponse.catalog_kind` |
| Storefront | `listCatalogListings` | `CatalogListingSummary.primary_image_state` |
| Storefront | `getCatalogListing` | `CatalogListingProductResponse.catalog_kind` |
| Storefront | `getCatalogListing` | `CatalogListingDetail.primary_image_state` |
| Storefront | `updateCatalogListingVisibility` | `CatalogVisibilityListingResponse.primary_image_state` |
| Full service | `listCatalogListings` | `CatalogListingProductResponse.catalog_kind` |
| Full service | `listCatalogListings` | `CatalogListingSummary.primary_image_state` |
| Full service | `getCatalogListing` | `CatalogListingProductResponse.catalog_kind` |
| Full service | `getCatalogListing` | `CatalogListingDetail.primary_image_state` |
| Full service | `createCatalogListingSnapshot` | `CatalogSnapshotProductResponse.catalog_kind` |
| Full service | `createCatalogListingSnapshot` | `CatalogSnapshot.primary_image_state` |
| Full service | `publishCatalog` | `CatalogPublishApplyResponse.listing_fanout_updated_count` |
| Full service | `updateCatalogListingVisibility` | `CatalogVisibilityListingResponse.primary_image_state` |

Every `catalog_kind` member is a required JSON string with enum
`packaged | fresh_produce` and `x-zapna-enum-mode: closed`. Every
`primary_image_state` member is a required JSON string with enum
`pending | ready | blocked` and `x-zapna-enum-mode: closed`.
`listing_fanout_updated_count` is a required nonnegative JSON integer. Shared
component reuse does not collapse the inventory: both list and detail
operation records must be present on each artifact boundary.

Missing, partial, extra, optional, wrong-type, open-enum, missing-mode,
unknown-enum, request, parameter, cursor, job, row, route, operation-metadata,
or unrelated-response application fails `api:compat`. The Git-derived
pre-change projection is test authority only and cannot refresh a released
compatibility baseline. Before these wire members exist, the live exception
subset is `not_applicable`, empty, and contains no exception ID.

#### V2-024 catalog publish internal API version header migration v1

```text
exception_id: v2_024_catalog_publish_internal_api_version_header_migration_v1
exception_kind: named_non_emergency_controlled_header_parameter_migration
owning_specs: V2-050,V2-024
operation: POST /v1/internal/catalog/publish
allowed_required_header: X-Internal-API-Version
allowed_header_schema: required=true,string,enum[1],closed
application: atomic_full_applicable_set
emergency_exception_allowed: false
```

This one-time exception authorizes only the semantic addition of the exact
required closed `X-Internal-API-Version: 1` header to `publishCatalog`. It
authorizes no body, response, route, operation metadata, auth, idempotency,
client, generated artifact, or compatibility-baseline mutation. Its classifier
uses a projection that removes the two body migration fields; conversely the
body classifier removes this header. Passing one classifier can never hide or
authorize the other change.

The header live state is `not_applicable`, empty, and ID-free while the header
is absent. Once present it remains `blocked`, empty, and ID-free until canonical
external staging and production inventory proves every caller emits version
`1`, unregistered callers are impossible, telemetry spans the longest retry or
queue-retention window with zero unknown callers, and a pre-body-cutover
checkpoint proves zero
headerless instances, connections, in-flight work, and queued publish work.
The accepted header evidence binds to a header-only candidate Git ancestor and
its service OpenAPI blob; a candidate that also adds either body member cannot
be accepted under this exception.

#### V2-024 catalog publish body request migration v1

```text
exception_id: v2_024_catalog_kind_primary_image_state_publish_request_migration_v1
exception_kind: named_non_emergency_controlled_request_migration
owning_specs: V2-050,V2-024
operation: POST /v1/internal/catalog/publish
allowed_required_request_member: CatalogPublishProductInput.catalog_kind
allowed_required_request_member: CatalogPublishListingInput.primary_image_state
required_accepted_ancestor: v2_024_catalog_publish_internal_api_version_header_migration_v1
application: atomic_full_applicable_set
emergency_exception_allowed: false
```

This one-time exception is not reusable and authorizes only the two named
request-body members on the exact internal operation. It is executable only
after the separately accepted required-header baseline and header evidence
remain valid; the header is never a third mutation under this exception.
`catalog_kind` uses
the exact closed enum `packaged | fresh_produce`; `primary_image_state` uses
the exact closed enum `pending | ready | blocked`. Omitted, blank, optional,
or unknown values remain invalid; this exception authorizes no default,
canonicalizer, inference, or old-request equivalence.

The exception is unusable until authoritative staging and production
deployment/service-identity inventory proves every caller known and cut over,
route telemetry spans the longest retry or queue-retention window, and the
pre-Plan-12B body cutover checkpoint proves zero old instances, connections, and
queued/in-flight publish work. Repository search is not deployment inventory.
Missing, unknown, or unverifiable callers block the wire cutover. Before both
body members exist, the live migration subset is `not_applicable`, empty, and
contains no exception ID.

The header and body migrations have four separate closed schemas:
`catalog-publish-header-consumer-inventory.schema.json`,
`catalog-publish-header-migration.schema.json`,
`catalog-publish-body-consumer-inventory.schema.json`, and
`catalog-publish-body-migration.schema.json` under
`packages/api-contracts/fixtures/v2-024/`.
At a cutover checkpoint, the deployment authority supplies RFC 8785 canonical
JSON at the corresponding paths without the `.schema` suffix. Those evidence
documents bind to the candidate source SHA, the current service OpenAPI Git
blob, and each other by SHA-256; expire within 24 hours; contain no request or
response bodies; and prove exact staging and production identities, queue
producers, a telemetry window at least as long as the longest retained retry,
zero unknown callers, two explicit owner approvals, and pre-cutover zero-drain
evidence. They are external cutover facts, not example fixtures and not
repository-generated claims.

Each live classifier remains `blocked`, empty, and ID-free when its own evidence
is missing or noncanonical, a Git binding differs, a caller is unknown,
telemetry is short or stale, evidence is expired, or its pre-cutover drain is
nonzero. The body classifier additionally blocks unless the independently
accepted header-only Git baseline and header evidence validate. A combined
header-plus-body candidate cannot be classified by either single exception.

The required execution order is the review-clean Plan 12A authority, a
separate header-only Huma/runtime commit, acceptance of canonical header
inventory/telemetry/`cutover_drain` evidence against that exact ancestor,
acceptance of body preflight evidence, and then the two-member Plan 12B body
commit. Plan 13 re-verifies those accepted cutover checkpoints and never first
supplies a prerequisite for Plan 12B. Caller and queue-producer arrays may be
empty only when both staging and production attestations are complete,
unregistered callers are explicitly impossible, Git bindings match, and
unknown callers are zero.

Any different route, method, operation ID, header/version, request member,
request type, enum, parameter, response, route metadata, emergency evidence,
or partial/extra application fails `api:compat`. Frozen compatibility
baselines remain byte-identical; the Git-derived synthetic projection cannot
become released baseline authority.

### FR-050-004: Required headers

All JSON API responses include:

```text
X-Request-Id: <request id>
X-Zapna-Api-Version: v1
X-Zapna-Schema-Version: <semver>
Content-Type: application/json
```

All error responses include:

```text
Content-Type: application/problem+json
X-Request-Id: <request id>
```

Deprecated route responses include:

```text
Sunset: <HTTP-date>
Deprecation: <HTTP-date>
Link: <successor-or-doc-url>; rel="successor-version"
Link: <migration-doc-url>; rel="deprecation"; type="text/html"
X-Zapna-Route-Status: deprecated
```

Sunset routes return `410 Gone` before controller execution and include the same `Sunset` and `Link` headers.

Mobile app requests after bootstrap must send these headers when available:

```text
X-Zapna-App: customer|picker|rider
X-Zapna-Platform: android|ios
X-Zapna-App-Version: <native app version>
X-Zapna-Build-Number: <versionCode or buildNumber>
X-Zapna-Runtime-Version: <Expo runtimeVersion>
X-Zapna-Update-Channel: development|preview|staging|production
X-Zapna-Api-Client-Version: <@zapna/api-client-ts version>
X-Zapna-Install-Id: <server-issued opaque install id>
```

`X-Zapna-Install-Id` is opaque and non-PII. Raw device identifiers are forbidden in logs, analytics, and metrics.

### FR-050-005: Route lifecycle

Route lifecycle states:

| State | Entry criteria | Behavior |
|---|---|---|
| `proposed` | Route exists in PR/OpenAPI but is not deployed. | CI validates namespace, OpenAPI, auth, idempotency, and tests. |
| `active` | Route is deployed and supported. | No deprecation headers. |
| `deprecated` | Replacement or migration decision is approved. | Route still works and emits deprecation headers. |
| `sunset` | Sunset date reached and telemetry gates pass. | Route returns `410 Gone`; controller is not invoked. |
| `archived` | No route handler remains and no production callers observed for 30 days after sunset. | Registry row retained for audit. |

Minimum route deprecation window is 180 calendar days. The window starts at `deprecated_at` and cannot end before `sunset_at >= deprecated_at + interval '180 days'`.

Mobile-used route sunset additionally requires:

- The `api_route_version.mobile_impact_matrix` names each affected `app/platform`, the minimum compatible native version, the minimum compatible API client version, and whether route use was observed in the trailing 90 complete UTC days.
- Active-install denominator for app/platform/day `D`: HLL cardinality of installs with at least one version-policy or protected-route observation in `[D - 14 days, D)`.
- Compatible-install numerator for app/platform/day `D`: HLL cardinality of denominator installs where `native_version >= min_compatible_native_version OR api_client_version >= min_compatible_api_client_version`.
- Compatible-install gate: `compatible_install_share = compatible_install_hll / active_install_hll >= 0.95` for every affected app/platform for 14 consecutive complete UTC days. The current partial UTC day never counts.
- Unsupported-client request denominator for route/day `D`: all mobile requests to the route from affected app/platforms during complete UTC day `D`.
- Unsupported-client request numerator for route/day `D`: requests in that denominator where the install's native version and API client version are both below the route's compatible minimums.
- Unsupported-client request gate: `unsupported_client_request_share = unsupported_route_requests / total_mobile_route_requests < 0.001` for 14 consecutive complete UTC days. If total route traffic is zero, the share is zero only when active-install telemetry exists for every affected app/platform.
- Aggregates use HLL sketches and dashboard cells are suppressed unless at least 50 distinct installs are present. The gate evaluator may read the restricted aggregate sketches but persists only pass/fail, rounded counts, query window, and evidence IDs.
- Missing telemetry, missing `mobile_impact_matrix`, or suppressed aggregate cells without a gate-evaluator pass record blocks sunset.
- Release owner and API platform owner approve the persisted `sunset_gate_evidence` before state changes to `sunset`.

Emergency sunset is allowed only for active security, privacy, legal, or money-loss incidents. It requires incident ID, API platform owner approval, security/SRE approval, user-impact note, force-upgrade fallback if mobile is affected, and post-incident review within five business days.

### FR-050-006: OpenAPI and generated TypeScript UI client policy

`services/core` Go/Huma v2 route definitions are the backend source of truth for external HTTP contracts and emit OpenAPI 3.1. `packages/api-contracts/openapi/storefront-api.v1.openapi.json` is the committed generated OpenAPI artifact consumed by CI and TypeScript UI client generation.

Generated clients:

- TypeScript client package: `packages/api-client-ts`.
- Package name: `@zapna/api-client-ts`.
- Major version equals API path major: `1.x.y` targets `/v1`.
- Minor version increments for additive API changes.
- Patch version increments for non-contract fixes in the client generator/runtime.
- Web, Expo, Next.js dashboard, owner, operator, admin, onboarding, and customer-web surfaces must import generated client functions or generated TanStack Query hooks. Direct component-level `fetch`, hand-written request bodies, and hand-written response types are forbidden in those UI surfaces.
- Each mobile binary records the bundled `@zapna/api-client-ts` version in `mobile_app_release`.
- Generated clients must surface deprecation headers, route-sunset responses, 426 upgrade decisions, idempotency replay, and schema-version metadata.

CI gates:

- `go-backend-compile-check`: compiles `services/core` Go backend artifacts before contract publication.
- `openapi-contract-check`: boots the `services/core` Go API, reads `/v1/openapi.json`, and diffs it against the committed generated OpenAPI artifact.
- `api-breaking-change-check`: detects removed/changed fields, requiredness changes, status changes, auth/idempotency changes, and closed enum changes.
- `api-change-trailer-check`: commits touching Go route handlers, Huma schemas, OpenAPI artifacts, route registry, or generated clients must include `Api-Change: none|patch|additive|breaking`.
- `generated-ts-client-check`: regenerates `@zapna/api-client-ts`, typechecks web, Expo, Next.js dashboard, owner, operator, admin, onboarding, and customer-web imports, and fails on uncommitted generated diff.
- `old-client-compatibility-check`: runs recorded fixtures from supported old client versions against current API.

### FR-050-007: Mobile version-policy endpoint

Endpoint:

```text
GET /v1/_meta/version-policy?app={customer|picker|rider}&platform={android|ios}&native_version={semver}&build_number={string}&runtime_version={string}&update_channel={string}&api_client_version={semver}
```

Auth:

- Public before login, but returns only app/platform compatibility metadata.
- With bearer token, may include tenant-safe feature flag bootstrap hints from V2-048.

Response:

```json
{
  "_meta": {
    "schema_version": "1.0.0",
    "request_id": "req_..."
  },
  "app": "rider",
  "platform": "android",
  "decision": "allow",
  "reason_code": "compatible",
  "native_version": "2.7.1",
  "build_number": "207010",
  "runtime_version": "2.7.0",
  "update_channel": "production",
  "api_client_version": "1.14.2",
  "min_supported_native_version": "2.4.0",
  "recommended_native_version": "2.7.1",
  "min_supported_runtime_version": "2.4.0",
  "min_supported_api_client_version": "1.10.0",
  "grace_deadline_at": null,
  "store_url": "https://play.google.com/store/apps/details?id=in.zapna.rider",
  "update_check": {
    "eas_update_allowed": true,
    "native_build_required": false,
    "channel": "production"
  },
  "release_notes_url": "https://docs.zapna.in/apps/rider/releases/2.7.1"
}
```

Decision values:

| Decision | Meaning | Client behavior | Protected-route HTTP behavior |
|---|---|---|---|
| `allow` | App/native/runtime/client are compatible. | Normal API calls allowed. | Controller executes unless route lifecycle blocks it. |
| `soft_upgrade` | App is below recommended but above minimum. | Dismissible update banner; no API blocking. | Controller executes with `X-Zapna-Compatibility-Decision: soft_upgrade`. |
| `deadline_upgrade` | App is below minimum but within grace period. | Persistent warning with deadline; protected API calls still allowed. | Controller executes with `X-Zapna-Compatibility-Decision: deadline_upgrade` and `X-Zapna-Grace-Deadline`. |
| `force_upgrade` | Grace expired or critical policy requires upgrade. | Block protected API calls after policy fetch; show hard update modal. | `426 Upgrade Required`. |
| `runtime_blocked` | Runtime cannot receive required EAS update and native build is required. | Hard modal with store URL; no OTA-only path. | `426 Upgrade Required`. |
| `unsupported_api_client` | Bundled `@zapna/api-client-ts` UI client is below server minimum for protected routes. | Hard modal or app update check depending on `native_build_required`. | `426 Upgrade Required`. |
| `kill_switch_blocked` | V2-048 emergency flag blocks the app/surface. | Show service-unavailable screen with support path. | `503 Service Unavailable`. |
| `route_sunset` | Requested route is in `sunset`. This is returned by the route guard, not by the public version-policy endpoint unless a future diagnostic route explicitly supplies route context. | Show migration/support state when reached through generated client. | `410 Gone`; route handler is not invoked. |

The endpoint must never return tenant names, account existence, or user PII before authentication.

### FR-050-008: Mobile force-upgrade behavior

Protected API endpoints must call the compatibility decision service before controller execution when mobile headers are present. Route lifecycle checks and mobile compatibility checks are evaluated in the ordered precedence table in FR-050-010.

If the decision is `force_upgrade`, `runtime_blocked`, or `unsupported_api_client`, protected endpoints return:

```http
HTTP/1.1 426 Upgrade Required
Content-Type: application/problem+json
X-Zapna-Compatibility-Decision: <force_upgrade|runtime_blocked|unsupported_api_client>
```

```json
{
  "type": "https://errors.zapna.in/mobile/force-upgrade-required",
  "title": "Update required",
  "status": 426,
  "detail": "This app version is no longer supported.",
  "code": "mobile.force_upgrade_required",
  "app": "rider",
  "platform": "android",
  "min_supported_native_version": "2.4.0",
  "recommended_native_version": "2.7.1",
  "store_url": "https://play.google.com/store/apps/details?id=in.zapna.rider",
  "eas_update_allowed": false,
  "support": {
    "support_route": "/v1/_meta/support/blocked-client",
    "support_code": "mobile.force_upgrade_required"
  },
  "_meta": {
    "schema_version": "1.0.0",
    "request_id": "req_..."
  }
}
```

If the decision is `kill_switch_blocked`, protected endpoints return:

```http
HTTP/1.1 503 Service Unavailable
Content-Type: application/problem+json
X-Zapna-Compatibility-Decision: kill_switch_blocked
```

```json
{
  "type": "https://errors.zapna.in/mobile/kill-switch-blocked",
  "title": "Service temporarily unavailable",
  "status": 503,
  "detail": "This app surface is temporarily unavailable.",
  "code": "mobile.kill_switch_blocked",
  "app": "rider",
  "platform": "android",
  "reason_code": "surface_blocked",
  "support": {
    "support_route": "/v1/_meta/support/blocked-client",
    "support_code": "mobile.kill_switch_blocked"
  },
  "_meta": {
    "schema_version": "1.0.0",
    "request_id": "req_..."
  }
}
```

Allowed calls while force-upgraded:

- `GET /v1/_meta/version-policy`
- `POST /v1/auth/logout`
- `GET /v1/_meta/support/blocked-client`
- support/deep-link routes explicitly marked `force_upgrade_allowed = true` in `api_route_version`

Allowed calls while kill-switch-blocked are `GET /v1/_meta/version-policy`, `GET /v1/_meta/support/blocked-client`, and any route explicitly marked `force_upgrade_allowed = true` and `kill_switch_allowed = true` in `api_route_version`. All other protected routes return the status from the winning decision.

Hard update modal copy and button labels are owned by V2-041. This spec owns required message keys:

- `mobile.update.soft.title`
- `mobile.update.soft.body`
- `mobile.update.deadline.title`
- `mobile.update.deadline.body`
- `mobile.update.force.title`
- `mobile.update.force.body`
- `mobile.update.open_store`
- `mobile.update.check_again`
- `mobile.update.support`

### FR-050-009: Expo EAS runtimeVersion and update-channel rules

Each Expo app must use EAS Build and EAS Update with these profile/channel rules:

| EAS build profile | EAS environment | Channel | Distribution | Requirements |
|---|---|---|---|---|
| `development` | `development` | `development` | development client/internal | May load dev-only updates. Not used for production evidence. |
| `preview` | `preview` | `preview` | internal distribution | Used for PR and device-lab smoke. |
| `staging` | `preview` | `staging` | TestFlight/Play beta or internal distribution | Must share runtime with the production build being verified. |
| `production` | `production` | `production` | app stores | Only production-approved updates. |

Runtime policy:

- `runtimeVersion` must use `{ "policy": "appVersion" }` unless the mobile platform owner and release owner approve a stricter manual policy.
- Production native app `version` must be incremented for every store binary release.
- Production `eas.json` must use `cli.appVersionSource = "remote"` and `build.production.autoIncrement = true`.
- Native dependency, native config, permission, entitlement, plugin, custom native module, or Expo SDK changes require a new build before any update that depends on those changes is published.
- EAS Update can publish only JS/assets changes compatible with the target runtime.
- A binary points to a single EAS channel. The app must not dynamically switch production users between channels.
- Staging verification must use a build with the same runtime as production. Production update promotion must republish the tested update artifact or publish from the same commit.
- Only one branch rollout may be active per channel. Rollout start, percentage changes, revert, and republish actions require release-owner approval and audit event.

### FR-050-010: Compatibility matrix

The server compatibility decision is computed from:

- app: `customer|picker|rider`
- platform: `android|ios`
- native app version
- build number
- runtime version
- update channel
- API client version
- current route, method, and API major
- mobile release policy row
- route status
- emergency flags from V2-048

The compatibility decision service evaluates the following table in order. First match wins. Request authentication, tenant authorization, and basic request validation still run in their normal layers; this table only decides route lifecycle and mobile compatibility. For `GET /v1/_meta/version-policy`, route-specific rows are skipped because no protected route is being executed.

| Order | Predicate | Decision or route outcome | Protected-route HTTP behavior | Version-policy behavior | Evidence source |
|---|---|---|---|---|---|
| 1 | V2-048 kill switch blocks the app, platform, channel, route, or whole mobile surface in the current environment. | `kill_switch_blocked` | `503 mobile.kill_switch_blocked`; only allowed support/meta routes execute. | Returns `decision=kill_switch_blocked` with coarse `reason_code`. | V2-048 flag evaluation plus `mobile_compatibility_policy.policy_id`. |
| 2 | Requested route is `sunset` and the route is not explicitly emergency-allowed. | `route_sunset` | `410 api.route_sunset`; controller is not invoked. | Skipped. | `api_route_version.status`, `replacement_route`, `migration_doc_url`, `sunset_gate_evidence`. |
| 3 | Runtime version is below the policy minimum or cannot receive the required EAS update, and native build is required. | `runtime_blocked` | `426 mobile.runtime_blocked`. | Returns `decision=runtime_blocked`. | `mobile_compatibility_policy`, `mobile_app_release`, EAS rollout records. |
| 4 | Bundled API client is below the route-specific or policy minimum for the requested protected route. | `unsupported_api_client` | `426 mobile.unsupported_api_client`. | Returns `decision=unsupported_api_client` when policy-level client minimum fails. | `mobile_compatibility_policy`, `api_route_version.mobile_impact_matrix`, `mobile_app_release.api_client_version`. |
| 5 | Native version is below minimum and grace deadline has expired, or policy is in `emergency_enforce`. | `force_upgrade` | `426 mobile.force_upgrade_required`. | Returns `decision=force_upgrade`. | `mobile_compatibility_policy.grace_started_at`, `grace_period_days`, status, decision mode. |
| 6 | Native version is below minimum and current time is before or equal to grace deadline. | `deadline_upgrade` | Controller executes with warning headers; route deprecation headers still apply. | Returns `decision=deadline_upgrade` and `grace_deadline_at`. | `mobile_compatibility_policy`. |
| 7 | Native version is below recommended but greater than or equal to minimum. | `soft_upgrade` | Controller executes with warning header. | Returns `decision=soft_upgrade`. | `mobile_compatibility_policy`. |
| 8 | Requested route is `deprecated` and no higher-priority block matched. | `allow` with deprecation metadata | Controller executes and emits deprecation headers plus generated-client warning metadata. | Skipped. | `api_route_version.status`, `deprecated_at`, `sunset_at`. |
| 9 | App/channel/environment is registered and all minimums are satisfied. | `allow` | Controller executes. | Returns `decision=allow`. | `mobile_compatibility_policy`, `mobile_app_release`. |
| 10 | App/channel/environment is not registered outside local development. | `kill_switch_blocked` | `503 mobile.kill_switch_blocked`. | Returns `decision=kill_switch_blocked`. | Namespace/release/policy lookup miss. |

Overlap examples are normative: a kill switch beats a sunset route; a sunset route beats runtime/client/native checks; runtime incompatibility beats API-client and native-version force-upgrade; API-client incompatibility beats native-version force-upgrade. Compatibility decisions are server-owned. Client-side checks improve UX but cannot authorize unsupported behavior.

### FR-050-011: Old-client support windows

Minimum support guarantees:

- Public API major versions remain supported for at least 180 calendar days after a route enters `deprecated`.
- Mobile native versions below `min_supported_native_version` receive at least 30 calendar days between first minimum-version bump and hard force-upgrade, unless emergency criteria apply.
- Mobile API client minor versions remain accepted until `support_until_at = max(policy_or_route_support_started_at + 180 calendar days, second_compatible_production_release.released_at + 14 calendar days)`, unless emergency criteria apply.
- Server changes must preserve old request bodies by defaulting missing newly optional fields during the support window.
- Unknown response fields must be safe for old clients to ignore. Required parsing changes are breaking.
- Compatibility telemetry gaps block route sunset. If active-install or route-usage telemetry is missing for an affected mobile app, the 180-day clock is not sufficient by itself.

Production native release cycle calculation:

- `mobile_app_release` is the only source of truth for cycle counting.
- A cycle counts only when `app`, `platform`, and `update_channel = production` match, `status = production_active`, `released_at IS NOT NULL`, and `production_release_sequence` is greater than the sequence at `policy_or_route_support_started_at`.
- A compatible production release for API-client support must bundle `api_client_version >= min_supported_api_client_version` and `runtime_version >= min_supported_runtime_version`.
- The first and second compatible cycles are ordered by `(production_release_sequence, released_at)`. If fewer than two compatible cycles exist, the old API-client version remains supported past 180 days.
- Store propagation buffer is 14 calendar days after the second compatible production release reaches `production_active`; force-upgrade or route sunset cannot use the second-cycle gate before that buffer ends.

### FR-050-012: Web SPA build skew

Web SPAs served from CDN must include a build identifier and poll:

```text
GET /v1/_meta/web-build?surface={operator|admin|owner|customer-web}
```

Behavior:

- If current build differs from server build, show a non-blocking refresh banner.
- Old web builds must remain compatible for 60 minutes after deploy.
- After 60 minutes, high-risk admin/operator mutation routes may return `409 web.build_stale` with a refresh instruction.
- Web build skew does not use mobile force-upgrade decisions.

### FR-050-013: Admin API for registry and policy

Admin endpoints:

| Method | Path | Capability | Purpose |
|---|---|---|---|
| GET | `/v1/admin/api-versioning/namespaces` | `api.versioning.read` | List namespaces and owners. |
| POST | `/v1/admin/api-versioning/namespaces` | `api.versioning.namespace.write` + step-up | Create namespace. |
| GET | `/v1/admin/api-versioning/routes` | `api.versioning.read` | List route registry with filters. |
| POST | `/v1/admin/api-versioning/routes` | `api.versioning.route.write` + step-up | Register route. |
| PATCH | `/v1/admin/api-versioning/routes/{route_version_id}` | `api.versioning.route.write` + step-up | Change lifecycle state, successor, or docs. |
| POST | `/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset` | `api.versioning.emergency_sunset` + fresh step-up + two-person | Emergency sunset. |
| GET | `/v1/admin/api-versioning/mobile-policies` | `api.versioning.read` | List mobile compatibility policies. |
| POST | `/v1/admin/api-versioning/mobile-policies` | `api.versioning.mobile_policy.write` + step-up | Create policy draft. |
| PATCH | `/v1/admin/api-versioning/mobile-policies/{policy_id}` | `api.versioning.mobile_policy.write` + step-up | Stage or activate policy. |
| POST | `/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision` | `api.versioning.eas_rollout.write` + release approval | Record rollout/revert/republish decision. |

All mutation endpoints require the V2-004 `Idempotency-Key` header, `expected_version`, `reason`, and audit; replay and conflict authority lives only in the shared `idempotency_record (tenant_id, scope, key)`.

## Non-Functional Requirements

- Version-policy endpoint p95 latency <= 150 ms from API edge excluding auth provider calls.
- Public `_meta` route inventory p95 latency <= 300 ms and may be edge cached for <= 300 seconds.
- Compatibility decision service availability target is 99.95 percent monthly. If it is unavailable, authenticated protected mobile calls fail closed for forced-upgrade-required policies and fail open only for `allow` decisions cached within the last 12 hours.
- Route registry mismatch must be zero in CI and production startup.
- No compatibility metric may include raw user ID, phone, exact device identifier, IP address, or free-form app build string beyond registered versions.
- All labels in metrics must be bounded to registered route patterns, app names, platform, route status, API major, and SemVer buckets.

## Domain Invariants

- A route handler cannot be deployed as external unless it has a namespace registry row and route version row.
- A breaking route change cannot be shipped under the same `/v{major}` path unless emergency exception evidence is attached.
- `sunset` routes never execute controller logic.
- Version-policy decisions are deterministic for the same app/platform/version/runtime/client/channel/policy version at the same time.
- Native runtime incompatibility is never fixed by an OTA update alone.
- Old-client support windows can be extended by telemetry or release owner decision, but cannot be shortened outside emergency criteria.
- Generated TypeScript client version is part of mobile release evidence.
- Compatibility and deprecation evidence is audit data, not product analytics.

## Data Model

### `api_namespace_registry`

| Field | Type | Constraints |
|---|---|---|
| `namespace_id` | UUID | PK |
| `path_prefix` | TEXT | Unique exact template prefix; regex `^/v[1-9][0-9]*/([a-z0-9_-]+|_meta|openapi\.json)(/([a-z0-9_-]+|\{[a-z][a-z0-9_]*\})){0,2}$` |
| `api_major` | INTEGER | Generated from `path_prefix`; >= 1 |
| `owner_spec_id` | TEXT | Required, e.g. `V2-050` |
| `owner_team` | TEXT | Required |
| `surface` | TEXT | `customer|operator|owner|admin|auth|mobile|web|webhook|meta` |
| `allowed_callers` | TEXT[] | Required |
| `allowed_template_values` | JSONB | Required for templated prefixes such as `/v1/web/{surface}` and `/v1/webhooks/{provider}` |
| `status` | TEXT | `active|deprecated|blocked` |
| `created_at`, `updated_at` | TIMESTAMPTZ | Required |
| `created_by_actor_id` | UUID | Required |

Indexes:

- Unique `(path_prefix)`
- `(surface, status)`

Constraints:

- `api_major` must equal the numeric major parsed from `path_prefix`.
- Required seed rows from FR-050-002 must exist before CI route registry checks become blocking.
- Templated path prefixes can include only approved values from `allowed_template_values`; unbounded user, tenant, or provider identifiers are forbidden in namespace rows.

### `api_route_version`

| Field | Type | Constraints |
|---|---|---|
| `route_version_id` | UUID | PK |
| `namespace_id` | UUID | FK `api_namespace_registry` |
| `route_pattern` | TEXT | Required, e.g. `/v1/operator/orders/{order_id}` |
| `method` | TEXT | `GET|POST|PATCH|PUT|DELETE|OPTIONS` |
| `api_major` | INTEGER | >= 1 |
| `schema_version` | TEXT | SemVer |
| `status` | TEXT | `proposed|active|deprecated|sunset|archived` |
| `auth_class` | TEXT | `public|bearer|service|provider_signature` |
| `idempotency_required` | BOOLEAN | Required |
| `force_upgrade_allowed` | BOOLEAN | Default false |
| `kill_switch_allowed` | BOOLEAN | Default false; may be true only for public support/meta routes approved by API platform owner and Security/SRE |
| `mobile_impact_matrix` | JSONB | Required before `deprecated` for mobile-used routes; maps app/platform to minimum compatible native/API client versions and observed route-use evidence |
| `sunset_gate_evidence` | JSONB | Required before `sunset` for mobile-used routes; stores formulas, windows, rounded counts, pass/fail, dashboard query IDs, and approver IDs |
| `deprecated_at` | TIMESTAMPTZ | Required when `status in ('deprecated','sunset','archived')` |
| `sunset_at` | TIMESTAMPTZ | Required when `status in ('sunset','archived')` |
| `replacement_route` | TEXT | Required for deprecated/sunset unless emergency exception |
| `migration_doc_url` | TEXT | Required for deprecated/sunset unless emergency exception |
| `emergency_exception_id` | UUID | Nullable |
| `expected_version` | BIGINT | Monotonic optimistic-lock version for admin mutations |
| `created_at`, `updated_at` | TIMESTAMPTZ | Required |

Constraints:

- Unique `(route_pattern, method, api_major)`
- `api_major` must equal the numeric major parsed from `route_pattern`.
- `route_pattern` must have a segment-boundary prefix match with its `namespace_id.path_prefix`.
- `api_major` must equal `api_namespace_registry.api_major` for `namespace_id`.
- `sunset_at >= deprecated_at + interval '180 days'` unless `emergency_exception_id IS NOT NULL`
- `replacement_route IS NOT NULL OR emergency_exception_id IS NOT NULL` when status is deprecated or sunset
- `force_upgrade_allowed = true` on `/v1/auth/logout`, `/v1/_meta/version-policy`, `/v1/_meta/support/blocked-client`, or explicitly approved support/deep-link routes only.
- `kill_switch_allowed = true` only on `/v1/_meta/version-policy`, `/v1/_meta/support/blocked-client`, or explicitly approved emergency support routes.

Indexes:

- `(status, sunset_at)`
- `(namespace_id, status)`
- `(route_pattern, method)`

### `api_contract_snapshot`

| Field | Type | Constraints |
|---|---|---|
| `snapshot_id` | UUID | PK |
| `api_major` | INTEGER | Required |
| `openapi_sha256` | TEXT | Required |
| `client_package_version` | TEXT | SemVer |
| `git_sha` | TEXT | Required |
| `change_class` | TEXT | `none|patch|additive|breaking` |
| `generated_at` | TIMESTAMPTZ | Required |
| `approved_by_actor_id` | UUID | Required for breaking |

### `mobile_app_release`

| Field | Type | Constraints |
|---|---|---|
| `release_id` | UUID | PK |
| `app` | TEXT | `customer|picker|rider` |
| `platform` | TEXT | `android|ios` |
| `native_version` | TEXT | SemVer |
| `build_number` | TEXT | Required |
| `runtime_version` | TEXT | Required |
| `update_channel` | TEXT | `development|preview|staging|production` |
| `api_client_version` | TEXT | SemVer |
| `eas_build_id` | TEXT | Required outside local dev |
| `store_release_track` | TEXT | `internal|closed|testflight|production|not_submitted` |
| `status` | TEXT | `draft|internal_test|beta|production_rollout|production_active|deprecated|blocked|archived` |
| `production_release_sequence` | INTEGER | Monotonic per `(app, platform)` when `update_channel = production` and status reaches `production_active`; null otherwise |
| `production_activated_at` | TIMESTAMPTZ | Set when status first reaches `production_active` |
| `released_at` | TIMESTAMPTZ | Nullable |

Unique:

- `(app, platform, native_version, build_number)`
- `(app, platform, runtime_version, update_channel, status)` partial where `status in ('production_active','production_rollout')`
- Unique `(app, platform, production_release_sequence)` partial where `production_release_sequence IS NOT NULL`

### `mobile_compatibility_policy`

| Field | Type | Constraints |
|---|---|---|
| `policy_id` | UUID | PK |
| `app` | TEXT | `customer|picker|rider` |
| `platform` | TEXT | `android|ios` |
| `environment` | TEXT | `development|preview|staging|production` |
| `min_supported_native_version` | TEXT | SemVer |
| `recommended_native_version` | TEXT | SemVer |
| `min_supported_runtime_version` | TEXT | Required |
| `min_supported_api_client_version` | TEXT | SemVer |
| `grace_period_days` | INTEGER | Default 30; min 0 only for emergency |
| `grace_started_at` | TIMESTAMPTZ | Required when minimum is bumped |
| `store_url` | TEXT | Required for force-upgrade capable policy |
| `release_notes_url` | TEXT | Required |
| `decision_mode` | TEXT | `observe|warn|enforce|emergency_enforce` |
| `status` | TEXT | `draft|staged|active|superseded|archived` |
| `reason` | TEXT | Required for status changes |
| `approved_by_actor_id` | UUID | Required for active/enforce |

Unique:

- One active policy per `(app, platform, environment)`.

### `api_compatibility_observation`

Aggregated, privacy-safe compatibility telemetry. Raw per-install events are not stored in this table.

| Field | Type | Constraints |
|---|---|---|
| `bucket_start` | TIMESTAMPTZ | Required |
| `bucket_duration_minutes` | INTEGER | Required |
| `app` | TEXT | Nullable |
| `platform` | TEXT | Nullable |
| `native_version` | TEXT | Nullable SemVer bucket |
| `runtime_version` | TEXT | Nullable |
| `api_client_version` | TEXT | Nullable SemVer bucket |
| `route_pattern` | TEXT | Registered route only |
| `method` | TEXT | Required |
| `decision` | TEXT | Required |
| `cohort_type` | TEXT | `active_install|route_request|sunset_gate` |
| `request_count` | BIGINT | Required |
| `unsupported_request_count` | BIGINT | Required for route sunset gate buckets; zero otherwise |
| `distinct_install_hll` | BYTEA | HLL sketch for restricted evaluator use |
| `distinct_install_count_rounded` | BIGINT | Rounded count for dashboards when privacy threshold is met |
| `privacy_threshold_met` | BOOLEAN | True only when HLL cardinality >= 50 |
| `source_window_start`, `source_window_end` | TIMESTAMPTZ | Complete UTC window covered by the aggregate |

Retention is governed by V2-052. Default retention request for this data class: 400 days aggregated, no durable raw install-level storage. The transient raw metrics stream feeding this table has maximum 24-hour TTL, is accessible only to SRE/API telemetry operators with break-glass audit, and may be retained longer only under an `api_version_emergency_exception` incident retention approval.

### `eas_rollout_record`

| Field | Type | Constraints |
|---|---|---|
| `rollout_id` | UUID | PK |
| `app` | TEXT | `customer|picker|rider` |
| `platform` | TEXT | `android|ios` |
| `channel` | TEXT | `staging|production` for release evidence |
| `runtime_version` | TEXT | Required |
| `native_version` | TEXT | SemVer of targeted production binary |
| `branch_name` | TEXT | Required |
| `eas_update_group_id` | TEXT | Required for update rollouts |
| `commit_sha` | TEXT | Required |
| `current_state` | TEXT | EAS rollout state machine value |
| `current_percentage` | INTEGER | 0..100 |
| `active_decision_id` | UUID | FK `eas_rollout_decision`; latest accepted decision |
| `expected_version` | BIGINT | Monotonic optimistic-lock version |
| `created_at`, `updated_at` | TIMESTAMPTZ | Required |

Unique:

- One non-terminal rollout per `(app, platform, channel, runtime_version)`.

### `eas_rollout_decision`

Append-only evidence for rollout transitions. Rows are never updated except to attach immutable audit IDs after a successful audit write.

| Field | Type | Constraints |
|---|---|---|
| `decision_id` | UUID | PK |
| `rollout_id` | UUID | FK `eas_rollout_record` |
| `decision` | TEXT | `publish_staging|start_production_rollout|increase_rollout|freeze_rollout|revert_update|republish_previous|mark_production_active|rollback_binary` |
| `from_state`, `to_state` | TEXT | Must match EAS rollout state machine transition |
| `from_percentage`, `to_percentage` | INTEGER | 0..100; required for production rollout changes |
| `eas_update_group_id` | TEXT | Required for update decisions |
| `rollback_artifact_id` | TEXT | Required for revert/republish/rollback decisions |
| `evidence` | JSONB | Required; staging smoke ID, metrics window, crash/error thresholds, support note, and EAS CLI/dashboard artifact references |
| `reason` | TEXT | Required |
| `idempotency_record_scope` | TEXT | Required V2-004 scope reference for HTTP mutation rows; not unique and not replay authority in this table |
| `idempotency_record_ref_hash` | TEXT | Required safe hash reference to the V2-004 `Idempotency-Key` header for support/audit; not unique and not replay authority |
| `approved_by_actor_id` | UUID | Release owner approval |
| `audit_event_id` | UUID | Required before response commit |
| `created_at` | TIMESTAMPTZ | Required |

### `api_version_emergency_exception`

| Field | Type | Constraints |
|---|---|---|
| `emergency_exception_id` | UUID | PK |
| `incident_id` | TEXT | Required for security, privacy, legal, money-loss, kill-switch, or emergency sunset cases |
| `scope` | TEXT | `route|mobile_policy|eas_rollout|telemetry_retention` |
| `route_version_id`, `policy_id`, `rollout_id` | UUID | Nullable scoped references; at least one required except telemetry-retention cases |
| `reason_code` | TEXT | Required coarse reason |
| `user_impact_note` | TEXT | Required |
| `support_note` | TEXT | Required for customer/support visibility |
| `fallback_plan` | TEXT | Required |
| `approved_by_actor_id` | UUID | API platform owner or release owner, depending on scope |
| `security_sre_approved_by_actor_id` | UUID | Required for incident scopes |
| `post_incident_review_due_at` | TIMESTAMPTZ | Required; within five business days |
| `post_incident_review_completed_at` | TIMESTAMPTZ | Nullable |
| `status` | TEXT | `open|review_due|closed|revoked` |
| `created_at`, `updated_at` | TIMESTAMPTZ | Required |

## API Contract

### Public meta endpoints

| Method | Path | Auth | Response | Errors |
|---|---|---|---|---|
| GET | `/v1/_meta/version-policy` | Public or bearer | Mobile compatibility decision. | 400 `api.invalid_version_policy_request`, 429 |
| GET | `/v1/_meta/routes` | Public sanitized | Active/deprecated public route inventory. | 429 |
| GET | `/v1/_meta/api-namespaces` | Public sanitized | Active public namespace list. | 429 |
| GET | `/v1/openapi.json` | Public or internal by env | OpenAPI 3.1 JSON for current API major. | 404 for unsupported major |
| GET | `/v1/_meta/web-build` | Public | Web build identifier and stale threshold. | 400, 429 |
| GET | `/v1/_meta/support/blocked-client` | Public | Static blocked-client support instructions and support code echo. | 400, 429 |

### Admin endpoints

All admin mutation endpoints require bearer auth, matching capability, fresh step-up where listed, the V2-004 `Idempotency-Key` header, `expected_version`, and `reason`.

| Method | Path | Auth | Request | Response | Errors |
|---|---|---|---|---|---|
| GET | `/v1/admin/api-versioning/namespaces` | `api.versioning.read` | filters: surface, status, API major | paginated namespace rows | 403, 422 |
| POST | `/v1/admin/api-versioning/namespaces` | `api.versioning.namespace.write` + step-up | namespace body | created namespace row | 403, 409, 422 |
| GET | `/v1/admin/api-versioning/routes` | `api.versioning.read` | filters: namespace, status, route, method, API major | paginated route rows | 403, 422 |
| POST | `/v1/admin/api-versioning/routes` | `api.versioning.route.write` | route registration body | created route row | 403, 409, 422 |
| PATCH | `/v1/admin/api-versioning/routes/{route_version_id}` | `api.versioning.route.write` | status/replacement/doc/expected_version/reason | updated route row | 403, 409, 422 |
| POST | `/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset` | `api.versioning.emergency_sunset` | incident_id, impact, replacement, expected_version, reason | sunset row | 403, 409, 422 |
| GET | `/v1/admin/api-versioning/mobile-policies` | `api.versioning.read` | app/platform/env filters | paginated policies | 403, 422 |
| POST | `/v1/admin/api-versioning/mobile-policies` | `api.versioning.mobile_policy.write` | policy body | created policy | 403, 409, 422 |
| PATCH | `/v1/admin/api-versioning/mobile-policies/{policy_id}` | `api.versioning.mobile_policy.write` | expected_version, status, reason | updated policy | 403, 409, 422 |
| GET | `/v1/admin/api-versioning/compatibility` | `api.versioning.read` | time/app/platform/route filters | aggregate telemetry | 403, 422 |
| POST | `/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision` | `api.versioning.eas_rollout.write` + release approval | rollout decision body | persisted rollout record and decision | 403, 409, 422 |

Endpoint ownership and privacy:

| Endpoint group | Producer | Consumers | Schema owner | Error behavior | Privacy constraints |
|---|---|---|---|---|---|
| Public `_meta` endpoints | API versioning service | Mobile apps, web apps, generated clients, support links, CI | API platform owner via OpenAPI | 400 for invalid filters, 404 unsupported major, 429 rate limit | Sanitized public data only; no tenant/account/user/install lookup before auth. |
| Admin namespace/route endpoints | API versioning admin service | API platform owner, CI service account, admin UI | API platform owner and DB schema in this spec | 403 capability denied, 409 optimistic conflict/duplicate, 422 invalid lifecycle or schema | Actor IDs only in audit; route patterns only, no raw URLs. |
| Admin mobile policy endpoints | API versioning admin service | Mobile platform owner, release owner, support/admin UI | Mobile platform owner with API platform owner review | 403 capability denied, 409 active-policy conflict, 422 missing store/runtime/client evidence | Coarse app/platform/version data only. |
| Admin compatibility endpoint | Compatibility aggregate service | Support, SRE, release owner | API platform owner with V2-052 retention controls | 403 capability denied, 422 invalid filters, suppressed cells below threshold | HLL aggregate buckets; no raw install IDs or PII. |
| Admin EAS rollout endpoint | API versioning admin service | Release owner, release automation, SRE | Release owner with API platform owner review | 403, 409, 422, 503 audit unavailable | EAS artifact IDs and metrics only; no EAS secrets or private env values. |

### Blocked-client support endpoint

`GET /v1/_meta/support/blocked-client?app={customer|picker|rider}&platform={android|ios}&decision={force_upgrade|runtime_blocked|unsupported_api_client|kill_switch_blocked}&support_code={string}`

Producer: API versioning service. Consumers: mobile apps, support links, and generated clients. The endpoint is public, rate-limited, and returns only static support metadata. It must not look up tenant, account, order, or install records.

Response:

```json
{
  "_meta": {
    "schema_version": "1.0.0",
    "request_id": "req_..."
  },
  "support_code": "mobile.force_upgrade_required",
  "decision": "force_upgrade",
  "allowed_actions": ["open_store", "check_again", "logout", "contact_support"],
  "support_url": "https://support.zapna.in/mobile-update",
  "status_page_url": "https://status.zapna.in"
}
```

Errors: `400 api.invalid_blocked_client_support_request`, `429 rate_limited`.

### EAS rollout decision endpoint

`POST /v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision`

Producer: release-owner admin UI or release automation using a service account. Consumers: `eas_rollout_monitor`, release gates, rollback runbook, support/admin UI, and immutable audit. The API writes `eas_rollout_decision`, updates `eas_rollout_record`, and writes `api_version.eas_rollout_decision` audit in one transaction. If the audit write or evidence persistence fails, the endpoint returns an error and no rollout state changes.

Headers:

```text
Idempotency-Key: <uuid-or-release-action-key>
```

Request:

```json
{
  "expected_version": 7,
  "decision": "increase_rollout",
  "from_state": "production_rollout_started",
  "to_state": "production_rollout_increased",
  "from_percentage": 10,
  "to_percentage": 25,
  "eas_update_group_id": "easupd_...",
  "rollback_artifact_id": null,
  "evidence": {
    "staging_smoke_id": "smoke_2026_06_15_rider_android",
    "metrics_window_start": "2026-06-15T06:00:00Z",
    "metrics_window_end": "2026-06-15T07:00:00Z",
    "crash_free_sessions_percent": 99.8,
    "api_error_rate_percent": 0.04,
    "version_policy_error_rate_percent": 0.0,
    "eas_artifact_url": "https://expo.dev/accounts/zapna/projects/rider/updates/...",
    "support_note": "No support spike observed."
  },
  "reason": "Error and crash thresholds passed for 60 minutes."
}
```

Response:

```json
{
  "_meta": {
    "schema_version": "1.0.0",
    "request_id": "req_..."
  },
  "rollout": {
    "rollout_id": "rollout_...",
    "current_state": "production_rollout_increased",
    "current_percentage": 25,
    "expected_version": 8
  },
  "decision": {
    "decision_id": "decision_...",
    "audit_event_id": "audit_...",
    "created_at": "2026-06-15T07:05:00Z"
  }
}
```

Errors:

- `400 api.invalid_eas_rollout_decision` for malformed percentage, state, or decision value.
- `403 auth.capability_denied` when the actor lacks `api.versioning.eas_rollout.write` or release approval.
- `409 api.expected_version_conflict` when `expected_version` is stale.
- `409 api.eas_rollout_active_conflict` when another non-terminal rollout exists for the same app/platform/channel/runtime.
- `422 api.eas_rollout_missing_evidence` when required EAS artifact, smoke, metrics, rollback, or support evidence is missing.
- `503 audit.write_unavailable` when immutable audit cannot persist.

## State Machines

### Route State Machine

| From | To | Actor | Required evidence |
|---|---|---|---|
| `proposed` | `active` | CI and API platform owner | namespace row, OpenAPI schema, auth/idempotency classification, contract tests |
| `active` | `deprecated` | API platform owner | successor route or migration doc, mobile impact analysis, deprecation date |
| `deprecated` | `active` | API platform owner | rollback reason, removal of deprecation headers |
| `deprecated` | `sunset` | API platform owner + release owner | 180 days elapsed, telemetry gates pass, no blocking old-client cohort |
| `sunset` | `deprecated` | API platform owner | rollback reason, controller restored or alias re-enabled |
| `sunset` | `archived` | API platform owner | 30 days no production callers after sunset |
| `active` | `sunset` | Emergency two-person | incident ID, emergency exception, post-incident review |

Forbidden:

- `proposed -> sunset`
- `active -> archived`
- `deprecated -> archived`
- `deprecated -> sunset` before telemetry and time gates unless emergency

### Mobile Policy State Machine

| From | To | Actor | Required evidence |
|---|---|---|---|
| `draft` | `staged` | Mobile platform owner | store URLs, release notes, runtime/client minimums, test policy output |
| `staged` | `active` | Release owner | staging smoke, device-lab proof, rollback plan |
| `active` | `superseded` | Release owner | replacement policy active |
| `active` | `archived` | Release owner | no active installs under policy for 30 days |
| any | `active` with `emergency_enforce` | Security/SRE + release owner | incident ID, scope, customer support note |

### EAS Rollout State Machine

Every transition must be created through `POST /v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision` before or at the same time as the EAS CLI/dashboard action. A production percentage increase, revert, republish, activation, or binary rollback without a persisted `eas_rollout_decision` is not valid release evidence.

| State | Allowed transition | Required evidence |
|---|---|---|
| `planned` | `staging_published` | `eas update --channel staging` artifact ID and commit |
| `staging_published` | `production_rollout_started` | staging smoke passes against same runtime |
| `production_rollout_started` | `production_rollout_increased` | error/crash thresholds pass |
| `production_rollout_started` | `reverted` | release owner decision and EAS revert/republish evidence |
| `production_rollout_increased` | `production_active` | 100 percent rollout and monitoring window passes |
| `production_active` | `rolled_back` | EAS rollback or store-release halt/new binary evidence |

## Background Jobs and Async Work

| Job | Trigger | Payload | Behavior | Alert |
|---|---|---|---|---|
| `api_route_registry_reconcile` | CI, startup, hourly production | environment, git_sha | Compares actual routes, OpenAPI, and registry. Mismatch fails CI and pages in production. | `api_route_registry_mismatch_total > 0` |
| `api_contract_snapshot_generate` | CI | git_sha, PR number | Generates schema snapshots and TypeScript client. | CI failure only |
| `api_deprecation_header_audit` | hourly | route status cache | Samples deprecated routes to verify headers and problem bodies. | Header missing for deprecated route |
| `mobile_compatibility_aggregate` | 15 min | transient raw metrics stream with max 24h TTL | Writes privacy-safe HLL aggregate active-install/request buckets and suppresses dashboard cells below 50 distinct installs. | No telemetry for active mobile app for 30 min |
| `mobile_policy_deadline_enforcer` | hourly | active policies | Emits due-soon and force-upgrade-ready signals. Does not activate policy by itself. | Grace expires with `decision_mode != enforce` |
| `eas_rollout_monitor` | 5 min during rollout | rollout id | Reads crash/error/update metrics, appends monitor evidence, and blocks percentage increase if thresholds fail. | Rollout error threshold exceeded |

All jobs are idempotent by `(job_name, window_start, policy_or_route_id)` and write audit events for state changes.

## Permissions Matrix

| Action | Required capability | Actor | High-risk control | Denied cases | Audit event |
|---|---|---|---|---|---|
| View public meta routes | none | Any caller | Rate limit | Abuse bucket exceeded | `api_version.meta_read` aggregated |
| View blocked-client support response | none | Any caller/mobile app | Rate limit, static response only | invalid app/platform/decision | `api_version.blocked_client_support_read` aggregated |
| View full route registry | `api.versioning.read` | Platform/API/SRE/support with scope | None | tenant operator, customer, picker, rider | `api_version.registry_viewed` |
| Create namespace | `api.versioning.namespace.write` | API platform owner | Fresh step-up | Missing owner spec, duplicate prefix | `api_version.namespace_created` |
| Register route | `api.versioning.route.write` | API platform owner or CI service | Fresh step-up for human writes | Unregistered namespace, missing auth/idempotency class | `api_version.route_registered` |
| Deprecate route | `api.versioning.route.write` | API platform owner | Fresh step-up, reason | No successor/doc unless emergency | `api_version.route_deprecated` |
| Sunset route | `api.versioning.route.write` | API platform owner + release owner | Two-person approval for mobile-used route | Telemetry gates missing, 180 days not elapsed | `api_version.route_sunset` |
| Emergency sunset | `api.versioning.emergency_sunset` | API platform owner + security/SRE | Two-person, incident ID | No incident, no impact note | `api_version.route_emergency_sunset` |
| Create mobile policy | `api.versioning.mobile_policy.write` | Mobile platform owner | Fresh step-up | Missing store URL, invalid runtime/client version | `api_version.mobile_policy_created` |
| Activate mobile policy | `api.versioning.mobile_policy.write` | Release owner | Fresh step-up, staging evidence | Missing smoke, missing rollback, missing translations | `api_version.mobile_policy_activated` |
| Record EAS rollout decision | `api.versioning.eas_rollout.write` | Release owner | Release approval | Another rollout active on same channel | `api_version.eas_rollout_decision` |
| Publish generated client | CI service account | CI only | Signed CI token | Human direct publish | `api_version.client_published` |

## Support and Admin Operations

Blocked-client support path:

- Mobile apps must display the support action from the version-policy or problem response for `force_upgrade`, `runtime_blocked`, `unsupported_api_client`, and `kill_switch_blocked`.
- The approved public support route is `GET /v1/_meta/support/blocked-client`; it returns static support instructions and never requires authentication.
- Support operators use `GET /v1/admin/api-versioning/compatibility` with `api.versioning.read` to inspect aggregate decision rates by app/platform/version bucket. They cannot view raw install events, raw device identifiers, phone numbers, email addresses, or tenant/order data through V2-050 tooling.
- A blocked-client support runbook must include: collect app, platform, native version, build number, runtime version, API client version, update channel, request ID, support code, and approximate timestamp; query aggregate compatibility by version bucket; check active mobile policy and EAS rollout record; advise update/logout/support escalation; never ask for device identifiers or tokens.
- Emergency support notes for kill switches, emergency sunset, EAS rollback, or force-upgrade enforcement are persisted in `api_version_emergency_exception.support_note` and surfaced to support/admin UI.
- Support cannot override compatibility decisions. Rollback or policy changes require the write capabilities and approvals in the permissions matrix.

## Audit, Event, and Analytics Contracts

V2-050 emits audit events to the V2-052 immutable audit store and compatibility aggregates to `api_compatibility_observation`. These are not V2-051 domain outbox events. Producers are the API versioning admin service, CI service account, compatibility decision service, and background jobs. Consumers are release gates, audit viewer, support/admin UI, SRE dashboards, and CI evidence checks.

Common audit payload envelope:

| Field | Required | Description |
|---|---|---|
| `event_name` | yes | One of the `api_version.*` names below. |
| `schema_version` | yes | Audit payload SemVer, initially `1.0.0`. |
| `event_id` | yes | Immutable audit event ID. |
| `occurred_at` | yes | Server timestamp. |
| `actor_type` | yes | `human|ci_service|system_job`. |
| `actor_id` | yes for human/admin events | Actor UUID or service account ID; omitted from public analytics. |
| `capability` | yes for admin events | Capability used for the write. |
| `request_id` | yes | Request or job execution ID. |
| `idempotency_record_scope` | yes for mutations | V2-004 idempotency scope used for the mutation. |
| `idempotency_record_ref_hash` | yes for mutations | Safe hash reference to the V2-004 `Idempotency-Key` header or job command key; not replay authority in audit. |
| `entity_type`, `entity_id` | yes | `namespace|route|mobile_policy|eas_rollout|client|emergency_exception`. |
| `expected_version`, `new_version` | yes for mutable entities | Optimistic-lock values. |
| `reason` | yes for mutations | Human-readable reason. |
| `evidence_ids` | yes when required | References to route, telemetry, rollout, smoke, incident, or CI evidence. |
| `privacy_class` | yes | `operational_audit`; no PII, secrets, raw install IDs, request bodies, or response bodies. |

Event-specific payload requirements:

| Event | Producer | Required payload fields | Failure behavior |
|---|---|---|---|
| `api_version.namespace_created` | Admin API | `namespace_id`, `path_prefix`, `api_major`, `owner_spec_id`, `surface` | Namespace creation fails closed. |
| `api_version.route_registered` | Admin API or CI service | `route_version_id`, `route_pattern`, `method`, `api_major`, `namespace_id`, `auth_class`, `idempotency_required` | Route registration fails closed. |
| `api_version.route_deprecated` | Admin API | `route_version_id`, `deprecated_at`, `sunset_at`, `replacement_route`, `migration_doc_url`, `mobile_impact_matrix` | Deprecation fails closed. |
| `api_version.route_sunset` | Admin API | `route_version_id`, `sunset_at`, `sunset_gate_evidence`, `approver_actor_ids` | Sunset fails closed. |
| `api_version.route_emergency_sunset` | Admin API | `route_version_id`, `emergency_exception_id`, `incident_id`, `fallback_plan`, `post_incident_review_due_at` | Emergency sunset fails closed. |
| `api_version.mobile_policy_created` | Admin API | `policy_id`, `app`, `platform`, `environment`, minimums, `decision_mode`, `grace_period_days` | Policy creation fails closed. |
| `api_version.mobile_policy_activated` | Admin API | `policy_id`, `app`, `platform`, `environment`, `decision_mode`, staging smoke evidence, rollback plan | Activation fails closed. |
| `api_version.eas_rollout_decision` | Admin API | `rollout_id`, `decision_id`, `decision`, `from_state`, `to_state`, percentages, EAS artifact IDs, metrics window, rollback artifact when applicable | Rollout transition fails closed. |
| `api_version.client_published` | CI service | package name/version, API major, OpenAPI SHA, git SHA, CI run ID | Publish fails closed. |
| `api_version.emergency_exception_created` | Admin API | `emergency_exception_id`, `incident_id`, `scope`, approvals, support note, review due date | Emergency action fails closed. |

Aggregated analytics payloads must name `app`, `platform`, SemVer buckets, route pattern, method, decision, source window, HLL sketch ID, rounded counts, and `privacy_threshold_met`. Dashboard and support consumers must suppress cells where `privacy_threshold_met = false`.

## Security and Privacy

- Version-policy requests before auth must not reveal tenant existence, account status, store status, user role, or support data.
- Compatibility telemetry must be aggregated before persistence. Raw install-level version events are transient in the metrics pipeline for at most 24 hours and are not queryable from product/admin tools. Longer raw retention requires `api_version_emergency_exception` with V2-052 incident retention approval.
- Aggregate dashboard cells and support queries must suppress app/platform/version/route buckets with fewer than 50 distinct installs. Restricted gate evaluators may use HLL sketches only to compute pass/fail evidence and may persist rounded counts, never install IDs.
- Admin writes require fresh step-up from V2-026 and immutable audit.
- Route discovery exposed publicly is sanitized. Internal-only routes, hidden admin diagnostics, provider secrets, and private migration docs are excluded from public meta responses.
- Provider webhook routes remain subject to provider signature verification and server-owned tenant mapping; this spec only registers the path.
- Generated clients must not log request/response bodies by default.
- Force-upgrade responses must not include personalized account reasons. Use coarse reason codes such as `security_required`, `runtime_incompatible`, `api_client_unsupported`, or `store_release_required`.
- Blocked-client support responses must be static by app/platform/decision/support code and must not reveal whether an account, tenant, order, or install exists.

## Failure Modes

| Failure | Expected behavior | Recovery | Required test |
|---|---|---|---|
| Controller route lacks registry row | Startup fails in non-local env; CI fails. | Add namespace/route row or mark route internal. | Registry mismatch integration test. |
| Breaking OpenAPI diff marked additive | CI fails `api-breaking-change-check`. | Add `/v2` route or approved emergency exception. | OpenAPI removed-field fixture. |
| V2-033 required-response exception is missing, partial, over-broad, source-divergent, or lacks sealed old-client proof | CI fails `api:compat`; emergency evidence and change trailers cannot authorize it. | Restore the exact eight-member candidate and Git-bound projection/old-client evidence, or remove the candidate. | Git-object projection, exact-set classifier, hostile mutation, and old-client adapter tests. |
| Deprecated route misses `Sunset` header | CI/prod audit fails. | Fix interceptor/cache and replay header audit. | Deprecated route contract test. |
| Sunset route still invokes handler | CI fails. | Move sunset check before controller dispatch. | Spy test proving handler not called. |
| Old client omits new optional field | Server defaults field and returns compatible response. | Keep default until support window ends. | Old client fixture test. |
| Old client calls sunset route | Returns 410 with successor and migration doc. | Extend alias only by route lifecycle rollback. | Route-sunset E2E test. |
| Mobile app needs native code not in runtime | Version-policy returns `runtime_blocked`. EAS update is not published to that runtime. | New EAS build/store release; force-upgrade if required. | Runtime compatibility matrix test. |
| V2-048 kill switch blocks a mobile surface | Version-policy returns `kill_switch_blocked`; protected routes return 503 with support route. | Disable flag or publish emergency support note. | Kill-switch blocked route response test. |
| EAS update rollout error spike | Rollout percentage freezes or reverts. | EAS revert/republish; incident audit. | Rollout monitor simulation. |
| EAS rollout action lacks persisted decision | Release gate blocks promotion and support/admin UI marks rollout evidence invalid. | Record decision with evidence or roll back to last valid state. | EAS decision endpoint persistence test. |
| Store URL missing for force upgrade | Policy activation fails. | Add platform-specific store/internal distribution URL. | Policy validation unit test. |
| Version telemetry missing | Sunset gate blocked. | Restore telemetry job or extend support. | Telemetry missing gate test. |
| Blocked-client support route attempts tenant/account lookup | Security test fails and deployment blocks. | Remove lookup; return static support metadata only. | Public support privacy test. |
| Compatibility service unavailable | Cached allow decisions up to 12h; enforced blocks fail closed. | Page SRE and restore service. | Cached decision failover test. |

## Edge Cases

- Client sends malformed SemVer.
- Client sends unknown update channel.
- Client app is sideloaded/internal but reports production channel.
- Android production binary exists before Play Store production track approval.
- iOS build has same app version but different build number.
- Route is used only by background jobs or webhooks and has no app headers.
- Mobile policy minimum is bumped twice during one grace period.
- EAS rollback returns some clients to embedded update while others already downloaded previous update.
- Feature flag disables a new route after old route enters deprecated.
- Locale keys for force-upgrade copy are missing for a supported language.
- Route sunset, kill switch, runtime block, API-client block, and native force-upgrade all match the same request.
- A route namespace template value is valid for staging but not production.

## UI/UX Requirements

This spec owns only API-driven compatibility decisions and required message keys. Consuming UIs own visual implementation.

Mobile apps must:

- Fetch version policy on cold start, login completion, foreground resume after 12 hours, and before processing protected deep links.
- Gate protected API calls through the latest policy decision.
- Show soft banner for `soft_upgrade`.
- Show deadline banner for `deadline_upgrade`.
- Show non-dismissible modal for `force_upgrade`, `runtime_blocked`, and `unsupported_api_client`.
- Show service-unavailable screen with support action for `kill_switch_blocked`.
- Provide store/update action from the policy response.
- Allow logout and support action where policy says allowed.

Operator/admin UI must:

- Show route lifecycle, deprecation windows, mobile impact, and telemetry gates in API health/versioning screens.
- Show stale web-build banner for web build skew.
- Prevent sunset activation when gates fail.

## Observability

### Metrics

| Metric | Type | Labels | Purpose |
|---|---|---|---|
| `api_version_route_requests_total` | counter | `route_pattern`, `method`, `api_major`, `route_status`, `client_surface`, `outcome` | Route traffic by lifecycle state. |
| `api_version_deprecation_headers_total` | counter | `route_pattern`, `method`, `api_major` | Deprecated responses emitting headers. |
| `api_version_sunset_responses_total` | counter | `route_pattern`, `method`, `client_surface` | 410 responses after sunset. |
| `api_version_unsupported_route_requests_total` | counter | `route_pattern`, `method`, `app`, `platform`, `native_version_bucket`, `api_client_version_bucket` | Unsupported mobile requests used by sunset gates. |
| `api_version_sunset_gate_pass` | gauge | `route_pattern`, `method`, `app`, `platform`, `gate_type` | 1 only when the latest complete UTC-day gate passed. |
| `api_version_registry_mismatch_total` | counter | `environment`, `mismatch_type` | Registry/OpenAPI/runtime route mismatch. |
| `api_contract_breaking_change_detected_total` | counter | `change_type` | CI contract gate detections. |
| `api_client_compatibility_decisions_total` | counter | `app`, `platform`, `decision`, `api_client_major`, `native_version_bucket` | Mobile compatibility decisions. |
| `mobile_active_installs` | gauge | `app`, `platform`, `native_version_bucket`, `runtime_version_bucket`, `api_client_version_bucket`, `channel` | Aggregated active install distribution. |
| `mobile_force_upgrade_responses_total` | counter | `app`, `platform`, `reason_code` | 426 decisions. |
| `api_version_blocked_client_support_requests_total` | counter | `app`, `platform`, `decision`, `support_code` | Support-route usage for blocked clients. |
| `api_version_eas_rollout_decisions_total` | counter | `app`, `platform`, `channel`, `runtime_version`, `decision`, `to_state` | Persisted EAS rollout decisions. |
| `eas_update_rollout_error_rate` | gauge | `app`, `platform`, `channel`, `runtime_version`, `rollout_id` | EAS update rollout health. |
| `version_policy_latency_ms` | histogram | `decision`, `app`, `platform` | Version-policy latency. |

### Sunset Gate Dashboard Queries

The API versioning dashboard must show the exact query window, rounded counts, and pass/fail for each affected app/platform. Queries use complete UTC days only and read `api_compatibility_observation`; raw streams are not dashboard inputs.

Compatible-install share for a route/app/platform/day:

```sql
SELECT
  route_pattern,
  method,
  app,
  platform,
  source_window_end::date AS gate_day,
  hll_cardinality(hll_union_agg(distinct_install_hll) FILTER (
    WHERE native_version >= :min_compatible_native_version
       OR api_client_version >= :min_compatible_api_client_version
  )) / NULLIF(hll_cardinality(hll_union_agg(distinct_install_hll)), 0) AS compatible_install_share
FROM api_compatibility_observation
WHERE cohort_type = 'active_install'
  AND route_pattern = :route_pattern
  AND method = :method
  AND app = :app
  AND platform = :platform
  AND source_window_start >= :gate_day::date - INTERVAL '14 days'
  AND source_window_end <= :gate_day::date
GROUP BY route_pattern, method, app, platform, source_window_end::date;
```

Unsupported-client request share for a route/day:

```sql
SELECT
  route_pattern,
  method,
  source_window_start::date AS gate_day,
  SUM(unsupported_request_count)::numeric / NULLIF(SUM(request_count), 0) AS unsupported_client_request_share
FROM api_compatibility_observation
WHERE cohort_type = 'route_request'
  AND route_pattern = :route_pattern
  AND method = :method
  AND app = ANY(:affected_apps)
  AND platform = ANY(:affected_platforms)
  AND source_window_start >= :gate_day::date
  AND source_window_end < :gate_day::date + INTERVAL '1 day'
GROUP BY route_pattern, method, source_window_start::date;
```

A dashboard gate can display `pass` only when all 14 complete UTC days meet `compatible_install_share >= 0.95`, `unsupported_client_request_share < 0.001`, and every displayed bucket has `privacy_threshold_met = true`. Below-threshold buckets show `suppressed`; the release gate reads only the restricted pass/fail evidence persisted in `sunset_gate_evidence`.

### Logs

Structured logs include:

- `request_id`
- `route_pattern`
- `api_major`
- `schema_version`
- `route_status`
- `client_surface`
- `app`
- `platform`
- `native_version_bucket`
- `runtime_version_bucket`
- `api_client_version_bucket`
- `compatibility_decision`
- `policy_id`
- `actor_id` only for authenticated admin writes

No raw device identifiers, phone numbers, email addresses, access tokens, refresh tokens, or provider secrets.

### Traces

Required spans:

- `api.versioning.route.match`
- `api.versioning.compatibility.decision`
- `api.versioning.deprecation.headers`
- `api.versioning.route.sunset`
- `api.versioning.openapi.diff`
- `api.versioning.ts_client.generate`
- `api.versioning.eas.rollout.monitor`

### Dashboards and Alerts

Dashboards:

- Route lifecycle and traffic by status.
- Deprecated route migration progress.
- Mobile active installs by app/platform/runtime/API client.
- Force-upgrade decision rate.
- EAS rollout health by channel/runtime.
- CI contract mismatch/breaking change history.

Dashboard contracts:

| Dashboard | Producer | Consumers | Required schema or query source | Error behavior | Privacy constraints |
|---|---|---|---|---|---|
| Route lifecycle and traffic | API route guard metrics plus `api_route_version` | API platform, SRE, support/admin UI | `api_version_route_requests_total`, route registry rows | Missing registry or route metric marks dashboard unhealthy and blocks sunset evidence. | Registered route patterns only; no raw URLs. |
| Deprecated route migration progress | Deprecation interceptor and compatibility aggregates | API platform, release owner | Deprecated route headers, `api_compatibility_observation`, sunset gate queries | Missing 14-day gate data blocks sunset. | HLL aggregate counts only; suppress cells below 50 installs. |
| Mobile active installs and decisions | Version-policy endpoint and aggregate job | Mobile platform, support, release owner | `mobile_active_installs`, `api_client_compatibility_decisions_total` | No telemetry for active app for 30 minutes raises alert and blocks force-upgrade enforcement changes. | SemVer buckets only; no install IDs or account IDs. |
| EAS rollout health | EAS rollout monitor and rollout decision endpoint | Release owner, SRE, support | `eas_rollout_record`, `eas_rollout_decision`, rollout metrics | Missing persisted decision marks rollout invalid for promotion. | EAS artifact IDs and metrics only; no secrets. |
| CI contract history | CI contract checks | API platform, release owner | CI run ID, OpenAPI SHA, generated client diff result | Missing or failed CI blocks promotion to blocking mode and release gates. | No request/response bodies. |

Alerts:

- P1: `api_version_registry_mismatch_total > 0` in production for 5 minutes.
- P1: any deprecated route missing deprecation headers in audit.
- P1: unsupported mobile client request share > 2 percent for one hour after grace start.
- P0: force-upgrade decision rate > 20 percent of active app requests outside planned policy window.
- P1: EAS production rollout error rate exceeds release threshold for 10 minutes.
- P1: version-policy p95 latency > 500 ms for 15 minutes.
- P0: compatibility decision service unavailable for 5 minutes.

## Testing Plan

### Unit tests

- SemVer parser and comparator.
- Change classifier for removed fields, requiredness changes, enum mode, status code changes, auth/idempotency changes.
- Route namespace regex examples for `/v1/mobile/customer`, `/v1/web/{surface}`, `/v1/webhooks/{provider}`, `/v1/auth`, `/v1/_meta`, `/v1/openapi.json`, forbidden aliases, invalid template values, and segment-boundary matches.
- Route lifecycle transition guards.
- Ordered mobile compatibility precedence for overlapping kill-switch, route sunset, runtime, API-client, native force-upgrade, deadline, soft-upgrade, and allow cases.
- Production native release cycle and `support_until_at` calculation from `mobile_app_release` rows.
- Route sunset telemetry formulas for active-install HLL share, unsupported-client request share, missing telemetry, and privacy threshold handling.
- Audit payload schema validation for every `api_version.*` event.
- Mobile policy decision matrix.
- EAS runtime/channel policy validation.
- Deprecation and sunset header construction.

### Integration tests

- Route registry migration constraints and indexes.
- Startup route scan fails on unregistered external route.
- `_meta/routes`, `_meta/api-namespaces`, `/v1/openapi.json`, and `_meta/version-policy` response schemas.
- Admin route writes enforce capability, step-up, `expected_version`, `reason`, and idempotency.
- Sunset interceptor runs before controller handler.
- Compatibility service cache/failover behavior.
- EAS rollout decision endpoint persists `eas_rollout_decision`, updates `eas_rollout_record`, writes audit, rejects stale `expected_version`, and rejects missing evidence.
- Blocked-client support endpoint returns static non-PII data and never queries tenant/account/install state.

### Contract tests

- OpenAPI snapshot diff for patch/additive/breaking fixtures.
- Generated `@zapna/api-client-ts` compiles against customer, picker, rider, operator, admin, owner, onboarding, customer-web, and Next.js dashboard clients.
- Old generated client fixtures for supported versions continue to parse responses.
- Deprecated route fixtures include `Sunset`, `Deprecation`, `Link`, and metadata.
- Route-sunset fixture returns RFC 7807-style problem with `successor` and `migration_doc`.
- V2-033 required-response tests derive the five-service/three-storefront
  pre-change projection from the exact approved Plan 27 Git object, verify its
  canonical digest and complete reference closure, accept only the atomic
  eight-member closed-enum response addition, and reject every partial,
  over-broad, request/parameter/cursor/job/row, metadata, schema, generic, or
  emergency mutation.
- The sealed `@zapna/api-client-ts` 1.0.0 module remains byte-identical and,
  through a response-only fake transport adapter, parses the three affected
  storefront responses without sending, requiring, or observing
  `import_kind`.

### Mobile/EAS tests

- Customer, picker, and rider app fixtures call version-policy for each platform/channel/runtime state.
- Runtime-incompatible fixture returns `runtime_blocked`.
- Compatible JS-only update fixture remains `allow`.
- Native dependency change fixture requires new build.
- Force-upgrade mode blocks protected calls with 426 but allows version-policy, logout, and approved support route.
- Kill-switch mode blocks protected calls with 503 but allows version-policy and blocked-client support route.
- EAS staging update smoke uses same runtime as production before production rollout evidence is accepted.
- Rollout monitor blocks percentage increase when simulated error threshold fails, and the admin decision endpoint rejects a percentage increase without persisted monitor evidence.

### Security and privacy tests

- Public version-policy response does not vary by account existence.
- Route inventory public response excludes internal-only routes.
- Compatibility telemetry aggregation stores no raw install ID.
- Raw metrics stream TTL and restricted access controls are enforced; dashboard cells below 50 distinct installs are suppressed.
- Admin emergency sunset requires two-person approval and incident ID.
- Missing store URL blocks force-upgrade activation.

### Observability tests

- Metrics use registered route patterns, not raw URLs.
- 426, 410, deprecated route, and allowed compatibility paths emit expected counters.
- 503 kill-switch and blocked-client support paths emit expected counters.
- Sunset gate dashboard queries reproduce persisted `sunset_gate_evidence` for a fixture route.
- Trace spans exist for version-policy and route-sunset decisions.
- Dashboard smoke queries return data in staging.

## Acceptance Criteria

- [ ] All external routes in the API boot scan are registered in `api_namespace_registry` and `api_route_version`.
- [ ] Namespace validation accepts all canonical seed prefixes, including `/v1/mobile/customer`, `/v1/mobile/picker`, `/v1/mobile/rider`, `/v1/picker`, `/v1/rider`, `/v1/catalog`, `/v1/web/{surface}`, `/v1/webhooks/{provider}`, `/v1/auth`, and `/v1/_meta`, and rejects forbidden aliases.
- [ ] `api_route_version` constraints prove `route_pattern`, `namespace_id.path_prefix`, and `api_major` cannot drift.
- [ ] No forbidden namespace aliases remain outside registered deprecated compatibility aliases.
- [ ] Go backend compile, OpenAPI contract mismatch, and breaking-change checks are blocking CI gates.
- [ ] `@zapna/api-client-ts` is generated from Go-emitted OpenAPI and all web, Expo, Next.js dashboard, owner, operator, admin, onboarding, and customer-web imports typecheck.
- [ ] Old-client compatibility fixture suite passes for all supported client versions.
- [ ] Old-client API-client support windows are computed from `mobile_app_release.production_release_sequence` with the two-compatible-cycle plus 180-day formula.
- [ ] `/v1/_meta/version-policy` and protected route guards return deterministic decisions for all ordered precedence rows and overlap fixtures.
- [ ] `kill_switch_blocked` protected-route tests return 503 with the blocked-client support route; force-upgrade/runtime/client blocks return 426.
- [ ] Expo `eas.json` profiles and app config satisfy runtime/channel rules in this spec.
- [ ] `/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision` persists rollout decisions, audit IDs, approvals, and rollback evidence, and rejects invalid transitions.
- [ ] Deprecated routes emit `Sunset`, `Deprecation`, `Link`, `X-Zapna-Route-Status`, request ID, and schema metadata.
- [ ] Sunset routes return 410 and do not invoke Go route handlers.
- [ ] Mobile force-upgrade returns 426 for protected calls and permits only approved routes.
- [ ] Route sunset cannot be activated until the 180-day window, active-install share formula, unsupported-client request-share formula, HLL privacy threshold, and 14-complete-UTC-day telemetry gates pass, unless emergency evidence is complete.
- [ ] Audit payload schema tests pass for every `api_version.*` event and state-changing endpoints fail closed when audit persistence fails.
- [ ] Raw compatibility telemetry is transient with max 24-hour TTL; aggregate dashboards suppress buckets below 50 distinct installs.
- [ ] `GET /v1/_meta/support/blocked-client` returns static non-PII support metadata and is allowed during force-upgrade and kill-switch blocks.
- [ ] Dashboards and alerts listed in this spec exist and pass staging smoke.
- [ ] CI warning-mode promotion has API platform owner and release owner sign-off, zero blocking-class warnings for five consecutive business days, generated-client diff clean, old-client fixtures passing, and non-blocking flaky warning rate below 1 percent.
- [ ] Rollback drills cover deprecation rollback, mobile policy rollback, force-upgrade rollback, EAS update revert/republish, persisted EAS rollout decision rollback evidence, and generated-client rollback.

## Rollout Plan

1. Create route/namespace/mobile policy/EAS rollout/emergency exception/compatibility aggregate tables with no behavior change.
2. Seed canonical namespace rows, including auth/logout, mobile, web, webhook, and meta prefixes; backfill current `/v1` route registry from OpenAPI and runtime route scan as `active`.
3. Add CI route registry, namespace regex, route-prefix/major consistency, Go backend compile, OpenAPI, audit-payload, and generated-client checks in warning mode for at least one week.
4. Generate `@zapna/api-client-ts` from Go-emitted OpenAPI; update web, Expo, Next.js dashboard, owner, operator, admin, onboarding, and customer-web surfaces to import generated clients.
5. Add mobile headers and version-policy calls to customer, picker, and rider apps.
6. Configure EAS profiles, runtimeVersion policy, channels, remote app version management, and EAS rollout decision persistence.
7. Turn CI checks blocking only after API platform owner and release owner sign off, zero blocking-class warnings occur for five consecutive business days, generated-client diff is clean, old-client fixtures pass, and non-blocking flaky warning rate is below 1 percent.
8. Enable deprecation interceptor in staging and run a fake-route deprecation drill with persisted `sunset_gate_evidence`.
9. Enable version-policy compatibility decisions in `observe` mode in staging and production; compare observed decisions against ordered precedence fixtures.
10. Enable `GET /v1/_meta/support/blocked-client` and support/admin aggregate views before any hard block can be enforced.
11. Move mobile policies to `warn` mode for supported apps, then `enforce` only after device-lab, support runbook, rollback plan, EAS rollout evidence, and release-owner approval.
12. First production deprecation must use a non-critical admin/meta route and complete the 180-day sunset evidence path before any commerce route is sunset.

## Rollback Plan

- Route deprecation rollback: change route state from `deprecated` to `active`; deprecation headers stop within 60 seconds of cache refresh.
- Route sunset rollback: change `sunset` to `deprecated` or `active` and restore handler/alias if code removal already occurred.
- Mobile policy rollback: set active policy `decision_mode` to `observe` or restore previous policy row as active.
- Force-upgrade rollback: disable `api_versioning.force_upgrade_enforcement` flag and activate prior mobile policy.
- EAS update rollback: record a `revert_update`, `republish_previous`, or `rollback_binary` decision through `/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision`, then use EAS rollout revert or republish to return clients to the previous branch/update for the same channel/runtime. Binary rollback requires staged rollout halt or new store build; it is not instant.
- Generated client rollback: republish prior package version only if API remains compatible; otherwise use forward fix.

## Implementation Notes

- Keep route registry definitions in code and database synchronized through generated fixtures, not hand-maintained spreadsheets.
- Register route patterns, not concrete URLs, to avoid high-cardinality metrics and privacy leaks.
- Store install identifiers as server-issued opaque IDs and aggregate before persistence.
- Treat version-policy as a compatibility gate, not an auth or tenancy decision.
- Do not reuse V2-051 event registry tables for HTTP route schema registry.
- Do not place EAS secrets or private values in app config public fields.

## Open Questions

No V2-050 blocked decisions remain after this repair. If an upstream foundation spec changes the canonical API, auth, flag, event, audit, or mobile release contract, V2-050 must be revalidated before production enablement.

Policy decisions fixed by this spec:

- Minimum route deprecation window is 180 calendar days.
- Default mobile minimum-version grace period is 30 calendar days.
- Expo `runtimeVersion` default policy is `appVersion`.
- TypeScript is the required generated client language for Zapna-owned UI surfaces: web, Expo, Next.js dashboards, owner, operator, admin, onboarding, and customer web. This policy does not make TypeScript clients the backend API surface or forbid other OpenAPI-compatible clients approved by their owning specs.

## Definition of Done

- V2-050 registry tables, meta endpoints, admin endpoints, CI gates, Go backend compile gates, Go-emitted OpenAPI, generated TypeScript UI client policy, Expo runtime/channel validation, compatibility decisions, deprecation headers, force-upgrade behavior, observability, and rollback drills are implemented and verified.
- Every downstream spec adding an external route cites a namespace row and route lifecycle row.
- The readiness record for V2-050 must stay `contract repaired but engineering-start gated` while this spec's validation searches show no unexplained generic boilerplate or stale mobile terms in the rewritten production contract.
