spec_id: V2-004
title: V2-004: Storefront API - Base Scaffold
contract_status: Foundation Contract - Production Enablement Gated
production_enablement_status: Gated
source_v2_spec: specs_v2/V2-004-storefront-api-base-scaffold.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-004: Storefront API - Base Scaffold

## Status

Foundation contract baseline. Production enablement remains gated by the acceptance criteria, rollout evidence, alert runbooks, and rollback drills in this spec; this status is not a production-ready certification by itself.

This spec replaces the reusable V2 scaffold and the old Spec 04 evidence. It is the binding baseline for every HTTP route, database access path, worker, webhook, and generated client that participates in the Storefront API surface. A downstream spec can add stricter rules; it cannot weaken the rules in this file.

## Owner

Commerce platform owner, with Security owning authorization/RLS requirements, SRE owning readiness/rate-limit/observability requirements, and Client Platform owning generated-client compatibility.

## Summary

V2-004 defines the Storefront API platform contract for `services/core`: versioned route shape, request/response envelopes, tenant context, database RLS, idempotency, error taxonomy, pagination/filtering/sorting, object-level authorization, audit logging, request IDs, rate limits, webhook receipt, worker tenant isolation, route metadata, Go/Huma v2 OpenAPI 3.1 emission, Go backend compile gates, and generated TypeScript UI client production gates.

The implementation target is `services/core`, the Go modular backend that serves `/v1/*` Storefront API traffic. It must emit OpenAPI 3.1 from Go route definitions through Huma v2, compile Go backend artifacts in CI, and preserve the externally visible contract and database isolation behavior in this spec.

## Problem

The old Storefront API base spec contained useful evidence around RLS, `withTenant`, idempotency, health checks, structured logs, and OpenAPI drift checks, but it mixed stale architecture notes with route-specific auth details and did not define a corpus-wide route contract. The scaffolded V2 file then replaced that evidence with reusable resource tables and reusable route shapes.

Implementation agents need one production contract that all later specs can inherit. Without this baseline, downstream teams will create incompatible route namespaces, leak tenant existence, use inconsistent error shapes, skip object predicates, apply idempotency differently, rely on volatile dedupe, or generate clients from incomplete schemas.

## Goals

- Define the mandatory route contract for all Storefront API HTTP endpoints and provider webhooks.
- Enforce tenant isolation through both application tenant context and Postgres RLS.
- Require object-level authorization, stable errors, audit rows, idempotency, rate limits, request IDs, and generated-client metadata for every route.
- Provide list semantics that are safe for large tenant datasets: cursor pagination, filter allowlists, and deterministic sorting.
- Make webhook and worker tenant context unspoofable by requiring server-owned tenant derivation before tenant-scoped work starts.
- Create executable acceptance criteria that later specs can test against.

## Non-Goals

- Implement catalog, cart, checkout, payments, fulfillment, notifications, uploads, support, or admin UI business flows.
- Define the feature flag engine; V2-048 owns flag storage/evaluation but must not make RLS, audit, auth, idempotency, or tenant enforcement disableable by ordinary flags.
- Define API deprecation lifecycles or old-client sunset windows; V2-050 owns lifecycle policy and must consume this route standard.
- Define event schema registry semantics beyond the base tenant/idempotency/audit fields; V2-051 owns event versions.
- Define audit retention TTLs; V2-052 owns retention classes after this spec defines audit fields and write requirements.
- Define fresh-factor step-up challenges; V2-026 owns step-up, but it must satisfy this spec's route, audit, error, and object-auth baselines.
- Create interactive admin UI routes; V2-030 owns UI and operator/admin workflows.
- Define or enable native ERPNext, Frappe, or POSNext runtime behavior. Current BYO ERP routes remain Storefront API consumers only when their owning specs satisfy this baseline.

## Users and Personas

- Customer clients using generated API clients from Expo and web.
- Store operators, pickers, riders, store owners, support staff, and platform admins acting through role/capability-scoped clients.
- Provider webhook senders whose events must be verified and mapped to tenants server-side.
- Background workers processing tenant-scoped jobs.
- Implementation agents building downstream specs that add business endpoints.

## Roles and Permissions

- Roles are display and assignment bundles only. Authorization decisions use exact route capabilities, tenant/object predicates, token/session posture, and route metadata.
- Security owns capability taxonomy, object-authorization predicates, bearer-token requirements, step-up integration points, provider signature policy, and cross-tenant denial audit semantics.
- Commerce Platform owns route records, idempotency scopes, operation IDs, source object reloads, and downstream route implementation compliance.
- SRE owns readiness, metrics, rate-limit runtime sync, alert thresholds, runbook evidence, and rollback execution.
- Client Platform owns generated TypeScript client publication, compatibility gates, and rollback to the last passing client package.
- Provider webhook senders are not user roles. Their only baseline authentication class is provider signature verification over the raw body; they never choose tenant, actor, or object authority from arbitrary request fields.
- Support and platform admin access require exact capability plus case/legal basis, reason capture, masked views where applicable, audit, and stronger controls from downstream specs for protected actions.

## Assumptions

- V2-001 provides repo layout, CI runner, package manager commands, runtime container baseline, database migration tooling, and environment/secret validation.
- Postgres is the source of truth for tenant-scoped business state. Search indexes, client caches, provider dashboards, object storage metadata, and ERP mirrors are not authorization sources.
- Every tenant-scoped persisted row has `tenant_id UUID NOT NULL`, except explicitly global reference tables that are read through audited, capability-scoped functions.
- Every externally callable route is represented in the Go/Huma v2 OpenAPI 3.1 surface and generated into required TypeScript UI clients before web, Expo, Next.js dashboard, owner, operator, admin, onboarding, or customer-web implementation uses it.
- Old specs and ADRs are evidence only. A requirement from old Spec 04 applies only where it is restated here.

## Dependencies

- Upstream: V2-001 repo/runtime/CI/database migration baseline.
- Parallel foundations that consume this spec: V2-026 auth hardening, V2-048 feature flags, V2-050 versioning, V2-051 event registry, V2-052 audit retention.
- Direct downstream route consumers: V2-002, V2-003, V2-005, V2-006, V2-010, V2-011, V2-012, V2-013, V2-018, V2-023, V2-027, V2-029, V2-030, V2-039, V2-040, V2-041, V2-042, V2-043, V2-044, V2-045, V2-046, V2-049, V2-053, V2-054, V2-055, V2-060.
- Dependency correction: V2-004 does not depend on V2-002 Bridge. Bridge and commerce specs depend on this API/RLS/idempotency baseline.

### Release-Cut Build-Start Patch - 2026-06-16

For the first usable MVP release slice, QR and active BYO import/mapping/catalog route families are direct consumers of this API/RLS/idempotency/generated-client baseline. This includes active BYO and launch-path specs V2-017, V2-032, V2-033, V2-035, and V2-037, plus QR spec V2-064. V2-036 report-only reconciliation evidence is consumed through the active BYO lane only; it is not an independent first-slice route blocker.

Every QR or active BYO route, worker command, provider callback, admin action, import/export action, mapping action, reconciliation/report action, and generated-client method introduced by V2-017, V2-032, V2-033, V2-035, V2-037, or V2-064 must use the V2-004 API envelope, tenant/RLS context, durable idempotency where side-effecting, object authorization, error envelope, rate-limit policy, request ID propagation, and audit/event hooks. Those specs may add stricter domain-specific requirements, but they must not register or merge external, customer, operator, admin, webhook, or integration routes that bypass this baseline. This patch authorizes build-start alignment only; production enablement remains gated by this spec and the downstream QR/BYO acceptance criteria.

## OSS/vendor research and build-vs-fork decision

Research source: `specs/_oss_repository_research_addendum_2026-06-27.md`, `specs/_oss_repository_integration_report_2026-06-27.md`, `specs/_parallel_agent_delivery_playbook_2026-06-27.md`, and `specs/_spec_creation_governance.md`.

| Field | Decision |
|---|---|
| Problem area | Go Storefront API runtime, route metadata, OpenAPI emission, tenant-scoped Postgres access, RLS, idempotency storage, migrations, and background job boundary. |
| Searched repositories/packages/vendors | chi, Huma, pgx, sqlc, goose, River, Prometheus Go client, and related OpenAPI/codegen gates from the 2026-06-27 reports. |
| Fork/adapt/build decision | Use chi, Huma, pgx, sqlc, goose, and River behind Zapna-owned packages. Build Zapna-owned RLS, tenant context, idempotency, audit, problem-envelope, and route-metadata logic internally. Do not fork a commerce platform or let external libraries become tenant/payment/catalog authority. |
| License/legal/security approval | Required before production use: dependency review, license-policy pass, vulnerability scan, SBOM capture, Security approval for request-path libraries, and SRE approval for operational behavior. |
| Abstraction boundary/wrapper requirement | Own `services/core/internal/http/router`, `services/core/internal/api`, `services/core/internal/db`, `services/core/migrations`, and `services/core/internal/jobs` boundaries. Handlers consume Zapna interfaces, not raw provider/global state. |
| Rollback/replace plan | Router/API/db/job libraries remain replaceable behind owned packages. Route registration can disable affected operation IDs while preserving audit, idempotency, and webhook evidence. |
| Test fixture/adaptation plan | Fixtures must cover middleware order, OpenAPI metadata, tenant transaction isolation, pooled session contamination, idempotency replay/conflict, RLS forced-deny, migration checks, and tenant-spoofed worker payload rejection. |

## Source of Truth and Ownership

| Concern | Source of truth | Producer | Consumer | Error behavior | Privacy and audit constraints |
|---|---|---|---|---|---|
| Route contract | `services/core` Go/Huma v2 route definitions emitted as OpenAPI 3.1 plus the route record required by this spec | Commerce Platform | Go API runtime, generated TypeScript UI clients, CI contract lint | Route cannot register when metadata is missing or drifted, and API release blocks when Go backend artifacts fail to compile | Examples must contain no secrets or raw PII; operation IDs join logs, metrics, traces, and audit |
| Tenant-scoped business state | Postgres tenant tables under forced RLS | Owning downstream domain spec | Route handlers, workers, support/admin views | Missing tenant context fails closed through RLS and safe problem response | Tenant detail reads require capability/object predicate and audit where sensitive |
| Idempotency | `idempotency_record` | Route handler, webhook dispatcher, worker, saga starter, provider webhook dispatcher | Retry/replay handlers, support investigation | Hash mismatch returns 409 and never reaches handler logic | Single shared table keyed by `(tenant_id, scope, key)`; keys and stored responses must be replay-safe and PII-free |
| Webhook intake | `api_webhook_receipt` | Webhook ingress before tenant work | Webhook dispatcher, SRE alerts, support queries | Invalid signature returns 401; verified unresolved mapping persists `tenant_unresolved` | Raw body hash is stored; raw body storage requires downstream retention approval |
| Audit evidence | `api_audit_log` | Authn/authz/idempotency/webhook/worker/admin paths | Security, support, compliance, incident review | Required audit write failure aborts high-risk/security transaction | Safe diffs only; no raw secrets, OTPs, payment identifiers beyond safe references, or raw PII |
| Rate-limit policy | Committed `api_rate_limit_policy` seed/config loaded into durable rows with `policy_key` and `policy_version` | SRE | Runtime limiter, OpenAPI metadata, dashboards | Missing or version-mismatched policy fails readiness and blocks route registration | Labels use route/policy keys only; tenant labels are hashed or capped |
| Generated client | CI-generated TypeScript UI package from Go-emitted OpenAPI | Client Platform | Web, Expo, Next.js dashboard, owner, operator, admin, onboarding, customer-web clients, and implementation agents | Contract drift or TypeScript compile failure blocks UI client publication | Generated examples inherit OpenAPI privacy rules |

## User Journeys

1. A client sends a request with auth credentials where required, tenant context where allowed, optional `X-Request-ID` caller correlation, and `Idempotency-Key` for mutations. If `X-Request-ID` is absent, ingress generates it before validation and returns it on the response. The API validates schema, tenant context, capability, object predicate, rate limit, and optimistic version before handler logic runs.
2. A list endpoint returns tenant-authorized rows through cursor pagination with deterministic sort and validated filters; the response includes `next_cursor`, request metadata, and stable generated-client types.
3. A mutation creates or reuses an idempotency row, executes tenant-scoped DB work under RLS, writes audit evidence, returns a stable response, and replays that response on duplicate retries.
4. A provider webhook is received only after raw signature verification. Tenant-scoped processing starts only after server-owned tenant mapping succeeds; unresolved verified receipts persist as `tenant_unresolved` without tenant context.
5. A background worker reloads the source object, derives tenant from persisted state, enters tenant context for exactly one tenant/unit of work, and refuses spoofed tenant IDs in queue payloads.

## Functional Requirements

- FR-001: Every externally callable route under Storefront API must live under `/v1/*`, except `/health`, `/readiness`, and internal `/metrics`.
- FR-002: Every route must be represented in committed OpenAPI 3.1 with schemas, examples, error responses, auth requirements, tenant source, idempotency scope, rate-limit policy, audit event, and object-authorization predicate.
- FR-003: Every tenant-scoped DB read/write must run inside a tenant context that sets `app.tenant_id`, `app.request_id`, and `app.actor_id` with transaction-local scope.
- FR-004: Postgres RLS must be enabled and forced on every tenant-scoped table before production traffic reaches code that touches that table.
- FR-005: Interactive request handlers and admin web pools must not use `BYPASSRLS`. Cross-tenant detail access requires purpose-bound, audited, read-only functions or views.
- FR-006: Every mutation, provider webhook, worker command, and queued side effect must be idempotent with durable storage, request hash comparison, replay semantics, and audit on mismatch.
- FR-007: Capability checks are insufficient by themselves. Every object route must declare and enforce an object-level authorization predicate before returning existence or state.
- FR-008: All errors must use the standard problem envelope and a code from the taxonomy in this spec or an approved downstream namespace.
- FR-009: All list endpoints must use cursor pagination, deterministic sort with an immutable tiebreaker, explicit filter allowlists, and no arbitrary SQL column names from clients.
- FR-010: Every request must carry or receive a request ID; logs, traces, audit rows, idempotency rows, and response headers must link to it.
- FR-011: Every route must have a rate-limit bucket with actor, tenant, IP/device, and route dimensions appropriate to the surface.
- FR-012: Every mutation, permission denial, cross-tenant attempt, idempotency mismatch, webhook receipt, job replay, admin scoped access, and security-relevant rate-limit event must emit an audit row.
- FR-013: Generated TypeScript UI clients must be produced from Go-emitted OpenAPI in CI; web, Expo, Next.js dashboard, owner, operator, admin, onboarding, and customer-web code must not hand-write Storefront API URLs or response types.

## Non-Functional Requirements

- API p95 latency target before downstream provider calls: reads <= 300 ms, writes <= 700 ms, webhook receipt <= 200 ms.
- Tenant isolation failures, audit write failures for high-risk actions, auth verification failures, and unknown stock/money/provider state must fail closed.
- Logs and traces must be structured, low-cardinality, and scrubbed before write; phone numbers, tokens, OTPs, payment identifiers beyond safe references, addresses, and raw provider secrets must not appear in logs.
- Route contracts must be deterministic enough that Go-emitted OpenAPI is stable and generated TypeScript UI clients compile without hand patches.
- Internal metrics endpoints must not be exposed on the public API port.
- Every required control in this spec must have an automated test or an explicit staging smoke proof before production enablement.

## Domain Invariants

- `tenant_id` is part of every tenant-scoped business row, idempotency row, audit row, webhook mapping, and job unit.
- RLS is the last line of defense, not the first. Application code must still derive and validate tenant context before querying.
- Queue payloads, request headers, request bodies, and provider webhook bodies are not trusted tenant authorities.
- Authenticated platform admins are still subject to object, case, capability, reason, step-up/two-person, and audit requirements for tenant detail.
- Cursor contents are opaque to clients and cannot grant access; every page fetch re-runs authorization.
- Idempotency keys identify logical intent, not retry attempts. Attempt numbers belong in child attempt tables owned by downstream specs.
- `*_paise` and other int64 API fields are serialized as decimal strings in JSON. Persisted money is integer paise in the database. Quantity decimals are serialized as strings with declared precision.
- Search/read models can accelerate reads but cannot authorize mutations or become a source of truth for tenant ownership.

## Data Model

### `idempotency_record`

Purpose: durable replay and duplicate-side-effect prevention for all Storefront API mutations, worker commands, provider webhook processing, and saga starts. This is the only idempotency table for route, worker, webhook, saga, integration, and replay semantics.

Required fields:

| Field | Type | Requirement |
|---|---|---|
| `tenant_id` | UUID | Required. Use sentinel `00000000-0000-0000-0000-000000000000` only for true platform-global operations that have no tenant detail. |
| `scope` | TEXT | Required. Format `<surface>.<operation>.v<major>`, for example `checkout.confirm.v1`. |
| `key` | TEXT | Required. 8-128 chars, printable ASCII, no PII, no bearer tokens. |
| `request_hash` | TEXT | SHA-256 of canonical method, normalized path/query, canonical JSON body, actor id, tenant id, and operation version. |
| `response_status` | INT | Stored when state reaches `completed`. |
| `response_body` | JSONB | Stored problem or success envelope. Must be redacted and replay-safe. |
| `state` | TEXT | One of `in_progress`, `completed`, `failed_retryable`, `failed_terminal`. |
| `resource_type` | TEXT | Optional target aggregate type. Required once known. |
| `resource_id` | UUID/TEXT | Optional target aggregate id. Required once known. |
| `actor_type` | TEXT | `customer`, `operator`, `picker`, `rider`, `owner`, `support`, `platform_admin`, `system`, or `provider`. |
| `actor_id` | UUID/TEXT | Authenticated actor id, provider event id, or system worker id. |
| `request_id` | UUID | The first request ID that created the record. |
| `expires_at` | TIMESTAMPTZ | Earliest allowed purge time; downstream specs can require longer retention. |
| `created_at`, `updated_at` | TIMESTAMPTZ | Required. |

Constraints and indexes:

- Primary key: `(tenant_id, scope, key)`.
- Unique partial index on `(tenant_id, scope, resource_type, resource_id)` where a downstream spec declares one logical command per resource.
- Index on `(expires_at)` for cleanup.
- RLS policy enforces `tenant_id = current_setting('app.tenant_id')::uuid`, except sentinel global operations handled only through audited platform functions.

Retention tiers:

- Non-money/non-inventory HTTP mutations: minimum 24 hours.
- Workflow commands and operational jobs: minimum 30 days.
- Money, inventory, refund, invoice, tenant export, provider webhook, and compliance actions: minimum 180 days or until the owning reconciliation/retention spec requires longer.

Invariants:

- No downstream spec may introduce a parallel route-specific idempotency table.
- Mutating HTTP endpoints use the `Idempotency-Key` request header.
- Inbound webhooks use a provider event ID or equivalent immutable event key within a provider-scoped `scope`.
- Saga starts and worker commands reserve keys in this same table before executing side effects.
- Exact replays return the stored terminal response when the request fingerprint matches; conflicting payloads with the same `(tenant_id, scope, key)` fail closed.
- TTL and cleanup behavior are shared across scopes, with downstream specs allowed only to extend retention.

### `api_webhook_receipt`

Purpose: unspoofable provider event intake before tenant-scoped processing.

Required fields:

| Field | Type | Requirement |
|---|---|---|
| `id` | UUID | Primary key. |
| `provider` | TEXT | Stable provider namespace, for example `phonepe`, `twilio`, `freshdesk`, `mailgun`, `three_pl`. |
| `provider_event_id` | TEXT | Provider's event/message id. Required if provider supplies one. |
| `raw_body_hash` | TEXT | SHA-256 of exact raw body bytes. |
| `signature_status` | TEXT | `verified`, `failed`, or `not_applicable_for_internal_test_fixture`. Production provider traffic cannot use `not_applicable`. |
| `provider_account_ref` | TEXT | Server-owned account/link/secret reference used for tenant mapping. |
| `resolved_tenant_id` | UUID | Nullable until mapping succeeds. Must not come from request header/body alone. |
| `object_ref_type`, `object_ref_id` | TEXT | Provider order/payment/ticket/message/shipment reference used for object mapping. |
| `state` | TEXT | One of `received`, `verified`, `tenant_unresolved`, `tenant_resolved`, `dispatched`, `processed`, `duplicate`, `dead_lettered`. |
| `error_code` | TEXT | Standard problem code when mapping/processing fails. Required as `webhook.tenant_unresolved` while `state = tenant_unresolved`. |
| `received_at`, `processed_at` | TIMESTAMPTZ | Required timestamps. |

Constraints:

- Unique `(provider, provider_event_id)` when `provider_event_id IS NOT NULL`.
- Unique `(provider, raw_body_hash)` for providers without stable event ids where the downstream spec opts in.
- No tenant context is entered until `signature_status = verified` and `resolved_tenant_id` is derived from server-owned mapping.
- A verified receipt that cannot be mapped yet is persisted with `signature_status = verified`, `state = tenant_unresolved`, `error_code = webhook.tenant_unresolved`, and `resolved_tenant_id = NULL`; it is alertable and support-queryable without entering tenant context.

### `api_audit_log`

Purpose: immutable security and business evidence. V2-052 owns retention TTLs; V2-004 owns required fields and write semantics.

Required fields:

| Field | Type | Requirement |
|---|---|---|
| `id` | UUID | Primary key. |
| `tenant_id` | UUID | Required for tenant actions; sentinel only for platform-global aggregate actions. |
| `request_id` | UUID | Required. |
| `trace_id` | TEXT | Required when tracing is enabled; null only for startup failures before trace creation. |
| `actor_type`, `actor_id` | TEXT | Required. |
| `capability` | TEXT | Required for actor-driven actions. |
| `action` | TEXT | Stable audit event name, for example `order.cancel.denied`. |
| `target_type`, `target_id` | TEXT | Required for object actions. |
| `decision` | TEXT | `allow`, `deny`, `replay`, `noop`, `system`. |
| `reason` | TEXT | Required for admin/support/destructive/replay actions. |
| `idempotency_scope`, `idempotency_key` | TEXT | Required for idempotent actions. |
| `safe_old`, `safe_new`, `safe_diff` | JSONB | Redacted summaries only; no raw PII/secrets. |
| `ip_hash`, `user_agent_hash`, `device_hash` | TEXT | Hashes only, with rotating secret salt. |
| `retention_class` | TEXT | Initial value from route metadata; final TTL owned by V2-052. |
| `created_at` | TIMESTAMPTZ | Required. |

Write semantics:

- For auth, tenant, money, inventory, privacy, admin, provider, and state-transition actions, audit insert failure aborts the business transaction.
- Permission denials are audited. High-volume denial sampling is allowed only for anonymous public abuse after rate-limit counters are recorded; authenticated denials are not sampled.
- Audit rows are append-only. Corrections are new rows referencing the prior audit id.

### `api_rate_limit_policy`

Purpose: committed route-level defaults and optional tenant-safe overrides.

Required fields: `policy_key`, `policy_version`, `route_pattern`, `method`, `bucket_key_template`, `limit`, `window_seconds`, `burst`, `scope`, `owner`, `created_at`, `updated_at`.

Rules:

- Production route metadata must reference a durable `api_rate_limit_policy.policy_key`; compile-time defaults are allowed only in local/unit tests and must fail readiness if used by a production route.
- Tenant-specific overrides can only lower limits unless an SRE-approved incident or launch record is attached.
- Redis can enforce counters, but policy source, `policy_version`, and override audit are durable.
- CI and readiness compare OpenAPI `x-zapna-rate-limit`, committed policy seed/config, durable rows, and runtime limiter version; any missing key or version mismatch blocks route registration.

## RLS Baseline

- Every tenant-scoped table has `tenant_id UUID NOT NULL`.
- Migrations must execute both `ALTER TABLE <table> ENABLE ROW LEVEL SECURITY` and `ALTER TABLE <table> FORCE ROW LEVEL SECURITY`.
- Standard tenant policy:

```sql
CREATE POLICY <table>_tenant_isolation ON <table>
  USING (tenant_id = current_setting('app.tenant_id', true)::uuid)
  WITH CHECK (tenant_id = current_setting('app.tenant_id', true)::uuid);
```

- Request/worker code enters tenant context by opening a transaction and issuing:

```sql
SET LOCAL app.tenant_id = '<tenant uuid>';
SET LOCAL app.request_id = '<request uuid>';
SET LOCAL app.actor_id = '<actor id or system id>';
```

- `SET LOCAL` must be used so context cannot leak across pooled connections.
- Transaction-pooling deployments must prove tenant context is set inside each transaction, not at session scope.
- CI must include a lint or query wrapper check that forbids direct tenant-table queries outside the approved tenant-context helper.
- A real Postgres integration test must prove a tenant table query without tenant context is denied.
- Interactive admin request pools cannot connect as a `BYPASSRLS` role. Platform-wide aggregate reads use views/functions that return only approved aggregate fields unless a purpose-bound tenant-detail case is opened and audited.

## Tenant Context Rules

| Surface | Tenant source | Forbidden source | Required behavior |
|---|---|---|---|
| Public unauthenticated route | None, unless route explicitly resolves a public tenant slug through a server-owned published-store table. | Client supplied tenant ID as authority. | Public tenant slug lookups reveal only published storefront metadata. |
| Customer route | JWT membership/subject plus object ownership; object tenant is reloaded server-side. | `X-Tenant-ID` alone. | Customer can access own data only; cross-tenant object ids return non-leaking 404. |
| Operator/owner route | JWT membership plus `X-Zapna-Tenant-ID` when the actor has active tenant membership. | Tenant ID inside request body as authority. | Header selects among memberships; object predicate still enforced. |
| Picker/rider route | JWT audience plus assignment/device binding; tenant reloaded from pick/delivery assignment. | Body/header tenant ID. | Staff can act only on assigned outlet/task/delivery unless a supervisor capability says otherwise. |
| Platform admin route | Platform identity plus explicit capability, case/legal basis where tenant detail is needed. | RLS bypass as an ordinary pool behavior. | Aggregate cross-tenant views are allowed; tenant detail requires audited scoped access. |
| Provider webhook | Verified raw body and server-owned provider account/order/message/shipment mapping. | Headers, query params, body tenant fields, bearer Authorization, or provider metadata not previously issued by Zapna. | Receipt is recorded before tenant processing; spoofed tenant fields are ignored and audited. |
| Worker/job | Source object reloaded from trusted table; one tenant per unit of work. | Queue payload tenant ID alone. | Worker calls tenant-context helper for one tenant and releases context before next unit. |

Ambiguous tenant context returns `403 tenant.context_ambiguous`. Missing required tenant context returns `400 tenant.required`. Missing capability for a route class returns `403 permission.denied`.

Cross-tenant hidden-object access uses one normative behavior: return `404 object.not_found` with the same title/detail used for genuinely absent objects, emit audit action `authorization.object_hidden.denied`, and never include the target tenant, target existence, or predicate diagnostics in the response. The audit row uses `decision = deny`, `target_type`, `target_id`, `request_id`, route `capability`, `safe_diff.authz_outcome = hidden_cross_tenant`, `safe_diff.route_operation_id`, and a hashed target-tenant hint if the target tenant was known. A lookup that proves no object exists inside the actor's authorized scope can return the same `404 object.not_found` without the hidden-object audit event unless the route's downstream spec requires audit for all misses.

## Route Contract Standard

### Namespaces

Allowed route roots:

- `/health` - process liveness only, no dependency checks.
- `/readiness` - internal readiness; returns dependency status and gates traffic.
- `/metrics` - internal metrics endpoint, not on the public API port.
- `/v1/openapi.json` - current OpenAPI contract.
- `/v1/version` - build SHA, API version, schema version, and server time.
- `/v1/public/*` - explicit public read-only resources.
- `/v1/auth/*` - auth/session routes owned by V2-026 where applicable.
- `/v1/customer/*` - customer-owned resources.
- `/v1/operator/*` - store operator and owner-in-operator-console resources.
- `/v1/admin/*` - platform/admin resources.
- `/v1/system/*` - service-to-service routes, never browser/mobile callable.
- `/v1/webhooks/{provider}/*` - provider webhooks.

Forbidden for new routes: unversioned business routes, `/v1/op/*`, `/v1/platform/*` for admin config, route names that include tenant slugs as authorization, and routes whose operation IDs are not stable.

### Standard Headers

| Header | Direction | Requirement |
|---|---|---|
| `Authorization` | Request | Required for every non-public route except provider webhook routes. Bearer token audience must match route metadata. Provider webhooks ignore bearer Authorization as tenant or actor authority and authenticate only through the provider signature class below. |
| `X-Request-ID` | Request/response | Optional request UUID supplied by trusted client; generated if absent; always returned. |
| `traceparent` | Request/response | Propagated when present; generated at ingress when absent. |
| `X-Zapna-Tenant-ID` | Request | Allowed only on operator/owner/admin routes where actor has multiple memberships. |
| `Idempotency-Key` | Request | Required for every mutation, job command, and side-effecting route. |
| `If-Match` | Request | Required for PATCH/PUT/DELETE on versioned resources unless the route declares append-only semantics. |
| `Retry-After` | Response | Required for 409 `idempotency.in_progress`, 429, and retryable 503 responses. |
| `RateLimit-Limit`, `RateLimit-Remaining`, `RateLimit-Reset` | Response | Required on rate-limited routes. |
| `ETag` | Response | Required on versioned single-resource GET and mutation responses. |

### Provider Webhook Authentication Class

Provider webhooks under `/v1/webhooks/{provider}/*` are signature-authenticated externally callable routes. They are exempt from bearer `Authorization` and must declare OpenAPI security as `ProviderSignatureAuth` only, with provider-specific signature headers, timestamp/tolerance rules, raw body hash input, and replay policy documented by the downstream provider spec.

Ingress behavior is deterministic:

1. Capture raw body bytes and request ID before JSON parsing.
2. Verify provider signature with the configured provider secret/account reference before reading business fields.
3. Missing, malformed, stale, or invalid signatures return `401 webhook.signature_invalid` and emit provider-security audit with no tenant context.
4. A valid signature with no server-owned tenant/object mapping persists `api_webhook_receipt.state = tenant_unresolved`, `error_code = webhook.tenant_unresolved`, returns `202 webhook.tenant_unresolved`, and is selected by the unresolved webhook alert query.
5. Bearer `Authorization` on a provider webhook request is ignored for authentication and must not override provider, tenant, actor, or object mapping. If a downstream provider contract requires stronger transport authentication such as mTLS, it is additive to `ProviderSignatureAuth` and must be declared in that downstream spec.

### Success Envelope

Single resource:

```json
{
  "data": { "id": "uuid", "version": 7 },
  "meta": {
    "request_id": "uuid",
    "served_at": "2026-06-13T00:00:00.000Z",
    "api_version": "v1"
  }
}
```

List resource:

```json
{
  "data": [],
  "page": {
    "limit": 25,
    "next_cursor": "opaque-or-null",
    "has_more": false,
    "sort": "-created_at,id"
  },
  "meta": {
    "request_id": "uuid",
    "served_at": "2026-06-13T00:00:00.000Z",
    "api_version": "v1",
    "filter_hash": "sha256"
  }
}
```

No route returns a bare array, bare string, or unwrapped provider response.

### OpenAPI Required Metadata

Every operation must define these `x-zapna-*` extensions:

| Extension | Required content |
|---|---|
| `x-zapna-tenant-source` | One of `none`, `jwt_membership`, `object_lookup`, `provider_mapping`, `platform_case`, `worker_source`. |
| `x-zapna-auth-class` | One of `none`, `bearer`, `internal_network`, `service_token`, `provider_signature`; provider webhook routes must use `provider_signature`. |
| `x-zapna-capability` | Exact capability string or `public.read`. |
| `x-zapna-object-auth` | Predicate name and referenced fields, for example `order.customer_id == auth.sub`. |
| `x-zapna-idempotency-scope` | Required for every mutation/webhook/job command; omitted only for safe reads. |
| `x-zapna-rate-limit` | Policy key. |
| `x-zapna-audit-event` | Audit event emitted on allow/deny/replay. |
| `x-zapna-pagination` | Required for list operations; includes cursor fields, default sort, max limit, allowed filters. |
| `x-zapna-error-codes` | Exhaustive stable error-code list for the operation. |

CI fails if an operation lacks required metadata.

## API Contract

This section is the Storefront API baseline that downstream feature specs extend.

### Base Endpoints

| Method | Path | Auth | Tenant context | Response | Notes |
|---|---|---|---|---|---|
| GET | `/health` | None | None | `{"status":"ok"}` | Process liveness only; no DB/Redis/provider checks. |
| GET | `/readiness` | Internal network | None | Dependency map with status | Returns 503 if Postgres, migration version, audit sink, Redis/rate-limit dependency, or required worker dependency is unready. |
| GET | `/metrics` | Internal network | None | Prometheus/OpenTelemetry text/export format | Not exposed on the public API port. |
| GET | `/v1/version` | None | None | Build SHA, schema version, API version, server time | Safe for client bootstrapping and support. |
| GET | `/v1/openapi.json` | Environment matrix below | None | OpenAPI 3.1 document | Must match committed/generated contract and contain no secrets or raw PII examples. |

`/v1/openapi.json` exposure matrix:

| Environment/listener | Access policy | Cache policy | Rate limit | Required proof |
|---|---|---|---|---|
| Local developer and CI localhost | Unauthenticated only on loopback/CI runtime | `Cache-Control: no-store` | Local process default | Contract generation test proves committed OpenAPI matches runtime output |
| Staging internal listener | Internal network plus `api.contract.read` service token or platform engineer bearer | `Cache-Control: no-store` | `openapi.contract.read.v1` | Access test proves unauthenticated public listener cannot fetch the document |
| Production internal listener | Internal network plus `api.contract.read` service token | `Cache-Control: no-store` | `openapi.contract.read.v1` | Smoke test proves only internal/token access succeeds |
| Staging/production public internet listener | Not served; return 404 `object.not_found` without OpenAPI body | `Cache-Control: no-store` | Public read abuse bucket | Negative test proves no schema bytes are returned |

### Required Route Record

Every downstream route must add a route record with:

- HTTP method and path under an allowed namespace.
- Stable `operationId`.
- Request schema, response schema, and example.
- Auth audience and token freshness requirement.
- Auth class from `x-zapna-auth-class`.
- Tenant source and object predicate.
- Capability string.
- Idempotency scope for mutations, webhooks, and commands.
- Rate-limit policy key.
- Audit event name.
- Error-code list.
- Pagination/filter/sort metadata for list endpoints.
- Generated-client tag and package export name.

Routes without this record are not eligible for engineering start.

## API and Event Contracts

Every API, webhook receipt, worker command, audit event, metric, dashboard, and alert added under this baseline must declare the following contract before implementation:

| Requirement | Required detail |
|---|---|
| Producer | Route handler, webhook ingress, worker, scheduler, CI job, or runtime middleware that creates the record/event/signal. |
| Consumer | Generated client, downstream worker, support query, SRE dashboard, alert rule, audit/compliance review, or downstream route owner. |
| Schema or payload | OpenAPI schema, table fields, event fields, metric name/labels, dashboard panel query, or alert expression. |
| Error behavior | Problem code, retryability, fail-open/fail-closed rule, idempotency/replay behavior, and support-visible state. |
| Ownership | Commerce Platform, Security, SRE, Client Platform, or downstream domain owner accountable for changes and incidents. |
| Privacy constraints | Allowed safe fields, redaction/masking, hashed labels, retention class, and raw PII/secret exclusion. |

Base events and signals owned by V2-004:

| Contract | Producer | Consumer | Schema/payload | Error behavior | Owner | Privacy constraints |
|---|---|---|---|---|---|---|
| `authorization.object_hidden.denied` audit | Object authorization middleware | Security/support incident review | `api_audit_log` row with `decision = deny`, `target_type`, `target_id`, `request_id`, capability, and safe hidden-object diff | Business response remains 404 `object.not_found`; audit write failure aborts security-sensitive flow | Security | Response reveals nothing; audit uses safe diffs and hashed target tenant hint |
| `api_webhook_receipt` unresolved row | Webhook ingress after signature verification | Webhook dispatcher, SRE alert, support query | `state = tenant_unresolved`, `error_code = webhook.tenant_unresolved`, `resolved_tenant_id = NULL`, provider refs | Return 202 problem envelope; no tenant context; alert after SLA | Commerce Platform and SRE | Raw body hash only unless downstream retention approves encrypted raw body |
| Rate-limit policy sync signal | Runtime readiness and `api.rate_limit_policy_sync` job | SRE dashboard, readiness gate | `policy_key`, `policy_version`, runtime version, sync outcome | Version mismatch fails readiness and blocks route registration | SRE | No tenant/customer identifiers in labels |
| Generated-client publication signal | CI release pipeline | Client Platform, release manager | OpenAPI commit SHA, package version, compile result, publication state | Drift or compile failure blocks publication and rollout | Client Platform | Examples and schemas contain no secrets or raw PII |

## Error Taxonomy

All errors use `application/problem+json` compatible JSON:

```json
{
  "type": "https://api.zapna.invalid/problems/permission.denied",
  "title": "Permission denied",
  "status": 403,
  "code": "permission.denied",
  "detail": "The actor cannot perform this action.",
  "request_id": "uuid",
  "retryable": false,
  "fields": [],
  "meta": {}
}
```

`detail` is safe for users and support. Sensitive diagnostic details go to logs/traces using `request_id`, not into the response.

| Code | HTTP | Retryable | Audit | Meaning |
|---|---:|---|---|---|
| `request.invalid_json` | 400 | false | no | Body is not parseable JSON. |
| `request.validation_failed` | 400 | false | no | Schema or field validation failed; `fields[]` required. |
| `request.precondition_required` | 428 | false | no | Versioned mutation missing `If-Match` or declared `expected_version`. |
| `auth.missing` | 401 | false | no | Required bearer token absent. |
| `auth.invalid_token` | 401 | false | yes | Token signature, audience, issuer, revocation, or claims invalid. |
| `auth.token_expired` | 401 | false | no | Token expired. |
| `auth.step_up_required` | 403 | false | yes | Fresh-factor step-up required by V2-026. |
| `tenant.required` | 400 | false | yes | Route requires tenant context and none was derivable. |
| `tenant.context_ambiguous` | 403 | false | yes | Multiple or conflicting tenant sources. |
| `tenant.scope_mismatch` | 404 | false | yes | Tenant or route scope mismatch where the route can safely classify the mismatch; hidden object detail must use `object.not_found`. |
| `permission.denied` | 403 | false | yes | Actor lacks route capability. |
| `object.not_found` | 404 | false | conditional | Object absent or intentionally hidden. Audit is required when produced by tenant/object authorization hiding; audit is optional for a pure miss inside the actor's authorized scope. |
| `object.version_conflict` | 409 | true | yes | Optimistic version mismatch. |
| `state.invalid_transition` | 409 | false | yes | Requested transition is not legal from current state. |
| `idempotency.key_missing` | 400 | false | yes | Required key absent. |
| `idempotency.in_progress` | 409 | true | yes | Same key/hash is currently executing. |
| `idempotency.key_reuse` | 409 | false | yes | Same key reused with different canonical request hash. |
| `rate.limit_exceeded` | 429 | true | yes | Bucket exceeded; `Retry-After` required. |
| `webhook.signature_invalid` | 401 | false | yes | Raw signature verification failed. |
| `webhook.tenant_unresolved` | 202 | true | yes | Verified event is persisted as `api_webhook_receipt.state = tenant_unresolved` because it cannot yet be mapped from server-owned references. |
| `provider.unavailable` | 503 | true | yes | Required provider unavailable and fail-closed applies. |
| `system.dependency_unready` | 503 | true | no | Readiness dependency unavailable. |
| `system.internal` | 500 | maybe | yes | Unexpected server error; response contains no internals. |

Downstream specs may add namespaced codes such as `payment.duplicate_event` or `inventory.reservation_expired`; they must preserve this envelope.

Hidden-object audit test matrix:

| Scenario | Response | Audit requirement |
|---|---|---|
| Object ID is in another tenant and route would leak existence by saying so | 404 `object.not_found`, generic not-found title/detail | Required `authorization.object_hidden.denied` with `decision = deny` and matching `request_id` |
| Object ID does not exist in the actor's authorized scope | 404 `object.not_found`, same title/detail | Optional unless downstream route requires miss auditing |
| Same-tenant actor lacks capability before object lookup | 403 `permission.denied` | Required permission-denial audit |
| Tenant selector conflicts before object lookup | 403 `tenant.context_ambiguous` | Required tenant-context audit |

## Idempotency Baseline

Required for:

- All `POST`, `PUT`, `PATCH`, and `DELETE` routes, including auth/session routes. Route-local race caches or token-family state may coordinate in-flight work only; duplicate HTTP response replay must use the shared `idempotency_record` for the same `(tenant_id, scope, key)` and server `request_hash`.
- Provider webhook processing after raw receipt; provider event id can serve as the key only after signature verification.
- Worker commands, job replays, outbox dispatches, and provider side effects.

Canonical request hash:

- HTTP method uppercased.
- Path with route parameters normalized to canonical IDs.
- Query params sorted by key and value, excluding transport-only fields.
- JSON body canonicalized with stable object-key ordering.
- Actor id, actor type, tenant id, route operation id, and `scope`.
- Excludes `X-Request-ID`, trace headers, volatile timestamps supplied only for transport, and authorization token bytes.

Runtime behavior:

1. Validate key shape before handler logic.
2. Insert `idempotency_record` with `state = in_progress` in the same transaction that creates the durable domain intent when the route has a domain intent.
3. On unique conflict with same hash and `completed`, return stored response with header `Idempotency-Replayed: true`.
4. On unique conflict with same hash and `in_progress`, return 409 `idempotency.in_progress` with `Retry-After: 1`.
5. On unique conflict with different hash, return 409 `idempotency.key_reuse` and audit.
6. On retryable downstream failure after no side effect, store a retryable problem response unless the downstream spec defines resumable intent semantics.
7. On side effect uncertainty, do not blindly re-execute. Reconcile by durable intent/provider ledger and return a retryable problem until outcome is known.
8. No route-specific cache, provider ledger, refresh-race cache, or domain table may bypass this record for duplicate HTTP response replay.

Idempotency keys must not include phone numbers, emails, addresses, bearer tokens, raw payment ids if safer opaque ids exist, or provider secrets.

## Pagination, Filtering, and Sorting

All list endpoints must declare:

- `limit`: default 25, max 100 unless a downstream spec sets lower.
- `cursor`: opaque base64url token containing version, route operation id, tenant id hash, filter hash, sort tuple, last row tuple, and issue time. The token is HMAC-signed by the server.
- `sort`: allowlisted fields only. Default sort must include immutable tiebreaker `id`.
- `filters`: allowlisted names, types, enum values, min/max, and index support.
- `include`: allowlisted expansions only; each expansion reruns object authorization.

Rules:

- Offset pagination is forbidden on tenant business tables that can grow beyond 1,000 rows.
- Arbitrary `order_by`, raw SQL snippets, and unindexed contains filters are forbidden.
- Cursor tenant mismatch, expired cursor, unknown sort key, or filter hash mismatch returns `400 request.validation_failed`.
- Deleted or newly unauthorized rows are skipped; the endpoint continues until it fills `limit` or returns `has_more = false`.
- List counts are omitted by default. If a route exposes counts, it must declare cost, staleness, and authorization behavior.

## Permissions Matrix

Every downstream spec must include a route/action matrix using this baseline shape:

| Column | Required content |
|---|---|
| Action | Endpoint, webhook, worker command, cron, replay, export, upload, or admin action. |
| Capability | Exact dotted capability string; no role-string-only checks. |
| Allowed actor | Actor type plus tenant/object relationship. |
| Denied actor | Same-tenant wrong relationship, cross-tenant actor, missing capability, expired token, spoofed object, and stale device/session where relevant. |
| Tenant source | One of the tenant source values from OpenAPI metadata. |
| Object predicate | Server-side predicate and lookup fields. |
| High-risk controls | Step-up, two-person approval, case/legal basis, confirmation, or reason capture where required by owning spec. |
| Idempotency/rate | Scope/key and rate-limit policy. |
| Audit | Event emitted on allow, deny, replay, and admin/support access. |
| Tests | Positive, same-tenant deny, cross-tenant deny, missing capability deny, stale auth deny, spoof deny, audit proof. |

## Object-Level Authorization Baseline

Every route must have both a capability and an object predicate.

| Actor | Baseline object predicate |
|---|---|
| Customer | Object is owned by `auth.sub`, is public to the selected published store, or is linked to the customer's order/cart/address/support ticket. |
| Operator | Actor has active tenant membership and capability; object tenant matches membership; outlet-scoped objects require assigned outlet or supervisor capability. |
| Picker | Actor is assigned to the pick task/outlet/device session; can mutate only allowed pick-line states. |
| Rider | Actor is assigned to the delivery; can mutate only delivery/proof states allowed by rider workflow. |
| Owner | Actor has tenant owner capability; can read tenant summaries and approved owner resources; cannot use platform admin paths. |
| Support | Actor has support capability and active case/ticket; can access only case-linked objects and safe PII views. |
| Platform admin | Actor has exact platform capability, network/session posture where applicable, case/legal basis for tenant detail, reason, audit, and step-up/two-person when required by downstream spec. |
| System worker | Worker identity matches job owner; tenant derived from source object; one tenant per transaction. |
| Provider | Verified provider event maps to a server-owned provider object; provider cannot choose tenant or object by arbitrary body fields. |

Authorization tests required for each route:

- Positive allowed actor.
- Same-tenant wrong relationship denied.
- Cross-tenant object id denied without existence leak.
- Missing capability denied.
- Expired/stale token denied.
- Spoofed tenant header/body ignored or denied.
- Audit row emitted for allow/deny where required.

## Request IDs and Correlation

- Ingress accepts `X-Request-ID` only if it is a UUID. Invalid values are replaced and recorded in logs.
- If absent, ingress generates a UUID before validation and returns it in `X-Request-ID`.
- `request_id` is present in logs, traces, audit rows, idempotency rows, webhook receipts, and problem responses.
- `traceparent` is propagated to downstream services and workers. New traces include `request_id` as an attribute.
- Provider webhooks receive a new request ID at receipt; downstream tenant processing can add child spans but keeps the receipt request ID linked.

## Rate Limits

Default buckets apply unless a route declares stricter limits:

| Route group | Bucket | Default |
|---|---|---:|
| Public read | IP + route | 60/minute, burst 20 |
| Auth/session public endpoints | IP + device hash + phone hash where applicable | Owned by V2-026; cannot exceed 10/minute without security approval |
| Customer read | actor + tenant + route | 600/minute, burst 100 |
| Customer mutation | actor + tenant + route | 60/minute, burst 20 |
| Operator/owner read | actor + tenant + route | 1,200/minute, burst 200 |
| Operator/owner mutation | actor + tenant + route | 120/minute, burst 30 |
| Admin read | actor + route | 300/minute, burst 50 |
| Admin mutation/high-risk | actor + route + target tenant | 20/minute, burst 5 |
| Provider webhook | provider account + route | 1,000/minute, burst 200; downstream specs can raise with SRE approval |
| System worker command | worker id + tenant + job | 600/minute, burst 100 |

Enforcement:

- Redis or equivalent can enforce token buckets atomically.
- Durable policy definitions live in committed config/table metadata and load into `api_rate_limit_policy` with a monotonic `policy_version`.
- OpenAPI route metadata references only `policy_key`; limits and bursts come from the durable policy source. A production route with an unknown key, stale runtime version, or compile-time-only default fails readiness.
- 429 responses include `Retry-After` and rate-limit headers.
- Rate-limit overages for authenticated, admin, provider, tenant, money, inventory, and privacy surfaces are audited.
- Rate-limit checks run before expensive provider calls and before existence checks that could leak user/account state.

## State Machines

### Idempotency Record

| State | Allowed transitions | Notes |
|---|---|---|
| `in_progress` | `completed`, `failed_retryable`, `failed_terminal` | Created before side effects. Concurrent duplicate returns 409. |
| `completed` | terminal | Same hash replays stored response. Different hash returns 409. |
| `failed_retryable` | `in_progress`, `failed_terminal`, `completed` | Only a resumable domain intent can resume; route handler cannot blindly repeat unknown side effects. |
| `failed_terminal` | terminal | Replays terminal problem response unless downstream correction flow creates a new logical key. |

### Webhook Receipt

| State | Allowed transitions | Notes |
|---|---|---|
| `received` | `verified`, `dead_lettered` | Raw body hash recorded before parsing business fields. |
| `verified` | `tenant_resolved`, `tenant_unresolved`, `dead_lettered` | Tenant mapping uses server-owned provider/account/object references. |
| `tenant_unresolved` | `tenant_resolved`, `dead_lettered` | Signature is valid, `resolved_tenant_id` is null, `error_code = webhook.tenant_unresolved`, and no tenant context has been entered. Rows older than route SLA are alertable and support-queryable. |
| `tenant_resolved` | `dispatched`, `duplicate`, `dead_lettered` | Tenant context starts only after this state. |
| `dispatched` | `processed`, `dead_lettered` | Downstream handler is idempotent by provider event id or raw hash. |
| `processed` | terminal | Duplicate webhooks return the prior safe response. |
| `duplicate` | terminal | No side effect. |
| `dead_lettered` | `dispatched` only through audited admin replay | Replay requires reason and exact capability. |

## Background Jobs and Async Work

Base job rules:

- Job payloads contain source object ids and idempotency key references, not trusted tenant authority.
- Worker loads source object or receipt row, derives tenant, opens tenant transaction, processes one unit, writes audit/log/trace, commits, and releases tenant context.
- A batch worker that loops tenants must process each tenant in a separate transaction and cannot hold cross-tenant tenant context.
- Replays require a new `X-Request-ID`, existing logical idempotency key, actor `system` or admin replay actor, reason, and audit row.

Required base jobs:

| Job | Trigger | Requirement |
|---|---|---|
| `api.idempotency_cleanup` | Scheduled | Purges only records past `expires_at` and outside downstream retention/reconciliation holds. Dry-run count required before production deletion. |
| `api.webhook_dead_letter_alert` | Scheduled | Emits alert when receipt rows stay `tenant_unresolved`, `dead_lettered`, or `tenant_resolved` beyond route SLA. The unresolved query is `state = 'tenant_unresolved' AND error_code = 'webhook.tenant_unresolved' AND resolved_tenant_id IS NULL AND received_at < now() - interval '15 minutes'` for money/support/provider routes unless a stricter downstream SLA is declared. |
| `api.audit_write_health` | Scheduled/readiness | Proves audit sink is writable in staging and production smoke without writing PII. |
| `api.rate_limit_policy_sync` | Deploy/config change | Verifies runtime counters use the committed policy version. |

## Security and Privacy

- Default route posture is deny. A route with no capability metadata fails CI and cannot be registered.
- No endpoint may trust tenant id, actor id, price, ownership, or permission from client body without reloading server state.
- Logs, problem responses, audit safe diffs, and generated client examples must not contain secrets or raw PII.
- Raw provider webhook bodies are stored only where the downstream provider spec explicitly requires it, encrypted and retention-classified. This base spec requires raw hash, not raw body retention.
- RLS, audit, auth, tenant context, idempotency, and permission checks are security invariants and cannot be disabled by ordinary feature flags.
- Break-glass access is not a route class. It is an audited incident process that uses purpose-bound functions and must be denied in normal generated clients.
- Public endpoints must state cache headers and public data classification. Public data cannot include tenant-private operational state.

## Failure Modes

| Failure | Expected behavior | Required test |
|---|---|---|
| Missing tenant context on tenant table | DB denies through RLS; API returns safe 500 only if this is a bug path. | Real Postgres integration test. |
| Cross-tenant object id | Route returns non-leaking 404 `object.not_found` with generic title/detail and emits `authorization.object_hidden.denied` audit. | Cross-tenant negative route test that asserts response sameness and audit proof. |
| Same idempotency key, same payload | Stored response replays with `Idempotency-Replayed: true`. | HTTP replay test. |
| Same idempotency key, different payload | 409 `idempotency.key_reuse`; no handler side effect. | Hash mismatch test. |
| Network drops after commit | Retry with same key returns committed result. | Timeout/retry E2E test. |
| Audit sink unavailable for high-risk mutation | Business transaction aborts and returns retryable 503 or 500. | Audit failure injection test. |
| Redis rate limiter unavailable | Auth/money/admin/provider mutations fail closed; low-risk reads may use emergency local limit if declared. | Rate-limit dependency outage test. |
| Webhook has valid signature but spoofed tenant field | Tenant mapping ignores spoofed field; event maps by server-owned provider object, persists `tenant_unresolved`, or DLQs. | Webhook spoof and unresolved-state tests. |
| Cursor references unauthorized/deleted row | Row skipped or 404 for single-resource fetch; no data leak. | Pagination auth-change test. |
| Generated client drifts from OpenAPI | CI fails before merge. | Contract drift test. |

## Edge Cases

- Actor has memberships in multiple tenants and omits tenant header on operator route.
- Tenant is suspended between page 1 and page 2 of a list.
- Idempotency key expires but downstream reconciliation is still open.
- Provider sends duplicate webhook with different raw body under same event id.
- Admin aggregate route tries to include tenant detail without a case id.
- List sort field becomes null for some rows.
- Client retries mutation after receiving a 500 whose side effect status is unknown.
- Worker receives a job for an object deleted or moved out of scope before processing.
- Clock skew affects cursor issue time, token expiry, rate-limit reset, and audit timestamps.

## UI/UX Requirements

This spec owns no screens. Consuming UI and Expo specs must:

- Use generated TypeScript clients and typed errors.
- Display request IDs in supportable error states for authenticated users.
- Handle 401, 403, 404 non-leak, 409 conflict, 409 idempotency in progress, 422/400 validation, 429 rate limit, and 503 retryable dependency errors.
- Avoid direct route strings or handwritten response types outside generated-client wrappers.

## Observability

### Logs

Every request log line includes: `timestamp`, `level`, `service`, `environment`, `request_id`, `trace_id`, `method`, `route_pattern`, `operation_id`, `tenant_id_hash`, `actor_type`, `actor_id_hash`, `status`, `error_code`, `latency_ms`, `idempotency_scope`, `idempotency_key_hash`, `rate_limit_policy`, and `audit_event`.

### Metrics

Required low-cardinality metrics:

- `storefront_api_http_requests_total{route,method,status_class,error_code,audience}`
- `storefront_api_http_request_duration_seconds_bucket{route,method,audience}`
- `storefront_api_idempotency_replays_total{scope,outcome}`
- `storefront_api_idempotency_conflicts_total{scope,reason}`
- `storefront_api_rls_denials_total{table,operation}`
- `storefront_api_authz_denials_total{route,capability,reason}`
- `storefront_api_rate_limited_total{route,policy}`
- `storefront_api_webhook_receipts_total{provider,state}`
- `storefront_api_webhook_tenant_resolution_seconds_bucket{provider}`
- `storefront_api_audit_write_failures_total{event_class}`
- `storefront_api_generated_client_contract_drift_total{client}`
- `storefront_api_rate_limit_policy_sync_total{policy_version,outcome}`
- `storefront_api_openapi_access_total{environment,listener,outcome}`

Tenant labels use hashed or capped tenant buckets. Raw tenant names, phone numbers, or order ids are not metric labels.

### Analytics and Dashboard Contract

V2-004 analytics are operational analytics only, not merchant/customer product analytics. Each metric and dashboard panel must declare:

| Signal | Producer | Consumer | Schema/payload | Error behavior | Owner | Privacy constraints |
|---|---|---|---|---|---|---|
| API health dashboard | HTTP middleware metrics | SRE and Commerce Platform | Request counts, status class, p95/p99 latency, top stable error codes | Missing panel blocks production gate | SRE | Route and audience labels only; no raw tenant/customer/object IDs |
| Tenant isolation dashboard | RLS/authz/audit middleware | Security and SRE | RLS denials, object hidden denials, tenant context mismatches | Sudden drop to zero for required signals is alertable as instrumentation failure | Security | Tenant labels hashed or capped; target tenant only hashed in audit safe diff |
| Webhook dashboard | Webhook ingress and dispatcher | SRE, support, provider owner | Receipt rate, signature failures, `tenant_unresolved`, `dead_lettered`, resolution latency | Missing unresolved query blocks production gate | SRE | Provider/account refs are safe opaque refs; no raw body, customer phone, or payment secret labels |
| Rate-limit dashboard | Runtime limiter and policy sync job | SRE | Overages, dependency health, `policy_version` sync outcome | Unknown policy key or stale runtime version fails readiness | SRE | Route/policy labels only; actor/tenant labels are hashed where needed |
| Generated-client dashboard | CI contract job | Client Platform | OpenAPI commit SHA, package version, compile/publish state | Drift or compile failure blocks publication | Client Platform | Schema examples follow OpenAPI no-PII rule |

### Traces

Required spans: `api.ingress`, `api.schema_validate`, `api.authn`, `api.tenant_context`, `api.authz`, `api.idempotency`, `db.transaction`, `db.rls_query`, `api.audit_write`, `api.response`, `webhook.receipt`, `webhook.tenant_map`, `worker.unit`.

### Dashboards

Dashboards required before production:

- API health: request rate, p95/p99 latency, status classes, top error codes.
- Tenant isolation: RLS denials, tenant scope mismatches, object auth denials.
- Idempotency: replay rate, in-progress conflicts, key reuse conflicts, long-running in-progress rows.
- Webhooks: receipt rate, signature failures, unresolved tenant mappings, DLQ count.
- Audit: audit write latency/failures and high-risk event volume.
- Rate limits: per route policy overages and dependency health.
- Generated-client contract: OpenAPI drift and client generation status.

### Alerts

- P0: `storefront_api_audit_write_failures_total > 0` for high-risk event classes over 5 minutes.
- P0: RLS disabled/force disabled check fails for any tenant-scoped table.
- P0: production OpenAPI drift or generated-client compile failure on release branch.
- P1: `5xx` rate > 1% for 5 minutes on any P0 route group.
- P1: webhook `state = tenant_unresolved AND error_code = webhook.tenant_unresolved AND resolved_tenant_id IS NULL` or `dead_lettered` rows older than 15 minutes for money/support/provider routes.
- P1: idempotency `in_progress` rows older than route SLA.
- P2: rate-limit dependency degraded for low-risk read traffic.

Every alert has an owner, runbook, rollback/disable decision, and evidence-retention note in the operational runbook owned by V2-001/V2-023.

Alert runbook requirements:

- Required artifact path: `ops/runbooks/storefront-api-base.md` or the V2-001/V2-023 approved replacement path recorded in the release manifest.
- Required fields per alert: owner team, paging severity, dashboard link, exact query/expression, first five triage checks, rollback/disable decision tree, preserved evidence tables, customer/support communication owner, and post-incident audit-retention note.
- Staging validation gate: each required alert has an exported rule definition and a drill record proving the query can fire against fixture data without raw PII.

## Monitoring, Support, and Admin Visibility

- Support can search by `request_id`, safe external reference, provider name plus provider event id, and generated-client version. Support cannot search by raw bearer token, raw webhook body, OTP, or unmasked payment identifier.
- Support unresolved webhook view reads `api_webhook_receipt` rows where `state = tenant_unresolved` with provider, provider event id, raw body hash, received age, `error_code`, and safe mapping reason. It does not expose raw body or unverified tenant fields.
- Admin/security investigation view for hidden-object denials reads `api_audit_log` by `request_id` and `action = authorization.object_hidden.denied`; it shows actor, route operation id, target type/id, and hashed target tenant hint only to users with the required case-scoped capability.
- SRE readiness view shows rate-limit `policy_version` expected versus runtime, route-registration state, generated-client publication state, and OpenAPI exposure listener status.
- Every support/admin view must use the same object/case/capability rules as route handlers and emit audit for tenant-detail or security-sensitive reads.

## Testing Plan

Unit tests:

- Problem envelope builder and every base error code.
- Canonical request hashing for reordered JSON, sorted query params, int64 string fields, and excluded volatile headers.
- Cursor encode/decode, HMAC validation, filter hash mismatch, and stable sort tuple handling.
- Capability + object predicate combinators.
- Rate-limit policy selection.

Integration tests:

- Real Postgres RLS denies tenant table access without tenant context.
- Tenant A cannot read/update Tenant B rows even if application predicate is accidentally permissive.
- `SET LOCAL` tenant context does not leak between pooled transactions.
- Idempotency insert/replay/mismatch/in-progress behavior against the real database.
- Audit insert participates in high-risk mutation transaction.
- Webhook receipt verifies raw signature before parsing and maps tenant from server-owned provider objects.
- Cross-tenant hidden-object access returns 404 `object.not_found` with the same safe response shape as a pure miss and emits `authorization.object_hidden.denied` audit with matching `request_id`.
- Valid provider webhook signature with no server-owned mapping persists `state = tenant_unresolved`, `error_code = webhook.tenant_unresolved`, `resolved_tenant_id = NULL`, returns 202, and is selected by the unresolved alert query.

Contract tests:

- Every route has required OpenAPI metadata extensions.
- Every route lists standard errors and returns the problem envelope.
- Generated TypeScript UI client package compiles and typechecks without hand edits.
- No web, Expo, Next.js dashboard, owner, operator, admin, onboarding, or customer-web package imports hardcoded Storefront API URLs except the generated client base configuration.
- `/v1/openapi.json` follows the environment exposure matrix: local/CI loopback can fetch, staging/production internal token access can fetch, and staging/production public internet listener returns 404 without schema bytes.
- Provider webhook OpenAPI security uses `ProviderSignatureAuth` and `x-zapna-auth-class = provider_signature`, with no bearer requirement.
- Every production route's `x-zapna-rate-limit` key exists in committed policy seed/config, durable `api_rate_limit_policy`, and runtime limiter version.

Permission tests:

- Positive, same-tenant denied, cross-tenant denied, missing capability denied, expired token denied, spoofed tenant denied, and audit emitted for every route added by downstream specs.
- Cross-tenant hidden-object denial specifically asserts 404 `object.not_found`, generic not-found detail, no target tenant in response, and required hidden-object audit.

Concurrency tests:

- Duplicate mutation storm with same key returns exactly one side effect and replay/in-progress responses.
- Same idempotency key with different payload never reaches handler logic.
- Two actors updating same versioned resource produce one success and one `object.version_conflict`.
- Worker replay after crash resumes by intent/ledger and does not duplicate provider side effects.

Operational tests:

- `/health` returns 200 without DB/Redis.
- `/readiness` fails when Postgres, Redis/rate limiter, migration version, or audit sink is unavailable.
- `/metrics` is reachable only on internal network/port.
- Alert queries and dashboards have staging screenshots or exported definitions.
- Webhook unresolved alert fixture creates an aged `tenant_unresolved` row and proves the alert query selects it while excluding resolved or pure duplicate rows.
- Rollback drill disables affected operation IDs through route-registration control, holds generated-client publication, preserves `api_audit_log`, `idempotency_record`, and `api_webhook_receipt`, and validates recovery criteria in staging.

## Acceptance Criteria

- [ ] All tenant-scoped base tables have RLS enabled and forced, with real DB tests proving isolation.
- [ ] No request/admin handler uses a `BYPASSRLS` connection role.
- [ ] `services/core` Go backend artifacts compile in CI.
- [ ] Go/Huma v2 emitted OpenAPI 3.1 includes required metadata for every route and passes lint.
- [ ] Generated TypeScript UI clients compile in CI for web, Expo, Next.js dashboard, owner, operator, admin, onboarding, and customer-web surfaces; those UI surfaces use the generated package instead of hand-written API calls.
- [ ] Every mutation/webhook/job command has an idempotency scope and tests for replay, in-progress, and hash mismatch.
- [ ] Every route has a declared capability, tenant source, object predicate, rate-limit policy, audit event, and stable error codes.
- [ ] Problem envelope is used for all non-2xx responses.
- [ ] List endpoints use cursor pagination with signed opaque cursors, allowlisted filters, and deterministic sort.
- [ ] Request IDs propagate through response headers, logs, traces, audit rows, idempotency rows, and webhook receipts.
- [ ] Required dashboards and alerts exist in staging before production enablement.
- [ ] `/v1/openapi.json` satisfies the environment exposure matrix, cache policy, rate-limit policy, and public-listener negative test.
- [ ] Cross-tenant hidden-object access returns 404 `object.not_found` with no existence leak and emits `authorization.object_hidden.denied` audit.
- [ ] Provider webhook routes are bearer-exempt, use `ProviderSignatureAuth`, reject missing/invalid signatures, and accept valid signatures without bearer Authorization.
- [ ] Verified but unmapped webhooks persist `tenant_unresolved` state with `webhook.tenant_unresolved`, are support-queryable, and trigger the unresolved alert query after SLA.
- [ ] Every production rate-limit policy key is present and version-matched across OpenAPI metadata, committed policy seed/config, durable rows, runtime limiter, and dashboard labels.
- [ ] Alert runbook artifact has owner, query, dashboard, rollback decision, preserved evidence, and staging drill proof for each required alert.
- [ ] Rollback/disable procedure is tested without deleting audit, idempotency, or webhook receipt evidence, including route-registration and generated-client publication controls.

## Rollout Plan

1. Implement migrations for base tables and RLS policies in an expand-only release.
2. Add route contract linting and OpenAPI metadata checks in CI before adding downstream routes.
3. Deploy the `services/core` Go base runtime with `/health`, `/readiness`, internal `/metrics`, `/v1/version`, and `/v1/openapi.json` according to the exposure matrix.
4. Enable tenant-context helper and RLS tests in CI; block merge on direct tenant-table query violations.
5. Enable idempotency, request ID, problem envelope, rate-limit, provider-signature, and audit middleware in staging.
6. Load `api_rate_limit_policy` from committed seed/config and prove runtime `policy_version` matches OpenAPI route metadata.
7. Generate the TypeScript UI client from Go-emitted OpenAPI and convert pilot UI clients to the generated package before feature routes are implemented.
8. Run staging smoke: health, readiness failure injection, RLS denial, one safe read, one idempotent mutation fixture, one hidden-object denial with audit, one provider-signature webhook fixture, one `tenant_unresolved` webhook fixture, one rate-limit 429, one generated-client call, one OpenAPI exposure-matrix check, and one dashboard/alert check.
9. Complete rollback drill against staging using the controls below before production rollout.
10. Production rollout starts with no business routes enabled beyond base endpoints. Downstream specs add routes only after passing this contract.
11. Rollback disables new route registration and generated-client publication for the failed release while preserving base tables, audit rows, idempotency rows, and webhook receipts for investigation.

## Rollback and Runbook Controls

V2-004 owns these rollback controls for the API base scaffold:

| Control | Owner | Executor | Rollback action | Required evidence | Recovery criteria |
|---|---|---|---|---|---|
| `api.route_registration.enabled_operation_ids` release-manifest allowlist | Commerce Platform | SRE on-call with Commerce approval | Remove failed downstream operation IDs or set the manifest to base-only, redeploy runtime, and verify routes return the previous stable behavior | Release id, prior/new allowlist, affected operation IDs, smoke result, audit that evidence tables were not dropped | Health/readiness pass, failed route no longer registered, unaffected base endpoints pass |
| `api.generated_client.publication_state` CI/release gate | Client Platform | Client Platform release owner | Set failed package version to `held`, stop publication, and pin clients to last passing generated package | OpenAPI commit SHA, package version, CI job link/export, prior/new publication state | Generated package compiles, clients resolve last passing version, no handwritten route fallback is introduced |
| `api.openapi.exposure_policy` listener config | SRE | SRE on-call | Revert public/internal listener exposure to last passing matrix and clear any public cache | Listener config diff, public negative test, internal positive test, cache purge record if applicable | Public listener returns no schema bytes; internal token access works |
| `api.rate_limit_policy_version` runtime sync | SRE | SRE on-call | Revert to last passing policy seed/config version or disable affected route registration until versions match | Expected/runtime policy versions, readiness output, affected policy keys | Readiness passes with matching version; no unknown production policy key remains |
| `api.webhook_dispatch_enabled.{provider}` dispatcher gate | Commerce Platform and SRE | SRE on-call with provider owner | Stop dispatch for affected provider while continuing signed receipt persistence | Provider, gate state, receipt counts, unresolved/DLQ query output | Receipts continue to persist; no new unsafe tenant processing; replay plan exists |

Rollback constraints:

- Rollback must never delete or truncate `api_audit_log`, `idempotency_record`, `api_webhook_receipt`, or rate-limit policy audit evidence.
- SRE is the incident executor for runtime controls; Client Platform executes generated-client publication holds; Security approves rollback plans for auth, audit, RLS, or hidden-object-denial failures.
- Each rollback captures a support note with release id, request IDs from smoke tests, preserved evidence tables, customer/support communication owner, and planned forward-fix owner.
- Staging rollback drill must prove route-registration disablement, generated-client publication hold, OpenAPI exposure rollback, policy-version mismatch handling, evidence preservation, and recovery criteria before production enablement.

## Implementation Notes

- Prefer a single ingress middleware order: request id -> raw body capture for webhooks -> provider signature verification for webhook routes -> schema validation -> authn for bearer/internal routes -> tenant resolution -> rate limit -> idempotency -> object authorization -> handler -> audit/response finalization.
- Keep raw webhook body available only to signature verification and receipt hash code. Do not parse provider JSON before signature verification.
- Use route operation id as a stable join key across Go/Huma v2 route definitions, OpenAPI, logs, metrics, audit, and generated-client functions.
- Treat int64 and decimal precision as strings in JSON schemas. Generated TypeScript types must reflect that.
- Downstream specs can add route-specific stricter limits, longer idempotency retention, additional audit fields, and stronger auth requirements.

## Open Questions

No V2-004-specific `BLOCKED DECISION` remains after this repair. Production enablement is still gated by the acceptance criteria, rollout/runbook evidence, and downstream foundation dependencies named in this spec.

Old evidence questions are resolved as follows:

- Initial business/pricing `platform_config` seeds are not owned by this base spec; feature specs own their business config.
- Redis multi-key atomicity is required only where a route uses multi-key scripts; such keys must use a shared hash tag in the route's implementation notes.
- JWT key storage and fresh-factor challenges are owned by V2-026; V2-004 requires auth metadata and problem/audit behavior only.
- Timing delays and phone-risk behavior are owned by V2-026.

## Definition of Done

V2-004 is complete when an implementation can add a new Storefront API route only by satisfying the contract in this file, and CI/staging proof exists for Go backend compilation, Go/Huma v2 OpenAPI metadata, generated TypeScript UI client output, RLS, tenant context, idempotency, error envelope, rate limits, object authorization, audit, observability, and rollback preservation.
