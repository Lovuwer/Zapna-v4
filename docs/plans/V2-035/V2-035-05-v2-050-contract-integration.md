# V2-035 Plan 05: Serialized V2-050 Contract Integration

## Goal

Integrate stable V2-035 and companion V2-025/V2-039 backend contracts in the
single queue-owned V2-050 lane. This plan is not independently runnable before
those product contracts stabilize.

## Exclusive shared ownership

The serialized V2-050 worktree alone may modify:

- `services/core/internal/api/route_record.go`
- `services/core/internal/api/openapi.go`
- `services/core/internal/api/problem.go`
- shared route/security registries
- `packages/api-contracts/openapi/core-service.v1.openapi.json`
- `packages/api-client-ts/src/generated/core.ts`
- compatibility/usage fixtures owned by V2-050

Reserve any route-registry migration only after a fresh global/applied scan.

## Tasks

- [ ] Add closed, typed operator routes for mapping run/read/review and profile
  create/read/activate/revoke; keep worker/sample/profile-internal reads on the
  internal listener with service identities.
- [ ] Require exact V2-026 capabilities, object predicates, idempotency,
  expected versions, and step-up where specified.
- [ ] Publish closed enums and bounded problems without raw provider payloads.
- [ ] Generate once from the combined stable contract and prove deterministic
  drift-free output.
- [ ] Prove the operator dashboard uses only the generated client.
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

Commit the combined V2-050 checkpoint separately and independently review
compatibility, auth, listener placement, and generated-client completeness.
