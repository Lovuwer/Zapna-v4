# Zapna Operator V5-003 prototype

Throwaway interactive prototype for the V5-003 Operator onboarding and commerce UX.

This prototype intentionally uses local seeded state. It does **not** call the real OTP, Gemini, Google Places, catalog, order, Picker, Rider, or Postgres services, and it must not be promoted directly to production code.

## Current production milestone

The next production slice deliberately proves only the real catalog path for an already-created pilot supermarket:

`sign in -> inventory upload -> table/source identity -> exception-first mapping -> durable preparation -> Ready / Needs attention / Excluded -> customer preview -> publish Ready -> verify in the real Customer app`

Do not treat every simulated screen in this prototype as current implementation scope. Pickup, Razorpay Route, printer transport, team provisioning, notification delivery/preferences, account-menu work, recurring inventory, store creation/configuration, and the broader workspace remain future work unless a separate issue explicitly enables them. If a deferred option is shown in the production shell, it must be clearly unavailable and must not fake a successful backend mutation or block the catalog proof.

## Run

From this directory:

```bash
pnpm dev
```

The prototype runs on `http://localhost:4317`.

## Structural variants

The same simulated workflow is available in three layouts:

- `?variant=A` — Stripe Focus
- `?variant=B` — Live Context
- `?variant=C` — Focus View

Use the fixed prototype toolbar to change variant and jump between major demo states.

## Product contract

Primary source of truth:

- `docs/specs/V5-003-operator-onboarding-and-commerce-ux.md`
- `docs/specs/V5-003-operator-design-system-and-stripe-patterns.md`

The prototype is expected to demonstrate the complete visual journey from first access through catalog publication and the normal Operator workspace, including recurring inventory, delivery and store-pickup orders, Razorpay Route payment-setup/payout status UI plus Delivery-only COD policy, Fulfilment / Delivery Runs, local print-preview actions, store modes, attention states, targeted image cleanup, loading skeletons, and the unavailable-line exception. Razorpay status/settlement surfaces are local UI state only: no account creation, KYC submission, Route API call, transfer, settlement or other payment backend is implemented here.

The customer preview deliberately includes both orderable and currently unavailable sample products so stock/orderability is visible before publication rather than implied by a happy-path grid.

The prototype has a canonical interaction layer in `components/ui.tsx`: `AnimatedSelect` owns all dropdowns, `MotionSlider` owns draggable ranges, and Motion for React owns purposeful page/state motion. `npm run ui:guard` rejects raw select/range reinventions outside that primitive layer.

Interaction motion uses the open-source `motion` package (`motion/react`). It is intentionally restrained: step handoffs, sheets/dialogs, disclosures, tab continuity, product filtering, button feedback, and deterministic progress changes. The prototype does not use Anime.js or Motion+ source/components.

Settings includes a local-state Team access prototype so an Owner can add Picker, Rider, or additional Operator invites without implying that production identity/provisioning has been implemented.

## Important prototype rules

- Skeleton shimmer represents fetching existing content only.
- Skeleton shapes follow the UI being fetched and become static when reduced motion is requested.
- Catalog/import preparation uses explicit deterministic demo progress snapshots, never elapsed-time completion.
- `Ready`, `Needs attention`, and `Excluded` remain separate.
- `Open`, `Busy`, and `Paused` retain their distinct V5-003 meanings.
- Desktop and tablet preserve the focused/two-pane layouts where useful; narrow screens stack forms, maps, review summaries, image comparisons, and workspace actions without making the desktop sidebar the mobile navigation.
- No real commerce mutation occurs from this prototype.
- No backend lifecycle jargon is part of the primary user flow.
- No AI-SaaS decoration, glassmorphism, fake charts, or ornamental animation.
