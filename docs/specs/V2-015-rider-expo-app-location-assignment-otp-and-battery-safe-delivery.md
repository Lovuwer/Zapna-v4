spec_id: V2-015
title: Rider Expo App Location, Assignment, OTP, And Battery-Safe Delivery
contract_status: rewritten_for_single_supermarket_phase1
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_enablement_status: BLOCKED_PENDING_IMPLEMENTATION_VERIFICATION_AND_INDEPENDENT_REVIEW
last_rewritten_at: 2026-07-04

# V2-015 Rider Expo App Location, Assignment, OTP, And Battery-Safe Delivery

## Status And Purpose

V2-015 is the rider mobile app contract for `apps/rider-app`. It is rewritten
for the one-supermarket Phase 1 reset while preserving the long-term
production-grade delivery operations vision.

Phase 1 implementation may support a supervised first-party delivery pilot only
after generated clients, backend assignment contracts, auth, domain guard
config, release channels, and verification commands exist. This spec is not a
production readiness approval.

The purpose of the app is to let an authorized rider accept a backend-assigned
delivery task, see pickup and customer delivery facts, hand off to external map
navigation, mark picked up, and request delivered or failed status from the
backend.

## Current Tooling Evidence

Official documentation checked on 2026-07-04:

- Expo Router: https://docs.expo.dev/router/introduction/
- Expo SQLite: https://docs.expo.dev/versions/latest/sdk/sqlite/
- TanStack Query mutations: https://tanstack.com/query/v5/docs/framework/react/guides/mutations
- TanStack Query React Native guidance: https://tanstack.com/query/v5/docs/framework/react/react-native

Tool decisions for this spec:

- Use Expo Router typed routes as route inventory and deep-link targets.
- Use TanStack Query for assignment server state, reconnect/focus refetch, and
  generated-client mutation wrappers.
- Use SQLite only for non-secret assignment display cache, offline retry
  metadata, idempotency metadata, and support-safe diagnostics.
- Use SecureStore only for approved session/device secrets.

## Long-Term Product Contract Preserved

The long-term rider app remains a production-grade field operations tool. This
spec does not reduce that ambition.

Long-term V2-015 includes:

- Rider identity, device binding, availability, assignment offers, assignment
  acceptance/rejection, location/liveness, map navigation, pickup, delivery,
  failed-delivery, return-to-store, and support workflows.
- OTP/POD, proof upload, alternate proof, delivery exceptions, support cases,
  battery/device health, foreground/background location where approved, old
  client support, release rollback, app-store evidence, and privacy-safe
  diagnostics.
- Future route optimization, batching, scheduled delivery, 3PL integrations,
  COD handling, advanced dispatch, and analytics only when owning specs
  explicitly reopen them.

The rider app never becomes source of truth for assignment, order state,
customer address authority, serviceability, payment, delivery completion,
proof acceptance, support decisions, audit, or POS behavior.

## Phase 1 Pilot Slice

Phase 1 is a thin first-party delivery loop for one supermarket and one outlet.

Phase 1 includes:

- App bootstrap, version-policy check, auth/session guard, rider role guard,
  device/session guard, and backend guard status.
- Delivery task list for assigned tasks.
- Accept assigned delivery task when backend marks the action eligible.
- Pickup details for supermarket/outlet and order readiness/handoff state
  returned by backend.
- Customer delivery details needed for active assignment only, with minimized
  PII and support-safe display rules.
- External map navigation handoff using backend-approved destination facts.
- Request picked-up transition after backend confirms picker/store handoff or
  explicit Phase 1 operator fallback.
- Request start-delivery transition after backend confirms pickup.
- Request delivered transition or failed-delivery transition with a structured
  reason.
- Refetch/reconcile when network returns, app foregrounds, push/deep link
  arrives, or assignment version conflicts.
- Support-safe diagnostics for blocked, stale, failed, or revoked assignments.

Phase 1 excludes:

- Route optimization, batching, multi-stop delivery, 3PL, production background
  location certification, advanced dispatch, COD collection/reconciliation,
  automated returns/RTO, broad proof fraud program, OTP/POD proof, delivery
  offer/reject pools, and app-store public rollout.

V2-072 is the optional rich-commerce tracking extension. V2-015 may submit
foreground or separately approved background samples through its generated
client only when V2-072 and the canonical V2-028 assignment say collection is
eligible. V2-072 owns raw samples, freshness, and the customer-safe point;
V2-015 does not own tracking authority, expose a customer map, retain an
unbounded coordinate queue, or advance delivery state from location.

## UI-Design Handoff Gate

The user will design the final rider UI later. This spec does not define final
layout, visual language, rider copy, iconography, map presentation, proof copy,
permission rationale copy, or component polish.

Implementation may create route shells, state contracts, test fixtures, and
data-bound prototype surfaces. Final rider screens must wait for user-provided
UI designs before visual acceptance or release screenshots are claimed.

## Route Inventory Only

The route names below are inventory and contract anchors, not final UI.

| Route key | Intended route | Phase 1 purpose | Required server facts |
|---|---|---|---|
| `bootstrap` | `/(app)/bootstrap` | Version, domain status, auth/session, rider/device posture | version decision, rider profile, delivery guard state, device state |
| `login` | `/(auth)/login` | Rider auth entry through V2-026 | auth challenge state, session result |
| `tasks` | `/(rider)/tasks` | Assigned delivery tasks | task list, state, version, eligible actions |
| `task_detail` | `/(rider)/tasks/[deliveryTaskId]` | Active delivery overview | pickup facts, customer destination facts, state, support flags |
| `pickup` | `/(rider)/tasks/[deliveryTaskId]/pickup` | Pickup/handoff state from store/picker | order packed state, handoff result, pickup eligible action |
| `navigation` | `/(rider)/tasks/[deliveryTaskId]/navigation` | External map handoff boundary | destination label/ref, coordinates if backend allows, map URL |
| `deliver` | `/(rider)/tasks/[deliveryTaskId]/deliver` | Request delivered state | expected version, no Phase 1 OTP/POD proof unless a future backend contract reopens it |
| `failed` | `/(rider)/tasks/[deliveryTaskId]/failed` | Request failed-delivery state | allowed reason codes, next action |
| `support` | `/(rider)/support/[deliveryTaskId]` | Support-safe recovery route | case eligibility, diagnostic id, support-required reason |
| `settings` | `/(rider)/settings` | Device/session/version/diagnostics | rider profile, device health, version policy |
| `blocked` | `/(system)/blocked` | Disabled, force upgrade, permission blocked, maintenance | stable reason code and allowed next action |

Unsupported or old routes must resolve through V2-050 force-upgrade or safe
blocked state without leaking unrelated assignment data.

## Server Authority And Generated Client Rule

All API calls must use V2-050 generated TypeScript clients produced from the
Go-emitted OpenAPI contract. Component-level raw HTTP, invented response shapes,
or hand-written route clients are forbidden.

Server authority:

- Backend owns task assignment, task revocation, handoff readiness,
  customer destination facts, order state, payment state, rider eligibility,
  picked-up state, delivered state, failed state, support decisions, and audit.
- The app requests transitions with idempotency keys and expected versions; it
  displays only the server-returned canonical state.
- Push notifications, deep links, stale cache, location samples, and map app
  returns are hints only.
- V2-072 location-sample acceptance and customer-safe projection are optional
  backend facts. The app must obey V2-072 privacy/retention and collection-mode
  gates and must stop collection when assignment eligibility ends.
- The app must not mark delivered locally, infer assignment from cached data,
  reveal inactive customer details, or override revocation.

Every mutating request must include generated-client auth headers, idempotency
key, delivery task/assignment id, expected version, request id/correlation id
where required, app/runtime/client version metadata, and support-safe device
context.

## Phase 1 Delivery State Contract

Backend-owned delivery task states for Phase 1:

- `assigned`
- `accepted`
- `handoff_ready`
- `picked_up`
- `out_for_delivery`
- `delivered`
- `failed`
- `cancelled`
- `revoked`
- `support_required`

Rider-requested transitions:

| From | Rider request | Backend may return | Required guard |
|---|---|---|---|
| `assigned` | `accept_delivery` | `accepted`, `revoked`, `support_required`, conflict error | rider owns task, current version, delivery guard enabled |
| `accepted` or `handoff_ready` | `confirm_picked_up` | `picked_up`, conflict, support_required | order packed/handoff accepted or operator fallback recorded |
| `picked_up` | `start_delivery` | `out_for_delivery` or unchanged with navigation facts | backend confirms pickup state |
| `out_for_delivery` | `request_delivered` | `delivered`, support_required, conflict | no Phase 1 OTP/POD proof unless an accepted backend contract reopens it |
| `out_for_delivery` | `request_failed` | `failed`, support_required, reassignable state | structured reason accepted by backend |

Forbidden transitions:

- Local-only `delivered`.
- Accepting or mutating another rider's task.
- Pickup before backend packed/handoff readiness.
- Delivered from `accepted` without picked-up state.
- COD collection, settlement, or payment mutation.
- Rider offer-pool or reject-delivery flow.
- 3PL provider states.
- Route optimization/batching decisions.

## Local State, Offline, Location, And Battery Rules

TanStack Query owns server-state caching and invalidation. SQLite may store
non-secret assignment display cache and retry metadata only; it is never
assignment or delivery authority.

Queueable Phase 1 mutations are limited to owner-approved delivery transition
requests where backend idempotency and expected-version rules exist. Delivered
state cannot be completed offline. If the app loses network after accepting, it
keeps showing the last known state as stale, blocks terminal actions, and
refetches before any picked-up/delivered/failed request is sent.

Phase 1 may collect foreground device/location/device-health facts only when
the backend contract, domain guard config, privacy rules, and platform
permission flow allow it. Production background-location certification and
battery/OEM optimization programs remain out of Phase 1.

The app must not store raw customer address, raw coordinates, raw OTP, proof
media, auth tokens, push tokens, or payment data in SQLite, logs, analytics, or
support bundles.

## Phase 1 Data Contracts

The generated API contract must expose typed responses for:

- rider bootstrap/version-policy result,
- rider task list,
- delivery task detail,
- accept result,
- pickup/handoff readiness result,
- picked-up transition result,
- map handoff destination result,
- delivered/failed transition result,
- support-safe diagnostic result,
- device/session/domain guard result.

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
- `error_recoverable`

## Roles And Capabilities

| Actor | Phase 1 allowed actions | Forbidden actions |
|---|---|---|
| Rider | View own assigned tasks, accept eligible assigned task, view active pickup/delivery facts, request picked-up/start-delivery/delivered/failed states, contact support | Mutate another rider/task, reject into an offer pool, browse inactive customer data, finalize locally, collect COD, override support state |
| Operator/dispatch actor | Assign/reassign/resolve through operator surface, not rider app | Use rider app to bypass backend assignment or audit |
| Support actor | Case-scoped support tooling outside rider app | Browse raw location/customer/proof data without approved capability |
| Release owner | Controls EAS channels, rollout, rollback, force-upgrade policy | Enable live delivery outside approved rollout evidence |

## Rider App Guards

The rider app reads domain-owned delivery guard state from backend bootstrap and
route responses. These controls default closed until the owning delivery/app
slice has implementation evidence, old-client behavior, audit, and rollback
path:

- `rider_app.enabled`
- `rider_app.task_list.enabled`
- `rider_app.accept_delivery.enabled`
- `rider_app.pickup_confirmation.enabled`
- `rider_app.map_handoff.enabled`
- `rider_app.delivered_request.enabled`
- `rider_app.failed_delivery.enabled`
- `rider_app.foreground_location.enabled`
- `rider_app.offline_retry.enabled`
- `rider_app.support_entry.enabled`

Disabling a guard must stop new unsafe actions without hiding existing
assignments, audit trails, support visibility, or recovery routes.

## Future Features Retained Out Of Phase 1

Retained but out of Phase 1:

- Production background location certification, OEM battery program, foreground
  service policy, location cadence/liveness SLAs, and app-store location
  disclosures. V2-072 may implement synthetic/local tracking contracts, but
  production raw tracking stays blocked until its explicit privacy/retention
  approval and this app's mobile collection evidence both pass.
- OTP/POD and proof upload unless a separate accepted future backend contract
  explicitly reopens them.
- Route optimization, batching, scheduled delivery, multi-stop route planning,
  3PL, COD collection, settlements, tips, returns/RTO automation, and advanced
  support/fraud programs.
- Public app-store rollout and broad production rider operations.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Rider loses network after accepting | App shows stale accepted state, blocks terminal actions, queues only approved retry metadata, and refetches before picked-up/delivered/failed requests. |
| Rider attempts local-only delivered state | Forbidden. Delivered appears only after backend returns canonical delivered state. |
| Backend revokes assignment while screen is open | Push/deep link/poll/focus refetch updates task to revoked; stale local action returns conflict and app routes to current backend state. |
| Picker/store handoff is not ready | Confirm pickup is disabled or rejected by backend. App cannot force pickup. |
| No rider is available after order packed | Operator handles reassignment outside rider app. Existing rider app state remains readable; no route optimization engine is introduced. |
| Customer, picker, and rider disagree about order state | Rider app refetches canonical backend delivery/order state; local cache and notification hints lose. |
| Old app version hits unsupported route | V2-050 returns force-upgrade/unsupported route; app routes to blocked state without mutation. |
| Delivery guard disabled during incident | New accepts/pickups/delivered requests stop; assigned task read/support routes remain visible. |
| Address is outside service area | Backend serviceability/assignment contract prevents or revokes task; rider app does not decide serviceability. |
| Phase 2 POS writeback fails after Zapna order succeeds | Rider app continues to show Zapna delivery state. POS writeback is not a Phase 1 app dependency. |
| Forbidden actor attempts another rider task | Generated client receives authorization denial; app shows denied state and no customer details. |
| Battery/location permission is degraded | Backend/device-health facts decide eligibility; app cannot override assignment or delivery state locally. |

## Verification Evidence Required

Every implementation claim must record exact commands, exit codes, pass/fail
summary, and artifacts.

Required evidence:

- `git status --short` before and after edits or implementation work.
- Generated-client contract report proving no raw HTTP and no invented API shape.
- Route inventory test covering every route key and stable state code above.
- Assignment transition fixtures for legal and forbidden transitions.
- Offline/network-loss tests proving no local terminal delivered state.
- Revocation/version-conflict tests proving backend state wins.
- Domain-guard tests proving disabled guards stop new unsafe actions while
  preserving assignment visibility and support routes.
- Storage/privacy tests proving SecureStore and SQLite allowlists/denylists.
- Map handoff tests proving external navigation does not become routing
  authority.
- EAS development/preview smoke evidence before any closed pilot distribution.

## Definition Of Done

V2-015 is done for the Phase 1 spec rewrite when:

- Long-term production-grade rider operations vision remains intact.
- Phase 1 first-party delivery task, accept, pickup, start-delivery, map
  handoff, delivered, and failed contracts are explicit.
- UI finalization is gated on user design handoff.
- Server authority and V2-050 generated clients are mandatory.
- Route optimization, batching, 3PL, and background-location certification stay
  outside Phase 1.
- Thought experiments above have one clear answer.
- Fresh verification evidence is recorded.
- An independent reviewer returns `APPROVE_PRODUCTION_READY` for the declared
  implementation scope before merge or production enablement.
