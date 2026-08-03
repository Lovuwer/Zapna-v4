spec_id: V2-016
title: Phase 1 Picker Expo App: Pairing, Barcode, Weight, Checkout-Authorized Substitution, And Handoff
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-016: Phase 1 Picker Expo App: Pairing, Barcode, Weight, Checkout-Authorized Substitution, And Handoff

## Purpose

Provide the supermarket picker's Expo adapter for eligible delivery and
store-pickup orders. Pickers pair a device, self-claim work, scan line identity,
record `Picked`/`Unavailable` and positive integer `picked_weight_g`, resolve
bounded checkout-authorized substitutions, pack, and hand off.

## Phase 1 Scope

- Expo Android and English pilot, with canonical `apps/picker-app` path.
- Operator-created picker account with MSG91 SMS OTP.
- Device pairing is required before first work and is revocable.
- Mutations may queue offline in encrypted storage; replay is idempotent,
  expected-versioned, ordered per task, and halts on conflict.
- Eligible task queue released at the V2-071 frozen `picking_release_at`.
- Atomic first-picker claim through `Start picking`.
- Per-line `Picked` and `Unavailable` buttons.
- Official `expo-camera` barcode/QR scan for line identity and pack confirmation;
  scan results are evidence, never direct stock mutation. A bounded manual line
  action remains available when camera permission or hardware fails.
- Optional `picked_weight_g` as a strictly positive integer gram count; no
  alternate UOM, tolerance, repricing, or automatic money change.
- Candidate substitution selection only when the admitted order permits it,
  with immutable price/stock/checkout-choice facts and no live customer
  approval.
- Automatic convergence when customer cancellation wins before first Picked.
- Packed delivery handoff into V2-028 automatic assignment without operator
  approval.
- Pickup `Ready for pickup`, optional `Payment received`, then `Handed to
  customer`/`Collected`.

## Out Of Scope

- Customer chat, manual assignment, rider assignment, payment/refund amount
  decisions, delivery OTP, or proof media capture (rider owns POD).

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
| `/(picker)/orders/[orderId]/lines/[lineId]` | Scan, `Picked`/`Unavailable`, weight, and bounded substitution selection. |
| `/(picker)/orders/[orderId]/pack` | Confirm all lines resolved and packed. |
| `/(picker)/orders/[orderId]/pickup` | Ready, payment received if needed, collected. |

## State Rules

```text
available -> claimed -> picking -> packed
available|claimed -> cancelled

delivery: packed -> assignment_pending
pickup: packed -> ready_for_pickup -> collected
```

- Claim is atomic; one picker wins.
- First `Picked` closes customer cancellation in the same transaction.
- If cancellation commits first, the task becomes cancelled immediately and all
  picker mutations reject with current state.
- `Unavailable` releases the line, sets online availability to zero pending
  operator review, and emits the narrow adjustment fact. A substitution is
  accepted only from an active server candidate when the immutable checkout
  choice allows it; it
  cannot increase payable amount or bypass stock/price validation.
- Barcode and weight facts are linked to the line revision.
  `picked_weight_g` must be a strictly positive integer; it is informational
  and does not reprice.
- Packing requires every line terminal and at least one Picked line.
- If every line is unavailable, backend cancels the order; picker cannot pack.
- Pickup pay-at-pickup requires `Payment received` before `Collected`; Razorpay
  pickup does not.
- No OTP or operator confirmation is required for collection.

## API Adapter Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/picker/tasks` | Eligible pool and own active tasks under `picker.fulfilment_task.execute`. |
| `POST` | `/v1/picker/tasks/{task_id}/claim` | Atomic Start picking. |
| `GET` | `/v1/picker/orders/{order_id}` | Current assigned order/line/actions under `picker.fulfilment_task.execute`. |
| `POST` | `/v1/picker/orders/{order_id}/lines/{line_id}/picked` | Consume committed line. |
| `POST` | `/v1/picker/orders/{order_id}/lines/{line_id}/unavailable` | Release line and emit adjustment. |
| `POST` | `/v1/picker/orders/{order_id}/lines/{line_id}/scan` | Record validated barcode evidence. |
| `POST` | `/v1/picker/orders/{order_id}/lines/{line_id}/weight` | Record positive integer `picked_weight_g` without repricing. |
| `POST` | `/v1/picker/orders/{order_id}/lines/{line_id}/substitution` | Select one V2-059-approved server candidate when checkout allowed it. |
| `POST` | `/v1/picker/orders/{order_id}/packed` | Complete pack or ready-for-pickup transition. |
| `POST` | `/v1/picker/orders/{order_id}/payment-received` | Pay-at-pickup custody fact. |
| `POST` | `/v1/picker/orders/{order_id}/collected` | Confirm customer handoff. |

Every read/mutation requires `picker.fulfilment_task.execute`, the paired
device, and a server-loaded eligible-pool/assignment predicate. Every mutation
also requires idempotency, expected version,
and a replay receipt. The atomic claim route uses current eligible-pool
membership plus a compare-and-set
unclaimed-task predicate; exactly one picker wins. Every post-claim mutation
uses the assigned-picker predicate. Offline actions are bounded to
already-visible tasks and cannot invent candidates or predict server success.
These are routine assigned-task facts and do not require fresh step-up for
every scan/tap: they cannot reassign work, change the order's frozen total,
grant catalog/stock authority, or confirm operator cash custody.
`payment-received` is a bounded pickup custody fact, not a payment-provider or
settlement mutation. Unpaired, ineligible/unassigned, stale, cross-task/store,
customer/rider/service-actor, and replay-conflict requests fail closed.

SecureStore is the only session-secret store. The generated client reads the
current session for every request, injects the bearer header dynamically, and
propagates `AbortSignal`. Logout is idempotent and always purges the local
session/device secret, including when the server request fails.

### Shared Normalized Scan Handler

V2-016 owns the data-only client contract
`handlePickerBarcodeScan` in
`apps/picker-app/src/features/scanning/handleBarcodeScan.ts`. V2-057 count
screens import this handler; they do not fork barcode normalization or
duplicate suppression.

Input is:

```text
BarcodeScanInput {
  source: camera | hardware_wedge | e2e_fixture
  format: ean13 | ean8 | upc_a | upc_e | code128 | qr
  raw_value
  observed_at_ms
  mode: order_line | stock_count
  target_id
  expected_normalized_values[]
}
```

The handler trims surrounding whitespace; requires digits for EAN/UPC; retains
case-sensitive Code 128/QR payload bytes after trimming; rejects empty or
unsupported formats; and never infers a listing, quantity, price, or domain
success. It returns:

```text
BarcodeScanDecision {
  kind: accept | duplicate | wrong_item | unsupported
  normalized_format?
  normalized_value?
  feedback: success | warning | error
  submit: boolean
  duplicate_key?
}
```

The duplicate key is `(mode, target_id, normalized_format, normalized_value)`.
The same key accepted within the fixed 1500 ms client window returns
`duplicate` with `submit=false`; the clock is injectable in tests. A value not
in non-empty `expected_normalized_values` returns `wrong_item`. Only `accept`
may call the mode-specific generated-client route, which remains
server-authoritative, idempotent, and version checked. The E2E fixture path
passes Expo Camera's real `BarcodeScanningResult` through the same normalizer
and is absent from production bundles.

## Parallel Worktree Contract

Apply `docs/agent-guides/selective-open-source-porting.md`. Port only
allowlisted InvenTree barcode/wedge/feedback tests, OCA picking/packing/shortage
scenarios after provenance resolves, and useful Enatega Expo layout patterns.
Do not copy Flutter camera, Django/Odoo runtime, GraphQL, donor auth/storage, or
inventory models. Expo Camera and Zapna generated clients remain mandatory.
Retain adapted conformance tests and provenance in the capsule fragment.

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
- Pack readiness and automatic assignment handoff tests.
- Pickup Razorpay/pay-at-pickup sequencing and no-OTP tests.
- Barcode scan validation, positive-weight/no-repricing, checkout permission,
  candidate bounds, forbidden-substitution, and concurrency tests.
- Device-pairing, encrypted offline queue, ordered replay, idempotency,
  duplicate/out-of-order receipt, and conflict-halt tests.
- SecureStore read/write/delete, dynamic bearer, logout purge, and request
  cancellation tests.
- Android accessibility and stale-state UX tests.

## Definition Of Done

- Pickers pair a device, self-claim, scan/resolve lines, record optional weight,
  and complete bounded substitution/handoff flows.
- Cancellation, stock, refunds, delivery handoff, and pickup completion converge
  through owning deep modules.
- No manual assignment, rider assignment, auto-substitution, strict weight
  tolerance, repricing, or second state authority is introduced.
- Completion requires the full Agent Device/camera journey in
  `docs/agent-guides/ui-device-e2e.md` against the retained stack and a
  `PICKER_ANDROID_E2E_VERIFIED` receipt bound to the exact APK/source/client
  hashes.

## Foundation Usage Evidence

- Owning product/spec slice: V2-016 picker Expo adapter.
- Foundation owners: V2-001 canonical `apps/picker-app`, V2-026 auth/capability,
  V2-050 generated clients, V2-003/V2-068 fulfilment facts.
- Forbidden/deferred: unbounded scale/tolerance policy, auto-substitution,
  manual assignment, raw FleetOps SDK/API, and rider POD capture.
- New foundation introduced: No.
