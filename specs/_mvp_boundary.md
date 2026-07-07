# MVP Boundary

Updated: 2026-06-23.

This is the active scope-control baseline for the lean MVP. It is
non-destructive: older numbered specs remain as references, but active MVP work
follows this boundary and `specs/_mvp_merged_spec_set.md`.

## Phase 1 Core

- Single pilot tenant and single outlet.
- Existing supermarket POS/ERP stays the in-store operational system.
- Zapna ingests CSV/XLSX/manual exports through safe upload.
- AI Mapping is core BYO-ERP backend behavior: it proposes source-to-canonical
  mappings with read-only deterministic tools, then human review activates an
  approved mapping profile.
- Deterministic validation, human approval, canonical apply, lineage, audit,
  idempotency, rollback evidence, and read-only reconciliation protect the
  import path.
- Zapna canonical catalog/listing/stock facts become the online customer-visible
  source only after approved import/apply.
- Consumer surface supports nearby store discovery, QR/deep-link entry,
  explicit preferred-store selection, catalog browse/search, and live-ish
  availability with freshness labels.
- Operator/admin surface supports merchant setup, upload status, AI mapping
  review, apply status, catalog visibility, QR/preferred-store status, support
  tickets, flags, and rollback/status diagnostics.
- Platform baseline is one modular Go backend in `services/core`, Postgres/RLS,
  River jobs, OpenAPI-generated clients, feature flags, audit, and lean
  observability.

## Explicitly Deferred Or Disabled By Default

Paid checkout, Razorpay live production traffic, reservation saga, tax invoice/IRP,
promotions/coupons, returns/RTO, first-party delivery, picker/rider apps, 3PL,
wallet/loyalty, recurring subscriptions, tipping, surge pricing, live ONDC,
native ERPNext/Frappe/POSNext runtime behavior, direct public ERP access,
merchant-local ERP agents, ERP writeback/voucher push, multi-outlet production
routing, restricted SKU sale, cold-chain fulfillment, overnight prep, customer
self-service export, and multi-region warm standby.

## Non-Negotiable Guardrails

- No tenant table read/write without trusted tenant context and RLS where
  applicable.
- No tenant IDs from request bodies or queue payloads as authority.
- Mutating endpoints/jobs require tenant-scoped idempotency.
- Logs, audits, AI prompts, replay bodies, and diagnostics scrub PII and
  secrets.
- Money, when introduced later, is stored as integer paise; Razorpay is the canonical prepaid provider path, and live money movement remains disabled until V2-012 production gates pass.
- Spec creation governance is allowed only as lightweight spec hygiene; generated
  all-spec readiness gates are not MVP blockers.
