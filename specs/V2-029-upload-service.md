spec_id: V2-029
title: V2-029: Upload Service
contract_status: Repaired implementation contract; production enablement blocked
production_enablement_status: Blocked pending explicit gates in BLOCKED DECISIONS
source_v2_spec: specs_v2/V2-029-upload-service.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-029: Upload Service

## Status

Implementation contract repaired for V2-029. Not production-ready.

This file is the canonical implementation contract for upload, object-storage, processing, and signed-download behavior. Historical files under `specs/` and historical architecture notes are evidence only. Production enablement remains blocked until every `BLOCKED DECISION` in this file is closed and the rollout gates pass; no engineer may treat this spec as production-ready while those gates remain open.

## Owner

Platform API owner for the service contract. Security owner for malware quarantine, support access, and sensitive download controls. SRE owner for object-store, scanner, CDN, and retention operations.

## Summary

The upload service gives Zapna clients, workers, and domain services a single safe way to register files, upload bytes to object storage, validate and process those bytes, attach files to business objects, and mint short-lived download URLs. It owns object-store keys, upload metadata, scan state, transformations, download authorization, retention hooks, quarantine, and audit events.

The service does not own the business decision attached to a file. Catalog, onboarding, delivery, returns, invoicing, support, DPDP exports, tenant exports, GST rate changes, and inventory reconciliation own their domain records and reference upload objects by `upload_id`.

## Problem

Zapna needs file uploads for product images, custom item photos, onboarding documents, magic-list images and sheets, worksheets, delivery and return proof, support attachments, invoice PDFs, GST notification PDFs, and export archives. A generic signed URL flow is not enough because these files differ in sensitivity, allowed type, size, retention, transformation, visibility, and support access.

Unsafe implementation risks include cross-tenant object reads, bearer download URL leakage, serving unscanned files, retaining PII longer than needed, deleting evidence before legal retention expires, allowing platform staff to browse sensitive uploads without a case, and trusting client-declared file metadata.

## Goals

- Provide a signed upload flow that keeps binary data out of normal API request bodies while preserving server-side authorization, idempotency, and metadata control.
- Serve private objects only through authorized, audited, short-lived download URL minting.
- Keep object-store buckets private; expose public catalog images only through CloudFront distribution rules and immutable public variants.
- Enforce per-kind file type, size, transformation, retention class, sensitivity, and allowed actor rules.
- Scan all user-supplied files for malware before any serving URL, derivative, AI job, support attachment, invoice link, or business reference can become active.
- Quarantine malicious or unprocessable files without leaking threat details to end users.
- Strip EXIF and device/location metadata from user-supplied images before serving or attaching them to business records.
- Provide APIs, state machines, jobs, audit events, metrics, alerts, tests, rollout, and rollback behavior sufficient for production implementation.

## Non-Goals

- No generic tenant file manager or free-form object browsing.
- No video, audio, executable, archive upload, or multipart/resumable client upload support in MVP.
- No direct public S3 bucket access.
- No storage of full presigned upload URLs or full signed download URLs in the database after response emission.
- No payment-provider-hosted KYC document collection inside Zapna. Documents that the payment provider requires directly are uploaded through provider-owned surfaces.
- No OCR, catalog extraction, magic-list parsing, invoice generation, support workflow, DPDP export assembly, or tenant export assembly in this spec; those services consume upload objects.
- No customer age-proof, prescription, or restricted-SKU upload kinds in MVP. V2-046 must add those kinds explicitly before restricted SKUs can launch.

## Users and Personas

- Customer uploading magic-list images, return photos, support attachments, or reading invoice attachments.
- Store owner uploading business registration evidence, GST certificates, opening-balance worksheets, or tenant export archives through approved flows.
- Operator uploading catalog images, custom item images, GST notification PDFs, or inventory evidence.
- Picker or rider uploading delivery, handoff, return, or operational proof when required by workflow.
- Support agent viewing metadata and, when authorized, minting a private download URL for a case-scoped file.
- Platform admin applying legal hold, quarantine review, retention repair, or object-store reconciliation actions.
- Background worker scanning, transforming, registering server-generated files, reconciling objects, and enforcing retention.

## Assumptions

- V2-004 provides the platform API, Postgres, tenant context, RLS conventions, idempotency infrastructure, request IDs, and generated TypeScript clients.
- V2-026 provides fresh step-up actions and capability checks. Upload-sensitive downloads define new action keys in this spec and must be registered there before rollout.
- V2-048 provides feature-flag evaluation and kill switches.
- V2-050 provides API version compatibility and generated client release rules.
- V2-051 provides the outbox/event schema registry. Upload events are schema-registered before consumption by downstream jobs.
- V2-052 provides retention class storage, legal hold semantics, and erasure precedence. This spec seeds upload-specific retention mappings that V2-052 must accept.
- MVP storage provider is AWS S3 with CloudFront for distribution because the historical upload contract, dependent specs, and available source references are S3/CloudFront based.
- User-supplied upload bytes are untrusted until scan and processing complete.
- Server-generated files are trusted only when created by a registered producer job and accompanied by `sha256`, `size_bytes`, `content_type`, `producer_service`, and immutable provenance metadata.
- Under this repair scope, upstream V2-026, V2-051, and V2-052 readiness could not be independently read or verified. Production enablement requires those owners to confirm the step-up action keys, event schemas, and retention/legal-hold mappings named in this spec.

## Dependencies

### Upstream

| Spec | Dependency |
|---|---|
| V2-004 | API scaffold, Postgres, RLS, idempotency, worker foundation, OpenAPI publication. |
| V2-026 | Actor capabilities, fresh step-up, support/admin access controls. |
| V2-048 | Feature flags and kill switches listed in this spec. |
| V2-050 | API compatibility, generated client rules, minimum supported app behavior. |
| V2-051 | Outbox event schemas for upload lifecycle events. |
| V2-052 | Retention classes, legal hold, erasure precedence, sealed audit retention. |

### Downstream Consumers

| Spec | Consumption |
|---|---|
| V2-010 | Customer app uses generated client and Expo upload primitives for customer files. |
| V2-013 | Operator dashboard uses upload metadata, status, and gated download APIs. |
| V2-015 | Rider app attaches `delivery_proof` to POD exception flows. |
| V2-016 | Picker app attaches operational proof when workflow requires it. |
| V2-017 | Onboarding stores business registration and worksheet uploads. |
| V2-022 | AI gateway and magic-list flows consume scanned images/sheets by `upload_id`. |
| V2-025 | Catalog ingestion consumes product image and worksheet uploads. |
| V2-038 | Returns/RTO consumes return proof photos. |
| V2-040 | Invoicing registers server-generated PDFs and bulk export ZIPs. |
| V2-042 | Support tickets reference support attachments by `upload_id`. |
| V2-053 | Customer data export copies eligible attachments and mints gated download URLs. |
| V2-056 | GST rate-change workflow stores source notification PDFs. |
| V2-057 | Inventory reconciliation attaches evidence photos. |
| V2-061 | Tenant data export registers export archives and mints gated download URLs. |

### External Source References

The following external behavior is asserted from current official documentation, accessed 2026-06-13:

| Source | URL | Used For |
|---|---|---|
| Amazon S3 presigned upload URL | https://docs.aws.amazon.com/AmazonS3/latest/userguide/PresignedUrlUploadObject.html | Time-limited object upload without giving clients AWS credentials. |
| Amazon S3 POST policy | https://docs.aws.amazon.com/AmazonS3/latest/API/sigv4-HTTPPOSTConstructPolicy.html | `content-length-range`, `Content-Type`, and `key` policy constraints for browser/mobile uploads. |
| Amazon S3 Object Ownership | https://docs.aws.amazon.com/AmazonS3/latest/userguide/about-object-ownership.html | Bucket-owner-enforced ownership and ACL disabled behavior. |
| Amazon S3 Block Public Access | https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html | Private-bucket public-access prevention. |
| Amazon CloudFront OAC for S3 origins | https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/private-content-restricting-access-to-s3.html | Restricting S3 origin access through CloudFront Origin Access Control. |
| Amazon CloudFront signed URLs | https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/private-content-signed-urls.html | Expiring private download URLs and optional policy controls. |
| Amazon S3 server-side encryption | https://docs.aws.amazon.com/AmazonS3/latest/userguide/serv-side-encryption.html | SSE-S3 default encryption and KMS choice for sensitive buckets. |
| Amazon S3 Object Lock | https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html | Legal hold and retention prevention of overwrite/delete. |
| ClamAV scanning | https://docs.clamav.net/manual/Usage/Scanning.html | `clamdscan` client behavior and requirement for running `clamd`. |

## OSS/vendor research and build-vs-fork decision

| Field | Required content |
|---|---|
| Problem area | Signed upload request/finalize flow, object storage adapter, MIME sniffing, malware scanning, image processing/EXIF stripping, PDF/OOXML sanitizer lane, upload events, and generated client contracts. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports: AWS SDK Go v2, MinIO Go SDK, MinIO server, ClamAV, go-clamd, mimetype, govips/libvips, imgproxy, qpdf, and Uppy. |
| Candidates | Use AWS SDK Go v2 if AWS S3/CloudFront remains MVP provider; keep MinIO Go SDK as S3-compatible adapter option; use ClamAV as external scanner service; evaluate/adapt go-clamd only behind a replaceable scanner client; use mimetype for magic-number sniffing; use govips/libvips for image variants/EXIF stripping; use qpdf in sanitizer lane; Uppy is UI-only and never backend authority. |
| Fork/adapt/build decision | Build Zapna upload service, state machine, permission predicates, reference matrix, audit/events, retention handoff, and generated API contract internally. Use OSS/vendor tools behind `ObjectStore`, `MalwareScanner`, `MimeSniffer`, `ImageProcessor`, and `DocumentSanitizer` interfaces. |
| Reason for rejecting candidates | Object storage, scanner, image, sanitizer, or UI libraries cannot own tenant isolation, upload state, scan-clean proof, reference activation, retention, support access, audit, or downstream business decisions. |
| License/legal/security approval | Required before adoption: license/legal review, scanner daemon isolation review, provenance/SBOM/vulnerability scan, S3/KMS/Object Lock/IAM approval, sanitizer fixture corpus approval, and security/privacy signoff. |
| Abstraction boundary/wrapper requirement | Downstream services, generated TypeScript clients, events, support projections, catalog handoff payloads, and UI state carry `upload_id` plus safe status/kind/variant metadata only. Only the upload service storage adapter and sealed reconciliation jobs may read object buckets/keys. Raw object keys, signed URLs, provider URLs, fetch-ticket secrets, filenames, scanner raw output, and provider payloads are forbidden outside those sealed boundaries. |
| Rollback/replace plan | All upload flags remain disabled by default in production. Rollback disables new requests/materialization/download grants while keeping metadata reads, delete, quarantine, retention, and reconciliation paths available for recovery. |
| Test fixture/adaptation plan | Presigned POST policy tests, MIME sniff over declared type, ClamAV clean/malware/stale definitions, EXIF stripping, PDF/OOXML sanitizer fixtures, no object-key/signed-URL persistence, generated client compile, V2-051 event schema registration, and V2-052 retention binding tests. |
| Owner approval evidence | Platform API, Security, SRE, V2-026 for step-up actions, V2-048 for flags, V2-050 for generated clients, V2-051 for event schemas, V2-052 for retention/legal hold, and each downstream kind owner. |

## User Journeys

1. Catalog operator uploads a product image. The API validates kind, MIME, size, and permissions; returns a signed upload policy; the client uploads to object storage; finalize queues scan and image processing; the ready object exposes immutable public catalog variants only.
2. Store owner uploads a business registration certificate. The object remains private, is scanned, receives no public derivative, and can be read only by the owner, authorized tenant operators, the onboarding workflow, or purpose-bound support/admin actions.
3. Customer uploads return proof. EXIF is stripped, malware scanning completes, and the returns service attaches the clean `upload_id`. The returns service decides whether retention must extend for dispute evidence.
4. Rider uploads proof after OTP fallback. The delivery workflow attaches `delivery_proof`; customer, assigned rider, tenant operator, and support access are all object-predicate checked.
5. Invoice worker registers a server-generated PDF. The file is checksummed, stored under tenant invoice prefix, marked server-generated, and exposed through a short-lived signed URL only after invoice authorization succeeds.
6. Customer attaches files to a support ticket. Support service references upload ids only after scan is clean. Freshdesk receives scrubbed metadata and opaque identifiers, not raw signed object URLs.
7. Support agent needs a sensitive document during an active case. Agent supplies case id and reason, passes step-up, receives a signed URL with a short TTL, and both successful and denied attempts are audited.
8. Retention worker reaches expiry. It checks live references, legal holds, retention class floors, and quarantine state before deleting objects or redacting metadata.

## Functional Requirements

- UPL-FR-001: The service must expose signed upload creation, upload finalization, metadata read, private download URL minting, logical delete, reference binding, legal hold, and admin case-access APIs.
- UPL-FR-002: Every mutating HTTP endpoint, including internal routes, must require an opaque `Idempotency-Key` header and use the V2-004 shared `idempotency_record` keyed by `(tenant_id, scope, key)`, persisting server canonical `request_hash`, response hash/status, actor, tenant, upload resource refs, and V2-004 retention metadata there rather than in an upload-owned idempotency table. Worker commands that need dedupe also use V2-004 worker scopes; their business coordination keys do not authorize HTTP replay, hash, or stored response decisions.
- UPL-FR-003: Every upload row, object-store key, derivative, job payload, event, audit row, and retention record must include `tenant_id`.
- UPL-FR-003A: `client_uploaded` and `finalize_pending` are not persisted upload states. Client upload progress is a client-visible phase derived from S3 progress plus `upload_object.status = 'requested'`; server state moves from `requested` to `scan_queued` only when finalize validates object-store metadata.
- UPL-FR-003B: Tenant-scoped workers must carry `tenant_id` in the job payload and must set tenant context before DB access. Provider-wide jobs must be explicitly marked non-tenant-scoped and may not read tenant rows until they enqueue tenant-scoped child jobs.
- UPL-FR-004: API handlers and workers must enforce both application authorization and database RLS. Platform staff must not bypass tenant isolation for content reads.
- UPL-FR-005: The service must reject unknown upload kinds, disallowed content types, oversized files, unsafe filenames, invalid checksums, and missing subject predicates before issuing a signed upload policy.
- UPL-FR-006: User-supplied uploads must be unavailable to all consumers until `status = 'ready'` and `malware_scan_status = 'clean'`.
- UPL-FR-007: Malware or policy-failed files must transition to `quarantined` or `failed` and must never receive a serving URL, derivative URL, export inclusion, or business reference activation.
- UPL-FR-008: All user-supplied images must be normalized and stripped of EXIF/device/location metadata before any served or referenced variant is produced.
- UPL-FR-009: Server-generated files must register through the internal artifact API and must include producer provenance, checksum, content type, size, retention class, and source record id.
- UPL-FR-010: The database must store object keys and metadata, never long-lived bearer URLs. Signed download URLs are minted per request after authorization and audit.
- UPL-FR-011: Public catalog images may be served without viewer-specific signing only after scan, processing, explicit public visibility classification, and CDN path policy validation.
- UPL-FR-012: Sensitive kinds require purpose-bound access, short download TTL, step-up where specified, immutable audit, and no URL delivery by email/SMS.
- UPL-FR-013: Logical delete must fail with `upload_in_use` while live references exist unless the caller is the owning domain worker performing a retention-approved tombstone.
- UPL-FR-014: Retention sweeps must obey V2-052 retention floor, legal hold, active disputes, invoice/tax retention, support ticket retention, and quarantine evidence handling.
- UPL-FR-015: The service must reconcile database metadata against object-store inventory and object-store keys against database rows at least daily.
- UPL-FR-016: Downstream domain services must receive upload lifecycle events only through the transactional outbox after the source transaction commits.
- UPL-FR-017: Each reference attach/release must validate against the canonical reference matrix in this spec, including `kind`, `subject_type`, `ref_type`, `ref_service`, actor role, and `actor_predicate` JSON schema.
- UPL-FR-018: Each server-generated artifact must be registered by a currently active producer in `upload_trusted_producer`; revoked producers fail closed and cannot mark objects `trusted_server_generated`.
- UPL-FR-019: Each request, finalize, reference, scan, process, download, retention, and reconcile path must emit the lifecycle event, metrics, audit record, and trace span specified in this contract.
- UPL-FR-020: Upload request, scan, transform, storage, and CDN usage must enforce tenant quotas, per-kind byte budgets, queue backpressure, and cost anomaly kill-switch thresholds before production enablement.
- UPL-FR-021: V2-029 must consume `catalog.image_enrichment.emergency_pause` as a fail-closed catalog-image-enrichment gate. When the gate is active, unreadable, stale, or missing for the tenant/outlet/source scope, V2-029 must block new `/internal/uploads/materialize-external-image` work, public variant creation for `source = 'external_provider_fetch'`, and catalog image enrichment reference attach/release. Metadata reads, logical delete, quarantine isolation, retention evaluation, and object reconciliation remain available where their own upload and V2-052 gates permit safe recovery.
- UPL-FR-022: V2-029 must accept V2-066 AI output only through
  `/internal/uploads/materialize-generated-image`. It stores the bytes as
  `source = 'ai_generated_derivative'`, binds parent source upload and
  generation-attempt lineage, runs normal content sniff/scan/EXIF-strip/image
  processing, and exposes no reference or public variant before `ready` and
  scan clean. AI output is never `trusted_server_generated` and never skips
  scan.

## Non-Functional Requirements

- API p95 latency excluding object-store and scanner calls: metadata reads <= 150 ms, request signed upload <= 300 ms, finalize <= 300 ms, download URL mint <= 250 ms.
- User-upload scan queue p95 time from finalize to terminal clean/failed state <= 60 seconds for files <= 20 MB during pilot load.
- Product image processing p95 time from finalize to ready <= 90 seconds for files <= 10 MB.
- Object-store, scanner, and CDN failures must fail closed for private content and must not produce bearer URLs or public derivatives.
- Upload metadata and audit writes must be strongly consistent within the Postgres transaction.
- Object keys must be unguessable and must not include original filenames, phone numbers, emails, customer names, addresses, order numbers, invoice numbers, or other PII.
- Metrics must avoid high-cardinality labels such as raw tenant id, upload id, object key, user id, filename, or order id.
- Logs and traces must carry correlation identifiers and safe hashes, not raw PII, raw object keys for sensitive kinds, full URLs, signatures, or query strings.
- The service must be operable with a scanner outage runbook, object-store outage runbook, CDN key rotation runbook, quarantine review runbook, and retention repair runbook.

## Domain Invariants

- Server metadata is authoritative. Client filename, MIME type, size, checksum, and upload completion are evidence that must be revalidated.
- A file is usable by downstream domains only when the upload state is `ready`, the scan state is `clean` or `trusted_server_generated`, and at least one active reference predicate authorizes the consuming domain.
- `external_provider_fetch` bytes are untrusted external-provider bytes. They become usable only when `status = 'ready'` and `malware_scan_status = 'clean'`; `trusted_server_generated` is never valid for this source.
- `ai_generated_derivative` bytes are untrusted model-provider bytes. They
  become usable only when `status = 'ready'` and
  `malware_scan_status = 'clean'`; parent-source and V2-066 attempt lineage are
  mandatory and `trusted_server_generated` is never valid.
- The object-store bucket owner owns all objects. Client uploads never set ACLs and never control object visibility.
- Private objects are not public S3 objects. Private downloads are mediated by API authorization and then by short-lived CloudFront signed URLs.
- Quarantined objects are not downloadable by support or tenant actors. Only security/compliance quarantine reviewers can access quarantined content, and content access requires step-up, case id, and sealed audit.
- Uploads cannot move between tenants. Reassignment is implemented as copy-and-register under the target tenant by an approved migration job with explicit audit, not by updating `tenant_id`.
- Original upload objects that contain unstripped EXIF are not served. Only processed variants can be served.
- Deleting an upload must delete or tombstone all variants, grants, pending jobs, and references consistently, subject to retention and legal hold.
- Invoice PDFs and export archives are immutable after registration. Corrections are represented by a new version row or domain record, not in-place mutation, except where V2-040 explicitly re-renders provisional invoices before final IRP submission.

## Source of Truth, Read/Write Paths, and Audit

| Area | Source of Truth | Write Path | Read Path | Audit/Event Requirement |
|---|---|---|---|---|
| Upload metadata and state | `upload_object` in Postgres. | Public/internal APIs and tenant-scoped workers only. | `GET /uploads/{upload_id}` and admin metadata APIs after RLS and object-predicate checks. | Every state change writes `upload_event` and outbox event in the same transaction. |
| Object bytes | Private S3 buckets/prefixes. | Signed upload policy for client originals; external provider fetch route writes untrusted fetched originals; trusted producer writes for server artifacts; workers write variants/quarantine copies. | Never direct S3. API authorizes then mints CloudFront signed URL or public catalog variant URL when allowed. | Object write/delete/reconcile emits lifecycle event and safe log. |
| Upload references | `upload_reference`. | `POST /v1/internal/uploads/{upload_id}/references` attaches and `DELETE /v1/internal/uploads/{upload_id}/references/{reference_id}` releases after matrix validation. | Domain services read their own references by tenant and subject; support/admin sees safe counts only. | Attach/release emits reference lifecycle events. |
| Download grants | `upload_access_grant`. | Download URL APIs after authorization, case/step-up checks, and TTL calculation. | Grant metadata is support/security visible; URL value is response-only and never persisted. | Success and denial both write grant/audit event. |
| Quarantine cases | `upload_quarantine_case` plus quarantined object prefix. | Scan/security workers and quarantine review API. | Security/compliance sealed role only; tenant/support actors cannot read content. | Quarantine creation/review writes sealed audit and lifecycle event. |
| Retention/legal hold | V2-052 canonical records plus `upload_retention_marker` mirror. | Retention sweep/delete/legal-hold APIs after V2-052 decision. | Metadata read can show safe retention state; content remains hidden if logically deleted. | Retention marker and V2-052 handoff event are required before destructive action. |
| Quotas/cost | `upload_quota_ledger` and bounded metrics. | Request/finalize/download workers increment counters before issuing new work. | SRE dashboard and tenant-safe support summary. | Quota denials and anomalies emit metrics, logs, and `upload.transition_denied.v1` when state-changing work is refused. |

Support visibility is metadata-first: support agents can see safe upload metadata only through case-scoped tools and can mint sensitive URLs only with case id, reason, capability, and fresh step-up. Platform admins cannot browse tenant content. Rollback disables new writes through flags while keeping metadata reads, delete, quarantine, retention, and reconcile paths available for recovery.

## Data Model

### Enums

```sql
CREATE TYPE upload_status AS ENUM (
  'requested',
  'scan_queued',
  'scanning',
  'processing',
  'ready',
  'failed',
  'quarantined',
  'delete_pending',
  'deleted',
  'retention_locked'
);

CREATE TYPE upload_source AS ENUM (
  'client_upload',
  'external_provider_fetch',
  'ai_generated_derivative',
  'server_generated',
  'migration_import'
);

CREATE TYPE malware_scan_status AS ENUM (
  'not_started',
  'queued',
  'scanning',
  'clean',
  'malware_found',
  'scanner_error',
  'policy_failed',
  'trusted_server_generated'
);

CREATE TYPE upload_visibility AS ENUM (
  'public_catalog',
  'tenant_private',
  'customer_private',
  'support_private',
  'financial_private',
  'export_private',
  'security_quarantine'
);
```

### Tables

| Table | Purpose | Required Fields and Constraints |
|---|---|---|
| `upload_object` | Authoritative upload metadata. | `id uuid pk`, `tenant_id uuid not null`, `kind text not null references upload_kind_policy(kind)`, `source upload_source not null`, `status upload_status not null`, `visibility upload_visibility not null`, `owner_actor_type text not null`, `owner_actor_id uuid`, `subject_type text not null`, `subject_id uuid`, `owning_service text not null`, `retention_class_key text not null`, `pii_class text not null`, `original_filename_display text`, `original_filename_hash text not null`, `declared_content_type text not null`, `detected_content_type text`, `size_bytes bigint check (size_bytes is null or size_bytes >= 0)`, `sha256_hex text check (sha256_hex is null or sha256_hex ~ '^[0-9a-f]{64}$')`, `object_bucket text not null`, `object_key text not null unique`, `processed_bucket text`, `processed_key text`, `quarantine_bucket text`, `quarantine_key text`, `malware_scan_status malware_scan_status not null`, `scanner_signature_version text`, `processing_error_code text`, `metadata jsonb not null default '{}'`, `version int not null default 1`, timestamps; unique `(tenant_id, id)`, check `object_key like 'tenants/' || tenant_id || '/uploads/%' or source not in ('client_upload','external_provider_fetch')`, check `metadata::text !~* '(presigned|signed.?url|x-amz-signature|cloudfront-signature|source.?url|provider.?url|object.?key)'`. |
| `upload_variant` | Processed variants such as thumbnail, medium, invoice QR image, or scrubbed copy. | `id uuid pk`, `tenant_id uuid not null`, `upload_id uuid not null`, `variant_name text not null`, `content_type text not null`, `size_bytes bigint not null check (size_bytes >= 0)`, `sha256_hex text not null check (sha256_hex ~ '^[0-9a-f]{64}$')`, `bucket text not null`, `object_key text not null unique`, `width_px int`, `height_px int`, `visibility upload_visibility not null`, `created_at`; FK `(tenant_id, upload_id)` references `upload_object(tenant_id, id)`, unique `(tenant_id, upload_id, variant_name)`, check `object_key not like '%?%'`. |
| `upload_kind_policy` | Seeded allowlist and operational policy. | `kind text primary key`, `enabled boolean not null`, `allowed_content_types text[] not null`, `max_size_bytes bigint not null`, `source_allowed text[] not null`, `visibility upload_visibility not null`, `retention_class_key text not null`, `requires_scan boolean not null`, `strip_exif boolean not null`, `generate_variants jsonb not null default '[]'`, `download_ttl_seconds int not null`, `requires_step_up_for_download boolean not null`, `requires_case_for_support boolean not null`, `public_cdn_allowed boolean not null`, `daily_tenant_bytes_limit bigint not null`, `stored_tenant_bytes_limit bigint not null`, `queue_priority text not null`, `backpressure_class text not null`, `owning_specs text[] not null`. |
| `upload_reference` | Domain binding to prevent unauthorized reuse and premature delete. | `id uuid pk`, `tenant_id uuid not null`, `upload_id uuid not null`, `subject_type text not null`, `subject_id uuid not null`, `ref_type text not null`, `ref_id uuid not null`, `ref_service text not null`, `operation text not null check (operation in ('attach','release'))`, `actor_predicate jsonb not null`, `status text not null check (status in ('active','released','tombstoned'))`, timestamps; FK `(tenant_id, upload_id)` references `upload_object(tenant_id, id)`, unique `(tenant_id, upload_id, ref_type, ref_id) where status = 'active'`. |
| `upload_access_grant` | Audited short-lived signed download mint record, not the URL itself. | `id uuid pk`, `tenant_id uuid not null`, `upload_id uuid not null`, `actor_type text not null`, `actor_id uuid`, `purpose text not null`, `case_id text`, `step_up_id uuid`, `expires_at timestamptz not null`, `result text not null`, `denial_code text`, `ip_hash text`, `user_agent_hash text`, `created_at`; FK `(tenant_id, upload_id)` references `upload_object(tenant_id, id)`, no URL column, check `expires_at <= created_at + interval '15 minutes'`. |
| `upload_event` | Append-only lifecycle and security events. | `event_id uuid pk`, `tenant_id uuid not null`, `upload_id uuid`, `event_name text not null`, `event_version int not null default 1`, `schema_id text not null`, `producer_service text not null`, `actor_type text`, `actor_id uuid`, `safe_payload jsonb not null`, `occurred_at timestamptz not null`; unique `(tenant_id, event_id)`, check `safe_payload::text !~* '(filename|signed.?url|x-amz-signature|phone|email|address|gps)'`. |
| `idempotency_record` | Shared V2-004 idempotency authority consumed by upload mutations. | V2-004 owns DDL, RLS, replay/hash/state semantics, retention TTL, cleanup behavior, and primary key `(tenant_id, scope, key)`. Upload scopes store upload-specific `resource_type`, `resource_id`, actor refs, server canonical `request_hash`, response status/body or response hash, state, request ID, and retention metadata in this shared table; no upload-owned idempotency table is created. |
| `upload_quarantine_case` | Malware/policy quarantine workflow. | `id uuid pk`, `tenant_id`, `upload_id`, `reason_code`, `scanner_signature_version`, `threat_name_hash`, `review_status`, `reviewer_id`, `case_id`, `resolution`, timestamps. |
| `upload_retention_marker` | Upload-specific retention decisions consumed by V2-052. | `id uuid pk`, `tenant_id`, `upload_id`, `retention_class_key`, `legal_hold_id`, `delete_after`, `decision`, `decision_source`, `created_at`. |
| `upload_trusted_producer` | Canonical allowlist for server-generated skip-scan producers. | `producer_service text pk`, `owning_spec text not null`, `allowed_kinds text[] not null`, `token_subject text not null`, `active boolean not null`, `rotates_before timestamptz not null`, `revoked_at timestamptz`, `revocation_reason text`, `created_at`, `updated_at`; changing `active` emits `upload.trusted_producer_changed.v1`. |
| `upload_quota_ledger` | Tenant and kind byte/request accounting. | `tenant_id uuid not null`, `kind text not null`, `window_start timestamptz not null`, `window_granularity text not null check (window_granularity in ('minute','day','month'))`, `requested_count bigint not null default 0`, `uploaded_bytes bigint not null default 0`, `stored_bytes bigint not null default 0`, `scan_seconds numeric not null default 0`, primary key `(tenant_id, kind, window_start, window_granularity)`. |

### RLS and Indexes

- Every tenant-scoped upload table must enable RLS with `tenant_id = current_setting('app.tenant_id')::uuid`.
- Application code must call `withTenant(tenant_id, fn)` for every handler and worker operation that touches tenant-scoped upload rows.
- Security/compliance quarantine reads use a sealed service role that returns only rows authorized by case id and reviewer capability; it does not provide broad list access.
- All tenant-scoped foreign keys use `(tenant_id, id)` pairs. Cross-tenant reference, variant, grant, retention, or event rows must be impossible at the database layer.
- `upload_event`, `upload_access_grant`, and quarantine audit rows are append-only. Updates are limited to adding review resolution fields through sealed procedures that write a companion event.
- The sealed service role may execute only `upload_admin_metadata_read(upload_id, case_id)`, `upload_admin_download_grant(upload_id, case_id, reason, step_up_id)`, and `upload_quarantine_review(...)`; direct table `select *` and unrestricted object-key reads are denied.
- The migration must include check constraints or triggers preventing full signed URLs, presigned policy blobs, query strings, raw filenames, and object-store signatures from being written to metadata, events, logs persisted in DB, or support-visible audit fields.
- Required indexes:
  - `upload_object (tenant_id, kind, status, created_at desc)`
  - `upload_object (tenant_id, subject_type, subject_id, kind)`
  - `upload_object (status, updated_at) where status in ('scan_queued','scanning','processing','delete_pending','retention_locked')`
  - `upload_object (tenant_id, source, subject_type, subject_id, (metadata->>'external_materialization_idempotency_scope'), (metadata->>'source_record_id'), (metadata->>'source_payload_hash')) where source = 'external_provider_fetch'` or an equivalent sealed lookup/index that lets exact replay and crash recovery reattach to the existing materialized upload without refetching provider bytes.
  - `upload_object (tenant_id, source, (metadata->>'generation_attempt_id'), (metadata->>'output_hash')) where source = 'ai_generated_derivative'` or an equivalent sealed lookup/index for exact generated-output replay and crash recovery.
  - `upload_reference (tenant_id, ref_type, ref_id) where status = 'active'`
  - `upload_access_grant (tenant_id, upload_id, created_at desc)`
  - `upload_retention_marker (tenant_id, delete_after) where decision in ('delete_due','retention_locked')`

## Upload Kind Policy

All values are seeded by migration and exposed read-only through admin config inspection. Changing a kind policy in production requires migration review, security approval, and contract tests.

| Kind | Source | Content Types | Max Size | Visibility | Transform | Retention Class | Download Rule | Consumers |
|---|---|---|---:|---|---|---|---|---|
| `product_image` | `client_upload`; `external_provider_fetch` and `ai_generated_derivative` for V2-066 only | `image/jpeg`, `image/png`, `image/webp` | 10 MB | `public_catalog` | EXIF strip; WebP thumb 150px and medium 600px | `catalog_image_public_media` | public CDN after ready | V2-025, V2-066 |
| `custom_item_image` | client | `image/jpeg`, `image/png`, `image/webp` | 5 MB | `public_catalog` | EXIF strip; WebP thumb 150px and medium 600px | `catalog_image_public_media` | public CDN after ready | V2-025 |
| `business_registration_cert` | client | `application/pdf`, `image/jpeg`, `image/png` | 20 MB | `tenant_private` | Images EXIF stripped; no public derivative | `kyc_documents` | signed 15 min; case required for support | V2-017, V2-022 |
| `gst_cert` | client | `application/pdf`, `image/jpeg`, `image/png` | 20 MB | `tenant_private` | Images EXIF stripped; no public derivative | `kyc_documents` | signed 15 min; case required for support | V2-017, V2-022 |
| `onboarding_worksheet_filled` | client | `application/pdf`, `image/jpeg`, `image/png`, `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet` | 20 MB | `tenant_private` | Images EXIF stripped; no public derivative | `tenant_onboarding_document` | signed 15 min; owner/operator only | V2-017 |
| `catalog_import_sheet` | client | `text/csv`, `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet` | 15 MB | `tenant_private` | no image transform | `tenant_onboarding_document` | signed 15 min; operator only | V2-025 |
| `magic_list_image` | client | `image/jpeg`, `image/png`, `image/webp` | 10 MB | `customer_private` | EXIF strip; preview thumb only private | `customer_behavioral` | signed 10 min; customer only | V2-022 |
| `magic_list_sheet` | client | `text/csv`, `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet` | 15 MB | `customer_private` | no image transform | `customer_behavioral` | signed 10 min; customer only | V2-022 |
| `delivery_proof` | client | `image/jpeg`, `image/png`, `image/webp` | 5 MB | `customer_private` | EXIF strip; private thumb | `delivery_proof` | signed 10 min; object predicate required | V2-015, V2-038 |
| `return_proof` | client | `image/jpeg`, `image/png`, `image/webp` | 5 MB | `customer_private` | EXIF strip; private thumb | `delivery_proof` by default; extended by V2-038 for disputes | signed 10 min; object predicate required | V2-038 |
| `inventory_evidence_photo` | client | `image/jpeg`, `image/png`, `image/webp` | 5 MB | `tenant_private` | EXIF strip; private thumb | `audit_log` when attached to escalated variance; otherwise `delivery_proof` policy floor | signed 15 min; operator/finance predicate | V2-057 |
| `support_attachment` | client | `image/jpeg`, `image/png`, `image/webp`, `application/pdf`, `text/plain` | 10 MB | `support_private` | Images EXIF stripped; no public derivative | `support_ticket` | signed 10 min; ticket predicate | V2-042 |
| `gst_notification_pdf` | client | `application/pdf` | 15 MB | `financial_private` | no image transform | `financial_invoice` | signed 15 min; operator finance predicate | V2-056 |
| `invoice_pdf` | server | `application/pdf` | 10 MB | `financial_private` | trusted server-generated; checksum required | `financial_invoice` | signed 15 min; invoice predicate | V2-040 |
| `invoice_bulk_export_zip` | server | `application/zip` | 2 GB | `financial_private` | trusted server-generated; checksum required | `financial_invoice` | signed 15 min; step-up for tenant export | V2-040 |
| `dpdp_export_archive` | server | `application/zip`, `application/octet-stream` | 5 GB | `export_private` | trusted server-generated; encrypted archive required | `dpdp_consent_log` plus export row policy | no raw URL delivery; gated download endpoint | V2-053 |
| `tenant_export_archive` | server | `application/zip`, `application/octet-stream` | 20 GB | `export_private` | trusted server-generated; encrypted archive required | `audit_log` plus export row policy | step-up and two-person per V2-061 | V2-061 |

MVP first slice enables only `catalog_import_sheet`, `product_image`, and `custom_item_image`, with all upload feature flags disabled by default until staging gates pass. Other kind policies may remain as future contract rows, but they must stay disabled for production until the owning spec, sanitizer/security tests, V2-052 retention binding, V2-051 event registration, generated client contract, and rollout gate are accepted. Export archive kinds remain disabled until V2-053 or V2-061 enable their owning flows.

Public catalog product/listing image originals and immutable variants for `product_image` and `custom_item_image` use the V2-052 `catalog_image_public_media` retention class. No legacy public-media alias is accepted as a V2-029 retention class key.

Seeded `source_allowed` values are part of the kind policy, not caller input.
`product_image` allows `client_upload`, `external_provider_fetch`, and
`ai_generated_derivative`. `external_provider_fetch` is allowed only for V2-066
after source-registry, source-record, evidence, and fetch-ticket validation.
`ai_generated_derivative` is allowed only for V2-066 after generation lineage
and one-use result-ticket validation. Both are untrusted provider bytes and
follow normal scan, content sniff, image processing, EXIF strip, immutable
public variant, and public CDN rules. Neither is `server_generated`, eligible
for `trusted_server_generated`, or allowed to skip scan. All other
client-upload image/document kinds allow only `client_upload`; server artifact
kinds allow only `server_generated`; migration backfill uses
`migration_import` under the legacy inventory gate.

### Abuse, Cost, and Backpressure Guardrails

These defaults are enforced before a signed policy is issued and are stored in `upload_kind_policy` plus `upload_quota_ledger`. Production may lower limits by migration or flag but must not raise them without Security and SRE approval.

| Guardrail | Default |
|---|---:|
| Actor request rate | 30 upload requests/minute per actor. |
| Tenant request rate | 300 upload requests/minute per tenant. |
| Tenant daily client-upload byte budget | 10 GiB/day across enabled client kinds. |
| Tenant monthly stored client-upload budget | 250 GiB/month, excluding legal-hold objects. |
| Tenant daily sensitive-document byte budget | 2 GiB/day for `business_registration_cert`, `gst_cert`, `onboarding_worksheet_filled`, `support_attachment`, and `gst_notification_pdf`. |
| Tenant concurrent scan jobs | 25 total, 5 for sensitive-document kinds. |
| Tenant concurrent image transforms | 20 total. |
| CDN private-download grants | 600/hour per tenant, 30/hour per actor for sensitive kinds. |
| Server artifact daily byte budget | `invoice_pdf` 5 GiB/day; export archive kinds remain disabled until their owning specs set separate budgets. |

Backpressure is fail-closed for new work and non-destructive for existing metadata:

- If global scan queue age p95 exceeds 10 minutes for 10 minutes, reject new client upload requests with `upload_backpressure` except support/admin evidence needed for active incident cases.
- If per-tenant scan queue depth exceeds 1,000 or sensitive-document depth exceeds 100, reject new requests for that tenant with `tenant_upload_backpressure`.
- If transform queue age p95 exceeds 15 minutes for 10 minutes, reject image upload kinds with `upload_transform_backpressure`; non-image document uploads may continue if scan queue is healthy.
- If object storage 5xx/timeout rate exceeds 2% for 5 minutes, stop issuing signed upload policies and return `object_store_unavailable`.
- If a tenant exceeds 150% of its 7-day daily byte baseline and at least 5 GiB in one day, emit `UploadCostAnomaly`, page SRE during pilot, and require the tenant flag `uploads.tenant.{tenant_id}.allow_over_budget` before further upload requests.

### Trusted Server-Generated Producers

Only rows in `upload_trusted_producer` with `active = true` may create `trusted_server_generated` artifacts. Initial allowlist:

| Producer Service | Allowed Kinds | Owning Spec | Revocation Behavior |
|---|---|---|---|
| `invoicing.pdf-worker` | `invoice_pdf` | V2-040 | New registrations fail `trusted_producer_revoked`; existing artifacts remain immutable and downloadable only through normal authorization. |
| `dpdp.export-worker` | `dpdp_export_archive` | V2-053 | Disabled until V2-053 production gate; if revoked, no new export archive registration and pending downloads fail closed. |
| `tenant-export.worker` | `tenant_export_archive` | V2-061 | Disabled until V2-061 production gate; if revoked, no new archive registration and pending downloads fail closed. |

Producer service tokens rotate at least every 90 days. Revocation is immediate, writes `upload.trusted_producer_changed.v1`, and prevents skip-scan registration on the next request even if the caller still holds an old token.

`external_provider_fetch` is explicitly excluded from trusted producer behavior. External catalog-image materialization callers, provider adapters, and fetch-ticket issuers cannot register in `upload_trusted_producer`, cannot set `malware_scan_status = 'trusted_server_generated'`, and cannot bypass malware scan, content sniffing, EXIF stripping, or variant generation.

### File Validation and Sanitization Policy

All validation uses detected content, not filename or declared MIME alone. Terminal states are deterministic:

| File Class | Accepted Inputs | Required Validation | Sanitization | Rejection or Quarantine Rule |
|---|---|---|---|---|
| Images | JPEG, PNG, WebP matching allowed kind. | Magic-byte sniff, decoder open, dimension bounds, size, checksum when provided. | Strip EXIF/GPS/device/timestamp metadata; write served variants only from scrubbed bytes. | Decode failure, MIME mismatch, oversized dimensions, or EXIF strip failure sets upload `failed` with `policy_failed`; scanner malware sets `quarantined`. |
| PDF | PDF 1.4+ without encryption, JavaScript, launch/open actions, embedded files, XFA, or external references. | Parser must enumerate object graph, actions, attachments, encryption, page count, declared/detected MIME, and scanner result. | Metadata scrub and deterministic rewrite to a sanitized PDF copy before ready for user-supplied PDFs. | Active content, embedded attachments, encryption, parser errors, or sanitizer unavailable sets upload `failed` with `policy_failed`; scanner malware sets `quarantined`. |
| CSV/Text | UTF-8 text/csv or text/plain within kind limit. | UTF-8 decode, row/cell size guard, delimiter sanity, no NUL bytes. | Normalize line endings; prefix formula-leading cells (`=`, `+`, `-`, `@`) in downstream preview/export copies. | Binary payload, invalid encoding, NUL bytes, or row/cell guard failure sets upload `failed` with `policy_failed`. |
| XLSX/OOXML | `.xlsx` ZIP container with workbook parts only. | ZIP bomb guard, uncompressed/compressed ratio <= 20:1, no path traversal, no external links, no `vbaProject.bin`, no OLE objects, no embedded executables. | Strip workbook metadata in sanitized copy before downstream consumption. | Macros, OLE, external links, executable payloads, encrypted workbook, ZIP bomb, or traversal sets upload `failed` with `policy_failed`; scanner malware sets `quarantined`. |
| ZIP/server archive | Server-generated `invoice_bulk_export_zip`, `dpdp_export_archive`, or `tenant_export_archive` only. | Producer allowlist, exact kind prefix, checksum, size, encryption flag where required, manifest of contained file names and checksums. | No content rewrite by upload service; owning producer creates encrypted/safe archive. | Client archives are rejected at request with `content_type_not_allowed`; untrusted producer or manifest mismatch rejects registration. |

BLOCKED DECISION reference: the Security owner must select and pin the PDF/OOXML sanitizer implementation and fixture corpus before enabling PDF, XLSX, or support document upload kinds in production. Until then those kinds may run in staging only with the fail-closed policy above.

## API Contract

All endpoints are under `/v1`. All mutating requests, including internal routes, require an opaque `Idempotency-Key` header. V2-004 shared `idempotency_record` stores and replays completed HTTP responses using server canonical `request_hash`. Internal producer event fields are non-authoritative business/audit metadata only and cannot supply replay, hash, or stored response authority. Successful response bodies include `request_id`. Error responses use the canonical V2 top-level envelope `{ "code", "message_key", "correlation_id", "details" }`; `correlation_id` is the accepted or generated request correlation value also returned as `X-Request-ID`. User-visible strings are localized outside API handlers.

OpenAPI 3.1 must define these schemas and examples before client generation:

- Common headers: `Authorization`, `Idempotency-Key` for mutations, `X-Request-ID` optional caller correlation, `X-Zapna-Tenant-ID` only for operator/owner/admin membership selection permitted by V2-004, and response headers `X-Request-ID` and `Idempotency-Replayed`. `X-Request-ID` is accepted or generated only for correlation and is excluded from request hashes, idempotency scope/key authority, replay decisions, and business dedupe. Tenant-scoped customer, internal, and object routes derive tenant context from authenticated membership, trusted producer context, or persisted object lookup; legacy tenant header aliases are not accepted.
- Idempotency replay semantics: same key and matching V2-004 canonical `request_hash` returns the original status code/body and `Idempotency-Replayed: true`; key reuse with a non-matching canonical hash returns V2-004 `409 idempotency.key_reuse`. Idempotency record retention and cleanup follow V2-004 shared TTL semantics, with no upload-specific stale-key error code.
- Error schema: `ErrorEnvelope { code, message_key, correlation_id, details }`; `details` must contain only safe enum/code values, not filenames, object keys, signed URLs, scanner raw output, threat names, or provider payloads.
- Success schemas: `UploadRequestCreated`, `UploadFinalizeAccepted`, `UploadMetadata`, `UploadDownloadGrant`, `UploadDeleteResult`, `UploadArtifactRegistered`, `UploadExternalImageMaterializeAccepted`, `UploadReferenceMutationResponse`, `AdminUploadMetadata`, `AdminDownloadGrant`, `LegalHoldResult`, `QuarantineCasePage`, `QuarantineReviewResult`, and `ReconcileJobStarted`.

| Endpoint | Request Schema | Success Response | Idempotency Scope | Complete Error Codes |
|---|---|---|---|---|
| `POST /uploads/request` | `UploadRequestCreate` | `201 UploadRequestCreated` | `uploads.request:{tenant_id}:{actor_id}` | `invalid_upload_kind`, `upload_kind_disabled`, `content_type_not_allowed`, `file_too_large`, `subject_not_found`, `upload_not_allowed`, `idempotency.key_reuse`, `rate_limited`, `tenant_quota_exceeded`, `tenant_upload_backpressure`, `upload_backpressure`, `object_store_unavailable`. |
| `POST /uploads/{upload_id}/finalize` | `UploadFinalizeRequest` | `202 UploadFinalizeAccepted` | `uploads.finalize:{tenant_id}:{upload_id}` | `upload_not_found`, `upload_not_yet_present`, `upload_policy_expired`, `upload_size_mismatch`, `upload_checksum_mismatch`, `upload_wrong_object_key`, `upload_wrong_encryption`, `upload_invalid_state`, `content_type_mismatch`, `idempotency.key_reuse`, `object_store_unavailable`. |
| `GET /uploads/{upload_id}` | none | `200 UploadMetadata` | none | `upload_not_found`, `upload_access_denied`, `tenant_suspended`. |
| `POST /uploads/{upload_id}/download-url` | `UploadDownloadUrlRequest` | `200 UploadDownloadGrant` | `uploads.download:{tenant_id}:{upload_id}:{actor_id}:{purpose}` | `upload_not_ready`, `upload_access_denied`, `step_up_required`, `case_id_required`, `download_ttl_policy_violation`, `quarantined_upload_not_downloadable`, `download_grant_rate_limited`, `cdn_signing_unavailable`, `idempotency.key_reuse`. |
| `DELETE /uploads/{upload_id}` | `UploadDeleteRequest` | `202 UploadDeleteResult` | `uploads.delete:{tenant_id}:{upload_id}` | `upload_not_found`, `upload_access_denied`, `upload_in_use`, `legal_hold_active`, `version_conflict`, `upload_invalid_state`, `idempotency.key_reuse`. |
| `POST /internal/uploads/register-artifact` | `UploadArtifactRegisterRequest` | `201 UploadArtifactRegistered` | `uploads.artifact:{tenant_id}:{producer_service}` | `trusted_producer_revoked`, `producer_not_allowed_for_kind`, `upload_kind_disabled`, `content_type_not_allowed`, `file_too_large`, `object_not_found`, `object_key_not_allowed`, `checksum_mismatch`, `object_wrong_encryption`, `idempotency.key_reuse`. |
| `POST /internal/uploads/materialize-external-image` | `UploadExternalImageMaterializeRequest` | `202 UploadExternalImageMaterializeAccepted` | `uploads.external_materialize:{tenant_id}:{source_record_id}:{source_payload_hash}` | `external_materialization_disabled`, `catalog_image_enrichment_paused`, `invalid_upload_kind`, `source_not_allowed_for_kind`, `upload_kind_disabled`, `source_registry_invalid`, `source_rights_forbidden`, `source_fetch_ticket_invalid`, `source_fetch_forbidden_host`, `source_fetch_ssrf_blocked`, `source_fetch_unavailable`, `content_type_not_allowed`, `file_too_large`, `checksum_mismatch`, `object_store_unavailable`, `actor_predicate_invalid`, `idempotency.key_reuse`. |
| `POST /v1/internal/uploads/{upload_id}/references` | `UploadReferenceAttachRequest` | `201 UploadReferenceMutationResponse` | `uploads.reference.attach:{tenant_id}:{upload_id}:{ref_service}:{ref_type}:{ref_id}` | `upload_not_found`, `upload_not_ready`, `upload_reference_conflict`, `upload_kind_not_allowed_for_reference`, `actor_predicate_invalid`, `subject_type_mismatch`, `ref_service_not_allowed`, `catalog_image_enrichment_paused`, `idempotency.key_reuse`. |
| `DELETE /v1/internal/uploads/{upload_id}/references/{reference_id}` | `UploadReferenceReleaseRequest` | `200 UploadReferenceMutationResponse` | `uploads.reference.release:{tenant_id}:{upload_id}:{reference_id}:{ref_service}:{ref_type}:{ref_id}` | `upload_not_found`, `upload_reference_conflict`, `upload_kind_not_allowed_for_reference`, `actor_predicate_invalid`, `subject_type_mismatch`, `ref_service_not_allowed`, `reference_release_not_found`, `catalog_image_enrichment_paused`, `idempotency.key_reuse`. |
| `GET /admin/uploads/{upload_id}/metadata` | query `case_id`, `reason` | `200 AdminUploadMetadata` | none | `upload_not_found`, `upload_admin_access_denied`, `case_id_required`, `reason_required`. |
| `POST /admin/uploads/{upload_id}/download-url` | `AdminDownloadUrlRequest` | `200 AdminDownloadGrant` | `uploads.admin_download:{tenant_id}:{upload_id}:{case_id}:{actor_id}` | `upload_not_ready`, `upload_admin_access_denied`, `case_id_required`, `reason_required`, `step_up_required`, `quarantined_upload_not_downloadable`, `cdn_signing_unavailable`, `idempotency.key_reuse`. |
| `POST /admin/uploads/{upload_id}/legal-hold` | `LegalHoldMutationRequest` | `200 LegalHoldResult` | `uploads.legal_hold:{tenant_id}:{upload_id}:{legal_hold_id}:{action}` | `upload_not_found`, `legal_hold_id_required`, `two_person_release_required`, `upload_admin_access_denied`, `retention_owner_unconfirmed`, `idempotency.key_reuse`. |
| `GET /admin/uploads/quarantine` | query `tenant_id`, `reason_code`, `review_status`, `cursor`, `limit` | `200 QuarantineCasePage` | none | `upload_admin_access_denied`, `invalid_cursor`, `query_too_broad`. |
| `POST /admin/uploads/{upload_id}/quarantine-review` | `QuarantineReviewRequest` | `200 QuarantineReviewResult` | `uploads.quarantine_review:{tenant_id}:{upload_id}:{case_id}` | `upload_not_found`, `quarantine_case_not_found`, `upload_admin_access_denied`, `case_id_required`, `step_up_required`, `invalid_resolution`, `idempotency.key_reuse`. |
| `POST /admin/uploads/reconcile` | `ReconcileStartRequest` | `202 ReconcileJobStarted` | `uploads.reconcile:{scope}:{date}:{change_id_or_dry_run}` | `upload_admin_access_denied`, `change_id_required`, `invalid_scope`, `reconcile_already_running`, `idempotency.key_reuse`. |

### POST `/uploads/request`

Creates an upload record and returns a signed upload policy.

Auth: bearer token for customer/operator/owner/picker/rider, or service token for trusted internal callers.

Request:

```json
{
  "kind": "product_image",
  "subject_type": "catalog_product",
  "subject_id": "uuid-or-null-when-not-yet-created",
  "filename": "front-pack.jpg",
  "content_type": "image/jpeg",
  "size_bytes": 1240000,
  "sha256_hex": "optional-lowercase-hex"
}
```

Processing:

1. Load `upload_kind_policy` for `kind` and require `enabled = true`.
2. Authorize actor against kind, subject, tenant, and owning service predicate before revealing whether the subject exists.
3. Validate `content_type`, `size_bytes`, optional checksum format, and sanitized filename display value.
4. Generate object key: `tenants/{tenant_id}/uploads/{kind}/{upload_id}/original`. The object key never includes user-provided filename.
5. Insert `upload_object` with `status = 'requested'`, `malware_scan_status = 'not_started'`, and safe metadata only.
6. Return a signed upload policy. Browser/mobile clients use S3 presigned POST with exact bucket/key and policy conditions for `content-length-range`, `Content-Type`, checksum header when provided, and no ACL. Internal adapters may use presigned PUT only when equivalent constraints are enforced by provider policy and finalize validation.

Response:

```json
{
  "upload_id": "uuid",
  "method": "POST",
  "url": "https://bucket.s3.region.amazonaws.com",
  "form_fields": {
    "key": "tenants/.../original",
    "Content-Type": "image/jpeg",
    "policy": "redacted",
    "x-amz-signature": "redacted"
  },
  "expires_at": "2026-06-13T10:10:00Z",
  "max_size_bytes": 10485760,
  "required_headers": {
    "Content-Type": "image/jpeg"
  }
}
```

Errors: `invalid_upload_kind`, `upload_kind_disabled`, `content_type_not_allowed`, `file_too_large`, `subject_not_found`, `upload_not_allowed`, `idempotency.key_reuse`, `rate_limited`.

Rate limit: 30/min per actor, 300/min per tenant, lower per-kind limits for sensitive documents by policy.

### POST `/uploads/{upload_id}/finalize`

Signals that the client upload has completed and queues validation.

Request:

```json
{
  "sha256_hex": "optional-lowercase-hex",
  "client_observed_size_bytes": 1240000
}
```

Processing:

1. Authorize actor against `upload_object` and require `status = 'requested'`.
2. Verify signed upload policy has not expired by more than 15 minutes; expired uploads can still finalize if object-store metadata proves the object was written before expiry.
3. Call object-store `HeadObject` and verify existence, size, content type metadata, encryption header, key, and optional checksum.
4. Set `status = 'scan_queued'`, `malware_scan_status = 'queued'`, `size_bytes`, `sha256_hex` when known.
5. Enqueue `upload.scan` and emit `upload.finalized`.

Response: HTTP 202 `{ "upload_id": "uuid", "status": "scan_queued" }`.

Errors: `upload_not_found`, `upload_not_yet_present`, `upload_policy_expired`, `upload_size_mismatch`, `upload_checksum_mismatch`, `upload_wrong_object_key`, `upload_wrong_encryption`, `upload_invalid_state`.

### GET `/uploads/{upload_id}`

Returns safe metadata and readiness state.

Auth: actor must satisfy kind-specific object predicate or support/admin metadata predicate. Sensitive object keys, bucket names, threat details, and signed URLs are not returned.

Response:

```json
{
  "upload_id": "uuid",
  "kind": "delivery_proof",
  "status": "ready",
  "malware_scan_status": "clean",
  "content_type": "image/jpeg",
  "size_bytes": 830122,
  "variants": [
    { "variant": "thumb", "content_type": "image/webp", "width_px": 150, "height_px": 120 }
  ],
  "created_at": "2026-06-13T10:00:00Z",
  "ready_at": "2026-06-13T10:00:31Z",
  "references": [
    { "ref_type": "order", "ref_id": "uuid", "status": "active" }
  ]
}
```

Errors: `upload_not_found`, `upload_access_denied`.

### POST `/uploads/{upload_id}/download-url`

Mints a short-lived URL for a private ready upload or returns public CDN URLs for public catalog variants.

Request:

```json
{
  "variant": "original",
  "purpose": "customer_invoice_download",
  "case_id": "optional-support-or-legal-case-id",
  "step_up_token": "optional-fresh-step-up-token"
}
```

Rules:

- `status` must be `ready`.
- `malware_scan_status` must be `clean` or `trusted_server_generated`.
- For `source = 'external_provider_fetch'`, `malware_scan_status` must be `clean`; `trusted_server_generated` is never accepted for download or public variant serving.
- Public catalog variants return stable CDN URLs only for processed variants.
- Private variants require actor/object predicate, purpose, TTL from kind policy, and step-up when policy requires it.
- Support/admin private downloads require case id, reason, capability, and step-up for sensitive kinds.
- The API records an `upload_access_grant` row before returning the URL.
- Email/SMS/push notifications must link to an authenticated app/API route, never directly to the signed object URL.

Response:

```json
{
  "upload_id": "uuid",
  "variant": "original",
  "url": "https://cdn.example.com/private/path?...signature...",
  "expires_at": "2026-06-13T10:15:00Z"
}
```

Errors: `upload_not_ready`, `upload_access_denied`, `step_up_required`, `case_id_required`, `download_ttl_policy_violation`, `quarantined_upload_not_downloadable`.

### DELETE `/uploads/{upload_id}`

Performs logical delete and queues object deletion when retention permits.

Request:

```json
{
  "reason": "customer_removed_support_attachment",
  "expected_version": 3
}
```

Rules:

- Caller must own the upload or be the owning domain service.
- Active references cause `409 upload_in_use` unless the same transaction releases the reference.
- Legal hold or retention floor sets `status = 'retention_locked'` and emits a retention marker; the API still hides the object from normal users if the domain reference is removed.
- Object deletion is performed by worker after DB commit.

Response: `{ "upload_id": "uuid", "status": "delete_pending" }` or `{ "status": "retention_locked" }`.

### POST `/internal/uploads/register-artifact`

Registers server-generated artifacts such as invoice PDFs and export archives.

Auth: internal service token bound to `producer_service`.

Request:

```json
{
  "kind": "invoice_pdf",
  "subject_type": "tax_invoice",
  "subject_id": "uuid",
  "object_bucket": "zapna-private-artifacts-prod",
  "object_key": "tenants/{tenant_id}/invoices/2026-27/uuid.pdf",
  "content_type": "application/pdf",
  "size_bytes": 245000,
  "sha256_hex": "lowercase-hex",
  "producer_service": "invoicing.pdf-worker",
  "source_event_id": "uuid",
  "metadata": {
    "invoice_id": "uuid",
    "invoice_version": 1
  }
}
```

Rules:

- `kind` must allow `server_generated`.
- Object key must be under the tenant prefix and approved prefix for the kind.
- The worker validates head metadata, checksum, encryption, and object owner.
- `malware_scan_status = 'trusted_server_generated'` only for registered producer services. Unregistered producers are rejected.
- Insert `upload_object` with `source = 'server_generated'`, `status = 'ready'` only after producer allowlist, object metadata, checksum, and quota checks pass.
- Emit `upload.artifact_registered.v1` and `upload.ready.v1` in the same transaction.

Response:

```json
{
  "upload_id": "uuid",
  "status": "ready",
  "malware_scan_status": "trusted_server_generated",
  "version": 1
}
```

Errors: `trusted_producer_revoked`, `producer_not_allowed_for_kind`, `upload_kind_disabled`, `content_type_not_allowed`, `file_too_large`, `object_not_found`, `object_key_not_allowed`, `checksum_mismatch`, `object_wrong_encryption`, `idempotency.key_reuse`.

### POST `/internal/uploads/materialize-external-image`

Full path: `/v1/internal/uploads/materialize-external-image`.

Materializes an approved catalog image enrichment candidate from a registered external or licensed provider source into a V2-029 `product_image` upload. This route is internal only; it is not a generic URL fetcher and it does not accept raw URLs, object keys, signed URLs, bucket names, provider payloads, or arbitrary headers in the request.

Auth: internal service token with upload capability `upload.external_materialize.write` and caller service capability `catalog.image_enrichment.materialize_external.write`. The caller service must be the V2-066 `catalog-image-materialize-source` worker or an explicitly registered replacement owned by the catalog image enrichment spec.

Request:

```json
{
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "kind": "product_image",
  "subject_type": "catalog_image_enrichment_candidate",
  "subject_id": "uuid",
  "intended_ref_type": "catalog_image_candidate_media",
  "intended_ref_service": "catalog_image_enrichment",
  "source_registry_id": "uuid",
  "source_record_id": "uuid",
  "source_system": "open_food_facts",
  "provider_key": "open_food_facts",
  "source_type": "open_food_facts_cc_by_sa",
  "source_fetch_ticket_id": "uuid",
  "source_payload_hash": "hmac_sha256_hex",
  "declared_content_type": "image/jpeg",
  "expected_sha256_hex": "optional-lowercase-sha256",
  "license_evidence_id": "uuid",
  "retention_class_key": "catalog_image_public_media",
  "rights_basis": "open_food_facts_cc_by_sa",
  "rights_scope": "tenant_catalog_public_cdn",
  "rights_state": "active",
  "rights_valid_until": "2026-12-31T23:59:59Z",
  "public_variant_required": true
}
```

Processing:

1. Require `Idempotency-Key`; replay scope is `uploads.external_materialize:{tenant_id}:{source_record_id}:{source_payload_hash}`. Exact replay returns the stored safe response and never refetches bytes, reinserts an object, consumes a fetch ticket again, or enqueues duplicate scan work; a different canonical request hash returns `idempotency.key_reuse`.
2. Require `uploads.external_provider_fetch.enabled`, `uploads.public_catalog_cdn.enabled`, the catalog source-class gate, and `catalog.image_enrichment.emergency_pause = false` for the tenant/outlet/source scope. If the upload flags or source-class gate are disabled, return `external_materialization_disabled`. If the catalog emergency pause gate is active, unreadable, stale, or missing, return `catalog_image_enrichment_paused` before ticket claim, provider fetch, object write, upload row insert, public variant request, or reference intent persistence.
3. Require `kind = 'product_image'`, `source_allowed` includes `external_provider_fetch`, `subject_type = 'catalog_image_enrichment_candidate'`, `intended_ref_type = 'catalog_image_candidate_media'`, and `intended_ref_service = 'catalog_image_enrichment'`.
4. Validate `source_registry_id`, `source_record_id`, `license_evidence_id`, `provider_key`, `source_system`, `source_type`, `source_payload_hash`, `retention_class_key`, `rights_basis`, `rights_scope`, `rights_state`, and `rights_valid_until` against the registered catalog image source registry/rights view. Rights must be active and must permit display, cache, transform, public catalog use, and takedown reprocessing for the tenant/outlet scope.
5. Claim and redeem `source_fetch_ticket_id` through the registered provider adapter. Fetch tickets are short-lived, one-time internal handles bound to the same tenant, outlet, source registry, source record, payload hash, provider key, expected content type, optional checksum, V2-066 materialization id, and V2-004 idempotency scope. They are never logged, stored in upload metadata, emitted in events, or returned.
6. The provider adapter must enforce SSRF controls before every request and redirect: HTTPS-only unless the adapter contract explicitly allows a private test fixture; DNS pinning; host allowlist by provider; denial of private, loopback, link-local, multicast, metadata-service, localhost, bare-IP, and tenant-supplied hosts; redirect target revalidation; response byte limit; and content-type sniffing. Allowlist or host failures return `source_fetch_forbidden_host`; private/reserved network attempts return `source_fetch_ssrf_blocked`.
7. Write fetched bytes to a private staging object key generated by upload service under `tenants/{tenant_id}/uploads/product_image/{upload_id}/original`. The request and response do not expose the key. Logs, events, support projections, API metadata responses, and `metadata` JSON store only safe ids and hashes, never raw provider URL, source object key, upload object key, signed URL, fetch-ticket secret, query string, response payload, or provider headers.
8. Insert `upload_object` with `source = 'external_provider_fetch'`, `status = 'scan_queued'`, `malware_scan_status = 'queued'`, `visibility = 'public_catalog'`, `owning_service = 'catalog_image_enrichment'`, and safe metadata containing only source ids/hashes, rights snapshot fields, and a non-reference `pending_reference_intent`.
9. Enqueue normal `upload.scan` and image processing. The scan and process pipeline must perform content sniffing, ClamAV scan, EXIF strip, WebP public variants, checksum capture, and immutable content-hash public CDN key generation. `trusted_server_generated` and skip-scan are forbidden for this source.
10. Do not insert an active `upload_reference` and do not return a `reference_id` while the upload is `scan_queued`, `scanning`, or `processing`. The pending intent is workflow metadata only and does not prevent deletion, authorize reads, or count as an active reference.

Fetch-ticket claim, redeem, and crash recovery:

- Ticket claim states are at least `issued`, `claiming`, `claimed`, `redeemed`, `recoverable`, `expired`, and `revoked`. V2-029 may use equivalent persisted names only if they preserve these semantics and are visible in tests.
- `claiming`/`claimed` must store the V2-066 materialization id, `uploads.external_materialize:{tenant_id}:{source_record_id}:{source_payload_hash}` idempotency scope, canonical request hash, `tenant_id`, `outlet_id`, `source_record_id`, and `source_payload_hash`. A ticket claimed for a different materialization id, scope, tenant/outlet, source record, payload hash, or canonical request hash fails with `source_fetch_ticket_invalid` and must not fetch bytes.
- Exact idempotency replay always returns the stored HTTP status/body with `reference_id = null` while the stored status is `scan_queued`; replay must not claim, redeem, refetch, rewrite object bytes, insert a second upload, enqueue duplicate scan work, or create a reference.
- A crash before durable `upload_object`, scan job, audit, and outbox commit must leave the ticket `issued` or move it to a retryable `recoverable` state for the same materialization id and idempotency scope. The retry either reuses the same ticket under the same scope or returns a recoverable provider status; it must not mark the ticket permanently spent.
- A crash after the durable upload row exists must recover by looking up the existing `external_provider_fetch` upload for the same tenant, materialization id, idempotency scope, source record id, and `source_payload_hash`. V2-029 must persist or rebuild the safe stored response from that upload and return it on exact replay rather than burning the ticket into a dead-end or refetching provider bytes.
- `redeemed` is terminal only after successful materialization has a durable upload row plus scan enqueue/audit/outbox evidence, or after recovery has reattached the idempotency response to that existing upload. A second non-replay use of a redeemed ticket returns `source_fetch_ticket_invalid` or the catalog-owned replay error and never refetches bytes.

Response:

```json
{
  "request_id": "req_01h",
  "upload_id": "uuid",
  "source": "external_provider_fetch",
  "status": "scan_queued",
  "malware_scan_status": "queued",
  "reference_id": null,
  "active_reference_created": false,
  "pending_reference_intent": {
    "subject_type": "catalog_image_enrichment_candidate",
    "subject_id": "uuid",
    "ref_type": "catalog_image_candidate_media",
    "ref_service": "catalog_image_enrichment"
  },
  "variant_policy": "product_image_public_catalog_v1",
  "capabilities": {
    "upload_external_materialize_write": true,
    "catalog_image_enrichment_materialize_external_write": true
  },
  "idempotency_replayed": false
}
```

Lifecycle:

- `scan_queued -> scanning -> processing -> ready` follows the normal product-image pipeline. `ready` requires `malware_scan_status = 'clean'`, successful content sniffing, EXIF stripping, required variants, and public CDN path validation.
- Before creating or exposing any public variant for `source = 'external_provider_fetch'`, `upload.process_image` must reload `catalog.image_enrichment.emergency_pause` for the tenant/outlet/source scope. Active, unreadable, stale, or missing gate state blocks public variant creation and ready transition with `catalog_image_enrichment_paused`; the upload remains non-serving and retryable after the catalog gate resumes.
- If scan, validation, rights recheck, or processing fails, the upload transitions to `failed` or `quarantined`; no active reference can be attached and no public URL is returned.
- After `upload.ready.v1`, the V2-066 `catalog-image-materialize-source` worker may call `POST /v1/internal/uploads/{upload_id}/references` to attach the `catalog_image_enrichment_candidate` row. The later V2-066 `catalog-image-apply` worker may attach the `store_listing` primary image row only after the autonomous decision and listing guards pass.
- The upload service emits V2-051 event_type `upload.external-materialization-accepted` with `schema_version = 1`, safe source ids/hashes, and no raw URLs, object keys, signed URLs, fetch-ticket values, provider payload, or provider headers.

Errors: `external_materialization_disabled`, `catalog_image_enrichment_paused`, `invalid_upload_kind`, `source_not_allowed_for_kind`, `upload_kind_disabled`, `source_registry_invalid`, `source_rights_forbidden`, `source_fetch_ticket_invalid`, `source_fetch_forbidden_host`, `source_fetch_ssrf_blocked`, `source_fetch_unavailable`, `content_type_not_allowed`, `file_too_large`, `checksum_mismatch`, `object_store_unavailable`, `actor_predicate_invalid`, `idempotency.key_reuse`.

### POST `/internal/uploads/materialize-generated-image`

Full path: `/v1/internal/uploads/materialize-generated-image`.

Registers exactly one V2-022 output from a V2-066 generation attempt as an
untrusted `product_image` derivative. Auth requires upload capability
`upload.generated_image_materialize.write`, caller capability
`catalog.image_regeneration.materialize_generated`, tenant/outlet context, and
`Idempotency-Key` scope
`uploads.generated_materialize:{tenant_id}:{generation_attempt_id}:{output_hash}`.

The request contains only generation job/attempt ids, parent source upload id
and content hash, prompt/model/provider version hashes, an opaque one-use
gateway result ticket, declared/expected MIME and checksum, output profile, and
retention class. Raw image bytes in JSON, provider URLs, object keys, signed
URLs, prompts, provider payloads, and arbitrary headers are forbidden.

Exact replay returns the stored response and never redeems the result ticket,
writes bytes, inserts an upload, or enqueues processing twice. A new object is
created with `source = 'ai_generated_derivative'`, normal scan and processing
are enqueued, and the accepted response has `reference_id = null` and
`active_reference_created = false`. Only `ready` plus scan-clean state permits
V2-066 candidate/application references. Technical failures remain non-serving
and return safe codes such as `generated_materialization_disabled`,
`generation_ticket_invalid`, `generation_lineage_invalid`,
`generated_image_invalid`, `catalog_image_enrichment_paused`, or the normal
upload checksum/type/size/idempotency codes.

### POST `/v1/internal/uploads/{upload_id}/references`

Attaches a business reference for an already `ready` and scan-clean upload. Owning domain services call this after their own transaction commits through outbox consumers.

Auth: internal service token with upload capability `upload.reference.write` plus caller service capability `catalog.image_enrichment.materialize_external.write` for `catalog_image_candidate_media` or `catalog.image_enrichment.decision.apply` for `catalog_listing_primary_image`.

Request schema: `UploadReferenceAttachRequest`.

Success: `201 UploadReferenceMutationResponse`.

Idempotency scope: `uploads.reference.attach:{tenant_id}:{upload_id}:{ref_service}:{ref_type}:{ref_id}`. Exact replay returns the stored attach response with `Idempotency-Replayed: true`; key reuse with a different canonical request hash returns `409 idempotency.key_reuse`.

Request:

```json
{
  "operation": "attach",
  "subject_type": "store_listing",
  "subject_id": "uuid",
  "ref_type": "catalog_listing_primary_image",
  "ref_id": "uuid",
  "ref_service": "catalog_image_enrichment",
  "actor_predicate": {
    "tenant_id": "uuid",
    "outlet_id": "uuid",
    "subject_type": "store_listing",
    "subject_id": "uuid",
    "actor_role": "system_worker",
    "actor_id": null,
    "authorized_subject_ids": {
      "store_listing_id": "uuid",
      "decision_id": "uuid",
      "materialization_id": "uuid"
    },
    "capabilities": ["catalog.image_enrichment.decision.apply"],
    "source_registry_id": "uuid",
    "source_record_id": "uuid",
    "license_evidence_id": "uuid",
    "retention_class_key": "catalog_image_public_media",
    "source_system": "open_food_facts",
    "provider_key": "open_food_facts",
    "source_type": "open_food_facts_cc_by_sa",
    "source_payload_hash": "hmac_sha256_hex",
    "rights_basis": "open_food_facts_cc_by_sa",
    "rights_scope": "tenant_catalog_public_cdn",
    "rights_state": "active",
    "rights_valid_until": "2026-12-31T23:59:59Z",
    "decision_id": "uuid",
    "materialization_id": "uuid",
    "listing_version": 12,
    "source_version": 7,
    "case_id": null,
    "step_up_id": null,
    "expires_at": null
  }
}
```

Rules:

- `operation = 'attach'` requires `status = 'ready'`, `malware_scan_status = 'clean'`, active kind policy, and a matrix row that matches `kind`, `subject_type`, `ref_type`, `ref_service`, caller service, and predicate schema.
- `actor_predicate.tenant_id` must match the upload row and trusted tenant context. The internal service token must carry `upload.reference.write`, and `actor_predicate.capabilities` must contain the caller capability required by the matched matrix row.
- For `ref_type = 'catalog_listing_primary_image'`, `subject_type` must be `store_listing`, `ref_service` must be `catalog_image_enrichment`, and the caller must be the V2-066 `catalog-image-apply` worker with `catalog.image_enrichment.decision.apply`. The predicate must bind `store_listing_id`, `decision_id`, `materialization_id`, listing/source versions, and source/rights evidence.
- For `source in ('external_provider_fetch', 'ai_generated_derivative')`,
  `trusted_server_generated` is invalid even if a caller presents a service
  token.
- A pending or intended reference recorded by `/internal/uploads/materialize-external-image` is non-reference metadata only. It is not an `upload_reference`, does not authorize reads, does not prevent deletion, and must not be surfaced as an active reference.
- For `ref_service = 'catalog_image_enrichment'` and ref types `catalog_image_candidate_media` or `catalog_listing_primary_image`, attach must re-check `catalog.image_enrichment.emergency_pause` before mutation. Active, unreadable, stale, or missing gate state returns `catalog_image_enrichment_paused`. This pause does not block safe upload metadata reads, logical delete requests that are already allowed by retention/reference state, quarantine isolation, object reconciliation, or V2-052 retention evaluation; sealed security/quarantine/retention procedures may still tombstone unsafe content without creating a customer-visible catalog mutation.
- Release is not accepted on this route. Use `DELETE /v1/internal/uploads/{upload_id}/references/{reference_id}`.
- Attach emits `upload.reference_attached` after commit.

Response:

```json
{
  "request_id": "req_upload_reference_attach_01HZYX",
  "upload_id": "uuid",
  "reference_id": "uuid",
  "operation": "attach",
  "status": "active",
  "subject_type": "store_listing",
  "subject_id": "uuid",
  "ref_type": "catalog_listing_primary_image",
  "ref_id": "uuid",
  "ref_service": "catalog_image_enrichment",
  "active_reference_count": 2,
  "version": 2,
  "idempotency_replayed": false
}
```

### DELETE `/v1/internal/uploads/{upload_id}/references/{reference_id}`

Releases an active matching business reference for no-image clear, takedown hide, replacement, or supersede flows. The request repeats the same matrix row and predicate identity used for attach, and exact idempotency replay returns the stored release result without decrementing counts or emitting duplicate events.

Auth: internal service token with upload capability `upload.reference.write` plus caller service capability `catalog.image_enrichment.decision.apply`.

Request schema: `UploadReferenceReleaseRequest`.

Success: `200 UploadReferenceMutationResponse`.

Idempotency scope: `uploads.reference.release:{tenant_id}:{upload_id}:{reference_id}:{ref_service}:{ref_type}:{ref_id}`. Exact replay returns the stored release response with `Idempotency-Replayed: true`; key reuse with a different canonical request hash returns `409 idempotency.key_reuse`.

Request:

```json
{
  "operation": "release",
  "subject_type": "store_listing",
  "subject_id": "uuid",
  "ref_type": "catalog_listing_primary_image",
  "ref_id": "uuid",
  "ref_service": "catalog_image_enrichment",
  "release_reason_code": "takedown_hide",
  "actor_predicate": {
    "tenant_id": "uuid",
    "outlet_id": "uuid",
    "subject_type": "store_listing",
    "subject_id": "uuid",
    "actor_role": "system_worker",
    "actor_id": null,
    "authorized_subject_ids": {
      "store_listing_id": "uuid",
      "decision_id": "uuid",
      "materialization_id": "uuid"
    },
    "capabilities": ["catalog.image_enrichment.decision.apply"],
    "source_registry_id": "uuid",
    "source_record_id": "uuid",
    "license_evidence_id": "uuid",
    "retention_class_key": "catalog_image_public_media",
    "source_system": "open_food_facts",
    "provider_key": "open_food_facts",
    "source_type": "open_food_facts_cc_by_sa",
    "source_payload_hash": "hmac_sha256_hex",
    "rights_basis": "open_food_facts_cc_by_sa",
    "rights_scope": "tenant_catalog_public_cdn",
    "rights_state": "active",
    "rights_valid_until": "2026-12-31T23:59:59Z",
    "decision_id": "uuid",
    "materialization_id": "uuid",
    "listing_version": 12,
    "source_version": 7,
    "case_id": null,
    "step_up_id": null,
    "expires_at": null
  }
}
```

Response:

```json
{
  "request_id": "req_upload_reference_release_01HZYX",
  "upload_id": "uuid",
  "reference_id": "uuid",
  "operation": "release",
  "status": "released",
  "subject_type": "store_listing",
  "subject_id": "uuid",
  "ref_type": "catalog_listing_primary_image",
  "ref_id": "uuid",
  "ref_service": "catalog_image_enrichment",
  "active_reference_count": 1,
  "version": 3,
  "idempotency_replayed": false
}
```

Rules:

- `operation = 'release'` requires an active matching reference for the same `tenant_id`, `upload_id`, `reference_id`, `ref_service`, `subject_type`, `subject_id`, `ref_type`, and `ref_id` that created the active reference.
- `release_reason_code` is required and must be one of `no_image_clear`, `takedown_hide`, `replacement`, or `superseded`.
- For `catalog_listing_primary_image`, no-image clears, takedown hides, replacements, and supersede flows must release the previous active reference for the old `store_listing.image_upload_id` before, or in the same durable choreography as, the listing mutation.
- Release re-checks the same tenant/capability predicate and `catalog.image_enrichment.emergency_pause` gate as attach for catalog image enrichment references. Exact replay must not decrement reference counts, emit events, or enqueue delete/retention work twice.
- Release emits `upload.reference_released` after commit and may enqueue delete/retention evaluation when no active references remain.

Errors: `upload_not_found`, `upload_not_ready`, `upload_reference_conflict`, `upload_kind_not_allowed_for_reference`, `actor_predicate_invalid`, `subject_type_mismatch`, `ref_service_not_allowed`, `reference_release_not_found`, `catalog_image_enrichment_paused`, `idempotency.key_reuse`.

### Admin and Security APIs

| Method | Path | Purpose | Required Controls |
|---|---|---|---|
| GET | `/admin/uploads/{upload_id}/metadata` | View metadata only. | Capability `upload.admin_metadata_read`, case id for sensitive kinds, no object URL. |
| POST | `/admin/uploads/{upload_id}/download-url` | Mint case-scoped private URL. | Capability `upload.admin_download`, case id, reason, fresh step-up, TTL <= policy. |
| POST | `/admin/uploads/{upload_id}/legal-hold` | Apply/release legal hold marker. | Capability `upload.legal_hold_write`, two-person if release, V2-052 legal hold id. |
| GET | `/admin/uploads/quarantine` | List quarantine cases without raw content. | Capability `upload.quarantine_queue_read`, security role, no tenant-wide content URL. |
| POST | `/admin/uploads/{upload_id}/quarantine-review` | Resolve quarantine. | Capability `upload.quarantine_resolve`, case id, step-up, sealed audit. |
| POST | `/admin/uploads/reconcile` | Start object-store reconciliation. | SRE capability, dry-run default, production apply requires change id. |

Admin request and response schemas:

- `AdminUploadMetadata` returns safe metadata only: `upload_id`, `tenant_id`, `kind`, `status`, `malware_scan_status`, `visibility`, `subject_type`, `safe_subject_id`, `size_bytes`, `content_type`, `retention_class_key`, `reference_count`, `quarantine_case_id`, `created_at`, `updated_at`, and audit `request_id`. It never returns object keys, buckets, raw filenames, signed URLs, scanner output, or threat names.
- `AdminDownloadUrlRequest` requires `case_id`, `reason`, `purpose`, `variant`, `step_up_token`, and optional `ttl_seconds` no greater than policy. It writes `upload_access_grant` before returning `AdminDownloadGrant`.
- `LegalHoldMutationRequest` is `{ "action": "apply"|"release", "legal_hold_id": "uuid", "case_id": "case-123", "reason": "text", "second_approver_step_up_id": "uuid-or-null" }`. Release requires two-person approval from V2-052.
- `QuarantineCasePage` returns case metadata without content: `items[] { quarantine_case_id, upload_id, tenant_id, reason_code, review_status, scanner_signature_version, threat_name_hash, created_at }`, `next_cursor`.
- `QuarantineReviewRequest` is `{ "case_id", "reason", "step_up_token", "resolution": "delete"|"retain_locked"|"false_positive_release", "notes_code" }`. `false_positive_release` is disabled until Security owner documents the scanner false-positive procedure.
- `ReconcileStartRequest` is `{ "scope": "tenant"|"bucket"|"all", "tenant_id": "uuid-or-null", "bucket_class": "staging"|"processed"|"quarantine"|"artifact", "dry_run": true, "change_id": "CHG-123-or-null" }`; `dry_run = false` requires `change_id` and SRE capability.

## State Machines

### Upload Object State

| State | Allowed Transitions | Trigger |
|---|---|---|
| `requested` | `scan_queued`, `failed`, `delete_pending` | Upload policy issued; finalize validates object-store metadata, or expiry cleanup. |
| `scan_queued` | `scanning`, `failed`, `quarantined` | Scan worker lease. |
| `scanning` | `processing`, `quarantined`, `failed` | Malware and type validation result. |
| `processing` | `ready`, `failed`, `quarantined` | EXIF strip, variants, metadata finalization. |
| `ready` | `delete_pending`, `retention_locked` | Delete request, retention sweep, legal hold. |
| `failed` | `delete_pending` | Cleanup after terminal failure. |
| `quarantined` | `delete_pending`, `retention_locked` | Security resolution and retention decision. |
| `delete_pending` | `deleted`, `retention_locked`, `failed` | Object delete worker. |
| `retention_locked` | `delete_pending`, `deleted` | Retention floor expires or legal hold release. |
| `deleted` | terminal | Object and metadata tombstone complete. |

Forbidden transitions return `409 upload_invalid_state` and emit `upload.transition_denied.v1`. `client_uploaded` is not a stored state; UI may show "bytes uploaded, finalize pending" while the server row remains `requested`.

`external_provider_fetch` rows created by `/internal/uploads/materialize-external-image` start at `scan_queued` after the registered adapter has fetched bytes, upload service has written the private staging object, and the scan job has been enqueued. They do not pass through `requested` because no client upload policy is issued.

### Scan Result State

| State | Allowed Transitions |
|---|---|
| `not_started` | `queued`, `trusted_server_generated` |
| `queued` | `scanning`, `scanner_error` |
| `scanning` | `clean`, `malware_found`, `policy_failed`, `scanner_error` |
| `scanner_error` | `queued` for retry; after retry exhaustion, upload status becomes `failed` while malware scan status remains `scanner_error` |
| `clean` | terminal |
| `malware_found` | terminal unless security false-positive flow reclassifies through explicit quarantine review |
| `policy_failed` | terminal |
| `trusted_server_generated` | terminal |

`trusted_server_generated` can be reached only by `source = 'server_generated'`
through `/internal/uploads/register-artifact`. Any attempt to set it for
`source in ('external_provider_fetch', 'ai_generated_derivative')` fails closed
with `source_not_allowed_for_kind` or `upload_invalid_state`.

## Background Jobs and Async Work

| Job | Trigger | Payload | Retry | Idempotency | Failure Handling |
|---|---|---|---|---|---|
| `upload.scan` | finalize commits | `tenant_id`, `upload_id`, `object_version`, `source_event_id` | 1m, 5m, 15m, max 5 for scanner/object transient failures | `upload_id:object_version:scan` | `scanner_error` after max; alert if scanner unavailable. |
| `upload.process_image` | clean image scan | `tenant_id`, `upload_id`, `object_version`, `variant_policy_hash`, `source_event_id` | 1m, 5m, 15m, max 5 | `upload_id:object_version:process` | `failed` if transform invalid; no serving URL. |
| `upload.register_artifact_verify` | internal artifact registration | `tenant_id`, `upload_id`, `object_key_hash`, `sha256_hex`, `producer_service`, `source_event_id` | 1m, 5m, max 3 | `source_event_id` | `failed` if checksum/encryption mismatch. |
| `upload.orphan_reaper` | every 15 min | `tenant_id`, `cutoff`, `cursor` | repeat until no rows | `tenant_id:cutoff` | Deletes expired requested rows and stray unfinalized objects after audit. |
| `upload.object_reconcile` | daily and manual | `tenant_id`, `bucket_class`, `dry_run`, `cursor`, `change_id` | resumable cursor | `tenant_id:bucket_class:date:cursor` | Produces mismatch report; apply mode requires SRE change id. |
| `upload.retention_sweep` | daily 02:30 IST | `tenant_id`, `retention_class`, `cursor`, `source_event_id` | resumable cursor | `tenant_id:retention_class:date` | Emits retention marker; deletes only after V2-052 approval. |
| `upload.delete_objects` | delete_pending | `tenant_id`, `upload_id`, `object_key_hashes`, `expected_version`, `source_event_id` | 1m, 5m, 30m, max 10 | `upload_id:delete:version` | DLQ with P1 alert after max; metadata remains non-serving. |
| `upload.quarantine_notify` | malware/policy quarantine | `tenant_id`, `upload_id`, `reason_code`, `quarantine_case_id`, `source_event_id` | 1m, 5m, max 3 | `upload_id:quarantine` | Security queue alert; no user threat detail. |
| `upload.cdn_key_rotation_check` | daily | provider-wide: `distribution_id`, `key_group_id`, `run_date` | no retry loop; page on failure | `run_date` | Alerts when active key age > 75 days or no overlapping key; may not read tenant rows. |

Every tenant-scoped job must reject payloads missing `tenant_id`, call `withTenant(tenant_id, fn)` before DB access, clear tenant context after each tenant unit, and emit trace spans for lease, DB load, object-store call, scanner call, transform, outbox, and audit write. Tests must assert that `upload.cdn_key_rotation_check` is the only provider-wide job in this spec.

## Permissions Matrix

| Action | Customer | Rider | Picker | Tenant Operator | Tenant Owner | Support Agent | Platform Admin | System Worker |
|---|---|---|---|---|---|---|---|---|
| Request own customer upload | Allowed for `magic_list_*`, `return_proof`, `support_attachment` under own subject. | Denied. | Denied. | Denied. | Denied. | Denied. | Denied. | Denied. |
| Request delivery proof | Denied unless acting through return flow. | Allowed only for assigned delivery/order and active POD fallback state. | Allowed only for assigned handoff workflow if owning spec permits. | Denied. | Denied. | Denied. | Denied. | Service command only. |
| Request product/custom image | Denied. | Denied. | Denied unless assigned catalog ops role. | Allowed with catalog write capability and tenant/outlet predicate. | Allowed with catalog owner capability. | Denied. | Denied unless tenant-scoped support case grants it. | Service command only. |
| Request onboarding document | Denied. | Denied. | Denied. | Allowed for onboarding operator assigned to tenant. | Allowed for own tenant. | Denied. | Denied unless active onboarding support case and step-up. | Service command only. |
| Finalize upload | Same actor that requested upload, or owning workflow service. | Same. | Same. | Same. | Same. | Denied. | Denied. | Owning service command. |
| Read metadata | Own object/subject only. | Assigned order proof only. | Assigned workflow proof only. | Tenant object predicate and capability. | Tenant object predicate and capability. | Case-scoped metadata only. | Case-scoped metadata only. | Tenant-scoped service scope. |
| Mint private download URL | Own object/subject only; step-up when required. | Assigned order proof only while assignment active or support case. | Assigned workflow proof only. | Capability plus object predicate. | Capability plus object predicate. | Case id, reason, capability, step-up for sensitive kinds. | Case id, reason, capability, step-up for sensitive kinds; no broad browse. | Service scope and source event. |
| View quarantine content | Denied. | Denied. | Denied. | Denied. | Denied. | Denied. | Security/compliance role only, case id, step-up, sealed audit. | Quarantine scanner only. |
| Delete upload | Own unattached upload only. | Own unattached proof before domain attach only. | Own unattached proof before domain attach only. | Unattached tenant upload with capability. | Unattached tenant upload with capability. | Denied. | Retention/legal hold actions only. | Owning service releases references and requests delete. |
| Apply legal hold | Denied. | Denied. | Denied. | Denied. | Request only through support/legal process. | Denied. | Allowed with legal/compliance capability and case id. | V2-052 worker only. |
| Cross-tenant access | Denied. | Denied. | Denied. | Denied. | Denied. | Denied. | Denied for content; metadata only through sealed case workflow. | Denied except tenant-by-tenant worker loop with explicit tenant context. |

### Reference Permission Source of Truth

`upload_reference` attach/release authorization is owned here, not by ad hoc downstream checks. Downstream services may add stricter domain checks before calling this API, but they cannot attach an upload unless this matrix permits it.

`actor_predicate` schema:

```json
{
  "type": "object",
  "required": ["tenant_id", "subject_type", "subject_id", "actor_role", "authorized_subject_ids"],
  "properties": {
    "tenant_id": { "type": "string", "format": "uuid" },
    "outlet_id": { "type": ["string", "null"], "format": "uuid" },
    "subject_type": { "type": "string" },
    "subject_id": { "type": "string", "format": "uuid" },
    "actor_role": {
      "type": "string",
      "enum": ["customer", "rider", "picker", "tenant_operator", "tenant_owner", "support_agent", "platform_admin", "system_worker"]
    },
    "actor_id": { "type": ["string", "null"], "format": "uuid" },
    "authorized_subject_ids": {
      "type": "object",
      "additionalProperties": { "type": "string", "format": "uuid" }
    },
    "capabilities": { "type": "array", "items": { "type": "string" } },
    "source_registry_id": { "type": ["string", "null"], "format": "uuid" },
    "source_record_id": { "type": ["string", "null"], "format": "uuid" },
    "license_evidence_id": { "type": ["string", "null"], "format": "uuid" },
    "retention_class_key": { "type": ["string", "null"] },
    "source_system": { "type": ["string", "null"] },
    "provider_key": { "type": ["string", "null"] },
    "source_type": { "type": ["string", "null"] },
    "source_payload_hash": { "type": ["string", "null"] },
    "rights_basis": { "type": ["string", "null"] },
    "rights_scope": { "type": ["string", "null"] },
    "rights_state": { "type": ["string", "null"] },
    "rights_valid_until": { "type": ["string", "null"], "format": "date-time" },
    "decision_id": { "type": ["string", "null"], "format": "uuid" },
    "materialization_id": { "type": ["string", "null"], "format": "uuid" },
    "listing_version": { "type": ["integer", "null"] },
    "source_version": { "type": ["integer", "null"] },
    "case_id": { "type": ["string", "null"] },
    "step_up_id": { "type": ["string", "null"], "format": "uuid" },
    "expires_at": { "type": ["string", "null"], "format": "date-time" }
  },
  "additionalProperties": false
}
```

Positive predicate example:

```json
{
  "tenant_id": "uuid",
  "subject_type": "return_case",
  "subject_id": "uuid",
  "actor_role": "customer",
  "actor_id": "uuid",
  "authorized_subject_ids": {
    "customer_id": "uuid",
    "order_id": "uuid",
    "return_id": "uuid"
  },
  "capabilities": ["return.proof.attach"],
  "case_id": null,
  "step_up_id": null,
  "expires_at": null
}
```

Catalog image enrichment candidate predicate example:

```json
{
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "subject_type": "catalog_image_enrichment_candidate",
  "subject_id": "uuid",
  "actor_role": "system_worker",
  "actor_id": null,
  "authorized_subject_ids": {
    "candidate_id": "uuid",
    "store_listing_id": "uuid",
    "materialization_id": "uuid"
  },
  "capabilities": ["upload.external_materialize.write", "catalog.image_enrichment.materialize_external.write"],
  "source_registry_id": "uuid",
  "source_record_id": "uuid",
  "license_evidence_id": "uuid",
  "retention_class_key": "catalog_image_public_media",
  "source_system": "open_food_facts",
  "provider_key": "open_food_facts",
  "source_type": "open_food_facts_cc_by_sa",
  "source_payload_hash": "hmac_sha256_hex",
  "rights_basis": "open_food_facts_cc_by_sa",
  "rights_scope": "tenant_catalog_public_cdn",
  "rights_state": "active",
  "rights_valid_until": "2026-12-31T23:59:59Z",
  "materialization_id": "uuid",
  "case_id": null,
  "step_up_id": null,
  "expires_at": null
}
```

Catalog image enrichment listing-apply predicate example:

```json
{
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "subject_type": "store_listing",
  "subject_id": "uuid",
  "actor_role": "system_worker",
  "actor_id": null,
  "authorized_subject_ids": {
    "store_listing_id": "uuid",
    "decision_id": "uuid",
    "materialization_id": "uuid"
  },
  "capabilities": ["catalog.image_enrichment.decision.apply"],
  "source_registry_id": "uuid",
  "source_record_id": "uuid",
  "license_evidence_id": "uuid",
  "retention_class_key": "catalog_image_public_media",
  "source_system": "open_food_facts",
  "provider_key": "open_food_facts",
  "source_type": "open_food_facts_cc_by_sa",
  "source_payload_hash": "hmac_sha256_hex",
  "rights_basis": "open_food_facts_cc_by_sa",
  "rights_scope": "tenant_catalog_public_cdn",
  "rights_state": "active",
  "rights_valid_until": "2026-12-31T23:59:59Z",
  "decision_id": "uuid",
  "materialization_id": "uuid",
  "listing_version": 12,
  "source_version": 7,
  "case_id": null,
  "step_up_id": null,
  "expires_at": null
}
```

Negative examples that must fail: missing `tenant_id`; `subject_type` different from the upload row; `actor_role = platform_admin` without `case_id` and `step_up_id`; `ref_service` not listed for the kind; missing source/rights fields for catalog image enrichment rows; a predicate that contains raw object keys, filenames, URLs, fetch-ticket values, phone numbers, emails, or addresses.

| Kind | Subject Type | Ref Type | Ref Service | Allowed Attacher | Required Predicate Keys |
|---|---|---|---|---|---|
| `product_image` | `catalog_product` | `product_media` | `catalog_ingestion` | Tenant owner/operator with catalog capability or V2-025 worker. | `tenant_id`, `outlet_id`, `subject_type`, `subject_id`, `authorized_subject_ids.catalog_product_id`, `actor_role`, `capabilities`. |
| `product_image` | `catalog_image_enrichment_candidate` | `catalog_image_candidate_media` | `catalog_image_enrichment` | V2-066 `catalog-image-materialize-source` worker with service capabilities `upload.external_materialize.write` and `catalog.image_enrichment.materialize_external.write`. | `tenant_id`, `outlet_id`, `subject_type`, `subject_id`, `actor_role`, `authorized_subject_ids.candidate_id`, `authorized_subject_ids.store_listing_id`, `authorized_subject_ids.materialization_id`, `capabilities`, `source_registry_id`, `source_record_id`, `license_evidence_id`, `retention_class_key`, `source_system`, `provider_key`, `source_type`, `source_payload_hash`, `rights_basis`, `rights_scope`, `rights_state`, `rights_valid_until`, `materialization_id`. |
| `product_image` | `store_listing` | `catalog_listing_primary_image` | `catalog_image_enrichment` | V2-066 `catalog-image-apply` worker with service capability `catalog.image_enrichment.decision.apply`. | `tenant_id`, `outlet_id`, `subject_type`, `subject_id`, `actor_role`, `authorized_subject_ids.store_listing_id`, `authorized_subject_ids.decision_id`, `authorized_subject_ids.materialization_id`, `capabilities`, `source_registry_id`, `source_record_id`, `license_evidence_id`, `retention_class_key`, `source_system`, `provider_key`, `source_type`, `source_payload_hash`, `rights_basis`, `rights_scope`, `rights_state`, `rights_valid_until`, `decision_id`, `materialization_id`, `listing_version`, `source_version`. |
| `custom_item_image` | `custom_item_request` | `custom_item_media` | `catalog_ingestion` | Customer through owning workflow until catalog attach, tenant operator, or V2-025 worker. | `tenant_id`, `custom_item_request_id`, `customer_id` when customer supplied, `actor_role`. |
| `business_registration_cert` | `tenant_onboarding_profile` | `onboarding_document` | `merchant_onboarding` | Tenant owner, assigned onboarding operator, or V2-017 worker. | `tenant_id`, `onboarding_case_id`, `document_kind`, `actor_role`, `capabilities`. |
| `gst_cert` | `tenant_onboarding_profile` | `onboarding_document` | `merchant_onboarding` | Tenant owner, assigned onboarding operator, or V2-017 worker. | `tenant_id`, `onboarding_case_id`, `document_kind`, `actor_role`, `capabilities`. |
| `onboarding_worksheet_filled` | `tenant_onboarding_profile` | `onboarding_worksheet` | `merchant_onboarding` | Tenant owner, assigned onboarding operator, or V2-017 worker. | `tenant_id`, `onboarding_case_id`, `worksheet_id`, `actor_role`, `capabilities`. |
| `catalog_import_sheet` | `catalog_import` | `catalog_import_sheet` | `catalog_ingestion` | Tenant owner/operator with catalog import capability or V2-025 worker. | `tenant_id`, `catalog_import_id`, `outlet_id`, `actor_role`, `capabilities`. |
| `magic_list_image` | `customer_magic_list` | `magic_list_input` | `ai_gateway` | Owning customer or V2-022 worker. | `tenant_id`, `customer_id`, `magic_list_id`, `actor_role`. |
| `magic_list_sheet` | `customer_magic_list` | `magic_list_input` | `ai_gateway` | Owning customer or V2-022 worker. | `tenant_id`, `customer_id`, `magic_list_id`, `actor_role`. |
| `delivery_proof` | `order_delivery` | `delivery_proof` | `delivery_ops` | Assigned rider, assigned picker where owning spec permits, or V2-015/V2-016 worker. | `tenant_id`, `order_id`, `delivery_id`, `assigned_actor_id`, `actor_role`. |
| `return_proof` | `return_case` | `return_proof` | `returns` | Owning customer or V2-038 worker. | `tenant_id`, `return_id`, `order_id`, `customer_id`, `actor_role`. |
| `inventory_evidence_photo` | `inventory_variance` | `inventory_evidence` | `inventory_reconciliation` | Tenant owner/operator with inventory capability or V2-057 worker. | `tenant_id`, `outlet_id`, `variance_id`, `actor_role`, `capabilities`. |
| `support_attachment` | `support_ticket` | `support_attachment` | `support` | Owning customer through support flow, support service worker, or case-scoped support agent metadata action. | `tenant_id`, `ticket_id`, `customer_id` or `tenant_case_subject_id`, `actor_role`, `case_id` for staff. |
| `gst_notification_pdf` | `gst_rate_change_case` | `gst_notification` | `tax_compliance` | Tenant owner/operator with finance capability or V2-056 worker. | `tenant_id`, `gst_notification_id`, `rate_change_case_id`, `actor_role`, `capabilities`. |
| `invoice_pdf` | `tax_invoice` | `invoice_artifact` | `invoicing` | V2-040 invoicing worker; customer/tenant actors may read only through invoice authorization, not attach. | `tenant_id`, `invoice_id`, `invoice_version`, `order_id`, `customer_id`, `actor_role`. |

Release uses the same matrix row as attach and requires the same `ref_service`, `subject_type`, `ref_type`, and `ref_id` that created the active reference. A domain service cannot release another service's reference unless the owning service emits a signed compensation event.

## Security and Privacy

- S3 buckets must use Bucket owner enforced Object Ownership, ACLs disabled, Block Public Access enabled, and CloudFront OAC for served origins.
- User-supplied original objects are written to a private staging bucket/prefix. Processed variants are written to private processed prefixes; public catalog variants are exposed only through CloudFront public path policy after scan.
- Sensitive buckets and export archives use SSE-KMS when configured by V2-052/V2-061; standard uploads may use SSE-S3 if the retention class permits it. All object writes must verify server-side encryption metadata.
- Signed upload policies expire after 10 minutes. Clients must request a new policy after expiry.
- Private download URLs expire by policy: customer private 10 minutes, tenant/private financial 15 minutes, support/admin sensitive 5 minutes unless owning spec sets a shorter value, export archive gate URL 15 minutes.
- No signed download URL is sent through SMS, email, push, logs, analytics, or support notes. Notifications link to authenticated app/API routes that mint a URL after authorization.
- All original filenames are treated as possible PII. The object key uses `upload_id`; logs contain filename hash only.
- All user-supplied images are EXIF stripped. GPS, device model, timestamp, and camera metadata must not survive in served variants.
- PDF and office documents are not content-redacted by this service. Owning domains must decide whether document text contains PII and whether redaction or exclusion is required.
- Support/Freshdesk integrations receive only opaque upload ids, safe MIME/size metadata, and app links. They must not receive raw signed URLs or unsanitized filenames.
- For `external_provider_fetch`, responses, logs, events, traces, support projections, API metadata responses, `metadata` JSON, and catalog handoff payloads must use safe ids and hashes only. They must not contain raw provider URLs, source object keys, upload object keys, bucket names, signed URLs, fetch-ticket secrets, query strings, provider headers, or provider response payloads.
- Scanner definitions older than 24 hours cause user uploads to fail closed with `scanner_definitions_stale` and trigger a P1 alert.
- Threat names are hashed before storage in general tables. Full malware scanner output, if retained, goes only to sealed security evidence storage.
- Admin case access records include actor id, case id, reason, step-up id, upload id, tenant id, safe subject id, result, IP hash, user-agent hash, and expiration.

## Failure Modes

| Failure | Expected Behavior | Recovery | Required Test |
|---|---|---|---|
| Client requests unknown kind. | Reject before DB row with `invalid_upload_kind`. | Client updates to supported flow. | Unit policy test. |
| Client uploads disallowed MIME. | Request rejected; if metadata lies, scan processing fails with `content_type_mismatch`. | User reuploads valid file. | Unit and integration sniff test. |
| Client exceeds size limit. | Signed POST rejects by policy; finalize also rejects if object exists oversized. | User compresses file. | S3 policy fixture and finalize test. |
| Signed upload expires. | Finalize rejects unless object metadata proves write before expiry grace. | Client requests new signed policy. | Clock-skew test. |
| Object missing at finalize. | Return `409 upload_not_yet_present`. | Client retries finalize with same idempotency key. | E2E retry test. |
| Duplicate finalize. | Same request hash returns stored response; different hash returns 409. | None. | Idempotency replay test. |
| Scanner daemon unavailable. | No object becomes ready; scan status moves through retry then remains `scanner_error`; upload status becomes `failed` after retry exhaustion; P1 alert. | Restore clamd, replay scan job after resetting scan status to `queued`. | Fault-injection test. |
| Scanner definitions stale. | User uploads fail closed; server-generated registrations unaffected. | Update definitions; replay queued jobs. | Scanner freshness test. |
| Malware detected. | Move or tag object as quarantined; never serve; show generic user failure. | Security review; delete or retain per policy. | EICAR fixture in non-production scanner. |
| EXIF strip fails. | Object remains non-serving; status `failed` unless retry succeeds. | Reprocess or user reuploads. | Image transform failure test. |
| Derivative generation partly succeeds. | Do not mark ready until all required variants exist and checksums persist. | Retry missing variant only. | Worker crash-after-variant test. |
| Support tries sensitive download without case. | Deny `case_id_required`; audit denial. | Open linked case and retry with step-up. | Permission negative test. |
| Platform admin attempts broad list/download. | Deny; only case-scoped metadata/search allowed. | Use support/compliance workflow. | Cross-tenant/admin abuse test. |
| Signed URL leaks. | URL expires quickly; access is logged by grant id; no renewal without auth. | Revoke grant by disabling object version or rotating key if severe. | URL expiry and grant audit test. |
| External image fetch hits an unregistered or non-allowlisted host. | Route fails before object write with `source_fetch_forbidden_host`; no upload row or reference is created. | Fix source registry/provider adapter or reject candidate. | SSRF/allowlist failure test. |
| External image fetch resolves to localhost, metadata service, private, loopback, link-local, multicast, or other forbidden network. | Route fails closed with `source_fetch_ssrf_blocked`; no provider bytes are stored. | Security reviews adapter and source registry. | Forbidden host/private-network test. |
| External provider bytes are materialized but scan is pending. | Upload remains non-serving with no active `upload_reference`; pending intent is metadata only. | Scan/process reaches ready, then owning worker attaches reference. | No premature reference attach test. |
| Legal hold exists at delete. | Metadata hidden but object retained; status `retention_locked`. | Release legal hold through V2-052 then delete. | Retention/legal hold integration test. |
| Object-store delete fails. | Row remains `delete_pending`; object non-serving; DLQ after retries. | SRE replay after provider recovery. | Delete retry/DLQ test. |
| DB row exists but object missing. | Reconcile marks `missing_object`; private download fails closed. | Domain repair or tombstone. | Inventory reconcile test. |
| Object exists without DB row. | Reconcile quarantines or deletes by prefix age and emits report. | SRE dry-run then apply. | Orphan reconcile test. |
| CDN key rotation breaks URLs. | Alerts before expiry; mint endpoint returns provider error, not stale URL. | Add overlapping key, retry mint. | Key rotation smoke test. |

## Edge Cases

- Client clock skew up to 5 minutes around upload policy expiry.
- User-provided filename containing path separators, Unicode confusables, phone number, or email.
- Image MIME mismatch where file extension is valid but magic bytes are not.
- Valid PDF with embedded JavaScript, launch action, encrypted content, XFA, external reference, or embedded attachment. The PDF policy fails closed with `policy_failed`; scanner malware still quarantines.
- ZIP-based OOXML file with macro payload, external link, OLE object, nested executable, ZIP bomb ratio, or path traversal. The OOXML policy fails closed with `policy_failed`; scanner malware still quarantines.
- Tenant suspension while upload is queued. Processing may finish, but download/reference activation is denied until tenant resumes.
- Feature flag disabled after request but before finalize. Finalize may complete scan for safety, but no new business reference can activate.
- Domain service attaches an upload to the wrong subject. `upload_reference` predicate must reject kind/subject mismatch.
- Public catalog image removed while CDN cache still holds old variant. Public variant filenames must include content hash; deletion invalidates or lets immutable URL age out.
- Invoice PDF provisional re-render before final IRP state. V2-040 must register a new version or approved in-place update with checksum audit.

## UI/UX Requirements

No full UI is owned by this spec. Consuming web and Expo surfaces must use generated TypeScript clients and show these states:

- Upload requested but bytes not sent.
- Upload progress.
- Bytes uploaded, finalize retryable. This is a client-visible phase while server status remains `requested`.
- Scanning.
- Processing.
- Ready.
- Rejected by type/size.
- Rejected by scan or policy using generic user text.
- Permission denied.
- Signed URL expired with retry action.
- Offline queued where the owning mobile workflow permits offline capture.

Sensitive flows must never display raw object keys, bucket names, signed URLs, malware threat names, or internal retention reasons to customers or tenant operators.

## Observability

### Lifecycle Events

Upload events are produced by `upload-service` or its named worker, stored in `upload_event`, then emitted through V2-051 transactional outbox after commit. Consumers must ignore unknown additive fields and must reject major version changes until V2-051 compatibility review passes. Payloads include no raw filenames, object keys, signed URLs, phone numbers, emails, addresses, GPS, or scanner raw output.

Common payload fields for every event:

```json
{
  "event_id": "uuid",
  "event_name": "upload.ready.v1",
  "event_version": 1,
  "tenant_id": "uuid",
  "upload_id": "uuid-or-null-for-provider-event",
  "kind": "product_image",
  "source": "client_upload",
  "status_from": "processing",
  "status_to": "ready",
  "malware_scan_status": "clean",
  "actor_type": "system_worker",
  "actor_id_hash": "sha256-or-null",
  "subject_type": "catalog_product",
  "safe_subject_id": "uuid-or-null",
  "request_id": "uuid",
  "occurred_at": "2026-06-13T10:00:31Z"
}
```

| Event | Producer | Consumers | Required Extra Payload | Error Behavior |
|---|---|---|---|---|
| `upload.requested.v1` | `POST /uploads/request` | Owning client workflow, observability. | `expires_at`, `max_size_bytes`, `visibility`. | If outbox insert fails, request transaction rolls back and no signed policy is returned. |
| `upload.finalized.v1` | `POST /uploads/{upload_id}/finalize` | Scan worker, owning workflow. | `object_size_bytes`, `checksum_present`, `policy_expired_grace_used`. | If enqueue fails, finalize rolls back and idempotent retry is required. |
| `upload.external-materialization-accepted` (`schema_version = 1`) | `POST /internal/uploads/materialize-external-image` | Scan worker, catalog image enrichment workflow, observability. | `source_registry_id`, `source_record_id`, `source_payload_hash`, `provider_key`, `source_type`, `rights_scope`, `pending_reference_intent`, `public_variant_required`; all ids/hashes safe only. | If fetch, object write, upload row insert, scan enqueue, audit, or outbox insert fails, the route rolls back, no active reference is created, and no raw provider locator is emitted. |
| `upload.scan_started.v1` | `upload.scan` worker | Security telemetry. | `scanner_signature_version`. | Missing event does not mark ready; worker retries audit/outbox before state advance. |
| `upload.scan_completed.v1` | `upload.scan` worker | Process worker, security telemetry. | `scan_result`, `reason_code`, `scanner_signature_version`. | Malware/policy failure emits quarantine/failure companion event in same transaction. |
| `upload.processing_completed.v1` | transform worker | Owning workflow, catalog/support consumers. | `variant_names`, `detected_content_type`, `sanitizer_profile`. | Missing variants keep upload in `processing`; no ready event is emitted. |
| `upload.ready.v1` | scan/process/artifact worker | Downstream domain services. | `reference_activation_allowed`, `public_cdn_allowed`. | Consumers must re-read metadata and verify predicate before attaching. |
| `upload.failed.v1` | API or worker | Owning workflow, support metadata. | `reason_code`, `retryable`. | User-facing clients receive generic failure text mapped outside the event. |
| `upload.quarantined.v1` | scan/security worker | Security queue, audit. | `reason_code`, `quarantine_case_id`, `threat_name_hash`. | Only security consumers can see quarantine case metadata. |
| `upload.reference_attached` (`schema_version = 1`) | reference API | Retention worker, owning workflow. | `reference_id`, `ref_service`, `ref_type`, `ref_id`, `subject_type`. | Attach transaction fails if event/outbox insert fails. |
| `upload.reference_released` (`schema_version = 1`) | reference API | Retention worker, owning workflow. | `reference_id`, `ref_service`, `ref_type`, `ref_id`, `remaining_active_reference_count`. | Release transaction fails if event/outbox insert fails. |
| `upload.download_grant_created.v1` | download API | Security telemetry, support audit. | `grant_id`, `purpose`, `case_id_present`, `ttl_seconds`, `result`, `denial_code`. | URL is not returned until grant row and event are committed. |
| `upload.delete_requested.v1` | delete API or retention worker | Delete worker, retention telemetry. | `delete_reason`, `expected_version`. | Delete worker ignores requests without this event. |
| `upload.deleted.v1` | delete worker | Retention telemetry. | `deleted_object_count`, `retention_marker_id`. | Object delete retry continues until DB and object-store state reconcile. |
| `upload.retention_locked.v1` | delete/retention worker | V2-052 retention consumers. | `retention_class_key`, `legal_hold_id`, `delete_after`. | Normal download/reference activation remains denied if logical delete requested. |
| `upload.transition_denied.v1` | API or worker | Observability/security. | `attempted_transition`, `denial_code`. | Repeated denied transitions can trigger abuse alerts. |
| `upload.reconcile_mismatch.v1` | reconcile worker | SRE/support. | `bucket_class`, `mismatch_type`, `age_bucket`, `dry_run`. | Apply mode requires SRE change id. |
| `upload.trusted_producer_changed.v1` | admin/security producer registry | Artifact registration worker, security telemetry. | `producer_service`, `active`, `revoked_at`, `allowed_kinds_hash`. | Artifact registration cache must refresh before accepting new server artifacts. |

### Metrics

| Metric | Type | Labels | Alert Use |
|---|---|---|---|
| `zapna_upload_request_total` | counter | `kind`, `source`, `result` | Spike in rejects or disabled kind use. |
| `zapna_upload_bytes_total` | counter | `kind`, `source`, `visibility` | Capacity and abuse monitoring. |
| `zapna_upload_finalize_total` | counter | `kind`, `result` | Client/object-store finalize failures. |
| `zapna_upload_processing_seconds` | histogram | `kind`, `stage`, `result` | Scan/transform SLO. |
| `zapna_upload_scan_total` | counter | `kind`, `result` | Malware, scanner errors, stale definitions. |
| `zapna_upload_quarantine_total` | counter | `reason_code`, `kind` | Security queue and page triggers. |
| `zapna_upload_download_grant_total` | counter | `kind`, `actor_type`, `result` | Access-denied and sensitive download monitoring. |
| `zapna_upload_active_references` | gauge | `kind`, `ref_type` | Retention/delete planning. |
| `zapna_upload_orphan_object_total` | gauge | `bucket_class`, `age_bucket` | Object-store reconciliation. |
| `zapna_upload_retention_action_total` | counter | `retention_class`, `action`, `result` | Retention safety. |
| `zapna_upload_dlq_total` | counter | `job`, `reason` | Worker health. |
| `zapna_upload_cdn_mint_error_total` | counter | `kind`, `provider_error_class` | CDN key/provider health. |

Bounded label vocabularies:

- `result`: `success`, `denied`, `invalid_request`, `policy_failed`, `quota_exceeded`, `backpressure`, `provider_error`, `retry_exhausted`.
- `reason_code`: `malware_detected`, `scanner_definitions_stale`, `content_type_mismatch`, `pdf_active_content`, `pdf_attachment_present`, `pdf_sanitizer_unavailable`, `ooxml_macro_present`, `ooxml_external_link`, `zip_bomb_guard`, `object_metadata_mismatch`, `tenant_suspended`, `trusted_producer_revoked`, `source_rights_forbidden`, `source_fetch_forbidden_host`, `source_fetch_ssrf_blocked`, `source_fetch_unavailable`, `retention_locked`, `legal_hold_active`.
- `provider_error_class`: `s3_4xx`, `s3_5xx`, `s3_timeout`, `external_fetch_4xx`, `external_fetch_5xx`, `external_fetch_timeout`, `external_fetch_ssrf_blocked`, `cloudfront_signing_error`, `kms_denied`, `clamd_unavailable`, `clamd_timeout`, `sanitizer_crash`, `unknown_provider_error`.
- `stage`: `request`, `finalize`, `scan`, `sanitize`, `transform`, `grant`, `delete`, `reconcile`.
- `bucket_class`: `staging`, `processed`, `quarantine`, `artifact`.
- `age_bucket`: `lt_1h`, `1h_24h`, `1d_7d`, `gt_7d`.

Metrics must not use tenant id, upload id, actor id, filename, subject id, object key, case id, IP, or user-agent as labels.

### Dashboards and SLOs

Required dashboard panels:

| Panel | Query/SLO Definition | Production Gate |
|---|---|---|
| Upload API health | 5xx rate across request/finalize/download/delete over 30m. | < 0.1% during pilot, < 0.5% GA. |
| Finalize success | `success / total` from `zapna_upload_finalize_total` by kind over 30m. | >= 99% excluding user validation errors. |
| Scan queue age | p95 queue age from finalized to scan terminal state. | <= 60s for files <= 20 MB during pilot. |
| Image processing latency | p95 from finalize to ready for image kinds. | <= 90s for files <= 10 MB. |
| Quarantine/security | count by `reason_code`, new cases, unresolved cases older than 24h. | No unresolved malware case older than 24h without Security owner acknowledgment. |
| Cost and quota | uploaded bytes/day, stored bytes/month, quota denials, cost anomalies. | No tenant over budget without explicit flag and SRE note. |
| Reference integrity | active references by kind/ref_type; attach/release errors. | 0 cross-subject attach denials that later succeed without domain correction. |
| Reconciliation | orphan DB/object mismatch by bucket class and age. | 0 production apply mismatches older than 24h. |
| Retention/delete | delete pending age, retention locked count, DLQ count. | Delete DLQ empty for 24h before promotion. |
| CDN grants | grant success/denial, signing errors, key age. | signing errors < 1% for 24h; overlapping key active before rotation. |

### Logs

Structured JSON logs include `timestamp`, `level`, `service`, `request_id`, `trace_id`, `tenant_id`, `actor_type`, `actor_id_hash`, `upload_id`, `kind`, `status_from`, `status_to`, `event_name`, `result`, `error_code`, and safe `subject_type`.

Logs must not include raw filename, full object key for sensitive kinds, signed URL, query string, phone number, email, address, GPS coordinate, malware raw output, bearer token, step-up token, or provider secret. For `external_provider_fetch`, logs must also omit raw provider URL, source object key, upload object key, bucket, fetch-ticket value, provider request headers, provider response headers, and provider response payload.

### Traces

Required spans:

- `uploads.request.authorize`
- `uploads.request.sign_policy`
- `uploads.finalize.head_object`
- `uploads.scan.clamd`
- `uploads.process.sniff_content`
- `uploads.process.strip_exif`
- `uploads.process.generate_variant`
- `uploads.download.authorize`
- `uploads.download.sign_cloudfront_url`
- `uploads.external_materialize.authorize`
- `uploads.external_materialize.validate_source_rights`
- `uploads.external_materialize.claim_fetch_ticket`
- `uploads.external_materialize.redeem_fetch_ticket`
- `uploads.external_materialize.fetch_provider_bytes`
- `uploads.retention.evaluate`
- `uploads.reconcile.object_inventory`

### Alerts

| Alert | Severity | Expression Intent | Runbook |
|---|---|---|---|
| `UploadScannerUnavailable` | P1 | scanner error rate > 5% for 5m or no healthy scanner targets | `runbooks/uploads/scanner-outage.md` |
| `UploadMalwareDetected` | P2 | quarantine count > 0 in 5m | `runbooks/uploads/quarantine-review.md` |
| `UploadProcessingSLOBreach` | P2 | p95 scan+process > 90s for 15m | `runbooks/uploads/processing-lag.md` |
| `UploadSensitiveDownloadDeniedSpike` | P2 | denied sensitive downloads > baseline for 10m | `runbooks/uploads/access-abuse.md` |
| `UploadObjectReconcileMismatch` | P1 | missing DB/object mismatch count > 0 after daily reconcile | `runbooks/uploads/object-reconcile.md` |
| `UploadDeleteDLQNonEmpty` | P1 | delete DLQ > 0 for 10m | `runbooks/uploads/delete-replay.md` |
| `UploadCdnSigningFailure` | P1 | signed URL mint errors > 1% for 5m | `runbooks/uploads/cdn-signing.md` |
| `UploadRetentionSweepFailed` | P1 | retention sweep failed or skipped for 24h | `runbooks/uploads/retention-repair.md` |

## Testing Plan

### Unit Tests

- Kind policy validation for every enabled and disabled kind.
- `product_image` kind policy allows `external_provider_fetch` only for catalog image enrichment and rejects it for all other subjects/ref services.
- `external_provider_fetch` cannot use `trusted_server_generated`, trusted producer registration, or any skip-scan path.
- `product_image` kind policy allows `ai_generated_derivative` only for V2-066,
  requires parent-source and generation-attempt lineage, and rejects it for all
  other callers/subjects.
- `ai_generated_derivative` cannot use `trusted_server_generated`, trusted
  producer registration, or any skip-scan path.
- Filename sanitization and filename hash behavior.
- Content-type allowlist and extension mismatch handling.
- State-machine allowed and forbidden transitions, including absence of persisted `client_uploaded` and `finalize_pending`.
- Idempotency hash replay and mismatch.
- Object key generation excludes PII and user filename.
- Download TTL calculation by sensitivity.
- Permission predicates for every matrix row.
- Retention class selection and legal-hold precedence.
- Quota ledger increments, quota denial codes, and backpressure class selection.
- PDF, CSV, XLSX/OOXML, and server-archive validation policy decisions for each allowed/rejected fixture.

### Integration Tests

- Postgres RLS denies cross-tenant metadata, reference, grant, and event access.
- Signed upload policy contains bucket, exact key, content type, no ACL, and size constraints.
- Finalize verifies object-store metadata, size, checksum, encryption, and key.
- ClamAV clean, malware, scanner unavailable, and stale-definition paths.
- EXIF stripping removes GPS/device/timestamp metadata from processed images.
- PDF sanitizer fixtures: benign PDF accepted, JavaScript rejected, embedded attachment rejected, encrypted PDF rejected, sanitizer unavailable fails closed.
- OOXML fixtures: benign workbook accepted, macro workbook rejected, external link rejected, OLE/nested executable rejected, ZIP bomb guard rejected.
- CSV/text fixtures: valid UTF-8 accepted, invalid encoding rejected, NUL bytes rejected, formula-leading cells sanitized in preview/export copies.
- Derivative objects exist with expected content type and checksum before ready.
- `/internal/uploads/materialize-external-image` validates source registry, source record, license evidence, rights scope, fetch ticket, content type, size, checksum, and tenant/outlet binding before writing provider bytes.
- `/internal/uploads/materialize-external-image` fails closed on `catalog.image_enrichment.emergency_pause` before ticket claim, provider fetch, object write, upload row insert, public variant request, or reference intent persistence; safe metadata reads, delete, quarantine, retention, and reconcile paths remain available where independently authorized.
- Fetch-ticket crash recovery covers crash before durable upload row/outbox by leaving the ticket reusable or recoverable for the same materialization id/idempotency scope, and crash after durable upload row by recovering the existing upload by idempotency scope plus source payload hash without refetching provider bytes.
- External materialization SSRF tests reject non-allowlisted provider hosts, redirects to forbidden hosts, bare IPs, localhost, private/reserved/link-local/multicast networks, and metadata-service addresses before object write.
- Externally fetched product images always enter `scan_queued`, run normal ClamAV scan and EXIF strip, and cannot produce public variants or downloads until `ready` and scan-clean.
- Public variant creation for `external_provider_fetch` re-checks `catalog.image_enrichment.emergency_pause` and blocks ready/public CDN exposure while the catalog gate is active or unreadable.
- External materialization responses, logs, events, traces, support projections, API metadata responses, and `metadata` JSON contain no raw provider URL, source object key, upload object key, signed URL, fetch-ticket value, provider headers, or provider payload.
- Server-generated invoice PDF registration verifies checksum and skips scan only for allowlisted producer.
- Revoked or unknown producer cannot register `trusted_server_generated`; producer revocation invalidates registration cache before next artifact request.
- Logical delete blocks on live references and honors legal hold.
- Daily reconcile detects orphan DB rows and orphan object-store keys.
- Every tenant-scoped job rejects a missing `tenant_id` payload and sets/clears tenant context around DB access.

### E2E Tests

- Operator product image upload through generated client to public catalog variant.
- Owner onboarding certificate upload to AI classifier reference.
- Customer return proof upload and returns API attachment.
- Rider proof upload in POD fallback and order predicate download.
- Invoice PDF registration and customer signed download route.
- Support ticket attachment upload and case-scoped agent metadata/download path.
- Feature flag disables new upload requests while preserving existing ready downloads.

### Contract Tests

- OpenAPI schemas for all endpoints, errors, idempotency headers, and stable status values.
- Upload lifecycle event schemas above are registered in V2-051 with producer, consumer, version, privacy, and compatibility rules.
- Generated TypeScript client compiles and covers Expo file upload call shape.
- Backward compatibility rejects deprecated `magic_list` alias with `invalid_upload_kind` and migration guidance unless V2-022 explicitly enables an alias.
- Idempotency replay tests cover every mutating public, internal, admin, and security endpoint with same-hash replay and different-hash conflict.
- `/internal/uploads/materialize-external-image` OpenAPI contract covers request/response, `Idempotency-Key`, capability requirements, error codes, `reference_id = null` while `status = 'scan_queued'`, pending reference intent, and no active reference in accepted responses.

### Permission Tests

- Positive and negative tests for every row in the permissions matrix and every row in the reference permission source-of-truth matrix.
- Revoked tenant membership cannot finalize, read, download, delete, or attach uploads.
- Platform admin cannot list or download sensitive tenant uploads without case id, capability, reason, and fresh step-up.
- Support agent cannot mint URL for a ticket from another tenant.
- Quarantine content access denied to all non-security actors.
- Attach/release tests cover every enabled `kind` x `subject_type` x `ref_type` x `ref_service` row and at least one wrong-subject, wrong-service, wrong-role, and malformed-predicate denial per row.
- `product_image` reference tests cover `catalog_image_enrichment_candidate` / `catalog_image_candidate_media` and `store_listing` / `catalog_listing_primary_image` rows with source and rights predicate fields.
- Catalog image enrichment reference tests prove `catalog.image_enrichment.emergency_pause` blocks `catalog_image_candidate_media` and `catalog_listing_primary_image` attach/release while preserving safe reads, delete/quarantine/retention, and reconcile behavior.
- No-image clear and takedown hide tests prove the previous active `catalog_listing_primary_image` reference is released before or with `store_listing.image_upload_id = NULL`, exact release replay is a no-op, and reference counts/events/delete work are not duplicated.
- Pending external materialization intent does not insert an active `upload_reference`; attach before `ready`/`clean` fails with `upload_not_ready`, and normal ready attach succeeds after scan-clean processing.

### Concurrency and Recovery Tests

- Duplicate request and finalize calls with same and different idempotency hashes.
- Worker crash after clean scan before variant write.
- Worker crash after one variant write before ready.
- Delete request racing with reference attach.
- Retention sweep racing with legal hold.
- Signed URL mint during CDN signing key rotation.
- Object-store eventual consistency around finalize retries.
- External source fetch-ticket claim/redeem crash points before durable upload row, after upload row before outbox/idempotency response, and exact replay after success.

### Migration and Rollback Tests

- Forward migration creates enums, tables, policies, indexes, seeds kind policies, and flags disabled.
- Down migration or safe-disable leaves metadata readable and prevents new upload requests.
- Backfill from any historical `upload` table maps statuses and object keys without exposing old signed URLs.
- Partial backfill can resume by cursor.
- Rollback flag disables request/finalize/reference attach while preserving delete, metadata read, retention, and quarantine operations.
- Production cutover test uses a reviewed legacy-source inventory artifact and proves 100% of in-scope rows are mapped or explicitly tombstoned before enabling new uploads.

### Observability Tests

- Metrics emitted for request, finalize, scan, processing, download grant, quarantine, delete, retention, and reconcile.
- Bounded metric label tests reject unapproved `reason_code`, `provider_error_class`, `stage`, `bucket_class`, and high-cardinality labels.
- Logs redact filenames, signed URLs, object keys for sensitive kinds, and PII.
- Required trace spans exist in API, worker, object-store, scanner, transform, and CDN signing paths.
- Dashboard panels calculate the SLOs listed above and use staged fixture metrics to prove alert thresholds fire.
- Alert rules fire in staging fault drills.
- Runbooks have executable smoke commands and rollback verification steps.

## Acceptance Criteria

- [ ] All API endpoints above are implemented in OpenAPI 3.1 with request/response/error schemas and idempotency headers.
- [ ] All data model tables, enums, RLS policies, indexes, and seed kind policies are migrated and tested.
- [ ] The canonical stored lifecycle is `requested -> scan_queued -> scanning -> processing -> ready` or terminal failure/quarantine/delete states; no DB enum, API schema, event, metric, generated client, or UI copy treats `client_uploaded` or `finalize_pending` as persisted states.
- [ ] User-supplied uploads cannot become `ready` without object-store metadata validation, content sniffing, malware scan, and required transformations.
- [ ] `external_provider_fetch` product images can be created only through `/v1/internal/uploads/materialize-external-image` for catalog image enrichment, start at `scan_queued`, run normal scan/process/EXIF-strip/public-variant rules, never use `trusted_server_generated` or skip-scan, and reject SSRF/allowlist/forbidden-host fetch attempts before object write.
- [ ] `ai_generated_derivative` product images can be created only through
  `/v1/internal/uploads/materialize-generated-image`, retain parent source and
  V2-066 attempt lineage, start non-serving, run normal scan/process/EXIF-strip
  rules, never use `trusted_server_generated` or skip-scan, and never create an
  active reference before ready/clean.
- [ ] `/v1/internal/uploads/materialize-external-image` accepted responses explicitly include `reference_id = null` while `status = 'scan_queued'`, keep `active_reference_created = false`, and treat any pending reference intent as non-reference workflow metadata only.
- [ ] `catalog.image_enrichment.emergency_pause` is consumed fail-closed by V2-029 before external materialization, before public variant creation for `external_provider_fetch`, and before catalog image enrichment reference attach/release, while safe upload reads, deletes, quarantine, retention, and reconcile operations remain available under their own gates.
- [ ] Fetch-ticket claim/redeem recovery binds tickets to materialization id and V2-004 idempotency scope, returns the stored response on exact replay without refetch, recovers cleanly from crashes before or after durable upload row/outbox, and preserves one-use semantics for successful materialization.
- [ ] External image materialization stores and emits only safe source ids/hashes; no raw provider URL, source object key, upload object key, signed URL, fetch-ticket value, provider headers, or provider payload appears in responses, logs, events, traces, support projections, API metadata responses, `metadata` JSON, or catalog handoff payloads.
- [ ] PDF, CSV, XLSX/OOXML, and server archive validation/sanitization fixtures produce the exact terminal states specified in this contract.
- [ ] Private download URL minting requires fresh authorization and writes `upload_access_grant` before returning any URL.
- [ ] Public catalog image URLs exist only for processed variants of public catalog kinds.
- [ ] Platform staff access is case-scoped and tested; broad platform-admin content access is impossible.
- [ ] Quarantined objects cannot be downloaded through any tenant, support, or public API.
- [ ] Retention and delete behavior integrates with V2-052 legal hold and retention floor.
- [ ] Downstream reference attach/release uses the canonical matrix and `actor_predicate` schema for every enabled kind, preventing premature deletion and reuse across unrelated subjects.
- [ ] `product_image` reference attach/release includes the canonical catalog image enrichment rows for `catalog_image_enrichment_candidate` / `catalog_image_candidate_media` and `store_listing` / `catalog_listing_primary_image`; pending external materialization intent is non-reference metadata only, attach before ready/clean fails, and normal ready attach succeeds.
- [ ] Catalog no-image clear and takedown hide flows release the previous active `catalog_listing_primary_image` upload reference before or with the listing mutation, idempotently.
- [ ] Every tenant-scoped job payload includes `tenant_id`, rejects missing tenant context, and clears tenant context after each tenant unit; provider-wide jobs are limited to the explicit allowlist in this spec.
- [ ] Lifecycle events are registered with V2-051 using the names, versions, payloads, producers, consumers, privacy constraints, and error behavior in this spec.
- [ ] Metrics use only bounded label vocabularies; dashboards implement the SLO panels and alert thresholds in this spec.
- [ ] Tenant quotas, per-kind byte budgets, queue backpressure, CDN grant limits, cost anomaly alerts, and kill-switch behavior are enforced and tested.
- [ ] Rollout and rollback are exercised in staging without data loss or unauthorized serving.
- [ ] Production enablement has written confirmation for the `BLOCKED DECISION` gates before any production traffic is enabled.

## Rollout Plan

1. Add feature flags disabled by default:
   - `uploads.service.enabled`
   - `uploads.client_uploads.enabled`
   - `uploads.public_catalog_cdn.enabled`
   - `uploads.support_attachments.enabled`
   - `uploads.sensitive_downloads.enabled`
   - `uploads.invoice_artifact_registration.enabled`
   - `uploads.external_provider_fetch.enabled`
   - `uploads.ai_generated_derivative.enabled`
   - `uploads.malware_quarantine.enforce`
   - `uploads.retention_sweeper.apply`
   V2-029 also consumes, but does not own or seed, `catalog.image_enrichment.emergency_pause`; unknown, stale, or unreadable state is treated as paused for catalog image enrichment materialization, public variant creation, and catalog image enrichment reference attach/release.
2. Provision private staging, processed, quarantine, and artifact buckets/prefixes with Bucket owner enforced Object Ownership, ACLs disabled, Block Public Access, encryption, and CloudFront OAC.
3. Deploy migrations, kind policy seeds, OpenAPI clients, scanner workers, image processors, and dashboards with all flags disabled.
4. Run staging smoke: signed upload policy, S3 metadata validation, clean scan, malware fixture, EXIF strip, public catalog variant, private download URL, admin denial, support case download, retention dry-run, object reconciliation.
5. Resolve `BLOCKED DECISION` gates: V2-026 action registration, V2-051 event registration, V2-052 retention/legal-hold acceptance, sanitizer dependency, and legacy-source inventory.
6. Enable `uploads.service.enabled` and `uploads.client_uploads.enabled` for internal tenants only.
7. Enable catalog image kinds for one internal tenant; monitor processing SLO, scan errors, and CDN behavior for one business day.
8. Enable sensitive document kinds for onboarding staging tenants after support/admin case-access tests pass and sanitizer fixtures pass.
9. Enable invoice artifact registration only after V2-040 staging invoice smoke passes and `invoicing.pdf-worker` is active in `upload_trusted_producer`.
10. Enable support attachments only after V2-042 Freshdesk redaction tests pass.
11. Keep `uploads.retention_sweeper.apply` in dry-run until V2-052 retention approval and staging deletion drill pass.

Promotion thresholds for each stage:

- Pre-stage smoke must pass 100% of contract, permission, sanitizer, tenant-job, and observability tests relevant to the enabled kinds.
- During the first 24 hours of each stage: API 5xx < 0.1%, finalize success >= 99% excluding user validation errors, scan queue p95 <= 60s, image processing p95 <= 90s, CDN signing errors < 1%, delete DLQ = 0, unresolved reconcile mismatches = 0, and no unauthorized download grants.
- Quarantine is allowed only for fixture or real malicious/policy-failed files; any unexplained quarantine spike above 0.5% of finalized uploads pauses promotion.
- Cost anomalies, tenant quota bypasses, high-cardinality metric labels, PII log leaks, or any cross-tenant RLS denial that later succeeds without domain correction abort promotion.

Abort thresholds and actions:

- API 5xx >= 0.5% for 15 minutes: disable `uploads.client_uploads.enabled` and keep reads/deletes/quarantine active.
- Scanner unavailable or stale definitions for 5 minutes: disable finalize-to-ready worker leases and stop new client upload requests.
- Unauthorized grant, leaked signed URL in logs/support notes, or broad admin content access: disable `uploads.sensitive_downloads.enabled`, rotate CDN keys if exposure involved signed URLs, and run access audit.
- Scan queue p95 > 10 minutes for 10 minutes or per-tenant queue depth over threshold: enforce backpressure errors and page SRE.
- Object-store/CDN signing error > 2% for 5 minutes: stop issuing signed policies or private grants, depending on failing provider.

Backfill and cutover requirements:

- Data Migration owner must produce a legacy-source inventory artifact before production migration. The artifact lists every historical upload/object/attachment table or bucket prefix in scope, owner, row/object count, tenant coverage, status mapping, retention mapping, and exclusion reason.
- Cutover cannot proceed unless 100% of in-scope legacy rows/objects are mapped to `upload_object`, `upload_variant`, `upload_reference`, or explicit tombstone records; unmapped count must be zero.
- Backfill must run first in dry-run, then apply by tenant shard with resumable cursor, row-count reconciliation, checksum/object-key validation, and no old signed URLs copied into DB.
- Production cutover requires a rollback rehearsal proving old clients cannot mint stale signed URLs and new clients can read migrated metadata without exposing object keys.

## Rollback Plan

- Disable `uploads.client_uploads.enabled` to stop new user upload requests.
- Disable kind-specific flags to stop risky surfaces without disabling metadata reads.
- Keep metadata read, delete, quarantine, retention, and object reconcile endpoints active for recovery.
- For scanner outage, pause finalize-to-ready by disabling scanner worker leases; do not mark pending objects ready.
- For CDN signing failure, disable private download URL minting and keep existing business records visible without file download.
- For public catalog CDN misconfiguration, disable `uploads.public_catalog_cdn.enabled`, stop returning public variant URLs, and purge/invalidate affected distribution paths.
- For severe access-control bug, disable `uploads.sensitive_downloads.enabled`, revoke active grants by key rotation if needed, and run access audit report.
- Rollback is successful only after a staging or production smoke proves one existing metadata read, one denied sensitive download, one safe delete/retention action, and dashboard/alert health.

## Implementation Notes

- Prefer S3 presigned POST for client uploads because the policy supports content-length-range and exact form constraints. Do not claim size enforcement for presigned PUT unless the adapter test proves provider-side enforcement and finalize still verifies size.
- Use immutable object keys containing tenant id, kind, upload id, and variant name. Do not include original filenames.
- Use one transaction for upload state change, event insert, audit insert, and outbox enqueue.
- Use `FOR UPDATE SKIP LOCKED` or queue lease semantics for scan/process/delete workers to avoid double processing.
- Use low-cardinality metric labels. Put tenant-specific debugging in logs and traces with access controls.
- Implement public catalog images as immutable content-hash variants so cached URLs never serve replaced content under the same path.
- Keep server-generated artifact registration separate from user uploads; trusted producer skip-scan is not a general bypass.
- Staging must include an EICAR-like malware fixture supported by the scanner test environment; never run malware fixture tests against production.
- This alignment makes the V2-029 spec contract ready for implementation planning; it does not implement service runtime, migrations, OpenAPI/client artifacts, workers, or tests. Runtime readiness remains gated by those implementation artifacts plus the V2-026, V2-051, V2-052, scanner, rollout, and production enablement gates in this spec.

## Open Questions

No non-blocking open questions are tracked for V2-029. Unknown decisions that gate engineering or production are listed below and must be closed explicitly.

## BLOCKED DECISIONS

### BLOCKED DECISION-001: Upstream Auth/Event/Retention Confirmation

- Owner: V2-026 owner for step-up/action registration, V2-051 owner for event schema registry, and V2-052 owner for retention/legal-hold mappings.
- Required decision: Confirm that the action keys, event names/schema versions, outbox compatibility behavior, retention classes, legal-hold procedure, sealed audit retention, and erasure precedence named in this V2-029 contract are accepted by their canonical specs.
- Engineering gate: No production traffic, sensitive download enablement, retention sweeper apply mode, or downstream event consumption may be enabled until the owners provide written confirmation. If any owner rejects a contract, V2-029 must be revised before implementation proceeds beyond disabled-flag staging.

### BLOCKED DECISION-002: PDF/OOXML Sanitizer Dependency and Fixture Corpus

- Owner: Security owner with Platform API owner.
- Required decision: Select and pin the PDF/OOXML sanitizer implementation, version, configuration profile, and fixture corpus for benign, rejected, sanitized, and quarantined documents.
- Engineering gate: PDF, XLSX, OOXML, `support_attachment`, `business_registration_cert`, `gst_cert`, `onboarding_worksheet_filled`, `catalog_import_sheet`, and `gst_notification_pdf` kinds remain staging-only and fail closed until sanitizer fixtures pass and Security signs off.

### BLOCKED DECISION-003: Legacy Upload Source Inventory

- Owner: Data Migration owner with SRE owner.
- Required decision: Provide the legacy-source inventory artifact listing all historical upload/object/attachment tables and object-store prefixes, mapping rules, exclusion reasons, row/object counts, tenant coverage, retention mappings, and cutover verification queries.
- Engineering gate: Production migration and cutover cannot run until the inventory artifact proves 100% mapping or explicit tombstoning for in-scope rows/objects and zero signed URLs copied into new metadata.

Cross-spec questions remain owned elsewhere and do not change V2-029 API semantics:

- V2-052/V2-027/V2-053/V2-061 own DPO, erasure, retention exception, and export approval policy.
- V2-046 must explicitly add age-proof and prescription upload kinds if restricted SKUs become launch scope.
- V2-054 owns cross-region replication and disaster recovery beyond the object-store readiness hooks in this spec.

## Definition of Done

- The upload service is implemented only from this V2-029 contract and the cited current official provider/scanner docs.
- All acceptance criteria pass in CI or documented staging smoke.
- Every enabled upload kind has allow and deny permission tests, scan tests, retention mapping tests, and observability evidence.
- Support/admin sensitive download paths show case id, reason, step-up, short TTL, and immutable audit proof.
- Rollback and scanner/CDN/object-store failure drills are executed before production enablement.
- All `BLOCKED DECISION` entries are closed by their named owners before production traffic, public CDN serving, sensitive downloads, support attachments, or retention apply mode are enabled.
