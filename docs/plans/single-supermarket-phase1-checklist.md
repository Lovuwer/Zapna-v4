# Single-Supermarket Phase 1 Pilot Checklist

## Planning Packet

This checklist is coordinated by `docs/plans/single-supermarket-v3-reset/`.
Where older lean-MVP docs conflict with this reset, this checklist and the reset
packet win.

## Scope

- Pilot one named supermarket with one outlet modeled explicitly.
- Use one Go backend with Postgres as the center of the flow.
- Provide one operator upload/review surface, one customer storefront, one picker app, and one rider app.
- Support CSV/XLSX stock import, staged parsing, Gemini-assisted mapping suggestions, operator approval, and published catalog/stock.
- Support customer browse, cart, order creation, order status, picker packing, rider delivery, and an operator order board.
- Include either a small Razorpay payment path or a manual payment mode for the first operational run.
- Keep POS read/writeback adapter work in Phase 2.
- Preserve the long-term customer, picker, and rider app product specs. Phase 1 implements thin slices inside those app specs, not reduced app visions.
- Treat `V2-001`, `V2-004`, `V2-050`, and `V2-026` as completed foundations to consume, not product specs to shrink. V2-048 is partial/non-default and is not a Phase 1 dependency.

## Spec Rewrite Disposition

- Rewrite/merge stock import to publish from `V2-029`, `V2-033`, `V2-035`, `V2-024`, `V2-025`, with `V2-032` as a guardrail reference.
- Rewrite order and payment from `V2-003` and the Razorpay `V2-012`; retire active PhonePe scope.
- Rewrite the operator control room from `V2-013` plus only useful pieces of `V2-030`.
- Preserve `V2-010`, `V2-015`, and `V2-016` long-term app vision, then add Phase 1 customer/picker/rider slices.
- Rewrite serviceability and delivery assignment from `V2-014` and reduced `V2-028`.
- Rewrite minimal notifications and Postgres-first search from `V2-011` and `V2-018`.
- Keep `V2-036`, `V2-057`, `V2-034`, and `V2-065` out of Phase 1 execution unless a later accepted Phase 2 scope reopens them.

## Checklist

- Define the Phase 1 backend domain model for store, outlet, user roles, upload, import run, import row, mapping profile, mapping suggestion, product, category, listing, stock snapshot, cart, order, payment attempt, picker task, delivery task, and status event.
- Implement upload creation for the supermarket stock sheet and store file metadata, checksum, parser version, and import run state.
- Parse the supermarket's actual CSV/XLSX stock format into staging rows while preserving source row numbers, source columns, raw values, and parse errors.
- Add deterministic mapping rules and a Gemini mapping service boundary that stores suggestions without publishing them.
- Build the operator review flow for accepted rows, rows needing attention, missing price, missing stock, duplicates, suspicious units, categories, and storefront preview.
- Apply only operator-approved rows into canonical catalog, listing, price, and stock records.
- Publish a direct one-store customer storefront with categories, search or browse, product detail, price, MRP, stock availability, cart, checkout, and order status.
- Create orders from Zapna's published catalog and stock with frozen item, quantity, price, stock, customer, address or pickup, and payment snapshots.
- Implement the selected payment mode: Razorpay order creation and verification if prepaid is needed, or manual/cash payment state if prepaid is not needed.
- Release eligible orders into fulfillment only after the backend reaches the correct paid or payment-skipped state.
- Build the picker flow for assigned orders, item quantities, picked state, unavailable state, optional manual substitution note, packed state, and rider handoff.
- Build the rider flow for delivery task acceptance, pickup details, customer address details, map handoff, picked-up state, delivered state, and failed reason.
- Build the operator order board for incoming orders, picker assignment, rider assignment, unavailable items, payment state, and delivery state.
- Keep the first build vertical: prove stock upload through delivered order before expanding admin depth.

## Deferred

- POS adapter source snapshots and order writeback.
- Generic connector marketplace or BYO ERP platform behavior.
- ERPNext, Frappe, or POSNext runtime scaffold.
- Route optimization, batching, third-party logistics integrations, and background-location complexity.
- Automated refunds, wallet, loyalty, settlement automation, complex reconciliation, and multi-provider payment abstraction.
- Full substitution automation, price-difference automation, returns, RTO, promotions, coupons, GST invoice automation, and advanced analytics.
- Broad production-readiness gates, formal verification matrices, heavy safety programs, and platform compliance workflows.
- Realtime infrastructure, full observability program, broad disaster recovery program, and broad release governance.

## Verification Evidence To Collect

- Import evidence: sample stock file name, checksum, parser version, row counts, parse error counts, and staged-row review screenshots or logs.
- Mapping evidence: deterministic mapping output, Gemini suggestion records, operator edits, accepted rows, rejected rows, and approved mapping profile.
- Publish evidence: catalog/listing/stock records created from approved rows and storefront visibility after publish.
- Ordering evidence: customer storefront browse, cart, checkout, order creation, and immutable order item/price/stock snapshots.
- Payment evidence: Razorpay references and backend verification result when prepaid is used, or manual payment state transition when prepaid is not used.
- Fulfillment evidence: picker assignment, picked/unavailable item states, packed transition, rider assignment, picked-up transition, delivered or failed transition.
- Operator evidence: upload review, publish action, order board state, picker assignment, rider assignment, and handling of unavailable items.
- Deferral evidence: POS writeback, advanced logistics, automated refunds, and broader platform features remain outside Phase 1 execution.
