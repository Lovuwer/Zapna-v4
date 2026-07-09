# V2-024 Published Read APIs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add V2-024 published catalog read APIs for categories, listing lists, and listing details using only published V2-024 Postgres records.
**Architecture:** Read handlers in `internal/catalog` use V2-004 tenant/outlet context and V2-024 query methods. The routes are default-off behind `catalog.published_reads.enabled`, return only published visible records, and treat search text as Postgres filtering over canonical records rather than search-engine authority.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, existing V2-050 OpenAPI route conventions.

---

## Pull Request Coordination

- Coordination branch: `codex/v2-024-pr`
- Coordination pull request: [Lovuwer/Zapna-v4#1](https://github.com/Lovuwer/Zapna-v4/pull/1)
- All V2-024 implementation and review agents must work on PR #1 by attaching commits, verification evidence, and review notes there unless the user explicitly requests a separate PR.

## Source Inputs

- Primary spec: `docs/specs/V2-024-universal-catalog-data-model.md`
- Required sections: API Contract, Roles And Capabilities, Catalog Guards, Thought Experiments, Verification Evidence
- Prerequisite plans: `docs/plans/V2-024/V2-024-01-catalog-schema-rls-core-queries.md` and `docs/plans/V2-024/V2-024-02-domain-validation-and-guards.md`
- Existing route roots: `services/core/internal/httpserver`, `services/core/internal/api`, and `packages/api-contracts/openapi`

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for query params, logs, response fixtures, and gate reports.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for failed route, API, or generated-client checks.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/catalog/read_handlers.go`
- Create: `services/core/internal/catalog/read_handlers_test.go`
- Create: `services/core/internal/catalog/read_models.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`

## Tasks

- [ ] Add failing handler tests for `GET /v1/catalog/categories` that prove disabled guard returns `catalog.feature_disabled`, enabled guard returns only active categories for the current tenant/store/outlet, hidden categories are excluded, and parent/sort order are stable.
- [ ] Add failing handler tests for `GET /v1/catalog/listings` that prove disabled guard returns `catalog.feature_disabled`, enabled guard returns only `listing.status = published`, only `product.status = published`, current stock state, MRP/selling price paise, category filter, search text filter, and stable pagination.
- [ ] Add failing handler tests for `GET /v1/catalog/listings/{listing_id}` that prove listing not found returns `catalog.listing_not_found`, hidden/archived/non-published listings return `catalog.listing_not_published`, wrong tenant/store/outlet returns `catalog.wrong_store_or_outlet`, and valid details include product, category, price, stock state, versions, and source import refs.
- [ ] Add negative tests proving pending uploads, staged parser rows, Gemini suggestions, POS files, search projections, client caches, and notification hints are never queried by these handlers.
- [ ] Implement request context extraction using existing V2-004 tenant/outlet conventions; reject ambiguous or missing tenant/outlet before querying catalog records.
- [ ] Implement response models with paise integer fields, quantity as the chosen fixed-scale representation, opaque IDs, version fields, image reference IDs only, and no raw upload object keys or signed URLs.
- [ ] Register the three routes under `/v1/catalog` using V2-050 route recording conventions.
- [ ] Add OpenAPI operations for categories, listing list, and listing detail with stable operation IDs, response schemas, problem responses, and generated-client compatibility annotations.
- [ ] Keep picker, rider, and operator views read-only for this slice; no mutation route is added in this plan.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/catalog ./internal/httpserver ./internal/api -run "TestCatalogRead|TestV2024PublishedRead|TestOpenAPIRouteKeysIncludeCatalogReadRoutes|TestOpenAPICatalogReadContract|TestCatalogRouteRecordsAreReadOnlyTenantScoped" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-024
corepack pnpm api:check-drift --report json --spec V2-024
```

Expected output:

- Handler tests pass for category list, listing list, listing detail, default-off guard behavior, tenant/outlet filtering, and non-authority source denial.
- API lint reports the three V2-024 read routes with V2-050-compliant route shapes and problem responses.
- Drift check reports no ungenerated contract changes after route registration.
- If generated clients have not yet been updated by plan 07, drift output names that exact artifact as the blocker.

## Acceptance Criteria

- [ ] `/v1/catalog/categories` returns only current tenant/store/outlet active categories when `catalog.published_reads.enabled` is enabled.
- [ ] `/v1/catalog/listings` returns only current tenant/store/outlet published visible listings from V2-024 Postgres records.
- [ ] `/v1/catalog/listings/{listing_id}` re-reads V2-024 authority and rejects hidden, archived, non-published, missing, or wrong-outlet listings.
- [ ] Search text is Postgres filtering over published records and cannot make search projections checkout authority.
- [ ] Responses expose paise integers, fixed-scale quantity values, versions, and clean image reference IDs only.

## Implementation Evidence

Fresh V2-024-03 production-review evidence was recorded on `codex/v2-024-pr` for PR #1 in `artifacts/V2-024-03/production-review-20260709/`.

Foundation usage evidence:

- Owning foundation specs: V2-004 for tenant/route/RLS runtime controls, V2-026 for auth/capability/session behavior, V2-050 for route records/OpenAPI/API gates, and V2-001 for repo release/gate infrastructure.
- Forbidden dependencies avoided: no V2-048 rollout/feature-flag dependency, no live POS/ERP adapter, no Frappe/POSNext runtime scaffold, no Meilisearch service, no route optimization/3PL, no PhonePe/payment-provider work, and no automatic reconciliation.
- Required foundation guide note: `docs/agent-guides/v2-foundation-spec-usage.md` is absent in this checkout; the owning foundations and forbidden dependencies above were recorded from `AGENTS.md` and the active V2 direction.

Verification commands:

- `go test ./internal/pagination ./internal/catalog ./internal/httpserver -run "TestNormalizeLimitDefaultsAndCaps|TestCatalogReadCategoriesHonorsDocumentedMaxLimit|TestCatalogRead(Categories|Listings)PreserveDatabaseKeysetOrderForCursor|TestCatalogReadRateLimitUsesResolvedSecurityBeforeTenantBucket|TestActorTenantRouteRateLimitBucketUsesAuthenticatedContext" -count=1`
  - Exit: 0
  - Summary: targeted regressions for category max limit, DB-order keyset cursors, and auth-before-rate-limit catalog bucketing passed.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/go-test-review-regressions-final.txt`
- `go test ./internal/catalog ./internal/httpserver ./internal/api -run "TestCatalogRead|TestV2024PublishedRead|TestOpenAPIRouteKeysIncludeCatalogReadRoutes|TestOpenAPICatalogReadContract|TestCatalogRouteRecordsAreReadOnlyTenantScoped|TestActorTenantRouteRateLimitBucketUsesAuthenticatedContext|TestCatalogReadRateLimitUsesResolvedSecurityBeforeTenantBucket" -count=1`
  - Exit: 0
  - Summary: catalog read handlers, route metadata, runtime inventory, and OpenAPI contract tests passed.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/go-test-catalog-httpserver-api-final2.txt`
- `go test ./internal/db -run "TestV2024CatalogSQLC" -count=1`
  - Exit: 0
  - Summary: V2-024 sqlc/query contract checks passed, including bounded category keyset SQL and aligned text tie-breakers.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/go-test-db-sqlc-final2.txt`
- `go test ./cmd/core -run "TestProductionCatalogReadRoutesWireDefaultOffGuardAndPostgresSource|TestProductionCatalogReadRouteUsesConfiguredServiceTokenResolver|TestProductionCatalogReadServiceTokenWorksWhenSessionAuthIsConfigured|TestProductionCatalogPublishedReadsEnabledRequiresRuntimeAuthAndCursorConfig|TestProductionCatalogPublishedReadGuardCanBeEnabledFromConfig" -count=1`
  - Exit: 0
  - Summary: production bootstrap/default-off guard, service-token/session auth composition, enabled-read fail-fast config, and Postgres source wiring tests passed.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/go-test-cmd-core-catalog-bootstrap-final2.txt`
- `go test ./internal/authstepup -run "TestRouteAuthContextUsesSessionAdapterForReadRoutes" -count=1`
  - Exit: 0
  - Summary: read-only route auth path passed and stayed free of durable idempotency/security-event writes for GET route auth.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/go-test-authstepup-route-auth-final2.txt`
- `go test ./internal/catalog ./internal/httpserver ./internal/api ./internal/db ./cmd/core ./internal/authstepup ./internal/pagination -count=1`
  - Exit: 0
  - Summary: all impacted Go packages passed.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/go-test-impacted-packages-final2.txt`
- `corepack pnpm api:generate --report json --spec V2-024`
  - Exit: 0
  - Summary: OpenAPI snapshots, compatibility aliases, TypeScript client, and manifest regenerated; Node emitted the existing experimental type-stripping warning after gate success.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/api-generate-final2.txt`
- `corepack pnpm api:lint --report json --spec V2-024`
  - Exit: 0
  - Summary: API lint passed `959` checks with `0` failures and `0` warnings; Node emitted the existing experimental type-stripping warning after gate success.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/api-lint-final2.txt`
- `corepack pnpm api:check-drift --report json --spec V2-024`
  - Exit: 0
  - Summary: drift gate passed `5` checks with generated OpenAPI/client/manifest current; Node emitted the existing experimental type-stripping warning after gate success.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/api-check-drift-final2.txt`
- `corepack pnpm api:compat --report json --spec V2-024`
  - Exit: 0
  - Summary: compatibility gate passed `2` checks with `0` failures and `0` warnings; Node emitted the existing experimental type-stripping warning after gate success.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/api-compat-final2.txt`
- `git -c core.whitespace=-cr-at-eol diff --check`
  - Exit: 0
  - Summary: no whitespace failures; Git reported CRLF normalization warnings only.
  - Artifact: `artifacts/V2-024-03/production-review-20260709/git-diff-check-final2.txt`

Independent GPT-5.4 production-review loop:

- Initial review findings fixed or resolved with executable invariants:
  - Oversized search/cursor validation now rejects before DB access.
  - Catalog read auth audience and rate-limit metadata now use `customer_or_staff_or_service` and `catalog.read.default.v1`.
  - Production bootstrap now wires default-off guard, explicit cursor secret, Postgres read datasource, session/service-token auth composition, and staging/prod fail-fast validation.
  - Route auth for catalog GETs uses a read-only adapter path without durable idempotency writes or persistent security-event writes.
  - `actor:tenant:route` bucketing now has tenant isolation coverage and a real middleware-order regression proving route security context is resolved before catalog rate limiting.
  - Category and listing pagination now preserve database result order for cursor generation; SQL cursor predicates and `ORDER BY` tie-breakers use aligned text UUID expressions.
  - `NormalizeLimit` now honors the documented category max limit of `200`, with a handler regression proving DB `limit+1` is `201`.
- Final GPT-5.4 `high` API/query/runtime review reported no blocking or material production issues for the declared V2-024-03 surface and returned `slice_scope_verdict: APPROVE_SLICE_SCOPE`.
- Final GPT-5.4 `xhigh` auth/tenant/rate-limit review reported no blocking or material production issues for the declared V2-024-03 surface and returned `slice_scope_verdict: APPROVE_SLICE_SCOPE`.
- Both final reviewers returned `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` because full V2-024 production readiness remains a future full-spec gate for V2-024-08; this slice does not self-approve production readiness.
