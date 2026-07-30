# V2-026 Plan 24: Operator Import Control Room Permissions

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`,
> `verification-before-completion`, `zapna-cloud-worker`, and Ponytail at
> `full`.

## Goal

Extend the accepted V2-026 authorization vocabulary and provisioning matrix
with the exact capabilities needed by the bounded `/operator/imports`
milestone and V2-039 commercial activation. Reuse the existing authorizer and
protected-route/step-up entry points.

## Exact capability contract

Use the following stable capability strings:

| Capability | Intended operation |
| --- | --- |
| `mapping.run.create` | Start deterministic/optional-provider suggestions for an accepted parse run. |
| `mapping.run.read` | Read scoped mapping runs and safe suggestion metadata. |
| `mapping.suggestion.review` | Accept, reject, or edit advisory V2-035 suggestions. |
| `mapping.profile.create` | Create a reviewed candidate mapping profile. |
| `mapping.profile.activate` | Protected activation of a kind-scoped profile. |
| `mapping.profile.read` | Read the active kind-scoped profile. |
| `mapping.profile.revoke` | Protected revoke/rollback of a kind-scoped profile. |
| `catalog.import.run.create` | Create a V2-025 import run from a reviewed mapping profile. |
| `catalog.import.run.read` | Read scoped validation, approval, apply, and publish projections. |
| `catalog.import.validate` | Request V2-025 validation and preview. |
| `catalog.import.decision.write` | Accept or reject staged rows before approval. |
| `catalog.import.approve` | Protected approval of a frozen V2-025 preview. |
| `catalog.import.apply` | Protected execution/retry of an approved V2-025 apply. |
| `catalog.import.repair` | Protected recovery of a repair-required apply. |
| `commercial.configuration.activate` | Protected V2-039 append-only commercial activation. |

Existing V2-029 upload and V2-033 parse capabilities remain authoritative
where the underlying endpoints already require them. Read capabilities grant
no mutation, and no capability grants Gemini, catalog, stock, SQL, tenant
override, or publication authority directly.

Provision explicitly:

- Owner: every capability above.
- Operator: mapping run create/read, suggestion review, profile create/read,
  catalog import run create/read, validate, decision write, approve, apply,
  repair, and commercial activation. Approval/apply/repair/activation still
  require their protected action.
- Operator does **not** receive `mapping.profile.activate` or
  `mapping.profile.revoke`; those are owner-only.
- Picker and rider receive none.

`mapping.profile.activate`, `mapping.profile.revoke`,
`catalog.import.approve`, `catalog.import.apply`,
`catalog.import.repair`, and `commercial.configuration.activate` are protected
actions using the existing V2-026 step-up registry and shared protected-route
guard. The plan must not invent a new proof format, middleware, principal, role
model, or browser-local authorization decision.

## Owned files

- Modify: `services/core/internal/authz/capability.go`
- Modify: `services/core/internal/authz/capability_test.go`
- Modify the established V2-026 provisioning/role fixture only if that
  vocabulary is held elsewhere.
- Modify the established protected-action registry source and generated
  metadata required for all six protected actions listed below.
- Modify V2-026-focused tests and fixtures directly required by those changes.

Shared HTTP routes, product handlers, OpenAPI, generated TypeScript clients,
V2-013 UI, V2-025, V2-035, V2-039 persistence, and runtime composition are
forbidden.

## Executable tasks

### Task 1: Freeze authorization behavior

- [ ] Add failing tests for exact strings, stable ordering, duplicate denial,
  owner/operator/picker/rider provisioning, and public/wildcard denial.
- [ ] Add failing tests proving a caller-supplied capability string or role
  cannot elevate privileges.

### Task 2: Add the vocabulary and provisioning

- [ ] Define constants in the existing V2-026 capability authority.
- [ ] Extend the established provisioning matrix with the exact role grants
  above.
- [ ] Preserve tenant/outlet predicates; capability possession alone never
  bypasses object scope.

### Task 3: Register protected actions

- [ ] Add all six protected actions through the established source registry:
  mapping profile activate, mapping profile revoke, catalog import approve,
  catalog import apply, catalog import repair, and commercial activation.
- [ ] Regenerate only V2-026-owned registry metadata required by the accepted
  workflow.
- [ ] Prove each of the six registrations, target-hash binding,
  expected-version binding, proof expiry,
  replay denial, actor binding, and route/action mismatch denial.

### Task 4: Verify and commit

- [ ] Run the exact focused verification below through `zapna-cloud-worker`.
- [ ] Commit as `feat(v2-026): authorize import control room actions`.
- [ ] Complete Plan 25 independent review and repair every confirmed P0-P2.

## Focused verification

```powershell
Push-Location services/core; go test ./internal/authz ./internal/authstepup -run "Test.*(Capability|Provision|Protected|StepUp|TargetHash|Import|Commercial)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go vet ./internal/authz ./internal/authstepup; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:spec
corepack pnpm repo:docs
```

Run `git diff --check` locally. A required command that does not run is a
blocker, not a pass.
