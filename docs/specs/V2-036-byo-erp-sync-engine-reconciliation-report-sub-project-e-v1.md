# V2-036: Later Report-Only Source Snapshot Reconciliation

## Status

| Field | Value |
|---|---|
| Spec id | V2-036 |
| Reset status | Rewritten for the single-supermarket Phase 1 reset |
| Phase 1 disposition | Deferred; not a Phase 1 blocker |
| Delivery status | `DEFERRED`; do not dispatch under `docs/specs/00-phase1-workflow-map.md#worktree-execution-contract` |
| Later disposition | Phase 2/later report-only reconciliation |
| Production readiness | Not self-approved; requires independent review if reopened |

## Purpose

V2-036 preserves the future idea of comparing old POS/source snapshots with
Zapna canonical catalog, price, and stock state. Its role is reporting and
review, not automatic mutation.

For the Phase 1 pilot, the supermarket can launch without V2-036. Stock upload,
mapping review, approved publish, customer ordering, picker packing, rider
delivery, and operator order handling do not depend on reconciliation reports.

## Phase 1 Disposition

V2-036 is not in the Phase 1 critical path.

Phase 1 checkout uses Zapna published catalog and stock only. A pending,
missing, stale, failed, or contradictory reconciliation report cannot block the
customer storefront, cart, manual/Razorpay payment, picker task, rider task, or
operator order board.

If staff notice a difference between the store's source sheet/POS and Zapna,
they handle it through the active upload/review/publish flow or a simple manual
operator recovery path in the owning fulfillment/catalog specs. V2-036 does not
own that Phase 1 recovery.

## Future Scope

Phase 2/later may implement report-only reconciliation:

- Register a source snapshot from a manual upload, approved old POS adapter, or
  other explicitly accepted source.
- Preserve source snapshot metadata: store id, outlet id, source id, snapshot
  id, source-generated time, parser version, mapping profile, checksum, and row
  counts.
- Materialize safe comparison candidates from the source snapshot.
- Compare source product, listing, price, stock, and activity hints with Zapna
  canonical state.
- Produce a reconciliation report with drift rows, severity, safe reason codes,
  and recommended human actions.
- Let the operator request a new upload, send a row back to mapping review, or
  start an approved import/publish workflow.

Future V2-036 reports may open review tasks. They must not directly update
active product, listing, price, stock, order, payment, picker, rider, refund,
invoice, voucher, tax, or fulfillment records.

## Out Of Scope

- Phase 1 launch gating.
- Automatic mutation or auto-apply into Zapna canonical state.
- ERP/POS writeback, voucher push, stock journal push, ledger mutation, or tax
  document push.
- Live POS lookup during browse, cart, checkout, payment, fulfillment, delivery,
  or support mutations.
- Direct public ERP/POS endpoint, local-agent dependency, connector marketplace,
  generic BYO ERP sync platform, ERPNext/Frappe/POSNext runtime, or Odoo-style
  direct API onboarding.
- Gemini/model calls inside reconciliation. Mapping suggestions remain owned by
  the mapping/import lane, not by report generation.
- Treating POS/source stock as orderability authority.

## Dependencies And Foundation

If reopened later, V2-036 depends on:

- V2-001, V2-004, V2-026, and V2-050 foundations for release, tenancy, auth,
  idempotency, stable APIs, and generated clients.
- Report-owned pause/status controls if this deferred spec is reopened.
- The stock import/publish lane for canonical Zapna product/listing/price/stock
  state.
- V2-029-style upload evidence or a future accepted POS adapter source snapshot.
- V2-035-style approved mapping profile references when source columns need
  interpretation.
- V2-052-style safe retention/redaction decisions if reports are exported or
  support-visible.

V2-034 local-agent transport and V2-065 writeback are not prerequisites for this
report-only spec unless a later accepted Phase 2 plan explicitly wires them in.

## Thought Experiments

### Source snapshot differs from Zapna stock

The report shows drift and recommends review. It does not change storefront
availability or mutate stock. Operators use the import/publish or later stock
adjustment flow to make an approved change.

### Source snapshot is stale

The report marks the source stale and asks for a newer snapshot. Stale source
data cannot overrule Zapna checkout stock.

### Report says a product is missing in Zapna

The report can create a review item or import candidate. It cannot publish the
product without the normal mapping, review, and publish workflow.

### Zapna order succeeds but POS writeback fails

That is outside V2-036. The Zapna order remains canonical. Later writeback
failure may be mentioned in a separate manual reconciliation queue, but this
report spec does not mutate orders to satisfy the POS.

### Customer orders while reconciliation runs

Checkout uses the last published Zapna state. Reconciliation rows are evidence
for operators, not live checkout decisions.

### Operator pauses reconciliation

New report generation stops, but historical reports, import evidence, active
orders, picker tasks, rider tasks, and audit visibility remain available.

### Source has raw customer or voucher data

The report importer rejects or redacts fields that are not needed for product,
price, or stock comparison. Raw customer, payment, voucher, local path, or secret
data must not enter reports, logs, metrics, support exports, or events.

## Verification Evidence

If this spec is reopened, collect:

- Source snapshot evidence with checksum, parser version, source-generated time,
  row counts, and mapping profile reference.
- Report evidence comparing source rows with Zapna canonical records.
- Drift classification evidence with stable reason codes and no automatic
  mutation.
- Redaction evidence proving raw source payloads, customer data, secrets,
  voucher bodies, and payment data are absent from reports/logs/events/exports.
- Forbidden-path evidence proving no ERP writeback, live checkout authority,
  direct public ERP access, local-agent requirement, or automatic canonical apply.
- Deferral evidence showing the Phase 1 upload-to-delivery flow works without
  this spec.

## Definition Of Done

V2-036 is done for the reset when it is clearly deferred from Phase 1, preserves
the later report-only comparison of source snapshots with Zapna canonical state,
forbids automatic mutation and writeback, and cannot block the one-supermarket
Phase 1 launch.
