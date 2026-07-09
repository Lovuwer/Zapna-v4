# V2-024 Checkout Snapshot Authority Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the internal checkout snapshot API that freezes authoritative V2-024 listing, price, stock, version, and source-import facts for order services.
**Architecture:** `/v1/internal/catalog/listings/{listing_id}/snapshot` re-reads published V2-024 Postgres records inside tenant/outlet context, verifies guard and stock availability, and returns a safe immutable line snapshot. It does not create orders, reserve stock, take payment, assign picker/rider work, or trust search/client/source-file state.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, V2-004 idempotency foundation, V2-024 catalog domain validators.

---

## Pull Request Coordination

- Coordination branch: `codex/v2-024-pr`
- Coordination pull request: [Lovuwer/Zapna-v4#1](https://github.com/Lovuwer/Zapna-v4/pull/1)
- All V2-024 implementation and review agents must work on PR #1 by attaching commits, verification evidence, and review notes there unless the user explicitly requests a separate PR.

## Source Inputs

- Primary spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Required sections: API Contract, Stable Problem Codes, Catalog Guards, State Machine, Thought Experiments, Verification Evidence
- Prerequisite plans: `docs/plans/V2-024/V2-024-01-catalog-schema-rls-core-queries.md`, `docs/plans/V2-024/V2-024-02-domain-validation-and-guards.md`, `docs/plans/V2-024/V2-024-03-published-read-apis.md`, and `docs/plans/V2-024/V2-024-04-approved-publish-apply.md`
- Downstream reference only: V2-003 consumes snapshots and owns orders/reservations outside this plan.

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for snapshot request/replay behavior.
- [ ] Use `superpowers:zapna-paise-discipline` for snapshot prices and fixtures.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for request logs, snapshot evidence, metrics, and reviewer packets.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for failed snapshot, stock, idempotency, or route tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/catalog/snapshot.go`
- Create: `services/core/internal/catalog/snapshot_test.go`
- Create: `services/core/internal/catalog/snapshot_models.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `packages/api-contracts/openapi/core.v1.json`

## Tasks

- [ ] Add failing route tests for `POST /v1/internal/catalog/listings/{listing_id}/snapshot` requiring `catalog.ordering.enabled`; disabled guard returns `catalog.feature_disabled`.
- [ ] Add failing tests proving `catalog.emergency_pause_new_orders` blocks new snapshots while published catalog read handlers remain usable.
- [ ] Add failing tests proving the route requires idempotency key, request hash match on replay, and completed-response replay for duplicate snapshot requests.
- [ ] Add failing tests proving missing listing returns `catalog.listing_not_found`, non-published/hidden/archived listing returns `catalog.listing_not_published`, wrong tenant/store/outlet returns `catalog.wrong_store_or_outlet`, stale expected listing or stock version returns `catalog.stale_version`, price above MRP returns `catalog.price_above_mrp`, unknown stock returns `catalog.stock_unknown`, unavailable stock returns `catalog.stock_unavailable`, and quantity above available returns `catalog.stock_unavailable`.
- [ ] Add failing tests proving checkout snapshot accepts only `listing.status = published`, `product.status = published`, `is_orderable = true`, valid paise price/MRP, valid quantity, and stock state that permits the requested quantity.
- [ ] Add failing tests proving snapshots re-read V2-024 Postgres authority and reject stale search results, client carts, upload rows, staged rows, AI suggestions, POS files, or cached listing values.
- [ ] Implement request model with listing id, expected listing version, expected stock version, requested quantity, tenant/store/outlet context, and idempotency metadata.
- [ ] Implement response model with listing id, product id, category id, display name, brand, pack size, unit of measure, barcode/local SKU when safe, image upload id, `mrp_paise`, `selling_price_paise`, quantity representation, listing version, stock version, stock state, source import refs, and snapshot hash.
- [ ] Keep the response free of order id, payment id, reservation id, picker assignment, rider assignment, customer address, phone number, and raw source data.
- [ ] Register the internal route under `/v1/internal/catalog/listings/{listing_id}/snapshot` using V2-050 route recording conventions.
- [ ] Add safe metrics for snapshot attempts and rejections with reason-code labels that avoid high-cardinality IDs.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/catalog ./internal/idempotency ./internal/observability -run "TestSnapshot|TestCatalogSnapshot|TestOrderingPause" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-024
corepack pnpm repo:observability -- --spec V2-024 --report json
```

Expected output:

- Snapshot tests pass for guard behavior, emergency pause, idempotency, stale versions, hidden/archived listings, stock states, quantity checks, wrong store/outlet, and non-authority source rejection.
- API lint reports the internal snapshot route with idempotency header, expected-version fields, and problem responses.
- Observability gate reports safe snapshot rejection metrics without listing IDs, product names, source row text, phone numbers, emails, addresses, or payment data.

## Acceptance Criteria

- [ ] Checkout snapshots are created only from current V2-024 published records.
- [ ] Snapshot creation is guarded, tenant/outlet-scoped, idempotent, and fail-closed on stale version or unavailable stock.
- [ ] Emergency pause blocks new snapshots while preserving catalog reads and existing order visibility.
- [ ] Snapshot output freezes listing, product, price, stock, version, and source import refs only.
- [ ] V2-024 does not implement order lifecycle, payment, reservation, picker assignment, rider assignment, or serviceability behavior.
