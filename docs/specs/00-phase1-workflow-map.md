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
  G --> H["Customer app cart and checkout"]
  H --> I["Serviceability decision snapshot"]
  I --> J["Razorpay or manual payment"]
  J --> K["Backend-owned order lifecycle"]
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
| Serviceability | V2-014 | Produce the decision snapshot required before delivery order/payment handoff. |
| Payment | V2-012 Razorpay, V2-012 PhonePe tombstone | Razorpay/manual only; PhonePe is retired. |
| Order lifecycle | V2-003 | Own order states and app-visible canonical order timeline. |
| Operator control | V2-013, V2-030 | V2-013 is active; V2-030 standalone platform admin is retired. |
| Picking | V2-016 | Pick, mark unavailable, pack, and request handoff readiness after V2-028 assignment exists. |
| Delivery task | V2-028 | Own manual first-party delivery assignment and delivery-task state. |
| Rider app | V2-015 | Consume assigned delivery tasks and request allowed backend transitions. |
| Notifications | V2-011 | Provide pending-feed/refetch hints without becoming state authority. |
| Later reconciliation/writeback | V2-034, V2-036, V2-057, V2-065 | Preserve future lanes while keeping them off the Phase 1 critical path. |

## Review Checklist

- Does each new implementation start from the existing foundation and generated
  contracts instead of creating a parallel service/client/app?
- Can every customer-visible catalog, stock, payment, order, picking, delivery,
  and notification state be traced to exactly one backend authority?
- Does any autonomous image attach come only from V2-066, target a committed
  current listing, and leave every structured catalog fact unchanged?
- Does checkout revalidate V2-024/V2-003 authority instead of trusting search,
  client cache, upload data, POS files, or AI output?
- Do deferred systems remain visibly deferred and non-blocking for the pilot?
