---
status: accepted
date: 2026-09-02
---

# Make Delivery Runs the rider work unit for scheduled supermarket delivery

Zapna's pilot uses scheduled Delivery windows, so one Rider normally carries multiple customer Orders on one trip. Treating every Order as an independent rider task creates the wrong employee UX and prevents the Operator from seeing whether a whole window is ready to leave.

Zapna will propose Delivery Runs from packed Orders in the same Delivery window, using a simple Owner-configured maximum stop count. The Operator may inspect or rearrange proposed runs and explicitly releases a run. Riders self-claim released Delivery Runs, then work their Delivery stops in sequence. A failed stop does not fail the rest of the run; it enters the Operator Delivery issue queue while the Rider continues.

Phase 2 does not depend on sophisticated vehicle-routing optimization. Zapna may suggest a deterministic stop order and hand each stop to normal navigation. Real pilot data can justify route optimization later.

## Consequences

- Rider interfaces list and claim Delivery Runs, not loose Orders.
- Dispatch is an Operator surface distinct from the ordinary Order queue.
- Delivery Run state and each Delivery stop outcome are server-owned.
- COD collection is recorded per Delivery stop before a COD stop may become Delivered.
- A late or unready Order may move to a later run without blocking ready Orders in the same Delivery window.
