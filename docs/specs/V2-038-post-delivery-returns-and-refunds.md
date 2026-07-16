spec_id: V2-038
title: One-Store Post-Delivery Returns And Refunds
status: Rich-commerce follow-on contract
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; live refunds require finance, support, payment, and independent readiness approval
updated_for: single-supermarket rich-commerce follow-on
updated_at: 2026-07-13

# V2-038: One-Store Post-Delivery Returns And Refunds

## Status

V2-038 replaces the legacy broad exceptions/RTO platform with a narrow
post-delivery returns and refunds contract for one supermarket. It is not a
Phase 1 dependency and does not reopen POS, 3PL, wallet, PhonePe, platform-admin,
or V2-048 scope.

## Purpose

Let a customer request a return against a delivered order, let store staff make
an auditable eligibility decision, and hand an approved refund to the payment
owner without exceeding money actually captured for the order.

## Follow-On Scope

- Customer return eligibility, request, evidence references, status, and
  cancellation before review starts.
- Item-level quantity and reason decisions against immutable V2-003 order-line
  snapshots.
- Operator approve, reject, request-information, pickup/not-required, received,
  and disposition decisions.
- Original-method Razorpay refund execution through V2-012.
- Audited manual-payment refund recording by an authorized operator; no bank
  detail collection.
- Credit-note handoff to V2-040 when its approved tax policy requires one.
- Customer and operator timelines plus V2-011 refetch hints.

## Out Of Scope

- Failed-delivery/RTO ownership, route optimization, return logistics network,
  3PL, automatic pickup assignment, POS writeback, wallet credit, store credit,
  exchange, warranty, supplier claims, cold-chain automation, automatic restock,
  or customer-entered bank accounts.
- Refunds to a different payment instrument.
- Tax or legal eligibility policy invented by engineering.

## Dependencies And Authority

- V2-003 owns order, delivery-terminal state, captured item/fee snapshots, and
  customer order history.
- V2-012 owns Razorpay refund calls, provider events, attempts, and payment
  reconciliation. V2-038 owns return eligibility and requested refund amount.
- V2-040 owns tax-document and credit-note decisions.
- V2-011 distributes safe pending-feed hints; V2-013 renders operator queues.
- V2-004 owns API envelopes, RLS, tenant/outlet context, idempotency, workers,
  and webhooks; V2-026 owns capabilities and audit; V2-050 owns `/v1`, OpenAPI,
  and generated clients.

No current catalog price, promotion, tax rule, search result, or client cache
may recompute a return. The frozen V2-003 order allocation is authoritative.

## Module Design

The `returns` module presents one interface to callers and tests: read eligibility
or a case, open a return, apply one legal case action, and record one verified
refund fact. Customer/operator HTTP handlers, reconciliation jobs, and the
V2-012 fact consumer are adapters over that interface; they do not restate
eligibility, allocation, or transition rules.

Postgres is local-substitutable for interface tests. V2-003, V2-012, and V2-040
are owned-module dependencies reached through typed ports only when deployment
requires a network seam; same-transaction work stays in-process. Razorpay is
not a returns seam because V2-012 hides it. The module hides persistence,
locking, allocation, retry, and outbox implementation details, and tests assert
only observable results, legal actions, durable facts, and emitted intents
through the module interface.

## Core Data Model

| Record | Purpose |
| --- | --- |
| `return_case` | Versioned customer/order-scoped case with reason, state, window snapshot, review owner, and safe timeline. |
| `return_case_line` | Order-line reference, delivered quantity, requested/approved quantity, frozen gross/discount/tax allocation, and decision reason. |
| `return_evidence_ref` | Clean private evidence reference and purpose; never a public bearer URL. |
| `refund_intent` | Logical approved refund with amount paise, source allocation, payment target, credit-note requirement, and immutable idempotency key. |
| `refund_execution_fact` | V2-012/manual execution acknowledgement, amount, provider-safe reference, state, and reconciliation timestamp. |
| `return_status_event` | Append-only customer-safe and operator-safe state transition evidence. |

All persisted and provider-bound money fields are integer `*_paise`. Quantities
use the V2-003 fixed-scale representation and UOM; floating-point values are
forbidden.

## Money And Concurrency Invariants

- `approved_refund_paise` is calculated only from frozen order allocations and
  cannot be negative.
- For one captured payment, the sum of completed plus in-flight, non-terminal
  refund intents must never exceed `captured_paise`.
- The cap is enforced in one database transaction under a payment/order lock;
  concurrent approvals cannot both consume the same refundable balance.
- Discounts, coupon allocation, tax allocation, substitutions, and prior
  refunds remain attached to their frozen line revisions.
- A lower approved amount creates a new intent revision before execution; an
  executed refund is never edited in place.
- Razorpay request amounts are integer paise and use the original captured
  payment. Manual-payment refunds require an operator amount, method category,
  evidence reference, step-up capability, and reconciliation fact.

## HTTP Adapter Contract

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/v1/customer/orders/{order_id}/returns/eligibility` | Return eligible lines, windows, proof needs, and safe denial reasons. |
| `POST` | `/v1/customer/orders/{order_id}/returns` | Create a return request. |
| `GET` | `/v1/customer/returns/{return_id}` | Customer-safe case, approved amount, refund, and document state. |
| `POST` | `/v1/customer/returns/{return_id}/cancel` | Cancel only while the server reports the action eligible. |
| `GET` | `/v1/operator/returns` | Outlet-scoped review/reconciliation queue. |
| `GET` | `/v1/operator/returns/{return_id}` | Operator detail with frozen allocations and allowed actions. |
| `POST` | `/v1/operator/returns/{return_id}/actions` | Apply one legal review, receipt, disposition, or manual-refund action. |
| `POST` | `/v1/internal/refunds/{refund_intent_id}/execution-facts` | V2-012 applies verified provider/manual execution facts. |

Every mutation uses V2-004 `Idempotency-Key`, request fingerprint replay,
server-derived tenant/outlet/actor, expected aggregate version, and audit.
Conflicting key reuse fails closed.

## Roles And Capabilities

| Actor | Allowed boundary |
| --- | --- |
| Customer | Read eligibility, create/cancel own request, read own status. |
| Operator | Review outlet cases and record physical receipt/disposition when granted. |
| Finance-authorized operator | Approve amount or reconcile a manual refund under step-up and separation rules. |
| Payment service | Execute only an accepted refund intent and return facts; cannot change eligibility. |
| Support actor | Case-scoped masked read and request-information action only when V2-026 grants it. |

## Domain Guards

Return-owned controls default off: `returns.customer_entry.enabled`,
`returns.operator_review.enabled`, `returns.razorpay_refunds.enabled`, and
`returns.manual_refund_recording.enabled`. Disabling actions preserves reads,
case timelines, provider webhook intake, and reconciliation. These controls are
domain-local and do not depend on V2-048.

## State Machines

```text
requested -> information_required -> under_review
under_review -> approved
approved -> refund_authorized
approved -> pickup_or_dropoff_pending -> received -> disposition_recorded -> refund_authorized
refund_authorized -> refund_pending -> refunded -> closed
under_review -> rejected -> closed
requested -> cancelled
```

The frozen eligibility policy decides whether `approved` may move directly to
`refund_authorized` or must first complete physical receipt and disposition.
Neither the client nor an operator action may skip a required physical step.
Disposition does not update V2-024 stock; any future restock needs its own
accepted inventory-adjustment contract.

Refund failure never silently closes the case. It enters `refund_failed` or
`reconciliation_required` with operator visibility and replay-safe recovery.

## Failure And Privacy Rules

- Unknown order version, delivery state, paid amount, prior refund, or tax
  requirement fails closed to operator review.
- Evidence is private, malware-clean, access-logged, retention-limited, and
  omitted from notification payloads and analytics.
- Logs exclude phone, address, item notes, payment credentials, raw Razorpay
  payloads, and signed evidence URLs.
- Provider timeout leaves the intent pending until a verified query/webhook
  resolves it; no blind second refund is submitted.

## Thought Experiments

| Scenario | Required answer |
| --- | --- |
| Two operators approve the final refundable balance. | Transactional cap permits one allocation; the other receives current balance/version. |
| Razorpay times out after accepting a refund. | Reconcile the same provider/idempotency key; never create a second logical refund. |
| Current product price differs from the delivered order. | Frozen order-line allocation wins. |
| Customer returned a discounted substituted line. | Frozen substitution and discount allocation determine the maximum; no current quote is used. |
| Tax policy is not approved. | Refund case can progress, but tax-document issuance and any legally dependent closure remain blocked. |

## Verification Evidence Required

- Contract/RLS tests for own-order, wrong-customer, wrong-outlet, operator,
  finance, support, and service identities.
- Idempotency tests for first request, exact replay, conflicting replay,
  concurrent duplicates, and expired keys.
- Paise tests for partial quantity, discounts, prior refunds, boundary cap,
  concurrent approvals, Razorpay payload, and manual reconciliation.
- Provider timeout/webhook/retry and rollback tests proving at-most-cap refund.
- Privacy tests for evidence, logs, audit, pending feed, and generated clients.

## Foundation Usage Evidence

- Owning product/spec slice: V2-038 post-delivery return and refund policy.
- Foundation dependencies read: V2-001, V2-004, V2-026, V2-050 usage guide; V2-003, V2-011, V2-012, V2-013, V2-024, V2-040, V2-059 contracts.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, PhonePe, POS/ERP, 3PL, wallet, platform admin.
- Existing files/routes/gates extended: V2-003 order snapshots, V2-012 Razorpay execution, V2-013 operator modules, V2-011 feed.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable.

## Definition Of Done

- One `returns` module interface is the caller and test surface; HTTP, job, and fact adapters contain no return-domain decisions.
- One authoritative case and refund-intent path exists for the declared scope.
- Refund execution is replay-safe, paise-only, original-method/manual-only, and
  cannot exceed captured money.
- Tax, order, payment, notification, and operator owners are consumed through
  explicit contracts rather than duplicated.
- Live refunds remain disabled until required implementation, finance/support,
  rollback, observability, and independent readiness evidence is accepted.
