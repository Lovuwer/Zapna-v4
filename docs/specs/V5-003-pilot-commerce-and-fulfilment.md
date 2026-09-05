# V5-003 — Pilot Commerce & Fulfilment

## Problem Statement

Phase 1 proves that a real supermarket stock export can become a real Zapna customer catalog. Zapna is not yet a usable supermarket operating product because that catalog does not complete a real commerce loop: the supermarket cannot be provisioned through a Zapna surface, customers cannot create an authoritative v5 Order, staff do not have v5 Picker/Rider workflows, scheduled deliveries are not dispatched as multi-stop runs, and stock is not kept correct across order commitments, picking exceptions, delivery failures, restocks and recurring source snapshots.

Phase 2 must make one actual supermarket operational end to end without rebuilding v4's full production platform or coupling the first proof to live online payments.

## Solution

Build one vertically integrated pilot commerce loop around the existing v5 catalog and existing customer/operator product behavior. Zapna provisions the pilot supermarket through a focused Pilot Control surface; the Owner configures store operations and workforce; the customer browses the real catalog and places a COD Order; Zapna atomically commits Sellable stock; an eligible Picker self-claims and packs the Order; Dispatch groups packed Orders into Delivery Runs for a scheduled Delivery window; an eligible Rider self-claims a released run, delivers its stops, explicitly records COD, and completes or reports each stop; every surface renders server-owned state; recurring stock-sheet imports remain source snapshots and cannot resurrect active commitments, unresolved discrepancies, or fulfilled-but-unreconciled stock movements.

## User Stories

1. As a Zapna pilot administrator, I want to provision a supermarket and invite its Owner, so that I can onboard the first stores without editing the database.
2. As a Zapna pilot administrator, I want to see a supermarket readiness checklist, so that I know whether it is configured, staffed, catalog-published and able to run a test Order.
3. As a Zapna pilot administrator, I want to resend, revoke or suspend pilot access, so that I can operate the pilot safely without becoming the supermarket's commerce operator.
4. As an Owner, I want to configure legal/store details, opening hours and delivery boundary, so that Zapna knows when and where I sell.
5. As an Owner, I want to configure delivery fee/minimum/free-delivery settings and Delivery windows, so that checkout uses my commercial terms.
6. As an Owner, I want to set order capacity per Delivery window, so that Zapna does not admit more work than my store can handle.
7. As an Owner, I want to configure the maximum Delivery Run stop count, so that Zapna proposes batches appropriate for my riders.
8. As an Owner, I want to invite Operators, Pickers and Riders, so that real employees can use role-specific surfaces.
9. As an Owner or Operator, I want Open, Busy and Pause admission controls, so that I can protect overloaded operations without taking the catalog offline.
10. As an Owner, I want auto-accept as the normal mode with optional manual acceptance, so that ordinary valid grocery Orders do not wait on a human click.
11. As a customer, I want my cart to contain exact Store Listings/variants, so that the pack and price I order is unambiguous.
12. As a customer, I want cart changes to be server-authored and versioned, so that stale device state cannot silently become an Order.
13. As a customer, I want checkout preview to validate current Sellable stock, price, store admission mode, serviceability and Delivery-window capacity, so that the Order I confirm is actually fulfilable.
14. As a customer, I want a COD Order to be created exactly once across retries/network loss, so that I am never charged or fulfilled twice.
15. As a supermarket, I want Order admission to atomically create stock commitments, so that two customers cannot buy the same last unit.
16. As a supermarket, I want active Order commitments and fulfilled-but-unreconciled stock movements to survive recurring stock imports, so that a later source snapshot cannot make committed or already-sold stock sellable again.
17. As an Operator, I want a live Order control tower with age, window, payment/COD, picking, dispatch and blockers, so that I can understand operations quickly.
18. As an Operator, I want to see and handle manual-acceptance Orders when that mode is enabled, so that stores that need confirmation can use it deliberately.
19. As a Picker, I want to see eligible available Orders and self-claim one atomically, so that two Pickers do not work the same Order.
20. As a Picker, I want each ordered line to be resolved as Picked or Unavailable, so that the physical basket becomes authoritative fulfilment evidence.
21. As a customer, I want an Unavailable line removed from my payable total, so that I do not pay COD for an item I did not receive.
22. As an Operator, I want an Unavailable line to create a Stock discrepancy instead of restoring fake stock, so that Zapna does not immediately oversell the missing item.
23. As a Picker, I want to pack only after every line is resolved, so that Dispatch receives a complete physical package state.
24. As a customer, I want to cancel before picking begins, so that an early cancellation is self-service and releases committed stock/capacity safely.
25. As an Operator, I want cancellation after picking begins to require store handling, so that physically picked goods are not automatically put back on the shelf in software.
26. As an Operator, I want to confirm returned goods were physically restocked before Sellable stock increases, so that server stock follows reality.
27. As an Operator, I want Dispatch grouped by Delivery window, so that I can understand whether scheduled work is ready to leave.
28. As an Operator, I want Zapna to propose Delivery Runs from packed Orders, so that I do not build every batch by hand.
29. As an Operator, I want to move a packed Order between unreleased runs and release a run, so that I retain operational control over the proposed batching.
30. As an Operator, I want ready runs to be releasable even if another Order in the same Delivery window is late, so that one delayed pick does not delay every customer.
31. As a Rider, I want to see released Delivery Runs and self-claim one entire run, so that my work matches the multi-stop trip I actually perform.
32. As a Rider, I want each Delivery stop to show bags/order, destination, COD due and navigation action, so that I can execute the run without consulting the Operator.
33. As a Rider, I want to explicitly record exact COD collection before completing a COD stop, so that cash custody and delivery are distinct facts.
34. As a Rider, I want to mark a stop Delivered without requiring a customer OTP in Phase 2, so that delivery does not depend on a second-channel proof flow.
35. As a Rider, I want to record Customer unavailable, Address problem or Customer refused and continue my remaining stops, so that one failed stop does not end the run.
36. As an Operator, I want failed Delivery stops to appear immediately in Delivery issues, so that the store can decide return/restock/customer follow-up.
37. As an Operator, I want failed-delivery goods to remain unavailable until returned and restocked, so that goods on a Rider's vehicle are not represented as shelf stock.
38. As a customer, I want simple status progression — Confirmed, Picking, Packed, Out for delivery, Delivered — so that I understand my Order without internal staff jargon.
39. As a customer, I want Cancelled or Delivery issue when appropriate, so that exceptions are visible without exposing internal state machines.
40. As every Zapna actor, I want the same persisted Order to drive all projections, so that Customer, Operator, Picker and Rider surfaces cannot disagree by inventing local state.
41. As the pilot team, I want one coherent acceptance journey using a real supermarket export and real app surfaces, so that Phase 2 cannot pass through fixtures that bypass the actual product.
42. As an Owner, I want to find my supermarket remotely on a map, confirm or adjust its Outlet pin and see the delivery radius visually, so that I never need to know or type coordinates and I can configure the store even when I am not physically there.

## Implementation Decisions

- COD is the hard Phase 2 payment gate. Online payment is Phase 3.
- The supermarket remains seller, inventory owner and direct recipient/custodian of COD under ADR-0001.
- Phase 2 starts with invite/provisioned supermarkets, not public merchant signup.
- Pilot Control is a focused Zapna-side provisioning/readiness surface, not a generic platform-admin product and not a backdoor for normal supermarket commerce mutations.
- The Owner controls store configuration and workforce membership. Operator manages day-to-day orders, imports, Dispatch and operational exceptions. Picker and Rider use dedicated v5 role surfaces.
- Store location setup is remote-capable. Google Maps/Places provides place search, map presentation and reverse-geocode suggestions; optional device location is only a convenience when the Owner is physically at the supermarket and is never assumed to be the store location.
- The Owner never enters latitude/longitude. The Owner selects/searches a place or address, confirms or moves the map pin, may explicitly adopt a reverse-geocoded address suggestion, and confirms the Outlet pin. The structured Outlet address and Outlet pin remain separate facts.
- The confirmed Outlet pin, not the provider's place result, is the geographic authority for serviceability and Rider store pickup/navigation. Provider output is advisory input to Owner confirmation.
- Phase 2 serviceability is a simple geographic-radius policy: the server decides eligibility from the confirmed Customer pin's geographic distance from the Outlet pin. The map renders the same radius visually; road-distance routing, polygons and include/exclude zones are deferred.
- The Owner can test candidate Customer addresses/pins against the proposed radius before saving. The result must use the same server-side serviceability rule used by checkout rather than a client-only circle calculation.
- Moving the Outlet pin is a high-impact Owner-only mutation with explicit confirmation and the existing fresh step-up protection. An ordinary Delivery-radius change is Owner-only with explicit preview/confirmation but does not require a fresh step-up merely for changing the radius.
- Changing Outlet pin, Outlet address or Delivery radius affects future serviceability decisions only. Already admitted Orders retain their frozen address/serviceability/window promise; saved Customer addresses remain saved and are simply re-evaluated for future checkout.
- If the map/place provider is unavailable, the last confirmed Outlet pin/radius remains authoritative for an already configured store. First-time location activation fails visibly and retries later; the product never falls back to asking the Owner for raw coordinates or silently guessing a pin from postal text.
- Existing v4/customer/operator/picker/rider code and V2 specs are behavior/reference material only. v5 keeps TypeScript/Fastify/product-first architecture.
- Commerce is a deep module beside Catalog. Its interface owns customer cart, checkout quote/admission, Orders, stock commitments/movements, picking, Dispatch, Delivery Runs, COD, cancellation, discrepancy and restock transitions. Catalog remains source/presentation authority for Store Listings.
- Sellable stock is computed from the latest trusted imported source stock overlaid with active commerce commitments, unreconciled Fulfilled stock movements, Stock discrepancies and verified corrections per ADR-0005. Do not decrement the imported source snapshot to represent an Order.
- Cart never reserves stock.
- Order admission is all-or-nothing and atomic for immutable line/money/address/window snapshots, stock commitments, Delivery-window capacity and idempotency receipt.
- Auto-accept is default when all admission predicates pass. Manual acceptance is optional and Owner-controlled.
- In manual-acceptance mode, Customer admission still commits stock and Delivery-window capacity atomically and keeps the Customer-visible projection `Confirmed`; the internal fulfilment release is held until Operator acknowledgement. Operator rejection before picking cancels the Order and releases its commitment/capacity exactly once. This preserves the simple Customer-visible status vocabulary while making manual acceptance operationally real.
- Ordering mode semantics are: Open admits eligible Orders; Busy protects the nearest/current Delivery window while later capacity may remain available; Pause admits none while browsing remains available.
- Customer self-cancellation is legal only before picking starts. It releases active commitments and capacity. After picking starts, cancellation is an Operator workflow.
- An Unavailable picker line reduces Order subtotal/total/COD due. Its missing committed quantity is converted to Stock discrepancy rather than being returned to Sellable stock. If all lines are Unavailable, the Order cancels.
- Packed goods are never automatically restocked by cancellation or delivery failure. Return and restock are explicit server transitions.
- Successful delivery converts the Order's remaining stock commitment into an unreconciled Fulfilled stock movement. That quantity continues reducing Sellable stock until an explicit verified reconciliation proves the source inventory has accounted for it; a later snapshot being merely lower is not enough to retire it.
- Delivery Runs are the Rider work unit per ADR-0006. Zapna proposes runs by Delivery window and maximum stop count; Operator may rearrange unreleased runs and releases them; Rider self-claims a whole released run.
- Phase 2 routing is intentionally simple: deterministic suggested order and external navigation handoff. No route-optimization engine is required for acceptance.
- COD collection is a per-stop fact. COD stops cannot become Delivered until exact due cash is recorded as collected. There is no Phase 2 customer OTP.
- A failed Delivery stop does not fail the Delivery Run. The remaining stops continue; the failed Order enters Delivery issue state. After the Rider returns the goods, the Operator confirms `Returned to store` and then `Restocked` for verified sellable returned quantity before Sellable stock increases.
- Customer-visible status is a projection, not an independent state authority. Reuse the existing order-status UX where useful, replacing demo state with persisted Order projection.
- Persisted production-pilot state must survive process restart. In-memory adapters are test/prototype adapters only.
- Do not add queues, caches, realtime infrastructure, route optimization, scanner hardware, offline mutation, 3PL marketplace logic or payment-provider abstractions unless a concrete Phase 2 behavior requires them.

## Testing Decisions

- Tests verify external behavior through agreed high seams, not implementation details.
- Backend commerce behavior is tested primarily through Fastify `buildApp().inject()` with real module state; Postgres restart/atomicity tests are added for commitments, idempotency, Orders and run state where persistence matters.
- Customer tests exercise the generated/public client contract and rendered customer routes using server-authored catalog/cart/order projections.
- Operator tests exercise rendered Order/Dispatch/Pilot configuration behavior and generated client calls, with Playwright for the coherent browser journey where web is the real surface.
- Owner settings tests exercise place search/provider-result selection, remote setup without device GPS, pin adjustment, reverse-geocode suggestion confirmation, visual radius changes, server-authored test-address serviceability, provider-failure behavior and protected Outlet-pin mutation without exposing raw coordinates.
- Picker and Rider tests exercise rendered role workflows against the public generated client contract; native/device-only behaviors are not invented for Phase 2.
- The highest acceptance seam is a coherent vertical pilot journey: provision store -> configure -> import/publish real stock -> customer browse/cart/COD Order -> Picker claim/resolve/pack -> Dispatch propose/release -> Rider claim/COD/deliver -> all projections and Sellable stock correct -> restart and re-read state.
- Acceptance must include negative proofs for oversell, duplicate Order replay, window-capacity race, unavailable-line discrepancy, pre-pick cancellation release, fulfilled-stock non-resurrection, failed-delivery non-restock and recurring-import rebase over active commitments/movements.
- Existing Phase 1 catalog acceptance remains a prerequisite and must continue to pass.

## Out of Scope

- Live online payment, refunds and payment-provider reconciliation.
- Public self-service supermarket registration.
- Customer-approved substitutions or automatic replacement selection.
- Sophisticated vehicle route optimization, traffic-aware dispatch or 3PL marketplaces.
- Customer delivery OTP/proof-of-delivery fraud system.
- Live rider GPS tracking.
- Barcode scanners, scales, managed device pairing and offline mutation queues.
- Returns/RTO after a successfully completed delivery beyond the failed-delivery return/restock path required by Phase 2.
- Multi-outlet order splitting.
- Full production SRE/enterprise support infrastructure not required to operate the pilot.

## Further Notes

- Phase 2 intentionally supersedes the earlier migration-plan split between "cart/COD" and "fulfilment" because the product exit criterion is now the whole first-supermarket commerce loop.
- The useful old V2 documents are behavioral source material, especially V2-068 cart/checkout/commitment invariants, V2-071 delivery-window capacity, V2-074 invite-only onboarding, V2-016 picker task progression and V2-015/V2-075 delivery/dispatch ideas. Their infrastructure/governance complexity is not inherited automatically.
- `v5/docs/PHASE2_GOLDEN_RUN_CORPUS.md` is the binding scenario-level acceptance source for this spec. New classes of pilot commerce/fulfilment failure require a focused Golden Run before the fix is complete.
