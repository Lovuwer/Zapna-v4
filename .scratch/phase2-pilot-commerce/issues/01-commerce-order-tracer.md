# 01: Real COD Order tracer

**What to build:** A customer can keep an exact-variant server cart, preview COD checkout, admit exactly one persisted Order, and the Operator can read that same Order while Sellable stock reflects an active commitment.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

**Binding Golden Runs:** 06–11, 39, 44, 48–49, 54, 60, 72, 75

- [ ] Cart replacement is versioned/idempotent and never reserves stock.
- [ ] Checkout preview freezes current cart, listing price/stock and pilot window/config facts.
- [ ] COD admission is atomic for Order, lines, commitment and idempotency receipt.
- [ ] Operator reads the same Order through the public HTTP seam.
- [ ] Duplicate admission replay returns the same Order without another commitment.
- [ ] Competing admission cannot oversell the listing.
