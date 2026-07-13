# V2-024 Domain Validation And Guards Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Define the V2-024 catalog domain types, state validators, problem codes, guard evaluator, paise helpers, quantity helpers, and no-forbidden-scope validation behavior.
**Architecture:** `services/core/internal/catalog` owns pure Go domain decisions before handlers and stores perform side effects. Validators return stable problem codes and safe warnings so publish, read, snapshot, and visibility flows share identical state, price, stock, and tenant/outlet rules.
**Tech Stack:** Go 1.26.4, existing V2-004 tenant context conventions, existing V2-026 capability vocabulary, existing V2-050 route/problem conventions.

---

## Pull Request Coordination

- Coordination branch: `codex/v2-024-pr`
- Coordination pull request: [Lovuwer/Zapna-v4#1](https://github.com/Lovuwer/Zapna-v4/pull/1)
- All V2-024 implementation and review agents must work on PR #1 by attaching commits, verification evidence, and review notes there unless the user explicitly requests a separate PR.

## Source Inputs

- Primary spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Required sections: Phase 1 Scope, Stable Problem Codes, Catalog Guards, State Machine, Thought Experiments, Definition Of Done
- Schema plan: `docs/plans/V2-024/V2-024-01-catalog-schema-rls-core-queries.md`
- Guardrail reference: `docs/plans/V2-032`
- Existing packages to inspect first: `services/core/internal/api`, `services/core/internal/authz`, `services/core/internal/idempotency`, and `services/core/internal/sourcetruth`

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-paise-discipline`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for validator errors, warnings, test fixtures, logs, and evidence.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for failed validator or guard tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/catalog/types.go`
- Create: `services/core/internal/catalog/problems.go`
- Create: `services/core/internal/catalog/guards.go`
- Create: `services/core/internal/catalog/validation.go`
- Create: `services/core/internal/catalog/validation_test.go`
- Create: `services/core/internal/catalog/guards_test.go`
- Create: `services/core/internal/catalog/test_fixtures.go`

## Tasks

- [ ] Add failing tests that assert the stable problem codes are defined exactly as `catalog.listing_not_found`, `catalog.listing_not_published`, `catalog.price_above_mrp`, `catalog.stock_unavailable`, `catalog.stock_unknown`, `catalog.stale_version`, `catalog.wrong_store_or_outlet`, `catalog.publish_not_approved`, and `catalog.feature_disabled`.
- [ ] Add failing tests for store and outlet statuses `setup`, `active`, `paused`, and `closed`.
- [ ] Add failing tests for category statuses `active` and `hidden`.
- [ ] Add failing tests for product statuses `draft`, `published`, `hidden`, and `archived`.
- [ ] Add failing tests for listing transitions `draft -> published -> hidden -> published`, terminal or exception states `out_of_stock` and `archived`, and rejection of checkout when listing is not `published`.
- [ ] Add failing tests for stock transitions `unknown -> in_stock -> low_stock -> out_of_stock`, exception state `paused`, and rejection of checkout when stock is `unknown`, `out_of_stock`, or `paused`.
- [ ] Add failing tests proving a published listing requires `category_id`, `selling_price_paise`, valid MRP relationship when MRP is present, `is_orderable = true` for checkout, same tenant/store/outlet as product/category/stock, and non-empty source import lineage after publish.
- [ ] Add failing tests proving `mrp_paise` and `selling_price_paise` use integer paise helpers, reject negative values, and reject floating-point inputs at the domain boundary.
- [ ] Add failing tests proving quantity helpers accept the chosen fixed-scale representation, reject floats, reject negative quantity, and compare requested quantity to available quantity deterministically.
- [ ] Add failing tests for duplicate barcode/local SKU publish warnings scoped to the same tenant/store/outlet, while allowing the publish review lane to decide the outcome.
- [ ] Add failing tests proving no global dedup, global merge, marketplace moderation, POS/ERP authority, AI-owned publication authority, search authority, order lifecycle, payment, picker, or rider behavior is exposed from `internal/catalog`.
- [ ] Implement typed constants for statuses, stock states, problem codes, guard names, visibility actions, and safe warning codes.
- [ ] Implement `CatalogGuardSnapshot` with the exact guard names `catalog.published_reads.enabled`, `catalog.publish_apply.enabled`, `catalog.ordering.enabled`, `catalog.operator_visibility.enabled`, and `catalog.emergency_pause_new_orders`.
- [ ] Implement guard evaluation so disabled route guards return `catalog.feature_disabled`, emergency pause blocks new checkout snapshots only, and no guard can bypass RLS, tenant/outlet matching, MRP checks, publish approval, audit, idempotency, or checkout revalidation.
- [ ] Implement validators for publish input, published read eligibility, checkout snapshot eligibility, operator visibility action eligibility, and source authority classification.
- [ ] Keep validator output privacy-safe: opaque IDs, hashes, enum values, counts, and reason codes only.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/catalog -run "TestProblems|TestValidation|TestGuards" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/catalog -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Problem code tests prove exact spellings from the spec.
- Validation tests pass for state machines, paise discipline, quantity discipline, tenant/store/outlet matching, duplicate warning behavior, and source authority denial.
- Guard tests pass for default-off guard behavior and emergency pause semantics.
- Test output and fixtures contain no raw customer PII, raw stock sheet rows, raw AI prompts, provider payloads, signed URLs, object keys, or payment data.

## Acceptance Criteria

- [ ] `internal/catalog` exposes shared V2-024 domain types and validators used by later slices.
- [ ] Problem codes, guard names, states, and visibility actions exactly match the V2-024 spec.
- [ ] Domain validators reject price above MRP, wrong store/outlet, invalid quantity, non-published listing snapshots, and non-authoritative source inputs.
- [ ] Duplicate barcode/local SKU behavior is warning-oriented and scoped to one tenant/store/outlet, with no global catalog or global dedup platform behavior.
- [ ] Emergency pause blocks new checkout snapshots while preserving catalog reads and existing order visibility.
