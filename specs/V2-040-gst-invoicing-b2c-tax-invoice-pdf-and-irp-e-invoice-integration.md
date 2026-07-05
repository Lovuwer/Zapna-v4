spec_id: V2-040
title: GST Invoicing, B2C Tax Invoice PDF, and IRP E-Invoice Integration
contract_status: Implementation-only contract repaired; production not ready
production_enablement_status: Blocked by explicit legal, tax, IRP, privacy, rollout, and staffing gates
source_v2_spec: specs_v2/V2-040-gst-invoicing-b2c-tax-invoice-pdf-and-irp-e-invoice-integration.md
worker_source: blocked_unblock_work/V2-040
generated_at: 2026-06-13
repaired_at: 2026-06-15

# V2-040: GST Invoicing Resolved Contract

## Status

Implementation-only contract status: repaired for additive implementation, generated OpenAPI clients, deterministic event contracts, state machines, schema/RLS/idempotency, number allocation, invoice snapshot validation, B2C tax invoice/PDF dry-run, B2C dynamic QR artifact modeling, credit-note state modeling, fake and sandbox IRP adapters, exports, observability, support correction workflow, and tests.

Production enablement status: blocked. This spec is not production-ready. Production legal invoice issuance, customer-visible final invoice PDFs, GST credit-note issuance, e-invoice/IRP submission, B2C dynamic QR, tenant GST profile/AATO approval, HSN/rate-source ownership, CA/legal approval, retention/export approval, runbook staffing, and rollout sign-off stay blocked until the `BLOCKED DECISION` gates and production gate evidence records in this spec are closed.

Implementation must fail closed whenever legal/compliance gate evidence, identity step-up proof, provider proof, audit persistence, source snapshot proof, or DB commit proof is unavailable. No client, support tool, PDF renderer, analytics job, or QR scan may become the source of truth for GST, pricing, payment, inventory, order, preference, or invoice state.

## Owner

Payments and tax owner is accountable for implementation. Finance/legal owner, CA/tax advisor, catalog tax owner, commerce/pricing owner, payments owner, SRE, privacy/retention owner, support operations owner, and platform security owner approve production gates for their areas.

## Summary

V2-040 defines Zapna's GST invoicing contract for native storefront orders. It creates immutable tax document data, validates final tax snapshots, allocates invoice/CN/DN numbers safely, renders PDF artifacts, stores B2C/B2B/export document state, integrates with V2-038 refund/return events for credit notes, and provides fake/sandbox IRP adapter stubs.

The implementation default is conservative: ordinary B2C invoices do not go to IRP, legal PDFs are disabled until approved, composition tenants are blocked, HSN/rate source metadata is required, production IRP is locked, and credit-note issuance cannot reduce tax liability without finance/legal policy.

## Official Source Basis

The engineering contract is based on official sources accessed on 2026-06-13 and recorded in `research_notes.md`. Key source classes are:

- CGST Act section 31 for invoice timing.
- CGST Rule 46 for tax invoice particulars.
- CGST Rule 48 for IRN/e-invoice requirement for notified persons.
- Notification 10/2023 - Central Tax for INR 5 crore e-invoice threshold from 2023-08-01.
- e-Invoice portal and NIC e-invoice process docs for B2B/export IRP scope, IRN, signed invoice, QR, adapter routes, sandbox testing, and active e-way bill cancellation block.
- e-Invoice API Developer Portal for current sandbox API versions and Generate/Cancel IRN payloads.
- GSTN advisory dated 2025-03-27 for 30-day IRP reporting limit for AATO INR 10 crore and above from 2025-04-01.
- CBIC Circular 146/02/2021-GST for B2C dynamic payment QR and payment cross-reference behavior.
- CGST Act section 34 and CGST Rule 53 for credit/debit notes.
- CGST Act section 36 for record retention.
- CBIC/GST Council/GST portal rate and HSN sources for official-source evidence.
- GST Portal HSN/SAC search and GSTR-1 Table 12 guidance for buildable HSN precision metadata, including 4/6/8 digit candidates. These facilities are implementation evidence and validation aids; official notifications/source artifacts plus V2-056 approval records still win for normative tax behavior.

These sources do not constitute Zapna-specific legal approval. Official sources must be re-verified at implementation time and stored with access date, source URL, source hash, reviewer, and approval reference.

## Problem

The previous V2-040 contract correctly identified the risks but blocked all implementation on legal and external-platform readiness. That left the platform without a buildable data and state contract for invoice snapshots, PDF rendering, number allocation, credit-note reconciliation, B2B/export IRP payload staging, B2C QR integrity, support correction, and IRP sandbox work.

V2-040 separates buildable software contracts from production legal enablement. Implementation can proceed only where every live legal/tax side effect fails closed until approvals exist.

## Goals

- Define immutable GST document data for invoices, credit notes, and debit notes.
- Consume final tax snapshots from V2-039 and HSN/rate source snapshots from V2-024/V2-056.
- Define source-of-truth ownership, state precedence, legal combinations, APIs, events, permissions, audit, retention, rollback, monitoring, support visibility, and deterministic tests.
- Build B2C tax invoice/PDF data model and deterministic PDF artifact pipeline.
- Allocate invoice/CN/DN numbers without reuse, including failure, void, rollback, and manual correction cases.
- Model B2C dynamic payment QR separately from IRP signed QR with artifact hashing, verification labels, anti-forgery controls, and no preference/campaign state mutation.
- Model B2B/export recipient/export fields required to build IRP payloads from immutable snapshots.
- Implement credit-note states from V2-038 refund/return/RTO/adjustment events.
- Implement fake and sandbox IRP adapters with official schema/version fixtures.
- Keep production legal invoice, IRP, AATO/GST profile, HSN/rate source, retention/export, support-runbook, and CA/legal approval gated.

## Non-Goals

- GST return filing or GSTR automation.
- Tax advice or automated legal interpretation.
- Automated scraping of CBIC/GST Council/GST portal content.
- Composition-scheme bill-of-supply support.
- Ordinary B2C IRP submission under current defaults.
- E-way bill generation.
- BYO-ERP invoice delegation.
- Wallet, tips, surge, ONDC, or external ERP tax behavior.
- Retrospective correction campaigns for already numbered invoices without a separate legal correction plan and the correction-case workflow in this spec.
- AI/RAG/LLM interpretation of tax law, invoice applicability, customer eligibility, rate source truth, payment state, order state, or IRP response truth.

## Users and Personas

- Customer: sees invoice status and downloads an approved invoice PDF when available.
- Store operator: sees whether invoice/PDF/credit-note state blocks dispatch, refund close, or settlement, and sees remediation instructions for tenant-owned blockers.
- Tenant owner/finance: manages GST profile draft, requests exports, reviews invoice/CN status, and supplies evidence for production gates.
- Platform finance admin: reviews profile state, IRP failures, cancel/resubmit requests, exports, correction cases, and reconciliation mismatches.
- Support: reads invoice/credit-note state for verified cases and may open an escalation note; support cannot alter tax documents, allocate numbers, resubmit IRP, approve corrections, or download exports.
- System worker: issues documents from validated snapshots, renders PDFs, submits fake/sandbox/approved IRP jobs, processes credit-note events, reconciles, exports, and applies retention.
- Finance/legal/CA owner: approves production GST profile, document templates, rate-source policy, series policy, credit-note policy, correction policy, and rollout.

## Assumptions

- Zapna native storefront is server-authoritative for order, payment, pricing, catalog, return, and invoice state.
- V2-039 produces final tax snapshots and adjustment tax deltas; V2-040 validates and stores them.
- V2-024/V2-056 provide product tax profile, HSN mapping, official source documents, effective-dated rates, and approval states.
- V2-038 emits canonical refund/return/RTO/post-delivery adjustment events.
- V2-012 owns payment capture/refund ledgers and provider transaction facts.
- V2-029 owns immutable object storage and signed URLs.
- V2-048 flags default disabled and provide per-tenant rollback controls.
- V2-051 owns event registry mechanics; this spec defines the local V2-040 event payload stubs that must be registered there.
- V2-052 owns retention, legal hold, and erasure exception policy.
- V2-026 owns target-bound step-up tokens for protected actions.
- All persisted money is integer paise. Fractional quantities use exact decimal or base-unit integer representations.
- Client apps never compute GST, allocate numbers, render legal PDFs, call IRP, decide credit-note tax outcome, or mutate invoice state.

## Source of Truth and Write Boundaries

| Domain fact | Source of truth | V2-040 use | Write path | Read path | Audit and failure rule |
|---|---|---|---|---|---|
| Order supply lock | Canonical order lifecycle event | Required before invoice issue | V2-040 never writes order state except emitted invoice block/ready events | Internal worker reads event payload by id | Missing or replay-mismatched event fails with `gst_snapshot_mismatch`; no number allocation. |
| Pricing/tax totals | V2-039 frozen final tax snapshot | Validated and copied into immutable invoice snapshot | No recomputation by V2-040 | `final_tax_snapshot_id`, `pricing_snapshot_id`, hashes | Hash mismatch fails with `gst_snapshot_mismatch`; audit denial. |
| Product HSN/rate source | V2-024/V2-056 approved source snapshots | Required per taxable line | V2-040 stores references and hashes only | Source snapshot id/hash | Missing, expired, or unapproved source fails with `gst_rate_source_missing` or `hsn_unapproved`. Merchant ERP, stock-list, GST software, support, PDF, or client HSN values are raw evidence only and cannot issue a document. |
| Payment capture/refund | V2-012 payment/refund ledger | Payment cross-reference, refund reconciliation, QR payment proof | V2-040 never mutates payment ledger | Capture/refund ids and hashes | Mismatch blocks reconciliation and settlement close. |
| Return/refund/tax adjustment trigger | V2-038/V2-056 canonical adjustment event | Credit/debit note intake | V2-040 creates document only from canonical event | Event id/hash | Ad hoc support-entered lines are forbidden. |
| Tenant GST profile and series | V2-040 tables approved by finance/legal/CA gates | Profile, AATO, series, QR/IRP applicability | Owner draft, platform/finance approval, immutable versioning | Profile version id on document | Production issuance requires approved profile and gate evidence. |
| GST document state | V2-040 `gst_document` plus child tables | Authoritative invoice/CN/DN state | System workers and approved finance commands only | Customer/operator/admin APIs | State transitions must match canonical enum tables below. |
| PDF object | V2-029 object storage plus V2-040 artifact metadata | Immutable artifact and signed URL | PDF worker writes object; V2-040 writes metadata | Signed URL APIs | Hash mismatch keeps `pdf_state=failed` or `retry_scheduled`; old versions stay auditable. |
| B2C dynamic QR | V2-040 `gst_b2c_qr_artifact` generated from approved profile, invoice snapshot, and V2-012 payment facts | Payment QR artifact and verification page | QR worker writes artifact metadata and object refs | PDF render and QR verification API | QR never mutates customer preference, campaign attribution, serviceability, order, or payment state. |
| IRP response | Official/fake/sandbox adapter response stored in V2-040 attempt rows | IRN, AckNo, signed invoice/QR refs | IRP worker writes attempt rows only | Admin/operator APIs and PDF rerender | Production route locked without evidence; 4xx is terminal pending finance review. |
| Export and retention | V2-040 export rows plus V2-052 retention rules | Monthly manifest and legal hold | Export worker creates manifest only after gate proof | Finance signed URL | DSAR erasure uses retention exception workflow, not document deletion. |
| Events and analytics | V2-040 outbox payloads registered through V2-051 | Operational events and dashboards | Same transaction as source state mutation where possible | Consumers subscribe by schema version | Missing outbox write blocks state commit for legally significant transitions. |

State-changing writes require tenant id, actor type, actor id or worker id, authorization scope, idempotency key hash, source event id/hash or command id, pre-state, post-state, reason code, gate evidence refs where applicable, and immutable audit row. If audit cannot be persisted in the same transaction or atomic outbox boundary, the write fails closed.

## Dependencies

### Implementation Required Or Fakeable

| Dependency | Implementation use |
|---|---|
| V2-004 | API envelope, tenant context, RLS, idempotency, worker identity, pagination, stable errors. |
| V2-012 | Payment capture/refund facts and reconciliation fakes/staging adapters. |
| V2-024 | Product HSN, tax profile, MRP, UOM, pack, listing version, and catalog snapshot references. |
| V2-026 | Step-up and protected finance/admin actions. |
| V2-029 | PDF/export object references, immutable storage, signed URL issuance, download audit. |
| V2-038 | Canonical return/refund/RTO adjustment events for credit-note intake. |
| V2-039 | Final tax snapshot, discount allocation, pricing snapshot, and adjustment tax delta. |
| V2-048 | GST invoice/IRP/PDF/CN/export flags and rollback behavior. |
| V2-051 | Event schemas for invoice, credit note, IRP, export, retention, correction, and reconciliation events. |
| V2-052 | Retention, legal hold, and erasure exception policy. |
| V2-056 | Rate registry, source documents, rate changes, HSN/profile approvals, and reconsent/tax-date policy. |

### Production Gates

| Gate | Blocks | Required evidence record |
|---|---|---|
| Finance/legal/CA GST treatment | Production invoice/CN/DN issuance, customer final PDFs, tax liability adjustments, settlement close automation | `gst_production_gate_evidence` with legal memo ref, CA approver, approval date, source hash, scope, expiry/review date. |
| Tenant GST profile and AATO applicability | All production documents for that tenant | Approved `tenant_gst_profile_version`, GSTIN proof, AATO band proof, taxpayer regime proof, approver ids. |
| HSN/rate-source ownership | Issuance for listings without approved source snapshots | V2-056 source document refs, owner approval, effective dates, source hashes. |
| B2C dynamic QR legal/payment path | Production QR artifact rendering and scan verification page | Finance/legal approval for applicability, payment cross-reference policy, UPI/payment account refs, template labels. |
| IRP production access | Live IRP submit/cancel/resubmit and signed QR rendering | Approved `gst_irp_route_version` with access mode, credential ref, endpoint version, IP/GSP/ERP/ECO onboarding evidence, sandbox pass, rotation due date. |
| V2-038/V2-039/V2-056 production evidence | Live invoice/credit-note/return/rate-change paths | Contract test evidence and production data lineage checks for each dependency. |
| Retention/export/privacy approval | Monthly exports, long-lived access, DSAR exceptions | V2-052 retention class approval, purpose code, PII classification, export signer, retention exception template. |
| Support/admin runbook and staffing | Customer downloads, production IRP, credit-note production, correction workflow | Named on-call/finance queue, runbook version, escalation SLA, dry-run evidence, support training sign-off. |
| Rollout and rollback readiness | Any production tenant flag enablement | Gate checklist with owner sign-off, alert thresholds, kill-switch test, customer/merchant communication plan. |

## BLOCKED DECISION: Production Legal and Operational Gates

These decisions are unknowable from this spec alone. They do not block implementation-only work that remains behind disabled production flags, but they block production enablement and any customer-visible legal/tax side effect.

| Owner | Required decision | Engineering gate |
|---|---|---|
| Finance/legal owner and CA/tax advisor | GST/legal treatment for invoices, returns, refunds, credit notes, debit notes, exports, and customer PDF wording | Production document issue, customer final PDF, CN/DN, settlement close automation, and correction workflow stay disabled until approval evidence exists. |
| Tenant owner plus platform finance | Tenant regular/composition scope, GST profile ownership, AATO band, e-invoice applicability, and B2C dynamic QR applicability | Tenant flags cannot enable production issuance or QR until `tenant_gst_profile_version.status=approved_for_production`. |
| Catalog tax owner and finance/legal | HSN/GST-rate source ownership, approval cadence, and source evidence policy | Invoice issue fails before number allocation for lines without approved V2-024/V2-056 source snapshots. |
| Finance/legal owner and SRE | IRP production access route, credential type, IP/GSP/ERP/ECO onboarding path, rotation/revocation schedule, and live endpoint versions | `gst_irp_submission_enabled` cannot be true for production until `gst_irp_route_version.status=approved_for_production`. |
| Finance/legal owner | Invoice/CN/DN series format, financial-year policy, IRP-compatible length/characters, and void-number audit wording | Series stays `draft` or `approved_for_staging`; production number allocation blocked. |
| Privacy/retention owner and finance | Retention/export purpose, DSAR exception wording, legal-hold handling, and PII export scope | Export signed URLs and long-lived access blocked until V2-052 evidence exists. |
| Support operations owner and finance | Staffing model, escalation SLA, IRP/CN/reconciliation runbook, customer messaging, and merchant remediation ownership | Customer downloads, production IRP, production CN, and correction cases cannot enable until runbook evidence exists. |
| Product/legal owner | Future ordinary B2C IRP mandate response if rules change | Ordinary B2C remains `irp_not_applicable`; any change requires new gate evidence and tests. |

## User Journeys

1. B2C prepaid order reaches supply lock. System validates GST profile, final tax snapshot, HSN/rate source, payment capture, supply lock, and production/staging flags. It allocates an invoice number only after validation, creates immutable document rows, renders a PDF artifact, stores hashes, emits local V2-040 events, and keeps customer download disabled until production PDF gates pass.
2. Ordinary B2C invoice evaluates IRP applicability. The document becomes `irp_not_applicable`; it does not call IRP. Dynamic payment QR is evaluated separately from IRP and can render only as a payment artifact with labels and hash proof.
3. IRP-applicable B2B/export document in staging. System creates payload from invoice snapshot plus recipient/export snapshot rows, calls fake or sandbox adapter, stores AckNo, AckDt, IRN, signed invoice reference, signed QR reference, response hash, and re-renders the staging PDF with IRP fields.
4. Return or partial refund after invoice numbering. V2-038 emits a canonical adjustment event. V2-040 verifies original invoice and tax delta, allocates a credit-note number when allowed, renders/stores CN artifact, submits to IRP only if applicable and gated, emits state events, and blocks refund/settlement close until terminal tax state.
5. IRN cancellation request. Authorized finance user requests cancellation with target-bound step-up and reason. System blocks if outside time limit, active e-way bill exists, document is not IRP-submitted, downstream legal state forbids cancellation, or gate evidence is missing.
6. Tenant finance requests monthly export. System builds a manifest with document metadata, PDF references, IRP state, CN/DN links, hashes, retention metadata, data classification, purpose code, and signed URL audit. Signed URL delivery remains gated by V2-029/V2-052 controls.
7. Correction case. Support or operator can surface a case-bound issue. Only platform finance or tenant finance with step-up can propose a correction path, and only finance/legal/CA approvals can allow cancellation, CN/DN, PDF supersession, reconciliation override, or notification. Number reuse is forbidden.

## Functional Requirements

### Scope and Defaults

- FR-040-001: All production entry flags default disabled.
- FR-040-002: Implementation may run in `fake`, `fixture`, and `sandbox` modes, but production legal side effects remain blocked by gates.
- FR-040-003: Ordinary B2C documents are `irp_not_applicable`.
- FR-040-004: B2C dynamic QR and IRP signed QR are separate artifacts and states.
- FR-040-005: Composition-scheme tenants fail with `composition_bill_of_supply_not_supported`.
- FR-040-006: Offline POS cannot allocate final GST invoice numbers. Offline receipts are provisional until reconnect and approval.
- FR-040-007: Every state mutation must persist audit and outbox records atomically with the state row or fail closed.
- FR-040-008: No state mutation may depend on analytics events, PDF text extraction, client-computed totals, live catalog rates, QR scans, or support-entered tax values.

### Tenant GST Profile

- FR-040-010: `tenant_gst_profile_version` is required before production document issuance.
- FR-040-011: Profile fields include tenant id, GSTIN, legal name, trade name, principal address, outlet address if applicable, state code, tax regime, AATO band, e-invoice applicability, B2C dynamic QR applicability, HSN digit policy, IRP access mode, invoice/CN/DN series policy, evidence references, approval status, approver ids, effective dates, and profile hash.
- FR-040-012: Production issuance requires profile status `approved_for_production`.
- FR-040-013: Profile changes are versioned. Issued documents reference the profile version used and are not mutated by later profile changes.
- FR-040-014: AATO unknown, GSTIN invalid, state code mismatch, tax regime unsupported, or missing legal approval fails before number allocation.
- FR-040-015: Profile approval is a protected action requiring target-bound step-up, reason, approver role, evidence refs, and immutable audit.

### Snapshot and HSN/Rate Validation

- FR-040-020: Invoice issuance consumes `final_tax_snapshot_id` from V2-039 after supply lock.
- FR-040-021: Required snapshot facts include order id, supply lock event id, pricing snapshot id, line ids, product tax profile version, HSN, quantity/UOM, unit price, discount allocation, taxable value, CGST/SGST/IGST/cess amounts, place-of-supply, rate source references, payment capture state, and total hash.
- FR-040-022: V2-040 never recalculates GST from live catalog, search, client, PDF, analytics, support, or QR data.
- FR-040-023: Every taxable line stores `hsn_code`, `hsn_digits`, `product_tax_profile_version`, `gst_rate_basis_id`, `source_document_id`, `rate_source_url`, `rate_notification_ref`, `rate_effective_from`, `rate_effective_to`, `source_snapshot_hash`, and component rates in basis points.
- FR-040-024: Missing, expired, unapproved, or mismatched HSN/rate source metadata returns `gst_rate_source_missing`, `hsn_unapproved`, or `gst_snapshot_mismatch` before number allocation.
- FR-040-025: Unit-based or non-percentage cess is blocked unless V2-056 and finance/legal approve the extended model.
- FR-040-026: V2-040 may store raw HSN/GST evidence refs from V2-039/V2-056 for diagnostics, but document issue uses only approved normalized HSN, approved product tax profile version, official source document/ref, effective interval, and source hash returned by V2-056.
- FR-040-027: Shorter HSN codes are accepted only as `hsn_digits` metadata on approved profiles or as non-issuing review evidence. If the final snapshot contains a low-precision, ambiguous, or candidate-only HSN state, invoice/CN/DN number allocation fails before consuming a number.
- FR-040-028: If merchant/ERP/stock-list/GST-export rate hints conflict with the official-source-backed profile, V2-040 records the conflict code and blocks issuance with remediation to V2-056 review; it must not silently prefer merchant data.

### Numbering

- FR-040-030: Document series are scoped by tenant, financial year, document type, and configured series key.
- FR-040-031: Document type values are `invoice`, `credit_note`, and `debit_note`.
- FR-040-032: Any series that can reach IRP must produce document numbers no longer than 16 characters and matching IRP-compatible characters.
- FR-040-033: Allocation uses serial database locking or equivalent atomic sequence semantics.
- FR-040-034: A consumed number maps to exactly one document or one immutable void allocation audit row.
- FR-040-035: Numbers are not reused after PDF failure, IRP rejection, cancellation, void, rollback, or manual repair.
- FR-040-036: Number allocation occurs only after profile and snapshot validation.
- FR-040-037: Financial year is derived from `document_date_ist` in Asia/Kolkata. The financial year starts at 00:00:00 IST on April 1 and ends at 23:59:59.999 IST on March 31. The allocator stores the derived year inside the same transaction as the number allocation. Test fixtures must prove 2026-03-31T23:59:59.999+05:30 maps to FY 2025-26 and 2026-04-01T00:00:00.000+05:30 maps to FY 2026-27.

### PDF Artifacts

- FR-040-040: PDF renderer input is deterministic canonical JSON with a stored SHA-256 hash.
- FR-040-041: PDF generation is server-side only, with embedded fonts, no external network assets, no user-provided HTML execution, escaped fields, and immutable object references.
- FR-040-042: PDF artifact stores object key/reference, object version, render input hash, template version, approval mode, SHA-256 hash, byte size, render worker version, retention class, and visual fixture id.
- FR-040-043: Staging/internal PDFs must be marked non-production unless final legal template gates pass.
- FR-040-044: Customer downloads require approved production template, approved tenant profile, signed URL audit, `status` in a downloadable state, and `gst_invoice_customer_download_enabled=true`.
- FR-040-045: Regenerating a PDF after IRP success, QR refresh, correction notice, or template supersession creates a new object version; old versions remain auditable and non-public unless still legally valid for customer access.

### B2C Invoice Fields

- FR-040-050: B2C invoice data model includes supplier legal/trade name, GSTIN, address, state code, invoice number/date, order id, place of supply, customer name/address where collected or required, item description, HSN, quantity/UOM, unit price, discount, taxable value, CGST/SGST/IGST/cess split, round-off, grand total, payment reference, B2C QR reference when approved, and CN/cancellation references.
- FR-040-051: If the customer is unregistered and the value/address conditions require recipient state/address details, the final PDF must include them or issuance fails.
- FR-040-052: Payment reference fields must support provider transaction id, payment date/time, amount, mode, and capture id from V2-012.

### B2B/Export IRP Payload Source Fields

- FR-040-055: B2B/export IRP staging is in scope only for fake/sandbox until production gates pass.
- FR-040-056: B2B/export payloads must be generated from `gst_invoice_snapshot`, `gst_document_party_snapshot`, `gst_document_export_detail`, and document lines, never from PDF fields or user-entered correction text.
- FR-040-057: B2B documents require recipient GSTIN, legal/trade name, billing address, state code, place of supply, recipient type, and source snapshot hash.
- FR-040-058: Export documents require export type, country code, port code where applicable, shipping bill reference where applicable, LUT/bond or tax payment indicator, currency, foreign amount where captured, place of supply, and source snapshot hash.
- FR-040-059: Missing or invalid B2B/export fields return `irp_payload_source_missing` before any IRP attempt row is submitted. Failed validation stores a terminal attempt with no blind retry.

### B2C Dynamic QR

- FR-040-060: Dynamic QR applicability is tenant-profile-driven and production-gated.
- FR-040-061: Default `b2c_qr_state` is `not_applicable`.
- FR-040-062: For approved applicable prepaid invoices, payment cross-reference may satisfy the configured path only when finance/legal approval exists.
- FR-040-063: For approved applicable pay-after-invoice flows, dynamic payment QR payload must include approved supplier/payment information, invoice number/date, value, GST breakup, and verification URL.
- FR-040-064: Dynamic QR must never be confused with IRP signed QR.
- FR-040-065: B2C QR payload source of truth is the immutable invoice snapshot plus approved tenant payment profile plus V2-012 payment/capture facts. QR scans cannot mutate invoice, order, payment, preferred store, campaign attribution, or merchant state.
- FR-040-066: QR artifact storage includes canonical payload JSON ref/hash, rendered QR object ref/hash, label text key, verification URL, profile version, payment account ref, generated_at, generator version, signature, and verification state.
- FR-040-067: PDF labels must distinguish payment QR from IRP signed QR using approved localization keys. Staging artifacts must include a non-production watermark.
- FR-040-068: Scan verification page displays tenant, invoice number, amount, date, and QR artifact hash status before external payment handoff; it offers no preference changes, attribution consent, store selection, or silent account mutation.
- FR-040-069: QR anti-forgery controls require signed verification URL, payload hash comparison, tenant/payment-account status check, suspended-tenant block, expired/superseded artifact block, and aggregate-only scan metrics.

### IRP Applicability and Adapter

- FR-040-070: IRP submission requires `gst_irp_submission_enabled=true`, approved tenant profile, approved production IRP route, applicable transaction class, eligible document type, non-exempt taxpayer, active credential reference, and final snapshot.
- FR-040-071: Eligible document types are modeled as `INV`, `CRN`, and `DBN` for adapter payloads, but production eligibility depends on legal profile.
- FR-040-072: Ordinary B2C invoices are blocked from IRP with `irp_not_applicable`.
- FR-040-073: Adapter payload is generated from invoice snapshot, party/export snapshot rows, and document lines, not PDF fields.
- FR-040-074: On IRP success, store IRN, AckNo, AckDt, signed invoice object reference, signed QR object reference, response hash, IRP id, endpoint version, schema version, and status.
- FR-040-075: Network/5xx/rate-limit errors retry with exponential backoff, jitter, max attempt count, and deadline guards. Validation 4xx errors are terminal until finance review.
- FR-040-076: For AATO INR 10 crore and above, create deadline risk alerts well before the 30-day IRP reporting limit.
- FR-040-077: Production adapter mode is impossible unless environment, flag, credentials, profile, route version, source evidence, and gate records all pass.
- FR-040-078: Credential rotation or revocation moves route state to `production_locked`, blocks new IRP submissions, allows read-only status and approved cancellation/recovery according to runbook, and emits `gst.irp.route_state_changed.v1`.

### Credit Notes, Debit Notes, Refunds, and Reversals

- FR-040-080: Credit-note intake requires canonical V2-038 return/refund/RTO event, V2-056 tax adjustment event, or post-supply cancellation event.
- FR-040-081: Required input includes original invoice id, original line ids, adjustment event id, refund intent id when money is due, line quantity, taxable value delta, GST component delta, discount allocation delta, reason, inventory outcome if relevant, and event hash.
- FR-040-082: Credit note values are stored positive in the document and linked to original invoice lines.
- FR-040-083: Ordinary B2C credit notes do not call IRP by default.
- FR-040-084: IRP-applicable credit notes use `CRN` only after production IRP gates pass.
- FR-040-085: Credit-note state must be visible to V2-038 and V2-012 so refund/settlement close cannot complete while tax state is unresolved.
- FR-040-086: Allowed close states for taxable refund reconciliation are `credit_note_issued`, `credit_note_not_required`, or `finance_accepted_not_applicable` with audited reason.
- FR-040-087: Debit notes are modeled for future approved adjustment flows but cannot be produced in production until finance/legal gate evidence exists.
- FR-040-088: Reversal behavior uses legal cancellation, CN/DN, or correction-case outcome. Deleting or reusing a numbered invoice is forbidden.

### Reconciliation

- FR-040-090: Every terminal order with invoice activity gets `gst_document_reconciliation_snapshot`.
- FR-040-091: Reconciliation compares final tax snapshot, issued document totals, credit/debit notes, V2-012 captures/refunds, V2-038 adjustment events, inventory outcome, settlement/revenue facts, PDF artifact hash, IRP state where applicable, and correction-case outcomes.
- FR-040-092: Mismatch blocks settlement close and creates finance task.
- FR-040-093: Reconciliation snapshots are immutable evidence rows.

### Retention and Exports

- FR-040-100: GST document, line, party snapshot, export detail, invoice snapshot, PDF artifact, QR artifact, IRP attempt, signed payload reference, export manifest, correction case, audit, and reconciliation rows carry V2-052 retention classes.
- FR-040-101: Retention defaults to at least 72 months from annual-return due date and extends for legal hold/proceeding/investigation cases.
- FR-040-102: Monthly export includes document index CSV, PDF references, CN/DN links, party/export metadata, IRP state, QR state, hashes, manifest, retention class, purpose code, and access audit.
- FR-040-103: Customer PII in export requires approved purpose/reason and retention handling.
- FR-040-104: DSAR erasure requests on retained GST documents produce a retention-exception response with legal basis, expiry/review date, restricted-access marker, and audit row. The retained legal document is not deleted while retention or legal hold applies.

## Data Model

All tenant-scoped tables have RLS, immutable audit, created/updated metadata, retention class, and idempotency linkage where mutating. All enum values are defined in `Canonical State and Enum Appendix`.

| Entity | Required fields |
|---|---|
| `tenant_gst_profile_version` | `id`, `tenant_id`, `version`, `status`, `gstin`, `legal_name`, `trade_name`, `principal_address`, `outlet_address`, `state_code`, `tax_regime`, `aato_band`, `einvoice_applicability`, `b2c_dynamic_qr_applicability`, `hsn_digit_policy`, `irp_access_mode`, `series_policy_id`, `payment_qr_profile_ref`, `evidence_refs`, `approved_by`, `approved_at`, `approval_ref`, `profile_hash`, `effective_from`, `effective_to` |
| `gst_document_series` | `id`, `tenant_id`, `financial_year`, `document_type`, `series_key`, `prefix`, `next_number`, `format_pattern`, `max_length`, `status`, `approval_ref`, `lock_version`, `approved_for_irp`, `timezone` |
| `gst_document_number_allocation` | `id`, `tenant_id`, `series_id`, `financial_year`, `document_type`, `document_number`, `state`, `document_id`, `void_reason`, `idempotency_key_hash`, `allocated_at`, `allocated_by_worker`, `audit_id` |
| `gst_document` | `id`, `tenant_id`, `order_id`, `document_type`, `adapter_doc_type`, `supply_type`, `transaction_type`, `status`, `profile_version_id`, `series_id`, `number_allocation_id`, `document_number`, `document_date_ist`, `financial_year`, `supply_lock_event_id`, `pricing_snapshot_id`, `final_tax_snapshot_id`, `snapshot_hash`, `original_invoice_id`, `pdf_state`, `irp_state`, `b2c_qr_state`, `reconciliation_state`, `correction_state`, `totals_hash`, `latest_audit_id` |
| `gst_document_line` | `id`, `tenant_id`, `document_id`, `order_item_id`, `line_snapshot_id`, `description`, `hsn_code`, `hsn_digits`, `product_tax_profile_version`, `quantity`, `uom`, `unit_price_paise`, `discount_paise`, `taxable_value_paise`, `cgst_bps`, `sgst_bps`, `igst_bps`, `cess_bps`, `cgst_paise`, `sgst_paise`, `igst_paise`, `cess_paise`, `rate_source_url`, `rate_notification_ref`, `source_document_id`, `official_source_ref`, `rate_effective_from`, `rate_effective_to`, `source_snapshot_hash`, `raw_hsn_evidence_ref`, `source_conflict_state`, `original_invoice_line_id` |
| `gst_document_party_snapshot` | `id`, `tenant_id`, `document_id`, `party_role`, `recipient_type`, `gstin`, `legal_name`, `trade_name`, `address_line_1`, `address_line_2`, `city`, `district`, `state_code`, `postal_code`, `country_code`, `place_of_supply_state_code`, `contact_email_hash`, `contact_phone_hash`, `source_snapshot_hash`, `pii_classification` |
| `gst_document_export_detail` | `id`, `tenant_id`, `document_id`, `export_type`, `country_code`, `port_code`, `shipping_bill_no`, `shipping_bill_date`, `lut_bond_ref`, `with_payment_of_tax`, `currency_code`, `foreign_amount_minor`, `place_of_supply_state_code`, `igst_payment_status`, `source_snapshot_hash` |
| `gst_invoice_snapshot` | `id`, `tenant_id`, `document_id`, `canonical_json_ref`, `canonical_hash`, `input_hashes`, `schema_version`, `fixture`, `created_at` |
| `gst_pdf_artifact` | `id`, `tenant_id`, `document_id`, `pdf_version`, `object_ref`, `object_version`, `render_input_hash`, `template_version`, `template_approval_status`, `sha256`, `byte_size`, `render_state`, `visual_fixture_id`, `retention_class` |
| `gst_b2c_qr_artifact` | `id`, `tenant_id`, `document_id`, `qr_version`, `state`, `payload_schema_version`, `payload_json_ref`, `payload_hash`, `qr_image_ref`, `qr_image_hash`, `verification_url`, `verification_signature`, `label_text_key`, `payment_account_ref`, `profile_version_id`, `amount_paise`, `currency`, `source_hashes`, `generator_version`, `superseded_by`, `retention_class` |
| `gst_irp_attempt` | `id`, `tenant_id`, `document_id`, `adapter_mode`, `adapter_doc_type`, `irp_route_version_id`, `irp_id`, `endpoint_version`, `schema_version`, `request_hash`, `response_hash`, `state`, `irn`, `ack_no`, `ack_dt`, `signed_invoice_ref`, `signed_qr_ref`, `error_code`, `error_message_key`, `retry_class`, `deadline_at`, `attempt_no`, `review_case_id` |
| `gst_irp_route_version` | `id`, `tenant_id`, `status`, `access_mode`, `credential_ref`, `endpoint_version`, `schema_versions`, `ip_allowlist_ref`, `gsp_erp_eco_onboarding_ref`, `sandbox_evidence_ref`, `approved_by`, `approved_at`, `rotation_due_at`, `revoked_at`, `revocation_reason`, `audit_id` |
| `gst_document_reconciliation_snapshot` | `id`, `tenant_id`, `order_id`, `document_id`, `capture_total_paise`, `refund_total_paise`, `invoice_total_paise`, `credit_note_total_paise`, `tax_total_paise`, `inventory_outcome_hash`, `settlement_hash`, `pdf_hash`, `irp_state`, `correction_case_id`, `mismatch_codes`, `state`, `generated_at` |
| `gst_invoice_export_job` | `id`, `tenant_id`, `scope_hash`, `month`, `year`, `status`, `manifest_ref`, `manifest_hash`, `requested_by`, `reason`, `purpose_code`, `pii_included`, `signed_url_audit_id`, `expires_at` |
| `gst_manual_correction_case` | `id`, `tenant_id`, `document_id`, `order_id`, `opened_by`, `opened_actor_type`, `case_status`, `reason_code`, `description_ref`, `proposed_path`, `legal_approval_ref`, `finance_approval_ref`, `ca_approval_ref`, `customer_notification_state`, `merchant_notification_state`, `replacement_document_id`, `audit_id`, `created_at`, `closed_at` |
| `gst_production_gate_evidence` | `id`, `tenant_id`, `gate_type`, `scope_type`, `scope_id`, `owner_role`, `approver_id`, `approval_status`, `evidence_ref`, `source_url`, `accessed_at`, `source_hash`, `approved_at`, `expires_at`, `revoked_at`, `revocation_reason`, `audit_id` |
| `gst_document_audit_log` | `id`, `tenant_id`, `document_id`, `actor_type`, `actor_id`, `scope`, `action`, `source_event_id`, `idempotency_key_hash`, `pre_state_hash`, `post_state_hash`, `reason_code`, `gate_evidence_refs`, `request_id`, `created_at` |

## API Contract

All routes use the V2-004 tenant envelope, stable error envelope, generated OpenAPI clients, object-level authorization, RLS, and immutable audit. Mutations require an opaque `Idempotency-Key` request header. V2-004 stores the shared `idempotency_record (tenant_id, scope, key)` and server canonical `request_hash`; same key plus different canonical request returns 409 `idempotency.key_reuse`.

### Common Schemas

`MoneyPaise` is signed integer paise. `HashRef` is `{ "algorithm": "sha256", "value": "hex" }`. All ids are opaque strings. All timestamps are RFC3339 with offset.

`ErrorEnvelope` fields: `request_id`, `error_code`, `message_key`, `field`, `retryable`, `audit_id`.

`DocumentStateSummary` fields: `invoice_id`, `document_type`, `document_number`, `status`, `pdf_state`, `irp_state`, `b2c_qr_state`, `reconciliation_state`, `correction_state`, `customer_download_allowed`, `blocking_error_codes`, `latest_audit_id`.

### Routes, Schemas, Authorization, and Errors

| Method and path | Auth scope | Idempotency | Request schema | Response schema | Route-specific errors |
|---|---|---|---|---|---|
| `POST /v1/internal/gst-invoices/from-supply-lock` | `system:gsti.issue` worker only | Required opaque `Idempotency-Key`; V2-004 scope `gst.invoice.issue` | `IssueInvoiceRequest`: `tenant_id`, `order_id`, `supply_lock_event_id`, `final_tax_snapshot_id`, `pricing_snapshot_id`, `profile_version_id`, `source_event_hash`, `document_date_ist`, `mode` | `201 IssueInvoiceResponse`: `DocumentStateSummary`, `number_allocation_id`, `events_emitted` | `feature_disabled`, `gst_profile_not_ready`, `gst_profile_not_approved`, `gstin_invalid`, `aato_unknown`, `unsupported_tax_regime`, `composition_bill_of_supply_not_supported`, `gst_snapshot_mismatch`, `gst_rate_source_missing`, `hsn_unapproved`, `invoice_series_not_approved`, `document_number_exhausted`, `document_number_not_irp_compatible`, `idempotency.key_reuse` |
| `GET /v1/orders/{order_id}/invoice` | `customer:invoice.read.own`, `operator:invoice.read.tenant`, `support:invoice.read.case` | None | Path `order_id`; query `include_download_url=false|true` | `200 CustomerInvoiceResponse`: customer-safe `DocumentStateSummary`, `pdf_download_url` when allowed, `download_expires_at`, `customer_message_key`, CN/correction refs | `invoice_not_ready`, `pdf_not_ready`, `pdf_template_not_approved`, `retention_policy_block`, `feature_disabled`; cross-tenant/no access returns no-existence-leak 404 or 403 per V2-004 |
| `GET /v1/invoices/{invoice_id}` | `customer:invoice.read.own`, `operator:invoice.read.tenant`, `finance:invoice.read`, `support:invoice.read.case` | None | Path `invoice_id`; query `view=customer|operator|finance` | `200 InvoiceDetailResponse`: scoped document metadata, line summaries, PDF artifact refs, IRP attempt summary, QR artifact summary, CN/DN links, reconciliation state, correction cases | `invoice_not_ready`, `retention_policy_block`, `feature_disabled`; no-existence-leak access denial |
| `POST /v1/internal/gst-credit-notes/from-adjustment` | `system:gsti.credit_note.issue` worker only | Required opaque `Idempotency-Key`; V2-004 scope `gst.credit_note.issue` | `IssueCreditNoteRequest`: `tenant_id`, `adjustment_event_id`, `original_invoice_id`, `refund_intent_id`, `adjustment_snapshot_ref`, `adjustment_hash`, `reason_code`, `mode` | `201 CreditNoteResponse`: `DocumentStateSummary`, `original_invoice_id`, `refund_reconciliation_state`, `events_emitted` | `feature_disabled`, `credit_note_required`, `credit_note_not_allowed`, `refund_ledger_mismatch`, `gst_snapshot_mismatch`, `invoice_series_not_approved`, `document_number_exhausted`, `idempotency.key_reuse` |
| `POST /v1/operator/invoices/{invoice_id}/irp/resubmit` | `finance:irp.resubmit` with V2-026 step-up | Required opaque `Idempotency-Key`; V2-004 scope `gst.irp.resubmit` | `IrpResubmitRequest`: `review_case_id`, `reason_code`, `target_schema_version`, `step_up_token`, `expected_attempt_state` | `202 IrpActionResponse`: `document_id`, `attempt_id`, `irp_state`, `retry_after`, `events_emitted` | `irp_not_applicable`, `irp_production_locked`, `irp_validation_rejected`, `irp_reporting_window_expired`, `irp_deadline_risk`, `idempotency.key_reuse`, `feature_disabled` |
| `POST /v1/operator/invoices/{invoice_id}/irp/cancel` | `finance:irp.cancel` with V2-026 step-up | Required opaque `Idempotency-Key`; V2-004 scope `gst.irp.cancel` | `IrpCancelRequest`: `reason_code`, `reason_text`, `eway_bill_check_ref`, `step_up_token`, `legal_approval_ref`, `expected_irp_state` | `202 IrpActionResponse`: `document_id`, `attempt_id`, `irp_state`, `cancel_state`, `events_emitted` | `irp_not_applicable`, `irp_cancel_window_closed`, `active_eway_bill_block`, `irp_production_locked`, `retention_policy_block`, `feature_disabled` |
| `POST /v1/operator/invoices/export` | `finance:invoice.export` or `platform_finance:invoice.export` with step-up | Required opaque `Idempotency-Key`; V2-004 scope `gst.invoice.export` | `ExportRequest`: `tenant_id`, `year`, `month`, `scope`, `include_pii`, `purpose_code`, `reason`, `step_up_token`, `retention_gate_evidence_id` | `202 ExportResponse`: `export_job_id`, `status`, `manifest_hash`, `estimated_ready_at` | `retention_policy_block`, `gst_profile_not_approved`, `feature_disabled`, `idempotency.key_reuse` |
| `PUT /v1/owner/gst-profile` | `owner:gsti.profile.write` with step-up | Required opaque `Idempotency-Key`; V2-004 scope `gst.profile.upsert` | `GstProfileUpsertRequest`: profile fields from data model, `evidence_refs`, `reason`, `step_up_token` | `200 GstProfileResponse`: `profile_version_id`, `status`, `profile_hash`, `blocking_error_codes` | `gstin_invalid`, `aato_unknown`, `unsupported_tax_regime`, `composition_bill_of_supply_not_supported`, `idempotency.key_reuse`, `feature_disabled` |
| `GET /v1/operator/gst-profile` | `owner:gsti.profile.read`, `finance:gsti.profile.read`, `platform_finance:gsti.profile.read` | None | Query `tenant_id`, optional `include_gate_evidence` | `200 GstProfileResponse`: profile status, blockers, evidence refs, review state | `gst_profile_not_ready`, `retention_policy_block`, no-existence-leak access denial |
| `POST /v1/operator/invoices/{invoice_id}/correction-cases` | `operator:invoice.case.open`, `support:invoice.case.open`, or `finance:invoice.correction.propose` | Required opaque `Idempotency-Key`; V2-004 scope `gst.correction_case.open` | `CorrectionCaseOpenRequest`: `reason_code`, `description_ref`, `source_observation`, `proposed_path` optional, `case_id` optional | `201 CorrectionCaseResponse`: `case_id`, `case_status`, `allowed_next_actions`, `events_emitted` | `invoice_not_ready`, `retention_policy_block`, `credit_note_not_allowed`, `feature_disabled`, `idempotency.key_reuse` |
| `POST /v1/operator/invoices/correction-cases/{case_id}/approve` | `finance:invoice.correction.approve` plus legal/CA approval when required and V2-026 step-up | Required opaque `Idempotency-Key`; V2-004 scope `gst.correction_case.approve` | `CorrectionCaseApproveRequest`: `approved_path`, `finance_approval_ref`, `legal_approval_ref`, `ca_approval_ref`, `customer_message_key`, `merchant_message_key`, `step_up_token` | `202 CorrectionCaseResponse`: `case_id`, `case_status`, `replacement_document_id`, `customer_notification_state`, `events_emitted` | `credit_note_not_allowed`, `irp_cancel_window_closed`, `retention_policy_block`, `gst_snapshot_mismatch`, `feature_disabled`, `idempotency.key_reuse` |

### B2B/Export IRP Payload Stub

`IrpPayloadSource` fields generated from immutable rows:

- Header: `tenant_id`, `document_id`, `adapter_doc_type` (`INV`, `CRN`, `DBN`), `document_number`, `document_date_ist`, `transaction_type`, `supply_type`, `schema_version`.
- Supplier: profile GSTIN, legal name, address, state code, profile hash.
- Recipient: `recipient_type`, GSTIN where required, legal/trade name, billing address, state code, country code, place-of-supply state code, party snapshot hash.
- Export: export type, country code, port code, shipping bill ref where applicable, LUT/bond ref, tax payment indicator, currency, amount, export snapshot hash.
- Lines: HSN, quantity/UOM, taxable values, GST component amounts/rates, rate source hash.
- Totals: taxable total, CGST/SGST/IGST/cess totals, round-off, grand total, snapshot hash.

Missing required fields produce `irp_payload_source_missing` and no adapter call.

## Event and Analytics Contract

Events are written to the V2-040 outbox in the same transaction as the source state mutation where possible and registered in V2-051. Consumers must de-duplicate on `event_id`; HTTP replay and conflicting replay decisions remain owned by V2-004 `Idempotency-Key` and the shared `idempotency_record`. Payloads may carry only `idempotency_key_hash` or `idempotency_record_ref_hash` for audit correlation, never the raw key. Payloads must not include raw customer phone, email, full address, IRP credentials, signed invoice payloads, signed QR payloads, or object bytes.

Common event fields: `event_id`, `event_name`, `event_version`, `tenant_id`, `document_id`, `order_id`, `document_type`, `document_number_hash`, `source_state`, `target_state`, `source_event_id`, `idempotency_record_ref_hash`, `occurred_at`, `actor_type`, `actor_id_hash`, `privacy_classification`, `audit_id`.

| Event | Producer | Consumers | Additional payload fields | Ordering and replay | Privacy |
|---|---|---|---|---|---|
| `gst.invoice.issue_blocked.v1` | Issue worker | Order ops, operator UI, analytics, support case view | `blocking_error_codes`, `gate_type`, `profile_version_id`, `snapshot_hash` | Key `tenant_id:order_id`; replay updates same blocked state | Internal, no customer PII. |
| `gst.invoice.issued.v1` | Issue worker | Order, PDF worker, reconciliation, analytics | `final_tax_snapshot_id`, `number_allocation_id`, `totals_hash`, `financial_year` | Key `tenant_id:document_id`; duplicate ignored | Internal financial. |
| `gst.invoice.pdf_state_changed.v1` | PDF worker | Customer/order UI, operator UI, analytics | `pdf_state`, `pdf_version`, `template_version`, `artifact_hash`, `customer_download_allowed` | Key `tenant_id:document_id:pdf_version`; higher version wins | Object refs redacted from analytics. |
| `gst.invoice.downloaded.v1` | Signed URL/download service | Analytics, audit review | `signed_url_audit_id`, `viewer_actor_type`, `document_view`, `download_result` | Key `tenant_id:document_id:signed_url_audit_id` | Pseudonymous actor only. |
| `gst.b2c_qr_state_changed.v1` | QR worker | PDF worker, customer UI, analytics, security monitor | `b2c_qr_state`, `qr_version`, `payload_hash`, `label_text_key`, `verification_result` | Key `tenant_id:document_id:qr_version` | No raw QR payload in event. |
| `gst.irp.state_changed.v1` | IRP worker or finance command | Finance UI, PDF worker, reconciliation, alerts | `irp_state`, `attempt_id`, `adapter_mode`, `endpoint_version`, `schema_version`, `error_code`, `deadline_at` | Key `tenant_id:document_id:attempt_id`; terminal states immutable | Signed payload refs excluded. |
| `gst.credit_note.required.v1` | Reconciliation or adjustment worker | V2-038, V2-012, finance UI, analytics | `adjustment_event_id`, `original_invoice_id`, `reason_code`, `tax_delta_hash` | Key `tenant_id:adjustment_event_id` | Internal financial. |
| `gst.credit_note.issued.v1` | Credit-note worker | V2-038, V2-012, finance UI, reconciliation, analytics | `credit_note_id`, `original_invoice_id`, `refund_intent_id`, `totals_hash` | Key `tenant_id:credit_note_id` | Internal financial. |
| `gst.invoice.reconciliation_mismatch.v1` | Reconciliation worker | Settlement, finance UI, alerts, support case view | `mismatch_codes`, `capture_total_paise`, `refund_total_paise`, `invoice_total_paise`, `credit_note_total_paise` | Key `tenant_id:order_id:reconcile` | Internal financial, amount fields allowed. |
| `gst.invoice.export_completed.v1` | Export worker | Finance UI, audit, analytics | `export_job_id`, `year`, `month`, `scope_hash`, `manifest_hash`, `pii_included`, `purpose_code` | Key `tenant_id:export_job_id` | No manifest URL in analytics. |
| `gst.retention.state_changed.v1` | Retention guard | Privacy, finance UI, audit | `retention_class`, `legal_hold_state`, `dsar_exception_state`, `review_due_at` | Key `tenant_id:document_id:retention_class` | PII excluded. |
| `gst.correction_case.state_changed.v1` | Correction workflow | Finance UI, support UI, customer notification worker, analytics | `case_id`, `case_status`, `reason_code`, `approved_path`, `replacement_document_id`, `customer_notification_state` | Key `tenant_id:case_id`; terminal case immutable | Case description not emitted. |
| `gst.irp.route_state_changed.v1` | IRP route admin workflow | SRE, finance UI, alerts | `route_version_id`, `old_status`, `new_status`, `credential_ref_hash`, `rotation_due_at`, `revocation_reason` | Key `tenant_id:route_version_id` | Credential secret excluded. |

Analytics dimensions allowed: `tenant_id`, `environment`, `adapter_mode`, `document_type`, `transaction_type`, `status`, `pdf_state`, `irp_state`, `b2c_qr_state`, `reconciliation_state`, `correction_state`, `error_code`, `gate_type`, `template_version`, `schema_version`, `financial_year`, `aato_band`, `feature_flag_state`, and coarse time bucket. Analytics must not expose raw GSTIN to customer-facing dashboards, raw customer PII, IRP credentials, signed payloads, QR payloads, or full addresses.

User-trust analytics events:

- `invoice_download_unavailable_viewed`: emitted when customer sees download unavailable; dimensions `reason_code`, `document_state`, `tenant_id`, `coarse_time_bucket`.
- `invoice_corrected_by_credit_note_viewed`: emitted when customer sees corrected-by-credit-note state; dimensions `case_status`, `credit_note_state`.
- `invoice_cancelled_viewed`: emitted when customer sees legally cancelled state; dimensions `cancel_reason_code`.
- `invoice_legal_hold_viewed`: emitted when customer sees legal-hold state; dimensions `hold_state`.

## Canonical State and Enum Appendix

`gst_document` is the source of truth for high-level document state. Child state fields are source of truth for their own domains. The visible user/operator state is derived by precedence:

1. Hard legal/compliance block: `status` in `void_allocated`, `cancelled`, `retained`, or `correction_state` in `legal_review_required`, `correction_approved`, `correction_closed`.
2. Reconciliation block: `reconciliation_state=mismatch_blocked`.
3. IRP block for IRP-applicable docs: `irp_state` in `validation_rejected`, `deadline_risk`, `reporting_window_expired`, `cancel_pending`.
4. PDF block: `pdf_state` in `not_started`, `pending`, `failed`, `hash_mismatch`, `template_blocked`.
5. QR block for QR-applicable B2C docs: `b2c_qr_state` in `required`, `pending`, `failed`, `hash_mismatch`, `verification_blocked`.
6. Downloadable/readable terminal state.

### `status` Enum

| Value | Trigger | Guard | Terminal | Audit event |
|---|---|---|---|---|
| `profile_blocked` | Missing/unapproved profile | Before number allocation | No | `gst.invoice.issue_blocked.v1` |
| `snapshot_validated` | Profile, supply lock, tax snapshot, and rate sources validate | No number allocated yet | No | internal audit only |
| `number_allocated` | Atomic sequence allocation succeeds | Series approved for mode and FY | No | internal audit only |
| `document_committed` | Document, lines, party/export, snapshot rows commit | Outbox commit required | No | `gst.invoice.issued.v1` |
| `void_allocated` | Failure after number allocation before valid document commit | Void reason required | Yes | `gst.correction_case.state_changed.v1` when case-linked, else audit |
| `cancel_pending` | Approved IRN/legal cancellation command | Document is cancellable | No | `gst.irp.state_changed.v1` |
| `cancelled` | Cancel IRN/legal cancellation succeeds | Gate evidence and adapter success if IRP | Yes | `gst.irp.state_changed.v1` |
| `correction_required` | Reconciliation, support case, or finance review finds legal issue | Case id required | No | `gst.correction_case.state_changed.v1` |
| `superseded_by_correction` | Approved correction produces replacement/CN/DN/superseded PDF | Correction case approved | Yes | `gst.correction_case.state_changed.v1` |
| `retained` | Retention guard marks closed legal record | Retention class active | Yes | `gst.retention.state_changed.v1` |

### `pdf_state` Enum

| Value | Trigger | Guard | Terminal | Audit event |
|---|---|---|---|---|
| `not_started` | Document not yet eligible | `status` before `document_committed` | No | none |
| `pending` | PDF job enqueued | Renderer flag enabled | No | audit |
| `ready_internal` | Non-production/staging PDF stored and hash verified | Template not production-approved or customer download disabled | No | `gst.invoice.pdf_state_changed.v1` |
| `ready_customer` | Production PDF stored and all gates pass | Customer download flag, template, profile, retention pass | No | `gst.invoice.pdf_state_changed.v1` |
| `failed` | Renderer error | Retry policy evaluated | No | `gst.invoice.pdf_state_changed.v1` |
| `retry_scheduled` | Retryable renderer/storage failure | Backoff deadline not exceeded | No | `gst.invoice.pdf_state_changed.v1` |
| `hash_mismatch` | Object hash differs from metadata/input | Requires investigation | No | `gst.invoice.pdf_state_changed.v1` |
| `template_blocked` | Template approval missing/revoked | Production gate absent | No | `gst.invoice.pdf_state_changed.v1` |
| `superseded` | New PDF version replaces old artifact | Old object retained | Yes for version | `gst.invoice.pdf_state_changed.v1` |

### `irp_state` Enum

| Value | Trigger | Guard | Terminal | Audit event |
|---|---|---|---|---|
| `not_evaluated` | Document committed | None | No | audit |
| `not_applicable` | Ordinary B2C or legally inapplicable doc | Applicability decision persisted | Yes unless law/gate changes via new correction/version | `gst.irp.state_changed.v1` |
| `production_locked` | Applicable but live route/gates absent | Production route not approved | No | `gst.irp.route_state_changed.v1` |
| `pending` | Fake/sandbox/approved production submit enqueued | Payload source complete | No | `gst.irp.state_changed.v1` |
| `retry_scheduled` | Retryable network/5xx/rate limit | Deadline and attempts remain | No | `gst.irp.state_changed.v1` |
| `submitted` | IRP success | AckNo/IRN/signed refs stored | No | `gst.irp.state_changed.v1` |
| `validation_rejected` | IRP 4xx/business validation rejection | Error stored | No until finance review | `gst.irp.state_changed.v1` |
| `deadline_risk` | AATO/reporting deadline risk threshold | Applicable doc near deadline | No | `gst.irp.state_changed.v1` |
| `reporting_window_expired` | Legal reporting window elapsed | No valid IRN | Yes pending legal correction | `gst.irp.state_changed.v1` |
| `cancel_pending` | Approved cancel command enqueued | Cancel guards pass | No | `gst.irp.state_changed.v1` |
| `cancelled` | Cancel IRN success | Adapter response stored | Yes | `gst.irp.state_changed.v1` |
| `cancel_rejected` | Cancel rejected | Error stored | No until finance review | `gst.irp.state_changed.v1` |

### `b2c_qr_state` Enum

| Value | Trigger | Guard | Terminal | Audit event |
|---|---|---|---|---|
| `not_applicable` | Profile/law says no QR needed | Applicability persisted | Yes unless new profile version | `gst.b2c_qr_state_changed.v1` |
| `required` | Profile/law says QR required | Production/staging mode known | No | `gst.b2c_qr_state_changed.v1` |
| `pending` | QR generation enqueued | Payment profile and invoice snapshot present | No | `gst.b2c_qr_state_changed.v1` |
| `ready_internal` | QR generated with non-production label | Staging/internal mode | No | `gst.b2c_qr_state_changed.v1` |
| `ready_customer` | QR generated and gates pass | Production QR gate, payment account, label approved | No | `gst.b2c_qr_state_changed.v1` |
| `failed` | QR generator error | Retry policy evaluated | No | `gst.b2c_qr_state_changed.v1` |
| `hash_mismatch` | Payload/rendered image mismatch | Investigation required | No | `gst.b2c_qr_state_changed.v1` |
| `verification_blocked` | Verification signature/account/profile invalid | Security or gate block | No | `gst.b2c_qr_state_changed.v1` |
| `superseded` | New QR artifact replaces old | Old object retained | Yes for version | `gst.b2c_qr_state_changed.v1` |

### `reconciliation_state` Enum

| Value | Trigger | Guard | Terminal | Audit event |
|---|---|---|---|---|
| `not_started` | No reconciliation run | None | No | none |
| `pending` | Terminal order or daily sweep | Invoice activity exists | No | audit |
| `matched` | Totals and states align | Snapshot complete | Yes until new adjustment event | audit |
| `credit_note_required` | Taxable refund/return needs CN | Original invoice found | No | `gst.credit_note.required.v1` |
| `credit_note_not_required` | Non-taxable/no-liability adjustment | Audited reason | Yes | audit |
| `finance_accepted_not_applicable` | Finance accepts no CN path | Step-up, reason, approval | Yes | `gst.correction_case.state_changed.v1` |
| `mismatch_blocked` | Payment/invoice/CN/inventory/settlement mismatch | Mismatch codes stored | No | `gst.invoice.reconciliation_mismatch.v1` |
| `retention_blocked` | Retention/legal hold prevents action | V2-052 rule | No | `gst.retention.state_changed.v1` |

### `correction_state` Enum

| Value | Trigger | Guard | Terminal | Audit event |
|---|---|---|---|---|
| `none` | Default | No open correction case | No | none |
| `case_opened` | Support/operator/finance opens case | Case-bound auth | No | `gst.correction_case.state_changed.v1` |
| `finance_review_required` | Proposed correction affects finance/tax state | Finance queue assigned | No | `gst.correction_case.state_changed.v1` |
| `legal_review_required` | Proposed correction affects legal document/tax liability | Legal/CA approval required | No | `gst.correction_case.state_changed.v1` |
| `correction_approved` | Required approvals captured | Step-up and evidence refs | No | `gst.correction_case.state_changed.v1` |
| `customer_notification_pending` | Approved path requires customer messaging | Message key approved | No | `gst.correction_case.state_changed.v1` |
| `correction_closed` | Replacement/CN/DN/cancellation/notice complete | Reconciliation rerun | Yes | `gst.correction_case.state_changed.v1` |
| `rejected` | Correction denied | Reason required | Yes | `gst.correction_case.state_changed.v1` |

### Allowed Persisted Combinations

- `status=document_committed`, `pdf_state=ready_internal`, `irp_state=not_applicable`, `b2c_qr_state=not_applicable`, `reconciliation_state=pending|matched` is valid for ordinary B2C staging/internal.
- `status=document_committed`, `pdf_state=ready_customer`, `irp_state=not_applicable`, `b2c_qr_state=not_applicable|ready_customer`, `reconciliation_state=matched` is valid for approved ordinary B2C customer download.
- `status=document_committed`, `pdf_state=ready_internal|ready_customer`, `irp_state=submitted`, `b2c_qr_state=not_applicable`, `reconciliation_state=pending|matched` is valid for IRP-applicable B2B/export after IRP success.
- `status=cancelled` requires `irp_state=cancelled|not_applicable` and `pdf_state=superseded|ready_internal|ready_customer`; customer display must show cancelled.
- `status=superseded_by_correction` requires `correction_state=correction_closed` and a replacement, CN/DN, cancellation, or approved no-document outcome.
- `reconciliation_state=mismatch_blocked` blocks settlement close regardless of `pdf_state` or `irp_state`.
- `pdf_state=ready_customer` is forbidden unless `status=document_committed`, `correction_state=none|correction_closed`, retention permits access, and all production gates pass.
- `irp_state=submitted` is forbidden for ordinary B2C unless a future gate decision changes applicability and this spec is amended.

## Background Jobs

| Job | Trigger | Idempotency key | Producer events | Failure/retry behavior |
|---|---|---|---|---|
| `gst.invoice.issue_from_supply_lock` | `order.supply_locked` | `tenant_id:order_id:supply_lock_event_id` | `gst.invoice.issued.v1` or `gst.invoice.issue_blocked.v1` | Validation failures terminal before number allocation; commit failures after allocation void the number with audit. |
| `gst.invoice.pdf.render` | document `pdf_state=pending` | `tenant_id:document_id:pdf_version` | `gst.invoice.pdf_state_changed.v1` | Retry storage/renderer transient errors; hash mismatch terminal pending investigation; no number reuse. |
| `gst.invoice.b2c_qr.render` | `b2c_qr_state=required|pending` | `tenant_id:document_id:qr_version` | `gst.b2c_qr_state_changed.v1` | Retry transient renderer/storage; block on missing payment profile/gate; never mutate payment/order/preference. |
| `gst.invoice.irp.submit` | `irp_state=pending` | `tenant_id:document_id:irp_schema_version` | `gst.irp.state_changed.v1` | Fake/sandbox now; production gated. 4xx terminal pending review; network retries with deadline guard. |
| `gst.invoice.irp.cancel` | approved cancel request | `tenant_id:document_id:cancel_reason_hash` | `gst.irp.state_changed.v1` | Blocks active EWB and expired window; rejection creates finance task. |
| `gst.credit_note.issue` | V2-038/V2-056 event | `tenant_id:adjustment_event_id` | `gst.credit_note.issued.v1` or `gst.credit_note.required.v1` | No ad hoc support lines; mismatch blocks refund/settlement close. |
| `gst.invoice.reconcile` | terminal order or daily sweep | `tenant_id:order_id:reconcile` | `gst.invoice.reconciliation_mismatch.v1` when mismatch | Idempotent snapshots; mismatch creates finance task. |
| `gst.invoice.export_monthly` | finance request | `tenant_id:year:month:scope_hash` | `gst.invoice.export_completed.v1` | Gate/retention failure terminal until new request; object failure retryable. |
| `gst.invoice.retention_guard` | daily scan | `tenant_id:financial_year:date` | `gst.retention.state_changed.v1` | Legal hold prevents deletion; DSAR exception records produced. |
| `gst.invoice.correction.apply` | approved correction case | `tenant_id:case_id:approved_path` | `gst.correction_case.state_changed.v1` plus CN/CN/PDF events as needed | Applies only approved paths; no direct mutation of issued totals; no number reuse. |

## Permissions Matrix

| Action | Customer | Operator | Owner/Finance | Platform Finance Admin | Support | System |
|---|---|---|---|---|---|---|
| View own invoice metadata/PDF | Own order only | Tenant scope with `invoice.read.tenant` | Tenant scope | Assigned tenant/platform scope | Case-bound break-glass | Service scope |
| Issue invoice | Denied | Denied | Denied | Denied | Denied | Only from supply-lock worker |
| Issue credit/debit note | Denied | Denied | Policy view only | Policy view/review only | Denied | Only from canonical adjustment event |
| Render PDF/QR | Denied | Denied | View status | Review artifact metadata | View case-safe status | Worker only |
| Resubmit IRP | Denied | Denied | Step-up finance role | Step-up finance role | Denied | Retry worker only |
| Cancel IRN | Denied | Denied | Step-up plus reason and approval | Step-up plus reason | Denied | Approved command only |
| Export monthly pack | Denied | Denied unless explicitly granted finance role | Step-up | Step-up | Denied | Generate job only |
| Update GST profile draft | Denied | Denied | Step-up owner/finance | Assist only with audit | Denied | Validation worker only |
| Open correction case | Own-order support request only | Tenant-scoped case open | Case open/propose | Case open/propose | Case-bound open only | Automated case from reconciliation |
| Approve correction path | Denied | Denied | Step-up finance role with legal/CA refs when needed | Step-up finance role with legal/CA refs when needed | Denied | Apply approved command only |
| Replay failed job | Denied | Denied | View status | Step-up reason | Denied | Idempotent replay |
| Approve production gate | Denied | Denied unless owner role matches gate | Assigned gate owner with step-up | Assigned platform gate owner with step-up | Denied | Denied |

All denials are audited without cross-tenant existence leaks.

## Support/Admin Correction and Manual Repair Workflow

Manual correction is a controlled workflow, not a direct edit path.

1. Case open: Support, operator, finance, reconciliation worker, PDF worker, QR worker, or IRP worker opens `gst_manual_correction_case` with reason code, source observation, document id, order id, and immutable audit. Support can open and comment only within a verified support case.
2. Classification: Platform finance classifies the case as `artifact_only`, `customer_message_only`, `credit_note_required`, `debit_note_required`, `irn_cancel_required`, `legal_notice_required`, `reconciliation_override_requested`, or `no_action`.
3. Approval: Any path affecting legal/tax state requires finance approval and legal/CA approval refs. Protected approvals require V2-026 target-bound step-up. If approval proof is missing, the case stays `legal_review_required`.
4. Application: System worker applies only approved actions. Allowed actions are PDF supersession, QR supersession, CN/DN issue from canonical adjustment, IRN cancel request, customer notification, merchant notification, or reconciliation note. Direct mutation of issued document totals/lines/numbers is forbidden.
5. Number guarantee: Existing document numbers are never reused. Replacement documents allocate new numbers or link to the original as CN/DN/cancellation according to approved policy.
6. Customer and merchant messaging: Customer-visible changes use approved localization keys and explain state without tax advice. Merchant/operator remediation tasks include blocker code, owner, required evidence, SLA, and support escalation route.
7. Closure: Reconciliation reruns. Case closes only when state, audit, notifications, and exports are consistent or when finance/legal records an approved no-action outcome.

## Security and Privacy

- GSTN/IRP credentials live only in secret manager. Application rows store secret references or hashed credential refs.
- IRP route operations require route version records, sandbox pass evidence, credential rotation due date, revocation path, IP/GSP/ERP/ECO onboarding evidence where applicable, and SRE owner sign-off.
- SignedInvoice and SignedQRCode payloads are encrypted object references, not raw log fields.
- B2C QR payloads are signed and hash-verified; raw payloads and payment account refs are excluded from logs and analytics.
- PDF templates cannot load remote assets or execute user-provided HTML.
- Step-up is mandatory for GST profile changes, exports, IRP resubmit/cancel, correction approvals, production gate approvals, route/credential approval, and replay of protected jobs.
- Customer PII is minimized in logs, metrics, traces, event payloads, and export manifests. PII classification is stored on party snapshot and export rows.
- Signed URLs expire within configured V2-029/V2-052 windows and are audited.
- Break-glass requires case id, reason, step-up, and review.
- DSAR and erasure requests for retained GST records create retention exception records and restrict access; retained legal evidence is not deleted while statutory retention/legal hold applies.
- Cross-tenant access returns no-existence-leak responses and emits denial metrics/audit.

## Failure Modes, Retry, Reversal, and Degraded Mode

| Failure | Expected behavior | Required test |
|---|---|---|
| GST profile missing/unapproved | No number allocated; order enters invoice-blocked state; remediation task points tenant owner to profile evidence. | Profile gate test. |
| Snapshot hash mismatch | No number allocated; job terminal until upstream correction; no recompute. | Snapshot tamper test. |
| HSN/rate source missing | Fail closed before number allocation; operator sees rate-source remediation. | Source missing test. |
| B2B/export party/export fields missing | No IRP attempt call; `irp_payload_source_missing`; finance review task. | B2B/export missing-field test. |
| PDF render fails after number allocation | Number remains consumed; document stays retryable/terminal with audit. | Renderer retry and no-reuse test. |
| PDF storage hash mismatch | PDF not customer-visible; `pdf_state=hash_mismatch`; investigation case. | PDF hash mismatch test. |
| QR payload/image hash mismatch | QR not rendered in customer PDF; `b2c_qr_state=hash_mismatch`; no scan handoff. | QR hash mismatch test. |
| QR verification signature invalid | Verification page blocks payment handoff and alerts security. | QR anti-forgery test. |
| IRP validation rejection | Store error, stop blind retry, alert finance, allow reviewed resubmit only. | 4xx fixture test. |
| IRP network outage | Retry with backoff until deadline guard; expose degraded status. | Backoff/deadline test. |
| IRP credential revoked/rotated | Route moves to `production_locked`; new production submissions blocked; read/recovery continues. | Credential revocation test. |
| Active e-way bill on cancel | Block IRN cancellation. | Active EWB block test. |
| Return event without original invoice | No CN; refund/settlement close blocked. | Orphan adjustment test. |
| Refund/CN tax mismatch | Reconciliation mismatch and finance task. | Mismatch test. |
| Correction approval missing | Case cannot apply; no document mutation. | Correction approval test. |
| Feature flag disabled mid-flow | New entries blocked; existing recovery/read obligations continue; jobs drain or DLQ per runbook. | Rollback drill. |
| Cross-tenant invoice access | 403/404 without existence leak and audit denial. | RLS/object auth test. |
| Export requested with PII and no purpose | Export rejected with `retention_policy_block`; audit denial. | Export privacy test. |

Rollback/degraded mode semantics:

- Per-tenant kill switches are `gst_invoice_issue_enabled`, `gst_invoice_pdf_render_enabled`, `gst_invoice_customer_download_enabled`, `gst_b2c_dynamic_qr_enabled`, `gst_irp_submission_enabled`, `gst_credit_note_issue_enabled`, `gst_invoice_export_enabled`, and `gst_correction_apply_enabled`.
- Disabling a flag blocks new entry into that domain but does not delete existing documents, reuse numbers, hide required customer states, stop retention, or prevent approved recovery reads.
- In-flight jobs read the flag before side effects. If disabled after number allocation, the worker moves to safe pending/DLQ state with audit and no number reuse.
- Rollback communication plan must identify affected tenants, customer-visible states, support scripts, finance owner, SRE owner, and legal reviewer.

## Edge Cases

- Financial-year rollover near midnight IST.
- Customer unregistered with invoice value/address threshold requiring recipient details.
- Inter-state place of supply and buyer state mismatch.
- Weighted/fractional grocery line and rounding.
- Substitution or removal after payment but before invoice.
- Rate change between payment and supply lock.
- Multiple credit notes against one invoice.
- PDF render succeeds but storage hash mismatch.
- B2C QR generated then payment account/profile revoked.
- IRP duplicate document or cancelled-then-retry.
- AATO changes during financial year.
- Customer erasure request while GST retention applies.
- Active e-way bill blocks cancellation.
- Correction case opened after export manifest was generated; next export must include correction linkage.

## UI/UX Requirements

- Customer order detail states: not ready, preparing, ready, download unavailable, corrected by credit note, cancelled, legal hold, correction under review.
- Customer download unavailable state must expose a localized reason key without tax advice and without internal gate details.
- QR verification page shows tenant name, invoice number, amount, date, artifact verification result, and an explicit external payment handoff action. It must not show campaign/preference prompts.
- Operator order view states: invoice blocked, profile missing, rate source missing, PDF failed, QR failed, IRP pending/rejected, CN pending, correction under review, reconciliation mismatch.
- Operator/merchant remediation panels show blocker code, owning role, required evidence, last attempted state, SLA, and escalation route. They do not allow direct tax value edits.
- Owner/finance profile view states: draft, evidence required, review required, approved for staging, approved for production, rejected, expired, superseded.
- Finance invoice list filters: document type, date, series/number, order id, IRP status, PDF status, QR status, CN state, correction state, reconciliation state, profile version.
- Resubmit/cancel/export/profile/correction actions require reason capture and step-up prompts.
- UI copy uses localization keys and must not provide tax advice.

## Observability, Dashboards, and Analytics

### Metrics

Every metric includes dimensions `tenant_id`, `environment`, `document_type`, `feature_flag_state`, `error_code` where applicable, and coarse time bucket. IRP metrics also include `adapter_mode`, `endpoint_version`, and `schema_version`. PDF/QR metrics include `template_version` or `qr_version`. No metric label may include raw GSTIN, invoice number, customer PII, object refs, QR payloads, or signed payloads.

| Metric | Type | Owner | Primary dimensions |
|---|---|---|---|
| `gst_invoice_issue_total` | Counter | Payments/tax | tenant, document_type, status |
| `gst_invoice_issue_fail_total` | Counter | Payments/tax | tenant, error_code, gate_type |
| `gst_invoice_issue_duration_ms` | Histogram | Payments/tax | tenant, document_type |
| `gst_invoice_pdf_render_duration_ms` | Histogram | PDF/platform | tenant, template_version |
| `gst_invoice_pdf_render_fail_total` | Counter | PDF/platform | tenant, error_code |
| `gst_invoice_pdf_hash_mismatch_total` | Counter | Security/SRE | tenant, template_version |
| `gst_b2c_qr_generate_total` | Counter | Payments/tax | tenant, qr_state |
| `gst_b2c_qr_verify_fail_total` | Counter | Security/SRE | tenant, verification_error |
| `gst_invoice_irp_submit_total` | Counter | Payments/tax | tenant, adapter_mode, schema_version |
| `gst_invoice_irp_reject_total` | Counter | Finance/SRE | tenant, error_code |
| `gst_invoice_irp_lag_seconds` | Histogram | Finance/SRE | tenant, aato_band |
| `gst_invoice_irp_deadline_risk_total` | Counter | Finance/SRE | tenant, aato_band |
| `gst_invoice_irp_cancel_total` | Counter | Finance | tenant, cancel_state |
| `gst_credit_note_issue_total` | Counter | Payments/tax | tenant, reason_code |
| `gst_credit_note_issue_fail_total` | Counter | Payments/tax | tenant, error_code |
| `gst_invoice_reconcile_mismatch_total` | Counter | Finance | tenant, mismatch_code |
| `gst_invoice_export_duration_ms` | Histogram | Finance/platform | tenant, year_month, pii_included |
| `gst_invoice_export_bytes_total` | Counter | Finance/platform | tenant, year_month |
| `gst_invoice_retention_due_total` | Gauge | Privacy/retention | tenant, retention_class |
| `gst_invoice_legal_hold_total` | Gauge | Privacy/legal | tenant, hold_state |
| `gst_invoice_cross_tenant_denial_total` | Counter | Security | actor_type, surface |
| `gst_correction_case_total` | Counter | Finance/support | tenant, reason_code, case_status |
| `gst_gate_evidence_missing_total` | Counter | Release/SRE | tenant, gate_type |

### Dashboards

| Dashboard | Owner | Required panels | Privacy classification |
|---|---|---|---|
| GST issuance health | Payments/tax | Issue rate, block rate by error, duration p95, number allocation failures, gate missing trend | Internal operational, no PII. |
| PDF and QR artifacts | PDF/platform and security | Render latency/failures, hash mismatches, QR verification failures, template/QR version rollout | Internal operational, no raw payloads. |
| IRP operations | Finance and SRE | Submit success/reject, lag, deadline risk, route state, credential rotation due, cancel outcomes | Internal financial, signed payloads excluded. |
| Credit note and reconciliation | Finance | CN required/issued, mismatch codes, settlement blocks, correction cases | Internal financial. |
| Export and retention | Finance and privacy | Export jobs, PII export count, retention due, legal holds, DSAR exceptions | Restricted privacy. |
| Customer trust states | Product/support | Download unavailable, corrected-by-credit-note, cancelled, legal hold views | Aggregated/pseudonymous only. |

### Alerts

- P0: production invoice issue failure rate above 1 percent for dispatch-eligible orders over 10 minutes.
- P0: IRP-applicable AATO INR 10 crore-and-above document reaches 25 days from document date without IRN.
- P0: QR verification signature failures above zero for production customer scans.
- P1: PDF renderer DLQ nonzero for 10 minutes.
- P1: any production IRP validation rejection.
- P1: reconciliation mismatch blocks settlement close.
- P1: credit-note pending older than configured finance SLA.
- P1: cross-tenant invoice access denial spike.
- P1: production gate evidence missing for any enabled tenant flag.
- P2: export failure or retention scan stale over 24 hours.

## Testing Plan and Deterministic Fixture Matrix

All tests must use fixed fixtures with expected persisted rows, events, errors, and state transitions. Contract tests must compare generated OpenAPI schemas and event payloads against golden JSON.

| Fixture id | Area | Input fixture | Expected result |
|---|---|---|---|
| `API-ISSUE-001` | Invoice issue API | Valid B2C supply lock, approved staging profile, final tax snapshot hash, rate source refs | `201`, number allocated once, `status=document_committed`, `irp_state=not_applicable`, `pdf_state=pending`, `gst.invoice.issued.v1`. |
| `API-ISSUE-002` | Invoice issue API | Same opaque `Idempotency-Key` with different canonical `request_hash` due to changed `final_tax_snapshot_id` | 409 `idempotency.key_reuse`, no new number. |
| `API-ERR-001` | Route error mapping | Missing GST profile | `gst_profile_not_ready`, no number allocation, `gst.invoice.issue_blocked.v1`. |
| `EVT-ORDER-001` | Event ordering | Issue then PDF ready then download | Events ordered by `tenant_id:document_id`; duplicate replay ignored by `event_id`. |
| `STATE-001` | State enum | B2C ordinary invoice | Allowed combination: `document_committed/ready_internal/not_applicable/not_applicable/pending`. |
| `STATE-002` | State enum | Customer download requested while `pdf_state=ready_internal` | `pdf_template_not_approved`; no signed URL. |
| `STATE-003` | Rollback | Disable PDF flag after number allocation | New PDF jobs blocked/DLQ; number remains consumed; read state visible. |
| `FY-001` | Numbering | `document_date_ist=2026-03-31T23:59:59.999+05:30` | FY `2025-26`; sequence for FY 2025-26. |
| `FY-002` | Numbering | `document_date_ist=2026-04-01T00:00:00.000+05:30` | FY `2026-27`; separate sequence. |
| `B2B-IRP-001` | B2B payload | Registered recipient GSTIN/address/place-of-supply and line sources | Payload includes recipient fields and snapshot hashes; sandbox/fake call allowed. |
| `B2B-IRP-002` | B2B payload rejection | Missing recipient GSTIN for registered recipient | `irp_payload_source_missing`; no adapter call. |
| `EXP-IRP-001` | Export payload | Export detail with country, port, LUT/bond/tax indicator, currency | Payload includes export fields and source hash. |
| `EXP-IRP-002` | Export payload rejection | Missing country/export type | `irp_payload_source_missing`; no adapter call. |
| `QR-001` | B2C QR | Approved QR profile and pay-after-invoice invoice | `gst_b2c_qr_artifact` created with payload hash, image hash, label key, signed verification URL. |
| `QR-002` | QR anti-confusion | PDF with both IRP signed QR and B2C payment QR areas | Labels differ; ordinary B2C has no IRP QR; visual diff within threshold. |
| `QR-003` | QR anti-forgery | Verification URL signature tampered | Verification blocked, no payment handoff, `gst_b2c_qr_verify_fail_total` increments. |
| `QR-004` | QR state safety | QR scan attempts preference/store/campaign mutation | No mutation APIs called; no attribution state written; aggregate scan metric only. |
| `IRP-001` | Sandbox Generate IRN | Official-version sandbox fixture | Stores IRN, AckNo, AckDt, signed refs, response hash; PDF rerender enqueued. |
| `IRP-002` | Validation 4xx | Sandbox validation rejection | `irp_state=validation_rejected`; no blind retry; finance alert. |
| `IRP-003` | Network retry | 5xx/rate-limit fixture | Retry with backoff and deadline guard; event emitted each state change. |
| `IRP-004` | Credential revocation | Route revoked during production-enabled tenant | Route locked, new submissions blocked, read/recovery available. |
| `CN-001` | Credit note | Valid V2-038 adjustment with original invoice | CN number allocated, positive CN values, original line links, event emitted. |
| `CN-002` | Orphan adjustment | Adjustment without original invoice | No CN; settlement/refund close blocked. |
| `CORR-001` | Support correction | Support opens case | Case created with no tax mutation; finance review required. |
| `CORR-002` | Correction approval | Finance/legal approves CN path | System issues CN from canonical adjustment; original number unchanged; customer message pending. |
| `CORR-003` | Correction denial | Approval missing | Case remains blocked; no document mutation. |
| `RET-001` | DSAR exception | Erasure request for retained GST document | Retention exception response and audit; document retained with restricted access. |
| `EXP-001` | Export privacy | Export with PII and no purpose code | `retention_policy_block`; no manifest. |
| `SEC-001` | Cross-tenant access | User requests another tenant invoice | No-existence-leak 403/404, denial audit, denial metric. |
| `PDF-001` | Visual QA | A4, long names, 60 lines, GST split, QR area, IRP area, CN title/link, staging watermark | Golden PDF diff below approved threshold; hashes stable. |
| `ROLL-001` | Rollback drill | Disable all production flags during in-flight jobs | New side effects blocked, existing reads retained, jobs drain/DLQ with audit. |

### Test Categories

- Unit tests: profile gate, HSN/rate source gate, snapshot hash validation, series allocator, FY rollover, void allocation, B2C dynamic QR policy, QR signing/hash, IRP applicability, B2B/export payload validation, credit-note delta, retention date, state transitions.
- Integration tests: RLS, idempotency, PDF object hash, QR object hash, signed URL audit, event outbox, V2-039 final snapshot fixture, V2-038 adjustment fixture, V2-012 refund fixture, V2-056 rate-source fixture.
- Contract tests: OpenAPI schemas, per-route error codes, generated clients, event schemas, IRP Generate IRN fixture, Cancel IRN fixture, signed QR fixture, ordinary B2C IRP-not-applicable fixture.
- Provider sandbox tests: authentication, Generate IRN, Cancel IRN, validation rejection, duplicate document, network retry, active e-way bill cancellation block if sandbox supports fixture.
- Concurrency tests: parallel issue jobs for same order, last number allocation race, PDF retry after partial write, QR retry after partial write, IRP duplicate replay, multiple return events.
- Security tests: secret redaction, signed payload redaction, QR tamper rejection, step-up, break-glass, export reason, cross-tenant no-existence leak.
- PDF visual tests: A4, long item names, 60 lines, GST split columns, B2C QR/cross-reference area, IRP QR area, credit-note title/link, staging watermark when non-production.
- Rollback tests: disable new issuance, PDF, QR, IRP, CN, export, correction apply, and customer download flags without deleting existing documents or stopping recovery.

## Acceptance Criteria

- AC-040-001: Source-of-truth boundaries are implemented: V2-040 validates/copies immutable snapshots and never recomputes GST, payment, inventory, order, or rate truth from non-authoritative sources.
- AC-040-002: V2-040 schemas, RLS, idempotency, number allocation, audit, outbox, and retention fields are implemented for all tables listed in Data Model.
- AC-040-003: No invoice/CN/DN number is allocated before profile, snapshot, supply lock, payment, and rate-source validation.
- AC-040-004: Raw merchant/ERP/stock-list/GST software HSN or GST-rate hints cannot issue legal documents; low-precision, ambiguous, or conflicting HSN states fail before number allocation unless V2-056 supplied an approved profile and official-source-backed source refs.
- AC-040-005: Financial-year rollover follows Asia/Kolkata fixture outcomes in `FY-001` and `FY-002`.
- AC-040-006: Every API route has generated OpenAPI request/response schemas, required auth scopes, idempotency placement for mutations, and the per-route error mappings listed above.
- AC-040-007: Every event listed in Event and Analytics Contract has a golden payload fixture, ordering key, idempotency key, producer, consumer, privacy classification, and replay behavior.
- AC-040-008: Ordinary B2C never calls IRP and persists `irp_state=not_applicable`.
- AC-040-009: B2B/export fake/sandbox IRP payloads include required recipient/export source fields and reject missing required fields before adapter call.
- AC-040-010: B2C PDF data model covers required invoice fields and payment cross-reference/QR state, with production template gated.
- AC-040-011: B2C dynamic QR artifacts store payload hash, rendered image hash, labels, verification URL/signature, source hashes, and scan verification behavior; tamper tests block payment handoff.
- AC-040-012: Credit notes are created only from canonical V2-038/V2-056 events and original invoice snapshots.
- AC-040-013: Support/admin correction cannot directly edit issued tax documents. Approved correction paths use CN/DN, cancellation, PDF/QR supersession, customer notification, or reconciliation note with step-up, approvals, immutable audit, and no number reuse.
- AC-040-014: Sandbox/fake IRP adapter passes official-version fixtures; production adapter remains locked without route/gate evidence.
- AC-040-015: Canonical state enum tests prove allowed combinations, forbidden transitions, rollback/recovery states, terminal states, and emitted audit events.
- AC-040-016: Reconciliation blocks settlement close on invoice/refund/CN/inventory/payment/PDF/IRP/correction mismatch.
- AC-040-017: Retention classes, DSAR exception flow, legal hold, signed URL audit, and export purpose/PII gates integrate with V2-029/V2-052.
- AC-040-018: Permissions, step-up, RLS, object auth, break-glass, and cross-tenant denial tests pass.
- AC-040-019: Dashboards, metric dimensions, alerts, runbooks, staffing evidence, rollback tests, and production gate evidence schema exist before production enablement.
- AC-040-020: Production flags cannot be enabled for a tenant unless every relevant `gst_production_gate_evidence` row is approved, unexpired, and scoped to that tenant/action.
- AC-040-021: The spec remains production-blocked until all `BLOCKED DECISION` entries have approved evidence.

## Rollout, Rollback, Monitoring, and Support Readiness

### Gate Evidence Record

Every rollout step that enables a state-changing production flag requires a `gst_production_gate_evidence` row with:

- `gate_type`: legal, tenant_profile, rate_source, template, b2c_qr, irp_route, retention_export, support_runbook, staffing, rollback, dependency_evidence.
- `scope_type` and `scope_id`: tenant, document_type, route_version, template_version, profile_version, or flag.
- Owner role and approver id.
- Evidence ref, source URL where applicable, accessed_at, source hash, approval status, approved_at, expiry/review date.
- Linked audit id and rollback contact.

### Release Checklist

1. Ship schema, RLS, OpenAPI, generated clients, events, workers, dashboards, and all flags disabled.
2. Seed fake/staging GST profiles and synthetic final tax snapshots only in non-production.
3. Run local/CI fixture tests for API, event, state enum, B2C invoice, B2B/export payload, QR artifact, credit note, number allocation, correction workflow, and ordinary B2C IRP-not-applicable.
4. Enable staging PDF dry-run with non-production watermark and no customer notification.
5. Enable staging B2C QR dry-run with non-production labels and no external payment handoff.
6. Enable sandbox IRP adapter for B2B/export fixtures and archive evidence.
7. Enable internal tenant dry-run numbering in staging and verify no number reuse.
8. Enable production code deploy with all production issuance, customer download, QR, IRP, CN, correction apply, and export flags off.
9. Enable one internal production tenant only after profile/template/rate-source/legal/retention/runbook gates pass; keep IRP off unless applicable and approved.
10. Enable customer downloads after one business-day internal smoke with no P0/P1 alerts and support staffing evidence.
11. Enable production B2C dynamic QR per tenant only after QR legal/payment profile/template/verification gates pass.
12. Enable production IRP per tenant only after IRP route, credential, sandbox, endpoint, IP/GSP/ERP/ECO onboarding, and SRE rotation evidence pass.
13. Enable credit-note production only after V2-038/V2-012/V2-056 integration, finance/legal gates, and correction runbook pass.
14. Enable monthly exports only after retention/export/privacy evidence and finance staffing pass.

### Rollback Triggers and Kill-Switch Semantics

Rollback is mandatory if any P0 alert fires, any production IRP validation rejection occurs without approved runbook classification, QR verification tamper failures occur above zero, PDF hash mismatch occurs in production, cross-tenant denial spike is confirmed, settlement close is blocked by systemic reconciliation mismatch, credential route is revoked, or legal/CA gate evidence is revoked.

Rollback actions:

- Disable the relevant per-tenant flag.
- Stop new side effects for the disabled domain.
- Preserve reads of existing legal documents and required customer states.
- Drain retryable jobs where safe; otherwise DLQ with audit and finance/SRE owner.
- Run reconciliation for affected orders.
- Notify finance/legal/support and affected tenant owners using approved operational templates.
- Do not delete documents, reuse numbers, mutate immutable snapshots, or hide audit.

### Runbook and Staffing Requirements

Production enablement requires a runbook with:

- Named primary and backup owners for finance, legal/CA, SRE, support, privacy, and payments/tax.
- Queue/SLA for IRP rejection, deadline risk, CN pending, correction case, reconciliation mismatch, PDF/QR artifact failure, export failure, and retention exception.
- Exact escalation paths and customer/merchant message keys.
- Credential rotation/revocation steps and evidence update procedure.
- Daily dashboard review owner for the first 10 business days of each tenant rollout.
- Rollback drill evidence in staging and internal production dry-run.

## Definition of Done

- Implementation artifacts pass route, event, state-machine, RLS, idempotency, number allocation, snapshot, B2B/export payload, PDF, QR, fake IRP, sandbox IRP, credit-note fake, support correction, reconciliation, observability, security, retention/export, and rollback tests.
- All production gates have owner evidence before live enablement.
- All blocked decisions have approved evidence before any customer-visible production legal/tax side effect.
- Official source references are re-verified at implementation time and stored with access date/source hash where applicable.
- Finance/legal/CA approval records are linked to tenant profile, templates, rate source, QR policy, IRP route, credit-note policy, correction policy, and rollout.
- First production tenant smoke passes before broader rollout, with no P0/P1 alerts and support staffing active.

## Source References

See `research_notes.md` for official URLs and access dates. Production implementation must re-verify those sources and store current evidence before enabling live legal/tax behavior.
