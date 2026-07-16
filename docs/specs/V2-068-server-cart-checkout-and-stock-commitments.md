spec_id: V2-068
title: Server Cart, Checkout Quote, And Order-Bound Stock Commitments
contract_status: approved_direction_pending_implementation
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_enablement_status: BLOCKED_PENDING_IMPLEMENTATION_VERIFICATION_AND_INDEPENDENT_REVIEW
updated_at: 2026-07-13

# V2-068: Server Cart, Checkout Quote, And Order-Bound Stock Commitments

## Status And Purpose

V2-068 owns the missing commerce boundary between the V2-024 published catalog
and V2-003 order creation. It provides one server-owned cart, expiring checkout
quotes, backend payment-mode eligibility, and order-bound stock commitments.

V2-024 remains canonical listing, price, and current stock-snapshot read
authority. V2-025 supplies approved imported-on-hand inputs. V2-068 does not
modify the completed V2-024 product model; it adds transactional stock-account
and commerce facts that reference canonical `listing_id`/snapshot versions.

## Launch-Core Scope

- One active cart per customer/storefront context.
- Add, update, decrement, remove, and reconcile listing-based cart lines.
- Expected-version conflict handling and idempotent mutation replay.
- Backend totals using integer paise, current V2-024 price/MRP, configured
  delivery fee/free-delivery threshold, and no client-trusted total.
- V2-014 serviceability validation using the V2-067 selected-address snapshot.
- Expiring checkout quote with explicit blocking reasons and allowed
  `manual`/`razorpay` payment modes.
- Atomic V2-003 order creation plus order-bound stock commitment.
- Exact-once commitment release for unpaid expiry/failure and eligible
  cancellation.
- Deterministic coordination with V2-025 stock-import apply.

## Rich-Commerce Follow-On Scope

- V2-039 promotion/coupon pricing adjustments enter the quote through a typed
  pricing result; V2-068 remains quote authority.
- V2-071 scheduled-window selection and capacity hold enter the quote through a
  typed slot result.
- V2-059 substitution preference may be frozen per cart/order line.
- V2-045 recurring order intents create a fresh cart/quote cycle and never copy
  old price, stock, serviceability, slot, promotion, or tax authority.

## Out Of Scope

- A pre-order stock-hold session, full reservation saga, offline checkout,
  client-calculated totals, live POS lookup, POS/ERP writeback, automatic stock
  reconciliation, multi-outlet cart routing, wallet, loyalty, stored payment
  instruments, PhonePe, or payment verification.
- Promotion/coupon rules owned by V2-039, tax invoice issuance owned by V2-040,
  scheduled capacity owned by V2-071, and payment execution owned by V2-012.
- Product variants as a new sellable identity. Every cart line uses a V2-024
  `listing_id`; V2-069 variant groups are presentation relationships only.

## Dependencies And Foundation

| Dependency | Use |
|---|---|
| V2-004 | Transaction, row locking, RLS, idempotency, worker and API patterns. |
| V2-024 | Published listing, MRP, selling price, orderability, and canonical current `stock_snapshot.quantity_available` read projection. |
| V2-025 | Approved observed stock-base input and atomic in-transaction rebase integration. |
| V2-003 | Order creation/state and cancellation facts. |
| V2-012 Razorpay | Prepaid attempt eligibility and verified payment facts. |
| V2-014 | Serviceability decision snapshot. |
| V2-026 | Customer ownership and staff recovery capabilities. |
| V2-050 | `/v1`, OpenAPI, generated clients and compatibility. |
| V2-067 | Customer profile, selected address and storefront context version. |

Implementation/merge order is explicit and independently reviewable:

1. merge the V2-068 stock-account schema/domain core after completed V2-024,
   with all entry guards off;
2. merge V2-025's in-transaction rebase integration and prove projection parity;
3. merge V2-003 order/create/release/consume integration and concurrency proof;
4. enable V2-068 cart/quote routes only after V2-067 and generated-client
   contracts are present.

V2-068 therefore uses one persistent worktree with two sequential delivery
tranches, not one long-lived PR that is partially merged. Tranche A uses
`codex/v2-068-stock-core`. After it merges, the same worktree starts Tranche B
from the accepted integration base on `codex/v2-068-checkout`. V2-025 and
V2-003 own their caller-side integrations in their own worktrees between those
tranches. The V2-068 tranches never run concurrently or modify the same files
from competing branches.

Later V2-039/V2-071/V2-059 integrations remain separate additive worktrees and
must preserve the shared transaction/lock contract.

## Module Design

The `commercecommitments` module presents one interface: mutate/read the active
cart, produce a checkout quote, commit all order stock, and apply a typed stock
fact (`rebase`, `release`, `consume`, or `substitute`). Customer HTTP handlers
are adapters for cart and quote operations. V2-003 and V2-025 call the same
interface in-process for atomic commands; they never reach repositories or a
parallel internal HTTP route.

Postgres is local-substitutable and owns the transaction/lock implementation.
V2-014, V2-039, and V2-071 are owned-module dependencies behind typed ports
only for non-atomic composition; atomic quote/order work uses in-process seams
and the single global lock order. Cart, quote, stock-account, commitment, and
ledger helpers are private implementation details, not seams or caller
interfaces. Tests cross the module interface and assert complete transactions,
availability, replay, recovery, and durable facts under concurrency.

## Commerce Authority Invariants

- A client may request a target cart quantity, but only the backend response
  changes canonical cart state.
- Cart lines reference `listing_id`; product, search result, variant group,
  upload row, AI suggestion, and client cache are never checkout identities.
- All money is integer paise. Percentage adjustments use integer basis points
  and deterministic allocation; floats are forbidden.
- Checkout re-reads current published listing, price, visibility, orderability,
  V2-024 stock snapshot, V2-068 stock account, selected-address version,
  serviceability, and enabled payment modes.
- A quote is a bounded proposal, not an order or stock hold.
- V2-003 order creation and all required V2-068 stock commitments commit in one
  database transaction. Partial commitment cannot create an order.
- Stock rows are locked in deterministic ascending `listing_id` order to avoid
  deadlocks. Concurrency losers receive a current cart/stock conflict response.

Cross-domain V2-003 create/cancel commands use one global relative lock order:
the current quote or existing order root, then V2-071 delivery-window slot,
then V2-039 promotion-budget rows in ascending promotion id, then V2-068 stock
account plus V2-024 snapshot pairs in ascending `listing_id`, then their child
hold/redemption/commitment rows. A command touching only a subset preserves
that relative order. No provider call or internal HTTP request occurs while
these locks are held.

## Stock Account, Commitment, And Rebase Model

V2-024 remains unchanged: its `stock_snapshot` and `quantity_available` are the
canonical current online stock read projection. V2-068 does not reinterpret
that field as an imported base. Instead, V2-068 adds a transactional
`listing_stock_account` beside the V2-024 row. V2-025 supplies an approved
versioned `imported_on_hand` input with an attested `source_observed_at`, and
the account derives:

```text
available_to_sell = max(
  0,
  imported_on_hand
  - active_unfulfilled_commitments
  - fulfilled_consumption_after_source_observed_at
)
```

Rules:

- V2-025 invokes an in-process V2-068 rebase domain command inside the same
  database transaction as catalog apply. The command stores the imported base,
  calculates availability, records exceptions, and updates the existing
  V2-024 `quantity_available`, `stock_state`, source reference, and version as
  one customer-visible commit. It is not an internal HTTP handoff.
- Order commit, release, and consumption update the stock account and the
  V2-024 current read projection in the same transaction. A version mismatch
  fails closed; neither side is silently treated as newer authority.
- Active commitments are carried across every import rebase.
- Consumption completed after the source file's `source_observed_at` is carried
  so an older file cannot reintroduce already consumed stock.
- Consumption completed at or before an attested `source_observed_at` is treated
  as reflected in the new imported on-hand base. Missing, ambiguous, inferred,
  or normalized later than server receipt cannot use this assumption and is
  blocked by V2-025; verified offset evidence may only produce a conservative
  instant no later than receipt.
- V2-025 apply and V2-068 order commitment lock the same account/snapshot pairs
  using the same deterministic order.
- If a new import produces negative derived availability, available-to-sell is
  clamped to zero and a `stock_overcommitment_exception` is created. Existing
  paid or active orders are never silently cancelled.
- Import apply never deletes commitment or consumption ledger rows.

## Core Data Model

| Record | Purpose |
|---|---|
| `customer_cart` | Customer/store/outlet/context binding, state, version and timestamps. |
| `customer_cart_line` | Listing, target quantity, observed listing/stock versions, optional substitution preference. |
| `checkout_quote` | Cart/address/context versions, immutable totals, serviceability, payment modes, blockers and expiry. |
| `checkout_quote_line` | Frozen line price/MRP/quantity and typed adjustment allocation. |
| `listing_stock_account` | Listing, V2-024 snapshot id/version, imported-on-hand base, attested observation provenance/time, derived available-to-sell, and account version. |
| `stock_commitment_group` | One order-bound all-line aggregate whose release/consume command participates in the V2-003 transaction. |
| `stock_commitment` | Group/order-line/listing quantity, account/snapshot versions, state, committed/released/consumed timestamps and reason. |
| `stock_consumption_ledger` | Append-only uniquely keyed `(commitment_id, order_line_id)` fulfilled consumption fact. |
| `stock_overcommitment_exception` | Import/base conflict requiring operator recovery without invalidating existing orders. |

Cart states:

```text
active -> needs_review -> active
active -> converted
active -> abandoned
```

Quote states:

```text
current -> consumed
current -> expired
current -> superseded
current -> invalidated
```

Commitment states:

```text
committed -> consumed
committed -> released
committed -> recovery_required
recovery_required -> committed|consumed|released
```

`committed` and `recovery_required` both count in
`active_unfulfilled_commitments` until a verified atomic release or consumption
transition completes.

## HTTP Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/customer/cart` | Read the authoritative active cart. |
| `PUT` | `/v1/customer/cart/lines/{listing_id}` | Set target quantity; zero removes the line. |
| `POST` | `/v1/customer/cart/reconcile` | Revalidate after address/context/import/offline changes. |
| `POST` | `/v1/customer/checkout/preview` | Produce or replay an expiring quote. |
| `GET` | `/v1/customer/checkout/payment-methods?quote_id=` | Return backend-eligible manual/Razorpay modes and safe disabled reasons. |

V2-068 deliberately does not define `/v1/customer/checkout/sessions`. V2-003
creates an order from the current quote after revalidation and performs stock
commitment in the same database transaction.

Every mutation requires `Idempotency-Key` and expected version where state is
revision-sensitive. Rebase, commitment, release, consumption, and substitution
transfer are typed in-process domain commands, not parallel internal HTTP
authorities. They require a constrained service identity, persisted
tenant/outlet binding, and an idempotent source fact while participating in the
owning database transaction.

Stable problem codes include:

- `cart.revision_conflict`
- `cart.listing_not_addable`
- `cart.quantity_capped`
- `cart.reconcile_required`
- `checkout.quote_stale`
- `checkout.quote_expired`
- `checkout.unserviceable`
- `checkout.payment_mode_unavailable`
- `checkout.stock_changed`
- `stock.commitment_conflict`
- `stock.rebase_overcommitted`

## Checkout Quote Contract

A quote returns:

- quote id/version/expiry;
- cart, address, context, catalog and stock versions;
- line subtotal, MRP total and deterministic per-line adjustments in paise;
- delivery fee and free-delivery threshold/progress in paise;
- final payable total in paise;
- V2-014 serviceability decision id/version/reason;
- optional V2-071 slot hold id/version when that later slice is enabled;
- allowed payment modes and safe disabled reasons;
- typed blocking reasons and refetch requirements.

Phase 1 returns no coupon, membership, tip, wallet, stored-instrument, GSTIN, or
scheduled-slot facts unless their owning rich-commerce spec is implemented,
verified, independently reviewed, and enabled.

## Roles And Capabilities

| Actor | Allowed | Forbidden |
|---|---|---|
| Customer | Read/mutate own cart, reconcile, request quote and eligible payment modes. | Access another cart, provide trusted totals, force stock or payment mode. |
| V2-003 order service | Atomically consume a current quote and create commitments. | Commit only part of an order or bypass current listing/stock checks. |
| V2-025 publish worker | Rebase imported stock through the shared lock protocol. | Delete commitments or cancel orders. |
| Operator/support | View safe conflict/recovery facts under capability/case scope. | Rewrite cart/order totals or silently release paid stock. |

## Commerce Guards

| Guard | Default | Effect |
|---|---|---|
| `commerce.cart.enabled` | off | Enables cart reads and mutations. |
| `commerce.checkout_preview.enabled` | off | Enables quote creation. |
| `commerce.stock_commitment.enabled` | off | Enables atomic order commitments. |
| `commerce.manual_payment.enabled` | on for named pilot when approved | Allows manual-mode quote eligibility. |
| `commerce.razorpay.enabled` | off | Allows Razorpay-mode quote eligibility after V2-012 evidence. |

These are V2-068 domain controls, not V2-048 dependencies. Rollback blocks new
cart/quote/commit actions while keeping existing orders, commitments, releases,
consumption, conflicts, audit, and recovery readable. Release and expiry workers
remain active during rollback.

## Failure And Recovery Rules

- Unpaid order payment failure/expiry releases every commitment exactly once.
- Customer cancellation before paid/fulfillment release may release in the same
  legal V2-003 transition.
- All-line release and the legal V2-003 order transition commit together under
  the shared lock order. Any database failure rolls the whole transaction back;
  no subset becomes sellable while the order remains unresolved.
- Fulfillment consumption changes `committed -> consumed`, inserts the unique
  consumption ledger fact, and refreshes the V2-024 projection in one
  transaction. Replay observes the existing terminal fact.
- A captured/verified payment never releases stock merely because the app loses
  connectivity or a callback is delayed. It remains committed or enters
  `recovery_required` until fulfillment/refund recovery decides.
- An ambiguous external source fact may move the whole commitment group to
  `recovery_required`; those quantities remain deducted until reconciliation
  proves one atomic release or consumption result.
- Reorder builds a new current cart and reports changed/unavailable lines; it
  does not copy old quote, price, promotion, stock, serviceability, or payment.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Two customers order the final unit. | Deterministic row locking allows one transaction; the other receives a current stock conflict. |
| Import lowers stock below active commitments. | Preserve orders, clamp availability to zero, record overcommitment exception. |
| Older stock file arrives after an order was fulfilled. | Consumption after the file's observation time remains deducted. |
| Razorpay callback is delayed. | Commitment remains; only verified terminal failure/expiry or legal cancellation can release it. |
| Customer changes address after quote. | Quote becomes invalid and checkout requires a new V2-014 decision. |
| Search/PDP says in stock but checkout says unavailable. | Checkout authority wins; search/PDP refetch. |
| Replayed cart request uses same key and fingerprint. | Return the stored response; a different fingerprint returns idempotency key reuse conflict. |

## Verification Evidence Required

- Cart ownership/RLS, idempotency, expected-version and offline-replay tests.
- Paise arithmetic and delivery-threshold boundary tests.
- Concurrent last-unit order tests proving no oversell or partial order.
- Import-versus-order concurrency tests using the exact shared lock protocol.
- Consumption crash/replay tests proving terminal transition, unique ledger
  fact, and V2-024 projection are atomic; cancellation tests prove no partial
  all-line release.
- Adversarial create/cancel/slot-reaper/promotion-reaper/import tests proving
  every subset follows the global lock order without deadlock or count drift.
- Rebase tests for older/equal/newer source observation times, active commitments,
  post-observation consumption and overcommitment recovery.
- Payment failure/expiry/cancellation exact-once release tests and captured-
  payment non-release tests.
- Quote invalidation tests for catalog, stock, address, context, serviceability,
  slot, promotion and payment-mode version changes.
- Generated-client/API compatibility, privacy/redaction, rollback and worker-
  continuity evidence.

## Foundation Usage Evidence

- Owning product/spec slice: V2-068 cart/checkout/stock commitments.
- Foundation owner for API/runtime/RLS/idempotency/workers: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, full reservation saga, live
  POS/ERP, automatic reconciliation, PhonePe, wallet, multi-outlet routing.
- New foundation introduced: No.

## Definition Of Done

- One `commercecommitments` module interface is the caller and test surface; HTTP handlers and cross-domain callers cannot reach its repositories or private seams.
- Server cart, checkout quote, payment-mode eligibility and stock commitments
  have one explicit authority and generated contract.
- V2-003 order plus all commitments are atomic and concurrency tested.
- V2-025 import apply and order commitment share a proven stock-lock/rebase model.
- V2-024 retains its canonical current stock read projection while V2-068 owns
  transactional order-admission accounting and updates that projection
  atomically.
- Unpaid release, captured-payment recovery, rollback, privacy and cross-customer
  denial have fresh evidence.
- V2-024 remains unchanged and authoritative for published listing/price and
  the canonical current stock read projection; V2-025 owns approved imported
  input and V2-068 owns transactional order-admission accounting only.
- Runtime production enablement remains blocked until implementation,
  verification and independent production-readiness review.
