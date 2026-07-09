# V2-024 Operator Visibility Overlay Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the operator visibility overlay route that hides, unhides, or pauses existing published listings without changing product identity, price, or stock.
**Architecture:** `/v1/operator/catalog/listings/{listing_id}/visibility` is a narrow post-publish mutation lane. It requires default-off guard enablement, V2-026 capability checks, idempotency, tenant/outlet scope, reason codes, audit, and strict action validation so operator overlays cannot bypass V2-025 approved publish authority.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, V2-026 authz/capability foundation, V2-004 audit and idempotency foundations.

---

## Pull Request Coordination

- Coordination branch: `codex/v2-024-pr`
- Coordination pull request: [Lovuwer/Zapna-v4#1](https://github.com/Lovuwer/Zapna-v4/pull/1)
- All V2-024 implementation and review agents must work on PR #1 by attaching commits, verification evidence, and review notes there unless the user explicitly requests a separate PR.

## Source Inputs

- Primary spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Required sections: API Contract, Roles And Capabilities, Catalog Guards, State Machine, Definition Of Done
- Prerequisite plans: `docs/plans/V2-024/V2-024-01-catalog-schema-rls-core-queries.md`, `docs/plans/V2-024/V2-024-02-domain-validation-and-guards.md`, and `docs/plans/V2-024/V2-024-05-checkout-snapshot-authority.md`
- Existing packages to inspect first: `services/core/internal/authz`, `services/core/internal/audit`, `services/core/internal/idempotency`, and `services/core/internal/authstepup`

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for visibility action replay behavior.
- [ ] Use `superpowers:zapna-paise-discipline` to prove overlay responses never alter paise fields.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for audit payloads, reason codes, fixtures, logs, and support evidence.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for failed visibility, capability, idempotency, or audit tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/catalog/visibility.go`
- Create: `services/core/internal/catalog/visibility_test.go`
- Create: `services/core/internal/catalog/visibility_models.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/authz`
- Modify: `services/core/internal/audit`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `packages/api-contracts/openapi/core.v1.json`

## Tasks

- [ ] Add failing route tests for `POST /v1/operator/catalog/listings/{listing_id}/visibility` requiring `catalog.operator_visibility.enabled`; disabled guard returns `catalog.feature_disabled`.
- [ ] Add failing tests proving the route requires idempotency key, request hash match on replay, and completed-response replay for duplicate visibility requests.
- [ ] Add failing tests proving the route requires a V2-026 capability appropriate to hide, unhide, or pause listing visibility for the current tenant/store/outlet.
- [ ] Add failing tests proving missing listing returns `catalog.listing_not_found`, wrong tenant/store/outlet returns `catalog.wrong_store_or_outlet`, archived listing cannot be unhidden, and stale expected listing version returns `catalog.stale_version`.
- [ ] Add failing tests proving allowed actions are exactly `hide`, `unhide`, and `pause`.
- [ ] Add failing tests proving overlay action cannot create products, create listings, change `mrp_paise`, change `selling_price_paise`, change stock quantity, change source import lineage, change product image reference, or bypass V2-025 approved publish.
- [ ] Add failing tests proving `hide` moves a published listing to hidden, `unhide` restores a hidden listing to published only when product/category/price constraints still pass, and `pause` blocks ordering without deleting customer-readable catalog evidence.
- [ ] Add failing tests proving audit writes contain actor hash/ref, tenant/store/outlet refs, listing ref, previous status, new status, action, reason code, idempotency key hash, and request/correlation ids only.
- [ ] Implement request model with action, reason code, expected version, tenant/store/outlet context, and idempotency metadata.
- [ ] Implement response model with listing id, previous status, new status, version, source import run id, and audit event ref.
- [ ] Register the operator route under `/v1/operator/catalog/listings/{listing_id}/visibility` using V2-050 route recording conventions.
- [ ] Add safe metrics for visibility action attempts, denials, and audit-write failures with reason-code labels only.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/catalog ./internal/authz ./internal/audit ./internal/idempotency -run "TestVisibility|TestCatalogVisibility|TestCatalogAudit" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-024
corepack pnpm repo:observability -- --spec V2-024 --report json
```

Expected output:

- Visibility tests pass for guard behavior, capability checks, idempotency, allowed actions, stale versions, wrong outlet, immutable product/price/stock fields, and audit payload shape.
- API lint reports the operator visibility route with idempotency header, capability annotations, and problem responses.
- Observability gate reports safe visibility metrics without raw names, phone numbers, emails, addresses, payment data, raw support text, or source row payloads.

## Acceptance Criteria

- [ ] Operators can hide, unhide, or pause existing listings only when the guard and capability checks pass.
- [ ] Operator overlays are idempotent, audited, reason-coded, tenant/outlet-scoped, and expected-version protected.
- [ ] Operator overlays cannot create products/listings, change price, change stock, change product image references, or bypass V2-025 approved publish.
- [ ] Audit and metrics output are privacy-safe and use opaque IDs, hashes, enums, counts, and reason codes only.
