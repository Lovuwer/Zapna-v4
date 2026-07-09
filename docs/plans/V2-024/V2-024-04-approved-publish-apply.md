# V2-024 Approved Publish Apply Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the internal V2-024 publish apply lane that lets V2-025 approved rows atomically create or update published product, category, listing, price, stock, and publish ledger records.
**Architecture:** `/v1/internal/catalog/publish` is a narrow internal route used by the V2-025 publish worker. It requires default-off guard enablement, tenant/outlet context, idempotency, approved V2-025 evidence, domain validation, one transaction for publish changes, and a durable ledger with before/after hashes and repair classification.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, V2-004 idempotency foundation, V2-026 protected action/capability foundation.

---

## Pull Request Coordination

- Coordination branch: `codex/v2-024-pr`
- Coordination pull request: [Lovuwer/Zapna-v4#1](https://github.com/Lovuwer/Zapna-v4/pull/1)
- All V2-024 implementation and review agents must work on PR #1 by attaching commits, verification evidence, and review notes there unless the user explicitly requests a separate PR.

## Source Inputs

- Primary spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Upstream publish spec: `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`
- Guardrail reference: `docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md`
- Prerequisite plans: `docs/plans/V2-024/V2-024-01-catalog-schema-rls-core-queries.md` and `docs/plans/V2-024/V2-024-02-domain-validation-and-guards.md`
- Existing packages to inspect first: `services/core/internal/idempotency`, `services/core/internal/authz`, `services/core/internal/audit`, and `services/core/internal/sourcetruth`

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for the publish route and replay behavior.
- [ ] Use `superpowers:zapna-paise-discipline` for publish price fixtures, request shapes, and ledger summaries.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for request logs, audit payloads, ledger payloads, and release evidence.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for failed publish, idempotency, ledger, or transaction tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/catalog/publish.go`
- Create: `services/core/internal/catalog/publish_test.go`
- Create: `services/core/internal/catalog/postgres_store.go`
- Create: `services/core/internal/catalog/publish_models.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/problem.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `packages/api-contracts/openapi/core.v1.json`

## Tasks

- [ ] Add failing route tests for `POST /v1/internal/catalog/publish` requiring `catalog.publish_apply.enabled`; disabled guard returns `catalog.feature_disabled`.
- [ ] Add failing tests proving the route requires an idempotency key, stable idempotency scope, request hash match on replay, and completed-response replay for duplicate requests.
- [ ] Add failing tests proving tenant/store/outlet context is required and wrong store/outlet input returns `catalog.wrong_store_or_outlet`.
- [ ] Add failing tests proving missing or unapproved V2-025 apply evidence returns `catalog.publish_not_approved`.
- [ ] Add failing tests for approved create/update/hide/unhide fixture rows covering category, product, listing, price, stock snapshot, source import lineage, versions, and row counts.
- [ ] Add failing tests for price above MRP returning `catalog.price_above_mrp`, invalid quantity returning a safe validation problem, unsafe image reference rejection, duplicate barcode/local SKU warning persistence, and no float money or quantity.
- [ ] Add failing tests proving source files, staged rows, Gemini suggestions, search projections, POS files, and client caches cannot call this route directly or become publish authority without V2-025 approved apply evidence.
- [ ] Add failing tests proving publish runs in one transaction where the database can guarantee it; any simulated partial failure rolls back visible changes or records `repair_required` without exposing half-applied customer reads.
- [ ] Implement request and response models with `source_import_run_id`, approved row summary, preview hash or approved evidence hash, actor refs, idempotency metadata, row counts, before/after hashes, and safe warnings.
- [ ] Implement publish orchestration that validates every approved row before writing, then upserts category/product/listing/stock records, increments visible versions on visible changes, writes the ledger, and commits once.
- [ ] Write `catalog_publish_ledger` rows with before/after hashes, approved row count, created/updated counts, actor, approved actor, idempotency hash, and rollback/repair classification.
- [ ] Add audit writes for publish accepted, publish rejected, and publish repair-required outcomes using safe IDs, hashes, row counts, and reason codes only.
- [ ] Register the internal route under `/v1/internal/catalog/publish` using V2-050 route recording conventions.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/catalog ./internal/idempotency ./internal/audit -run "TestPublish|TestCatalogPublish|TestIdempotency" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-024
corepack pnpm db:migration:check --report json --spec V2-024
```

Expected output:

- Publish route tests pass for guard, tenant/outlet context, idempotency, V2-025 approval evidence, row validation, transaction behavior, ledger writes, and safe audit payloads.
- API lint reports `/v1/internal/catalog/publish` with required idempotency header and problem responses.
- DB gate reports `catalog_publish_ledger` lineage and repair classification fields as present.
- If V2-025 approved apply fixtures are not available, the slice is blocked with the exact missing fixture or contract artifact.

## Acceptance Criteria

- [ ] Only V2-025 approved apply evidence can publish product, price, and stock records.
- [ ] Publish writes are tenant/store/outlet-scoped, idempotent, audited, and guarded by `catalog.publish_apply.enabled`.
- [ ] Publish applies category, product, listing, price, and stock updates atomically and records `catalog_publish_ledger`.
- [ ] Source files, staged rows, AI suggestions, POS files, search projections, and caches cannot publish directly.
- [ ] Half-applied imports are blocked from customer reads or recorded as repair-required evidence with safe hashes and counts.
