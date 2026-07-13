spec_id: V2-029
title: V2-029: Phase 1 Stock Sheet And Product Image Upload
status: Rewritten for one-supermarket Phase 1 reset
updated_at: 2026-07-04

# V2-029: Phase 1 Stock Sheet And Product Image Upload

## Status

This is the Phase 1 upload contract for the one-supermarket pilot. It replaces the broad upload-service platform scope with two upload kinds only:

- `stock_sheet`
- `product_image`

Implementation may start behind upload-owned disabled guards after the V2-004 API foundation, V2-026 capability checks, and V2-050 generated-client conventions are available. Production enablement is still a release decision, not granted by this spec.

## Purpose

Give the operator a safe way to upload the supermarket stock sheet and optional
product images. V2-029 also materializes registered provider sources and AI
generated derivatives for V2-066. It stores upload metadata, proves file
integrity, tracks scan and processing state, and hands safe upload references to
V2-033 parsing and V2-025 publish review. It separately hands clean image
references to V2-066 image regeneration.

V2-029 does not parse stock rows, map columns, approve catalog changes, or publish listings.

## Phase 1 Scope

- Accept CSV and XLSX stock sheet uploads for one `store_id` and one `outlet_id`.
- Accept optional product image uploads that can later be linked to staged or published listings by V2-025 row decisions.
- Accept V2-066 `external_provider_fetch` sources and
  `ai_generated_derivative` outputs as `product_image` objects through internal
  materialization routes; both follow normal scan, metadata stripping,
  processing, and public-variant readiness.
- Store upload metadata: `upload_id`, `store_id`, `outlet_id`, `kind`, original filename display value, declared content type, detected content type, size, SHA-256 checksum, uploader, timestamps, and state.
- Require malware scan or equivalent configured scanner result before a stock sheet can be parsed or an image can be attached.
- Strip image metadata before any product image is shown or linked as public catalog media.
- Provide signed upload creation and finalize APIs; clients do not send large binary files in normal JSON API bodies.
- Keep object-store keys and signed URLs out of logs, events, support views, and downstream payloads.
- Keep rejected, quarantined, deleted, and non-clean uploads unavailable to V2-033, V2-025, V2-024, and storefront clients.

## Out Of Scope

- Generic tenant file manager, support attachments, invoices, legal-hold program, export archives, customer uploads, delivery proof, returns proof, or broad document upload.
- Public bucket access or long-lived public URLs for raw uploads.
- OCR, stock-sheet parsing, catalog extraction, duplicate detection, mapping, moderation, or publish decisions.
- POS writeback, connector marketplace, live POS checkout authority, Frappe,
  ERPNext, POSNext, generic BYO ERP platform behavior, live Tally, ODBC,
  local-agent integration, customer checkout dependency on POS data, AI model
  orchestration, provider selection, prompt ownership, or listing-attachment
  decisions. V2-066 owns those image workflow decisions.

## Dependencies And Foundation

| Dependency | Use |
|---|---|
| V2-004 | Go API, Postgres, tenant/outlet context, idempotency, API envelope, worker pattern. |
| V2-026 | Capabilities for operator upload, image attach, support read, and quarantine review. |
| V2-050 | `/v1` routes, OpenAPI, generated clients. |
| V2-033 | Consumes finalized clean stock sheets only. |
| V2-025 | Consumes clean upload references for validate/preview/approve/apply. |
| V2-024 | Stores approved product image references only after publish or operator-approved attach. |
| V2-066 | Materializes provider sources and generated derivatives, then consumes ready/clean variants for autonomous primary-image attach. |
| Domain guards | Upload enablement and emergency pause are owned by V2-029/import flow. |

External docs checked on 2026-07-04:

- Go `encoding/csv`: https://pkg.go.dev/encoding/csv
- Excelize Go XLSX reader: https://pkg.go.dev/github.com/xuri/excelize/v2

## Core Data Model

### `upload_object`

| Field | Notes |
|---|---|
| `upload_id` | Stable opaque id. |
| `store_id` | Required even for one supermarket. |
| `outlet_id` | Required for Phase 1 outlet scoping. |
| `kind` | `stock_sheet` or `product_image`. |
| `state` | Upload lifecycle state below. |
| `original_filename` | Display-only; never used for object key authority. |
| `declared_content_type` | Client-declared hint. |
| `detected_content_type` | Server sniff result. |
| `size_bytes` | Final object size. |
| `sha256` | Required after finalize. |
| `storage_ref` | Internal sealed reference; not exposed to clients. |
| `source` | `client_upload`, `external_provider_fetch`, or `ai_generated_derivative` for `product_image`; internal values cannot be client-selected. |
| `parent_upload_id`, `generation_attempt_id` | Required lineage for `ai_generated_derivative`; null otherwise. |
| `scan_state` | `not_required`, `queued`, `clean`, `infected`, `failed`. |
| `processing_state` | For image normalization or sheet safety checks. |
| `uploaded_by_actor_id` | Operator or service actor. |
| `created_at`, `finalized_at`, `ready_at`, `deleted_at` | Lifecycle timestamps. |

### `product_image_variant`

| Field | Notes |
|---|---|
| `variant_id` | Stable id for processed image. |
| `upload_id` | Parent image upload. |
| `store_id`, `outlet_id` | Required scope. |
| `variant_name` | `thumbnail`, `listing`, or `detail`. |
| `content_hash` | Immutable variant identity. |
| `safe_public_ref` | CDN/path reference only after scan clean and EXIF strip. |

## API Contract

All mutating APIs require `Idempotency-Key`, auth context, `store_id`, and `outlet_id`.

| Route | Method | Purpose |
|---|---|---|
| `/v1/uploads/stock-sheets` | `POST` | Create a signed upload request for CSV/XLSX stock sheet. |
| `/v1/uploads/product-images` | `POST` | Create a signed upload request for product image. |
| `/v1/uploads/{upload_id}/finalize` | `POST` | Verify object metadata, checksum, size, type, and enqueue scan/processing. |
| `/v1/uploads/{upload_id}` | `GET` | Return safe metadata and current state. |
| `/v1/uploads/{upload_id}/cancel` | `POST` | Cancel a non-ready upload. |
| `/v1/internal/uploads/{upload_id}/ready-for-parse` | `GET` | V2-033 internal check; returns clean stock-sheet metadata only. |
| `/v1/internal/uploads/{upload_id}/ready-image` | `GET` | V2-025/V2-024 internal check; returns clean processed image variants only. |
| `/v1/internal/uploads/materialize-external-image` | `POST` | Materialize a registered V2-066 provider source as untrusted product-image bytes. |
| `/v1/internal/uploads/materialize-generated-image` | `POST` | Register V2-022 output as an untrusted generated derivative and enqueue normal scan/processing. |

### Stable Problem Codes

- `upload.kind_not_allowed`
- `upload.content_type_not_allowed`
- `upload.size_limit_exceeded`
- `upload.checksum_mismatch`
- `upload.not_finalized`
- `upload.scan_pending`
- `upload.quarantined`
- `upload.deleted`
- `upload.wrong_store_or_outlet`
- `upload.feature_disabled`

## Roles And Capabilities

| Actor | Capability |
|---|---|
| Owner | Upload stock sheets and product images; cancel own pending uploads; view upload state. |
| Operator | Upload stock sheets and product images for assigned outlet; view safe metadata. |
| Backend worker | Finalize, scan, process, and mark state transitions. |
| V2-066 service worker | Materialize registered source/generated image bytes and attach only ready/clean references under service capabilities. |
| Support | View safe upload metadata with case binding; cannot read raw files by default. |
| Security/admin | Quarantine review and incident disable under audited break-glass. |

## Upload Guards

| Guard | Default | Effect |
|---|---|---|
| `uploads.stock_sheet.enabled` | Off | Enables new stock sheet upload requests. |
| `uploads.product_image.enabled` | Off | Enables new product image upload requests. |
| `uploads.scan.enforce` | On | Blocks downstream use unless scan state is clean. |
| `uploads.product_image.public_variants.enabled` | Off | Enables processed catalog image variants. |
| `uploads.external_provider_fetch.enabled` | Off | Enables registered V2-066 provider-source materialization. |
| `uploads.ai_generated_derivative.enabled` | Off | Enables generated-output materialization; does not enable autonomous attach by itself. |
| `uploads.emergency_pause` | Off | Stops new upload/finalize work while preserving metadata reads and recovery. |

Upload guards must not bypass tenant/outlet checks, scan-clean requirements,
idempotency, audit, or quarantine.

## State Machine

```text
requested
-> uploaded
-> finalize_pending
-> scan_queued
-> scanning
-> processing
-> ready
```

Terminal or recovery states:

```text
cancelled
failed_validation
failed_processing
quarantined
deleted
```

Only `ready` uploads with `scan_state = clean` can be consumed by V2-033,
V2-025, or V2-066. Provider and AI bytes never use skip-scan or
`trusted_server_generated` readiness.

## Thought Experiments

- Messy sheet with `Rate`, `Bal`, and `ItemDesc`: accepted as an upload if type, size, checksum, and scan pass; parsing and mapping are V2-033/V2-035 responsibilities.
- Duplicate upload of the same file: checksum and idempotency record the duplicate; a new import run may be created only by V2-025/V2-033 rules.
- XLSX hidden sheet, formula, macro, or external link: upload can finalize, but sheet safety checks mark it `failed_validation` or require parser quarantine before V2-033 reads rows.
- Product image contains EXIF location data: image is processed and metadata stripped before any public variant is created.
- Scanner unavailable: state remains `scan_queued` or `scanning`; downstream readiness endpoints fail closed.
- Operator pauses new uploads during incident: new upload creation fails; existing ready uploads remain readable for recovery and existing orders remain visible elsewhere.
- Customer orders while upload is pending: checkout uses already published V2-024 catalog and stock; pending uploads have no customer effect.
- AI output materializes successfully but scan/decode fails: the upload cannot
  produce a serving reference; V2-066 retries or requests a new source.

## Verification Evidence

Implementation must record:

- Command output for unit, API contract, RLS, idempotency, upload finalize, scan, image processing, and rollback tests.
- Sample stock sheet filename, size, SHA-256, detected MIME, scan result, and final state.
- Sample product image metadata, EXIF-strip evidence, processed variant refs, and no raw object key leakage.
- Negative evidence for wrong tenant/outlet, bad checksum, oversized file, unsupported type, scan pending, quarantined file, and disabled guard.
- OpenAPI/generated-client evidence for upload creation, finalize, metadata read, and readiness checks.

## Definition Of Done

- Only `stock_sheet` and `product_image` upload kinds are implemented for Phase 1.
- Clean stock sheets can be handed to V2-033 by `upload_id`, `store_id`, `outlet_id`, checksum, and safe metadata.
- Clean product images can be handed to V2-025 or V2-066 by `upload_id`,
  `image_variant_ref`, checksum, dimensions, lineage, and safe metadata. V2-025
  controls structured row publication; V2-066 controls the narrow autonomous
  generated-primary-image attachment lane.
- Quarantined, failed, deleted, or non-clean uploads cannot be parsed, attached, published, or served.
- Upload guards stop new unsafe actions without hiding existing metadata, audit, or recovery paths.
- No broad upload platform behavior or Phase 2 POS behavior is present.
