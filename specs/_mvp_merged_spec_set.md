# MVP Merged Spec Set

Updated: 2026-06-23.

Status: authoritative non-destructive merge target for lean MVP planning.

This file defines the active Zapna MVP spec set after the June 2026 cleanup.
Existing numbered `V2-*` specs remain in the repository as reference material,
provenance, and detailed design notes. This merge does not delete spec files.
When this file conflicts with an older numbered spec, active MVP work follows
this merged set unless a later accepted ADR, numbered spec, or path-scoped
contract explicitly reopens scope.

## Real MVP

Zapna MVP is a hyper-local retail enablement loop:

1. Onboard one merchant tenant and one outlet.
2. Import merchant POS/ERP exports through CSV/XLSX/manual upload.
3. Use AI Mapping as the core BYO-ERP backend step to map source fields into
   Zapna canonical catalog, listing, stock, price, UOM, and tax-hint concepts.
4. Validate deterministically, require human review, and activate an approved
   mapping profile.
5. Apply approved rows into Zapna canonical catalog and live-ish stock facts.
6. Let consumers discover nearby stores, scan a store QR, choose a preferred
   store, and browse that store's catalog/availability.
7. Give operators/admins enough visibility to upload, review, apply, diagnose,
   rollback, and support the first pilot.

The MVP is not ERP replacement, WMS, ONDC, logistics, wallet, subscriptions,
tax back office, marketplace infrastructure, or live ERP writeback.

## Active Architecture

- One repo, one modular Go backend in `services/core`.
- Go `net/http` + chi + Huma v2 for OpenAPI 3.1 emission.
- Postgres is source of truth after approved import.
- Tenant-scoped tables use RLS and transaction-local `app.tenant_id`.
- pgx/sqlc/goose are the database baseline.
- River handles background imports, mapping jobs, retries, and projection work.
- Generated TypeScript clients feed Next.js and Expo surfaces.
- Meilisearch CE is a projection only when Postgres search is insufficient.
- Provider integrations are default-off and protected by flags, cost caps,
  audit, idempotency, privacy scrubbing, and rollback.

## Active Modules

- Platform: repo, CI, release baseline, API scaffold, OpenAPI clients, route
  namespace, flags/kill switches, narrow outbox, audit, retention, observability.
- Identity/security: auth, tenant context, capability checks, step-up for high
  risk mutations, PII scrubbing, safe support diagnostics.
- Merchant onboarding: tenant/outlet setup, location/hours/serviceability,
  BYO import wizard, review queues, tenant signoff, rollback.
- Upload/import: safe CSV/XLSX upload, scan/quarantine, parser staging, row
  lineage, validation findings, idempotent jobs.
- AI Mapping: proposal generation, read-only tool boundary, confidence/rationale
  output, deterministic validation, review/edit/approval, active profile.
- Catalog/search: canonical products/listings/stock snapshots, apply ledger,
  freshness labels, search/browse projection.
- Consumer loop: nearby stores, store detail, QR landing, explicit preferred
  store selection, catalog browse/search, availability freshness.
- Operator/admin loop: import status, mapping review, catalog visibility,
  QR/preferred-store status, support tickets, flags, rollback/status views.

## AI Mapping Is Core

AI Mapping is MVP-core for BYO-ERP. It is not a later optional feature.

The backend must implement an AI mapping orchestration boundary. Fake/manual
fallbacks are allowed for local development, CI, safety recovery, and provider
outages, but they do not replace the AI Mapping product path.

Allowed AI behavior:

- Propose mappings from imported source fields and sample rows to approved
  Zapna canonical target fields.
- Use read-only deterministic tools only: source schema descriptions, allowed
  target fields, UOM candidates, transform candidates, validator rules,
  historical approved mappings, and source lineage.
- Return structured proposal data: target field, transform, confidence,
  rationale code, conflicts, ignored fields, and review requirements.
- Help reviewers resolve ambiguity, but never auto-approve.

Forbidden AI behavior:

- No direct writes to catalog, listing, GST, price, MRP, stock, checkout, order,
  payment, refund, voucher, customer, address, staff, or ERP records.
- No live ERP access, web browsing, RAG over arbitrary tenant files, provider
  memory, side-effecting tools, or executable transforms.
- No provider fallback or provider calls outside the approved AI Gateway/cost
  guard path.

The active `erp_mapping_profile` approved and activated by a human is the source
of truth consumed by import/apply/reconciliation. AI output is untrusted proposal
data until deterministic validation and human activation complete.

## MVP Flow

1. Platform, auth, flags, audit, upload, jobs, and OpenAPI foundations exist.
2. Merchant/outlet is created with basic profile, location, hours, and QR.
3. Merchant/operator uploads CSV/XLSX POS/ERP export through safe upload.
4. Parser stages rows with source lineage and validation findings.
5. AI Mapping proposes field/UOM/category/price/stock/tax-hint mappings.
6. Reviewer edits, rejects, or approves the mapping profile.
7. Approved profile maps staged rows through deterministic validators.
8. Human-approved apply writes canonical catalog/listing/stock facts.
9. Search/browse projection exposes live-ish availability with freshness labels.
10. Customer discovers nearby stores, scans QR, and explicitly selects preferred
    store.
11. Operator/admin monitors import status, mapping issues, QR usage, catalog
    visibility, support cases, and rollback.

## Active MVP Specs

These specs remain active, but should be read through this merged MVP boundary
and rewritten smaller when touched:

| Spec | Active MVP role |
|---|---|
| V2-001 | Lean repo, CI, release, and generated-client foundation |
| V2-004 | Go API/RLS/OpenAPI/idempotency baseline |
| V2-010 | Customer app for discovery, QR, preferred store, catalog |
| V2-013 | Operator dashboard for BYO/catalog/support visibility |
| V2-014 | Geocoding/serviceability for discovery and QR eligibility |
| V2-017 | Merchant activation and reconciliation gate, trimmed |
| V2-018 | Catalog search projection, non-authoritative |
| V2-023 | Lean pilot launch checklist and rollback readiness |
| V2-024 | Canonical catalog/listing/stock model |
| V2-025 | Import validation, review, quarantine, and canonical apply |
| V2-026 | Auth, capability, and proportional step-up baseline |
| V2-029 | Upload service for import files and product images |
| V2-032 | BYO-ERP manual import foundation |
| V2-033 | CSV/XLSX/source adapter staging contract |
| V2-035 | AI Mapping pipeline; core BYO backend capability |
| V2-037 | BYO onboarding wizard |
| V2-048 | Feature flags and kill switches, no experiment platform |
| V2-050 | API versioning and generated client policy |
| V2-051 | Narrow outbox/event schema discipline |
| V2-052 | Lean audit and retention baseline |
| V2-064 | QR landing and explicit preferred-store suggestion |

## Merged Into MVP Specs

These specs are not deleted. Their useful MVP parts are merged into the active
set above, and their non-MVP sections are deferred.

| Spec | Merge target |
|---|---|
| V2-006 | V2-017 merchant onboarding checklist |
| V2-007 | V2-023 lean smoke/launch evidence |
| V2-011 | Auth/support notification stubs and pending feed |
| V2-021 | Tenant seed/provisioning handoff in V2-017/V2-030 |
| V2-022 | Provider boundary for V2-035 only; Magic List deferred |
| V2-030 | Minimal internal admin controls in V2-013/V2-026 |
| V2-036 | Report-only reconciliation in BYO lane |
| V2-041 | en-IN strings and future locale registry only |
| V2-042 | Local support ticketing; provider sync deferred |
| V2-043 | Shadow risk/rate-limit hooks for auth/QR/BYO abuse |
| V2-046 | Restricted SKU prevention-only guardrail |
| V2-049 | Simple provider spend caps for AI/SMS/maps |
| V2-054 | Backup/restore proof into V2-023; warm standby deferred |
| V2-055 | Later phone-change hardening under auth |
| V2-057 | Single-outlet spot count/approved adjustment only |
| V2-059 | Ambient substitution notes for future ordering; cold-chain deferred |
| V2-061 | Standard tenant export note; full export deferred |
| V2-062 | Keep `outlet_id` foundation; live multi-outlet routing deferred |

## Deferred Or Archived Specs

These specs remain in the repository but are not active MVP build scope.

| Spec | Status |
|---|---|
| V2-002 | Future native connector/bridge reference |
| V2-003 | Phase 2 ordering/reservation |
| V2-005 | Future realtime transport if polling is insufficient |
| V2-008 | Archived POSNext billing-session reference |
| V2-009 | Future store-edge/hardware gateway |
| V2-012 | Razorpay sandbox/test prepaid checkout; live customer money movement blocked by V2-012 production gates |
| V2-015 | Future rider app/logistics |
| V2-016 | Future picker app/fulfillment |
| V2-019 | Future third-party delivery provider integration |
| V2-020 | Tombstone; standalone Mailgun scope stays merged into V2-011 |
| V2-027 | Production DPDP erasure/export pipeline |
| V2-028 | Delivery promises, dispatch, scheduled delivery |
| V2-031 | Archived ONDC sandbox/seller-app scope |
| V2-034 | Future local ERP/POS agent transport |
| V2-038 | Returns/RTO/refund exceptions after paid delivery |
| V2-039 | Promotions/coupons/campaign engine |
| V2-040 | GST invoice PDF/IRP automation |
| V2-044 | Wallet/loyalty/stored value |
| V2-045 | Subscription/recurring orders |
| V2-047 | Reorder analytics/advisory hints |
| V2-053 | Customer data portability export |
| V2-056 | GST rate migration automation |
| V2-058 | Rider tipping |
| V2-060 | Surge pricing |
| V2-063 | Overnight prep/cold staging |
| V2-065 | Tally local-agent writeback exception lane |

## Support Docs

Keep support docs only when they prevent real risk: secrets, flags,
observability, open questions, permission matrix, release baseline, route
namespace, source references, step-up registry, template, and lightweight spec
creation governance.

Merge generated all-spec registries into lean baselines when touched:
capability, event, metric, migration, persona, smoke, and test evidence. The
generated V2 readiness checklist is not an active gate for MVP work.

Spec creation governance is allowed as spec hygiene. It must not become product
governance, runtime governance, or a reason to keep deferred specs active.
