spec_id: V2-016
title: Phase 1 Picker Android App
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-016: Phase 1 Picker Android App

## Purpose

Provide the supermarket picker's Android adapter for eligible delivery and
store-pickup orders. Pickers self-claim work, mark each line `Picked` or
`Unavailable`, pack delivery orders, and hand pickup orders to customers.

## Phase 1 Scope

- Android and English only.
- Operator-created picker account with MSG91 SMS OTP.
- Online-only mutations; explicit stale cached reads are allowed.
- Eligible task queue released at the V2-071 frozen `picking_release_at`.
- Atomic first-picker claim through `Start picking`.
- Per-line `Picked` and `Unavailable` buttons.
- Automatic convergence when customer cancellation wins before first Picked.
- Packed delivery handoff into the V2-028 rider pool without operator approval.
- Pickup `Ready for pickup`, optional `Payment received`, then `Handed to
  customer`/`Collected`.

## Out Of Scope

- Barcode/camera scanning, scale evidence, variable-weight items, substitutions,
  manual substitution notes, customer chat, manual assignment, device pairing,
  offline mutation queue, rider assignment, payment/refund amount decisions,
  delivery OTP, or proof media.

## Deep Module Boundary

The `picking` module owns picker tasks, claim, line resolution, pack readiness,
delivery handoff, and pickup completion. The app is a generated-client adapter
and cannot mutate inventory, order, payment, refund, or delivery repositories.

V2-003 serializes customer cancellation and first-Picked using the order-root
lock. V2-068 owns stock consume/release. V2-012/V2-038 own refund execution/
intent. V2-028 owns rider tasks.

## Screens

| Route | Purpose |
|---|---|
| `/(auth)/phone` and `/(auth)/otp` | Staff SMS OTP. |
| `/(picker)/queue` | Eligible unclaimed delivery/pickup work. |
| `/(picker)/orders/[orderId]` | Claim/start and current line progress. |
| `/(picker)/orders/[orderId]/lines/[lineId]` | `Picked` or `Unavailable`. |
| `/(picker)/orders/[orderId]/pack` | Confirm all lines resolved and packed. |
| `/(picker)/orders/[orderId]/pickup` | Ready, payment received if needed, collected. |

## State Rules

```text
available -> claimed -> picking -> packed
available|claimed -> cancelled

delivery: packed -> rider_pool
pickup: packed -> ready_for_pickup -> collected
```

- Claim is atomic; one picker wins.
- First `Picked` closes customer cancellation in the same transaction.
- If cancellation commits first, the task becomes cancelled immediately and all
  picker mutations reject with current state.
- `Unavailable` releases the line, sets online availability to zero pending
  operator review, and emits the narrow adjustment fact. Picker does not choose
  refund/substitution.
- Packing requires every line terminal and at least one Picked line.
- If every line is unavailable, backend cancels the order; picker cannot pack.
- Pickup pay-at-pickup requires `Payment received` before `Collected`; Razorpay
  pickup does not.
- No OTP or operator confirmation is required for collection.

## API Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/picker/tasks` | Eligible pool and own active tasks. |
| `POST` | `/v1/picker/tasks/{task_id}/claim` | Atomic Start picking. |
| `GET` | `/v1/picker/orders/{order_id}` | Current assigned order/line/actions. |
| `POST` | `/v1/picker/orders/{order_id}/lines/{line_id}/picked` | Consume committed line. |
| `POST` | `/v1/picker/orders/{order_id}/lines/{line_id}/unavailable` | Release line and emit adjustment. |
| `POST` | `/v1/picker/orders/{order_id}/packed` | Complete pack or ready-for-pickup transition. |
| `POST` | `/v1/picker/orders/{order_id}/payment-received` | Pay-at-pickup custody fact. |
| `POST` | `/v1/picker/orders/{order_id}/collected` | Confirm customer handoff. |

Every mutation requires online connectivity, idempotency, expected version, and
assigned-picker predicate.

SecureStore is the only session-secret store. The generated client reads the
current session for every request, injects the bearer header dynamically, and
propagates `AbortSignal`. Logout is idempotent and always purges the local
session/device secret, including when the server request fails.

## Parallel Worktree Contract

- Picker feature worktrees own `apps/picker-app` routes, presentation, and
  app-local adapters only.
- The shared-runtime worktree owns non-generated `packages/api-client-ts`
  request/session behavior and stable cross-app runtime fixtures.
- The contract-integration worktree owns V2-050 registry changes, OpenAPI
  sources/snapshots, and all generated client files.
- Stable task/order fixtures must land before picker screen work fans out.
  Feature worktrees must not regenerate clients or import donor code, fixtures,
  or modules from an unmerged donor/feature worktree.

## Verification Evidence Required

- Atomic picker-claim and wrong-picker authorization tests.
- Cancel-versus-first-Picked concurrency tests.
- Picked/unavailable idempotency, stock consume/release, availability-zero, and
  partial/all-unavailable tests.
- Pack readiness and automatic rider-pool handoff tests.
- Pickup Razorpay/pay-at-pickup sequencing and no-OTP tests.
- Online-only/no-queued-mutation tests.
- SecureStore read/write/delete, dynamic bearer, logout purge, and request
  cancellation tests.
- Android accessibility and stale-state UX tests.

## Definition Of Done

- Pickers self-claim and resolve each fixed-pack line with two actions.
- Cancellation, stock, refunds, delivery handoff, and pickup completion converge
  through owning deep modules.
- No barcode, substitution, manual assignment, device pairing, offline write,
  or operator approval is introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-016 picker Android adapter.
- Foundation owners: V2-001 canonical `apps/picker-app`, V2-026 auth/capability,
  V2-050 generated clients, V2-003/V2-068 fulfilment facts.
- Forbidden/deferred: barcode/scale, substitutions, offline writes, device
  pairing, manual assignment, and proof media.
- New foundation introduced: No.
