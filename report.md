# Zapna V3 Single-Supermarket Vertical Slice Report

## Purpose

This report is a scope-reset document for copying the current `Zapna V3` folder and turning it into a focused one-supermarket pilot.

The new project is not trying to complete the whole Zapna platform first. The goal is to make one real supermarket usable online with a thin backend, the customer storefront, the picker app, the rider app, and a small operator surface.

The intended flow is:

```text
stock details upload
-> backend parsing and mapping
-> Gemini-assisted mapping suggestions
-> operator approval
-> Zapna catalog and stock go online
-> customer places order
-> picker prepares order
-> rider delivers order
```

Phase 2 adds:

```text
old POS adapter
-> read catalog, price, and stock snapshots
-> write completed or accepted Zapna orders back into the POS
```

This report intentionally excludes production-readiness gates, formal verification matrices, heavy safety programs, and broad platform compliance work. It is a pilot direction document, not a production-readiness packet.

## Main Decision

Build the copied folder as a one-supermarket operational pilot.

Keep the useful foundation already built:

- `V2-001` repo layout, app paths, CI/repo conventions where they are practical.
- `V2-004` Go API base, Postgres shape, tenant/outlet context, API envelope, idempotency habits.
- `V2-050` API versioning and generated clients.
- `V2-026` auth and permissions, trimmed to the roles the pilot needs.
- `V2-048` through plan 18 as enough feature-flag foundation for this pilot.

Do not wait for the entire original foundation stack before building the pilot. In this copied-folder project, the completed foundation is enough to start the vertical slice.

## What Changes From The Existing V2 Direction

The current V2 docs were leaning toward a cautious BYO ERP/catalog-first MVP where customer ordering, live payments, picker fulfillment, rider logistics, and POS writeback were deferred or heavily gated.

This copied-folder project deliberately changes that direction.

The new direction is:

- One named supermarket first.
- One catalog first.
- One backend first.
- Customer ordering included.
- Picker app included.
- Rider app included.
- Razorpay included as a small payment slice if prepaid orders are part of the pilot.
- POS writeback deferred to Phase 2, not part of the Phase 1 critical path.

The important guardrail is that this is not a generic marketplace, not a full ERP replacement, and not a connector platform. It is a focused operational pilot.

## Phase 1 Product

Phase 1 should prove that a supermarket can go online from its stock data and fulfill real customer orders through Zapna.

The minimum usable product contains:

- A stock upload flow for CSV/XLSX files.
- A backend import pipeline that creates staged rows.
- Gemini-assisted mapping suggestions for messy columns and item names.
- A simple operator review and publish screen.
- A published customer storefront.
- A cart and order flow.
- A small Razorpay payment path if prepaid is required.
- A picker app flow for picking and packing.
- A rider app flow for pickup and delivery.
- A simple operator order board.

The product should feel like a working local supermarket online, not like an infrastructure skeleton.

## Phase 1 Flow

### 1. Upload Stock Details

The supermarket uploads an existing stock sheet. It may contain:

- item code or SKU
- barcode or PLU
- item name
- brand
- category
- pack size
- unit of measure
- MRP
- selling price
- stock quantity
- tax hints
- active/inactive marker
- optional image references

The backend stores the upload and creates an import run. The first parser only needs to handle the supermarket's actual stock format plus common CSV/XLSX variations.

### 2. Parse Into Staging

The backend parses every row into a staging table. Staging rows preserve source evidence such as:

- original file name
- row number
- source column names
- raw values
- parser version
- source checksum
- parse errors

This makes the import understandable when the POS sheet has duplicate rows, strange abbreviations, or missing values.

### 3. Gemini Mapping

Gemini should help with mapping, not own the catalog.

Good uses of Gemini:

- suggest which source column means product name, price, stock, barcode, or unit
- normalize messy item names into cleaner display names
- suggest categories
- identify pack sizes such as `500 g`, `1 kg`, `750 ml`, or `10 pcs`
- flag suspicious rows for operator attention

Gemini must not directly publish catalog or stock changes. The backend stores Gemini output as suggestions, then the operator accepts, edits, or rejects them.

This is not a heavy safety system. It is basic product control. Without this step, one bad AI mapping can put the wrong prices or quantities online.

### 4. Approve And Publish

The operator sees a small review screen:

- rows accepted
- rows needing attention
- missing price
- missing stock
- duplicate item codes
- suspicious units
- category suggestions
- preview of storefront item name and price

After approval, the backend applies the import into Zapna's canonical catalog and stock tables. The storefront only reads published catalog and stock records.

### 5. Storefront Goes Online

The customer app or web storefront shows:

- categories
- product list
- search
- product detail
- price and MRP
- stock availability
- cart
- checkout
- order status

For one supermarket, multi-store discovery is unnecessary. The first customer experience can be a direct supermarket storefront link, QR, or deep link.

### 6. Customer Places Order

The backend creates an order with a snapshot of:

- customer
- delivery address or pickup mode
- item ids
- item names
- item codes
- quantities
- prices
- stock snapshot at order time
- payment mode

The order should not depend on the POS during checkout. Phase 1 checkout uses Zapna's published catalog and stock.

### 7. Razorpay Small Slice

Do not skip `V2-012` if prepaid ordering is part of the pilot. Rewrite it as a small Razorpay-only slice.

Phase 1 Razorpay scope:

- create Razorpay order
- return checkout details to the client
- verify Razorpay payment callback or webhook
- mark Zapna order as paid
- store Razorpay references
- release paid orders to fulfillment

Out of scope for Phase 1:

- Route
- settlements
- automated refunds
- wallet
- loyalty
- complex reconciliation
- multi-provider payment abstraction
- legacy payment-provider naming

If prepaid is not needed for the first operational run, use cash-on-delivery or manual payment and keep the Razorpay boundary ready.

### 8. Picker App

The picker app only needs the store-picking loop:

- view new or assigned orders
- accept an order
- see item list and quantities
- mark item picked
- mark item unavailable
- add a simple substitution note if the store allows it
- mark order packed
- hand off to rider

Do not build a full warehouse system. The picker app is a store-staff tool for this supermarket.

### 9. Rider App

The rider app only needs the delivery loop:

- view assigned or available delivery tasks
- accept delivery
- see pickup and customer address details
- hand off to map navigation
- mark picked up
- mark delivered
- mark failed with a simple reason

Do not build route optimization, batching, 3PL integrations, background-location complexity, or full logistics operations in Phase 1.

### 10. Operator Surface

The operator surface is the control room for the pilot:

- upload stock
- review mapping
- publish catalog
- view catalog status
- view incoming orders
- assign picker
- assign rider
- handle unavailable items
- see payment state
- see delivery state

This can be a small web admin surface. It does not need to become the full Zapna admin platform.

## Backend Shape

Yes, the backend can still be Go.

Use a small Go backend as the center of the pilot:

- Go HTTP API
- Postgres
- background jobs for import and mapping
- object/file storage for uploaded stock sheets
- Gemini integration behind a mapping service boundary
- Razorpay integration behind a payment service boundary
- generated API clients for the apps where practical

Keep it as a simple modular monolith. Do not split services before the pilot proves the flow.

Recommended backend modules:

| Module | Responsibility |
|---|---|
| Auth | customer, owner, operator, picker, rider sessions |
| Upload | stock file upload, file metadata, import run creation |
| Import | CSV/XLSX parsing, staging rows, parse errors |
| Mapping | deterministic mapping rules, Gemini suggestions, mapping profile |
| Catalog | products, categories, listings, prices, stock visibility |
| Orders | cart checkout, order snapshots, order lifecycle |
| Payments | small Razorpay payment attempt and verification flow |
| Fulfillment | picker tasks, pack state, rider assignment, delivery state |
| Operator | upload review, publish action, order board |
| POS Adapter | Phase 2 read snapshots and writeback commands |

## Core Data Model

The pilot can start with these core records:

| Record | Purpose |
|---|---|
| `store` | the one supermarket, still modeled explicitly |
| `outlet` | one outlet now, more later if needed |
| `user` | customer and staff identities |
| `staff_role` | owner, operator, picker, rider |
| `upload` | uploaded stock file metadata |
| `import_run` | one parsing/mapping/apply attempt |
| `import_row` | raw parsed source row |
| `mapping_profile` | approved source-column to Zapna-field mapping |
| `mapping_suggestion` | Gemini or deterministic suggestion |
| `product` | canonical product identity |
| `category` | storefront grouping |
| `listing` | store-visible item with price and status |
| `stock_snapshot` | current online stock quantity/freshness |
| `cart` | optional persisted customer cart |
| `order` | committed customer order |
| `order_item` | frozen item, quantity, and price snapshot |
| `payment_attempt` | Razorpay or manual payment attempt |
| `picker_task` | picking work for an order |
| `picker_task_item` | per-item pick state |
| `delivery_task` | rider delivery work |
| `status_event` | simple internal timeline for orders/imports |
| `pos_snapshot` | Phase 2 source data pulled from POS |
| `pos_writeback_job` | Phase 2 command to mirror an order into POS |

Even though this is one supermarket, keep `store_id` and `outlet_id` in the schema. That future-proofs the backend without forcing a multi-tenant platform build right now.

## Simple Order Lifecycle

Use a small state machine:

```text
draft
-> payment_pending
-> paid
-> ready_for_picking
-> picking
-> packed
-> out_for_delivery
-> delivered
```

Simple exception states:

```text
payment_failed
cancelled
unable_to_fulfill
delivery_failed
```

For cash-on-delivery or manual payment:

```text
draft
-> payment_skipped
-> ready_for_picking
```

The backend owns state transitions. The apps request transitions, but they do not invent their own order state.

## How The Existing Foundation Helps

The foundation already completed is enough for this pilot because it gives the agents and engineers a stable base.

| Foundation | How it helps this pilot |
|---|---|
| `V2-001` | Keeps repo layout and app paths stable, so agents know where backend and apps live. |
| `V2-004` | Gives the Go API, Postgres, tenant/outlet context, API envelope, and mutation patterns needed by upload, catalog, orders, and payments. |
| `V2-050` | Makes API changes easier for the customer, picker, rider, and operator clients because the contract is explicit. |
| `V2-026` | Gives enough auth and permissions to separate owner, operator, picker, rider, and customer actions. |
| `V2-048` | Gives kill switches and feature gates for import, Gemini mapping, publish, ordering, Razorpay, picker, rider, and POS writeback. Plans through 18 are enough for the pilot. |

You do not need full `V2-051`, full `V2-052`, or full `V2-023` before this pilot. Their useful ideas can be pulled in as small local records and simple operational notes.

## Spec Salvage Map

### Keep Mostly As Is

| Spec | How to use it |
|---|---|
| `V2-001` | Keep repo layout, canonical app paths, release scripts that are already useful, and shared conventions. Do not let it expand into product-domain work. |
| `V2-004` | Keep the Go backend base, Postgres access, API envelope, idempotency habits, and tenant/outlet context. |
| `V2-050` | Keep `/v1`, OpenAPI, and generated clients so the apps can move quickly without guessing API shapes. |
| `V2-026` | Keep auth and permission structure, but trim to pilot roles and actions. |
| `V2-035` | Keep the key invariant: Gemini proposes mappings; approved backend/operator decisions publish data. |
| `V2-032` | Keep the idea that POS/ERP source files provide evidence for imports, while Zapna becomes the online source after approval. |
| `V2-033` | Keep CSV/XLSX/manual upload staging and source lineage. This is the first adapter. |

### Salvage And Rewrite Smaller

| Spec | Pilot rewrite |
|---|---|
| `V2-048` | Use simple default-off flags and kill switches. Defer A/B experiments and large observability work. |
| `V2-029` | Rewrite as stock sheet upload plus optional product images. Keep size/type handling and import state; avoid broad document-upload scope. |
| `V2-024` | Rewrite as one-store catalog, categories, listings, price, and stock. Keep `outlet_id` for future use. |
| `V2-025` | Rewrite as import validate, preview, approve, and apply. Keep deterministic apply and rollback of last import if practical. |
| `V2-010` | Rewrite as direct customer storefront for one supermarket: browse, search, cart, order, status. |
| `V2-013` | Rewrite as operator surface for stock upload, mapping review, catalog publish, and order board. |
| `V2-030` | Merge useful admin ideas into `V2-013`; do not build a full admin platform. |
| `V2-017` | Use only the supermarket setup wizard idea: profile, upload, map, publish. |
| `V2-037` | Use only the onboarding checklist idea for the single store. |
| `V2-014` | Rewrite as simple serviceability: store address, delivery radius, pincode, or manual delivery area. |
| `V2-003` | Rewrite as a simple order lifecycle. Do not build the full reservation saga first. |
| `V2-012` | Rewrite as Razorpay-only payment: create order, verify payment, mark paid. |
| `V2-016` | Rewrite as a thin picker app for assigned orders, item pick state, packing, and handoff. |
| `V2-015` | Rewrite as a thin rider app for delivery assignment, pickup, navigation handoff, and delivered/failed status. |
| `V2-028` | Rewrite as simple delivery assignment and status. Defer dispatch optimization. |
| `V2-011` | Use only minimal OTP/order-status/support notification stubs if needed. |
| `V2-018` | Start with Postgres search. Add Meilisearch later only if catalog search feels weak. |
| `V2-036` | Use later for report-only stock reconciliation between POS snapshots and Zapna online stock. |
| `V2-057` | Use later for manual stock adjustment and spot count tools. |
| `V2-051` | Do not implement the full event schema registry now. Use tiny job/status events inside import, order, picker, rider, and POS writeback flows. |
| `V2-052` | Do not implement the full retention matrix now. Keep simple internal history for imports, mapping decisions, orders, and writeback attempts. |
| `V2-065` | Rewrite in Phase 2 as generic old POS adapter/writeback, unless the actual POS is Tally. |
| `V2-034` | Keep only as future local-agent reference if live POS access requires a local bridge. |

### Defer Or Skip

| Spec | Decision |
|---|---|
| `V2-002` | Skip bridge/POSNext direction for this pilot. |
| `V2-005` | Defer realtime infrastructure; polling is enough at first. |
| `V2-006` | Defer full observability. |
| `V2-007` | Defer broad platform infra. |
| `V2-008` | Skip POSNext runtime scaffold. |
| `V2-019` | Skip 3PL provider integration. |
| `V2-020` | Skip standalone Mailgun scope. |
| `V2-021` | Defer broad support workflows. |
| `V2-022` | Defer full marketplace policy. |
| `V2-023` | Do not use as a blocker for this pilot. Keep only launch notes if useful. |
| `V2-027` | Defer formal DPDP export/erasure workflows. |
| `V2-031` | Skip ONDC. |
| `V2-038` | Defer returns, RTO, and refund exception automation. |
| `V2-039` | Defer promotions and coupons. |
| `V2-040` | Defer GST invoice automation. Keep imported tax hints only. |
| `V2-041` | Defer advanced operational controls. |
| `V2-043` | Defer broad analytics. |
| `V2-044` | Skip wallet. |
| `V2-045` | Skip subscriptions. |
| `V2-046` | Defer restricted-SKU full enforcement unless the supermarket actually sells restricted categories. |
| `V2-047` | Defer reorder analytics. |
| `V2-049` | Keep only Gemini spend caps if already convenient; defer provider-cost platform. |
| `V2-053` | Defer formal privacy workflows. |
| `V2-054` | Defer disaster-recovery program. |
| `V2-055` | Defer broad release governance. |
| `V2-056` | Defer GST/rate migration automation. |
| `V2-058` | Skip tipping. |
| `V2-059` | Defer full substitution policy platform; allow only manual pilot substitution notes. |
| `V2-060` | Skip surge or dynamic delivery pricing. |
| `V2-061` | Defer complex store operations. |
| `V2-062` | Defer advanced catalog moderation. |
| `V2-063` | Skip cold-chain or overnight staging unless the pilot store specifically needs it. |

## Recommended Phase 1 Build Order

This is the smallest useful order for the copied-folder pilot:

1. Backend domain model for store, outlet, catalog, stock, import, order, fulfillment, and payment attempt.
2. Upload and parser for the supermarket's actual stock sheet format.
3. Mapping profile and Gemini suggestion boundary.
4. Operator upload review and publish flow.
5. Customer storefront catalog, product detail, cart, and order creation.
6. Razorpay small slice or manual payment mode.
7. Picker task flow.
8. Rider delivery task flow.
9. Operator order board.
10. Phase 1 polish for the one-store demo.

The first build should stay vertical. Do not finish every admin feature before a customer can place an order.

## Parallel Agent Split For Phase 1

Agents can work in parallel once the data model and API naming are agreed.

| Agent lane | Scope |
|---|---|
| Backend import agent | upload, parser, import runs, staging rows |
| Mapping agent | mapping profile, Gemini service boundary, suggestion storage |
| Catalog agent | product, category, listing, stock publish APIs |
| Customer app agent | storefront, search/browse, cart, order status |
| Order/payment agent | order lifecycle, Razorpay small slice, payment state |
| Picker app agent | picker task list, item states, packed transition |
| Rider app agent | delivery task list, pickup, delivered/failed transition |
| Operator app agent | upload review, publish, order board |
| POS adapter agent | Phase 2 read/writeback design and later implementation |

The main coordination point is the API contract. If the Go backend publishes stable OpenAPI early, the app agents can move fast without guessing.

## Thought Experiments

### Messy Stock Sheet

A supermarket uploads an Excel sheet with duplicate item names, mixed languages, missing barcodes, stale quantities, and columns named `Rate`, `Bal`, and `ItemDesc`.

Pilot answer:

- parse every row into staging
- let deterministic rules and Gemini suggest mappings
- show unclear rows to the operator
- publish only accepted rows
- keep rejected rows out of the storefront

### Gemini Maps A Product Wrong

Gemini maps `Dove 100g` to the wrong unit, category, or duplicate SKU.

Pilot answer:

- Gemini suggestions stay editable
- operator approval creates the mapping profile
- approved profile is reused on the next upload
- staff can correct and republish before customers see the bad item

### Stock Says Four Units, Customer Orders Five

The online stock has only four units left, but the customer tries to order five.

Pilot answer:

- the backend caps or rejects the cart line
- order uses Zapna's current stock snapshot
- the POS is not queried during checkout

### Item Missing After Payment

Customer pays, but the picker cannot find one item.

Pilot answer:

- picker marks the item unavailable
- operator contacts customer or chooses a simple store-approved fallback
- full automatic refunds and substitutions are deferred
- the order record remains the Zapna source of truth

### Substitution Is Needed

Picker cannot find `Amul Taaza 500ml` and wants to offer `Amul Gold 500ml`.

Pilot answer:

- allow a manual substitution note only if the store approves this workflow
- do not claim full substitution automation
- keep price-difference handling manual in the first pilot

### Rider Is Unavailable

No rider accepts the delivery, or the assigned rider cannot go.

Pilot answer:

- operator manually reassigns
- store can call the rider or customer
- store pickup remains a fallback if the pilot supports it
- no route optimization or dispatch engine is required

### Razorpay Payment Arrives Late

The customer completes payment, but the client callback is delayed or the webhook arrives later.

Pilot answer:

- store a payment attempt
- match Razorpay references to the Zapna order
- release fulfillment only when the backend marks the order paid
- handle edge cases manually during the pilot

### POS Writeback Fails In Phase 2

Zapna order succeeds, but the old POS rejects the writeback.

Pilot answer:

- Zapna remains the online order record
- writeback job becomes failed or manual reconciliation required
- store staff handle the POS-side correction
- do not mutate the paid Zapna order to satisfy the POS

## Phase 2 POS Adapter

Phase 2 should connect to the old POS source without turning Zapna into a generic ERP connector platform.

The target is one supermarket, one known POS installation, one outlet, and one approved dialect.

### Adapter Boundary

Build one `old_pos_pilot_adapter` with two lanes.

| Lane | Direction | Purpose |
|---|---|---|
| Source snapshot | POS to Zapna | read catalog, price, and stock evidence into staging |
| Order mirror | Zapna to POS | write committed Zapna orders into the POS |

The POS is evidence for import and reconciliation. It is not checkout authority for the customer flow.

Zapna remains authoritative for:

- online catalog after publish
- online stock after publish
- cart and order state
- price snapshot
- payment state
- picker state
- rider state

The POS remains the store's in-store operating tool.

### Phase 2 Contracts

Keep adapter contracts small and versioned.

`OldPosSourceSnapshotV1`:

- `store_id`
- `outlet_id`
- `adapter_id`
- `dialect_id`
- `source_snapshot_id`
- `source_generated_at`
- `parser_version`
- `checksum`
- row counts

`OldPosItemRowV1`:

- POS item code
- barcode or PLU
- display name
- pack size
- unit of measure
- MRP
- selling price
- tax hints
- active/inactive state
- optional stock quantity

`OldPosStockRowV1`:

- POS item code
- stock quantity
- warehouse or counter if available
- source timestamp
- freshness metadata

`OldPosOrderWriteCommandV1`:

- Zapna order id
- outlet id
- deterministic command id
- line items
- quantities
- frozen prices
- payment mode summary
- safe customer/order reference

`OldPosOrderWriteResultV1`:

- command id
- state
- POS receipt or voucher reference
- safe error code
- timestamps
- retry count

Possible writeback states:

```text
pending
sent
succeeded
retryable_failed
terminal_failed
unknown
manual_reconciliation_required
```

### Phase 2 Flow

Recommended Phase 2 flow:

1. POS snapshot is pulled or uploaded.
2. Snapshot enters the same staging and mapping system as Phase 1 uploads.
3. Operator or deterministic rules approve changes into Zapna.
4. Customer checkout continues to use Zapna data only.
5. After an order is accepted, paid, or delivered, Zapna creates one writeback job.
6. Adapter writes the order into the POS.
7. Result is stored against the Zapna order.
8. Failures become manual reconciliation tasks.

The writeback trigger must be chosen based on how the store uses its POS:

| Trigger | When to use |
|---|---|
| After payment captured | useful when POS must know every paid order immediately |
| After operator accepts | useful when staff want to confirm the order before POS entry |
| After delivery | useful when POS should record only completed sales |

For the first pilot, operator-accepted or delivered writeback is usually simpler than payment-time writeback.

### Phase 2 Conflicts

Handle conflicts boringly:

- duplicate writeback uses the same deterministic command id
- timeout after POS success becomes `unknown`
- POS stock drift creates a reconciliation task, not a paid-order mutation
- POS rejects item code and the order goes to manual reconciliation
- POS-side bill edits do not automatically cancel Zapna orders
- partial POS writes become manual reconciliation

### Phase 2 Non-Goals

Do not build:

- generic connector marketplace
- ERPNext/Frappe/POSNext runtime scaffold
- public POS HTTP endpoint
- live POS lookup during cart, payment, delivery quote, or rider assignment
- generic BYO ERP writeback
- arbitrary script execution against the POS
- POS-driven payment or refund authority
- background sync that silently mutates Zapna canonical records

The Phase 2 win is modest and valuable: one POS read lane, one order writeback lane, deterministic references, and manual reconciliation when the old POS disagrees.

## Contradictions Resolved

This report intentionally resolves the main contradictions in the old docs:

| Old direction | New copied-folder direction |
|---|---|
| Picker and rider apps deferred | Include thin picker and rider apps now. |
| Online ordering deferred | Include a small order lifecycle now. |
| Razorpay gated | Include a small Razorpay slice if prepaid orders are required. |
| POS writeback deferred or closed | Reopen only as Phase 2 for this one POS. |
| Gemini mapping proposal-only | Keep this rule. Gemini does not publish directly. |
| Full production readiness required | Not part of this pilot report. |
| Multi-store platform direction | One supermarket first. |

There is no contradiction if the copied-folder project is treated as a deliberate pilot fork of the current V2 direction.

## What To Understand Before Starting

The important mental model is:

Zapna should own the online customer experience once catalog data is published. The old POS helps feed data into Zapna and later receives mirrored orders, but it should not sit inside the customer checkout path.

Gemini is useful because supermarket stock sheets are messy. It should reduce mapping labor, not become the source of truth.

The apps are not optional in this pilot. The point is to prove that the customer, picker, rider, and operator loop works together.

The backend is basic, but not disposable. If the backend owns clean order state, payment state, mapping profiles, and catalog publish state, future agents can add bigger features without rewriting the pilot.

Razorpay should be small and real. Do not reintroduce old payment-provider naming into active implementation.

Manual fallback is acceptable in this pilot. It is better to ship a clear staff-handled fallback than to pretend the first slice has solved every payment, refund, inventory, and logistics edge case.

## Final Recommended Scope

For the copied `Zapna V3` folder, start with this exact product slice:

```text
One supermarket
One Go backend
One operator upload/review surface
One customer storefront
One picker app
One rider app
CSV/XLSX stock import
Gemini-assisted mapping
Published catalog and stock
Customer order
Small Razorpay or manual payment mode
Picker pack flow
Rider delivery flow
Phase 2 old POS adapter and order writeback
```

Everything else should be treated as reference material, future scope, or intentionally deferred platform work.
