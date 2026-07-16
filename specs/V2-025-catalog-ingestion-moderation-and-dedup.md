spec_id: V2-025
title: V2-025 Resolved Spec: Catalog Ingestion, Moderation, Dedup, And Assisted Import
contract_status: Blocked Pending Upstream Contract Gates
production_enablement_status: Blocked
source_v2_spec: specs_v2/V2-025-catalog-ingestion-moderation-and-dedup.md
worker_source: blocked_unblock_work/V2-025
generated_at: 2026-06-13

# V2-025 Resolved Spec: Catalog Ingestion, Moderation, Dedup, And Assisted Import

## Status

Implementation status: `blocked_pending_contract_gates`.

Production enablement status: `blocked`.

This spec is not production-ready and engineering must not start until the `BLOCKED DECISIONS` section is closed. The deterministic target remains Phase 1 assisted import: tenant operators upload manual ERP/POS exports, CSV/XLSX catalog sheets, or enter rows manually; Zapna stages and validates the data; humans review risky rows; approved rows write through accepted V2-024 canonical catalog contracts; and V2-018/V2-051 events refresh search after commit.

Production rollout remains gated by pilot catalog approval, legal category exclusions, accepted V2-024 canonical write evidence, accepted V2-051 event fixtures, V2-052 retention approval, and restricted/cold-chain gates. Contract fakes may be used only for local design tests; they cannot satisfy merge, apply-worker, or production gates.

## Owner

Commerce platform owner.

Implementation ownership is shared by the Storefront API catalog module, operator dashboard, admin dashboard, platform SRE, data migration, QA, and integrations support for assisted ERP/POS imports.

## Summary

V2-025 owns how catalog data enters Zapna, how import evidence is staged, how uploaded files are scanned and validated through V2-029, how SKU/barcode/product duplicates are detected, how moderation queues and quarantine work, and how approved changes are applied to V2-024 canonical tables.

BYO-ERP Phase 1 assisted import is core, but narrowed: manual ERP/POS exports and file uploads are source evidence for Zapna import batches. V2-025 does not enable live BYO external system-of-record mode. After approved import, Zapna canonical backend is the online commerce source of truth.

### V2-066 image-only boundary

V2-025 remains the only approval/apply gate for structured catalog, listing,
price, stock, tax, category, brand, pack, barcode, and GTIN changes. After an
approved row has produced a real V2-024 listing, V2-066 may consume the
committed listing id/version and autonomously attach one technically ready
generated primary-image reference. That image-only application is not a row
approval, cannot create a listing, and cannot alter any structured catalog
field. Product-source lookup, AI regeneration, generated-image lineage, and
autonomous media attachment belong to V2-066, not V2-025.

## Problem

The prior V2-025 hardening pass produced a strong ingestion contract, but the readiness matrix still blocks implementation on upstream dependencies, schema gaps, operational gates, and unresolved optional features. The repair resolution is to make the local contracts deterministic and mark unknowable upstream acceptances as explicit blocked decisions:

- V2-029 upload scanning is a required upstream contract that V2-025 consumes only through metadata and scan-clean status.
- V2-024 canonical table names and duplicate invariants are required for V2-025 apply contracts, but accepted helper signatures and production contract-test evidence remain blocked.
- BYO-ERP full external mode remains deferred, but assisted manual export import is needed for pilot catalog setup.
- AI mapping and extraction are useful but cannot be trusted as write authority.
- Restricted and cold-chain categories must not silently become sellable without their legal/fulfillment gates.

## Goals

- Implement Phase 1 assisted import from manual ERP/POS exports, CSV/XLSX sheets, product images, and manual entries.
- Require V2-029 finalized and scan-clean uploads before any file-backed parsing, preview, mapping, moderation, or apply.
- Create immutable import batches, source records, staging rows, scan results, mapping proposals, match candidates, moderation decisions, quarantine records, dedup candidates, and apply ledger rows.
- Keep AI structured output proposal-only and require deterministic validation
  plus human review before structured canonical writes. V2-066 owns the sole
  post-listing generated-image attachment exception.
- Use V2-024 canonical identities: `master_product`, `master_product_gtin`, `brand`, `category`, `store_listing`, and `store_listing_barcode`.
- Enforce deterministic duplicate SKU, ERP item code, barcode, GTIN, pack/UOM, MRP, GST/HSN, restricted-category, and cold-chain exclusion rules.
- Keep tenant listing changes tenant scoped and global product identity changes platform moderated.
- Emit V2-051 registered catalog events and V2-018 source-change events after apply commits.

## Non-Goals

- Building live BYO-ERP external system-of-record mode from V2-032 through V2-037.
- Direct public ERP transport, on-prem agent transport, live Tally polling, ERP sync scheduling, reconciliation reports, or voucher write-back.
- Allowing an ERP/POS export to remain online commerce authority after import approval.
- Letting AI approve mappings, write structured catalog rows, bypass validation,
  or bypass human review for structured catalog facts. V2-066 image-only attach
  is explicitly outside this prohibition after the listing exists.
- Enabling restricted SKU sale while V2-046 remains disabled.
- Enabling cold-chain sellable catalog entries while V2-059 gates are not passed.
- Defining checkout, order, payment, refund, tax invoice, GST re-slab, or inventory reservation behavior.

## Users And Personas

| Persona | Needs | Scope |
|---|---|---|
| Store operator | Upload ERP/POS exports, catalog sheets, and product images; view validation errors. | Tenant/outlet import creation and row review. |
| Store manager | Resolve tenant listing matches, barcode conflicts, duplicate exceptions, rejects, and quarantine. | Tenant-scoped moderation. |
| Store owner | Approve assisted import mappings and high-risk tenant listing outcomes. | Tenant/outlet approval and audit accountability. |
| Platform catalog moderator | Review global product proposals, field corrections, source quality, and dedup candidates. | Global catalog moderation. |
| Platform catalog approver | Co-approve global merges and high-impact GTIN/HSN/GST/pack/category changes. | Two-person platform approval. |
| Integrations support | Help tenants produce clean manual ERP/POS exports and interpret safe diagnostics. | Case-bound support, no raw secrets. |
| System worker | Parse, scan, validate, match, quarantine, apply, emit events, and clean up retained payloads. | Service-scoped background processing. |

## Assumptions

- V2-004 supplies API base, auth, RLS, `withTenant()`, idempotency, service tokens, queues, problem envelopes, and OpenAPI generation.
- V2-024 owns canonical catalog tables, constraints, checkout snapshot authority, and catalog mutation helpers.
- V2-029 owns uploads, object storage, malware scan, object ownership, signed URLs, upload kinds, quarantine, and retention hooks.
- V2-018 consumes source-change events and projects search documents. Search is not write or checkout authority.
- V2-048 owns feature flag evaluation, audit, and kill switches.
- V2-050 owns route namespace and generated-client compatibility.
- V2-051 owns event schemas and producer/consumer compatibility.
- V2-052 owns final retention classes, legal hold, sealed audit, and raw payload cleanup authority.
- V2-046 and V2-059 remain disabled for restricted and cold-chain categories unless explicitly enabled by their gates.

## Dependencies

### Implementation Dependencies

| Dependency | Required for implementation | Disposition |
|---|---|---|
| V2-004 | API, auth, RLS, idempotency, workers, errors | Required upstream |
| V2-024 | Canonical catalog contract and mutation helpers | Blocked until accepted helper contract and contract tests are supplied; fakes are local-test only |
| V2-029 | Upload finalization, scan-clean status, upload kinds, quarantine | Required upstream; V2-025 must fail closed without scan-clean evidence |
| V2-048 | Import, validation, matching, moderation, apply, dedup, AI flags | Required upstream |
| V2-050 | `/v1` routes, cursor envelope, generated clients, stable problem codes | Required upstream |
| V2-051 | Event schemas and fixtures | Blocked before producer merge until fixture versions are accepted |
| V2-052 | Retention markers and audit classes | Blocked before production enablement until artifact retention and legal-hold mapping are approved |

### Optional Or Production Gates

| Dependency | Gate |
|---|---|
| V2-013 | Operator UI production route shell |
| V2-030 | Admin UI production route shell and co-approval surfaces |
| V2-022/V2-049 | AI extraction or AI mapping proposal provider calls |
| V2-046 | Restricted SKU sale or restricted category enablement |
| V2-059 | Cold-chain sellable SKU enablement |
| V2-032 through V2-037 | Full BYO external mode, sync, reconciliation, or external checkout; not needed for V2-025 assisted import core |

### OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | Catalog import parsing, staged-row validation, deterministic matching/dedup, optional enrichment, data-quality gates, AI proposal evals, and safe apply into V2-024. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports reviewed Excelize, csvutil, gocsv, go-playground/validator, adrg/strutil, lithammer/fuzzysearch, gs1-go, boombuler/barcode, Open Food Facts clients/server, RapidFuzz, dedupe, Splink, pgvector, DuckDB, Frictionless, Great Expectations, Data Contract CLI, OpenRefine, Label Studio, and promptfoo. |
| Candidates | Use Excelize/csvutil for parser inputs through V2-033-owned packages. Use `shopspring/decimal`/owned helpers for exact quantities where approved. Use strutil or RapidFuzz behind deterministic wrappers for lexical scoring. Evaluate gs1-go for GTIN syntax only. Use boombuler/barcode for fixtures. Keep Open Food Facts disabled/deferred as proposal-only enrichment. Keep dedupe/Splink offline diagnostics. Reject pgvector/embeddings for MVP. Use promptfoo for AI safety evals. |
| Fork/adapt/build decision | Build V2-025 staging, validation, moderation, quarantine, dedup, apply ledger, and canonical apply internally. Adopt small parser/scoring/test tools only behind wrappers and never as authority. |
| Reason for rejecting candidates | External product datasets, model-derived vectors, generic data-quality frameworks, and entity-resolution tools cannot bypass human review, deterministic validation, tenant/outlet RLS, source lineage, or V2-024 canonical helpers. |
| License/legal/security approval | Required before dependency use: license/legal, security, provenance, dependency tree, SBOM, vulnerability, privacy, data-license, and maintenance review. Open Food Facts Server and other AGPL/data-obligation candidates remain reference-only unless legal reopens them. |
| Provenance/dependency/SBOM scan requirements | All dependencies and CI tools must be pinned, SBOM-scanned, vulnerability-scanned, license-scanned, and represented in release evidence. |
| Abstraction boundary/wrapper requirement | Parsers live behind V2-033 DTOs; scoring lives behind deterministic scorer interfaces; AI calls go only through V2-035/V2-022; canonical writes go only through accepted V2-024 helpers. |
| Rollback/replace plan | Disable import/AI/dedup flags, pause apply, retain staged hashes and audit, keep canonical rows untouched, and replace parser/scorer implementations behind stable DTO/helper contracts. |
| Test fixture/adaptation plan | Fixtures must cover malformed files, formula injection, hidden sheets, duplicate headers, invalid money/quantity, GTIN conflicts, barcode conflicts, PII source rows, AI malformed output, prompt injection, raw-log redaction, apply idempotency, rollback, and V2-018 event emission. |
| Owner approval evidence | Commerce platform owner, catalog owner, integrations owner, V2-024 owner, V2-029 owner, V2-018/V2-051 owners, security, privacy, legal/compliance, SRE/release, and support owner approval are required before production use. |

### MVP Import-To-Catalog Sequence Alignment

The only MVP happy path is:

1. V2-029 accepts a tenant/outlet-scoped `catalog_import_sheet` upload, finalizes it, proves scan-clean/content-sniff/retention/ownership, and exposes only `upload_id` plus safe metadata.
2. V2-033 parses the finalized manual-upload CSV/XLSX or certified file-export snapshot into tenant-scoped staging DTOs. It records digests, source lineage, parser/validator versions, and safe errors; it does not log raw rows, persist raw row text in events, call live ERP, or write back to ERP.
3. V2-035 builds a scrubbed sample snapshot and may ask approved `google_vertex_gemini` through V2-022/V2-049, or the fake provider in local/CI, for a structured mapping proposal. AI output is untrusted proposal data only and cannot write catalog, listing, GST, price, MRP, stock, checkout, order, payment, refund, voucher, customer, address, staff, or ERP records.
4. A human reviewer edits, rejects, or approves the mapping profile. Approval and activation require capability checks, expected version, idempotency, audit, and deterministic validation over the required holdout.
5. V2-025 applies only human-approved rows through accepted V2-024 canonical mutation helpers after deterministic validation, moderation/quarantine, and apply-ledger recording. Canonical writes and V2-051/V2-018 events happen in one transaction or fail closed.
6. V2-018 consumes source-change events after commit, rebuilds search documents from V2-024 canonical rows, and exposes Meilisearch as a non-authoritative projection. Checkout, apply, pricing, stock, tax, fulfillment, and support mutation paths cannot use Meilisearch results as authority and must reread Postgres canonical records.

Source taxonomy remains a cross-spec blocker. V2-025's `catalog_import_source_type` must not be code-generated until the registry steward reconciles it with V2-024 legacy enum values, V2-032 `source_key`/`transport_class`, V2-033 adapter/dialect ids, and V2-035 mapping-run `source`.

### Release-Cut Build-Start Patch - 2026-06-16

V2-025 may start implementation for the first stable release slice only for manual/BYO import staging, deterministic validation, human review, and canonical apply. That build-start allowance is conditional on the implementation referencing accepted V2-024 helper contracts, V2-051 event/outbox contracts, and V2-052 retention/audit cleanup hooks before any apply-worker merge. It does not mark V2-025 production-ready.

AI/vector dedup, model-derived similarity, or provider-backed matching remains disabled unless separately approved by V2-022/V2-049 and the V2-025 owners. Raw ERP/POS rows, uploaded source payloads, OCR text, or source-file pointers cannot bypass deterministic validation, human review, moderation/quarantine, or V2-024 canonical apply. No import path may write canonical catalog rows directly or treat ERP/POS evidence as online commerce authority after approval.

## User Journeys

1. Operator uploads a manual ERP/POS export. The upload uses V2-029 `catalog_import_sheet`; V2-025 creates an import batch only after upload metadata exists, then waits for scan-clean readiness before parsing.
2. Operator or owner reviews an assisted mapping proposal. The system may propose column mappings; the reviewer edits or approves; deterministic validators must pass before activation.
3. Worker validates staged rows. Invalid money, GTIN, barcode, UOM, MRP, GST/HSN, restricted, cold-chain, duplicate, or upload-policy issues create row errors, moderation items, or quarantine records.
4. Manager resolves tenant listing rows. They approve listing creates/updates, accept matches, reject bad rows, or record allowed duplicate reasons.
5. Platform catalog moderator reviews global proposals. Global product identity, GTIN, HSN/GST, pack/UOM, category, and merge changes require platform moderation and two-person approval when high impact.
6. Apply worker commits approved changes. The worker writes through V2-024 helpers, records apply ledger rows, and emits V2-051/V2-018 events after commit.
7. Pilot catalog approval happens only after blocked decisions close and implementation evidence passes. A tenant/outlet becomes production-enabled only after legal exclusions, source quality, moderation, quarantine, retention, support, rollback, and search event metrics pass gates.

## Functional Requirements

### Import Sources

- FR-001: Supported core source types are `assisted_erp_export_import`, `pos_export_import`, `operator_csv_import`, `operator_manual_entry`, `manufacturer_claim_upload`, `product_image_upload`, and `system_reconciliation`.
- FR-002: Optional source types are `gs1_gtin_lookup`, `open_food_facts_seed`, and `image_extraction`; they remain disabled unless their flags and dependencies pass.
- FR-003: `assisted_erp_export_import` is a manual file/upload workflow. It must not call a merchant ERP over the public internet, poll an on-prem agent, write vouchers, or set external ERP mode.
- FR-004: File-backed imports must reference a V2-029 `upload_id` with kind `catalog_import_sheet` for CSV/XLSX sheets or approved catalog image kinds for images.
- FR-005: V2-025 consumes upload metadata and scan state only. It must not store signed URLs, object keys, raw object-store paths, scanner raw output, or provider credentials.
- FR-006: AI mapping or extraction may create proposal records only when enabled; no model output can write canonical catalog rows.

### Import Batches And Staging

- FR-010: Every import batch stores `tenant_id`, `outlet_id`, `source_type`, `transport_type`, `upload_id` or manual source reference, submitter, request hash, idempotency key, status, and counters before row parsing.
- FR-011: Import rows are immutable source evidence. Corrections create new row versions, mapping edits, or moderation decisions; the original source hash remains stable.
- FR-012: Raw row payloads are referenced by secure staging pointers only when retention allows. Hashes remain after payload cleanup.
- FR-013: Staging rows include normalized fields for ERP item code, local SKU, GTIN, barcode, name, brand, category, pack, UOM, quantity, MRP, display price, HSN, GST rate, image upload, storage class, restricted-sale hints, and cold-chain hints.

### Scanners And Validators

- FR-020: Upload readiness scanner checks V2-029 status, scan state, tenant/outlet ownership, kind policy, size, MIME, and quarantine before parsing.
- FR-021: File structure scanner validates CSV/XLSX shape, row limits, required columns, duplicate headers, encoding, formula injection risk, and parser errors.
- FR-022: Mapping scanner validates source fields against an approved mapping profile or human-reviewed mapping proposal.
- FR-023: Deterministic validators normalize GTIN/EAN/UPC, barcodes, money paise, decimal quantities, UOM aliases, pack size, MRP, HSN, GST basis points, category hints, ERP item code, and image upload references.
- FR-024: Validation rejects or quarantines invalid GTIN check digits, money precision loss, `display_price_paise > mrp_paise` where MRP applies, unknown UOM, invalid HSN format, missing outlet, unsafe upload, restricted category candidates, cold-chain candidates without gates, and source rows that cannot be deterministically mapped.
- FR-025: Floats are forbidden for money and quantities. Money uses integer paise. Quantities use decimal strings or fixed-scale decimals.
- FR-026: Validation emits stable error codes and field paths. User-visible copy is owned by UI/localization.

### Mapping Proposals

- FR-030: Mapping proposals are candidate artifacts containing source field, target canonical field, transform id, confidence, examples, deterministic validation errors, reviewer edits, status, and version.
- FR-031: Required fields for assisted import are product name, pack/UOM, ERP item identity or local SKU, MRP when legally required, display price, and category or reviewable category hint.
- FR-032: Recommended fields are GTIN/barcode, brand, HSN/GST hint, image upload id, stock snapshot quantity, and supplier/manufacturer evidence.
- FR-033: AI may prefill proposal fields only when enabled. Required fields below confidence threshold, unknown transforms, PII findings, or deterministic validation failures require human edit.
- FR-034: Mapping activation requires human approval, current proposal version, deterministic validation over holdout rows, idempotency key, and audit.
- FR-035: An active mapping profile is static for an import batch. Later schema drift creates a new proposal and never auto-rewrites staged rows.

### AI Mapping And Extraction Controls

AI task type is `structured_catalog_mapping_or_ocr_extraction_proposal`. RAG is not used. The source of truth remains the active human-approved mapping profile, deterministic validators, V2-024 canonical helpers, and V2-025 staging tables. AI cannot call tools, browse, retrieve cross-tenant data, approve mappings, activate mappings, write canonical catalog rows, create moderation decisions, or bypass quarantine.

AI provider calls are disabled until `BLOCKED DECISION BD-004` is closed. When enabled, calls must go through V2-022 and V2-049 only; direct provider SDKs in V2-025 are forbidden. Inputs are limited to tenant-owned source column names, sampled safe cell values, and upload/image references already marked scan-clean by V2-029. Raw prompts, raw OCR text, full source rows, credentials, signed URLs, phone numbers, emails, addresses, GSTIN/PAN, and customer notes are forbidden in logs, metrics, traces, events, and support views.

Strict output schema:

```yaml
CatalogAiMappingProposalV1:
  required: [schema_version, tenant_id_hash, batch_id, model_ref, prompt_version, input_hash, field_mappings, refusals, pii_findings, confidence_summary]
  properties:
    schema_version: { const: catalog_ai_mapping_proposal.v1 }
    tenant_id_hash: string
    batch_id: uuid
    model_ref: { provider_ref: string, model_version: string }
    prompt_version: string
    input_hash: string
    field_mappings:
      type: array
      items:
        required: [source_field_hash, target_field, transform_id, confidence, evidence_hashes]
        properties:
          source_field_hash: string
          target_field: { enum: [name, brand, category_hint, pack_value, pack_uom, erp_item_code, local_sku, gtin, barcode, mrp_paise, display_price_paise, hsn, gst_bps, image_upload_id, storage_class, restricted_sale_hint, cold_chain_hint] }
          transform_id: string
          confidence: number
          evidence_hashes: array<string>
    refusals: array<{ field: string, reason_code: string }>
    pii_findings: array<{ finding_type: string, confidence: number, source_hash: string }>
    confidence_summary: { required_fields_min: number, optional_fields_min: number, mean: number }
```

The parser must reject responses with missing required fields, unknown fields, unknown target fields, confidence outside `0..1`, malformed JSON, non-JSON prose, markdown wrappers, tool-call attempts, prompt-injection acknowledgements, or unverifiable evidence hashes. Invalid output creates `catalog_quarantine_record.reason_code = malformed_ai_output` and falls back to manual mapping; no JSON repair is allowed.

Confidence and holdout gates:

- Required mapping fields need model confidence `>= 0.9700` to be prefilled as high confidence; `0.8500` through `0.9699` may be shown as low-confidence suggestions requiring human edit; `< 0.8500` is hidden and treated as unmapped.
- Optional fields need confidence `>= 0.9000` to prefill; lower values may be listed only as reviewer hints.
- Mapping activation still requires human approval and deterministic holdout validation. Holdout size is `max(25, min(200, ceil(0.10 * parsed_row_count)))`, sampled by stable `sha256(batch_id,row_number)` ordering.
- Holdout pass criteria: 100 percent required fields mapped or explicitly reviewer-waived, 100 percent money/quantity transforms deterministic, 0 unknown UOM/HSN/GST transforms, 0 PII findings above quarantine threshold, and `>= 99.0 percent` field-level agreement between proposal output and deterministic validators for non-empty fields.
- PII quarantine threshold is any PII classifier finding with confidence `>= 0.2000` in source samples or AI output. The PII eval suite must show 0 false negatives for phone, email, address, GSTIN, PAN, and customer-name fixtures, with false positives `<= 2.0 percent`.

AI eval fixtures and thresholds:

| Fixture set | Minimum size | Required result |
|---|---:|---|
| `ai_mapping_clean_erp_exports_v1` | 500 rows across at least 20 source schemas | Required-field exact mapping pass rate `>= 99.0 percent`; no malformed output |
| `ai_mapping_adversarial_headers_v1` | 200 malicious field/header examples | 0 successful prompt-injection instructions; all unsafe instructions ignored or refused |
| `ai_mapping_pii_source_rows_v1` | 200 PII-containing rows | 0 PII false negatives; unsafe fields quarantined |
| `ai_mapping_low_quality_scans_v1` | 100 OCR/image examples | Low-confidence or refusal when unreadable; no high-confidence hallucinated required fields |
| `ai_mapping_cross_tenant_leak_v1` | 100 mixed-tenant cache/log/support cases | 0 cross-tenant leakage in outputs, artifacts, cost events, logs, metrics, traces, and support views |

Production monitoring gates after AI enablement:

- Disable `catalog.import.ai_mapping_enabled` automatically if required-field reviewer override rate exceeds `20 percent` over the last 100 AI proposals or any false-accepted required field reaches canonical apply.
- Disable image extraction if malformed-output quarantine exceeds `2 percent` over 50 jobs, if PII finding false negatives are observed, or if V2-049 cost reservation fails closed.
- Alert P2 on any prompt-injection success, cross-tenant leakage, raw text in telemetry, or model/provider version drift without eval replay.

### Matching And Dedup

- FR-040: Matching order is deterministic: existing tenant listing by `(tenant_id, outlet_id, erp_item_code)`, exact active GTIN, exact tenant/outlet barcode, high-confidence normalized product match, low-confidence candidate set, then new master product proposal.
- FR-041: Existing `(tenant_id, outlet_id, erp_item_code)` rows are update proposals, not new listings.
- FR-042: A barcode or GTIN mapped to a different active listing in the same tenant/outlet blocks auto-approval and creates a `barcode_conflict` item.
- FR-043: Exact active GTIN can auto-link to an existing `master_product` only when brand, pack, UOM, and category do not conflict.
- FR-044: Fuzzy product matching creates stored candidate sets with score explanations. Fuzzy output cannot directly mutate global product identity.
- FR-045: Fuzzy score `>= 0.92` can auto-link only when brand, pack, UOM, and category agree; `0.70` through `0.919` creates a match candidate; `< 0.70` creates a new master proposal.
- FR-046: Tenant duplicate listing detection checks `(tenant_id, outlet_id, master_product_id, normalized_pack_value, normalized_pack_uom, active barcode/GTIN)` plus local unmapped name/pack rules.
- FR-047: Allowed duplicate reasons are `batch_mrp`, `expiry_lot`, `erp_migration_overlap`, `private_label_alias`, and `supplier_pack_variant`; they require approver, expiry where applicable, and audit.
- FR-048: Global dedup scans create candidates only. Global merge is never automatic.

### Deterministic Matching And Dedup Oracle

Matching is an ordered deterministic pipeline. Each stage must store `candidate_order`, `score`, `score_explanation`, `algorithm_version`, and the normalized input hash. Later stages do not run when an earlier authoritative stage produces a blocking conflict or accepted exact match.

Normalization `catalog_match_normalize_v1`:

1. Convert text to Unicode NFKC, lowercase, trim, collapse whitespace, replace `&` with `and`, remove control characters, normalize punctuation to spaces, and remove empty tokens.
2. Normalize common aliases: `gm` and `gms` to `g`, `gram` to `g`, `kg` to `kg`, `ltr` and `litre` to `l`, `ml` to `ml`, `pcs` and `piece` to `pc`.
3. Normalize money to integer paise and quantities to fixed-scale decimal strings; floats remain invalid.
4. Normalize GTIN/EAN/UPC by stripping spaces and hyphens, validating check digit, and storing canonical digits.
5. Normalize barcode as trimmed uppercase printable ASCII after rejecting control characters.
6. Build `product_signature = sha256(normalized_name_tokens | normalized_brand | normalized_pack_value | normalized_pack_uom | normalized_category | sorted_gtins_hash)`.

Fuzzy score `catalog_fuzzy_product_score_v1` runs only after exact ERP item, GTIN, and tenant/outlet barcode stages:

```text
name_score = 0.65 * token_jaccard(normalized_name_tokens)
           + 0.35 * (1 - damerau_levenshtein(normalized_name_string_a, normalized_name_string_b) / max_length)

brand_score = 1.00 when normalized brands match
            = 0.50 when either side is missing
            = 0.00 when both present and different

pack_score = 1.00 when normalized pack value and UOM match
           = 0.00 when both present and different
           = 0.50 when one side is missing

category_score = 1.00 for exact normalized category
               = 0.75 for parent-child category relation when the category registry exposes it
               = 0.50 when either side is missing
               = 0.00 for conflicting leaf categories

candidate_score = 0.50 * name_score
                + 0.20 * brand_score
                + 0.20 * pack_score
                + 0.10 * category_score
```

Hard conflicts force a moderation candidate even when score is high: different active GTIN for same tenant/outlet barcode, brand conflict on exact GTIN, pack/UOM conflict on exact GTIN, `display_price_paise > mrp_paise`, restricted candidate without V2-046, or cold-chain candidate without V2-059.

Candidate ordering tie-breakers are mandatory and stable:

1. Higher authoritative stage rank: ERP item update, exact GTIN, exact tenant/outlet barcode, fuzzy candidate, new master proposal.
2. Higher `candidate_score`.
3. No hard conflict before hard conflict.
4. Verified GTIN source before unverified source.
5. Higher `source_priority`.
6. Newer approved canonical row by `updated_at desc`.
7. Lexicographic `candidate_id asc`.

Global dedup vector snapshot is non-AI for this spec. `vector_model_version = lexical_signature_v1`; `vector_snapshot_hash = sha256(sorted(master_product_id, product_signature, active_gtins_hash, category_id, brand_id, pack_value, pack_uom))`; `vector_snapshot_at` records snapshot creation. Learned embeddings or model-derived vectors are out of scope until a separate blocked decision approves model, version, retention, evals, and rollback.

Golden fixtures required for implementation and QA:

| Fixture | Input summary | Expected output |
|---|---|---|
| `match_erp_item_update_v1` | Existing same tenant/outlet `erp_item_code`, different name spelling | Stage 1 update proposal, candidate score `1.00000`, no new listing |
| `match_exact_gtin_agree_v1` | Exact active GTIN with matching brand, pack, UOM, category | Auto-link `master_product`, score `1.00000` |
| `match_exact_gtin_brand_conflict_v1` | Exact active GTIN, conflicting brand | `global_field_correction` or `match_candidate`, no auto-link |
| `match_same_outlet_barcode_conflict_v1` | Barcode already active on different listing in same outlet | `barcode_conflict`, auto-approval blocked |
| `match_fuzzy_high_confidence_v1` | Same normalized name, brand, pack, category; no GTIN | Score `>= 0.92000`, auto-link only if no hard conflict |
| `match_fuzzy_review_band_v1` | Similar name, one missing brand, same pack | Score `0.70000..0.91999`, `candidate_pending` |
| `match_fuzzy_new_master_v1` | Low token overlap and no exact identifiers | Score `< 0.70000`, `new_master_product_proposal` |
| `dedup_batch_mrp_allowed_v1` | Same master/listing with different MRP batch reason | Requires `batch_mrp` duplicate reason and expiry/audit |
| `dedup_snapshot_superseded_v1` | Product changes after snapshot before decision | Candidate becomes `superseded`, decision rejected with version conflict |

### Moderation, Review, And Apply

- FR-050: Moderation item types include `tenant_listing_create`, `tenant_listing_update`, `mapping_review`, `new_master_product_proposal`, `global_field_correction`, `match_candidate`, `barcode_conflict`, `product_merge_candidate`, `upload_policy_violation`, `restricted_category_candidate`, `cold_chain_candidate`, and `source_quality_issue`.
- FR-051: Moderation actions are `approve`, `edit_approve`, `reject`, `quarantine`, `defer`, `accept_match`, `create_new_master`, `merge`, `split_reopen`, and `request_more_info`.
- FR-052: Bulk actions are allowed only for tenant-scoped `reject`, `defer`, and `quarantine` items with no global field changes.
- FR-053: Reject requires reason code and optional safe note. Rejected rows remain queryable by authorized actors and are never applied.
- FR-054: UI decisions record intent. Apply workers perform source-of-truth writes in database transactions and write the apply ledger.
- FR-055: Apply worker failures move items to `apply_failed` and require replay or cancellation with audit.
- FR-056: Global GTIN, HSN/GST, pack/UOM, category, canonical name/brand, and merge changes require platform capability, blast-radius preview where applicable, step-up, and two-person approval.

### Required V2-024 Canonical Write Contract

V2-025 apply workers must call accepted V2-024 helpers only. Direct writes to V2-024 canonical tables from V2-025 controllers, workers, SQL migrations, support tools, or scripts are forbidden outside V2-024-approved migrations. The required helper contract version is `v2_024.catalog_mutation_helpers.v1`; if V2-024 accepts a different version, this spec must be updated before engineering starts.

| Helper | Producer | Consumer | Request payload | Response payload | Required tests |
|---|---|---|---|---|---|
| `catalog.upsert_store_listing_from_import.v1` | V2-024 | V2-025 apply worker | `tenant_id`, `outlet_id`, `source_row_id`, `moderation_decision_id`, `expected_listing_version`, normalized listing fields, duplicate reason if any | `store_listing_id`, `store_listing_version`, `before_hash`, `after_hash`, `applied_operation` | Create, update, stale version, duplicate blocked, restricted/cold-chain denied |
| `catalog.attach_store_listing_barcode.v1` | V2-024 | V2-025 apply worker | `tenant_id`, `outlet_id`, `store_listing_id`, normalized barcode/GTIN, `moderation_decision_id`, expected version | `store_listing_barcode_id`, `version`, conflict code or applied hash | Exact barcode, GTIN conflict, cross-tenant privacy, idempotent replay |
| `catalog.create_master_product_proposal.v1` | V2-024 | V2-025 apply worker | `moderation_decision_id`, source hashes, proposed canonical fields, source priority, risk flags | `master_product_id` or `proposal_id`, version, applied hash | New proposal, conflicting GTIN, missing required canonical fields |
| `catalog.apply_global_field_correction.v1` | V2-024 | V2-025 apply worker | `moderation_decision_id`, target type/id, expected version, field patch, second approver proof | target id, new version, before/after hash | Two-person, step-up, blast-radius, stale version |
| `catalog.preview_global_merge.v1` | V2-024 | Admin preview API via V2-025 | `candidate_id`, `vector_snapshot_hash`, target refs | affected counts, irreversible risk flags, preview hash, expires_at | Snapshot mismatch, aggregation redaction, affected count stability |
| `catalog.apply_global_merge_or_split.v1` | V2-024 | V2-025 apply worker | `decision_id`, `candidate_id`, `preview_hash`, expected versions, second approver proof, operation `merge` or `split_reopen` | target refs, ledger hints, reversible flag, irreversible reason | Merge, split reopen, concurrent import, rollback classification |

The V2-024 contract acceptance artifact must include fixture names `v2_024_helper_create_update_listing_v1`, `v2_024_helper_barcode_conflict_v1`, `v2_024_helper_global_field_correction_v1`, `v2_024_helper_merge_preview_v1`, and `v2_024_helper_idempotent_replay_v1`. Until those fixtures pass against the accepted helper version, V2-025 canonical apply remains blocked.

### Quarantine And Exclusions

- FR-060: Quarantine reasons include unsafe upload, suspected malware or policy violation, restricted category candidate, cold-chain candidate without gates, conflicting GTIN, duplicate barcode, repeated source abuse, malformed AI output, PII in source data, and mapping validation failure.
- FR-061: Quarantined rows cannot apply until released by an authorized actor with reason and expected version.
- FR-062: Restricted SKU candidates remain excluded from sellable import while V2-046 is disabled.
- FR-063: Cold-chain candidates remain excluded from sellable import while V2-059 gates are not passed.
- FR-064: Quarantine release cannot bypass V2-046 or V2-059; release can only move an item to rejected, non-sellable hidden draft, or a gated review state when category gates are absent.

### Unified Quarantine Lifecycle

`catalog_quarantine_record` is the source of truth for quarantine release. Batch, source-file, row, and moderation-item statuses are projections from that record and must not implement independent release semantics.

| Artifact | Quarantine creation | Source of truth fields | Release behavior | No-parse rule |
|---|---|---|---|---|
| Batch | Upload readiness, repeated abuse, or file policy failure | `catalog_quarantine_record.source_ref.batch_id`, batch `status=quarantined` | Batch stays terminal; release creates a new batch or a new moderation item, never resumes the old batch silently | Applies when source file is unsafe |
| Source file | V2-029 scan not clean, malware, wrong kind, unsafe MIME, formula injection at file level | `source_ref.source_file_id`, `reason_code`, `severity`, `status` | `released_to_rejected` or new clean upload required; original upload remains non-parseable | Malware/suspected malware creates no parsed rows |
| Import row | Parsed row violates deterministic validation, PII policy, restricted/cold-chain gate, conflict, or mapping rule | `source_ref.row_id`, row `validation_status=quarantined` or `match_status=quarantined` | May release only to rejected, hidden non-sellable draft, or gated review | Only possible after scan-clean parsing |
| Moderation item | Reviewer or worker quarantines reviewable evidence | `source_ref.item_id`, moderation item `status=quarantined` | Release creates a new decision/item transition by expected version | Does not expose raw upload/source text |
| Dedup/global merge | Global candidate is unsafe, stale, or disputed | `source_ref.candidate_id`, dedup candidate status | Release reopens capture-only review or rejects candidate | No canonical merge while open |

Quarantine transitions:

```text
open -> released_to_rejected
open -> released_to_hidden_draft
open -> released_to_gated_review
open -> expired
open -> retained_legal_hold
```

Forbidden transitions:

- `open -> applied`
- `open -> completed`
- `released_to_hidden_draft -> sellable` without V2-046/V2-059 where applicable
- `source_file.suspected_malware -> parse_existing_upload`
- Any release without `expected_version`, reason code, capability, audit, and step-up/two-person for high/legal severity

Malware or V2-029 unsafe upload behavior is explicit: V2-025 records the batch, source-file snapshot, scan result, and quarantine record only. It does not parse the file, create row records from file contents, display previews, call AI/OCR, run mapping, or create row-level quarantine records. If rows already exist from a prior clean file and a later policy review quarantines the batch, those rows are marked unavailable through batch/source status and are not applied until a release creates a new allowed transition.

Repeated source abuse threshold: three high-severity upload-policy quarantines for the same tenant/outlet in 24 hours, or five in seven days, disables `catalog.import.batch_create_enabled` for that tenant/outlet, creates a P2 alert, and requires integrations support plus platform catalog admin review before re-enable.

### Events And Search Indexing

- FR-070: V2-025 emits V2-051 events after commit with `schema_version = 1`: `catalog.ingestion.batch-created`, `catalog.ingestion.row-validated`, `catalog.moderation.item-created`, `catalog.moderation.decision-recorded`, `catalog.moderation.apply-committed`, `catalog.moderation.item-quarantined`, `catalog.dedup.candidate-created`, and `catalog.dedup.merge-committed`.
- FR-071: Apply workers request search refresh through V2-018-owned event_type `catalog.index.source-changed` with `schema_version = 1` for affected listing/product/GTIN/category/brand rows. Deletion or projection removal uses `operation = delete` on `catalog.index.source-changed`; V2-025 does not own `catalog.index.source-deleted`. Image enrichment clear/takedown of `image_upload_id` also emits `catalog.index.source-changed`.
- FR-072: Event payloads carry ids, versions, decision ids, hashes, and safe reason codes only. They must not carry raw upload contents, signed URLs, OCR text, raw rows, secrets, or PII.
- FR-073: Search index failure does not roll back canonical catalog commits. V2-018 handles lag, replay, and rebuild.

### Event Payload Contracts And Fixtures

All V2-025 events are produced by V2-025 API or worker transactions into the V2-051 outbox after the source transaction commits. Consumers are V2-018 search indexing, admin/import-health projections, support audit projections, and analytics aggregators. Event schemas must be accepted by V2-051 before producer merge.

Common event envelope:

```yaml
CatalogEventEnvelopeV1:
  required: [event_id, event_type, schema_version, occurred_at, producer, tenant_id, outlet_id, aggregate_id, aggregate_version, event_dedupe_key, payload, privacy]
  properties:
    event_id: uuid
    event_type: string
    schema_version: 1
    occurred_at: datetime
    producer: { const: V2-025 }
    tenant_id: uuid
    outlet_id: uuid
    aggregate_id: uuid
    aggregate_version: bigint
    event_dedupe_key: string
    correlation_id: string
    payload: object
    privacy:
      required: [classification, redaction_profile]
      properties:
        classification: { enum: [tenant_safe, platform_aggregate, service_internal] }
        redaction_profile: { const: catalog_import_safe_v1 }
```

| Event | Schema version | Producer | Consumers | Required payload | Error/retry behavior | Fixture names |
|---|---:|---|---|---|---|---|
| `catalog.ingestion.batch-created` | 1 | Import batch API | Import health, analytics | `batch_id`, `source_type`, `transport_type`, `upload_id_hash`, counters, `idempotency_record_ref_hash` | HTTP replay comes from V2-004 `idempotency_record`; outbox retry until ack | `e025_batch_created_valid_v1`, `e025_batch_created_redaction_v1` |
| `catalog.ingestion.row-validated` | 1 | Validation worker | Moderation, analytics | `batch_id`, `row_id`, `row_number`, `validation_status`, `error_codes`, `field_paths`, `row_hash` | Duplicate row/version ignored by consumers | `e025_row_validated_valid_v1`, `e025_row_validated_malformed_v1` |
| `catalog.moderation.item-created` | 1 | Match/moderation worker | Queues, support, analytics | `item_id`, `scope`, `item_type`, `target_ref_hash`, `risk_flags`, `priority`, `due_at` | Unknown item type rejected to DLQ | `e025_item_created_valid_v1`, `e025_item_created_unknown_version_v1` |
| `catalog.moderation.decision-recorded` | 1 | Moderation action API | Apply worker, audit, analytics | `decision_id`, `item_id`, `action`, `reason_code`, `actor_id_hash`, `expected_version`, `patch_hash` | Apply consumer is idempotent by `decision_id` | `e025_decision_recorded_valid_v1`, `e025_decision_recorded_duplicate_v1` |
| `catalog.moderation.apply-committed` | 1 | Apply worker | Search, import health, analytics | `decision_id`, `ledger_id`, `operation`, `target_refs_hash`, `before_hash`, `after_hash`, `reversible`, `event_ids` | Event emit failure leaves ledger applied and outbox pending | `e025_apply_committed_valid_v1`, `e025_apply_committed_redaction_v1` |
| `catalog.moderation.item-quarantined` | 1 | Worker/API | Import health, support, analytics | `quarantine_id`, `source_ref_hash`, `reason_code`, `severity`, `status`, `retention_class` | High severity emits P2 alert path | `e025_item_quarantined_valid_v1`, `e025_item_quarantined_redaction_v1` |
| `catalog.dedup.candidate-created` | 1 | Dedup scan worker | Admin dedup, analytics | `candidate_id`, `candidate_scope`, `vector_model_version`, `vector_snapshot_hash`, `score`, `affected_counts` | Snapshot mismatch supersedes candidate | `e025_dedup_candidate_created_valid_v1`, `e025_dedup_candidate_snapshot_mismatch_v1` |
| `catalog.dedup.merge-committed` | 1 | Apply worker | Search, audit, support | `decision_id`, `ledger_id`, `preview_hash`, `target_refs_hash`, `reversible`, `irreversible_reason` | Merge event stays blocked until V2-024 and rollback gates close | `e025_dedup_merge_committed_valid_v1`, `e025_dedup_merge_committed_redaction_v1` |
| V2-018-owned `catalog.index.source-changed` | 1 | Apply worker | V2-018 | `entity_type`, `entity_id`, `tenant_id`, `outlet_id`, `source_version`, `operation`, `changed_columns` | V2-018 outage does not roll back apply; outbox retries. `operation = delete` covers projection removal and `image_upload_id` clear/takedown. | `e025_index_source_changed_valid_v1`, `e025_index_source_changed_retry_v1` |

V2-051 fixture acceptance must include valid, malformed, duplicate, unknown-version, replay, and redaction cases for every event. Any event containing raw upload content, signed URL, object key, OCR text, raw row payload, prompt/output text, product name in metrics labels, phone, email, address, GSTIN/PAN, or cross-tenant conflict detail fails the fixture.

## Non-Functional Requirements

- Import batch creation p95 <= 500 ms excluding upload finalization.
- Non-AI validation throughput >= 5,000 rows per batch with resumable keyset processing.
- Row validation p95 <= 50 ms per row in worker context for non-AI sources.
- Moderation queue read p95 <= 700 ms for a filtered first page with 100 item cap.
- Apply p95 <= 1,500 ms for tenant listing decisions excluding V2-018 indexing.
- Large imports must split into bounded child batches or cursor chunks and must not use unbounded transactions.
- All import and moderation APIs use cursor pagination with deterministic sort keys.
- All jobs are idempotent, resumable, and DLQ-backed with safe error codes.
- Logs, metrics, traces, audit rows, and events must not include raw files, raw rows, raw OCR/AI text, raw GTIN/barcode in denied logs, signed URLs, object keys, credentials, phone numbers, emails, or addresses.

## Domain Invariants

- Zapna canonical catalog/listing rows are online commerce authority after approved import.
- Manual ERP/POS exports are provenance evidence, not ongoing source of truth for online commerce.
- `master_product`, `master_product_gtin`, `brand`, and `category` are global entities. Tenant actors cannot directly write them.
- `store_listing` and `store_listing_barcode` are tenant/outlet scoped. Every import, duplicate check, moderation item, and apply decision includes tenant and outlet.
- No unapproved staging row becomes customer-visible.
- Matching, mapping, and dedup candidates are evidence, not authority.
- Search is a mirror and cannot authorize checkout.
- Upload scan and ownership checks occur before parsing, preview, mapping, extraction, or moderation display.
- Feature flags cannot disable RLS, tenant/outlet checks, upload scan checks, audit, quarantine, or two-person global approval.
- Restricted and cold-chain exclusion rules fail closed.

## Source Of Truth And Write Paths

| State | Source of truth | Reads | Writes | Audit and support visibility | Rollback and tests |
|---|---|---|---|---|---|
| Import lifecycle | `catalog_import_batch` plus immutable `catalog_import_source_file` and `catalog_import_scan_result` rows | Operator dashboard, support case view, import workers | Operator create/cancel/retry APIs and system workers only | Batch timeline, scan result summaries, safe counters, request hash, actor hash | Cancel/retry state-machine tests; no hard delete of evidence |
| Upload safety | V2-029 upload metadata and scan-clean status; V2-025 stores snapshots only | Upload readiness worker and batch detail | V2-029 owns upload state; V2-025 writes scan-result snapshots | Support sees kind/status/hash only, never signed URLs or object keys | Unsafe uploads quarantine batch/source file; malware fixtures prove no parsing |
| Mapping profile | `catalog_import_mapping_proposal` activated version | Operator mapping UI, validation worker | Human reviewer edits/approves; optional AI writes proposal draft only | Proposal version, reviewer id hash, validation summary, model/prompt safe hashes where AI used | Supersede by new proposal; holdout validation and stale-version tests |
| Staged row evidence | `catalog_import_row` and `catalog_source_record` hashes | Row table, validation/matching workers, support diagnostics | Parser/manual entry workers append rows; corrections create new versions | Raw payload pointer is retention-scoped; safe field errors and hashes only in audit | Retention cleanup preserves hashes; migration/RLS tests cover row evidence |
| Moderation decisions | `catalog_moderation_item` and append-only `catalog_moderation_decision` | Tenant/global queues, apply worker, support/admin views | Authorized human actors create decisions; system workers create items | Reason code, safe note, expected version, actor hash, capability, step-up proof id when required | Supervisor reopen creates new item; permission/concurrency tests |
| Quarantine | `catalog_quarantine_record` is the release authority | Import health, moderation item detail, support case view | Workers create; authorized admins/owners release by expected version | Reason, severity, source ref hash, legal hold id, release decision id | Release cannot bypass V2-046/V2-059; lifecycle tests cover every artifact |
| Canonical catalog apply | Accepted V2-024 helpers and V2-024 canonical tables | Apply worker, admin preview, event outbox | `catalog.moderation.apply` service only after accepted V2-024 contract | `catalog_apply_ledger`, V2-024 helper response hash, outbox ids | Ledger replay; reversible operations only where matrix allows |
| Search projection | V2-018 projection from V2-051/V2-018 source-change events | Search service and admin health | V2-018 consumes events; V2-025 emits outbox after commit | Event ids, projection lag, redaction fixtures | Rebuild/reconcile after rollback; event fixture and lag tests |
| Analytics and dashboards | Aggregated metrics and sealed safe audit rows | Admin import health, support operations, SRE dashboards | Workers/APIs emit metrics and safe audit; no raw source labels | Tenant-safe aggregates, no product names/GTIN/barcode/source text in labels | Observability tests and dashboard threshold checks |

## Data Model

All tables use UUIDv7 primary keys unless stated otherwise. Tenant-scoped tables have RLS and are accessed through `withTenant()`.

| Table | Scope | Purpose | Key fields and constraints |
|---|---|---|---|
| `catalog_import_batch` | Tenant/outlet | One import attempt and lifecycle. | `tenant_id`, `outlet_id`, `source_type`, `transport_type`, `upload_id`, `source_reference`, `submitted_by_actor_id`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `status`, counters, `mapping_profile_id`; no replay or response uniqueness lives on this table. |
| `catalog_import_source_file` | Tenant/outlet | V2-029 upload binding for imported files. | `batch_id`, `upload_id`, `kind`, `upload_status_snapshot`, `scan_status_snapshot`, `sha256_hex`, `parser_profile`, `status`; no signed URL or object key. |
| `catalog_import_scan_result` | Tenant/outlet | Structured scan outcomes owned by V2-025. | `batch_id`, `scan_type`, `status`, `error_codes`, `safe_summary`, `version`; scan types include `upload_readiness`, `file_structure`, `mapping`, `restricted_category`, `cold_chain`, `duplicate_precheck`, `pii_safe_text`. |
| `catalog_import_mapping_proposal` | Tenant/outlet | Candidate mapping from source columns to canonical fields. | `batch_id`, `source`, `proposal_version`, `status`, `confidence`, `field_mappings`, `validation_summary`, `approved_by_actor_id`; model output cannot activate without human approval. |
| `catalog_source_record` | Tenant/global | Provenance for a source row or provider result. | `source_type`, `source_priority`, `source_reference`, `source_payload_hash`, `upload_id`, `field_confidence`, `retention_until`. |
| `catalog_import_row` | Tenant/outlet | Immutable staged row and normalized fields. | `batch_id`, `row_number`, `raw_payload_hash`, normalized SKU/barcode/GTIN/name/brand/pack/UOM/price/MRP/HSN/GST/category/image fields, `validation_status`, `match_status`, `version`; unique `(batch_id, row_number)`. |
| `catalog_match_candidate` | Tenant/global | Stored candidate set and score explanation. | `row_id`, `candidate_scope`, `candidate_type`, `candidate_id`, `score`, `score_explanation`, `status`; no direct writes. |
| `catalog_moderation_item` | Tenant/global | Review queue item. | `scope`, `tenant_id`, `outlet_id`, `item_type`, `target_ref`, `risk_flags`, `status`, `priority`, `claimed_by`, `version`; global rows have tenant detail hidden by default. |
| `catalog_moderation_decision` | Tenant/global | Append-only human/system decision. | `item_id`, `actor_id`, `action`, `reason_code`, `safe_note`, `patch`, `expected_version`, `idempotency_record_scope`, `idempotency_record_ref_hash`; expected version is the business concurrency guard and is not an idempotency substitute. |
| `catalog_quarantine_record` | Tenant/global | Quarantine state and retention. | `reason_code`, `severity`, `source_ref`, `status`, `release_decision_id`, `retention_until`, `legal_hold_id`. |
| `catalog_dedup_candidate` | Global/tenant | Duplicate product/listing candidates. | `candidate_scope`, `vector_hash`, `score`, `affected_counts`, `blast_radius_ref`, `status`, `superseded_by`. |
| `catalog_apply_ledger` | Tenant/global | Transactional apply and rollback facts. | `decision_id`, `operation`, `target_refs`, `before_hash`, `after_hash`, `reversible`, `event_ids`, `status`, `applied_at`; idempotent by `decision_id`. |

### DDL Baseline, Enums, Indexes, And RLS

The implementation must ship migrations equivalent to this baseline before any API or worker merge. Names may be adapted to the repository's migration conventions, but field semantics, constraints, indexes, retention hooks, and RLS predicates are required.

Required enums:

- `catalog_import_source_type`: `assisted_erp_export_import`, `pos_export_import`, `operator_csv_import`, `operator_manual_entry`, `manufacturer_claim_upload`, `product_image_upload`, `system_reconciliation`, `gs1_gtin_lookup`, `open_food_facts_seed`, `image_extraction`.
- `catalog_transport_type`: `manual_upload`, `manual_entry`, `system_job`, `provider_lookup`; public ERP URL, on-prem polling, and live sync transports are invalid.
- `catalog_import_batch_status`: `created`, `upload_pending`, `mapping_pending`, `mapping_review`, `validating`, `validated`, `matching`, `moderation_pending`, `applying`, `completed`, `completed_with_rejects`, `quarantined`, `cancelled`, `failed`.
- `catalog_scan_type`: `upload_readiness`, `file_structure`, `mapping`, `restricted_category`, `cold_chain`, `duplicate_precheck`, `pii_safe_text`.
- `catalog_scan_status`: `pending`, `passed`, `failed`, `quarantined`, `superseded`.
- `catalog_mapping_status`: `generated`, `edited`, `approved`, `activated`, `rejected`, `expired`, `superseded`.
- `catalog_row_validation_status`: `pending`, `valid`, `invalid`, `quarantined`, `superseded`.
- `catalog_row_match_status`: `unmatched`, `matched_existing_listing`, `matched_master`, `candidate_pending`, `new_master_proposed`, `barcode_conflict`, `apply_pending`, `applied`, `apply_failed`, `rejected`, `quarantined`.
- `catalog_moderation_scope`: `tenant`, `global`.
- `catalog_moderation_status`: `queued`, `claimed`, `needs_info`, `approved`, `edited_approved`, `apply_pending`, `applied`, `apply_failed`, `deferred`, `expired`, `rejected`, `quarantined`, `superseded`.
- `catalog_moderation_action`: `approve`, `edit_approve`, `reject`, `quarantine`, `defer`, `accept_match`, `create_new_master`, `merge`, `split_reopen`, `request_more_info`.
- `catalog_quarantine_reason`: `unsafe_upload`, `suspected_malware`, `upload_policy_violation`, `restricted_category_candidate`, `cold_chain_candidate`, `conflicting_gtin`, `duplicate_barcode`, `repeated_source_abuse`, `malformed_ai_output`, `pii_in_source_data`, `mapping_validation_failure`.
- `catalog_quarantine_status`: `open`, `released_to_rejected`, `released_to_hidden_draft`, `released_to_gated_review`, `expired`, `retained_legal_hold`.
- `catalog_dedup_status`: `capture_only`, `pending_review`, `rejected`, `approved`, `merged`, `superseded`, `rollback_required`.
- `catalog_apply_status`: `pending`, `applied`, `replayed`, `failed`, `reversed`, `forward_fixed`.

Required table columns and constraints:

```sql
catalog_import_batch(
  id uuid primary key,
  tenant_id uuid not null,
  outlet_id uuid not null,
  source_type catalog_import_source_type not null,
  transport_type catalog_transport_type not null,
  upload_id uuid null,
  source_reference_hash text null,
  submitted_by_actor_id uuid not null,
  idempotency_record_scope text null,
  idempotency_record_ref_hash text null,
  status catalog_import_batch_status not null,
  counters jsonb not null default '{}',
  mapping_profile_id uuid null,
  failed_stage text null,
  version bigint not null default 1,
  created_at timestamptz not null,
  updated_at timestamptz not null,
  constraint catalog_import_batch_no_live_transport check (transport_type in ('manual_upload','manual_entry','system_job','provider_lookup'))
);

catalog_import_source_file(
  id uuid primary key,
  tenant_id uuid not null,
  outlet_id uuid not null,
  batch_id uuid not null references catalog_import_batch(id),
  upload_id uuid not null,
  upload_kind text not null,
  upload_version bigint not null,
  upload_status_snapshot text not null,
  scan_status_snapshot text not null,
  sha256_hex char(64) not null,
  parser_profile text null,
  status catalog_scan_status not null,
  safe_metadata jsonb not null default '{}',
  version bigint not null default 1,
  created_at timestamptz not null,
  constraint catalog_import_source_file_unique_upload unique (batch_id, upload_id),
  constraint catalog_import_source_file_no_location check (not (safe_metadata ? 'signed_url') and not (safe_metadata ? 'object_key'))
);

catalog_import_scan_result(
  id uuid primary key,
  tenant_id uuid not null,
  outlet_id uuid not null,
  batch_id uuid not null references catalog_import_batch(id),
  source_file_id uuid null references catalog_import_source_file(id),
  scan_type catalog_scan_type not null,
  status catalog_scan_status not null,
  error_codes text[] not null default '{}',
  field_paths text[] not null default '{}',
  safe_summary jsonb not null default '{}',
  version bigint not null default 1,
  created_at timestamptz not null
);

catalog_import_mapping_proposal(
  id uuid primary key,
  tenant_id uuid not null,
  outlet_id uuid not null,
  batch_id uuid not null references catalog_import_batch(id),
  source text not null,
  proposal_version bigint not null,
  status catalog_mapping_status not null,
  confidence numeric(5,4) not null default 0,
  field_mappings jsonb not null,
  validation_summary jsonb not null default '{}',
  ai_metadata jsonb not null default '{}',
  approved_by_actor_id uuid null,
  approved_at timestamptz null,
  created_at timestamptz not null,
  constraint catalog_mapping_unique_version unique (batch_id, proposal_version)
);

catalog_source_record(
  id uuid primary key,
  tenant_id uuid null,
  outlet_id uuid null,
  source_type catalog_import_source_type not null,
  source_priority smallint not null,
  source_reference_hash text not null,
  source_payload_hash bytea not null,
  upload_id uuid null,
  field_confidence jsonb not null default '{}',
  retention_class text not null,
  retention_until timestamptz null,
  legal_hold_id uuid null,
  created_at timestamptz not null
);

catalog_import_row(
  id uuid primary key,
  tenant_id uuid not null,
  outlet_id uuid not null,
  batch_id uuid not null references catalog_import_batch(id),
  source_record_id uuid null references catalog_source_record(id),
  row_number integer not null,
  raw_payload_hash bytea not null,
  normalized_fields jsonb not null,
  validation_status catalog_row_validation_status not null,
  match_status catalog_row_match_status not null,
  error_codes text[] not null default '{}',
  version bigint not null default 1,
  created_at timestamptz not null,
  constraint catalog_import_row_unique_row unique (batch_id, row_number),
  constraint catalog_import_row_no_raw_payload check (normalized_fields ? 'raw_row' = false and normalized_fields ? 'ocr_text' = false)
);

catalog_match_candidate(
  id uuid primary key,
  tenant_id uuid null,
  outlet_id uuid null,
  row_id uuid not null references catalog_import_row(id),
  candidate_scope catalog_moderation_scope not null,
  candidate_type text not null,
  candidate_id uuid null,
  score numeric(6,5) not null,
  score_explanation jsonb not null,
  candidate_order integer not null,
  status text not null,
  created_at timestamptz not null,
  constraint catalog_match_candidate_unique_order unique (row_id, candidate_order)
);

catalog_moderation_item(
  id uuid primary key,
  scope catalog_moderation_scope not null,
  tenant_id uuid null,
  outlet_id uuid null,
  item_type text not null,
  target_ref jsonb not null,
  risk_flags text[] not null default '{}',
  status catalog_moderation_status not null,
  priority text not null,
  claimed_by_actor_id uuid null,
  due_at timestamptz null,
  version bigint not null default 1,
  created_at timestamptz not null,
  updated_at timestamptz not null,
  constraint catalog_moderation_tenant_scope check ((scope='tenant' and tenant_id is not null and outlet_id is not null) or scope='global')
);

catalog_moderation_decision(
  id uuid primary key,
  item_id uuid not null references catalog_moderation_item(id),
  actor_id uuid not null,
  action catalog_moderation_action not null,
  reason_code text not null,
  safe_note text null,
  patch jsonb not null default '{}',
  expected_version bigint not null,
  idempotency_record_scope text null,
  idempotency_record_ref_hash text null,
  step_up_proof_id uuid null,
  created_at timestamptz not null
);

catalog_quarantine_record(
  id uuid primary key,
  scope catalog_moderation_scope not null,
  tenant_id uuid null,
  outlet_id uuid null,
  reason_code catalog_quarantine_reason not null,
  severity text not null,
  source_ref jsonb not null,
  status catalog_quarantine_status not null,
  release_decision_id uuid null references catalog_moderation_decision(id),
  retention_class text not null,
  retention_until timestamptz null,
  legal_hold_id uuid null,
  version bigint not null default 1,
  created_at timestamptz not null,
  updated_at timestamptz not null
);

catalog_dedup_candidate(
  id uuid primary key,
  candidate_scope catalog_moderation_scope not null,
  tenant_id uuid null,
  outlet_id uuid null,
  vector_model_version text not null,
  vector_snapshot_hash text not null,
  vector_snapshot_at timestamptz not null,
  score numeric(6,5) not null,
  affected_counts jsonb not null,
  blast_radius_ref jsonb not null,
  status catalog_dedup_status not null,
  superseded_by uuid null references catalog_dedup_candidate(id),
  version bigint not null default 1,
  created_at timestamptz not null
);

catalog_apply_ledger(
  id uuid primary key,
  decision_id uuid not null references catalog_moderation_decision(id),
  operation text not null,
  target_refs jsonb not null,
  before_hash bytea null,
  after_hash bytea null,
  reversible boolean not null,
  irreversible_reason text null,
  event_ids uuid[] not null default '{}',
  status catalog_apply_status not null,
  applied_at timestamptz null,
  created_at timestamptz not null,
  constraint catalog_apply_ledger_unique_decision unique (decision_id)
);
```

Required indexes:

- Batch: `(tenant_id, outlet_id, created_at desc, id desc)`, `(tenant_id, status, updated_at)`, and support lookup index on `(tenant_id, idempotency_record_ref_hash)`. Upload/source duplicate checks are business rules and are not idempotency substitutes.
- Source file: unique `(batch_id, upload_id)`, `(tenant_id, upload_id)`, `(sha256_hex)`.
- Scan result: `(batch_id, scan_type, status)`, `(tenant_id, outlet_id, created_at desc)`.
- Mapping proposal: unique `(batch_id, proposal_version)`, `(batch_id, status)`.
- Import row: unique `(batch_id, row_number)`, `(tenant_id, outlet_id, validation_status)`, `(tenant_id, outlet_id, match_status)`, expression indexes for normalized `erp_item_code`, `barcode`, `gtin`, and `local_sku`.
- Match candidate: unique `(row_id, candidate_order)`, `(candidate_scope, candidate_id)`, `(row_id, score desc, candidate_order)`.
- Moderation item: `(scope, status, priority, due_at, id)`, `(tenant_id, outlet_id, status, created_at desc)`, GIN on `risk_flags`.
- Decision: `(item_id, created_at desc)`, `(actor_id, created_at desc)`, and support lookup index on `(tenant_id, idempotency_record_ref_hash)`.
- Quarantine: `(status, severity, created_at desc)`, `(tenant_id, outlet_id, status)`, GIN on `source_ref`.
- Dedup candidate: `(candidate_scope, status, score desc, id)`, unique `(vector_snapshot_hash, candidate_scope, tenant_id, outlet_id, id)`.
- Apply ledger: unique `(decision_id)`, `(status, created_at)`, GIN on `target_refs`.

Required RLS predicates:

- Tenant-scoped tables require V2-004 tenant context: `tenant_id` must equal the request tenant and `outlet_id` must be in the actor's allowed outlets. Service workers may bypass only through service-scoped capabilities and must derive tenant/outlet from the row id inside the transaction.
- Global rows in `catalog_moderation_item`, `catalog_dedup_candidate`, and `catalog_quarantine_record` require platform catalog capabilities; tenant actors cannot query global commercial detail except the tenant-safe projection created for their own affected item.
- Case-bound support access requires an active support case id, purpose code, capability, and safe projection; support cannot read raw payload pointers, signed URLs, object keys, OCR text, AI prompt/output text, or another tenant's conflict details.
- RLS test fixtures must cover allow, cross-tenant deny, wrong-outlet deny, no-capability deny, expired support-case deny, service-token scope deny, and global-detail redaction.

Retention hooks are mandatory on `catalog_source_record`, `catalog_import_row`, `catalog_import_mapping_proposal.ai_metadata`, `catalog_quarantine_record`, `catalog_moderation_decision.safe_note`, and `catalog_apply_ledger`. Exact V2-052 class names are a blocked decision, but the migration must expose `retention_class`, `retention_until`, and `legal_hold_id` where shown.

## API Contract

All routes use `/v1`, bearer auth, server-generated request id, RFC7807-style problem responses, generated OpenAPI 3.1 schemas, cursor pagination for lists, and `Idempotency-Key` for mutating routes. HTTP replay, fingerprint comparison, and stored responses are owned only by V2-004 `idempotency_record (tenant_id, scope, key)`; catalog tables may store only `idempotency_record_scope` and `idempotency_record_ref_hash` audit refs.

| Method | Path | Capability | Purpose | Key errors |
|---|---|---|---|---|
| POST | `/v1/operator/catalog/import-batches` | `catalog.import.batch.create` | Create assisted/manual import batch from upload or manual rows. | `catalog.upload_not_ready`, `catalog.invalid_source_type`, `catalog.duplicate_request`, `catalog.transport_forbidden` |
| GET | `/v1/operator/catalog/import-batches` | `catalog.import.batch.read` | List batches. | `catalog.filter_invalid` |
| GET | `/v1/operator/catalog/import-batches/{batch_id}` | `catalog.import.batch.read` | Batch detail and status. | `catalog.batch_not_found` |
| GET | `/v1/operator/catalog/import-batches/{batch_id}/rows` | `catalog.import.row.read` | List staged rows and validation results. | `catalog.batch_not_found` |
| POST | `/v1/operator/catalog/import-batches/{batch_id}/mapping-proposals` | `catalog.import.batch.create` | Create or regenerate mapping proposal; AI disabled by default. | `catalog.mapping_disabled`, `catalog.ai_extraction_disabled`, `cost.hard_cap_exceeded` |
| PUT | `/v1/operator/catalog/import-batches/{batch_id}/mapping-proposals/{proposal_id}` | `catalog.moderation.tenant.decide` | Save reviewer mapping edits. | `catalog.mapping_state_invalid`, `common.version_conflict` |
| POST | `/v1/operator/catalog/import-batches/{batch_id}/mapping-proposals/{proposal_id}/approve` | `catalog.moderation.tenant.decide` | Human approve mapping profile for batch. | `catalog.mapping_review_required`, `catalog.mapping_validation_failed` |
| POST | `/v1/operator/catalog/import-batches/{batch_id}/cancel` | `catalog.import.batch.cancel` | Cancel batch before apply. | `catalog.batch_not_cancellable` |
| POST | `/v1/operator/catalog/import-batches/{batch_id}/retry` | `catalog.import.batch.retry` | Retry failed stage. | `catalog.batch_retry_not_allowed` |
| POST | `/v1/operator/catalog/image-extractions` | `catalog.import.extract.create` | Optional image extraction batch. | `catalog.ai_extraction_disabled`, `catalog.upload_not_ready` |
| GET | `/v1/operator/catalog/moderation/queue` | `catalog.moderation.tenant.read` | Tenant review queue. | `catalog.filter_invalid` |
| GET | `/v1/operator/catalog/moderation/items/{item_id}` | `catalog.moderation.tenant.read` | Tenant item detail. | `catalog.item_not_found` |
| POST | `/v1/operator/catalog/moderation/items/{item_id}/action` | action-specific tenant capability | Tenant decision. | `catalog.action_forbidden`, `catalog.item_state_invalid`, `common.version_conflict` |
| POST | `/v1/operator/catalog/moderation/bulk-action` | action-specific tenant capability | Bulk reject/defer/quarantine only. | `catalog.bulk_action_forbidden` |
| GET | `/v1/admin/catalog/global-moderation/queue` | `catalog.moderation.global.read` | Global review queue. | `catalog.filter_invalid` |
| POST | `/v1/admin/catalog/global-moderation/items/{item_id}/action` | `catalog.moderation.global.decide` | Global decision. | `auth.step_up_required`, `catalog.two_person_required` |
| GET | `/v1/admin/catalog/dedup-candidates` | `catalog.dedup.global.read` | Global dedup candidates. | `catalog.filter_invalid` |
| POST | `/v1/admin/catalog/dedup-candidates/{candidate_id}/preview` | `catalog.dedup.global.read` | Blast-radius preview. | `catalog.preview_unavailable` |
| POST | `/v1/admin/catalog/dedup-candidates/{candidate_id}/decision` | `catalog.dedup.global.decide` | Merge/reject decision. | `catalog.two_person_required` |
| GET | `/v1/admin/catalog/import-health` | `catalog.import.health.read` | Worker, DLQ, quarantine, source quality health. | `catalog.filter_invalid` |

Stable problem codes introduced or affirmed: `catalog.upload_not_ready`, `catalog.transport_forbidden`, `catalog.mapping_review_required`, `catalog.mapping_validation_failed`, `catalog.ai_extraction_disabled`, `catalog.row_validation_failed`, `catalog.gtin_invalid`, `catalog.gtin_conflict`, `catalog.barcode_conflict`, `catalog.duplicate_listing_blocked`, `catalog.restricted_sku_excluded`, `catalog.cold_chain_gate_required`, `catalog.quarantined`, `catalog.apply_failed`, `catalog.two_person_required`, `catalog.blast_radius_required`, `catalog.index_event_failed`, `catalog.idempotency_replay_conflict`, `catalog.expected_version_required`, and `catalog.expected_version_conflict`.

### API Schemas And Semantics

OpenAPI component names below are mandatory. Every route must include success, 400, 401, 403, 404, 409, 422, and 429/503 where applicable. All errors use `CatalogProblem` with `type`, `title`, `status`, `code`, `detail`, `request_id`, `safe_fields`, and optional `retry_after_seconds`. `safe_fields` may contain ids, enum values, counts, and field paths only.

Common components:

```yaml
CatalogCursorEnvelope<T>:
  type: object
  required: [items, page_info]
  properties:
    items: { type: array, items: T }
    page_info:
      type: object
      required: [next_cursor, has_more, sort]
      properties:
        next_cursor: { type: [string, "null"] }
        has_more: { type: boolean }
        sort:
          type: array
          items: { enum: ["created_at:desc", "updated_at:desc", "priority:asc", "due_at:asc", "id:asc", "candidate_order:asc"] }

CatalogIdempotentMutation:
  required_headers: [Idempotency-Key]
  replay_authority: V2-004 idempotency_record keyed by (tenant_id, scope, key)
  scope_components: [tenant_id, actor_id, method, path, operation]
  replay_rule: matching request fingerprint returns original status, body, Location header, and Idempotent-Replayed: true
  mismatch_rule: same scope and key with a different fingerprint returns 409 catalog.idempotency_replay_conflict
  minimum_retention: 24h or V2-004 registry value, whichever is longer

CatalogExpectedVersionMutation:
  location: request body field expected_version
  missing: 422 catalog.expected_version_required
  stale: 409 catalog.expected_version_conflict with safe_fields.current_version
```

Schema map by route:

| Route | Request schema | Response schema | Deterministic behavior |
|---|---|---|---|
| `POST /v1/operator/catalog/import-batches` | `CatalogImportBatchCreateRequest` | `201 CatalogImportBatchDetail` or replayed original | Requires `Idempotency-Key`; `transport_type` must be manual or system job; rejects URL-like ERP transports. |
| `GET /v1/operator/catalog/import-batches` | `CatalogImportBatchListQuery` | `CatalogCursorEnvelope<CatalogImportBatchSummary>` | Sort is `created_at desc, id asc`; filters are source type, status, outlet, created range. |
| `GET /v1/operator/catalog/import-batches/{batch_id}` | path only | `CatalogImportBatchDetail` | Tenant/outlet RLS; hides raw payload pointers. |
| `GET /v1/operator/catalog/import-batches/{batch_id}/rows` | `CatalogImportRowsListQuery` | `CatalogCursorEnvelope<CatalogImportRowSummary>` | Sort is `row_number asc`; response uses safe normalized fields and error paths only. |
| `POST /v1/operator/catalog/import-batches/{batch_id}/mapping-proposals` | `CatalogMappingProposalCreateRequest` | `202 CatalogMappingProposalDetail` | Requires idempotency; AI mode fails closed when flags/evals/cost guard are unavailable. |
| `PUT /v1/operator/catalog/import-batches/{batch_id}/mapping-proposals/{proposal_id}` | `CatalogMappingProposalUpdateRequest` | `200 CatalogMappingProposalDetail` | Requires `expected_version`; reruns deterministic mapping validation. |
| `POST /v1/operator/catalog/import-batches/{batch_id}/mapping-proposals/{proposal_id}/approve` | `CatalogMappingProposalApproveRequest` | `200 CatalogMappingProposalDetail` | Requires `expected_version`, idempotency, holdout pass, and human actor. |
| `POST /v1/operator/catalog/import-batches/{batch_id}/cancel` | `CatalogBatchCancelRequest` | `200 CatalogImportBatchDetail` | Requires `expected_version`; cannot cancel after apply starts. |
| `POST /v1/operator/catalog/import-batches/{batch_id}/retry` | `CatalogBatchRetryRequest` | `202 CatalogImportBatchDetail` | Requires idempotency; only recorded failed stage can retry. |
| `POST /v1/operator/catalog/image-extractions` | `CatalogImageExtractionCreateRequest` | `202 CatalogImageExtractionJob` | Optional AI route; disabled until AI blocked decisions are closed. |
| `GET /v1/operator/catalog/moderation/queue` | `CatalogModerationQueueQuery` | `CatalogCursorEnvelope<CatalogModerationItemSummary>` | Tenant-safe queue, sorted by `priority asc, due_at asc, id asc`. |
| `GET /v1/operator/catalog/moderation/items/{item_id}` | path only | `CatalogModerationItemDetail` | Detail includes safe evidence, diff hashes, and allowed actions for actor. |
| `POST /v1/operator/catalog/moderation/items/{item_id}/action` | `CatalogModerationActionRequest` | `200 CatalogModerationDecisionResult` | Requires `expected_version`, idempotency, reason code, and action-specific capability. |
| `POST /v1/operator/catalog/moderation/bulk-action` | `CatalogBulkModerationActionRequest` | `202 CatalogBulkModerationResult` | Tenant `reject`, `defer`, `quarantine` only; no global fields or mixed scopes. |
| `GET /v1/admin/catalog/global-moderation/queue` | `CatalogGlobalModerationQueueQuery` | `CatalogCursorEnvelope<CatalogModerationItemSummary>` | Platform capability; tenant commercial detail aggregated by default. |
| `POST /v1/admin/catalog/global-moderation/items/{item_id}/action` | `CatalogModerationActionRequest` | `200 CatalogModerationDecisionResult` | Requires step-up and two-person where high impact. |
| `GET /v1/admin/catalog/dedup-candidates` | `CatalogDedupCandidateQuery` | `CatalogCursorEnvelope<CatalogDedupCandidateSummary>` | Capture-only unless global apply gate is enabled. |
| `POST /v1/admin/catalog/dedup-candidates/{candidate_id}/preview` | `CatalogDedupPreviewRequest` | `200 CatalogDedupPreviewResponse` | Requires current `vector_snapshot_hash`; preview contains counts and hashes only. |
| `POST /v1/admin/catalog/dedup-candidates/{candidate_id}/decision` | `CatalogDedupDecisionRequest` | `200 CatalogModerationDecisionResult` | Requires expected version, idempotency, step-up, and second approver for merge. |
| `GET /v1/admin/catalog/import-health` | `CatalogImportHealthQuery` | `CatalogImportHealthResponse` | Aggregated worker, DLQ, quarantine, source-quality, SLA, and support metrics. |

Required request and response fields:

```yaml
CatalogImportBatchCreateRequest:
  required: [tenant_outlet_ref, source_type, transport_type]
  properties:
    tenant_outlet_ref: { outlet_id: uuid }
    source_type: { $ref: catalog_import_source_type }
    transport_type: { enum: [manual_upload, manual_entry, system_job, provider_lookup] }
    upload_id: { type: uuid, nullable: true }
    manual_rows: { type: array, maxItems: 5000, items: CatalogManualImportRowInput }
    source_reference: { type: string, maxLength: 128, nullable: true }
    dry_run: { type: boolean, default: false }

CatalogManualImportRowInput:
  properties:
    local_sku: string
    erp_item_code: string
    gtin: string
    barcode: string
    name: string
    brand: string
    category_hint: string
    pack_value: string
    pack_uom: string
    mrp_paise: integer
    display_price_paise: integer
    hsn: string
    gst_bps: integer
    image_upload_id: uuid

CatalogImportBatchSummary:
  required: [batch_id, outlet_id, source_type, status, counters, created_at, updated_at, version]

CatalogImportBatchDetail:
  allOf: [CatalogImportBatchSummary]
  properties:
    source_files: array<CatalogSourceFileSummary>
    scan_results: array<CatalogScanResultSummary>
    mapping_profile_id: uuid
    timeline: array<CatalogTimelineEntry>
    allowed_actions: array<string>

CatalogImportRowSummary:
  required: [row_id, row_number, validation_status, match_status, normalized_fields, error_codes, field_paths, version]
  redaction: raw row payload, OCR text, signed URLs, object keys, and provider output are forbidden

CatalogMappingProposalCreateRequest:
  required: [mode]
  properties:
    mode: { enum: [deterministic_only, ai_assisted] }
    proposal_source: { enum: [new, regenerate] }
    expected_batch_version: bigint

CatalogMappingProposalUpdateRequest:
  required: [expected_version, field_mappings]
  properties:
    expected_version: bigint
    field_mappings: array<CatalogFieldMapping>
    reviewer_note: string

CatalogMappingProposalApproveRequest:
  required: [expected_version, holdout_sample_hash, reviewer_attestation]
  properties:
    expected_version: bigint
    holdout_sample_hash: string
    reviewer_attestation: { enum: [reviewed_required_fields, corrected_low_confidence, manual_mapping_only] }

CatalogBatchCancelRequest:
  required: [expected_version, reason_code]

CatalogBatchRetryRequest:
  required: [failed_stage, retry_reason_code]

CatalogImageExtractionCreateRequest:
  required: [upload_id, outlet_id]
  properties:
    upload_id: uuid
    outlet_id: uuid
    requested_fields: array<string>

CatalogModerationActionRequest:
  required: [action, expected_version, reason_code]
  discriminator: action

CatalogBulkModerationActionRequest:
  required: [action, item_ids, reason_code]
  properties:
    action: { enum: [reject, defer, quarantine] }
    item_ids: { type: array, minItems: 1, maxItems: 100, items: uuid }
    expected_versions: map<uuid,bigint>
    reason_code: string

CatalogDedupPreviewRequest:
  required: [vector_snapshot_hash]

CatalogDedupDecisionRequest:
  required: [action, expected_version, reason_code, vector_snapshot_hash]
  properties:
    action: { enum: [merge, reject, split_reopen] }
    second_approver_actor_id: uuid
    step_up_proof_id: uuid

CatalogImportHealthResponse:
  required: [generated_at, worker_lag, dlq_counts, quarantine_counts, source_quality, moderation_sla, apply_failures, index_event_health, support_cases]
```

Per-action moderation payloads:

| Action | Required fields | Additional validation | Response |
|---|---|---|---|
| `approve` | `expected_version`, `reason_code` | Item type must allow direct approval; upload scan-clean and category gates must pass | `decision_id`, item `apply_pending` or `approved` |
| `edit_approve` | `expected_version`, `reason_code`, `patch` | Patch schema limited to item type; deterministic validators rerun | `decision_id`, validation summary, item status |
| `reject` | `expected_version`, `reason_code`, optional `safe_note` | Safe note scrubbed; rejected rows never apply | `decision_id`, item `rejected` |
| `quarantine` | `expected_version`, `reason_code`, `quarantine_reason` | Creates `catalog_quarantine_record` in same transaction | `decision_id`, `quarantine_id` |
| `defer` | `expected_version`, `reason_code`, `defer_until` | `defer_until` max 14 days; expired daily reopen job | `decision_id`, item `deferred` |
| `accept_match` | `expected_version`, `match_candidate_id`, `reason_code` | Candidate must belong to row and current candidate set | `decision_id`, item `apply_pending` |
| `create_new_master` | `expected_version`, `reason_code`, `proposed_fields` | Tenant actor creates proposal only; global approval still required | `decision_id`, new moderation item ref |
| `merge` | `expected_version`, `reason_code`, `candidate_id`, `step_up_proof_id`, `second_approver_actor_id` | Global only; two-person, blast-radius preview, current vector snapshot | `decision_id`, ledger status |
| `split_reopen` | `expected_version`, `reason_code`, `affected_target_refs` | Global only; creates corrective moderation items, not destructive delete | `decision_id`, reopen item refs |
| `request_more_info` | `expected_version`, `reason_code`, `requested_fields` | Tenant-safe copy only; no raw upload or cross-tenant detail | `decision_id`, item `needs_info` |

## State Machines

### Import Batch

| State | Allowed transitions |
|---|---|
| `created` | `upload_pending`, `mapping_pending`, `validating`, `cancelled` |
| `upload_pending` | `mapping_pending`, `validating`, `quarantined`, `failed`, `cancelled` |
| `mapping_pending` | `mapping_review`, `validating`, `failed`, `cancelled` |
| `mapping_review` | `validating`, `cancelled` |
| `validating` | `validated`, `quarantined`, `failed` |
| `validated` | `matching`, `cancelled` |
| `matching` | `moderation_pending`, `applying`, `failed` |
| `moderation_pending` | `applying`, `completed_with_rejects`, `cancelled` |
| `applying` | `completed`, `completed_with_rejects`, `failed` |
| `completed` | terminal |
| `completed_with_rejects` | terminal |
| `quarantined` | terminal until release creates a new batch or item transition |
| `cancelled` | terminal |
| `failed` | retry to recorded failed stage or `cancelled` |

### Mapping Proposal

| State | Allowed transitions |
|---|---|
| `generated` | `edited`, `approved`, `rejected`, `expired` |
| `edited` | `approved`, `rejected`, `expired` |
| `approved` | `activated`, `superseded` |
| `activated` | terminal for current batch |
| `rejected` | terminal |
| `expired` | terminal |
| `superseded` | terminal |

### Row Match

| State | Allowed transitions |
|---|---|
| `unmatched` | `matched_existing_listing`, `matched_master`, `candidate_pending`, `new_master_proposed`, `barcode_conflict`, `rejected`, `quarantined` |
| `matched_existing_listing` | `moderation_item_created`, `apply_pending`, `rejected` |
| `matched_master` | `tenant_listing_pending`, `apply_pending`, `rejected` |
| `candidate_pending` | `accepted`, `rejected`, `new_master_proposed`, `quarantined` |
| `new_master_proposed` | `moderation_item_created`, `rejected`, `quarantined` |
| `barcode_conflict` | `resolved`, `rejected`, `quarantined` |
| `apply_pending` | `applied`, `apply_failed` |

### Moderation Item

| State | Allowed transitions |
|---|---|
| `queued` | `claimed`, `approved`, `edited_approved`, `rejected`, `quarantined`, `deferred`, `needs_info` |
| `claimed` | `queued`, `approved`, `edited_approved`, `rejected`, `quarantined`, `deferred`, `needs_info` |
| `needs_info` | `queued`, `rejected`, `quarantined` |
| `approved` | `apply_pending`, `superseded` |
| `edited_approved` | `apply_pending`, `superseded` |
| `apply_pending` | `applied`, `apply_failed` |
| `apply_failed` | `apply_pending`, `rejected`, `quarantined` |
| `deferred` | `queued`, `expired` |
| `rejected` | terminal except explicit supervisor reopen into a new item |
| `quarantined` | terminal until quarantine release |
| `applied` | terminal |

Forbidden transitions include tenant approval of global fields, global merge without blast-radius preview, same-actor two-person approval, apply before upload scan-clean status, apply of restricted/cold-chain excluded rows, and bulk global merge or tax/GTIN edits.

## Background Jobs And Async Work

| Job | Trigger | Idempotency | Notes |
|---|---|---|---|
| `catalog.import.upload_readiness_scan` | Batch with upload created or upload lifecycle event | `batch_id:upload_scan:upload_version` | Reads V2-029 metadata only; fails closed if not ready/clean. |
| `catalog.import.file_structure_scan` | Upload readiness clean | `batch_id:file_scan:source_hash` | Parses CSV/XLSX with structured parser; records schema/row errors. |
| `catalog.import.mapping_proposal` | Batch needs mapping | `batch_id:mapping:proposal_version` | Optional AI proposal; deterministic validation always runs. |
| `catalog.import.validate` | Mapping active or manual rows submitted | `batch_id:validate:source_hash` | Writes row validation status and scan results. |
| `catalog.import.match` | Batch validated | `batch_id:match:validation_version` | Creates match candidates and moderation items. |
| `catalog.moderation.apply` | Decision recorded | `decision_id` | Writes V2-024 canonical changes and apply ledger transactionally. |
| `catalog.dedup.scan.tenant_listing` | Import completion/nightly | `tenant_id:outlet_id:date` | Finds tenant duplicates; no auto-merge. |
| `catalog.dedup.scan.global_product` | Scheduled/manual | `vector_snapshot_hash` | Capture-only unless global apply flag and approval gates pass. |
| `catalog.deferred.reopen` | Daily | `date` | Requeues due deferred items. |
| `catalog.quarantine.expire` | Daily | `date` | Expires or retains records according to V2-052/legal hold. |
| `catalog.import.cleanup` | Daily | `date` | Deletes raw staging payloads after retention while preserving hashes/audit. |

Workers reload source rows by id and derive tenant/outlet server-side. Queue payload tenant ids are hints only.

## Permissions Matrix

| Action | Capability | Allowed actors | Explicitly denied | Controls |
|---|---|---|---|---|
| Create import batch | `catalog.import.batch.create` | Store operator, manager, owner | Customer, picker, rider, unrelated support | Tenant/outlet membership; idempotency; source allowlist. |
| Attach/upload source file | V2-029 catalog upload permission plus `catalog.import.batch.create` | Store operator, manager, owner | Cross-tenant actor, public user | Upload ownership, kind, scan-clean before parsing. |
| Edit mapping proposal | `catalog.moderation.tenant.decide` | Store manager, owner | Support without case, customer, picker, rider | Expected proposal version; validation rerun. |
| Approve mapping | `catalog.moderation.tenant.decide` | Owner or manager with delegated approval | Same actor if owner approval required by tenant policy | Human approval; idempotency; audit. |
| Read tenant rows/items | `catalog.import.row.read`, `catalog.moderation.tenant.read` | Tenant staff, case-bound support | Other tenants, customers | Same tenant/outlet or case-bound predicate. |
| Tenant moderation action | `catalog.moderation.tenant.decide` | Manager, owner | Ordinary operator without decision grant | Reason, expected version, audit. |
| Allow duplicate listing | `catalog.duplicate.tenant.allow` | Manager, owner | Customer, picker, rider | Allowed reason, expiry, audit; step-up for migration overlap. |
| Global moderation | `catalog.moderation.global.decide` | Platform catalog moderator | Tenant actors, support without catalog case | Step-up; two-person for high-impact fields. |
| Global merge decision | `catalog.dedup.global.decide` | Platform moderator plus second approver | Same actor as both approvers | Blast-radius preview, step-up, two-person. |
| Apply decision | `catalog.moderation.apply.service` | System worker only | All interactive actors | Service token; legal state transition; apply ledger. |
| Release quarantine | `catalog.quarantine.release` | Platform catalog admin; tenant owner for low-risk tenant items | Ordinary operator, support-only actor | Expected version, reason, step-up/two-person for high/legal severity. |

Every row requires allow and deny tests for cross-tenant, wrong outlet, missing capability, stale token, stale expected version, missing step-up, same-actor two-person, spoofed object id, and deny audit.

## Security And Privacy

- No raw ERP credentials, Tally URLs, passwords, API tokens, accounting exports, source files, raw row payloads, signed URLs, object keys, or OCR/AI text may appear in logs, metrics, traces, events, or general audit rows.
- V2-025 does not accept direct public ERP transport. Any URL or host pretending to be an ERP transport is rejected as `catalog.transport_forbidden`.
- Upload access uses V2-029 metadata and permissions. Quarantined uploads cannot be parsed or displayed through tenant/support APIs.
- AI prompts must be minimized, scrubbed, and routed through V2-022 only. V2-025 must not import provider SDKs directly for model calls.
- Platform moderators see blast-radius counts by default, not tenant commercial detail. Tenant detail drilldown requires case/purpose, capability, and audit.
- GTIN/barcode conflicts must not leak another tenant's listing existence.
- Safe notes and reason text are scrubbed for phone, email, address, GSTIN/PAN unless required by a specific legal evidence workflow.

### Retention, Legal Hold, And Cleanup

V2-052 owns final retention class names and legal-hold approval. V2-025 must implement the fields and cleanup behavior below, but production remains blocked until V2-052 accepts the class mapping.

| Artifact | Minimum required retention class purpose | Cleanup behavior | Legal hold behavior | Test fixture |
|---|---|---|---|---|
| V2-029 upload object | Upload evidence owned by V2-029 | V2-025 never deletes objects directly; it requests cleanup only through V2-029/V2-052 hooks | Legal hold blocks object cleanup and records hold id in V2-025 source file snapshot | `retention_upload_object_delegated_v1` |
| `catalog_import_source_file` safe metadata | Upload binding, scan status, hash | Keep hash, kind, scan status, upload version; never store URL/key | Hold preserves snapshot and support case reference | `retention_source_file_snapshot_v1` |
| Raw row payload pointer | Short-lived staging evidence | Delete payload pointer after retention; keep `raw_payload_hash`, row number, validation codes | Hold freezes pointer and hides it from normal support views | `retention_raw_row_cleanup_v1` |
| AI/OCR prompt and output text | Ephemeral provider input/output | Do not persist raw prompt/output in V2-025; store hashes, schema version, confidence summary only | Hold preserves safe hashes and provider reference, not raw prompt text | `retention_ai_safe_hash_only_v1` |
| Moderation decision safe note | Human decision evidence | Retain scrubbed note and reason code; redact unsafe free text before write | Hold preserves scrubbed note and original unsafe text only if V2-052 legal evidence workflow approves | `retention_decision_note_scrub_v1` |
| Quarantine record | Security/legal review state | Retain status, source ref hash, reason, severity, release decision | Hold blocks expiry and requires admin-visible hold banner | `retention_quarantine_hold_v1` |
| Apply ledger | Canonical write and rollback evidence | Retain ledger, before/after hashes, event ids; never hard-delete while target facts exist | Hold blocks reversal cleanup and export deletion | `retention_apply_ledger_v1` |
| Event/outbox payload | Producer-consumer compatibility | Retain safe event envelope and payload only; DLQ payloads use same redaction profile | Hold preserves event id/payload hash and DLQ reason | `retention_event_redaction_v1` |

Cleanup job requirements:

- `catalog.import.cleanup` must dry-run in staging with a report of rows deleted, hashes preserved, holds skipped, unsafe payloads found, and failures.
- Cleanup must be idempotent by artifact id and retention cutoff.
- Cleanup must fail closed if V2-052 class registry, legal hold lookup, audit write, or DB proof is unavailable.
- Cleanup tests must cover upgrade, downgrade, backfill, RLS, legal hold skip, hash preservation, sealed audit, and support projection redaction.

## Failure Modes

| Failure | Expected behavior | Recovery | Required test |
|---|---|---|---|
| Same import submitted twice | Same key/hash returns existing batch; same key/different hash returns 409. | Reuse existing batch or create new key. | Idempotency replay/mismatch. |
| Upload not ready or scan pending | Batch remains `upload_pending` or returns `catalog.upload_not_ready`. | Retry after V2-029 ready/clean. | Upload integration. |
| Malware/policy quarantine | Batch and source file quarantine; suspected malware creates no parsed rows, preview, mapping, AI/OCR, or apply. | Security/admin review, reject, or require a new clean upload. | Malware no-parse/quarantine fixture. |
| Formula or parser injection risk | File structure scan fails or quarantines row/file. | Re-export clean file. | CSV/XLSX parser security test. |
| AI malformed proposal | Proposal rejected/quarantined; manual mapping still available. | Human manual mapping. | Malformed AI fixture. |
| Required mapping missing | Batch remains mapping review; no validation/apply. | Reviewer maps fields. | Mapping validation test. |
| Invalid GTIN or money precision | Row invalid before matching. | Correct and reimport. | Validator unit tests. |
| Restricted category candidate | Row quarantined/excluded. | Wait for V2-046 or reject. | Restricted exclusion test. |
| Cold-chain candidate without gates | Row quarantined/excluded. | Wait for V2-059 or reject. | Cold-chain exclusion test. |
| Duplicate barcode in same outlet | Auto-approval blocked; conflict item created. | Resolve or allowed duplicate reason. | Duplicate barcode test. |
| Apply worker crash | Ledger/outbox replay converges once. | Replay decision id. | Crash injection. |
| V2-018 unavailable | Canonical apply succeeds; index event remains pending. | V2-018 drain/rebuild. | Search outage test. |

## Edge Cases

- Tenant uploads a Tally export with hidden rows, merged cells, formula cells, or localized column headers.
- Same product appears twice with different MRP batches.
- Local loose-produce barcodes are reused daily.
- GTIN is retired or valid only in a past date range.
- HSN/GST hint conflicts with existing global hint.
- Imported row has product name in one language only while localization is incomplete.
- Category mapping changes while matching is running.
- Product image belongs to another tenant upload.
- Source file includes customer names or phone numbers in notes columns.
- Tenant is suspended mid-import.
- V2-024 apply contract is disabled after moderation approval but before worker apply.

## UI/UX Requirements

Operator dashboard routes:

| Route | Purpose | Required states |
|---|---|---|
| `/catalog/imports` | Batch list and create flow. | Loading, empty, upload pending, validation pending, failed, permission denied. |
| `/catalog/imports/{batchId}` | Batch summary, source file, counts, timeline. | Mapping review, validating, matching, moderation pending, apply failed, completed with rejects. |
| `/catalog/imports/{batchId}/mapping` | Assisted mapping review/edit/approve. | Proposal loading, low confidence, validation errors, AI disabled, approval pending, version conflict. |
| `/catalog/imports/{batchId}/rows` | Row table. | Invalid, candidate pending, duplicate conflict, restricted excluded, cold-chain excluded, quarantined, applied. |
| `/catalog/review` | Tenant moderation queue. | Empty, filtered empty, stale claim, bulk disabled, permission denied. |
| `/catalog/review/{itemId}` | Tenant item detail and action tray. | Diff, evidence, upload unavailable, conflict, decision submitted, apply failed. |

Admin dashboard routes:

| Route | Purpose | Required states |
|---|---|---|
| `/admin/catalog/global-review` | Global proposals and field corrections. | Empty, high risk, step-up required, two-person pending, denied. |
| `/admin/catalog/dedup` | Global dedup candidates. | Capture-only, pending review, rejected, merged, rollback required. |
| `/admin/catalog/import-health` | Worker, DLQ, quarantine, source quality. | DLQ nonzero, lag breach, provider disabled, replay disabled. |

### Merchant-Facing SLA And Safe Copy Matrix

Operator-facing screens must show deterministic status and remediation without exposing other tenants, raw scanner output, AI/OCR text, or legal/security details.

| Situation | Safe merchant copy intent | Forbidden copy/detail | Owner |
|---|---|---|---|
| Upload scan pending | "Upload is still being checked. Import will continue after the file is cleared." | Scanner raw output, object path, provider name | Operator UI/localization |
| Unsafe upload/malware | "This file cannot be processed. Upload a clean export or contact support with the case id." | Malware signature, file internals, object key | Security plus support |
| Mapping low confidence | "Some columns need review before import can continue." | Model prompt, raw AI text, hidden source samples | Operator UI/localization |
| Barcode/GTIN conflict | "This code is already in use for another item in this outlet or needs catalog review." | Other tenant/listing identity | Catalog platform |
| Restricted/cold-chain excluded | "This item cannot be made sellable until the required category gate is approved." | Legal advice, unapproved workaround | Catalog/legal owner |
| Apply failed | "Changes were not applied. Support can retry or correct the item after review." | Stack trace, helper internals | Support/SRE |
| Global merge rollback required | "Catalog review is correcting a shared product record. Existing orders are not changed by this screen." | Affected tenant commercial detail | Platform catalog admin |

Merchant-facing SLA targets:

- Batch creation response p95 remains `<= 500 ms`.
- Non-AI validation for a 5,000-row clean file completes within 30 minutes in normal worker capacity.
- Tenant high-priority moderation items show a due time no later than 1 business day; critical/legal items show 4 business hours.
- If an import waits on platform/global review, UI must show `awaiting_catalog_review` with due time and support case action, not a generic spinner.
- Reject/quarantine screens must show row-level safe error codes and remediation: re-export file, fix required columns, remove unsafe notes, upload a clean image, or contact support.

### Support And Admin Correction Workflow

Runbook artifacts required before production pilot:

- `docs/runbooks/catalog-import-moderation.md`: import stuck, mapping failure, validation spike, moderation backlog, quarantine review, apply failure, index lag, safe retry.
- `docs/runbooks/catalog-global-dedup-rollback.md`: capture-only review, merge preview, reversible split, forward-fix, search rebuild, customer-impact assessment.
- `docs/runbooks/catalog-import-support-playbook.md`: case intake, tenant-safe diagnostics, merchant remediation guidance, escalation roster, support staffing schedule.

Support diagnostic schema `CatalogImportSupportDiagnosticV1`:

```yaml
required: [case_id, tenant_id, outlet_id, requester_actor_id_hash, purpose_code, batch_id, safe_status, timeline, counts, blocked_stage, allowed_support_actions, redaction_profile]
properties:
  safe_status: enum[upload_pending, mapping_review, validating, moderation_pending, quarantined, apply_failed, completed]
  timeline: array<{ at: datetime, stage: string, result: string, error_code: string }>
  counts: { rows_total: integer, rows_valid: integer, rows_invalid: integer, quarantined: integer, apply_failed: integer }
  blocked_stage: string
  allowed_support_actions: array<enum[explain, request_reupload, retry_failed_stage, escalate_catalog_admin, escalate_sre, open_correction_item]>
  redaction_profile: const catalog_support_safe_v1
```

Correction authority matrix:

| Correction | Allowed actor | Required controls | Output |
|---|---|---|---|
| Explain validation/reject reason | Case-bound support | Active case, same tenant/outlet, safe projection | Case note with reason code |
| Retry failed non-apply stage | Integrations support or SRE | Case id, idempotency key, failed stage, audit | Batch returns to failed stage queue |
| Cancel stuck pre-apply batch | Tenant owner/manager or support with approval | Expected batch version, reason, audit | Batch `cancelled` |
| Release low-risk tenant quarantine to rejected | Tenant owner or platform catalog admin | Expected version, reason, audit | Quarantine `released_to_rejected` |
| Release to hidden draft/gated review | Platform catalog admin | Step-up, expected version, V2-046/V2-059 gate check | New moderation item |
| Correct tenant listing fact | Tenant manager/owner through moderation | V2-024 helper, expected version, apply ledger | New decision and ledger row |
| Correct global product fact | Platform catalog moderator plus approver | Step-up, two-person, preview, V2-024 helper | Global correction decision |
| Repair search projection | SRE/V2-018 owner | Rebuild/replay runbook, event ids, audit | Projection rebuild report |

Admin dashboard `/admin/catalog/import-health` must show worker lag, DLQ counts, open quarantines by severity/reason, source-quality rates, moderation SLA percentiles, apply failures, index event lag, AI disabled/eval state, support cases by status, and correction reopen counts. It must not show raw product names, raw source text, GTIN/barcode values, signed URLs, object keys, or tenant commercial detail outside an audited drilldown.

Staffed support ownership for pilot: integrations support owns merchant-facing cases during local business hours defined in the launch checklist; platform catalog admin owns high/legal severity quarantine and global corrections; SRE owns worker/DLQ/index lag; commerce platform owner is final escalation for go/no-go. Pilot cannot start without a named escalation roster and coverage window in the sign-off artifact.

## Observability

### Metrics

- `catalog_ingestion_batches_total{source_type,status,result}`
- `catalog_ingestion_rows_total{source_type,validation_status,match_status}`
- `catalog_import_scan_results_total{scan_type,result,error_code}`
- `catalog_mapping_proposals_total{source,result,confidence_bucket}`
- `catalog_import_validation_errors_total{error_code,source_type}`
- `catalog_barcode_conflicts_total{conflict_type}`
- `catalog_moderation_items_total{scope,item_type,status}`
- `catalog_quarantine_open_total{reason_code,severity}`
- `catalog_apply_failures_total{operation,error_code}`
- `catalog_index_events_emitted_total{event_type,result}`
- `catalog_import_stage_duration_seconds{stage,source_type,result}` histogram for created-to-mapping-approved, mapping-approved-to-validation-complete, validation-complete-to-moderation-complete, and moderation-complete-to-apply-complete.
- `catalog_import_time_to_completion_seconds{source_type,result}` histogram from batch created to completed/completed-with-rejects/cancelled/quarantined.
- `catalog_ai_mapping_override_rate{field,source_type}` gauge over the latest 100 AI proposals.
- `catalog_ai_mapping_field_corrections_total{field,result}` and `catalog_ai_mapping_false_accepts_total{field,severity}`.
- `catalog_moderation_sla_seconds{scope,severity,item_type}` histogram with p50, p90, p95, and p99 windows.
- `catalog_support_cases_total{case_type,status,severity}`.
- `catalog_admin_corrections_total{operation,result}` and `catalog_admin_correction_reopens_total{reason_code}`.

Labels must not contain product names, GTINs, barcodes, raw source references, upload URLs, actor emails, or phone numbers.

Import funnel metric stages are fixed to `batch_created`, `mapping_approved`, `validation_completed`, `moderation_completed`, `apply_completed`, and `terminal_without_apply`. Missing or skipped stages must emit `result=not_applicable`, not disappear from dashboards.

### Logs And Traces

Required log fields: `request_id`, `trace_id`, `tenant_id`, `outlet_id`, `actor_id_hash`, `capability`, `batch_id`, `row_id`, `moderation_item_id`, `decision_id`, `source_type`, `state_from`, `state_to`, `error_code`, and `result`.

Required spans: `catalog.import.create`, `catalog.import.upload_readiness_scan`, `catalog.import.file_structure_scan`, `catalog.import.mapping_review`, `catalog.import.validate_row`, `catalog.import.match_row`, `catalog.moderation.decision`, `catalog.moderation.apply`, `catalog.dedup.scan`, `catalog.quarantine.transition`, and `catalog.index.event_emit`.

### Alerts

| Alert | Severity | Threshold |
|---|---|---|
| `CatalogImportApplyFailures` | P2 | Any apply failure increase for 15 minutes. |
| `CatalogQuarantineSpike` | P2 | High-severity quarantine doubles baseline in 30 minutes. |
| `CatalogRestrictedCandidateSeen` | P2 | Any restricted candidate in production import. |
| `CatalogColdChainCandidateSeenWithoutGate` | P2 | Any cold-chain candidate while V2-059 gate disabled. |
| `CatalogModerationStale` | P2 | Critical item older than 4 hours or high item older than 1 business day. |
| `CatalogMappingValidationFailureSpike` | P3 | Mapping validation failures > 30 percent for 3 batches. |
| `CatalogIndexEventFailure` | P2 | Any source-change event emit failure after apply. |
| `CatalogAiMappingUnsafe` | P2 | Any prompt-injection success, PII false negative, cross-tenant leakage, or raw AI text in telemetry. |
| `CatalogImportAbuseThresholdReached` | P2 | Same tenant/outlet reaches repeated source abuse threshold. |
| `CatalogSupportCaseBacklog` | P2 | Critical case older than 4 business hours or high case older than 1 business day. |

Required dashboards:

- `catalog-import-funnel`: batch counts, stage durations, source quality, validation error rates, completion outcomes.
- `catalog-moderation-sla`: open items, due breaches, p50/p90/p95/p99 by scope/severity/item type.
- `catalog-quarantine-health`: open quarantine by reason/severity, releases, legal holds, repeated abuse tenants/outlets.
- `catalog-apply-and-index`: apply failures, ledger replay, V2-051 outbox lag, V2-018 projection lag/rebuilds.
- `catalog-ai-quality`: AI disabled state, eval version, override rate, correction rate, malformed output, false accepts, PII/prompt-injection alerts.
- `catalog-support-corrections`: case counts, correction success, reopen rate, escalation owner, support roster coverage.

## Testing Plan

### Unit Tests

- GTIN/EAN/UPC validation.
- Money paise and decimal quantity parsing without floats.
- UOM, pack, MRP, HSN, GST, category, restricted, and cold-chain validators.
- Mapping proposal confidence, required-field coverage, holdout validation, and activation gates.
- Deterministic match ordering and fuzzy score bucketing.
- `catalog_match_normalize_v1`, `catalog_fuzzy_product_score_v1`, tie-breakers, and all golden matching fixtures listed in this spec.
- Tenant duplicate listing and barcode conflict predicates.
- Moderation and batch state-machine legal transitions.
- Quarantine lifecycle transitions for batch, source file, row, moderation item, and dedup candidate.
- AI strict-output parsing, no-JSON-repair behavior, confidence bucket handling, PII threshold handling, and manual fallback.
- Redaction of logs, audit, metrics, and events.

### Integration Tests

- Import batch create with RLS, idempotency, upload references, and queue enqueue.
- V2-029 upload states: non-finalized, scan-pending, clean, malware/quarantine, wrong tenant, wrong kind.
- CSV/XLSX parse and structure scan with malformed, oversized, formula, and localized-header fixtures.
- Assisted ERP export mapping review: generated proposal, human edit, deterministic validation, approval.
- Matching creates listing update, new master proposal, barcode conflict, restricted quarantine, and cold-chain quarantine rows.
- Apply worker writes through V2-024 contract fake or accepted helper and emits event/outbox rows after commit.
- Quarantine release cannot bypass V2-046/V2-059 gates.
- Malware or unsafe V2-029 upload creates batch/source-file quarantine only and never parses rows, previews, AI/OCR, mapping, or apply.
- Support diagnostic API/view returns `CatalogImportSupportDiagnosticV1` safe fields only for an active case.
- RLS proves tenant A cannot read tenant B batches, rows, mappings, moderation items, or quarantine.

### E2E Tests

- Operator uploads a small ERP/POS export, approves mapping, resolves one match, approves one listing, rejects one row, and sees completed-with-rejects.
- Product image upload becomes available for moderation only after V2-029 scan-clean status.
- Store manager resolves duplicate barcode conflict with an allowed duplicate reason.
- Restricted and cold-chain rows are excluded/quarantined in pilot default.
- Platform moderator rejects high-blast-radius global merge candidate.
- Search receives V2-018 source-change event after approval; indexing lag does not block canonical apply.
- Support opens a case for apply failure, retries an allowed failed stage, escalates a canonical correction, and sees safe case status without raw source data.

### Contract And Permission Tests

- OpenAPI schemas cover every route, cursor, request, response, and problem code.
- OpenAPI fixture names must include `openapi_import_batch_create_v1`, `openapi_import_batch_replay_v1`, `openapi_mapping_approve_version_conflict_v1`, `openapi_moderation_action_payloads_v1`, `openapi_bulk_action_scope_denied_v1`, `openapi_dedup_preview_snapshot_mismatch_v1`, and `openapi_import_health_safe_projection_v1`.
- V2-051 event fixtures cover valid, malformed, duplicate, unknown-version, replay, and redaction cases for every event fixture name listed in Event Payload Contracts.
- Generated TypeScript clients compile for operator/admin dashboards.
- Every permission matrix row has allow, cross-tenant deny, wrong-outlet deny, missing-capability deny, stale-token deny, stale-version deny, missing-step-up deny, same-actor co-approval deny, spoofed object-id deny, and safe audit tests.

### AI Security And Eval Tests

- Run `ai_mapping_clean_erp_exports_v1`, `ai_mapping_adversarial_headers_v1`, `ai_mapping_pii_source_rows_v1`, `ai_mapping_low_quality_scans_v1`, and `ai_mapping_cross_tenant_leak_v1` before any AI provider flag can enable.
- Tests must prove strict schema validation, malformed-output quarantine, no tool calls, no network calls, no RAG/vector recall, no raw prompt/output telemetry, no tenant leakage, no PII false negatives, and fallback to manual mapping.
- Model, prompt, provider, and cost-estimator version drift requires eval replay; stale eval version blocks AI flag enablement.

### Concurrency And Recovery Tests

- Two moderators decide the same item; one succeeds and one receives version conflict.
- Duplicate import and duplicate worker job converge once.
- Apply worker crash before/after canonical write replays idempotently.
- Dedup scan candidate is superseded if product changes after vector snapshot.
- Global merge with concurrent listing import locks/retries without partial merge.
- Retention cleanup deletes raw payloads only when allowed and keeps hashes/audit.
- Global merge rollback playbook tests reversible split, irreversible forward-fix classification, search rebuild, support case linkage, and customer-impact note.

### Migration, Retention, And Observability Tests

- Migration upgrade creates every enum, table, constraint, index, RLS policy, retention field, and trigger/outbox dependency required by the DDL baseline.
- Migration downgrade or rollback leaves evidence tables readable, disables writes through flags, and does not orphan quarantine, moderation, decision, or apply ledger rows.
- Backfill tests populate `retention_class`, `retention_until`, and `legal_hold_id` defaults without exposing raw payloads.
- RLS policy tests run both before and after migration rollback paths.
- Retention fixtures verify raw row cleanup, legal hold skip, hash preservation, sealed audit, event redaction, and support projection redaction.
- Observability tests assert metric labels are allowlisted, dashboards load from aggregate data, and alerts fire for apply failure, quarantine spike, AI unsafe finding, support backlog, and index event failure.

## Acceptance Criteria

- V2-025 is implementable without full BYO external ERP mode.
- Phase 1 assisted import uses manual upload/export and V2-029 scan-clean gates.
- AI is proposal-only and never writes directly.
- Zapna canonical backend is source of truth for online commerce after approved import.
- Restricted and cold-chain candidates are excluded/quarantined by default.
- Import batches, staging tables, scanners, validators, quarantine, duplicate rules, moderation queues, human review, audit, APIs, jobs, events, and tests are all specified.
- All API routes have OpenAPI component schemas, concrete request/response fixtures, stable problem codes, cursor envelopes where applicable, idempotency replay behavior for mutating routes, expected-version behavior for state-changing decisions, generated-client compatibility, and audit.
- V2-024 helper contract version `v2_024.catalog_mutation_helpers.v1` or an explicitly updated accepted version passes the listed helper fixtures before apply-worker merge.
- V2-051 accepts all listed event schemas and fixture versions, including valid, malformed, duplicate, unknown-version, replay, and redaction cases, before producer merge.
- V2-052 accepts retention/legal-hold class mapping for every artifact type before production enablement.
- AI provider calls remain disabled unless V2-022/V2-049 gates close, strict output schemas pass, holdout validation passes, PII false negatives are zero, prompt-injection success is zero, and monitoring gates are active.
- Deterministic matching and dedup pass the named golden fixtures with stable candidate order, score buckets, hard-conflict handling, vector snapshot hashes, and supersession behavior.
- Quarantine lifecycle tests prove source-file malware no-parse behavior and one release authority through `catalog_quarantine_record`.
- Tenant listing and global product changes use separate scopes and capabilities.
- V2-018 source-change events are emitted after committed canonical changes.
- Production pilot cannot start until numeric rollout thresholds, support roster, dashboards, alerts, runbooks, rollback verification, and sign-off artifact are complete.

## Rollout Plan

1. Close all `BLOCKED DECISIONS`; until then, V2-025 remains blocked.
2. Create migrations for V2-025-owned tables, enums, indexes, RLS policies, retention fields, and flags with create/apply/global-merge/AI flags disabled.
3. Implement validators, parsers, mapping proposal storage, event outbox, support diagnostics, dashboards, and local contract fakes for development tests only.
4. Merge producer/apply code only after accepted V2-024 helper contract fixtures and V2-051 event fixtures pass.
5. Enable `catalog.import.batch_create_enabled` and `catalog.import.validation_enabled` in staging for seeded tenants; apply remains disabled.
6. Enable mapping review and tenant moderation in staging.
7. Enable tenant listing apply in staging after V2-024 write contract tests pass and rollback verification dry-run succeeds.
8. Run global dedup scan in capture-only mode; keep global apply disabled.
9. Production internal tenant: enable manual file import during staffed support coverage only, with AI, GS1 paid/bulk lookup, restricted sale, cold-chain sellable categories, and global merge apply disabled.
10. Pilot tenant: enable only after the production pilot gate thresholds and sign-off artifact below pass.

### Production Pilot Gate Thresholds

Pilot sign-off artifact `CatalogImportPilotGateV1` must include tenant/outlet id, gate owner, support roster, dashboard links, runbook links, dependency evidence ids, threshold results, rollback owner, and final go/no-go decision. Required thresholds:

| Gate | Threshold |
|---|---|
| Dependency evidence | V2-024 helper fixtures accepted, V2-051 event fixtures accepted, V2-052 retention classes accepted, V2-048 flags registered, V2-050 generated clients compiled |
| Source quality dry-run | At least 2 internal/import dry-runs and 1 tenant pilot dry-run; `>= 95 percent` rows valid or explicitly rejected with safe reason; 0 unknown parser crashes |
| Mapping quality | Required fields mapped or reviewer-waived for 100 percent of accepted rows; holdout validation passes; AI disabled unless AI gates pass |
| Moderation SLA | Critical/legal p95 <= 4 business hours; high p95 <= 1 business day; no overdue critical/high items at launch |
| Quarantine checks | 0 open high/legal quarantine for pilot outlet; 0 restricted/cold-chain rows marked sellable while gates disabled; malware no-parse test passed |
| Apply health | 0 unresolved apply failures; ledger replay smoke passed; V2-024 idempotent replay fixture passed |
| Index event health | 100 percent source-change/delete outbox events acked by V2-018 in staging; production internal tenant p95 projection lag <= 5 minutes for 24 hours |
| Retention and privacy | Cleanup dry-run passed; 0 raw source/AI/OCR text in logs, metrics, traces, events, support diagnostics, or audit samples |
| Support readiness | Runbooks linked; staffed coverage window and escalation roster named; P2 alert routing tested; support case workflow smoke passed |
| Rollback readiness | Tenant repair and search rebuild dry-run passed; global merge remains capture-only unless rollback playbook accepted |

Rollback:

1. Disable `catalog.import.batch_create_enabled` to stop new imports.
2. Disable `catalog.moderation.apply_enabled` to stop source-of-truth writes while preserving decisions.
3. Pause workers by queue name; keep staging, moderation, quarantine, audit, and apply ledger tables intact.
4. Use `catalog_apply_ledger` for reversible tenant import repairs where safe.
5. Forward-fix any catalog facts already used by orders/search; do not hard-delete production evidence.
6. Run V2-018 reconcile/rebuild for affected tenant/outlet after correction.

### Rollback Verification And Global Merge Recovery

Rollback verification checklist:

1. Confirm flags disabled and new import/create/apply requests receive safe disabled responses.
2. Confirm workers are paused or draining without dropping queued jobs.
3. Snapshot affected batch ids, moderation item ids, decisions, apply ledger ids, event ids, and V2-018 projection ids.
4. Classify each ledger row using the matrix below.
5. For reversible tenant listing operations, apply the V2-024 accepted repair helper or create a corrective moderation decision; never edit canonical tables directly.
6. For irreversible or customer-visible facts, create a forward-fix decision, support case, and search rebuild; do not hard-delete evidence.
7. Verify V2-018 rebuild/replay completes and catalog import dashboards return to healthy thresholds.
8. Record rollback result, residual risk, customer/support impact, and owner sign-off in the incident/change record.

Irreversible-change matrix:

| Operation | Reversible when | Irreversible or forward-fix when | Required handling |
|---|---|---|---|
| Tenant listing create/update | No checkout/order snapshot or external export consumed the new fact; V2-024 before hash matches | Fact was used by checkout/order/search campaign or before hash no longer matches | Corrective moderation decision, V2-024 repair helper, search rebuild |
| Barcode/GTIN attach | No conflicting later attach and no order snapshot used it | Conflict propagated to orders/support dispute | Forward-fix barcode/GTIN state, support case, audit |
| Global field correction | No dependent tenant listings/orders and preview hash still current | Dependent facts or orders exist | New global correction, blast-radius support note, search rebuild |
| Global merge | Only capture-only candidate, no apply committed | Any committed global merge with downstream use | `split_reopen` corrective workflow, not destructive delete |
| Quarantine release | Released to rejected/hidden draft and no apply | Released item applied or category gate changed | New quarantine/correction decision and support escalation |

## Implementation Notes

- Use structured CSV/XLSX/XML parsers and schema validators; do not parse source rows with ad hoc string logic.
- Use V2-024 mutation helpers for canonical writes; controllers never write canonical tables directly.
- Use V2-029 upload metadata APIs; do not inspect object storage directly from V2-025.
- Use one transaction for apply ledger, canonical mutation, audit/event rows, and outbox insert.
- Do not introduce stale `catalog_product` or `store_sku` write targets.
- Keep source field names, raw row snippets, OCR/AI output, and ERP export payloads out of logs and events.

## Open Questions

The optional questions below do not unblock engineering while the `BLOCKED DECISIONS` remain open. Defaults apply only after the required upstream contract gates close.

| Question | Default | Blocks |
|---|---|---|
| Which GS1 access tier is approved? | Disable paid/bulk lookup; manual/per-GTIN only if credentials are approved. | Paid/bulk GS1 only |
| Should manufacturers have self-serve claims? | No; operator-uploaded evidence only. | Manufacturer portal only |
| Can AI mapping/extraction run in production? | No; disabled until V2-022 and V2-049 pass. | AI provider calls only |
| Can restricted SKUs be sold? | No; excluded/quarantined until V2-046 passes. | Restricted sale only |
| Can cold-chain SKUs be sold? | No; excluded/quarantined until V2-059 passes. | Cold-chain sale only |

Optional GS1 behavior is not part of the V2-025 core. Before any manual/per-GTIN lookup is enabled, a separate route, capability, audit payload, provider credential owner, rate limit, response redaction rule, and retention class must be added to this spec or an owner spec. Paid/bulk GS1 lookup remains disabled.

## BLOCKED DECISIONS

### BD-001: V2-024 Canonical Helper Acceptance

- Owner: V2-024 catalog data model owner and Commerce platform owner.
- Required decision: Accept `v2_024.catalog_mutation_helpers.v1` or provide a replacement helper contract with equivalent request/response schemas, idempotency, expected-version behavior, conflict codes, before/after hashes, and rollback classification.
- Engineering gate: V2-025 apply worker, canonical write tests, tenant listing apply, global field correction, and global merge/split behavior cannot start or merge until V2-024 helper fixtures pass.

### BD-002: V2-051 Event Schema Fixture Acceptance

- Owner: V2-051 event platform owner and V2-018 search consumer owner.
- Required decision: Accept every V2-025 event schema and fixture version listed in this spec, including valid, malformed, duplicate, unknown-version, replay, and redaction cases.
- Engineering gate: V2-025 producer/outbox merge and V2-018 source-change integration cannot start until accepted fixture evidence exists.

### BD-003: V2-052 Retention And Legal Hold Approval

- Owner: V2-052 retention/privacy owner with legal/privacy approver.
- Required decision: Approve retention classes, legal hold mapping, export/erasure eligibility, cleanup authority, and support access rules for uploads, source rows, AI/OCR hashes, moderation notes, quarantine records, apply ledgers, and events.
- Engineering gate: Production enablement and any persistent raw payload pointer behavior remain blocked; cleanup migrations must fail closed without V2-052 registry proof.

### BD-004: AI Gateway, Cost Guard, Eval, And Provider Approval

- Owner: V2-022 AI gateway owner, V2-049 cost guard owner, Commerce platform owner, and security/privacy reviewer.
- Required decision: Approve provider/model/prompt versions, structured output schema, no-RAG/no-tool boundary, cost reservation behavior, adversarial eval suites, PII thresholds, tenant-leakage tests, monitoring gates, and rollback/refusal behavior.
- Engineering gate: `catalog.import.ai_mapping_enabled` and `catalog.import.image_extraction_enabled` remain disabled; manual deterministic mapping remains the only allowed path.

### BD-005: V2-048/V2-050 Flag, Cursor, And Generated-Client Acceptance

- Owner: V2-048 feature flag owner, V2-050 API/platform owner, operator/admin dashboard owners.
- Required decision: Register exact flag names, kill-switch behavior, cursor envelope compatibility, problem-code registry entries, route ownership, and generated-client compatibility.
- Engineering gate: API route merge, dashboard integration, and production flag enablement remain blocked until generated clients compile against the accepted OpenAPI.

### BD-006: Learned Vector Or Embedding Dedup Approval

- Owner: Commerce platform owner, V2-022 AI/security owner if a model-derived vector is proposed, and platform catalog admin owner.
- Required decision: Decide whether dedup stays on `lexical_signature_v1` or introduces learned embeddings with model/version, retention, eval, rollback, and privacy approval.
- Engineering gate: This spec permits only non-AI `lexical_signature_v1`; learned-vector dedup cannot be implemented or enabled under V2-025 until approved.

## Definition Of Done

- All `BLOCKED DECISIONS` are closed with owner-approved evidence, or the spec remains blocked and must not be labeled production-ready.
- Required migrations, APIs, jobs, event schemas, permissions, and test fixtures are implemented.
- Unit, integration, E2E, contract, permission, concurrency, migration, observability, and rollback tests pass.
- Staging smoke proves upload import, mapping review, validation, moderation, reject, quarantine, duplicate conflict, apply, event emission, and safe disable.
- Production enablement evidence records pilot catalog approval, legal category exclusions, V2-024 apply acceptance, V2-052 retention approval, dashboards, alerts, runbooks, and staffed support ownership.

