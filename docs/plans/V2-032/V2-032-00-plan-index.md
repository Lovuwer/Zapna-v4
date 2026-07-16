# V2-032 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn `docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md` into small guardrail implementation slices that keep Phase 1 stock-import-to-publish authority inside Zapna.
**Architecture:** V2-032 is a guardrail/reference layer, not a BYO ERP platform. The plan creates a tiny source-truth registry, assertion runtime, audit/event record, spec/code gates, safe diagnostics, and independent review evidence on top of the existing V2-004, V2-026, and V2-050 foundations. V2-048 is not a Phase 1 dependency.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, goose v3, sqlc, Postgres 16.8, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, openapi-typescript.

---

## Current Delivery Status

- Plans 01-07 are implemented and merged into `origin/main` through
  `d641d40f9a0a`.
- The historical reviewer artifact records `APPROVE_PRODUCTION_READY`, but it
  predates the current model-orchestration policy and later shared-gate changes.
  Treat it as historical evidence until a fresh current-policy gate and review
  are recorded.
- Downstream Phase 1 specs consume the merged source-truth guardrails. They do
  not create another V2-032 implementation worktree or block product delivery
  on a rewrite of this guardrail provider.

## Source Inputs

- Primary spec: `docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md`
- Workflow map: `docs/specs/00-phase1-workflow-map.md`
- Dependent authority specs: `docs/specs/V2-029-upload-service.md`, `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, `docs/specs/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md`, `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`, and `docs/specs/V2-024-universal-catalog-data-model.md`
- Foundation plan references: `docs/plans/V2-004`, `docs/plans/V2-026`, and `docs/plans/V2-050`
- Existing API/runtime roots: `services/core/internal/api`, `services/core/internal/apiversioning`, `services/core/internal/authz`, `services/core/internal/audit`, `services/core/internal/db`, and `services/core/cmd/core`
- Existing route/server wiring: `services/core/internal/httpserver/server.go`, `services/core/internal/apiversioning/route_scan.go`, `packages/api-contracts/openapi/storefront-api.v1.openapi.json`, and `packages/api-client-ts/src/generated/core.ts`
- Existing domain-guard registry entries must use the V2-032 `source_truth.*` names without consuming V2-048 rollout, SDK, experiment, or kill-switch behavior.
- Existing gates: `scripts/repo/db-gate.ts`, `scripts/repo/api-gate.ts`, `scripts/repo/observability-gate.ts`, `scripts/repo/production-readiness-pack.ts`, and `scripts/repo/production-readiness-gate.ts`

## Mandatory Completion And Review Protocol

- [ ] Use codebase-memory-mcp graph tools before grep/file search for code discovery; run `index_repository` first only if the project index is absent or stale.
- [ ] Use `superpowers:using-git-worktrees` before executing any V2-032 implementation plan; each numbered slice must run in its own isolated worktree and branch with commits scoped to that slice's owned files.
- [ ] Use `superpowers:test-driven-development` for every guardrail behavior, route, gate, migration, and diagnostic response.
- [ ] Use `superpowers:systematic-debugging` before fixing any failed test, gate, or unexpected runtime behavior.
- [ ] Use `superpowers:verification-before-completion` before claiming any V2-032 slice, command, gate, or acceptance criterion is complete.
- [ ] Use `superpowers:requesting-code-review` after each implementation slice and before production readiness.
- [ ] Use `superpowers:zapna-with-tenant` for every store/outlet-scoped guardrail check, event, support diagnostic, and worker assertion.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for events, logs, diagnostics, fixtures, support output, and release evidence.
- [ ] Use `superpowers:zapna-idempotency-pattern` for `POST /v1/internal/source-truth/guardrails/check` because it records assertion evidence.
- [ ] Record fresh verification evidence for every completed slice: exact command, exit code, pass/fail summary, and artifact/report path when produced.
- [ ] If a required verification command cannot run, mark the slice `blocked` with the exact missing service, env var, credential, upstream implementation, reviewer verdict, or tool.
- [ ] Implementation agents cannot self-approve production readiness. Final readiness is evaluated only by `docs/plans/V2-032/V2-032-07-production-readiness-review.md`.

## Execution Order

- [x] Start with `V2-032-01-guardrail-registry-and-spec-lint.md`; it defines the stable states, guardrail codes, and forbidden-scope lint shared by every later slice.
- [x] Run `V2-032-02-source-truth-assertion-runtime.md` after plan 01 defines canonical constants and policy decisions.
- [x] Run `V2-032-03-guardrail-event-store.md` after plan 02 defines assertion result shapes.
- [x] Run `V2-032-04-import-publish-checkout-authority-tests.md` after plans 01 through 03 provide reusable policy, route, and event hooks.
- [x] Run `V2-032-05-emergency-pause-and-diagnostics.md` after the event store exists and after the assertion runtime can distinguish `blocked`, `warned`, and `passed` outcomes.
- [x] Run `V2-032-06-forbidden-scope-negative-evidence.md` after plans 01 through 05 create positive guardrail evidence.
- [x] Run `V2-032-07-production-readiness-review.md` only after all earlier slices attach fresh verification evidence and no forbidden Phase 1 scope remains.

## Parallel Agent Split

- [ ] Agent A owns registry constants, spec lint, forbidden-scope fixtures, and `source-truth:guardrail` gate files: plan 01.
- [ ] Agent B owns Go policy/runtime assertions and the internal check route: plan 02.
- [ ] Agent C owns migration, sqlc queries, store integration tests, and DB gate evidence: plan 03.
- [ ] Agent D owns cross-flow authority fixtures and checkout/publish guardrail tests: plan 04.
- [ ] Agent E owns emergency pause semantics, support diagnostics, safe response shaping, and observability fixtures: plan 05.
- [ ] Agent F owns forbidden-scope negative evidence, reviewer checklist fixtures, and legacy-scope lint: plan 06.
- [ ] Reviewer agents are independent from implementation agents and receive only the spec excerpt, plan, diff, verification evidence, reviewer packet, and declared scope.

## Cross-Plan Rules

- [ ] Do not implement a generic BYO ERP platform, connector marketplace, adapter registry, source certification platform, live POS/ERP transport, live Tally, ODBC, local-agent integration, public ERP endpoint, POS writeback, voucher push, ERP stock mutation, Frappe, ERPNext, POSNext, customer checkout dependency on POS data, AI direct publish, or Phase 2 POS adapter behavior.
- [ ] Do not claim WORM/Object Lock/KMS/sealed-download readiness for V2-029 upload objects under V2-032; that evidence stays gated by V2-052.
- [ ] Do not add product workflow APIs under V2-032. The only planned routes are the internal assertion endpoint and read-only support diagnostics endpoint named by the spec.
- [ ] Do not make uploads, staged rows, Gemini suggestions, POS files, search documents, app caches, or notification hints checkout authority.
- [ ] Keep V2-025 approval and V2-024 apply as the only path to published customer-visible catalog and stock changes.
- [ ] Keep Phase 2 POS adapter/writeback deferred and non-blocking for Phase 1 customer ordering.
- [ ] Emergency pause blocks new upload/parse/map/approve/apply assertions while preserving published reads, existing orders, audit, support diagnostics, and repair paths.
- [ ] Diagnostics and events contain safe references only: no raw stock rows, raw prompts, provider responses, object-store keys, signed URLs, phone numbers, email addresses, addresses, payment data, or free-form customer/support text.
- [ ] Feature flags cannot enable live POS authority, AI publish authority, POS writeback, direct ERP access, auth bypass, RLS bypass, audit bypass, or idempotency bypass.
- [ ] Resolve the active flag namespace to the V2-032 `source_truth.*` names; any older `byo_erp.*` references remain historical, disabled, or tombstoned and cannot be the active V2-032 runtime contract.

## Spec Coverage Matrix

| Spec area | Owning plan |
|---|---|
| Stable guardrail codes, authority states, forbidden Phase 1 scope, reviewer spec checks | `V2-032-01-guardrail-registry-and-spec-lint.md` |
| Internal guardrail assertion model and `/v1/internal/source-truth/guardrails/check` | `V2-032-02-source-truth-assertion-runtime.md` |
| `source_truth_guardrail_event`, safe refs, append-only audit evidence, DB gate | `V2-032-03-guardrail-event-store.md` |
| Evidence that checkout uses V2-024 published records only and pending uploads/staged rows/AI suggestions cannot publish without V2-025 | `V2-032-04-import-publish-checkout-authority-tests.md` |
| `source_truth.import_emergency_pause`, diagnostics flag, read-only support diagnostics, pause failure behavior | `V2-032-05-emergency-pause-and-diagnostics.md` |
| Forbidden-scope negative evidence and reviewer checklist for no live ERP/POS platform leakage | `V2-032-06-forbidden-scope-negative-evidence.md` |
| Verification evidence, reviewer checklist, rollout/rollback evidence, independent production-readiness verdict | `V2-032-07-production-readiness-review.md` |

## Final Verification For V2-032 Plan Set

Run these after implementation plans are executed in a fully provisioned environment:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core; go test ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/api ./internal/authz ./internal/audit ./internal/db ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-032
corepack pnpm repo:spec
corepack pnpm flags:contract
corepack pnpm source-truth:guardrail -- --spec V2-032 --report json
corepack pnpm api:lint --report json --spec V2-032
corepack pnpm api:generate --report json --spec V2-032
corepack pnpm api:check-drift --report json --spec V2-032
corepack pnpm api:compat --report json --spec V2-032
corepack pnpm repo:observability -- --spec V2-032 --report json
corepack pnpm repo:security -- --spec V2-032 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm production-readiness:pack -- --spec V2-032 --out docs/release/production-readiness/v2-032/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-032 --packet docs/release/production-readiness/v2-032/reviewer-packet.md --report json
```

Expected output:

- All commands exit `0` in a fully provisioned environment.
- Commands that require Postgres, generated client artifacts, dashboards, alert exports, or independent reviewer approval identify the exact missing prerequisite when unavailable.
- No customer checkout authority can be sourced from upload files, staged rows, AI suggestions, POS files, search projections, caches, or support diagnostics.
- Production rollout remains gated until a fresh current-policy independent
  review covers the merged implementation and later shared-gate changes and
  returns `APPROVE_PRODUCTION_READY`.

## Acceptance Criteria

- [ ] Every V2-032 spec section maps to at least one owning plan in the coverage matrix.
- [ ] Every implementation plan requires fresh verification evidence and independent review discipline.
- [ ] The plan set creates only guardrail/runtime/diagnostic evidence and does not introduce forbidden Phase 1 ERP/POS platform scope.
- [ ] Historical approval is not reused as current evidence; a fresh
  current-policy gate and independent review must approve the merged checkout
  after later V2-032/shared-gate changes.
