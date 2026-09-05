# 05: Picker self-claim and pack

**What to build:** A real supermarket Picker can use a dedicated v5 role surface to self-claim an eligible Order, resolve every line as Picked or Unavailable, and pack it for Dispatch.

**Blocked by:** 01: Real COD Order tracer; 03: Pilot Control and workforce

**Status:** ready-for-agent

**Binding Golden Runs:** 16–21, 38–39, 41, 51, 59, 61

- [ ] Picker task claim is atomic.
- [ ] Every line must become Picked or Unavailable before pack.
- [ ] Unavailable reduces Order money/COD and creates Stock discrepancy without restoring fake stock.
- [ ] All-unavailable cancels the Order without resurrecting missing stock.
