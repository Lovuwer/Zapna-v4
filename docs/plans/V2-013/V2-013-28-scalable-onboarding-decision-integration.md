# V2-013 Plan 28: Scalable Onboarding Transport Integration

## Goal

After V2-025 Plan 14 is independently review-clean, expose its exact command
through one serialized V2-050 route/OpenAPI/generated-client change. Plan 29
is the only dashboard and retained-host consumer.

## Preconditions

- V2-025 Plan 14 implementation and independent review SHAs are ancestors.
- Current V2-013 Plan 22 host recovery, Plan 23 evidence contract, V2-013 Plan
  27 trusted-profile integration, and their review-clean repairs are ancestors.
- The retained worker, host resources, synthetic V2-029 database/object
  storage, creator/approver identities, and Windows tunnels remain classified
  test-only and running.
- `repo:context` for the shared V2-050 paths declares extend/use and a READY
  full capsule.

The checked-in capsule uses the planning base only so plan validation can run.
Before execution, replace its V2-025 dependency and `base_sha` with the exact
review-clean Plan 14 integration SHA, rerun `repo:spec-ready`, and require
`READY`. Executing the planning-base capsule unchanged is forbidden.

## Frozen transport

Register:

```text
POST /v1/catalog-import/runs/{import_run_id}/decisions/accept-clean-as-new
operationId: acceptCleanCatalogImportRowsAsNew
capability: catalog.import.decision.write
rate limit: admin.high_risk.default.v1
idempotency: required
```

Request:

```json
{
  "expected_run_version": 3,
  "expected_preview_hash": "sha256:...",
  "stock_observation": {
    "observed_at": "2026-08-09T09:30:00",
    "timezone": "Asia/Kolkata",
    "precision": "minute"
  }
}
```

`stock_observation` is required for `apply_stock` and forbidden for
`catalog_only`. It contains no actor ID, evidence hash, server receipt, source
reference, row data, or identity choices; those remain server-owned. The
closed precision values are `date|minute|second|instant`.

The product command's 10,000-row ceiling is authoritative and the transport
must preserve these stable V2-025 problems without translating them:

```text
catalog_import.bulk_onboarding_requires_empty_catalog
catalog_import.bulk_onboarding_limit_exceeded
```

Response exposes only import run ID/state/version, accepted count, remaining
needs-review count, current preview hash, and identity-binding-set hash. It
does not expose allocation internals, raw observation text, actor ID,
approved-decision-set hash before approval, or source rows.

The handler takes scope only from trusted auth, requires the exact decision
capability, validates the path/body/idempotency key, delegates once to the
V2-025 typed service, returns durable replay headers, and maps existing stable
problems. It performs no database query, looped row calls, identity allocation,
or business decision.

## Serialized V2-050 files

Expected shared footprint:

- `services/core/internal/catalogimport/http_runtime.go`
- `services/core/internal/catalogimport/http_runtime_test.go`
- `services/core/internal/api/openapi.go`
- `services/core/internal/api/operator_import_openapi_test.go`
- `services/core/internal/api/route_record.go`
- `services/core/internal/httpserver/server.go`
- focused route/runtime tests
- `packages/api-contracts/openapi/core-service.v1.openapi.json`
- `packages/api-contracts/openapi/core.v1.json`
- `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- `packages/api-client-ts/src/generated/core.ts`
- `packages/api-client-ts/openapi-client-manifest.json`

Run the canonical generator once after the product contract stabilizes, then
run it a second time and require no diff. Do not hand-edit generated output or
change unrelated operations.

## TDD and verification

Run all build/test/generation work through `zapna-cloud-worker`.

RED first:

```text
go -C services/core test -count=1 ./internal/catalogimport ./internal/api ./internal/httpserver -run '^Test.*AcceptCleanCatalogImportRowsAsNew'
```

Required coverage:

- exact route metadata, capability, object path, high-risk rate policy,
  idempotency, body limit, operation ID, closed schema, and stable problems;
- malformed path/body, missing/stale version/hash, missing idempotency,
  cross-tenant concealment, over-10,000 selection, non-empty catalog, and
  dependency-unready fail before service work;
- handler delegates once and preserves durable replay;
- generated client sends the exact request and no extra fields.

Focused commands:

```text
go -C services/core test -count=1 ./internal/catalogimport ./internal/api ./internal/httpserver -run '^Test.*AcceptCleanCatalogImportRowsAsNew'
corepack pnpm api:generate
corepack pnpm api:generate
corepack pnpm api:check-drift --report json --spec V2-050
corepack pnpm api:compat --report json --spec V2-050
corepack pnpm --filter @zapna/api-client-ts typecheck
corepack pnpm repo:verify:changed --base 499a27993e0fdf374e68173241f0771c9a677623
```

## Review and landing

Commit the serialized contract/client change separately. Obtain the
independent high-risk final-diff review emitted by `repo:context`; repair
confirmed P0-P2 findings and narrowly rereview. Stop before dashboard edits;
Plan 29 consumes only the reviewed generated client.
