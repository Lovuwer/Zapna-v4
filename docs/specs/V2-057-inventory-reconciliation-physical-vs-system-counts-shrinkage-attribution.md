spec_id: V2-057
title: Bounded Barcode Spot Counts And Stock Adjustment Review
status: Active Phase 1 contract pending implementation
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-057: Bounded Barcode Spot Counts And Stock Adjustment Review

## Purpose And Authority

V2-057 provides a small supermarket stock-control workflow: an authorized
operator creates a spot-count session, a picker scans/counts listings, the
server computes variance, and an authorized operator approves or rejects a
canonical stock adjustment.

V2-024/V2-068 remain stock/read/commitment authorities. V2-057 owns count and
review evidence only; an approved decision invokes the existing canonical stock
adjustment command. Scanner, camera, scale, AI, POS, ERP, and donor code never
write stock directly.

The canonical mutation is V2-068
`ApplyPhysicalCountDecision(PhysicalCountDecision)`. V2-057 owns the decision
policy and HTTP adapter; V2-068 alone locks and updates the stock account and
V2-024 projection in one transaction.

## Workflow

```text
operator creates bounded session
-> picker scans listing and enters physical whole-pack count
-> server validates listing/UOM and snapshots current stock version
-> session submitted
-> server computes variance
-> operator approves or rejects
-> canonical stock command applies one append-only adjustment or fails
```

Sessions belong to one tenant/supermarket/sole outlet. They contain an explicit
listing allowlist and expiry; a picker cannot turn a fulfillment task into an
unbounded inventory count.

## Contract

- Count rows record listing/barcode, whole-pack count, UOM, actor, time, source,
  optional safe evidence reference, and captured stock version.
- Count screens import V2-016
  `apps/picker-app/src/features/scanning/handleBarcodeScan.ts` with
  `mode=stock_count`. Its exact normalization, 1500 ms duplicate key/window,
  feedback, and submit decision are authoritative for client behavior. An
  accepted scan selects the allowlisted listing but never supplies a count;
  counts still require explicit confirmation and server validation.
- Variance states are `open`, `submitted`, `approved`, `rejected`,
  `applied`, or `superseded`.
- Approval revalidates current stock, active commitments, listing/UOM, expected
  version, and actor capability.
- Unsafe reduction below committed demand fails. Approval is the V2-026
  registered `stock_count_approve` protected action with target-bound fresh
  staff proof.
- Apply is idempotent and append-only. Correction uses a compensating fact,
  never delete/edit.
- Picker unavailable-line handling remains V2-003/V2-016/V2-038 and does not
  automatically create or approve a count adjustment.

Shrinkage reasons are allowlisted: `damage`, `expiry`, `count_error`,
`supplier_short`, `return_not_restocked`, and `unknown`. No arbitrary financial
amount, POS/ERP writeback, warehouse transfer, multi-outlet reconciliation,
scheduled full-count engine, or customer exact-stock display is introduced.

## API And Deep-Command Contract

| Method | Route | Purpose |
| --- | --- | --- |
| `POST` | `/v1/operator/stock-counts` | Create one expiring allowlisted session under existing `inventory.count_session.create`. |
| `PUT` | `/v1/picker/stock-counts/{session_id}/listings/{listing_id}` | Record/replace the assigned picker's confirmed whole-pack count under existing `inventory.count.capture`. |
| `POST` | `/v1/operator/stock-counts/{session_id}/submit` | Freeze rows and compute deterministic variance under existing `inventory.count_session.freeze`. |
| `POST` | `/v1/operator/stock-counts/{session_id}/approve` | Approve and invoke the one V2-068 physical-count command. |
| `POST` | `/v1/operator/stock-counts/{session_id}/reject` | Reject without stock mutation under existing `inventory.variance.review`. |

Approval passes a data-only `PhysicalCountDecision` containing decision/session
ID, tenant/store/outlet/listing IDs, positive-or-zero whole-pack
`counted_on_hand`, `observed_at`, expected stock-account version, controlled
reason, actor, request ID, and idempotency fingerprint. It does not pass a
repository, transaction, or mutable stock object.

V2-068 returns the accepted decision ID, prior/new account and projection
versions, counted on-hand, active commitment count, and current
available-to-sell. Stable problems include `stock_count.session_expired`,
`stock_count.listing_not_allowlisted`, `stock_count.version_stale`,
`stock_count.below_active_commitments`, `stock_count.already_decided`, and
`stock_count.idempotency_conflict`.

## Security, Failure, And Observability

All sessions/rows are forced-RLS and object-predicate scoped. Mutations require
idempotency, expected version, paired-device/actor capability, controlled
reason, and audit. Barcode/evidence payloads, raw stock quantities, customer
data, addresses, and secrets are absent from logs/metrics.

Create, count-entry, submit, and reject use the named routine capabilities
above and do not require fresh step-up: none can adjust stock. The picker
capability is additionally bound to the assigned active session and its
allowlist. Only `approve`, which invokes the canonical stock adjustment, uses
the registered `stock_count_approve` action with fresh staff proof. Cross-role,
cross-scope, stale, unpaired, expired-session, and service-actor mutations fail
closed.

A stale stock version, network ambiguity, scanner failure, active-order
conflict, or transaction failure applies no adjustment. Offline count-entry
replay is bounded to the downloaded active session, ordered/idempotent, and
halts on version conflict.

## Exact Acceptance

1. Authorized operator creates one bounded session; cross-tenant/outlet and
   unlisted SKU scans fail.
2. Official Expo Camera fixture, hardware-wedge, wrong/duplicate barcode, manual
   fallback, quantity confirmation, and offline replay use the same handler.
3. Variance is deterministic from the captured version and physical count.
4. Rejection changes no stock. Approval commits exactly one append-only
   canonical adjustment and audit fact.
5. Concurrent order commitment versus negative adjustment preserves committed
   demand and has one legal winner.
6. Duplicate apply/ambiguous response, stale version, protected approval,
   compensating correction, RLS, and redaction tests pass.
7. Picker/operator device/web journeys, generated clients, receipts, and Spec
   Completion Contract are published.

Implementation remains pending. Selective InvenTree/OCA behavior/tests may
accelerate scanning/count UX under the porting guide; no upstream runtime or
inventory model becomes a dependency.
