# Zapna Phase 1 Domain Language

Zapna Phase 1 is a one-outlet supermarket ordering system. The supermarket owns the commercial transaction; Zapna supplies the software that coordinates catalog, ordering, fulfilment, delivery, payment status, and customer-facing projections.

## Language

**Supermarket**:
The legal seller, inventory owner, invoice issuer, refund-liability owner, and direct recipient of Razorpay or in-person customer funds.
_Avoid_: Marketplace seller, Zapna merchant

**Zapna**:
The software orchestrator. Zapna never receives, holds, splits, settles, or pays out customer money in Phase 1.
_Avoid_: Seller of record, payment aggregator

**Owner**:
The supermarket actor who controls store configuration and workforce membership.
_Avoid_: Platform admin

**Operator**:
The supermarket actor who manages imports, stock corrections, orders, windows, COD records, and operational exceptions.
_Avoid_: Support agent, finance admin

**Picker**:
The supermarket worker who self-claims eligible orders and resolves each line as Picked or Unavailable.
_Avoid_: Warehouse operator

**Rider**:
The supermarket worker who self-claims packed delivery tasks and records pickup, collection, delivery, or failure.
_Avoid_: Third-party logistics provider

**Storefront listing**:
The canonical sellable identity for one fixed unit or fixed pack, with its own price and stock.
_Avoid_: Product variant as checkout identity

**Fresh-produce import**:
A separate operator upload template for store-defined produce SKUs and fixed-pack stock that publishes through the same canonical catalog and stock workflow as packaged goods.
_Avoid_: Separate produce inventory system

**Order-bound stock commitment**:
Stock deducted atomically when an order is created in Awaiting payment or COD/pay-at-pickup state and released only by a legal cancellation, payment expiry/failure, or verified recovery transition.
_Avoid_: Cart reservation

**Delivery window**:
An operator-configured two-hour scheduled-delivery interval with its own order-count capacity.
_Avoid_: Instant-delivery promise

**Pickup window**:
An operator-configured two-hour store-pickup interval with capacity independent from delivery capacity.
_Avoid_: Delivery slot

**Customer-visible status**:
A simple projection of canonical payment, order, fulfilment, and delivery state; it is never an independent state authority.
_Avoid_: Client order state
