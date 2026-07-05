# V2-004 Security Route Controls Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the reusable route-control middleware required for V2-004: tenant resolution, capability checks, object authorization, idempotency, audit, cursor pagination, and rate limiting.
**Architecture:** Route records declare the contract, middleware enforces it before handler logic, and storage helpers from plan 01 provide durable idempotency, audit, and policy reads. Downstream feature routes can only register after these controls are present.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, Postgres RLS, Redis-compatible token buckets, HMAC cursor signing.

---

## Source Inputs

- Primary spec: `specs/V2-004-storefront-api-base-scaffold.md`
- Required spec sections: Tenant Context Rules, Error Taxonomy, Idempotency Baseline, Pagination/Filtering/Sorting, Permissions Matrix, Object-Level Authorization Baseline, Rate Limits, Failure Modes, Edge Cases
- Dependency plans: `V2-004-01-data-rls-tenant-context.md`, `V2-004-02-core-route-runtime.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [ ] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [ ] Treat auth step-up internals as V2-026-owned; this slice must preserve V2-004 metadata, problem, audit, and object-auth behavior without inventing the V2-026 challenge engine.
- [ ] Hand this slice to the independent production-readiness review in `V2-004-07-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/authz/capability.go`
- Create: `services/core/internal/authz/object_predicate.go`
- Create: `services/core/internal/authz/object_predicate_test.go`
- Create: `services/core/internal/audit/audit.go`
- Create: `services/core/internal/audit/audit_test.go`
- Create: `services/core/internal/idempotency/hash.go`
- Create: `services/core/internal/idempotency/store.go`
- Create: `services/core/internal/idempotency/middleware.go`
- Create: `services/core/internal/idempotency/idempotency_test.go`
- Create: `services/core/internal/pagination/cursor.go`
- Create: `services/core/internal/pagination/pagination_test.go`
- Create: `services/core/internal/ratelimit/policy.go`
- Create: `services/core/internal/ratelimit/middleware.go`
- Create: `services/core/internal/ratelimit/ratelimit_test.go`
- Modify: `services/core/internal/api/problem.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/httpserver/server.go`
- Create: `services/core/config/api_rate_limit_policy.v1.json`

## Tasks

- [ ] Add capability and tenant resolution primitives.
  - Resolve tenant source from route metadata values `none`, `jwt_membership`, `object_lookup`, `provider_mapping`, `platform_case`, and `worker_source`.
  - Reject missing required tenant context with `400 tenant.required`.
  - Reject conflicting tenant sources with `403 tenant.context_ambiguous`.
  - Never treat body tenant id, queue payload tenant id, provider webhook body tenant id, or `X-Zapna-Tenant-ID` alone as tenant authority.
  - Allow `X-Zapna-Tenant-ID` only on operator/owner/admin routes where active membership or scoped case access proves authority.

- [ ] Add object-level authorization combinators.
  - Require every non-public route to declare both capability and object predicate.
  - Implement baseline predicates for customer ownership, operator tenant membership, picker assignment, rider assignment, owner capability, support case access, platform admin case/legal basis, system worker source object, and provider server-owned mapping.
  - Add tests for positive actor, same-tenant wrong relationship, cross-tenant object id, missing capability, expired/stale token classification, spoofed tenant input, and required audit emission.

- [ ] Implement hidden-object denial behavior.
  - Return 404 `object.not_found` for cross-tenant hidden-object access using the same title/detail as a genuine miss.
  - Emit `authorization.object_hidden.denied` audit with `decision = deny`, target type/id, request id, capability, `safe_diff.authz_outcome = hidden_cross_tenant`, route operation id, and hashed target-tenant hint when known.
  - Add tests proving the response does not include target tenant, target existence, or predicate diagnostics.

- [ ] Add audit writer behavior.
  - Insert append-only `api_audit_log` rows for mutations, permission denials, cross-tenant attempts, idempotency mismatches, webhook receipts, job replays, admin scoped access, and security-relevant rate-limit events.
  - Abort high-risk/security business transactions when audit insert fails.
  - Hash IP, user agent, and device values before persistence.
  - Reject raw secrets, OTPs, phone numbers, addresses, raw payment identifiers, and bearer tokens in safe diffs.

- [ ] Implement canonical idempotency hashing and middleware.
  - Validate `Idempotency-Key` shape before handler logic: 8 to 128 printable ASCII characters, no PII or bearer-token patterns.
  - Hash uppercased method, normalized path/query, canonical JSON body, actor id, actor type, tenant id, route operation id, and scope.
  - Exclude `X-Request-ID`, trace headers, volatile transport timestamps, and authorization token bytes.
  - Insert `idempotency_record` with `state = in_progress` before side effects.
  - Return stored response with `Idempotency-Replayed: true` for same hash and `completed`.
  - Return 409 `idempotency.in_progress` with `Retry-After: 1` for same hash and `in_progress`.
  - Return 409 `idempotency.key_reuse` and audit when the same key has a different hash.
  - Add duplicate storm tests proving one side effect and deterministic replay.

- [ ] Implement cursor pagination, filtering, and sorting helpers.
  - Use default limit 25 and maximum 100 unless a downstream route declares a lower maximum.
  - Encode opaque base64url cursors containing version, route operation id, tenant id hash, filter hash, sort tuple, last row tuple, and issue time.
  - Sign cursors with HMAC.
  - Require allowlisted sort fields and include immutable `id` tiebreaker in every default sort.
  - Require filters to declare name, type, enum values, min/max, and index support.
  - Return `400 request.validation_failed` for cursor tenant mismatch, expired cursor, unknown sort key, or filter hash mismatch.
  - Add tests for deleted/unauthorized row skipping and no offset pagination on tenant business tables over 1,000 rows.

- [ ] Implement rate-limit policy runtime.
  - Load committed policy seed/config from `services/core/config/api_rate_limit_policy.v1.json`.
  - Use durable `api_rate_limit_policy.policy_key` and `policy_version` as production route authority.
  - Fail readiness and route registration when OpenAPI metadata, committed config, durable rows, runtime limiter, and dashboard labels disagree.
  - Return 429 `rate.limit_exceeded` with `Retry-After`, `RateLimit-Limit`, `RateLimit-Remaining`, and `RateLimit-Reset`.
  - Audit authenticated, admin, provider, tenant, money, inventory, and privacy overages.
  - Run rate-limit checks before provider calls and before existence checks that could leak state.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/authz ./internal/audit ./internal/idempotency ./internal/pagination ./internal/ratelimit -count=1; Pop-Location
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test -tags=integration ./internal/idempotency ./internal/audit ./internal/ratelimit -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
corepack pnpm api:lint --report json
corepack pnpm db:migration:check --report json
```

Expected output:

- Unit tests pass for capability/object predicates, hidden-object denial, audit safe diffs, canonical idempotency hashing, cursor signing, filter validation, and rate-limit policy selection.
- Integration tests pass for idempotency insert/replay/mismatch/in-progress behavior, audit transaction failure behavior, and durable rate-limit policy version checks.
- API lint reports all routes with declared capability, tenant source, object predicate, idempotency scope when required, rate-limit policy, audit event, and stable error codes.

Latest 2026-07-02 evidence:

- `Push-Location services/core; go test ./internal/httpserver -run "TestRouteSecurityControlsAuthorizeBeforeIdempotencyKeyValidation|TestRouteIdempotencyUsesResolvedSecurityTenantAndActor|TestRouteAuthorizationDeniesHiddenObjectBeforeHandlerAndAudits" -count=1; Pop-Location` exited `0`, verifying capability/tenant authorization runs before idempotency key rejection, idempotency identity uses the resolved route security tenant and actor, and hidden-object denial audit safe diffs include `route_operation_id`.
- `Push-Location services/core; go test ./internal/httpserver -count=1; Pop-Location` exited `0`.
- `Push-Location services/core; go test ./internal/authz ./internal/audit ./internal/idempotency ./internal/ratelimit ./internal/httpserver ./cmd/core -count=1; Pop-Location` exited `0`.
- `docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/summary.json` records a passing Docker-backed run with `ZAPNA_DB_GATE_LIVE_ROLE_CHECK=1` enabled. `postgres-role-check.out` confirms `zapna_test rolsuper=false rolbypassrls=false`; `db-migration-check-json.out` reports `39` passed / `0` failed; `go-integration.out` reports `ok` for `./internal/db`, `./internal/webhooks`, `./internal/idempotency`, `./internal/jobs`, `./cmd/core`, and `./internal/httpserver`.

## Acceptance Criteria

- [ ] Every route has a declared capability and object predicate.
- [ ] Cross-tenant hidden-object access returns non-leaking 404 `object.not_found` and emits `authorization.object_hidden.denied`.
- [ ] Every mutation/webhook/job command has durable idempotency with replay, in-progress, and hash mismatch tests.
- [ ] Problem envelope codes come from the V2-004 taxonomy or an approved downstream namespace.
- [ ] List endpoints use signed opaque cursors, allowlisted filters, deterministic sort, and immutable tiebreaker.
- [ ] Every production route has a version-matched rate-limit policy across OpenAPI metadata, committed config, durable rows, runtime limiter, and dashboard labels.
- [ ] Audit rows are emitted for required allow, deny, replay, admin/support access, and rate-limit events.

