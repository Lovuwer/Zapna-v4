spec_id: V2-016
title: Picker Expo App Device Pairing, Picking, Substitution, And Handoff
contract_status: rewritten_for_single_supermarket_phase1
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_enablement_status: BLOCKED_PENDING_IMPLEMENTATION_VERIFICATION_AND_INDEPENDENT_REVIEW
last_rewritten_at: 2026-07-13

# V2-016 Picker Expo App Device Pairing, Picking, Substitution, And Handoff

## Status And Purpose

V2-016 is the picker mobile app contract for `apps/picker-app`. It is rewritten
for the one-supermarket Phase 1 reset while preserving the long-term robust
store-picking operations vision.

Phase 1 implementation may support a supervised in-store picking pilot only
after generated clients, backend picking contracts, auth, domain guard config,
release channels, and verification commands exist. This spec is not a
production readiness approval.

The purpose of the app is to let authorized store staff view assigned orders,
mark item pick state, mark unavailable items, add a store-approved manual
substitution note, pack the order, and hand off to a rider through backend-owned
state.

## Current Tooling Evidence

Official documentation checked on 2026-07-04:

- Expo Router: https://docs.expo.dev/router/introduction/
- Expo SQLite: https://docs.expo.dev/versions/latest/sdk/sqlite/
- TanStack Query mutations: https://tanstack.com/query/v5/docs/framework/react/guides/mutations
- TanStack Query React Native guidance: https://tanstack.com/query/v5/docs/framework/react/react-native

Tool decisions for this spec:

- Use Expo Router typed routes as route inventory and deep-link targets.
- Use TanStack Query for picking server state, reconnect/focus refetch, and
  generated-client mutation wrappers.
- Use SQLite only for non-secret order display cache, approved offline draft
  metadata, idempotency metadata, and support-safe diagnostics.
- Use SecureStore only for approved session/device secrets.

## Long-Term Product Contract Preserved

The long-term picker app remains a robust operations tool. This spec does not
reduce that ambition.

Long-term V2-016 includes:

- Device pairing, staff auth, assigned order lists, item scanning, barcode
  evidence, scale evidence, unavailable state, substitution policy, customer
  consent states, pack readiness, bag/seal evidence, rider handoff, offline
  conflict handling, support bundles, release rollback, and audit.
- Future hardware integration, store-edge evidence, managed devices, native
  security, scanner/scale certification, substitution automation, cold-chain
  controls, and advanced recovery only when owning specs explicitly reopen them.

The picker app never becomes source of truth for catalog, stock, price, order
state, payment, refund, substitution approval, customer consent, pack readiness,
handoff confirmation, audit, support decisions, inventory adjustment, or POS
behavior.

## Phase 1 Pilot Slice

Phase 1 is a thin store-picking loop for one supermarket and one outlet.

Phase 1 includes:

- App bootstrap, version-policy check, auth/session guard, picker role guard,
  optional simple paired-device guard if the backend enables it, and backend
  guard status.
- Assigned order list for orders released by the backend into picking.
- Order detail with item names, pack sizes, quantities, notes safe for picking,
  and current backend order version.
- Per-line requests for picked quantity or picked state when backend marks the
  action eligible.
- Per-line unavailable request with backend-approved reason code.
- Optional manual substitution note only when the store/backend allows it. The
  note does not notify the customer, change price, change refund, or approve a
  substitute by itself.
- Pack request only when all lines are backend-terminal or backend-approved for
  manual operator handling.
- Handoff-readiness request after V2-028 creates and assigns a backend-owned
  delivery task; the picker app cannot create or assign delivery.
- Refetch/reconcile when network returns, app foregrounds, push/deep link
  arrives, or order version conflicts.
- Support-safe diagnostics for blocked, stale, failed, or revoked assignments.

Phase 1 excludes:

- Warehouse automation, broad hardware integration, scale certification, native
  mTLS, production scanner certification, local edge services, full substitution
  automation, customer consent automation, refund automation, route batching,
  inventory adjustments, and POS writeback.

## Rich-Commerce V2-059 Consumer Amendment

When V2-059 is implemented and its domain guards are enabled, the manual-note
fallback may be replaced for eligible ambient/unrestricted lines by a generated-
client substitution flow. The picker can request the current server-authorized
candidate set and propose exactly one returned candidate. The picker cannot
enter a listing manually, calculate price, approve for the customer, or bypass
stock/restriction/temperature checks.

The line remains unresolved and pack/handoff stays blocked while a proposal is
pending, accepted-but-uncommitted, removal-pending, expired-recovery, or operator
review. Only V2-059 reports explicit online customer accept/reject, and only
V2-003 commits the replacement/removal atomically. Silence, notification
delivery, picker/operator/support choice, saved preference, or offline replay is
not consent. Phase 1 manual-note behavior remains unchanged when V2-059 is off.

## UI-Design Handoff Gate

The user will design the final picker UI later. This spec does not define final
layout, visual language, staff copy, item-card behavior, scanner presentation,
handoff copy, iconography, animation, or component polish.

Implementation may create route shells, state contracts, test fixtures, and
data-bound prototype surfaces. Final picker screens must wait for user-provided
UI designs before visual acceptance or release screenshots are claimed.

## Route Inventory Only

The route names below are inventory and contract anchors, not final UI.

| Route key | Intended route | Phase 1 purpose | Required server facts |
|---|---|---|---|
| `bootstrap` | `/(app)/bootstrap` | Version, domain status, auth/session, picker/device posture | version decision, picker profile, picking guard state, device state |
| `login` | `/(auth)/login` | Picker auth entry through V2-026 | auth challenge state, session result |
| `pairing` | `/(picker)/pairing` | Optional simple device pairing/claim if enabled | pairing state, device state, allowed actions |
| `orders` | `/(picker)/orders` | Assigned orders released for picking | assigned orders, state, version, eligible actions |
| `order_detail` | `/(picker)/orders/[orderId]` | Item list and order state | order lines, quantities, line states, order version |
| `line` | `/(picker)/orders/[orderId]/lines/[lineId]` | Picked/unavailable/manual note actions | line state, eligible actions, reason codes |
| `substitution_note` | `/(picker)/orders/[orderId]/lines/[lineId]/substitution-note` | Manual note only when backend/store permits | note eligibility, policy state, blocking reason |
| `pack` | `/(picker)/orders/[orderId]/pack` | Request packed state | terminal line summary, bag/seal rules if enabled |
| `handoff` | `/(picker)/orders/[orderId]/handoff` | Request or view rider handoff readiness | delivery task/ref, handoff state, eligible actions |
| `support` | `/(picker)/support/[orderId]` | Support-safe recovery route | case eligibility, diagnostic id, support-required reason |
| `settings` | `/(picker)/settings` | Device/session/version/diagnostics | picker profile, device health, version policy |
| `blocked` | `/(system)/blocked` | Disabled, force upgrade, permission blocked, maintenance | stable reason code and allowed next action |

Unsupported or old routes must resolve through V2-050 force-upgrade or safe
blocked state without leaking unassigned order data.

## Server Authority And Generated Client Rule

All API calls must use V2-050 generated TypeScript clients produced from the
Go-emitted OpenAPI contract. Component-level raw HTTP, invented response shapes,
or hand-written route clients are forbidden.

Server authority:

- Backend owns assigned orders, item state, catalog/listing/stock/price facts,
  picked/unavailable acceptance, substitution policy, pack readiness, delivery
  assignment, handoff state, support decisions, and audit.
- The app requests picking transitions with idempotency keys and expected order
  versions; it displays only server-returned canonical state.
- Scanner input, local cache, push/deep link, and offline draft rows are hints
  or evidence only.
- The app must not mutate inventory, pricing, payment, refund, customer consent,
  substitution approval, delivery assignment, or POS state.

Every mutating request must include generated-client auth headers, idempotency
key, order id/line id, expected order version, request id/correlation id where
required, app/runtime/client version metadata, and support-safe device context.

## Phase 1 Picking State Contract

Backend-owned order picking states:

- `assigned`
- `picking`
- `blocked`
- `packed`
- `handoff_ready`
- `cancelled`
- `support_required`

Backend-owned line states:

- `pending`
- `picked`
- `unavailable`
- `manual_substitution_note_pending`
- `manual_substitution_note_recorded`
- `operator_review_required`
- `removed_by_backend`
- `substituted_by_backend`
- `conflict`

Picker-requested transitions:

| From | Picker request | Backend may return | Required guard |
|---|---|---|---|
| `assigned` | `start_picking` | `picking`, conflict, support_required | assigned picker/outlet, current version |
| `pending` | `mark_picked` | `picked`, conflict, support_required | line eligible, quantity valid, current order version |
| `pending` | `mark_unavailable` | `unavailable`, operator_review_required, conflict | backend-approved reason code |
| `unavailable` | `add_manual_substitution_note` | note recorded, blocked, operator_review_required | store/backend permits manual note |
| order with terminal lines | `request_pack` | `packed`, rejected, support_required, conflict | every line backend-terminal or operator-approved |
| `packed` | `request_handoff_ready` | `handoff_ready`, support_required, conflict | V2-028 delivery task exists and assignment state supports handoff |

Forbidden transitions:

- Pack with unresolved substitution or non-terminal lines.
- Handoff before backend packed/handoff readiness.
- Creating, assigning, or reassigning a delivery task from the picker app.
- Offline pack finalization or offline handoff confirmation.
- Local substitution approval, customer notification, refund trigger, or price
  adjustment.
- Inventory adjustment, stock correction, or POS writeback.
- Access to unassigned orders.

## Local State, Offline, And Conflict Rules

TanStack Query owns server-state caching and invalidation. SQLite may store
non-secret assigned-order display cache and approved draft metadata only; it is
never picking, pack, or handoff authority.

Queueable Phase 1 mutations are limited to owner-approved draft picking actions
where backend idempotency and expected-version rules exist. Pack and handoff
finalization are not queueable offline. If the app loses network, it shows stale
state, allows only backend-approved drafts, and refetches before any pack or
handoff request.

When the backend returns a version conflict, revoked assignment, changed line
state, cancelled order, or operator-review requirement, the backend response
wins and the app routes to the returned state.

SQLite must not store access tokens, refresh tokens, raw customer contact
details, payment data, provider data, raw OTPs, edge token bodies, private keys,
or raw barcode values unless a future approved retention spec explicitly allows
it for a narrow purpose.

## Phase 1 Data Contracts

The generated API contract must expose typed responses for:

- picker bootstrap/version-policy result,
- optional pairing/device state,
- assigned order list,
- order detail with line states,
- start picking result,
- mark picked result,
- mark unavailable result,
- manual substitution note result,
- pack request result,
- handoff readiness/result,
- support-safe diagnostic result.

Required stable state codes:

- `loading`
- `ready`
- `empty`
- `stale`
- `offline`
- `conflict`
- `revoked`
- `disabled`
- `denied`
- `permission_blocked`
- `maintenance`
- `force_upgrade`
- `support_required`
- `operator_review_required`
- `error_recoverable`

## Roles And Capabilities

| Actor | Phase 1 allowed actions | Forbidden actions |
|---|---|---|
| Picker staff | View assigned orders, request start/picked/unavailable/manual-note/pack/handoff actions when eligible | Access unassigned orders, mutate inventory/price/payment/refund/substitution consent/delivery state locally |
| Operator/store supervisor | Assign orders, resolve unavailable/substitution/recovery through operator surface | Use picker app to bypass backend owner decisions |
| Support actor | Case-scoped support tooling outside picker app | Browse raw secrets/customer/payment data or mutate order state without owning policy |
| Release owner | Controls EAS channels, rollout, rollback, force-upgrade policy | Enable pilot outside approved rollout evidence |

## Picker App Guards

The picker app reads domain-owned picking guard state from backend bootstrap and
route responses. These controls default closed until the owning picking/app
slice has implementation evidence, old-client behavior, audit, and rollback
path:

- `picker_app.enabled`
- `picker_app.pairing.enabled`
- `picker_app.assigned_orders.enabled`
- `picker_app.mark_picked.enabled`
- `picker_app.mark_unavailable.enabled`
- `picker_app.manual_substitution_note.enabled`
- `picker_app.pack.enabled`
- `picker_app.handoff.enabled`
- `picker_app.offline_drafts.enabled`
- `picker_app.support_entry.enabled`

Disabling a guard must stop new unsafe actions without hiding assigned orders,
audit trails, support visibility, or recovery routes.

## Future Features Retained Out Of Phase 1

Retained but out of Phase 1:

- Barcode scanner certification, scale evidence, local edge gateway, native
  mTLS, managed-device rollout, store-edge hardware, print evidence, and broad
  hardware support.
- Full substitution policy platform, customer consent automation, price
  difference handling, automated refunds, cold-chain controls, and advanced
  support recovery.
- Warehouse automation, batch picking, route optimization, inventory adjustment,
  POS writeback, and broad multi-outlet operations.
- Public app-store rollout and broad production picker operations.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Picker marks item unavailable after payment | Backend records unavailable state and returns required next action. Operator/backend recovery owns customer contact, refund, substitution, or cancellation. |
| Picker tries to pack while substitution is unresolved | Backend rejects pack with unresolved state; app displays returned blocker and cannot finalize locally. |
| Picker adds a manual substitution note | Note is stored only if backend/store permits it. It does not approve substitution, notify customer, change price, or refund. |
| Backend revokes assignment while app screen is open | Push/deep link/poll/focus refetch updates route to revoked; stale mutation returns conflict and backend state wins. |
| Offline draft conflicts with newer backend state | Replay returns conflict/support-required; app preserves backend state and routes to conflict review. |
| Customer, picker, and rider disagree about order state | Picker app refetches canonical backend order/picking state; local cache and notification hints lose. |
| Old app version hits unsupported route | V2-050 returns force-upgrade/unsupported route; app routes to blocked state without mutation. |
| Operator pauses new picking actions during incident | New picker mutations stop through picking guards; assigned orders remain readable with support/recovery states. |
| Search/catalog data differs from line item | Backend order snapshot and line contract win. Picker cannot change catalog, price, or stock. |
| Handoff requested before rider assignment exists | Backend returns not ready/support-required; picker app cannot create delivery assignment locally. |
| Phase 2 POS writeback fails after Zapna order succeeds | Picker app continues to show Zapna order state. POS writeback is not a Phase 1 app dependency. |
| Forbidden actor attempts unassigned order | Generated client receives authorization denial; app shows denied state and no order details. |

## Verification Evidence Required

Every implementation claim must record exact commands, exit codes, pass/fail
summary, and artifacts.

Required evidence:

- `git status --short` before and after edits or implementation work.
- Generated-client contract report proving no raw HTTP and no invented API shape.
- Route inventory test covering every route key and stable state code above.
- Picking transition fixtures for legal and forbidden transitions.
- Unavailable/manual substitution note tests proving backend recovery owns
  customer/refund/substitution decisions.
- Pack/handoff-readiness tests proving unresolved lines, missing V2-028 delivery
  task, stale versions, and offline state cannot finalize.
- Revocation/version-conflict tests proving backend state wins.
- Domain-guard tests proving disabled guards stop new unsafe actions while
  preserving assigned-order visibility and support routes.
- Storage/privacy tests proving SecureStore and SQLite allowlists/denylists.
- EAS development/preview smoke evidence before any closed pilot distribution.

## Definition Of Done

V2-016 is done for the Phase 1 spec rewrite when:

- Long-term robust picker operations vision remains intact.
- Phase 1 assigned orders, picked/unavailable state, manual substitution note,
  packed state, and rider handoff contracts are explicit.
- UI finalization is gated on user design handoff.
- Server authority and V2-050 generated clients are mandatory.
- Warehouse automation, broad hardware integration, and full substitution
  automation stay outside Phase 1.
- Thought experiments above have one clear answer.
- Fresh verification evidence is recorded.
- An independent reviewer returns `APPROVE_PRODUCTION_READY` for the declared
  implementation scope before merge or production enablement.
