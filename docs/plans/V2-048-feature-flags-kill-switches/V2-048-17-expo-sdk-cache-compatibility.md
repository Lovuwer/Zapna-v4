# V2-048 Expo SDK Cache Compatibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Integrate the feature flag SDK into customer, picker, and rider Expo apps with app metadata, cache keys, TTL, foreground refresh, and stale-client behavior.
**Architecture:** Expo apps share `@zapna/feature-flags-ts` logic and supply app-specific metadata from existing app metadata modules. Local cache is client-safe only and falls back to defaults after TTL.
**Tech Stack:** Expo app metadata, TypeScript 5.8.3, pnpm, generated API client, React Native test runtime.

---

## Source Inputs

- Primary spec sections: Implementation Notes, NFR client cache TTL, Failure Modes client offline, Edge Cases tenant/store change, Mobile/Web Tests
- Existing files: `apps/customer-app/src/app-metadata.ts`, `apps/picker-app/src/app-metadata.ts`, `apps/rider-app/src/app-metadata.ts`, app `src/api-client.ts` files
- Prior plan: `V2-048-16-typescript-web-sdk.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `expo:native-data-fetching`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for cache fixtures.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `apps/customer-app/src/feature-flags.ts`
- Create: `apps/customer-app/src/feature-flags.test.mjs`
- Create: `apps/picker-app/src/feature-flags.ts`
- Create: `apps/picker-app/src/feature-flags.test.mjs`
- Create: `apps/rider-app/src/feature-flags.ts`
- Create: `apps/rider-app/src/feature-flags.test.mjs`
- Modify: `packages/feature-flags-ts/src/client.ts`
- Modify: `package.json` if repo unit test glob must include app feature flag tests.

## Tasks

- [ ] Wire each Expo app to provide surface, device OS, app version, native build number, runtime version, and update channel from app metadata.
- [ ] Include tenant/outlet/surface/app version/runtimeVersion/update-channel in cache keys so tenant/store changes do not reuse unsafe values.
- [ ] Refresh flags on app foreground/focus and network reconnect.
- [ ] Return unexpired last-known-good values while offline and safe defaults after TTL expires.
- [ ] Handle `426 client.version_unsupported` by surfacing safe metadata for app update flow and disabling local reassignment.
- [ ] Run the 1000-row bucketing golden-vector file through the Expo React Native runtime for customer, picker, and rider apps, and require manifest publisher evidence to include the Expo runtime matrix.
- [ ] Prove no direct component fetches bypass generated flag client in customer, picker, and rider apps.
- [ ] Keep server-only decisions out of Expo; money/auth/privacy/inventory/compliance/order-state behavior remains server-authoritative.

## Verification Commands

```powershell
corepack pnpm --filter @zapna/customer-app test
corepack pnpm --filter @zapna/picker-app test
corepack pnpm --filter @zapna/rider-app test
corepack pnpm repo:expo -- --spec V2-048 --report json
corepack pnpm repo:test:unit --report json
```

Expected output:

- Expo tests prove cache key dimensions, foreground refresh, offline TTL behavior, stale-client 426 handling, Expo React Native golden-vector parity, and no direct fetch bypass.
- Expo gate reports V2-048 app metadata and compatibility evidence.

## Acceptance Criteria

- [ ] Customer, picker, and rider apps consume client-safe flags through the shared SDK.
- [ ] Customer, picker, and rider apps pass the same golden-vector parity file as Go and web SDK runtimes.
- [ ] Expo cache uses all required dimensions and expires after TTL.
- [ ] Expo apps never become authority for server-only decisions.
