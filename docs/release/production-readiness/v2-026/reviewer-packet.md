# V2-026 Production Readiness Reviewer Packet

Generated: 2026-07-01T23:08:07.996Z
Commit SHA: ac203f90d1158296e08db8dbaae55d352878e254
Evidence Checkout: commit_sha=ac203f90d1158296e08db8dbaae55d352878e254 dirty=true dirty_paths_sha256=sha256:1c1dca3d444bc74e7455cbb12f0b14c0387aa6afdddb79970c01a9f3c8f86a35 dirty_tree_sha256=sha256:59aac0b88bc651176b8ce3ab224fedcf387245e2518f0e154f3b8518c7a66475 dirty_path_count=208

## Implemented Scope

- Full V2-026 auth step-up hardening scope: identity boundary, capability/device posture, phone proof/risk, safe audit events, action registry, target hashing, nonce/token profile, rate limits, Kratos adapter context, auth endpoints, protected-route guard, two-person approval contracts, support recovery contracts, background jobs, client analytics, observability, rollout, and production-readiness evidence.
- V2-026 owns auth hardening only. It does not introduce downstream account deletion, payment-method deletion, data export assembly, payout update, team management, compliance query, QR campaign, BYO-ERP, Frappe, ERPNext, POSNext, or legacy payment-provider runtime behavior.
- Production enablement remains blocked until all V2-026 evidence files, staging drills, and independent review verdicts pass.

## Source Inputs

- Primary spec: specs/V2-026-auth-step-up-hardening.md
- Action registry: specs/_step_up_action_registry.md
- Plan index: docs/plans/V2-026/V2-026-00-plan-index.md
- Slice plans: docs/plans/V2-026/V2-026-01-identity-boundary-authorizer.md through docs/plans/V2-026/V2-026-23-production-readiness-review.md
- Review evidence root: docs/release/production-readiness/v2-026

## Key Evidence Files

- Verification ledger: docs/release/production-readiness/v2-026/evidence/verification-commands.json
- DB gate: docs/release/production-readiness/v2-026/evidence/db-gate.json
- API gate: docs/release/production-readiness/v2-026/evidence/api-gate.json
- Observability gate: docs/release/production-readiness/v2-026/evidence/observability-gate.json
- Security gate: docs/release/production-readiness/v2-026/evidence/security-gate.json
- Provider outage drill: docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json
- Rollback drill: docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json
- Existing staging drills: docs/release/production-readiness/v2-026/evidence/auth-e2e.v2-026-staging-candidate-001.json, docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.v2-026-staging-candidate-001.json, docs/release/production-readiness/v2-026/evidence/step-up-challenge-latency.v2-026-staging-candidate-001.json

## Git Status

```text
## master
 M .gitignore
 M apps/customer-app/package.json
 M apps/picker-app/package.json
 M apps/rider-app/package.json
 M docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.v2-026-staging-candidate-001.json
 M package.json
 M packages/api-client-ts/openapi-client-manifest.json
 M packages/api-client-ts/src/auth-step-up-actions.test.mjs
 M packages/api-client-ts/src/generated/core.ts
 M packages/api-client-ts/src/index.ts
 M packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json
 M packages/api-contracts/openapi/core.v1.json
 M packages/api-contracts/openapi/storefront-api.v1.openapi.json
 M pnpm-lock.yaml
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
 M security/osv-scanner.toml
 M services/core/cmd/core/main.go
 M services/core/cmd/core/main_test.go
 M services/core/go.mod
 M services/core/go.sum
 M services/core/internal/api/health.go
 M services/core/internal/api/openapi.go
 M services/core/internal/api/openapi_test.go
 M services/core/internal/api/problem.go
 M services/core/internal/api/problem_test.go
 M services/core/internal/api/route_record.go
 M services/core/internal/api/route_record_test.go
 M services/core/internal/apiversioning/admin_handlers.go
 M services/core/internal/apiversioning/compatibility.go
 M services/core/internal/apiversioning/eas_rollout.go
 M services/core/internal/apiversioning/metrics_runtime.go
 M services/core/internal/apiversioning/prometheus.go
 M services/core/internal/apiversioning/protected_route_guard.go
 M services/core/internal/apiversioning/protected_route_guard_test.go
 M services/core/internal/authstepup/adapter_context_store.go
 M services/core/internal/authstepup/adapter_context_store_test.go
 M services/core/internal/authstepup/challenge.go
 M services/core/internal/authstepup/challenge_handlers.go
 M services/core/internal/authstepup/challenge_handlers_test.go
 M services/core/internal/authstepup/challenge_store.go
 M services/core/internal/authstepup/challenge_store_test.go
 M services/core/internal/authstepup/challenge_test.go
 M services/core/internal/authstepup/context.go
 M services/core/internal/authstepup/generated_actions.go
 M services/core/internal/authstepup/logout_handlers_test.go
 M services/core/internal/authstepup/otp_contract_test.go
 M services/core/internal/authstepup/otp_handlers.go
 M services/core/internal/authstepup/otp_handlers_test.go
 M services/core/internal/authstepup/otp_store.go
 M services/core/internal/authstepup/otp_store_integration_test.go
 M services/core/internal/authstepup/proof_send_decision.go
 M services/core/internal/authstepup/proof_send_decision_test.go
 M services/core/internal/authstepup/rate_limit.go
 M services/core/internal/authstepup/rate_limit_test.go
 M services/core/internal/authstepup/security_event.go
 M services/core/internal/authstepup/security_event_test.go
 M services/core/internal/authstepup/session_handlers.go
 M services/core/internal/authstepup/session_kratos_http.go
 M services/core/internal/authstepup/session_kratos_http_test.go
 M services/core/internal/authstepup/session_list_test.go
 M services/core/internal/authstepup/session_revoke_test.go
 M services/core/internal/authstepup/session_store.go
 M services/core/internal/authstepup/store_integration_test.go
 M services/core/internal/authstepup/token_signer.go
 M services/core/internal/authstepup/token_verifier.go
 M services/core/internal/db/queries/v2_026_auth_step_up.sql
 M services/core/internal/db/rls_integration_test.go
 M services/core/internal/httpserver/server.go
 M services/core/internal/httpserver/server_test.go
 M services/core/internal/idempotency/middleware.go
 M services/core/internal/jobs/eas_rollout_monitor_store.go
 M services/core/internal/jobs/jobs_test.go
 M services/core/internal/jobs/webhook_dead_letter_alert.go
 M services/core/internal/observability/logging.go
 M services/core/internal/observability/metrics.go
 M services/core/internal/observability/observability_test.go
 M services/core/internal/observability/tracing.go
 M services/core/internal/ratelimit/policy.go
 M services/core/internal/webhooks/ingress.go
 M services/core/internal/webhooks/raw_body.go
 M services/core/internal/webhooks/receipt_store.go
 M services/core/internal/webhooks/receipt_store_postgres.go
 M services/core/internal/webhooks/webhooks_test.go
 M services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql
 M services/core/migrations/202606290056_v2_026_auth_step_up_production_guards.sql
 M specs/V2-026-auth-step-up-hardening.md
 M specs/_feature_flag_registry.md
 M specs/_metric_alert_registry.md
?? .gitleaks.toml
?? apps/customer-app/src/security/
?? apps/customer-web/src/auth/
?? apps/operator-dashboard/src/auth/
?? apps/owner-portal/src/auth/
?? apps/picker-app/src/security/
?? apps/rider-app/src/security/
?? docs/release/production-readiness/v2-026/evidence/api-gate.json
?? docs/release/production-readiness/v2-026/evidence/artifacts/
?? docs/release/production-readiness/v2-026/evidence/auth-e2e.fixture.json
?? docs/release/production-readiness/v2-026/evidence/auth-e2e.v2-026-staging-candidate-001.json
?? docs/release/production-readiness/v2-026/evidence/command-outputs/
?? docs/release/production-readiness/v2-026/evidence/db-gate.json
?? docs/release/production-readiness/v2-026/evidence/observability-gate.json
?? docs/release/production-readiness/v2-026/evidence/provider-outage.fixture.json
?? docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.fixture.json
?? docs/release/production-readiness/v2-026/evidence/rollback-drill.fixture.json
?? docs/release/production-readiness/v2-026/evidence/rollout-flags.fixture.json
?? docs/release/production-readiness/v2-026/evidence/security-gate.json
?? docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json
?? docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json
?? docs/release/production-readiness/v2-026/evidence/verification-commands.json
?? docs/release/production-readiness/v2-026/reviewer-packet.md
?? docs/release/production-readiness/v2-026/reviews/
?? infra/observability/alerts/auth-step-up-alerts.yml
?? infra/observability/auth-step-up-dashboard.grafana.json
?? ops/runbooks/auth-step-up-hardening.md
?? ops/runbooks/auth-support-recovery.md
?? packages/api-client-ts/src/auth-analytics.test.mjs
?? packages/api-client-ts/src/auth-analytics.ts
?? packages/api-client-ts/src/auth-step-up-actions.js
?? packages/api-client-ts/src/auth-step-up-client-security.ts
?? packages/api-contracts/fixtures/v2-026-client-analytics.invalid.json
?? services/core/$out
?? services/core/internal/apiversioning/auth_prometheus_test.go
?? services/core/internal/authstepup/concurrency_test.go
?? services/core/internal/authstepup/e2e_contract_test.go
?? services/core/internal/authstepup/negative_test.go
?? services/core/internal/authstepup/permissions_matrix_test.go
?? services/core/internal/authstepup/proof_evidence_verifier_test.go
?? services/core/internal/authstepup/proof_verify.go
?? services/core/internal/authstepup/proof_verify_test.go
?? services/core/internal/authstepup/protected_route_guard.go
?? services/core/internal/authstepup/protected_route_guard_test.go
?? services/core/internal/authstepup/state_machine.go
?? services/core/internal/authstepup/state_machine_test.go
?? services/core/internal/authstepup/step_up_proof_verifier.go
?? services/core/internal/authstepup/step_up_proof_verifier_integration_test.go
?? services/core/internal/authstepup/support_recovery.go
?? services/core/internal/authstepup/support_recovery_handlers.go
?? services/core/internal/authstepup/support_recovery_handlers_test.go
?? services/core/internal/authstepup/support_recovery_integration_test.go
?? services/core/internal/authstepup/support_recovery_service.go
?? services/core/internal/authstepup/support_recovery_service_test.go
?? services/core/internal/authstepup/support_recovery_store.go
?? services/core/internal/authstepup/support_recovery_store_test.go
?? services/core/internal/authstepup/support_recovery_test.go
?? services/core/internal/authstepup/telemetry.go
?? services/core/internal/authstepup/telemetry_test.go
?? services/core/internal/authstepup/testfixtures/
?? services/core/internal/authstepup/token_consume.go
?? services/core/internal/authstepup/two_person.go
?? services/core/internal/authstepup/two_person_integration_test.go
?? services/core/internal/authstepup/two_person_store.go
?? services/core/internal/authstepup/two_person_test.go
?? services/core/internal/jobs/auth_action_registry_drift_check.go
?? services/core/internal/jobs/auth_identity_adapter_reconcile.go
?? services/core/internal/jobs/auth_jobs_test.go
?? services/core/internal/jobs/auth_phone_risk_refresh.go
?? services/core/internal/jobs/auth_proof_dispatcher.go
?? services/core/internal/jobs/auth_rate_limit_rollup.go
?? services/core/internal/jobs/auth_security_event_export.go
?? services/core/internal/jobs/auth_support_recovery_expiry.go
?? services/core/internal/jobs/auth_two_person_expiry.go
?? services/core/internal/observability/auth_exporter.go
?? services/core/internal/observability/auth_runtime.go
?? services/core/migrations/202606300001_webhook_receipt_empty_event_raw_hash_unique.sql
?? services/core/migrations/202606300002_v2_026_support_recovery_case_projection.sql
```

## V2-026 Changed Files

```text
apps/customer-app/src/security/secure-auth-storage.test.mjs
apps/customer-app/src/security/secure-auth-storage.ts
apps/customer-web/src/auth/step-up-state.test.mjs
apps/customer-web/src/auth/step-up-state.ts
apps/operator-dashboard/src/auth/step-up-state.test.mjs
apps/operator-dashboard/src/auth/step-up-state.ts
apps/owner-portal/src/auth/step-up-state.test.mjs
apps/owner-portal/src/auth/step-up-state.ts
apps/picker-app/src/security/secure-auth-storage.test.mjs
apps/picker-app/src/security/secure-auth-storage.ts
apps/rider-app/src/security/secure-auth-storage.test.mjs
apps/rider-app/src/security/secure-auth-storage.ts
docs/release/production-readiness/v2-026/evidence/api-gate.json
docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-audit-writer.json
docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-kms.json
docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-kratos.json
docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-number-intelligence.json
docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-otp-provider.json
docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-redis.json
docs/release/production-readiness/v2-026/evidence/artifacts/provider-outage-twilio-whatsapp.json
docs/release/production-readiness/v2-026/evidence/artifacts/rollback-auth-account-delete.json
docs/release/production-readiness/v2-026/evidence/artifacts/rollback-auth-payment-method-delete.json
docs/release/production-readiness/v2-026/evidence/artifacts/rollback-auth-payout-config-update.json
docs/release/production-readiness/v2-026/evidence/auth-e2e.fixture.json
docs/release/production-readiness/v2-026/evidence/auth-e2e.v2-026-staging-candidate-001.json
docs/release/production-readiness/v2-026/evidence/command-outputs/01-corepack-enable.log
docs/release/production-readiness/v2-026/evidence/command-outputs/02-pnpm-install.log
docs/release/production-readiness/v2-026/evidence/command-outputs/03-go-test-all.log
docs/release/production-readiness/v2-026/evidence/command-outputs/04-db-migration-check.json
docs/release/production-readiness/v2-026/evidence/command-outputs/05-api-lint.json
docs/release/production-readiness/v2-026/evidence/command-outputs/06-api-generate.json
docs/release/production-readiness/v2-026/evidence/command-outputs/07-api-check-drift.json
docs/release/production-readiness/v2-026/evidence/command-outputs/08-api-compat.json
docs/release/production-readiness/v2-026/evidence/command-outputs/09-storefront-api-usage.json
docs/release/production-readiness/v2-026/evidence/command-outputs/10-observability.json
docs/release/production-readiness/v2-026/evidence/command-outputs/11-security.json
docs/release/production-readiness/v2-026/evidence/command-outputs/12-typecheck.json
docs/release/production-readiness/v2-026/evidence/command-outputs/13-unit-tests.log
docs/release/production-readiness/v2-026/evidence/command-outputs/14-auth-e2e-smoke.json
docs/release/production-readiness/v2-026/evidence/command-outputs/14-provider-outage-smoke.json
docs/release/production-readiness/v2-026/evidence/command-outputs/15-rate-limit-capacity-smoke.json
docs/release/production-readiness/v2-026/evidence/command-outputs/15-rollback-smoke.json
docs/release/production-readiness/v2-026/evidence/db-gate.json
docs/release/production-readiness/v2-026/evidence/observability-gate.json
docs/release/production-readiness/v2-026/evidence/provider-outage.fixture.json
docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.fixture.json
docs/release/production-readiness/v2-026/evidence/rollback-drill.fixture.json
docs/release/production-readiness/v2-026/evidence/rollout-flags.fixture.json
docs/release/production-readiness/v2-026/evidence/security-gate.json
docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json
docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json
docs/release/production-readiness/v2-026/evidence/verification-commands.json
docs/release/production-readiness/v2-026/reviewer-packet.md
docs/release/production-readiness/v2-026/reviews/v2-026-independent-production-readiness-review.md
infra/observability/alerts/auth-step-up-alerts.yml
infra/observability/auth-step-up-dashboard.grafana.json
ops/runbooks/auth-step-up-hardening.md
ops/runbooks/auth-support-recovery.md
packages/api-client-ts/src/auth-analytics.test.mjs
packages/api-client-ts/src/auth-analytics.ts
packages/api-client-ts/src/auth-step-up-actions.js
packages/api-client-ts/src/auth-step-up-client-security.ts
packages/api-contracts/fixtures/v2-026-client-analytics.invalid.json
services/core/internal/authstepup/concurrency_test.go
services/core/internal/authstepup/e2e_contract_test.go
services/core/internal/authstepup/negative_test.go
services/core/internal/authstepup/permissions_matrix_test.go
services/core/internal/authstepup/proof_evidence_verifier_test.go
services/core/internal/authstepup/proof_verify.go
services/core/internal/authstepup/proof_verify_test.go
services/core/internal/authstepup/protected_route_guard.go
services/core/internal/authstepup/protected_route_guard_test.go
services/core/internal/authstepup/state_machine.go
services/core/internal/authstepup/state_machine_test.go
services/core/internal/authstepup/step_up_proof_verifier.go
services/core/internal/authstepup/step_up_proof_verifier_integration_test.go
services/core/internal/authstepup/support_recovery.go
services/core/internal/authstepup/support_recovery_handlers.go
services/core/internal/authstepup/support_recovery_handlers_test.go
services/core/internal/authstepup/support_recovery_integration_test.go
services/core/internal/authstepup/support_recovery_service.go
services/core/internal/authstepup/support_recovery_service_test.go
services/core/internal/authstepup/support_recovery_store.go
services/core/internal/authstepup/support_recovery_store_test.go
services/core/internal/authstepup/support_recovery_test.go
services/core/internal/authstepup/telemetry.go
services/core/internal/authstepup/telemetry_test.go
services/core/internal/authstepup/testfixtures/fixtures.go
services/core/internal/authstepup/token_consume.go
services/core/internal/authstepup/two_person.go
services/core/internal/authstepup/two_person_integration_test.go
services/core/internal/authstepup/two_person_store.go
services/core/internal/authstepup/two_person_test.go
services/core/internal/jobs/auth_action_registry_drift_check.go
services/core/internal/jobs/auth_identity_adapter_reconcile.go
services/core/internal/jobs/auth_jobs_test.go
services/core/internal/jobs/auth_phone_risk_refresh.go
services/core/internal/jobs/auth_proof_dispatcher.go
services/core/internal/jobs/auth_rate_limit_rollup.go
services/core/internal/jobs/auth_security_event_export.go
services/core/internal/jobs/auth_support_recovery_expiry.go
services/core/internal/jobs/auth_two_person_expiry.go
services/core/migrations/202606300001_webhook_receipt_empty_event_raw_hash_unique.sql
services/core/migrations/202606300002_v2_026_support_recovery_case_projection.sql
docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.v2-026-staging-candidate-001.json
packages/api-client-ts/openapi-client-manifest.json
packages/api-client-ts/src/auth-step-up-actions.test.mjs
packages/api-client-ts/src/generated/core.ts
packages/api-client-ts/src/index.ts
packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json
packages/api-contracts/openapi/core.v1.json
packages/api-contracts/openapi/storefront-api.v1.openapi.json
scripts/launch/smoke.test.mjs
scripts/launch/smoke.ts
scripts/repo/api-gate.test.mjs
scripts/repo/api-gate.ts
scripts/repo/db-gate.test.mjs
scripts/repo/db-gate.ts
scripts/repo/observability-gate.ts
scripts/repo/production-readiness-evidence.ts
scripts/repo/production-readiness-gate.ts
scripts/repo/production-readiness-pack.ts
scripts/repo/production-readiness.test.mjs
services/core/cmd/core/main.go
services/core/cmd/core/main_test.go
services/core/internal/api/health.go
services/core/internal/api/openapi.go
services/core/internal/api/openapi_test.go
services/core/internal/api/problem.go
services/core/internal/api/problem_test.go
services/core/internal/api/route_record.go
services/core/internal/api/route_record_test.go
services/core/internal/authstepup/adapter_context_store.go
services/core/internal/authstepup/adapter_context_store_test.go
services/core/internal/authstepup/challenge.go
services/core/internal/authstepup/challenge_handlers.go
services/core/internal/authstepup/challenge_handlers_test.go
services/core/internal/authstepup/challenge_store.go
services/core/internal/authstepup/challenge_store_test.go
services/core/internal/authstepup/challenge_test.go
services/core/internal/authstepup/context.go
services/core/internal/authstepup/generated_actions.go
services/core/internal/authstepup/logout_handlers_test.go
services/core/internal/authstepup/otp_contract_test.go
services/core/internal/authstepup/otp_handlers.go
services/core/internal/authstepup/otp_handlers_test.go
services/core/internal/authstepup/otp_store.go
services/core/internal/authstepup/otp_store_integration_test.go
services/core/internal/authstepup/proof_send_decision.go
services/core/internal/authstepup/proof_send_decision_test.go
services/core/internal/authstepup/rate_limit.go
services/core/internal/authstepup/rate_limit_test.go
services/core/internal/authstepup/security_event.go
services/core/internal/authstepup/security_event_test.go
services/core/internal/authstepup/session_handlers.go
services/core/internal/authstepup/session_kratos_http.go
services/core/internal/authstepup/session_kratos_http_test.go
services/core/internal/authstepup/session_list_test.go
services/core/internal/authstepup/session_revoke_test.go
services/core/internal/authstepup/session_store.go
services/core/internal/authstepup/store_integration_test.go
services/core/internal/authstepup/token_signer.go
services/core/internal/authstepup/token_verifier.go
services/core/internal/db/queries/v2_026_auth_step_up.sql
services/core/internal/db/rls_integration_test.go
services/core/internal/httpserver/server.go
services/core/internal/httpserver/server_test.go
services/core/internal/idempotency/middleware.go
services/core/internal/jobs/eas_rollout_monitor_store.go
services/core/internal/jobs/jobs_test.go
services/core/internal/jobs/webhook_dead_letter_alert.go
services/core/internal/webhooks/ingress.go
services/core/internal/webhooks/raw_body.go
services/core/internal/webhooks/receipt_store.go
services/core/internal/webhooks/receipt_store_postgres.go
services/core/internal/webhooks/webhooks_test.go
services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql
services/core/migrations/202606290056_v2_026_auth_step_up_production_guards.sql
specs/V2-026-auth-step-up-hardening.md
```

## V2-026 Diff Stat

```text
...imit-capacity.v2-026-staging-candidate-001.json |  34 +-
 .../api-client-ts/openapi-client-manifest.json     |   8 +-
 .../src/auth-step-up-actions.test.mjs              | 115 ++++
 packages/api-client-ts/src/generated/core.ts       | 361 +++++++++-
 packages/api-client-ts/src/index.ts                |   2 +
 .../fixtures/v2-026-step-up-actions.valid.json     |   2 +-
 packages/api-contracts/openapi/core.v1.json        | 722 ++++++++++++++++++--
 .../openapi/storefront-api.v1.openapi.json         | 722 ++++++++++++++++++--
 scripts/launch/smoke.test.mjs                      | 496 ++++++++++++++
 scripts/launch/smoke.ts                            | 493 ++++++++++++++
 scripts/repo/api-gate.test.mjs                     | 136 ++++
 scripts/repo/api-gate.ts                           | 226 ++++++-
 scripts/repo/db-gate.test.mjs                      | 243 +++++++
 scripts/repo/db-gate.ts                            | 136 +++-
 scripts/repo/observability-gate.ts                 | 723 ++++++++++++++++++++-
 scripts/repo/production-readiness-evidence.ts      | 106 ++-
 scripts/repo/production-readiness-gate.ts          | 672 ++++++++++++++++++-
 scripts/repo/production-readiness-pack.ts          | 182 +++++-
 scripts/repo/production-readiness.test.mjs         | 667 +++++++++++++++++++
 services/core/cmd/core/main.go                     | 375 +++++++++--
 services/core/cmd/core/main_test.go                | 179 ++++-
 services/core/internal/api/health.go               |   3 +
 services/core/internal/api/openapi.go              | 147 ++++-
 services/core/internal/api/openapi_test.go         |  61 +-
 services/core/internal/api/problem.go              |   1 +
 services/core/internal/api/problem_test.go         |   1 +
 services/core/internal/api/route_record.go         | 125 +++-
 services/core/internal/api/route_record_test.go    |  49 ++
 .../internal/authstepup/adapter_context_store.go   |  52 +-
 .../authstepup/adapter_context_store_test.go       |  44 ++
 services/core/internal/authstepup/challenge.go     | 123 +++-
 .../core/internal/authstepup/challenge_handlers.go |  49 +-
 .../internal/authstepup/challenge_handlers_test.go |  70 +-
 .../core/internal/authstepup/challenge_store.go    | 391 ++++++++++-
 .../internal/authstepup/challenge_store_test.go    | 549 ++++++++++++++++
 .../core/internal/authstepup/challenge_test.go     | 153 +++++
 services/core/internal/authstepup/context.go       |  11 +
 .../core/internal/authstepup/generated_actions.go  |   2 +-
 .../internal/authstepup/logout_handlers_test.go    | 228 ++++++-
 .../core/internal/authstepup/otp_contract_test.go  |  19 +-
 services/core/internal/authstepup/otp_handlers.go  | 136 +++-
 .../core/internal/authstepup/otp_handlers_test.go  | 173 ++++-
 services/core/internal/authstepup/otp_store.go     |  99 ++-
 .../authstepup/otp_store_integration_test.go       | 131 +++-
 .../internal/authstepup/proof_send_decision.go     |   5 +
 .../authstepup/proof_send_decision_test.go         |  18 +
 services/core/internal/authstepup/rate_limit.go    |  46 +-
 .../core/internal/authstepup/rate_limit_test.go    |  62 ++
 .../core/internal/authstepup/security_event.go     |  33 +-
 .../internal/authstepup/security_event_test.go     |  85 +++
 .../core/internal/authstepup/session_handlers.go   | 183 +++++-
 .../internal/authstepup/session_kratos_http.go     | 288 ++++++--
 .../authstepup/session_kratos_http_test.go         | 265 +++++++-
 .../core/internal/authstepup/session_list_test.go  |   3 +-
 .../internal/authstepup/session_revoke_test.go     |   8 +-
 services/core/internal/authstepup/session_store.go |  11 +-
 .../internal/authstepup/store_integration_test.go  |  12 +-
 services/core/internal/authstepup/token_signer.go  |  26 +-
 .../core/internal/authstepup/token_verifier.go     |   7 +-
 .../internal/db/queries/v2_026_auth_step_up.sql    | 186 ++++++
 services/core/internal/db/rls_integration_test.go  |  23 +-
 services/core/internal/httpserver/server.go        | 112 +++-
 services/core/internal/httpserver/server_test.go   | 177 +++++
 services/core/internal/idempotency/middleware.go   |  37 +-
 .../internal/jobs/eas_rollout_monitor_store.go     |  23 +-
 services/core/internal/jobs/jobs_test.go           |   8 +
 .../internal/jobs/webhook_dead_letter_alert.go     |  10 +-
 services/core/internal/webhooks/ingress.go         |  10 +-
 services/core/internal/webhooks/raw_body.go        |  15 +-
 services/core/internal/webhooks/receipt_store.go   |   2 +-
 .../internal/webhooks/receipt_store_postgres.go    |   9 +-
 services/core/internal/webhooks/webhooks_test.go   |  51 ++
 .../202606290053_v2_026_auth_step_up_hardening.sql | 442 +++++++++++++
 ...90056_v2_026_auth_step_up_production_guards.sql |   1 +
 specs/V2-026-auth-step-up-hardening.md             |   2 +-
 75 files changed, 10906 insertions(+), 471 deletions(-)
```

## Verification Command Evidence

Evidence ledger: docs/release/production-readiness/v2-026/evidence/verification-commands.json

| Command | Exit | Result | Summary | Artifacts |
| --- | ---: | --- | --- | --- |
| `corepack enable` | 0 | passed | Command exited 0. | docs/release/production-readiness/v2-026/evidence/command-outputs/01-corepack-enable.log |
| `corepack pnpm install --frozen-lockfile` | 0 | passed | Command exited 0. Last output: Done in 3.6s using pnpm v10.12.1 | docs/release/production-readiness/v2-026/evidence/command-outputs/02-pnpm-install.log |
| `Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | passed | Command exited 0. Last output: ok  	github.com/zapna/core/internal/webhooks	1.946s | docs/release/production-readiness/v2-026/evidence/command-outputs/03-go-test-all.log |
| `corepack pnpm db:migration:check --report json --spec V2-026` | 0 | passed |  status=pass result=passed checks=30 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/04-db-migration-check.json |
| `corepack pnpm api:lint --report json --spec V2-026` | 0 | passed |  status=pass result=passed checks=669 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/05-api-lint.json |
| `corepack pnpm api:generate --report json --spec V2-026` | 0 | passed |  status=pass result=passed checks=1 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/06-api-generate.json |
| `corepack pnpm api:check-drift --report json --spec V2-026` | 0 | passed |  status=pass result=passed checks=8 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/07-api-check-drift.json |
| `corepack pnpm api:compat --report json --spec V2-026` | 0 | passed |  status=pass result=passed checks=3 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/08-api-compat.json |
| `corepack pnpm storefront-api:usage --report json --spec V2-026` | 0 | passed |  status=pass result=passed checks=1 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/09-storefront-api-usage.json |
| `corepack pnpm repo:observability -- --spec V2-026 --report json` | 0 | passed |  status=pass result=passed checks=295 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/10-observability.json |
| `corepack pnpm repo:security -- --spec V2-026 --report json` | 0 | passed |  status=pass result=passed checks=35 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/11-security.json |
| `corepack pnpm repo:typecheck --report json` | 0 | passed |  status=pass result=passed checks=1 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/12-typecheck.json |
| `corepack pnpm repo:test:unit --report json` | 0 | passed | Command exited 0. Last output: # duration_ms 12052.277 | docs/release/production-readiness/v2-026/evidence/command-outputs/13-unit-tests.log |
| `corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-e2e --actor-role role:sre_oncall --request-id req_v2_026_e2e_001` | 0 | passed |  status= result=passed checks=10 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/14-auth-e2e-smoke.json |
| `corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-rate-limit-capacity --actor-role role:sre_oncall --request-id req_v2_026_rate_limit_capacity_001` | 0 | passed |  status= result=passed checks=5 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/15-rate-limit-capacity-smoke.json |
| `corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-provider-outage --actor-role role:sre_oncall --request-id req_v2_026_provider_outage_001` | 0 | passed |  status= result=passed checks=9 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/14-provider-outage-smoke.json |
| `corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-rollback --actor-role role:sre_oncall --request-id req_v2_026_rollback_001` | 0 | passed |  status= result=passed checks=5 failed=0 | docs/release/production-readiness/v2-026/evidence/command-outputs/15-rollback-smoke.json |

## Review Focus

- Security/privacy: no raw OTP, token, phone, Kratos session ID, provider payload, WebAuthn/TOTP secret, IP, cookie, request body, response body, private key, or full address is stored or emitted in forbidden surfaces.
- Authorization: protected auth mutations deny base sessions, shadow-only rows, disabled rows, stale proofs, target mismatches, nonce mismatches, wrong sessions/devices, missing capabilities, unsupported clients, unaudited paths, and unsafe provider states.
- Data protection: DB/RLS evidence covers auth identity, capability, device, proof send, phone risk, security event, action registry, target hash, nonce, challenge, token consume, two-person, support recovery, and background job tables.
- API/client: /v1/auth/* and support recovery contracts have stable problem codes, generated clients, idempotency behavior, and no drift.
- Provider failure behavior: auth-provider-outage staging drill covers OTP provider outage, number-intelligence outage, Twilio WhatsApp fallback unavailable, Kratos outage, audit writer outage, Redis unavailable, and KMS unavailable.
- Rollback/support: auth-rollback staging drill proves disabled action behavior, no downstream mutation, audit/metrics writes, support visibility within five minutes, and same-gate re-enable.
- Support recovery: support-safe views, false-positive phone risk handling, rollback, two-person expiry, and emergency action disable are evidenced without expanding downstream support authority.
- Observability: metrics, logs, traces, dashboards, alerts, runbooks, rollout flags, and audit source-of-truth behavior are evidenced and PII-safe.

## Required Independent Reviewer Prompt

The independent reviewer must record the verdict in docs/release/production-readiness/v2-026/reviews/v2-026-independent-production-readiness-review.md and return exactly APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Conditional approval is BLOCK_NOT_PRODUCTION_READY.

- Full V2-026 scope, all evidence files, and no conditional approval.
- Security/privacy coverage: PII/secret absence, auth fail-closed behavior, RLS, support-safe surfaces, audit payload safety, and provider failure privacy.
- SRE/release coverage: rollout flags, dashboards, alerts, runbooks, staging drills, rollback controls, monitoring, and on-call operation.
- API/generated-client coverage: auth OpenAPI contracts, generated client drift, problem code stability, idempotency, and protected route metadata.
- Mobile/client coverage: client secure storage constraints, typed auth states, analytics safety, and no bypass UI across mobile surfaces.

Reviewer instruction: Your only requirement is production readiness for the declared V2-026 scope. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.

## Known Production Readiness Gate

- Implementation agents cannot self-approve production readiness.
- V2-026 remains production-enable gated until independent review artifacts exist under docs/release/production-readiness/v2-026/reviews and the production-readiness gate approves them.
