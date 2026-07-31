# V2-004 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn the V2-004 base spec and its explicitly owner-accepted dedicated-migration-authority amendment into small implementation plans that build the Storefront API foundation exactly as specified.
**Architecture:** The work is split by ownership boundary: database/RLS foundation, Go runtime route contract, OpenAPI/generated-client gates, security middleware, webhook/worker boundary, operational readiness, and independent production-readiness review. Each slice owns a disjoint file set and produces fresh verification evidence before the final review.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, goose v3, sqlc, River, Postgres RLS, Redis-compatible rate limiting, Prometheus/OpenTelemetry, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, openapi-typescript.

---

## Source Inputs

- Primary spec: `specs/V2-004-storefront-api-base-scaffold.md`, SHA-256 `9B30B9E1B21E1E9CC89BD330970D891BAAC683A4C033105DB3BC9EE1C1DB36D6`
- Accepted migration-authority amendment: `docs/specs/V2-004-dedicated-migration-authority-amendment.md`, current SHA-256 `A66FB21D1EF3D857E9443016DF9895F11F98C36AF2683A3EC7EFD264EC0314AA`. The hash-specific `project_owner` acceptance is recorded in `docs/specs/V2-004-dedicated-migration-authority-acceptance.json`; the five earlier accepted hashes remain immutable history.
- Upstream baseline plans: `docs/plans/V2-001-00-plan-index.md` through `docs/plans/V2-001-05-production-readiness-review.md`
- Current Go scaffold: `services/core`
- Current API contract packages: `packages/api-contracts` and `packages/api-client-ts`
- Current release evidence tooling: `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`, and `scripts/repo/api-gate.ts`

## Mandatory Completion And Review Protocol

- [x] Every implementation agent must use `superpowers:verification-before-completion` before claiming any V2-004 task, slice, command, or acceptance criterion is complete.
- [x] Fresh verification evidence must record the exact command, exit code, pass/fail summary, and artifact path when a command produces an artifact.
- [x] If a required command cannot run, the slice status is `blocked` with the exact missing tool, environment variable, database service, credential, or dependency.
- [x] Implementation agents cannot self-approve production readiness.
- [x] After all implementation slices are verified, run `docs/plans/V2-004/V2-004-07-production-readiness-review.md`.
- [x] Independent reviewer verdicts are only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; conditional approval is a block.

## Execution Order

- [x] Finish `docs/plans/V2-004/V2-004-01-data-rls-tenant-context.md` first. It creates durable base tables, forced RLS, tenant transaction helpers, and database verification gates.
- [x] Start `docs/plans/V2-004/V2-004-02-core-route-runtime.md` after the current `services/core` scaffold is confirmed. It can proceed in parallel with database work after the route metadata interfaces are agreed.
- [x] Start `docs/plans/V2-004/V2-004-03-openapi-generated-client-gates.md` after route metadata names and base endpoint operation IDs are defined by plan 02.
- [x] Start `docs/plans/V2-004/V2-004-04-security-route-controls.md` after plans 01 and 02 define tenant context, route records, and problem envelopes.
- [x] Start `docs/plans/V2-004/V2-004-05-webhooks-workers.md` after plan 01 creates `api_webhook_receipt`, `idempotency_record`, and `api_audit_log`, and after plan 04 exposes idempotency and audit helpers.
- [x] Start `docs/plans/V2-004/V2-004-06-observability-rollout-rollback.md` once metrics, route records, rate-limit keys, webhook receipt states, and generated-client gates have concrete artifact names.
- [x] Run `docs/plans/V2-004/V2-004-07-production-readiness-review.md` only after every implementation slice has attached fresh verification evidence.
- [x] The project owner explicitly accepted the exact amendment hash above under the recorded sole-owner deviation, and Plans 08/09 established and reviewed the focused migration authority. Any later consumer remains bound to its exact accepted ownership/ACL extension and the V2-004 migration/test seams.
- [ ] Run `V2-004-22-v2-025-approval-evidence-authority.md` before V2-025
  Plan 02. It extends only the existing catalog cutover inventory for the real
  legacy approval-evidence relation and adds the exact prior-cutover adoption
  phase; it creates no product behavior or migration. Its independent reviewer
  is `gpt-5.6-luna` at reasoning effort `max`; do not substitute Terra,
  `codex-auto-review`, or a different Luna effort.

## Parallel Agent Split

- [x] Agent A owns database and RLS files only: `services/core/migrations`, `services/core/internal/db`, `services/core/sqlc.yaml`, and `scripts/repo/db-gate.ts`.
- [x] Agent B owns Go route runtime files only: `services/core/internal/api`, `services/core/internal/httpserver`, `services/core/cmd/core`, and base endpoint tests.
- [x] Agent C owns OpenAPI and generated-client gates only: `scripts/repo/api-gate.ts`, `packages/api-contracts`, `packages/api-client-ts`, generated-client hardcoded-route checks, and API CI wiring.
- [x] Agent D owns route security controls only: authz predicates, tenant resolution, problem envelope integration, idempotency middleware, pagination, and rate-limit runtime helpers.
- [x] Agent E owns webhooks and workers only: `services/core/internal/webhooks`, `services/core/internal/jobs`, River worker registration, webhook receipt state tests, and worker tenant isolation tests.
- [x] Agent F owns observability, runbooks, rollout, rollback, and production-readiness evidence only: `infra/observability`, `ops/runbooks/storefront-api-base.md`, `scripts/launch`, and `docs/release/production-readiness/v2-004`.
- [x] Reviewer agents are independent from implementation agents and receive only the spec excerpt, plan, diff, verification artifacts, and reviewer packet for their assigned review.
- [ ] Agent G alone owns the focused migration-authority follow-up files named by Plan 08; its Plan 09 reviewer is independent and read-only. No product-spec worktree may provision its own migrator or tenant manifest.

## Cross-Plan Rules

- [x] Do not implement catalog, cart, checkout, payments, fulfillment, notifications, uploads, support UI, admin UI business flows, or other downstream product-domain behavior under V2-004.
- [x] Do not introduce Frappe, ERPNext, POSNext, or native ERP runtime scaffold.
- [x] Do not introduce legacy payment-provider naming in new active implementation work.
- [x] All Storefront API business routes must live under `/v1/*`; only `/health`, `/readiness`, and internal `/metrics` are allowed outside `/v1/*`.
- [x] Every route record must declare auth class, tenant source, capability, object predicate, idempotency scope when mutating, rate-limit policy, audit event, stable errors, and generated-client tag before route implementation starts.
- [x] RLS, audit, auth, tenant context, idempotency, object authorization, and permission checks are security invariants and cannot be disabled by ordinary feature flags.
- [x] Provider webhooks use `ProviderSignatureAuth`, ignore bearer authorization as tenant or actor authority, capture raw body before parsing, and never trust provider body/header tenant fields.
- [x] Queue payloads contain source object ids and idempotency references, not trusted tenant authority.
- [x] Generated TypeScript clients are the only supported Storefront API type and URL source for UI consumers.
- [x] Rollback must preserve `api_audit_log`, `idempotency_record`, `api_webhook_receipt`, and rate-limit policy evidence.
- [ ] Interactive request/admin/worker pools remain `NOBYPASSRLS`. Plan 08 adds a `NOLOGIN NOBYPASSRLS` object owner plus the only permitted bypass principal, the one-shot `zapna_core_migrator`; neither role/credential/environment is available to a long-running service. The accepted V2-033 extension is closed to three named relations and fourteen exact regprocedure identities, accepts only the ordered `legacy` → `registry_adoption` → `v2_033_adoption` → `registry_readoption` → `complete` phases, and preserves exact forced-RLS, ACL, policy, trigger, function, and staged-row column-grant contracts. Its sole external dependency authority is owner-only, non-grantable `SELECT` on application-owned, forced-RLS `public.auth_actor_capability` for the closed raw-value security definer; the exact two-policy inventory is attested before/after cutover and in migration snapshots, while runtime and every other principal receive no direct dependency grant. It is not blanket conversion. This foundation contract is necessary but not sufficient for another consumer migration: every consumer still owns an exact per-object ownership/ACL extension and its own live compatibility gate.

## Spec Coverage Matrix

| Spec area | Owning plan |
|---|---|
| FR-003, FR-004, FR-005, base data model, RLS baseline, tenant context rules | `V2-004-01-data-rls-tenant-context.md` |
| FR-001, FR-002, FR-008, FR-010, base endpoints, route record, success/problem envelopes | `V2-004-02-core-route-runtime.md` |
| FR-013, OpenAPI required metadata, generated client publication signal, UI client usage rule | `V2-004-03-openapi-generated-client-gates.md` |
| FR-006, FR-007, FR-009, FR-011, FR-012 route middleware behavior | `V2-004-04-security-route-controls.md` |
| Provider webhook authentication class, webhook receipt state machine, background jobs, worker tenant isolation | `V2-004-05-webhooks-workers.md` |
| Observability, dashboards, alerts, monitoring/support visibility, rollout, rollback controls | `V2-004-06-observability-rollout-rollback.md` |
| Production enablement gate and independent production-readiness decision | `V2-004-07-production-readiness-review.md` |
| DDL and all-tenant data migration over forced RLS, dedicated role/secret separation, transactional coverage, retry, and blocked-startup behavior | `V2-004-08-dedicated-migration-authority.md` and `V2-004-09-dedicated-migration-authority-review.md` |
| Bounded V2-025 approval-evidence ownership/ACL prerequisite | `V2-004-22-v2-025-approval-evidence-authority.md` |

## Final Verification For V2-004 Plan Set

Run these after implementation plans are executed:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core; go test ./...; Pop-Location
corepack pnpm db:migration:check --report json
corepack pnpm api:lint --report json
corepack pnpm api:generate --report json
corepack pnpm api:check-drift --report json
corepack pnpm api:compat --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm repo:observability --report json
corepack pnpm launch:smoke -- --spec V2-004 --report json
corepack pnpm production-readiness:pack -- --spec V2-004 --out docs/release/production-readiness/v2-004/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-004 --packet docs/release/production-readiness/v2-004/reviewer-packet.md --report json
```

Expected outcome:

- All commands exit `0` in a fully provisioned environment.
- Commands that require Postgres, Redis, staging listeners, alert exports, or reviewer approvals must identify missing prerequisites explicitly when those services are absent.
- No generated client drift, missing OpenAPI metadata, missing RLS force setting, unknown rate-limit key, hardcoded Storefront API route string, missing alert runbook, or rollback evidence deletion is allowed.
- Production rollout remains gated until the independent review returns `APPROVE_PRODUCTION_READY`.

## Current Wrap-Up Status

As of 2026-07-02, the V2-004 implementation fixes requested by the independent reviewers are verified locally and in Docker, but production approval remains blocked on trusted staging evidence:

- `docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/summary.json` records the latest broad Docker pass. It used Postgres 16.8, verified `zapna_test rolsuper=false rolbypassrls=false`, ran the live-role DB gate with exit `0` (`39` passed / `0` failed), and ran `go test -tags=integration -p=1 ./internal/db ./internal/webhooks ./internal/idempotency ./internal/jobs ./cmd/core ./internal/httpserver -count=1` with exit `0`.
- Targeted Docker repair evidence also passed in `docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/summary.json` and `docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/summary.json`.
- `docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/summary.json` records the final route-denial audit repair verification. It used Postgres 16.8, verified `zapna_test rolsuper=false rolbypassrls=false`, ran the live-role DB gate with exit `0` (`38` passed / `0` failed), and ran `go test -tags=integration -p=1 ./internal/db -run TestRLSAPIAuditLogAllowsAuditedPlatformDenialInsert -count=1` with exit `0`.
- The latest required-command ledger is `docs/release/production-readiness/v2-004/evidence/verification-commands.json`; its fresh log batch is `docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/run-results.json`.
- `corepack pnpm repo:test:unit` exited `0` with `299` passed / `0` failed tests after the reviewer-fix pass.
- `corepack pnpm repo:observability -- --spec V2-004 --report json --out docs/release/production-readiness/v2-004/evidence/observability-gate.json` exited `0` and stamped the current checkout.
- `corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode dashboard --actor-role role:sre_oncall --request-id req_v2_004_dashboard_001` exited `1` because trusted captured staging dashboard proof is absent.
- `corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_004_rollback_001` exited `1` because trusted staging rollback drill proof is absent.
- `docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T164250Z.json` records `production-readiness:pack` as `fail` only because those two smoke rows are not passed.
- `docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T164309Z.json` records `repo:production-ready` as `fail` with `10` passed / `9` failed checks. Manifest gating and rollback preservation now pass; the remaining failures are trusted staging dashboard smoke, trusted rollback drill, verification coverage for the two failed smoke commands, reviewer attestations that correctly block on missing staging proof, and reviewer-packet checkout binding that cannot refresh while packet generation is blocked.

The plan set remains `BLOCK_NOT_PRODUCTION_READY` until trusted V2-004 staging smoke and rollback drill proof exists. Fixture/self-attested smoke and rollback artifacts do not satisfy the independent production-readiness gate.
