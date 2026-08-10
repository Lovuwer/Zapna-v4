spec_id: V2-059
title: Checkout-Authorized Bounded Substitutions
status: Active Phase 1 contract pending implementation
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-059: Checkout-Authorized Bounded Substitutions

## Purpose And Authority

The customer chooses `substitution_allowed: true|false` at checkout. V2-068
snapshots that choice on the order. No live customer approval, proposal chat,
notification wait, or customer response is required while picking.

V2-059 owns the substitution eligibility decision and immutable substitution
fact. V2-024 remains catalog/listing authority, V2-068 remains order/stock/
money transaction authority, V2-016 remains picker-command authority, and
V2-038 owns unavailable/refund policy.

V2-024 also owns the directed operator-authored
`catalog_substitution_relationship`. Phase 1 uses only one-for-one listing
equivalence; there is no rules engine, AI-selected substitute, arbitrary
quantity conversion, or picker-authored relationship.

## Candidate Contract

A picker may choose only a server-provided candidate that:

- belongs to the same tenant/supermarket/sole outlet and active master category;
- has an active catalog-approved substitution relationship to the original
  listing;
- is currently published and available;
- satisfies the configured pack/quantity equivalence bounds;
- does not exceed the original line's frozen unit price or change the admitted
  order total; and
- is not prohibited by dietary, allergen, restricted-product, cold-chain, or
  other catalog policy.

The server returns candidate IDs and customer-safe product facts. The picker
cannot search arbitrary SKUs, enter a product/price manually, create candidate
relationships, or see raw stock quantities.

## Decision Rules

- If `substitution_allowed=false`, every substitution command fails with
  `substitution.not_allowed`; the picker marks the original line unavailable.
- If true, the picker may select one currently eligible candidate. The server
  revalidates the order/line version, candidate relationship, pack/price bounds,
  and stock inside V2-068's owning transaction.
- Selection replaces the entire unresolved original line quantity. The
  candidate quantity equals that immutable ordered quantity one-for-one;
  partial-line substitution and caller-supplied substitute quantity are out of
  scope.
- Success releases the original commitment, consumes the substitute commitment,
  and appends one immutable substitution fact atomically. The payable amount is
  unchanged.
- Stock loss or a stale candidate fails without changing the line; the picker
  refreshes candidates or marks unavailable.
- A replay with the same idempotency key/fingerprint returns the original
  result. Conflicting key reuse, a different candidate, or a stale version
  fails closed.
- If no candidate is used, the existing V2-038 unavailable/refund path applies.

## API And Consumer Boundary

The generated picker contract exposes:

| Method | Route | Contract |
| --- | --- | --- |
| `GET` | `/v1/picker/orders/{order_id}/lines/{line_id}/substitutions` | Current eligible server candidates and decision inputs. |
| `POST` | `/v1/picker/orders/{order_id}/lines/{line_id}/substitution` | Select exactly one returned candidate. |

The candidate response contains order/line version, immutable checkout choice,
original frozen unit price, exact ordered/replacement quantity, and candidates
with listing ID, relationship version, customer-safe name/pack/image, current
unit price, and availability state. It never returns raw stock quantity.

The select request contains `candidate_listing_id`, `relationship_version`, and
`expected_line_version`; `Idempotency-Key` is required. Success returns the
updated line version, immutable substitution fact ID, original/substitute
listing snapshots, unchanged payable amount, and stock transaction version.
The customer contract exposes only the checkout boolean and read-only order
substitution result. There is no live-customer proposal/approve/reject route.

Stable problems are:

- `substitution.not_allowed`
- `substitution.no_eligible_candidates`
- `substitution.relationship_inactive`
- `substitution.candidate_not_returned`
- `substitution.price_exceeds_original`
- `substitution.stock_unavailable`
- `substitution.line_version_stale`
- `substitution.relationship_version_stale`
- `substitution.wrong_store_or_outlet`
- `substitution.idempotency_conflict`

All reads and mutations are forced-RLS scoped and require authenticated
customer/picker ownership, assigned-task capability, expected version,
idempotency, and audited request/correlation IDs. Logs and metrics never contain
customer text, raw stock, full product payloads, or worker identity.

## Exact Acceptance

1. Checkout true and false are snapshotted immutably; omitted legacy input is
   false.
2. False rejects selection and follows unavailable/refund handling.
3. True accepts one same-store active V2-024 relationship with one-for-one
   quantity and price not above the frozen original, then atomically swaps
   commitments without changing the order total.
4. Arbitrary, cross-tenant, inactive, out-of-stock, price-exceeding,
   quantity-invalid, restricted, and stale candidates fail without mutation.
5. Concurrent picker/replay/stock-loss tests produce one winner, one
   substitution fact, and no leaked or double-released stock.
6. Offline picker replay uses the original candidate/version/idempotency key and
   halts on conflict.
7. Generated clients contain no live-customer approval route, and retained-stack
   E2E proves both customer choices.

Implementation remains pending. Completion evidence must publish exact problem
codes, candidate/decision facts, transaction tests, route/client hashes,
verification receipts, and a Spec Completion Contract. This document is not a
production-readiness approval.
