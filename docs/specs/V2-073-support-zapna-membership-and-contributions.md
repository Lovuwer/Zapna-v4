spec_id: V2-073
title: Support Zapna Membership And Voluntary Contributions
status: Rich-commerce follow-on contract
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; live purchases require product, finance, tax/legal, payment, and independent readiness approval
updated_for: single-supermarket rich-commerce follow-on
updated_at: 2026-07-13

# V2-073: Support Zapna Membership And Contributions

## Status

V2-073 defines a transparent, optional way for customers to support Zapna's
development through either a one-time contribution purchase or a fixed-term
Support Zapna membership purchase. It must not be described as a charitable
donation, charity, gift eligible for deduction, or tax-deductible contribution
unless a future accepted legal/tax policy explicitly establishes that status.

No support amount or membership is preselected. It is separate from grocery
cart/order totals, checkout, delivery fees, tips, promotions, refunds, and
serviceability. This version does not use recurring mandates or auto-renewal.

## Purpose

Let a customer voluntarily support product development with clear price,
duration, benefits, renewal, cancellation/refund, receipt, and legal copy while
preventing dark patterns or accidental mixing with essential grocery commerce.

## Follow-On Scope

- One-time contribution products with operator-approved fixed integer-paise
  amounts; no open-ended arbitrary amount in the first version.
- Fixed-term Support Zapna membership products, such as one or twelve months,
  purchased once per term with no automatic renewal.
- Initial non-financial benefits: supporter badge, optional acknowledgement,
  product-development updates, and early-access invitations with no entitlement
  to production or preferential service.
- Separate customer review/confirm and Razorpay payment attempt.
- Membership/contribution history, term expiry, manual renew action, refund
  policy snapshot, receipt reference, and audit.
- Operator product/copy/availability management and payment/reconciliation view.

## Out Of Scope

- Charitable fundraising claims, donation receipts, tax-deduction claims,
  crowdfunding securities/rewards, recurring Razorpay mandates, auto-renewal,
  stored instruments, PhonePe, wallet, points, grocery subscription baskets,
  delivery-fee waivers, priority delivery, price discounts, service guarantees,
  gated customer support, or degraded grocery service for non-members.
- Adding support amounts to a grocery cart, order, invoice, refund base,
  promotion threshold, free-delivery threshold, or rider/picker payout.

## Dependencies And Authority

- V2-012 executes a purpose-scoped Razorpay purchase attempt and verified fact;
  V2-073 owns support product, customer consent, entitlement, and refund policy.
- V2-040 may create a legally approved purchase receipt/document; V2-073 does
  not call it a donation receipt or make tax classification decisions.
- V2-038 may supply a shared refund-intent shape, but support-purchase eligibility
  remains V2-073-owned and never affects grocery refundable balance.
- V2-011 provides payment/term-expiry refetch hints; V2-013 provides one-store
  operator visibility.
- V2-004 owns runtime/RLS/idempotency/webhook patterns; V2-026 owns auth,
  protected copy/product actions, and audit; V2-050 owns API lifecycle and
  generated clients.

## Module Design

The `supportzapna` module has one interface: query approved products/membership,
execute a typed customer purchase or refund command, execute a versioned product
command, and apply one verified payment/refund fact. Customer/operator HTTP
handlers and payment/expiry workers are adapters; consent, copy versioning,
term calculation, entitlement, refund eligibility, and separation from grocery
totals remain inside the module.

Postgres is local-substitutable. V2-012 is an owned payment-module port with
production and in-memory adapters when it crosses a deployment seam; Razorpay
stays hidden behind V2-012 and is not a support-module seam. Completed
purchase/refund facts are delivered durably through an outbox/event adapter for
V2-040 to consume through its own interface; V2-040 is not a synchronous
dependency. The clock is a private internal seam with system and deterministic
test adapters. Tests cross the module interface and assert explicit consent,
independent money totals, payment reconciliation, terms, expiry, refunds, copy,
and customer-safe reads.

## Mandatory Copy And Consent Rules

- Customer-facing name is `Support Zapna contribution` or `Support Zapna
  membership`, never `donation` in production copy under this contract.
- The review screen states the exact amount, tax-inclusive/exclusive treatment
  from approved policy, term where applicable, non-financial benefits, no
  auto-renewal, refund policy, and that grocery service is unaffected.
- Selection defaults to none. No checkbox, amount, term, or renewal is
  preselected; grocery checkout contains no opt-out support line.
- Customer uses a dedicated affirmative confirm action after viewing current
  terms/version. Consent is stored with copy/policy hashes.
- Marketing urgency, guilt copy, fake scarcity, obstructed decline, or ambiguous
  charitable/tax language is forbidden.

## Core Data Model

| Record | Purpose |
| --- | --- |
| `support_product` | One-time or fixed-term product, amount paise, duration, approved copy/policy version, state, and version. |
| `support_purchase` | Customer/product, amount, term, consent hashes, state, payment reference, and version. |
| `support_membership_term` | Customer, originating purchase, start/end, state, and benefit-set version. |
| `support_purchase_payment_fact` | V2-012 verified captured/failed/refunded fact with purpose and amount. |
| `support_purchase_refund` | Versioned eligibility and refund intent separate from grocery orders/payments. |
| `support_status_event` | Append-only purchase, payment, activation, expiry, refund, and manual-renew timeline. |

All money is integer `*_paise`. A support purchase uses its own payment purpose,
receipt, refundable balance, and reconciliation key; a grocery `order_id` is not
accepted as a substitute.

## HTTP Adapter Contract

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/v1/customer/support-zapna/products` | Current approved products, terms, benefits, copy, and no-auto-renew statement. |
| `POST` | `/v1/customer/support-zapna/purchases` | Create a separate unselected-by-default purchase after explicit confirmation. |
| `GET` | `/v1/customer/support-zapna/purchases/{purchase_id}` | Customer-safe payment, receipt, entitlement, expiry, and refund state. |
| `GET` | `/v1/customer/support-zapna/membership` | Current/expired term and manual renew action eligibility. |
| `POST` | `/v1/customer/support-zapna/purchases/{purchase_id}/refund-requests` | Request refund review under the frozen support policy. |
| `GET` | `/v1/operator/support-zapna` | Product, purchase, payment, expiry, and reconciliation view. |
| `POST` | `/v1/operator/support-zapna/products/{product_id}/actions` | Versioned publish, pause, retire, or copy/policy update. |
| `POST` | `/v1/internal/support-zapna/purchases/{purchase_id}/payment-facts` | V2-012 applies a verified purpose-bound payment fact. |

Every mutation requires V2-004 idempotency. Operator publication requires
specific V2-026 capability, step-up, expected version, approval evidence, and
audit. Customer purchase amount/product/copy versions are re-read server-side.

## Roles And Capabilities

Customers explicitly purchase, read, manually renew, or request refund for
their own support products. Product/finance-authorized operators publish or
pause approved products and reconcile safe payment facts under step-up. Payment
workers execute purpose-bound attempts only. Support is case-scoped and cannot
create purchases, renew terms, or claim charitable/tax status.

## State Machines

Purchase:

```text
created -> payment_pending -> paid -> fulfilled
payment_pending -> failed|expired
paid|fulfilled -> refund_requested -> refund_pending -> refunded
```

Membership term:

```text
scheduled -> active -> expired
active -> revoked_after_full_refund
```

Expiry never submits a charge. Renewal is a new explicitly confirmed purchase.

## Domain Guards

`support_zapna.display.enabled`, `support_zapna.purchase.enabled`, and
`support_zapna.live_payment.enabled` default off. Disabling new purchases keeps
history, receipts, membership term, refund/reconciliation, and payment webhook
recovery readable. Controls are domain-local and do not use V2-048.

## Money, Refund, And Failure Invariants

- Provider amount equals the frozen support-product amount in paise; client
  values and grocery totals are ignored.
- Sum of completed plus in-flight support refunds cannot exceed that support
  purchase's captured amount and cannot consume any grocery payment.
- Duplicate create/callback/webhook/refund requests replay the same logical
  result; conflicting payload/key use fails closed.
- Payment success activates at most one entitlement term for the purchase.
- Provider timeout is reconciled before retry; no duplicate charge or term.
- Full refund revokes future membership benefit access according to the frozen
  policy, without changing past grocery orders or customer account access.

## Privacy And Observability

- Public acknowledgements are opt-in and use an approved display name; legal
  name, phone, email, address, payment data, and amount are private by default.
- Logs/analytics omit payment credentials, raw provider payloads, PII, receipt
  body, and signed URLs.
- Measure display, explicit decline, confirm, paid, failure, refund, term active,
  expiry, and manual renewal without dark-pattern experimentation.

## Thought Experiments

| Scenario | Required answer |
| --- | --- |
| Customer begins grocery checkout. | No support line is present or preselected; grocery totals are unchanged. |
| Customer buys a one-month term. | One explicit Razorpay purchase activates one fixed term; expiry does not charge again. |
| Customer asks for a tax-deductible donation receipt. | UI explains this is a Support Zapna purchase and makes no charitable/tax-deduction claim. |
| Razorpay webhook arrives twice. | One purchase fact and one entitlement are created. |
| Support purchase is refunded. | Its own refundable balance and term change; grocery orders/payments remain untouched. |

## Verification Evidence Required

- UI/contract tests proving no preselection, no grocery-total inclusion, explicit
  dedicated confirmation, no auto-renew, and approved copy/version capture.
- Paise/idempotency/concurrency tests for create, provider order, callback,
  webhook, entitlement, refund cap, and retry timeout.
- Negative tests for grocery order/payment ids, PhonePe, mandates, stored
  instruments, charitable/tax-deduction copy, and non-member discrimination.
- RLS/capability/step-up/privacy/generated-client/rollback tests.
- Finance/tax/legal/product approval artifact and independent readiness review
  before live display or payment.

## Foundation Usage Evidence

- Owning product/spec slice: V2-073 voluntary support purchase and fixed-term membership.
- Foundation dependencies read: V2-001, V2-004, V2-026, V2-050 usage guide; V2-011, V2-012, V2-013, V2-038, V2-040.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, PhonePe, wallet, Razorpay mandates, auto-renew, charitable claims, platform admin.
- Existing files/routes/gates extended: V2-012 purpose-bound payment fact, V2-011 feed, V2-013 operator module, V2-040 receipt.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable.

## Definition Of Done

- One `supportzapna` module interface is the caller and test surface; HTTP, payment, and expiry adapters contain no consent, entitlement, or refund decisions.
- Support purchases are voluntary, dedicated, unselected by default, transparent,
  and isolated from grocery commerce money/state.
- Membership is a one-time fixed-term purchase until a separate accepted
  Razorpay mandate contract exists; renewal always needs fresh confirmation.
- No charitable, donation-receipt, or tax-deductibility representation exists.
- Live use remains disabled until copy, finance/tax/legal, Razorpay, refund,
  rollback, observability, and independent readiness evidence is accepted.
