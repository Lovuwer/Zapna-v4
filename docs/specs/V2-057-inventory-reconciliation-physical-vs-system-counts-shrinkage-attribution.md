# V2-057: Later Manual Spot Counts And Stock Adjustments

## Status

| Field | Value |
|---|---|
| Spec id | V2-057 |
| Reset status | Rewritten for the single-supermarket Phase 1 reset |
| Phase 1 disposition | Deferred; not a Phase 1 blocker |
| Later disposition | Manual spot counts, stock adjustment review, and shrinkage attribution |
| Production readiness | Not self-approved; requires independent review if reopened |

## Purpose

V2-057 preserves a later store-operations lane for comparing physical stock with
Zapna system stock, recording spot counts, approving stock adjustments, and
attributing shrinkage. It is useful after the pilot proves the upload-to-order-
to-delivery loop.

For Phase 1, this spec must not block launch. The only Phase 1 inventory
exception required by the reset is simple unavailable-item handling in the
picker/operator fulfillment flow.

## Phase 1 Disposition

V2-057 is not in the Phase 1 critical path.

Phase 1 handles inventory exceptions this way:

- Published Zapna stock controls customer ordering.
- If the picker cannot find an item, the picker marks the line unavailable.
- V2-003/V2-038 automatically adjust COD/pay-at-pickup or create the exact
  Razorpay refund for the unavailable line; if every line is unavailable they
  cancel and refund/close the whole order.
- The operator reviews why the listing became unavailable; routine customer
  contact or manual shortage disposition is not required.
- Any stock correction outside that order is handled manually by the operator
  until a later stock adjustment tool exists.

There is no Phase 1 requirement for spot-count sessions, shrinkage dashboards,
stock adjustment ledgers, full/cyclic counts, scanner/scale integration, or
automatic stock adjustment.

## Future Scope

Later phases may implement:

- Manual spot-count session for one outlet and one or more listings.
- Physical count capture with source, actor, timestamp, UOM, and safe evidence
  reference.
- Variance review against Zapna canonical stock.
- Reason-coded adjustment proposal such as damage, expiry, counting error,
  supplier short, customer return not restocked, or unknown.
- Owner or explicitly authorized operator approval for non-zero or high-impact
  adjustments.
- Append-only stock adjustment ledger and movement ledger handoff.
- Reservation/conflict checks before reducing stock below active order needs.
- Read-only shrinkage rollups from approved adjustment rows.

These tools may improve operations, but they remain separate from the minimal
Phase 1 picker unavailable-item flow.

## Out Of Scope

- Phase 1 launch gating.
- Automatic stock adjustment from picker, POS, ERP/POS export, scanner, scale,
  camera, or model output.
- ERP/POS writeback, stock journal push, voucher push, ledger mutation, or tax
  document push.
- Scheduled full counts, cyclic counts, multi-outlet transfer reconciliation, or
  warehouse operations.
- Customer-facing exact stock quantity display.
- Replacing order, reservation, payment, picker, rider, or catalog publish
  state machines.
- Making V2-036 reconciliation or V2-034 local-agent evidence authoritative for
  stock mutation.

## Dependencies And Foundation

If reopened later, V2-057 depends on:

- V2-001, V2-004, V2-026, and V2-050 foundations.
- Stock-adjustment-owned pause/status controls if this deferred spec is
  reopened.
- The catalog/stock model that owns Zapna canonical listing and stock records.
- The order/fulfillment lane for active order and unavailable-item state.
- The operator surface for count review, approval, and recovery views.
- Audit, redaction, and retention decisions before evidence export or support
  drilldown.

V2-036 report-only reconciliation may provide evidence later, but it must not
mutate stock. V2-034 and V2-065 are not dependencies for spot counts or stock
adjustment tools.

## Thought Experiments

### Picker cannot find one paid item

The picker marks the item unavailable. V2-003/V2-038 perform the approved
automatic line adjustment/refund, and V2-057 is not required.

### Staff finds extra stock on shelf

In Phase 1, the operator can handle this through the next approved stock upload
or manual catalog/stock recovery path if one exists. Later V2-057 can add a spot
count and adjustment proposal.

### Physical count says stock should decrease below active order needs

Later V2-057 must block unsafe adjustment until active order needs are resolved
by the owning order/fulfillment workflow. It cannot silently reduce stock needed
by in-flight orders.

### Count evidence comes from scanner or scale

Scanner and scale readings are evidence only. Server validation and human
approval decide whether an adjustment is applied.

### POS/source report says stock differs

The report can create evidence or a review suggestion in a later phase. It does
not directly mutate Zapna stock and cannot override Phase 1 checkout.

### Adjustment was wrong

Later implementations must use append-only reversal or forward-fix rows. They
must not delete or edit applied adjustment evidence.

### Feature flag disables stock adjustments

New count and adjustment actions stop. Existing orders, picker unavailable
states, operator recovery, historical count records, and audit visibility remain
available.

## Verification Evidence

If this spec is reopened, collect:

- Count evidence with store, outlet, listing, UOM, actor, timestamp, and safe
  evidence reference.
- Variance evidence comparing physical count with Zapna canonical stock.
- Approval evidence for non-zero and high-impact adjustments.
- Ledger evidence proving stock changes are append-only, idempotent, audited,
  and tied to movement records.
- Reservation-conflict evidence proving unsafe negative adjustments are blocked.
- Redaction evidence proving raw files, customer data, secrets, private notes,
  and unsupported hardware payloads are not leaked.
- Deferral evidence proving Phase 1 unavailable-item handling works without
  spot-count tooling.

## Definition Of Done

V2-057 is done for the reset when it is clearly later scope, preserves manual
spot count and stock adjustment ideas for a future store-operations phase,
keeps simple picker unavailable-item handling in the active fulfillment specs,
and cannot block Phase 1 launch.
