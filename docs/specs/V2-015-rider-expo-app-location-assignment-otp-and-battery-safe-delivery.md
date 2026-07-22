spec_id: V2-015
title: Phase 1 Rider Android App
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-015: Phase 1 Rider Android App

## Purpose

Provide the first-party rider's Android adapter to the V2-028 delivery-task deep
module. Riders see eligible packed work, atomically claim a task, navigate with
Google Maps, and record pickup/delivery/failure.

## Phase 1 Scope

- Android and English only.
- Operator-created rider account with MSG91 SMS OTP; no open signup, shared
  account, or device-pairing ceremony.
- Online-only mutations; stale reads may be shown with an explicit stale state.
- Outlet rider pool and atomic first-valid claim.
- Assigned-task detail, bounded receiver phone, external Google Maps navigation,
  pickup, start delivery, cash or supermarket-owned-QR COD collection,
  delivered confirmation, and failed reason/return instruction.
- Backend status refresh/polling while visible; no push dependency.

## Out Of Scope

- Manual assignment/reassignment UI, offer ranking, batching, optimizer, 3PL,
  background location, live customer tracking, delivery OTP, camera/photo/
  signature proof, offline mutation queue, tips, wallet, settlement, or stock
  restoration.

## Screens

| Route | Purpose |
|---|---|
| `/(auth)/phone` and `/(auth)/otp` | Staff phone and MSG91 OTP. |
| `/(rider)/pool` | Eligible current tasks with window and distance/navigation hint. |
| `/(rider)/tasks/[taskId]` | Assigned task status and allowed next action. |
| `/(rider)/tasks/[taskId]/navigate` | Launch Google Maps with frozen destination pin. |
| `/(rider)/tasks/[taskId]/complete` | COD collection when required and confirm-delivered modal. |
| `/(rider)/tasks/[taskId]/failed` | Controlled reason and required supermarket return. |

## Adapter Rules

- Generated V2-050 clients are the only mutation path.
- SecureStore is the only session-secret store. The generated client reads the
  current session for every request and injects the bearer header dynamically.
- Logout is idempotent and always purges the local session/device secret,
  including when the server request fails.
- Claim sends task version and idempotency key; conflict refreshes the pool.
- Receiver phone is requested only after the assigned task reaches `picked_up`
  and is removed from app state/cache at terminal state.
- The app never logs raw phone, address, map query, or navigation URL.
- `Delivered` is a simple confirm action. COD requires a prior server-confirmed
  collection fact; prepaid does not.
- There is no delivery OTP or operator approval.
- Network failure never predicts success or queues an offline mutation.
- Requests propagate `AbortSignal`; leaving a task view cancels obsolete reads.

## Parallel Worktree Contract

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
| Another rider wins claim. | Show unavailable and refresh pool. |
| Task version is stale. | Refetch current task and actions. |
| Network unavailable. | Disable mutations; show cached state as stale. |
| Google Maps unavailable. | Keep task active and allow retry; do not change state. |
| Delivery fails. | Require controlled reason and show return-to-store instruction. |
| Receiver phone access expires. | Remove/deny the phone immediately. |

## Verification Evidence Required

- Android route/auth/session and MSG91 OTP adapter tests.
- Concurrent-claim conflict UX and no-manual-assignment tests.
- Online-only mutation and idempotent retry tests.
- SecureStore read/write/delete, dynamic bearer, logout purge, and request
  cancellation tests.
- COD-before-delivered and failure-return tests.
- Receiver phone bounded reveal/cache purge/log scrub tests.
- Google Maps intent/fallback and accessibility tests.

## Definition Of Done

- Rider can sign in, claim one eligible task, navigate, and complete/fail it.
- V2-028 remains the only task state authority.
- No offline mutation, live tracking, OTP/media proof, dispatch, or optimizer is
  introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-015 rider Android adapter.
- Foundation owners: V2-001 canonical `apps/rider-app`, V2-026 auth/capability,
  V2-050 generated clients, V2-028 delivery tasks.
- Forbidden/deferred: iOS, push, background location, live tracking, manual
  assignment, 3PL, OTP/media proof, and offline writes.
- New foundation introduced: No.
