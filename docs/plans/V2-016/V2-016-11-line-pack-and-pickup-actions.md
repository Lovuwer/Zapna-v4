# V2-016 Plan 11: Line Resolution, Pack, and Pickup Actions

> **For implementation agents:** REQUIRED SUB-SKILLS: Use `using-git-worktrees` for branch `codex/v2-016-11-picker-mutations`, then `executing-plans`. Apply Ponytail full mode; implement only Picked, Unavailable, Packed, Payment received, and Collected.

**Goal:** Deliver the online-only assigned-picker mutation screens with authoritative conflict recovery.

**Architecture:** Three disjoint feature folders share only Plan 07's direct `runOnlineIntent` primitive and Plan 05 generated operations. They never use TanStack's mutation cache. Each intent is explicit, non-optimistic, versioned, idempotent, abortable, and followed by authoritative projection replacement.

**Tech Stack:** Expo Router, React Native, TanStack Query, generated TypeScript client.

---

## Scope, evidence, and ownership

Create only:

```text
apps/picker-app/app/(picker)/orders/[orderId]/lines/[lineId].tsx
apps/picker-app/app/(picker)/orders/[orderId]/pack.tsx
apps/picker-app/app/(picker)/orders/[orderId]/pickup.tsx
apps/picker-app/src/features/line-resolution/api.ts
apps/picker-app/src/features/line-resolution/view-model.ts
apps/picker-app/src/features/line-resolution/line-resolution.test.tsx
apps/picker-app/src/features/packing/api.ts
apps/picker-app/src/features/packing/view-model.ts
apps/picker-app/src/features/packing/packing.test.tsx
apps/picker-app/src/features/pickup/api.ts
apps/picker-app/src/features/pickup/view-model.ts
apps/picker-app/src/features/pickup/pickup.test.tsx
```

No such screens exist. Plans 05 and 07 must merge, and rendered tests load `packages/api-contracts/fixtures/v2-016-picker-task-order.json`. Do not add substitution/notes, barcode/scan, scale/weight, media, delivery OTP/proof, offline queue, rider assignment, amount/refund/payment-provider decisions, or manual override. Do not edit Plan 09 paths, manifests, providers, generated client, or backend.

The server supplies allowed actions and current version. The UI maps Plan 00 problems to bounded recovery copy and replaces state from the response/refetch. Payment-received is shown only for pay-at-pickup; Razorpay pickup proceeds from ready to collected without that picker assertion. Collection requires no OTP.

## Ordered tasks

### Task 1: Line resolution

**Required skills:** Ponytail, `expo-router`, `expo-data-fetching`, `expo-native-ui`, `react-native-best-practices`, `zapna-idempotency-pattern`, `tdd`.

1. Add RED tests for Picked/Unavailable, double tap, first-Picked/cancellation results, wrong picker, version conflict, already resolved line, stale/offline suppression, abort, zero paused mutation entries, no execution on reconnect, no optimistic success, and authoritative replacement.
2. Implement a pure line-action model, mutation adapter, and accessible route. Labels include the product name; busy/disabled state is announced.
3. Run `corepack pnpm --filter @zapna/picker-app exec jest --runInBand src/features/line-resolution`; confirm RED before implementation and GREEN afterward.

### Task 2: Pack and delivery handoff

**Required skills:** Ponytail, `expo-data-fetching`, `expo-native-ui`, `zapna-idempotency-pattern`, `tdd`.

1. Add RED tests for unresolved lines, all unavailable, one-or-more picked, duplicate pack, delivery handoff result, pickup-ready result, cancellation, and no rider assignment/proof UI.
2. Implement the pack route and adapter using only `/packed`.
3. Run `corepack pnpm --filter @zapna/picker-app exec jest --runInBand src/features/packing`; confirm RED before implementation and GREEN afterward.

### Task 3: Pickup payment/custody handoff

**Required skills:** Ponytail, `expo-data-fetching`, `expo-native-ui`, `react-native-best-practices`, `zapna-paise-discipline`, `tdd`.

1. Add RED tests for pay-at-pickup sequencing, Razorpay path, payment-required problem, duplicate/reordered intents, collection without OTP, stale/offline suppression, and no amount calculation.
2. Implement payment-received and collected actions from server payment state.
3. Run `corepack pnpm --filter @zapna/picker-app exec jest --runInBand src/features/pickup`; confirm RED before implementation and GREEN afterward.
4. Run full app verification:

```powershell
corepack pnpm --filter @zapna/picker-app test
corepack pnpm --filter @zapna/picker-app typecheck
corepack pnpm --filter @zapna/picker-app lint
corepack pnpm --filter @zapna/picker-app expo:doctor
```

Expected: exits `0`; rendered Android semantics, large text, 48dp targets, live errors, and no color-only state pass.

## Transactions, security, retry, rollback, and observability

The server owns atomic stock/order/refund/task/payment effects. The app never computes paise, never retries automatically, and never persists mutation intents across restart. A deliberate retry reuses its unresolved key. Authorized cancellation/version conflicts immediately replace cache from the `current` envelope and then refetch; assignment failures remain hidden. No mobile telemetry adapter is introduced. App rollback removes UI routes but does not compensate committed server actions.

## Dependencies, concurrency, and acceptance

Depends on approved Plans 06 and 08; may run concurrently with Plan 09. Execute its three tasks sequentially in the single named `codex/v2-016-11-picker-mutations` worktree; do not create unnamed task worktrees or edit shared files.

Accept when the five active mutations are the only actions, all failure orderings are tested, no business/amount/offline authority exists in the app, and commands pass. Request independent `gpt-5.6 Luna` review at `high` for idempotency, cancellation race UX, payment sequencing, forbidden scope, privacy, and accessibility; fix P0-P2 and repeat to zero material findings.
