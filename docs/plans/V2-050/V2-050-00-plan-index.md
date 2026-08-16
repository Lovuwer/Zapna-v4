# V2-050 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md` into small implementation slices for API versioning, route lifecycle, generated clients, mobile compatibility, EAS rollout evidence, and production readiness.
**Architecture:** V2-050 builds on the V2-004 Storefront API scaffold. The work is split by durable ownership boundary: data registry, route runtime, contract/client gates, mobile compatibility guards, EAS release evidence, admin/audit/support APIs, observability and sunset telemetry, and independent production-readiness review.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, goose v3, sqlc, Postgres 16.8, Prometheus/OpenTelemetry, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, openapi-typescript, Expo EAS Build, Expo EAS Update.

---

## Source Inputs

- Primary spec: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Upstream foundation: `specs/V2-004-storefront-api-base-scaffold.md`
- Required peer specs: `specs/V2-026-auth-step-up-hardening.md`, `specs/V2-048-feature-flags-kill-switches-and-a-b-experimentation-framework.md`, `specs/V2-051-outbox-event-schema-registry-and-versioning.md`, and `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Existing API scaffold: `services/core`
- Existing API contract packages: `packages/api-contracts` and `packages/api-client-ts`
- Existing mobile app roots: `apps/customer-app`, `apps/picker-app`, and `apps/rider-app`
- Existing registries to align: `specs/_route_namespace_registry.md`, `specs/_feature_flag_registry.md`, and `specs/_metric_alert_registry.md`
- Existing release evidence tooling: `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`, `scripts/repo/api-gate.ts`, `scripts/repo/db-gate.ts`, `scripts/repo/expo-gate.ts`, and `scripts/repo/observability-gate.ts`

## Mandatory Completion And Review Protocol

- [x] Every implementation agent must use `superpowers:verification-before-completion` before claiming any V2-050 task, slice, command, gate, or acceptance criterion is complete.
- [x] Fresh verification evidence must record the exact command, exit code, pass/fail summary, and artifact path when a command produces an artifact.
- [x] If a required command cannot run, the slice status is `blocked` with the exact missing tool, environment variable, database service, credential, approval, or staging artifact.
- [x] Extend existing V2-001/V2-004 gates before treating V2-050-specific `--spec V2-050` command output as passing evidence.
- [x] Implementation agents cannot self-approve production readiness.
- [x] After all implementation slices are verified, run `docs/plans/V2-050/V2-050-08-production-readiness-review.md`.
- [x] Independent reviewer verdicts are only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; conditional approval is a block.

## Execution Order

- [x] Finish `docs/plans/V2-050/V2-050-01-registry-data-model.md` first. It creates the database-backed source of truth for namespaces, route versions, mobile policies, release facts, compatibility aggregates, EAS rollout evidence, and emergency exceptions.
- [x] Start `docs/plans/V2-050/V2-050-02-route-runtime-lifecycle.md` after plan 01 defines registry tables and query interfaces. It wires route namespace validation, required headers, lifecycle/deprecation/sunset behavior, and internal API version mismatch handling.
- [x] Start `docs/plans/V2-050/V2-050-03-openapi-generated-client-ci-gates.md` once route metadata and registry scan outputs have stable names from plans 01 and 02.
- [x] Start `docs/plans/V2-050/V2-050-04-mobile-version-policy-and-guards.md` after plan 01 creates `mobile_app_release`, `mobile_compatibility_policy`, and `api_route_version.mobile_impact_matrix`.
- [x] Start `docs/plans/V2-050/V2-050-05-expo-eas-release-rollout.md` after plan 04 defines compatibility decisions and after plan 01 creates `eas_rollout_record` and `eas_rollout_decision`.
- [x] Start `docs/plans/V2-050/V2-050-06-admin-audit-support-operations.md` after plans 01, 02, 04, and 05 define the state machines, mutations, and support-safe response shapes.
- [x] Start `docs/plans/V2-050/V2-050-07-observability-telemetry-sunset-gates.md` after runtime metrics and compatibility decisions have concrete labels and after data aggregation tables exist.
- [x] Run `docs/plans/V2-050/V2-050-08-production-readiness-review.md` only after every implementation slice has attached fresh verification evidence and no required gate is in report-only mode without the sign-offs defined by the spec.
- [ ] Run `docs/plans/V2-050/V2-050-09-v2-033-required-response-exception.md` only after V2-033 Plan 27 records `slice_scope_verdict: APPROVE_SLICE_SCOPE` for the exact runtime head. Plan 09 amends the active V2-050 contract and API classifier for the one named, non-emergency exception `v2_033_import_kind_required_response_addition_v1`; it must complete before V2-033 Plan 28 starts.
- [ ] Run `docs/plans/V2-050/V2-050-10-v2-033-required-response-exception-review.md` against the exact Plan 09 commit. V2-033 Plan 28 remains gated until both independent reviewers return review-clean slice verdicts for that exact head.
- [ ] Run V2-024 Plan 12 Task 1 from
  `docs/plans/V2-024/V2-024-12-catalog-kind-primary-image-v2-050-integration.md`
  before its wire-contract tasks. This V2-050-owned foundation adds only the
  two literal, non-emergency V2-024 classifier rules, their Git-derived
  projections, and hostile mutation tests. Both live subsets remain
  `not_applicable`, empty, and ID-free until the exact wire changes exist.
- [ ] Independently review the exact V2-024 Plan 12 Task 1 foundation commit
  before any V2-024 OpenAPI, generated-client, package, or runtime integration
  consumes it.
- [ ] Execute
  `V2-050-13-catalog-route-registry-connection.md` as the bounded follow-up to
  register the four already-implemented V2-024 catalog route records that
  fail-closed startup reconciliation found missing. This is a registry
  projection only and does not enable the deferred V2-024 public cutover.

## Parallel Agent Split

- [x] Agent A owns data model and query files only: `services/core/migrations`, `services/core/internal/apiversioning`, `services/core/internal/db/queries`, `services/core/sqlc.yaml`, `scripts/repo/db-gate.ts`, and DB tests.
- [x] Agent B owns route runtime files only: `services/core/internal/api`, `services/core/internal/httpserver`, route lifecycle middleware, required headers, internal API version checks, and lifecycle tests.
- [x] Agent C owns contract and generated-client gates only: `scripts/repo/api-gate.ts`, `scripts/repo/api-gate.test.mjs`, `packages/api-contracts`, `packages/api-client-ts`, `tools/storefront-api-usage`, and API CI wiring.
- [x] Agent D owns mobile compatibility behavior only: `services/core/internal/apiversioning` compatibility evaluator, `/v1/_meta/version-policy`, mobile protected-route guards, customer/picker/rider header capture, and mobile fixture tests.
- [x] Agent E owns Expo EAS release behavior only: `apps/customer-app`, `apps/picker-app`, `apps/rider-app`, `scripts/repo/expo-gate.ts`, EAS rollout monitor jobs, and rollout decision persistence tests.
- [x] Agent F owns admin/audit/support operations only: `services/core/internal/authz`, `services/core/internal/audit`, V2-026 step-up integration points, admin API handlers, blocked-client support endpoint, support runbook, and audit payload tests.
- [x] Agent G owns observability and telemetry only: `services/core/internal/observability`, `services/core/internal/jobs`, `infra/observability`, `scripts/repo/observability-gate.ts`, sunset gate fixtures, dashboards, alerts, and rollback drill artifacts.
- [x] Reviewer agents are independent from implementation agents and receive only the spec excerpt, plan, diff, verification artifacts, reviewer packet, and declared scope for their assigned review.
- [ ] Agent H owns only the Plan 09 V2-050 spec amendment, API classifier/gate tests, bound canonical V2-033 pre-change projection, old-client JSON evidence fixture, and separate response-only test adapter. Agent H must keep `packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs` byte-identical and must not edit runtime schemas, current OpenAPI snapshots, generated clients, compatibility baselines, or baseline SHA constants.
- [ ] Plan 10 dispatches two read-only reviewers concurrently: `codex-auto-review` at `xhigh` for forensic classifier/fixture/failure-path review and Terra at `xhigh` for V2-050 source authority, scope, and dependency adjudication. Neither reviewer may edit files or approve full production readiness.

## Cross-Plan Rules

- [x] Do not implement order, payment, inventory, tax, catalog, support-ticket, delivery, or ERP behavior under V2-050.
- [x] Do not introduce Frappe, ERPNext, POSNext, or native ERP runtime scaffold.
- [x] Do not introduce legacy payment-provider naming in new active implementation work.
- [x] Every external HTTP route must use `/v{major}/{namespace}/{resource}[/{id|action}]`, except `/health`, `/readiness`, `/metrics`, and static assets served by web hosting layers.
- [x] Required stable meta routes are `/v1/_meta/version-policy`, `/v1/_meta/routes`, `/v1/_meta/api-namespaces`, `/v1/openapi.json`, and `/v1/_meta/support/blocked-client`.
- [x] Provider webhooks must live under `/v1/webhooks/{provider}` unless a provider-required immutable callback URL has API platform owner approval; do not register an active catch-all `/v1/webhooks/{provider}/{event_family}` route.
- [x] Internal service-to-service APIs use `X-Internal-API-Version: 1`; mismatches return `426 Upgrade Required` with `problem+json` and are excluded from public route discovery.
- [x] Register route patterns, not concrete URLs, to avoid high-cardinality metrics and privacy leaks.
- [x] Compatibility and deprecation evidence is audit data, not product analytics.
- [x] Raw install-level version telemetry is transient for at most 24 hours and is never queryable from product/admin tools.
- [x] Generated TypeScript clients are the required Storefront API URL and type source for Zapna-owned UI surfaces.
- [x] Route sunset cannot be activated without the 180-day window, 14 complete UTC days of passing compatibility gates, HLL privacy threshold evidence, release-owner approval, and API platform owner approval, unless emergency evidence is complete.
- [x] `sunset` routes never invoke controller handlers.
- [x] Support operators cannot override compatibility decisions.
- [x] Rollback must preserve route registry rows, audit events, compatibility aggregates, EAS rollout decisions, and generated-client evidence.
- [ ] `v2_033_import_kind_required_response_addition_v1` is a named non-emergency classification exception, not a reusable policy: Plan 09 proves it with a canonical projection bound to the exact review-clean Plan 27 head and a byte-identical old client exercised through a response-only adapter; live Plan 09 exception subsets remain `not_applicable`, empty, and ID-free while ordinary baseline additions remain separately visible, and V2-033 Plans 28-29 own the first actual exception-subset assertion after the field is published. It applies atomically to the exact V2-033 response members and operations named in Plan 09, never authorizes a request/parameter/cursor/job/row field, and cannot use the V2-050 emergency-exception path.
- [ ] The three frozen compatibility baselines and their SHA constants remain immutable. Plan 09 uses a bounded synthetic pre-change fixture because the frozen baselines predate the V2-033 parse routes; neither Plan 09 nor V2-033 Plan 28 may refresh those baselines to manufacture comparison authority.
- [ ] `v2_024_catalog_compatibility_required_response_addition_v1` is atomic
  across exactly five storefront and eight full-service operation/member
  records.
- [ ] `v2_024_catalog_publish_internal_api_version_header_migration_v1` is a
  named non-emergency controlled header-parameter migration for only the exact
  required closed `X-Internal-API-Version: 1` semantic addition on
  `POST /v1/internal/catalog/publish`. It covers no body, response, route,
  auth, idempotency, client, generated artifact, or baseline change.
- [ ] `v2_024_catalog_kind_primary_image_state_publish_request_migration_v1`
  is atomic across exactly two request-body members on
  `POST /v1/internal/catalog/publish` and is executable only against the
  separately accepted header-only baseline and evidence.
- [ ] Neither V2-024 exception is generic, reusable, or emergency authority.
  The request migration remains unusable without authoritative deployed-caller,
  telemetry-window, and drain evidence. Repository search does not satisfy
  that evidence gate.
- [ ] The V2-024 header and body migration validators consume four separate
  closed schemas under `packages/api-contracts/fixtures/v2-024/` and RFC 8785
  canonical external evidence bound to the candidate source SHA and service
  OpenAPI Git blob. Missing, stale, expired, unknown-caller, short-window, or
  nonzero pre-cutover drain evidence blocks applicability with no exception ID.
- [ ] Header and body comparison projections exclude each other. Neither
  exception can classify a combined header-plus-body mutation, and the body
  migration cannot apply until a separate header-only commit is accepted and
  its canonical evidence proves
  zero headerless instances, connections, queued work, and in-flight work.
- [ ] Required order is Plan 12A authority, independent review, header-only
  Huma/runtime commit, accepted header inventory/telemetry/cutover evidence,
  accepted body preflight, two-member Plan 12B body commit, and Plan 13 final
  re-verification. Plan 13 never first supplies a Plan 12B prerequisite.
- [ ] An empty caller or queue-producer array is valid only with complete
  staging and production attestations, explicit proof that unregistered
  callers are impossible, matching Git bindings, and zero unknown callers.

## Spec Coverage Matrix

| Spec area | Owning plan |
|---|---|
| FR-050-001 route path convention, FR-050-002 namespace registry, data tables, route/version constraints, seed rows | `V2-050-01-registry-data-model.md` |
| FR-050-004 required headers, FR-050-005 route lifecycle behavior, internal API version mismatch, deprecation/sunset interceptors | `V2-050-02-route-runtime-lifecycle.md` |
| FR-050-003 change classification, FR-050-006 OpenAPI/generated TypeScript client policy, CI gates, old-client compatibility fixtures | `V2-050-03-openapi-generated-client-ci-gates.md` |
| FR-050-007 version-policy endpoint, FR-050-008 force-upgrade behavior, FR-050-010 compatibility matrix, FR-050-011 old-client support windows, FR-050-012 web SPA build skew | `V2-050-04-mobile-version-policy-and-guards.md` |
| FR-050-009 Expo EAS runtime/channel rules, EAS rollout state machine, EAS rollout decision endpoint persistence | `V2-050-05-expo-eas-release-rollout.md` |
| FR-050-013 admin API, permissions matrix, support/admin operations, audit payload contracts, blocked-client support endpoint | `V2-050-06-admin-audit-support-operations.md` |
| Background jobs, compatibility aggregates, sunset gate formulas, metrics, logs, traces, dashboards, alerts, security/privacy telemetry rules | `V2-050-07-observability-telemetry-sunset-gates.md` |
| Acceptance criteria, rollout plan, rollback plan, Definition of Done, production enablement, independent readiness decision | `V2-050-08-production-readiness-review.md` |
| Named non-emergency classification exception for the atomic V2-033 `import_kind` required-response addition, synthetic pre-change authority, and executable old-client parsing proof | `V2-050-09-v2-033-required-response-exception.md` |
| Independent forensic and source-authority review of the V2-033 required-response exception before V2-033 Plan 28 | `V2-050-10-v2-033-required-response-exception-review.md` |
| Literal V2-024 13-record catalog response exception and two-member controlled internal publish request migration foundation | `../V2-024/V2-024-12-catalog-kind-primary-image-v2-050-integration.md` Task 1 |
| Four-row registry projection for already-implemented V2-024 catalog HTTP records, without public cutover enablement | `V2-050-13-catalog-route-registry-connection.md` |

## Final Verification For V2-050 Plan Set

Run these after implementation plans are executed:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core; go test ./...; Pop-Location
corepack pnpm db:migration:check --report json --spec V2-050
corepack pnpm api:lint --report json --spec V2-050
corepack pnpm api:generate --report json
corepack pnpm api:check-drift --report json --spec V2-050
corepack pnpm api:compat --report json --spec V2-050
corepack pnpm storefront-api:usage --report json --spec V2-050
corepack pnpm repo:expo -- --spec V2-050 --report json
corepack pnpm --filter @zapna/customer-app eas:validate
corepack pnpm --filter @zapna/picker-app eas:validate
corepack pnpm --filter @zapna/rider-app eas:validate
corepack pnpm repo:observability -- --spec V2-050 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm launch:smoke -- --spec V2-050 --window v2-050-staging-candidate-001 --env staging --mode dashboard --actor-role role:sre_oncall --request-id req_v2_050_dashboard_001
corepack pnpm launch:smoke -- --spec V2-050 --window v2-050-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_050_rollback_001
corepack pnpm repo:release-dry-run -- --spec V2-050 --candidate v2-050-staging-candidate-001 --env staging --report json
corepack pnpm production-readiness:pack -- --spec V2-050 --out docs/release/production-readiness/v2-050/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-050 --packet docs/release/production-readiness/v2-050/reviewer-packet.md --report json
```

Expected outcome:

- All commands exit `0` in a fully provisioned environment.
- Commands that require Postgres, Redis, staging listeners, EAS credentials, mobile device-lab proof, dashboard exports, alert exports, or reviewer approvals identify missing prerequisites explicitly when those services or approvals are absent.
- No unregistered external route, namespace alias, route-prefix/api-major drift, missing deprecation header, sunset handler execution, raw install persistence, unsupported old-client break, generated-client drift, EAS rollout decision gap, or missing rollback evidence is allowed.
- Production rollout remains gated until the independent review returns `APPROVE_PRODUCTION_READY`.

## Serialized operator-import integration amendment

The following append-only lane is the current shared transport/runtime owner
for the operator import control room. It extends Plans 02-03; it does not create
a second V2-050 foundation and does not rewrite the completed plan history.

- [ ] Execute `V2-050-11-operator-import-http-contract-runtime-integration.md`
  only after the V2-029 Plans 14, 15, and 16 review-clean SHAs and the reviewed
  V2-033, V2-035, V2-025, V2-039, V2-050 Plans 01-03, and forthcoming V2-024
  Plan 18 implementation plus Plan 19 review-clean SHAs are ancestors. Before
  Plan 11 Task 2, the forthcoming V2-025 Plan 12 typed scoped-decision-resolver
  implementation SHA and Plan 13 independent review-clean SHA must also be
  ancestors. Plan 18's typed published-confirmation seam is a hard prerequisite
  for its route; no speculative adapter may land.
- [ ] Before Plan 11 reserves a migration or adds a route record, obtain the
  serialized API-platform owner approval bound to the exact candidate SHA and
  hash of only the `/v1/catalog-import` namespace plus its nine-route
  projection. The hash excludes the other ten new rows: their authority comes
  from the owning reviewed V2-035 handoff (seven mapping), V2-039 handoff (two
  commercial-configuration), and V2-024 Plans 18-19 handoff (one
  published-confirmation). The migration must register the namespace and all
  19 new public `api_route_version` rows, and startup must reconcile them
  bidirectionally before readiness by extending the existing
  `RegistryStore.ListRouteVersions` joined query. It returns a row slice;
  duplicate keys from
  `services/core/internal/apiversioning/testdata/v2-050-operator-import-duplicate-route-rows.json`
  are rejected before any lookup map can overwrite a row.
- [ ] Run the independent `V2-050-12-operator-import-http-contract-runtime-review.md`
  against the exact Plan 11 implementation head. The reviewer returns only
  `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`; this is not the production
  readiness decision.
- [ ] After Plans 11-12 are review-clean, V2-013 may begin its generated-client
  adapter/UI slice. UI, dashboard, rollout, and release work are downstream
  and excluded from Plans 11-12.

Plan 11 is the sole executable replacement for the shared HTTP/OpenAPI/client/
central-runtime portion of the historical V2-025 Plan 05. Plan 05 remains in
the V2-025 archive as product context; workers must not execute its stale
prerequisites or create a second route/client composition lane.

### Operator-import route ownership projection

| Route family | Product contract owner | Shared integration owner |
|---|---|---|
| `/v1/uploads/*`, `/v1/internal/uploads/*` | V2-029, including review-clean Plans 14-16 | V2-050 Plan 11 consumes existing records/artifacts |
| `/v1/imports/parse-runs/*`, `/v1/internal/imports/parse-runs/*` | V2-033 | V2-050 Plan 11 consumes existing records/artifacts and Plan 09/10 exception |
| `/v1/mapping/*`, `/v1/internal/mapping/*` | V2-035 | V2-050 Plan 11 |
| `/v1/catalog-import/*` | V2-025 | V2-050 Plan 11 |
| `/v1/operator/commercial-configuration*` | V2-039 | V2-050 Plan 11 |
| `/v1/operator/imports/{import_run_id}/published-confirmation` | V2-024 Plan 18, consuming V2-025 Plans 10-11 | V2-050 Plan 11 after Plan 18/19 |

The projection is an ownership map, not permission to change product modules.
The V2-025 Plans 12-13 reviewed handoff is
`ScopedDecisionCoordinateResolver.ResolveScopedDecisionCoordinate(ctx,
trustedScope, decisionID)`, returning
`ScopedDecisionCoordinate{DecisionID, ImportRunID, StagedRowID}` for trusted
tenant/store/outlet scope. It conceals missing and cross-scope objects
identically. Plan 11 Task 2 may consume this seam only after both exact SHAs
are ancestors; V2-050 may not query V2-025 product tables or equate
`DecisionID` with `StagedRowID`.
Every route uses trusted tenant/store/outlet context, V2-004 idempotency where
the product contract requires it, V2-026 protected actions for high-risk
mutations, V2-050 required headers/problem envelopes, and the generated client.
Upload create scopes remain `upload.create.stock_sheet.v1`,
`upload.create.fresh_produce_sheet.v1`, and
`upload.create.product_image.v1`. Mapping mutation scopes remain
`v2-035.mapping.run.create.v1`,
`v2-035.mapping.suggestion.decision.v1`,
`v2-035.mapping.profile.create.v1`,
`v2-035.mapping.profile.activate.v1`, and
`v2-035.mapping.profile.revoke.v1`. Catalog-import scopes remain
`catalog_import.create`, `catalog_import.validate`,
`catalog_import.decision`, `catalog_import.identity_binding`,
`catalog_import.approve`, `catalog_import.apply`, and
`catalog_import.repair`. Transport aliases project exactly into product
commands and never accept trusted scope, actor, authorization, or
canonical-hash fields from JSON.
No V2-048 flag/kill-switch/rollout dependency, Plan12B cutover, product
persistence, or UI implementation is in this lane.
