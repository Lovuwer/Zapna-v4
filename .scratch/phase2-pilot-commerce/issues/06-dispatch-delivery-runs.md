# 06: Dispatch and Delivery Runs

**What to build:** Packed Orders are proposed into multi-stop Delivery Runs per Delivery window; the Operator can review/rearrange unreleased runs and release ready work without waiting for every Order in the window.

**Blocked by:** 02: Store configuration and admission control; 05: Picker self-claim and pack

**Status:** ready-for-agent

**Binding Golden Runs:** 22–25, 31, 37–39, 50, 52–53, 62–63

- [ ] Proposed runs honor configured maximum stop count.
- [ ] Operator has a Dispatch surface separate from the Order board.
- [ ] Operator can move packed Orders between unreleased runs.
- [ ] Operator can release a ready run while another same-window Order is still late.
