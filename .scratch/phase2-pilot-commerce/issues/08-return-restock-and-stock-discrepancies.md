# 08: Return, restock and Stock discrepancies

**What to build:** Cancellation and delivery-failure stock outcomes reflect physical custody: picked/rider-held goods stay unavailable until return/restock is explicitly confirmed.

**Blocked by:** 05: Picker self-claim and pack; 07: Rider multi-stop run workflow

**Status:** ready-for-agent

**Binding Golden Runs:** 18–21, 28–30, 33, 41–42, 55–57, 62–63

- [ ] Post-pick cancellation never automatically restores picked goods.
- [ ] Failed-delivery goods remain unavailable until returned to store.
- [ ] Verified restock restores only physically returned sellable quantity.
- [ ] Operator sees unresolved Stock discrepancy/Delivery issue state.
