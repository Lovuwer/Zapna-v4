# V2-004 Core Route Runtime Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Align `services/core` with the V2-004 Storefront API route contract, base endpoints, request correlation, and problem/success envelopes.
**Architecture:** Go route registration owns the Huma operation metadata and refuses routes that do not satisfy the V2-004 route record. HTTP middleware establishes request IDs and trace context before validation, then base endpoints expose only the contract-approved runtime surface.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, Prometheus/OpenTelemetry hooks, Redocly/OpenAPI downstream gates.

---

## Source Inputs

- Primary spec: `specs/V2-004-storefront-api-base-scaffold.md`
- Required spec sections: Functional Requirements, Route Contract Standard, API Contract, API and Event Contracts, Error Taxonomy, Request IDs and Correlation, Implementation Notes
- Current scaffold files: `services/core/internal/api/openapi.go`, `services/core/internal/api/health.go`, `services/core/internal/httpserver/server.go`, `services/core/cmd/core/main.go`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [ ] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [ ] If this slice needs database-backed readiness checks before plan 01 is merged, keep those checks behind explicit dependency interfaces and mark database proof as owned by plan 01.
- [ ] Hand this slice to the independent production-readiness review in `V2-004-07-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/main_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `services/core/internal/api/health.go`
- Create: `services/core/internal/api/problem.go`
- Create: `services/core/internal/api/envelope.go`
- Create: `services/core/internal/api/request_id.go`
- Create: `services/core/internal/api/route_record.go`
- Create: `services/core/internal/api/version.go`
- Create: `services/core/internal/api/openapi_exposure.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`
- Modify: `services/core/internal/buildinfo/buildinfo.go`

## Tasks

- [ ] Realign base endpoint paths.
  - Replace the V2-001 `/healthz` and `/readyz` route surface with V2-004 paths `/health` and `/readiness`.
  - Keep `/health` process-only and independent of Postgres, Redis, providers, migrations, audit sink, and workers.
  - Make `/readiness` return 503 when Postgres, migration version, audit sink, Redis/rate-limit dependency, or required worker dependency is unready.
  - Add tests proving `/healthz` and `/readyz` are not the canonical V2-004 paths.

- [ ] Add V2-004 base endpoints.
  - Add internal-only `GET /metrics` with Prometheus/OpenTelemetry output and no public listener exposure.
  - Add `GET /v1/version` returning build SHA, API version, schema version, and server time in the success envelope.
  - Add runtime-served `GET /v1/openapi.json` with `Cache-Control: no-store`.
  - Implement the exposure matrix: local/CI loopback can fetch unauthenticated, staging/production internal listener requires internal network plus contract-read capability or service token, and staging/production public listener returns 404 `object.not_found` without schema bytes.

- [ ] Replace the baseline error shape with the V2-004 problem envelope.
  - Use `application/problem+json`.
  - Include `type`, `title`, `status`, `code`, `detail`, `request_id`, `retryable`, `fields`, and `meta`.
  - Keep `detail` user/support safe and put diagnostics only in logs/traces.
  - Add unit tests for every base error code in the V2-004 taxonomy.

- [ ] Add success envelope helpers.
  - Single-resource responses wrap data under `data` and include `meta.request_id`, `meta.served_at`, and `meta.api_version`.
  - List responses wrap data under `data`, pagination under `page`, and include `meta.filter_hash`.
  - Add tests proving no base endpoint returns a bare array, bare string, or unwrapped provider response.

- [ ] Add request ID and trace propagation.
  - Accept `X-Request-ID` only when it is a UUID.
  - Generate a UUID before validation when the header is absent or invalid.
  - Always return `X-Request-ID` on responses.
  - Propagate `traceparent` when present and generate a trace when absent.
  - Link request id to problem responses and route log context.

- [ ] Add the required route record helper.
  - Require method, allowed path namespace, stable `operationId`, request schema, response schema, example, auth audience, auth class, tenant source, object predicate, capability, idempotency scope for mutations/webhooks/commands, rate-limit policy key, audit event, error-code list, pagination metadata for list endpoints, generated-client tag, and package export name.
  - Fail route registration when required metadata is missing.
  - Reject forbidden roots including unversioned business routes, `/v1/op/*`, `/v1/platform/*`, tenant slug authorization routes, and unstable operation IDs.
  - Ensure provider webhook routes declare `ProviderSignatureAuth` and `x-zapna-auth-class = provider_signature`.

- [ ] Encode the V2-004 ingress middleware order.
  - Order middleware as request id, raw body capture for webhooks, provider signature verification for webhook routes, schema validation, authn for bearer/internal routes, tenant resolution, rate limit, idempotency, object authorization, handler, and audit/response finalization.
  - Add tests that assert request id runs before schema validation and raw body capture runs before webhook JSON parsing.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/api ./internal/httpserver ./cmd/core -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
Push-Location services/core; go run ./cmd/core --emit-openapi ../../packages/api-contracts/openapi/core.v1.json; Pop-Location
corepack pnpm api:lint --report json
corepack pnpm api:check-drift --report json
```

Expected output:

- Go unit tests pass for base endpoint paths, problem envelope, success envelope, request id behavior, route record validation, and OpenAPI exposure decisions.
- `go run ./cmd/core --emit-openapi` emits deterministic OpenAPI 3.1 from route definitions.
- API lint and drift checks pass after plan 03 extends the lint rules.

## Acceptance Criteria

- [ ] `services/core` compiles and serves only V2-004 base endpoint names for liveness/readiness.
- [ ] `/health`, `/readiness`, internal `/metrics`, `/v1/version`, and `/v1/openapi.json` match the spec.
- [ ] All non-2xx responses use the V2-004 problem envelope.
- [ ] Request IDs propagate to response headers and problem responses.
- [ ] Route registration refuses missing metadata.
- [ ] OpenAPI output is generated from Go/Huma v2 route definitions and remains deterministic.
- [ ] Production rollout starts with no business routes enabled beyond base endpoints.

