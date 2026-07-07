spec_id: V2-056
title: GST Rate Change Migration, Mid-Saga Rate Pinning, and Catalog Re-Slabbing
contract_status: contract repaired - production activation remains blocked by named approval roster, finance/legal/CA approval, dependency gates, and launch evidence
production_enablement_status: Gated - no paid traffic or live positive capture until all gates in this spec pass
source_v2_spec: specs_v2/V2-056-gst-rate-change-migration-mid-saga-rate-pinning-and-catalog-re-slabbing.md
worker_source: blocked_unblock_work/V2-056
generated_at: 2026-06-13
repair_revision: 2026-06-15
accountable_owner: Tax Platform Engineering lead for implementation; Finance/Legal/CA approval roster for production activation

autonomous_decisions:
  - Split implementation readiness from production enablement.
  - Implement native storefront GST rate registry, pinning, shadow calculation, dry-run reporting, and catalog re-slab behind disabled flags.
  - Do not hardcode legal rate conclusions or fake GST/CA/legal approval.
  - Require official-source evidence, durable approval decisions, and a named two-person approval roster before production activation.
  - Preserve immutable invoice tax snapshots and forbid retroactive invoice mutation.

official_sources_used:
  - GST Council CGST rate notification index: https://gstcouncil.gov.in/cgst-rate-notification
  - GST Council revised-rate FAQ and public rate-change guidance: https://gstcouncil.gov.in/sites/default/files/2025-09/faq.pdf
  - GST Council 56th meeting press release/rate-change package: https://gstcouncil.gov.in/sites/default/files/2025-09/press_release_press_information_bureau_0.pdf
  - CBIC Central Tax (Rate) notifications: https://cbic-gst.gov.in/hindi/central-tax-rate.html
  - GST Portal HSN/SAC search manual: https://tutorial.gst.gov.in/userguide/taxpayersdashboard/Search_HSN_SAC_Tax_Rates_manual.htm
  - GST Portal HSN Table 12 advisory, May 2025 return period: https://tutorial.gst.gov.in/downloads/news/updated_advisory_hsn_table12_25042025.pdf
  - CGST Act Section 31: https://taxinformation.cbic.gov.in/content/html/tax_repository/gst/acts/2017_CGST_act/active/chapter7/section31_v1.00.html
  - CGST Act Section 34: https://taxinformation.cbic.gov.in/content/html/tax_repository/gst/acts/2017_CGST_act/active/chapter7/section34_v1.00.html
  - CGST Rule 46: https://taxinformation.cbic.gov.in/content/html/tax_repository/gst/rules/cgst_rules/active/chapter6/rule46_v1.00.html
  - CGST Rule 53: https://taxinformation.cbic.gov.in/content/html/tax_repository/gst/rules/cgst_rules/active/chapter6/rule53_v1.00.html
  - GST e-Invoice portal: https://einvoice1.gst.gov.in/
  - GST-NIC e-Invoice API developer portal: https://einv-apisandbox.nic.in/

remaining_human_gates:
  - Finance/legal/CA approval for pilot HSN coverage, order tax date interpretation, source interpretation, reconsent copy, and invoice/CN/DN handling.
  - Named tax admin, finance/legal approver, backup approver, catalog approver, and emergency SRE approver actor roster.
  - V2-052 retention class approval for GST financial/tax evidence.
  - V2-023 launch evidence gates before paid traffic.

feature_flags:
  - gst_rate_registry_enabled: default false for production writes; shadow read allowed only after dependency fixtures pass.
  - gst_notification_ingest_enabled: default false; blocks source upload/activation workflows.
  - gst_rate_pinning_enabled: default false; blocks checkout pin writes.
  - gst_reconsent_enabled: default false; blocks customer reconsent and additional capture.
  - gst_catalog_reslab_enabled: default false; blocks catalog re-slab apply jobs.
  - gst_production_activation_enabled: default false; blocks live production activation even if lower-level flags are enabled.

implementation_order:
  - schema_and_flags
  - source_document_storage
  - approval_roster_and_audit_evidence
  - rate_rule_validation_and_dry_run
  - order_tax_clock_and_effective_boundaries
  - shadow_lookup
  - product_tax_profile_backfill
  - checkout_pin_write
  - confirm_drift_detection
  - reconsent_flow
  - payment_invoice_adjustment_integration
  - catalog_reslab_dry_run_and_apply
  - analytics_observability_rollout_and_launch_gates

## Summary

V2-056 defines the implementation contract for GST rate and HSN classification changes while carts, reservations, payments, invoices, refunds, substitutions, and catalog projections are in flight. The system stores official-source-backed GST rate publications as immutable, effective-timestamped records; computes dry-run impact before activation; runs staged shadow calculation; pins tax at checkout preview; detects drift at confirm and adjustment boundaries; requires customer reconsent for any customer-visible upward payable drift; preserves immutable order/invoice tax snapshots; and re-slabs catalog projections without mutating historical orders or numbered invoices.

This contract is buildable behind disabled flags. It is not production-ready until the named approval roster, finance/legal/CA approvals, dependency gates, V2-052 retention gates, observability evidence, support readiness, rollback drill, and V2-023 launch gates pass.

## MVP / Phase classification

MVP compliance hardening for native storefront checkout if taxable GST catalog is in pilot.

Buildable in Phase 2 as tenant/catalog/order/money infrastructure behind flags. Production paid traffic waits for V2-023 launch gates and finance/legal/CA approval. External ERP, ONDC, wallet, rider tips, surge pricing, and composition-scheme behavior are outside this V2-056 revision.

## Goals

- Provide one platform GST rate registry for native storefront checkout.
- Require official-source evidence for every rate publication and every production tax interpretation.
- Version rate rules and product tax profiles with effective timestamps.
- Define the exact order tax date source of truth, effective-boundary behavior, and persisted fields.
- Produce dry-run impact reports before any activation.
- Run shadow lookup before live pinning or re-slab enforcement.
- Pin per-line GST at checkout preview and recheck at confirm using the accepted order tax timestamp.
- Require explicit customer reconsent before any GST-caused payable increase is collected or applied.
- Create deterministic refund/adjustment work for payable decreases.
- Preserve immutable order-line and invoice tax snapshots.
- Re-slab catalog/search projections without changing historical orders or numbered invoices.
- Provide APIs, jobs, events, states, roles/permissions, audit logs, analytics, observability, support workflows, deterministic tests, rollout gates, and rollback gates.

## Non-goals

- Issuing legal, finance, or CA advice inside engineering. This spec records and enforces external approval evidence.
- Hardcoded GST rate conclusions.
- Automated scraping as legal source of truth.
- ONDC tax semantics.
- External ERP or BYO-ERP checkout tax authority.
- Composition-scheme tenant support.
- Reverse charge.
- Platform TCS/TDS.
- Unit-based, quantity-based, or specific cess in v1.
- Retrospective mutation of numbered invoices.
- Retrospective correction campaigns unless V2-040 defines and legal approves a separate run.

## Dependencies

| Spec | Contract consumed |
|---|---|
| V2-003 | Cart/order state, reservation expiry, re-reservation attempt identity, order adjustment events, idempotency, and explicit saga transitions. |
| V2-012 | Payment delta capture, refund intents, provider ledger, reconciliation, and payment state locking. |
| V2-024 | Authoritative catalog/listing/HSN/MRP/UOM/inventory snapshots and search-not-authority invariant. |
| V2-039 | Taxable base after discount allocation, MRP guard, pricing snapshot, tax-inclusive/exclusive mode, and frozen checkout total ownership. |
| V2-040 | Tax invoice, immutable invoice rows, credit/debit note behavior, and rate-source snapshot consumption. |
| V2-048 | Feature flags, kill switches, gate automation, and flag audit. |
| V2-050 | Route namespace and generated-client compatibility. |
| V2-051 | Event schemas, replay, idempotency, retention class, and PII classification. |
| V2-052 | Retention class, audit-safe fields, WORM/sealed evidence policy, legal hold, and support access boundaries. |
| V2-023 | Launch gates, especially TAX-001, PAY-001, INV-001, SMOKE, ROLLBACK, SUPPORT, OBS, and EVIDENCE. |

## Users / actors

- Customer: previews checkout, accepts or declines GST reconsent, receives lower total/refund states.
- Tax admin: uploads official source documents and structured rate publication rows.
- Finance/legal/CA approver: reviews source interpretation, order tax date policy, invoice/CN/DN handling, and dry-run impact before production activation.
- Catalog manager: approves HSN/product tax profile changes and blocked category resolution.
- Store operator: views reconsent-pending or tax-blocked orders without editing rates.
- Support agent: explains GST drift from immutable snapshots under case-bound access.
- Payments worker: executes delta capture/refund intents through V2-012.
- Invoice worker: reads immutable snapshots and issues documents through V2-040.
- Catalog/search worker: re-slabs projections after activation.
- SRE/release owner: controls flags, rollout, rollback, alerts, and launch evidence.

## Source of truth and legal approval

Research-backed defaults:

- Official Government of India GST/CBIC/GST Council notifications, rate schedules, and source documents are the production tax source of truth. GST Portal HSN search and downloaded HSN/SAC lists are useful official facilities for validation and discovery, but their own manual says the AI/search facility is taxpayer facilitation and not legal advice or a binding statement of law.
- CGST Rule 46 requires tax invoices to carry HSN for goods/services and the rate/amount of tax; this spec records those fields but does not infer legal classification from merchant imports.
- GST Portal advisories for GSTR-1 Table 12 show that HSN reporting precision can be 4 or 6 digits based on taxpayer AATO and that May 2025 Phase 3 uses dropdown-selected HSN codes for Table 12. Those advisories guide implementation defaults only; production sellability still requires the approved product tax profile and official-source-backed rate rule.
- Imported ERP, stock-list, GST software export, or merchant-entered HSN/GST-rate values are evidence and hints. They must preserve raw values and source artifacts and cannot replace approved normalized HSN, rate profile, source document, reviewer, or approval timestamp without a catalog/tax approval decision.
- Shorter HSN values are allowed only as low-precision category candidates where official rules and business/legal review permit them. Ambiguous, low-precision, unsupported, or conflicting rows are quarantined or require tax review before a sellable catalog state.
- Buildability default: engineers may build the official-source parser/importer, dry-run impact report, review queues, and shadow lookup using stored official source artifacts, effective dates, HSN precision metadata, and deterministic conflict handling. Live tax activation still waits for actual official source artifact records and approval decisions scoped to the tenant/cohort/rule set.

| Fact | Source of truth | Writers | Readers | Audit and privacy constraints |
|---|---|---|---|---|
| Official GST evidence | `gst_source_document` sealed object plus official-source allowlist key | Tax admin, with protected step-up | Tax service, approvers, case-scoped support | Store source hash, URL, accessed time, uploader, reviewer, and sealed object ref. Do not store customer PII. |
| Official source parse result | `gst_source_parse_result` rows generated from stored official artifacts | Parser/import worker after source upload | Tax admin, review queue, dry-run report | Parser output is deterministic evidence, not approval. Store parser version, row hash, effective dates, HSN precision, confidence class, and conflict code. |
| Legal/source interpretation | `gst_approval_decision` records with `approval_scope=source_interpretation` | Finance/legal/CA approver only | Tax service activation gate, audit, support escalation | Decision text is safe reason code plus sealed memo ref. Free-text legal memo is sealed under V2-052. |
| Active GST rates | `gst_rate_rule` rows from an activated `gst_rate_publication` | Activation worker after approvals | Checkout, invoice worker, catalog re-slab, support diagnostics | Active rows are append-only. Corrections supersede; deletion and in-place rate edits are forbidden. |
| Product tax classification | `product_tax_profile` tied to V2-024 product/listing snapshots | Catalog manager or backfill worker after approval | Checkout, catalog re-slab, support diagnostics | Tenant-scoped. Historical versions remain readable for order snapshots. |
| Imported HSN/GST evidence | Raw import rows, V2-035 mapping profile evidence, and V2-024 catalog source artifacts | Merchant import, integration service, catalog reviewer | Tax profile backfill, review queue, support diagnostics | Raw HSN/rate values are preserved with source artifact, source field, import timestamp, and reviewer decision. They are hints only and never legal authority. |
| Normalized HSN precision | `product_tax_profile` approved normalized fields | Catalog manager or approved backfill after review | Checkout, catalog re-slab, support diagnostics | Store raw source HSN, normalized HSN, `hsn_precision_digits`, rate profile, official source ref, reviewer, approval timestamp, and conflict state. |
| Pricing and taxable base | V2-039 frozen pricing/promotion/taxable-base snapshot | Pricing service | V2-056 pinning, V2-012 payments, V2-040 invoices | V2-056 never recomputes discounts or promotion allocation. |
| Accepted order tax timestamp | `order_tax_clock.order_tax_acceptance_at` and `order_tax_business_date` | Checkout confirm or reconsent accept flow | Checkout, payments, invoices, support, analytics | Server-generated only. Client clocks are ignored. |
| Frozen checkout tax snapshot | `cart_line_gst_pin` promoted to `order_line_tax_snapshot` | Tax service | Payments, invoices, support | Immutable after insert except downstream document reference IDs allowed by V2-040. |
| Payment/refund execution | V2-012 payment/refund ledger | Payments worker | Order saga, support, analytics | V2-056 emits intents and consumes statuses; it does not mutate provider ledger directly. |
| Invoice/CN/DN documents | V2-040 invoice service | Invoice worker | Customer docs, support, finance | Numbered invoice rows are immutable; V2-056 emits adjustment-required events only. |
| Catalog/search projection | `gst_reslab_run_item` and search projection events | Catalog re-slab worker | Search, catalog UI | Search is never checkout authority. Projection rollback preserves historical evidence. |

Legal approval is a production gate, not a runtime substitute for deterministic validation. The system must fail closed if official-source evidence, approval decision, roster snapshot, audit write, V2-052 retention class, or dependency proof is missing. Production activation requires at least two different human approvers: one finance/legal/CA approver and one tax/catalog approver for the impacted scope. The same actor cannot upload source evidence and final-approve the same publication, cannot approve their own product tax profile change, and cannot approve a production activation they requested.

## User/system journeys

### J1: Rate publication dry run

1. Tax admin uploads source URL/file, notification number, source type, publication date, effective timestamp/date, and structured rows.
2. System stores source hash and validates official-source allowlist, row schema, HSN format, date intervals, overlaps, blocked categories, and category coverage.
3. System runs impact report across affected HSNs, product tax profiles, listings, open carts, active reservations, pending orders, captured payments, invoice states, and search projections.
4. Finance/legal/CA approver reviews source evidence, source interpretation, order tax date effect, and impact report.
5. Production activation remains unavailable until all production gates pass.

### J2: Shadow lookup

1. Checkout preview calls current tax calculation and V2-056 registry lookup.
2. Shadow result is logged, traced, and counted without changing payable totals.
3. Missing rate, source mismatch, category ambiguity, math drift, and profile disagreement create operational tasks.
4. Shadow must run for the configured pilot cohort before pinning can be enabled.

### J3: Checkout pinning and upward drift

1. Preview writes `cart_line_gst_pin` for each taxable line using authoritative V2-024/V2-039 snapshots and the preview server timestamp.
2. Confirm computes `candidate_order_tax_acceptance_at` from the server timestamp at confirm receipt and reloads approved rules effective at that timestamp.
3. If any line payable or cart payable increases compared with the customer-visible pinned total, order enters `awaiting_gst_reconsent`; no additional capture occurs.
4. Customer accepts, declines, or times out. Accept persists a new `order_tax_acceptance_at` from the accept server timestamp and resumes the payment/order saga if reservation remains valid. Decline and timeout follow the deterministic saga matrix below.

### J4: Downward drift or post-payment adjustment

1. System computes lower payable amount from the approved current rule effective at the accepted order tax timestamp.
2. If invoice is not numbered, final tax snapshot uses the lower amount and V2-012 creates refund intent if already captured.
3. If invoice is numbered, V2-056 emits `gst.tax_adjustment_required.v1`; V2-040 decides CN/DN behavior.
4. Historical invoice and order-line snapshots remain unchanged.

### J5: Catalog re-slab

1. Activation enqueues dry-run or apply re-slab jobs for affected HSNs and profiles.
2. Tax-inclusive listings keep gross consumer price stable unless V2-039 pricing owner approves a price change.
3. Tax-exclusive projections recompute gross payable hints.
4. Search receives versioned projection events but checkout still reads authoritative DB snapshots.

## Functional requirements

- FR-001: Every GST rate publication must reference official source evidence.
- FR-002: Active rate rules are immutable and effective-timestamped. Each rule must carry an official source document/publication ID or URL, `effective_from`, `effective_to`, checksum or stored artifact reference, and conflict resolution result. Corrections supersede; deletion is forbidden.
- FR-003: Active intervals must not overlap for the same HSN, supply state, supply type, and rate component scope.
- FR-004: Activation requires durable two-person approval records, including finance/legal/CA for production rates.
- FR-005: Dry-run impact report is mandatory before activation.
- FR-006: Shadow mode is mandatory before live pinning, reconsent, or re-slab apply.
- FR-007: `product_tax_profile` mapping is versioned and stores raw source HSN, normalized HSN, HSN precision digits, supply type, taxability, price tax mode, source artifact, rate profile, official source reference, reviewer, approval timestamp, approval status, approval decision, and interval.
- FR-008: Unknown, unapproved, restricted, unclear, or missing-source categories fail closed.
- FR-009: Rate lookup uses server-side `order_tax_acceptance_at` in UTC plus Asia/Kolkata business date; client clocks are ignored.
- FR-010: Checkout preview writes a GST pin only when reservation and pricing snapshots are accepted.
- FR-011: Pin expiry equals V2-003 reservation expiry.
- FR-012: Confirm compares pinned components to components effective at `candidate_order_tax_acceptance_at`.
- FR-013: Upward payable drift requires explicit reconsent before additional capture or customer-visible order finalization.
- FR-014: Downward payable drift creates deterministic lower payable and refund/adjustment intent when needed.
- FR-015: Order-line and invoice tax snapshots are immutable after insertion except downstream document references allowed by V2-040.
- FR-016: Numbered invoices are never mutated by V2-056.
- FR-017: Re-slab updates catalog tax profiles/projections and search fields only, never historical order lines.
- FR-018: All mutations are idempotent, audited, tenant-scoped where tenant data is touched, and replay-safe.
- FR-019: Production activation is denied if V2-052 retention class or audit write fails.
- FR-020: Feature flags cannot bypass source evidence, approval, audit, tenant isolation, object authorization, or invoice immutability.
- FR-021: API and event contracts in this spec are owned by Tax Platform Engineering and must be contract-tested before rollout.
- FR-022: Support/admin correction cannot directly edit active rates, historical pins, order snapshots, payment ledger rows, or numbered invoices.
- FR-023: Analytics events must be privacy-safe, cohort-aware, and sufficient to decide pilot stop/go.
- FR-024: GST software/export rows with shorter HSN must retain the raw value and precision. They cannot auto-pad, auto-truncate, or auto-overwrite an approved normalized HSN or official rate profile without approval.
- FR-025: When imported ERP/listing GST values disagree with official-source-backed active rules, checkout and re-slab use the official approved rule, mark the imported value as `source_conflict`, and route the product tax profile for review instead of silently accepting merchant data.
- FR-026: Low-precision, ambiguous, or multiple-match HSN candidates remain non-sellable or tax-review-required until a catalog/tax approver records the official-source reference and approval decision.
- FR-027: The official-source importer accepts only allowlisted GST Portal, CBIC, GST Council, and e-Invoice/GSTN source classes for normative tax behavior. Non-official URLs may be attached as merchant evidence but cannot create active rules.
- FR-028: Source parse output must preserve `source_url`, `stored_object_ref`, source hash, accessed date, parser version, publication date, effective interval, raw HSN text, normalized HSN candidate, `hsn_precision_digits`, rate components, cess mode, row hash, and conflict state.
- FR-029: Parser conflicts are deterministic: official source rows supersede merchant hints; overlapping official rows, multiple candidate HSNs, unsupported cess, missing effective dates, or HSN precision below the tenant/profile requirement create review queue items and block activation for that row.
- FR-030: Review queues are buildable without legal conclusions. A queue item may transition from `open` to `approved_profile`, `quarantined`, `needs_source_artifact`, or `rejected_hint` only with an approval decision or a documented non-production fixture decision.
- FR-031: Default catalog behavior for ambiguous or short HSN is `tax_review_required` and non-sellable for affected taxable checkout lines unless an already approved product tax profile covers the exact item and effective interval.

## Order tax date and effective boundaries

### Persisted fields

`order_tax_clock` is tenant-scoped and is created when checkout first attempts to confirm an order.

Fields: `tenant_id`, `cart_id`, `order_id`, `saga_run_id`, `preview_tax_lookup_at`, `candidate_order_tax_acceptance_at`, `order_tax_acceptance_at`, `order_tax_business_date`, `timezone`, `acceptance_source`, `accepted_by_actor_id`, `accepted_from_reconsent_case_id`, `reservation_id`, `reservation_expires_at`, `pin_set_hash`, `rate_publication_id`, `rate_rule_version_set_hash`, `status`, `created_at`, `updated_at`.

Allowed `acceptance_source`: `checkout_confirm`, `gst_reconsent_accept`, `system_downward_adjustment`.

Allowed `status`: `candidate`, `accepted`, `reconsent_pending`, `expired`, `cancelled`, `superseded`.

### Timestamp rule

- Preview: `preview_tax_lookup_at` is the server UTC timestamp when `/v1/checkout/preview` computes the pin. It is for customer display and shadow comparison only.
- Confirm without customer-visible positive drift: `candidate_order_tax_acceptance_at` is the server UTC timestamp when `/v1/checkout/confirm` is accepted by the API. If the current rule set at that timestamp does not increase any line payable or cart payable, this value becomes `order_tax_acceptance_at`.
- Confirm with upward drift: the order enters `awaiting_gst_reconsent`; `order_tax_acceptance_at` remains null. If the customer accepts, the server UTC timestamp of `/v1/orders/{order_id}/gst-reconsent/accept` becomes `order_tax_acceptance_at`. If the customer declines or times out, no accepted order tax timestamp is created for that saga run.
- Downward-only drift: the confirm server timestamp becomes `order_tax_acceptance_at`; the lower payable total is used without customer reconsent.
- Payment capture, invoice numbering, fulfillment, delivery, and support views must consume the frozen `order_tax_acceptance_at` and `order_line_tax_snapshot`. They must not reselect a later tax date.
- `order_tax_business_date` is the Asia/Kolkata calendar date derived from `order_tax_acceptance_at`.

### Effective interval rule

GST rule intervals are lower-inclusive and upper-exclusive: `effective_from <= order_tax_acceptance_at < effective_to`. Source documents that specify an effective date without a time are converted to `00:00:00.000 Asia/Kolkata` for that date, then stored as UTC. `effective_to` is null for the latest active interval until superseded.

### Boundary examples

| Scenario | Example | Expected lookup |
|---|---|---|
| Midnight IST boundary | Rule B effective from `2026-06-15T00:00:00+05:30`. Confirm at `2026-06-14T23:59:59.999+05:30`. | Rule A applies because the acceptance timestamp is before Rule B's lower bound. |
| Exact boundary | Rule B effective from `2026-06-15T00:00:00+05:30`. Confirm at `2026-06-15T00:00:00.000+05:30`. | Rule B applies because lower bound is inclusive. |
| Future-dated notification | Source imported on `2026-06-10`, effective from `2026-06-15T00:00:00+05:30`. | Before the effective instant, only dry-run and shadow may use Rule B. Live pin/confirm uses the previous active rule. |
| Backdated correction before invoice | Correction activated on `2026-06-20`, effective from `2026-06-01T00:00:00+05:30`; order is not numbered and is still in saga. | Next confirm/recompute uses the correction through the saga matrix; lower delta creates refund intent, higher delta requires reconsent. |
| Backdated correction after numbered invoice | Same correction, but invoice is already numbered. | Existing invoice/order tax snapshot remains immutable. V2-056 emits `gst.tax_adjustment_required.v1` for V2-040 to decide CN/DN behavior. |

## Data model

### `gst_source_document`

Platform-scope official-source record.

Fields: `id`, `source_type`, `official_source_allowlist_key`, `notification_number`, `source_publication_id`, `source_url`, `stored_object_ref`, `source_sha256`, `publication_date`, `effective_from`, `effective_to`, `accessed_at`, `uploaded_by_actor_id`, `reviewed_by_actor_id`, `status`, `created_at`, `activated_at`, `rejection_reason`, `retention_class`, `sealed_evidence_ref`.

Unique: `(source_type, notification_number)`.

### `gst_source_parse_result`

Platform-scope deterministic parser output from one stored official source artifact.

Fields: `id`, `source_document_id`, `parser_name`, `parser_version`, `source_row_locator`, `source_row_hash`, `raw_hsn_text`, `normalized_hsn_candidate`, `hsn_precision_digits`, `supply_type`, `taxability`, `cgst_bps`, `sgst_bps`, `igst_bps`, `cess_bps`, `cess_mode`, `publication_date`, `effective_from`, `effective_to`, `confidence_class`, `conflict_state`, `review_queue_item_id NULL`, `created_at`.

Constraints: parse results are append-only and cannot activate rates directly; `source_document_id` must point to an allowlisted official source for any result that can feed `gst_rate_rule`; `conflict_state` is one of `none`, `official_overlap`, `missing_effective_date`, `low_precision_hsn`, `multiple_hsn_candidates`, `unsupported_cess`, `merchant_hint_conflict`, or `parser_unmapped`.

### `gst_tax_profile_review_queue`

Tenant-scoped review queue for product tax profile backfill and HSN conflicts.

Fields: `id`, `tenant_id`, `master_product_id`, `store_listing_id`, `raw_source_hsn`, `normalized_hsn_candidate`, `hsn_precision_digits`, `source_hsn_kind`, `merchant_rate_hint_bps NULL`, `official_parse_result_ids`, `current_profile_id NULL`, `conflict_state`, `sellability_state`, `review_state`, `approval_decision_id NULL`, `reviewed_by_actor_id NULL`, `reviewed_at NULL`, `created_at`.

Constraints: `sellability_state` is `non_sellable_tax_review_required` by default for missing, low-precision, ambiguous, unsupported, or conflicting taxable rows; transition to `sellable_profile_approved` requires an approved `product_tax_profile` version and approval decision. Review rows are append-only except state transitions through audited functions.

### `gst_approval_roster`

Platform-scope named approver roster.

Fields: `id`, `environment`, `scope`, `version`, `tax_admin_actor_ids`, `finance_legal_ca_actor_ids`, `catalog_approver_actor_ids`, `sre_release_actor_ids`, `backup_actor_ids`, `effective_from`, `effective_to`, `configured_by_actor_id`, `approved_by_actor_id`, `status`, `created_at`.

Constraints: production roster requires at least two finance/legal/CA actor IDs, one tax admin actor ID, one catalog approver actor ID, one SRE/release actor ID, and at least one backup. Actor IDs must resolve through V2-026 and capability registry checks. Display role names are not authorization.

### `gst_approval_decision`

Durable two-person approval proof for source interpretation, rate publication, product tax profile, re-slab apply, and production activation.

Fields: `id`, `approval_scope`, `target_type`, `target_id`, `environment`, `roster_id`, `roster_version`, `actor_id`, `actor_capability`, `decision`, `reason_code`, `sealed_memo_ref`, `step_up_proof_id`, `source_document_id`, `dry_run_report_id`, `impact_summary_hash`, `approved_fields_hash`, `created_at`.

Constraints: self-approval is forbidden by `(actor_id != target_created_by_actor_id)` and by target-bound V2-026 step-up. The second approval must come from a different actor and an eligible capability group. Approval records are append-only.

### `gst_rate_publication`

Platform-scope activation package.

Fields: `id`, `source_document_id`, `parser_version`, `dry_run_report_id`, `approval_state`, `activation_state`, `environment`, `effective_from`, `effective_to`, `impact_summary_json`, `blocked_category_count`, `approval_decision_ids`, `roster_snapshot_id`, `production_gate_artifact_id`, `created_by_actor_id`, `created_at`, `activated_at`.

### `gst_rate_rule`

Platform-scope effective rule.

Fields: `id`, `publication_id`, `source_document_id`, `official_source_ref`, `hsn_code`, `hsn_precision_digits`, `supply_state_code`, `supply_type`, `taxability`, `cgst_bps`, `sgst_bps`, `igst_bps`, `cess_bps`, `cess_mode`, `effective_from`, `effective_to`, `status`, `supersedes_rule_id`, `source_snapshot_hash`, `stored_artifact_ref`, `conflict_resolution_policy`, `approval_decision_id`, `created_at`.

Constraints: no overlap for active intervals; every active rule must resolve to one official source document or official URL plus hash/stored artifact; `conflict_resolution_policy` v1 is `official_source_wins_review_import_conflict`; `cess_mode` v1 is `percentage_only`; state-specific override requires explicit source evidence.

### `product_tax_profile`

Tenant-scoped mapping.

Fields: `id`, `tenant_id`, `master_product_id`, `store_listing_id`, `raw_source_hsn`, `normalized_hsn`, `hsn_precision_digits`, `source_hsn_kind`, `imported_gst_rate_hint_bps NULL`, `rate_profile_id`, `official_source_ref`, `official_parse_result_id NULL`, `supply_type`, `taxability`, `price_tax_mode`, `restricted_category_state`, `sellability_state`, `approval_status`, `version`, `effective_from`, `effective_to`, `source_artifact_ref`, `source_evidence_ref`, `source_conflict_state`, `approval_decision_id`, `approved_by_actor_id`, `approved_at`, `created_by_actor_id`, `created_at`.

Constraints: approved profiles require `normalized_hsn`, `hsn_precision_digits`, `rate_profile_id`, `official_source_ref`, `approval_decision_id`, `approved_by_actor_id`, and `approved_at`; imported GST rate hints cannot update `rate_profile_id`; `sellability_state` is one of `non_sellable_tax_review_required`, `sellable_profile_approved`, or `quarantined`; `source_conflict_state` is one of `none`, `low_precision`, `ambiguous_hsn`, `imported_rate_disagrees`, `official_source_missing`, or `review_required`.

### `cart_line_gst_pin`

Tenant-scoped checkout pin.

Fields: `tenant_id`, `cart_id`, `line_id`, `reservation_id`, `pricing_snapshot_line_id`, `product_tax_profile_id`, `product_tax_profile_version`, `rate_rule_id`, `hsn_code`, `supply_state_code`, `taxable_base_paise`, `cgst_paise`, `sgst_paise`, `igst_paise`, `cess_paise`, `gross_line_total_paise`, `preview_tax_lookup_at`, `pinned_at`, `expires_at`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `pin_hash`. The idempotency record fields are non-authoritative support references to V2-004, not replay keys for this table.

### `order_line_tax_snapshot`

Immutable tenant-scoped snapshot.

Fields mirror pin plus `order_id`, `order_line_id`, `order_tax_clock_id`, `order_tax_acceptance_at`, `order_tax_business_date`, `adjustment_event_id`, `source_kind`, `invoice_document_id`, `credit_note_document_id`, `created_at`, and source metadata. No taxable value, rate, HSN, product tax profile, or source fields can be edited after insert.

### `gst_reconsent_case`

Tenant-scoped customer decision.

Fields: `id`, `tenant_id`, `order_id`, `saga_run_id`, `reservation_id`, `status`, `old_total_paise`, `new_total_paise`, `delta_paise`, `line_diff_json`, `positive_line_count`, `negative_line_count`, `expires_at`, `decision_actor_id`, `decision_at`, `decision_source`, `timeout_job_id`, `notification_outbox_ids`, `final_order_state`, `final_payment_state`, `completed_at`.

### `gst_dry_run_report`

Fields: `id`, `publication_id`, `mode`, `tenant_scope`, `cohort_id`, `affected_hsn_codes`, `listing_count`, `open_cart_count`, `reservation_count`, `pending_order_count`, `captured_payment_count`, `invoice_state_counts_json`, `blocked_categories_json`, `summary_hash`, `scan_started_at`, `scan_completed_at`, `created_by_actor_id`, `created_at`.

### `gst_reslab_run` and `gst_reslab_run_item`

Tenant-scoped job state with source publication, mode, cursor, chunk size, old/new profile/rule IDs, projection JSON hashes, item status, retry count, poison reason, error code, rollback/forward-fix references, and audit IDs.

### `gst_production_activation_gate`

Machine-checkable production gate record.

Fields: `id`, `environment`, `publication_id`, `cohort_id`, `artifact_manifest_ref`, `finance_legal_approval_decision_ids`, `v2_052_retention_artifact_id`, `dependency_gate_artifact_ids`, `shadow_evidence_artifact_id`, `rollback_drill_artifact_id`, `support_readiness_artifact_id`, `dashboard_artifact_id`, `smoke_artifact_id`, `status`, `created_by_actor_id`, `approved_by_actor_id`, `created_at`, `approved_at`.

### `gst_audit_event`

Append-only safe audit record for every mutation.

Fields: `id`, `event_time`, `actor_id_hash`, `service_principal_id`, `tenant_id`, `target_type`, `target_id`, `action`, `capability`, `request_id`, `trace_id`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `before_hash`, `after_hash`, `reason_code`, `result`, `error_code`, `sealed_payload_ref`.

Audit payloads must not include customer phone, customer address, raw provider payloads, raw source files, or free-text legal notes.

## API contract

All APIs use V2-004 envelopes, V2-050 namespace/versioning, V2-026 protected-action checks for high-risk mutations, and V2-004 idempotency for mutations. All mutation routes require the `Idempotency-Key` header and use the shared `idempotency_record (tenant_id, scope, key)` for replay and conflict authority. Same key plus matching canonical `request_hash` returns the original response. Same key plus different canonical `request_hash` returns HTTP 409 with `idempotency.key_reuse`. Replay after success must not duplicate audit rows, events, payments, refunds, re-slab items, or approval decisions.

### Admin GST routes

| Method | Path | Capability | Request payload | Success response | Errors |
|---|---|---|---|---|---|
| POST | `/v1/admin/gst/source-documents` | `gst.source_document.create` | `source_type`, `official_source_allowlist_key`, `notification_number`, `source_url` or `stored_object_ref`, `source_sha256`, `publication_date`, `effective_from`, `accessed_at` | 201 `source_document_id`, `status=draft`, `source_sha256` | 400 `gst.source_missing`; 403 `permission.denied`; 422 `gst.source_untrusted`; 409 idempotency conflict |
| POST | `/v1/admin/gst/rate-publications/{id}/validate` | `gst.rate_publication.validate` | `parser_version`, `source_document_id`, `rows[]` with HSN/rate/effective fields, `tenant_scope`, `cohort_id` | 202 `dry_run_report_id`, `validation_state`, `impact_summary_hash` | 422 `gst.rate_overlap`, `gst.hsn_unapproved`, `gst.specific_cess_unsupported`; 424 `audit.write_failed` |
| POST | `/v1/admin/gst/rate-publications/{id}/approve` | `gst.rate_publication.approve` | `approval_scope`, `decision`, `reason_code`, `sealed_memo_ref`, `roster_id`, `step_up_token`, `approved_fields_hash` | 201 `approval_decision_id`, `approval_state` | 403 `approval.ineligible_actor`; 409 `approval.second_actor_required`; 422 `approval.roster_missing` |
| POST | `/v1/admin/gst/rate-publications/{id}/activate` | `gst.rate_publication.activate` | `environment`, `cohort_id`, `gate_artifact_ids`, `requested_effective_from`, `dry_run_report_id` | 202 `activation_state`, `publication_id`, `activated_rule_count` | 403 `gst.production_gate_blocked`; 409 `gst.rate_overlap`; 424 `audit.write_failed` |
| GET | `/v1/admin/gst/rate-publications` | `gst.rate_publication.read` | Query `state`, `environment`, `hsn_code`, `source_document_id`, `cohort_id` | 200 paged list with safe source refs and gate state | 403 `permission.denied` |
| POST | `/v1/admin/gst/product-tax-profiles` | `gst.product_tax_profile.write` | `tenant_id`, `master_product_id` or `store_listing_id`, `hsn_code`, `supply_type`, `taxability`, `price_tax_mode`, `effective_from`, `source_evidence_ref` | 201 `product_tax_profile_id`, `version`, `approval_status=pending` | 422 `gst.hsn_unapproved`, `gst.category_blocked`; 403 permission |
| POST | `/v1/admin/gst/product-tax-profiles/{id}/approve` | `gst.product_tax_profile.approve` | `decision`, `approval_decision_id` or approval payload, `step_up_token` | 200 `approval_status`, `version` | 409 `approval.second_actor_required`; 424 audit |
| POST | `/v1/admin/gst/reslab-runs` | `gst.reslab.run` | `tenant_scope`, `publication_id`, `mode=dry_run|apply`, `cohort_id`, `hsn_codes`, `max_items`, `chunk_size` | 202 `reslab_run_id`, `state=queued`, `estimated_items` | 403 `gst.production_gate_blocked`; 422 `gst.category_blocked`; 429 `rate_limit.exceeded` |
| GET | `/v1/admin/gst/reslab-runs/{id}` | `gst.reslab.read` | Path ID | 200 run summary, item counts, poison items, rollback refs | 403 permission; 404 not found |

### Checkout/customer routes

| Method | Path | Request payload | Success response | Errors |
|---|---|---|---|---|
| POST | `/v1/checkout/preview` | Existing V2-039/V2-003 preview payload | 200 includes `tax_snapshot_version`, `gst_pin_id`, `pin_hash`, `pin_expires_at`, `safe_source_refs[]`, and `gst_shadow_result` when enabled | 422 `gst.rate_not_found`, `gst.hsn_unapproved`, `gst.category_blocked` |
| POST | `/v1/checkout/confirm` | Existing confirm payload plus `gst_pin_id`, `pin_hash`, `reservation_id` | 200 `order_state=confirmed` or 202 `order_state=awaiting_gst_reconsent`, `reconsent_case_id`, `old_total_paise`, `new_total_paise`, `expires_at` | 409 `gst.pin_expired`; 409 `reservation.expired`; 422 `gst.rate_changed_reconsent_required` |
| GET | `/v1/orders/{order_id}/gst-reconsent` | Path order ID | 200 `status`, `old_total_paise`, `new_total_paise`, `delta_paise`, `line_diff[]`, `expires_at`, `available_actions[]` | 403 object auth; 404 no active case; 410 expired |
| POST | `/v1/orders/{order_id}/gst-reconsent/accept` | `reconsent_case_id`, `decision_token`, `client_seen_delta_hash` | 202 `status=accepted`, `order_tax_acceptance_at`, `next_order_state`, `payment_action` | 409 `gst.reconsent_expired`; 409 `reservation.expired`; 424 `payment.delta_capture_failed` |
| POST | `/v1/orders/{order_id}/gst-reconsent/decline` | `reconsent_case_id`, `decision_token`, `client_seen_delta_hash` | 202 `status=declined`, `next_order_state`, `refund_or_release_action` | 409 already decided; 424 refund intent failed |

### Internal routes

| Method | Path | Producer/owner | Request payload | Response |
|---|---|---|---|---|
| POST | `/v1/internal/tax/gst/lookup` | Tax service | `tenant_id`, `hsn_code`, `supply_state_code`, `supply_type`, `product_tax_profile_id`, `lookup_at`, `price_tax_mode`, `taxable_base_paise`, `quantity_scale` | `rate_rule_id`, `publication_id`, tax components, `source_hash`, `effective_interval` |
| POST | `/v1/internal/tax/gst/shadow-compare` | Checkout service | Current tax result plus registry lookup input and `preview_hash` | `match_state`, `diff_components`, `metric_tags`, `operation_task_id` |
| POST | `/v1/internal/tax/gst/recompute-order-lines` | Order/tax worker | `order_id`, `saga_run_id`, `lookup_at`, `reason`; requires V2-004 `Idempotency-Key` header | `drift_direction`, `line_diffs`, `required_action` |
| POST | `/v1/internal/tax/gst/reconcile-rate-registry` | SRE/tax worker | `business_date`, `tenant_scope`, `cohort_id` | `missing_count`, `overlap_count`, `mismatch_count`, `artifact_id` |

### Error behavior

| Error code | HTTP | Behavior |
|---|---|---|
| `gst.source_untrusted` | 422 | Reject source or activation; no state change except audit. |
| `gst.source_missing` | 400 | Reject source upload or activation. |
| `gst.rate_overlap` | 409 | Reject validation/activation; include conflicting rule IDs. |
| `gst.rate_not_found` | 422 | Fail checkout/re-slab closed; create operation task. |
| `gst.hsn_unapproved` | 422 | Block listing or checkout line until profile approved. |
| `gst.category_blocked` | 422 | Block affected category/listing with reason taxonomy. |
| `gst.specific_cess_unsupported` | 422 | Block affected line/category until model extension. |
| `gst.pin_expired` | 409 | Require new preview/reservation; do not continue confirm. |
| `gst.rate_changed_reconsent_required` | 202/422 | Create or return active reconsent case; no additional capture. |
| `gst.reconsent_expired` | 409 | Follow timeout branch and require new checkout if eligible. |
| `approval.second_actor_required` | 409 | Record no approval; return required approver capability groups. |
| `gst.production_gate_blocked` | 403 | Deny production activation and audit missing gates. |

## Event contract

All events use V2-051 envelopes with `event_id`, `event_type`, `schema_version`, `occurred_at`, `producer`, `tenant_id` when applicable, `aggregate_type`, `aggregate_id`, `aggregate_version`, optional `idempotency_record_scope` and `idempotency_record_ref_hash` references, `trace_id`, and safe payload. These references are not consumer or HTTP replay authority. Consumers must deduplicate by `event_id` and by aggregate version. Replays must preserve original `event_id`, `occurred_at`, and payload hash with `replay_reason`.

| Event | Producer | Consumers | Required payload | Privacy and replay |
|---|---|---|---|---|
| `gst.rate_publication_activated.v1` | Tax activation worker | Checkout tax lookup cache, catalog re-slab worker, observability, support | `publication_id`, `source_document_id`, `environment`, `cohort_id`, `effective_from`, `rule_count`, `approval_decision_ids`, `roster_snapshot_id`, `dry_run_report_id`, `source_hash` | Platform-scoped, no customer PII. Replay triggers idempotent cache refresh and re-slab scan only once per aggregate version. |
| `gst.product_tax_profile_changed.v1` | Catalog/tax profile service | Checkout, catalog, search projection, support | `tenant_id`, `product_tax_profile_id`, `version`, `master_product_id`, `store_listing_id`, `old_hsn_code`, `new_hsn_code`, `effective_from`, `approval_decision_id`, `reason_code` | Tenant-scoped; no customer PII. Search consumers treat as projection-only. |
| `gst.cart_pin_created.v1` | Checkout tax service | Order saga, analytics, support | `tenant_id`, `cart_id`, `reservation_id`, `pin_hash`, `pin_expires_at`, `rate_rule_ids`, `tax_snapshot_version`, `total_tax_paise`, `gross_total_paise` | Customer identifiers are hashed or omitted. Replay must not create duplicate pins. |
| `gst.reconsent_case_state_changed.v1` | Order/tax service | Notifications, support, analytics, payments/order saga | `tenant_id`, `order_id`, `reconsent_case_id`, `old_status`, `new_status`, `old_total_paise`, `new_total_paise`, `delta_paise`, `expires_at`, `decision_source`, `final_order_state`, `final_payment_state` | No raw address/phone. Replay does not resend notifications unless consumer replay flag explicitly allows synthetic audit. |
| `gst.tax_adjustment_required.v1` | Tax adjustment worker | V2-040 invoice service, V2-012 payments, finance reconciliation, support | `tenant_id`, `order_id`, `invoice_document_id`, `order_tax_clock_id`, `adjustment_reason`, `line_diffs[]`, `old_total_paise`, `new_total_paise`, `delta_paise`, `numbered_invoice=true`, `source_publication_id` | Financial event retained under V2-052. Consumers must be idempotent by `order_id` plus `source_publication_id`. |
| `gst.catalog_tax_projection_changed.v1` | Re-slab apply worker | Search indexer, catalog UI, analytics | `tenant_id`, `reslab_run_id`, `reslab_run_item_id`, `store_listing_id`, `old_profile_version`, `new_profile_version`, `old_projection_hash`, `new_projection_hash`, `price_tax_mode`, `blocked_reason` | Projection-only. Checkout cannot consume search projection as authority. |
| `gst.reslab_run_state_changed.v1` | Re-slab worker | Admin UI, SRE dashboard, support | `tenant_id`, `reslab_run_id`, `old_state`, `new_state`, `processed_count`, `failed_count`, `poison_count`, `lag_seconds`, `rollback_ref` | Tenant-scoped. Replay updates dashboard counters idempotently. |
| `gst.production_gate_blocked.v1` | Activation API | SRE, finance/legal, audit dashboard | `publication_id`, `environment`, `missing_gate_codes[]`, `actor_id_hash`, `request_id`, `roster_id` | Safe audit fields only. Page on production bypass attempts. |

## State machines

### Source/publication

`uploaded -> validated -> approval_pending -> approved -> activation_pending -> activated -> superseded`

Terminal rejects: `rejected`.

Forbidden: active rule edit, source deletion, activation without official evidence, activation without two-person approval, activation without roster snapshot, production activation while legal gate is open.

### GST pin

`created -> matched -> snapshot_inserted`

Alternative paths: `created -> expired`, `created -> drifted -> reconsent_pending`, `created -> drifted -> rate_down_adjusted`, `created -> replaced`.

### Reconsent case

`pending -> accepted -> completed`

`pending -> declined -> completed`

`pending -> timed_out -> completed`

`pending -> cancelled_by_system -> completed`

### Re-slab run

`queued -> running -> completed`

`running -> paused -> running`

`running -> failed -> running|cancelled`

`queued|running|paused -> cancelled`

### Order tax clock

`candidate -> accepted`

`candidate -> reconsent_pending -> accepted`

`candidate|reconsent_pending -> expired|cancelled|superseded`

## Saga outcome matrix

| Branch | Starting state | GST condition | Customer action | Reservation outcome | Payment outcome | Invoice/refund outcome | Final order outcome | Required event/audit |
|---|---|---|---|---|---|---|---|---|
| No drift | Preview pin valid, confirm before expiry | Components and payable match candidate timestamp | None | Reservation remains held | Continue normal V2-012 capture using frozen total | Insert `order_line_tax_snapshot`; V2-040 invoices from snapshot | Continue V2-003 saga | `gst.cart_pin_created.v1`, audit confirm |
| Upward drift before capture | Confirm before payment capture | Any line or total payable increases | Pending reconsent | Hold until reconsent expiry if V2-003 permits | No new capture | No invoice | `awaiting_gst_reconsent` | Reconsent case event |
| Upward drift accepted before reservation expiry | `awaiting_gst_reconsent` | New accepted timestamp still valid | Accept | Reservation remains held | V2-012 captures accepted total or additional delta | Snapshot inserted after accept | Resume saga | Audit accept; reconsent state changed |
| Upward drift accept after reservation expiry | `awaiting_gst_reconsent` | Reservation expired before accept | Accept attempted | Reservation released | No capture; any prior auth/capture follows V2-012 release/refund | No new invoice | Cancel or require new checkout | `gst.reconsent_expired`; audit denial |
| Upward drift declined | `awaiting_gst_reconsent` | Positive delta remains | Decline | Release reservation | Void auth or refund captured amount via V2-012 | No new invoice; if already numbered use adjustment event | Cancel order or V2-003 recovery state | Reconsent declined event; refund intent if needed |
| Upward drift timed out | `awaiting_gst_reconsent` | Customer does not decide by `expires_at` | Timeout job | Release reservation | Void auth or refund captured amount via V2-012 | No new invoice; if already numbered use adjustment event | Cancel order or V2-003 recovery state | Reconsent timed_out event |
| Downward drift before capture | Confirm before capture | All positive deltas are zero and total decreases | None | Reservation remains held | Capture lower accepted total | Snapshot uses lower total | Continue saga | Audit downward adjustment |
| Downward drift after capture before numbered invoice | Captured, invoice not numbered | Accepted total decreases | None | Reservation unchanged | Create V2-012 refund intent for delta | Invoice uses lower snapshot once refund/adjustment state allows | Continue or hold per payment state | Adjustment audit; refund intent |
| Drift after numbered invoice | Invoice numbered | Any correction affects numbered invoice | None in V2-056 | No reservation change | V2-012 handles payment only after V2-040 decision | Do not mutate invoice; emit adjustment-required event | Finance/invoice adjustment workflow | `gst.tax_adjustment_required.v1` |
| Mixed drift net positive | Some lines up, some down, cart total increases | Positive total | Accept/decline/timeout | Same as upward branch | Same as upward branch | Snapshot after accept only | Same as upward branch | Reconsent event includes line diffs |
| Mixed drift net zero or negative with a positive line | At least one line up, cart total unchanged or lower | Customer-visible line increase | Reconsent required for trust; no additional capture if net non-positive | Hold until decision | If accepted and net lower after capture, refund net lower amount | Snapshot after accept; no invoice mutation | Resume or cancel per decision | Reconsent event with `additional_capture_paise=0` |
| Substitute HSN before confirm | Substitute line replaces original | Substitute HSN rate differs | If payable up, reconsent; if down, lower adjustment | Reservation rechecked for substitute line | Capture/refund accepted total | Snapshot stores substitute profile and source kind | Continue after branch | Profile change and pin audit |
| Substitute HSN after numbered invoice | Numbered invoice exists | Substitute/correction affects invoiced line | None in V2-056 | No reservation change | No direct ledger mutation by V2-056 | Emit adjustment event for V2-040 CN/DN decision | Adjustment workflow | `gst.tax_adjustment_required.v1` |
| Missing rate/profile | Any checkout/re-slab state | Approved rate or profile absent | Not applicable | Block or release per V2-003 | No capture | No invoice | Fail closed and create operation task | Audit `gst.rate_not_found` |

## Background jobs and workload controls

| Job | Trigger | Idempotency | Workload controls | Notes |
|---|---|---|---|---|
| `gst_rate_publication_validate` | Source/CSV update | `publication_id:version` | Max 10,000 rows per validation batch; fail fast on overlap; runtime budget 10 minutes | Produces validation and dry-run report. |
| `gst_rate_activate` | Approved activation | `publication_id:activate` | Single active worker per publication; lock timeout 60 seconds; retries 3 | Production path denied until gates pass. |
| `gst_shadow_compare` | Checkout preview | `tenant_id:cart_id:preview_hash` | Async timeout 250 ms; drop to metric-only on backpressure | Metrics only; no customer total change. |
| `gst_catalog_reslab_scan` | Activation/manual run | `tenant_id:publication_id:scan` | Cursor chunks of 1,000 listings; pause if DB p95 exceeds 200 ms for 5 minutes | Cursor based. |
| `gst_catalog_reslab_apply` | Scan chunk | `run_id:chunk_cursor` | Apply chunks of 250 items; item retries 3; poison item after 3 deterministic failures; pause run if poison rate exceeds 1 percent | Item-level idempotency. |
| `gst_reconsent_timeout` | Every minute | `reconsent_case_id:timeout` | Max 500 cases per minute per tenant; oldest first | Completes timeout flow. |
| `gst_pin_reaper` | Every minute | `tenant_id:minute_bucket` | Best effort; confirm still guards | Marks stale pins expired. |
| `gst_rate_registry_reconcile` | 6-hourly and post deploy | `business_date:tenant_id` | Runtime budget 15 minutes per cohort; alert on any active overlap | Detects missing baseline/overlaps. |
| `gst_hsn_profile_backfill` | Rollout | `tenant_id:cursor` | Chunks of 500 listings; unresolved listing becomes blocked with reason taxonomy | Blocks unresolved listings. |

Backpressure pauses non-critical dry-run, shadow, and re-slab jobs when payment/refund queues are behind by more than 5 minutes, event replay lag is above 10 minutes, or audit write latency p95 exceeds 500 ms for 5 minutes. Critical confirm and reconsent accept paths fail closed rather than falling back to stale rates.

## Permissions matrix

| Action | Customer | Operator | Catalog manager | Tax admin | Finance/legal/CA approver | Platform/SRE | System |
|---|---|---|---|---|---|---|---|
| View own GST reconsent | Own order | Denied | Denied | Denied | Denied | Case-bound only | Service read |
| Accept/decline reconsent | Own order | Denied | Denied | Denied | Denied | Denied | Timeout only |
| Upload source document | Denied | Denied | Denied | Allowed with step-up | Denied | Denied unless break-glass capability | Denied |
| Validate publication | Denied | Denied | Read impact | Allowed | Read validation | Capability only | Worker |
| Approve source/rate publication | Denied | Denied | Denied unless catalog scope | Cannot self-final-approve | Allowed, second actor required | Named approver only | Denied |
| Activate production publication | Denied | Denied | Denied | Request only | Approval required | Execute only with gate artifact and step-up | Worker after gate |
| Create/edit product tax profile | Denied | Denied | Allowed with audit | Review only | Review only | Denied unless break-glass capability | Backfill only |
| Approve product tax profile | Denied | Denied | Second actor only | Denied | Allowed for high-risk categories | Denied unless named | Denied |
| Run re-slab | Denied | Read impact | Allowed | Allowed | Approve high blast radius | Replay with reason | Scheduled |
| View support diagnostic | Own order safe summary | Case-bound masked view | Tenant scoped only | Source refs only | Approval history only | Case-bound/admin audit | Service read |
| Replay job | Denied | Denied | Denied | Request only | Approve high risk | Allowed with step-up | Idempotent replay |

Denied tests are required for same-tenant wrong actor, cross-tenant actor, missing capability, stale step-up, object-ID spoofing, self-approval, direct service-principal misuse, roster actor not in scope, and feature-flag bypass.

## Security/privacy

- GST source documents must not contain customer PII.
- General audit payloads store safe IDs and hashes, not customer phone, address, raw provider payloads, raw source files, or free-text legal notes.
- Full source files and legal memos use sealed evidence storage under V2-052/V2-029 controls.
- Platform-scope rate publication impact previews must query tenant data through scoped service execution, not broad interactive RLS bypass.
- Download of source evidence requires authenticated session, capability, fresh step-up where configured, and short-lived server-mediated access.
- Audit write failure fails the business mutation closed.
- Object storage and retention behavior inherit V2-052 legal-hold and WORM rules.
- Source upload is rate-limited to 10 attempts per actor per hour and 50 per environment per day; excess attempts emit `security.gst_source_upload_anomaly`.
- Reconsent accept/decline is rate-limited to 5 attempts per order per 10 minutes and is bound to a decision token and latest delta hash.
- Repeated blocked category edits, source replacements, self-approval attempts, and production gate bypass attempts create security/audit anomaly events and are visible in SRE dashboards.

## Failure modes

| Failure | Expected behavior |
|---|---|
| Official source unavailable | Allow draft with stored hash/metadata; deny activation until approver records acceptable evidence. |
| Source is unofficial | Reject with `gst.source_untrusted`. |
| Imported ERP/GST software rate disagrees with official active rule | Use official approved rule for checkout/re-slab, retain imported raw value as evidence, mark product profile `source_conflict_state=imported_rate_disagrees`, and require tax/catalog review. |
| Short or ambiguous HSN import | Preserve raw HSN and precision, deny sellable profile activation unless approved as a permitted category candidate or normalized to an official-source-backed HSN. |
| Rate interval overlap | Reject validation and activation. |
| Missing HSN/rate | Checkout/invoice/re-slab fail closed and create operational task. |
| Specific/unit cess required | Block affected listing/category until model is extended and approved. |
| Pin expired | Confirm returns `gst.pin_expired`; new preview/reservation required. |
| Rate up after preview | Create reconsent; do not collect more or finalize higher payable without accept. |
| Rate down after capture | Create lower payable and refund/adjustment intent. |
| Invoice already numbered | Emit adjustment required; V2-040 owns CN/DN. |
| Re-slab worker crash | Resume cursor; item idempotency prevents duplicate projection. |
| Search stale | Search marks stale; checkout reads DB. |
| Audit write failure | Business mutation rolls back or fails closed before external side effects. |
| Production activation attempted without gates | Deny and audit `approval.missing` or `gst.production_gate_blocked`. |
| Approval roster missing or stale | Deny approval/activation and return `approval.roster_missing`. |
| Event publish failure after committed mutation | Outbox retry blocks rollout gate until event is delivered or compensated. |

## Edge cases

- Rate effective at midnight IST during active checkout.
- Future-dated notification imported early.
- Backdated official correction after invoices are numbered.
- Product HSN and rate change occur together.
- Tax-inclusive gross price remains constant while tax split changes.
- Tax-exclusive gross payable changes.
- Mixed cart with both upward and downward line drift.
- Coupon changes taxable base while rate changes.
- Weighted quantity lines with fractional quantities.
- Substitute line has different HSN from original.
- Customer accepts reconsent after reservation expiry.
- Multi-outlet tenant after V2-062, with different supply states.
- GST Portal HSN search disagrees with legal memo or notification interpretation.
- Source approval succeeds but audit/event publish fails.
- Search projection receives re-slab event before checkout profile cache refresh.

## UI/UX, notification, and copy contract

Customer app states for GST reconsent: loading, no active case, pending, accept in progress, decline in progress, already decided, expired, payment delta failed, refund pending, permission denied, stale/offline.

Admin GST routes under `/v1/admin/gst/*`: source document list/detail, upload wizard, validation result, dry-run impact, approval queue, activation status, product tax profile queue, re-slab run list/detail, pending reconsent list, and rate lookup diagnostic.

Customer copy must not present tax advice. Required customer reconsent copy:

`A tax rate changed for one or more items in this order. Your total changed from Rs {old_total} to Rs {new_total}. Accept the new total by {expires_at_ist} to continue, or cancel this order.`

Required lower-total/refund copy:

`Your order total is lower because tax changed for one or more items. We are processing Rs {refund_amount} back to your original payment method if payment was already captured.`

Required blocked listing/operator copy:

`Checkout is blocked for this listing because GST source evidence or HSN approval is missing. Resolve the product tax profile before selling this item.`

Notification delivery for reconsent uses V2-011/V2-041 lifecycle rules where available: recipient preference/consent, quiet hours, provider fallback, deep-link invalidation after decision/expiry, and delivery audit. Reconsent decision links must be target-bound to the order and reconsent case and must expire no later than the case expiry.

## Support and admin correction

Support cannot edit rates, product tax profiles, pins, snapshots, payment ledger rows, or invoice documents. Support may view a masked diagnostic payload only under case-scoped authorization.

Support diagnostic payload:

- `case_id`, `tenant_id`, `order_id`, `cart_id`, `reservation_id`, `saga_run_id`.
- `order_tax_clock_id`, `order_tax_acceptance_at`, `order_tax_business_date`, `timezone`.
- Safe source refs: `source_document_id`, `publication_id`, `rate_rule_ids`, `source_sha256`.
- Pin/snapshot hashes, line-level old/new totals, HSN codes, product tax profile versions, and reason codes.
- Payment/refund intent IDs and statuses from V2-012, without raw provider payloads.
- Invoice/CN/DN document IDs and statuses from V2-040, without mutating documents.
- Reconsent status, decision time, expiry, notification delivery status, and customer-visible copy version.
- Audit event IDs and trace IDs.

Support workflow:

1. Customer contacts support or SRE alert creates an incident.
2. Support opens a case-bound GST diagnostic using safe lookup keys.
3. If the issue is source/rate/profile related, support escalates to tax admin and finance/legal/CA approver with reason code `gst_tax_profile_review` or `gst_source_interpretation_review`.
4. Correction requires a new source document, superseding publication, or product tax profile version plus two-person approval. Direct database edits are forbidden.
5. If payment/refund failed, support escalates to payments owner with V2-012 intent ID.
6. If invoice adjustment is required, support escalates to V2-040 invoice owner with `gst.tax_adjustment_required.v1` event ID.

Support SLOs: P0 tax overcharge incident acknowledged within 15 minutes, customer-impacting refund failure triaged within 30 minutes, blocked-category queue reviewed every business day during pilot, and finance/legal escalation owner assigned within 1 business day.

## Analytics

Analytics events are separate from audit events. They must use privacy-safe IDs or hashes, omit phone/address/raw legal notes, and include `tenant_id`, `cohort_id`, `environment`, `feature_flag_state`, `publication_id`, and `schema_version` where applicable.

| Event | Trigger | Required dimensions | Measures |
|---|---|---|---|
| `gst_reconsent_viewed` | Customer opens pending case | `delta_bucket`, `positive_line_count`, `negative_line_count`, `order_state`, `payment_state`, `reservation_state`, `invoice_state`, `channel` | count |
| `gst_reconsent_accepted` | Customer accepts | Same as viewed plus `time_to_decision_bucket`, `additional_capture_bucket` | count, accepted delta |
| `gst_reconsent_declined` | Customer declines | Same as viewed plus `decline_reason` if provided | count, cancelled gross |
| `gst_reconsent_timed_out` | Timeout job completes | Same as viewed plus `timeout_age_bucket` | count, released reservation count |
| `gst_reconsent_expired_action` | Customer acts after expiry | `expired_by_seconds_bucket`, `order_state`, `reservation_state` | count |
| `gst_refund_intent_created` | Downward drift/refund branch | `refund_amount_bucket`, `payment_provider`, `invoice_state`, `reason_code` | count, amount |
| `gst_refund_intent_failed` | V2-012 refund failure | `provider_error_bucket`, `retry_count`, `age_bucket` | count |
| `gst_blocked_category_detected` | Validation/backfill/re-slab blocks a listing | `blocked_reason=missing_source|unapproved_hsn|specific_cess_unsupported|restricted_category|profile_conflict`, `hsn_code_bucket`, `catalog_cohort` | listing count |
| `gst_pilot_cohort_gate_evaluated` | Rollout gate check | `cohort_id`, `gate_result`, `missing_gate_codes[]`, `business_date` | pass/fail count |
| `gst_support_case_opened` | Support case with GST reason | `reason_code`, `order_state`, `refund_state`, `invoice_state`, `cohort_id` | case count, age |

Rollout dashboards must show reconsent funnel conversion, timeout rate, declined rate, refund latency, failed refund recovery, blocked listing count by reason, shadow mismatch rate by cohort, support contact rate per 1,000 GST-affected orders, and production gate pass/fail state.

## Observability

Metrics:

- `gst_rate_lookup_total{result,cohort_id}`
- `gst_rate_lookup_duration_ms{result}`
- `gst_rate_lookup_missing_total{hsn_bucket,cohort_id}`
- `gst_shadow_compare_total{match_state,cohort_id}`
- `gst_pin_created_total{cohort_id}`
- `gst_pin_expired_total{cohort_id}`
- `gst_rate_drift_total{direction,cohort_id}`
- `gst_reconsent_cases{status,cohort_id}`
- `gst_reconsent_timeout_total{cohort_id}`
- `gst_refund_intent_created_total{cohort_id}`
- `gst_refund_intent_failed_total{provider,cohort_id}`
- `gst_reslab_lag_seconds{tenant_id,cohort_id}`
- `gst_reslab_items_total{status,cohort_id}`
- `gst_rate_reconcile_mismatch_total{cohort_id}`
- `gst_publication_activation_total{environment,result}`
- `gst_production_gate_block_total{missing_gate_code}`
- `gst_audit_write_failed_total{action}`

Required logs include request ID, trace ID, actor ID hash, service principal ID, tenant ID where applicable, order ID where applicable, source document ID, publication ID, rate rule ID, HSN, result, error code, and idempotency key hash.

SLOs and alert thresholds:

| Signal | Threshold | Severity | Dashboard | Runbook |
|---|---|---|---|---|
| Active rate baseline missing | Any active pilot HSN without active rule for 5 minutes | P0 | `DASH-GST-RATE-REGISTRY` | `RB-GST-001-missing-baseline` |
| Audit write failure | Any business mutation audit failure | P0 | `DASH-GST-AUDIT` | `RB-GST-002-audit-fail-closed` |
| Production gate bypass attempt | Any denied production activation in production | P0 | `DASH-GST-ROLLOUT` | `RB-GST-003-gate-bypass` |
| Shadow mismatch spike | Mismatch rate above 0.10 percent for 15 minutes in pilot cohort | P1 | `DASH-GST-SHADOW` | `RB-GST-004-shadow-mismatch` |
| Reconsent backlog | More than 100 pending cases or oldest pending case older than 15 minutes in pilot | P1 | `DASH-GST-RECONSENT` | `RB-GST-005-reconsent-backlog` |
| Refund failure | Any failed refund intent older than 10 minutes | P1 | `DASH-GST-REFUNDS` | `RB-GST-006-refund-recovery` |
| Re-slab lag | `gst_reslab_lag_seconds` greater than 1,800 seconds for active pilot cohort | P2 | `DASH-GST-RESLAB` | `RB-GST-007-reslab-lag` |
| Support contact spike | GST support contacts above 5 per 1,000 GST-affected orders in 1 hour | P2 | `DASH-GST-SUPPORT` | `RB-GST-008-support-spike` |

Operational synthetic tests must emit known-good lookup, reconsent, refund, re-slab, and alert samples daily in staging and before every production gate evaluation. Alert rules are not accepted until synthetic samples produce the expected dashboard and runbook links.

## Testing plan

### Deterministic GST math rules

All monetary values are integer paise. Percent rates are basis points. Tax-exclusive line tax is `round_half_up(taxable_base_paise * bps / 10000)` per component. Tax-inclusive line taxable base is `round_half_up(gross_line_total_paise * 10000 / (10000 + total_bps))`; total tax is `gross_line_total_paise - taxable_base_paise`; component allocation uses largest remainder in component order `cgst`, `sgst`, `igst`, `cess`. Quantity uses V2-039 scaled quantity before this spec receives `taxable_base_paise`.

### Golden fixtures

| Fixture | Input | Expected output |
|---|---|---|
| `GST-GOLDEN-001-rate-up-exclusive-local` | Tax-exclusive local supply, taxable base 10,000 paise, old CGST 600 bps + SGST 600 bps, new CGST 900 bps + SGST 900 bps | Old gross 11,200; new gross 11,800; delta +600; `awaiting_gst_reconsent`; no additional capture before accept. |
| `GST-GOLDEN-002-rate-down-after-capture` | Tax-exclusive local supply, taxable base 10,000, old 18 percent split, new 12 percent split, payment captured before recompute, invoice not numbered | Old gross 11,800; new gross 11,200; V2-012 refund intent 600; invoice uses lower snapshot. |
| `GST-GOLDEN-003-inclusive-interstate-stable-gross` | Tax-inclusive interstate gross 11,200, old IGST 1,200 bps, new IGST 1,800 bps | Old taxable 10,000, tax 1,200; new taxable 9,492, tax 1,708; gross unchanged; no customer total delta; snapshot updates only before numbered invoice. |
| `GST-GOLDEN-004-coupon-taxable-base` | Item taxable list value 12,000, V2-039 coupon allocation 2,000, old 5 percent local split, new 18 percent local split | Taxable base 10,000; old gross 10,500; new gross 11,800; delta +1,300; reconsent required. |
| `GST-GOLDEN-005-fractional-quantity` | Quantity 1.250 kg, taxable unit price 8,000 paise/kg, 18 percent local split | Taxable base 10,000; CGST 900; SGST 900; gross 11,800. |
| `GST-GOLDEN-006-substitute-hsn-down` | Original HSN uses 12 percent local split on 10,000 base; substitute HSN uses 5 percent local split on 10,000 base before invoice | Original gross 11,200; substitute gross 10,500; delta -700; snapshot source kind `substitution`; refund intent if captured. |
| `GST-GOLDEN-007-mixed-drift-net-negative` | Line A +600, line B -700, cart delta -100, line A customer-visible total increased | Reconsent required because a line increased; `additional_capture_paise=0`; if accepted after capture, refund intent 100; if declined, cancel/recover by matrix. |
| `GST-GOLDEN-008-midnight-boundary` | Rule B effective exactly `2026-06-15T00:00:00+05:30` | Confirm one millisecond before uses Rule A; confirm at exact boundary uses Rule B. |

### Required tests

- Unit: effective timestamp bounds, lower-inclusive/upper-exclusive intervals, overlap rejection, HSN format, integer paise math, inclusive split, tax-exclusive gross recomputation, drift direction, unsupported cess, blocked categories, reconsent states, and approval roster validation.
- Integration: source upload, validation, dry run, two-person approval, self-approval denial, activation denial without gates, shadow compare, checkout pin write, confirm drift, reconsent accept/decline/timeout, payment refund intent, invoice adjustment event, re-slab resume, audit failure, event outbox failure, and support diagnostic view.
- Contract: OpenAPI schemas for every listed route, event schemas in this spec, notification payloads, V2-004 idempotency replay when the canonical `request_hash` matches, V2-004 `409 idempotency.key_reuse` when the same key has a different canonical `request_hash`, V2-012 refund fixture, V2-040 CN/DN fixture, V2-024 catalog snapshot fixture, and V2-039 taxable base fixture.
- Permission: allow/deny matrix, cross-tenant denial, stale step-up, target-bound step-up denial, self-approval denial, roster-missing denial, service principal scope denial, support case-scope denial, and feature-flag bypass denial.
- Concurrency: activation races, confirm races activation, accept races timeout, accept races reservation expiry, re-slab races tax profile edit, duplicate idempotency, event replay, and payment capture lock contention.
- Migration/backfill: expand-only tables, no hot table rewrite, dry-run baseline coverage, missing HSN blocks listing, resumable backfill, rollback flags preserve evidence, and historical read compatibility.
- Observability: metrics/logs/traces emitted; alert rules evaluate against synthetic samples; dashboards link to required runbooks.

## Rollout plan

1. Deploy expand-only schema, event outbox entries, and flags disabled.
2. Implement source document storage, approval roster, approval decisions, validation, and dry-run impact report.
3. Backfill product tax profiles and baseline rate rules in local/CI/staging only from official source evidence.
4. Run shadow lookup for internal tenant and configured pilot HSN/category cohort.
5. Enable pin writes for internal tenant while confirm remains non-enforcing.
6. Enable confirm drift detection and reconsent in staging/internal tenant.
7. Enable catalog re-slab dry run, then internal apply.
8. Require finance/legal/CA, V2-052, V2-023, dependency gates, support readiness, dashboards, runbooks, and rollback drill before production activation.
9. Enable pilot tenant by HSN/category cohort only.
10. Expand only after stop/go thresholds pass for one complete business day and signed finance/legal review covers impacted HSNs.

### Machine-checkable gate artifacts

| Gate | Artifact name | Storage/owner | Required fields |
|---|---|---|---|
| TAX-001 source evidence | `gst/TAX-001-source-evidence-manifest.json` | V2-023 evidence store; Tax Platform owner | source document IDs, hashes, official allowlist keys, accessed dates, retention class |
| TAX-002 approval roster | `gst/TAX-002-approval-roster-snapshot.json` | V2-023 evidence store; Finance/legal owner | roster ID/version, named actor IDs, capabilities, backup actors, effective interval |
| TAX-003 approval decisions | `gst/TAX-003-approval-decisions.json` | V2-023 evidence store; Finance/legal owner | approval decision IDs, scopes, actor hashes, step-up proof IDs, self-approval check |
| TAX-004 dry-run impact | `gst/TAX-004-dry-run-impact.json` | V2-023 evidence store; Tax Platform owner | dry-run report ID, summary hash, affected counts, blocked category count |
| TAX-005 shadow evidence | `gst/TAX-005-shadow-comparison.json` | V2-023 evidence store; SRE owner | cohort ID, sample size, mismatch rate, missing rate, duration |
| TAX-006 contract tests | `gst/TAX-006-contract-test-report.json` | CI artifact store; API owner | route schemas, event schemas, idempotency, error responses |
| TAX-007 golden math | `gst/TAX-007-golden-fixtures.json` | CI artifact store; Tax Platform owner | all golden fixture IDs and expected outputs |
| TAX-008 observability | `gst/TAX-008-dashboard-runbook-manifest.json` | Observability config; SRE owner | dashboard IDs, alert IDs, runbook IDs, synthetic sample IDs |
| TAX-009 support readiness | `gst/TAX-009-support-readiness.json` | V2-023 evidence store; Support owner | support diagnostic payload proof, copy version, escalation owner, support SLO proof |
| TAX-010 rollback drill | `gst/TAX-010-rollback-drill.json` | V2-023 evidence store; SRE owner | drill timestamp, flags toggled, validation checks, pass/fail, incident comms draft |

### Pilot stop/go thresholds

Pilot expansion is blocked unless all thresholds hold for one complete business day:

- P0 alerts: 0.
- P1 alerts: 0 unresolved at gate time.
- Shadow mismatch rate: less than or equal to 0.10 percent and no missing active rate for pilot HSNs.
- `gst_rate_lookup_missing_total`: 0 for active pilot checkout traffic.
- Pending reconsent backlog: fewer than 100 cases and oldest pending case under 15 minutes.
- Reconsent timeout rate: less than or equal to 5 percent of affected orders unless finance/legal explicitly approves the cohort.
- Refund intent failure: 0 older than 10 minutes.
- Re-slab poison item rate: less than or equal to 1 percent and no checkout-blocking unresolved category outside excluded cohort.
- GST support contacts: fewer than or equal to 5 per 1,000 GST-affected orders.
- All gate artifacts TAX-001 through TAX-010 present and signed by owners.

### Rollback and compensation

Rollback is flag-first and evidence-preserving:

1. Disable `gst_production_activation_enabled`, `gst_catalog_reslab_enabled`, and `gst_reconsent_enabled` for the affected cohort.
2. Pause re-slab runs and mark in-flight chunks `paused`.
3. Stop new reconsent creation; existing pending cases either complete normally within expiry or are cancelled by system with refund/release per saga matrix.
4. Disable pinning only if approved fallback is present; historical registry reads remain enabled for existing snapshots.
5. Keep all source documents, rate rules, pins, snapshots, reconsent cases, adjustment events, and audit rows.
6. Run synthetic lookup, checkout preview, support diagnostic, event replay, and refund recovery checks.
7. Publish support/admin notice with affected cohort, current customer-facing behavior, and escalation owner.

Rollback drill pass/fail checks:

- Flag changes are visible in V2-048 audit within 5 minutes.
- New checkout in affected cohort cannot create a live GST pin if pinning disabled.
- Existing order snapshots remain readable.
- Re-slab worker stops within one chunk and resumes idempotently after re-enable.
- Event replay does not duplicate adjustment, refund, or projection events.
- Support diagnostic still returns safe payload for affected orders.
- No source, rate, pin, snapshot, invoice, or audit row is deleted.

## Production enablement gates

- Finance/legal/CA approval recorded with durable approval decision IDs.
- Named production approval roster configured with actor IDs, capabilities, backups, and effective interval.
- Official source evidence and hashes stored for every active rule.
- Dry-run impact reviewed and accepted.
- Shadow comparison evidence accepted.
- API/event contract tests and golden fixture tests pass.
- V2-003/V2-012/V2-024/V2-039/V2-040/V2-048/V2-051/V2-052 gates accepted.
- V2-023 launch gates pass for paid launch.
- Blocked categories count is zero or explicitly excluded from checkout.
- Dashboard, alerts, runbooks, rollback drill, support readiness, and production smoke evidence are present.
- Pilot stop/go thresholds pass.

## Acceptance criteria

- Every rate rule has official source metadata, source hash where applicable, approval decision IDs, roster snapshot ID, and activation audit.
- Every approved product tax profile preserves raw source HSN, normalized HSN, HSN precision digits, rate profile, source artifact, official source reference, reviewer, approval timestamp, and conflict state.
- Imported ERP/stock-list/GST export values are verified as hints only; shorter HSN rows, ambiguous matches, and imported-rate conflicts are quarantined or routed to tax review before sellable catalog state.
- Official-source parser/importer tests prove stored official artifacts can generate parse results, effective intervals, HSN precision tags, conflict states, and review queue items without production activation or legal conclusions.
- Active rate intervals use lower-inclusive/upper-exclusive timestamp bounds and cannot overlap.
- `order_tax_acceptance_at`, `order_tax_business_date`, acceptance source, rate publication ID, and pin hash are persisted for every accepted order.
- Midnight IST, future-dated, and backdated correction examples produce the expected lookup behavior in tests.
- Dry-run impact report is generated before activation and stores a summary hash used by approval decisions.
- Shadow mode emits mismatches without changing payable totals.
- Checkout pinning stores line-level rate, source, product tax profile, pricing snapshot, and tax evidence.
- Confirm rechecks rates at `candidate_order_tax_acceptance_at` and follows the saga matrix for up/down/mixed/substitution/expired branches.
- Upward drift never charges more or finalizes higher payable without customer reconsent.
- Downward drift creates deterministic lower payable and refund/adjustment intent.
- Invoice tax snapshots are immutable and V2-056 never mutates numbered invoices.
- Restricted, unclear, unapproved, unsupported, or missing-source categories fail closed.
- All listed API routes have schema, status, idempotency, and error behavior contract tests.
- All listed events have schema, producer, consumer, privacy, replay, and deduplication contract tests.
- Catalog re-slab is resumable, audited, bounded by workload controls, and search is non-authoritative.
- Permission, audit, observability, analytics, support, migration, rollback, and launch tests pass.
- Gate artifacts TAX-001 through TAX-010 are machine-checkable and owned.

## Definition of done

- Required schema, APIs, jobs, state machines, flags, events, metrics, permissions, analytics, support flows, and tests are implemented.
- All source evidence contracts store URL, access date, hash or immutable source reference, and approval decision IDs.
- V2-024/V2-039/V2-040 fixture integration passes.
- V2-012 payment/refund integration passes for every saga matrix branch that touches capture/refund.
- V2-052 audit/retention integration passes or production activation remains blocked.
- V2-023 launch gates consume V2-056 TAX-001 through TAX-010 evidence.
- Production remains disabled until finance/legal/CA approval, named roster, retention gates, dependency gates, rollback drill, support readiness, and launch gates pass.

## BLOCKED DECISIONS

### BD-056-001: Named production approval roster

- Owner: Finance/legal leadership with Tax Platform Engineering and SRE/release owner.
- Required decision: Assign production actor IDs and backups for tax admin, finance/legal/CA approver, catalog approver, and emergency SRE approver; approve roster effective interval and capability mapping.
- Engineering gate: Production activation and paid traffic remain blocked until `gst_approval_roster` and TAX-002 gate artifact contain the named roster. Implementation may proceed behind disabled flags with non-production fixture actors.

TAX-002 roster default: role-only approvals are invalid for production GST activation. gst/TAX-002-approval-roster-snapshot.json and production gst_approval_roster must match on roster id/version, named actor IDs, backup actor IDs, capabilities, effective interval, finance/legal owner approval, artifact URI/hash, and actor-separation constraints. Missing, stale, role-only, or self-approving roster evidence must fail closed for production activation and paid traffic.
