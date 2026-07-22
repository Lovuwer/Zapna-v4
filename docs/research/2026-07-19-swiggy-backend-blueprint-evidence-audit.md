# Swiggy Backend Blueprint Evidence Audit for Zapna Phase 1

Research date: 2026-07-19

## Verdict

The clean-room blueprint is a strong **quick-commerce design proposal**, but it
is not evidence of how Swiggy Instamart's backend works. Its own evidence model
mostly says this correctly: Sections 1 and 5-17 are recommended design unless
explicitly labelled otherwise.

The first-party evidence supports product and operating behaviours such as
address-aware assortment, durable carts/orders, multi-store and partial-success
checkout in the public MCP channel, pick/pack scan checkpoints, capacity-aware
delivery promises, rider allocation/tracking, refunds, partner remittance, and
support remedies. It does **not** establish Swiggy's databases, service
boundaries, queues, schemas, transaction model, reservation timing, state
machines, provider integrations, or consistency mechanisms.

For Zapna, the reusable part is the correctness discipline: backend authority,
integer paise, immutable accepted snapshots, atomic all-line stock commitment,
idempotency, verified webhooks, explicit state transitions, durable recovery,
and projections that never override canonical state. The large operating model
must not be copied into the one-supermarket pilot.

## Sources and method

Primary supplied sources:

- `C:/Users/Joel/Downloads/New RE/docs/recovery/backend-reconstruction/clean-room-backend-blueprint.md`
- `C:/Users/Joel/Downloads/New RE/docs/recovery/backend-reconstruction/public-evidence.md`

Zapna scope authorities:

- `docs/specs/00-phase1-workflow-map.md`
- `docs/agent-guides/v2-foundation-spec-usage.md`
- `docs/plans/single-supermarket-v3-reset/01-spec-rewrite-map.md`
- `docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md`
- `docs/specs/V2-003-reservation-saga.md`
- `docs/specs/V2-014-mapmyindia-geocoding-osrm-routing-and-polygon-editor.md`
- `docs/specs/V2-028-express-delivery-and-scheduled-delivery.md`

I compared each important blueprint claim with the ledger's cited observation
and its stated boundary. I also spot-checked the current first-party
[MCP checkout contract](https://mcp.swiggy.com/builders/docs/reference/instamart/checkout/),
[whole-cart update contract](https://mcp.swiggy.com/builders/docs/reference/instamart/update_cart/),
and [grocery recipe](https://mcp.swiggy.com/builders/docs/build/recipes/order-groceries/).
Those current pages confirm both the observable behaviours and the ledger's
warning that MCP semantics are channel-specific. Notably, the recipe calls
checkout non-idempotent, while the blueprint recommends idempotency for New RE.

## Claim audit

| Blueprint claim | Evidence verdict | Audit |
| --- | --- | --- |
| Instamart has unified, standalone, and conversational customer surfaces. | **Directly evidenced** | First-party announcements establish the surfaces. They do not establish a shared API, gateway, identity service, or deployment. |
| Search and purchasable assortment depend on address/store context. | **Directly evidenced behaviour; implementation unknown** | MCP search is address-aware and returns variants; filings show location-dependent assortment reach. A location-to-offer decision is a sound minimum inference. Store scoring, indexes, caches, and freshness remain unknown. |
| Persistent cart, order history, order detail, and tracking exist. | **Directly evidenced behaviour** | Public MCP exposes these capabilities. Durable recoverable commerce state is a strong minimum inference; canonical tables, retention, and source-of-truth ownership are not evidenced. |
| Cart mutation is optimistic and reconciled. | **Not established by the public ledger** | This comes from local/recovered-client evidence cited by the blueprint, not the first-party public ledger. The public MCP instead replaces the complete desired cart. Neither contract proves native or internal concurrency control. |
| Checkout can split a cart into store orders and partially succeed. | **Directly evidenced for MCP only** | Current MCP checkout documentation says this expressly. It must not define Zapna's native single-supermarket checkout semantics. |
| Checkout is idempotent or Swiggy uses duplicate-order prevention. | **Not evidenced; current MCP is contrary evidence for that channel** | The grocery recipe tells callers to inspect order history after a 5xx because checkout is non-idempotent. Durable idempotency is still the right Zapna design, but it is not a recovered Swiggy fact. |
| Stock is reserved at checkout under row locks and expires while payment is pending. | **Speculative reconstruction / recommended design** | The ledger expressly lists reservation timing, expiry, ATP, oversell prevention, and reconciliation as unknown. The SQL algorithm is defensible engineering, not Swiggy evidence. |
| Pickers use guided scan, pack, slot, and handoff checkpoints. | **Directly evidenced, historically** | A 2023 first-party picker account describes these steps. Current UI, exact states, inventory posting, substitutions, and exception recovery are not established. |
| Picking requires a product/barcode/location master. | **Plausible inference, too specific as phrased** | The observed flow requires an evaluable mapping between item, scan code, and pick location. It need not be one "master" or any particular schema. |
| Rider allocation, routing/batching, live tracking, and operational rider tools exist. | **Directly evidenced at capability level** | Filings and app listings establish capabilities. Algorithms, acceptance, reassignment, location rates, proof, offline sync, and current rider UI remain unknown. Some cited cash-handling/UI evidence is historical or platform-wide. |
| Delivery promise/serviceability reacts to rider supply and operating capacity. | **Directly evidenced at operating-policy level** | FY2026 material reports increased promises and throttling during shortages. Triggers, automation, capacity equations, and store-selection logic remain unknown. |
| Support can take text/photo evidence and grant refund/replacement remedies. | **Directly evidenced behaviour** | The prospectus establishes channels and remedies. Ticket schema, permissions, refund thresholds, fraud rules, and audit design are unknown. |
| Payments, refunds, retained fees, and partner remittance require traceable financial state. | **Strong inference** | Collection/remittance and refund obligations are directly described. Reconciliable records are necessary; a double-entry journal, payout schema, gateway flow, and settlement implementation are not evidenced. |
| Swiggy uses microservices, a BFF, PostgreSQL, Redis, an event bus, outbox/inbox, workers, or a specific search engine. | **Unsupported as a Swiggy claim** | The ledger explicitly identifies all internal topology, storage, queue, protocol, schema, and consistency choices as evidence gaps. The blueprint correctly labels these as New RE recommendations. |
| A modular monolith plus workers is the right launch architecture. | **Independent recommendation; strong fit for Zapna** | This follows from early scale and operational simplicity, not from Swiggy evidence. It aligns with V2-004's existing Go API, Postgres, idempotency, worker, and webhook foundation. |
| Universal Product + Variant + StoreListing is required. | **Plausible future design, not evidenced or required for Zapna launch** | Public evidence proves regional/store assortment variation, not a hybrid schema. Zapna V2-024 intentionally uses a lean one-store published model and defers global catalogue deduplication. |
| PostGIS polygons, road ETA, capacity buckets, and dynamic store selection belong in launch. | **Recommended design beyond Zapna Phase 1** | Public sources prove location/capacity effects, not these mechanisms. V2-014 deliberately uses pincode, optional radius, and/or manual serviceable areas; routing/polygon infrastructure is out of launch scope. |
| Exact API routes, data entities, background jobs, event envelopes, SLOs, and dashboards reconstruct Instamart. | **Speculative/recommended contracts** | They are a coherent possible implementation, not recoverable Swiggy facts. Zapna must extend V2-004/V2-026/V2-050 contracts rather than adopt parallel route, auth, client, event, or audit foundations. |

## Evidence-label corrections

The blueprint and ledger are careful overall, but these statements should be
tightened before anyone uses them as spec authority:

1. Blueprint Section 3.1 says picker devices show "packing instructions." The
   cited 2023 first-party picker story supports product/rack guidance, scans,
   photography, billing, bag-slot placement, QR scan, and handoff, but not that
   specific packing-instruction claim. It needs separate recovered-client
   evidence or should be removed.
2. The rider row combines current capability-level filing evidence with a 2019
   general Swiggy rider-app article. Demand-area UI, navigation, and cash
   surfaces from that article must be labelled historical/general-platform, not
   current Instamart behaviour.
3. The shareholder letters prove location-dependent catalogue reach and that
   larger stores can carry broader assortments. "Reachable store/location"
   mapping is a reasonable inference, not a directly exposed store-selection
   rule.
4. "Dedicated state/tooling," "multiple clients can share commerce
   capabilities," "stricter checkout revalidation," and "immutable audit
   history" are recommended correctness conclusions. The sources establish
   behaviours that need coordination and traceability, not those exact
   mechanisms.
5. The ledger says MCP checkout requires explicit confirmation of cart, total,
   payment, and address. More precisely, the current page **instructs agents**
   to obtain and present that confirmation. The tool parameters themselves are
   `addressId` and an optional `paymentMethod`; the documentation does not prove
   a server-enforced confirmation field.
6. Blueprint Sections 5-17 are globally labelled Recommended Design, but they
   also contain time-sensitive legal, regulatory, and external technical facts.
   Those individual facts still need dated primary citations and launch-time
   re-verification.

The reproducibility quality is highest for dated regulatory/investor PDFs.
Mutable MCP, app-listing, policy, and corporate web pages have URL and access
date but no archived snapshot or content hash. Before a proposition becomes a
frozen spec dependency, preserve a lawful snapshot/hash and a page/section
pinpoint.

## What Zapna should learn and reuse now

1. **Keep one authority per fact.** V2-024 owns published listing/price/current
   stock projection; V2-068 owns server cart, quote, stock account, and atomic
   order-bound commitments; V2-003 owns order state; V2-028 owns delivery state.
2. **Treat browse/search/UI as projections.** Revalidate canonical listing,
   price, stock, selected-address version, serviceability, and payment
   eligibility at order admission.
3. **Keep money and accepted commerce facts durable.** Integer paise,
   immutable order/quote snapshots, stable reason codes, and compensating
   corrections are useful regardless of scale.
4. **Make retries safe at Zapna's trust boundaries.** Reuse V2-004 idempotency,
   worker, webhook, RLS, and request-context patterns. Verify Razorpay events
   before changing payment/order state.
5. **Commit the whole order or none of it.** V2-068's deterministic lock order,
   all-line order-bound commitment, exact-once release/consume, and atomic
   coordination with V2-025 imports are the Phase 1 answer to the last-unit
   race.
6. **Model uncertainty honestly.** Timeouts and delayed providers need
   checking/pending/recovery states; the UI must not fabricate failure,
   payment, stock, or delivery authority.
7. **Keep external effects after durable state.** Notifications, provider calls,
   analytics, and projections must be replay-safe and must not determine
   whether a commerce transaction committed.
8. **Use simple operational controls.** A manual operator recovery path and
   explicit failure reasons are more valuable in the pilot than automated
   optimization.

## What Zapna should not copy into Phase 1

- Do not copy the blueprint's pre-order/checkout-session reservation and
  payment-pending hold saga. V2-068 explicitly chooses an expiring quote with
  **no stock hold**, then atomically creates the V2-003 order and order-bound
  commitments.
- Do not add global catalogue matching, marketplace tenancy, merchant
  onboarding, payouts, settlements, full double-entry finance, or
  seller-of-record machinery unless Zapna's actual legal model requires it.
- Do not add live POS/ERP adapters, Tally writeback, automatic reconciliation,
  or let imported/POS data become checkout authority.
- Do not add multi-store checkout or partial-success semantics to the
  one-supermarket pilot merely because MCP exposes them.
- Do not add PostGIS polygons, route optimization, dynamic store selection,
  automated capacity throttling, rider offer pools, batching, or ML dispatch.
  V2-014 and V2-028 intentionally specify simpler launch behaviour.
- Do not add Meilisearch/Typesense, Kafka, a generic event platform, separate
  microservices, or high-volume realtime infrastructure before measured need.
- Do not add full picker offline scanning, substitutions, weighted-item
  settlement, live rider maps, COD custody, or proof workflows unless their
  additive specs are explicitly selected for the named rollout.
- Do not create parallel API envelopes, auth/RBAC, audit, route registry,
  generated clients, flags, or release systems. Extend V2-004, V2-026, V2-050,
  and V2-001.

## Spec changes justified by this audit

The audit does not justify replacing Zapna's current architecture with the
blueprint. Most launch-core lessons already have owners:

| Lesson | Existing Zapna owner | Action |
| --- | --- | --- |
| Persistent server cart and authoritative quote | V2-068 | Preserve; make the UI consume it. |
| Atomic last-unit/order commitment | V2-068 + V2-003 | Preserve; do not replace with a pre-payment reservation saga. |
| Published listing/price/stock authority | V2-024 + V2-025 | Preserve. |
| Address/context and bootstrap | V2-067 | Preserve; bind UI address selection to backend versioned context. |
| Serviceability recheck | V2-014 | Preserve the simple Phase 1 rule; do not import blueprint polygons/routing. |
| Payment verification and uncertain outcome recovery | V2-012 + V2-003 | Tighten only where a concrete Razorpay/manual-payment gap is found. |
| Manual delivery assignment | V2-028 | Preserve; do not import rider offer/batching design. |
| Postgres-first search | V2-018 | Preserve. |
| Backend-owned app state and generated clients | V2-010 + V2-050 | Preserve; remove local authority from the UI implementation. |

Potential amendments should therefore be driven by the UI audit and explicit
rollout choices, not by an attempt to reproduce the whole blueprint.

## Decisions to ask the product owner

1. For the pilot, is Zapna the seller of record, is the supermarket the seller,
   or is this legally still undecided? This controls tax/invoice/payment scope,
   but should not trigger a marketplace platform by default.
2. Should initial checkout support manual payment only, Razorpay only, or both?
3. Do you confirm V2-068's **quote without stock hold, then atomic order-bound
   commitment** model, rather than the blueprint's payment-pending reservation?
4. Is the launch exactly one supermarket and one fulfilment outlet, even if the
   UI visually resembles a multi-store product?
5. Which serviceability level is launch scope: pincode/manual/radius only,
   customer-confirmed map pin, or scheduled-window capacity?
6. Which bill components are real at launch: delivery fee, handling fee,
   taxes, free-delivery threshold, tip, promotion, membership? Unsupported
   lines should be hidden or disabled, not calculated locally.
7. What happens when a picker cannot fulfil a line in the pilot: cancel line,
   cancel order, operator phones customer, or enable the explicit substitution
   spec?
8. Is manual rider assignment and status-only tracking acceptable, or should a
   named rollout include live rider location/proof-of-delivery?
9. What is the smallest support remedy required at launch: contact/handoff,
   issue record, manual refund request, or automated refund?
10. Which rich Instamart-like surfaces are launch-critical versus visually
    present but safely disabled until their owning specs are implemented?

## Final conclusion

Learn from Swiggy's observable **operating constraints**, not an imagined copy
of its backend. The blueprint is most valuable as a catalogue of failure modes
and later-stage capabilities. Zapna's accepted one-supermarket specifications
already choose the leaner architecture: one existing backend foundation,
Postgres authority, generated contracts, a server cart/quote, atomic
order-bound stock commitments, Razorpay/manual payment, manual delivery, and
Postgres-first search. Keep that boundary and import only lessons that close a
demonstrable correctness or UI-contract gap.
