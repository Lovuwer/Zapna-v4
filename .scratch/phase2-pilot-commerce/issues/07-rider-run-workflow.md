# 07: Rider multi-stop run workflow

**What to build:** A real Rider can self-claim one released Delivery Run, work stops in sequence, navigate, record exact COD, deliver or fail a stop, and continue the remaining run.

**Blocked by:** 03: Pilot Control and workforce; 06: Dispatch and Delivery Runs

**Status:** ready-for-agent

**Binding Golden Runs:** 25–31, 37–39, 50, 53, 55–57, 63, 73

- [ ] Delivery Run claim is atomic.
- [ ] Rider sees stop destination/order/COD/navigation context.
- [ ] COD stop cannot be Delivered before exact COD due is recorded.
- [ ] Delivery completion requires no customer OTP in Phase 2.
- [ ] Structured failed stop enters Delivery issues while later stops remain actionable.
