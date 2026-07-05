# V2-050 Production Readiness Reviewer Packet

Generated: 2026-06-29T11:01:57.434Z
Commit SHA: 9bef50feeef63a5db6cd890498258f1ee8063745

## Implemented Scope

- Full V2-050 API versioning, deprecation lifecycle, generated-client, mobile long-tail support, EAS rollout evidence, admin/audit/support operations, observability, sunset telemetry, and rollback readiness.
- V2-050 builds on the V2-004 Storefront API scaffold and does not introduce catalog, cart, checkout, payment, inventory, fulfillment, notification, support-ticket, ERP, Frappe, ERPNext, POSNext, or legacy payment-provider runtime behavior.
- Production enablement remains gated until the independent production-readiness reviewers approve and the post-review production criteria pass.

## Source Inputs

- Primary spec: specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md
- Upstream scaffold: specs/V2-004-storefront-api-base-scaffold.md
- Plan index: docs/plans/V2-050/V2-050-00-plan-index.md
- Slice plans: docs/plans/V2-050/V2-050-01-registry-data-model.md through docs/plans/V2-050/V2-050-08-production-readiness-review.md
- Review evidence root: docs/release/production-readiness/v2-050

## Key Artifacts

- Registry/data model: services/core/migrations/202606280050_v2_050_api_versioning.sql, services/core/migrations/202606290050_v2_050_observation_hll_window_fix.sql, services/core/internal/db/queries/v2_050_api_versioning.sql, services/core/internal/apiversioning
- Route lifecycle/runtime: services/core/internal/api, services/core/internal/httpserver, services/core/internal/apiversioning/lifecycle.go, services/core/internal/apiversioning/protected_route_guard.go
- OpenAPI/generated-client gates: scripts/repo/api-gate.ts, packages/api-contracts/openapi/core.v1.json, packages/api-contracts/openapi/storefront-api.v1.openapi.json, packages/api-client-ts
- Mobile compatibility and app headers: apps/customer-app, apps/picker-app, apps/rider-app, services/core/internal/apiversioning/version_policy_handler.go
- Expo/EAS rollout evidence: scripts/repo/expo-gate.ts, services/core/internal/apiversioning/eas_rollout.go, services/core/internal/jobs/eas_rollout_monitor.go, docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json
- Admin/audit/support: services/core/internal/apiversioning/admin_handlers.go, services/core/internal/apiversioning/support_handler.go, services/core/internal/audit, ops/runbooks/api-versioning.md
- Observability/sunset gates: services/core/internal/observability, services/core/internal/jobs, infra/observability/api-versioning-dashboard.grafana.json, infra/observability/alerts/api-versioning-alerts.yml
- Staging smoke: docs/release/production-readiness/v2-050/evidence/staging-smoke.v2-050-staging-candidate-001.json
- Rollback drill: docs/release/production-readiness/v2-050/evidence/rollback-drill.v2-050-staging-candidate-001.json
- Release manifest: docs/release/production-readiness/v2-050/evidence/release-manifest.v2-050-staging-candidate-001.json
- Rollback pointer: docs/release/production-readiness/v2-050/evidence/rollback-pointer.v2-050-staging-candidate-001.json

## Git Status

```text
## master
 M apps/customer-app/src/app-metadata.ts
 M apps/picker-app/src/app-metadata.ts
 M apps/rider-app/src/app-metadata.ts
 M docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json
 M docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json
 M docs/release/production-readiness/v2-050/evidence/observability-smoke.fixture.json
 M docs/release/production-readiness/v2-050/evidence/release-manifest.v2-050-staging-candidate-001.json
 M docs/release/production-readiness/v2-050/evidence/rollback-drill.fixture.json
 M docs/release/production-readiness/v2-050/evidence/rollback-pointer.v2-050-staging-candidate-001.json
 M docs/release/production-readiness/v2-050/evidence/verification-commands.json
 M docs/release/production-readiness/v2-050/reviewer-packet.md
 M infra/observability/alerts/api-versioning-alerts.yml
 M packages/api-client-ts/src/client.test.mjs
 M packages/api-client-ts/src/client.ts
 M packages/api-client-ts/src/index.ts
 M scripts/repo/expo-gate.test.mjs
 M scripts/repo/observability-gate.test.mjs
 M scripts/repo/observability-gate.ts
 M scripts/repo/production-readiness-evidence.ts
 M scripts/repo/production-readiness-gate.ts
 M scripts/repo/production-readiness-pack.ts
 M scripts/repo/production-readiness.test.mjs
 M scripts/repo/release-dry-run.ts
 M services/core/cmd/core/main.go
 M services/core/cmd/core/main_test.go
 M services/core/internal/apiversioning/admin_handlers.go
 M services/core/internal/apiversioning/admin_handlers_test.go
 M services/core/internal/apiversioning/compatibility.go
 M services/core/internal/apiversioning/compatibility_test.go
 M services/core/internal/apiversioning/eas_rollout.go
 M services/core/internal/apiversioning/eas_rollout_test.go
 M services/core/internal/apiversioning/version_policy_handler.go
 M services/core/internal/httpserver/server.go
 M services/core/internal/httpserver/server_test.go
 M services/core/internal/jobs/api_sunset_gate_evaluate.go
 M services/core/internal/jobs/jobs_test.go
 M services/core/internal/observability/tracing.go
?? services/core/internal/apiversioning/compatibility_state.go
```

## V2-050 Changed Files

```text
services/core/internal/apiversioning/compatibility_state.go
apps/customer-app/src/app-metadata.ts
apps/picker-app/src/app-metadata.ts
apps/rider-app/src/app-metadata.ts
docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json
docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json
docs/release/production-readiness/v2-050/evidence/observability-smoke.fixture.json
docs/release/production-readiness/v2-050/evidence/release-manifest.v2-050-staging-candidate-001.json
docs/release/production-readiness/v2-050/evidence/rollback-drill.fixture.json
docs/release/production-readiness/v2-050/evidence/rollback-pointer.v2-050-staging-candidate-001.json
docs/release/production-readiness/v2-050/evidence/verification-commands.json
docs/release/production-readiness/v2-050/reviewer-packet.md
infra/observability/alerts/api-versioning-alerts.yml
packages/api-client-ts/src/client.test.mjs
packages/api-client-ts/src/client.ts
packages/api-client-ts/src/index.ts
scripts/repo/expo-gate.test.mjs
scripts/repo/observability-gate.test.mjs
scripts/repo/observability-gate.ts
scripts/repo/production-readiness-evidence.ts
scripts/repo/production-readiness-gate.ts
scripts/repo/production-readiness-pack.ts
scripts/repo/production-readiness.test.mjs
scripts/repo/release-dry-run.ts
services/core/cmd/core/main.go
services/core/cmd/core/main_test.go
services/core/internal/apiversioning/admin_handlers.go
services/core/internal/apiversioning/admin_handlers_test.go
services/core/internal/apiversioning/compatibility.go
services/core/internal/apiversioning/compatibility_test.go
services/core/internal/apiversioning/eas_rollout.go
services/core/internal/apiversioning/eas_rollout_test.go
services/core/internal/apiversioning/version_policy_handler.go
services/core/internal/httpserver/server.go
services/core/internal/httpserver/server_test.go
services/core/internal/jobs/api_sunset_gate_evaluate.go
services/core/internal/jobs/jobs_test.go
services/core/internal/observability/tracing.go
```

## V2-050 Diff Stat

```text
apps/customer-app/src/app-metadata.ts              |  23 +-
 apps/picker-app/src/app-metadata.ts                |  23 +-
 apps/rider-app/src/app-metadata.ts                 |  23 +-
 .../v2-050/evidence/eas-rollout.fixture.json       |   2 +-
 .../v2-050/evidence/mobile-release.fixture.json    |   1 +
 .../evidence/observability-smoke.fixture.json      |   2 +-
 ...ease-manifest.v2-050-staging-candidate-001.json |  17 +-
 .../v2-050/evidence/rollback-drill.fixture.json    |   8 +-
 ...lback-pointer.v2-050-staging-candidate-001.json |  18 +-
 .../v2-050/evidence/verification-commands.json     |   1 +
 .../production-readiness/v2-050/reviewer-packet.md | 398 ++++-----------------
 .../observability/alerts/api-versioning-alerts.yml |   4 +-
 packages/api-client-ts/src/client.test.mjs         |  25 ++
 packages/api-client-ts/src/client.ts               |  76 ++++
 packages/api-client-ts/src/index.ts                |   2 +-
 scripts/repo/expo-gate.test.mjs                    |  43 ++-
 scripts/repo/observability-gate.test.mjs           |   4 +-
 scripts/repo/observability-gate.ts                 |   4 +-
 scripts/repo/production-readiness-evidence.ts      |  21 ++
 scripts/repo/production-readiness-gate.ts          | 149 +++++++-
 scripts/repo/production-readiness-pack.ts          |  10 +-
 scripts/repo/production-readiness.test.mjs         | 217 ++++++++++-
 scripts/repo/release-dry-run.ts                    |  35 +-
 services/core/cmd/core/main.go                     | 172 ++++++---
 services/core/cmd/core/main_test.go                |  80 ++++-
 .../core/internal/apiversioning/admin_handlers.go  | 241 +++++++++++--
 .../internal/apiversioning/admin_handlers_test.go  | 184 ++++++++++
 .../core/internal/apiversioning/compatibility.go   |  45 ++-
 .../internal/apiversioning/compatibility_test.go   |  60 ++++
 .../core/internal/apiversioning/eas_rollout.go     | 204 ++++++++++-
 .../internal/apiversioning/eas_rollout_test.go     | 209 +++++++++++
 .../apiversioning/version_policy_handler.go        |   3 +-
 services/core/internal/httpserver/server.go        | 157 ++++++--
 services/core/internal/httpserver/server_test.go   | 185 +++++++++-
 .../core/internal/jobs/api_sunset_gate_evaluate.go |   4 +-
 services/core/internal/jobs/jobs_test.go           |  48 ++-
 services/core/internal/observability/tracing.go    |  70 ++++
 37 files changed, 2226 insertions(+), 542 deletions(-)
```

## Verification Command Evidence

Evidence ledger: docs/release/production-readiness/v2-050/evidence/verification-commands.json

| Command | Exit | Result | Summary | Artifacts |
| --- | ---: | --- | --- | --- |
| `$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code` | 0 | passed | Go test ./... passed for services/core against ZAPNA_TEST_DATABASE_URL. | services/core |
| `corepack pnpm db:migration:check --report json --spec V2-050` | 0 | passed | db:migration:check passed V2-050 migration, RLS, route registry, audit append-only, and EAS evidence checks. | services/core/migrations/202606280050_v2_050_api_versioning.sql, scripts/repo/db-gate.ts |
| `corepack pnpm api:lint --report json --spec V2-050` | 0 | passed | api:lint passed V2-050 OpenAPI route, enum, metadata, and promotion checks in blocking mode. | packages/api-contracts/openapi/storefront-api.v1.openapi.json, docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json |
| `corepack pnpm api:generate --report json` | 0 | passed | api:generate emitted OpenAPI aliases, generated TypeScript client, and client manifest. | packages/api-contracts/openapi/storefront-api.v1.openapi.json, packages/api-client-ts/src/generated/core.ts, packages/api-client-ts/openapi-client-manifest.json |
| `corepack pnpm api:check-drift --report json --spec V2-050` | 0 | passed | api:check-drift confirmed Go-emitted OpenAPI, legacy aliases, generated client, and manifest are current. | packages/api-contracts/openapi, packages/api-client-ts |
| `corepack pnpm api:compat --report json --spec V2-050` | 0 | passed | api:compat passed in blocking mode with additive compatibility classification and frozen old-client generated-client fixtures. | packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json, packages/api-contracts/fixtures/old-client-compatibility.v1.json, docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json |
| `$env:GITHUB_ACTIONS='true'; $env:API_GATE_BASE_REF=(git rev-parse HEAD~1); $env:API_GATE_HEAD_REF='HEAD'; corepack pnpm api:compat --report json --spec V2-050; $code=$LASTEXITCODE; Remove-Item Env:GITHUB_ACTIONS -ErrorAction SilentlyContinue; Remove-Item Env:API_GATE_BASE_REF -ErrorAction SilentlyContinue; Remove-Item Env:API_GATE_HEAD_REF -ErrorAction SilentlyContinue; exit $code` | 0 | passed | api:compat passed with real git-range Api-Change trailer audit from HEAD~1 to HEAD. | packages/api-contracts/openapi/storefront-api.v1.openapi.json, docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json |
| `corepack pnpm storefront-api:usage --report json --spec V2-050` | 0 | passed | storefront-api:usage passed hardcoded usage and client import checks, with frozen old-client fixture evidence exempted from UI usage scanning. | tools/storefront-api-usage/src/cli.mjs, tools/storefront-api-usage/src/storefront-api-usage.test.mjs |
| `corepack pnpm repo:expo -- --spec V2-050 --report json` | 0 | passed | repo:expo passed mobile app source lifecycle checks, EAS profile checks, dry-run scope, and all-surface EAS evidence coverage. | apps/customer-app, apps/picker-app, apps/rider-app, docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json, docs/release/production-readiness/v2-050/evidence/mobile-release.fixture.json |
| `corepack pnpm --filter @zapna/api-client-ts typecheck` | 0 | passed | @zapna/api-client-ts typecheck passed. | packages/api-client-ts |
| `corepack pnpm --filter @zapna/customer-app typecheck` | 0 | passed | @zapna/customer-app typecheck passed. | apps/customer-app |
| `corepack pnpm --filter @zapna/picker-app typecheck` | 0 | passed | @zapna/picker-app typecheck passed. | apps/picker-app |
| `corepack pnpm --filter @zapna/rider-app typecheck` | 0 | passed | @zapna/rider-app typecheck passed. | apps/rider-app |
| `corepack pnpm --filter @zapna/customer-app eas:validate` | 0 | passed | customer-app EAS validation passed. | apps/customer-app/eas.json |
| `corepack pnpm --filter @zapna/picker-app eas:validate` | 0 | passed | picker-app EAS validation passed. | apps/picker-app/eas.json |
| `corepack pnpm --filter @zapna/rider-app eas:validate` | 0 | passed | rider-app EAS validation passed. | apps/rider-app/eas.json |
| `corepack pnpm repo:observability -- --spec V2-050 --report json` | 0 | passed | repo:observability passed dashboard, alert, latency SLO, sunset dashboard contract, smoke, and rollback evidence checks. | infra/observability/api-versioning-dashboard.grafana.json, infra/observability/alerts/api-versioning-alerts.yml, docs/release/production-readiness/v2-050/evidence/observability-smoke.fixture.json |
| `corepack pnpm repo:typecheck --report json` | 0 | passed | repo:typecheck passed repository typecheck gate. | tsconfig.json |
| `corepack pnpm repo:test:unit --report json` | 0 | passed | repo:test:unit passed repository unit tests and gate tests after storefront old-client fixture exemption. | scripts/repo/*.test.mjs, tools/storefront-api-usage/src/storefront-api-usage.test.mjs |
| `corepack pnpm launch:smoke -- --spec V2-050 --window v2-050-staging-candidate-001 --env staging --mode dashboard --actor-role role:sre_oncall --request-id req_v2_050_dashboard_001` | 0 | passed | V2-050 dashboard staging smoke passed. | docs/release/production-readiness/v2-050/evidence/staging-smoke.v2-050-staging-candidate-001.json |
| `corepack pnpm launch:smoke -- --spec V2-050 --window v2-050-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_050_rollback_001` | 0 | passed | V2-050 rollback staging smoke passed. | docs/release/production-readiness/v2-050/evidence/rollback-drill.v2-050-staging-candidate-001.json |
| `node --experimental-strip-types --test scripts/repo/production-readiness.test.mjs` | 0 | passed | production-readiness unit tests passed. | scripts/repo/production-readiness.test.mjs, scripts/repo/production-readiness-gate.ts, scripts/repo/release-dry-run.ts |
| `corepack pnpm repo:release-dry-run -- --spec V2-050 --candidate v2-050-staging-candidate-001 --env staging --report json` | 0 | passed | repo:release-dry-run passed and generated V2-050 release manifest plus rollback pointer. | docs/release/production-readiness/v2-050/evidence/release-manifest.v2-050-staging-candidate-001.json, docs/release/production-readiness/v2-050/evidence/rollback-pointer.v2-050-staging-candidate-001.json |

## Acceptance Checklist And Gate State

- All implementation slices V2-050-01 through V2-050-07 are marked complete in docs/plans/V2-050/V2-050-00-plan-index.md.
- Slice 08 remains open until this packet, release manifest, rollback pointer, production-ready gate, and independent reviews are complete.
- Waiver state: no production-readiness waivers are declared in the V2-050 release manifest.
- Rollback state: rollback pointer preserves route registry rows, audit events, compatibility telemetry, EAS rollout decisions, and generated-client evidence.
- Owner-resolution state: API platform owner and release owner sign-offs are required in the release manifest before the final gate passes.
- Production enablement state: gated until zero blocking-class warnings for five consecutive business days, generated-client diff clean, old-client fixtures passing, flaky warning rate below one percent, and first deprecation uses a non-critical admin/meta route.

## Evidence By Review Lane

- Security/privacy: public response privacy tests, force-upgrade coarse reasons, compatibility aggregate/HLL thresholds, raw install TTL rules, generated-client body logging policy, admin step-up/audit controls, and support-safe blocked-client responses are represented in tests, fixtures, and observability evidence.
- SRE/release: route registry mismatch checks, p95/latency metrics, deprecation audit/reconcile jobs, compatibility aggregate jobs, deadline enforcer, EAS rollout monitor, dashboard export, alert export, staging smoke, rollback drill, release manifest, and rollback pointer are represented.
- API contract/client: namespace convention, forbidden aliases, OpenAPI enum modes, API-change trailer gate, breaking-change gate, old-client fixtures, generated-client drift, deprecation headers, sunset responses, 426 decisions, idempotency replay, and schema-version metadata are represented.
- Mobile platform: customer/picker/rider header capture, version-policy fetch points, protected-call gating, decision-to-message mapping, Expo profiles, runtimeVersion policy, channels, native build rules, staging runtime proof, production rollout evidence, and old-client support windows are represented.
- Support/admin: capability matrix, step-up controls, idempotency, expected version, reason requirements, audit fail-closed behavior, blocked-client support static response, support runbook data minimization, emergency support notes, and no support override are represented.
- Production readiness lead: reviewer verdict set, no blocked implementation slice, warning-mode CI promotion owner sign-offs, production gating criteria, first deprecation scope, and rollback preservation are represented.

## Required Independent Reviewer Prompts

Every reviewer must return exactly APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Conditional approval is BLOCK_NOT_PRODUCTION_READY.

- security-privacy: verify public/mobile/support/admin privacy and step-up/audit behavior for the V2-050 scope.
- sre-release: verify availability behavior, jobs, metrics/logs/traces, dashboards, alerts, smoke, release dry-run, and rollback evidence.
- api-contract-client: verify route namespace rules, OpenAPI/client gates, old-client fixtures, generated client behavior, and rollback evidence.
- mobile-platform: verify mobile headers, policy fetch cadence, protected-call gating, Expo/EAS runtime/channel rules, and mobile support windows.
- support-admin: verify capabilities, mutations, expected-version/idempotency/reason behavior, support runbook privacy, and no support override.
- production-readiness-lead: verify all reviews, owner sign-offs, production-gating criteria, first deprecation scope, and rollback preservation.

Reviewer instruction: Your only requirement is production readiness for the declared V2-050 scope. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.

## Known Production Readiness Gate

- Implementation agents cannot self-approve production readiness.
- V2-050 remains production-enable gated until independent review artifacts exist under docs/release/production-readiness/v2-050/reviews and the production-readiness gate approves them.
