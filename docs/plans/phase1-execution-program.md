# Zapna Phase 1 Execution Program

- **Status:** Coordinator routing contract; not an implementation plan or
  production-readiness verdict.
- **Audited source baseline:** `67a55eaddba5909cb68ee0c625abbf5df71b78cd`
- **Audit date:** 2026-08-03
- **Canonical specs:** `docs/specs`

## Purpose

This is the continuous dependency order for completing the supermarket
onboarding, import, picker, private logistics, rider, tracking, COD, exception,
and operator-observation milestone. It distinguishes what exists from what the
new contracts still require, routes independent work in parallel, and reserves
shared/generated files for serialized integration.

Use `docs/agent-guides/phase1-universal-agent-prompt.md` for every delegated
capsule. A changed spec needs a current reviewed plan and `READY` capsule before
production edits. A blocked capsule does not stop other independent ready work.

## Audited Starting Point

The baseline already contains substantial reviewed foundations and import work:

| Surface | Starting state | Required delta |
| --- | --- | --- |
| V2-001/V2-004/V2-026/V2-050 | Merged foundations | Consume; do not duplicate workspace, Core/RLS/idempotency, auth, or contract/client authority. |
| V2-029/V2-033 | Upload/scan/parse/import-kind substantially merged | Reuse the sheet pipeline; add only V2-029's bounded private `delivery_proof` compatibility before V2-028 POD integration. |
| V2-035 | Mapping, Gemini boundary, profiles, reads, and real-smoke support merged | Add versioned master-taxonomy input/output constraints and stale-snapshot behavior. |
| V2-025 | Validation, review/apply, durable outcome, and operator action coordinates substantially merged | Add taxonomy binding/revalidation and substitution/order handoff; preserve its publish authority. |
| V2-024 | Catalog/stock and compatibility work substantially merged | Add the global two-level master taxonomy and store-listing references. |
| V2-039 | Facts, persistence, reads, activation, and snapshot handoff merged | Consume as commercial authority; no new standalone V2-039 lane is expected unless readiness proves a real delta. |
| V2-013 | Operator import control room and supporting contracts merged | Preserve it; add logistics/substitution/COD/exception projections later. |
| V2-003 | Lifecycle policy exists | Extend only for accepted substitution/picker/delivery decisions. |
| V2-068 | Partial order-root code exists | Complete multi-supermarket saved carts and atomic COD order admission after upstream contracts. |
| V2-071 | Capacity policy/store exists | Consume as capacity authority. |
| V2-074 | Specification only | Plan and implement onboarding, activation, one-outlet, and exclusive radius. |
| V2-075 | Specification only | Plan and implement private Core/FleetOps integration and local fork. |
| V2-015/V2-016 apps | Auth/client scaffolding only | Implement actual Zapna-owned rider and picker applications. |
| V2-028/V2-057/V2-059/V2-072 | Missing or materially partial | Plan and implement active delivery, stock-count, substitution, and tracking contracts. |

This inventory is a source audit, not a claim that any full product spec is
production ready. Completion contracts created by later implementation replace
these prose observations.

## Dependency Spine

```mermaid
flowchart TD
  F["Foundations V2-001/004/026/050"]
  T["V2-024 master taxonomy"]
  G["V2-014 exclusive serviceability module"]
  O["V2-074 onboarding lifecycle + activation"]
  S["V2-059 substitution + V2-003 decisions"]
  U["V2-029 delivery-proof upload"]
  L["V2-075 private logistics contract"]
  M["V2-035 taxonomy mapping"]
  A["V2-025 approval/apply revalidation"]
  C["V2-067 context + V2-068 carts/order admission"]
  P["V2-016 picker + V2-057 counts"]
  D["V2-028 delivery task"]
  R["V2-015 rider + V2-072 tracking"]
  X["V2-038 exception/refund handoff"]
  UI["V2-013 logistics operator surfaces"]
  I["V2-050 contracts/clients/runtime integration"]
  E["Retained stack + cross-app E2E"]

  F --> T
  F --> G
  F --> O
  F --> L
  T --> O
  G --> O
  T --> S
  F --> U
  T --> M --> A
  O --> C
  T --> C
  S --> C
  A --> C
  C --> P
  C --> D
  U --> D
  L --> D
  D --> R
  P --> X
  R --> X
  P --> UI
  R --> UI
  X --> UI
  C --> I
  P --> I
  R --> I
  UI --> I --> E
```

## Execution Waves

### Wave 0 — Land and plan the accepted contracts

1. Merge this reviewed specification package into the chosen integration base.
2. Generate current implementation plans and ready capsules only for actual
   deltas. Do not recreate plans for already merged behavior.
3. Each plan names disjoint files, at most one migration per capsule, focused
   edit/capsule gates, and its completion fragment.
4. Pin and inspect the donor revisions through the selective-porting guide.
   Resolve the OCA provenance pin before copying any OCA source.

Wave 0 is serialized because it establishes ownership, migration reservations,
public interfaces, and the dependency contract hashes consumed by every lane.

### Wave 1 — Independent domain contracts and persistence

These lanes may run concurrently in separate worktrees after their capsules are
`READY`:

- **A — V2-024 catalog contracts:** global two-level IDs/version, visible
  inactive-empty categories, directed same-store substitute relationships,
  RLS/ACL, and shared readers.
- **B1 — V2-014:** center/radius configuration, geometry/non-overlap policy,
  provider adapter, and resolver interface.
- **B2 — V2-074 bootstrap/lifecycle:** applicant bootstrap, owner binding,
  exactly one outlet, draft/configure/submit/reject/pause/close. Its activation
  capsule starts only after A and B1 publish reviewed contracts.
- **D — V2-075 Core boundary:** versioned command/fact envelopes, Core
  outbox/inbox, validation/CAS, deterministic fallback, and fake adapter.
- **E — `zapna-fleetops`:** local fork, pinned donor provenance, VROOM,
  assignment/grouping/route/tracking adaptation and conformance tests.
- **F — V2-057 domain only:** bounded session/count/variance rules,
  persistence, and the data-only `PhysicalCountDecision` contract. It does not
  apply canonical stock in this wave. Its picker scan UI waits for V2-016's
  shared handler and does not block V2-016.

Lanes D and E publish a narrow contract to each other but own different
repositories. No app, dashboard, OpenAPI snapshot, generated client, central
HTTP wiring, or retained-stack manifest is edited in Wave 1.

### Wave 2 — Consumers of the new authorities

Start a lane only when its named dependency completion contracts are registered:

- V2-035 taxonomy-aware deterministic/Gemini mapping after Wave 1A.
- V2-025 taxonomy revalidation/approval after V2-035 and Wave 1A.
- V2-059/V2-003 checkout preference, V2-024-approved substitute candidates,
  picker lifecycle decisions, and unavailable/refund handoff after Wave 1A.
- V2-029 private `delivery_proof` upload/scan/read compatibility after the
  reviewed V2-028 task/POD binding contract. It extends the existing upload
  authority only and must finish before V2-028's POD completion capsule.
- V2-067 supermarket resolution and saved-cart context after the reviewed
  V2-074 activation contract.
- V2-068 per-supermarket carts and atomic COD order/stock/capacity admission
  after V2-025, V2-067, V2-039, V2-059, and V2-071 contracts.
- V2-068 `ApplyPhysicalCountDecision` plus V2-057 approval-route integration
  after Wave 1F publishes the decision contract and the V2-068 stock-account
  seam is present. This may precede full cart/order admission but uses the same
  canonical account lock/transaction authority.
- V2-016 picker task persistence/API, barcode handler, positive integer
  `picked_weight_g` fact, shortage/substitution/pack/handoff/offline command
  queue after V2-068 and V2-059.
- V2-028 delivery task/outbox, multi-delivery assignment acceptance, fallback,
  COD/POD/failure/return facts after V2-068 and Wave 1D; its POD capsule also
  waits for the V2-029 delivery-proof compatibility above.
- V2-072 privacy-safe tracking storage/read projection after V2-028 and the
  V2-075 tracking fact contract.

The product-domain lanes may be parallel when paths and migrations are disjoint.
Mapping must merge before approval revalidation; approval must merge before
order admission; order admission must merge before picker/delivery consumers.

### Wave 3 — Zapna-owned applications and operator surfaces

Run these in parallel after their APIs are contract-stable:

- V2-016 Android picker application.
- V2-057 bounded count screens after V2-016 publishes the shared scan handler.
- V2-015 Android rider application.
- V2-013 operator picker/rider/assignment/route/tracking/substitution/COD/
  exception projections.
- V2-038 unavailable-line, failed-delivery return-to-store, and refund-policy
  handoff.

Picker and rider use Expo SDK 56, official Expo modules, and the Zapna generated
client. UI lanes may own local screen/navigation/test files but not generated
clients or public contract snapshots. V2-013 calls Core only and never FleetOps.

### Wave 4 — Serialized contract and runtime integration

In one integration worktree:

1. Merge reviewed lane heads in dependency order.
2. Resolve only genuine conflicts without dropping owner changes.
3. Publish V2-050 routes, OpenAPI, generated TypeScript clients, capabilities,
   central HTTP wiring, shared job registration, and app/dashboard client
   adoption.
4. Connect the private V2-075 adapter, River workers, and official migrations
   to one Core runtime.
5. Aggregate capsule fragments into registered Spec Completion Contracts.
6. Run batch migration/security/contract/generated-client gates once.

No unfinished business logic may be hidden in this integration wave.

### Wave 5 — Retained hosted stack and E2E

Use `docs/agent-guides/retained-hosted-stack.md` and
`docs/agent-guides/ui-device-e2e.md`.

The integration owner creates one retained stack containing one Core build, one
Core Postgres database with all migrations and River tables, upload/scan/parser/
mapping/apply, onboarding/serviceability, COD/order, picker, private FleetOps/
VROOM, rider/tracking, and the existing operator dashboard.

Run the golden journey:

```text
register/activate supermarket
-> upload/scan/parse workbook
-> map/review/apply
-> assert taxonomy/catalog/stock
-> resolve customer address
-> create COD order
-> picker scan/substitute/pack/handoff
-> Core outbox
-> FleetOps assignment/grouped route
-> Core accepts facts
-> rider tracking/POD/COD/delivery
-> operator projections
-> FleetOps outage fallback
-> restart/replay
-> zero-duplicate reconciliation
```

Run Android picker/rider journeys with Agent Device and the emulator, and the
operator walkthrough with browser/computer use. Repair every material UI issue
with a deterministic regression test, then rerun only affected journeys.

The milestone completes only with the required UI receipts and a retained-stack
`VERIFIED` receipt bound to exact source, images, schema, fixture, client, and
manifest hashes.

## Shared-File Reservation

Only Wave 4 or a specifically assigned contract capsule may edit:

- global OpenAPI snapshots and route registries;
- generated TypeScript clients;
- central Core HTTP wiring;
- shared River/job registration;
- SQLC-generated output;
- root workspace/app native dependency policy;
- retained-stack manifests and final golden fixtures;
- aggregate Spec Completion Contract registries.

Product lanes publish typed local contracts/fakes and focused tests without
claiming these paths.

## Blocker Routing

- `NOT_READY`: record the exact missing contract and queue its owning capsule;
  continue other ready lanes.
- Plan mismatch or minimal owned-path expansion: one Luna-max architecture/
  security/UX panel may select a reversible in-scope amendment. Repair one
  owning invariant, not multiple ceremonial repair lanes.
- Missing external provider credentials: use a contract-faithful fake for
  repository verification and report `EXTERNAL_E2E_BLOCKED`; continue all other
  repository work.
- Missing staging, rollback, telemetry, or operational evidence:
  `RELEASE_BLOCKED`, not source-incomplete.
- Irreversible retained-data mutation or a real security contradiction blocks
  only that lane and requires user authority.

## Final Merge Boundary

The dedicated fulfilment integration branch may be reviewed and committed but
must not be merged into `main`, pushed, deployed, published, or released unless
the user separately authorizes that action. Preserve the unsquashed dependency
and receipt-bound history.
