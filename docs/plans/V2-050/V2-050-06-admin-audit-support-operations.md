# V2-050 Admin Audit Support Operations Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the admin API, permissions, step-up controls, idempotent mutations, immutable audit payloads, blocked-client support endpoint, support/admin aggregate views, and runbook operations required by V2-050.
**Architecture:** Admin mutations use V2-004 idempotency and V2-026 step-up, write V2-050 registry/policy/rollout tables with optimistic `expected_version`, and fail closed when audit persistence fails. Public support responses are static and non-PII, while admin/support views expose only aggregate compatibility data.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, Postgres 16.8, V2-004 idempotency/audit helpers, V2-026 step-up capability checks.

---

## Source Inputs

- Primary spec: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Required spec sections: FR-050-013, Public meta endpoints, Admin endpoints, Blocked-client support endpoint, EAS rollout decision endpoint, Permissions Matrix, Support and Admin Operations, Audit/Event/Analytics Contracts, Security and Privacy, Failure Modes, Acceptance Criteria
- Data dependency: `docs/plans/V2-050/V2-050-01-registry-data-model.md`
- Runtime dependency: `docs/plans/V2-050/V2-050-02-route-runtime-lifecycle.md`
- Mobile dependency: `docs/plans/V2-050/V2-050-04-mobile-version-policy-and-guards.md`
- EAS dependency: `docs/plans/V2-050/V2-050-05-expo-eas-release-rollout.md`

## Mandatory Worker Skills

- [x] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [x] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [x] If V2-026 step-up hooks are unavailable, implement the route contract behind explicit interfaces and mark live step-up proof `blocked` with the missing upstream.
- [x] Hand this slice to the independent production-readiness review in `V2-050-08-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/apiversioning/admin_handlers.go`
- Create: `services/core/internal/apiversioning/admin_handlers_test.go`
- Create: `services/core/internal/apiversioning/support_handler.go`
- Create: `services/core/internal/apiversioning/support_handler_test.go`
- Create: `services/core/internal/apiversioning/audit_payload.go`
- Create: `services/core/internal/apiversioning/audit_payload_test.go`
- Create: `services/core/internal/apiversioning/permissions.go`
- Create: `services/core/internal/apiversioning/permissions_test.go`
- Modify: `services/core/internal/authz/capability.go`
- Modify: `services/core/internal/audit/audit.go`
- Modify: `services/core/internal/idempotency/middleware.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/httpserver/server.go`
- Create: `ops/runbooks/api-versioning.md`
- Create: `docs/release/production-readiness/v2-050/evidence/admin-api.fixture.json`
- Create: `docs/release/production-readiness/v2-050/evidence/audit-payload.fixture.json`

## Tasks

- [x] Add V2-050 capabilities.
  - Add `api.versioning.read`.
  - Add `api.versioning.namespace.write`.
  - Add `api.versioning.route.write`.
  - Add `api.versioning.emergency_sunset`.
  - Add `api.versioning.mobile_policy.write`.
  - Add `api.versioning.eas_rollout.write`.
  - Ensure write capabilities require fresh step-up where the spec lists step-up.
  - Ensure emergency sunset requires fresh step-up and two-person approval.
  - Ensure EAS rollout decision requires release approval.

- [x] Implement namespace admin endpoints.
  - `GET /v1/admin/api-versioning/namespaces` lists namespace rows with filters for surface, status, and API major.
  - `POST /v1/admin/api-versioning/namespaces` creates namespace rows with `api.versioning.namespace.write`, step-up, `Idempotency-Key`, `expected_version`, `reason`, owner spec, owner team, surface, allowed callers, and bounded template values.
  - Return `403 auth.capability_denied`, `409 api.expected_version_conflict` or duplicate prefix conflict, and `422` validation problems through standard problem envelopes.
  - Write `api_version.namespace_created` audit before response commit.

- [x] Implement route admin endpoints.
  - `GET /v1/admin/api-versioning/routes` lists route registry rows with namespace, status, route, method, and API major filters.
  - `POST /v1/admin/api-versioning/routes` registers a route with `api.versioning.route.write`, idempotency, expected version, reason, auth class, idempotency requirement, lifecycle status, support-route allow flags, and schema version.
  - `PATCH /v1/admin/api-versioning/routes/{route_version_id}` changes lifecycle state, successor, migration doc, mobile impact matrix, or rollback state using optimistic locking.
  - `POST /v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset` requires incident id, user-impact note, replacement or emergency exception, fallback plan, API platform owner approval, Security/SRE approval, and post-incident review due within five business days.
  - Fail closed when successor/doc is missing for non-emergency deprecation or sunset.
  - Write `api_version.route_registered`, `api_version.route_deprecated`, `api_version.route_sunset`, or `api_version.route_emergency_sunset` audit before response commit.

- [x] Implement mobile policy admin endpoints.
  - `GET /v1/admin/api-versioning/mobile-policies` lists policies with app/platform/environment filters.
  - `POST /v1/admin/api-versioning/mobile-policies` creates draft policy with minimum native/runtime/API-client versions, recommended native version, grace period, store URL, release notes URL, decision mode, reason, and status.
  - `PATCH /v1/admin/api-versioning/mobile-policies/{policy_id}` stages or activates a policy with `expected_version`, status, reason, staging smoke evidence, device-lab proof, rollback plan, required translations, and release-owner approval.
  - Reject missing store URL for force-upgrade-capable policies.
  - Reject missing runtime/client evidence.
  - Enforce one active policy per app/platform/environment.
  - Write `api_version.mobile_policy_created` or `api_version.mobile_policy_activated` audit before response commit.

- [x] Implement EAS rollout decision admin endpoint.
  - `POST /v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision` requires `api.versioning.eas_rollout.write`, release approval, `Idempotency-Key`, expected version, decision, from/to state, percentages when required, EAS update group id, rollback artifact id when applicable, evidence, and reason.
  - Persist `eas_rollout_decision`, update `eas_rollout_record`, and write `api_version.eas_rollout_decision` audit in one transaction.
  - Return no rollout state changes when audit write or evidence persistence fails.
  - Reject malformed percentage, invalid state, stale expected version, another active rollout on same app/platform/channel/runtime, missing evidence, or missing release approval.

- [x] Implement aggregate compatibility admin endpoint.
  - `GET /v1/admin/api-versioning/compatibility` returns aggregate telemetry by time, app, platform, route, decision, and version bucket.
  - Require `api.versioning.read`.
  - Return only HLL aggregate buckets, rounded counts, source windows, and privacy-threshold flags.
  - Suppress cells below 50 distinct installs.
  - Never return raw install IDs, raw device identifiers, phone numbers, emails, tenant/order data, account IDs, access tokens, refresh tokens, or request/response bodies.

- [x] Implement blocked-client support endpoint.
  - `GET /v1/_meta/support/blocked-client` accepts `app`, `platform`, `decision`, and `support_code`.
  - Return static support metadata with `_meta`, support code, decision, allowed actions, support URL, and status page URL.
  - Allow public, rate-limited access during force-upgrade and kill-switch blocks.
  - Do not query tenant, account, order, install, user, or provider state.
  - Return `400 api.invalid_blocked_client_support_request` and `429 rate_limited` through problem envelopes.
  - Emit aggregated `api_version.blocked_client_support_read` audit/analytics without PII.

- [x] Add audit payload schemas and tests.
  - Implement common audit envelope fields: event name, schema version, event id, occurred timestamp, actor type, actor id for human/admin events, capability, request id, idempotency record scope, safe idempotency hash, entity type/id, expected/new versions, reason, evidence IDs, and privacy class `operational_audit`.
  - Implement payload validation for `api_version.namespace_created`, `api_version.route_registered`, `api_version.route_deprecated`, `api_version.route_sunset`, `api_version.route_emergency_sunset`, `api_version.mobile_policy_created`, `api_version.mobile_policy_activated`, `api_version.eas_rollout_decision`, `api_version.client_published`, and `api_version.emergency_exception_created`.
  - Fail closed for every state-changing endpoint when audit persistence fails.
  - Exclude PII, secrets, raw install IDs, request bodies, and response bodies.

- [x] Write support and rollback runbook.
  - Document blocked-client support flow: collect app, platform, native version, build number, runtime version, API client version, update channel, request ID, support code, and approximate timestamp.
  - Document aggregate compatibility lookup by version bucket.
  - Document active mobile policy and EAS rollout record checks.
  - Document update/logout/support escalation.
  - Explicitly tell support not to ask for device identifiers, tokens, phone numbers, emails, tenant names, account IDs, or order data for V2-050 triage.
  - Document that support cannot override compatibility decisions; rollback or policy changes require write capabilities and approvals.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/apiversioning -run "TestAdmin|TestSupport|TestAuditPayload|TestPermissions" -count=1; Pop-Location
Push-Location services/core; go test ./internal/authz ./internal/audit ./internal/idempotency ./internal/apiversioning -count=1; Pop-Location
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/apiversioning -run TestAdminMutationsPersistAuditAndIdempotency -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
corepack pnpm api:lint --report json --spec V2-050
```

Expected output:

- Admin handler tests pass for capabilities, step-up requirements, idempotency, optimistic conflicts, validation errors, and audit fail-closed behavior.
- Support endpoint tests prove static non-PII responses and no tenant/account/install lookup.
- Audit payload schema tests pass for every `api_version.*` event.
- Integration tests prove admin mutations persist data, idempotency, and audit in one transaction.
- API lint passes for admin and support route metadata.

## Acceptance Criteria

- [x] All V2-050 admin endpoints exist with required capabilities, step-up controls, idempotency, expected version, reason, and audit behavior.
- [x] `/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision` persists rollout decisions, audit IDs, approvals, rollback evidence, and rejects invalid transitions.
- [x] State-changing endpoints fail closed when immutable audit cannot persist.
- [x] `GET /v1/_meta/support/blocked-client` returns static non-PII support metadata and is allowed during force-upgrade and kill-switch blocks.
- [x] Support/admin compatibility views expose only aggregate bucketed telemetry and suppress cells below 50 distinct installs.
- [x] Audit payload schema tests pass for every `api_version.*` event.
- [x] Support runbook covers blocked-client, force-upgrade, kill-switch, emergency sunset, and EAS rollback operations without requesting PII or device identifiers.
