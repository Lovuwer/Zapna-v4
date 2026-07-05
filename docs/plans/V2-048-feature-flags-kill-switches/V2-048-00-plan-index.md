# V2-048 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Split `specs/V2-048-feature-flags-kill-switches-and-a-b-experimentation-framework.md` into small, fast-review implementation slices for the feature flag registry, kill switches, evaluator, SDK parity, release gates, stale hygiene, observability, and disabled experiment scaffolding.
**Architecture:** V2-048 uses Postgres as the source of truth, a Go evaluator under `services/core`, Redis and in-process snapshots as derived caches, generated OpenAPI/TypeScript contracts, and web/Expo SDK consumers under `packages/feature-flags-ts`. Experiment analytics tables and endpoints are planned as guarded scaffolding only; `feature_flags.experiment_logging_enabled` remains default `false` until a future accepted scope enables experiments.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, goose v3, sqlc, Postgres 16.8, Redis, River jobs, OpenTelemetry, Prometheus, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, openapi-typescript, Expo app metadata.

---

## Source Inputs

- Primary spec: `specs/V2-048-feature-flags-kill-switches-and-a-b-experimentation-framework.md`
- Upstream foundation: `specs/V2-004-storefront-api-base-scaffold.md`
- Required peer specs: `specs/V2-026-auth-step-up-hardening.md`, `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`, `specs/V2-051-outbox-event-schema-registry-and-versioning.md`, and `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Existing flag registry input: `specs/_feature_flag_registry.md`
- Existing metric/alert registry input: `specs/_metric_alert_registry.md`
- Existing service root: `services/core`
- Existing contracts and clients: `packages/api-contracts`, `packages/api-client-ts`, and `packages/feature-flags-ts`
- Existing mobile roots: `apps/customer-app`, `apps/picker-app`, and `apps/rider-app`
- Existing gates: `scripts/repo/db-gate.ts`, `scripts/repo/api-gate.ts`, `scripts/repo/observability-gate.ts`, `scripts/repo/production-readiness-pack.ts`, and `scripts/repo/production-readiness-gate.ts`

## Mandatory Completion And Review Protocol

- [ ] Use `superpowers:using-git-worktrees` before executing any V2-048 implementation plan.
- [ ] Use `superpowers:test-driven-development` for every feature, behavior change, verifier, gate, and bug fix.
- [ ] Use `superpowers:verification-before-completion` before claiming any V2-048 slice, command, gate, rollout drill, or acceptance criterion is complete.
- [ ] Use `superpowers:requesting-code-review` after each implementation slice and before production readiness.
- [ ] Use `superpowers:systematic-debugging` before fixing any failed test, gate, drill, or unexpected runtime behavior.
- [ ] Use `superpowers:zapna-with-tenant` for tenant-scoped evaluation, telemetry reads, RLS fixtures, support paths, and background jobs.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for all flag context, logs, audit events, telemetry, experiment events, support status, runbook fixtures, and SDK cache payloads.
- [ ] Use `superpowers:zapna-idempotency-pattern` for every mutating admin endpoint, conversion endpoint, approval decision, emergency disable, stale-finding mutation, runbook command, and job command with replay behavior.
- [ ] Use `expo:native-data-fetching` when implementing Expo SDK network/cache behavior in `apps/customer-app`, `apps/picker-app`, or `apps/rider-app`.
- [ ] Record fresh verification evidence for every completed slice: exact command, exit code, pass/fail summary, and artifact/report path when produced.
- [ ] If a required verification command cannot run, mark the slice `blocked` with the missing service, env var, credential, staging artifact, upstream contract, reviewer verdict, or tool.
- [ ] Implementation agents cannot self-approve production readiness. Final readiness is evaluated only by `docs/plans/V2-048-feature-flags-kill-switches/V2-048-28-production-readiness-review.md`.

## Execution Order

- [ ] Start with `V2-048-01-core-registry-schema.md`; it creates the source-of-truth tables for flags, revisions, rules, approvals, and evaluation logs.
- [ ] Run `V2-048-02-manifest-experiment-stale-schema.md` after plan 01; it adds salt, SDK manifest, disabled experiment scaffolding, rollup, and stale-finding tables.
- [ ] Run `V2-048-03-registry-validation-seed-lint.md` after schema exists; it locks key regex, namespaces, lifecycle dates, core flags, reserved keys, and release-gate lint.
- [ ] Run `V2-048-04-rule-context-validation.md` before evaluator runtime or write APIs accept rule JSON.
- [ ] Run `V2-048-05-deterministic-bucketing-parity.md` before evaluator, SDK, or experiment plan claims parity.
- [ ] Run `V2-048-06-evaluator-snapshot-runtime.md` after rule/context validation and bucketing are stable.
- [ ] Run `V2-048-07-cache-invalidation-propagation.md` after evaluator snapshots exist and before admin activation can claim propagation.
- [ ] Run evaluation API, admin API, approval, emergency, support, permission, and audit slices after plans 01 through 07 define stable data and runtime contracts.
- [ ] Run SDK manifest and SDK slices after API contracts and bucketing vectors are available.
- [ ] Run experiment metric, exposure/conversion, and rollup slices only as disabled scaffolding with production logging blocked by `feature_flags.experiment_logging_enabled = false`.
- [ ] Run event schema, observability, runbook, release gate, generated-client, and staging drill slices after the relevant runtime/API behavior exists.
- [ ] Run `V2-048-28-production-readiness-review.md` only after all earlier slices attach fresh verification evidence and upstream dependency verification is available or explicitly recorded as a production blocker.

## Parallel Agent Split

- [ ] Agent A owns schema, SQLC, migrations, DB gates, seed inventory, key/lifecycle validators, and stale-finding persistence: plans 01, 02, 03, and table portions of 20.
- [ ] Agent B owns evaluator semantics, rule/context validation, deterministic bucketing, snapshots, cache invalidation, and server fail-closed behavior: plans 04, 05, 06, and 07.
- [ ] Agent C owns public evaluation/bootstrap APIs, OpenAPI schemas, generated client drift gates, strict mode, and old-client compatibility: plans 08 and 26.
- [ ] Agent D owns admin mutations, approvals, emergency disable, support status, telemetry reads, idempotency, step-up, and compliance-invariant denial: plans 09, 10, 11, 12, and 13.
- [ ] Agent E owns audit events, V2-051 producer validation, safe diffs, and event-schema lint: plans 14 and 22.
- [ ] Agent F owns SDK manifests, TypeScript SDK, Expo cache behavior, parity packaging, and stale-client 426 handling: plans 15, 16, and 17.
- [ ] Agent G owns disabled experiment scaffolding, exposure/conversion ingestion, metric integrity, rollups, and privacy gates: plans 18, 19, and 20.
- [ ] Agent H owns observability, alerts, dashboards, CLI/runbooks, release-gate lint, staging drills, reviewer packet, and production readiness: plans 21, 23, 24, 25, 27, and 28.
- [ ] Reviewer agents are independent from implementation agents and receive only the spec excerpt, plan, diff, verification evidence, reviewer packet, and declared scope.

## Cross-Plan Rules

- [ ] Do not implement the V2-030 graphical admin UI in V2-048 plans.
- [ ] Do not introduce Frappe, ERPNext, POSNext, or ERP runtime scaffold.
- [ ] Do not introduce external flag-provider runtime dependency for V2-048 MVP.
- [ ] Do not introduce PhonePe-era payment-provider naming; active payment-provider naming follows Razorpay direction.
- [ ] Do not make a TypeScript evaluator authoritative for backend decisions; Go `services/core` remains authoritative.
- [ ] Do not let Redis, SDK manifests, generated clients, Expo bundles, environment variables, or in-memory snapshots become source of truth.
- [ ] Do not expose server-only predicates, server-only values, raw evaluation context, raw actor IDs, raw customer IDs, phone, email, address, exact GPS, payment data, or free-form support/customer text to clients, logs, events, examples, fixtures, or support responses.
- [ ] Do not allow ordinary flag writes to weaken RLS, tenant isolation, audit logging, DPDP erasure obligations, two-person approval, or legally required restricted-SKU enforcement.
- [ ] Keep `feature_flags.experiment_logging_enabled` default `false`; experiment analytics launch remains blocked unless a later accepted ADR or numbered spec reopens scope.
- [ ] Emergency kill switches must disable new unsafe actions without hiding existing orders, recovery actions, support tooling, refunds, audit trails, or manual repair paths.
- [ ] Production enablement remains blocked until upstream dependency verification, OpenAPI/event schema registration, seed inventory lint, SDK parity, runbook drills, and independent production-readiness review pass.

## Downstream Release Gate Consumers

At minimum, the release-gate lint and production-readiness evidence must cover downstream consumers named by V2-048: V2-010, V2-013, V2-015, V2-016, V2-023, V2-030, V2-031, V2-038, V2-039, V2-043, V2-044, V2-045, V2-046, V2-047, V2-049, V2-055, V2-058, V2-060, V2-061, V2-062, and V2-063.

## Spec Coverage Matrix

| Spec area | Owning plan |
|---|---|
| Data model: `feature_flag`, `feature_flag_revision`, `feature_flag_rule`, `feature_flag_approval`, `feature_flag_evaluation_log` | `V2-048-01-core-registry-schema.md` |
| Data model: salt manifest, SDK manifest, experiment metric/exposure/conversion/rollup, stale finding | `V2-048-02-manifest-experiment-stale-schema.md` |
| Flag key regex, namespace allowlist, core/reserved inventory, lifecycle dates, registry lint | `V2-048-03-registry-validation-seed-lint.md` |
| Rule Predicate Schema and Evaluation Context Schema | `V2-048-04-rule-context-validation.md` |
| Deterministic Bucketing, salt lookup, golden vectors, Go/TS/Expo parity | `V2-048-05-deterministic-bucketing-parity.md` |
| Go evaluator runtime, active revision snapshots, fail-closed fallback semantics | `V2-048-06-evaluator-snapshot-runtime.md` |
| Redis/L1 cache, etags, invalidation verification, propagation under 60 seconds | `V2-048-07-cache-invalidation-propagation.md` |
| `/v1/flags/evaluate` and `/v1/flags/bootstrap` | `V2-048-08-evaluate-bootstrap-api.md` |
| Admin list/read/diff plus create definition/revision APIs | `V2-048-09-admin-create-revision-api.md` |
| Approval, activation, pause, archive APIs and state machines | `V2-048-10-approval-activation-pause-archive-api.md` |
| Emergency safe-off API, post-action review, recovery visibility | `V2-048-11-emergency-disable-api.md` |
| Support status and telemetry read APIs | `V2-048-12-support-status-telemetry-api.md` |
| Permissions matrix, step-up, tenant spoof prevention, compliance invariant denial | `V2-048-13-permissions-step-up-compliance-policy.md` |
| Audit events, safe JSON diffs, immutable event handoff | `V2-048-14-audit-events-safe-diff.md` |
| Salt lifecycle, SDK manifest generation, stale-client 426, rollback | `V2-048-15-sdk-manifest-salt-lifecycle.md` |
| TypeScript web SDK APIs and parity consumers | `V2-048-16-typescript-web-sdk.md` |
| Expo SDK cache keys, TTL, focus refresh, stale/default behavior | `V2-048-17-expo-sdk-cache-compatibility.md` |
| Experiment metric contract and disabled launch gates | `V2-048-18-experiment-metric-contract-gates.md` |
| Exposure/conversion ingestion with idempotency, privacy filters, allowlist, dedupe | `V2-048-19-exposure-conversion-ingestion.md` |
| Nightly experiment rollup and metric integrity formulas | `V2-048-20-experiment-rollup-job.md` |
| Monthly stale-flag audit and finding resolution | `V2-048-21-stale-flag-audit.md` |
| V2-051 event schema registration and producer validation | `V2-048-22-event-schema-contracts.md` |
| Metrics, logs, traces, bounded labels, privacy-safe telemetry | `V2-048-23-observability-telemetry.md` |
| Alerts, dashboards, API-only CLI/runbooks | `V2-048-24-alerts-dashboards-runbooks-cli.md` |
| New-surface release manifest and `flag_registry_lint` release gate | `V2-048-25-release-gate-lint-surface-manifest.md` |
| OpenAPI fixtures, generated clients, API gates, old-client compatibility | `V2-048-26-openapi-generated-client-ci.md` |
| Staging E2E drills, rollout order, rollback evidence | `V2-048-27-rollout-staging-drills.md` |
| Acceptance criteria, Definition of Done, reviewer packet, independent verdict | `V2-048-28-production-readiness-review.md` |

## Final Verification For V2-048 Plan Set

Run these after implementation plans are executed in a fully provisioned environment:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-048
corepack pnpm api:lint --report json --spec V2-048
corepack pnpm api:generate --report json --spec V2-048
corepack pnpm api:check-drift --report json --spec V2-048
corepack pnpm api:compat --report json --spec V2-048
corepack pnpm --filter @zapna/feature-flags-ts test
corepack pnpm --filter @zapna/feature-flags-ts typecheck
corepack pnpm repo:observability -- --spec V2-048 --report json
corepack pnpm repo:security -- --spec V2-048 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm launch:smoke -- --spec V2-048 --window v2-048-staging-candidate-001 --env staging --mode flag-rollout --actor-role role:sre_oncall --request-id req_v2_048_rollout_001
corepack pnpm launch:smoke -- --spec V2-048 --window v2-048-staging-candidate-001 --env staging --mode emergency-disable --actor-role role:sre_oncall --request-id req_v2_048_emergency_001
corepack pnpm launch:smoke -- --spec V2-048 --window v2-048-staging-candidate-001 --env staging --mode api-only-runbook --actor-role role:sre_oncall --request-id req_v2_048_runbook_001
corepack pnpm repo:release-dry-run -- --spec V2-048 --candidate v2-048-staging-candidate-001 --env staging --report json
corepack pnpm production-readiness:pack -- --spec V2-048 --out docs/release/production-readiness/v2-048/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-048 --packet docs/release/production-readiness/v2-048/reviewer-packet.md --report json
```

Expected outcome:

- All commands exit `0` in a fully provisioned environment.
- Commands that require Postgres, Redis, staging API pods, step-up, approval registry, event schema registry, dashboard exports, alert exports, CLI runbook artifacts, upstream dependency verification, or independent reviewer approval identify missing prerequisites explicitly when unavailable.
- No server-only flag is exposed to clients, no compliance invariant is weakened by ordinary flag APIs, no experiment logging is production-enabled by default, no stale salt/SDK mismatch can silently bucket clients differently, and no major surface can ship without flag, fallback, owner, lifecycle date, tests, observability, and rollback evidence.
- Production rollout remains gated until the independent review returns `APPROVE_PRODUCTION_READY`.

## Acceptance Criteria

- [ ] Every V2-048 spec section maps to at least one owning plan in the coverage matrix.
- [ ] Every implementation plan requires fresh verification evidence and independent review discipline.
- [ ] Every plan keeps experiment analytics disabled in production unless explicitly reopened by later accepted scope.
- [ ] Production readiness remains blocked until `V2-048-28-production-readiness-review.md` records `APPROVE_PRODUCTION_READY`.
