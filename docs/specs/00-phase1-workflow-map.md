# Phase 1 Spec Workflow Map

This map defines how the copied Phase 1 specs in `docs/specs` work together for
the one-supermarket reset. It is a coordination document, not a separate product
scope.

## Oversimplified Workflow

```mermaid
flowchart TD
  A["Store/operator setup"] --> B["Upload stock sheet and product images"]
  B --> C["Parse CSV/XLSX into staged rows"]
  C --> D["Gemini/deterministic mapping suggestions"]
  D --> E["Operator/owner review and protected publish approval"]
  E --> F["Zapna canonical catalog, listing, price, and stock"]
  F --> R["GTIN image lookup or operator source upload"]
  R --> S["AI regenerate and autonomously attach primary image"]
  S --> G["Postgres-first browse/search"]
  G --> CTX["Customer profile, address, and storefront context"]
  CTX --> H["Server cart and checkout quote"]
  H --> I["Serviceability decision snapshot"]
  I --> COMMIT["Atomic order and stock commitment"]
  COMMIT --> J["Razorpay or manual payment"]
  J --> K["Backend-owned fulfillment release and order lifecycle"]
  K --> L["Operator control room"]
  K --> M["Picker app picking and pack"]
  M --> N["Operator-created delivery task"]
  N --> O["Picker handoff readiness"]
  O --> P["Rider pickup, start delivery, delivered or failed"]
  K --> Q["Minimal pending-feed notifications"]
```

## Authority Rules

- Zapna published catalog and stock are the online commerce authority after
  V2-025 approved apply into V2-024.
- Uploads, parser rows, Gemini suggestions, POS files, search projections, app
  caches, and notification hints are not authority.
- V2-066 is the narrow image-only exception to the general AI proposal rule. It
  may autonomously attach a technically ready generated primary image only to
  an existing/current V2-024 listing; it cannot create or change structured
  catalog, price, stock, tax, or listing identity.
- V2-003 owns order state. V2-028 owns delivery-task state. V2-015 and V2-016
  are clients of backend state, not independent state authorities.
- V2-067 owns customer commerce profile/address/context, while V2-026 remains
  identity/session authority and V2-014 remains serviceability authority.
- V2-068 owns cart, checkout quote, derived available-to-sell and order-bound
  stock-account commands/commitments. V2-024 remains published listing/price
  authority and owns the canonical current `stock_snapshot.quantity_available`
  read projection. V2-025 supplies approved observed stock-base inputs through
  V2-068's in-process rebase command; V2-068 updates the V2-024 projection in
  the same transaction.
- V2-069 presentation relationships, search projections, ratings, provider
  location candidates, slot projections, rider-map points and notification
  hints never replace their canonical catalog/order/delivery authorities.
- Live POS/ERP adapters, local agents, Tally writeback, PhonePe active payments,
  platform admin, route optimization, 3PL, Meilisearch service, and automatic
  reconciliation are outside Phase 1 unless a future accepted spec reopens them.

## Spec Roles

| Workflow area | Primary specs | Contract |
|---|---|---|
| Setup/readiness | V2-017, V2-037, V2-032 | Make one store launchable without live ERP/POS dependencies. |
| Upload | V2-029 | Accept clean stock sheets and processed image variants only. |
| Parse/stage | V2-033 | Convert CSV/XLSX into staged rows without external authority. |
| Mapping help | V2-035 | Suggest mappings only; never publish directly. |
| Review/publish | V2-025 | Validate, preview, row-review, protected publish approval, and apply. |
| Canonical catalog | V2-024 | Store published product/category/listing/price/stock authority. |
| Primary product image | V2-066, V2-029, V2-022 | Resolve by GTIN, request upload when absent, regenerate one front-facing image, and autonomously attach after technical readiness. |
| Browse/search | V2-018 | Use Postgres-first search hints and revalidate canonical records at checkout. |
| Customer journey | V2-010 | Browse, cart, checkout, and track using generated clients and backend state. |
| Customer context | V2-067 | Own minimal profile, address book, selected context and bootstrap projection without replacing auth/serviceability. |
| Cart/checkout/stock commitments | V2-068 | Own server cart, expiring quote, order-admission stock account and atomic commitments while preserving V2-024's current stock read projection. |
| Serviceability | V2-014 | Produce the decision snapshot required before delivery order/payment handoff. |
| Payment | V2-012 Razorpay, V2-012 PhonePe tombstone | Razorpay/manual only; PhonePe is retired. |
| Order lifecycle | V2-003 | Own order states and app-visible canonical order timeline. |
| Operator control | V2-013, V2-030 | V2-013 is active; V2-030 standalone platform admin is retired. |
| Picking | V2-016 | Pick, mark unavailable, pack, and request handoff readiness after V2-028 assignment exists. |
| Delivery task | V2-028 | Own manual first-party delivery assignment and delivery-task state. |
| Rider app | V2-015 | Consume assigned delivery tasks and request allowed backend transitions. |
| Notifications | V2-011 | Provide pending-feed/refetch hints without becoming state authority. |
| Rich product/search | V2-018, V2-069 | Add suggestions/facets plus listing-based variants, galleries, verified ratings and related products. |
| Location and scheduled delivery | V2-070, V2-071 | Resolve customer-confirmed pins and own row-locked scheduled-window capacity; V2-014/V2-028 retain their authorities. |
| Live rider map | V2-072 | Expose a fresh customer-safe point for the assigned active delivery only. |
| Promotions and recovery | V2-039, V2-038, V2-040, V2-059 | Own pricing adjustments, returns/refunds, receipts/invoices and explicit substitutions. |
| Recurrence and supporter programme | V2-045, V2-073 | Own recurring grocery intents and optional Support Zapna membership/contributions; neither is order/payment authority. |
| Later reconciliation/writeback | V2-034, V2-036, V2-057, V2-065 | Preserve future lanes while keeping them off the Phase 1 critical path. |

## Rich-Commerce Expansion Rule

V2-067 and V2-068 close launch-core ownership gaps. V2-069 through V2-073 and
the reset V2-038/V2-039/V2-040/V2-045/V2-059 contracts are additive
rich-commerce slices. Their presence in `docs/specs` does not make them initial
pilot launch blockers. Each becomes release scope only after its implementation
plan, dependencies, generated contracts, verification, rollback, privacy or
money evidence, and independent review are accepted for a named rollout.

The customer experience may render a safe disabled or degraded state while a
rich-commerce slice is unavailable. It must not invent data or bypass the
owning backend contract to imitate another product's behavior.

## Review Checklist

- Does each new implementation start from the existing foundation and generated
  contracts instead of creating a parallel service/client/app?
- Can every customer-visible catalog, stock, payment, order, picking, delivery,
  and notification state be traced to exactly one backend authority?
- Does any autonomous image attach come only from V2-066, target a committed
  current listing, and leave every structured catalog fact unchanged?
- Does checkout revalidate V2-024/V2-003 authority instead of trusting search,
  client cache, upload data, POS files, or AI output?
- Do V2-025 stock apply and V2-068 order commitment use one deterministic lock
  and rebase model without cancelling existing paid/active orders?
- Does every rich-commerce projection retain exactly one domain authority and a
  safe disabled/degraded state?
- Do deferred systems remain visibly deferred and non-blocking for the pilot?
