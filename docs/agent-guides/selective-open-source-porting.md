# Selective Open-Source Porting Contract

Use donor source to save implementation time without importing another commerce
authority. Port only the smallest useful behavior, interaction, fixture, or
test. The resulting code, API, storage, branding, and applications are Zapna
owned.

Legal/licensing decisions belong to the project owner. Record provenance,
license, attribution, notice, and unresolved legal items, but do not pause
repository implementation solely for legal review. Production distribution may
still be release-blocked by the owner's unresolved decision.

## Port Manifest

Every port capsule owns one reviewable manifest:

```json
{
  "schema_version": "oss-port.v1",
  "candidate": {"name": "", "url": "", "revision": "", "license": ""},
  "decision": "copy_vendor|port_adapt|separate_subsystem|reference_only|reject",
  "allowlist": [{"path": "", "purpose": "behavior|fixture|test", "sha256": ""}],
  "zapna_target": [{"path": "", "authority": ""}],
  "forbidden_imports": [],
  "notices": [{"path": "", "license": "", "attribution": ""}],
  "conformance": [{"upstream_case": "", "zapna_test": ""}],
  "provenance_status": "RESOLVED|PROVENANCE_UNRESOLVED",
  "owner_legal_status": "RECORDED|ACCEPTED|REJECTED",
  "rollback": ""
}
```

The future command `pnpm repo:oss-port --manifest <path> --report json` is
**CONTRACT_ONLY / NOT_IMPLEMENTED** until an enabling capsule lands. Until then,
review the JSON and source hashes directly.

## Immutable Upstream Pins And Allowed Reuse

### FleetOps — separate private subsystem

- Revision: `df0ed096c152a753daa39198bf73aaaba991af7f`
- Decision: `separate_subsystem`
- Useful sources:
  - `server/src/Orchestration/Engines/DriverAssignmentEngine.php`
  - `server/src/Orchestration/Engines/RouteSequencingEngine.php`
  - `server/src/Orchestration/Engines/VroomOrchestrationEngine.php`
  - `server/src/Orchestration/Engines/CapacityAllocationEngine.php`
  - `server/tests/VroomOrchestrationEngineTest.php`
  - `server/tests/CapacityAllocationEngineTest.php`
  - `server/tests/OrderActivityFlowRegressionTest.php`
  - `server/tests/TrackingIntelligenceTest.php`
- Adapt only assignment, capacity-aware grouping, VROOM routing, tracking
  computation, and logistics/POD support into the private local
  `zapna-fleetops` fork.
- Reject Fleetbase IAM, customer/catalog/payment/order models, public APIs,
  consoles, generic fleet administration, and direct app access.

### Navigator — rider interaction donor

- Revision: `36292d369f4a314381db21985a82526d9eaefef3`
- Decision: `port_adapt`
- Useful sources:
  - `src/screens/OrderScreen.tsx`
  - `src/screens/ProofOfDeliveryScreen.tsx`
  - `src/components/OrderActivitySelect.tsx`
  - `src/components/OrderWaypointList.tsx`
  - `src/components/LiveOrderRoute.tsx`
  - `src/components/OrderProofOfDelivery.tsx`
  - `src/components/QrCodeScanner.tsx`
  - `src/contexts/OrderManagerContext.tsx`
- Port only route progress, stop/job presentation, POD interaction, tracking and
  offline/retry behavior. Replace Fleetbase SDK/auth/storage/API assumptions
  with Expo official modules and the Zapna generated client.

### Enatega — Expo layout/workflow donor

- Revision: `7bbfbcc73946cb2698b98f036c3d20ee44b6654b`
- Decision: `reference_only` or `port_adapt` per file manifest
- Useful sources include rider order cards/detail/status/navigation and:
  - `enatega-multivendor-rider/lib/apollo/mutations/order.mutation.ts`
  - `enatega-multivendor-rider/lib/apollo/mutations/rider.mutation.ts`
  - adjacent rider order queries/detail screens at the same revision
- Port useful visual composition and state-transition UX only. Reject Apollo,
  GraphQL schema, Enatega backend, auth, persistence, manual dispatch authority,
  wallet, and payment behavior.

### InvenTree server/mobile — barcode and stock workflow donor

- Server revision: `5e9a840e41c51264b642f6089e018c174bd83912`
- Mobile revision: `73b8de565a6ec8a959ff4bb3b2160576fde89940`
- Decision: `port_adapt` for allowlisted tests/fixtures and `reference_only`
  for interaction behavior
- Useful sources:
  - `src/backend/InvenTree/plugin/base/barcodes/`
  - barcode-related server tests adjacent to that package
  - `lib/barcode/handler.dart`
  - `lib/barcode/barcode.dart`
  - `lib/barcode/camera_controller.dart`
  - `lib/barcode/controller.dart`
  - `lib/barcode/stock.dart`
  - `lib/barcode/wedge_controller.dart`
  - `test/barcode_test.dart`
- Port normalization, hardware-wedge behavior, duplicate/error feedback,
  count/adjustment scenarios, fixtures, and tests. Do not copy Flutter camera
  code or run InvenTree/Django as inventory authority. Production camera uses
  `expo-camera`.

### OCA Shopfloor — picking scenario reference

- Requested revision: `0e0a8ac511846229b5efe5c87b15816842c20f32`
- Status: `PROVENANCE_UNRESOLVED`; no source may be copied from this pin until it
  resolves to immutable upstream content.
- Reference-only paths observed on a reachable branch:
  - `shopfloor_base/services/scan_anything.py`
  - adjacent `shopfloor_base` service/action/workstation tests
- Once provenance resolves, port only picking, packing, shortage, substitution,
  recovery scenarios, and their test vectors. Do not import Odoo models,
  runtime, ORM, auth, modules, or persistence.

### Pallet

- Decision: `reject`
- It is old, beta, AGPL/coupled to Fleetbase, and would create a second
  inventory/persistence model. It may supply vocabulary only.

## Fast-Port Rules

- One Luna-high capsule per disjoint Zapna module/path; use Luna-max only for
  high-risk persistence/security/authority seams and independent review.
- Never copy a whole repository or dependency tree. Start from the allowlisted
  upstream test/behavior, write a Zapna conformance test, then port the minimum
  code needed to pass it.
- Replace upstream data models, GraphQL, SDK, auth, storage, networking,
  telemetry, branding, and navigation shell.
- Use existing Zapna modules, generated clients, Expo official modules, and
  platform primitives before adding dependencies.
- Record upstream path, revision, file hash, adaptation note, target path, and
  retained test in the manifest and completion fragment.
- Keep port capsules independently mergeable. Shared route/OpenAPI/client/
  runtime wiring belongs to the later integration capsule.

## Authority And Acceptance Gates

A port fails closed if its revision/file hash is unresolved, its source is
outside the allowlist, it imports a forbidden authority, or its Zapna
conformance test does not pass. Security, privacy, tenant/outlet isolation,
idempotency, rollback, offline replay, and failure behavior remain Zapna
requirements even when upstream omitted them.

Legal review does not block repository work, but unresolved legal status is
reported as a release blocker. Provenance does block copying because the source
being copied would be unknown; use reference behavior or another donor until it
is resolved.
