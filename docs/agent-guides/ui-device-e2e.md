# UI And Device E2E Contract

This guide governs the Zapna-owned Android picker/rider applications and
operator-dashboard logistics surfaces. Customer-app visual design and
implementation are outside this milestone.

## Design And Runtime Rules

- Extend existing Zapna foundations; do not create another dashboard or mobile
  shell.
- Use `design-an-interface` for data/actions, then `design-consultation`,
  `design-html`, and `design-review` where their callable skills are available.
  A Luna-max product/architecture/accessibility panel automatically selects the
  simplest safe proposal; user visual approval is not a blocker.
- Canonical apps are `apps/picker-app` and `apps/rider-app`.
- Use Expo SDK 56, React Native 0.85, Android, the existing Zapna generated
  TypeScript client, and official Expo modules.
- Use `expo-camera`, Expo permissions/config plugins, location, secure storage,
  and notifications. Do not build native camera/barcode, location, secure
  storage, image-recognition, or notification infrastructure.
- Expo Go is not native-module evidence. Build the exact integration-head
  development/E2E APK through `zapna-cloud-worker`.
- Use Agent Device CLI `>=0.19.3` and Android Studio Emulator. Use Playwright
  for deterministic browser E2E and computer use for the final operator
  walkthrough.

## Barcode Contract

Production scanning uses:

- `CameraView`;
- `useCameraPermissions`;
- `barcodeScannerSettings`; and
- `onBarcodeScanned`.

Initially allow `ean13`, `ean8`, `upc_a`, `upc_e`, `code128`, and `qr` only
where a Zapna workflow explicitly defines QR. Mount at most one active
`CameraView`; unmount or deactivate it when the route loses focus.

The boundary is:

```text
Expo BarcodeScanningResult
-> normalized scan result
-> Zapna listing/task-line lookup
-> picker decision
```

One production handler owns duplicate suppression, expected-line validation,
wrong-item feedback, weight/quantity entry, accessible success/error feedback,
the idempotent backend command, and offline queue/replay. Camera permission or
hardware failure offers the bounded manual line action defined by V2-016; the
scanner is evidence input, never catalog/stock authority.

## Deterministic Camera Verification

Use both:

1. **Camera surface:** grant, deny, revoke, and reset permission; open the real
   `CameraView`; verify loading, ready, unavailable, background/return, and
   recovery states.
2. **Recognition:** run `Camera.scanFromURLAsync` against immutable barcode
   image fixtures and pass its real `BarcodeScanningResult` into the same
   handler used by `onBarcodeScanned`. Assert the visible result and actual Core
   side effect.

An E2E-only fixture action/deep link may exist only in an E2E build profile and
application ID. It uses Expo's real image scanner and production handler, never
bypasses domain logic, and has a deterministic gate proving it is absent from
the production bundle. A live virtual-camera barcode test is optional; flaky
webcam injection cannot block repository completion.

## Agent Device Procedure

For every Android journey:

1. Build the current integration-head APK through the cloud worker.
2. Record artifact SHA, package ID, source SHA, build profile, and emulator
   AVD/API/ABI/image.
3. Install the exact artifact and open it with `--relaunch`.
4. Use a fresh `snapshot -i`; act through current refs or durable accessibility
   selectors.
5. Use Agent Device settings for camera/location permission, simulated GPS,
   network/airplane state where supported, app-data reset, and appearance.
6. Assert named expectations with `wait`, `get`, `is`, `find`, settled diffs,
   logs, network evidence, and matching backend/database facts.
7. Capture redacted screenshot/video/log/network artifacts for failures and the
   final pass.
8. Close the session and release device state.

## Mandatory Journeys

### Picker

- Sign in; view and claim an eligible task.
- Deny camera permission, recover, and open the real camera surface.
- Scan the correct barcode; reject a wrong barcode; suppress rapid duplicates.
- Record a positive integer `picked_weight_g` without tolerance or repricing.
- Apply a catalog-approved bounded substitution when the order allows it.
- Reject substitution when the order forbids it; mark shortage/unavailable and
  trigger the defined refund handoff.
- Pack and hand off.
- Lose connectivity, queue an action, reconnect, and replay it exactly once.

### Rider

- Sign in and receive a Core-accepted multi-delivery assignment/route.
- View optimized stop order and start pickup.
- Simulate movement using GPS coordinates.
- Record POD, collect COD, and complete delivery.
- Exercise failed delivery and return.
- Lose connectivity, continue safely, and replay once.
- Continue through deterministic fallback while FleetOps is unavailable.
- Reconcile after FleetOps returns without duplicate transitions.

### Operator dashboard

- Observe real picker/rider/task/assignment/route/tracking/substitution/COD/
  exception facts from Core.
- Confirm protected actions use generated clients and the UI never invents
  domain state.
- Verify empty/loading/error/stale/fallback/retry states.
- Verify keyboard/focus, accessible names/roles, 200% zoom/text, no overflow,
  and 375/390/768/1024/1440 responsive widths.
- Redact tokens, signed URLs, addresses, precise location history, OTPs and
  provider responses.

### Cross-app

Drive the retained-stack golden order from operator import through picker
handoff, FleetOps route, rider POD/COD/delivery, and operator projections using
one correlation ID. UI-local fixture state is forbidden.

## Completion And Repair

Every UI plan/capsule defines stable accessibility labels/test IDs, exact
journeys, deterministic regression tests, expected Core side effects, artifact
paths, and focused rerun commands. Every material dogfood failure gets a
deterministic regression test before repair.

Emit `ui-device-e2e-receipt.v1` with source/binary hashes, package/build IDs,
tool/emulator versions, scenario results, permission/GPS/network inputs,
backend facts, artifact hashes, redaction class, and cleanup proof.

Completion states:

- source implemented but journey not run: `UI_E2E_PENDING`;
- journey failed: `UI_E2E_FAILED`;
- isolated app passed but retained handoff missing: `INTEGRATION_PENDING`;
- all required journeys passed on the retained stack: `UI_E2E_VERIFIED`.

The milestone requires:

- `PICKER_ANDROID_E2E_VERIFIED`;
- `RIDER_ANDROID_E2E_VERIFIED`;
- `OPERATOR_WEB_E2E_VERIFIED`; and
- `CROSS_APP_JOURNEY_VERIFIED`.

Future commands `pnpm repo:ui-device-e2e ...` and
`pnpm repo:browser-e2e ...` remain **CONTRACT_ONLY / NOT_IMPLEMENTED** until
their enabling capsule lands; do not claim they ran earlier.
