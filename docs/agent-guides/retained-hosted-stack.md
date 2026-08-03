# Retained Hosted-Stack Contract

Individual feature slices are not the milestone deliverable. One integration
owner connects them through real routes and persisted side effects in one
retained hosted test stack.

## Required Runtime

The stack contains:

- one authoritative Zapna Core build;
- one Core PostgreSQL database with every accepted migration, forced-RLS role
  setup, River queue schema, and least-privilege worker grants;
- V2-026 auth and real operator/rider/picker fixtures;
- V2-029 object storage, OpenBao capability, and scan services;
- V2-033 parser and real River worker;
- V2-035 deterministic/fake or configured Gemini mapping;
- V2-025 validation, approval, apply, and durable outcome;
- V2-024 taxonomy/catalog/stock;
- V2-039 commercial facts and V2-071 capacity;
- V2-074 onboarding/exclusive serviceability and V2-068 COD order admission;
- V2-016 picker and V2-028 delivery tasks;
- private V2-075 FleetOps/VROOM;
- V2-015 rider and V2-072 tracking;
- the existing V2-013 operator dashboard.

Existing slice-specific Compose/launch files become internal fragments of this
manifest. They are not final evidence when run independently. A missing River
table is a stack-provisioning defect, not proof that the feature consuming the
worker is unfinished.

## Controller Interface

The planned interface is:

```text
pnpm stack reconcile --manifest infra/stacks/phase1-retained.yaml --verify golden-workbook
pnpm stack status --manifest infra/stacks/phase1-retained.yaml --json
pnpm stack verify --manifest infra/stacks/phase1-retained.yaml --journey golden-workbook
pnpm stack purge --manifest infra/stacks/phase1-retained.yaml --fixture-namespace <ns> --approval-ref <ref>
```

These commands are **CONTRACT_ONLY / NOT_IMPLEMENTED** until a ready
implementation capsule publishes them. Before that, an integration plan must
name the exact existing scripts used and may not claim these commands ran.

- `reconcile` idempotently creates or updates the stack under a serialized
  lease. It never purges.
- `status` distinguishes process health from verified contract connectivity.
- `verify` runs the journey against the same retained services and namespace.
- `purge` is explicit, defaults to dry-run, accepts only an exact synthetic
  namespace/manifest hash/approval, and refuses production or unknown targets.

For speed, disposable namespaced test volumes may be recreated instead of
auditing unrelated historical volumes. Never inspect, mutate, or delete
unrelated retained state.

## Manifest Contract

`phase1-retained.yaml` pins:

- Zapna and `zapna-fleetops` source SHAs;
- container images, lockfiles, toolchains, and donor provenance digests;
- Core/FleetOps migration heads and schema fingerprints;
- River table and worker-role readiness;
- route/OpenAPI/generated-client hashes;
- object-storage, scan, parser and mapping dependencies;
- secret references without secret values;
- retained volume and fixture namespace;
- required Spec Completion Contracts;
- golden-workbook fixture digest;
- UI binary/package identifiers; and
- receipt/evidence output paths.

Invalid pins or a missing required completion contract fail before mutation.

## Golden Journey

The required journey is:

```text
register and activate supermarket
-> authenticate operator
-> upload/store/scan real workbook
-> parse with River
-> produce taxonomy-bound mapping suggestions
-> review and approve/apply
-> assert taxonomy/catalog/stock
-> resolve customer serviceability
-> create COD order
-> picker scan/substitute-or-unavailable/pack/handoff
-> Core logistics outbox
-> FleetOps assignment/grouping/VROOM route
-> Core accepts versioned route facts
-> rider tracking/POD/COD/delivery
-> operator-dashboard projections
-> FleetOps outage and deterministic Core fallback
-> FleetOps restart/replay
-> zero-duplicate reconciliation
```

The journey uses real Core routes and generated clients. Direct database writes
may seed only initial synthetic identities/configuration explicitly owned by a
fixture; they cannot bridge one feature's output into another feature's input.

## Receipt

Emit `v2-retained-stack.golden-journey-receipt.v1` containing:

- source, manifest, image, lockfile, schema, client, fixture and binary hashes;
- migration heads, River health/role facts, and endpoint connectivity;
- route result/status, correlation/request IDs, and aggregate versions;
- upload/object/scan/parse/mapping/approval/apply identifiers;
- taxonomy version and catalog/stock assertions;
- onboarding/serviceability/cart/order/picker/delivery identifiers;
- Core outbox/inbox acknowledgement and FleetOps decision/route revisions;
- tracking/POD/COD facts, fallback/replay results, and duplicate counts;
- phase command digests, exit codes, durations, artifact hashes, and cleanup
  state.

No raw credential, signed URL, workbook contents, address, precise retained
location history, provider payload, OTP, or other PII appears in the receipt.

## Completion States

- Slice implemented but not connected: `INTEGRATION_PENDING`.
- Stack connected but an external provider is unavailable:
  `EXTERNAL_E2E_BLOCKED`.
- Stack or journey failure: `FAILED`.
- Complete journey with a fresh hash-bound receipt: `VERIFIED`.

No feature agent may claim the milestone complete from isolated tests. The
integration owner continues until every repository-owned handoff is connected
and either produces `VERIFIED` or names the exact external system that alone
prevents it.
