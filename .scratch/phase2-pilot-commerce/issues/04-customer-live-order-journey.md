# 04: Customer live Order journey

**What to build:** The existing customer cart/checkout/order-status experience uses the real Commerce State and supports pre-pick self-cancellation with simple customer-visible status.

**Blocked by:** 01: Real COD Order tracer; 02: Store configuration and admission control

**Status:** ready-for-agent

**Binding Golden Runs:** 06–16, 28, 31, 42–46, 48–49, 51, 54, 58, 60, 64

- [ ] Demo/fallback Order state is replaced by persisted projection for the pilot path.
- [ ] Customer sees Confirmed, Picking, Packed, Out for delivery, Delivered plus exceptions.
- [ ] Customer can cancel only before picking starts.
- [ ] Pre-pick cancellation releases commitments/capacity exactly once.
