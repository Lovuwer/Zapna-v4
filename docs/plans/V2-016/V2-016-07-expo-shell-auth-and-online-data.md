# V2-016 Plan 07: Expo Shell, Authentication, and Online-Only Data

> **For implementation agents:** REQUIRED SUB-SKILLS: Use `using-git-worktrees` for branch `codex/v2-016-07-picker-shell`, then `executing-plans`. Apply Ponytail full mode; reuse the existing client/session runtime and add no offline mutation machinery.

**Goal:** Replace the null picker scaffold with a tested Expo Router shell, V2-026-owned native login seam, online/stale policy, and accessible Android primitives.

**Architecture:** One app-shell owner installs the V2-001-compatible Expo dependencies, creates providers and route groups, and exposes small app-local interfaces consumed by feature slices. SecureStore remains the only secret store. TanStack Query is used only for memory-resident reads. Mutations use a direct imperative generated-client runner after a fresh online preflight, so no mutation can enter TanStack's paused/resume queue.

**Tech Stack:** Expo SDK 56, Expo Router, React Native, TanStack Query, Expo Network, Expo Crypto, SecureStore, React Native Testing Library.

---

## Scope, evidence, and ownership

Own exactly:

```text
apps/picker-app/package.json
apps/picker-app/tsconfig.json
apps/picker-app/app.config.ts
apps/picker-app/app/_layout.tsx
apps/picker-app/app/index.tsx
apps/picker-app/app/(auth)/**
apps/picker-app/app/(picker)/_layout.tsx
apps/picker-app/src/app/**
apps/picker-app/src/auth/**
apps/picker-app/src/network/**
apps/picker-app/src/query/**
apps/picker-app/src/mutations/intent.*
apps/picker-app/src/testing/**
apps/picker-app/src/testing/package-contract.test.mjs
apps/picker-app/jest.config.cjs
apps/picker-app/jest.setup.ts
apps/picker-app/eslint.config.js
apps/picker-app/src/react-native.d.ts (delete after real types compile)
pnpm-lock.yaml
```

Current app root returns `null`; direct Expo/React/Router/test dependencies are absent. Reuse `apps/picker-app/src/api-client.ts`, the shared dynamic-bearer/AbortSignal/logout-purge client, and existing SecureStore adapter without editing them. Plan 05 must be merged. V2-001 must publish the approved Android application ID and real non-fixture EAS project/update IDs; update `app.config.ts` only from that merged contract and block if it is absent.

Production auth wiring is blocked until V2-026 publishes a native Kratos session-completion/device-binding-proof adapter. The app may define and fake this narrow interface:

```ts
export interface NativeSessionCompletion {
  sendPickerLoginOtp(phoneE164: string, signal: AbortSignal): Promise<ProofFlow>;
  verifyPickerLoginOtp(flowRef: string, otpCode: string, signal: AbortSignal): Promise<PickerSession>;
}
```

Its merged V2-026 implementation hard-codes `client_surface=picker_app`, `purpose=login`, and `register_if_missing=false`; no UI input can set those fields or `tenant_hint`. Unknown accounts use the same non-enumerating response. Completion requires server-resolved picker role, six capabilities, and tenant/store/outlet membership, then stores only the resulting session/device secret through the existing secure adapter. V2-016 must not derive a token from `identity_context`, store OTP/phone in AsyncStorage, or implement device proof.

## Online, idempotency, privacy, and failure contract

- Last successful GET remains in memory only. Failed refresh retains read-only data with “May be out of date” and server/update time.
- Cold offline start shows a full offline state. Stale/offline disables all mutations.
- Reconnect refetches the active task/order before actions become enabled.
- Do not use TanStack `useMutation`/`MutationCache`: its offline pause/resume behavior is a forbidden mutation queue. `runOnlineIntent` checks fresh Expo Network state and calls the generated client directly with no automatic retry. A connectivity race fails the current call and never resumes on reconnect.
- `expo-crypto` creates one UUID per explicit intent; retries of that unresolved intent reuse it, terminal result/discard clears it.
- Every request gets an AbortSignal and navigation/unmount aborts it.
- Problems replace local data with the authoritative projection when provided.
- Logs/tests never contain phone, OTP, token, device secret, address, or free-form customer data.

## Ordered tasks

### Task 1: Activate real Expo and test dependencies

**Required skills:** Ponytail, `expo-router`, `expo-native-ui`, `react-native-best-practices`, `tdd`.

1. Add `src/testing/package-contract.test.mjs`, runnable with the existing Node test runner, for `expo-router/entry`, direct React/React Native dependencies, Expo Network/Crypto, Jest/Expo lint scripts, approved `expo.android.package`, non-fixture EAS project/update IDs, and absence of the declaration shim.
2. Run `node --test apps/picker-app/src/testing/package-contract.test.mjs`; expected RED naming the first absent dependency/config.
3. Add the exact already-resolved SDK baseline, then let Expo resolve its SDK-compatible modules:

```powershell
corepack pnpm --filter @zapna/picker-app add expo@56.0.12 react@19.2.7 react-native@0.86.0 @tanstack/react-query@5.80.7
corepack pnpm --filter @zapna/picker-app exec expo install expo-router expo-network expo-crypto react-native-safe-area-context react-native-screens expo-linking expo-constants expo-status-bar
corepack pnpm --filter @zapna/picker-app exec expo install --dev jest jest-expo @types/jest @testing-library/react-native react-test-renderer eslint eslint-config-expo
```

4. Create `jest.config.cjs` with `preset: "jest-expo"` and `setupFilesAfterEnv: ["<rootDir>/jest.setup.ts"]`; add `src/testing/render-smoke.test.tsx` importing a not-yet-created `TestRenderTarget`. Run `corepack pnpm --filter @zapna/picker-app exec jest --runInBand src/testing/render-smoke.test.tsx`; expected RED naming the missing target. Add the minimal native `Text` target, rerun the same exact command, and expect one passing rendered test. Create the Expo flat ESLint config. Set scripts to `jest --runInBand` and `expo lint`; a zero-test result fails.
5. Reconcile the package `zapna.baseline` with the merged V2-001 SDK-56 manifest in the same change; a mismatch is blocking, not an excuse to suppress Expo doctor. Delete the shim only after typecheck succeeds.
6. Re-run `node --test apps/picker-app/src/testing/package-contract.test.mjs`; expected GREEN. Re-run `corepack pnpm --filter @zapna/picker-app exec jest --runInBand src/testing/render-smoke.test.tsx`; expected GREEN with one rendered test.

### Task 2: Build providers, route groups, and session state

**Required skills:** Ponytail, `expo-router`, `expo-data-fetching`, `expo-native-ui`, `zapna-india-otp-dlt`, `zapna-pii-scrubber-india`, `tdd`.

1. Add failing tests in `src/auth/picker-session.test.ts` and `src/auth/auth-routes.test.tsx` for fixed picker/login/no-registration fields, absence of caller tenant hint, unknown-account non-enumeration, denial before role/capability/outlet resolution, signed-out/signed-in routing, session bootstrap, OTP resend countdown, abort on navigation, and logout purge when network logout fails.
2. Build `_layout`, auth phone/OTP screens, picker layout, runtime/query/network providers, and the V2-026 interface.
3. Ensure the root provider waits for bootstrap and never renders a picker route before role/outlet authorization.
4. Run `corepack pnpm --filter @zapna/picker-app exec jest --runInBand src/auth`; expected RED before implementation and GREEN afterward with nonzero tests.

### Task 3: Implement online/stale and intent primitives

**Required skills:** Ponytail, `expo-data-fetching`, `react-native-best-practices`, `zapna-idempotency-pattern`, `tdd`.

1. Add RED tests for fresh/stale/cold-offline, reconnect read refetch, mutation suppression, zero `MutationCache` entries, no execution on reconnect after offline preflight or a mid-request network race, no replay after restart, same-intent key reuse, new-intent key rotation, authoritative error replacement, and abort.
2. Implement pure state reducers/hooks with Expo Network and Expo Crypto. Keep read cache memory-only and route all writes through the direct `runOnlineIntent` runner.
3. Add accessibility tests: roles, labels, disabled/busy state, live-region error/stale announcements, 48dp target, font scaling, and no color-only state.
4. Run:

```powershell
corepack pnpm --filter @zapna/picker-app test
corepack pnpm --filter @zapna/picker-app typecheck
corepack pnpm --filter @zapna/picker-app lint
corepack pnpm --filter @zapna/picker-app expo:doctor
```

Expected: all exit `0`, real tests execute, Expo doctor reports no dependency mismatch.

## Transactions, rollback, and observability

The app never owns a business transaction. It supplies expected version/idempotency key and trusts the authoritative server result. Errors are bounded problem codes with correlation ID only. There is no accepted mobile telemetry transport, so stale/offline/abort behavior is proven by tests and device-lab artifacts; do not invent a ninth route or no-op emitter. Server operation telemetry is owned by Plan 13. Rollback uses the prior EAS release/update channel and leaves no mutation queue to drain.

## Dependencies, concurrency, and acceptance

Depends on approved Plan 06, including its merged V2-026 native session adapter. This is the only app manifest/lockfile/shell owner; rebase immediately before regenerating `pnpm-lock.yaml`. Plans 09 and 11 may fan out only after Plan 08 approves and may not edit these paths.

Accept when real native tests run, auth does not create a token authority, stale/offline behavior is read-only, accessibility checks pass, and all commands exit `0`. Request independent `gpt-5.6 Luna` review at `xhigh` for auth/session, PII, online-only guarantees, dependencies, and Android accessibility; fix P0-P2 and repeat to zero material findings.
