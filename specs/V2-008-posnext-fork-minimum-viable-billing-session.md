spec_id: V2-008
title: V2-008: POSNext Fork - Minimum Viable Billing Session
contract_status: Paused future reference - POSNext cashier flow not current scope
production_enablement_status: Paused - no production enablement authorized
source_v2_spec: specs_v2/V2-008-posnext-fork-minimum-viable-billing-session.md
worker_source: blocked_unblock_work/V2-008
generated_at: 2026-06-13

# V2-008: POSNext Fork - Minimum Viable Billing Session

## Status

contract_status: paused_future_reference_not_current_scope

production_enablement_status: paused_no_live_counter_rollout

Current V2 scope note: V2 current direction is strictly BYO ERP. ERPNext/Frappe/POSNext native connector, ERPNext migrations, Frappe app, and POSNext cashier flows are paused future scope unless a later accepted spec/ADR reopens them. V2-008 is retained only as a future-reference POSNext cashier-flow contract; it must not block current BYO ERP implementation, V2-001 Phase 0, onboarding, or pilot launch.

V2-008 must not be implemented for current V2 scope, even behind disabled flags, unless a later accepted spec/ADR reopens POSNext cashier flow. If reopened, implementation must still start behind disabled flags, simulator-backed hardware contracts, and non-production schema/golden-fixture tests, and must not create live counter invoices until every dependency, tax, tender, support, rollback, and go/no-go gate in this spec has recorded pass evidence.

## Owner

Future store operations platform owner, with security owner approval for cashier authentication, finance/tax owner approval for GST receipt and invoice enablement, release manager approval for production gates, and support lead approval for live recovery operations if POSNext scope is reopened.

## Summary

V2-008 preserves the paused future POSNext fork contract for a cashier billing session that could scan or manually enter items, validate price-embedded barcodes, reserve stock, request supervised stock correction, submit exactly one ERPNext Sales Invoice for a POSNext-processed bill, and print through `store-edge-service`.

The paused fork would be a cashier surface and compatibility adapter. It does not own universal catalog truth, pricing policy, GST invoice numbering, payment-provider settlement, hardware drivers, cycle-count reconciliation, cash close, restricted SKU sale, or multi-outlet routing. Current BYO ERP work is manual upload/import/reconciliation evidence and does not require this spec.

## Problem

Future cashier billing would sit at the boundary between physical shelf truth, local hardware, ERPNext invoices, platform inventory, GST printing, and operator trust. Unsafe implementations could duplicate Sales Invoices, accept stale price labels, treat raw scanner or scale data as authority, allow cross-outlet cashier access, replay offline bills out of order, or issue invoice numbers from a browser-local counter.

## Goals

- Preserve the future keyboard-first cashier billing-session contract for one registered outlet and terminal.
- Keep POS coexistence/replacement future-disabled; the tenant's current POS/ERP remains outside current Zapna scope.
- Treat Zapna backend as the source of truth for online commerce after approved BYO import.
- Document future cashier authentication, terminal registration, outlet binding, and fresh authorization checks for every bill action.
- Document future barcode, scale, and manual-entry evidence validation against server-owned tenant/outlet catalog, price, MRP, GST, and stock facts.
- Keep ERPNext Sales Invoice submission future-disabled until a later accepted spec/ADR reopens POSNext/native connector scope.
- Preserve the future rule that printing must go through V2-009 `store-edge-service`; POSNext contains no hardware drivers.
- Preserve future bounded offline billing rules with deterministic replay and provisional receipt only until reconnect.
- Preserve future tenant and outlet isolation across API calls, offline replay, workers, audit rows, and print commands.

## Non-Goals

- Legacy POS replacement during pilot.
- Day-end cash close, cashier drawer balancing, khata, customer credit, suspended bills, refunds, exchange flows, or extended POS reporting.
- Price override. V2-008 never changes a server-owned price snapshot; stale labels, MRP violations, and price mismatches fail closed.
- Restricted SKU sale or override.
- Payment-provider capture, PhonePe PG orders, delivery COD, wallet, loyalty, subscriptions, tips, surge pricing, or online customer checkout.
- Direct scanner, printer, cash-drawer, or scale drivers inside any future POSNext scope.
- Direct mutation of universal catalog, global product identity, GST rate history, GST invoice series, or inventory adjustment ledger.
- Multi-outlet routing beyond binding each POS terminal and bill to one `outlet_id`.
- BYO-ERP or ONDC behavior.
- Current implementation, migration, rollout, pilot gating, or launch blocking for POSNext cashier flows.

## Users and Personas

- Cashier: opens a shift, scans items, fixes line errors, records tender, finalizes, and prints receipts/bills.
- Store supervisor: approves high-risk actions such as manual weight, stock correction request, reprint, or void-before-submit.
- Store owner/operator: enables POS mode for an outlet, monitors failed offline replays and print failures, and reviews replacement-readiness evidence.
- Support engineer: views POS diagnostics and retries replay or print jobs with a case reason.
- System worker: processes offline replay, print retry, reconciliation checks, and idempotency repair under tenant context.

## Autonomous Defaults

These defaults are future-reference defaults only. No POSNext mode is active in the current BYO ERP direction.

| Decision | Default |
|---|---|
| Pilot POS mode | `shadow` and `coexistence_live` only. `replacement_candidate` stays disabled. |
| Legacy POS/ERP | May remain in-store operational system for non-Zapna counters during pilot. |
| Online commerce authority | Zapna backend is authoritative after approved import of catalog, listing, price, tax, and stock facts. |
| Offline POS output | Provisional receipt only until reconnect. No final tax invoice number is allocated locally. |
| Cash close | Excluded. V2-008 records tender rows only. |
| Price override | Excluded. Any price override attempt is denied, audited, and does not create or mutate a bill line. |
| Manual weight | Allowed only when listing policy permits, V2-009 scale evidence is unavailable or failed, and a target-bound supervisor step-up approves the exact session, listing, and quantity. |
| Tender assurance | V2-008 stores tender evidence only. Live invoice creation remains blocked until finance/operations accepts the tender-evidence controls and settlement handoff gate. |
| Restricted SKUs | Excluded and blocked during validation. |
| Stock correction | V2-008 may request; V2-057 must approve/apply before reservation retry. |
| Production tax behavior | Gated by V2-040, tenant GST profile, invoice series policy, and finance/legal approval. |

## Dependencies

The dependencies below are future reactivation dependencies only. No current BYO ERP, V2-001, V2-006, V2-009, or pilot-launch implementation may use paused V2-008 evidence as a blocker unless a later accepted spec/ADR explicitly reopens POSNext cashier flow.

| Spec | Type | V2-008 Requirement |
|---|---|---|
| V2-001 | Hard upstream | Release, CI, migration, smoke, and rollback baseline. |
| V2-004 | Hard upstream | API envelope, RLS, request IDs, idempotency, route contract, rate-limit, and audit baseline. |
| V2-026 | Hard upstream | Cashier auth, terminal/device posture, step-up action registry, scoped `pos` audience tokens, and revocation behavior. |
| V2-048 | Hard upstream | POS feature flags and kill switches with audited tenant/outlet rollout. |
| V2-050 | Hard upstream | `/v1` route versioning, stable error envelope, generated client compatibility, and deprecated-route policy. |
| V2-051 | Hard upstream | Event schemas for POS session, line validation, bill submit, offline replay, print job, stock correction request, and hardware evidence. |
| V2-052 | Hard upstream | Retention classes for POS bills, audit events, hardware evidence, offline queues, and print artifacts. |
| V2-002 | Future integration upstream | Future ERPNext connector credentials, connector idempotency boundary, tenant context, and Frappe RPC invocation rules only if native scope is reopened. |
| V2-003 | Integration upstream | Atomic stock reservation or explicit POS-compatible stock hold API with lineage and fractional quantity support. |
| V2-009 | Integration upstream | Store-edge scanner, scale, printer, health, hardware-status, command-idempotency, and LAN auth contracts. |
| V2-024 | Integration upstream | Tenant/outlet listing snapshot, GTIN/PLU mapping, MRP, HSN, UOM, quantity precision, and duplicate SKU rules. |
| V2-039 | Integration upstream | Immutable POS price/tax snapshot, discount rules, MRP enforcement, and stale-price behavior. |
| V2-040 | Production tax gate | GST invoice number, invoice row, PDF/QR, receipt payload, duplicate reprint, and any offline invoice-number lease. |
| V2-056 | Production tax gate | GST rate pinning and rate-change behavior for in-flight POS bills. |
| V2-057 | Conditional upstream | Supervisor stock correction and physical-vs-system reconciliation. |
| V2-062 | Conditional upstream | Outlet table and outlet-level authorization if a tenant has more than one outlet. |
| V2-017 | Replacement gate | Parallel-run and reconciliation evidence before legacy POS displacement. |
| V2-023 | Release gate | Pilot launch readiness, waiver handling, support staffing, and production go/no-go approval. |

## Production Gate Matrix

This matrix is future-reference only. It is not normative for current rollout and must not block BYO ERP, Act 0, store-edge, or pilot launch. If a later accepted spec/ADR reopens POSNext cashier flow, the release manager must record gate evidence directly in the V2-008 production go/no-go artifact. Every row must have `status=pass`, `evidence_uri`, `approver_actor_id`, `approved_at`, and `gate_artifact_hash` before the listed future rollout stage can start. Empty, stale, or unavailable evidence is a fail-closed future gate.

| Gate | Applies Before | Required Evidence Link and Date | Approver | Current Status | Pass/Fail Criteria |
|---|---|---|---|---|---|
| V2-001 release baseline | Any staging rollout | CI, migration, smoke, release manifest, rollback evidence with `approved_at` | Release manager | BLOCKED: no pass evidence recorded in V2-008 | Pass only if release artifact includes POS migration rollback rehearsal and dashboard smoke proof. |
| V2-004 API baseline | Schema contract merge | API envelope, RLS, request IDs, idempotency, audit, and rate-limit evidence | Platform API owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if generated clients and stable error fixtures pass for all V2-008 routes. |
| V2-026 cashier identity | Any POS token use | POS audience token, terminal binding, device posture, revocation, and step-up registry evidence | Security owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if target-bound supervisor step-up and offline revocation behavior are tested. |
| V2-048 flags | Shadow enablement | Tenant/outlet/terminal scoped flag, kill-switch, and audit evidence | Release manager | BLOCKED: no pass evidence recorded in V2-008 | Pass only if flags disable new sessions and finalization while preserving recovery reads. |
| V2-050 route versioning | API contract merge | `/v1` compatibility, deprecation, and generated client evidence | Platform API owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if OpenAPI diff is reviewed and backward-incompatible changes fail CI. |
| V2-051 events | Observability merge | Event schemas, dashboard fixtures, privacy review, and compatibility tests | Analytics owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if every event in this spec has producer, consumer, payload, and privacy tests. |
| V2-052 retention | Production data migration | Retention class, legal hold, export/erasure, and log redaction evidence | Privacy/security owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if every POS table, event, log, and artifact has a retention class. |
| V2-002 ERPNext connector | Future coexistence-live finalization only if native scope is reopened | Connector idempotency, tenant context, and Sales Invoice RPC evidence | Future connector owner | FUTURE-DISABLED: no current pass evidence required | Pass only if retry after ERP commit returns the original invoice without duplicate submit. |
| V2-003 stock reservation | Coexistence-live finalization | Reservation API, lineage, fractional quantity, and concurrency evidence | Inventory owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if reservation precedes submit and unknown stock blocks invoice creation. |
| V2-009 store-edge | Future hardware-backed staging only if POSNext scope is reopened | Scanner, scale, printer, command idempotency, health, and LAN auth evidence | Store-edge owner | FUTURE-DISABLED: no current pass evidence required | Pass only if POSNext has no hardware driver code and print retry uses the same command payload. |
| V2-024 catalog/listing | Barcode validation | Listing snapshot, GTIN/PLU, MRP, UOM, quantity precision, and duplicate SKU evidence | Catalog owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if duplicate listing, wrong outlet, stale PLU rule, and MRP cases fail closed. |
| V2-039 price snapshot | Line add and finalize | Immutable POS price/tax snapshot, discount, MRP, and stale-price evidence | Pricing owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if V2-008 never overrides price and recomputes manual weight totals from server snapshot. |
| V2-040 GST invoice | Any final tax invoice/print | Invoice number, row, PDF/QR, receipt payload, reprint, and offline lease evidence | Finance/tax owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if invoice numbers are server allocated and duplicate reprints are marked. |
| V2-056 GST rate change | Production tax behavior | GST rate pinning and in-flight bill evidence | Finance/tax owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if long-open bill and rate-change fixtures produce deterministic results. |
| V2-057 stock correction | Stock correction request | Approval/application contract and audit evidence | Inventory operations owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if finalization waits for an applied correction before reservation retry. |
| V2-062 outlet authorization | Multi-outlet tenant rollout | Outlet table, authorization, and cross-outlet denial evidence | Tenant platform owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if same-tenant outlet A staff cannot view, replay, reprint, or finalize outlet B sessions. |
| V2-017 replacement reconciliation | Future replacement candidate only if POSNext scope is reopened | Parallel-run reconciliation evidence | Store operations platform owner | FUTURE-DISABLED: no current pass evidence required | Pass only after two clean coexistence weeks and no unreconciled POSNext deltas. |
| V2-023 launch approval | Coexistence-live and replacement | Pilot support staffing, waiver handling, production go/no-go, owner/operator signoff | Release manager and support lead | BLOCKED: no pass evidence recorded in V2-008 | Pass only if support roster, hardware spares, rollback rehearsal, and communications are attached. |
| Tender-evidence acceptance | Coexistence-live finalization | Finance/operations signoff for cash, external UPI, and external card evidence-only controls | Finance operations owner | BLOCKED: no pass evidence recorded in V2-008 | Pass only if settlement handoff owner accepts duplicate-reference controls and exception review SLA. |
| `remaining_gates.md` availability/supersession | Any production traffic | Either the missing file with contents mapped into this matrix, or signed release-manager decision that the V2-008 go/no-go artifact supersedes it, with `approved_at` | Release manager | BLOCKED: referenced file unavailable and no supersession decision recorded | Pass only if the missing artifact is supplied or explicitly replaced; no Definition of Done may rely on an unavailable file. |
| V2-008 go/no-go artifact | Any production traffic | Single artifact containing all rows above, approvers, dates, evidence URIs, and hash | Release manager | BLOCKED: artifact not present in V2-008 | Pass only if every required gate is pass; any blocked, missing, or expired row prevents rollout. |

## User Journeys

These journeys are paused future-reference flows and are not current BYO ERP pilot requirements.

1. Cashier opens a shift on a registered terminal, scans standard and price-embedded labels, records tender, finalizes, receives the original Sales Invoice response, and prints through store-edge.
2. Scanner or scale is unavailable: cashier uses keyboard entry or supervisor-approved manual weight; hardware evidence gaps are recorded.
3. Printer fails after invoice submit: session becomes `print_pending`; retry uses the original invoice payload and never submits another Sales Invoice.
4. Network is offline: terminal uses fresh signed cache, assigns deterministic offline bill id, prints a provisional receipt, and replays FIFO after reconnect.
5. Operator starts in shadow mode, enables coexistence-live for one terminal, keeps legacy POS available, and uses nightly coexistence reports for replacement evidence.

## Functional Requirements

The requirements below are paused future-reference requirements only. They are not current implementation blockers, and no POSNext fork, ERPNext Sales Invoice submit path, POS migration, or cashier-flow route is required by current V2 scope.

- FR-001: Future POSNext custom code must live under isolated fork modules. Any upstream POSNext patch requires reviewer, date, reason, and rollback note if POSNext scope is reopened.
- FR-002: Billing modes are `shadow`, `coexistence_live`, and `replacement_candidate`. `replacement_candidate` cannot create production traffic while `pos.replacement_candidate.enabled=false`.
- FR-003: `shadow` validates scanner, price, stock, GST payload, and print payload, but creates no Sales Invoice, tax invoice, or stock movement.
- FR-004: Future `coexistence_live` would create official ERPNext Sales Invoices only for bills processed through POSNext. This mode is paused and unavailable in current V2 scope.
- FR-005: A cashier cannot start a bill unless token audience is `pos`, terminal is active, terminal belongs to the requested tenant/outlet, cashier has `pos.bill.write`, and device posture satisfies policy.
- FR-006: A bill is immutable after first line add for `tenant_id`, `outlet_id`, `terminal_id`, `pos_profile_id`, `cashier_actor_id`, `shift_id`, and `billing_session_id`.
- FR-007: The browser generates `billing_session_id` at Begin Bill and sends an opaque `Idempotency-Key` header on every mutating request. Refresh, retry, and offline replay reuse the same header value for the same logical request; no POS request body carries an idempotency key.
- FR-008: Barcode input is parsed by the shared parser package and then validated server-side before a line becomes billable.
- FR-009: EAN-13 in-store prefixes `20` through `29` are tenant/outlet-configured price/weight labels. Prefix, PLU length, check digit, decimal position, and rule version are not hard-coded in POS UI.
- FR-010: Price-embedded labels are accepted only when PLU maps to one active sellable listing for the outlet, quantity/UOM is valid, computed price matches current POS price snapshot within one paise rounding tolerance, and selling price does not exceed applicable MRP.
- FR-011: Barcode validation results include `matched`, `standard_gtin_matched`, `manual_match_required`, `unknown_plu`, `duplicate_listing`, `wrong_outlet`, `stale_label`, `price_mismatch`, `mrp_mismatch`, `restricted_sku`, and `requires_supervisor`.
- FR-012: Restricted SKUs always fail closed in V2-008. No supervisor override exists in this spec.
- FR-013: Raw scanner output, parser output, and scale reading are evidence only. Final line snapshot is server-owned.
- FR-014: Quantities use fixed precision: `qty_milliunits BIGINT` plus `uom`, or `NUMERIC(14,3)` plus `uom`. Floating point quantities are forbidden.
- FR-015: Future POSNext contains no hardware drivers. Scanner, scale, printer, cash drawer, and hardware status use V2-009 APIs if POSNext scope is reopened.
- FR-016: Store-edge unavailable must not hide submitted invoices. Scanner falls back to keyboard; scale fallback requires listing policy, hardware failure evidence, and supervisor step-up; printer failure leaves `print_pending`.
- FR-017: Finalization reserves stock before Sales Invoice submit. Unknown or unavailable stock blocks invoice creation.
- FR-018: Physical item present with stale system stock can create a V2-057 stock correction request. V2-057 approval/application must complete before reservation retry.
- FR-019: Future finalization would submit one ERPNext Sales Invoice through the approved connector endpoint. This path is paused; generic browser-side Frappe Sales Invoice insert remains forbidden and no current submit endpoint is required.
- FR-020: POS Sales Invoice idempotency uses the shared V2-004 `idempotency_record` primary key `(tenant_id, scope='pos.sales_invoice_submit', key=<Idempotency-Key header>)` with a server-computed `request_hash` over bill lines, tender rows, tax snapshot ids, reservation ids, offline bill id, terminal id, outlet id, and schema version.
- FR-021: Same `Idempotency-Key` header and same server `request_hash` returns original session, Sales Invoice, tax invoice state, and print state. Same header key plus a different server canonical `request_hash` returns the V2-004 HTTP 409 `idempotency.key_reuse`.
- FR-022: Browser or network failure after ERP commit recovers through connector idempotency lookup, not a second invoice.
- FR-023: Future GST bill printing consumes V2-040 payload and sends a structured print command to V2-009. POSNext does not render ESC/POS bytes if reopened.
- FR-024: Offline finalized bills are stored in the terminal durable queue with FIFO sequence, bill hash, cache version, tender evidence, and the opaque `Idempotency-Key` header value needed for replay. Queue entries include no bearer tokens, and the header value is sent only as an HTTP header during replay.
- FR-025: Offline mode prints a provisional receipt only unless V2-040 and finance/legal later approve a terminal-bound offline invoice-number lease. Browser-local invoice counters are forbidden.
- FR-026: Offline replay submits queued bills FIFO. Later bills wait until earlier bills are accepted, cancelled by supervisor, or moved to manual reconciliation.
- FR-027: Offline conflict results are visible and never silently delete a cashier-completed bill.
- FR-028: Tender rows record cash, external UPI reference, or external card reference evidence only. No payment-provider capture is created.
- FR-029: Cash close is excluded. No day-end drawer balancing or cashier accountability report is produced by V2-008.
- FR-030: All POS data and jobs are tenant and outlet isolated. Same-tenant staff assigned to outlet A cannot view, replay, reprint, or adjust outlet B sessions without explicit multi-outlet capability.
- FR-031: Price override is excluded from V2-008. No API accepts an override amount, no permission grants override authority, and any attempted override returns `pos.price_override_not_supported`, emits `pos.price_override.denied`, and leaves bill state unchanged.
- FR-032: Manual weight is allowed only for listings with `manual_weight_allowed=true` and a configured `pos_manual_weight_max_milliunits`. The approval payload is bound to `tenant_id`, `outlet_id`, `terminal_id`, `session_id`, `line_no`, `listing_id`, `entered_qty_milliunits`, `scale_evidence_id`, `reason_code`, and `expires_at`; it requires a single-use V2-026 supervisor step-up token. The server recalculates line total and GST from the current V2-039/V2-040 snapshot and rejects missing policy, expired approval, changed bill hash, or quantity above `min(listing.pos_manual_weight_max_milliunits, tenant_policy.manual_weight_max_milliunits)`.
- FR-033: Tender evidence is mandatory before finalization. Cash tenders require cashier confirmation and till identifier; external UPI/card references require normalized reference text, hashed reference, masked suffix, rail/provider hint, and duplicate-reference check. Raw card PAN, UPI handle secrets, bank credentials, and payment screenshots are forbidden.
- FR-034: External UPI/card reference hashes are unique for `(tenant_id, tender_type, external_reference_hash)` across retained POS tender rows. Duplicate references return `pos.tender_duplicate_reference`, mark the session `tender_exception`, and block invoice submit until supervisor/support review resolves the exception.
- FR-035: Finalization requires `pos.bill.finalize` in addition to same-terminal/session guards. Missing finalize capability returns `auth.capability_missing` before reservation or connector calls.
- FR-036: Support-assisted replay and manual reconciliation require a support case, reason code, redacted diagnostics view, immutable audit, and the deterministic support SOP in this spec. Support cannot create a second Sales Invoice or edit browser-local queue payloads.

## Non-Functional Requirements

- Online scan-to-line validation p95 is 250 ms excluding LAN scanner delivery.
- Future online finalization p95 is 1500 ms excluding ERPNext submit latency and printer spool latency; UI shows stable processing state after 500 ms if reopened.
- Duplicate finalization under double keypress, refresh, retry, or offline replay creates exactly one Sales Invoice.
- POS APIs fail closed for auth, tenancy, outlet, price, stock, restricted SKU, GST, idempotency, and audit-write failures.
- Offline cache used for finalization is signed, terminal-bound, and no older than 12 hours unless tenant policy sets a shorter limit.
- Logs, traces, queue payloads, browser crash reports, and hardware events exclude bearer tokens, raw payment credentials, full customer phone numbers, full addresses, GSTN secrets, and raw invoice PDFs.

## Domain Invariants

- A POS billing session belongs to exactly one tenant, one outlet, one terminal, one cashier shift, and one cashier actor.
- `outlet_id` is part of every POS bill, line, tender, scan event, print job, offline replay, stock correction request, and audit row.
- A future submitted POS bill has one and only one ERPNext Sales Invoice reference.
- Sales Invoice submit requires current server validation for catalog, price, tax, MRP, stock, and restricted SKU status.
- Search indexes, local cache, scanner output, scale output, and legacy POS data are not billing authority.
- Unknown stock is unavailable stock unless a V2-057 stock correction has already applied.
- Invoice numbers are allocated only by V2-040 server logic or a future V2-040 approved lease. Browser-local counters are forbidden.
- Feature flags can block new sessions/finalization but cannot hide existing bills, offline queues, idempotency records, print jobs, audit, or recovery actions.

## Source of Truth and Read/Write Paths

V2-008 owns only POS billing-session workflow state, cashier-facing bill lines after server validation, tender evidence rows, POS audit rows, POS support actions, and POS recovery queues. It consumes authoritative commerce facts from upstream systems and must fail closed when an upstream source of truth is unavailable.

| Domain Fact | Source of Truth | V2-008 Read Path | V2-008 Write Path | Fail-Closed Behavior |
|---|---|---|---|---|
| Identity, POS audience token, terminal binding, step-up | V2-026 | Token validation and step-up verification on every mutation | None | Deny action before bill mutation |
| Feature flags and rollout stage | V2-048 | Flag lookup by tenant/outlet/terminal/action | Audit rollout decisions only | Disable new sessions/finalize; keep recovery reads |
| Catalog/listing/GTIN/PLU/UOM/MRP | V2-024 | Server-side listing snapshot lookup | None | Reject line with stable validation result |
| Price, discount, tax snapshot | V2-039 plus V2-040/V2-056 for tax/invoice | Server-side frozen snapshot lookup | Store referenced snapshot ids on POS line/session | Reject line/finalize on stale or unavailable snapshot |
| Stock availability and reservation | V2-003 | Reservation and lineage API | Reserve/release through V2-003 only | Block invoice submit |
| Stock correction application | V2-057 | Correction state lookup | Request correction only | Wait until applied; no local inventory adjustment |
| ERPNext Sales Invoice | Future V2-002 connector and ERPNext | Future connector idempotency lookup | Future connector submit through approved operation only if reopened | Recover original result or manual reconcile; no duplicate submit |
| GST invoice number and print payload | V2-040 | Tax invoice/receipt payload lookup | Request/attach tax invoice state through V2-040 | No final tax invoice/print; provisional receipt only where allowed |
| Hardware scanner/scale/printer status | V2-009 store-edge | Store-edge health/evidence APIs | Print command through V2-009 only | Keyboard/manual fallback or print_pending |
| POS workflow state | V2-008 POS tables | POS API/session reads | POS API/workers under RLS and audit | Move to visible recovery state |
| Events and analytics schema | V2-051 | Registry validation and dashboard queries | Outbox publish from POS API/workers | Critical audit/security events fail closed; analytics retry |
| Retention/legal hold | V2-052 | Retention policy lookup | Tag rows/events/artifacts with class | Production data migration blocked until approved |

Read/write path rules:

- Future browser POS UI never writes ERPNext, inventory, tax invoice, hardware, or support state directly.
- Workers reload trusted session, tenant, outlet, terminal, and queue rows before mutation; queued tenant ids are hints, not authority.
- Support APIs may repair POS state to match higher-precedence records but may not mutate upstream invoices, stock, tax, or price facts.
- Analytics and dashboards are derived from events/read models and cannot become billing authority.

## Data Model

| Entity | Required Fields | Constraints | Owner |
|---|---|---|---|
| `pos_terminal` | `id`, `tenant_id`, `outlet_id`, `terminal_code`, `status`, `auth_tier`, `device_public_key_id`, `hardware_profile_id`, `last_seen_at`, `version` | Unique `(tenant_id, outlet_id, terminal_code)`; active terminal required | V2-008 consumes V2-026/V2-009 |
| `pos_cashier_shift` | `id`, `tenant_id`, `outlet_id`, `terminal_id`, `cashier_actor_id`, `opened_at`, `closed_at`, `status`, `version` | One open shift per terminal | V2-008 |
| `pos_billing_session` | `id`, `tenant_id`, `outlet_id`, `terminal_id`, `shift_id`, `cashier_actor_id`, `mode`, `state`, `source_channel`, `sales_invoice_id`, `tax_invoice_id`, `reservation_id`, `offline_bill_id`, `bill_hash`, `total_paise`, `finalize_idempotency_record_scope`, `finalize_idempotency_record_ref_hash`, `created_at`, `updated_at`, `version` | No raw idempotency-key uniqueness; invoice-submit replay/conflict authority is the shared V2-004 `idempotency_record`; unique offline bill per terminal | V2-008 |
| `pos_bill_line` | `session_id`, `tenant_id`, `outlet_id`, `line_no`, `listing_id`, `erp_item_code`, `qty_milliunits` or `quantity`, `uom`, `unit_price_paise`, `mrp_paise`, `discount_paise`, `hsn_code`, `gst_rate_version`, `restricted_sku_state`, `barcode_validation_id`, `manual_weight_approval_id`, `scale_evidence_id`, `line_hash` | Unique line per session; no floats; paise integers; no price override fields | V2-008 consumes V2-024/V2-039/V2-040 |
| `pos_tender` | `id`, `tenant_id`, `outlet_id`, `session_id`, `type`, `amount_paise`, `external_reference_hash`, `external_reference_suffix`, `provider_hint`, `till_identifier`, `verification_state`, `exception_state`, `collected_at`, `cashier_actor_id` | Tender sum equals bill total; no raw card/UPI credentials; unique retained external reference hash per tenant/type | V2-008 |
| `pos_supervisor_approval` | `id`, `tenant_id`, `outlet_id`, `session_id`, `line_no`, `approval_type`, `target_payload_hash`, `supervisor_actor_id`, `step_up_id`, `reason_code`, `expires_at`, `used_at`, `result` | Single-use target-bound approval; `price_override` is invalid in V2-008 | V2-008 consumes V2-026 |
| `pos_barcode_validation` | `id`, `tenant_id`, `outlet_id`, `session_id`, `raw_barcode_hash`, `raw_barcode_last4`, `parser_version`, `rule_version`, `parsed_plu`, `parsed_qty_milliunits`, `parsed_price_paise`, `result`, `server_listing_id`, `reason_code`, `created_at` | Store hash/suffix unless retention approves raw label | V2-008 |
| `pos_hardware_evidence` | `id`, `tenant_id`, `outlet_id`, `terminal_id`, `session_id`, `device_type`, `device_id`, `store_edge_version`, `payload_hash`, `status`, `captured_at` | No raw device secrets | V2-008 consumes V2-009 |
| `pos_print_job` | `id`, `tenant_id`, `outlet_id`, `session_id`, `tax_invoice_id`, `copy_type`, `print_payload_hash`, `store_edge_command_id`, `state`, `attempt_count`, `last_error_code`, `created_at`, `printed_at` | One original print per tax invoice; duplicate reprints append audit | V2-008/V2-040/V2-009 |
| `pos_offline_replay` | `id`, `tenant_id`, `outlet_id`, `terminal_id`, `offline_bill_id`, `queue_seq`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `offline_payload_hash_sha256`, `cache_version`, `state`, `conflict_code`, `server_session_id`, `created_offline_at`, `replayed_at` | Unique offline bill per terminal; idempotency reference fields and offline payload hash are non-authoritative support metadata; FIFO index | V2-008 |
| `pos_stock_correction_request` | `id`, `tenant_id`, `outlet_id`, `session_id`, `line_no`, `listing_id`, `requested_delta`, `uom`, `reason_code`, `supervisor_actor_id`, `step_up_id`, `stock_adjustment_id`, `state` | Finalization waits for `state='applied'` | V2-008 requests, V2-057 executes |
| `pos_audit_event` | `event_id`, `tenant_id`, `outlet_id`, `session_id`, `actor_id`, `terminal_id`, `action`, `result`, `reason_code`, `safe_payload`, `request_id`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `occurred_at` | Append-only safe payload; stores only non-authoritative idempotency references | V2-008 |
| `pos_support_action` | `id`, `tenant_id`, `outlet_id`, `support_case_id`, `session_id`, `offline_replay_id`, `print_job_id`, `actor_id`, `action`, `reason_code`, `before_state`, `after_state`, `safe_payload`, `created_at` | Case-scoped, redacted, append-only; no payload edits | V2-008 support tooling |
| `pos_coexistence_report` | `id`, `tenant_id`, `outlet_id`, `business_date`, `mode`, `invoice_count`, `legacy_invoice_count`, `gross_total_paise`, `tender_total_paise`, `stock_delta_count`, `print_failure_count`, `offline_conflict_count`, `duplicate_invoice_count`, `manual_adjustment_count`, `readiness_result`, `generated_at` | One report per tenant/outlet/date/mode; privacy-safe aggregates only | V2-008 |

## DDL, RLS, Retention, and Precedence

All POS tables use server-assigned UUID primary keys except line numbers and FIFO queue sequence, `TIMESTAMPTZ` audit timestamps, `BIGINT` paise amounts, fixed-precision quantity columns, explicit enum/check constraints, and additive-only migrations until production rollback has been rehearsed. `tenant_id` and `outlet_id` are `NOT NULL` on every POS table and are included in every primary lookup index. No POS table may store bearer tokens, refresh tokens, raw card data, full UPI handles, GSTN secrets, raw invoice PDFs, or editable browser-local state.

Required indexes and constraints:

- `pos_terminal`: unique `(tenant_id, outlet_id, terminal_code)` and index `(tenant_id, outlet_id, status)`.
- `pos_cashier_shift`: partial unique open-shift index `(tenant_id, outlet_id, terminal_id) WHERE status='open'`.
- `pos_billing_session`: no domain uniqueness on raw idempotency values; replay/conflict authority stays in V2-004 `idempotency_record`; unique `(tenant_id, outlet_id, terminal_id, offline_bill_id)` where offline, and index `(tenant_id, outlet_id, state, updated_at)`.
- `pos_bill_line`: primary key `(tenant_id, session_id, line_no)`, foreign key to session, check `qty_milliunits > 0`, check paise fields `>= 0`, and check no price override column exists.
- `pos_tender`: check `amount_paise > 0`, external reference hash required for `external_upi` and `external_card`, and unique `(tenant_id, type, external_reference_hash)` where external reference hash is present.
- `pos_print_job`: unique original job per `(tenant_id, session_id, tax_invoice_id, copy_type='original')`; duplicate reprints create separate rows with reason.
- `pos_offline_replay`: unique `(tenant_id, outlet_id, terminal_id, offline_bill_id)`, unique `(tenant_id, outlet_id, terminal_id, queue_seq)`, FIFO index `(tenant_id, outlet_id, terminal_id, queue_seq, state)`.
- `pos_supervisor_approval`: unique `step_up_id`, check `approval_type IN ('manual_weight','stock_correction','void_before_submit','duplicate_reprint')`; `price_override` is rejected by constraint and route validation.
- `pos_audit_event` and `pos_support_action`: append-only by policy; application roles have no update/delete grant.

RLS policy matrix:

| Table Family | Cashier | Supervisor | Owner/Operator | Support | System Worker |
|---|---|---|---|---|---|
| Session, lines, tenders | Own active shift and terminal only | Same outlet with capability | Same outlet read; no cashier mutation | Case-scoped redacted read only | Tenant/outlet scoped by trusted job row |
| Offline replay | Own terminal visible; no payload edit | Same outlet conflict review | Same outlet status read | Case-scoped retry/manual reconcile only | FIFO drain by terminal |
| Print jobs | Own submitted session original/retry | Same outlet reprint with reason | Same outlet read/retry | Case-scoped retry only | Dispatch by print job row |
| Audit/support | No direct read except own UI summaries | Same outlet summaries | Same outlet summaries | Case-scoped redacted read/write support action | Append audit only |

Retention classes are delegated to V2-052 and block production until exact durations are approved. V2-008 requires at minimum these classes in the V2-052 artifact: financial invoice lineage for sessions, lines, tenders, print jobs, and connector ids; security audit for auth, denied access, supervisor approvals, and support actions; operational diagnostic for hardware evidence and queue telemetry; and ephemeral offline cache for local terminal payloads. Until the V2-052 artifact passes, production data migration is blocked.

Reconciliation precedence for recovery:

1. Shared V2-004 `idempotency_record` for `(tenant_id, scope='pos.sales_invoice_submit', key=<Idempotency-Key header>)` is the first recovery authority after a finalize attempt.
2. Future ERPNext Sales Invoice is authoritative only when connector lookup verifies tenant, outlet, session, the idempotency record reference, and request hash after POSNext/native connector scope is reopened.
3. V2-040 tax invoice state is authoritative for invoice number, tax payload, original print payload, and duplicate marker after Sales Invoice commit.
4. `pos_billing_session` is authoritative for POS UI state only when it does not conflict with connector or tax invoice records.
5. `pos_print_job` and `pos_offline_replay` are derived recovery queues and cannot prove invoice creation by themselves.

If precedence checks disagree, the system moves the session or replay to `manual_reconciliation_required`, stops new invoice submit for that session, and requires support/finance review using the SOP below. Recovery may repair local POS state to match a verified invoice; it may not create a second invoice, rewrite the original tender evidence, or delete audit/history rows.

## API Contract

All routes use V2-004 envelope, V2-050 versioning, generated/returned correlation ids, stable error codes, and RLS. Mutations require the opaque `Idempotency-Key` header unless marked read-only.

| Method | Path | Auth | Purpose | Stable Errors |
|---|---|---|---|---|
| POST | `/v1/pos/shifts/open` | Staff plus `pos.shift.open` and terminal proof | Open cashier shift | `pos.terminal_inactive`, `pos.cashier_not_outlet_member`, `pos.shift_already_open` |
| POST | `/v1/pos/billing-sessions` | `pos` audience plus `pos.bill.write` | Begin bill | `pos.mode_disabled`, `pos.device_posture_denied`, `tenant.scope_mismatch` |
| POST | `/v1/pos/billing-sessions/{session_id}/lines:validate-barcode` | Same terminal and cashier | Validate barcode/manual code | `pos.barcode_unknown_plu`, `pos.barcode_wrong_outlet`, `pos.barcode_price_mismatch`, `pos.restricted_sku` |
| POST | `/v1/pos/billing-sessions/{session_id}/lines` | Same terminal and cashier | Add validated line | `pos.validation_required`, `price.snapshot_stale`, `pos.mrp_exceeded` |
| PATCH | `/v1/pos/billing-sessions/{session_id}/lines/{line_no}` | Same terminal and cashier | Change quantity or void unsubmitted line | `pos.line_locked`, `pos.supervisor_required`, `pos.quantity_invalid` |
| POST | `/v1/pos/billing-sessions/{session_id}/stock-corrections` | Cashier plus supervisor step-up | Request V2-057 stock correction | `pos.stock_correction_unavailable`, `auth.step_up_required`, `inventory.adjustment_rejected` |
| POST | `/v1/pos/billing-sessions/{session_id}/reserve` | Same terminal and cashier | Reserve stock | `inventory.insufficient_stock`, `inventory.validation_unknown`, `pos.bill_hash_changed` |
| POST | `/v1/pos/billing-sessions/{session_id}/finalize` | Same terminal and cashier plus `pos.bill.finalize` | Submit Sales Invoice, resolve tax invoice state, create print job | `auth.capability_missing`, `idempotency.key_reuse`, `inventory.reservation_expired`, `invoice.submit_failed_recoverable`, `gst.invoice_number_unavailable`, `pos.tender_exception_unresolved` |
| POST | `/v1/pos/billing-sessions/{session_id}/print-jobs` | Same outlet staff plus capability | Print original, retry, or duplicate reprint | `pos.print_original_already_spooled`, `pos.printer_unavailable`, `pos.reprint_requires_reason` |
| POST | `/v1/pos/offline-replays` | Terminal-bound token after reconnect | Submit one offline bill FIFO | `pos.offline_fifo_violation`, `pos.offline_cache_expired`, `pos.offline_manual_reconcile_required` |
| POST | `/v1/pos/offline-replays/{replay_id}:retry` | Support case plus `pos.support.replay_retry` | Retry or move one replay using support SOP | `support.case_required`, `pos.offline_fifo_violation`, `pos.offline_manual_reconcile_required`, `auth.capability_missing` |
| POST | `/v1/pos/billing-sessions/{session_id}:manual-reconcile` | Support case plus `pos.support.manual_reconcile` | Record reconciliation decision and repair state without duplicate invoice | `support.case_required`, `pos.reconcile_invalid_precedence`, `pos.invoice_duplicate_risk`, `auth.capability_missing` |
| GET | `/v1/pos/billing-sessions/{session_id}` | Outlet POS/support/owner capability | Retrieve session and recovery state | `pos.session_not_found`, `tenant.scope_mismatch`, `outlet.scope_mismatch` |
| GET | `/v1/pos/terminals/{terminal_id}/hardware-status` | Terminal or outlet operator | Return V2-009 hardware summary | `pos.edge_unreachable`, `pos.terminal_not_registered` |

## OpenAPI Components and Route Schemas

The following schemas are the minimum OpenAPI contract. Generated TypeScript clients, server validators, and golden request/response fixtures are required before schema merge. Every response uses the V2-004 envelope `{ request_id, data, error }`; errors use stable code, message key, retryability, and safe details only.

Common headers:

- `Authorization: Bearer <pos-audience-token>` is required except connector/system worker calls that use service principal credentials.
- `Idempotency-Key` is required for every `POST` and `PATCH`; GET routes reject it if it conflicts with cache semantics.
- `X-Request-Id` and `X-Correlation-Id` are optional correlation headers. Ingress generates them when absent, returns them in the envelope, and propagates them to connector, worker, print, audit, and event records.
- `If-Match-Version` is required for line mutation and support reconciliation where optimistic locking applies.

Canonical request hash:

- Hash input is RFC 8785 canonical JSON containing `method`, versioned path template, path params, sorted query params, `tenant_id`, `outlet_id`, request body after server-side defaults, idempotency scope, terminal id, offline bill id when present, and schema version.
- Excluded fields: `Authorization`, `X-Request-Id`, `X-Correlation-Id`, network metadata, generated timestamps, response-only fields, and any client operation/correlation identifiers.
- Algorithm is `SHA-256` lowercase hex stored as V2-004 `idempotency_record.request_hash`.
- Same `Idempotency-Key` header and same hash returns the original response with `Idempotency-Replayed: true`; same header key plus a different server canonical `request_hash` returns the V2-004 HTTP 409 `idempotency.key_reuse`.
- Offline payload evidence fields such as `offline_payload_hash_sha256` are excluded from replay, conflict, and request-hash authority.

Route schema table:

| Route | Producer -> Consumer / Owner | Request Schema | Success Schema and Status | Error, Privacy, and Idempotency |
|---|---|---|---|---|
| `POST /v1/pos/shifts/open` | POS UI -> POS API / V2-008 | `OpenShiftRequest { tenant_id, outlet_id, terminal_id, cashier_actor_id, device_posture_id }` | `201 OpenShiftResponse { shift_id, status, opened_at, token_expires_at }` | Fails before shift write on terminal/cashier mismatch. Audit `pos.shift.opened`. No PII beyond actor ids. Idempotency scope `pos.shift.open`. |
| `POST /v1/pos/billing-sessions` | POS UI -> POS API / V2-008 | `BeginBillRequest { tenant_id, outlet_id, terminal_id, shift_id, mode, billing_session_id }` | `201 BillingSessionResponse { session_id, state, immutable_context, mode, version }` | Rejects disabled mode or posture. Audit/event `pos.session.started`. Idempotency scope `pos.billing_session.begin`; authority is the shared V2-004 record keyed by the `Idempotency-Key` header. |
| `POST /v1/pos/billing-sessions/{session_id}/lines:validate-barcode` | POS UI -> POS API / V2-008 with V2-024/V2-039 | `ValidateBarcodeRequest { raw_barcode, parser_version, rule_version_hint, entry_method, hardware_evidence_id? }` | `200 BarcodeValidationResponse { validation_id, result, listing_snapshot?, parsed_qty_milliunits?, parsed_price_paise?, reason_code, requires_supervisor }` | Stores raw barcode hash/suffix only. Result taxonomy uses `mrp_mismatch` as the only MRP mismatch enum. Idempotency scope `pos.line.validate`. |
| `POST /v1/pos/billing-sessions/{session_id}/lines` | POS UI -> POS API / V2-008 | `AddLineRequest { validation_id, listing_id, qty_milliunits, uom, manual_weight_approval_id? }` | `201 BillLineResponse { line_no, server_line_snapshot, line_hash, session_version }` | Price is server-derived. Price override fields are rejected with `pos.price_override_not_supported`. Idempotency scope `pos.line.add`. |
| `PATCH /v1/pos/billing-sessions/{session_id}/lines/{line_no}` | POS UI -> POS API / V2-008 | `MutateLineRequest { operation: 'change_quantity'|'void_before_submit', qty_milliunits?, reason_code?, supervisor_approval_id? }` | `200 BillLineResponse { line_no, server_line_snapshot, line_hash, session_version }` | Requires `If-Match-Version`. Submitted/reserved lines return `pos.line_locked`. Idempotency scope `pos.line.mutate`. |
| `POST /v1/pos/billing-sessions/{session_id}/stock-corrections` | POS UI -> POS API -> V2-057 / V2-008 requests, V2-057 executes | `StockCorrectionRequest { line_no, listing_id, requested_delta_milliunits, uom, reason_code, supervisor_step_up_token }` | `202 StockCorrectionResponse { request_id, state, v2_057_reference }` | Finalization waits for V2-057 `applied`. Audit `pos.stock_correction.requested`. Idempotency scope `pos.stock_correction.request`. |
| `POST /v1/pos/billing-sessions/{session_id}/reserve` | POS UI -> POS API -> V2-003 / Inventory owner | `ReserveRequest { session_id, bill_hash, lines[], tax_snapshot_ids[] }` | `200 ReserveResponse { reservation_id, expires_at, reserved_lines[], bill_hash }` | Unknown stock is unavailable. No invoice side effects. Idempotency scope `pos.stock.reserve`. |
| `POST /v1/pos/billing-sessions/{session_id}/finalize` | POS UI -> POS API -> connector/V2-040/V2-009 / V2-008 | `FinalizeRequest { session_id, bill_hash, reservation_id, tenders[], tax_snapshot_ids[], print_requested }` | `200 FinalizeResponse { session_id, state, sales_invoice_id, tax_invoice_id?, print_job_id?, recovery_state }` | Requires `pos.bill.finalize`, resolved tender evidence, audit pre-write, reservation, and connector idempotency lock before ERP submit. Idempotency scope `pos.sales_invoice_submit`; no body idempotency field is accepted. |
| `POST /v1/pos/billing-sessions/{session_id}/print-jobs` | POS UI/support -> POS API -> V2-009 / V2-008/V2-040 | `PrintJobRequest { tax_invoice_id, copy_type: 'original'|'duplicate', reason_code?, support_case_id? }` | `202 PrintJobResponse { print_job_id, state, store_edge_command_id?, copy_type }` | Original is unique; duplicate requires reason and marker. No raw PDF in logs. Idempotency scope `pos.print_job.create`. |
| `POST /v1/pos/offline-replays` | Terminal replay -> POS API / V2-008 | `OfflineReplayRequest { terminal_id, offline_bill_id, queue_seq, cache_version, offline_payload_hash_sha256, bill_payload, tender_payload, signed_cache_proof }` | `202 OfflineReplayResponse { replay_id, state, server_session_id?, conflict_code? }` | FIFO enforced per terminal. Queue payload must not contain bearer tokens. `offline_payload_hash_sha256` is payload evidence only; replay authority is the V2-004 `idempotency_record.request_hash` for scope `pos.offline_replay.submit`. |
| `POST /v1/pos/offline-replays/{replay_id}:retry` | Support console -> POS API / V2-008 support | `SupportReplayRetryRequest { support_case_id, reason_code, expected_state, action: 'retry'|'mark_manual_reconcile' }` | `202 SupportActionResponse { support_action_id, replay_id, before_state, after_state }` | Case-scoped redacted access; cannot edit bill payload. Audit/event `pos.support_action.recorded`. Idempotency scope `pos.support.replay_retry`. |
| `POST /v1/pos/billing-sessions/{session_id}:manual-reconcile` | Support console -> POS API / V2-008 support and finance | `ManualReconcileRequest { support_case_id, reason_code, decision, connector_lookup_id?, erp_sales_invoice_id?, tax_invoice_id?, notes_safe }` | `200 ManualReconcileResponse { support_action_id, session_id, before_state, after_state, recovery_state }` | Must follow precedence table. Rejects duplicate invoice risk. Notes are redacted and safe-field only. Idempotency scope `pos.support.manual_reconcile`. |
| `GET /v1/pos/billing-sessions/{session_id}` | POS UI/support/owner -> POS API / V2-008 | Query `{ include: 'lines,tenders,print,replay,audit_summary' }` | `200 BillingSessionDetail { session, lines[], tenders_masked[], print_jobs[], replay_state?, audit_summary }` | Support sees only masked/redacted fields and must provide case id. No idempotency header. |
| `GET /v1/pos/terminals/{terminal_id}/hardware-status` | POS UI/operator -> POS API -> V2-009 / Store-edge owner | Query `{ outlet_id }` | `200 HardwareStatusResponse { terminal_id, store_edge_version, scanner, scale, printer, last_seen_at }` | No device secrets or LAN credentials returned. No idempotency header. |

Generated client compatibility acceptance:

- OpenAPI schema diff must fail CI on removed fields, changed enum names, changed error codes, or changed idempotency scopes.
- Golden fixtures must cover one success and one stable error for every route above.
- Server validators must reject unknown money/quantity override fields, raw credential fields, raw card data, and raw invoice/PDF blobs.

## Connector Boundary

The future POS finalize route would call one connector-owned operation, `connector_app.api.pos_submit_sales_invoice`, or accepted equivalent. The call includes tenant, outlet, session, reservation, frozen lines, tender rows, tax snapshot ids, source channel, request hash, and non-authoritative idempotency record reference. Direct browser access to generic Frappe Sales Invoice insert remains forbidden; no current POS finalize connector route is required.

## Tender Evidence and Fraud Controls

V2-008 does not capture or settle payments. It can create an official invoice only after the tender evidence gate passes, and the finance operations owner accepts that the tenant/operator is accountable for cash and external-reference reconciliation outside V2-008.

Tender validation:

- Tender rows must total exactly `pos_billing_session.total_paise` before reservation or finalize.
- Cash tender requires `till_identifier`, cashier confirmation, amount in paise, and `verification_state='cashier_attested'`.
- External UPI/card tender requires `provider_hint`, normalized reference text, `external_reference_hash`, `external_reference_suffix`, and `verification_state='unverified_external'` unless a future payment-owner spec adds provider verification.
- Normalization trims leading/trailing whitespace, uppercases ASCII letters, removes internal spaces and hyphens, and rejects strings below 6 or above 64 characters before HMAC-SHA256 hashing with the tenant-scoped tender hash key.
- Raw payment credentials, card PAN, CVV, full UPI handle, payment screenshots, and bank statements are forbidden in API bodies, logs, events, support notes, and queue payloads.

Fraud and exception handling:

- Duplicate external reference hash within retained tenant tender rows blocks finalize with `pos.tender_duplicate_reference`.
- Invalid reference shape blocks finalize with `pos.tender_reference_invalid`.
- Tender amount mismatch blocks finalize with `pos.tender_total_mismatch`.
- Cashier actor mismatch between session and tender blocks finalize with `pos.tender_cashier_mismatch`.
- Any tender exception emits `pos.tender.exception_flagged`, moves the session to `tender_exception`, and requires supervisor/support review before retry.
- Support review can mark an exception `accepted_for_tenant_settlement`, `cancelled_before_invoice`, or `manual_reconciliation_required`; accepted exceptions preserve the original tender evidence and reason code.

Settlement handoff:

- Nightly coexistence report includes tender totals by type, duplicate-reference count, accepted exception count, unresolved exception count, and gross invoice totals.
- This report is a handoff artifact, not a drawer close or payment settlement system.
- Finance operations must define the owner and SLA for reviewing external-reference exceptions before `coexistence_live` can create official invoices.

## State Machines

### Billing Session

| State | Allowed Transitions | Guard |
|---|---|---|
| `draft` | `line_validating`, `cancelled_before_submit` | Active shift, same cashier, active terminal |
| `line_validating` | `priced`, `draft`, `manual_match_required` | Server validation complete |
| `priced` | `stock_reserved`, `offline_queued`, `tender_exception`, `cancelled_before_submit` | Tender total equals bill total; snapshots current; tender evidence valid |
| `tender_exception` | `priced`, `manual_reconciliation_required`, `cancelled_before_submit` | Supervisor/support decision with reason; no invoice submit while unresolved |
| `stock_reserved` | `invoice_submitting`, `reservation_released` | Reservation active and bill hash unchanged |
| `invoice_submitting` | `invoice_submitted`, `manual_reconciliation_required` | Connector idempotency record locked |
| `invoice_submitted` | `print_pending`, `completed` | Tax invoice or receipt payload available |
| `print_pending` | `completed`, `print_failed_retryable` | V2-009 print result |
| `offline_queued` | `offline_replaying`, `offline_cancelled_by_supervisor` | Reconnect, auth refreshed, FIFO order |
| `offline_replaying` | `invoice_submitted`, `manual_reconciliation_required` | Server accepts or returns conflict |
| `manual_reconciliation_required` | `invoice_submitted`, `cancelled_after_review` | Supervisor/support decision |
| `completed` | `duplicate_reprint_requested` | Submitted invoice immutable |

Forbidden transitions include `draft -> invoice_submitted`, `priced -> invoice_submitted`, `offline_queued -> completed` without replay, line edits after `stock_reserved`, cross-outlet access, and any new Sales Invoice submit after `invoice_submitted`.

### Print Job

| State | Allowed Transitions | Rules |
|---|---|---|
| `queued` | `spooling`, `failed_retryable` | Payload hash from V2-040 receipt payload |
| `spooling` | `printed`, `failed_retryable`, `failed_terminal` | Store-edge command id recorded |
| `failed_retryable` | `queued`, `cancelled_by_operator` | Retry uses same invoice payload |
| `printed` | terminal | Reprint creates new duplicate job |

### Offline Replay

| State | Allowed Transitions | Rules |
|---|---|---|
| `local_queued` | `submitted_to_server` | FIFO enforced |
| `submitted_to_server` | `accepted`, `conflict_manual_reconcile`, `retryable_error` | Same key and bill hash |
| `retryable_error` | `submitted_to_server`, `conflict_manual_reconcile` | Backoff and visible state |
| `conflict_manual_reconcile` | `accepted_after_adjustment`, `cancelled_after_review` | Supervisor/support reason required |

## Background Jobs and Async Work

| Job | Trigger | Idempotency | Recovery |
|---|---|---|---|
| `pos.offline-replay-drain` | Terminal reconnect or scheduled sweep | `pos.offline_replay:{terminal_id}:{offline_bill_id}` | Support resumes or marks manual with reason |
| `pos.print-dispatch` | Finalize or reprint | `pos.print:{print_job_id}` | Operator retries after hardware recovers |
| `pos.idempotency-reconcile` | Every 5 minutes | `pos.idempotency_reconcile:{cursor}` | Connector lookup and session repair |
| `pos.hardware-heartbeat-check` | Every minute | heartbeat timestamp | Operator hardware alert |
| `pos.coexistence-reconciliation-report` | Nightly during shadow/coexistence | `pos.coexistence_report:{date}` | Required before replacement gate |

Workers derive tenant/outlet from trusted rows, set tenant context for one tenant unit at a time, clear tenant context after each unit, and never trust queue payload tenant ids without reloading referenced objects.

## Support and Manual Reconciliation SOP

Support access is case-scoped and redacted. A support engineer can view diagnostics, retry eligible replay/print jobs, or record a reconciliation decision only when the support case references the same `tenant_id`, `outlet_id`, and `session_id` or `offline_replay_id`, and the actor has the exact capability for that action. Platform admins without a case have no POS diagnostic access.

Support case lifecycle:

| State | Entry | Allowed Next States | Required Evidence |
|---|---|---|---|
| `opened` | Operator, alert, or support creates case | `triaged`, `closed_no_action` | Tenant, outlet, safe user report or alert id |
| `triaged` | Support validates scope and redaction | `action_pending`, `escalated_finance`, `escalated_engineering`, `closed_no_action` | Reason code and affected session/replay/job |
| `action_pending` | Retry or reconciliation action is selected | `resolved`, `manual_reconciliation_required`, `escalated_finance`, `escalated_engineering` | Before state, action, approver if required |
| `resolved` | Action completes and operator confirms | `closed`, `reopened` | After state and customer/operator visible result |
| `closed` | SLA complete | `reopened` | Final reason and audit reference |

Reason codes:

- `offline_replay_conflict`
- `offline_fifo_blocked`
- `connector_lookup_repair`
- `printer_retry_after_submit`
- `duplicate_reprint_request`
- `tender_duplicate_reference`
- `tender_reference_invalid`
- `manual_weight_review`
- `cross_outlet_denial_review`
- `gst_invoice_allocation_failure`
- `migration_backout_recovery`

Manual reconciliation decisions:

| Situation | Required Action | Forbidden Action |
|---|---|---|
| Connector idempotency record has matching Sales Invoice and POS session is stale | Repair POS session to `invoice_submitted` or `print_pending`, attach connector lookup id, emit support action | Submit another Sales Invoice |
| Future ERPNext invoice exists but request hash or outlet does not match | Move to `manual_reconciliation_required`, escalate finance/security, keep POS finalize blocked | Rewrite hash, hide invoice, or auto-link mismatched invoice |
| No connector invoice exists and reservation expired | Revalidate catalog/price/tax/stock, obtain fresh reservation, retry original finalize key only if bill hash is unchanged | Create invoice with a new key for the same bill |
| Offline replay conflicts with current price/stock/tax | Mark replay `conflict_manual_reconcile`, operator decides cancel or approved adjustment under future owner | Silently delete queued bill |
| Print failed after verified invoice submit | Retry same V2-040 payload and V2-009 command idempotency path | Reopen bill lines or resubmit invoice |
| Tender exception exists | Record finance/operations decision and retain original evidence | Edit original tender reference or remove audit event |

Support tool requirements:

- Every support action writes `pos_support_action` and `pos_audit_event` before state mutation.
- Support diagnostics mask external reference text, barcode values, actor contact data, and hardware payloads; only suffixes and hashes are visible.
- Support retries are idempotent by `support_case_id`, action, target id, and expected prior state.
- Support actions emit `pos.support_action.recorded` with safe payload and are included in dashboard and nightly report aggregates.

## Permissions Matrix

| Action | Capability | Denials | Extra Control | Audit Event |
|---|---|---|---|---|
| Open shift | `pos.shift.open` | Customer, picker, rider, cross-tenant staff, inactive cashier | Terminal proof | `pos.shift.opened` |
| Start bill | `pos.bill.write` | Cross-outlet staff; support; owner without cashier role | Device posture | `pos.session.started` |
| Add line | `pos.bill.write` | Other cashier unless transfer recorded | Supervisor step-up if required | `pos.line.added` |
| Price override attempt | none in V2-008 | Everyone, including supervisor and support | Return `pos.price_override_not_supported`; no line mutation | `pos.price_override.denied` |
| Manual weight | `pos.weight_manual.approve` | Cashier alone for weighted items; missing listing policy | Scale failure evidence, target-bound step-up, max quantity policy | `pos.weight_manual.approved` |
| Stock correction request | `pos.stock_correction.request` plus V2-057 permission | Cashier alone; outlet A supervisor for outlet B | Step-up and V2-057 approval | `pos.stock_correction.requested` |
| Finalize bill | `pos.bill.finalize` | Actor not bound to session terminal/shift | Deny if bill hash changed after reserve | `pos.bill.finalize_requested` |
| Future Submit Sales Invoice | system connector principal | Browser direct Frappe insert; support mutation | Idempotency lock | `pos.sales_invoice.submitted` |
| Retry offline replay | terminal or `pos.support.replay_retry` with case | Cashier from another terminal; support without case | FIFO and support case | `pos.offline_replay.retried` |
| Print original | cashier on same shift or system | Cross-outlet staff; unauthenticated LAN caller | Original once | `pos.print.original_requested` |
| Reprint | `pos.bill.reprint` | Cashier alone after original print; support without case | Reason and duplicate marker | `pos.print.reprint_requested` |
| View diagnostics | `pos.session.read` or support case | Customer, unrelated staff, platform admin without case | PII redaction | `pos.session.viewed` |
| Enable replacement candidate | rollout approver plus owner/operator | Cashier, support, platform admin alone | V2-017 and V2-023 evidence | `pos.replacement_candidate.enabled` |

## Security and Privacy

- POS tokens are audience-separated from customer, picker, rider, operator, and admin tokens.
- Token claims include `tenant_id`, `outlet_id`, `terminal_id`, `pos_profile_id`, `cashier_actor_id`, `shift_id`, `device_public_key_id`, `auth_tier`, `aud='pos'`, `scope`, `iat`, and `exp`.
- Token TTL is at most 8 hours and cannot outlive cashier shift.
- Browser local offline storage contains no access tokens, refresh tokens, GSTN credentials, raw card data, or full customer PII.
- Audit rows store barcode hashes and safe suffixes unless retention owner approves raw label storage.
- Support access requires support case id, scoped capability, reason, and audit.
- Supervisor approvals for manual weight, stock correction, void-before-submit, and duplicate reprint use V2-026 single-use target-bound step-up tokens. The token target must include action, tenant, outlet, terminal, session, line, listing when applicable, max quantity when applicable, and expiry.
- Offline cache is signed, terminal-bound, schema-versioned, and hash-chained by queue sequence. Tamper, missing sequence, stale cache, cache eviction, or terminal reassignment moves queued bills to `manual_reconciliation_required` or rejects replay before invoice submit.
- Cashier, supervisor, or terminal revocation discovered on reconnect holds offline replay until support review; replay never bypasses current server-side permission and terminal binding checks.
- Tender external reference hashes use tenant-scoped HMAC-SHA256 keys managed by the security owner. Raw references are processed only in request memory, never logged, and only suffix/hash are stored.
- Support diagnostics are redacted by default and require case scope. Break-glass platform access is outside V2-008 and cannot be used for POS mutation.

## Failure Modes

| Failure | Required Behavior | Recovery |
|---|---|---|
| Double finalize | One idempotency record wins; replay returns original result | No duplicate invoice or original print |
| Browser refresh after ERP commit | Lookup connector idempotency record and repair session | Return committed Sales Invoice |
| Same `Idempotency-Key` reused for changed bill | Reject with V2-004 `idempotency.key_reuse` | Preserve draft; no invoice |
| Stale price label | Return `stale_label` or `price_mismatch`; block line | Reprint shelf label or remove/manual match |
| Restricted SKU | Return `pos.restricted_sku`; block line | Remove item; no override in V2-008 |
| Scale unreachable | Manual entry only by item policy and supervisor step-up | Repair scale; audit manual weight |
| Printer offline after submit | Session `print_pending`; invoice remains submitted | Retry original print |
| Reservation expires | Release stale reservation; require retry with lineage | Revalidate and reserve again |
| Physical item present but system stock zero | No invoice until V2-057 correction applies | Correction then reservation retry |
| Offline bill conflicts on replay | Move to manual reconciliation | Accept after adjustment or cancel with reason |
| Cross-outlet replay | Reject without existence leak | Security alert if repeated |
| GST number unavailable | No final tax invoice or Sales Invoice path that requires number | Retry after V2-040 recovers |
| Audit write fails | Fail closed before invoice submit | Retry after audit recovery |

## Edge Cases

- Barcode maps to multiple active listings in one outlet.
- Price-embedded label has valid check digit but stale rule version.
- MRP missing for a packaged SKU.
- Fractional quantity rounds differently across POS and GST payload.
- Cashier starts online, loses network after tender collection, and reconnects.
- Printer prints successfully but store-edge response times out.
- Terminal moves to another outlet without re-registration.
- Cashier permission is revoked while offline queue exists.
- Feature flag disabled after bill is priced but before finalization.
- GST rate changes during long open bill.

## UI/UX Requirements

- POS surface is keyboard-first for Begin Bill, item entry, quantity, line void, tender, finalize, print, and reprint.
- Header always shows tenant, outlet, terminal, cashier, shift, mode, online/offline state, and hardware status.
- Lines show validation result, item, qty/UOM, MRP where applicable, unit price, discount, GST rate, and total.
- Error banners distinguish hardware issues, validation errors, permission denials, stock conflicts, GST/invoice failures, restricted SKU, and offline replay conflicts.
- Offline banner shows cache age, queue length, and provisional receipt/final print state.
- Print failures show retry without reopening bill for editing.

## Event Contract

V2-051 owns registry validation and compatibility for these events. V2-008 owns producing the POS domain payloads, analytics owns dashboards, and security/privacy owns safe-field review. Event publishing failure for audit/security-critical events fails closed before invoice submit; non-critical analytics publishing may retry from the outbox but must not block recovery reads.

Common event envelope:

```json
{
  "event_id": "uuid",
  "event_name": "string",
  "schema_version": "v1",
  "occurred_at": "timestamp",
  "producer": "v2-008-pos",
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "terminal_id": "uuid_or_null",
  "actor_id": "uuid_or_system",
  "session_id": "uuid_or_null",
  "request_id": "string",
  "idempotency_record_ref_hash": "sha256_or_null",
  "payload": {}
}
```

Event schema table:

| Event | Producer | Consumers | Payload | Error Behavior | Privacy Constraints |
|---|---|---|---|---|---|
| `pos.session.started` | POS API | Analytics, support dashboard | `{ mode, shift_id, cashier_actor_id, device_posture_result }` | Outbox retry; fail open before first line only | Actor ids only, no contact fields |
| `pos.bill.abandoned` | POS API or cleanup worker | Analytics, owner dashboard | `{ state, line_count, total_paise, reason_code, age_seconds }` | Outbox retry | No raw item/barcode values |
| `pos.line.validation_completed` | POS API | Analytics, support dashboard | `{ validation_result, barcode_type, parser_version, rule_version, listing_id?, reason_code }` | Outbox retry | Raw barcode excluded; hash/suffix only in audit |
| `pos.line.voided` | POS API | Analytics, audit | `{ line_no, reason_code, supervisor_approval_id?, amount_paise }` | Audit write fail closes mutation | No free-text reason |
| `pos.supervisor_action.attempted` | POS API | Security, analytics | `{ action, result, step_up_id?, reason_code, target_hash }` | Fail closed for manual weight/stock/reprint approvals | Target-bound hash only |
| `pos.weight_manual.approved` | POS API | Analytics, audit | `{ line_no, listing_id, entered_qty_milliunits, max_allowed_milliunits, scale_evidence_id, reason_code }` | Audit write fail closes line add | No raw scale payload |
| `pos.price_override.denied` | POS API | Security, analytics | `{ attempted_field, actor_id, line_no?, reason_code }` | Outbox retry; mutation always denied | No attempted free-text values beyond field name |
| `pos.tender.exception_flagged` | POS API | Finance ops, support, analytics | `{ tender_type, exception_code, amount_paise, reference_suffix?, verification_state }` | Fail closed before invoice submit | Hash/suffix only; no raw reference |
| `pos.bill.finalize_requested` | POS API | Audit, analytics | `{ bill_hash, reservation_id, tender_count, total_paise }` | Audit write fail closes finalize | Idempotency key hash only |
| `pos.sales_invoice.submitted` | Connector callback/POS API | Finance, support, analytics | `{ sales_invoice_id, tax_invoice_id?, connector_lookup_id, idempotency_record_ref_hash }` | Required; missing event triggers reconcile worker | No invoice PDF/blob |
| `pos.offline_replay.state_changed` | Replay worker/support | Support, analytics | `{ offline_bill_id, queue_seq, from_state, to_state, conflict_code? }` | Outbox retry; support action audit required | No queued bill payload |
| `pos.print.job_state_changed` | Print worker | Support, analytics | `{ print_job_id, copy_type, from_state, to_state, store_edge_command_id?, error_code? }` | Outbox retry | No raw print payload |
| `pos.print.reprint_requested` | POS API/support | Audit, analytics | `{ print_job_id, copy_type: 'duplicate', reason_code, support_case_id? }` | Audit write fail closes reprint | No customer PII or PDF |
| `pos.stock_correction.requested` | POS API | Inventory ops, analytics | `{ stock_correction_request_id, listing_id, requested_delta_milliunits, reason_code }` | Required before V2-057 call | No free-text shelf notes |
| `pos.hardware.evidence_recorded` | POS API/store-edge adapter | Support, analytics | `{ device_type, device_id_hash, store_edge_version, status, payload_hash }` | Outbox retry | Device secrets excluded |
| `pos.support_action.recorded` | Support API | Support, audit, analytics | `{ support_case_id, action, reason_code, target_type, before_state, after_state }` | Audit write fail closes support mutation | Notes safe-field only |
| `pos.coexistence_report.generated` | Report worker | Owner/operator, release manager | `{ business_date, readiness_result, kpis, report_id }` | Alert if report missing by SLA | Aggregates only |

Event compatibility acceptance:

- V2-051 schema registry must validate all events above before merge.
- Every event has one golden fixture and one privacy redaction fixture.
- Unknown enum values, raw reference fields, raw barcode fields, and raw print/PDF fields fail CI.
- Dashboard queries must tolerate at-least-once event delivery by deduplicating on `event_id`.

## Observability

Metrics:

- `pos_billing_sessions_started_total{tenant_id,outlet_id,mode}`
- `pos_billing_sessions_completed_total{tenant_id,outlet_id,mode}`
- `pos_finalize_latency_ms{tenant_id,outlet_id,result}`
- `pos_sales_invoice_idempotency_replay_total{tenant_id,outlet_id,result}`
- `pos_barcode_validation_total{tenant_id,outlet_id,result,barcode_type}`
- `pos_restricted_sku_block_total{tenant_id,outlet_id}`
- `pos_stock_reservation_failure_total{tenant_id,outlet_id,reason}`
- `pos_offline_queue_depth{tenant_id,outlet_id,terminal_id}`
- `pos_offline_replay_conflict_total{tenant_id,outlet_id,conflict_code}`
- `pos_print_job_total{tenant_id,outlet_id,result,copy_type}`
- `pos_store_edge_unreachable_total{tenant_id,outlet_id,device_type}`
- `pos_cross_outlet_denied_total{tenant_id,outlet_id,action}`
- `pos_bill_abandoned_total{tenant_id,outlet_id,mode,reason_code}`
- `pos_line_void_total{tenant_id,outlet_id,reason_code,supervisor_required}`
- `pos_price_override_denied_total{tenant_id,outlet_id,attempted_field}`
- `pos_manual_weight_total{tenant_id,outlet_id,result,reason_code}`
- `pos_tender_exception_total{tenant_id,outlet_id,tender_type,exception_code}`
- `pos_support_action_total{tenant_id,outlet_id,action,reason_code,result}`
- `pos_duplicate_reprint_total{tenant_id,outlet_id,reason_code}`
- `pos_coexistence_report_generated_total{tenant_id,outlet_id,readiness_result}`

Metric label policy:

- Allowed high-cardinality identifiers in metrics are limited to `tenant_id` and `outlet_id` for pilot dashboards and must be privacy-reviewed before broader rollout.
- `terminal_id` is allowed only for `pos_offline_queue_depth` and hardware health gauges during a pilot allowlist; other metrics use `terminal_cohort` or omit terminal label.
- `session_id`, `actor_id`, `invoice_id`, raw `Idempotency-Key` values, raw barcode, raw tender reference, phone number, address, GSTN secret, and support free text are forbidden metric labels.
- Logs and traces may include hashed ids where needed for support diagnostics, subject to V2-052 retention and support case scope.

Nightly coexistence report schema:

```json
{
  "report_id": "uuid",
  "tenant_id": "uuid",
  "outlet_id": "uuid",
  "business_date": "date",
  "mode": "shadow|coexistence_live",
  "posnext_invoice_count": 0,
  "legacy_invoice_count": 0,
  "gross_total_paise": 0,
  "tender_total_paise_by_type": { "cash": 0, "external_upi": 0, "external_card": 0 },
  "duplicate_invoice_count": 0,
  "idempotency_mismatch_count": 0,
  "offline_conflict_unresolved_count": 0,
  "print_success_rate_bps": 10000,
  "print_failure_count": 0,
  "manual_weight_count": 0,
  "tender_exception_unresolved_count": 0,
  "support_action_count": 0,
  "cross_outlet_denial_count": 0,
  "stock_delta_count": 0,
  "readiness_result": "pass|fail",
  "generated_at": "timestamp"
}
```

Replacement-readiness KPI thresholds:

- `duplicate_invoice_count = 0`.
- `idempotency_mismatch_count = 0`.
- `offline_conflict_unresolved_count = 0`.
- `tender_exception_unresolved_count = 0`.
- `print_success_rate_bps >= 9900` for one terminal business-hours expansion and `>= 9950` before replacement candidate.
- `pos_finalize_latency_ms` p95 excluding ERP latency remains under 1500 ms.
- Every support action has case id, reason code, before state, after state, and audit event.
- Any P0/P1 alert during the measurement day makes `readiness_result='fail'`.

Logs include request id, tenant, outlet, terminal, cashier, shift, session, `idempotency_record_ref_hash`, state transition, result, and error code. Barcode logs use hash/suffix fields. Trace spans include `pos.session.create`, `pos.barcode.validate`, `pos.reserve`, `pos.sales_invoice.submit`, `pos.tax_invoice.resolve`, `pos.print.dispatch`, and `pos.offline.replay`.

Alerts:

- P1: finalization p95 above 5000 ms for 10 minutes in live outlet.
- P1: offline queue item older than 30 minutes during business hours.
- P1: print failures above 5 percent for 10 minutes after invoice submit.
- P0: duplicate Sales Invoice for one `billing_session_id`.
- P0: cross-tenant or cross-outlet write denial spike.
- P0: GST invoice allocation failure blocks more than 3 live finalizations in 5 minutes.

## Testing Plan

- Unit tests: billing state machine, forbidden transitions, permission predicates, idempotency hash, barcode parsing, MRP enforcement, restricted SKU block, quantity precision, tender total, and receipt payload mapping.
- OpenAPI schema tests: one golden success fixture and one stable error fixture for every route, generated client compile tests, request-hash canonicalization fixtures, idempotency replay fixtures, and rejection of unknown override/raw credential fields.
- Event schema tests: V2-051 registry validation, producer/consumer compatibility, event redaction fixtures, at-least-once dedupe by `event_id`, and metric label allowlist checks.
- Migration/RLS tests: DDL constraints, enum values, partial unique indexes, tenant/outlet RLS policies, support redaction policies, append-only audit/support rows, V2-052 retention class presence, and migration backout eligibility.
- Parser contract tests: standard GTIN, GS1 in-store prefixes `20` through `29`, tenant PLU layouts, stale rules, wrong outlet, duplicate listing, restricted SKU, and price mismatch.
- Integration tests: POS API plus RLS, connector Sales Invoice idempotency, reservation-before-submit, V2-009 fake scanner/scale/printer, V2-040 receipt payload, V2-057 correction request, and worker retry.
- Concurrency tests: double finalize, refresh during submit, two terminals reserving last unit, duplicate offline replay, printer timeout after successful spool, and idempotency hash mismatch.
- Permission tests: each matrix row has allow, same-tenant denied, cross-tenant denied, cross-outlet denied, missing capability denied, expired token denied, revoked cashier denied, and stale step-up denied.
- Tender fraud tests: duplicate UPI/card reference, invalid reference format, fake reference accepted only as unverified evidence when gate permits, cashier spoofing, tender amount mismatch, exception review path, and settlement handoff report.
- Manual weight tests: scale failure evidence required, listing policy missing denied, max quantity denied, expired step-up denied, target mismatch denied, price recalculated from server snapshot, and price override field rejected.
- Offline tests: fresh cache accepted, expired cache blocks finalization, FIFO enforcement, provisional receipt only, no local invoice number, stock conflict, price/tax conflict, item discontinued conflict, no silent deletion, cache tamper, cache eviction, terminal reassignment, terminal revocation while offline, and cashier permission revocation while offline.
- E2E tests: online scan-to-print happy path, price-embedded weighted item, edge unavailable fallback, printer offline retry, offline replay, supervisor stock correction, restricted SKU denial, and coexistence report.
- Observability tests: metrics emitted with allowed labels, traces connected, logs redacted, alert fixtures evaluate, and dashboard smoke queries find live test traffic.
- Support/runbook tests: support case lifecycle, support replay retry, manual reconciliation precedence, connector lookup repair, print retry after invoice submit, tender exception review, support redaction, and immutable support action audit.
- Rollout and rollback tests: flags disable new sessions, disable finalization while allowing recovery, shadow mode creates no invoice, coexistence mode creates invoice only after gate artifact pass, replacement candidate requires V2-017/V2-023 evidence, queue hold/drain rehearsal, print retry recovery, idempotency repair, migration backout eligibility, and communications checklist.

## Acceptance Criteria

- [ ] Future POS coexistence mode is implemented before any replacement traffic if POSNext scope is reopened.
- [ ] Future replacement candidate is disabled by default and guarded by V2-017/V2-023 evidence if POSNext scope is reopened.
- [ ] Cashier, supervisor, support, owner/operator, and system permissions match the matrix.
- [ ] Price-embedded barcode validation is server-authoritative and rejects stale label, wrong outlet, duplicate listing, MRP violation, restricted SKU, and price mismatch.
- [ ] Future POSNext hardware integration uses only V2-009 APIs and has no POSNext driver code if POSNext scope is reopened.
- [ ] Future stock reservation occurs before Sales Invoice submit; stock unknown or unavailable blocks unless V2-057 correction has applied if POSNext scope is reopened.
- [ ] Future Sales Invoice submit is idempotent across refresh, retry, double keypress, and offline replay if POSNext scope is reopened.
- [ ] OpenAPI schemas, status codes, idempotency header semantics, request-hash canonicalization, generated clients, and golden fixtures pass for every route.
- [ ] V2-051 event schemas, payload fixtures, dashboard queries, and metric label privacy checks pass for every event and metric in this spec.
- [ ] Price override is not implemented: no API request accepts override price, no permission grants override authority, and attempted override emits a denied audit/event without mutating a bill.
- [ ] Manual weight requires listing policy, scale failure evidence, target-bound supervisor step-up, max quantity check, server-side price/tax recalculation, audit, event, and tests.
- [ ] Tender evidence validation blocks duplicate external references, invalid references, amount mismatch, cashier mismatch, and unresolved tender exceptions before invoice submit.
- [ ] Offline output is provisional receipt only until reconnect unless later V2-040 offline lease is approved.
- [ ] GST bill print uses V2-040 payload and V2-009 print command; reprint is audited and marked duplicate.
- [ ] Tenant/outlet isolation is enforced in API, connector, worker, local queue replay, print, and diagnostics.
- [ ] DDL, enum, index, RLS, retention-class, append-only audit, and reconciliation precedence tests pass for every POS table.
- [ ] Support case workflow, reason codes, redacted diagnostics, support action audit, support replay retry, and manual reconciliation SOP are implemented and tested.
- [ ] Rollback disables new POS sessions/finalization while preserving invoice recovery, print retry, offline replay, audit, support actions, and idempotency records.
- [ ] Future production gate artifact records pass status, evidence URI, approver, approval date, and artifact hash for every dependency and tender/support/rollback gate; any missing row keeps future production disabled.

## Future Rollout Plan

Do not execute this rollout plan unless a later accepted spec/ADR reopens POSNext cashier flow.

1. Add future POS tables, RLS, connector endpoint, OpenAPI schemas, event schemas, workers, dashboards, and flags while `pos.billing_session.enabled=false`, `pos.finalize.enabled=false`, `pos.offline_replay.consumer_enabled=false`, and `pos.print.dispatch.enabled=false`.
2. Complete migration backout rehearsal before any live outlet flag: prove additive migrations can be disabled without deleting rows, queues can be held, workers can drain in-flight jobs, idempotency records remain readable, and support can retrieve existing sessions.
3. Create the V2-008 production go/no-go artifact with every dependency row from the gate matrix. Missing `evidence_uri`, approver, approval date, or artifact hash keeps production disabled.
4. If reopened, enable `shadow` for one internal outlet; validate scanner, price, stock, restricted SKU, GST payload, tender evidence, event payloads, and print payload without creating Sales Invoices.
5. If reopened, enable `coexistence_live` for one registered terminal outside peak hours only after upstream staging contracts, tender-evidence acceptance, support staffing, hardware spare plan, rollback rehearsal, and owner/operator signoff all pass.
6. Run smoke: open shift, add standard item, add price-embedded item, deny price override, approve manual weight, block restricted SKU, block duplicate tender reference, finalize, verify one Sales Invoice, print original, retry the same `Idempotency-Key` header, deny cross-outlet access, execute one support recovery dry run, and check dashboards.
7. Expand to business hours on the same terminal after one clean business day with zero duplicate invoices, zero unresolved tender exceptions, zero unreconciled offline replays, and print success above 99 percent.
8. Add second terminal only after outlet-level concurrency tests and terminal-label cardinality review pass.
9. If reopened, keep legacy POS available during coexistence. Nightly report compares POSNext invoices, stock movement, tender totals, print failures, support actions, duplicate reprints, manual weights, and manual adjustments.
10. Future replacement candidate requires two weeks of coexistence evidence, V2-017 reconciliation gate, V2-023 launch approval, owner/operator signoff, support staffing, hardware spare plan, successful rollback rehearsal, and no unresolved blocked decision.

## Rollback, Migration Backout, and Incident Runbook

Rollback owner is the release manager. Execution requires the store operations platform owner, support lead, connector owner, and finance/tax owner on call during live invoice windows.

Immediate kill-switch sequence:

1. Set `pos.billing_session.enabled=false` to block new sessions.
2. Set `pos.finalize.enabled=false` to block new invoice submit while preserving session read, support diagnostics, print retry, offline replay inspection, and idempotency lookup.
3. Set `pos.offline_replay.consumer_enabled=false` to hold replay workers after current in-flight job finishes.
4. Set `pos.print.dispatch.enabled=false` only if print dispatch is causing duplicate or unsafe commands; keep print job read/retry state visible.
5. Emit incident banner to owner/operator and support console with affected tenant/outlet/terminal and recovery SLA.

Queue hold and drain:

- Workers must checkpoint before and after connector submit, tax invoice resolve, print dispatch, and replay state mutation.
- On rollback, workers stop pulling new jobs, finish or mark in-flight jobs with retryable state, and write `pos_support_action` or audit evidence.
- Offline replay queue entries remain immutable; support may retry or mark manual only through the support API.
- Print jobs retain original payload hash and command id; retry never creates a new invoice.

Migration backout:

- Pre-live migrations are additive, nullable/default-safe, and reversible only while no production rows exist.
- After any live row exists, rollback is forward-fix only: do not drop POS tables, idempotency records, audit rows, support actions, print jobs, replay rows, or connector references.
- Backout validation checks RLS still protects reads, support diagnostics still work, idempotency lookup returns original finalize responses, and dashboards show held queues.

Future submitted invoice recovery:

- Submitted ERPNext Sales Invoices are not rolled back by V2-008 if this future scope is reopened.
- If POS state is behind connector state, run connector lookup and repair POS state according to reconciliation precedence.
- If tax invoice or print is pending, continue recovery under disabled new-session/finalize flags.
- If tender evidence is disputed after invoice creation, move to support/finance reconciliation; do not delete invoice lineage.

Incident severity:

- P0: duplicate Sales Invoice, cross-tenant/outlet mutation, raw credential leak, or unauthorized support mutation. Stop finalize and replay globally for affected tenant until owner approval.
- P1: print failure above threshold, offline queue older than SLA, GST allocation failure, tender exception spike, or finalization latency above threshold. Stop expansion and hold current terminal until resolved.
- P2: dashboard/report delay, non-critical event lag, or hardware warning without submitted invoice risk. Continue current stage but block expansion.

## Implementation Notes

- Server-owned validation and finalization must call platform and connector contracts described here.
- If POSNext scope is reopened, import shared barcode parser; do not copy parser logic into POSNext fork.
- Connector stores reconciliation references and non-authoritative business hashes only; V2-004 shared `idempotency_record` stores and replays finalize HTTP responses by opaque `Idempotency-Key` and server canonical `request_hash`.
- Cash drawer kick is part of print command policy. Reprinting does not automatically kick drawer.
- Offline local queue exports for support are redacted JSON with hashes, not editable browser state.
- All amounts are paise integers. Display formatting happens only at UI edge.

## FUTURE REACTIVATION DECISIONS

No disabled-flag implementation, production traffic, live invoice creation, or POS replacement may proceed in current V2 scope. If a later accepted spec/ADR reopens POSNext cashier flow, implementation and rollout remain blocked until these decisions have recorded owner approval and gate evidence.

| Decision | Owner | Required Decision | Engineering Gate |
|---|---|---|---|
| Production dependency evidence | Release manager | Record pass/fail status, evidence URI, approver actor, approval date, and artifact hash for every row in the Production Gate Matrix. | No `shadow`, `coexistence_live`, production tax invoice, or replacement rollout until required stage rows pass. |
| `remaining_gates.md` replacement | Release manager | Confirm that unavailable `remaining_gates.md` is superseded by the V2-008 production go/no-go artifact and gate matrix, or provide the missing artifact and map it into this spec. | Definition of Done cannot reference `remaining_gates.md`; production remains disabled until the replacement artifact exists. |
| Tender-evidence-only live invoices | Finance operations owner | Accept or reject official invoice creation based on cash/external-reference evidence without payment capture or cash close, including exception SLA and settlement handoff owner. | `coexistence_live` finalize remains disabled for official invoices until accepted. |
| Retention durations and export/erasure behavior | Privacy/security owner with V2-052 owner | Approve exact retention durations, legal hold rules, export eligibility, and erasure behavior for every POS table, event, log, dashboard, and artifact. | No production data migration containing live POS records until V2-052 artifact passes. |
| GST invoice and offline invoice-number policy | Finance/tax owner with V2-040 owner | Approve GST invoice allocation, receipt payload, duplicate reprint, and whether any future terminal-bound offline invoice-number lease is allowed. | Offline output remains provisional; final tax invoice printing remains blocked until approved. |
| Support staffing and recovery operations | Support lead with V2-023 owner | Approve support roster, escalation matrix, hardware spare plan, recovery SLA, and support-console access review for the pilot outlet. | No live counter rollout until staffing and support dry run pass. |
| POS replacement | Store operations platform owner with V2-017 and V2-023 owners | Approve legacy POS displacement after reconciliation evidence and launch approval. | `replacement_candidate` remains disabled until approved. |
| Cash close and drawer accountability | Finance/operations owner | Decide whether a future spec will own day-end cash close, drawer balancing, and cashier accountability reports. | Remains outside V2-008; do not use V2-008 tender evidence as drawer close. |
| Restricted SKU sale | Compliance owner with future restricted-SKU spec owner | Decide if any restricted SKU sale/override flow exists in a later spec. | V2-008 continues to fail closed on restricted SKUs. |

## Definition of Done

- This paused reference is not implemented in current V2 scope and does not block BYO ERP work.
- If POSNext cashier flow is reopened, the POSNext fork must run the online cashier scan-to-print journey in coexistence-live mode for one outlet without duplicate invoices.
- If reopened, automated coverage must pass for idempotency, barcode validation, hardware degradation, restricted SKU block, reservation, receipt payload, offline replay, permissions, tenant/outlet isolation, and rollback.
- If reopened, staging dashboard must show one successful read, one successful bill, one denied permission, one idempotent replay, one printer retry or fake failure, one restricted SKU denial, and one recovery runbook check.
- Future production remains disabled until every entry in `FUTURE REACTIVATION DECISIONS` and every Production Gate Matrix row required for the target rollout stage has pass evidence in the V2-008 production go/no-go artifact.

