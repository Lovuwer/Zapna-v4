# V2-051 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn `specs/V2-051-outbox-event-schema-registry-and-versioning.md` into small, fast-review implementation slices for the V2-051 Can Do Now subset only.
**Architecture:** V2-051 is planned as a default-off event foundation: schema/metadata source files, JSON Schema validation, generated registry drift checks, Postgres registry/outbox/DLQ/replay tables, publisher validation, disabled dispatcher/replay scaffolding, and fail-closed flag references. Exact MVP event payload activation, production dispatch, production replay, retention purge, and production readiness remain blocked until their owner decisions and dependencies land.
**Tech Stack:** Go 1.26.4, Postgres 16.8, goose v3, sqlc, pgx v5, JSON Schema Draft 2020-12, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Ajv, santhosh-tekuri/jsonschema, Prometheus/OpenTelemetry.

---

## Worktree Rule

- [ ] All implementation and review agents must work strictly in `C:\Users\Joel\.config\superpowers\worktrees\Zapna v3\V2-051`.
- [ ] Do not implement V2-051 from `C:\Users\Joel\Documents\Zapna v3`.
- [ ] Do not touch unrelated dirty files in any other worktree.
- [ ] Run `git status --short` before editing, before staging, and before handing off review.

## Source Inputs

- Primary spec: `specs/V2-051-outbox-event-schema-registry-and-versioning.md`
- Existing registries: `specs/_event_schema_registry.md`, `specs/_feature_flag_registry.md`, and `specs/_metric_alert_registry.md`
- Upstream foundations: `specs/V2-004-storefront-api-base-scaffold.md`, `specs/V2-026-auth-step-up-hardening.md`, `specs/V2-048-feature-flags-kill-switches-and-a-b-experimentation-framework.md`, and `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Future production dependency: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Existing service root: `services/core`
- Existing contract package roots: `contracts`, `packages/api-contracts`, and `packages/api-client-ts`
- Existing release and gate tooling: `scripts/repo/db-gate.ts`, `scripts/repo/api-gate.ts`, `scripts/repo/observability-gate.ts`, `scripts/repo/production-readiness-pack.ts`, and `scripts/repo/production-readiness-gate.ts`

## Can Do Now Scope

- [ ] Event schema registry mechanics.
- [ ] Event metadata files and blocked MVP event identity records.
- [ ] JSON Schema validation and deterministic generated registry checks.
- [ ] Outbox, delivery, partition lease, dead-letter, replay request, publish rejection, and archive manifest tables.
- [ ] Publisher validation helper in validate-only/default-deny mode.
- [ ] DLQ/replay data model and idempotency model.
- [ ] Delivery materializer and dispatcher scaffolding disabled by default.
- [ ] V2-048 flag keys referenced but fail-closed until V2-048 lands.

## Explicitly Disabled Or Blocked

- [ ] `BD-051-001` blocks activation of `order.created`, `order.confirmed`, `order.cancelled`, `payment.captured`, `payment.refunded`, `delivery.rider-assigned`, `delivery.delivered`, and `notification.dispatched`.
- [ ] V2-048 blocks runtime dispatcher leasing, replay execution, dual-publish rollout, catalog generation runtime, and runtime flag changes. Until V2-048 lands, these paths must resolve disabled.
- [ ] V2-052 blocks production purge, retention shortening, destructive overwrite, and archive lifecycle deletion. These paths must fail closed with `EVENT_RETENTION_GATE_BLOCKED`.
- [ ] Production enablement blocks production event activation, production dispatcher/replay enablement, tenant rollout, and production readiness approval.

## Mandatory Completion And Review Protocol

- [ ] Use `superpowers:using-git-worktrees` before executing any V2-051 implementation plan.
- [ ] Use `superpowers:test-driven-development` for every feature, behavior change, bug fix, verifier, and gate.
- [ ] Use `superpowers:verification-before-completion` before claiming any V2-051 slice, command, gate, or acceptance criterion is complete.
- [ ] Use `superpowers:systematic-debugging` before fixing any failed test, gate, migration, or unexpected runtime behavior.
- [ ] Use `superpowers:requesting-code-review` after each implementation slice and before moving to production readiness.
- [ ] Use `superpowers:zapna-with-tenant` for tenant-scoped Postgres access, RLS policy design, workers, replay, DLQ, and support/admin read paths.
- [ ] Use `superpowers:zapna-idempotency-pattern` for publisher de-dupe, delivery idempotency, replay requests, and dead-letter acknowledgement.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for schema metadata, payload validation, audit events, logs, metrics, traces, support summaries, fixtures, and generated catalogs.
- [ ] Use `codex-security:security-diff-scan` before final readiness review if any implementation touches auth, replay, audit, RLS, or payload validation.
- [ ] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [ ] If a required verification command cannot run, mark the slice `blocked` with the missing tool, service, env var, credential, approval, staging artifact, or reviewer verdict.
- [ ] Implementation agents cannot self-approve production readiness.
- [ ] Independent reviewer verdicts are only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; conditional approval is a block.

## Plan Status Index

| Plan | Scope | Status while V2-048 is in progress |
|---|---|---|
| `V2-051-01-registry-source-layout-and-meta-validator.md` | `contracts/events` source tree, envelope schema, metadata schema | Enabled now |
| `V2-051-02-schema-validation-generated-registry-drift.md` | `events:validate`, `events:generate`, `events:compatibility`, generated registry/catalog | Enabled now |
| `V2-051-03-mvp-owner-gate-draft-only-stubs.md` | Eight MVP event identity records, owner gate, no active payloads | Enabled now; activation blocked by `BD-051-001` |
| `V2-051-04-core-outbox-expand-migration-rls.md` | Registry, consumer contract, outbox, delivery, partition lease, DLQ, replay, rejection tables | Enabled now |
| `V2-051-05-publisher-validation-rejection-evidence.md` | Publisher helper, validation, de-dupe, rejection audit and metrics | Enabled now in validate-only/default-deny mode |
| `V2-051-06-dlq-replay-request-state-model.md` | DLQ acknowledgement and replay request model | Data/model enabled; execution disabled until V2-048 plus V2-026 controls |
| `V2-051-07-dispatcher-materializer-default-off.md` | Delivery materializer, dispatcher skeleton, partition lease behavior | Scaffold enabled; runtime dispatch disabled until V2-048 |
| `V2-051-08-fail-closed-flags-observability-review.md` | Fail-closed flag adapter, metrics, runbooks, reviewer packet, production-readiness review | Evidence scaffolding enabled; production approval disabled until blockers resolve |

## Execution Order

- [ ] Complete plan 01 first so source paths and metadata shape are stable.
- [ ] Complete plan 02 before database sync or publisher work.
- [ ] Complete plan 03 before allowing any MVP event identity into generated output.
- [ ] Complete plan 04 before publisher, materializer, dispatcher, or replay stores write rows.
- [ ] Complete plan 05 after registry and outbox tables exist.
- [ ] Complete plan 06 after DLQ/replay tables and idempotency scopes exist.
- [ ] Complete plan 07 after registry/outbox stores exist.
- [ ] Complete plan 08 last.

## Parallel Agent Split

- [ ] Agent A owns contract source and generated artifacts only: `contracts/events`, `packages/api-contracts/events`, and `scripts/repo/events-*`.
- [ ] Agent B owns database and query files only: `services/core/migrations`, `services/core/internal/db/queries`, `services/core/sqlc.yaml`, and `scripts/repo/db-gate.ts`.
- [ ] Agent C owns Go registry, publisher, DLQ, replay, and outbox packages only: `services/core/internal/events` and `services/core/internal/outbox`.
- [ ] Agent D owns worker scaffolding only: `services/core/internal/jobs` disabled materializer/dispatcher/replay jobs and job tests.
- [ ] Agent E owns API/admin read models only: `services/core/internal/api`, `services/core/internal/httpserver`, `packages/api-contracts`, and `packages/api-client-ts`.
- [ ] Agent F owns observability, runbooks, and release evidence only: `infra/observability`, `ops/runbooks`, `scripts/repo/observability-gate.ts`, and `docs/release/production-readiness/v2-051`.
- [ ] Reviewer agents are independent from implementation agents and receive only the spec excerpt, plan, diff, verification evidence, reviewer packet, and declared scope.

## Cross-Plan Rules

- [ ] Do not implement order, payment, delivery, notification, catalog, checkout, inventory, ERP, or support-ticket product behavior under V2-051.
- [ ] Do not infer payload schemas from event names.
- [ ] Do not activate generic object schemas, catch-all schemas, or ownerless schemas.
- [ ] Do not introduce Kafka, Pulsar, NATS, CloudEvents as source of truth, a general event bus, or workflow-engine replacement behavior.
- [ ] Do not introduce Frappe, ERPNext, POSNext, or native ERP runtime scaffold.
- [ ] Do not introduce legacy payment-provider naming.
- [ ] Do not allow wildcard, range, or `latest` consumer version acceptance.
- [ ] Do not store raw event payloads in logs, metrics, traces, audit rows, dead-letter summaries, support views, or generated catalog examples.
- [ ] Do not let ordinary feature flags bypass RLS, tenant context, audit, idempotency, PII policy, schema validation, or replay authorization.
- [ ] Feature flags named by this plan are referenced only through a fail-closed adapter until V2-048 lands.
- [ ] Production rollout remains gated until independent review returns `APPROVE_PRODUCTION_READY`.

## Spec Coverage Matrix

| Spec area | Owning plan |
|---|---|
| FR-001, FR-002 source layout, envelope schema, metadata schema | `V2-051-01-registry-source-layout-and-meta-validator.md` |
| JSON Schema validation, generated registry/catalog, generated drift | `V2-051-02-schema-validation-generated-registry-drift.md` |
| FR-004 metadata fields, Initial MVP Event Versions, MVP Payload Contract Gate, `BD-051-001` | `V2-051-03-mvp-owner-gate-draft-only-stubs.md` |
| `event_schema_registry`, `event_consumer_contract`, `outbox_event`, `outbox_delivery`, `outbox_partition_lease`, `outbox_dead_letter`, `outbox_replay_request`, `outbox_publish_rejection`, `outbox_archive_manifest` | `V2-051-04-core-outbox-expand-migration-rls.md` |
| FR-006, FR-007, FR-010 publisher validation, publish de-dupe, rejection rows, audit/metrics | `V2-051-05-publisher-validation-rejection-evidence.md` |
| FR-011, FR-012, DLQ acknowledgement, replay request idempotency, replay disabled behavior | `V2-051-06-dlq-replay-request-state-model.md` |
| FR-009, FR-013, delivery materializer, disabled dispatcher, partition lease safety | `V2-051-07-dispatcher-materializer-default-off.md` |
| V2-048 flag references, observability, runbooks, rollout/rollback, independent production readiness | `V2-051-08-fail-closed-flags-observability-review.md` |

## Final Verification For V2-051 Plan Set

Run after implementation plans are executed in a fully provisioned environment:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
corepack pnpm events:validate -- --spec V2-051 --report json
corepack pnpm events:generate -- --spec V2-051 --report json
corepack pnpm events:compatibility -- --spec V2-051 --report json
corepack pnpm db:migration:check --report json --spec V2-051
Push-Location services/core; go test ./internal/events ./internal/outbox ./internal/jobs ./internal/httpserver -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-051 --report json
corepack pnpm repo:security -- --spec V2-051 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm production-readiness:pack -- --spec V2-051 --out docs/release/production-readiness/v2-051/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-051 --packet docs/release/production-readiness/v2-051/reviewer-packet.md --report json
```

Expected outcome:

- Can Do Now verification commands exit `0` when their implementation lands.
- Commands that require V2-048 flag runtime, V2-052 retention approval, `BD-051-001` payload owner evidence, staging dispatcher activation, or independent reviewer approval identify those exact blockers.
- Dispatcher and replay runtime tests prove the default path is disabled and fail-closed without V2-048.
- Production readiness remains `BLOCK_NOT_PRODUCTION_READY` until V2-048, V2-052, and `BD-051-001` blockers are resolved.

## Acceptance Criteria

- [ ] Every V2-051 Can Do Now item maps to at least one plan in this index.
- [ ] Every plan owns a narrow file set and can be code reviewed quickly.
- [ ] Every plan requires useful skills, fresh verification evidence, and independent review discipline.
- [ ] The index clearly marks which slices are disabled while V2-048 is being completed.
- [ ] Production readiness cannot be approved by the implementation agent.
