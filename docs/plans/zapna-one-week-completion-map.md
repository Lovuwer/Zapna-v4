# Zapna One-Week Completion Map

Status: ACTIVE  
Updated: 2026-08-09  
Backend/operator candidate: `codex/one-week-completion@499a27993e0fdf374e68173241f0771c9a677623`  
Customer product source: `C:\Users\Joel\Downloads\UI designs V2\zapna`
at `feat/control-plane@d182ba41775b546f0ce79bcc51391a284015865b`
plus an uncommitted working tree.

This is the durable rescue ledger. It records implementation evidence and the
first broken vertical edge; it does not create product authority. Current
product authority remains `docs/specs/`.

## Completion Rules

- `DONE`: the active requirement or explicit absence is implemented and freshly
  verified through its public boundary.
- `PARTIAL`: useful implementation exists, but the required real journey is not
  complete.
- `MISSING`: no usable implementation exists on the current candidate.
- `BLOCKED`: only an unavailable external dependency prevents completion.
- `UNKNOWN`: implementation has not yet been inspected sufficiently.

Component tests alone never produce `DONE`.

## Current Product Boundary

The launch target is the one-supermarket, one-outlet pilot in
`docs/specs/00-phase1-workflow-map.md`. Explicitly deferred capabilities remain
out of launch. The active vertical journey is:

```text
configure outlet
-> upload/parse/map/approve/publish catalog
-> customer browse/PDP/cart/quote
-> atomic order admission
-> Razorpay or COD/pay-at-pickup
-> picker claim/pick-or-unavailable/pack
-> rider claim/start/COD/deliver or pickup collection
-> customer-visible terminal status and reconciliation
```

## Authoritative Completion Inventory

| Current authority | Status | Verified implementation evidence | First missing proof |
|---|---|---|---|
| `00-phase1-workflow-map` | PARTIAL | Current ownership and pilot flow are explicit. | No candidate completes the flow. |
| `V2-003` order lifecycle | PARTIAL | `internal/orderlifecycle` has deterministic payment, picking, fulfilment, cancellation, and projection decisions. | No production persistence/runtime route applies the complete lifecycle. |
| `V2-004` migration/RLS/idempotency authority | PARTIAL | Tenant wrapper, idempotency store, audit, migrations, and extensive tests exist. | Production role/cutover evidence and full order transaction use remain unproved. |
| `V2-010` customer app | PARTIAL | Downloaded Expo app has the intended storefront, search, PDP sheet, cart, payment, account, and tracking UX. | Monorepo app returns `null`; downloaded app uses fixture/control-plane data and cannot place an order. |
| `V2-011` MSG91 OTP | PARTIAL | Core OTP/auth handlers and provider boundary exist. | Customer app still uses fixed fake OTP `246810`. |
| `V2-012` PhonePe tombstone | DONE | Current authority explicitly retires PhonePe. | Recheck route/client absence in final launch gate. |
| `V2-012` Razorpay | PARTIAL | Store-scoped Razorpay HTTP, signatures, receipts, refunds, and tests exist. | No admitted customer order drives the provider flow end to end. |
| `V2-013` operator dashboard | PARTIAL | Real import control-room UI and host integration exist. | Configuration, order/pool/payment/refund/recovery views and full import-to-publish proof are incomplete. |
| `V2-014` serviceability | PARTIAL | Reusable decision contract exists on `codex/operator-host-auth-bridge`. | Not integrated into the rescue candidate, customer location, quote, or admission. |
| `V2-015` rider app | MISSING | Runtime/version/security shell exists. | App root returns `null`; no rider journey is wired. |
| `V2-016` picking | PARTIAL | Order lifecycle contains picker state decisions. | No picking persistence/runtime API; picker app root returns `null`. |
| `V2-017` onboarding/reconciliation gate | MISSING | Import components exist separately. | No executable one-store launch gate proves every act. |
| `V2-018` Postgres catalog search | PARTIAL | Published catalog/read foundations exist. | No proven customer search route over current published facts. |
| `V2-024` catalog/stock authority | PARTIAL | Catalog schema, publish/read handlers, stock rebase, and operator reads exist across current branches. | Customer-visible published read after a real approved import is not yet continuous. |
| `V2-025` import approval/publish | PARTIAL | Upload through mapping/profile/validation and protected decision components exist; latest operator fixes are on the rescue base. | Continuous browser/API proof through approval, atomic apply, and customer read is missing. |
| `V2-028` delivery | PARTIAL | Delivery decision/recovery contract exists on `codex/operator-host-auth-bridge`. | No persisted rider pool/runtime routes or working rider app. |
| `V2-029` upload | PARTIAL | Upload, scan, finalize, read, cancel, host transfer, and parser handoff exist. | Exact launch candidate and representative pilot workbook path remain unproved. |
| `V2-030` retired admin dashboard | PARTIAL | No active admin product is wired. | Retired `apps/admin-dashboard` shell still exists and final absence gate is missing. |
| `V2-032` source-truth guardrail | UNKNOWN | Guardrail package/routes/tests exist. | Focused current-candidate verification not yet run. |
| `V2-033` CSV/XLSX parser | PARTIAL | Safe parse/stage/read runtime and tests exist. | Candidate-bound production-role and full import journey proof remain missing. |
| `V2-034` local ERP agent deferred | DONE | Current authority requires no runtime implementation. | Recheck absence at final launch gate. |
| `V2-035` mapping | PARTIAL | Deterministic/Gemini advisory mapping, profiles, routes, and operator review exist. | Full approved mapping-to-publish journey is not green. |
| `V2-036` reconciliation engine deferred | DONE | Current authority requires no runtime implementation. | Recheck absence at final launch gate. |
| `V2-037` existing-source onboarding | PARTIAL | CSV/XLSX import path exists. | It does not yet end in ordering readiness. |
| `V2-038` narrow refunds | PARTIAL | Refund triggers/allocations are represented in order lifecycle decisions and Razorpay support. | No atomic persisted obligation/execution journey. |
| `V2-039` store pricing/delivery settings | PARTIAL | Store settings contract/persistence exists on `codex/operator-host-auth-bridge`. | Not integrated into quote/admission/operator UI. |
| `V2-040` invoice/receipt | MISSING | Legal settings contract exists on a divergent branch. | No delivered/collected invoice generation or customer-safe download. |
| `V2-045` recurring orders deferred | DONE | Current authority permits reorder only. | Recheck absence at final launch gate. |
| `V2-057` inventory reconciliation deferred | DONE | Current authority uses picker Unavailable/operator review only. | Recheck absence at final launch gate. |
| `V2-059` substitutions deferred | DONE | Current authority permits only Picked/Unavailable. | Existing product surfaces must not expose substitution. |
| `V2-065` POS writeback deferred | DONE | Current authority keeps manual CSV/XLSX and no live POS writeback. | Recheck absence at final launch gate. |
| `V2-066` primary product images | MISSING | Static/fixture images exist in the downloaded customer app. | No safe source/request/attach pipeline produces one canonical primary image. |
| `V2-067` customer profile/address context | PARTIAL | Auth/profile foundations and a rich local address UX exist. | Customer address and receiver state are fake/local and not authoritative in Core. |
| `V2-068` cart/checkout/atomic admission | PARTIAL | Stock-account rebase exists; an older branch contains unmerged schema/contract work. | No server cart/quote/admission runtime commits order + all stock + one capacity atomically. |
| `V2-069` rich storefront | PARTIAL | Storefront experience contract exists on `codex/operator-host-auth-bridge`; downloaded app has rich UX. | No real published-facts adapter connects them. |
| `V2-070` location/pin/geocode | MISSING | Downloaded app has polished location UX. | It uses fake geocode/fake coordinates and no Core serviceability decision. |
| `V2-071` windows/capacity | PARTIAL | Fulfilment-window policy/store/HTTP foundations and a divergent transport contract exist. | V2-068 admission does not atomically consume capacity. |
| `V2-072` live rider tracking deferred | DONE | Launch uses customer status polling. | Remove demo wording and prove real status polling. |
| `V2-073` membership deferred | PARTIAL | Downloaded app exposes a read-only membership card. | Hide the deferred launch surface and verify no payment/entitlement path. |

## Conflict Resolutions

- Razorpay is active; PhonePe is a tombstone.
- Standalone platform admin is retired into the operator surface.
- Existing-source onboarding is the V2-017 CSV/XLSX path, not a live ERP/POS
  integration.
- Current narrowed behavior wins over legacy filenames: Google/serviceability,
  Postgres search, no substitutions, no live tracking, narrow refunds, and
  constrained image sourcing.
- The downloaded customer app is product/UI authority, but its fixture and fake
  transports are not backend authority.

## Critical Path And First Broken Edge

```text
Published catalog
-> customer cart/current quote
-> V2-068 atomic admission
-> canonical order
-> payment/picking/delivery facts
-> customer terminal projection
```

First broken edge:

```text
producer output: customer cart intent over a published listing
transport/transformation/guard: missing real cart/quote/admission HTTP runtime
consumer precondition: canonical V2-003 order with stock and capacity committed
expected: one idempotent transaction creates the order and every commitment
observed: customer payment UI cannot place an order; orderroot contains only
          stock-rebase code on the rescue candidate
failure class: product
owner: V2-068 / services/core/internal/orderroot
narrow repair: reuse the accepted orderroot contract/schema work, implement one
               public admission seam and prove it through a real Postgres path
regression: public HTTP first request/replay/conflict/cross-tenant/stock/capacity
            tests plus one continuous API journey
```

## Candidate Preflight

| Binding | Observed | Status |
|---|---|---|
| Backend repository SHA | `499a27993e0fdf374e68173241f0771c9a677623` | bound |
| Customer source SHA | `d182ba41775b546f0ce79bcc51391a284015865b` + dirty tree | not integration-ready |
| Generated-client digest | pending | pending |
| Migration head | pending | pending |
| Configuration/flags digest | pending | pending |
| TLS endpoint/validity | pending | pending |
| Pilot fixture/reset | pending | pending |
| Supervisor/child health | pending | pending |

## Immediate Execution Queue

1. Reuse and current-spec-check the existing V2-068 schema/contract work.
2. Implement server cart/current quote and atomic admission through one public
   HTTP seam, with tenant, paise, idempotency, stock, and capacity invariants.
3. Connect the downloaded customer app payment action to admission and real
   order reads.
4. Implement the thinnest real picker and rider runtime/app journeys against
   the canonical order state.
5. Complete Razorpay/COD/pay-at-pickup and exception/refund propagation.
6. Return to operator import only as needed to prove published catalog input,
   then run the entire candidate-bound launch journey.
