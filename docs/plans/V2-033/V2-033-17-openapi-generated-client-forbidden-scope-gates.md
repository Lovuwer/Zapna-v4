# V2-033 OpenAPI Generated Client And Forbidden Scope Gates Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish the five active V2-033 route contracts through V2-050 and enforce generated-client, source-precedence, and forbidden-scope drift gates.

**Architecture:** Runtime route records generate one OpenAPI source consumed by the existing TypeScript client. Repository gates compare runtime, registry, OpenAPI, generated output, active spec constants, and a strict forbidden-scope inventory.

**Tech Stack:** Huma v2, V2-050 RouteRecord/OpenAPI, Redocly, openapi-typescript, Node.js test runner, existing source-truth gates.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The route paths, methods, errors, guards, states, and DTO ownership come only from the active V2-033 spec. The gate must reject supplemental legacy route/contract names rather than encode them as aliases.

## Files

- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/apiversioning/route_scan_test.go`
- Create: `services/core/migrations/202607180031_v2_033_route_registry_seed.sql`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify/generated: `packages/api-client-ts/src/generated/core.ts`
- Modify: `packages/api-client-ts/src/index.ts`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`
- Modify: `scripts/repo/source-truth-forbidden-scope-gate.ts`
- Modify: `scripts/repo/source-truth-forbidden-scope-gate.test.mjs`
- Modify: `package.json`

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; use the existing draft PR.

## Tasks

- [ ] Add failing API-gate tests requiring exactly three public and two internal active routes, stable operation IDs, capability/object/tenant/audit metadata, `Idempotency-Key` on POST, internal API version on service routes, cursor metadata on rows, and all nine public problem codes.
- [ ] Add route-registry seed/reconcile tests so every active runtime route matches V2-050 database metadata and no old V2-033 ERP route is seeded.
- [ ] Generate request/response schemas for parse start, safe summary, paged rows with optional authorized raw values, scrubbed sample, and staged handoff. Examples must use fake opaque IDs and contain no raw real rows, object keys, signed URLs, filenames as authority, PII, prompts, or provider payloads.
- [ ] Generate the existing TypeScript client and exports. Zapna-owned operator surfaces must consume generated methods/types rather than hardcoded V2-033 URLs; internal routes remain excluded from public UI clients when existing V2-050 policy requires it.
- [ ] Extend `api:lint`, `api:check-drift`, and `api:compat --spec V2-033` for operation inventory, stable problems, idempotency, cursor, internal version, safe examples, generated-client drift, and old-client compatibility.
- [ ] Extend `source-truth:forbidden-scope --spec V2-033` with exact active-path checks and negative fixtures for adapter registry/certification, `erp_import.*`, V2-048 dependencies, live Tally/POS/ERP, ODBC, local agents, writeback, Frappe/ERPNext/POSNext, TSV/XLS/XML/JSON/ZIP parsing, AI direct publish, and canonical catalog/stock writes.
- [ ] Make the forbidden gate path-aware so historical supplemental specs and explicit negative fixtures can mention forbidden terms without false positives. Active implementation, active plans, runtime config, migrations, route records, OpenAPI, and generated clients may not.
- [ ] Add package scripts only for V2-033 gate modes that actually exist and are tested; prefer extending the current source-truth/API gates over creating a parallel gate runner.

## Review-Enforced Verifier Invariants

Plan 18 exposed material false negatives in the first Plan 17 implementation.
The following are now mandatory executable invariants, not reviewer-only checks:

- [ ] Apply the V2-033 route seed against the V2-050 registry constraints and
      reconcile method, path, namespace, auth class, capability, idempotency,
      schema version, and status. Internal service routes use the registry's
      canonical `service` auth class.
- [ ] Compare documented parse-start success status with the accepted Plan 09
      runtime and stored replay status; both are `201 Created`.
- [ ] Require the public store/outlet scope headers and the internal
      tenant/store/outlet scope headers in OpenAPI, with a negative mutation for
      each omitted header.
- [ ] Publish UUID/checksum constraints and closed enums for parser state,
      `csv | xlsx` source format, and row state. Generated examples must satisfy
      their own constraints and use only synthetic opaque values.
- [ ] Scan the authoritative V2-033 spec, route records, both OpenAPI snapshots,
      generated client manifest, implementation, active plans, migrations,
      runtime config, and persistent negative fixtures. Exclude only named
      historical/supplemental material.
- [ ] Prove the forbidden-scope gate rejects artifact-shaped mutations,
      including forbidden OpenAPI enum values, catalog/stock writer identifiers
      or SQL, legacy route records/dependencies, and active claims containing
      generic words such as `without`. Negative-context suppression must be
      clause-specific and must not suppress an active forbidden claim.
- [ ] Bind negation to the same clause as the forbidden phrase; unrelated
      statements such as “does not open network connections” must not suppress
      a later live-ERP claim.
- [ ] Inventory V2-024's actual canonical-write SQLC operations and authority
      tables, and reject those operations, native Go source-format constants,
      `/v1/erp/imports` route/operation shapes, and `v2_048` import paths.
- [ ] Scan the shared `package.json` and `services/core/go.mod` manifests for
      forbidden dependencies in addition to parser implementation imports.
- [ ] Keep a persistent invalid fixture for every Plan 17 forbidden class, and
      prove deleting or neutralizing any one class fails the fixture check.
- [ ] Evaluate target-bound negative and verifier/fixture context for every
      occurrence of a forbidden class so an earlier prohibition or gate
      assertion cannot hide a later active claim of the same class.
- [ ] Inspect forbidden legacy OpenAPI routes and dependencies before narrowing
      the allowed schema scan to V2-033 parse-run contracts.
- [ ] Apply the route-registry migrations to a clean disposable PostgreSQL
      database and query the five reconciled V2-033 rows; source parsing alone
      is not migration evidence.
- [ ] Validate every V2-033 `x-zapna-example` against the same response-data
      schema derived from its operation's success envelope, including every
      recursively required property plus UUID, digest, and closed-enum
      constraints.
- [ ] Fail closed when a success response, envelope, required `data` property,
      or referenced response-data schema is absent or cannot be resolved.
- [ ] Compare the generated OpenAPI run-state, source-format, and row-state
      enums with the exported runtime `importparser` inventories in a focused Go
      test.

## Verification

```powershell
corepack pnpm source-truth:forbidden-scope -- --spec V2-033 --report json
corepack pnpm api:lint --report json --spec V2-033
corepack pnpm api:generate --report json --spec V2-033
corepack pnpm api:check-drift --report json --spec V2-033
corepack pnpm api:compat --report json --spec V2-033
Push-Location services/core; go test ./internal/api ./internal/apiversioning -run "Test.*V2033.*Route" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Runtime, registry, OpenAPI, and generated client agree on the five active routes and DTOs.
- [ ] Public examples and generated types preserve raw-value and authority boundaries.
- [ ] Drift/compatibility/forbidden gates fail on removed metadata, hardcoded URLs, legacy ERP scope, or contract mismatch.
- [ ] Focused mutations fail for invalid registry auth class, wrong success status, every missing required scope header, open parser enums, invalid examples, and every authoritative forbidden-scope surface.
- [ ] No new OpenAPI generator, client package, route stack, or generic source-truth platform is introduced.
