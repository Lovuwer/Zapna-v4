BLOCK_NOT_PRODUCTION_READY

# V2-004 Security/Privacy Production Readiness Review

Verdict: BLOCK_NOT_PRODUCTION_READY

Current Evidence Blocker: Trusted V2-004 staging smoke and rollback drill proof is absent. Fixture/self-attested V2-004 evidence is not production-ready evidence.

- [P0] Trusted V2-004 staging smoke and rollback drill proof is absent; fixture/self-attested evidence cannot prove production readiness.

## Scope

Independent re-review of the prior security/privacy issues after fixes, focused on RLS reproducibility, tenant context, idempotency replay/key-reuse audit evidence, `api_audit_log` safety, no PII/secrets in logs/metrics/evidence, object-hidden denial, support search limits, and base-only scope.

## Findings

No P1 security/privacy findings were identified for the declared V2-004 base scaffold scope.

## Evidence Reviewed

- Primary requirements: `specs/V2-004-storefront-api-base-scaffold.md`, `docs/plans/V2-004/V2-004-07-production-readiness-review.md`, `docs/release/production-readiness/v2-004/reviewer-packet.md`, and `docs/release/production-readiness/v2-004/evidence/verification-commands.json`.
- RLS and tenant context: `services/core/migrations/202606280001_v2_004_base_tables.sql`, `services/core/internal/db/tenant_context.go`, `services/core/internal/db/rls_integration_test.go`, and `scripts/repo/db-gate.ts`.
- Idempotency and audit: `services/core/internal/idempotency/middleware.go`, `services/core/internal/idempotency/postgres_store.go`, `services/core/internal/idempotency/postgres_store_integration_test.go`, `services/core/internal/audit/audit.go`, and `services/core/internal/audit/postgres_writer.go`.
- Authorization and privacy: `services/core/internal/authz/object_predicate.go`, `services/core/internal/observability/logging.go`, `services/core/internal/observability/metrics.go`, `ops/runbooks/storefront-api-base.md`, `packages/api-contracts/openapi/core.v1.json`, and `docs/release/production-readiness/v2-004/evidence/release-manifest.fixture-v2-004.json`.

## Review Notes

- RLS reproducibility: `idempotency_record` and `api_audit_log` declare tenant IDs, forced RLS, and tenant policies in the migration (`services/core/migrations/202606280001_v2_004_base_tables.sql:2`, `:31`, `:34`, `:67`, `:94`, `:97`). Fresh live Postgres verification passed for no-context reads, tenant A visibility, cross-tenant update denial, pooled context non-leakage, and forced-RLS metadata (`services/core/internal/db/rls_integration_test.go:18`, `:40`, `:58`, `:74`, `:83`).
- Tenant context: `WithTenant` requires tenant, request, and actor context and sets `app.tenant_id`, `app.request_id`, and `app.actor_id` with transaction-local `SET LOCAL` before scoped work (`services/core/internal/db/tenant_context.go:60`, `:89`, `:109`).
- Idempotency audit: middleware now writes required audit rows for replay, in-progress, and key-reuse decisions (`services/core/internal/idempotency/middleware.go:68`, `:77`, `:85`, `:99`). The Postgres integration test proves durable `api_audit_log` rows for `idempotency.replay` and `idempotency.key_reuse` (`services/core/internal/idempotency/postgres_store_integration_test.go:54`, `:88`, `:96`).
- Audit safety: audit validation rejects unsafe actor/target/idempotency values and unsafe safe-diff maps before writing to `api_audit_log` (`services/core/internal/audit/audit.go:20`, `:75`, `:88`, `services/core/internal/audit/postgres_writer.go:57`). Hidden-object denial uses `object.not_found` and a hashed tenant hint, with a test asserting the raw tenant is not leaked (`services/core/internal/authz/object_predicate.go:100`, `:106`, `services/core/internal/authz/object_predicate_test.go:41`).
- PII/secrets: log field validation requires hashed tenant/actor/idempotency values and rejects unsafe telemetry (`services/core/internal/observability/logging.go:13`, `:35`, `:86`, `:106`, `:128`). Metric descriptors reject unsafe/high-cardinality labels (`services/core/internal/observability/metrics.go:17`, `:33`, `:58`). The observability gate also passed no-PII checks for dashboards, alerts, smoke, rollback, and runbook artifacts.
- Support search limits: the runbook allows search only by request ID, safe external reference, provider plus provider event ID, and generated-client version, and forbids raw bearer tokens, raw webhook bodies, OTPs, unmasked payment identifiers, addresses, and customer phone search (`ops/runbooks/storefront-api-base.md:5`, `:12`, `:15`).
- Base-only scope: committed OpenAPI exposes only `/health`, `/metrics`, `/readiness`, `/v1/openapi.json`, and `/v1/version` (`packages/api-contracts/openapi/core.v1.json:228`, `:229`, `:326`, `:422`, `:519`, `:617`). The release manifest has a base-only route-registration posture and no waivers (`docs/release/production-readiness/v2-004/evidence/release-manifest.fixture-v2-004.json:9`, `:60`).

## Commands Run

| Command | Exit code | Summary |
| --- | ---: | --- |
| `git status --short` | 0 | Worktree already contained implementation-owned changes before this review; only this review artifact was written by this reviewer. |
| `corepack pnpm db:migration:check --report json; exit $LASTEXITCODE` | 0 | 9 passed, 0 failed, including tenant ID checks, enabled/forced RLS checks for tenant tables, controlled webhook/rate-policy tables, and no unapproved `BYPASSRLS` markers. |
| `Push-Location services/core; try { go test ./internal/db -run TestTenantContext -count=1; $code=$LASTEXITCODE } finally { Pop-Location }; exit $code` | 0 | `ok github.com/zapna/core/internal/db`; tenant context unit tests passed. |
| `$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:55443/zapna_test?sslmode=disable'; Push-Location services/core; try { go test ./internal/db -run TestRLS -count=1; $code=$LASTEXITCODE } finally { Pop-Location }; exit $code` | 0 | `ok github.com/zapna/core/internal/db`; live RLS integration tests passed against the disposable Postgres DSN. |
| `$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:55443/zapna_test?sslmode=disable'; Push-Location services/core; try { go test ./internal/idempotency -run TestPostgresIdempotencyStoreAndAuditIntegration -count=1; $code=$LASTEXITCODE } finally { Pop-Location }; exit $code` | 0 | `ok github.com/zapna/core/internal/idempotency`; durable idempotency replay/key-reuse audit evidence passed. |
| `$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:55443/zapna_test?sslmode=disable'; Push-Location services/core; try { go test ./internal/authz ./internal/audit ./internal/idempotency ./internal/observability ./internal/webhooks ./internal/jobs -count=1; $code=$LASTEXITCODE } finally { Pop-Location }; exit $code` | 0 | Focused security/privacy, idempotency, observability, webhook, and job packages passed. |
| `corepack pnpm repo:observability -- --spec V2-004 --report json; exit $LASTEXITCODE` | 0 | 162 passed, 0 failed for dashboards, alerts, runbook fields, smoke/rollback fixtures, Go observability descriptors, and no-PII checks. |
| `corepack pnpm api:lint --report json; exit $LASTEXITCODE` | 0 | 94 passed, 0 failed for OpenAPI 3.1, route metadata, allowed V2-004 route roots, rate-limit policy references, and problem-envelope responses. |
| `node -e "const fs=require('fs'); const doc=JSON.parse(fs.readFileSync('packages/api-contracts/openapi/core.v1.json','utf8')); const paths=Object.keys(doc.paths).sort(); const allowed=['/health','/metrics','/readiness','/v1/openapi.json','/v1/version']; const extra=paths.filter(p=>!allowed.includes(p)); console.log(JSON.stringify({paths,extra},null,2)); process.exit(extra.length===0?0:1);"` | 0 | OpenAPI path set was base-only; `extra` was empty. |

## Residual Risk

This review is limited to the V2-004 base scaffold and the declared evidence packet. Downstream business routes must still undergo their own route-specific security/privacy review before production enablement.
