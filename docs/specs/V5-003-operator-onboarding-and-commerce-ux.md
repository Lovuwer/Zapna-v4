# V5-003 — Operator onboarding and commerce UX

## Status And Authority

This specification defines the intended supermarket-owner and Operator user experience spanning account entry, first store setup, first catalog publication, recurring inventory work, and the core Phase 2 Operator commerce surfaces.

It is a UX/product contract. It does **not** replace the business-authority rules in V5-002 for catalog/import behavior, nor any accepted commerce/fulfilment contract. Where a screen exposes those behaviors, the underlying server-owned rule remains authoritative.

The implementation target is the real Zapna Operator web product, not a fixture-only demo. A throwaway prototype may be used to validate layout, but production implementation must reconnect to the real generated clients, persisted server state, and existing capability boundaries.

## Current Pilot Implementation Slice

The current implementation milestone intentionally proves **one thing only**: an Owner of an already-created pilot supermarket can use the production Operator experience to turn a real supermarket inventory export into a real published customer catalog.

For this milestone, the Owner starts from an already-provisioned pilot Supermarket and Outlet and opens the configured pilot Operator runtime. Production authentication, device/session bootstrap, and related identity hardening are deliberately deferred for this acceptance proof; the runtime is still bound server-side to one existing pilot actor and exact Supermarket/Outlet scope, and downstream authority remains server-owned. The Owner completes this narrow path:

`open configured pilot runtime -> upload inventory -> confirm detected table / Source Product Identity -> review and explicitly confirm the first Mapping Profile, resolving only genuine mapping exceptions in detail -> durable catalog preparation -> Ready / Needs attention / Excluded review -> actual customer preview -> publish Ready products -> verify those exact products in the real Customer app`

This slice does **not** require productionizing the rest of the prototype before the catalog proof can pass. Store creation, public self-service signup, location/serviceability setup, fulfilment configuration, pickup admission, Razorpay Route, printer transport, team provisioning, new-order notification delivery/preferences, account-menu work, recurring inventory, and broader Operator-workspace behavior are deferred unless a separate issue explicitly brings them into scope.

Where deferred prototype options remain visible in the production shell, they must be clearly unavailable or non-actionable. They must not simulate successful backend mutations, persist fake state, or block the catalog publication proof. In particular, prototype-only Razorpay state must not gate publication for this milestone, and pickup must not be presented as an admitted production fulfilment mode unless a real server-owned pickup contract exists.

The prototype remains the executable UX reference for visual hierarchy, copy, interaction patterns, and the intended future product. It is **not** a mandate to build every demonstrated backend now. Production work should deepen or compose the existing Operator modules and generated-client interfaces at their current seams rather than create parallel catalog/import authority or speculative backend abstractions.

Passing this milestone proves the first real catalog-publication vertical slice. It does **not** by itself claim that every later recurring-inventory or Phase 2 gate is complete; those remain governed by their own issues and the V5-002 acceptance documents.

V5-004 defines the binding Issue #83 pilot first-catalog proof, including the V5-owned import/source-evidence composition and the temporary authless-but-server-owned pilot entry. It is only a bounded subset of the full Phase 1 Owner Run and does not change the future protected-entry direction described later in this specification.

The full V5-003 product contract below remains the intended direction. This section only narrows the **current implementation milestone**; it does not delete or redefine future product decisions.

## Problem Statement

The current Operator dashboard exposes too much backend lifecycle and acceptance-test vocabulary directly to supermarket staff. Import setup is split across multiple stitched-together flows, technical evidence occupies primary screen space, the operator is asked to reason about system concepts such as mapping runs and apply phases, long-running work lacks useful persisted progress, and catalog review still resembles a diagnostic console rather than an exception-oriented business workflow.

Zapna needs one coherent experience from first account entry through everyday operation. The product should feel as disciplined and legible as Stripe onboarding: focused steps, one obvious primary action, progressive disclosure, precise status communication, and technical detail available without becoming the primary interface.

## Product Goal

A supermarket owner should be able to go from first access to a live, operational Zapna store without needing to understand Zapna internals.

The target journey is:

`invite or future signup -> OTP -> basic store identity -> inventory upload -> catalog preparation -> fulfilment choice -> outlet/location -> Razorpay Route payment setup -> review -> actual customer-store preview -> business/invoice details -> publish -> go live -> Operator Overview -> recurring inventory -> order/picker/dispatch/rider visibility`

The first-run journey should get the owner to visible product value quickly. Inventory upload begins early rather than forcing the owner through a long administrative form before Zapna demonstrates what it can do.

## Governing UX Principles

1. **The operator's job defines the UI.** Use supermarket language such as Inventory, Products, Orders, Delivery, and Needs attention. Do not use parser, provider, mapping-run, apply-job, server-version, hash, or proposal lifecycle terminology as the primary employee experience.
2. **One primary action per focused step.** Secondary actions exist only when necessary and must be visually subordinate.
3. **Progressive disclosure.** Technical evidence, diagnostics, provider details, hashes, IDs, and low-level audit material live behind a secondary `Technical details` or equivalent surface.
4. **Safe work proceeds.** A small exception set must not force the operator to review or block thousands of safe products.
5. **Waiting is honest.** Use real persisted stage/count progress when the system knows progress. Never simulate time-based progress for import or enrichment.
6. **AI is infrastructure, not theatre.** Mention AI only when transparency or consent matters. Do not market routine steps as “AI-powered”.
7. **The customer result is visible before publication.** Preview must use the real customer-facing projection/components/data shape, not a spreadsheet-like approximation.
8. **Recurring work should feel easier than first-time work.** A recognized export shape should bypass first-import mapping and only surface genuine differences or new work.
9. **Operational state beats analytics theatre.** The default dashboard prioritizes whether the store is open, whether orders are moving, whether inventory is current, and whether anything needs human attention.
10. **No AI-generated SaaS aesthetic.** The product must not rely on decorative gradients, glassmorphism, floating blobs, gratuitous cards, fake metrics, excessive icon tiles, or meaningless motion to feel polished.

## Actors

- **Owner** — initial supermarket authority; completes setup and high-risk configuration.
- **Operator** — day-to-day web user for inventory, catalog, orders, fulfilment and exceptions.
- **Picker** — separate operational role that self-claims picking work.
- **Rider** — separate operational role that self-claims released Delivery Runs.
- **Customer** — sees only the published customer-facing projection and admitted-order state.

## Entry And Identity

### Future protected invitation entry

The intended protected pilot/product entry remains invitation-led once production identity/session infrastructure is in scope. It is **not** required by the current Issue #83 pilot first-catalog proof, whose temporary authless-but-server-owned entry is defined by V5-004.

Primary screen:

- Zapna brand mark.
- `Welcome to Zapna`.
- Copy states that the owner has been invited to set up the named supermarket.
- Mobile number verification is the first protected-entry action once this identity flow is enabled.

### Future self-service entry

Future public onboarding may begin with `Start selling with Zapna` and mobile number entry.

The V5-003 UI prototype deliberately exposes an `I have an invite / Start a new
store` switch so both entry treatments can be compared in the same runnable
artifact. The invitation path remains the default pilot state; this prototype
switch is a design exploration and does not mean public self-service has shipped.

After identity verification, invitation and future self-service flows converge into the same onboarding engine. The implementation must not create two divergent long-lived setup experiences. This future protected-entry rule does not add an authentication prerequisite to the current V5-004 proof.

### OTP

- OTP belongs to the protected-entry flow and is deferred for the current V5-004 pilot first-catalog proof.
- Mobile field first, then a focused 6-digit code state.
- Use one clear primary action.
- Resend/correction are secondary.
- Never place raw phone/OTP material in URLs or visible diagnostics.
- Error copy must be user-facing: invalid/expired code, rate limit, or temporary service unavailability.

## Focused Onboarding Shell

During initial setup, do not show the full permanent Operator sidebar.

The default shell contains:

- Zapna mark/wordmark in the top chrome.
- Optional Help action.
- A restrained progress indicator for the current setup task family.
- A centered focused content region.
- A consistent back affordance where reverse navigation is safe.
- One primary action aligned consistently across steps.

Screens that genuinely need more width may expand the content canvas, specifically:

- outlet map/serviceability;
- column/table correction;
- catalog review;
- customer-store preview.

## First-Run Sequence

The target value-first order is:

1. Verify owner.
2. Confirm customer-facing store name and essential contact.
3. Upload inventory early.
4. Detect/confirm the product table and Source Product Identity.
5. Review the proposed Mapping Profile as a summary and explicitly confirm it; only uncertain mappings require detailed exception work.
6. Begin server-owned catalog preparation.
7. While preparation continues, configure outlet location, delivery area, operating hours, commercial terms, and basic order behavior.
8. Review Ready / Needs attention / Excluded outcomes.
9. Preview the actual customer store.
10. Complete any legally required activation details that have not already been satisfied.
11. Publish Ready products.
12. Enter the live Operator workspace.

The product may vary exact screen ordering when server state makes a later step ready earlier, but it must preserve the principle that the owner reaches visible catalog value quickly and is not forced through unrelated administration first.

## Store Identity Setup

During initial setup, ask only for operationally required information.

Primary fields:

- customer-facing store name;
- customer-support/contact phone where required;
- operating contact where distinct and required.

Do not front-load optional branding, long descriptions, tax data, invoice detail, or staff management merely because settings pages often contain them.

Store logo may be optional and skippable.

## Business / Legal Details

Legal, GST, invoice, or seller details should appear when they become an activation requirement rather than as the first onboarding screen.

When required before commerce activation, present them as a focused `Business details` step close to Go live and explain why they are required.

## Inventory Upload — First Import

### Initial upload screen

Primary copy should be concrete:

- heading: `Add your products`;
- support: upload the CSV/XLSX export the supermarket already uses;
- one prominent file drop/choose control;
- accepted formats and practical file guidance beneath it.

Do not ask the owner to choose internal import kinds such as `stock_sheet` or `fresh_produce_sheet` unless a real user-facing distinction is unavoidable.

### File inspection

After upload/inspection, summarize the detected structure:

- file name;
- detected sheet;
- detected header row;
- number of product rows;
- recommended Source Product Identity with a real example.

Example outcome:

- `6,308 products found`
- `Sheet: ITEMS`
- `Header row: 1`
- `We recommend Item Code to recognise your products next time.`

Primary action: `Looks right` or `Continue`.

Secondary action: `Change table`.

### Source Product Identity

A store-defined numeric item code such as `1000` is a valid Source Product Identity when it is the store's stable product key. Do not imply that numeric item codes are GTINs.

The UI must distinguish:

- Item Code / Source Product Identity;
- Barcode;
- validated GTIN.

When Zapna recommends Item Code, explain the benefit in user terms: it lets Zapna recognise the same product in future uploads.

## Column Mapping

The primary mapping UX is exception-first.

Default state:

- summarize how many columns were matched automatically;
- show only uncertain mappings as required decisions;
- provide representative source samples next to uncertain fields;
- allow the user to inspect all mappings if desired without making that the default workload.

Example:

`We matched 7 of 8 columns.`

`This column needs your help.`

Do not make the operator review every known mapping row merely because the backend has a complete Mapping Profile.

## AI Transparency

Before the first provider request for a new export shape, tell the owner that Zapna may use AI to understand unfamiliar product structure and that only a bounded sample of column names and representative product data is used where necessary.

The message must make clear that Source Product Identity, GTIN/barcode evidence, price, MRP, stock, and regulatory/source facts remain server/source controlled.

After this disclosure, do not repeatedly surface Gemini/provider branding during normal work.

## Catalog Preparation / Waiting Screen

Long-running catalog work is server-owned and resumable. The browser is not the authority.

The waiting screen must show real persisted stages/counts such as:

- products found;
- known catalog products reused;
- products requiring enrichment;
- products durably processed out of the actual candidate total;
- current stage such as name cleanup, category organization, Product-family reconciliation, or final checks.

Example:

- `6,308 products found` — complete;
- `421 matched with known products` — complete;
- `3,901 / 5,887 products prepared` — active;
- `Building product families` — upcoming.

The screen must state that the owner can leave or close the page and Zapna will continue.

No fake timer, indeterminate percentage, or client-only animation may be presented as work-completion evidence.

The throwaway prototype may demonstrate this with a small set of deterministic
saved-count snapshots that advance as the setup journey advances. That is a UI-state
simulation only: it must not continuously increase from elapsed wall-clock time or
pretend that a client timer is authoritative processing progress. Production counts
come from durable server state.

## Outlet Location And Delivery Area

Use a map-first flow rather than coordinate fields.

Sequence:

1. Search for the store with Google Places/search provider.
2. Select a suggested place/address.
3. Render the map with the Outlet pin.
4. Ask the owner to confirm the real entrance/location.
5. Allow pin adjustment.
6. Show the structured address separately and allow correction when required.
7. Render the configured Delivery radius visually.
8. Allow radius adjustment using a visual control plus a secondary precise-distance field.
9. Allow an example/test address to be checked where the server contract supports it.

Do not expose raw latitude/longitude as the normal UI.

The map circle is explanatory. Zapna's server-side serviceability decision remains authoritative.

## Fulfilment / Commercial Setup

The onboarding flow asks only for the minimum practical launch settings:

- minimum order value, stated in customer language and explicitly scoped to the enabled fulfilment methods;
- delivery fee;
- optional free-delivery threshold where supported;
- normal operating/delivery hours.

The prototype asks **how customers get their orders** before revealing dependent
settings. The Owner chooses exactly one presentation option:

- Delivery;
- Delivery + store pickup;
- Store pickup.

`Online payment` is not a store preference checkbox. Online payment availability
comes from the payment-provider setup described below. Cash on delivery is a
Delivery-only store policy and appears only when Delivery is enabled.

Pickup uses the store's normal operating hours by default. An optional `Use
different pickup hours` control progressively reveals `Pickup available from` and
`Pickup available until`; the first-run flow does not force owners to configure a
second schedule unless they need one.

The store's operating schedule is collected once in Store setup as a **weekly
schedule**, not one global opening/closing pair. Each weekday may be open with its
own hours or closed entirely; a store can therefore be open Monday-Saturday and
closed Sunday, or open Sunday only from `4:00 PM-8:00 PM`. A separate special-date
override list covers holidays and one-off trading days without rewriting the normal
week.

Pickup uses that per-day store schedule by default. Delivery hours are a separate
operational window and are intersected with the actual open hours for each day, so a
short Sunday automatically shortens what customers can book. Optional custom pickup
hours follow the same rule. All time-of-day controls use the canonical custom time
selector rather than browser/OS-native time picker chrome.

Dependent Delivery/Pickup fields animate in/out using the canonical controlled
reveal primitive. Hidden values remain preserved so temporarily changing the
fulfilment choice does not destroy prior configuration.

Do not force the owner to configure every Delivery-window record manually during first-run setup.

### Delivery windows

From the owner's delivery hours, Zapna derives understandable Morning / Afternoon /
Evening periods and shows the actual clock range beside each one. The capacity value
means the maximum number of **delivery orders Zapna should accept in that period**.
When the period reaches that limit, customers are offered another eligible period.
Store-pickup orders are not counted in these delivery limits.

A secondary `How many delivery orders can you handle?` affordance exposes the
per-period limits. Unfamiliar capacity concepts include a keyboard-, touch- and
hover-accessible contextual help control with a concrete example.

The rider limit `How many deliveries can one rider take at once?` remains visible in
the main Delivery section because it affects how Zapna groups delivery work; it must
not be hidden inside optional-looking per-period tuning.

Before continuing, the prototype validates customer-facing commercial policy rather
than only checking for non-empty fields: store/delivery/pickup end times must be later
than their start time, enabled Delivery/Pickup hours must fit the store operating
hours, money values must not be negative, active delivery-period limits must be whole
numbers of at least one, and rider load must be at least one. Invalid policy shows
plain-language inline consequences and blocks Continue.

Advanced preparation-lead and capacity tuning remain available later in Settings / Fulfilment.

### Automatic vs manual order acceptance

Present the decision in user terms:

- `Accept orders automatically — Recommended`
- `Review each order before picking`

Auto-accept is the default recommendation.

Manual acceptance must not be described as “no reservation”; the underlying commerce contract may already have committed stock/window capacity while waiting for Operator acknowledgement.

## Store Ordering Mode

Before first publication/activation, show `Not live yet` rather than asking the owner to choose Open / Busy / Paused.

After go-live, the Operator shell provides one compact store-state control:

- **Open** — normal admission;
- **Busy** — protects the nearest/current Delivery window while later eligible capacity may remain available;
- **Paused** — blocks new order admission.

The UI must not imply that Busy and Paused are synonyms.

## Rider Load / Delivery Run Setup

Initial configuration should use plain language:

`How many deliveries can one rider take at once?`

The chosen value controls the configured maximum Delivery Run stops.

Provide fast common presets plus a `Custom amount` choice. The Owner must not be
artificially capped at four stops by the presentation layer; an explicit custom
numeric value is available in onboarding and the later Settings surface.

Introduce the formal term `Delivery Run` in operational Fulfilment screens after context exists.

## Payments — Razorpay Route Prototype UI

After fulfilment/location setup and before Review, the prototype presents a
dedicated `Set up online payments` step using **Razorpay Route** as the approved UI
direction.

The primary question is where the store will receive online customer payments,
not whether online payment should be enabled. The UI shows:

- provider: `Razorpay Route`;
- provider-connection state: `Not set up`, `Under review`, `Needs attention`, or
  `Ready`;
- a `Set up with Razorpay` / `Continue in Razorpay` action when applicable;
- after Ready, the masked bank account for payouts and provider status;
- the separate Delivery-only COD policy where configured.

The owner may continue the rest of Zapna setup while Razorpay is `Under review`,
but the prototype's final Publish action remains unavailable until the payment
status is `Ready`.

This is **UI-only prototype state**. It does not create a Razorpay account, submit
KYC/business/bank data, call Route APIs, move money, create transfers, or perform
settlement/refund/reconciliation. Razorpay owns those external verification and
payment surfaces. This prototype decision does not replace or silently rewrite
production payment architecture/ADR authority; production integration is a
separate implementation decision.

## Staff Setup

Do not block the early catalog/value journey on full staff management.

After the store/catalog is substantially ready, a readiness/checklist surface may prompt the owner to add or provision:

- Picker;
- Rider;
- additional Operator.

Phase-specific identity/provisioning authority remains outside this UX spec.

## Catalog Review

The primary review model is:

- **Ready** — safe to preview/publish without item-by-item human approval;
- **Needs attention** — requires a human decision and remains unpublished;
- **Excluded** — invalid/unpublishable source evidence requiring correction.

### Review summary

Default view is a summary, not thousands of rows.

Show:

- Ready count;
- Needs attention count;
- Excluded count;
- a small representative sample of Ready products;
- clear primary next action.

### Needs attention

Provide a dedicated persistent queue grouped/filterable by reason where useful, including:

- name;
- category;
- Product family/grouping;
- catalog or GTIN conflict;
- imagery where applicable;
- other accepted source/presentation exceptions.

Do not mix safe Ready products into the primary exception workload.

An actionable exception must expose the decision it asks the Operator to make.
For example, a Category exception shows the proposed category in an editable
category selector before `Apply category`; the Operator is never limited to
blindly accepting a single hard-coded proposal.

### Excluded

Explain why a source row cannot publish and what source correction is needed. AI uncertainty alone is not an Excluded reason.

## Partial Publication

The owner does not have to resolve every exception before launch.

If 6,184 products are Ready while 92 need attention and 32 are Excluded, the flow may proceed with the Ready subset.

The primary CTA states the consequence, for example:

`Publish 6,184 products`

The unresolved subset remains unpublished and available for later work.

## Customer Store Preview

Preview must render the actual proposed customer-facing catalog projection using the same server-authored product data and, where practical, the same product components/layout logic as the live customer product.

The preview should let the owner evaluate:

- customer product name;
- image;
- category placement;
- variants/pack presentation;
- selling price/MRP;
- stock/orderability state;
- customer-facing grouping.

A desktop/mobile viewport switch may be provided.

Desktop preview is presented inside a restrained browser frame and mobile preview
inside a phone frame. These frames should use the available Operator canvas rather
than shrinking the customer product into a tiny crop. Scrolling inside the frame
represents the customer device/browser viewport itself; Review detail should
prefer normal page flow over a second cramped nested scroller.

Do not substitute a generic import-diff table as the primary customer preview.

If store pickup is enabled, preview copy may show that pickup is available beside
delivery. The preview remains presentation-only and does not create a second
commerce authority.

## Go Live

After successful publication/activation, show a restrained success state before entering the dashboard.

Required information:

- store is live;
- number of products visible;
- unresolved items remain hidden where applicable;
- `View customer store` action;
- `Open Operator dashboard` action.

Do not use confetti or theatrical celebration.

## Normal Operator Information Architecture

Primary navigation after onboarding:

1. **Overview**
2. **Orders**
3. **Catalog**
4. **Inventory**
5. **Fulfilment**
6. **Settings**

`Imports` is not the preferred primary label for recurring supermarket work; use `Inventory`.

## Overview

The Operator Overview is operational, not analytics-first.

Top-level state should answer within seconds:

- Is the store Open / Busy / Paused?
- Are orders currently moving?
- Is inventory current?
- Is anything waiting for human action?

Suggested visible facts:

- store name/location;
- current ordering-mode control;
- today's order count;
- today's sales where trusted commerce data exists;
- count of in-progress orders;
- `Now` breakdown such as Picking / Packed / Out for delivery;
- Needs attention summary;
- inventory last-updated timestamp;
- number of products currently online.

Do not add large decorative charts without an operational need.

## Unified Needs-Attention Workspace

Use one coherent human-action model rather than many unrelated alert systems.

The Overview may summarize:

- Catalog attention;
- Inventory discrepancies or failed updates;
- Delivery issues.

Differentiate:

- **Action required** — a product/order/operation is blocked or unsafe until a human acts;
- **For your review** — non-blocking work that can safely wait.

Toast/banner notifications may acknowledge immediate events, but persistent work belongs in the attention workspace.

New-order acknowledgement is a first-class immediate event. The Operator may enable
or disable new-order notifications and an optional sound. When automatic acceptance
is enabled, the alert should say that the order was accepted automatically and give
the order number plus a direct `View order` action. Sound is an attention aid, not a
replacement for visible status or the Orders workspace.

## Inventory — Recurring Snapshot UX

Recurring inventory should feel substantially simpler than onboarding.

Primary screen shows:

- current online product count;
- last successful update time;
- `Upload today's stock file` or equivalent action;
- recent inventory updates/history.

When the export shape matches a trusted Mapping Profile:

- do not show the mapping wizard;
- say that Zapna recognizes the file where useful;
- match stable Source Product Identities;
- apply deterministic known-product stock/price changes;
- identify only genuinely new/materially changed products for preparation.

Example summary:

- `6,281 existing products updated`
- `11 new products need preparation`

If the enrichment provider is unavailable, known deterministic updates still succeed and new/unresolved products wait.

A byte-identical or semantically identical recurring snapshot should be close to a no-op beyond import/audit history.

## Catalog

Catalog is the product-presentation workspace after publication.

Primary capabilities represented in the UX:

- search/browse products;
- see publication/orderability status;
- inspect Needs attention items;
- improve missing/placeholder imagery;
- resolve later presentation exceptions without rerunning the whole import.

## Product Image Improvement

Image cleanup is a targeted post-import Catalog workflow, not a bulk first-import phase.

Flow:

1. Product has missing/placeholder image or the Operator chooses improvement.
2. Operator uploads/takes a genuine photo of the exact product.
3. Zapna may perform constrained AI-assisted cleanup.
4. Show original and processed result for review.
5. Operator accepts or retakes/replaces.
6. Preserve provenance.

The UI must remind the user that cleanup must not change package identity, logo, printed claims, flavour, size, or container semantics.

## Orders

Orders should present current operational state in human terms and avoid server-version/debug facts in the primary card.

At minimum show:

- order number;
- fulfilment method (`Delivery` or `Pickup` where configured);
- time/window or pickup-collection window;
- current status;
- payment method (`Paid online` or `COD`) and total/COD due where relevant;
- line summary;
- relevant fulfilment state.

Pickup orders use an order-specific operational sequence:

`Accepted -> Picking -> Packed -> Ready for pickup -> Picked up`

The Operator should be able to distinguish this from the Rider-owned delivery
journey at a glance. Pickup UI in this prototype does not imply that the
production commerce contract has already implemented pickup admission.

Order-level print actions may be surfaced for operational evaluation:

- `Print bill`;
- `Print packing slip`;
- `Print pickup slip` for pickup orders;
- `Print delivery label` for delivery orders.

Settings owns the document configuration/preview fields and printer setup; Orders
and Fulfilment own the actual operational print affordances. Printer setup uses a
short operator-facing flow: choose USB or network/LAN, discover/connect, confirm the
selected printer, then run a test print. The production web app requires a local
print bridge/desktop helper for silent ESC/POS-style USB or raw network printing;
ordinary browser JavaScript is not treated as unrestricted printer transport.

In this prototype discovery, connection and test print are local UI states only and
never contact USB, LAN, a print bridge or a real printer. Printed previews may
prominently show the order number so staff can match a physical slip to an order at
a glance. Automatic printing remains opt-in/future policy rather than a default.

When auto-accept is enabled, a new admitted order may show:

`Accepted automatically — Ready for a picker.`

Manual-acceptance flows must clearly indicate that Operator acknowledgement is pending without implying that stock/capacity is uncommitted if the commerce contract has already committed it.

## Fulfilment And Delivery Runs

Fulfilment shows operational movement without making the Operator perform Picker/Rider actions owned by separate surfaces.

After Orders become Packed, Zapna may propose Delivery Runs by Delivery window and configured maximum stops.

The Operator can inspect/rearrange unreleased runs where the commerce contract allows it, then explicitly release a ready run.

Example presentation:

- `Delivery Run 12`
- `2 stops`
- `4–6 PM`
- ordered list of stops;
- `Release to riders` primary action.

After release, Rider claim/remaining-stop state becomes read-only Operator visibility.

Fulfilment may also expose a separate `Store pickup` queue for Packed/Ready for
pickup orders. This queue must not make pickup orders look like Delivery Run
stops or imply Rider ownership.

## First Operational Order Journey

For a cash-on-delivery Delivery order, the implemented product should support
this visible end-to-end sequence:

`Customer order -> admitted/auto-accepted -> Picker claims -> Picking -> Packed -> Delivery Run proposed -> Operator releases -> Rider claims -> COD collected -> Delivered`

An online-paid Delivery order follows the same fulfilment journey without a COD
collection state. A Pickup order follows the separate pickup sequence defined in
Orders and never becomes a Rider-owned Delivery Run.

The Operator UI must update from server-owned state. It must not synthesize fulfilment progress from elapsed time.

## Unavailable-Line Exception

When a Picker marks one line Unavailable:

- Order subtotal/total/COD due decreases according to the authoritative commerce result;
- the Operator can see that the order was adjusted;
- a Stock discrepancy/attention item is visible where owned by the commerce contract;
- missing physical stock is **not** silently returned to Sellable stock.

If every line becomes Unavailable, the Order may become Cancelled according to the commerce contract.

## Technical Details

Diagnostics that remain useful to support/engineering may include:

- opaque IDs;
- server versions;
- hashes;
- provider/batch metadata;
- request/audit references;
- exact mapping/profile revision data.

These must be available only in a secondary diagnostic surface and must not dominate the normal Operator workflow.

## Loading / Waiting Distinction

This spec distinguishes two classes of waiting:

1. **Data loading** — fetching a page/list/detail whose layout is already known. Use the visual-system skeleton pattern.
2. **Business processing** — parsing, mapping, enrichment, publication, reconciliation, or other durable work. Use real status/progress; do not use fake skeleton progress.

## Error Content Contract

Primary errors answer three questions:

1. What happened?
2. What work/data was preserved?
3. What can the user do now?

Example:

`We couldn't finish preparing 100 products.`

`Everything already completed is saved.`

`We'll retry this batch, or you can try again now.`

Technical provider/error codes belong under `Technical details`.

## User Stories

1. As an invited owner, I want to verify my phone and enter one setup flow, so that I can begin without understanding Zapna account internals.
2. As a future self-service owner, I want signup to converge on the same setup flow, so that Zapna does not feel like two products.
3. As an owner, I want to see one clear primary action on each setup step, so that I always know what to do next.
4. As an owner, I want Zapna to ask only for information needed at the current stage, so that setup does not feel like a long compliance form.
5. As an owner, I want to upload my existing CSV/XLSX early, so that I see Zapna create value before configuring secondary settings.
6. As an owner, I want Zapna to tell me what table and product identity it found, so that I can trust the import without reviewing parser internals.
7. As an owner, I want stable store item codes to remain valid product identities, so that custom/store-made products work even without GTINs.
8. As an owner, I want Item Code, Barcode and GTIN to be visually distinct concepts, so that I do not accidentally globalize an internal code.
9. As an owner, I want Zapna to auto-match known columns and ask only about uncertain ones, so that mapping takes seconds rather than becoming a spreadsheet exercise.
10. As an owner, I want a clear one-time explanation when AI is used, so that I understand what leaves Zapna without having AI marketing inserted throughout the workflow.
11. As an owner, I want catalog preparation to show honest persisted progress, so that I know whether work is advancing.
12. As an owner, I want to leave the page while preparation continues, so that a 6,000-product catalog does not trap me in one browser session.
13. As an owner, I want to search for my outlet on a map and move the pin, so that delivery starts from the real store entrance.
14. As an owner, I want a visual Delivery radius plus an exact distance control, so that service-area setup is understandable and precise.
15. As an owner, I want the server to remain authoritative for serviceability, so that the map is explanatory rather than a source of conflicting truth.
16. As an owner, I want to configure minimum order, fees and delivery hours in plain language, so that commerce setup is approachable.
17. As an owner, I want Zapna to propose Delivery windows/capacities, so that I do not manually create operational records before launch.
18. As an owner, I want auto-accept recommended and manual acceptance optional, so that the default pilot is low friction.
19. As an owner, I want to choose rider load in plain language, so that I do not need to understand the Delivery Run model before I have seen one.
20. As an owner, I want Ready / Needs attention / Excluded counts, so that I can immediately understand catalog health.
21. As an owner, I want Ready products to move forward without individual approval, so that supermarket-scale imports remain practical.
22. As an owner, I want Needs attention grouped by the reason I can act on, so that exception review is efficient.
23. As an owner, I want Excluded rows to explain the source-data problem, so that I know what must be corrected outside Zapna.
24. As an owner, I want to publish the Ready subset while unresolved products stay hidden, so that edge cases do not block launch.
25. As an owner, I want to preview the actual customer catalog before publication, so that I know what shoppers will see.
26. As an owner, I want a clear Go-live confirmation, so that I know exactly when my store becomes customer-visible.
27. As an Operator, I want Overview to tell me store mode, active orders, inventory freshness and attention needs immediately, so that I do not hunt across modules.
28. As an Operator, I want Open / Busy / Paused to have precise explanations, so that Busy is not confused with stopping all orders.
29. As an Operator, I want recurring inventory under an Inventory section, so that the label matches the business task rather than the ingestion mechanism.
30. As an Operator, I want recognized recurring files to bypass mapping, so that daily stock updates are fast.
31. As an Operator, I want known price/stock updates to apply even when enrichment is unavailable, so that AI downtime does not stop ordinary operations.
32. As an Operator, I want recent inventory history with clear outcomes, so that I can see whether today's stock update succeeded.
33. As an Operator, I want one Needs attention model across Catalog, Inventory and Delivery, so that I do not manage separate alert systems.
34. As an Operator, I want non-blocking review distinguished from Action required problems, so that urgency is obvious.
35. As an Operator, I want Orders to show operational state without server/debug fields, so that I can understand an order at a glance.
36. As an Operator, I want auto-accepted orders to clearly say they are ready for a Picker, so that I understand what happens next.
37. As an Operator, I want to see proposed Delivery Runs and release them explicitly, so that dispatch is controlled without manual rider assignment.
38. As an Operator, I want Rider claim and stop progress visible after release, so that I can monitor delivery without impersonating Rider actions.
39. As an Operator, I want an unavailable item to visibly reduce COD due, so that the order total remains understandable.
40. As an Operator, I want missing physical stock recorded as a discrepancy rather than restored to Sellable, so that the system does not fabricate inventory.
41. As an Operator, I want to improve missing product images later from Catalog, so that image work does not block initial publication.
42. As an Operator, I want AI-cleaned product photos shown beside the original before acceptance, so that genuine packaging is preserved.
43. As a support/engineering user, I want technical import diagnostics available on demand, so that supportability is preserved without burdening supermarket staff.
44. As any Operator user, I want loading, empty, success, warning and failure states to use consistent language and visual patterns, so that the product feels coherent.
45. As a keyboard/screen-reader user, I want every focused step and operational control to remain accessible, so that visual polish does not reduce usability.
46. As an owner, I want different hours for each weekday plus one-off holiday overrides, so that Zapna never offers delivery or pickup while my supermarket is actually closed.
47. As an Operator, I want an optional visible/sound alert for a new order with the order number and acceptance state, so that I can react without staring at Orders all day.
48. As an Operator, I want USB or network printer setup with a test-print step, so that printed bills/slips can be matched to Zapna orders without technical printer configuration jargon.

## Implementation Decisions

- Preserve real server/business authority. This spec primarily changes information architecture, presentation, workflow composition, and user-facing terminology.
- First-run onboarding uses a focused shell without the permanent Operator sidebar.
- The permanent Operator shell uses Overview, Orders, Catalog, Inventory, Fulfilment, Settings.
- Existing technical diagnostics remain available through secondary disclosure rather than permanent layout rails.
- Catalog review uses Ready / Needs attention / Excluded as the primary visible outcomes.
- Customer preview reuses the actual customer-facing projection/component logic where practical rather than maintaining a divergent mock storefront.
- Recurring inventory reuses persisted Mapping Profile/Source Product Identity intelligence owned by the catalog contract.
- Store availability uses a weekly schedule plus special-date overrides; fulfilment availability is constrained by the store's actual open hours for that day.
- New-order notifications are immediate acknowledgement only; durable work remains in Orders/Needs attention.
- Printer discovery/connection requires a production local bridge/helper seam; the prototype models only the UX states and never contacts hardware.
- A throwaway visual prototype must not perform real backend mutations. Production wiring must use existing generated clients and capability boundaries.
- Product behavior should be implemented as reusable UI-state/components rather than duplicating loading/error/success patterns per route.
- The visual contract, motion rules, skeleton treatment, responsive behavior, and Stripe-pattern mapping are defined in the companion V5-003 design-system specification.

## Testing Decisions

- Prefer the highest public product seam: browser-level tests of the real Operator routes and rendered behavior over tests of implementation internals.
- Preserve and extend existing Operator browser coverage for the import journey rather than inventing a parallel test harness.
- Add focused component tests only for reusable behavior that is difficult to assert economically at the browser seam, such as state-message selection, skeleton reduced-motion behavior, or complex attention filtering.
- Test user-visible terminology: prohibited backend terms must not reappear as primary UI labels in the normal flow.
- Test first-import happy path, mapping exception, durable waiting/resume, partial publication, and customer preview behavior.
- Test recurring recognized-file behavior separately from first import and verify that mapping is not reintroduced.
- Test Open / Busy / Paused copy and available actions against the accepted commerce semantics.
- Test weekly store hours including a closed day, a short Sunday, and a special-date override; delivery/pickup must never appear to extend beyond the effective store opening for that day.
- Test visible new-order acknowledgement with automatic/manual acceptance copy, preference-off behavior and reduced-motion; sound remains supplementary.
- Test USB/network printer setup as local prototype state only, including connected/test-print feedback and the explicit no-hardware boundary.
- Test unavailable-line adjustment through rendered Operator state using server-authored totals; do not duplicate order math in the UI test.
- Test keyboard navigation, focus visibility, meaningful headings/labels, error association, and reduced-motion behavior.
- Visual-regression or screenshot review is appropriate for the focused onboarding shell, map/serviceability layout, Ready/Attention/Excluded review, customer preview, Overview, and skeleton/loading states.

## Acceptance Criteria

The UX implementation is complete only when all of the following are true:

1. A first-time owner can identify the next action within one focused viewport throughout setup.
2. The first-run path does not require understanding parse runs, mapping runs, provider modes, server versions, hashes, apply jobs, or other backend lifecycle names.
3. Inventory is uploaded early in setup and the owner sees a clear detected-table/source-identity summary before trusting the import.
4. Known mappings are summarized and uncertain mappings receive the human attention; the default does not require reviewing every column.
5. Long-running catalog work uses real persisted counts/status and explicitly survives navigation/refresh.
6. The operator can configure Outlet pin/address/radius without entering raw coordinates.
7. Ready / Needs attention / Excluded are the primary review outcomes.
8. A safe Ready subset can proceed while unresolved items remain unpublished.
9. Customer preview reflects the actual proposed customer-facing projection.
10. The publication CTA states the number/consequence of products being published.
11. The live Operator shell uses Overview, Orders, Catalog, Inventory, Fulfilment, Settings.
12. Overview communicates ordering mode, current operations, inventory freshness, and human-attention needs without decorative analytics being required.
13. A recognized recurring export bypasses first-import mapping.
14. Known deterministic stock/price updates remain usable when enrichment/provider work is unavailable.
15. Open, Busy and Paused are communicated with their real distinct semantics.
16. The Operator can see proposed/released Delivery Runs and Rider progress without becoming the Picker/Rider action authority.
17. Unavailable-line order adjustment shows the authoritative reduced total/COD due and does not fabricate Sellable stock.
18. Product image cleanup remains a targeted later Catalog workflow with original-vs-processed review.
19. Technical diagnostics remain accessible but are not permanently occupying the primary Operator workspace.
20. Loading/empty/error/success patterns match the companion visual-system spec and work with keyboard, screen readers, reduced motion, desktop, tablet, and functional mobile fallback.
21. No primary screen depends on generic AI-SaaS decoration to establish hierarchy or perceived quality.
22. Weekly store hours support open/closed days, shorter day-specific hours and special-date overrides, and fulfilment copy makes clear that effective store opening always constrains customer availability.
23. A new order can produce a visible order-number alert with acceptance state and direct navigation, with optional sound that can be disabled independently of order processing.
24. Printer setup presents USB and network/LAN paths, selected-printer/test-print feedback and the production local-bridge concept without the prototype contacting real hardware.

## Out Of Scope

- Replacing or weakening server-side auth/capability checks.
- Inventing new commerce truth or client-side order/serviceability calculations.
- Real public self-service supermarket signup backend if it is not yet in accepted scope; the UX may reserve the entry shape.
- Full self-service staff-management backend where provisioning remains outside current phase authority.
- Building a new design-tool/Figma artifact as acceptance authority.
- Autonomous branded product-image generation from scratch.
- Analytics dashboards, campaign management, promotions, loyalty, advanced finance, or other unrelated Operator modules.
- Reimplementing Picker or Rider applications inside the Operator dashboard.

## Further Notes

The explicit visual benchmark is Stripe's product/onboarding discipline, not a literal clone of Stripe branding. Zapna keeps its own customer-app brand identity and customer-commerce vocabulary.

See the companion V5-003 design-system specification for the exact Stripe-pattern mapping, typography/color direction, motion/skeleton rules, component treatment, and anti-slop constraints.
