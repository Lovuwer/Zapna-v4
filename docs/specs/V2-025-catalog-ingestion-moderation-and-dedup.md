spec_id: V2-025
title: V2-025: Phase 1 Validate, Preview, Approve, And Apply Publish Pipeline
status: Multi-supermarket taxonomy amendment pending implementation
updated_at: 2026-08-03

# V2-025: Phase 1 Validate, Preview, Approve, And Apply Publish Pipeline

## Status

This is the Phase 1 import-to-publish pipeline for independent supermarket
tenants, each with exactly one outlet. It replaces broad ingestion, moderation,
enrichment, and global dedup scope with a deterministic
validate/preview/approve/apply flow.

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

V2-025 is the only Phase 1 publish gate. AI suggestions, parser output, source
files, and POS data cannot publish without this pipeline. The gate covers
structured catalog, listing, price, and stock facts. V2-066 is a narrow
media-only exception: after a listing exists, it may autonomously attach a
technically ready generated primary image without changing any structured
catalog fact.

## Phase 1 Scope

- Create import runs from V2-033 parse runs.
- Validate ordinary rows with product name, item code/row identity, fixed pack,
  selling price, MRP where applicable, integer stock, and category/hint.
- Validate fresh-produce rows through the separate upload/template path with
  store-defined SKU/row identity, produce name, fixed sellable pack, required
  selling price, optional MRP, integer pack stock, and category.
- Validate optional fields: barcode/PLU, brand, tax hints, active marker, image upload reference.
- Attach only clean processed V2-029 image variants to preview rows; image
  references become customer-visible only when the related row is approved and
  applied to V2-024.
- Produce preview counts: accepted, needs review, rejected, duplicate candidates, missing price, missing stock, suspicious unit, price above MRP, unsafe image, and inactive rows.
- Let operator accept, edit, reject, or hold rows.
- Apply approved rows atomically into V2-024 product/category/listing/stock
  records after protected publish approval.
- Supply each approved stock row as a versioned imported-on-hand input with
  attested `source_observed_at` provenance to the in-process V2-068 rebase
  command, then atomically publish its derived current quantity through the
  existing V2-024 stock snapshot while preserving active commitments and
  post-observation consumption.
- Emit committed listing identity/version evidence that V2-066 may consume;
  V2-066 must wait for apply before attaching a generated primary image.
- Both import kinds publish into the same V2-024 catalog and V2-068 stock
  authority; fresh produce is not a second catalog or inventory model.
- A row may be structurally published while its primary image is pending, but
  it remains absent from storefront/search and `is_orderable = false` until
  V2-029/V2-066 commits one ready clean primary image.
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
- Variable-weight checkout, loose-weight quantities, scale readings, and a
  separate produce stock authority.
- Customer order, payment, picker, rider, or serviceability behavior.

## Dependencies And Foundation

| Dependency | Use |
|---|---|
| V2-029 | Clean stock sheet and product image readiness. |
| V2-033 | Parse runs and staged rows. |
| V2-035 | Optional mapping suggestions and active approved mapping profile. |
| V2-024 | Canonical publish target. |
| V2-068 | Shared listing-stock locks, active commitments, consumption ledger, derived available-to-sell, and overcommitment recovery. |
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
| `source_observed_at` | Required normalized lower-bound observation time used by V2-068 rebase. |
| `source_observed_at_provenance` | `source_field`, `source_export_metadata`, or explicit operator-attested source fact; includes source reference, original value, timezone, precision, and attester where applicable. |
| `stock_rebase_exception_count` | Derived overcommitment exceptions created without cancelling existing orders. |

## Stock Observation Contract

- Observation time comes only from a typed source field, verifiable export
  metadata, or an explicit operator-attested statement about when the source
  counted stock. Upload, parse, approval, apply, or server receipt time is never
  substituted silently.
- The original text/value, timezone, precision, normalized instant, provenance
  kind, and source/evidence reference are frozen in preview and approval.
- Date-only or otherwise interval-precision evidence normalizes to the earliest
  possible instant in that declared interval. This may conservatively
  understate availability but cannot suppress later consumption.
- Any normalized value later than server receipt, unparseable/mixed timezone,
  missing provenance, or operator ambiguity blocks the stock row. Source-clock
  offset may be applied only from verified offset evidence and must normalize
  to a conservative instant no later than server receipt; engineers never
  clamp or infer it silently. Non-stock catalog facts may proceed only in a
  separately approved atomic generation that does not change stock.
- Approval binds the normalized value and provenance hash. Apply refuses any
  drift and V2-068 may treat pre-observation consumption as reflected only for
  this accepted evidence class.

## API Contract

All mutating APIs require `Idempotency-Key` and expected version when changing review/apply state.

| Route | Method | Purpose |
|---|---|---|
| `/v1/catalog-import/runs` | `POST` | Create import run from a V2-033 parse run under `catalog.import.run.create`. |
| `/v1/catalog-import/runs/{import_run_id}/validate` | `POST` | Run deterministic validation and preview under `catalog.import.validate`. |
| `/v1/catalog-import/runs/{import_run_id}/preview` | `GET` | Fetch scoped preview and row decisions under `catalog.import.run.read`. |
| `/v1/catalog-import/rows/{decision_id}` | `POST` | Accept, edit, reject, or hold a row under `catalog.import.decision.write`. |
| `/v1/catalog-import/runs/{import_run_id}/approve` | `POST` | Approve the current preview hash under protected `catalog.import.approve`. |
| `/v1/catalog-import/runs/{import_run_id}/apply` | `POST` | Apply approved rows to V2-024 under protected `catalog.import.apply`. |
| `/v1/catalog-import/runs/{import_run_id}/repair` | `POST` | Start controlled forward repair under protected `catalog.import.repair`. |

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
- `catalog_import.stock_observation_time_required`
- `catalog_import.stock_rebase_conflict`
- `catalog_import.feature_disabled`

## Roles And Capabilities

| Actor | Capability |
|---|---|
| Owner | Approve import and apply publish. |
| Operator | Validate, preview, edit, accept, reject, hold rows; may approve/apply only with an explicit protected publish capability. |
| Backend validator | Run deterministic validators and preview counters. |
| Publish worker | Apply approved rows to V2-024 in one transaction. |

High-risk actions such as approving a preview, applying rows, or repairing failed apply require protected capability checks and audit.
Routine create/validate/read/row-decision routes require the exact capability
above, current paired staff session, server-loaded tenant/store/outlet/run
ownership, expected version for mutations, V2-004 idempotency, and audit.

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

V2-025 `catalogimport` owns the one import-apply transaction and orchestration.
Inside that caller-owned transaction it locks V2-024 snapshot/V2-068 account
pairs in ascending `listing_id`, builds V2-068 `orderroot.StockRebaseInput`,
calls the pure `orderroot.DecideStockRebase(input, now)` function, and applies
the returned `StockRebaseDecision` only through the generated transaction-bound
V2-068 queries. No exported V2-068 service opens a transaction, no nested
`WithTenant`/HTTP call exists, and V2-025 does not reimplement the arithmetic.

Apply never deletes commitments or consumption ledger rows. If imported
on-hand minus active commitments and qualifying post-observation consumption
is negative, the pure decision clamps available-to-sell to zero, and
`catalogimport` commits the account, V2-024 current projection, apply ledger,
and recoverable overcommitment exception together. Existing paid or active
orders are never silently cancelled by an import.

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
- Publish process crashes during apply: no customer-visible row, stock rebase,
  exception, or apply ledger partially commits. If physical batching is needed,
  every batch writes to a non-visible generation and one final transaction
  validates all hashes and flips the customer-visible generation pointer.
- Customer tries to order during pending import: checkout uses current V2-024 published records only.
- A stock file observed before a later fulfilled order is applied afterward:
  V2-068 keeps that post-observation consumption deducted.
- Imported stock is lower than active order commitments: apply preserves the
  commitments, exposes zero available-to-sell, and records an operator recovery
  exception instead of cancelling orders.
- V2-066 finishes generation before a new row is applied: it waits for the
  committed listing id/version and cannot create the listing itself.
- Same file uploaded twice: import preview hash and row hashes expose duplicate run; operator can cancel or deliberately approve a new import.
- Import publish guard disabled mid-review: new apply is blocked, but preview and existing decisions remain visible for recovery.

## Verification Evidence

Implementation must record:

- Exact commands and exit codes for validator, preview, row decision, approval, apply, repair, RLS, idempotency, and generated-client tests.
- Fixture evidence for missing price, missing stock, duplicate SKU/barcode, price above MRP, suspicious unit, unsafe image, clean image variant attachment, rejected row, edited row, and accepted row.
- Apply evidence: import run id, preview hash, approved row count, V2-024 rows created/updated, ledger before/after hashes, and event/audit ids.
- Concurrency evidence proving V2-025 apply and V2-068 order commitment use the
  same deterministic lock protocol, plus rebase fixtures for older/equal/newer
  observation times, active commitments, consumption and overcommitment.
- Observation-provenance fixtures for explicit source field, export metadata,
  operator attestation, date-only lower bound, future timestamp, missing value,
  mixed timezone, approval drift, and forbidden upload/apply-time inference.
- Negative evidence proving AI suggestions, parser rows, and uploads cannot
  publish structured catalog facts without V2-025 approval, plus evidence that
  only the V2-066 image-only lane can attach autonomously after listing apply.
- Rollback/repair drill evidence for failed apply and emergency pause.

## Definition Of Done

- Import runs validate and preview staged rows before any catalog write.
- Protected owner or explicitly authorized operator approval is required
  for publish.
- Apply writes only approved rows to V2-024 and records an apply ledger.
- Rejected and held rows remain out of storefront, checkout, picker, and rider flows.
- AI output and source files are proposal/evidence only for structured catalog
  facts. V2-066 alone may autonomously attach a technically ready generated
  primary image to a committed listing.
- Safe-disable behavior preserves review evidence, audit, and repair paths.
- Stock apply publishes a traceable observed base and cannot reintroduce units
  consumed after observation or discard active V2-068 commitments.
- Catalog changes, V2-068 rebase/projection, exceptions, and apply ledger have
  one atomic customer-visible commit or remain entirely invisible.

## Foundation Usage Evidence

- Owning product/spec slice: V2-025 import validate/approve/apply.
- Foundation owner for API/runtime/RLS/idempotency/workers: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, live POS/ERP, automatic
  reconciliation, PhonePe, direct AI structured publish.
- New foundation introduced: No.

## V2-074 Multi-Supermarket And Taxonomy Snapshot Amendment

Import runs are created for one independent supermarket tenant and its sole
outlet. Owner/operator access is tenant-bound; platform activation is outside
this spec and uses V2-074 `/v1/admin` actions. A parse, mapping, or import
request cannot select another tenant by payload or header.

Category mapping accepts only `mapping_active=true` master-category IDs from
the immutable V2-024 snapshot recorded by V2-035 as `taxonomy_version` and
`taxonomy_sha256`. Approval re-reads that exact V2-024 snapshot through the
shared reader, compares it with the latest version, and rejects stale,
inactive, unknown, or level-invalid IDs; the apply transaction binds the
approved snapshot hash. Gemini/parser output remains proposal data and cannot
publish directly. `substitution_allowed` is not an import field; it is a later
V2-068 checkout choice governed by V2-059.

Implementation is pending. Exact acceptance includes two-tenant RLS denial,
idempotent replay/conflict, stale-snapshot rejection, atomic apply rollback,
audit/trace IDs, and V2-050 OpenAPI/generated-client completion receipt.
