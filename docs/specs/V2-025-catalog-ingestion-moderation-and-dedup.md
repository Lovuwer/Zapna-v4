spec_id: V2-025
title: V2-025: Phase 1 Validate, Preview, Approve, And Apply Publish Pipeline
status: Rewritten for one-supermarket Phase 1 reset
updated_at: 2026-07-04

# V2-025: Phase 1 Validate, Preview, Approve, And Apply Publish Pipeline

## Status

This is the Phase 1 import-to-publish pipeline for the one-supermarket pilot. It replaces broad ingestion, moderation, enrichment, and global dedup scope with a deterministic validate/preview/approve/apply flow.

Implementation may start behind catalog/import-owned disabled guards after V2-029, V2-033, V2-035, V2-024, V2-004, V2-026, and V2-050 contracts are available.

## Purpose

Own the operator-facing decision point between staged stock-sheet data and published Zapna catalog/stock:

```text
staged rows
-> validate
-> preview
-> operator/owner review and row decisions
-> protected publish approval
-> apply approved rows to V2-024
```

V2-025 is the only Phase 1 gate for structured catalog, listing, price, and
stock publication. AI suggestions, parser output, source files, and POS data
cannot publish those facts without this pipeline. V2-066 is a narrow media-only
exception: after a listing exists, it may autonomously attach a technically
ready generated primary image without changing any structured catalog fact.

## Phase 1 Scope

- Create import runs from V2-033 parse runs.
- Validate required fields: product name, item code or row identity, pack/UOM, MRP where required, selling price, stock quantity when present, category or reviewable category hint.
- Validate optional fields: barcode/PLU, brand, tax hints, active marker, image upload reference.
- Attach only clean processed V2-029 image variants to preview rows; image
  references become customer-visible only when the related row is approved and
  applied to V2-024.
- Produce preview counts: accepted, needs review, rejected, duplicate candidates, missing price, missing stock, suspicious unit, price above MRP, unsafe image, and inactive rows.
- Let operator accept, edit, reject, or hold rows.
- Apply approved rows atomically into V2-024 product/category/listing/stock
  records after protected publish approval.
- Emit committed listing identity/version evidence that V2-066 may consume;
  V2-066 must wait for apply before attaching a generated primary image.
- Record apply ledger with before/after hashes and row counts.
- Preserve rejected rows for evidence without showing them to customers.

## Out Of Scope

- Full marketplace moderation, global product dedup platform, AI/vector dedup,
  restricted SKU platform, cold-chain platform, promotions, GST invoice
  automation, returns/RTO, POS writeback, connector marketplace, live POS
  checkout authority, Frappe, ERPNext, POSNext, generic BYO ERP platform, live
  Tally, ODBC, local-agent integration, customer checkout dependency on POS
  data, or AI direct publication of structured catalog facts. GTIN image lookup
  and autonomous generated-image attachment are owned exclusively by V2-066.
- Customer order, payment, picker, rider, or serviceability behavior.

## Dependencies And Foundation

| Dependency | Use |
|---|---|
| V2-029 | Clean stock sheet and product image readiness. |
| V2-033 | Parse runs and staged rows. |
| V2-035 | Optional mapping suggestions and active approved mapping profile. |
| V2-024 | Canonical publish target. |
| V2-066 | Consumes committed listing identity/version; never bypasses row approval for structured catalog facts. |
| V2-004 | Transactions, RLS, idempotency, worker foundation. |
| V2-026 | Operator/owner capabilities and protected actions. |
| V2-050 | `/v1` API and generated clients. |
| Domain guards | Pipeline enablement and emergency pause are owned by this import/publish lane. |

## Core Data Model

### `catalog_import_run`

| Field | Notes |
|---|---|
| `import_run_id` | Stable id. |
| `store_id`, `outlet_id` | Required scope. |
| `parse_run_id` | V2-033 staged source. |
| `mapping_profile_id` | Optional approved V2-035 profile. |
| `state` | State machine below. |
| `created_by_actor_id` | Operator or owner. |
| `preview_hash` | Hash over validated preview result. |
| `approved_by_actor_id` | Required before apply. |
| `created_at`, `approved_at`, `applied_at` | Timestamps. |

### `catalog_import_row_decision`

| Field | Notes |
|---|---|
| `decision_id` | Stable id. |
| `import_run_id` | Parent run. |
| `staged_row_id` | V2-033 row. |
| `decision` | `accept`, `edit_accept`, `reject`, `hold`. |
| `normalized_row_json` | Approved values after edits. |
| `validation_errors_json` | Blocking errors. |
| `warnings_json` | Review warnings. |
| `reviewed_by_actor_id` | Required for non-automatic decisions. |
| `row_version` | Expected-version guard. |

### `catalog_apply_ledger`

| Field | Notes |
|---|---|
| `apply_ledger_id` | Stable id. |
| `import_run_id` | Parent run. |
| `store_id`, `outlet_id` | Required scope. |
| `apply_state` | `pending`, `applied`, `failed`, `repair_required`, `rolled_forward`. |
| `approved_row_count` | Rows attempted. |
| `created_product_count` | Products created. |
| `updated_listing_count` | Listings updated. |
| `updated_stock_count` | Stock rows updated. |
| `before_hash`, `after_hash` | Repair evidence. |
| `applied_by_actor_id` | Operator or service actor. |

## API Contract

All mutating APIs require `Idempotency-Key` and expected version when changing review/apply state.

| Route | Method | Purpose |
|---|---|---|
| `/v1/catalog-import/runs` | `POST` | Create import run from a V2-033 parse run. |
| `/v1/catalog-import/runs/{import_run_id}/validate` | `POST` | Run deterministic validation and preview. |
| `/v1/catalog-import/runs/{import_run_id}/preview` | `GET` | Fetch preview summary and paged row decisions. |
| `/v1/catalog-import/rows/{decision_id}` | `POST` | Accept, edit, reject, or hold a row. |
| `/v1/catalog-import/runs/{import_run_id}/approve` | `POST` | Approve the current preview hash for apply. |
| `/v1/catalog-import/runs/{import_run_id}/apply` | `POST` | Apply approved rows to V2-024. |
| `/v1/catalog-import/runs/{import_run_id}/repair` | `POST` | Mark failed apply for forward repair or rollback-compatible recovery. |

### Stable Problem Codes

- `catalog_import.parse_run_not_staged`
- `catalog_import.mapping_profile_required`
- `catalog_import.validation_failed`
- `catalog_import.price_above_mrp`
- `catalog_import.missing_required_field`
- `catalog_import.duplicate_identity`
- `catalog_import.unsafe_image`
- `catalog_import.preview_stale`
- `catalog_import.approval_required`
- `catalog_import.apply_failed`
- `catalog_import.feature_disabled`

## Roles And Capabilities

| Actor | Capability |
|---|---|
| Owner/manager | Approve import and apply publish. |
| Operator | Validate, preview, edit, accept, reject, hold rows; may approve/apply only with an explicit protected publish capability. |
| Backend validator | Run deterministic validators and preview counters. |
| Publish worker | Apply approved rows to V2-024 in one transaction. |
| Support | Case-bound diagnostics for run state, counts, and safe errors. |

High-risk actions such as approving a preview, applying rows, or repairing failed apply require protected capability checks and audit.

## Import Publish Guards

| Guard | Default | Effect |
|---|---|---|
| `catalog_import.create.enabled` | Off | Enables import run creation. |
| `catalog_import.validate.enabled` | Off | Enables validation and preview. |
| `catalog_import.approve.enabled` | Off | Enables approval actions. |
| `catalog_import.apply.enabled` | Off | Enables V2-024 canonical apply. |
| `catalog_import.emergency_pause` | Off | Stops new create/validate/approve/apply while preserving reads and repair. |

Import publish guards cannot bypass validation, human approval for structured
row publication, tenant/outlet checks, idempotency, audit, or V2-024
constraints. V2-066 image attachment is a separate post-listing media lane.

## State Machine

```text
created
-> validating
-> preview_ready
-> review_in_progress
-> approved
-> applying
-> applied
```

Exception states:

```text
validation_failed
approval_revoked
apply_failed
repair_required
cancelled
superseded
```

Only `applied` rows are customer-visible through V2-024. `approved` is not customer-visible until apply commits.

## Thought Experiments

- Messy sheet with `Rate`, `Bal`, and `ItemDesc`: mapping profile or operator edit maps these fields; rows without required values remain `hold` or `reject`.
- Duplicate SKU/barcode with different prices: preview shows duplicate candidates; operator must choose one, edit, or reject before apply.
- Gemini maps MRP as selling price: validation flags price/MRP mismatch or ambiguity; operator must correct before approval.
- Operator rejects half the rows: rejected rows are retained as evidence and never applied; rows can publish only after protected publish approval.
- Publish fails after some rows are applied: apply must run in one transaction where practical; otherwise ledger marks `repair_required` with before/after hashes and blocks further apply until repaired.
- Customer tries to order during pending import: checkout uses current V2-024 published records only.
- V2-066 finishes generation before a new row is applied: it waits for the
  committed listing id/version and cannot create the listing itself.
- Same file uploaded twice: import preview hash and row hashes expose duplicate run; operator can cancel or deliberately approve a new import.
- Import publish guard disabled mid-review: new apply is blocked, but preview and existing decisions remain visible for recovery.

## Verification Evidence

Implementation must record:

- Exact commands and exit codes for validator, preview, row decision, approval, apply, repair, RLS, idempotency, and generated-client tests.
- Fixture evidence for missing price, missing stock, duplicate SKU/barcode, price above MRP, suspicious unit, unsafe image, clean image variant attachment, rejected row, edited row, and accepted row.
- Apply evidence: import run id, preview hash, approved row count, V2-024 rows created/updated, ledger before/after hashes, and event/audit ids.
- Negative evidence proving AI suggestions, parser rows, and uploads cannot
  publish structured catalog facts without V2-025 approval, plus evidence that
  only the V2-066 image-only lane can attach autonomously after listing apply.
- Rollback/repair drill evidence for failed apply and emergency pause.

## Definition Of Done

- Import runs validate and preview staged rows before any catalog write.
- Protected owner/manager or explicitly authorized operator approval is required
  for publish.
- Apply writes only approved rows to V2-024 and records an apply ledger.
- Rejected and held rows remain out of storefront, checkout, picker, and rider flows.
- AI output and source files are proposal/evidence only for structured catalog
  facts. V2-066 alone may autonomously attach a technically ready generated
  primary image to a committed listing.
- Safe-disable behavior preserves review evidence, audit, and repair paths.
