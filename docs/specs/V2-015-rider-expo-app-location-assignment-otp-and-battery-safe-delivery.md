spec_id: V2-015
title: Phase 1 Rider Expo App: Assignment, Tracking, POD, And Battery-Safe Delivery
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-015: Phase 1 Rider Expo App: Assignment, Tracking, POD, And Battery-Safe Delivery

## Purpose

Provide the first-party rider Expo adapter to V2-028 delivery tasks and the
private V2-075 logistics bridge. Riders see accepted assignments, navigate,
record bounded status/location/POD/COD/failure facts, and replay mutations
safely when connectivity returns.

## Phase 1 Scope

- Expo Android and English pilot, with the canonical `apps/rider-app` path.
- Operator-created rider account with MSG91 SMS OTP; no open signup or shared
  account. Device pairing is required before first work and is revocable.
- Accepted single- or multi-delivery assignments from V2-028/V2-075; apps never
  call FleetOps or choose an assignment.
- Assigned-task detail, bounded receiver phone, external navigation, pickup,
  start delivery, COD collection, delivered/failed/return facts, and customer-
  safe tracking samples while the rider is actively working.
- Offline mutation queue with encrypted local storage, per-action idempotency,
  expected-version replay, conflict halt, and explicit receipts. Reads may be
  stale but never imply a successful mutation.
- Delivery POD captured with official `expo-camera` (bounded photo plus recipient
  confirmation metadata); media is uploaded through the owning signed-upload
  contract and is never stored in logs.

## Out Of Scope

- Manual assignment/reassignment UI, offer ranking, 3PL, raw background location,
  unrestricted live map, wallet, settlement, or stock restoration.

## Screens

| Route | Purpose |
|---|---|
| `/(auth)/phone` and `/(auth)/otp` | Staff phone and MSG91 OTP. |
| `/(rider)/routes` | Automatically assigned current routes/tasks with window and navigation hints. |
| `/(rider)/tasks/[taskId]` | Assigned task status and allowed next action. |
| `/(rider)/tasks/[taskId]/navigate` | Launch external navigation with frozen destination pin and accepted route hint. |
| `/(rider)/tasks/[taskId]/complete` | COD collection, POD capture, and confirm-delivered modal. |
| `/(rider)/tasks/[taskId]/proof` | Official Expo Camera POD capture and upload receipt. |
| `/(rider)/tasks/[taskId]/failed` | Controlled reason and required supermarket return. |

## Adapter Rules

- Generated V2-050 clients are the only mutation path.
- SecureStore is the only session-secret store. The generated client reads the
  current session for every request and injects the bearer header dynamically.
- Logout is idempotent and always purges the local session/device secret,
  including when the server request fails.
- Assignment acknowledgement sends route version and idempotency key; conflict
  refreshes the accepted Core route.
- Receiver phone is requested only after the assigned task reaches `picked_up`
  and is removed from app state/cache at terminal state.
- External navigation uses only V2-028's assigned-rider
  `delivery_destination_snapshot` projection: the frozen V2-067 address version
  plus V2-014-normalized destination pin. The app never derives a destination
  from FleetOps, customer profile state, or a mutable address; exact pin/address
  access begins at pickup and is purged at terminal state/logout.
- The app never logs raw phone, address, map query, or navigation URL.
- `Delivered` requires the server-confirmed POD/recipient confirmation policy;
  COD additionally requires a prior server-confirmed collection fact.
- Location sampling is foreground/battery-bounded, consented, coarse where
  possible, retention-limited, and visible as freshness only; it is not an
  authority for delivery state.
- Every queued mutation stores only the minimum task identifiers and encrypted
  payload. Replay is ordered per task, idempotent, and stops on a version
  conflict until the rider refreshes.
- Requests propagate `AbortSignal`; leaving a task view cancels obsolete reads.

## Parallel Worktree Contract

Apply `docs/agent-guides/selective-open-source-porting.md`. Port only
allowlisted Navigator order/route/POD interactions and useful Enatega rider
card/detail/navigation composition. Replace donor SDK, GraphQL, auth, storage,
state, branding, and APIs with Expo official modules and Zapna generated
clients. Retain adapted conformance tests and provenance in the capsule
fragment.

- Rider feature worktrees own `apps/rider-app` routes, presentation, and
  app-local adapters only.
- The shared-runtime worktree owns non-generated `packages/api-client-ts`
  request/session behavior and stable cross-app runtime fixtures.
- The contract-integration worktree owns V2-050 registry changes, OpenAPI
  sources/snapshots, and all generated client files.
- Stable task fixtures must land before rider screen work fans out. Feature
  worktrees must not regenerate clients or import donor code, fixtures, or
  modules from an unmerged donor/feature worktree.

## Failure UX

| Scenario | UI behavior |
|---|---|
| Assignment changes before acknowledgement. | Show the current Core assignment and refresh the route. |
| Task version is stale. | Refetch current task and actions. |
| Network unavailable. | Queue bounded mutations encrypted; show cached state as stale and never predict success. |
| Navigation unavailable. | Keep task active and allow retry; do not change state. |
| Delivery fails. | Require controlled reason and show return-to-store instruction. |
| Receiver phone access expires. | Remove/deny the phone immediately. |

## Verification Evidence Required

- Expo route/auth/session and MSG91 OTP adapter tests.
- Device-pairing, automatic multi-delivery assignment revision UX, fallback,
  and no-manual-assignment tests.
- Offline queue encryption, ordered replay, idempotent retry, duplicate/out-of-
  order receipt, and conflict-halt tests.
- SecureStore read/write/delete, dynamic bearer, logout purge, and request
  cancellation tests.
- COD-before-delivered, POD camera/upload/redaction, tracking freshness, and
  failure-return tests.
- Receiver phone bounded reveal/cache purge/log scrub tests.
- Navigation intent/fallback and accessibility tests.

## Definition Of Done

- Rider can pair a device, receive an eligible single- or multi-delivery
  task, navigate, capture POD, and complete/fail it with safe replay.
- V2-028 remains the only task state authority.
- V2-075 is private advisory logistics only; no app dispatch or provider call is
  introduced.
- Completion requires the full Agent Device journey in
  `docs/agent-guides/ui-device-e2e.md` against the retained stack and a
  `RIDER_ANDROID_E2E_VERIFIED` receipt bound to the exact APK/source/client
  hashes.

## Foundation Usage Evidence

- Owning product/spec slice: V2-015 rider Expo adapter.
- Foundation owners: V2-001 canonical `apps/rider-app`, V2-026 auth/capability,
  V2-050 generated clients, V2-028 delivery tasks.
- Forbidden/deferred: iOS, push dependency, unrestricted background location,
  manual assignment, 3PL, raw FleetOps SDK/API, and unbounded media/PII.
- New foundation introduced: No.
