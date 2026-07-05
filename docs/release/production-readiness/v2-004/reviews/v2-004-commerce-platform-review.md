BLOCK_NOT_PRODUCTION_READY

# V2-004 Commerce Platform Production Readiness Re-Review

Reviewer: independent commerce platform reviewer
Review date: 2026-06-28
Scope: re-review after fixes for idempotency completion failure semantics and rate-limit 429 problem envelopes, with a sanity check of route records/base-only rollout, durable Postgres idempotency and webhook receipt stores, pagination/rate-limit helpers, provider webhook states, worker tenant isolation, and absence of downstream product-domain routes.

## Verdict

BLOCK_NOT_PRODUCTION_READY

Current Evidence Blocker: Trusted V2-004 staging smoke and rollback drill proof is absent. Fixture/self-attested V2-004 evidence is not production-ready evidence.

- [P0] Trusted V2-004 staging smoke and rollback drill proof is absent; fixture/self-attested evidence cannot prove production readiness.

## Findings

No P1 commerce platform findings remain for the declared V2-004 base scaffold scope.

The prior idempotency completion blocker is resolved for the reviewed middleware path. `services/core/internal/idempotency/middleware.go:93` buffers the downstream response, `services/core/internal/idempotency/middleware.go:95` requires `Store.Complete` to succeed, `services/core/internal/idempotency/middleware.go:96` returns the standard internal problem on completion failure, and `services/core/internal/idempotency/middleware.go:99` flushes success only after durable completion is confirmed. `services/core/internal/idempotency/idempotency_test.go:191` covers the failure mode and asserts the success body is not exposed when durable completion fails.

The prior rate-limit runtime contract blocker is resolved for the reviewed middleware path. `services/core/internal/ratelimit/middleware.go:56` resolves or generates a request ID, `services/core/internal/ratelimit/middleware.go:59` creates the shared `api.Problem`, and `services/core/internal/ratelimit/middleware.go:60` emits `application/problem+json` before encoding the standard envelope. `services/core/internal/ratelimit/ratelimit_test.go:43` unmarshals the 429 response as `api.Problem` and checks `rate.limit_exceeded`, request ID, and status 429.

## Scope Evidence

- Route records/base-only rollout: committed OpenAPI paths are only `/health`, `/metrics`, `/readiness`, `/v1/openapi.json`, and `/v1/version`; runtime registrations in `services/core/internal/httpserver/server.go:42`, `services/core/internal/httpserver/server.go:51`, `services/core/internal/httpserver/server.go:69`, `services/core/internal/httpserver/server.go:79`, and `services/core/internal/httpserver/server.go:89` match that base surface.
- Route metadata gate: `services/core/internal/api/route_record.go:68` requires V2-004 metadata, `services/core/internal/api/route_record.go:83` requires idempotency scope for mutating routes, and `services/core/internal/api/route_record.go:86` requires provider signature auth for provider webhook routes.
- Durable idempotency: `services/core/internal/idempotency/postgres_store.go:32` and `services/core/internal/idempotency/postgres_store.go:99` wrap `idempotency_record` access in `db.WithTenant`; the migration defines `(tenant_id, scope, key)` primary key plus forced RLS at `services/core/migrations/202606280001_v2_004_base_tables.sql:20` and `services/core/migrations/202606280001_v2_004_base_tables.sql:30`.
- Durable webhook receipts: `services/core/internal/webhooks/receipt_store_postgres.go:32` inserts into `api_webhook_receipt`, `services/core/internal/webhooks/receipt_store_postgres.go:73` enforces state transitions, and the migration constrains receipt states at `services/core/migrations/202606280001_v2_004_base_tables.sql:55`.
- Provider webhook states: `services/core/internal/webhooks/receipt_store.go:22` defines received, verified, tenant unresolved/resolved, dispatched, processed, duplicate, and dead-lettered states; `services/core/internal/webhooks/ingress.go:130` verifies signatures before extracting JSON, and `services/core/internal/webhooks/ingress.go:177` persists verified resolved or unresolved receipts.
- Worker tenant isolation: `services/core/internal/jobs/worker_context.go:89` resolves the source before processing, `services/core/internal/jobs/worker_context.go:96` rejects spoofed tenant claims, and `services/core/internal/jobs/worker_context.go:143` runs work through `db.WithTenant`.
- Pagination/rate-limit helpers: `services/core/internal/pagination/cursor.go:47` binds cursor decode to operation, tenant hash, and filter hash; `services/core/internal/pagination/cursor.go:85` enforces allowed indexed sorts and immutable ID tie-breaker; `services/core/internal/ratelimit/policy.go` and `services/core/config/api_rate_limit_policy.v1.json` provide committed policy metadata exercised by the API gate.
- No downstream product-domain routes: source and OpenAPI searches found product-domain strings only in tests and release-review text, not in registered runtime route handlers or committed OpenAPI paths.

## Verification Run

| Command | Exit code | Summary |
| --- | ---: | --- |
| `git status --short` | 0 | Worktree was already dirty with V2-004 implementation and release artifacts before this review; I did not modify implementation code. |
| `Push-Location services/core; go test ./internal/idempotency ./internal/ratelimit ./internal/webhooks ./internal/jobs ./internal/api -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code` | 0 | Focused unit tests passed for idempotency, rate-limit, webhook, worker, and API helper packages. |
| `$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:55443/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/db ./internal/idempotency ./internal/webhooks ./internal/jobs -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code` | 0 | Live Postgres-backed RLS, idempotency, webhook receipt, and jobs tests passed against the disposable DSN. |
| `corepack pnpm api:lint --report json` | 0 | API lint passed 94 checks, 0 failed, 0 warnings; route metadata, committed rate-limit keys, and problem-envelope references passed. |
| `corepack pnpm db:migration:check --report json` | 0 | DB migration gate passed 9 checks, 0 failed, 0 warnings; tenant/RLS, controlled webhook receipt fields, rate policy fields, and BYPASSRLS guard passed. |
| `node -e "const fs=require('fs'); const p=JSON.parse(fs.readFileSync('packages/api-contracts/openapi/core.v1.json','utf8')); const paths=Object.keys(p.paths).sort(); const allowed=['/health','/metrics','/readiness','/v1/openapi.json','/v1/version']; console.log(paths.join('\n')); const bad=paths.filter(x=>!allowed.includes(x)); if (bad.length) { console.error('unexpected paths: '+bad.join(',')); process.exit(1); }"` | 0 | Printed only `/health`, `/metrics`, `/readiness`, `/v1/openapi.json`, and `/v1/version`. |
| `rg -n "router\.(Get|Post|Put|Patch|Delete)|huma\.Register|RegisterRoute|/v1/(catalog|cart|checkout|inventory|reservation|fulfillment|notifications|orders|products|payments)" services/core packages/api-contracts/openapi/core.v1.json -S` | 0 | Found only base runtime route registrations plus route-record helper/test references; no downstream product-domain runtime route registration or OpenAPI path. |
| `rg -n "catalog|cart|checkout|inventory|reservation|fulfillment|notification|orders|products|payments|Frappe|ERPNext|POSNext" services/core packages/api-contracts/openapi/core.v1.json docs/release/production-readiness/v2-004/reviewer-packet.md -S` | 0 | Product-domain terms appeared in tests and reviewer-packet text, not in production route registration or committed OpenAPI paths. |

## Residual Risk

This review is scoped to the V2-004 commerce platform base scaffold and focused fix verification. It does not approve any future catalog, cart, checkout, payment, fulfillment, notification, reservation, or other product-domain behavior.
