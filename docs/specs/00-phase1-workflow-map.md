# Phase 1 Spec Workflow Map

This map defines how the copied Phase 1 specs in `docs/specs` work together for
the one-supermarket reset. It is a coordination document, not a separate product
scope.

## Audited Delivery State

This snapshot was reconciled on 2026-07-16 against `origin/main` at
`ab7847b5c0e9926d768c8d34a4aea689a4a452af`, the current worktree inventory,
plan ledgers, and production-readiness evidence. Local `main` is stale and must
not be used to decide whether a spec is complete.

Delivery state and production readiness are separate:

- `FOUNDATION_ACCEPTED` means the completed foundation is available to
  downstream work under the current project direction. Do not reimplement it
  in a feature worktree. Its production-evidence gate may still be open.
- `IMPLEMENTED_MERGED` means the declared implementation is in `origin/main`.
  It is a provider, not a new implementation worktree.
- `IN_PROGRESS` means an existing branch/worktree owns the remaining work.
  Resume it; do not create a duplicate branch.
- `PLANNED` means the contract is accepted but implementation has not started.
- `DEFERRED` and `RETIRED` specs must not be dispatched.

| Specs | Audited delivery state | Execution consequence |
|---|---|---|
| V2-001, V2-004, V2-026, V2-050 | `FOUNDATION_ACCEPTED` | Consume the existing release, runtime/RLS/idempotency, auth/capability/audit, and route/generated-client foundations. Their historical readiness evidence does not authorize a feature worktree to rewrite them. |
| V2-001 repair lane | `IN_PROGRESS` on `codex/v2-001-repair` | Preserve and resume the existing repair worktree separately. Do not duplicate it or make downstream product work reimplement its fixes. |
| V2-024 | `IMPLEMENTED_MERGED`; declared slice is review-clean; production evidence remains blocked | Treat catalog/listing/price/stock as a frozen provider. Refresh readiness evidence separately; do not reimplement catalog in another spec. |
| V2-032 | `IMPLEMENTED_MERGED`; current-policy review refresh remains | Treat source-truth guardrails as a frozen provider. A review refresh is evidence work, not a new product implementation. |
| V2-029 | `IN_PROGRESS`; core merged; formal completion 9/13 | Resume `codex/v2-029-completion`. Complete Plan 12 Task 6, Plan 13, consolidated Plan 08, then Plan 09. |
| V2-033 | `IN_PROGRESS`; Plans 01-08 implemented and slice-review-clean off-main | The V2-029 merge is resolved locally at `73a69e8`; the branch is ahead of its remote. Resume that existing worktree and execute Plans 09-21. Do not recreate the completed parser slices. |
| V2-035, V2-025 | `PLANNED` | Start V2-035 after the V2-033 handoff is merged. Start V2-025 after V2-033, V2-035, and the narrow V2-068 stock-rebase core are available. V2-025 remains the sole structured publish gate. |
| V2-003, V2-010, V2-011, V2-012 Razorpay, V2-013, V2-014, V2-015, V2-016, V2-017, V2-018, V2-028, V2-067, V2-068 | `PLANNED` launch-core contracts | Create one worktree per spec in the order below. |
| V2-037 | `MERGED_INTO_V2_017` for Phase 1 | Consume it inside the V2-017 one-store setup/readiness worktree; do not create a second onboarding worktree. |
| V2-022 | `PLANNED_DISABLED_FOUNDATION_ONLY`; bounded-plan amendment required | Before V2-066, plan only provider/prompt registries, fake provider, scrubber, provider-SDK denylist, cost-guard seam, safe audit/metrics, disabled cache seam, and the V2-066 image prompt/action. Exclude Magic List tables, routes, jobs, and UI. |
| V2-049 | `PLANNED_ENGINEERING_START_GATED`; no implementation plan found | V2-066 needs a bounded reserve/settle/release provider-cost contract before live generation can dispatch. |
| V2-051 | `BLOCKED_CONTRACT_DECISION`; planned/unstarted | V2-066 needs only its named event schema/producer contracts first; the full event platform remains non-blocking for Phase 1. |
| V2-052 | Implementation-ready foundation subset planned; production enforcement disabled | V2-066 needs explicit retention bindings for its tables, events, logs, and media. Do not enable destructive retention enforcement under the image spec. |
| V2-066 | Accepted contract; `BLOCKED_PLANNING_PROVIDER_CONTRACTS` and production off | Dispatch only after the bounded V2-022/V2-049/V2-051/V2-052 provider contracts above and V2-024/V2-029/V2-025 inputs are accepted. It is not an initial-pilot blocker. |
| V2-038, V2-039, V2-040, V2-045, V2-059, V2-069, V2-070, V2-071, V2-072, V2-073 | `PLANNED` non-launch follow-ons | Dispatch only after launch-core providers are merged and a named rollout includes the spec. |
| V2-012 PhonePe, V2-030 | `RETIRED` | Never dispatch for Phase 1. |
| V2-034, V2-036, V2-057, V2-065 | `DEFERRED` | Preserve as future references; never make them Phase 1 blockers. |

## Worktree Execution Contract

Every spec worktree uses this contract. Individual specs point here instead of
duplicating a manifest or creating a second composition framework.

1. Read `AGENTS.md`, `docs/agent-guides/v2-foundation-spec-usage.md`, this map,
   the owning spec, and any existing plan index before editing.
2. Use Ponytail in full mode. Reuse the accepted foundation and stop at the
   smallest implementation that satisfies the spec. Do not add feature-capsule
   manifests, generated module registries, a contract repository, a migration
   allocator, or another flag platform unless a concrete accepted spec requires
   that repository-level mechanism.
3. If the state is `IN_PROGRESS`, resume the named branch/worktree. If it is
   `IMPLEMENTED_MERGED` or `FOUNDATION_ACCEPTED`, consume it. Create a new
   worktree only for `PLANNED` work included in the current execution wave.
4. Base a new worktree on the latest accepted integration commit containing
   every hard provider listed for that wave. Do not start all specs from one
   permanently frozen commit, and do not use the stale local `main` branch.
5. One spec owns one delivery worktree. Use one delivery branch and draft PR by
   default. When an accepted spec explicitly requires an early provider merge,
   use sequential, non-overlapping PR tranches from that same worktree; never
   run competing branches against the same files. V2-068 uses this exception:
   merge its stock/rebase core first, then start its cart/checkout tranche from
   the accepted integration base after V2-025/V2-003/V2-014/V2-067 land.
6. Extend V2-004/V2-026/V2-050 in their established locations. A consumer may
   define a narrow consumer-owned interface and test fake when its provider is
   not merged, but it must not create a parallel service, schema authority,
   auth layer, API client, event platform, or generic adapter framework.
7. Keep schema changes additive where practical and use the repository's
   existing timestamp-plus-spec migration naming. Rebase before merge and run
   the existing migration collision/drift gates; no reserved-range registry is
   introduced by this coordination change.
8. Domain guards default off and preserve reads, audit, repair, and existing
   orders. V2-048 is not a Phase 1 dependency. A guard never weakens RLS,
   tenant/outlet scope, capability checks, idempotency, audit, privacy, money,
   or source-authority rules.
9. When a real missing foundation seam blocks more than one spec, stop and
   propose one small foundation-delta worktree. Feature branches must not hide
   foundation rewrites inside their owned scope.
10. Merge eligibility requires fresh verification with exact commands, exit
    codes, summaries and artifacts, followed by the repository-mandated
    independent review. Cross-spec journeys run after the required providers
    are composed; they do not reopen completed provider worktrees.

The first commit in a new implementation worktree must add or confirm a bounded
plan that records: hard providers, owned paths, forbidden dependencies,
contract seams, migration names, generated-contract ownership, default-off
guard behavior, verification commands, and the integration journeys that
become runnable after merge.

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

## Order Of Execution

The numbered waves are merge-order constraints. Specs on the same bullet may
run in parallel only when they do not edit overlapping owned files.

1. **Reconcile the accepted providers.** Keep V2-001/V2-004/V2-026/V2-050,
   V2-024, and V2-032 closed to feature reimplementation. Resume the existing
   `codex/v2-001-repair` worktree and refresh other outstanding evidence/review
   gates only in separately scoped work.
2. **Finish existing work before creating replacements.** Resume V2-029 and
   V2-033. The merged V2-029 readiness and safe-byte contracts unblock the
   remaining V2-033 plans; V2-029's cache/backup/readiness completion work does
   not require V2-033 to duplicate those contracts.
3. **Close import-to-publish prerequisites.** Merge V2-033, then implement
   V2-035. In parallel with V2-035, implement V2-068 Tranche A: only the
   stock-account and imported-on-hand rebase core that depends on the merged
   V2-024 provider. It does not create order commitments. Then implement V2-025
   through atomic apply. V2-035 stays advisory; V2-025 alone approves
   structured data and calls the V2-068 rebase command.
4. **Build independent launch-core providers.** Plan and implement V2-014
   serviceability, V2-067 customer context, V2-003 order lifecycle, and V2-018
   Postgres search. These may run in parallel against the accepted foundations
   and merged catalog/import contracts.
5. **Compose stock, checkout, and money.** Complete V2-068
   cart/quote/atomic-order-admission behavior after V2-025, V2-067, V2-003, and
   V2-014 contracts are stable. Then implement V2-012 Razorpay/manual payment
   against the V2-003 order contract. Live money remains gated until provider
   evidence passes.
6. **Deliver operations and fulfillment.** Implement V2-028 delivery-task
   authority, then V2-013 operator control, V2-011 pending-feed notifications,
   and generated-client-backed V2-010 customer, V2-016 picker, and V2-015 rider
   slices. V2-017, incorporating the active V2-037 stock-source step, closes
   the one-store launch checklist after these providers expose real readiness
   evidence.
7. **Add image and rich discovery separately.** First accept bounded provider
   plans: the V2-022 gateway-only subset listed above with no Magic List, the
   V2-049 reserve/settle/release seam for the image action, the V2-051 V2-066
   event schemas, and the V2-052 V2-066 retention bindings with enforcement
   disabled. Then implement V2-066 after V2-024/V2-029/V2-025 are stable.
   V2-069, V2-070, V2-071, and V2-072 may proceed as separate default-off
   rollouts when their listed catalog, context, serviceability, delivery, and
   privacy providers exist.
8. **Add recovery and optional products last.** Implement V2-039 and V2-059,
   then coordinate V2-038 and V2-040. V2-045 and V2-073 are last. None blocks
   the initial pilot.

Never schedule retired V2-012 PhonePe or V2-030, or deferred V2-034, V2-036,
V2-057, and V2-065, as part of these waves.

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
