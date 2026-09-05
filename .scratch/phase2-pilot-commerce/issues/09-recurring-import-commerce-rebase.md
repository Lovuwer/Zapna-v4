# 09: Recurring import commerce rebase

**What to build:** Applying another complete stock snapshot keeps active commitments, unreconciled Fulfilled stock movements and discrepancies overlaid so imported stock cannot resurrect quantity already committed, already fulfilled or physically disproven; verified reconciliation can retire fulfilled movements explicitly.

**Blocked by:** 01: Real COD Order tracer; 05: Picker self-claim and pack

**Status:** ready-for-agent

**Binding Golden Runs:** 32–33, 41, 55, 57, 71–72, 76

- [ ] Worked 20 source / 5 committed / 15 Sellable example stays 15 after another source snapshot of 20.
- [ ] Legal commitment release/restock changes the overlay explicitly.
- [ ] Delivered quantity converts to an unreconciled Fulfilled stock movement and remains excluded from Sellable stock across stale source snapshots.
- [ ] Explicit verified reconciliation retires a Fulfilled stock movement exactly once without double-subtracting or resurrecting quantity.
- [ ] Catalog customer availability reads Sellable stock, not raw source stock.
