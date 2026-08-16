spec_id: V2-040
title: Phase 1 Delivered-Order Receipt
status: Active minimal contract
production_readiness: Not self-approved; requires delivered-order evidence
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-040: Phase 1 Delivered-Order Receipt

After an order is delivered, Zapna presents a durable customer receipt using
the frozen V2-003 order lines, integer-paise totals/fees, COD collected fact,
seller/store identity, delivery timestamp, and any preconfigured tax identity
the pilot supermarket is legally required to show. Zapna does not recalculate
historical money from the current catalog.

The pilot may configure required seller/tax facts privately before activation;
a general invoice-configuration product is not required. Customer-safe view
and download are sufficient.

GST calculation engines, jurisdiction rules, B2B invoicing, e-invoicing,
credit/debit notes, returns accounting, Tally export, sequential multi-store
numbering, and automated filing are deferred. If legal advice requires a
specific invoice field for the pilot, add that bounded field rather than a tax
platform.
