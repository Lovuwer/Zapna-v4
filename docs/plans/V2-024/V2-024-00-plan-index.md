# V2-024 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn `docs/specs/V2-024-universal-catalog-data-model.md` into small implementation slices for the Phase 1 one-store catalog, listing, price, stock, publish ledger, checkout snapshot, and operator visibility overlay model.
**Architecture:** V2-024 adds a narrow `services/core/internal/catalog` domain over Postgres tables scoped by tenant, `store_id`, and `outlet_id`. V2-025 approved apply is the only product, price, and stock publish writer; storefront reads, checkout snapshots, and operator overlays re-read the published V2-024 records and never trust uploads, staged rows, AI suggestions, POS files, search projections, or client caches.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, sqlc, goose v3, Postgres 16.8, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, openapi-typescript.

---

## Pull Request Coordination

- Coordination branch: `codex/v2-024-pr`
- Coordination pull request: [Lovuwer/Zapna-v4#1](https://github.com/Lovuwer/Zapna-v4/pull/1)
- All V2-024 implementation and review agents must work on PR #1 by attaching commits, verification evidence, and review notes there unless the user explicitly requests a separate PR.

## Source Inputs

- Primary spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Workflow map: `docs/specs/00-phase1-workflow-map.md`
- Direct upstream specs: `docs/specs/V2-029-upload-service.md`, `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`, and `docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md`
- Foundation plan references: `docs/plans/V2-004`, `docs/plans/V2-026`, `docs/plans/V2-050`, `docs/plans/V2-032`, and `docs/plans/V2-052`
- Legacy reference only: `docs/plans/phase1-stock-import-catalog/V2-024-catalog-model-worktree-plan.md`
- Existing API/runtime roots: `services/core/internal/api`, `services/core/internal/authz`, `services/core/internal/audit`, `services/core/internal/db`, `services/core/internal/httpserver`, `services/core/internal/idempotency`, and `services/core/internal/observability`
- Existing contract and gate roots: `packages/api-contracts/openapi`, `packages/api-client-ts/src/generated`, `scripts/repo/api-gate.ts`, `scripts/repo/db-gate.ts`, `scripts/repo/observability-gate.ts`, `scripts/repo/production-readiness-pack.ts`, and `scripts/repo/production-readiness-gate.ts`

## Mandatory Completion And Review Protocol

- [ ] Use codebase-memory-mcp graph tools before grep/file search for code discovery; run `index_repository` first only if the project index is absent or stale.
- [ ] Use `superpowers:using-git-worktrees` before executing any V2-024 implementation slice; keep each slice in its own isolated worktree and branch with commits scoped to the slice's owned files.
- [ ] Use `superpowers:test-driven-development` for every schema gate, RLS rule, validator, route, idempotency path, audit write, contract change, and observability gate.
- [ ] Use `superpowers:systematic-debugging` before changing code in response to any failed test, migration check, route gate, or production-readiness gate.
- [ ] Use `superpowers:verification-before-completion` before claiming any V2-024 slice, command, gate, review, or acceptance criterion is complete.
- [ ] Use `superpowers:requesting-code-review` after each implementation slice and before production-readiness review.
- [ ] Use `superpowers:zapna-with-tenant` for every catalog table, query, route, worker action, support diagnostic, metric label set, and RLS test.
- [ ] Use `superpowers:zapna-idempotency-pattern` for `/v1/internal/catalog/publish`, `/v1/internal/catalog/listings/{listing_id}/snapshot`, `/v1/operator/catalog/listings/{listing_id}/visibility`, and any repair/replay helper that records state.
- [ ] Use `superpowers:zapna-paise-discipline` for `mrp_paise`, `selling_price_paise`, line snapshot prices, ledger totals, fixtures, logs, and API examples.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for catalog logs, audit payloads, import refs, support diagnostics, release evidence, and reviewer packets.
- [ ] Use `zapna-slice-review-verdict` for independent slice review after implementation verification.
- [ ] Record fresh verification evidence for every completed slice: exact command, exit code, pass/fail summary, and artifact/report path when produced.
- [ ] If a required verification command cannot run, mark the slice `blocked` with the exact missing service, env var, credential, generated artifact, upstream implementation, reviewer verdict, or approval.
- [ ] Implementation agents cannot self-approve production readiness. Final readiness is evaluated only by `docs/plans/V2-024/V2-024-08-production-readiness-review.md`.

## Plan Set

| Status | Plan | Scope |
|---|---|---|
| PLANNED | `V2-024-01-catalog-schema-rls-core-queries.md` | Store, outlet, category, product, listing, stock snapshot, publish ledger, RLS, constraints, sqlc queries, and DB gates. |
| PLANNED | `V2-024-02-domain-validation-and-guards.md` | Domain value types, state machines, paise and quantity discipline, problem codes, guard evaluator, and validator tests. |
| PLANNED | `V2-024-03-published-read-apis.md` | Customer/operator read APIs for categories and listings, Postgres-first filtering, feature guard behavior, and no non-authority reads. |
| PLANNED | `V2-024-04-approved-publish-apply.md` | Internal V2-025 apply lane, idempotency, atomic publish transaction, ledger writes, repair classification, and no direct AI/staged-row publish. |
| PLANNED | `V2-024-05-checkout-snapshot-authority.md` | Internal checkout snapshot API, emergency pause behavior, stale-version rejection, stock availability, and frozen line snapshot output. |
| PLANNED | `V2-024-06-operator-visibility-overlay.md` | Operator hide, unhide, and pause overlays for existing listings with capability checks, idempotency, reason codes, and audit. |
| PLANNED | `V2-024-07-contracts-flags-observability-evidence.md` | OpenAPI and generated client updates, guard registry/gate evidence, observability, release evidence, and reviewer packet. |
| BLOCKED_REVIEW | `V2-024-08-production-readiness-review.md` | Independent readiness review after all earlier slices have fresh verification and no blocking or material findings remain. |

## Append-Only Compatibility And Consumer Prerequisites

Plans 01-08 remain accepted history. The current appended sequence is:

| Order | Plan | Scope |
|---:|---|---|
| 9 | `V2-024-09-catalog-kind-primary-image-compatibility-index.md` | Append-only compatibility index. |
| 10 | `V2-024-10-catalog-kind-primary-image-domain.md` | Catalog-kind and primary-image domain contract. |
| 11 | `V2-024-11-catalog-kind-primary-image-persistence-runtime.md` | Expand-only persistence and deep runtime behavior. |
| 12 | `V2-024-12-catalog-kind-primary-image-v2-050-integration.md` | Serialized V2-050 compatibility integration. |
| 13 | `V2-024-13-catalog-kind-primary-image-evidence-review.md` | Compatibility evidence and independent review. |
| 14 | `V2-024-14-in-process-publish-transaction-seam.md` | Caller-transaction catalog publication seam required by V2-025. |
| 15 | `V2-024-15-in-process-publish-transaction-seam-review.md` | Independent review of Plan 14. |
| 16 | `V2-024-16-transaction-bound-catalog-identity-seam.md` | Explicit existing-identity validation and UUIDv4 `create_new` allocation in the caller transaction. |
| 17 | `V2-024-17-catalog-identity-seam-independent-review.md` | Independent forensic and source-authority review of Plan 16. |
| 18 | `V2-024-18-published-catalog-stock-confirmation-read.md` | Product-owned, tenant-scoped, refresh-safe confirmation read over durable V2-025 apply/run/receipt facts and existing V2-024 published catalog/stock authority. |
| 19 | `V2-024-19-published-catalog-stock-confirmation-read-review.md` | Independent Luna-max slice-scope review of Plan 18. |
| 20 | `V2-024-20-empty-catalog-independent-identity-proof.md` | Sealed transaction-bound proof that a catalog scope is empty plus a resolver entry point for explicit independent create-new rows. |

Plan 16 is an authority correction to Plan 14 Task 4: the publisher's
caller-supplied UUID locks do not define how V2-025 selects or allocates those
UUIDs. Plans 16-17 must merge before V2-025 Plan 08 and before V2-025 Plan 04
starts or resumes. Plan 16 owns one audited, forward-only V2-024 migration for
the catalog receipt identity-set hash; Plan 08 consumes that column and owns
the separate V2-025 binding/allocation schema. Neither plan adds a public API
outside the serialized V2-050 stage.

## Execution Order

- [ ] Start with `V2-024-01-catalog-schema-rls-core-queries.md`; every later slice needs durable IDs, tenant/outlet scope, constraints, and query names.
- [ ] Run `V2-024-02-domain-validation-and-guards.md` after plan 01 defines data shapes and before routes expose those states.
- [ ] Run `V2-024-03-published-read-apis.md` after plan 02 defines problem codes and guard behavior.
- [ ] Run `V2-024-04-approved-publish-apply.md` after plans 01 and 02 define publishable rows, constraints, and ledger persistence.
- [ ] Run `V2-024-05-checkout-snapshot-authority.md` after published reads and apply behavior exist, because snapshot tests need published listing and stock fixtures.
- [ ] Run `V2-024-06-operator-visibility-overlay.md` after snapshot behavior defines which listing states block checkout.
- [ ] Run `V2-024-07-contracts-flags-observability-evidence.md` after route shapes, guard names, metrics, and audit actions are stable.
- [ ] Run `V2-024-08-production-readiness-review.md` only after plans 01 through 07 attach fresh verification evidence and independent slice reviews.
- [ ] Preserve the accepted append-only order through Plans 09-15.
- [ ] Run Plan 16 only from a base containing the reviewed Plan 14 seam.
- [ ] Run Plan 17 against the immutable Plan 16 candidate. V2-025 identity
  persistence/apply remains blocked until Luna and Terra both return
  `APPROVE_SLICE_SCOPE`.
- [ ] Run Plan 18 only after Plans 16-17 and the reviewed V2-025 durable
  run/apply/receipt read contracts are available. It owns only the V2-024
  product read seam; it must not wait on or edit the serialized V2-050
  integration files.
- [ ] Run Plan 19 after Plan 18's focused cloud-worker evidence is fresh. A
  Luna-max `APPROVE_SLICE_SCOPE` is required before V2-013 can consume the
  contract or V2-050 can register the later HTTP/OpenAPI/client operation.
- [ ] Run Plan 20 only for the V2-025 Plan 14 initial-catalog consumer. Its
  sealed proof must be review-clean before the bulk decision command starts;
  it does not reopen the published confirmation or legacy cutover lanes.

## Parallel Agent Split

- [ ] Agent A owns database schema, RLS, sqlc query files, DB gate tests, and migration evidence: plan 01.
- [ ] Agent B owns domain value types, state validators, guard evaluator, problem code constants, and unit tests: plan 02.
- [ ] Agent C owns public read handlers, route wiring, read OpenAPI operations, and published-read route tests: plan 03.
- [ ] Agent D owns internal approved publish apply, idempotency, ledger, repair classification, and publish fixtures: plan 04.
- [ ] Agent E owns checkout snapshot authority, emergency pause, stock availability decisions, and snapshot fixtures: plan 05.
- [ ] Agent F owns operator visibility actions, capability checks, audit payloads, and operator route tests: plan 06.
- [ ] Agent G owns OpenAPI/generated clients, guard registry/gates, observability, release evidence, and reviewer packet: plan 07.
- [ ] Agent H owns the V2-024 product-owned published confirmation read seam,
  exact state/scope/version contract, and focused tests: plan 18. It may not
  edit V2-050 shared route/OpenAPI/client/runtime or V2-013/UI paths.
- [ ] Reviewer agents are independent from implementation agents and receive only the spec excerpt, plan, diff, verification evidence, reviewer packet, and declared scope.
- [ ] A separate Luna-max reviewer owns the immutable Plan 18 verdict and
  evidence packet: plan 19.

## Cross-Plan Rules

- [ ] Use `docs/specs` as the authoritative spec source. Treat root `specs` registry rows that still mention global catalog, global merge, legacy V2 writes, or broad inventory scope as compatibility hazards to reconcile, not patterns to copy.
- [ ] Do not depend on V2-048 feature flag, kill-switch, rollout, SDK, experiment, or cohort scaffolding for Phase 1 V2-024 implementation.
- [ ] Do not implement marketplace/global catalog, global product moderation, global dedup platform, multi-store discovery, live POS/ERP checkout authority, POS writeback, connector marketplace, local-agent integration, Frappe, ERPNext, POSNext, live Tally, ODBC, route optimization, 3PL, GST invoice automation, returns/RTO, wallet, loyalty, promotions, or AI direct publish.
- [ ] Do not implement Meilisearch service behavior under V2-024. Search projections read published V2-024 records and remain non-authoritative.
- [ ] Do not add order lifecycle, payment, reservation, picker assignment, rider assignment, serviceability, or delivery behavior under V2-024.
- [ ] Only V2-025 approved apply can create or update customer-visible product, price, and stock records. Operator overlays can hide, unhide, or pause existing listings only.
- [ ] Store money as integer paise. Store quantities as integers or fixed-scale decimal strings. No float persistence, float JSON contract, or float test fixture is allowed for money or quantity.
- [ ] Preserve `tenant_id`, `store_id`, and `outlet_id` on operational catalog, listing, price, stock, and publish lineage rows. `tenant_id` supports RLS and never replaces store/outlet scope.
- [ ] Catalog guards cannot weaken RLS, tenant/outlet filtering, MRP checks, publish approval, audit, idempotency, or checkout revalidation.
- [ ] Product images may be referenced only through clean V2-029 image upload references; V2-024 does not fetch, scan, enrich, or transform product images.
- [ ] Diagnostics, logs, metrics, release evidence, and reviewer packets contain safe IDs, hashes, counts, enums, and reason codes only. Raw source rows, raw prompts, provider responses, object keys, signed URLs, phone numbers, emails, addresses, payment data, and free-form support notes are forbidden.
- [ ] Rollback for this plan set means disabling default-off catalog guards, preserving published rows and ledgers for repair, and preventing new publish/snapshot/visibility mutations until the incident is resolved.

## Spec Coverage Matrix

| Spec area | Owning plan |
|---|---|
| Store, outlet, category, product, listing, stock snapshot, publish ledger, tenant/store/outlet scope, RLS, paise, quantities, MRP constraint | `V2-024-01-catalog-schema-rls-core-queries.md` |
| Listing and stock state machines, problem codes, guard defaults, no float validators, duplicate identity warnings, no global dedup behavior | `V2-024-02-domain-validation-and-guards.md` |
| `/v1/catalog/categories`, `/v1/catalog/listings`, `/v1/catalog/listings/{listing_id}`, published visible records, search text as DB filtering only | `V2-024-03-published-read-apis.md` |
| `/v1/internal/catalog/publish`, V2-025 approved apply, atomic publish, ledger before/after hashes, row counts, repair classification | `V2-024-04-approved-publish-apply.md` |
| `/v1/internal/catalog/listings/{listing_id}/snapshot`, checkout authority, stale version, hidden/archived/out-of-stock/unknown stock/wrong outlet rejection | `V2-024-05-checkout-snapshot-authority.md` |
| `/v1/operator/catalog/listings/{listing_id}/visibility`, hide/unhide/pause overlays, capability checks, idempotency, reason codes, audit | `V2-024-06-operator-visibility-overlay.md` |
| OpenAPI, generated clients, default-off guards, observability metrics, API/DB/release gates, no forbidden Phase 1 scope evidence | `V2-024-07-contracts-flags-observability-evidence.md` |
| Verification evidence, independent review, rollout/rollback evidence, production readiness verdict | `V2-024-08-production-readiness-review.md` |
| Explicit existing/create-new catalog identity choices, context-cancellable fallible trusted-scope binders, sealed prior-allocation proof, exact relationships/hashes/versions/rename intent, UUIDv4 allocation, apply-time lock/recheck token, NULL-safe V2-024 receipt migration and binding-set hash command/prepared/receipt agreement, no auto-match, same-ID serialization | `V2-024-16-transaction-bound-catalog-identity-seam.md` |
| Independent identity-seam forensic/source-authority verdict | `V2-024-17-catalog-identity-seam-independent-review.md` |
| Tenant-scoped, refresh-safe published catalog/stock confirmation read; durable run/apply/receipt agreement; V2-024 published authority; no ownerless projection hash or second projection | `V2-024-18-published-catalog-stock-confirmation-read.md` |
| Independent confirmation-read scope verdict and focused cloud-worker evidence | `V2-024-19-published-catalog-stock-confirmation-read-review.md` |
| Transaction-bound empty-catalog proof and explicit independent create-new resolver entry point | `V2-024-20-empty-catalog-independent-identity-proof.md` |

## Final Verification For V2-024 Plan Set

Run these after all implementation slices are executed in a fully provisioned local environment:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core; go test ./internal/catalog ./internal/db ./internal/httpserver ./internal/audit ./internal/authz ./internal/idempotency ./internal/observability -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-024
corepack pnpm api:lint --report json --spec V2-024
corepack pnpm api:generate --report json --spec V2-024
corepack pnpm api:check-drift --report json --spec V2-024
corepack pnpm api:compat --report json --spec V2-024
corepack pnpm repo:observability -- --spec V2-024 --report json
corepack pnpm repo:security -- --spec V2-024 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm production-readiness:pack -- --spec V2-024 --out docs/release/production-readiness/v2-024/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-024 --packet docs/release/production-readiness/v2-024/reviewer-packet.md --report json
```

Expected outcome:

- Enabled V2-024 unit, integration, API, DB, observability, security, and release gates exit `0` when required local services are available.
- Commands requiring Postgres, generated clients, V2-025 apply fixtures, dashboards, alert exports, staging rollout evidence, or independent reviewer approval report exact blockers when unavailable.
- No customer checkout authority can be sourced from upload files, staged rows, AI suggestions, POS files, search projections, app caches, support diagnostics, or notification hints.
- Production readiness remains blocked until the independent review in plan 08 returns `APPROVE_PRODUCTION_READY`.

## Acceptance Criteria

- [ ] Every V2-024 spec section maps to at least one owning plan in the coverage matrix.
- [ ] Every implementation plan requires relevant superpowers skills, fresh verification evidence, and independent review discipline.
- [ ] The plan set creates only the one-store Phase 1 catalog/listing/price/stock authority and does not authorize global catalog, POS/ERP, AI direct publish, order, payment, picker, rider, or search-engine implementation scope.
- [ ] Guards, problem codes, table names, and route paths exactly match `docs/specs/V2-024-universal-catalog-data-model.md`.
- [ ] Production readiness remains blocked until fresh evidence and independent review approve the declared V2-024 scope.
- [ ] V2-025 cannot infer or generate V2-024 IDs; it consumes only the
  reviewed Plan 16 resolution persisted under V2-025 Plan 08.
- [ ] Plan 18's confirmation contract is the sole accepted owner for this
  operator read; it is exact-scope, side-effect free, durable-fact based, and
  refresh/version safe, while Plan 19 independently reviews it.
- [ ] Plans 18-19 explicitly exclude V2-050 shared integration, V2-013/UI,
  legacy Plan12B cutover, production rollout, new schema/writers, and any
  second catalog/stock projection.
