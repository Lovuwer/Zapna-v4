# V2-050 Route Runtime Lifecycle Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enforce V2-050 route namespace, required header, route lifecycle, deprecation, sunset, and internal API version behavior in the `services/core` runtime.
**Architecture:** The Go API runtime keeps Huma route definitions as the source of truth, reconciles them with database registry rows at startup, emits required version headers for every JSON response, and evaluates lifecycle interceptors before controller execution.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, Prometheus/OpenTelemetry hooks.

---

## Source Inputs

- Primary spec: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Required spec sections: FR-050-001, FR-050-002, FR-050-004, FR-050-005, FR-050-008, FR-050-010, Non-Functional Requirements, Domain Invariants, API Contract, State Machines, Failure Modes, Edge Cases, Testing Plan, Acceptance Criteria
- Data dependency: `docs/plans/V2-050/V2-050-01-registry-data-model.md`
- Existing route runtime files: `services/core/internal/api/route_record.go`, `services/core/internal/api/openapi.go`, `services/core/internal/api/problem.go`, `services/core/internal/api/envelope.go`, `services/core/internal/api/request_id.go`, `services/core/internal/httpserver/server.go`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [ ] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [ ] If registry integration tests require Postgres and it is unavailable, mark this slice `blocked` with the missing `ZAPNA_TEST_DATABASE_URL` or service startup blocker.
- [ ] Hand this slice to the independent production-readiness review in `V2-050-08-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `services/core/internal/api/problem.go`
- Modify: `services/core/internal/api/envelope.go`
- Modify: `services/core/internal/api/request_id.go`
- Create: `services/core/internal/apiversioning/headers.go`
- Create: `services/core/internal/apiversioning/headers_test.go`
- Create: `services/core/internal/apiversioning/route_scan.go`
- Create: `services/core/internal/apiversioning/route_scan_test.go`
- Create: `services/core/internal/apiversioning/lifecycle_middleware.go`
- Create: `services/core/internal/apiversioning/lifecycle_middleware_test.go`
- Create: `services/core/internal/apiversioning/internal_version.go`
- Create: `services/core/internal/apiversioning/internal_version_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/main_test.go`

## Tasks

- [ ] Extend the route record contract for V2-050.
  - Add route metadata fields for `api_major`, `schema_version`, `namespace_path_prefix`, `route_lifecycle_status`, `force_upgrade_allowed`, `kill_switch_allowed`, `mobile_impact_required`, `replacement_route`, and `migration_doc_url`.
  - Allow the V2-050 canonical route roots `/v1/customer`, `/v1/operator`, `/v1/owner`, `/v1/admin`, `/v1/auth`, `/v1/mobile/customer`, `/v1/mobile/picker`, `/v1/mobile/rider`, `/v1/web/{surface}`, `/v1/webhooks/{provider}`, `/v1/_meta`, and `/v1/openapi.json`.
  - Keep `/health`, `/readiness`, `/metrics`, and static hosting assets as the only allowed unversioned external exceptions.
  - Reject `/v1/op/*`, `/v1/platform/*` for admin/config APIs, unversioned `/operator/*`, unregistered module names as first path segment, `{tenant_slug}` authorization routes, and active catch-all `/v1/webhooks/{provider}/{event_family}` route registrations.
  - Preserve provider webhook `ProviderSignatureAuth` and `x-zapna-auth-class = provider_signature`.

- [ ] Emit V2-050 headers for JSON responses.
  - Add `X-Request-Id`, `X-Zapna-Api-Version`, `X-Zapna-Schema-Version`, and `Content-Type: application/json` on successful JSON API responses.
  - Add `Content-Type: application/problem+json` and `X-Request-Id` on all error responses.
  - Add `Sunset`, `Deprecation`, two `Link` headers, and `X-Zapna-Route-Status: deprecated` on deprecated route responses.
  - Add the same `Sunset` and `Link` headers on sunset `410 Gone` responses before controller execution.
  - Preserve the V2-004 request ID behavior and include request ID in both headers and `_meta`.

- [ ] Add internal API version enforcement.
  - Require `X-Internal-API-Version: 1` for service-to-service internal APIs that are not exposed to client apps.
  - Return `426 Upgrade Required` with `application/problem+json` and `api.internal_version_unsupported` when the internal header is missing, malformed, or not `1`.
  - Exclude internal routes from public `_meta/routes`, `_meta/api-namespaces`, and generated public route discovery.
  - Keep internal routes covered by contract tests.

- [ ] Add startup route registry reconciliation.
  - Build a machine-readable route inventory from Huma route definitions, route records, and emitted OpenAPI.
  - In CI and non-local environments, fail startup when an external route lacks `api_namespace_registry` or `api_route_version` data.
  - Fail startup when a route pattern does not segment-boundary match the namespace row, when API major differs from the route path, or when a route status is incompatible with handler presence.
  - Emit `api_version_registry_mismatch_total` with bounded `environment` and `mismatch_type` labels for production mismatches.
  - Allow local development to run with a clear warning-mode evidence record when the registry database is not configured.

- [ ] Add public meta route inventory behavior.
  - Implement `GET /v1/_meta/routes` with sanitized active/deprecated public route inventory.
  - Implement `GET /v1/_meta/api-namespaces` with sanitized active public namespace list.
  - Exclude internal-only routes, hidden admin diagnostics, provider secrets, private migration docs, raw URLs, and actor IDs.
  - Allow edge caching for public route inventory for at most 300 seconds.
  - Return `429 rate_limited` through the standard problem envelope when the public meta route rate limit is exceeded.

- [ ] Add route lifecycle middleware.
  - Evaluate route lifecycle before controller execution.
  - Let `active` routes execute with no deprecation headers.
  - Let `deprecated` routes execute and emit deprecation headers plus generated-client warning metadata.
  - Return `410 Gone` for `sunset` routes before controller execution with `api.route_sunset`, successor route, migration doc, request ID, schema metadata, and `Sunset`/`Link` headers.
  - Retain archived registry rows for audit and keep archived route handlers absent from runtime route registration.
  - Ensure kill-switch and mobile compatibility ordering stays compatible with FR-050-010: kill switch beats sunset; sunset beats runtime/client/native checks; runtime beats API-client and native force-upgrade.

- [ ] Add deprecation header audit hooks.
  - Emit `api_version_deprecation_headers_total` when deprecated-route headers are attached.
  - Add route log context for request id, route pattern, API major, schema version, route status, client surface, app, platform, native version bucket, runtime version bucket, API client version bucket, compatibility decision, and policy id.
  - Do not log raw install IDs, phone numbers, email addresses, access tokens, refresh tokens, provider secrets, request bodies, or response bodies.

- [ ] Add runtime failure-mode tests.
  - Test startup fails on unregistered external routes.
  - Test namespace segment-boundary matching rejects `/v1/mobile/customerx`.
  - Test required success and error headers.
  - Test deprecated routes emit `Sunset`, `Deprecation`, both `Link` headers, and `X-Zapna-Route-Status`.
  - Test sunset routes return `410` and a spy handler is not called.
  - Test internal API version mismatch returns `426`.
  - Test public route discovery excludes internal routes and private diagnostics.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/api ./internal/httpserver ./internal/apiversioning -run "TestRouteRecord|TestVersionHeaders|TestInternalAPIVersion|TestLifecycle|TestRouteInventory" -count=1; Pop-Location
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/apiversioning -run TestStartupRouteRegistryReconcile -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
corepack pnpm api:lint --report json --spec V2-050
corepack pnpm api:check-drift --report json --spec V2-050
```

Expected output:

- Route runtime unit tests pass for V2-050 route roots, forbidden aliases, required headers, lifecycle behavior, public discovery sanitization, and internal version mismatch.
- Startup reconcile integration tests fail closed when registry rows are missing and pass when namespace/route rows match route records.
- Full Go tests pass.
- API lint and drift gates see the V2-050 metadata and route inventory without uncommitted OpenAPI drift.

## Acceptance Criteria

- [ ] All external runtime routes are registered in `api_namespace_registry` and `api_route_version` before non-local startup succeeds.
- [ ] Namespace validation accepts the canonical seed prefixes and rejects forbidden aliases.
- [ ] Every JSON success response includes `X-Request-Id`, `X-Zapna-Api-Version`, `X-Zapna-Schema-Version`, and `application/json`.
- [ ] Every problem response includes `application/problem+json` and `X-Request-Id`.
- [ ] Deprecated routes emit `Sunset`, `Deprecation`, `Link`, `X-Zapna-Route-Status`, request ID, and schema metadata.
- [ ] Sunset routes return `410 Gone` and do not invoke Go route handlers.
- [ ] Internal service-to-service version mismatch returns `426 Upgrade Required` with `problem+json`.
- [ ] Public route and namespace discovery responses are sanitized and exclude internal-only routes.
