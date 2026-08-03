spec_id: V2-068
title: Server Cart, Checkout Quote, And Atomic Order Admission
contract_status: approved_direction_pending_implementation
production_enablement_status: BLOCKED_PENDING_IMPLEMENTATION_VERIFICATION_AND_INDEPENDENT_REVIEW
amendment_status: accepted_by_project_owner_2026-08-03
amendment_base_commit: 6a1b5f77b6225a72f0aca30583aa4c2a610f2a24
updated_at: 2026-08-03

# V2-068: Server Cart, Checkout Quote, And Atomic Order Admission

## Status And Purpose

V2-068 is the deep `orderroot` module between published catalog facts and the
V2-003 order lifecycle. It owns the server cart, current checkout quote, and
every transaction that creates or mutates an order root.

The multi-supermarket, substitution-choice, and positive picked-weight
amendments are accepted product direction pending implementation. Publishing
this specification does not authorize implementation without a ready capsule
or make the slice production ready.

Atomic Order Admission either commits the order, every line's stock
commitment, and one delivery/pickup booking, or commits nothing. There is no
checkout stock-hold session and no separate capacity-hold subsystem.

## Phase 1 Scope

- One authenticated customer's active cart for each resolved supermarket and
  its sole outlet.
- Online-only cart and checkout mutations with idempotency and expected version.
- Backend totals from current selling price, optional MRP, configured minimum
  order subtotal, one delivery fee, and one free-delivery subtotal threshold.
- Delivery and optional store-pickup quote modes.
- Payment eligibility for `razorpay`, `cod`, and `pay_at_pickup`.
- A current, expiring quote with typed blockers and no client-trusted totals.
- One `admit_order` command that atomically:
  - locks and revalidates the quote and customer context;
  - revalidates catalog, price, stock, serviceability, payment mode, and window;
  - creates the V2-003 order and frozen item/price/address/window snapshots;
  - commits every stock line;
  - consumes exactly one V2-071 delivery or pickup capacity unit; and
  - consumes the cart/quote.
- Exact-once stock/window release for legal unpaid expiry, pre-pick
  cancellation, or all-lines-unavailable cancellation.
- Reorder into a fresh current cart, never a copy of the old quote.

## Out Of Scope

- Temporary stock/capacity holds before order creation, hold confirmation,
  hold reapers, offline cart/checkout mutations, guest carts, variable-weight
  pricing/scale tolerance, coupons, bank offers, membership, wallet, loyalty, tips, handling
  fees, surge pricing, stored payment instruments, PhonePe, POS/ERP lookup or
  writeback, automatic reconciliation, or multi-outlet routing.
- Razorpay execution/verification (V2-012), invoice issuance (V2-040), catalog
  publishing (V2-024/V2-025), and window configuration (V2-071).

## Deep Order-Root Module

The `orderroot` module exposes one interface:

- read/mutate/reconcile the active cart;
- produce a current checkout quote;
- admit an order;
- apply one legal V2-003 order fact, including expiry, cancellation, picker line
  resolution, payment fact, and fulfilment fact; and
- read the resulting order and available actions.
- apply one approved V2-057 `PhysicalCountDecision` through the same stock
  account lock/transaction authority.
- apply one V2-028 `ReturnedStockDisposition` after an immutable terminal
  return fact, through that same stock-account transaction authority.

HTTP routes, generated clients, apps, jobs, and other domains cannot reach cart,
quote, stock-account, commitment, window-counter, or order repositories
directly. The interface never accepts or returns a database transaction,
repository, query object, or lock token.

The `orderroot` implementation starts the tenant-scoped Postgres transaction,
executes all order, quote, capacity, stock, idempotency-result, and outbox writes
behind that interface, and alone commits or rolls it back. V2-003 and V2-071
supply lifecycle and capacity rules; they do not expose caller-transaction
commands. Atomic composition never uses internal HTTP or provider calls.

## Dependencies And Authority

| Spec | Contract |
|---|---|
| V2-003 | Supplies order construction and owns all post-admission legal order states. |
| V2-004 | Postgres transactions, RLS, idempotency, request IDs, audit, problems, and the separately accepted/merged dedicated migration authority required by Plan 03's all-existing-snapshot backfill. |
| V2-012 | Executes/validates Razorpay only after an `awaiting_payment` order exists. |
| V2-014 | Supplies the authoritative delivery serviceability decision. |
| V2-024/V2-025 | Supply canonical published listings, prices, imported stock base, and rebase input. |
| V2-026 | Customer ownership and operator recovery capabilities. |
| V2-039 | Supplies operator-configured minimum, delivery fee, and free-delivery threshold only. |
| V2-050 | `/v1`, OpenAPI, and generated clients. |
| V2-067 | Supplies authenticated customer, selected address, and receiver snapshot. |
| V2-071 | Supplies advisory windows and deterministic capacity eligibility/release rules; V2-068 privately performs booking/counter writes. |

## Accepted All-Tenant Backfill Contract

Plan 03 must create exactly one `listing_stock_account` for every existing
scoped V2-024 `stock_snapshot`, including snapshots from at least two tenants.
`stock_snapshot` remains the sole source for this bootstrap. The backfill does
not create a tenant registry, infer tenants from another table, or introduce a
second stock authority.

The V2-004 dedicated migration authority prerequisite is accepted and merged on
the audited baseline. A current V2-068 plan must inspect the actual migration
bytes and applied-state evidence before choosing a migration: rewrite nothing
that has been applied or accepted, and use a fresh collision-free forward
migration when immutability requires it. Historical owner/router ceremony is
not a remaining implementation blocker.

The migration uses only the merged V2-004 deployment interface. Ordinary Goose
DDL runs as the non-login, non-bypass object owner. The exact all-tenant fill
runs only inside the authenticated deployment migrator's bounded block: lock
the forced-RLS source, grant temporary exact source/target table privileges,
switch locally to the migrator, insert deterministically, require inserted and
final target parity with the complete source, restore the owner, revoke the
temporary privileges, and install continuous account coverage before the same
transaction and source lock complete. Search path is pinned, RLS stays enabled
and forced, and the transaction proves `READ COMMITTED` before the source scan
so a publisher that commits while the migration waits is visible after the
lock. A non-default isolation level, role, parity, trigger, or revocation
failure rolls back the DDL, ACLs, rows, trigger, and Goose version.

The continuous-coverage trigger is a narrow security-invoker `AFTER INSERT`
trigger on `stock_snapshot`. It executes with the publishing caller's tenant
authority and target RLS/ACLs, creates only a zero/unknown/version-one account,
and does not read provenance, rebase stock, or grant cross-tenant authority.
Plan 07's later stock-rebase behavior must preserve or replace this coverage
with equivalent same-transaction proof.

The real consumer test must use the V2-004 dedicated PostgreSQL 16.8 allocator
and exact admin/migrator/runtime credential separation. It seeds tenant A and
tenant B only through distinct tenant-scoped runtime helpers, proves an
unscoped seed fails, proves tenant context expires at commit, and then applies
the migration through the owner-switching runner. It must also prove source
publish races in both lock orders, rollback/retry, runner serialization,
temporary-grant cleanup, missing/cross-tenant denial, and unchanged
`stock_snapshot` owner, ACLs, policies, `relrowsecurity`, and
`relforcerowsecurity`. A hostile non-default-isolation case must fail before
grants or source access, and the publisher-first case must commit while the
migration waits and still appear in the post-lock source and target key sets.

Reserved migration `202607200068` may receive a final-source edit in a new
commit only after a fresh ref/worktree scan and an authoritative release and
environment audit prove it is absent from the accepted trunk and unapplied in
every persistent, shared, or deployable database. Local candidate ancestry or
a disposable cached test database is not application evidence. If the
migration has been accepted or applied anywhere authoritative, its existing
bytes are immutable and V2-068 must reserve a fresh collision-free forward
repair.

The integration-harness correction is separate from production semantics:
fixtures use tenant-scoped helpers, while replacing
`sha256.New().Sum(nil)` with explicit `sha256.Sum256(nil)` is clarity only. Both
express the same valid 32-byte SHA-256 digest and merely ensure the duplicate
cart case reaches `customer_cart_one_active_idx`; the change grants no
migration authority.

V2-068 does not own the database roles, privileged credentials, deployment
authentication policy, global tenant registry, or a maintenance route,
function, service, or SDK. It never gives runtime bypass, disables RLS, weakens
tenant policies, or uses a one-tenant fixture as all-tenant evidence.

## Commercial And Quote Rules

- All money is integer paise; floats are forbidden.
- The supermarket sets selling price and may supply MRP. Produce MRP may be
  absent.
- `minimum_order_subtotal_paise > 0`.
- `free_delivery_subtotal_threshold_paise >=
  minimum_order_subtotal_paise`.
- Delivery fee is zero when current line subtotal meets the threshold;
  otherwise the configured delivery fee applies.
- Pickup has no delivery fee.
- Minimum-order and free-delivery decisions freeze at successful order
  admission. Picker shortages never add a fee or cancel remaining available
  lines.
- The quote is a proposal, not a stock or window hold.
- If any commercial fact changes before `admit_order`, admission stops and
  returns a refreshed quote. The customer is never charged a changed amount.
- Accepted orders are immutable; changes require eligible cancellation and a
  fresh order.

The quote returns:

- quote id/version/expiry and cart/context versions;
- frozen line names, packs, quantities, selling prices, optional MRP, and
  subtotal in paise;
- minimum-order status;
- delivery fee and free-delivery threshold/progress in paise;
- final payable total in paise;
- fulfilment mode plus selected V2-071 slot id/version;
- serviceability snapshot for delivery;
- eligible payment modes and safe disabled reasons; and
- typed blockers/refetch requirements.

### Single-Use Quote And Idempotency

- `checkout_quote` records nullable `consumed_at` and `consumed_order_id`.
- `admit_order` locks the quote and accepts it only once. The successful
  transaction sets both fields and creates exactly that referenced order.
- Replay of the same V2-004 idempotency key and request fingerprint returns the
  stored success. Reuse of that same key with a different fingerprint fails
  under the V2-004 idempotency-key conflict before quote evaluation. A different
  valid idempotency key attempting the consumed quote returns
  `checkout.quote_consumed` and creates nothing.
- The successful response is completed through the existing V2-004
  transaction-aware idempotency operation inside the same transaction as the
  order, quote consumption, stock commitments, and window booking. The HTTP
  adapter emits success only after commit.
- If the transaction rolls back, neither the order nor a completed success
  result exists. An ambiguous client outcome is resolved by replaying the same
  idempotency key; it never creates a second order.

## Stock Account And Commitment Model

V2-024 remains the customer-visible current stock projection. V2-068 maintains
the transactional account:

```text
available_to_sell = max(
  0,
  imported_on_hand
  - active_unfulfilled_commitments
  - fulfilled_consumption_after_source_observed_at
)
```

Rules:

- Every Phase 1 cart, quote, commitment, release, and consumption quantity is a
  whole fixed-pack count encoded with the implemented V2-024 fixed-scale
  representation as `N.000`. Non-`.000` quantities are rejected before locks;
  arithmetic uses the existing exact quantity representation and never floats.
- Admission locks stock accounts in ascending `listing_id`.
- Every required line commits or no order exists.
- Approved import apply and admission use the same account/snapshot lock.
- Imports carry active commitments and post-observation consumption forward.
- A lower import clamps availability to zero and records recovery; it never
  silently cancels an accepted order.
- Picker `Picked` consumes the corresponding commitment once.
- Picker `Unavailable` releases that line once and sets its online availability
  to zero pending operator review.
- `ApplyPhysicalCountDecision` locks the listing stock account, requires a
  unique approved V2-057 decision and exact expected version, and treats the
  count as a current physical on-hand observation. It preserves active
  commitments, resets post-observation fulfilled consumption to zero, and sets
  `available_to_sell = counted_on_hand - active_unfulfilled_commitments`.
  A count below active commitments fails without mutation. The same transaction
  appends the decision ledger and updates only V2-024's quantity/state/version
  projection; source import lineage remains immutable.
- `ApplyReturnedStockDisposition(ReturnedStockDisposition)` accepts a
  server-built data-only command containing `decision_id`, immutable V2-028
  `return_fact_id`, tenant/outlet/order/task IDs, actor/request IDs, and lines
  `{order_line_id, listing_id, returned_quantity, disposition,
  expected_stock_version}`. `returned_quantity` uses the same whole fixed-pack
  `N.000` representation and must equal the immutable picked-and-returned
  quantity; the operator never supplies or edits it. `disposition` is exactly
  `restock_sellable` or `discard`.
- The command verifies that the V2-028 task is terminal `returned`, the return
  fact and order/listing bindings match, and every returned line is decided
  once. It locks stock accounts in ascending `listing_id`. `restock_sellable`
  adds the verified returned quantity to current on-hand and the V2-024
  projection; `discard` records the decision without increasing stock. It
  preserves commitments, consumption, import lineage, and all unrelated
  listings.
- The V2-004 idempotency result, unique return-disposition ledger, stock
  account, and V2-024 projection update commit together. Matching replay returns
  the stored result; conflicting decision/key reuse or any stale version rolls
  back everything. The response contains `decision_id`, `return_fact_id`, and
  per-line prior/new stock/projection versions plus resulting
  `available_to_sell`. Stable failures are
  `returned_stock.return_not_terminal`, `returned_stock.binding_mismatch`,
  `returned_stock.quantity_mismatch`, `returned_stock.version_stale`,
  `returned_stock.already_decided`, and `idempotency.key_reuse`.

## Global Lock And Transaction Contract

All create/release commands preserve:

```text
V2-004 idempotency record
-> quote or existing order root
-> fulfilment window slot
-> listing stock accounts in ascending listing_id
-> order, booking, and commitment child rows
```

The `orderroot` implementation owns this lock order and transaction. It
rechecks server time and every expected version after locks are held. No
Razorpay, Google, messaging, or internal HTTP call occurs inside it.

## Core Data Model

| Record | Purpose |
|---|---|
| `customer_cart` / `customer_cart_line` | Authenticated customer cart with listing targets and expected versions. |
| `checkout_quote` / `checkout_quote_line` | Current immutable proposal, commercial/context/window versions, blockers, and expiry. |
| `listing_stock_account` | Imported base, observation provenance, commitments, consumption, availability, and version. |
| `stock_commitment_group` / `stock_commitment` | One admitted order's all-line commitments and terminal line states. |
| `stock_consumption_ledger` | Unique append-only fulfilled line fact. |
| `stock_overcommitment_exception` | Import/base conflict requiring operator review. |

## HTTP Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/customer/cart` | Read authoritative cart. |
| `PUT` | `/v1/customer/cart/lines/{listing_id}` | Set target quantity; zero removes. |
| `POST` | `/v1/customer/cart/reconcile` | Revalidate current listing/price/stock/context facts. |
| `POST` | `/v1/customer/checkout/preview` | Produce/replay a current quote. |
| `GET` | `/v1/customer/checkout/payment-methods?quote_id=` | Return eligible Razorpay/COD/pay-at-pickup modes. |
| `POST` | `/v1/customer/orders` | V2-003 adapter invoking `admit_order`; requires current quote, slot, mode, idempotency, and expected versions. |

There are no public checkout-session, stock-hold, or capacity-hold mutation
routes.

Stable problems include:

```text
cart.revision_conflict
cart.listing_not_addable
cart.quantity_capped
cart.reconcile_required
checkout.quote_stale
checkout.quote_expired
checkout.quote_consumed
checkout.minimum_not_met
checkout.unserviceable
checkout.payment_mode_unavailable
checkout.stock_changed
fulfilment_window.full
fulfilment_window.cutoff_passed
stock.commitment_conflict
stock.rebase_overcommitted
stock.physical_count_below_commitments
stock.physical_count_decision_stale
stock.physical_count_decision_replayed
```

## Failure And Recovery

- Razorpay admission creates `awaiting_payment`; its initial expiry is 10
  minutes. Expiry changes order state and releases all stock/window facts once.
- COD and pay-at-pickup admission enter fulfilment without Razorpay.
- Customer cancellation is legal only before the first line becomes `Picked`;
  accepted cancellation releases every unconsumed commitment and the window in
  the same transaction.
- All-lines-unavailable cancels the order and releases the window. Partial
  unavailable lines do not recalculate delivery eligibility.
- Database failure rolls back order, stock, window, and quote consumption.
- Unknown payment state never releases stock merely because the app disconnects.
  V2-012 reconciliation resolves verified provider facts.
- No offline mutation queue exists; a failed network request must be retried
  online with the same idempotency key.

## Guards

| Guard | Default | Effect |
|---|---|---|
| `commerce.cart.enabled` | off | Enables cart reads/mutations. |
| `commerce.checkout_preview.enabled` | off | Enables quote creation. |
| `commerce.order_admission.enabled` | off | Enables atomic order admission. |
| `commerce.cod.enabled` | off | Enables delivery COD eligibility. |
| `commerce.pay_at_pickup.enabled` | off | Enables store pickup payment-at-handoff. |
| `commerce.razorpay.enabled` | off | Enables Razorpay quote/admission after V2-012 evidence. |

Disabling admission never blocks exact-once expiry/cancellation release,
consumption, payment reconciliation, reads, audit, or recovery.

## Verification Evidence Required

- RLS, idempotency, expected-version, and cross-customer cart/order tests.
- Single-use quote and atomic successful-idempotency-completion tests, including
  concurrent different-key admission and ambiguous-response replay.
- Integer-paise tests for minimum, threshold equality, delivery fee, pickup fee,
  and shortage behavior.
- Fixed-pack tests proving `N.000` admission and rejection of fractional
  cart/order quantities without changing V2-024 storage.
- Concurrent last-unit and last-window-capacity tests proving one winner and no
  partial order.
- Import-versus-admission and create-versus-release tests using the global lock
  order.
- Quote invalidation tests for price, stock, address, serviceability, payment,
  fulfilment mode, slot, and cutoff changes.
- Ten-minute Razorpay expiry, COD/pay-at-pickup, first-Picked cancellation gate,
  unavailable-line release, and all-unavailable tests.
- OpenAPI/generated-client tests proving no public hold routes.
- Fresh dedicated-database evidence proving one zero/unknown stock account per
  existing `stock_snapshot` across at least two tenants, source-write fencing,
  bounded migrator role switching, exact parity, rollback/retry, and unchanged
  forced-RLS source security.
- Physical-count tests proving exact expected-version locking, below-commitment
  denial, one applied decision, ambiguous replay, compensating correction,
  projection parity, and immutable import provenance.

## Parallel Worktree Contract

- The V2-068 integration worktree alone owns order/cart/quote/commitment files,
  new cross-domain transaction migrations, and wiring to the V2-003 and V2-071
  rule modules.
- V2-003 and V2-071 may finish their rule modules independently against stable
  data-only facts and fixtures. V2-068 wires them only after their contracts are
  merged; no worktree imports code from another unmerged branch.
- Catalog work remains on the implemented V2-024/V2-025 fixed-scale contract.
  V2-068 adds no catalog migration and uses canonical `N.000` fixtures for
  fixed-pack orders.
- Exact file paths and migration identifiers must be reserved in the
  implementation plan so concurrent worktrees have disjoint ownership.

## Definition Of Done

- One deep `orderroot` interface owns cart, quote, admission, and every
  transaction that mutates an admitted order root.
- No caller coordinates a transaction across order, stock, or window modules.
- Quote consumption and the stored successful idempotency result commit with
  the order or all roll back.
- Order, every stock line, and exactly one delivery/pickup booking commit or
  roll back together.
- Pricing/minimum/fee decisions use integer paise and current backend facts.
- No temporary hold/reaper, offline cart/checkout mutation, promotion, wallet,
  POS/ERP authority, or parallel commerce module is introduced.
- Implementation planning must revalidate current V2-004 migration authority
  and merged dependency contracts rather than preserve historical blockers.

## Foundation Usage Evidence

- Owning product/spec slice: V2-068 cart, quote, and Atomic Order Admission.
- Foundation owners: V2-004 runtime/RLS/idempotency, V2-026 capabilities,
  V2-050 OpenAPI/generated clients, and V2-001 release evidence.
- Existing V2-003, V2-024/V2-025, and V2-071 seams are extended.
- Forbidden/deferred: V2-048, PhonePe, live POS/ERP, automatic reconciliation,
  promotions, wallet, multi-outlet, and hold infrastructure.
- New foundation introduced: No.

## V2-074 Multi-Supermarket Cart Amendment

The active cart key is `(customer_id, store_id)` and references exactly
one outlet. A customer may have one active cart per supermarket, never one
global cart containing lines from multiple supermarkets. Cart, quote, order,
stock, window, and serviceability revalidation all bind the resolved tenant,
store, and outlet context from V2-067; caller-supplied identifiers cannot
change that scope.

An address/context switch does not transfer or delete cart lines. It makes the
previous supermarket cart unavailable in the new context and invalidates its
quote. Returning to that supermarket restores the saved cart only through the
existing reconcile command, which reports removed/unavailable/changed lines
instead of silently accepting stale product, category, price, stock, or
serviceability facts.

Admission rejects paused/closed supermarkets, stale context, stale taxonomy or
serviceability versions, and cross-tenant listing IDs. `substitution_allowed`
is a required checkout boolean, omitted legacy input fails safe as false, and
the accepted value is immutable on the admitted order. When fulfillment supplies a
picked-weight fact, `picked_weight_g` must be a strictly positive integer and is recorded
on the line/order evidence; it never changes the quoted price and has no
tolerance, target-band, repricing, refund, or payment-adjustment behavior.

Implementation is pending. Exact E2E evidence must prove two-supermarket cart
independence, address-switch preservation/restoration without line copying,
strict boundary denial, concurrent last-unit admission, atomic rollback,
idempotent replay/conflict, forced-RLS denial, both substitution choices,
PII-safe observability, and V2-050 OpenAPI/generated-client completion receipt.
