spec_id: V2-029
title: V2-029: Phase 1 Stock Sheet And Product Image Upload
status: Rewritten for one-supermarket Phase 1 reset
updated_at: 2026-07-16

# V2-029: Phase 1 Stock Sheet And Product Image Upload

## Status

This is the Phase 1 upload contract for the one-supermarket pilot. It replaces
the broad upload-service platform scope with three upload kinds only:

- `stock_sheet`
- `fresh_produce_sheet`
- `product_image`

Implementation may start behind upload-owned disabled guards after the V2-004 API foundation, V2-026 capability checks, and V2-050 generated-client conventions are available. Production enablement is still a release decision, not granted by this spec.

## Purpose

Give the operator a safe way to upload the supermarket stock sheet and optional
product images. V2-029 stores upload metadata, proves file integrity, tracks scan
and processing state, and hands safe upload references to V2-033 parsing and V2-025 publish review. V2-024 consumes only approved safe image references.

V2-029 does not parse stock rows, map columns, approve catalog changes, or publish listings. It also does not fetch provider images, generate images, or autonomously attach media.

## Phase 1 Scope

- Accept ordinary-stock and separately selected fresh-produce CSV/XLSX uploads
  for one `store_id` and one `outlet_id`.
- Accept optional product image uploads that can later be linked to staged or published listings by V2-025 row decisions.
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
  local-agent integration, customer checkout dependency on POS data, provider
  fetch, AI model orchestration, image generation, prompt ownership, provenance,
  or autonomous listing attachment. V2-066 may later reuse V2-029 scan, variant,
  storage, and readiness seams under its own plan and production gates; that lane
  remains production-disabled until then.

## Dependencies And Foundation

| Dependency | Use |
|---|---|
| V2-004 | Go API, Postgres, tenant/outlet context, idempotency, API envelope, worker pattern. |
| V2-026 | Capabilities for operator upload, image attach, support read, and quarantine review. |
| V2-050 | `/v1` routes, OpenAPI, generated clients. |
| V2-033 | Consumes finalized clean stock sheets only. |
| V2-025 | Consumes clean upload references for validate/preview/approve/apply. |
| V2-024 | Stores approved product image references only after publish or operator-approved attach. |
| Domain guards | Upload enablement and emergency pause are owned by V2-029/import flow. |

External docs checked on 2026-07-04:

- Go `encoding/csv`: https://pkg.go.dev/encoding/csv
- Excelize Go XLSX reader: https://pkg.go.dev/github.com/xuri/excelize/v2

## Provider-Neutral Storage Contract

- Production uses private, versioned S3-compatible object storage behind an
  explicit private HTTPS endpoint. TLS certificate verification is mandatory,
  an optional private CA may be appended to the system trust roots, and the
  addressing style is explicitly `path` or `virtual_hosted`.
- Production upload network topology and its private-reachability evidence are
  governed by the approved self-hosted design; no alternate application upload
  relay is added.
- The AWS SDK for Go v2 remains an implementation detail as the S3 wire-protocol
  client. Provider acceptance is capability-based: presigned POST, authoritative
  HEAD metadata, version-pinned GET and delete, processed-variant PUT/read,
  checksums, versioning, and SSE-KMS must pass the V2-029 contract.
- SSE-KMS retains the interoperable S3 wire value `aws:kms`. The configured and
  observed key authority must match exactly and fail closed when absent,
  malformed, or different. No AWS account, IAM policy model, KMS ARN,
  CloudFront distribution, or provider-name branch is application authority.
- Credentials come from the standard SDK credential provider chain or a
  deployment-owned mounted credential file. Credentials, endpoints, bucket and
  object keys, provider version IDs, KMS references, signed transfer material,
  and sealed storage references never enter safe DTOs, logs, audit payloads,
  traces, events, or support views.
- SeaweedFS 4.29 with OpenBao-backed key authority is the first pinned tested
  self-hosted deployment. It is release-candidate infrastructure owned by the
  deployment plans, not an application dependency; another S3-compatible
  provider is acceptable only after passing the same fail-closed capability
  contract.

## V2-033 Safe Stock-Sheet Source

- The existing `/v1/internal/uploads/{upload_id}/ready-for-parse` route,
  capability, status/problem behavior, `Cache-Control: no-store`, and
  `StockSheetReadiness` fields remain byte/schema compatible. No provider or
  storage field is added to that DTO.
- Parse-start checks readiness metadata only. The V2-033 worker obtains bytes
  through one in-process V2-029 source method that returns the unchanged
  readiness value plus an `io.ReadCloser`; V2-033 owns no S3 client, endpoint,
  credentials, bucket/key parsing, or provider condition.
- V2-029 evaluates the same clean stock-sheet state, scan, kind, and exact
  tenant/store/outlet predicates under forced RLS, audits eligibility in that
  tenant transaction, and opens the exact finalized sealed reference through
  `UploadStorage`.
- The worker must drain the stream to its terminal result and check `Close`.
  V2-029 bounds reads to the persisted size plus one byte, recomputes SHA-256,
  and returns one stable generic failure for overflow, short data, checksum or
  read failure, early close, or underlying close failure.

## Core Data Model

### `upload_object`

| Field | Notes |
|---|---|
| `upload_id` | Stable opaque id. |
| `store_id` | Required even for one supermarket. |
| `outlet_id` | Required for Phase 1 outlet scoping. |
| `kind` | `stock_sheet`, `fresh_produce_sheet`, or `product_image`. |
| `state` | Upload lifecycle state below. |
| `original_filename` | Display-only; never used for object key authority. |
| `declared_content_type` | Client-declared hint. |
| `detected_content_type` | Server sniff result. |
| `size_bytes` | Final object size. |
| `sha256` | Required after finalize. |
| `storage_ref` | Internal sealed reference; not exposed to clients. |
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
| `safe_public_ref` | Opaque delivery path only after scan clean and metadata strip. |

## Processed-Variant Delivery

The initial one-supermarket candidate serves each processed variant through the
authenticated Zapna origin with shared body caching disabled. For every request,
the deepest delivery module applies forced tenant/store/outlet scope and current
state/guard checks, opens the exact stored version, fully spools the bounded
body, verifies content type, length, and SHA-256, and only then emits safe
headers and bytes. Nginx is the Internet-public ingress, authenticates to that
private origin over mTLS plus a dedicated service credential, and never receives
S3 authority. Shared caching and cache-specific gates require a later amendment
based on measured load or an explicit latency SLO.

## API Contract

All mutating APIs require `Idempotency-Key`, auth context, `store_id`, and `outlet_id`.

| Route | Method | Purpose |
|---|---|---|
| `/v1/uploads/stock-sheets` | `POST` | Create a signed upload request for CSV/XLSX stock sheet. |
| `/v1/uploads/fresh-produce-sheets` | `POST` | Create a signed upload request for the separate fresh-produce template. |
| `/v1/uploads/product-images` | `POST` | Create a signed upload request for product image. |
| `/v1/uploads/{upload_id}/finalize` | `POST` | Verify object metadata, checksum, size, type, and enqueue scan/processing. |
| `/v1/uploads/{upload_id}` | `GET` | Return safe metadata and current state. |
| `/v1/uploads/{upload_id}/cancel` | `POST` | Cancel a non-ready upload. |
| `/v1/internal/uploads/{upload_id}/ready-for-parse` | `GET` | V2-033 internal check; returns clean stock-sheet metadata only. |
| `/v1/internal/uploads/{upload_id}/ready-image` | `GET` | V2-025/V2-024 internal check; returns clean processed image variants only. |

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
| Owner | Review quarantine metadata and disable uploads under audit; cannot bypass clean-file readiness. |

## Upload Guards

| Guard | Default | Effect |
|---|---|---|
| `uploads.stock_sheet.enabled` | Off | Enables new stock sheet upload requests. |
| `uploads.fresh_produce_sheet.enabled` | Off | Enables the separate fresh-produce upload path. |
| `uploads.product_image.enabled` | Off | Enables new product image upload requests. |
| `uploads.scan.enforce` | On | Blocks downstream use unless scan state is clean. |
| `uploads.product_image.public_variants.enabled` | Off | Enables processed catalog image variants. |
| `uploads.emergency_pause` | Off | Stops new creation, finalization, processing-to-ready transitions, and public-variant publication. |

Upload guards must not bypass tenant/outlet checks, scan-clean requirements,
idempotency, audit, or quarantine. Emergency pause and rollback preserve existing
ready stock-sheet metadata/readiness unless the separate maintenance epoch or an
incident-specific read pause is active.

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
V2-025, or V2-024.

## Thought Experiments

- Messy sheet with `Rate`, `Bal`, and `ItemDesc`: accepted as an upload if type, size, checksum, and scan pass; parsing and mapping are V2-033/V2-035 responsibilities.
- Duplicate upload of the same file: checksum and idempotency record the duplicate; a new import run may be created only by V2-025/V2-033 rules.
- XLSX hidden sheet, formula, macro, or external link: upload can finalize, but sheet safety checks mark it `failed_validation` or require parser quarantine before V2-033 reads rows.
- Product image contains EXIF location data: image is processed and metadata stripped before any public variant is created.
- Scanner unavailable: state remains `scan_queued` or `scanning`; downstream readiness endpoints fail closed.
- Operator pauses uploads during an incident: creation, finalization,
  processing-to-ready transitions, and public-variant publication stop; existing
  ready stock-sheet metadata/readiness remains readable unless maintenance or an
  incident-specific read pause is active, and existing orders remain visible
  elsewhere.
- Customer orders while upload is pending: checkout uses already published V2-024 catalog and stock; pending uploads have no customer effect.

## Verification Evidence

Implementation must record:

- Command output for unit, API contract, RLS, idempotency, upload finalize, scan, image processing, and rollback tests.
- Synthetic bounded stock-sheet and product-image outcomes proving size/type,
  checksum verification, scan/final state, metadata stripping, and no storage
  authority leakage without recording filenames, upload/object identifiers,
  variant references, or content hashes.
- Negative evidence for wrong tenant/outlet, bad checksum, oversized file, unsupported type, scan pending, quarantined file, and disabled guard.
- OpenAPI/generated-client evidence for upload creation, finalize, metadata read, and readiness checks.
- Closed frozen-evidence schemas follow Plan 00's fixed named-integrity-field
  policy; no upload or storage authority enters them.
- Provider-contract evidence for private verified-TLS endpoint validation,
  operator-to-S3 private reachability, explicit addressing, version-pinned
  operations, exact SSE-KMS authority, and provider-error redaction.
- Characterization evidence that V2-033/V2-025/V2-024 readiness DTOs have zero
  provider-field drift, plus safe stock-sheet byte-handle tests for exact scope,
  scan/state denial, bounded size/SHA-256 verification, and close behavior.

## Definition Of Done

- Only `stock_sheet`, `fresh_produce_sheet`, and `product_image` upload kinds
  are implemented for Phase 1.
- Clean stock sheets can be handed to V2-033 by `upload_id`, `store_id`,
  `outlet_id`, checksum, unchanged safe metadata, and the bounded verified
  in-process byte handle. V2-033 receives no storage-provider authority.
- Clean product images can be handed to V2-025/V2-024 by `upload_id`,
  `image_variant_ref`, checksum, dimensions, and safe metadata. Those owning
  slices control publication and attachment.
- Quarantined, failed, deleted, or non-clean uploads cannot be parsed, attached, published, or served.
- Processed variants use the authenticated exact-version bounded-spool origin
  with shared body caching disabled for the initial one-supermarket candidate.
- Upload guards stop creation, finalization, processing-to-ready transitions,
  and public-variant publication without hiding existing ready stock-sheet
  metadata/readiness, audit, or recovery paths except under maintenance or an
  incident-specific read pause.
- Production storage is selected by the private S3 capability contract rather
  than an AWS account/provider identity; SeaweedFS is the first tested
  deployment, not an application dependency.
- No broad upload platform behavior or Phase 2 POS behavior is present.
