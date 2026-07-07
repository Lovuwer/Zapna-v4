# V2-004 Production Readiness Reviewer Packet

Generated: 2026-07-02T18:21:36.073Z
Commit SHA: 25bceb85c4e866c26719cb576b527e3bde98b33a
Evidence Checkout: commit_sha=25bceb85c4e866c26719cb576b527e3bde98b33a dirty=true dirty_paths_sha256=sha256:35458b6aad6b5505b068305575dc87cb9a5bc85df873b55452eec4f359466129 dirty_tree_sha256=sha256:8e26f5bf052cda9f25ee5eb72806bb2ac856a823c1479b504669521ab8a3bb58 dirty_path_count=136

## Implemented Scope

- Full V2-004 Storefront API base scaffold: database/RLS foundation, tenant context, Go route runtime, OpenAPI/generated-client gates, route security controls, webhooks/workers, observability, rollout/rollback artifacts, and production-readiness gate wiring.
- No catalog, cart, checkout, payments, fulfillment, notifications, uploads, support UI, admin UI business flows, Frappe, ERPNext, POSNext, or legacy payment-provider runtime behavior is introduced by this packet.
- Production enablement remains gated until independent reviewers return APPROVE_PRODUCTION_READY.

## Source Inputs

- Plan index: docs/plans/V2-004/V2-004-00-plan-index.md
- Slice plans: docs/plans/V2-004/V2-004-01-data-rls-tenant-context.md through docs/plans/V2-004/V2-004-07-production-readiness-review.md
- Primary spec: specs/V2-004-storefront-api-base-scaffold.md

## Key Artifacts

- Migration and RLS gate: services/core/migrations/202606280001_v2_004_base_tables.sql, scripts/repo/db-gate.ts
- Tenant context and DB query helpers: services/core/internal/db
- Go route runtime and problem envelope: services/core/internal/api, services/core/internal/httpserver
- OpenAPI/client gates and generated package: scripts/repo/api-gate.ts, packages/api-contracts, packages/api-client-ts, tools/storefront-api-usage
- Security controls: services/core/internal/authz, services/core/internal/audit, services/core/internal/idempotency, services/core/internal/pagination, services/core/internal/ratelimit
- Webhooks and workers: services/core/internal/webhooks, services/core/internal/jobs
- Structured observability primitives: services/core/internal/observability
- Alert export: infra/observability/alerts/storefront-api-base.yml
- Dashboards: infra/observability/storefront-api-*-dashboard.grafana.json
- Runbook: ops/runbooks/storefront-api-base.md
- Staging dashboard smoke: docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_dashboard_001.dashboard.json
- Staging rollback smoke: docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_rollback_001.rollback.json
- Rollback drill: docs/release/production-readiness/v2-004/evidence/rollback-drill.v2-004-staging-candidate-001.json
- Release dry-run manifest: docs/release/production-readiness/v2-004/evidence/release-manifest.v2-004-staging-candidate-001.json
- Rollback pointer: docs/release/production-readiness/v2-004/evidence/rollback-pointer.v2-004-staging-candidate-001.json

## Git Status

```text
## codex/create-v2004-plans
 M .github/workflows/repo-baseline.yml
 M docs/plans/V2-004/V2-004-00-plan-index.md
 M docs/plans/V2-004/V2-004-03-openapi-generated-client-gates.md
 M docs/plans/V2-004/V2-004-04-security-route-controls.md
 M docs/plans/V2-004/V2-004-05-webhooks-workers.md
 M docs/release/production-readiness/v2-001/evidence/release-manifest.fixture-v2-001.json
 M docs/release/production-readiness/v2-001/evidence/rollback-pointer.fixture.json
 M docs/release/production-readiness/v2-004/README.md
 M docs/release/production-readiness/v2-004/evidence/verification-commands.json
 M docs/release/production-readiness/v2-004/reviewer-packet.md
 M docs/release/production-readiness/v2-004/reviews/v2-004-api-generated-client-review.md
 M docs/release/production-readiness/v2-004/reviews/v2-004-client-platform-review.md
 M docs/release/production-readiness/v2-004/reviews/v2-004-commerce-platform-review.md
 M docs/release/production-readiness/v2-004/reviews/v2-004-production-readiness-lead-review.md
 M docs/release/production-readiness/v2-004/reviews/v2-004-security-privacy-review.md
 M docs/release/production-readiness/v2-004/reviews/v2-004-sre-release-review.md
 M infra/observability/alerts/storefront-api-base.yml
 M infra/observability/storefront-api-audit-dashboard.grafana.json
 M infra/observability/storefront-api-generated-client-dashboard.grafana.json
 M infra/observability/storefront-api-idempotency-dashboard.grafana.json
 M infra/observability/storefront-api-rate-limits-dashboard.grafana.json
 M infra/observability/storefront-api-webhooks-dashboard.grafana.json
 M ops/runbooks/storefront-api-base.md
 M packages/api-client-ts/openapi-client-manifest.json
 M packages/api-client-ts/src/auth-analytics.ts
 M packages/api-client-ts/src/auth-step-up-actions.ts
 M packages/api-client-ts/src/auth-step-up-client-security.ts
 M packages/api-client-ts/src/generated/core.ts
 M packages/api-contracts/openapi/core.v1.json
 M packages/api-contracts/openapi/storefront-api.v1.openapi.json
 M scripts/launch/smoke.test.mjs
 M scripts/launch/smoke.ts
 M scripts/repo/api-gate.test.mjs
 M scripts/repo/api-gate.ts
 M scripts/repo/db-gate.test.mjs
 M scripts/repo/db-gate.ts
 M scripts/repo/observability-gate.test.mjs
 M scripts/repo/observability-gate.ts
 M scripts/repo/production-readiness-evidence.ts
 M scripts/repo/production-readiness-gate.ts
 M scripts/repo/production-readiness-pack.ts
 M scripts/repo/production-readiness.test.mjs
 M scripts/repo/release-dry-run.ts
 M services/core/cmd/core/main.go
 M services/core/cmd/core/main_test.go
 M services/core/internal/api/envelope.go
 M services/core/internal/api/health.go
 M services/core/internal/api/openapi.go
 M services/core/internal/api/openapi_test.go
 M services/core/internal/api/problem.go
 M services/core/internal/api/route_record.go
 M services/core/internal/api/route_record_test.go
 M services/core/internal/apiversioning/protected_route_guard.go
 M services/core/internal/apiversioning/protected_route_guard_test.go
 M services/core/internal/audit/audit.go
 M services/core/internal/audit/audit_test.go
 M services/core/internal/audit/postgres_writer.go
 M services/core/internal/authstepup/adapter_context_store_test.go
 M services/core/internal/authstepup/challenge_handlers.go
 M services/core/internal/authstepup/challenge_handlers_test.go
 M services/core/internal/authstepup/concurrency_test.go
 M services/core/internal/authstepup/otp_handlers.go
 M services/core/internal/authstepup/session_handlers.go
 M services/core/internal/authstepup/support_recovery_service_test.go
 M services/core/internal/authz/capability.go
 M services/core/internal/db/queries.go
 M services/core/internal/db/queries/v2_004_base.sql
 M services/core/internal/db/rls_integration_test.go
 M services/core/internal/db/tenant_context.go
 M services/core/internal/db/tenant_context_test.go
 M services/core/internal/httpserver/server.go
 M services/core/internal/httpserver/server_test.go
 M services/core/internal/idempotency/idempotency_test.go
 M services/core/internal/idempotency/middleware.go
 M services/core/internal/idempotency/postgres_store.go
 M services/core/internal/idempotency/postgres_store_integration_test.go
 M services/core/internal/idempotency/store.go
 M services/core/internal/jobs/api_contract_snapshot_generate.go
 M services/core/internal/jobs/api_route_registry_reconcile.go
 M services/core/internal/jobs/audit_write_health.go
 M services/core/internal/jobs/auth_jobs_test.go
 M services/core/internal/jobs/idempotency_cleanup.go
 M services/core/internal/jobs/jobs_test.go
 M services/core/internal/jobs/rate_limit_policy_sync.go
 M services/core/internal/jobs/webhook_dead_letter_alert.go
 M services/core/internal/jobs/worker_context.go
 M services/core/internal/observability/logging.go
 M services/core/internal/observability/metrics.go
 M services/core/internal/observability/observability_test.go
 M services/core/internal/ratelimit/middleware.go
 M services/core/internal/ratelimit/policy.go
 M services/core/internal/ratelimit/ratelimit_test.go
 M services/core/internal/webhooks/ingress.go
 M services/core/internal/webhooks/receipt_store.go
 M services/core/internal/webhooks/receipt_store_postgres.go
 M services/core/internal/webhooks/receipt_store_postgres_integration_test.go
 M services/core/internal/webhooks/signature.go
 M services/core/internal/webhooks/webhooks_test.go
 M services/core/migrations/202606280001_v2_004_base_tables.sql
 M services/core/migrations/202606300001_webhook_receipt_empty_event_raw_hash_unique.sql
 M tools/storefront-api-usage/src/cli.mjs
 M tools/storefront-api-usage/src/storefront-api-usage.test.mjs
?? docs/plans/V2-048-feature-flags-kill-switches/
?? docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/
?? docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/
?? docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/
?? docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/
?? docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T134938Z/
?? docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T135049Z/
?? docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143610Z/
?? docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143712Z/
?? docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/
?? docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/
?? docs/release/production-readiness/v2-004/evidence/docker-postgres-db-gate-20260702T131418Z.json
?? docs/release/production-readiness/v2-004/evidence/docker-postgres-db-gate-20260702T131748Z.json
?? docs/release/production-readiness/v2-004/evidence/docker-postgres-go-integration-20260702T131418Z.log
?? docs/release/production-readiness/v2-004/evidence/docker-postgres-go-integration-20260702T131748Z.log
?? docs/release/production-readiness/v2-004/evidence/docker-postgres-verification-20260702T131418Z.json
?? docs/release/production-readiness/v2-004/evidence/docker-postgres-verification-20260702T131748Z.json
?? docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160111Z/
?? docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/
?? docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/
?? docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/
?? docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150253Z/
?? docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/
?? docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/
?? docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154027Z/
?? docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/
?? docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/
?? docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/
?? docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/
?? docs/release/production-readiness/v2-004/evidence/observability-gate-review-refresh.json
?? docs/release/production-readiness/v2-004/evidence/observability-gate.json
?? docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T163444Z.err
?? docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T163444Z.json
?? docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T163444Z.summary.json
?? docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T164250Z.err
?? docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T164250Z.json
?? docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T164250Z.summary.json
?? docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T144154Z.json
?? docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T154412Z.err
?? docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T154412Z.json
?? docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T163503Z.err
?? docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T163503Z.json
?? docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T163503Z.summary.json
?? docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T164309Z.err
?? docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T164309Z.json
?? docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T164309Z.summary.json
?? docs/release/production-readiness/v2-004/evidence/release-manifest.v2-004-staging-candidate-001.json
?? docs/release/production-readiness/v2-004/evidence/rollback-drill.v2-004-staging-candidate-001.json
?? docs/release/production-readiness/v2-004/evidence/rollback-pointer.v2-004-staging-candidate-001.json
?? docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_dashboard_001.dashboard.json
?? docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_rollback_001.rollback.json
?? docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/
?? docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/
?? docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163253Z-batch3/
?? docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/
?? services/core/$out
?? services/core/cmd/core/idempotency_config_production_readiness_test.go
?? services/core/internal/audit/postgres_writer_test.go
?? services/core/internal/authstepup/http_success_envelope.go
?? services/core/internal/authstepup/route_telemetry.go
?? services/core/internal/db/queries_v2_004_test.go
?? services/core/internal/httpserver/admin_pagination_production_readiness_test.go
?? services/core/internal/httpserver/route_authorization.go
?? services/core/internal/httpserver/route_controls.go
?? services/core/internal/jobs/webhook_dead_letter_alert_db.go
?? services/core/internal/observability/storefront_runtime.go
?? services/core/internal/webhooks/security_auditor_postgres.go
?? services/core/migrations/202607021001_v2_004_audit_rls_invariant_repair.sql
?? services/core/migrations/202607021002_v2_004_webhook_receipt_invariant_repair.sql
?? services/core/migrations/202607021003_v2_004_idempotency_key_shape_repair.sql
?? services/core/migrations/202607021004_v2_004_idempotency_cleanup_rls_repair.sql
?? services/core/migrations/202607021005_v2_004_webhook_replay_rls_repair.sql
?? services/core/migrations/202607021006_v2_004_platform_audit_denial_repair.sql
?? tmp-authstepup-integration.log
?? tmp-httpserver-focused.log
```

## Changed Files

```text
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/failure.txt
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/go-integration.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/go-integration.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/postgres-bootstrap.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/postgres-bootstrap.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/postgres-ready.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/postgres-ready.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181151Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/go-integration.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/go-integration.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/postgres-bootstrap.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/postgres-bootstrap.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/postgres-ready.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/postgres-ready.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-final-review-20260702T181917Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/go-fix.err
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/go-fix.out
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/postgres-bootstrap-db.err
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/postgres-bootstrap-db.out
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/postgres-bootstrap-role.err
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/postgres-bootstrap-role.out
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/postgres-ready.err
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/postgres-ready.out
docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/go-webhook-replay.err
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/go-webhook-replay.out
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/postgres-bootstrap-db.err
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/postgres-bootstrap-db.out
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/postgres-bootstrap-role.err
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/postgres-bootstrap-role.out
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/postgres-ready.err
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/postgres-ready.out
docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T134938Z/create-role-db.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T134938Z/db-migration-check.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T134938Z/docker-rm.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T134938Z/docker-run.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T134938Z/pg-isready.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T135049Z/create-role-db.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T135049Z/db-migration-check.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T135049Z/docker-rm.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T135049Z/docker-run.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T135049Z/go-integration-http-security.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T135049Z/pg-isready.txt
docs/release/production-readiness/v2-004/evidence/docker-http-security-20260702T135049Z/verification.json
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143610Z/db-migration-check.json
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143610Z/docker-rm.log
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143610Z/docker-run.log
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143610Z/postgres-bootstrap.log
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143610Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143712Z/db-migration-check.json
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143712Z/docker-rm.log
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143712Z/docker-run.log
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143712Z/go-integration.log
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143712Z/postgres-bootstrap.log
docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143712Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/go-platform-audit.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/go-platform-audit.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/postgres-bootstrap-db.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/postgres-bootstrap-db.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/postgres-bootstrap-role.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/postgres-bootstrap-role.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/postgres-ready.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/postgres-ready.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T170433Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/go-platform-audit.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/go-platform-audit.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/postgres-bootstrap-db.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/postgres-bootstrap-db.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/postgres-bootstrap-role.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/postgres-bootstrap-role.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/postgres-ready.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/postgres-ready.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-postgres-db-gate-20260702T131418Z.json
docs/release/production-readiness/v2-004/evidence/docker-postgres-db-gate-20260702T131748Z.json
docs/release/production-readiness/v2-004/evidence/docker-postgres-go-integration-20260702T131418Z.log
docs/release/production-readiness/v2-004/evidence/docker-postgres-go-integration-20260702T131748Z.log
docs/release/production-readiness/v2-004/evidence/docker-postgres-verification-20260702T131418Z.json
docs/release/production-readiness/v2-004/evidence/docker-postgres-verification-20260702T131748Z.json
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160111Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160111Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160111Z/pg-isready.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160111Z/postgres-bootstrap-db.err
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160111Z/postgres-bootstrap-db.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160111Z/postgres-bootstrap-role.err
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160111Z/postgres-bootstrap-role.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/go-red.err
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/go-red.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/pg-isready.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/postgres-bootstrap-db.err
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/postgres-bootstrap-db.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/postgres-bootstrap-role.err
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/postgres-bootstrap-role.out
docs/release/production-readiness/v2-004/evidence/docker-red-20260702T160206Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_check_drift.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_check_drift.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_client_build.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_client_build.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_client_typecheck.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_client_typecheck.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_compat.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_compat.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_gate_test.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_gate_test.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_lint.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/api_lint.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/db_migration_check.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/db_migration_check.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/go_db_integration.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/go_db_integration.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/go_plan02_tests.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/go_plan02_tests.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/pnpm_install.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/pnpm_install.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/run-v2-004-verification.sh
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/storefront_usage.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/storefront_usage.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/storefront_usage_test.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/storefront_usage_test.out
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/summary.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/toolchain.cmd.txt
docs/release/production-readiness/v2-004/evidence/docker-verification-20260702-1319/toolchain.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/db-migration-check-parse.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/db-migration-check-parse.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/db-migration-check.json
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/db-migration-check.stderr.log
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/docker-rm.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/docker-rm.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/go-integration.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/go-integration.log
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/postgres-bootstrap.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/postgres-bootstrap.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T145556Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150253Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150253Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150253Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150253Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150253Z/postgres-bootstrap.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150253Z/postgres-bootstrap.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150253Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/postgres-bootstrap.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/postgres-bootstrap.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150352Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/go-integration.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/go-integration.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/postgres-bootstrap.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/postgres-bootstrap.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T150507Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154027Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154027Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154027Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154027Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154027Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/go-integration.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/go-integration.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/postgres-bootstrap.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/postgres-bootstrap.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/postgres-bootstrap-db.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/postgres-bootstrap-db.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/postgres-bootstrap-role.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/postgres-bootstrap-role.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/postgres-ready.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/postgres-ready.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161348Z/wrapper.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/go-integration.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/go-integration.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/postgres-bootstrap-db.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/postgres-bootstrap-db.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/postgres-bootstrap-role.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/postgres-bootstrap-role.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/postgres-ready.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/postgres-ready.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T161525Z/summary.json
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/db-migration-check-json.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/db-migration-check-json.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/docker-cleanup.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/docker-cleanup.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/docker-run.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/docker-run.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/go-integration.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/go-integration.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/postgres-bootstrap-db.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/postgres-bootstrap-db.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/postgres-bootstrap-role.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/postgres-bootstrap-role.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/postgres-ready.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/postgres-ready.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/postgres-role-check.err
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/postgres-role-check.out
docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/summary.json
docs/release/production-readiness/v2-004/evidence/observability-gate-review-refresh.json
docs/release/production-readiness/v2-004/evidence/observability-gate.json
docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T163444Z.err
docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T163444Z.json
docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T163444Z.summary.json
docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T164250Z.err
docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T164250Z.json
docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T164250Z.summary.json
docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T144154Z.json
docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T154412Z.err
docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T154412Z.json
docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T163503Z.err
docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T163503Z.json
docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T163503Z.summary.json
docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T164309Z.err
docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T164309Z.json
docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T164309Z.summary.json
docs/release/production-readiness/v2-004/evidence/release-manifest.v2-004-staging-candidate-001.json
docs/release/production-readiness/v2-004/evidence/rollback-drill.v2-004-staging-candidate-001.json
docs/release/production-readiness/v2-004/evidence/rollback-pointer.v2-004-staging-candidate-001.json
docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_dashboard_001.dashboard.json
docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_rollback_001.rollback.json
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/api-check-drift.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/api-compat.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/api-generate.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/api-lint.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/db-migration-check.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/go-api-http-core.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/go-db-rls.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/go-db-tenant-context.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/pnpm-install.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/run-results.json
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/storefront-api-usage.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/api-client-build.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/api-client-typecheck.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/go-core-all.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/go-observability.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/go-security-controls.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/go-webhooks-jobs.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/repo-test-unit.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/repo-typecheck.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/run-results.json
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163253Z-batch3/launch-smoke-dashboard.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163253Z-batch3/launch-smoke-rollback.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163253Z-batch3/repo-observability.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163253Z-batch3/repo-release-dry-run.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163253Z-batch3/run-results.json
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/launch-smoke-dashboard.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/launch-smoke-rollback.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/repo-observability.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/repo-release-dry-run.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/repo-test-unit.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/repo-typecheck.log
docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/run-results.json
services/core/internal/audit/postgres_writer_test.go
services/core/internal/db/queries_v2_004_test.go
services/core/internal/httpserver/admin_pagination_production_readiness_test.go
services/core/internal/httpserver/route_authorization.go
services/core/internal/httpserver/route_controls.go
services/core/internal/jobs/webhook_dead_letter_alert_db.go
services/core/internal/observability/storefront_runtime.go
services/core/internal/webhooks/security_auditor_postgres.go
.github/workflows/repo-baseline.yml
docs/plans/V2-004/V2-004-00-plan-index.md
docs/plans/V2-004/V2-004-03-openapi-generated-client-gates.md
docs/plans/V2-004/V2-004-04-security-route-controls.md
docs/plans/V2-004/V2-004-05-webhooks-workers.md
docs/release/production-readiness/v2-004/README.md
docs/release/production-readiness/v2-004/evidence/verification-commands.json
docs/release/production-readiness/v2-004/reviewer-packet.md
docs/release/production-readiness/v2-004/reviews/v2-004-api-generated-client-review.md
docs/release/production-readiness/v2-004/reviews/v2-004-client-platform-review.md
docs/release/production-readiness/v2-004/reviews/v2-004-commerce-platform-review.md
docs/release/production-readiness/v2-004/reviews/v2-004-production-readiness-lead-review.md
docs/release/production-readiness/v2-004/reviews/v2-004-security-privacy-review.md
docs/release/production-readiness/v2-004/reviews/v2-004-sre-release-review.md
infra/observability/alerts/storefront-api-base.yml
infra/observability/storefront-api-audit-dashboard.grafana.json
infra/observability/storefront-api-generated-client-dashboard.grafana.json
infra/observability/storefront-api-idempotency-dashboard.grafana.json
infra/observability/storefront-api-rate-limits-dashboard.grafana.json
infra/observability/storefront-api-webhooks-dashboard.grafana.json
ops/runbooks/storefront-api-base.md
packages/api-client-ts/openapi-client-manifest.json
packages/api-client-ts/src/auth-analytics.ts
packages/api-client-ts/src/auth-step-up-actions.ts
packages/api-client-ts/src/auth-step-up-client-security.ts
packages/api-client-ts/src/generated/core.ts
packages/api-contracts/openapi/core.v1.json
packages/api-contracts/openapi/storefront-api.v1.openapi.json
scripts/launch/smoke.ts
scripts/repo/api-gate.test.mjs
scripts/repo/api-gate.ts
scripts/repo/db-gate.test.mjs
scripts/repo/db-gate.ts
scripts/repo/observability-gate.ts
scripts/repo/production-readiness-gate.ts
scripts/repo/production-readiness-pack.ts
scripts/repo/release-dry-run.ts
services/core/internal/api/envelope.go
services/core/internal/api/health.go
services/core/internal/api/openapi.go
services/core/internal/api/openapi_test.go
services/core/internal/api/problem.go
services/core/internal/api/route_record.go
services/core/internal/api/route_record_test.go
services/core/internal/audit/audit.go
services/core/internal/audit/audit_test.go
services/core/internal/audit/postgres_writer.go
services/core/internal/authz/capability.go
services/core/internal/db/queries.go
services/core/internal/db/queries/v2_004_base.sql
services/core/internal/db/rls_integration_test.go
services/core/internal/db/tenant_context.go
services/core/internal/db/tenant_context_test.go
services/core/internal/httpserver/server.go
services/core/internal/httpserver/server_test.go
services/core/internal/idempotency/idempotency_test.go
services/core/internal/idempotency/middleware.go
services/core/internal/idempotency/postgres_store.go
services/core/internal/idempotency/postgres_store_integration_test.go
services/core/internal/idempotency/store.go
services/core/internal/jobs/api_contract_snapshot_generate.go
services/core/internal/jobs/api_route_registry_reconcile.go
services/core/internal/jobs/audit_write_health.go
services/core/internal/jobs/auth_jobs_test.go
services/core/internal/jobs/idempotency_cleanup.go
services/core/internal/jobs/jobs_test.go
services/core/internal/jobs/rate_limit_policy_sync.go
services/core/internal/jobs/webhook_dead_letter_alert.go
services/core/internal/jobs/worker_context.go
services/core/internal/observability/logging.go
services/core/internal/observability/metrics.go
services/core/internal/observability/observability_test.go
services/core/internal/ratelimit/middleware.go
services/core/internal/ratelimit/policy.go
services/core/internal/ratelimit/ratelimit_test.go
services/core/internal/webhooks/ingress.go
services/core/internal/webhooks/receipt_store.go
services/core/internal/webhooks/receipt_store_postgres.go
services/core/internal/webhooks/receipt_store_postgres_integration_test.go
services/core/internal/webhooks/signature.go
services/core/internal/webhooks/webhooks_test.go
services/core/migrations/202606280001_v2_004_base_tables.sql
tools/storefront-api-usage/src/cli.mjs
tools/storefront-api-usage/src/storefront-api-usage.test.mjs
```

## Diff Stat

```text
.github/workflows/repo-baseline.yml                |   21 +-
 docs/plans/V2-004/V2-004-00-plan-index.md          |   17 +
 .../V2-004-03-openapi-generated-client-gates.md    |    8 +-
 .../V2-004/V2-004-04-security-route-controls.md    |    7 +
 docs/plans/V2-004/V2-004-05-webhooks-workers.md    |    7 +
 docs/release/production-readiness/v2-004/README.md |   27 +
 .../v2-004/evidence/verification-commands.json     |  255 +-
 .../production-readiness/v2-004/reviewer-packet.md |  748 +++-
 .../reviews/v2-004-api-generated-client-review.md  |    8 +-
 .../reviews/v2-004-client-platform-review.md       |    8 +-
 .../reviews/v2-004-commerce-platform-review.md     |    8 +-
 .../v2-004-production-readiness-lead-review.md     |   44 +-
 .../reviews/v2-004-security-privacy-review.md      |    8 +-
 .../v2-004/reviews/v2-004-sre-release-review.md    |    8 +-
 infra/observability/alerts/storefront-api-base.yml |    8 +-
 .../storefront-api-audit-dashboard.grafana.json    |    2 +-
 ...ont-api-generated-client-dashboard.grafana.json |    2 +-
 ...orefront-api-rate-limits-dashboard.grafana.json |    4 +-
 .../storefront-api-webhooks-dashboard.grafana.json |    4 +-
 ops/runbooks/storefront-api-base.md                |    8 +-
 .../api-client-ts/openapi-client-manifest.json     |    8 +-
 packages/api-client-ts/src/auth-analytics.ts       |    4 +-
 packages/api-client-ts/src/auth-step-up-actions.ts |   48 +-
 .../src/auth-step-up-client-security.ts            |    2 +-
 packages/api-client-ts/src/generated/core.ts       | 3796 +++++++++++++++-
 packages/api-contracts/openapi/core.v1.json        | 4531 +++++++++++++++++++-
 .../openapi/storefront-api.v1.openapi.json         | 4531 +++++++++++++++++++-
 scripts/launch/smoke.ts                            |   91 +-
 scripts/repo/api-gate.test.mjs                     |  679 ++-
 scripts/repo/api-gate.ts                           |  556 ++-
 scripts/repo/db-gate.test.mjs                      | 2020 +++++++--
 scripts/repo/db-gate.ts                            | 3418 ++++++++++++---
 scripts/repo/observability-gate.ts                 |  282 +-
 scripts/repo/production-readiness-gate.ts          |  567 ++-
 scripts/repo/production-readiness-pack.ts          |  143 +-
 scripts/repo/release-dry-run.ts                    |   59 +-
 services/core/internal/api/envelope.go             |   25 +
 services/core/internal/api/health.go               |   35 +-
 services/core/internal/api/openapi.go              |  533 ++-
 services/core/internal/api/openapi_test.go         |  158 +-
 services/core/internal/api/problem.go              |   25 +-
 services/core/internal/api/route_record.go         |  115 +-
 services/core/internal/api/route_record_test.go    |   53 +
 services/core/internal/audit/audit.go              |   11 +-
 services/core/internal/audit/audit_test.go         |   12 +-
 services/core/internal/audit/postgres_writer.go    |   41 +-
 services/core/internal/authz/capability.go         |    3 +-
 services/core/internal/db/queries.go               |  365 ++
 services/core/internal/db/queries/v2_004_base.sql  |  111 +
 services/core/internal/db/rls_integration_test.go  |  769 +++-
 services/core/internal/db/tenant_context.go        |  105 +-
 services/core/internal/db/tenant_context_test.go   |   50 +
 services/core/internal/httpserver/server.go        | 1407 +++++-
 services/core/internal/httpserver/server_test.go   | 1365 +++++-
 .../core/internal/idempotency/idempotency_test.go  |   56 +
 services/core/internal/idempotency/middleware.go   |   99 +-
 .../core/internal/idempotency/postgres_store.go    |   59 +-
 .../idempotency/postgres_store_integration_test.go |   84 +
 services/core/internal/idempotency/store.go        |   35 +-
 .../jobs/api_contract_snapshot_generate.go         |   12 +
 .../internal/jobs/api_route_registry_reconcile.go  |    3 +
 services/core/internal/jobs/audit_write_health.go  |   95 +
 services/core/internal/jobs/auth_jobs_test.go      |    7 +
 services/core/internal/jobs/idempotency_cleanup.go |   36 +-
 services/core/internal/jobs/jobs_test.go           |  595 ++-
 .../core/internal/jobs/rate_limit_policy_sync.go   |   83 +-
 .../internal/jobs/webhook_dead_letter_alert.go     |  148 +-
 services/core/internal/jobs/worker_context.go      |  205 +-
 services/core/internal/observability/logging.go    |   46 +
 services/core/internal/observability/metrics.go    |   18 +
 .../internal/observability/observability_test.go   |  235 +
 services/core/internal/ratelimit/middleware.go     |   41 +-
 services/core/internal/ratelimit/policy.go         |   35 +
 services/core/internal/ratelimit/ratelimit_test.go |   53 +-
 services/core/internal/webhooks/ingress.go         |  208 +-
 services/core/internal/webhooks/receipt_store.go   |  162 +-
 .../internal/webhooks/receipt_store_postgres.go    |  310 +-
 .../receipt_store_postgres_integration_test.go     |  387 +-
 services/core/internal/webhooks/signature.go       |    2 +-
 services/core/internal/webhooks/webhooks_test.go   |  566 ++-
 .../migrations/202606280001_v2_004_base_tables.sql |   75 +-
 tools/storefront-api-usage/src/cli.mjs             |   44 +-
 .../src/storefront-api-usage.test.mjs              |   82 +
 85 files changed, 28905 insertions(+), 2018 deletions(-)
```

## Verification Command Evidence

Evidence ledger: docs/release/production-readiness/v2-004/evidence/verification-commands.json

| Command | Exit | Result | Summary | Artifacts |
| --- | ---: | --- | --- | --- |
| `corepack pnpm install --frozen-lockfile` | 0 | passed | pnpm lockfile was current; install completed with the lockfile frozen and no dependency resolution changes required. | docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/pnpm-install.log |
| `corepack pnpm db:migration:check --report json` | 0 | passed | Database migration gate passed all V2-004 checks for tenant_id coverage, forced RLS, controlled webhook/rate-policy tables, idempotency cleanup invariants, and BYPASSRLS markers. | services/core/migrations, scripts/repo/db-gate.ts, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/db-migration-check.log |
| `Push-Location services/core; go test ./internal/db -run TestTenantContext -count=1; Pop-Location` | 0 | passed | Tenant context tests passed for SET LOCAL behavior, missing/ambiguous tenant classification, rollback handling, and tenant context helper safety. | services/core/internal/db/tenant_context_test.go, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/go-db-tenant-context.log |
| `$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:55443/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/db -run TestRLS -count=1; Pop-Location` | 0 | passed | Live Postgres RLS tests passed against a disposable Postgres 16.8 Docker container on port 55443 using non-superuser, non-BYPASSRLS zapna_test role. | services/core/internal/db/rls_integration_test.go, services/core/migrations/202606280001_v2_004_base_tables.sql, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/go-db-rls.log |
| `Push-Location services/core; go test ./internal/api ./internal/httpserver ./cmd/core -count=1; Pop-Location` | 0 | passed | API, HTTP server, and cmd/core tests passed for route records, problem envelopes, route authorization/audit behavior, health/readiness/metrics/version/OpenAPI exposure, and service wiring. | services/core/internal/api, services/core/internal/httpserver, services/core/cmd/core, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/go-api-http-core.log |
| `corepack pnpm api:lint --report json` | 0 | passed | API lint passed for V2-004 OpenAPI metadata, route roots, operation IDs, shared problem envelopes, rate-limit metadata, and versioned idempotency scopes. | scripts/repo/api-gate.ts, packages/api-contracts/openapi/storefront-api.v1.openapi.json, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/api-lint.log |
| `corepack pnpm api:generate --report json` | 0 | passed | OpenAPI snapshot, generated TypeScript client, and generated-client manifest were regenerated successfully from the Go emitter. | packages/api-contracts/openapi/storefront-api.v1.openapi.json, packages/api-contracts/openapi/core.v1.json, packages/api-client-ts/src/generated/core.ts, packages/api-client-ts/openapi-client-manifest.json, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/api-generate.log |
| `corepack pnpm api:check-drift --report json` | 0 | passed | Generated OpenAPI snapshots, TypeScript client, and client manifest matched the current Go emitter with no drift. | packages/api-contracts/openapi/storefront-api.v1.openapi.json, packages/api-client-ts/src/generated/core.ts, packages/api-client-ts/openapi-client-manifest.json, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/api-check-drift.log |
| `corepack pnpm api:compat --report json` | 0 | passed | API compatibility gate passed, including old-client compatibility fixtures and no removed/renamed base operations. | packages/api-contracts/openapi/core.v1.json, packages/api-contracts/fixtures/old-client-compatibility.v1.json, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/api-compat.log |
| `corepack pnpm storefront-api:usage --report json` | 0 | passed | Storefront API usage gate passed with no handwritten route/type usage or direct fetch/HTTP-client calls across scanned UI/package surfaces. | tools/storefront-api-usage/src/cli.mjs, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T162920Z-batch1/storefront-api-usage.log |
| `corepack pnpm --filter @zapna/api-client-ts typecheck` | 0 | passed | @zapna/api-client-ts TypeScript typecheck passed with tsc --noEmit. | packages/api-client-ts, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/api-client-typecheck.log |
| `corepack pnpm --filter @zapna/api-client-ts build` | 0 | passed | @zapna/api-client-ts build script passed with tsc --noEmit. | packages/api-client-ts, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/api-client-build.log |
| `Push-Location services/core; go test ./internal/authz ./internal/audit ./internal/idempotency ./internal/pagination ./internal/ratelimit -count=1; Pop-Location` | 0 | passed | Security-control package tests passed for authorization predicates, audit safe diffs, idempotency replay/conflict behavior, cursor signing, and rate-limit problem responses. | services/core/internal/authz, services/core/internal/audit, services/core/internal/idempotency, services/core/internal/pagination, services/core/internal/ratelimit, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/go-security-controls.log |
| `Push-Location services/core; go test ./internal/webhooks ./internal/jobs -count=1; Pop-Location` | 0 | passed | Webhook and worker tests passed for signature-before-parse, spoof rejection, receipt persistence/duplicate/replay behavior, worker tenant derivation, and background job helpers. | services/core/internal/webhooks, services/core/internal/jobs, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/go-webhooks-jobs.log |
| `Push-Location services/core; go test ./internal/observability -count=1; Pop-Location` | 0 | passed | Observability tests passed for structured log scrubbing, metric label validation, trace descriptors, and request_id propagation. | services/core/internal/observability, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/go-observability.log |
| `Push-Location services/core; go test ./...; Pop-Location` | 0 | passed | All services/core Go packages passed from the integrated tree. | services/core, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T163123Z-batch2/go-core-all.log |
| `corepack pnpm repo:typecheck --report json` | 0 | passed | Repository TypeScript typecheck gate passed after V2-004 evidence-path and stamping updates. | tsconfig.base.json, tools, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/repo-typecheck.log |
| `corepack pnpm repo:test:unit --report json` | 0 | passed | Repository unit test gate passed after V2-004 evidence-path and stamping updates: 296 node:test tests passed and zero failed. | scripts/repo, scripts/launch, tools, packages/api-client-ts, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/repo-test-unit.log |
| `corepack pnpm repo:observability -- --spec V2-004 --report json --out docs/release/production-readiness/v2-004/evidence/observability-gate.json` | 0 | passed | V2-004 observability gate passed and wrote current-checkout stamped output to docs/release/production-readiness/v2-004/evidence/observability-gate.json. | docs/release/production-readiness/v2-004/evidence/observability-gate.json, infra/observability/alerts/storefront-api-base.yml, ops/runbooks/storefront-api-base.md, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/repo-observability.log |
| `corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode dashboard --actor-role role:sre_oncall --request-id req_v2_004_dashboard_001` | 1 | failed | Failed: dashboard smoke still requires trusted captured staging export and trusted dashboard query/drill proof; fixture/self-attested evidence is rejected. | docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_dashboard_001.dashboard.json, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/launch-smoke-dashboard.log |
| `corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_004_rollback_001` | 1 | failed | Failed: rollback smoke still requires trusted staging drill evidence with operator/execution metadata and trusted rollback-control proof for route registration, client publication hold, OpenAPI exposure, rate-limit policy, and Razorpay webhook dispatch. | docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_rollback_001.rollback.json, docs/release/production-readiness/v2-004/evidence/rollback-drill.v2-004-staging-candidate-001.json, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/launch-smoke-rollback.log |
| `corepack pnpm repo:release-dry-run -- --spec V2-004 --candidate v2-004-staging-candidate-001 --env staging --report json` | 0 | passed | Release dry-run passed 12 checks, generated current-checkout stamped candidate release manifest, rollback pointer, and a failed pending rollback-drill artifact that keeps production gated until trusted staging proof exists. | docs/release/production-readiness/v2-004/evidence/release-manifest.v2-004-staging-candidate-001.json, docs/release/production-readiness/v2-004/evidence/rollback-pointer.v2-004-staging-candidate-001.json, docs/release/production-readiness/v2-004/evidence/rollback-drill.v2-004-staging-candidate-001.json, docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/repo-release-dry-run.log |

## Review Focus

- Verify tenant-scoped base tables use forced RLS and live Postgres tests prove no-context denial, cross-tenant denial, and no pooled tenant leak.
- Verify route runtime exposes only /health, /readiness, internal /metrics, /v1/version, and controlled /v1/openapi.json for the base scaffold.
- Verify OpenAPI metadata, generated-client drift/compatibility, TypeScript compile, and hardcoded Storefront API usage gates pass.
- Verify object authorization, hidden-object denial, idempotency replay/conflict, audit safe diffs, cursor signing, and rate-limit policy helpers.
- Verify provider webhook signature-before-parse, unresolved receipt persistence, duplicate handling, and worker tenant derivation.
- Verify dashboards cover health, tenant isolation, idempotency, webhooks, audit, rate limits, and generated-client contract signals.
- Verify alert rules have owner, severity, dashboard, runbook, and trusted staging drill evidence.
- Verify rollback controls cover route registration, generated-client publication hold, OpenAPI exposure, rate-limit policy version, provider dispatch gate, and evidence preservation.
- Verify support search allows request_id, safe external references, provider plus provider event id, and generated-client version only.

## Required Independent Reviewer Prompts

Every reviewer must return exactly APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY.

- production-readiness-lead: full V2-004 scaffold scope, all reviewer verdicts, no conditional approvals.
- security-privacy: RLS, tenant context, object authorization, hidden-object denial, audit safe diffs, scrubbed logs/metrics/traces, support search limits.
- sre-release: readiness, metrics exposure, dashboards, alerts, smoke proof, release dry-run, rollback controls, evidence preservation.
- client-platform: OpenAPI metadata, generated-client drift/compatibility, TypeScript compile, hardcoded route gate, publication hold.
- commerce-platform: route records, idempotency, pagination, rate-limit policy, webhook receipt states, worker tenant isolation, base-only rollout.

Reviewer instruction: Your only requirement is production readiness for the declared V2-004 scaffold scope. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.

## Known Production Readiness Gate

- Implementation agents cannot self-approve production readiness.
- V2-004 remains production-enable gated until independent review artifacts exist under docs/release/production-readiness/v2-004/reviews and the production-readiness gate approves them.
