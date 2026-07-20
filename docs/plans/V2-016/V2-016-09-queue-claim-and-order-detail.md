# V2-016 Plan 09: Queue, Atomic Claim, and Order Detail

> **For implementation agents:** REQUIRED SUB-SKILLS: Use `using-git-worktrees` for branch `codex/v2-016-09-picker-queue`, then `executing-plans`. Apply Ponytail full mode and render server projections instead of duplicating release or order policy.

**Goal:** Deliver the released-task queue, atomic self-claim, and assigned order detail as an independently mergeable picker-app slice.

**Architecture:** Route components depend on feature-local query/view-model functions and the Plan 07 providers. Reads use TanStack Query; claim uses Plan 07's direct `runOnlineIntent` runner, never `useMutation`. The generated Plan 05 client is the only transport. Server `allowed_actions`, timestamps, versions, and projections remain authoritative.

**Tech Stack:** Expo Router, React Native FlatList, TanStack Query, generated TypeScript client.

---

## Scope, evidence, and ownership

Create only:

```text
apps/picker-app/app/(picker)/queue.tsx
apps/picker-app/app/(picker)/orders/[orderId]/index.tsx
apps/picker-app/src/features/tasks/api.ts
apps/picker-app/src/features/tasks/queries.ts
apps/picker-app/src/features/tasks/view-model.ts
apps/picker-app/src/features/tasks/tasks.test.tsx
apps/picker-app/src/features/order-detail/view-model.ts
apps/picker-app/src/features/order-detail/order-detail.test.tsx
```

No queue/detail UI or picker generated operations exist on `main`. Plans 05 and 07 must merge first. Tests load `packages/api-contracts/fixtures/v2-016-picker-task-order.json` through the Plan 07 test adapter; do not fork local response shapes. Do not edit manifests, lockfile, shared providers, API client runtime, generated files, service code, central routes, line actions, pack, or pickup paths.

Published interface: queue is ordered by server cursor/release time; claim sends `expected_version` and an intent key; successful claim navigates to the returned authoritative order projection. Claim loser, cancellation, wrong role/outlet, version conflict, stale cache, and network loss render bounded recovery states. Customer phone/address/payment secrets are absent.

## Ordered tasks

### Task 1: Build queue adapter and view model test-first

**Required skills:** Ponytail, `expo-data-fetching`, `react-native-best-practices`, `tdd`, `zapna-pii-scrubber-india`.

1. Add failing tests for empty/loading/paginated/released-only ordering, stale banner, cold offline, retry, pull-to-refresh, and abort on unmount.
2. Implement generated-client query options, opaque cursor handling, and a pure view model.
3. Run:

```powershell
corepack pnpm --filter @zapna/picker-app test -- tasks
```

Expected RED before implementation, GREEN afterward.

### Task 2: Implement atomic claim UX

**Required skills:** Ponytail, `expo-data-fetching`, `zapna-idempotency-pattern`, `tdd`.

1. Add RED tests for double tap, same-intent key reuse, stale/offline disabled state, claim winner navigation, conflict refresh, wrong-outlet denial, authoritative version replacement, zero paused mutation entries, and no execution on reconnect after an offline or mid-request failure.
2. Implement one visible “Start picking” action. Never add a second start transition or optimistic assignment.
3. Re-run; expected GREEN.

### Task 3: Implement accessible order detail

**Required skills:** Ponytail, `expo-router`, `expo-native-ui`, `react-native-best-practices`, `tdd`.

1. Add RED rendered tests for line list/status, fulfilment mode, server allowed actions, cancelled/terminal states, stale suppression, headings, accessible buttons/list items, large text, and no color-only state.
2. Implement the route and feature components. Display only picking-required product/quantity data.
3. Run:

```powershell
corepack pnpm --filter @zapna/picker-app test
corepack pnpm --filter @zapna/picker-app typecheck
corepack pnpm --filter @zapna/picker-app lint
```

Expected: exits `0`; real rendered tests execute.

## Transactions, security, retry, rollback, and observability

Claim atomicity, tenant authorization, RLS, and audit are server-owned. The app sends one key/version and never retries automatically; a deliberate retry retains the key until a terminal response. Authorized conflicts immediately replace cache from the typed `current` envelope, then refetch for reconciliation; hidden failures expose no projection. Cache is in memory and contains no phone/address. Client behavior is test/device-lab evidence, not a new telemetry route. Rollback removes these routes in the next app release; it cannot undo a successful server claim.

## Dependencies, concurrency, and acceptance

Depends on approved Plans 06 and 08. It can run concurrently with Plan 11 in a separate worktree because paths are disjoint. Accept when no unreleased task is locally synthesized, claim is single-action/non-optimistic, stale/offline cannot mutate, accessibility and all commands pass, and only owned paths changed.

Request independent `gpt-5.6 Luna` review at `high` for projection authority, idempotency, privacy, stale behavior, navigation, and accessibility. Fix every P0-P2 and repeat to zero material findings.
