# Phase 1 Spec Workflow Map

This coordination map describes the approved one-supermarket, one-outlet pilot.
It adds no product scope or parallel authority.

## Workflow

```mermaid
flowchart TD
  S["Approved owner redeems single-use invite with MSG91 OTP"] --> A["Owner configures outlet and staff"]
  A --> B["Upload ordinary or fresh-produce sheet"]
  B --> C["Parse and stage rows"]
  C --> D["Deterministic/Gemini mapping suggestions"]
  D --> E["Operator validates and approves"]
  E --> F["Canonical catalog, selling price, fixed-pack stock"]
  F --> IMG["One safe primary image; request source when uncertain"]
  IMG --> G["Authenticated Android storefront and Postgres search"]
  G --> H["Cart + current quote + delivery/pickup window"]
  H --> I["Atomic Order Admission"]
  I --> I1["Order"]
  I --> I2["All stock commitments"]
  I --> I3["One fulfilment capacity booking"]
  I --> PAY{"Payment mode"}
  PAY --> RZP["Supermarket-direct Razorpay"]
  PAY --> COD["COD or pay-at-pickup"]
  RZP --> PICK["Eligible picker pool"]
  COD --> PICK
  PICK --> RESOLVE["Picker: Picked or Unavailable"]
  RESOLVE --> DEL{"Fulfilment mode"}
  DEL --> RIDER["Packed order enters rider pool; first valid rider claims"]
  DEL --> PU["Picker marks ready and collected"]
  RIDER --> DONE["Delivered or failed/returned"]
  PU --> DONE2["Collected"]
```

## Authority Rules

- Zapna published catalog and stock are the online commerce authority after
  V2-025 approved apply into V2-024.
- Uploads, parser rows, Gemini suggestions, POS files, search projections, app
  caches, and notification hints are not authority.
- Checkout revalidates the current V2-024/V2-068 facts and never trusts those
  inputs.
- The supermarket is inventory owner, seller, invoice issuer, refund-liability
  owner, and direct Razorpay merchant. Zapna never holds/settles/pays out money.
- V2-024 is published listing/price/stock read authority; V2-068 owns
  transactional availability and Atomic Order Admission.
- Admission commits order + every stock commitment + one delivery/pickup booking
  or nothing. There are no temporary stock/capacity holds or hold reapers.
- V2-003 owns order state; V2-016 picking; V2-028 delivery tasks; apps/dashboards
  are adapters using generated clients.
- V2-014 owns serviceability. Google supplies address/navigation UX only.
- V2-012 alone calls Razorpay with store-scoped credentials. V2-038 owns the
  three narrow refund reasons.
- V2-025 alone publishes structured import facts. V2-035 suggestions and V2-066
  images never change product identity, price, or stock.
- Customer status polling is active. Push notifications and live rider tracking
  are not.

## Active Spec Roles

| Area | Owner | Pilot contract |
|---|---|---|
| Upload/parse/map/publish | V2-029/V2-033/V2-035/V2-025 | Separate ordinary/fresh-produce entry, one canonical publish path. |
| Catalog/stock/images | V2-024/V2-066 | Fixed packs, one primary image, Zapna online stock authority. |
| Search/storefront | V2-018/V2-069 | Postgres search and typed operator-curated layouts. |
| Customer/profile/location | V2-010/V2-067/V2-070/V2-014 | Authenticated Android/English, Google UX, Zapna serviceability. |
| Cart/admission/windows | V2-068/V2-071 | Current quote and atomic stock/order/delivery-or-pickup capacity. |
| Payment/refund/invoice | V2-012/V2-038/V2-040 | Store-direct Razorpay, COD/pay-at-pickup, narrow refunds, store invoice. |
| Picking/delivery | V2-016/V2-028/V2-015 | Picker and rider self-claim; no routine operator assignment. |
| Operator | V2-013 | Configuration, observation, approval, and exception recovery only. |
| Auth transport | V2-011/V2-026 | MSG91 SMS OTP; no push notification platform. |

## Explicitly Deferred Or Hidden

- V2-059 substitutions.
- V2-072 live rider tracking.
- V2-073 membership/support purchases.
- Coupons/promotions, tips, handling fees, bank offers, wallet, loyalty,
  ratings/reviews, image galleries, voice search, referrals, reels, shopping
  lists, wishlist, push notifications, behavioral personalization/analytics.
- External-system runtime integrations and mutations, retired payment providers,
  standalone platform administration, external search runtime, automatic
  reconciliation, route optimization, batching, 3PL, multi-outlet, offline
  mutations, and delivery OTP/media.

## Review Checklist

- Does every mutation cross exactly one deep owning module?
- Does admission remain one all-or-nothing transaction without provider calls?
- Are integer paise, idempotency, RLS, expected versions, PII scrubbing, and
  audit preserved?
- Are apps/dashboard adapters rather than alternate authorities?
- Are all deferred surfaces absent from launch routes and UI?
