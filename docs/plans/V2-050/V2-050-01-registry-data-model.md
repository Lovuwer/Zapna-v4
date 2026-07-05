# V2-050 Registry Data Model Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create the durable database-backed source of truth for V2-050 namespaces, route lifecycle, contract snapshots, mobile release facts, compatibility policies, aggregate telemetry, EAS rollout records, rollout decisions, and emergency exceptions.
**Architecture:** An expand-only migration adds V2-050 tables and constraints without enabling new behavior. Go query helpers and repository tests enforce segment-boundary namespace matching, route/api-major consistency, lifecycle windows, privacy-safe aggregate storage, and optimistic locking for admin mutations.
**Tech Stack:** Postgres 16.8, goose v3, sqlc, pgx v5, Go 1.26.4, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Required spec sections: Source of Truth and Ownership, FR-050-001, FR-050-002, FR-050-005, FR-050-011, Data Model, State Machines, Background Jobs and Async Work, Security and Privacy, Acceptance Criteria, Rollout Plan items 1 and 2
- Existing migration baseline: `services/core/migrations/202606280001_v2_004_base_tables.sql`
- Existing DB query roots: `services/core/internal/db`, `services/core/internal/db/queries`, and `services/core/sqlc.yaml`
- Existing DB gate: `scripts/repo/db-gate.ts` and `scripts/repo/db-gate.test.mjs`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [ ] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [ ] If Postgres is unavailable for integration tests, mark this slice `blocked` with the missing `ZAPNA_TEST_DATABASE_URL` or service startup blocker.
- [ ] Hand this slice to the independent production-readiness review in `V2-050-08-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Create: `services/core/migrations/202606280050_v2_050_api_versioning.sql`
- Create: `services/core/internal/db/queries/v2_050_api_versioning.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/apiversioning/semver.go`
- Create: `services/core/internal/apiversioning/semver_test.go`
- Create: `services/core/internal/apiversioning/namespace.go`
- Create: `services/core/internal/apiversioning/namespace_test.go`
- Create: `services/core/internal/apiversioning/lifecycle.go`
- Create: `services/core/internal/apiversioning/lifecycle_test.go`
- Create: `services/core/internal/apiversioning/registry_store.go`
- Create: `services/core/internal/apiversioning/registry_store_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Modify: `package.json` only if the existing DB gate command needs a V2-050 report option.

## Tasks

- [ ] Add the expand-only V2-050 registry migration.
  - Create `api_namespace_registry` with `namespace_id`, unique `path_prefix`, generated `api_major`, required `owner_spec_id`, required `owner_team`, `surface`, `allowed_callers`, `allowed_template_values`, `status`, timestamps, and `created_by_actor_id`.
  - Enforce the `path_prefix` regex from the spec: `^/v[1-9][0-9]*/([a-z0-9_-]+|_meta|openapi\.json)(/([a-z0-9_-]+|\{[a-z][a-z0-9_]*\})){0,2}$`.
  - Add indexes for unique `(path_prefix)` and `(surface, status)`.
  - Create `api_route_version` with `route_version_id`, `namespace_id`, `route_pattern`, `method`, `api_major`, `schema_version`, `status`, `auth_class`, `idempotency_required`, `force_upgrade_allowed`, `kill_switch_allowed`, `mobile_impact_matrix`, `sunset_gate_evidence`, `deprecated_at`, `sunset_at`, `replacement_route`, `migration_doc_url`, `emergency_exception_id`, `expected_version`, and timestamps.
  - Enforce unique `(route_pattern, method, api_major)`, method check `GET|POST|PATCH|PUT|DELETE|OPTIONS`, status check `proposed|active|deprecated|sunset|archived`, auth check `public|bearer|service|provider_signature`, and `sunset_at >= deprecated_at + interval '180 days'` unless `emergency_exception_id IS NOT NULL`.
  - Add indexes for `(status, sunset_at)`, `(namespace_id, status)`, and `(route_pattern, method)`.

- [ ] Add the remaining V2-050 evidence tables.
  - Create `api_contract_snapshot` with API major, OpenAPI SHA, generated client package version, git SHA, change class, generated timestamp, and required breaking-change approver.
  - Create `mobile_app_release` with app, platform, native version, build number, runtime version, update channel, API client version, EAS build id, store release track, status, production release sequence, activation timestamp, and release timestamp.
  - Create `mobile_compatibility_policy` with app, platform, environment, minimum native/runtime/API-client versions, recommended native version, grace period, grace start, store URL, release notes URL, decision mode, status, reason, and activation approver.
  - Create `api_compatibility_observation` as aggregate-only telemetry with source window, app/platform/version buckets, registered route pattern, method, decision, cohort type, request counts, unsupported request counts, HLL sketch, rounded count, privacy threshold, and complete UTC source windows.
  - Create `eas_rollout_record` with app, platform, channel, runtime/native version, branch, EAS update group id, commit SHA, state, percentage, active decision, expected version, and timestamps.
  - Create append-only `eas_rollout_decision` with rollout id, decision, state transition, percentages, EAS update group id, rollback artifact id, evidence JSON, reason, idempotency scope and safe idempotency hash, release owner approver, audit event id, and created timestamp.
  - Create `api_version_emergency_exception` with incident id, scope, scoped references, reason code, user-impact note, support note, fallback plan, owner approval, Security/SRE approval, post-incident review dates, status, and timestamps.

- [ ] Seed canonical namespace rows.
  - Seed `/v1/customer`, `/v1/operator`, `/v1/owner`, `/v1/admin`, `/v1/auth`, `/v1/mobile/customer`, `/v1/mobile/picker`, `/v1/mobile/rider`, `/v1/web/{surface}`, `/v1/webhooks/{provider}`, `/v1/_meta`, and `/v1/openapi.json`.
  - Set `owner_spec_id` to the owning spec named by V2-050 for every seed row.
  - Store approved template values for `/v1/web/{surface}` and `/v1/webhooks/{provider}` in `allowed_template_values`.
  - Do not seed `/v1/op`, `/v1/platform`, unversioned `/operator`, unregistered module aliases, or an active catch-all `/v1/webhooks/{provider}/{event_family}` route.

- [ ] Backfill current base routes as route-version rows.
  - Register `/v1/_meta/version-policy`, `/v1/_meta/routes`, `/v1/_meta/api-namespaces`, `/v1/openapi.json`, `/v1/_meta/support/blocked-client`, `/v1/_meta/web-build`, and `/v1/auth/logout` as `proposed` or `active` based on implementation state.
  - Mark `/v1/auth/logout`, `/v1/_meta/version-policy`, and `/v1/_meta/support/blocked-client` with `force_upgrade_allowed = true`.
  - Mark `/v1/_meta/version-policy` and `/v1/_meta/support/blocked-client` with `kill_switch_allowed = true`.
  - Keep `/health`, `/readiness`, `/metrics`, and static assets out of `api_route_version` public route discovery unless the route scanner stores explicit internal/system records for readiness evidence.

- [ ] Add route and namespace validation helpers.
  - Implement SemVer parse and compare helpers used by route schema versions, API client versions, mobile native versions, and compatibility policies.
  - Implement namespace regex validation with segment-boundary prefix matching so `/v1/mobile/customer` matches `/v1/mobile/customer/bootstrap` but not `/v1/mobile/customerx`.
  - Implement route-pattern/api-major validation so `api_route_version.api_major` equals the major parsed from `route_pattern` and the referenced `api_namespace_registry.api_major`.
  - Implement allowed support-route checks for `force_upgrade_allowed` and `kill_switch_allowed`.

- [ ] Add lifecycle transition validation.
  - Allow `proposed -> active` only with namespace row, OpenAPI schema, auth/idempotency classification, and contract test evidence.
  - Allow `active -> deprecated` only with successor route or migration doc, mobile impact analysis, and deprecation date.
  - Allow `deprecated -> active` with rollback reason and removal of deprecation headers.
  - Allow `deprecated -> sunset` only after 180 days, passing telemetry gates, release-owner approval, and API platform owner approval.
  - Allow `sunset -> deprecated` with rollback reason and restored controller or alias.
  - Allow `sunset -> archived` only after 30 days without production callers.
  - Allow emergency `active -> sunset` only with an `api_version_emergency_exception` row carrying incident ID, fallback plan, Security/SRE approval, and post-incident review due within five business days.
  - Reject `proposed -> sunset`, `active -> archived`, `deprecated -> archived`, and non-emergency `deprecated -> sunset` before time and telemetry gates pass.

- [ ] Add SQL queries and sqlc wiring.
  - Add queries to list and create namespace rows, fetch namespace by segment-boundary prefix, list routes, fetch route by method/pattern, register route, patch route state with optimistic `expected_version`, and read support-route allow flags.
  - Add queries to insert contract snapshots and read the latest snapshot by API major.
  - Add queries to insert and list mobile app releases, fetch active production release cycles, and compute candidate cycles for API-client support windows.
  - Add queries to create, stage, activate, supersede, and list mobile compatibility policies with one active policy per app/platform/environment.
  - Add queries to insert aggregate compatibility observations and fetch complete UTC windows for sunset gate evaluation.
  - Add queries to create EAS rollout records, fetch non-terminal rollout conflicts, append rollout decisions, and update active rollout decision in one transaction.
  - Add queries to create and close emergency exception rows.
  - Update `services/core/sqlc.yaml` to include `services/core/internal/db/queries/v2_050_api_versioning.sql`.

- [ ] Extend the database gate.
  - Fail when any V2-050 table from the spec is absent.
  - Fail when namespace seed rows are missing or forbidden aliases are seeded as active namespaces.
  - Fail when route-pattern, namespace-prefix, and API-major consistency constraints are missing from the migration.
  - Fail when `api_compatibility_observation` includes raw install id, user id, phone, email, IP address, account id, or free-form device identifier columns.
  - Fail when `eas_rollout_decision` is mutable by schema design rather than append-only plus audit-id attachment.
  - Emit gate-output JSON compatible with `packages/release-manifest-schema/schemas/gate-output.schema.json`.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-050
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
Push-Location services/core; go test ./internal/apiversioning -run "TestSemVer|TestNamespace|TestRouteLifecycle" -count=1; Pop-Location
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/apiversioning -run TestRegistryStore -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
```

Expected output:

- `db:migration:check` exits `0` and reports every V2-050 table, seed namespace, consistency constraint, and privacy restriction as present.
- Namespace unit tests prove required seed rows pass, forbidden aliases fail, templated values are bounded, and segment-boundary matching rejects `/v1/mobile/customerx`.
- Lifecycle unit tests prove all allowed and forbidden transitions from the spec.
- Registry integration tests prove uniqueness, optimistic locking, support-route flags, and mobile support-window queries against real Postgres.
- Full Go tests pass.

## Acceptance Criteria

- [ ] `api_namespace_registry`, `api_route_version`, `api_contract_snapshot`, `mobile_app_release`, `mobile_compatibility_policy`, `api_compatibility_observation`, `eas_rollout_record`, `eas_rollout_decision`, and `api_version_emergency_exception` exist with fields and constraints required by V2-050.
- [ ] Required seed namespace rows exist and forbidden aliases are absent outside registered deprecated compatibility aliases.
- [ ] `api_route_version` constraints prove `route_pattern`, `namespace_id.path_prefix`, and `api_major` cannot drift.
- [ ] Route state transitions enforce the V2-050 route lifecycle state machine.
- [ ] Mobile API-client support windows can be computed from `mobile_app_release.production_release_sequence` using the two-compatible-cycle plus 180-day formula.
- [ ] Aggregate compatibility telemetry stores no raw install ID and suppresses public/dashboard cells below 50 distinct installs.
- [ ] EAS rollout decisions are append-only evidence rows and rollout state changes preserve audit linkage.
- [ ] DB gate emits schema-valid JSON evidence and blocks missing V2-050 registry requirements.
