# 10: Phase 2 coherent pilot acceptance

**What to build:** The entire real supermarket loop is executable and restart-safe through actual Zapna surfaces using a sanitized real supermarket stock export.

**Blocked by:** 03: Pilot Control and workforce; 04: Customer live Order journey; 06: Dispatch and Delivery Runs; 07: Rider multi-stop run workflow; 08: Return, restock and Stock discrepancies; 09: Recurring import commerce rebase

**Status:** ready-for-agent

**Binding Golden Runs:** 01–76, with 36 as the mandatory coherent real-pilot tracer bullet

- [ ] Provision -> configure -> import/publish -> customer COD -> Picker -> Dispatch -> Rider -> COD -> Delivered works without manual DB mutation.
- [ ] Customer, Operator, Picker, Rider and Pilot Control agree on persisted state.
- [ ] Postgres restart preserves terminal Order/run/COD/stock state.
- [ ] Oversell/replay/capacity/cancellation/unavailable/failure/rebase negative acceptance passes.
- [ ] Automated acceptance evidence accounts for every binding `P2-GR01`–`P2-GR76` identifier.
- [ ] Full `pnpm check`, relevant browser tests and accessibility tests are green.
