# Phase 2 Golden Run Corpus

## Purpose

Phase 2 is trustworthy only when the same server-owned supermarket state survives the normal commerce journey and the adversarial journeys in this corpus. A route, reducer or UI demo passing in isolation is insufficient.

The corpus is the scenario source of truth for `V5-003 — Pilot Commerce & Fulfilment`. Product rules live in V5-003, `CONTEXT.md` and the ADRs; this document turns those rules into reproducible acceptance runs. When a run exposes an ambiguity, resolve the product rule first and then update the run.

Each applicable run should assert as far through the vertical slice as the behavior permits:

`Pilot Control / Owner configuration -> published Store Listing -> Customer cart/checkout -> Order -> Picker -> Dispatch -> Delivery Run -> Rider -> Customer/Operator projections -> Sellable stock`

The binding Phase 2 gates are in `PHASE2_PILOT_COMMERCE_ACCEPTANCE.md`.

## Execution contract

- Exercise public product seams. Backend behavior is proven through the Fastify app seam; app behavior is proven through the public generated/client contract and rendered role surface.
- Seed only identities and external-provider facts that the product cannot reasonably create inside the run. A run may not seed an Order, stock commitment, Picker decision, Delivery Run, COD collection or terminal delivery state that it is supposed to prove.
- Use deterministic clocks/identities where the assertion depends on ordering, expiry, capacity or replay.
- Assert server state through a public projection or a restart/re-read path. Database inspection may diagnose a failure, but it is not the acceptance oracle.
- Every mutation that supports idempotency is replayed in at least one focused run. A replay must not duplicate money, stock, capacity, task ownership or state transition.
- Every claim race is executed concurrently enough to prove a single winner rather than sequentially checking an already-claimed object.
- Every stock assertion distinguishes imported source stock from Sellable stock.
- Every customer-status assertion uses the simple Customer-visible status projection, while staff assertions may use the more detailed canonical fulfilment state.
- Every automated proof names its Golden Run identifier (`P2-GR01`, `P2-GR02`, …) in the test title or fixture metadata so corpus coverage can be audited mechanically.
- A production or pilot failure that represents a new class of commerce/fulfilment bug adds a minimal Golden Run before the fix is considered complete.

## Shared baseline

Unless a run overrides it, use one supermarket `S1` with outlet `O1` and these understandable facts:

- Owner `OWNER1`; Operators `OP1` and `OP2`; Pickers `P1` and `P2`; Riders `R1` and `R2`; Customers `C1` and `C2`.
- Ordering mode `Open`; auto-accept enabled.
- Two enabled two-hour Delivery windows on the same local service date: `W1` 18:00–20:00 and `W2` 20:00–22:00.
- `W1` capacity 2, `W2` capacity 3, maximum Delivery Run stops 2.
- Delivery fee ₹30, minimum Order subtotal ₹10, free-delivery threshold ₹500.
- Store Listing `L1`: Cola 750 ml, ₹40, imported source stock 5.
- Store Listing `L2`: Bread 400 g, ₹50, imported source stock 3.
- Both listings are published through the Phase 1 catalog path and are serviceable to the test Customer address.
- No active cart, Order, commitment, discrepancy, Picker claim, Delivery Run or COD collection exists at the start unless the run says otherwise.

Concrete fixture identifiers may differ. The domain facts and expected transitions may not.

## Coverage map

| Gate | Binding Golden Runs |
| --- | --- |
| A — pilot operation without database edits | 01–05, 37–40, 46–47, 65–70, 74 |
| B — Phase 1 catalog remains selling surface | 06, 32, 36, 41, 55, 71–72 |
| C — cart and COD Order admission | 06–11, 39, 43–46, 48–49, 54, 60, 64, 67–70, 72, 75 |
| D — ordering controls and cancellation | 12–16, 21, 42, 46, 51, 61–62, 64 |
| E — Picker workflow | 17–21, 39, 51, 59, 61 |
| F — Delivery Runs and Dispatch | 22–25, 37–39, 50, 52–53, 62–63 |
| G — COD and delivery outcomes | 26–30, 39, 55–57, 63, 73 |
| H — coherent Customer/Operator projections | 28, 31, 36, 54, 58, 63 |
| I — recurring source snapshots do not resurrect commitments/movements | 32–33, 41, 55, 71–72, 76 |
| J — restart + coherent tracer bullet | 34–36, 57, 76 |

## Automation ownership

Keep the number of test seams small. Multiple Golden Runs may live in one behavior-test file/harness, but every run ID must remain individually identifiable.

| Golden Runs | Highest practical proof seam | Primary ticket |
| --- | --- | --- |
| 01–05, 40, 47, 74 | Pilot Control/workforce HTTP behavior plus rendered Pilot Control/Owner behavior | 03 |
| 04, 11–14, 42–47, 61, 64–70 | Fastify configuration/admission behavior plus Owner map/settings and Customer window/checkout behavior | 02, 04 |
| 06–11, 44–45, 48–49, 54, 60, 72, 75 | Fastify cart/preview/admission behavior plus Customer public client contract | 01, 04 |
| 15–16, 51, 58 | Fastify cancellation/ownership lifecycle plus rendered Customer Order behavior | 04, 05 |
| 17–21, 51, 59, 61 | Fastify fulfilment action behavior plus rendered Picker role workflow | 05, 08 |
| 22–25, 50, 52–53, 62–63 | Fastify Dispatch/Delivery Run behavior plus rendered Operator Dispatch and Rider available-run behavior | 06, 07, 08 |
| 26–30, 55–57, 63, 73 | Fastify Delivery-stop/COD/physical-stock behavior plus rendered Rider workflow and Operator Delivery issues | 07, 08, 09 |
| 28, 31, 54, 58, 63 | Shared persisted projection exercised through Customer, Operator, Picker and Rider rendered/client seams | 04–07 |
| 32–33, 41, 55, 71–72, 76 | Catalog-import + Commerce integration, including durable adapter where rebase/reconciliation state must survive | 09 |
| 34–35, 57, 76 | Postgres restart integration through `buildApp()` public behavior; no direct-database oracle | 10 |
| 36 | Coherent real-pilot browser/app acceptance harness over actual product surfaces | 10 |
| 37–39, 47–48, 58–61 | Auth/scope/capability + concurrency/replay behavior at the public HTTP/client seams | 01–07, 10 |

## Golden Runs

### 01 — provision a supermarket and Owner without database edits

**Start:** no `S1` exists.

**Run:**

1. Zapna pilot administrator creates the supermarket/outlet from Pilot Control.
2. Pilot Control issues an Owner invitation.
3. `OWNER1` consumes the invitation through the supported signup/session path.
4. Pilot Control re-reads `S1`.

**Expected:**

- one supermarket/outlet exists with one Owner membership;
- the invitation is single-use and cannot create a second Owner on replay;
- Pilot Control reports configuration/catalog/workforce readiness as incomplete rather than inventing readiness;
- no stock, Order or fulfilment fact was directly created by Pilot Control.

### 02 — Owner invites operational workforce

**Start:** run 01 complete.

**Run:** Owner invites `OP1`, `P1` and `R1` with Operator, Picker and Rider roles respectively; each accepts through the supported invite/session path.

**Expected:**

- each membership is scoped to `S1/O1` and has only its intended role capabilities;
- Pilot Control/Owner workforce projection shows the active memberships;
- an invite replay does not create duplicate memberships.

### 03 — revoked or suspended pilot access stops future protected work

**Start:** `OP1` has an active session.

**Run:** Pilot Control or the authorized Owner suspends/revokes `OP1`; `OP1` then attempts a protected Operator mutation and refreshes/re-authenticates.

**Expected:**

- future protected work is denied according to the session policy;
- the membership remains auditable as revoked/suspended rather than disappearing;
- existing supermarket commerce state is unchanged.

### 04 — Owner configuration becomes real checkout policy

**Start:** `S1/O1` exists but store settings, serviceability, commercial configuration and Delivery windows are incomplete.

**Run:** Owner configures legal/store details, opening hours, delivery radius/boundary, commercial terms, `W1`, `W2`, Ordering mode and maximum Delivery Run stops.

**Expected:**

- the Operator/Owner settings surface re-reads the persisted values;
- Customer window discovery exposes only currently eligible configured windows;
- checkout uses the persisted delivery fee/minimum/free-delivery rules rather than fixture constants;
- Pilot Control readiness reflects the newly completed configuration dimensions.

### 05 — readiness is evidence, not a manual “ready” switch

**Start:** configuration and workforce are complete but no catalog is published and no successful test journey exists.

**Run:** read Pilot Control readiness, publish the Phase 1 catalog, read again, then later complete the coherent journey defined by Golden Run 36 against this same supermarket and read readiness again.

**Expected:**

- readiness changes only when underlying evidence changes;
- Pilot Control cannot mark missing catalog/workforce/test-order evidence complete with a manual override;
- normal store commerce mutations remain unavailable from Pilot Control.

### 06 — exact-variant cart is server-authored and does not reserve stock

**Start:** shared baseline; Sellable stock `L1 = 5`.

**Run:** `C1` puts quantity 2 of exact Store Listing `L1` into the cart, then re-reads the cart and catalog.

**Expected:**

- cart identifies `L1`, not merely the Product family;
- cart quantity is 2 and subtotal is ₹80;
- Sellable stock remains 5 because cart is not a reservation;
- another Customer can still observe 5 available before any Order admission.

### 07 — stale cart replacement cannot overwrite newer cart state

**Start:** `C1` has cart version 1.

**Run:** one mutation advances the cart; a second mutation built from version 1 is submitted afterward.

**Expected:**

- stale mutation is rejected with the cart version-conflict outcome;
- the newer cart remains authoritative;
- no Order or stock commitment is created.

### 08 — normal Open/auto-accept COD admission is atomic

**Start:** shared baseline; `C1` cart contains quantity 2 of `L1`; `W1` has two free places.

**Run:** Customer previews COD checkout for `W1`, then admits the Order.

**Expected:**

- exactly one Order is created and Customer-visible status is `Confirmed`;
- immutable line, money, address and window snapshots match the accepted preview;
- one Order-bound stock commitment of 2 exists logically;
- Sellable `L1` becomes 3 while imported source stock remains 5;
- `W1` consumed capacity becomes 1 of 2;
- Operator immediately sees the same Order and amounts.

### 09 — Order admission replay is exactly-once

**Start:** Golden Run 08 admission response has been produced.

**Run:** replay the same admission with the same idempotency key after simulating a lost client response.

**Expected:**

- the same Order identity/number is returned;
- no second Order exists;
- Sellable `L1` remains 3 rather than 1;
- `W1` capacity remains consumed once.

### 10 — concurrent Customers cannot oversell the last stock

**Start:** `L1` source/Sellable stock 3; `C1` and `C2` each have a valid cart for quantity 2 and valid checkout facts.

**Run:** both Customers race Order admission.

**Expected:**

- at most one quantity-2 Order admits;
- the loser receives the insufficient-stock/stale-quote domain outcome rather than an internal error;
- Sellable stock never becomes negative;
- commitments equal admitted quantity exactly.

### 11 — Delivery-window capacity is consumed atomically

**Start:** `W1` has one remaining place; two Customers have otherwise valid carts/current checkout previews for different in-stock listings.

**Run:** both race admission into `W1`.

**Expected:**

- exactly one Order consumes the last place;
- the loser receives the window-unavailable outcome;
- losing admission creates no stock commitment and no Order;
- `W1` never exceeds configured capacity.

### 12 — Busy protects the nearest window but keeps later capacity useful

**Start:** `W1` and `W2` are otherwise eligible.

**Run:** Operator changes Ordering mode from Open to Busy; Customer refreshes windows and attempts checkout.

**Expected:**

- `W1` is unavailable for new admission while Busy protection applies;
- `W2` may remain selectable/admittable;
- already admitted Orders in `W1` are not cancelled;
- catalog browsing remains available.

### 13 — Pause stops new Orders without taking the catalog offline

**Start:** shared baseline.

**Run:** Operator changes Ordering mode to Pause; Customer browses/searches/PDP, then attempts checkout.

**Expected:**

- catalog browsing/search/PDP continue to use the published catalog;
- no new Order can be admitted while paused;
- existing Orders remain visible and fulfilable;
- resuming Open restores eligible admission without republishing the catalog.

### 14 — manual-acceptance mode gates Picker release without weakening stock safety

**Start:** Owner enables manual acceptance; Customer has a valid COD cart and current checkout facts but no Order yet.

**Run:** Customer admits the Order, Operator views it, then accepts it for fulfilment.

**Expected:**

- Order admission still atomically commits stock/capacity so another Customer cannot steal the units while staff decides;
- Customer sees the simple confirmed Order projection rather than an invented client-side status machine;
- the Order is not eligible for Picker self-claim until Operator acceptance;
- Operator acceptance is idempotent and releases the Order to the Picker queue exactly once.

### 15 — Customer self-cancel before picking releases stock and capacity once

**Start:** admitted `C1` Order reserves quantity 2 of `L1` in `W1`; no Picker has claimed it.

**Run:** Customer cancels the Order, then retries the cancellation request.

**Expected:**

- Order becomes `Cancelled`;
- Sellable `L1` increases by exactly 2;
- `W1` capacity is released exactly once;
- no Picker task remains claimable;
- replay does not over-release stock or capacity.

### 16 — Customer self-cancel stops when picking starts

**Start:** `P1` has atomically claimed `C1`'s Order.

**Run:** Customer attempts self-cancel.

**Expected:**

- cancellation is rejected as an invalid lifecycle transition;
- Picker ownership and stock commitments remain intact;
- Customer continues to see the Order as `Picking`.

### 17 — two Pickers racing one Order produce one owner

**Start:** one Picker-eligible Order; `P1` and `P2` are eligible.

**Run:** both attempt claim concurrently.

**Expected:**

- exactly one Picker owns the task;
- the losing Picker receives a deterministic unavailable/conflict outcome;
- both Picker surfaces refresh to the same server-owned result;
- Order Customer-visible status is `Picking` once, not twice.

### 18 — one Unavailable line reduces COD and records a Stock discrepancy

**Start:** Order contains `L1 x2` (₹80) and `L2 x1` (₹50), plus ₹30 delivery = ₹160 COD due. `P1` has claimed it.

**Run:** Picker marks `L1` Picked and `L2` Unavailable, then re-reads the task/Order.

**Expected:**

- `L2` is removed from fulfilment/payable goods;
- subtotal becomes ₹80 and COD due/total become ₹110 under the configured fee;
- the missing `L2` quantity is represented as a Stock discrepancy and is not returned to Sellable stock;
- Customer sees the revised payable amount from server state;
- Operator sees the discrepancy/blocker detail.

### 19 — all lines Unavailable cancels without resurrecting missing stock

**Start:** one-line Order for `L1 x2`; Picker has claimed it.

**Run:** Picker marks the only line Unavailable.

**Expected:**

- Order becomes `Cancelled` through the all-unavailable rule;
- Customer owes no COD;
- the missing two units are not added back to Sellable stock;
- the discrepancy remains visible for store reconciliation;
- Delivery-window capacity is no longer held by a fulfilment that cannot happen.

### 20 — Pack requires every line to be physically resolved

**Start:** multi-line claimed Order with one Picked line and one unresolved line.

**Run:** Picker attempts Pack, resolves the remaining line, then retries Pack.

**Expected:**

- first Pack is rejected without state loss;
- after every line is Picked or Unavailable, Pack succeeds once;
- Customer-visible status becomes `Packed`;
- the Order becomes Dispatch-eligible exactly once.

### 21 — store cancellation after physical picking requires explicit restock

**Start:** Order has `L1 x2`; Picker has physically Picked one or more committed goods and the store cancels before delivery.

**Run:** authorized Operator cancels with a reason, then staff records physical return-to-shelf/restock for the picked sellable goods.

**Expected:**

- unpicked committed quantity can be released immediately;
- physically picked quantity is not Sellable merely because the Order was cancelled;
- the cancelled Order releases its Delivery-window capacity exactly once;
- only the explicit restock transition increases Sellable stock for returned sellable goods;
- repeated cancel/restock requests do not double-release units.

### 22 — Dispatch proposes window-based Delivery Runs capped by max stops

**Start:** three Packed Orders in `W2` (capacity 3); max Delivery Run stops = 2.

**Run:** Operator opens Dispatch/proposes runs.

**Expected:**

- Zapna proposes two `W2` Delivery Runs containing all three eligible Orders with no duplicate stop;
- no run exceeds two stops;
- proposed stop order is deterministic for the same inputs;
- proposals are not yet claimable by Riders.

### 23 — Operator can rearrange only unreleased runs

**Start:** two proposed unreleased runs in the same window.

**Run:** Operator moves a Packed Order from one proposed run to the other within max-stop constraints, then releases one run and attempts another rearrangement involving the released run.

**Expected:**

- valid unreleased rearrangement persists and is visible in Dispatch;
- released run membership/order is immutable to ordinary rearrangement;
- no Order appears in two runs;
- max-stop invariant remains true.

### 24 — one late Order does not hold ready deliveries hostage

**Start:** `W1` contains several Orders; enough are Packed for one run, while another Order is still Picking.

**Run:** Operator releases the ready run before the late Order is Packed.

**Expected:**

- ready run releases and becomes Rider-claimable;
- late Order stays outside that released run and can join a later run;
- no requirement waits for the entire Delivery window to finish picking.

### 25 — two Riders racing one released run produce one owner

**Start:** one released Delivery Run; `R1` and `R2` eligible.

**Run:** both attempt run claim concurrently.

**Expected:**

- exactly one Rider owns the entire run;
- losing Rider cannot act on its stops;
- claimed Rider sees all run stops in the same server-authored order;
- each stop exposes destination/navigation context, bag/order identity and exact COD due needed to execute the stop;
- Orders do not individually drift to different Riders.

### 26 — COD collection and Delivered are distinct facts

**Start:** Rider owns a run whose current stop owes ₹110 COD.

**Run:** Rider attempts Delivered before cash collection, records the wrong amount, records exact ₹110, then marks Delivered.

**Expected:**

- Delivered before exact COD collection is rejected;
- wrong COD amount does not satisfy the invariant;
- exact collection is recorded once and remains separately visible from delivery state;
- after exact collection, Delivered succeeds and Customer-visible status becomes `Delivered`.

### 27 — Phase 2 delivery succeeds without customer OTP

**Start:** COD has been collected exactly for the current stop.

**Run:** Rider marks Delivered using the normal Rider surface without supplying an OTP.

**Expected:**

- delivery succeeds without OTP or proof-code state;
- no hidden/demo OTP requirement blocks the public flow;
- Operator and Customer projections agree on Delivered.

### 28 — failed stop does not terminate the remaining Delivery Run

**Start:** Rider owns a two-stop run; stop 1 cannot be delivered, stop 2 is normal.

**Run:** Rider records `customer_unavailable` for stop 1 and proceeds to stop 2.

**Expected:**

- stop 1 Order becomes `Delivery issue`/canonical failed-delivery state;
- stop 2 remains actionable and can be delivered;
- run does not fail as a whole because one stop failed;
- goods for stop 1 remain non-Sellable while still with the Rider;
- Operator Delivery issues projection shows the failed stop immediately.
- after refresh, the affected Customer sees the simple `Delivery issue` status rather than remaining stuck at `Out for delivery`.

### 29 — every structured failure reason is accepted and arbitrary text is not commerce authority

**Start:** independent otherwise-valid stops.

**Run:** exercise `customer_unavailable`, `address_unreachable` and `customer_refused`; attempt an unsupported failure reason.

**Expected:**

- each allowlisted reason produces the same failed-delivery lifecycle with its reason preserved;
- unsupported reason cannot invent a new canonical transition;
- none of the failure transitions automatically restock goods.

### 30 — failed-delivery goods return to stock only after physical return/restock

**Start:** failed Delivery Order goods are still assigned to the Rider/return flow.

**Run:** Operator observes the issue after the Rider physically returns the goods; Operator records Returned to store and then records Restocked for goods that are physically sellable.

**Expected:**

- Delivery failure alone changes no Sellable stock upward;
- Returned to store alone does not claim the goods are on the shelf;
- Restocked increases Sellable stock exactly by the verified returned sellable quantity;
- Rider/Picker authority alone cannot perform the Operator stock-recovery confirmation;
- replay cannot restock the same units twice.

### 31 — all role projections derive from one canonical Order

**Start:** one Order is driven through Confirmed -> Picking -> Packed -> Out for delivery -> Delivered.

**Run:** after every major transition, refresh Customer, Operator, Picker and Rider surfaces.

**Expected:**

- Customer sees only the simple Customer-visible status vocabulary;
- Operator sees the detailed blockers/COD/picking/Dispatch facts needed to operate;
- Picker and Rider see only actions legal for their current ownership/state;
- no surface advances by local demo state or client-only reducer;
- totals, Order identity and terminal outcome agree everywhere.

### 32 — recurring stock snapshot cannot resurrect active commitments

**Start:** latest trusted source snapshot says `L1 = 20`; active Orders commit 5; Sellable stock is 15.

**Run:** apply a later complete trusted stock snapshot that again says `L1 = 20`.

**Expected:**

- imported source stock becomes/remains 20 according to the new observation;
- active commitment remains 5;
- Sellable stock remains 15;
- customer catalog/cart cannot buy the committed five merely because an import ran.

### 33 — legal release after recurring import changes only the overlay once

**Start:** Golden Run 32 complete; one pre-pick Order accounts for 2 of the 5 committed units.

**Run:** legally cancel that Order after the later source snapshot, then replay cancellation.

**Expected:**

- source stock remains the imported observation;
- active commitments fall from 5 to 3 exactly once;
- Sellable stock rises from 15 to 17 exactly once;
- cancellation does not rewrite the source snapshot itself.

### 34 — restart preserves admitted Order, commitments and capacity

**Start:** an admitted not-yet-picked Order exists and consumes stock/window capacity.

**Run:** terminate/restart the backend using the production-pilot persistence adapter; re-authenticate/re-read through public seams.

**Expected:**

- same Order identity/status/amounts are returned;
- Sellable stock and window capacity remain correctly consumed;
- replaying the original idempotent admission after restart still returns the same Order;
- no in-memory-only reconstruction is required.

### 35 — restart preserves in-progress fulfilment and Delivery Run ownership

**Start:** one Order is Picked/Packed; one released multi-stop Delivery Run has been claimed by `R1`; at least one stop is not terminal.

**Run:** restart backend and re-read Picker/Dispatch/Rider/Operator projections.

**Expected:**

- resolved line states remain resolved;
- run membership/order/released state and `R1` ownership survive;
- completed stops stay terminal and remaining stops stay actionable;
- COD already collected for a stop is not forgotten or recollected by replay.

### 36 — coherent real-pilot happy path

**Start:** use the pilot supermarket whose readiness is under test. It may already have been provisioned by Golden Runs 01–05; if this run is executed independently, provision it through Pilot Control as part of step 1 rather than seeding it. Use the sanitized real pilot stock export shape required by Phase 1.

**Run:**

1. If needed, Pilot Control provisions the supermarket/Owner; Owner completes store/serviceability/commercial/window/run configuration and invites Operator, Picker and Rider.
2. Operator uploads, reviews and publishes the sanitized real supermarket stock export through the real Phase 1 surface.
3. Customer browses/searches/PDP, selects an exact published variant, adds it to the server cart and places a COD Order in an eligible Delivery window.
4. Operator sees the same Order.
5. Picker self-claims, resolves all lines and packs.
6. Dispatch proposes a Delivery Run and Operator releases it.
7. Rider self-claims the whole run, records exact COD and marks the stop Delivered without OTP.
8. Customer/Operator/Picker/Rider/Pilot Control projections are refreshed.
9. Backend restarts and terminal state is re-read.

**Expected:**

- every step is available from the actual pilot product surface; no manual database mutation or fixture-only transition is used;
- Order identity, amounts and terminal outcome agree across surfaces;
- imported source stock and final Sellable stock are mathematically coherent with the Order outcome; if the source has not yet been explicitly reconciled after delivery, delivered quantity remains excluded through its Fulfilled stock movement rather than rebounding into Sellable stock;
- readiness/test-journey evidence becomes complete from real state;
- terminal state survives restart.

### 37 — supermarket scope isolation

**Start:** `S1/O1` and independent `S2/O2` both exist with similarly shaped Store Listings, Orders and workforce.

**Run:** authenticated actors from `S1` attempt to read/claim/mutate `S2` cart/order/Picker/Dispatch/Rider facts and vice versa.

**Expected:**

- no cross-supermarket private commerce/workforce fact is disclosed or mutated;
- shared canonical product metadata may be reused only through the catalog rules, never by copying store price/stock/Order state;
- a scope mismatch fails closed.

### 38 — role capabilities prevent cross-role operational mutation

**Start:** active Operator, Picker and Rider memberships in one supermarket.

**Run:** Picker attempts Operator Dispatch mutation; Rider attempts Picker line decision; Operator attempts to impersonate Rider claim using only Operator authority.

**Expected:**

- each cross-role mutation is denied unless the same actor genuinely holds that role/capability;
- denial does not partially change task/order state;
- legitimate role action still succeeds afterward.

### 39 — stale/replayed fulfilment mutations never duplicate physical facts

**Start:** one claimed Picker task and one claimed Delivery Run.

**Run:** replay successful line decisions, Pack, Rider claim, COD collection and Delivered actions; also submit a stale transition after a newer legal transition.

**Expected:**

- exact replays are stable/idempotent where the contract promises replay;
- stale or incompatible transitions fail deterministically;
- totals, stock movements, COD and task ownership are never applied twice.

### 40 — Pilot Control is not a commerce backdoor

**Start:** `S1` has active Orders and published stock.

**Run:** Pilot administrator uses every normal Pilot Control mutation available for provisioning/access/readiness and attempts to change a Store Listing quantity, Order lifecycle, Picker decision, Delivery Run stop or COD collection.

**Expected:**

- provisioning/access mutations work within their scope;
- normal store stock/Order/picking/Dispatch/rider/COD mutations are unavailable from Pilot Control;
- support visibility/readiness may observe evidence but does not become commerce authority.

### 41 — corrected later source snapshot resolves a picker discrepancy without double subtraction

**Start:** trusted source stock for `L1` is 5. A Picker later proves one unit missing, so the active commerce overlay contains a discrepancy of 1 and Sellable stock is 4 after the affected Order obligation is removed.

**Run:** a later trusted complete source snapshot reports corrected physical/source stock of 4 for `L1`.

**Expected:**

- the new trusted source observation becomes 4;
- the old discrepancy is reconciled rather than subtracted again from the corrected source value;
- Sellable stock is 4, not 3 and not 5;
- audit/provenance still explains that a Picker discrepancy existed and was resolved by later trusted stock evidence.

### 42 — manual-accept rejection releases the admitted commitment safely

**Start:** manual acceptance is enabled. Customer admission has created a confirmed Customer-visible Order whose stock/capacity are committed, but Picker release is still held for Operator acknowledgement.

**Run:** Operator rejects the Order before any Picker claim, then the rejection request is replayed.

**Expected:**

- Order becomes `Cancelled` with the store rejection reason preserved for staff projection;
- no Picker task becomes claimable;
- stock commitment and Delivery-window capacity release exactly once;
- Customer sees `Cancelled` rather than an internal manual-accept state;
- replay cannot over-release stock/capacity.

### 43 — unserviceable Customer address cannot become a Delivery Order

**Start:** published catalog is browsable, but `C1` selects an address outside `S1/O1`'s configured delivery boundary.

**Run:** Customer refreshes serviceability/windows and attempts checkout preview/admission.

**Expected:**

- address is projected as unserviceable with current serviceability evidence/version;
- no Delivery window is offered as eligible for that address;
- checkout cannot create an Order, commitment or capacity consumption;
- catalog browsing remains available.

### 44 — stale checkout facts invalidate a previously valid preview

**Start:** create a valid checkout preview/quote for a cart, address, commercial configuration and Delivery window.

**Run:** exercise these subcases independently before admission:

1. cart quantity/version changes;
2. Store Listing price/catalog publication changes;
3. Sellable stock falls below the quoted quantity;
4. address/serviceability version changes;
5. selected Delivery window version/capacity/eligibility changes;
6. commercial configuration version changes.

**Expected for every subcase:**

- old preview cannot admit an Order using stale facts;
- the failure is the specific stale/cart/catalog/stock/window/serviceability/commercial domain outcome where the public contract distinguishes it;
- failed admission creates no new Order, commitment or capacity consumption;
- Customer can refresh preview against current server facts instead of the client repairing the quote locally.

### 45 — commercial minimum, delivery fee and free-delivery threshold are server-authored

**Start:** configured minimum subtotal ₹100, delivery fee ₹30 and free-delivery threshold ₹500; listings provide baskets below minimum, between minimum/threshold and at/above threshold.

**Run:** preview each basket.

**Expected:**

- below-minimum basket cannot be admitted;
- eligible subtotal below ₹500 receives exactly ₹30 delivery fee;
- subtotal at/above ₹500 receives zero delivery fee;
- Customer and Operator Order money projections use the same server-authored totals;

### 46 — configured operating hours and Ordering mode are independent admission facts

**Start:** store has configured operating hours 09:00–22:00 and is otherwise ready; catalog is published.

**Run:** configure/inspect candidate Delivery windows that sit wholly inside versus outside those operating hours, then exercise Open and Pause against an otherwise eligible in-hours window.

**Expected:**

- a Delivery window outside the configured operating period is not eligible merely because Ordering mode says Open;
- an in-hours eligible window may admit while Ordering mode is Open;
- Pause blocks admission into that otherwise eligible window without changing the configured operating hours;
- browsing remains available unless a separate catalog rule makes a listing unavailable;
- the product does not infer from this run that customers are forbidden from placing advance scheduled Orders while the physical store is currently closed; that behavior requires its own explicit product decision if needed later.

### 47 — Owner-controlled configuration and protected mutations cannot be bypassed

**Start:** `OWNER1` and `OP1` are active. Day-to-day operational controls and Owner-controlled configuration are distinguishable by capability; existing sensitive configuration actions retain their normal step-up requirement where the v5 contract requires it.

**Run:**

1. `OP1` performs an allowed day-to-day operational action such as Open/Busy/Pause.
2. `OP1` attempts an Owner-controlled mutation such as workforce membership, acceptance mode or maximum Delivery Run stops without Owner capability.
3. `OWNER1` performs the same authorized configuration mutation through its protected flow.
4. Attempt to bypass any required step-up by calling the underlying mutation directly.

**Expected:**

- allowed Operator operations remain usable;
- Owner-controlled configuration fails closed for an actor lacking the capability;
- the authorized Owner mutation succeeds only through the required protection/step-up semantics;
- failed authorization/step-up attempts cause no partial configuration or commerce mutation;
- Pilot Control does not grant itself store-role authority as a workaround.

### 48 — Order-admission idempotency-key reuse with a different payload is rejected

**Start:** one valid COD Order-admission payload A has completed under idempotency key K.

**Run:** submit materially different Order-admission payload B using the same key K.

**Expected:**

- the second request receives the idempotency-key-reuse/conflict outcome rather than being treated as a replay;
- payload B is not applied;
- the original result for payload A remains authoritative;
- no duplicate Order, stock movement, capacity movement, COD fact or task transition is created.

### 49 — expired checkout quote cannot admit an Order

**Start:** Customer has a valid server-issued checkout quote with a deterministic expiry time; all underlying cart/catalog/window facts otherwise remain unchanged.

**Run:** advance the test clock past quote expiry and attempt Order admission, then request a fresh preview.

**Expected:**

- expired quote is rejected with the stale/expired quote outcome;
- no Order, commitment or Delivery-window capacity is created from the expired quote;
- a fresh preview against still-valid current facts can be admitted normally;
- client clock alone is never the authority for accepting an expired quote.

### 50 — Dispatch rearrange and release race leaves one coherent immutable run

**Start:** an unreleased proposed Delivery Run contains at least two Packed Orders and has a legal rearrangement available.

**Run:** race an Operator rearrangement against releasing that same run.

**Expected:**

- the server commits one coherent ordering/membership outcome;
- if release wins first, the rearrangement cannot mutate released membership/order;
- if rearrangement wins first, release freezes that resulting membership/order;
- no Order is duplicated, lost or assigned to two active runs;
- a Rider claiming afterward sees exactly the released immutable stop list.

### 51 — Customer cancellation and Picker claim race has one legal winner

**Start:** one admitted auto-accepted Order is still eligible for Customer self-cancel and Picker claim.

**Run:** race Customer cancellation against `P1` claiming the Picker task.

**Expected:**

- exactly one transition wins atomically;
- if cancellation wins, the Order is Cancelled, no Picker owns it, and stock/capacity release exactly once;
- if Picker claim wins, Customer cancellation is rejected, Picker ownership remains, and commitments/capacity are not released;
- no state exists where a Picker owns/works an Order whose stock was already released by cancellation.

### 52 — concurrent/repeated Dispatch proposal cannot duplicate packed Orders

**Start:** several Packed Orders in one Delivery window are eligible for proposal and belong to no active Delivery Run.

**Run:** trigger proposal twice concurrently (and once again after the first coherent proposal set is visible).

**Expected:**

- each eligible Order belongs to at most one active proposed run;
- concurrent/repeated proposal does not create duplicate stops or duplicate active assignments;
- max-stop constraints remain true across the coherent proposal set;
- the Operator sees one explainable current proposal state rather than accumulating duplicate proposal artifacts.

### 53 — Delivery Runs never mix Delivery windows

**Start:** Packed Orders exist in both `W1` and `W2`; each window has available run capacity.

**Run:** propose runs, then attempt to move a `W1` Order into an unreleased `W2` run.

**Expected:**

- every proposed/released Delivery Run contains Orders from exactly one Delivery window;
- cross-window rearrangement is rejected without removing the Order from its valid current placement;
- Operator may rearrange only among unreleased runs for the same window;
- Rider stop list therefore carries one coherent Delivery-window promise.

### 54 — admitted Order snapshots do not live-join later mutable store/customer facts

**Start:** admit a COD Order with known line price/name/pack, Customer address, Delivery window and commercial configuration snapshots.

**Run:** after admission but before terminal fulfilment, independently change the current catalog price/presentation, Customer saved address, future Delivery-window template/configuration and commercial terms.

**Expected:**

- the admitted Order retains its original line money/presentation snapshot, address snapshot, selected-window snapshot and admitted delivery fee/commercial outcome;
- Operator/Picker/Rider/Customer projections of that Order read the same frozen facts rather than joining mutable current records;
- later configuration changes apply to future checkout only;
- only explicit legal Order transitions such as an Unavailable line adjustment may change the Order's payable amount after admission.

### 55 — successful delivery does not resurrect stale imported stock

**Start:** trusted source stock for `L1` is 20. A COD Order for quantity 5 is admitted, so active commitment is 5 and Sellable stock is 15.

**Run:** fulfil and deliver all five units successfully; then apply another trusted source snapshot that still reports 20 because the source system has not yet accounted for the Zapna sale. Later, after the source system truly reflects the sale as 15, perform the explicit verified reconciliation for that fulfilled movement.

**Expected:**

- on successful delivery, the active commitment of 5 becomes an unreconciled Fulfilled stock movement of 5 rather than disappearing;
- Sellable stock remains 15 immediately after Delivered;
- a later unreconciled source snapshot of 20 still leaves Sellable stock at 15;
- merely seeing a lower source value never retires the movement automatically;
- once verified reconciliation establishes that source stock 15 already accounts for the fulfilled five, the Fulfilled stock movement retires exactly once and Sellable stock remains 15 rather than dropping to 10 or rising to 20.

### 56 — Restock cannot outrun physical custody or verified returned quantity

**Start:** a failed-delivery Order has two units still rider-held and therefore non-Sellable.

**Run:** attempt Restock before Returned to store; then record two units Returned to store, attempt to Restock three, and finally Restock exactly the two verified sellable returned units.

**Expected:**

- Restock while goods are rider-held is rejected with no stock increase;
- restocking more than verified returned sellable quantity is rejected with no partial inflation;
- exact valid Restock increases Sellable stock by two once;
- replay or another larger Restock cannot add the same units again.

### 57 — exception stock and idempotency state survive restart

**Start:** exercise these independent durable states: (a) an unresolved Picker Stock discrepancy, (b) a failed Delivery issue with goods rider-held, (c) goods Returned to store but not Restocked, and (d) a completed Restock whose idempotency result is known.

**Run:** restart the production-pilot backend/persistence adapter in each state and re-read/attempt the next legal or replayed transition through public seams.

**Expected:**

- unresolved discrepancy still suppresses Sellable stock after restart;
- failed-delivery rider-held goods remain non-Sellable and the Delivery issue remains visible;
- returned-but-not-restocked goods remain non-Sellable;
- completed Restock remains completed and replay cannot restock again after restart;
- restart never converts exception/recovery state into a fresh in-memory default.

### 58 — Customers in the same supermarket cannot read or mutate each other's carts/Orders

**Start:** `C1` and `C2` are authenticated Customers of `S1/O1`; each has independent cart/Order state.

**Run:** `C2` attempts to read/replace `C1`'s cart, read `C1`'s Order detail/list entry by guessed identity, and cancel `C1`'s Order.

**Expected:**

- Customer ownership is derived from the authenticated actor, not a client-supplied customer identifier;
- `C2` cannot observe private `C1` cart/Order facts or mutate them;
- failed ownership checks make no stock/capacity/lifecycle change;
- `C1` can still read and legally mutate its own state.

### 59 — non-owning Picker cannot mutate a claimed task

**Start:** `P1` atomically owns a claimed Picker task; `P2` is another eligible Picker in the same supermarket.

**Run:** `P2` attempts a line Picked/Unavailable decision and Pack against `P1`'s task; then `P1` performs a legal line decision.

**Expected:**

- `P2` mutations are denied without changing line/order/task state;
- only the owning Picker can perform ordinary line/Pack actions while the claim is active;
- `P1`'s legitimate action succeeds afterward;
- ownership cannot be bypassed by supplying task/Order identity directly.

### 60 — concurrent identical same-key Order admissions commit exactly once

**Start:** one valid checkout quote; two identical admission requests use the same valid idempotency key and actor.

**Run:** submit both requests concurrently before either response has completed.

**Expected:**

- exactly one Order, one set of stock commitments and one Delivery-window capacity consumption are committed;
- the competing request either joins/replays the same eventual result or receives the contract's deterministic in-progress outcome, never a second Order;
- retry after completion resolves to the original Order;
- Sellable stock/capacity reflect one admission only.

### 61 — manual acceptance and rejection race has one lifecycle winner

**Start:** one manually held admitted Order with stock/capacity committed and no Picker release yet; two authorized Operators can act.

**Run:** race Operator Accept against Operator Reject.

**Expected:**

- exactly one transition wins;
- if Accept wins, the Order remains committed and becomes Picker-eligible exactly once, while Reject cannot later cancel/release it through the stale decision;
- if Reject wins, the Order becomes Cancelled, no Picker task is released, and stock/capacity release exactly once;
- no mixed state contains both a claimable Picker task and released stock/capacity.

### 62 — cancelling an Order invalidates an unreleased proposed stop

**Start:** a Packed Order belongs to an unreleased proposed Delivery Run; the store still has a legal Operator cancellation path.

**Run:** Operator cancels the Order, then attempts to release the stale proposed run.

**Expected:**

- cancellation releases Delivery-window capacity exactly once and follows the physical stock/restock rules for already-picked goods;
- the cancelled Order is removed from or invalidates the unreleased proposal before release;
- a run containing that cancelled stop cannot be released as though it were still deliverable;
- other valid stops in the proposal remain coherent and can be reproposed/released without duplication.

### 63 — revised COD after an Unavailable line propagates through Dispatch and Rider

**Start:** use the exact Order outcome from Golden Run 18: original COD due ₹160, one ₹50 line becomes Unavailable, revised COD due is ₹110. Pack the remaining goods.

**Run:** propose/release the Delivery Run, have the Rider claim it, inspect the stop, collect COD and deliver.

**Expected:**

- Dispatch/Rider stop derives COD due ₹110 from the revised canonical Order, not stale admitted ₹160;
- Rider cannot satisfy COD by recording ₹160 as though the original amount still applied;
- exact ₹110 collection permits Delivered;
- Customer and Operator terminal money projections also show the revised ₹110 obligation/collection consistently.

### 64 — terminal delivery outcome does not recycle Delivery-window admission capacity

**Start:** `W1` capacity is 2 and two Orders have already been admitted into it, consuming both places.

**Run:** successfully deliver one admitted Order and independently exercise a failed-delivery outcome for the other, then attempt to admit another Order into the same `W1` capacity accounting period.

**Expected:**

- Delivered does not release the capacity consumed by that admitted Order;
- Delivery failure does not release the capacity consumed by that admitted Order;
- a third Order cannot be admitted merely because an earlier admitted Order reached a terminal delivery outcome;
- only a lifecycle transition explicitly defined to release unused admission capacity (such as the legal cancellation cases in this corpus) releases it, exactly once;
- current consumed/non-released capacity never exceeds configured capacity through terminal-outcome slot recycling; legally cancelled capacity may be reused by a later admission.

### 65 — Owner can configure the supermarket remotely without coordinates or device GPS

**Start:** `S1/O1` has no confirmed Outlet pin/serviceability policy. `OWNER1` is authenticated from a device located somewhere other than the supermarket. A deterministic Google place-search result for the supermarket is available.

**Run:** Owner searches for the supermarket/address, selects the provider result, inspects the map, adjusts the proposed pin if needed, confirms the Outlet pin and saves a Delivery radius without granting device-location access.

**Expected:**

- setup succeeds without using the Owner device's current location;
- no latitude/longitude input is exposed or required;
- the server persists the Owner-confirmed Outlet pin and radius, not an unconfirmed provider suggestion;
- refreshing Owner settings renders the confirmed location/radius from server state;
- Pilot Control readiness recognizes location/serviceability only after confirmation.

### 66 — Outlet address and Outlet pin remain distinct confirmed facts

**Start:** a provider place result suggests both structured address text and a map point.

**Run:** Owner moves the map pin to the actual supermarket dispatch entrance, receives a reverse-geocode suggestion for the moved pin, edits/keeps the human-readable Outlet address independently and saves.

**Expected:**

- moving the pin does not silently overwrite the structured Outlet address;
- reverse geocoding is presented as a suggestion that requires explicit adoption;
- the confirmed Outlet pin is the geographic authority for serviceability/Rider pickup;
- the saved Outlet address remains the Owner-confirmed human-readable address;
- refresh preserves both facts without recomputing one from the other.

### 67 — visual Delivery radius and test-address tool use the server's serviceability rule

**Start:** confirmed Outlet pin exists and Owner proposes a 5 km Delivery radius.

**Run:** Owner previews the radius and tests deterministic Customer pins inside the radius, exactly on the accepted boundary and outside it; Customer checkout later resolves the same pins.

**Expected:**

- the map displays the proposed radius around the confirmed Outlet pin without becoming decision authority itself;
- the Owner test tool and Customer serviceability route return the same deterministic inside/boundary/outside decisions for the same confirmed pins and policy version;
- geographic distance, not road-driving distance, polygons or a client-side approximation, is the Phase 2 rule;
- changing the visible radius preview alone does not affect customers until the Owner saves the server policy.

### 68 — changing Outlet geography affects future checkout but not admitted Orders

**Start:** `C1` has an admitted Delivery Order with frozen Customer address/serviceability/window facts under Outlet-pin/serviceability policy version 1.

**Run:** Owner changes the Delivery radius and separately moves the Outlet pin under a newer policy; `C1` refreshes the existing Order while a new checkout is attempted for the same Customer address.

**Expected:**

- `C1`'s admitted Order retains its original address/serviceability/window promise and remains fulfilable under that frozen state;
- new checkout is evaluated against the current Outlet pin/radius and may become unserviceable;
- saved Customer address is not deleted merely because current serviceability changed;
- no location change rewrites an admitted Order snapshot.

### 69 — Outlet-pin mutation is protected more strongly than an ordinary radius change

**Start:** `OWNER1` and `OP1` are active and `S1/O1` already has a confirmed Outlet pin/radius.

**Run:** `OP1` attempts radius and pin changes; `OWNER1` changes radius through explicit preview/confirmation; `OWNER1` then attempts to move the Outlet pin without and with the required fresh step-up proof.

**Expected:**

- Operator cannot mutate Outlet pin or Delivery radius;
- Owner can change the ordinary radius after explicit confirmation without an otherwise-unrequired fresh step-up;
- Outlet-pin move fails closed without the required fresh step-up and succeeds with valid protected proof;
- failed authorization/proof attempts cause no partial location/serviceability mutation;
- existing admitted Orders remain unchanged throughout.

### 70 — map/provider failure never falls back to guessed or typed coordinates

**Start:** exercise two independent stores: one already has a confirmed Outlet pin/radius; another is in first-time location setup with none. Google place/map/reverse-geocode provider becomes unavailable or returns malformed data.

**Run:** refresh the configured store and attempt first-time location activation for the unconfigured store.

**Expected:**

- configured store continues using its last confirmed server-owned Outlet pin/radius for serviceability;
- first-time activation fails visibly and remains incomplete until a confirmable location can be obtained;
- the UI does not reveal a raw latitude/longitude fallback and does not silently geocode postal text into an authoritative pin;
- provider failure does not mutate or clear an existing confirmed policy;
- retry can resume normal search/map/pin confirmation when provider service recovers.

### 71 — Sellable stock combines commitments, Fulfilled movements and discrepancies additively

**Start:** trusted source stock for `L1` is 20. Active Order-bound commitments total 3, unreconciled Fulfilled stock movements total 4, and unresolved Stock discrepancies total 2 for the same Store Listing.

**Run:** re-read customer Sellable stock/catalog availability and attempt an Order for the maximum currently safe quantity.

**Expected:**

- Sellable stock is exactly 11 (`20 - 3 - 4 - 2`), not a max/min/last-writer approximation of the overlays;
- quantity 11 may be admitted if every other checkout predicate passes;
- quantity 12 is rejected as insufficient Sellable stock;
- no overlay is silently discarded merely because another overlay type exists for the same Store Listing.

### 72 — recurring-import apply and Order admission race cannot lose a commitment

**Start:** trusted source stock for `L1` is 20 and a Customer has a current valid quote for quantity 5; no existing commitment for those five exists yet. A later complete trusted source snapshot also reports 20.

**Run:** race applying that recurring Import Snapshot against admitting the Customer Order.

**Expected:**

- after both operations settle, source stock reflects the accepted snapshot and the admitted Order has exactly one commitment of 5;
- Sellable stock is 15 regardless of which operation wins first;
- no interleaving loses the commitment, resurrects all 20 units, double-subtracts the five, or creates a partial Order/import state;
- replaying either operation preserves the same coherent result.

### 73 — COD collection is isolated per Delivery stop

**Start:** one Rider owns a two-stop run. Stop A owes ₹110 COD and stop B owes ₹80 COD; neither has collected cash yet.

**Run:** record exact ₹110 collection for stop A, then attempt to mark stop B Delivered before recording its own ₹80 collection; finally collect ₹80 for stop B and deliver it.

**Expected:**

- stop A's collected COD is attached only to stop A/its Order;
- stop B remains uncollected and cannot become Delivered because cash was collected for another stop in the same run;
- exact ₹80 collection for stop B satisfies only stop B;
- Operator/COD projections preserve the two independent obligations and collections without run-level cash leakage.

### 74 — pending Owner/workforce invitations can be resent and revoked safely

**Start:** one supermarket has a pending invitation that has not yet created a membership.

**Run:** authorized Pilot Control/Owner uses the supported resend path, then revokes the still-pending invitation and the recipient attempts acceptance afterward.

**Expected:**

- resend is available without creating a membership or duplicate workforce entry by itself;
- revocation leaves auditable invitation state and prevents later acceptance of the revoked outstanding invitation;
- failed acceptance after revocation creates no membership/session/capability;
- normal resend/revoke operations do not mutate store commerce facts.

### 75 — cart replacement idempotency is deterministic and does not double-advance version

**Start:** `C1` has cart version 1 and prepares one valid cart-replacement payload under idempotency key K.

**Run:** submit the same payload/key concurrently or replay it after a lost response; then submit a materially different cart-replacement payload using the same key.

**Expected:**

- identical same-key execution produces one authoritative resulting cart/version rather than applying the replacement twice;
- replay returns/joins that original result according to the public contract and does not advance the cart version again;
- materially different same-key reuse is rejected as idempotency-key conflict and does not change the cart;
- cart idempotency never creates an Order or stock commitment.

### 76 — verified Fulfilled-stock reconciliation and its replay survive restart

**Start:** trusted source stock originally 20; five units were Delivered and became an unreconciled Fulfilled stock movement. A later verified source observation/reconciliation proves source stock 15 already accounts for those five, so the movement has been retired exactly once and Sellable stock is 15.

**Run:** restart the production-pilot backend, re-read availability/reconciliation state through public seams, then replay the original verified reconciliation/idempotency request.

**Expected:**

- the Fulfilled stock movement remains retired after restart;
- Sellable stock remains 15 rather than falling to 10 or rising to 20;
- reconciliation replay resolves to the original durable outcome and cannot retire/subtract the same movement again;
- restart does not recreate an unreconciled movement from stale in-memory state.

## Cross-run invariants

Every implementation must preserve these invariants across the corpus:

1. **One commerce authority:** Customer, Operator, Picker and Rider projections are views of the same persisted Order and fulfilment state.
2. **No cart reservation:** cart state never reduces Sellable stock.
3. **Atomic admission:** Order, immutable snapshots, stock commitments, capacity and idempotency result succeed or fail together.
4. **No oversell:** active commitments and unreconciled Fulfilled stock movements never allow more quantity to be admitted than the safe Sellable stock derived from trusted source/corrections.
5. **No stock resurrection:** recurring source snapshots do not erase active commitments, unreconciled Fulfilled stock movements or unresolved Stock discrepancies; missing/unreturned physical goods do not become Sellable through a software-only cancellation/failure.
6. **Single ownership:** at most one Picker owns a Picker task and at most one Rider owns a released Delivery Run at a time.
7. **Run integrity:** one Order/stop belongs to at most one active Delivery Run; a released run is not silently rebuilt beneath its Rider.
8. **COD integrity:** collected COD is exact, explicit and applied once; Delivered does not imply cash collection by itself.
9. **Physical restock:** picked/failed-delivery goods increase Sellable stock only through an explicit verified restock path.
10. **Scope and role isolation:** supermarket scope and role capability checks fail closed without partial mutation.
11. **Restart durability:** production-pilot state needed to continue or explain an Order survives process restart.
12. **Customer ownership:** one Customer cannot read or mutate another Customer's private cart/Order state even inside the same supermarket scope.
13. **Snapshot immutability:** admitted Order line/money/address/window snapshots stay frozen except for explicit legal Order adjustments.
14. **Capacity integrity:** every admission/release path consumes or releases Delivery-window capacity exactly once and races choose one legal winner.
15. **Physical consumption:** successful delivery converts committed stock into a Fulfilled stock movement until explicit verified reconciliation; Delivered never makes stale source stock sellable again.
16. **Confirmed geography:** serviceability uses the Owner-confirmed Outlet pin and saved radius; provider suggestions, device location and map rendering never become independent commerce authority.
17. **Frozen serviceability promise:** later Outlet-address/pin/radius changes affect future admission only and never rewrite already admitted Order snapshots.

## Completion rule

Phase 2 is incomplete while any applicable Golden Run lacks an automated proof at the highest practical public seam, or while Golden Run 36 requires a shortcut unavailable to a real pilot supermarket employee/customer.

When implementation discovers a real behavior not represented here, add the smallest new Golden Run rather than broadening an existing run until it becomes ambiguous.
