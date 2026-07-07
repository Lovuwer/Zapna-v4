# V2-048 TypeScript Web SDK Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the web TypeScript SDK for client-safe flags, parity evaluation, cache TTL, focus refresh, metadata, and conversion tagging.
**Architecture:** The SDK consumes generated API clients and signed SDK manifests. It may evaluate client-safe flags using the public salt and manifest data, but server decisions remain authoritative for money, auth, privacy, inventory, compliance, tenant isolation, and order state.
**Tech Stack:** TypeScript 5.8.3, Node.js 22.16.0, pnpm, generated `@zapna/api-client-ts`.

---

## Source Inputs

- Primary spec sections: Implementation Notes SDK methods, Evaluation APIs, Deterministic Bucketing, NFR client cache TTL, Mobile/Web Tests, Security and Privacy
- Existing files: `packages/feature-flags-ts/package.json`, `packages/api-client-ts/src/client.ts`, `apps/customer-web/src/api-client.ts`
- Prior plans: `V2-048-05-deterministic-bucketing-parity.md`, `V2-048-08-evaluate-bootstrap-api.md`, `V2-048-15-sdk-manifest-salt-lifecycle.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for SDK cache/log fixtures.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `packages/feature-flags-ts/src/index.ts`
- Create: `packages/feature-flags-ts/src/client.ts`
- Create: `packages/feature-flags-ts/src/client.test.mjs`
- Create: `packages/feature-flags-ts/src/cache.ts`
- Create: `packages/feature-flags-ts/src/cache.test.mjs`
- Create: `packages/feature-flags-ts/src/conversion.ts`
- Create: `packages/feature-flags-ts/src/conversion.test.mjs`
- Modify: `packages/feature-flags-ts/package.json`

## Tasks

- [ ] Expose `getBoolean`, `getVariant`, `getJson`, `isInRollout`, `refresh`, `getSource`, and `tagConversion`.
- [ ] Return value metadata from every SDK method: source, servedAt, revisionNo, cacheTtlSeconds, fallbackReason, and client exposure where applicable.
- [ ] Cache client-safe values for 60 seconds by default and mark values stale after TTL.
- [ ] Refresh on browser focus and recover from offline mode by returning unexpired last-known-good values, otherwise default values with fallback reason.
- [ ] Use tenant/outlet/surface/app version/runtimeVersion/update-channel in cache key where the web surface supplies them.
- [ ] Handle `426 client.version_unsupported` with safe minimum-version metadata and no local bucket reassignment.
- [ ] Implement `tagConversion` via `POST /v1/flags/conversions` with required `Idempotency-Key`, allowlisted event name, analytics `conversion_id`, and no free-form conversion payload API.
- [ ] Add tests proving server-only flags are not requestable through public client-safe flows.

## Verification Commands

```powershell
corepack pnpm --filter @zapna/feature-flags-ts test
corepack pnpm --filter @zapna/feature-flags-ts typecheck
corepack pnpm api:generate --report json --spec V2-048
corepack pnpm repo:test:unit --report json
```

Expected output:

- SDK tests prove method metadata, TTL, focus refresh, offline fallback, 426 handling, conversion idempotency header, no raw PII payloads, and parity vector consumption.
- Typecheck succeeds for `@zapna/feature-flags-ts`.

## Acceptance Criteria

- [ ] Web SDK provides all methods named by V2-048.
- [ ] Last-known-good cache is TTL-bound and never authoritative for server decisions.
- [ ] `tagConversion` cannot send raw free-form conversion payloads.
