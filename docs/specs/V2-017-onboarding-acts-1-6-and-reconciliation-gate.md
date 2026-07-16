# V2-017: One-Store Setup And Ordering Readiness Checklist

## Status

| Field | Value |
|---|---|
| Spec id | V2-017 |
| Reset status | Rewritten for the single-supermarket Phase 1 reset |
| Phase 1 disposition | Active one-store setup checklist |
| Delivery status | `PLANNED`; use `docs/specs/00-phase1-workflow-map.md#worktree-execution-contract` |
| Production readiness | Not self-approved; requires independent review before merge/use |
| Relationship to V2-037 | Conceptually merged with V2-037 around the same one-store onboarding checklist |

## Purpose

V2-017 defines the concise setup path for the first named supermarket and one
outlet. It helps an owner/operator move from store profile to stock upload,
mapping review, catalog publish, ordering readiness, picker readiness, rider
readiness, and operator recovery visibility.

This is not a broad merchant onboarding platform. Phase 1 makes one real
supermarket usable online with Zapna-owned catalog, stock, order, payment,
picker, rider, and operator state.

## Phase 1 Disposition

Phase 1 includes this setup checklist:

1. Store profile: store name, outlet address, service area, contact references,
   operating hours, payment mode, and staff roster.
2. Upload readiness: CSV/XLSX stock sheet upload exists, scan status is clean,
   parser version and checksum are recorded, and staged row counts are visible.
3. Mapping readiness: deterministic and Gemini-assisted suggestions are
   available for operator review; Gemini cannot publish directly.
4. Publish readiness: only approved rows are applied to Zapna canonical
   product, category, listing, price, and stock records.
5. Ordering readiness: the customer storefront reads only published Zapna data,
   cart/order creation uses backend validation, and payment mode is manual or
   Razorpay as selected by the pilot.
6. Picker readiness: picker users can see assigned orders, mark items picked or
   unavailable, add an approved manual substitution note, and mark packed.
7. Rider readiness: rider users can accept delivery tasks, see pickup and
   customer details, use map handoff, and mark picked up, delivered, or failed.
8. Operator readiness: the operator board shows upload status, publish status,
   incoming orders, picker assignment, rider assignment, unavailable items,
   payment state, and delivery state.

The checklist may block launch when these Phase 1 items are incomplete. It must
not block launch on POS writeback, local agent setup, generic BYO ERP setup,
report-only reconciliation, physical count tools, advanced analytics, automated
refunds, route optimization, or other deferred platform work.

## Future Scope

Later phases may add richer onboarding, store health checks, training evidence,
support rosters, go/no-go packs, and Phase 2 old POS snapshots or writeback.
Those additions must not change the Phase 1 rule that Zapna published data is
the online source for checkout.

## Out Of Scope

- Generic BYO ERP onboarding platform.
- POS writeback, voucher push, stock journal push, or Tally writeback.
- Local agent registration, installer, worker, route, mock target, or scaffold.
- Live POS lookup during browse, cart, checkout, payment, fulfillment, or rider
  assignment.
- ERPNext, Frappe, POSNext, Odoo, ONDC, connector marketplace, or vendor app
  store onboarding.
- Automated refunds, settlements, wallet, loyalty, route optimization, 3PL,
  returns/RTO automation, GST invoice automation, and full production-readiness
  governance.
- AI direct publish or AI-owned catalog, price, stock, order, or launch state.

## Dependencies And Foundation

V2-017 consumes these foundations:

- V2-001 for repo layout and canonical app paths.
- V2-004 for Go API, Postgres, tenant/outlet context, API envelope, RLS, audit,
  idempotency, and worker discipline.
- V2-026 for owner, operator, picker, rider, customer, and support capability
  checks.
- V2-050 for `/v1` contracts, OpenAPI, and generated app clients.
- Domain-owned pause/guard controls in the ordering, publish, payment, picker,
  rider, and operator specs.
- Stock import-to-publish specs for upload, staging, mapping, approval, and
  canonical publish.
- Commerce, payment, picker, rider, and operator specs for backend-owned order
  and fulfillment state.

## Thought Experiments

### Messy stock sheet

If the supermarket uploads a sheet with `Rate`, `Bal`, `ItemDesc`, duplicate
names, missing barcodes, and mixed languages, setup is not complete until the
rows are staged, mapped, reviewed, and approved. Unclear or rejected rows stay
out of the storefront.

### Gemini maps an item wrong

If Gemini maps `Dove 100g` to the wrong unit, category, or duplicate SKU, the
suggestion remains editable and non-authoritative. Operator approval and backend
publish are the only path to customer-visible data.

### Operator rejects half the rows

Setup may continue with only accepted rows. The storefront must not show rejected
or unresolved rows, and the publish evidence must show accepted and rejected
counts.

### Customer orders during import review

Checkout uses the currently published Zapna catalog and stock. Pending import
rows do not affect customer ordering until approved and published.

### Published stock is lower than requested

If published stock says four units and the customer requests five, the backend
caps or rejects the line from Zapna stock. The POS is not queried.

### Payment callback is delayed

Razorpay or manual payment state is backend-owned. Fulfillment is released only
when the backend reaches paid or payment-skipped state.

### Apps disagree about order state

The customer, picker, and rider apps refetch backend state through generated
clients. Apps request transitions; they do not invent order state locally.

### Picker cannot find an item

The picker marks the item unavailable. The operator handles customer contact,
manual substitution note, cancellation, or other pilot recovery. Automated
refund and substitution engines are deferred.

### Rider is unavailable

The operator reassigns manually or records a failed delivery reason. Route
optimization and dispatch automation are not required for setup completion.

### Phase 2 POS writeback fails

The Phase 1 order remains a Zapna order. POS writeback failure cannot block,
uncommit, or mutate the Zapna checkout, payment, picker, or rider record.

### Ordering is paused during an incident

A domain-owned pause/guard may stop new ordering or publish actions, but the
operator board, existing orders, audit, and recovery views must remain visible
to authorized staff.

## Verification Evidence

Before this spec is treated as ready for implementation planning, collect:

- Store profile evidence: one store, one outlet, service area, payment mode, and
  staff-role records.
- Upload evidence: file name, checksum, parser version, scan-clean status, row
  counts, and parse error counts.
- Mapping evidence: deterministic mappings, Gemini suggestions where enabled,
  operator edits, accepted rows, rejected rows, and approved mapping profile.
- Publish evidence: canonical product/category/listing/price/stock records
  created only from approved rows.
- Ordering evidence: storefront browse, cart, order creation, payment/manual
  state, and immutable order item/price/stock snapshots.
- Fulfillment evidence: picker assignment, picked/unavailable states, packed
  transition, rider assignment, pickup, delivered or failed transition.
- Operator evidence: upload review, publish action, order board state, picker
  and rider assignment, unavailable-item handling, and safe-disable behavior.
- Deferral evidence: POS writeback, local agent, report-only reconciliation,
  physical spot counts, and broad BYO ERP behavior are not launch blockers.

## Definition Of Done

V2-017 is done for the reset when it describes the one-store setup checklist,
keeps customer/picker/rider/operator readiness in Phase 1, blocks launch only on
thin-slice essentials, includes the thought experiments above, and keeps POS
writeback, reconciliation reports, local agents, generic BYO ERP, and Tally
writeback outside the Phase 1 critical path.
