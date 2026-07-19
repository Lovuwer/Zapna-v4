spec_id: V2-040
title: Phase 1 Supermarket Invoice
status: Phase 1 reset contract
production_readiness: Not self-approved; requires supermarket tax review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-040: Phase 1 Supermarket Invoice

## Commercial Boundary

The supermarket is the seller and invoice issuer. Zapna renders/stores the
supermarket's invoice after delivery or collection; Zapna is not shown as the
seller or payment recipient.

## Phase 1 Invoice

- Issued only after `delivered` or `collected`.
- Supermarket-configured legal name, address, optional GSTIN, and invoice
  sequence.
- Customer/order reference, completion date, frozen item name/fixed pack/
  quantity/selling-price snapshots, delivery fee, shortage/refund adjustments,
  and final total.
- Tax-inclusive amounts exactly as configured/sourced; no invented tax split.
- Integer paise and immutable source versions.
- Customer-safe view/download from order detail.

## Deferred

Customer GSTIN, B2B invoice workflow, IRP/e-invoice/e-waybill, credit-note
platform, accounting exports, marketplace tax, Tally/POS writeback, advanced
returns documents, or Zapna seller branding.

## Verification Evidence Required

- Unique outlet invoice sequence and concurrent completion tests.
- Integer-paise line/fee/adjustment total tests.
- Supermarket identity/GSTIN configuration and no-Zapna-seller tests.
- Delivery/collection-only issuance and customer ownership tests.
- PII-safe artifact/log tests.

## Definition Of Done

- Completed orders expose a simple supermarket-issued invoice.
- No unsupported tax/accounting platform is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-040 supermarket invoice.
- Uses immutable V2-003/V2-038/V2-039 completion facts.
- Forbidden/deferred: marketplace tax, customer GSTIN, credit-note platform,
  IRP, exports, POS/Tally writeback, and V2-048.
- New foundation introduced: No.
