# V2-024 Contracts Flags Observability Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Finalize V2-024 API contracts, generated clients, default-off catalog guard evidence, observability gates, security checks, release evidence, and reviewer packet.
**Architecture:** This slice reconciles routes and runtime behavior from plans 03 through 06 with V2-050 contract tooling and repo gates. It registers only the five V2-024 catalog guards from the rewritten Phase 1 spec, keeps all guards default-off, and records evidence that no forbidden global catalog, POS/ERP, AI direct publish, search authority, order, payment, picker, or rider scope was added.
**Tech Stack:** Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, openapi-typescript, Go 1.26.4, existing repo gate tooling.

---

## Pull Request Coordination

- Coordination branch: `codex/v2-024-pr`
- Coordination pull request: [Lovuwer/Zapna-v4#1](https://github.com/Lovuwer/Zapna-v4/pull/1)
- All V2-024 implementation and review agents must work on PR #1 by attaching commits, verification evidence, and review notes there unless the user explicitly requests a separate PR.

## Source Inputs

- Primary spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Workflow map: `docs/specs/00-phase1-workflow-map.md`
- Prerequisite plans: `docs/plans/V2-024/V2-024-03-published-read-apis.md`, `docs/plans/V2-024/V2-024-04-approved-publish-apply.md`, `docs/plans/V2-024/V2-024-05-checkout-snapshot-authority.md`, and `docs/plans/V2-024/V2-024-06-operator-visibility-overlay.md`
- Existing contract files: `packages/api-contracts/openapi/core.v1.json`, `packages/api-contracts/openapi/storefront-api.v1.openapi.json`, and `packages/api-client-ts/src/generated/core.ts`
- Existing gate files: `scripts/repo/api-gate.ts`, `scripts/repo/db-gate.ts`, `scripts/repo/observability-gate.ts`, `scripts/repo/production-readiness-pack.ts`, and `scripts/repo/production-readiness-gate.ts`

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant` for API examples, route metadata, metrics, and release evidence.
- [ ] Use `superpowers:zapna-idempotency-pattern` for contract checks on publish, snapshot, and visibility routes.
- [ ] Use `superpowers:zapna-paise-discipline` for OpenAPI schemas, generated client types, examples, and fixtures.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for OpenAPI examples, metrics, logs, release evidence, and reviewer packet content.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for failed API, generated-client, observability, security, or release gates.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `zapna-slice-review-verdict` for independent review.

## Owned Files And Directories

- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify: `packages/api-contracts/openapi/core.v1.compat-baseline.json`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/observability-gate.test.mjs`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Create: `docs/release/production-readiness/v2-024/reviewer-packet.md`

## Tasks

- [ ] Add failing API gate tests that expect exactly these V2-024 routes: `GET /v1/catalog/categories`, `GET /v1/catalog/listings`, `GET /v1/catalog/listings/{listing_id}`, `POST /v1/internal/catalog/publish`, `POST /v1/internal/catalog/listings/{listing_id}/snapshot`, and `POST /v1/operator/catalog/listings/{listing_id}/visibility`.
- [ ] Add failing API gate tests that require stable problem responses for `catalog.listing_not_found`, `catalog.listing_not_published`, `catalog.price_above_mrp`, `catalog.stock_unavailable`, `catalog.stock_unknown`, `catalog.stale_version`, `catalog.wrong_store_or_outlet`, `catalog.publish_not_approved`, and `catalog.feature_disabled`.
- [ ] Add failing API gate tests that require idempotency headers on publish, snapshot, and visibility routes, and reject idempotency headers as required on read-only catalog routes.
- [ ] Add failing contract tests that require integer paise fields and the chosen fixed-scale quantity representation in all schemas and examples.
- [ ] Add failing guard registry/gate checks for exactly these default-off guard names: `catalog.published_reads.enabled`, `catalog.publish_apply.enabled`, `catalog.ordering.enabled`, `catalog.operator_visibility.enabled`, and `catalog.emergency_pause_new_orders`.
- [ ] Add failing gate checks that reject active V2-024 references to old root-registry names such as `catalog.global_merge_enabled`, `catalog.v2_writes_enabled`, `catalog.checkout_snapshot_enabled`, `catalog.inventory_balance_reservable`, or V2-048 rollout/experiment dependencies.
- [ ] Add failing observability gate tests for safe metrics: `catalog_checkout_snapshot_rejections_total`, `catalog_import_apply_failures_total`, `catalog_mrp_violation_total`, `catalog_quantity_precision_rejections_total`, `catalog_rls_denied_total`, and visibility action/audit failure counters with bounded reason-code labels.
- [ ] Add failing production-readiness gate checks that require publish fixtures, checkout snapshot rejection fixtures, operator visibility fixtures, rollback/repair ledger smoke, no non-authority source evidence, route/contract evidence, DB evidence, observability evidence, security evidence, and independent reviewer verdict.
- [ ] Update OpenAPI contracts with route schemas, operation IDs, problem responses, guard annotations, idempotency headers, expected-version fields, paise integers, fixed-scale quantity fields, source import refs, listing/stock versions, and privacy-safe examples.
- [ ] Generate the TypeScript client using existing V2-050 tooling and commit only generated files that correspond to the V2-024 routes.
- [ ] Extend gates so `--spec V2-024` reports JSON evidence for routes, problem codes, idempotency, guards, paise/quantity schemas, no forbidden scope, observability, and release-readiness packet checks.
- [ ] Create `docs/release/production-readiness/v2-024/reviewer-packet.md` with required sections for command output paths generated by the gates, declared scope, out-of-scope list, verification command list, rollback/safe-disable behavior, privacy/security checks, and reviewer verdict field initialized to `BLOCK_NOT_PRODUCTION_READY` until an independent reviewer changes it after evidence is complete.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/api-gate.test.mjs --test-name-pattern "V2-024"
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-024"
node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs --test-name-pattern "V2-024"
corepack pnpm api:generate --report json --spec V2-024
corepack pnpm api:lint --report json --spec V2-024
corepack pnpm api:check-drift --report json --spec V2-024
corepack pnpm api:compat --report json --spec V2-024
corepack pnpm db:migration:check --report json --spec V2-024
corepack pnpm repo:observability -- --spec V2-024 --report json
corepack pnpm repo:security -- --spec V2-024 --report json
corepack pnpm repo:test:unit --report json
corepack pnpm repo:typecheck --report json
corepack pnpm production-readiness:pack -- --spec V2-024 --out docs/release/production-readiness/v2-024/reviewer-packet.md
```

Expected output:

- API gate tests pass for route shapes, problem codes, idempotency headers, paise/quantity schemas, generated client drift, and forbidden-scope denial.
- DB and observability gates report V2-024 evidence with privacy-safe JSON.
- Generated clients are up to date and compatible with V2-050 route/version policy.
- Production-readiness packet is generated but remains blocked until plan 08 records an independent `APPROVE_PRODUCTION_READY` verdict.

## Acceptance Criteria

- [ ] OpenAPI and generated TypeScript clients expose the V2-024 read, publish, snapshot, and visibility routes without parallel clients.
- [ ] V2-024 guard names exactly match the rewritten spec and remain default-off until release evidence is approved.
- [ ] Gates reject old global-catalog flag names, V2-048 rollout dependencies, forbidden Phase 1 POS/ERP scope, AI direct publish, search authority, and float money/quantity schemas.
- [ ] Observability and release evidence contain safe counts, hashes, enums, reason codes, and artifact paths only.
- [ ] Reviewer packet exists and keeps production readiness blocked until independent approval.
