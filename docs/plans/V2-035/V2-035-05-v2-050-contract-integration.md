# V2-035 Plan 05: V2-050 Contract Handoff

## Goal

Freeze the stable V2-035 product contract and hand it to the single queue-owned
V2-050 integration plan:
`docs/plans/V2-025/V2-025-05-v2-050-api-runtime-integration.md`.
This file does not create a second shared integration lane.

## Exclusive shared ownership

Only worktree `codex/operator-import-v2-050-integration`, executing the V2-025
Plan 05 combined manifest, may modify:

- `services/core/internal/api/route_record.go`
- `services/core/internal/api/openapi.go`
- `services/core/internal/api/problem.go`
- shared route/security registries
- `packages/api-contracts/openapi/core-service.v1.openapi.json`
- `packages/api-client-ts/src/generated/core.ts`
- compatibility/usage fixtures owned by V2-050

Reserve any route-registry migration only after a fresh global/applied scan.

V2-035 product worktrees must not modify any path above or central runtime/job
composition.

## Handoff tasks

- [ ] Add closed, typed operator routes for mapping run/read/review and profile
  create/read/activate/revoke; keep worker/sample/profile-internal reads on the
  internal listener with service identities.
- [ ] Include `GET /v1/mapping/runs/{mapping_run_id}/suggestions` as a distinct
  generated operation with the `mapping.run.read` capability, exact
  mapping-run object predicate, bounded page size, opaque signed cursor bound
  to scope/run/version, stable safe response schema, and unknown-cursor
  fail-closed behavior.
- [ ] Require exact V2-026 capabilities, object predicates, idempotency,
  expected versions, and step-up where specified.
- [ ] Publish closed enums and bounded problems without raw provider payloads.
- [ ] Supply the reviewed handler/types/problems/capability/listener/guard/job
  requirements and exact product-head SHA to the combined integration lane.
- [ ] Generate once there from the combined V2-035/V2-025/V2-039 contract and
  prove deterministic drift-free output.
- [ ] Prove the operator dashboard uses only the generated client.
- [ ] Add generated-client and V2-013 adapter/UI contract tests that page and
  render the suggestion feed without reading it from the run summary.
- [ ] Do not include V2-024 Plan 12B or any V2-048 route.

## Verification

Run through the worker:

```powershell
corepack pnpm api:generate --report json --spec V2-035
corepack pnpm api:lint --report json --spec V2-035
corepack pnpm api:check-drift --report json --spec V2-035
corepack pnpm api:compat --report json --spec V2-035
corepack pnpm storefront-api:usage --report json --spec V2-035
```

The combined V2-050 lane commits its checkpoint separately and independently reviews
compatibility, auth, listener placement, and generated-client completeness.
