# V2-014 Plan 09: Later Shared HTTP, Contract, And Runtime Integration

> **For future integration owner:** REQUIRED SUB-SKILL: use `test-driven-development`, Ponytail full, `codebase-design`, `golang-context`, `golang-security`, `golang-testing`, `golang-observability`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, and `verification-before-completion`.

**Status:** `DEFERRED_FUTURE_INTEGRATION`. This plan is explicit routing, not part of the bounded Plans 01–08 implementation tranche.

**Goal:** Integrate already merged V2-014 product contracts into shared HTTP/OpenAPI/generated-client/runtime authorities in one serialized integration worktree.

**Entry gates:**

1. Plan 08 has `APPROVE_SLICE_SCOPE`;
2. V2-004 forward remediation and V2-050 contract authority are merged and verified;
3. V2-067's confirmed-address/pin/version read contract is merged and independently reviewed; the route remains blocked if it does not publish a tenant-safe resolver;
4. exact shared paths are reserved by the Phase 1 integration coordinator;
5. no other integration worktree edits those paths;
6. reserved `202607240014_v2_014_serviceability_route_registry.sql` is freshly collision-scanned in that later worktree; and
7. live Google credentials/staging evidence remain a separate release gate, not an implementation prerequisite.

**Product-owned adapter files:**

- Create: `services/core/internal/serviceability/http.go`
- Create: `services/core/internal/serviceability/http_test.go`

**Shared files to extend in the designated integration worktree:**

- Create: `services/core/migrations/202607240014_v2_014_serviceability_route_registry.sql`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `services/core/internal/apiversioning/compatibility.go`
- Modify: `services/core/internal/apiversioning/compatibility_test.go`
- Modify: `services/core/internal/apiversioning/route_scan.go`
- Modify: `services/core/internal/apiversioning/route_scan_test.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/internal/httpserver/listener_router.go`
- Modify: `services/core/internal/httpserver/listener_inventory_test.go`
- Modify: `services/core/internal/httpserver/route_authorization.go`
- Modify: `services/core/internal/httpserver/route_controls.go`
- Modify: `services/core/internal/authz/capability.go`
- Modify: `services/core/internal/authz/capability_test.go`
- Modify: `services/core/internal/ratelimit/policy.go`
- Modify: `services/core/internal/ratelimit/ratelimit_test.go`
- Modify: `services/core/internal/observability/metrics.go`
- Modify: `services/core/internal/observability/logging.go`
- Modify: `services/core/internal/observability/tracing.go`
- Modify: `services/core/internal/observability/observability_test.go`
- Regenerate: `packages/api-contracts/openapi/core.v1.json`
- Regenerate: `packages/api-contracts/openapi/core.v1.compat-baseline.json` only through the accepted compatibility-baseline workflow
- Regenerate: `packages/api-client-ts/src/generated/core.ts`
- Modify generated manifest only when the accepted generator does so: `packages/api-client-ts/openapi-client-manifest.json`

If graph discovery proves an authority moved after this planning baseline, stop and amend this plan with the new exact path before editing. Do not create a parallel registry.

## Published operations

| Method/path | Operation ID | Capability | Idempotency |
| --- | --- | --- | --- |
| `GET /v1/customer/locations/search?q={2..200 code points}&session_token={1..36 URL-/filename-safe base64}` | `searchCustomerLocations` | `location.customer.search` plus own-session scope | none |
| `GET /v1/customer/locations/place/{place_id}?session_token={1..36 URL-/filename-safe base64}` | `getCustomerLocationPlaceDetails` | `location.customer.search` plus own-session scope | none |
| `POST /v1/customer/locations/reverse-geocode` | `reverseGeocodeCustomerLocation` | `location.customer.search` plus own-session scope | none |
| `POST /v1/customer/serviceability/check` | `checkCustomerServiceability` | confirmed own-address object authorization | required V2-004 key |
| `GET /v1/operator/serviceability/config` | `getServiceabilityConfig` | `serviceability.operator.read` | none |
| `POST /v1/operator/serviceability/config` | `createServiceabilityPolicyVersion` | `serviceability.owner.configure` | required V2-004 key |
| `GET /v1/operator/serviceability/overrides` | `listServiceabilityOverrides` | `serviceability.operator.read` | none |
| `POST /v1/operator/serviceability/overrides` | `createServiceabilityOverrideVersion` | `serviceability.operator.override` | required V2-004 key |

The customer check is part of this later shared integration only. It accepts a confirmed current address revision through the address owner's object-authorization contract; it cannot accept an arbitrary raw provider candidate. Quote/orderroot composition remains deferred.

## Tasks

- [ ] Add failing adapter tests for trusted tenant/outlet derivation, object authorization, capability, body limits, V2-004 idempotency/audit, stable problem mapping, provider rate policy, and PII redaction.
- [ ] In `serviceability/http.go`, define a narrow `ConfirmedAddressReader` that resolves only a trusted customer/address ID/version to `ConfirmedAddressPin`. Bind the merged V2-067 implementation in `services/core/cmd/core/main.go`; arbitrary coordinates or provider candidates never satisfy this reader.
- [ ] For `checkCustomerServiceability`, open one V2-004 `WithTenant` transaction, acquire the required idempotency key/request hash, return the original persisted decision response on exact replay, invoke the transaction-bound V2-014 bridge only on a fresh acquisition, complete the stored response, and commit. Conflicting fingerprints fail closed; ambiguous commit returns retryable and the same-key retry must never create a second decision.
- [ ] Implement thin Huma/chi adapters that translate only; no rules or provider parsing live in HTTP.
- [ ] Add route records/OpenAPI and run accepted compatibility/generation commands; generated output must be deterministic and drift-clean.
- [ ] In the reserved migration, assert that V2-050's existing active `/v1/customer` and `/v1/operator` namespaces exist, then insert only eight `api_route_version` rows: four bound to each existing namespace with matching `RouteRecord.NamespacePathPrefix`. Never insert, alter, or re-own `api_namespace_registry`. Test missing namespace/route fail-closed, matching reconciliation, and OpenAPI/registry drift.
- [ ] Validate the exact search/place query schemas in HTTP and generated OpenAPI; redact `q` and `session_token` from logs, traces, metrics, errors, audit, and evidence.
- [ ] In `services/core/cmd/core/main.go`, bind product-owned typed limits to the fixed Google contract and inject the server-only `X-Goog-Api-Key` secret through the existing runtime configuration/secret path. Missing/empty configuration fails readiness closed; no alternate host/path/header or URL key is accepted.
- [ ] Wire one Google client, store, service, observer adapter, capabilities, problems, and rate policies through existing runtime authorities.
- [ ] Add central metrics/spans/log mappings using only Plan 00 bounded fields; add runbook, dashboard, alerts, rollback guard, and credential/staging validation in the release lane.
- [ ] Do not add orderroot/quote composition, operator/customer UI, rider navigation, V2-070, or any deferred routing feature.

RED/GREEN and verification commands, all through the cloud worker:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability ./internal/api ./internal/apiversioning ./internal/httpserver ./internal/authz ./internal/ratelimit ./internal/observability ./cmd/core -count=1'
Invoke-V2014Worker 'corepack pnpm api:generate'
Invoke-V2014Worker 'corepack pnpm api:check-drift'
Invoke-V2014Worker 'corepack pnpm api:compat'
Invoke-V2014Worker 'corepack pnpm db:migration:check --report json'
Invoke-V2014Worker 'corepack pnpm repo:spec --report json'
Invoke-V2014Worker 'corepack pnpm repo:docs --report json'
```

For each task, the first focused command must fail for the new named test before implementation and pass afterward. Final expected results are exit 0, no failed tests, deterministic generation, no drift, and no incompatible API change. If the accepted integration authority changes a command, amend this plan and obtain Plan 10 review before execution.
