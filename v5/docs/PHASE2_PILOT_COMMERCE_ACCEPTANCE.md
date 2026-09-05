# Phase 2 Pilot Commerce & Fulfilment Acceptance

Phase 2 passes only when the same persisted supermarket state completes the whole journey below through public product seams. Fixtures may seed identities and unavoidable external-provider facts, but they may not bypass stock publication, Order admission, fulfilment or Dispatch state.

`PHASE2_GOLDEN_RUN_CORPUS.md` is the binding scenario corpus for these gates. A gate passes only when all Golden Runs mapped to it in that corpus pass. Golden Run 36 is the mandatory coherent real-pilot tracer bullet; focused runs provide the negative/race/replay proofs that a single happy path cannot.

Automated evidence must retain each `P2-GRxx` identifier in its test title or fixture metadata so coverage of the binding corpus can be audited directly. The current binding set is `P2-GR01`–`P2-GR76`.

## Gate A — Pilot supermarket can be operated without database edits

- Pilot Control provisions one supermarket/outlet and Owner invitation.
- Owner can configure the supermarket remotely: search/select the outlet using Google Maps/Places, confirm or move the Outlet pin, separately confirm/edit the structured address, preview the Delivery radius and test an address without entering coordinates.
- Owner configures required store details, hours, server-authoritative Delivery radius, commercial terms, Delivery windows/capacity, Ordering mode and max Delivery Run stops.
- Owner can invite at least one Operator, Picker and Rider.
- Pilot Control reports readiness from real configuration/catalog/workforce/test-order state and does not directly mutate normal store stock/order/delivery facts.

## Gate B — Phase 1 catalog remains the selling surface

- A sanitized real supermarket export is uploaded, reviewed and published through the Phase 1 workflow.
- Customer home/category/search/PDP/cart use the real published Store Listings and exact variants.
- Customer Sellable stock reflects active Order-bound stock commitments, unreconciled Fulfilled stock movements and verified discrepancy/correction state rather than raw imported quantity once commerce exists.

## Gate C — Real cart and COD Order admission

- Cart is server-authored/versioned and does not reserve stock.
- Checkout preview rejects stale cart/catalog/window/serviceability/commercial facts and closed admission modes.
- Customer serviceability is decided by the server from the confirmed Customer pin against the current Outlet pin/radius; the map circle is explanatory UI rather than an independent client authority.
- Valid COD admission atomically creates exactly one Order, immutable line/money/address/window snapshots, one set of stock commitments and one Delivery-window capacity consumption.
- Duplicate admission replay returns the same Order without another commitment/capacity use.
- Concurrent Orders cannot oversell the same Store Listing.
- Operator sees the same persisted Order immediately after admission/acceptance policy.
- Later Outlet-pin/address/radius changes affect future checkout only and do not rewrite the serviceability/address promise frozen into already admitted Orders.

## Gate D — Ordering controls and cancellation

- Open admits normally.
- Busy prevents admission into the protected nearest/current window while a later eligible window may remain available.
- Pause rejects all new Order admission while browsing remains usable.
- Customer may cancel before picking; commitments and window capacity are released exactly once.
- Customer self-cancel is unavailable after picking starts.

## Gate E — Picker workflow matches physical stock

- Two Pickers cannot claim the same task.
- Claimed Picker resolves every line as Picked or Unavailable before pack.
- Unavailable line reduces Order subtotal/total/COD due and creates a Stock discrepancy; its quantity is not returned to Sellable stock.
- If all lines become Unavailable the Order cancels without resurrecting the missing stock.
- Pack succeeds only with every line resolved and makes the Order eligible for Dispatch.

## Gate F — Delivery Runs and Dispatch

- Packed Orders in one Delivery window produce proposed Delivery Runs capped by configured max stops.
- Operator can inspect/rearrange unreleased runs and release a ready run even if another Order in the same window is late.
- Two Riders cannot claim the same released run.
- Rider sees an ordered stop list with destination/navigation context, bags/order identity and COD due.

## Gate G — COD and delivery outcomes

- COD stop cannot become Delivered before exact COD due is recorded collected.
- Rider can mark Delivered without customer OTP.
- A structured failed stop (`customer_unavailable`, `address_unreachable`, `customer_refused`) enters Delivery issue while remaining run stops continue.
- Successful Delivered quantity becomes a Fulfilled stock movement rather than silently returning to Sellable stock while the source inventory is stale.
- Failed-delivery goods do not return to Sellable stock while still with the Rider.
- Return-to-store/restock explicitly restores only physically returned sellable goods.

## Gate H — Customer and operator projections stay simple and coherent

- Customer sees Confirmed -> Picking -> Packed -> Out for delivery -> Delivered, plus Cancelled or Delivery issue where applicable.
- Operator sees more detailed server-owned picking/Dispatch/COD/blocker state without clients inventing transitions.
- Existing customer order-status presentation is driven by the real projection rather than demo fixtures.

## Gate I — Recurring stock snapshot cannot resurrect commitments or fulfilled movements

Worked active-Order example: source stock is 20; active Zapna Orders commit 5; Sellable stock is 15. A later complete source snapshot again reporting 20 must leave Sellable stock at 15 while those commitments remain active.

Worked fulfilled example: the same five units are then successfully delivered while source stock still reports 20. Their commitment becomes an unreconciled Fulfilled stock movement of 5 and Sellable stock remains 15. Import alone does not retire that movement. Only explicit verified reconciliation proving the source inventory now accounts for those fulfilled units may retire it, without double-subtracting or resurrecting stock.

## Gate J — restart and coherent tracer bullet

Run one actual pilot-style journey:

1. provision/configure supermarket and staff;
2. import and publish the sanitized real supermarket stock export;
3. customer selects an exact variant and places COD Order;
4. Operator sees it;
5. Picker self-claims, resolves lines and packs;
6. Dispatch proposes and Operator releases a Delivery Run;
7. Rider self-claims the run, records COD and delivers the stop;
8. Customer/Operator/Picker/Rider/Pilot Control projections agree;
9. effective Sellable stock is correct;
10. restart the backend and re-read the same terminal state.

Phase 2 is not complete while any step requires manual database mutation or a fixture-only path unavailable to the actual pilot surfaces.
