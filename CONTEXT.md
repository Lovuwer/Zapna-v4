# Zapna Phase 1 Domain Language

Zapna Phase 1 supports multiple independent supermarket tenants. Every
supermarket has exactly one store/outlet and owns its commercial transaction.
Zapna supplies the software that coordinates onboarding, catalog, ordering,
fulfilment, delivery, payment status, and user-facing projections.

## Language

**Supermarket**:
One independent tenant, legal seller, inventory owner, invoice issuer,
refund-liability owner, and direct recipient of Razorpay or in-person funds. It
has exactly one outlet in Phase 1.
_Avoid_: Chain, marketplace seller, Zapna merchant

The canonical technical identifier for this supermarket aggregate is
`store_id`; there is no separate `supermarket_id` field. Tenant isolation uses
`tenant_id`, and the physical sole outlet uses `outlet_id`.

**Platform owner**:
The Zapna actor who activates, rejects, pauses, or closes a supermarket and
manages the global category taxonomy through protected `/v1/admin` APIs or a
private CLI using the same service.
_Avoid_: Supermarket owner, direct database administrator

**Owner**:
The supermarket actor who self-registers and controls only that supermarket's
outlet configuration and workforce membership.
_Avoid_: Platform admin, multi-store owner

**Operator**:
The supermarket actor who manages imports, stock corrections, orders, windows,
COD handoff confirmation, and operational exceptions for that supermarket.
_Avoid_: Support agent, finance admin

**Master category**:
A stable Zapna-owned level-one or level-two taxonomy identity shared by every
supermarket. An inactive category remains customer-visible as an empty
navigation entry but cannot receive new listings or mapping decisions.
_Avoid_: Store-created category, free-form Gemini category

**Resolved supermarket context**:
The zero-or-one active supermarket selected by Zapna from a versioned customer
address and strict serviceability facts. A caller cannot select a tenant through
a raw header.
_Avoid_: Client-chosen tenant

**Saved supermarket cart**:
The one active cart for a `(customer, supermarket)` pair. Changing address
activates the resolved supermarket's saved cart or an empty cart; it never
copies or combines lines across supermarkets.
_Avoid_: Global cart, mixed-store cart

**Picker**:
The supermarket worker who claims an eligible task, scans items, records a
positive integer `picked_weight_g` where needed, resolves shortage/substitution
policy, packs, and hands off. Actual weight does not reprice the order in this
milestone.
_Avoid_: Warehouse authority, price-adjustment actor

**Substitution permission**:
The checkout boolean that permits or forbids catalog-approved bounded
substitution. It is immutable for the order. No live customer approval is
required while picking.
_Avoid_: Picker-selected arbitrary product

**Rider**:
The supermarket worker who receives a Core-accepted assignment/route and records
pickup, tracking, POD, COD collection, delivery, failure, or return.
_Avoid_: FleetOps actor, third-party delivery authority

**FleetOps**:
The private, separately maintained logistics computation subsystem used for
assignment, capacity-aware grouping, VROOM routes, and tracking projections.
Its output is advisory until Zapna Core validates and persists a versioned fact.
_Avoid_: Order authority, public Fleetbase API

**Storefront listing**:
The canonical sellable identity for one fixed unit or fixed pack, with its own
price, stock, master-category reference, and publish state.
_Avoid_: Mapping suggestion, source row

**Fresh-produce import**:
A separate operator upload kind for store-defined produce SKUs and fixed-pack
stock that publishes through the same catalog and stock authorities as packaged
goods.
_Avoid_: Separate produce inventory

**Order-bound stock commitment**:
Stock deducted atomically when an order is admitted and released only by a legal
cancellation, payment expiry/failure, unavailable/refund, or verified recovery
transition.
_Avoid_: Cart reservation

**Delivery task**:
The Core-owned lifecycle aggregate released after packing. FleetOps may propose
assignment and route facts; it never mutates the task directly.
_Avoid_: FleetOps order

**Customer-visible status**:
A simple projection of canonical payment, order, fulfilment, and delivery state;
it is never an independent client state.
_Avoid_: Client-owned order state
