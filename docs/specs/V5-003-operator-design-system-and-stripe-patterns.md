# V5-003 Design System — Stripe-pattern Operator UI, motion and state

## Purpose

This document is the visual and interaction companion to `V5-003 — Operator onboarding and commerce UX`.

It defines how Zapna should express that product contract: visual hierarchy, component behavior, loading/skeleton treatment, motion, responsive behavior, and the explicit mapping from Stripe Apps design patterns to Zapna.

This is not permission to copy Stripe branding. The target is Stripe-level restraint, consistency, hierarchy and state communication using Zapna's existing brand system.

## Current Pilot Scope

The current production milestone is the narrow catalog-publication proof defined in the companion V5-003 UX specification: an Owner of an existing pilot store uploads a real inventory export, prepares/reviews it, previews the actual customer projection, publishes the Ready subset, and verifies those exact products in the real Customer app.

This design-system contract still describes the broader intended Operator product, but agents must not interpret the existence of a prototype screen, primitive, navigation item, or state as a requirement to productionize its backend in this milestone. Unsupported future areas may remain visibly present as clearly unavailable affordances; they must not fake successful state or block the working catalog path.

For the implemented catalog slice, reuse/deepen the existing production Operator modules and generated-client seams. Do not create a second import/catalog state machine merely to mirror prototype component structure.

## External Pattern Reference

Use the following Stripe Apps design-pattern families as explicit UX references.

### Layout

- Full-page apps
- Lists
- Filter controls
- Chart layout only when a real operational chart is justified

### Onboarding

- Onboarding
- Sign in
- Additional context
- Demo content only where clearly marked preview/example state is useful
- Redirect patterns only if a future external flow truly requires a new tab
- Sign out

### User actions

- Back link
- Action buttons

### Status

- Communicating state
- Empty state
- Loading
- Progress stepping
- Waiting screens

The implementation must adapt these patterns to Zapna's domain rather than reproduce Stripe component geometry blindly.

## Stripe Pattern -> Zapna Mapping

| Stripe pattern | Zapna usage |
| --- | --- |
| Full-page apps | Permanent Operator shell after onboarding: Overview, Orders, Catalog, Inventory, Fulfilment, Settings. |
| Onboarding | Focused first-run sequence from identity through Go live. |
| Sign in | Mobile number + OTP entry with minimal surrounding chrome. |
| Additional context | Technical/import diagnostics, AI-provider explanation, detailed evidence on secondary screens/disclosures. |
| Back link | Safe reversal to prior focused setup steps. |
| Action buttons | One dominant primary action per step; consequence-specific wording for publication/release/high-risk actions. |
| Communicating state | Ready / Needs attention / Excluded, Open / Busy / Paused, order/fulfilment states, import outcomes. |
| Empty state | No orders, no attention items, no inventory history, no excluded rows, no delivery issues. |
| Loading | Skeleton shimmer only for loading known UI/data structures. |
| Progress stepping | Setup-stage navigation and deterministic stage progress. |
| Waiting screens | Durable catalog preparation / long-running import work with real server-owned progress. |
| Lists | Orders, inventory history, attention queue, product exception results, Delivery Runs. |
| Filter controls | Needs-attention reasons, catalog/search, order states, inventory history where useful. |
| Chart layout | Not a default dashboard requirement. Only introduce when an operational decision genuinely benefits from a chart. |

## Patterns Explicitly Not Cargo-Culted

- Do not add settings-signin patterns when normal account identity already exists.
- Do not introduce external redirects unless a real third-party step requires leaving Zapna.
- Do not add demo-data banners to production operational data simply because Stripe documents a demo pattern.
- Do not add charts because Stripe has a chart pattern.
- Do not copy Stripe purple, Stripe logos, Stripe illustration style, or exact component chrome.

## Canonical Zapna Brand Direction

The Operator product must align with the existing customer-app identity rather than continue the current separate cream/green visual system.

Primary brand roles:

- **Chrome / near-black:** `#18181B`
- **Chrome deep:** `#0E0E10`
- **Primary amber fill:** `#FF8A00`
- **Amber text/accent ink on light surfaces:** approximately `#A45900`
- **Primary light surface:** `#FFFFFF`
- **Grouped neutral:** approximately `#F0F0F5`
- **Primary dark text:** approximately `#171A1F`
- **Muted text:** approximately `#696A6E`
- **Border/hairline:** approximately `#DADBDD` to `#E4E4E7`
- **Positive:** existing Zapna positive green (`#0B5B3B` family)
- **Alert/failure:** existing Zapna red (`#E53554` family)

Do not put white text on the hot amber primary fill where contrast is insufficient. Use the dark on-primary label already established by the customer brand system.

The implementation may formalize these into shared web tokens, but should not introduce a third independent Operator palette.

## Typography

Primary product font: **Instrument Sans** or the repository's already-approved equivalent if the final build pipeline requires another existing family.

Use monospace only for genuinely machine-like values such as:

- Item Code;
- GTIN;
- opaque support IDs inside Technical details;
- hashes/diagnostic data.

Do not use mono for:

- section labels;
- headings;
- navigation;
- ordinary status copy;
- form labels;
- normal buttons.

### Suggested hierarchy

- Page/task title: 28–36 px desktop, 26–32 px smaller screens, strong but not ultra-bold.
- Section title: 20–24 px.
- Body: 14–16 px with comfortable 1.45–1.6 line height.
- Form/control label: 13–14 px, medium weight.
- Secondary/meta: 12–14 px.

Do not rely on browser-default button/input typography.

## Layout Philosophy

### Focused onboarding

Use a centered focused canvas with generous white space.

Default content width should remain narrow enough to preserve focus, roughly in the 560–720 px range depending on the task.

Expand to a wider canvas only for information-dense tasks that genuinely need it:

- map/serviceability;
- table/mapping correction;
- catalog review;
- customer preview.

### Permanent Operator shell

After Go live, use a full-page application shell with stable global navigation and content region.

The shell should feel like the same product as onboarding, not a visual reset.

### Avoid nested-card architecture

Do not wrap every group in a rounded floating card.

Prefer:

- open whitespace;
- lists;
- divider-led sections;
- tables when appropriate;
- one purposeful panel/drawer when isolation is needed;
- a card only when the semantic object itself benefits from card grouping.

## Surface Geometry

- Default controls: modest radius, approximately 8–10 px.
- Product/customer content may retain existing customer-card radii where reusing real components.
- Pills are reserved for actual status/tag semantics, not used as decorative labels.
- Floating dialogs/drawers may use stronger radius/elevation than ordinary content.
- Shadows are primarily for elevation/floating layers, not every content group.
- Borders should be light hairlines rather than heavy boxes.

## Anti-Slop Rules

The following are prohibited unless a specific product need is documented:

- glassmorphism;
- decorative background blur;
- generic blue/purple gradients;
- random glowing orbs;
- abstract 3D grocery illustrations used as filler;
- sparkles to indicate AI;
- giant icon tiles for every piece of copy;
- repeated rounded card grids for unrelated information;
- fake line/bar charts;
- faux-terminal or developer-console aesthetics in the main Operator workflow;
- oversized marketing headlines inside operational tools;
- animated entrance of every dashboard section;
- meaningless status pills;
- “AI-powered”, “revolutionize”, “supercharge”, “seamless”, or equivalent generic marketing language in the product workflow.

If a screen feels visually empty, improve information hierarchy before adding decoration.

## Visual Interest

Use real product state as the main visual material:

- actual spreadsheet/table recognition;
- real product thumbnails;
- actual map and service radius;
- real Ready/Attention/Excluded counts;
- actual customer storefront preview;
- real order state;
- real Delivery Run stops;
- real before/after product image review.

The product should not need unrelated illustration to feel designed.

## Iconography

Use one restrained line-icon family consistent across the web product.

Icons are appropriate for:

- global navigation;
- search;
- upload;
- map/location;
- warning/failure/success where text remains primary;
- disclosure;
- back/forward navigation;
- common operational affordances.

Do not place icons beside every sentence.

Avoid colored icon tiles unless the accepted semantic pattern requires a contained status control.

## Primary And Secondary Actions

Each focused onboarding step has one primary action.

Low-risk navigation may use `Continue`.

Consequence-specific actions must state the outcome:

- `Publish 6,184 products`
- `Release to riders`
- `Pause orders`
- `Apply category`

Secondary actions remain visually quieter:

- Back
- Change table
- Use another number
- View technical details
- Skip optional step

Destructive/high-risk actions require clear confirmation/state treatment according to the underlying auth/step-up contract.

## Copy Voice

Zapna product copy is calm, short and concrete.

Prefer facts:

- `6,308 products found.`
- `We matched 7 of 8 columns.`
- `This column needs your help.`
- `3,901 of 5,887 products prepared.`
- `92 products will remain hidden until reviewed.`
- `6,281 existing products updated.`

Avoid hype and vague reassurance.

Error copy states:

1. what happened;
2. what was preserved;
3. what action is available.

## Skeleton Shimmer System

### Purpose

Skeletons represent **known visual structure while content is being fetched**.

They are not a representation of catalog/business-processing progress.

### Use skeletons for

- initial Operator Overview data fetch;
- order-list fetch;
- product-grid/list fetch;
- inventory-history fetch;
- inventory-file structure inspection once the upload is selected and the review anatomy is known;
- customer-preview initial render;
- product/image detail fetch;
- secondary panels whose layout is already known.

### Do not use skeletons for

- file upload transfer progress when byte progress is known;
- parser/mapping work;
- Gemini/catalog enrichment;
- publication/apply work;
- reconciliation;
- order/fulfilment progression.

Those use actual status/progress.

### Visual treatment

- neutral grouped/surface tones;
- low contrast between base and shimmer highlight;
- no bright white sweeping beam;
- shape approximates the final component anatomy rather than generic random bars;
- avoid showing too many exact fake rows when the eventual count is unknown.

### Transition

On data arrival, crossfade skeleton -> content in approximately 120–180 ms.

Do not scale/pop loaded content.

### Reduced motion

When `prefers-reduced-motion: reduce` is active:

- skeleton remains static;
- no shimmer translation;
- content may appear with no transition or a very short opacity change.

## Loading Vs Waiting

### Loading

Use when Zapna is fetching data that already exists.

Examples:

- `Loading orders`
- `Loading inventory history`

Use skeletons where structure is known.

### Waiting / Processing

Use when Zapna is actively doing durable work.

Examples:

- checking file;
- preparing products;
- retrying one failed enrichment batch;
- publishing catalog.

Show:

- current work stage;
- real count/progress where available;
- preserved/completed work;
- whether the user may safely navigate away.

Do not disguise processing as skeleton loading.

## Motion System

Primary animation layer: **Motion for React** or a comparable React-native declarative motion library selected by the implementing app.

The V5-003 coded prototype selects the open-source `motion` package via `motion/react` as that primary layer. Motion UI may be used as an interaction-pattern reference, but the prototype must not depend on Motion+ source/components. The useful patterns are restrained sheets/dialogs, disclosures, layout continuity, tabs, deterministic progress changes, skeleton/content handoff, and stateful actions rather than decorative showcase effects.

Anime.js is optional and reserved for a rare bespoke sequence where it clearly communicates catalog transformation better than the primary motion layer.

### Reusable interaction primitives

Once a Zapna interaction primitive exists, later implementation work must reuse or extend it instead of creating a parallel control.

- Every dropdown/select surface uses the shared `AnimatedSelect` primitive. It is built on the accessible Base UI Select primitive, with Zapna styling and restrained open/close/selection motion.
- Every time-of-day surface uses `TimeSelect`, which composes the canonical select instead of exposing browser/OS-native `input[type=time]` chrome.
- Actual tabsets use the shared `AnimatedTabs` primitive in its Base UI Tabs semantic mode (tablist/tab keyboard behavior plus the Motion indicator); simple two-state view switches use its switcher mode.
- Every draggable numeric range uses the shared `MotionSlider` primitive. It is built on Base UI Slider; the value tracks the pointer directly while Motion is reserved for thumb/value feedback rather than introducing drag lag.
- Mutually exclusive visual decisions such as Delivery / Delivery + Pickup / Pickup use the shared `ChoiceCard` primitive rather than checkbox-card reinvention.
- Boolean store policies use the shared `ToggleSwitch` primitive.
- Standalone acknowledgements use `CheckboxField`, backed by Base UI Checkbox and the canonical checked icon rather than native browser checkbox chrome.
- All product/interface icons go through the shared `Icon` mapping backed by `lucide-react`; feature code does not paste SVG icon paths or import a second icon family.
- Concise contextual `(?)` explanations use `HelpTooltip`, which must work on focus/press as well as hover.
- Dependent fields controlled by another choice use the shared `ConditionalReveal` primitive: approximately 180–220ms restrained opacity/layout continuity, no bounce or focus stealing, and instant/static behavior under reduced motion.
- Onboarding screen-to-screen content movement is owned by `SetupStepTransition`: the setup shell and progress rail stay spatially fixed while content uses one short opacity/subtle-position transition with no competing parent geometry animation.
- Workspace route/page movement is owned by one shared page-transition seam rather than per-screen entrance animations.
- The permanent Open / Busy / Paused control uses `StoreModeControl`, which includes consequence copy before selection plus change announcement/undo rather than a consequence-free bare select.
- Immediate new-order acknowledgement uses the shared `OrderNotification` primitive so order number, automatic/manual acceptance state, direct navigation, dismissal and reduced-motion treatment stay consistent.
- Existing shared Button, Disclosure, Skeleton, Field, Badge and Notice primitives are extended instead of copied.

The prototype keeps a machine-readable `ui-primitives.json` registry and exposes it through `npm run ui:list`. The local UI guard rejects duplicate select/time-picker, slider, checkbox/radio, tab, tooltip, setup-transition, icon-library, disclosure and primary/secondary-action implementations outside the canonical UI module; `dev`, `build` and `typecheck` all invoke the guard. This makes primitive reuse a repository invariant rather than an instruction future agents may overlook.

### Timing budget

- Micro interaction: approximately 120–180 ms.
- Ordinary UI transition: approximately 180–240 ms.
- Larger layout/state transition: approximately 250–400 ms.
- Long-running branded sequence: only when tied to real ongoing catalog work, never as completion evidence.

### Motion rules

- no bounce by default;
- no staggered reveal of every dashboard row/card;
- use motion for spatial continuity, disclosure, state changes, and focus;
- workspace navigation keeps one shared active indicator that moves between destinations; it must not disappear and regenerate as unrelated page decoration;
- do not animate static numbers continuously;
- progress bars animate only to newly received authoritative progress;
- prototype-only catalog progress may move between explicit deterministic snapshots as the setup state advances, but must never synthesize progress from elapsed wall-clock time;
- route/setup transitions should feel quick enough not to impede work;
- respect reduced-motion at every animation seam.

### Catalog-preparation signature moment

A restrained visual may transform source rows into product tiles as products become durably prepared.

Requirements:

- the visualization must remain secondary to real text/count progress;
- it cannot imply completion not reflected by server state;
- it uses real representative product data where possible;
- it stops/reduces under reduced motion.

## Progress Stepping

Use progress stepping for a bounded human task sequence, not the backend job graph.

Good setup labels are outcome-oriented, such as:

- Store
- Products
- Fulfilment
- Payments
- Review
- Go live

Do not expose parser/mapping/enrichment/job names as top-level steps.

When the exact flow can branch, show the current task family and completed outcomes rather than pretending every owner has an identical fixed nine-step sequence.

## Communicating State

### Catalog

Primary states:

- Ready
- Needs attention
- Excluded

### Store ordering

Primary states:

- Open
- Busy
- Paused

### Attention urgency

- Action required
- For your review

### Orders / fulfilment

Use domain states meaningful to staff, such as:

- New / Accepted
- Picking
- Packed
- Ready for dispatch
- Out for delivery
- Delivered
- Cancelled
- Delivery issue

Avoid raw enum formatting when a clearer customer/operator phrase exists.

## Empty States

Empty states are quiet and useful.

### Orders

`No orders yet`

Support copy explains that new accepted orders will appear here.

### Needs attention

`Nothing needs your attention`

Do not replace a good empty state with celebration artwork.

### Inventory history

`No inventory updates yet`

Primary action may point to the first upload when appropriate.

### Delivery Runs

`No runs ready to release`

Support copy explains that Packed orders in eligible windows will appear here.

## Lists And Filters

Use list/table structures when scanning/comparison is the job.

Good candidates:

- orders;
- inventory update history;
- Needs attention queue;
- excluded-source rows;
- Delivery Runs;
- product/catalog search results.

Filter controls should appear only when the unfiltered list is large enough or the task benefits from narrowing.

Prefer compact chips/selects/search with explicit labels. Do not create a dense filter toolbar for a ten-item list.

## Maps

The serviceability map is a real working surface, not decorative media.

Layout may become two-pane on desktop/tablet:

- controls/address/radius on one side;
- map on the other.

The visual Delivery-radius circle must be labelled as an explanation of the configured policy, not the client-side authority for serviceability.

## Customer Preview

Customer preview should visually look like the actual customer product, not the Operator design system pretending to be the customer app.

If the real customer app uses different card geometry or navigation, preserve that inside the preview frame.

The surrounding Operator chrome remains restrained and clearly identifies preview mode.

Use an explicit device frame so the viewport is legible as a viewport rather than
an arbitrary clipped card: desktop uses a restrained browser frame and mobile a
phone frame. Give the frame enough width/height to evaluate real product layout.
Any scrolling inside it represents the simulated customer browser/device and
must have a clear scroll/focus affordance.

For the mobile customer preview, keep a realistic phone-width customer surface and
make its internal density responsive to the frame rather than transform-scaling the
interactive storefront. The frame may be taller in Preview so more of the phone
composition is visible at once, but actual controls retain their practical
44px-class interaction sizing and the frame remains the only bounded scroll region.

Catalog Review itself should not be compressed into a tiny nested scrollbox just
to force the whole document into one screen. Prefer ordinary page flow for review
details; reserve bounded scrolling for real embedded viewports such as the
customer preview.

## Operator Overview Density

Do not fill the Overview with six equal cards.

Prioritize one dominant hierarchy:

1. store name + ordering mode;
2. current operational snapshot;
3. Needs attention;
4. inventory freshness;
5. secondary information.

Use dividers/lists/open layout rather than a default bento grid.

## Responsive Behavior

### Desktop

First-class experience for setup, inventory review, mapping, catalog review and fulfilment.

Setup progress uses the shared left-hand vertical progress rail. It is deliberately larger than the old horizontal stepper so progress reads as a stable navigation spine without consuming another full row of scarce vertical space. The rail is informational during first-run setup; future steps are not bypass links.

For ordinary laptop/desktop viewports, focused setup pages should show the complete primary task and its next action without mandatory document scrolling whenever the task is not intrinsically long. Vertical density is height-aware as well as width-aware: a 1366×768 or 1440×900 laptop must not inherit tall-desktop whitespace. Intrinsically longer Review content uses normal page flow rather than a cramped nested scroller. Customer Preview may scroll only inside the explicit browser/phone frame because that scrolling represents the simulated customer viewport.

### Tablet

First-class. Two-pane screens may remain side-by-side where space allows; otherwise stack with the active task first.

Keep the same shared vertical setup-progress rail at a narrower width. Focus View may compact both the surrounding Operator context and the setup rail, but must not create a second independent progress implementation.

Tablet uses an explicit density/layout mode rather than simply shrinking desktop spacing. Keep the current task, context, and primary action visible together when the available height permits it.

Weekly-hours rows, notification settings and printer setup must recompose rather
than merely shrink: day/time columns may tighten on larger tablets, while narrow
tablets stack the dependent time controls and printer connection choices before they
can create horizontal overflow.

### Mobile

Fully functional fallback.

Requirements:

- no critical horizontal overflow;
- tables may become compact lists or horizontally scroll only when the tabular relationship is essential;
- primary action stays reachable;
- map and control regions stack intentionally;
- navigation becomes appropriate compact mobile navigation rather than simply squeezing the desktop sidebar;
- dialogs/sheets respect viewport height and keyboard.
- the same setup-progress primitive adapts to a compact horizontal presentation; do not sacrifice a permanent left rail on narrow mobile widths.
- weekly store-hours controls stack to one column, while each time selector keeps a practical touch target;
- new-order alerts reflow the action below the order text rather than squeezing copy into vertical word fragments;
- USB/network printer setup choices and actions stack to full-width controls where needed.

The mobile fallback is not required to be the preferred workflow for a 6,000-row first import, but it must not become unusable.

## Focus And Accessibility

- visible focus ring on all interactive controls;
- correct heading hierarchy;
- programmatic form labels/instructions/errors;
- progress announcements use appropriate live-region behavior without flooding screen readers on every minor count increment;
- status colors are never the only cue;
- tap targets meet practical mobile sizing;
- all motion respects `prefers-reduced-motion`;
- dialogs/drawers manage focus correctly;
- skeletons do not create confusing accessible fake content; mark visual skeletons appropriately and announce the actual loading state once.

## Prototype / Variant Guidance

If a separate design/prototyping app is used before production implementation, evaluate three structural directions rather than three color themes.

### Variant A — Stripe Focus

- narrow centered focused onboarding;
- minimal surrounding chrome;
- one clear action;
- expanded canvas only for map/review/preview.

### Variant B — Live Context

- split layout where consequence benefits from always being visible;
- form/control region beside map, product transformation, or customer preview;
- preserve Stripe-like restraint rather than turning the side pane into decoration.

### Variant C — Focus View

- eventual Operator workspace may remain visible behind/around a dominant focused setup layer;
- useful for testing continuity between onboarding and normal operations;
- must not distract from the current setup action.

The likely final design may combine A's focus, B's contextual screens, and C's transition into the dashboard, but a prototype should test rather than assume that outcome.

## Prototype Evaluation Questions

1. Can a first-time owner identify the next action within five seconds?
2. Can they upload inventory without learning backend terminology?
3. Do they know what Zapna is doing while waiting?
4. Can they tell exactly what needs human attention?
5. Can they see what customers will see before publication?
6. Is the moment the store becomes live unambiguous?
7. Can they understand store/order health within three seconds on Overview?
8. Does recurring inventory feel routine rather than like onboarding again?
9. Are Busy and Paused clearly different?
10. Does any screen look like generic AI-generated SaaS?

If question 10 is yes, the design fails even if it is polished.

## Testing / Review Decisions

- Verify desktop, tablet, and mobile layouts in a real browser.
- Verify skeleton shimmer and reduced-motion static fallback.
- Verify focus order, visible focus, screen-reader labels and empty states.
- Perform screenshot/design review for onboarding shell, map, catalog review, customer preview, Overview, Orders/Fulfilment, and loading states.
- Review visible copy for banned backend/internal terminology.
- Review the implementation specifically for anti-slop violations: unnecessary gradients, card grids, icon tiles, decorative AI motifs, fake charts, excessive motion, and generic hype copy.
- For final visual acceptance, compare rendered implementation against the approved reference/prototype rather than relying only on unit/browser test success.

## Out Of Scope

- Copying Stripe brand assets/colors.
- Replacing Zapna's customer visual identity with Stripe's.
- Building animation that fabricates business progress.
- Adding charts/analytics for aesthetic completeness.
- Adding third-party component libraries solely to make the UI look “modern”.
- Making Anime.js, Motion, Radix or another library mandatory when the same accepted behavior can be achieved cleanly with the existing stack; choose dependencies based on implementation leverage, not fashion.
