# V2-026 Commercial Configuration Read Permission Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the least-privilege `commercial.configuration.read` capability required by the V2-039 current-commercial-facts operator read.

**Architecture:** Extend only the existing V2-026 capability vocabulary and import-control-room provisioning matrix. The read is an ordinary scoped capability with capability-before-resource/no-oracle ordering; it creates no protected action, step-up row, role, middleware, or product logic.

**Tech Stack:** Go 1.26.4, existing `internal/authz` capability authority, V2-026 actor/capability resolution, V2-050 route metadata.

---

## Authority, dependencies, and exact contract

- Owning foundation/spec: V2-026 auth/capability authority.
- Required ancestors: reviewed V2-026 Plans 24-27 and reviewed V2-039
  Plans 09-10.
- This plan must merge before V2-039 Plan 11 or serialized V2-050 registration.
- It authorizes no product query, handler, route, OpenAPI, runtime, migration,
  or generated-client edit.

Add exactly:

```go
const CapabilityCommercialConfigurationRead =
	"commercial.configuration.read"
```

Provisioning:

| Subject | Grant |
|---|---|
| Owner tenant assignment | Yes |
| Operator tenant assignment | Yes |
| Picker tenant assignment | No |
| Rider tenant assignment | No |
| Public/anonymous | No |
| Service token by default | No |
| Platform/support by default | No |

This capability permits only
`GET /v1/operator/commercial-configuration`. It grants no activation, version
allocation, SQL access, tenant override, or proof bypass.
`commercial.configuration.activate` remains independently required.

The downstream handoff is exact even though this plan does not implement it:

| Field | Required downstream value |
|---|---|
| Route | `GET /v1/operator/commercial-configuration` |
| Operation ID | `getCurrentCommercialConfiguration` |
| Schema | `CommercialConfigurationCurrentEnvelope` from V2-039 Plan 11 |
| Capability | `commercial.configuration.read` |
| Scope | Authenticated tenant plus trusted canonical store/outlet; no body/query scope |
| Idempotency | None |
| Version | Response version `0` for existing unconfigured outlet or `>=1`; no request expected version |
| Problems | `auth.capability_denied`, concealed `object.not_found`, `request.validation_failed`, `system.dependency_unready` |

Authorization order:

```text
authenticated tenant member
  -> canonical tenant membership
  -> commercial.configuration.read capability
  -> canonical store/outlet predicate
  -> V2-039 facts lookup
```

Missing capability returns `auth.capability_denied` without facts lookup.
Wrong tenant/store/outlet and nonexistent outlet are indistinguishable
`object.not_found` results after capability succeeds. No denial reveals
revision existence or version.

## Ownership and owned files

- Modify: `services/core/internal/authz/capability.go`
- Modify: `services/core/internal/authz/capability_test.go`
- Modify only the established V2-026 provisioning fixture if duplicated there.

Forbidden: commercialconfig, API/httpserver/runtime, step-up registry/generated
actions, migrations, OpenAPI/generated TypeScript, and V2-013.

## Task 1: Add failing vocabulary and provisioning tests

**Files:**
- Modify: `services/core/internal/authz/capability_test.go`

- [ ] **Step 1: Assert exact string and ordering**

Assert the new string occurs once in the canonical import-control-room list and
does not replace or alias activation.

- [ ] **Step 2: Assert exact grants and defensive copies**

Assert owner/operator receive read; picker/rider do not. Mutating a returned
provision list must not change canonical grants.

- [ ] **Step 3: Assert negative separation**

Prove absent, caller-authored, wildcard, wrong-tenant, picker, rider,
unprovisioned service, and platform/support claims fail. Prove read cannot
authorize activation and activation alone cannot authorize read.

- [ ] **Step 4: Run RED**

```powershell
Push-Location services/core
go test ./internal/authz -run 'Test.*(CommercialConfigurationRead|ImportControlRoomCapability|Provision)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw 'permission tests must fail before implementation' }
```

## Task 2: Implement the minimum extension

**Files:**
- Modify: `services/core/internal/authz/capability.go`

- [ ] **Step 1: Add the constant once**

Place it adjacent to activation in stable capability order.

- [ ] **Step 2: Add only owner/operator grants**

Do not add a role, wildcard, protected action, step-up action, database seed,
or service default.

- [ ] **Step 3: Run focused tests and vet**

```powershell
Push-Location services/core
go test ./internal/authz -run 'Test.*(CommercialConfigurationRead|Capability|Provision)' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go vet ./internal/authz
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 3: Prove downstream no-oracle integration

**Files:**
- Test only in later V2-039/V2-050 integration-owned paths.

- [ ] **Step 1: Add route-security tests**

Prove capability denial precedes object/facts lookup, wrong scope is concealed,
and an exact owner/operator membership reaches the injected reader.

- [ ] **Step 2: Run the combined gate**

```powershell
Push-Location services/core
go test ./internal/authz ./internal/authstepup ./internal/commercialconfig ./internal/httpserver -run 'Test.*(CommercialConfigurationRead|Capability|Conceal|RouteSecurity)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm repo:spec
corepack pnpm repo:docs
```

## Verification, review, and stop boundary

- Run Go/pnpm through `zapna-cloud-worker`; run `git diff --check` locally.
- Record exact exits, selected/pass/fail/skip counts, durations, artifacts,
  source SHA, and worker lifecycle state. The root serialized queue owns
  termination and may retain the worker for the next queued checkpoint.
- Require fresh independent `gpt-5.6-luna` review at `max` for privilege
  separation, provisioning, no-oracle ordering, concealment, and negatives.
- Stop after the reviewed capability checkpoint. Do not register the route,
  query facts, create a protected action, or compose runtime.

## Foundation Usage Evidence

- Owning slice: V2-026 commercial read permission.
- Dependencies: V2-004, V2-026, V2-039, V2-050.
- Commercial domain persistence/RLS owner: V2-039; this plan owns none.
- Idempotency foundation owner: V2-004.
- Auth/capability/audit owner: V2-026.
- Routes/OpenAPI/generated-client/central-runtime owner: V2-050.
- Release owner: V2-001.
- Forbidden/deferred: V2-048.
- Existing foundation extended: authz vocabulary/provision matrix.
- New foundation introduced: No.
