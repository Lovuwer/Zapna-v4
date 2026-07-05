BLOCK_NOT_PRODUCTION_READY

# V2-004 SRE/Release Production Readiness Review

Reviewer: independent SRE/release reviewer

Scope reviewed: production `cmd/core` runtime wiring for environment, listener, readiness, HTTP timeouts, graceful shutdown, public/internal route exposure, fail-closed readiness dependency status, internal-only `/metrics`, `/v1/openapi.json` exposure matrix, dashboards, alerts, runbook, smoke evidence, release dry-run evidence, rollback controls, and evidence preservation.

Verdict: BLOCK_NOT_PRODUCTION_READY

Current Evidence Blocker: Trusted V2-004 staging smoke and rollback drill proof is absent. Fixture/self-attested V2-004 evidence is not production-ready evidence.

- [P0] Trusted V2-004 staging smoke and rollback drill proof is absent; fixture/self-attested evidence cannot prove production readiness.

## Prior SRE Findings Re-Reviewed

- Production entrypoint wiring now uses `loadRuntimeConfig` and `newProductionHandler` in `services/core/cmd/core/main.go`, with env/flag controls for `ZAPNA_CORE_ENVIRONMENT`, `ZAPNA_CORE_LISTENER`, address, read header timeout, read timeout, write timeout, idle timeout, and shutdown timeout.
- The runnable server path now constructs `httpserver.NewWithOptions` with the configured environment, listener, and readiness checker instead of using the local/internal static default.
- Staging and production readiness status fails closed when required dependency readiness inputs are absent or explicitly unready for Postgres, Redis/rate limiter, migration version, audit sink, or worker.
- Production public listener tests cover `/metrics` returning `object.not_found` and `/v1/openapi.json` returning no schema bytes through the `cmd/core` production handler path.
- Production internal listener tests cover `/metrics` success, `/v1/openapi.json` unauthorized without the internal capability header, and `/v1/openapi.json` success with `api.contract.read`.
- Shutdown behavior is covered through `serve` with context cancellation and a bounded shutdown timeout.

## Evidence Reviewed

- `specs/V2-004-storefront-api-base-scaffold.md`
- `docs/plans/V2-004/V2-004-07-production-readiness-review.md`
- `docs/release/production-readiness/v2-004/reviewer-packet.md`
- `docs/release/production-readiness/v2-004/evidence/verification-commands.json`
- `services/core/cmd/core/main.go`
- `services/core/cmd/core/main_test.go`
- `services/core/internal/httpserver/server.go`
- `services/core/internal/httpserver/server_test.go`
- `services/core/internal/api/health.go`
- `infra/observability/alerts/storefront-api-base.yml`
- `infra/observability/storefront-api-health-dashboard.grafana.json`
- `infra/observability/storefront-api-tenant-isolation-dashboard.grafana.json`
- `infra/observability/storefront-api-idempotency-dashboard.grafana.json`
- `infra/observability/storefront-api-webhooks-dashboard.grafana.json`
- `infra/observability/storefront-api-audit-dashboard.grafana.json`
- `infra/observability/storefront-api-rate-limits-dashboard.grafana.json`
- `infra/observability/storefront-api-generated-client-dashboard.grafana.json`
- `ops/runbooks/storefront-api-base.md`
- `docs/release/production-readiness/v2-004/evidence/staging-smoke.fixture.json`
- `docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json`
- `docs/release/production-readiness/v2-004/evidence/release-manifest.fixture-v2-004.json`
- `docs/release/production-readiness/v2-004/evidence/rollback-pointer.fixture-v2-004.json`
- `docs/release/production-readiness/v2-004/evidence/smoke.fixture-v2-004-dashboard.dashboard.json`
- `docs/release/production-readiness/v2-004/evidence/smoke.fixture-v2-004-rollback.rollback.json`

## Fresh Verification

- `git status --short` from repository root: exit 0. Worktree already contained V2-004 implementation changes and untracked V2-004 artifacts before this review update; only this review artifact was intentionally edited by this reviewer.
- `go test ./internal/api ./internal/httpserver ./cmd/core -count=1` from `services/core`: exit 0. Passed `github.com/zapna/core/internal/api`, `github.com/zapna/core/internal/httpserver`, and `github.com/zapna/core/cmd/core`, including production handler wiring, fail-closed readiness config, `/metrics` exposure, `/v1/openapi.json` exposure, timeout config, and shutdown tests.
- `corepack pnpm repo:observability -- --spec V2-004 --report json` from repository root: exit 0. Result passed with 162 checks passed, 0 failed, 0 warnings for dashboard JSON/panels, alert exports, runbook fields, smoke fixtures, rollback fixtures, Go observability descriptors, and no-PII checks.
- `corepack pnpm api:lint --report json` from repository root: exit 0. Result passed with 94 checks passed, 0 failed, 0 warnings for OpenAPI 3.1, route roots, operation IDs, required V2-004 metadata, committed rate-limit policy keys, and shared problem-envelope responses.

## Not Re-Run

- `corepack pnpm launch:smoke ...` dashboard and rollback modes were not re-run because those commands write smoke evidence artifacts and the review instruction was to avoid generating new evidence unless needed. The refreshed smoke artifacts listed above were inspected.
- `corepack pnpm repo:release-dry-run -- --spec V2-004 --candidate fixture-v2-004 --env staging --report json` was not re-run because it writes release manifest and rollback pointer evidence artifacts. The refreshed dry-run artifacts listed above were inspected.

## SRE/Release Assessment

- The previous SRE concern that production runtime controls were only available through test-only server construction is resolved for the reviewed scope: the binary path now wires runtime environment, listener class, readiness, timeouts, and graceful shutdown.
- The public/internal exposure matrix is represented in the runnable production handler path: public production hides `/metrics` and withholds OpenAPI schema bytes; internal production exposes `/metrics` and requires the internal capability header for `/v1/openapi.json`.
- Readiness is fail-closed for staging/production when required dependency readiness inputs are absent or unready, and the readiness response returns the standard retryable dependency problem with dependency metadata.
- Dashboards, alert exports, runbook sections, staging smoke fixtures, rollback drill fixtures, release dry-run manifest, rollback pointer, and evidence-preservation records are present and validated by the focused observability gate.
